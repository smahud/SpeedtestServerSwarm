package swarm_test

// V4 Phase-B P0 regression tests (reconstructed from the session handoff
// docs/context/SESSION_HANDOFF_2026-11-29_PHASEB.md):
//
//   F15 residual — a slow controller handler (2s heartbeat) used to starve
//   EVERY other activity because all four control schedules shared ONE
//   select loop. Here heartbeat, sync, enroll and gossip each run on their
//   OWN goroutine with their OWN timer: with a 2s heartbeat handler and a
//   100ms sync cadence, syncs keep flowing (>=6 in 3s; the baseline gave
//   0-1). Negative reproduction on the unfixed baseline 0b84f8a FAILS this
//   test (documented in the phase-B evidence report).
//
//   F22 — typed maintenance directives, the full substrate:
//     - lifecycle: operator drain -> node reports health "draining"
//       honestly -> durable across a cold restart -> resume -> healthy;
//       controller audit trail records queued + delivered.
//     - refusal WITHOUT the node's own durable admin-authorized consent.
//     - refusal of a directive signed by a FOREIGN key.
//     - policy negatives: directive for ANOTHER node, unknown action, and
//       a REPLAYED OpID with a flipped action — all fail closed.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/consent"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// ---- shared helpers --------------------------------------------------------

// directiveAgent builds a consent-gated agent whose admin-consent gate is
// wired to the durable consent record with the given admin authorization.
func directiveAgent(t *testing.T, dir, master string, anchor ed25519.PublicKey, adminAuthorized bool, onHB func(swarm.HeartbeatRequest)) *swarm.Agent {
	t.Helper()
	store := consent.NewStore(dir)
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      master,
		Role:           "node",
		Endpoint:       "https://directive-node.example:8080",
		Version:        "v4b-test",
		StateDir:       dir,
		EnrollEvery:    150 * time.Millisecond,
		GossipEvery:    400 * time.Millisecond,
		HeartbeatEvery: 100 * time.Millisecond,
		TrustPub:       anchor,
		NodeName:       "v4b-node",
		OnHeartbeat:    onHB,
		RequireConsent: func() error {
			id, err := swarm.LoadIdentity(dir)
			if err != nil {
				return err
			}
			return consent.NewStore(dir).Check(string(id.NodeID()))
		},
		RequireAdminConsent: func() error {
			rec, err := store.Load()
			if err != nil {
				return err
			}
			if rec == nil {
				return fmt.Errorf("admin consent: no record")
			}
			if !rec.AdminAuthorized {
				return fmt.Errorf("admin consent: not recorded")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := consent.NewStore(dir).Accept(swarm.ToSVersion, string(agent.NodeID()), true, adminAuthorized, time.Now()); err != nil {
		t.Fatal(err)
	}
	return agent
}

// fakeOpsController is a test-held "controller": enroll always accepts and
// the heartbeat handler pops ONE queued directive envelope per response.
// The signer key is held by the TEST, so directives can be signed by the
// real controller key OR by a foreign key (verification negative).
type fakeOpsController struct {
	mu      sync.Mutex
	ops     []json.RawMessage
	hbSeen  []swarm.HeartbeatRequest
	signer  ed25519.PrivateKey
	hbHits  atomic.Int32
}

func newFakeOpsController(t *testing.T) (*httptest.Server, *fakeOpsController, ed25519.PrivateKey) {
	t.Helper()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	fc := &fakeOpsController{signer: signer}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /swarm/v1/challenge", func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 9)
		rand.Read(b)
		fmt.Fprintf(w, "%x", b)
	})
	mux.HandleFunc("POST /swarm/v1/enroll", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]any{"accepted": true})
	})
	mux.HandleFunc("POST /swarm/v1/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		var hb swarm.HeartbeatRequest
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		_ = json.Unmarshal(body, &hb)
		fc.mu.Lock()
		fc.hbHits.Add(1)
		fc.hbSeen = append(fc.hbSeen, hb)
		var op json.RawMessage
		if len(fc.ops) > 0 {
			op = fc.ops[0]
			fc.ops = fc.ops[1:]
		}
		fc.mu.Unlock()
		res := map[string]any{"ok": true}
		if op != nil {
			res["op"] = op
		}
		jsonResp(w, res)
	})
	mux.HandleFunc("POST /swarm/v1/sync", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]any{"ok": true})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, fc, signer
}

// signDirective signs a MaintenanceDirective with the given key and returns
// the marshaled Signed envelope (what the heartbeat response carries in "op").
func signDirective(t *testing.T, key ed25519.PrivateKey, d swarm.MaintenanceDirective) json.RawMessage {
	t.Helper()
	payload, _ := json.Marshal(d)
	env := swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(key, payload)}
	b, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// queueDirective appends a directive envelope to the fake controller queue.
func (fc *fakeOpsController) queueDirective(env json.RawMessage) {
	fc.mu.Lock()
	fc.ops = append(fc.ops, env)
	fc.mu.Unlock()
}

// heartbeats returns a copy of the heartbeat requests observed so far.
func (fc *fakeOpsController) heartbeats() []swarm.HeartbeatRequest {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	out := make([]swarm.HeartbeatRequest, len(fc.hbSeen))
	copy(out, fc.hbSeen)
	return out
}

// waitFor waits for cond within d (fatal on timeout).
func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// ---- F15 residual: heartbeat starvation by a slow controller --------------

func TestHeartbeatNotStarvedBySlowController(t *testing.T) {
	var syncHits, hbHits atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/swarm/v1/challenge":
			b := make([]byte, 9)
			rand.Read(b)
			fmt.Fprintf(w, "%x", b)
		case "/swarm/v1/enroll":
			jsonResp(w, map[string]any{"accepted": true})
		case "/swarm/v1/heartbeat":
			hbHits.Add(1)
			time.Sleep(2 * time.Second) // the slow handler that used to starve the loop
			jsonResp(w, map[string]any{"ok": true})
		case "/swarm/v1/sync":
			syncHits.Add(1)
			jsonResp(w, map[string]any{"ok": true})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(slow.Close)

	dir := t.TempDir()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      slow.URL,
		Role:           "node",
		Endpoint:       "https://starved-node.example:8080",
		Version:        "v4b-test",
		StateDir:       dir,
		EnrollEvery:    150 * time.Millisecond,
		GossipEvery:    100 * time.Millisecond, // sync cadence (syncLoop owns it)
		HeartbeatEvery: 150 * time.Millisecond,
		NodeName:       "starved",
		RequireConsent: func() error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	// measure a 3s window: with independent goroutines syncs keep flowing
	// even while every heartbeat call blocks its own goroutine for 2s.
	syncHits.Store(0)
	hbHits.Store(0)
	time.Sleep(3 * time.Second)
	if got := syncHits.Load(); got < 6 {
		t.Fatalf("F15 residual regression: only %d syncs in 3s with a 2s heartbeat handler (independent schedules must keep sync flowing; want >=6)", got)
	}
	if hbHits.Load() < 1 {
		t.Fatal("heartbeats did not progress at all")
	}
	cancel()
}

// ---- F22: maintenance directive lifecycle (real controller) ---------------

func TestMaintenanceDirectiveLifecycle(t *testing.T) {
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	const tok = "lab-op-token"
	srv := httptest.NewServer(api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+tok
	}, "controller"))
	t.Cleanup(srv.Close)
	api.SetMasterAPI(srv.URL)
	anchor := signer.Public().(ed25519.PublicKey)

	var nodeIDBox atomic.Value
	adminOp := func(action string) (int, string) {
		body, _ := json.Marshal(map[string]string{"action": action, "node_id": string(nodeIDBox.Load().(swarm.NodeID))})
		req, _ := http.NewRequest("POST", srv.URL+"/swarm/v1/admin/ops", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, string(b)
	}

	dir := t.TempDir()
	var lastHB atomic.Value // swarm.HeartbeatRequest
	agent := directiveAgent(t, dir, srv.URL, anchor, true, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	nodeIDBox.Store(agent.NodeID())
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	// 1. operator drains the node
	code, body := adminOp("drain")
	if code != 200 || !strings.Contains(body, `"queued":true`) {
		t.Fatalf("drain queue: %d %s", code, body)
	}

	// 2. the directive is delivered in the next heartbeat; the node reports
	// health "draining" HONESTLY from then on (controller-side evidence).
	waitFor(t, 4*time.Second, "agent draining", func() bool { return agent.State() == "draining" })
	waitFor(t, 4*time.Second, "controller sees draining health", func() bool {
		return strings.Contains(membersBody(t, srv.URL, tok), `"health":"draining"`)
	})

	// 3. cold restart: the drain state is DURABLE (maintenance.json) and the
	// honest self-report survives.
	cancel()
	agent2 := directiveAgent(t, dir, srv.URL, anchor, true, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	ctx2, cancel2 := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitFor(t, 4*time.Second, "drain state after restart", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.Health == "draining"
	})
	if agent2.State() != "draining" {
		t.Fatalf("agent state after restart = %q, want draining (durable)", agent2.State())
	}

	// 4. operator resumes; the node returns to enrolled + healthy.
	code, body = adminOp("resume")
	if code != 200 || !strings.Contains(body, `"queued":true`) {
		t.Fatalf("resume queue: %d %s", code, body)
	}
	waitFor(t, 4*time.Second, "agent resumed", func() bool { return agent2.State() == "enrolled" })
	waitFor(t, 4*time.Second, "healthy self-report", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.Health == "healthy"
	})

	// 5. durable audit trail: queued + delivered events for both actions.
	audit, err := os.ReadFile(filepath.Join(ctrlDir, "ops_audit.jsonl"))
	if err != nil {
		t.Fatalf("ops_audit.jsonl: %v", err)
	}
	for _, want := range []string{`"event":"queued"`, `"event":"delivered"`, `"action":"drain"`, `"action":"resume"`} {
		if !strings.Contains(string(audit), want) {
			t.Fatalf("audit incomplete (%s missing): %s", want, audit)
		}
	}
	cancel2()
}

// membersBody fetches the operator members snapshot (raw body).
func membersBody(t *testing.T, ctrlURL, token string) string {
	t.Helper()
	req, _ := http.NewRequest("GET", ctrlURL+"/swarm/v1/members", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b)
}

// ---- F22: refusal without the node's own admin consent ---------------------

func TestDirectiveRefusedWithoutAdminConsent(t *testing.T) {
	srv, fc, signer := newFakeOpsController(t)
	anchor := signer.Public().(ed25519.PublicKey)
	dir := t.TempDir()
	agent := directiveAgent(t, dir, srv.URL, anchor, false, nil) // NO admin authorization recorded
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	// a correctly controller-signed drain directive arrives...
	fc.queueDirective(signDirective(t, signer, swarm.MaintenanceDirective{
		OpID: 1, NodeID: string(agent.NodeID()), Action: "drain", IssuedAt: time.Now().Unix(),
	}))
	// ...and is refused: no drain state, self-report stays healthy, the
	// refusal surfaces as a diagnostic.
	deadline := time.Now().Add(4 * time.Second)
	for {
		if agent.LastErr() != nil && strings.Contains(agent.LastErr().Error(), "admin consent") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("refusal never surfaced (lastErr=%v), but consent was NOT admin-authorized", agent.LastErr())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if agent.State() == "draining" {
		t.Fatal("directive applied WITHOUT the node's own admin-authorized consent")
	}
	if _, err := os.Stat(filepath.Join(dir, "maintenance.json")); err == nil {
		t.Fatal("maintenance state persisted without admin consent — directive must not apply")
	}
	cancel()
}

// ---- F22: foreign signature never applies ----------------------------------

func TestDirectiveVerificationNegative(t *testing.T) {
	srv, fc, signer := newFakeOpsController(t)
	anchor := signer.Public().(ed25519.PublicKey)
	_, foreign, _ := ed25519.GenerateKey(rand.Reader)
	dir := t.TempDir()
	agent := directiveAgent(t, dir, srv.URL, anchor, true, nil) // consent WITH admin auth
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	// the directive envelope is signed by a FOREIGN key (not the pinned
	// controller anchor): verification fails, nothing applies.
	fc.queueDirective(signDirective(t, foreign, swarm.MaintenanceDirective{
		OpID: 1, NodeID: string(agent.NodeID()), Action: "drain", IssuedAt: time.Now().Unix(),
	}))
	deadline := time.Now().Add(4 * time.Second)
	for {
		if agent.LastErr() != nil && strings.Contains(agent.LastErr().Error(), "directive refused") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("foreign-signed directive never refused (lastErr=%v)", agent.LastErr())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if agent.State() == "draining" {
		t.Fatal("foreign-signed directive applied")
	}
	if _, err := os.Stat(filepath.Join(dir, "maintenance.json")); err == nil {
		t.Fatal("maintenance state persisted from a foreign-signed directive")
	}
	cancel()
}

// ---- F22: policy negatives (target, action set, OpID replay) ----------------

func TestDirectivePolicyNegative(t *testing.T) {
	srv, fc, signer := newFakeOpsController(t)
	anchor := signer.Public().(ed25519.PublicKey)
	dir := t.TempDir()
	agent := directiveAgent(t, dir, srv.URL, anchor, true, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })
	nodeID := string(agent.NodeID())

	// (a) directive targeted at ANOTHER node — correctly signed, wrong target.
	fc.queueDirective(signDirective(t, signer, swarm.MaintenanceDirective{
		OpID: 1, NodeID: "n-notthisnode000000", Action: "drain", IssuedAt: time.Now().Unix(),
	}))
	waitForErr(t, agent, "targeted at", 4*time.Second)

	// (b) directive with an action OUTSIDE the closed set.
	fc.queueDirective(signDirective(t, signer, swarm.MaintenanceDirective{
		OpID: 2, NodeID: nodeID, Action: "explode", IssuedAt: time.Now().Unix(),
	}))
	waitForErr(t, agent, "closed set", 4*time.Second)

	// (c) a REAL drain directive (op 3) applies; then the SAME OpID with a
	// flipped action (resume) is a replay — refused; the drain state holds.
	fc.queueDirective(signDirective(t, signer, swarm.MaintenanceDirective{
		OpID: 3, NodeID: nodeID, Action: "drain", IssuedAt: time.Now().Unix(),
	}))
	waitFor(t, 4*time.Second, "drain applied", func() bool { return agent.State() == "draining" })
	fc.queueDirective(signDirective(t, signer, swarm.MaintenanceDirective{
		OpID: 3, NodeID: nodeID, Action: "resume", IssuedAt: time.Now().Unix(),
	}))
	waitForErr(t, agent, "replayed OpID", 4*time.Second)
	if agent.State() != "draining" {
		t.Fatalf("state = %q after replayed OpID with flipped action — the replay must be refused", agent.State())
	}
	cancel()
}

// waitForErr waits until the agent's surfaced diagnostic contains sub.
func waitForErr(t *testing.T, a *swarm.Agent, sub string, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for {
		if err := a.LastErr(); err != nil && strings.Contains(err.Error(), sub) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected refusal containing %q never surfaced (lastErr=%v)", sub, a.LastErr())
		}
		time.Sleep(50 * time.Millisecond)
	}
}
