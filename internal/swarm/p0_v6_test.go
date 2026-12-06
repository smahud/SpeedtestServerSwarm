package swarm_test

// V6 END-TO-END regression tests (real heartbeats over real HTTP):
//   - F28: directive stays pending until the signed AppliedOp ack; the ack
//     survives a cold restart and retires the directive ("applied" audit).
//   - F22 remainder: restart directive fires the wired supervisor (or is
//     refused without one); repair writes the bounded report.
//   - F29: honest selfHealth via the REAL native readiness hook.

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
	"sync/atomic"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/consent"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// v6Lab spins a real controller (signed, durable state) with the operator
// token and returns its URL + anchor.
func v6Lab(t *testing.T) (string, *control.APIServer, ed25519.PublicKey, string, string) {
	t.Helper()
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	const tok = "v6-op-token"
	srv := httptest.NewServer(api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+tok
	}, "controller"))
	t.Cleanup(srv.Close)
	api.SetMasterAPI(srv.URL)
	return srv.URL, api, signer.Public().(ed25519.PublicKey), tok, ctrlDir
}

func v6AdminOp(t *testing.T, ctrlURL, tok, action, nodeID string) (int, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"action": action, "node_id": nodeID})
	req, _ := http.NewRequest("POST", ctrlURL+"/swarm/v1/admin/ops", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, string(b)
}

// v6Agent builds an agent with the V6 hooks (native readiness, restart
// supervisor) against a live controller.
func v6Agent(t *testing.T, dir, master string, anchor ed25519.PublicKey, native func() bool, restart func(), onHB func(swarm.HeartbeatRequest)) *swarm.Agent {
	t.Helper()
	store := consent.NewStore(dir)
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      master,
		Role:           "node",
		Endpoint:       "https://v6-e2e.example:8080",
		Version:        "v6-e2e",
		StateDir:       dir,
		EnrollEvery:    150 * time.Millisecond,
		GossipEvery:    400 * time.Millisecond,
		HeartbeatEvery: 100 * time.Millisecond,
		TrustPub:       anchor,
		NodeName:       "v6-e2e-node",
		OnHeartbeat:    onHB,
		NativeHealthy:  native,
		SelfRestart:    restart,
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
			if rec == nil || !rec.AdminAuthorized {
				return fmt.Errorf("admin consent: not recorded")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := consent.NewStore(dir).Accept(swarm.ToSVersion, string(agent.NodeID()), true, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	return agent
}

// TestV6DirectivePendingUntilAckAcrossRestart — the F28 headline: the
// controller keeps the directive pending until the node's SIGNED ack; the
// ack rides the first heartbeat after a cold restart; the audit records
// queued → delivered → applied; a replayed directive can never re-apply.
func TestV6DirectivePendingUntilAckAcrossRestart(t *testing.T) {
	ctrlURL, api, anchor, tok, ctrlDir := v6Lab(t)
	dir := t.TempDir()
	var lastHB atomic.Value
	agent := v6Agent(t, dir, ctrlURL, anchor, func() bool { return true }, nil, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	code, body := v6AdminOp(t, ctrlURL, tok, "drain", string(agent.NodeID()))
	if code != 200 || !strings.Contains(body, `"queued":true`) {
		t.Fatalf("drain queue: %d %s", code, body)
	}
	waitFor(t, 4*time.Second, "agent draining", func() bool { return agent.State() == "draining" })

	// the ack arrives in a signed heartbeat
	waitFor(t, 4*time.Second, "ack observed", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.AppliedOp >= 1
	})
	// controller retired the directive after the ack
	waitFor(t, 4*time.Second, "applied audit event", func() bool {
		audit, err := os.ReadFile(filepath.Join(ctrlDir, "ops_audit.jsonl"))
		return err == nil && strings.Contains(string(audit), `"event":"applied"`)
	})

	// COLD RESTART of the node: the durable ack high-water survives; the
	// node continues reporting it (idempotent) and stays draining.
	cancel()
	agent2 := v6Agent(t, dir, ctrlURL, anchor, func() bool { return true }, nil, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	ctx2, cancel2 := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitFor(t, 4*time.Second, "restarted agent draining", func() bool { return agent2.State() == "draining" })
	waitFor(t, 4*time.Second, "ack survives restart", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.AppliedOp >= 1
	})

	// the controller does NOT re-deliver the acked directive (ops.json has
	// no pending entry for this node)
	opsB, err := os.ReadFile(filepath.Join(ctrlDir, "ops.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(opsB), string(agent.NodeID())) {
		t.Fatalf("acked directive still pending after restart-ack: %s", opsB)
	}
	_ = api
}

// TestV6RestartDirectiveEndToEnd: the restart directive is applied
// durably (ack) and the wired supervisor hook fires — with no supervisor
// wired it is refused (that path is pinned in v6_internal_test via a
// direct call; here the REAL delivery path is proven).
func TestV6RestartDirectiveEndToEnd(t *testing.T) {
	ctrlURL, _, anchor, tok, _ := v6Lab(t)
	dir := t.TempDir()
	var fired atomic.Bool
	agent := v6Agent(t, dir, ctrlURL, anchor, func() bool { return true }, func() { fired.Store(true) }, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	code, body := v6AdminOp(t, ctrlURL, tok, "restart", string(agent.NodeID()))
	if code != 200 || !strings.Contains(body, `"queued":true`) {
		t.Fatalf("restart queue: %d %s", code, body)
	}
	waitFor(t, 8*time.Second, "restart supervisor fired", func() bool { return fired.Load() })
	// the directive was still ACKED before the restart (durable application)
	waitFor(t, 4*time.Second, "restart acked", func() bool {
		b, err := os.ReadFile(filepath.Join(dir, "maintenance.json"))
		return err == nil && strings.Contains(string(b), `"applied_op":`)
	})
}

// TestV6RepairDirectiveEndToEnd: repair runs the bounded checks, writes
// maintenance_report.json and acks.
func TestV6RepairDirectiveEndToEnd(t *testing.T) {
	ctrlURL, _, anchor, tok, _ := v6Lab(t)
	dir := t.TempDir()
	agent := v6Agent(t, dir, ctrlURL, anchor, func() bool { return true }, nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	code, body := v6AdminOp(t, ctrlURL, tok, "repair", string(agent.NodeID()))
	if code != 200 || !strings.Contains(body, `"queued":true`) {
		t.Fatalf("repair queue: %d %s", code, body)
	}
	waitFor(t, 6*time.Second, "repair report", func() bool {
		_, err := os.Stat(filepath.Join(dir, "maintenance_report.json"))
		return err == nil
	})
	b, err := os.ReadFile(filepath.Join(dir, "maintenance_report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"native_healthy":true`) {
		t.Fatalf("repair report missing native health: %s", b)
	}
}

// TestV6SelfHealthHonestNativeSignal: over REAL heartbeats, an enrolled
// node whose native plane goes down reports degraded and recovers to
// healthy when it returns (the controller-side member health mirrors it).
func TestV6SelfHealthHonestNativeSignal(t *testing.T) {
	ctrlURL, _, anchor, tok, _ := v6Lab(t)
	dir := t.TempDir()
	var lastHB atomic.Value
	nativeUp := atomic.Bool{}
	nativeUp.Store(true)
	agent := v6Agent(t, dir, ctrlURL, anchor, func() bool { return nativeUp.Load() }, nil, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 3*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })
	waitFor(t, 5*time.Second, "healthy while native up", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.Health == "healthy"
	})
	nativeUp.Store(false)
	waitFor(t, 5*time.Second, "degraded when native down", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.Health == "degraded"
	})
	nativeUp.Store(true)
	waitFor(t, 5*time.Second, "healthy when native returns", func() bool {
		hb, ok := lastHB.Load().(swarm.HeartbeatRequest)
		return ok && hb.Health == "healthy"
	})
	_ = tok
}
