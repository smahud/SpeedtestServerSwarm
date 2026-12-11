package swarm_test

// V4 Phase-A P0 regression tests (audit F15/F16/F18 — pinned at
// docs/context/ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md):
//
//   F15  gossip cessation during controller outage — the original loop
//        stopped every peer exchange the moment three heartbeat failures
//        moved the agent to "pending" (enroll-and-sleep only, gossip
//        gated to the enrolled state). Here a REAL agent keeps gossiping
//        with its durable peer set while pending, and keeps doing so
//        across a cold restart with the controller still dead (the
//        durable peer cache feeds the exchanges).
//
//   F16  static controller locator — the original agent only ever talked
//        to the configured STS_MASTER_API, so a moved controller (old URL
//        dead) stranded every node even though peers gossiped the new
//        signed MasterAPI. Here the agent learns the new locator from a
//        VERIFIED peer snapshot, re-enrolls against it, survives a cold
//        restart from the durable locator file with a STALE configured
//        seed, and a FORGED locator from an untrusted key is never
//        adopted (no traffic ever reaches the evil URL, no forged member
//        is applied, nothing forged is persisted).
//
//   F18  heartbeat sequence durability — the agent's request sequence is
//        persisted before each signed request, so a restarting node
//        continues above its pre-restart traffic (the controller-side
//        durable high-water is covered by internal/control
//        heartbeat_replay_test.go; together they close the replay window).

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

// newControllerOpen starts a real controller whose operator routes are
// open in-test (the signed members snapshot is read directly).
func newControllerOpen(t *testing.T, stateDir string) (*httptest.Server, *control.APIServer, ed25519.PublicKey) {
	t.Helper()
	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, stateDir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(api.Mux(func(*http.Request) bool { return true }, "controller"))
	t.Cleanup(srv.Close)
	api.SetMasterAPI(srv.URL)
	return srv, api, signer.Public().(ed25519.PublicKey)
}

// enrollHandNode enrolls a synthetic member (test-held key) at the
// controller so its endpoint appears in the signed snapshot the agent
// gossips with.
func enrollHandNode(t *testing.T, ctrlURL, endpoint string) string {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := string(swarm.IDFromKey(pub))
	resp, err := http.Get(ctrlURL + "/swarm/v1/challenge?node=" + id)
	if err != nil {
		t.Fatal(err)
	}
	nonceB, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	en := control.Enrollment{
		NodeID:         id,
		PubKey:         pub,
		Endpoint:       endpoint,
		Role:           "node",
		ConsentVersion: swarm.ToSVersion,
		TermsAccepted:  true,
		EncPub:         extTestEncPub,
		ChallengeNonce: strings.TrimSpace(string(nonceB)),
	}
	en.ChallengeSig = ed25519.Sign(priv, []byte(en.Binder()))
	b, _ := json.Marshal(en)
	r2, err := http.Post(ctrlURL+"/swarm/v1/enroll", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(r2.Body)
	r2.Body.Close()
	if !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("hand enroll failed: %s", body)
	}
	return id
}

// gossipPeer is a counting stand-in peer: it answers /swarm/v1/gossip
// with a configurable GossipState (optionally carrying a snapshot).
func gossipPeer(t *testing.T, reply func() *swarm.GossipState) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swarm/v1/gossip" {
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reply())
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

// agentWithHook builds a consent-gated agent (nodeAgent shape from
// agent_test.go) with a heartbeat observer and fast lab cadences.
func agentWithHook(t *testing.T, dir, master string, anchor ed25519.PublicKey, endpoint string, onHB func(swarm.HeartbeatRequest)) *swarm.Agent {
	t.Helper()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      master,
		Role:           "node",
		Endpoint:       endpoint,
		Version:        "v4-test",
		StateDir:       dir,
		EnrollEvery:    150 * time.Millisecond,
		GossipEvery:    400 * time.Millisecond,
		HeartbeatEvery: 150 * time.Millisecond,
		TrustPub:       anchor,
		NodeName:       "v4-node",
		OnHeartbeat:    onHB,
		RequireConsent: func() error {
			id, err := swarm.LoadIdentity(dir)
			if err != nil {
				return err
			}
			return consent.NewStore(dir).Check(string(id.NodeID()), "")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := consent.NewStore(dir).Accept(swarm.ToSVersion, string(agent.NodeID()), testNetID, time.Now()); err != nil {
		t.Fatal(err)
	}
	return agent
}

func waitHitsGrow(t *testing.T, hits *atomic.Int32, base int32, window time.Duration) {
	t.Helper()
	deadline := time.Now().Add(window)
	for hits.Load() <= base && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
}

// membersDoc fetches and verifies the controller-signed members snapshot.
func membersDoc(t *testing.T, ctrlURL string) swarm.SnapshotDoc {
	t.Helper()
	resp, err := http.Get(ctrlURL + "/swarm/v1/members")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	var env swarm.Signed
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("members not a Signed envelope: %v", err)
	}
	var doc swarm.SnapshotDoc
	if err := json.Unmarshal(env.Payload, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func memberOf(doc swarm.SnapshotDoc, id swarm.NodeID) (swarm.Member, bool) {
	for _, m := range doc.Members {
		if m.ID == id {
			return m, true
		}
	}
	return swarm.Member{}, false
}

// ---- F15: gossip must not stop when the controller dies ----

func TestGossipContinuesDuringControllerOutage(t *testing.T) {
	ctrlDir := t.TempDir()
	ctrl, _, anchor := newControllerOpen(t, ctrlDir)

	// a known member whose endpoint is a counting fake peer
	peer, hits := gossipPeer(t, func() *swarm.GossipState {
		return &swarm.GossipState{From: "n-fakepeer", SeenAt: time.Now().Unix()}
	})
	enrollHandNode(t, ctrl.URL, peer.URL)

	nodeDir := t.TempDir()
	agent := agentWithHook(t, nodeDir, ctrl.URL, anchor, "https://outage-node.example:8080", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)

	// the controller dies (VPS-0 outage): three heartbeat failures move the
	// agent to pending — peer gossip must NOT stop (F15).
	ctrl.Close()
	waitForState(t, agent, "pending", 5*time.Second)
	base := hits.Load()
	waitHitsGrow(t, hits, base, 4*time.Second)
	if hits.Load() == base {
		t.Fatalf("F15 regression: peer gossip ceased during controller outage (pending state) — hits stayed %d", base)
	}

	// cold restart with the controller STILL dead: the durable peer cache
	// keeps feeding gossip (long-offline recovery substrate, F15).
	cancel()
	agent2 := agentWithHook(t, nodeDir, ctrl.URL, anchor, "https://outage-node.example:8080", nil)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitForState(t, agent2, "pending", 5*time.Second)
	base2 := hits.Load()
	waitHitsGrow(t, hits, base2, 4*time.Second)
	if hits.Load() == base2 {
		t.Fatalf("F15 regression: no gossip after cold restart with durable peer cache — hits stayed %d", base2)
	}
}

// ---- F16: controller migration learned through verified peer gossip ----

func TestControllerMigrationViaPeerGossip(t *testing.T) {
	ctrlDir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	openAuth := func(*http.Request) bool { return true }
	apiA, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	srvA := httptest.NewServer(apiA.Mux(openAuth, "controller"))
	t.Cleanup(srvA.Close)
	apiA.SetMasterAPI(srvA.URL)
	anchor := signer.Public().(ed25519.PublicKey)

	// the "rescuer" peer serves the members snapshot of whatever controller
	// URL is currently live (empty state until B exists).
	var bURL atomic.Value
	peer, _ := gossipPeer(t, func() *swarm.GossipState {
		u, _ := bURL.Load().(string)
		if u == "" {
			return &swarm.GossipState{From: "n-rescuer", SeenAt: time.Now().Unix()}
		}
		resp, err := http.Get(u + "/swarm/v1/members")
		if err != nil {
			return &swarm.GossipState{From: "n-rescuer", SeenAt: time.Now().Unix()}
		}
		envB, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		var env swarm.Signed
		if json.Unmarshal(envB, &env) != nil || len(env.Payload) == 0 {
			return &swarm.GossipState{From: "n-rescuer", SeenAt: time.Now().Unix()}
		}
		return &swarm.GossipState{From: "n-rescuer", SeenAt: time.Now().Unix(), Snapshot: &env}
	})
	enrollHandNode(t, srvA.URL, peer.URL) // the rescuer is a known member

	nodeDir := t.TempDir()
	agent := agentWithHook(t, nodeDir, srvA.URL, anchor, "https://migrating-node.example:8080", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)

	// ---- the controller MIGRATES: the old URL dies, the same signer +
	// durable registry come back at a NEW URL.
	srvA.Close()
	apiB, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	srvB := httptest.NewServer(apiB.Mux(openAuth, "controller"))
	t.Cleanup(srvB.Close)
	apiB.SetMasterAPI(srvB.URL)
	bURL.Store(srvB.URL)
	// bump B's revision past everything the agent saw at A, so B's fresh
	// snapshot is strictly newer (revision-monotonic adoption, F16)
	enrollHandNode(t, srvB.URL, "https://sentinel.example:8080")

	// the agent self-heals: pending → gossip learns URL_B → re-enroll there
	waitForState(t, agent, "enrolled", 8*time.Second)
	time.Sleep(400 * time.Millisecond) // at least one heartbeat tick at B
	docB := membersDoc(t, srvB.URL)
	m, ok := memberOf(docB, agent.NodeID())
	if !ok {
		t.Fatalf("agent not present at migrated controller: %+v", docB.Members)
	}
	if time.Since(m.LastSeen) > 3*time.Second {
		t.Fatalf("agent not heartbeating at migrated controller (LastSeen %v)", m.LastSeen)
	}

	// ---- cold restart with a STALE configured seed (the dead URL_A):
	// the durable locator file restores URL_B (F16 last-known-good).
	cancel()
	agent2 := agentWithHook(t, nodeDir, srvA.URL, anchor, "https://migrating-node.example:8080", nil)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitForState(t, agent2, "enrolled", 8*time.Second)
	time.Sleep(400 * time.Millisecond)
	docB2 := membersDoc(t, srvB.URL)
	m2, ok := memberOf(docB2, agent2.NodeID())
	if !ok {
		t.Fatalf("restarted agent not present at migrated controller: %+v", docB2.Members)
	}
	if time.Since(m2.LastSeen) > 3*time.Second {
		t.Fatalf("restarted agent not heartbeating at migrated controller (LastSeen %v)", m2.LastSeen)
	}
	// the durable locator file records the VERIFIED migrated locator
	b, err := os.ReadFile(filepath.Join(nodeDir, "master_locator.json"))
	if err != nil {
		t.Fatalf("master_locator.json missing: %v", err)
	}
	if !strings.Contains(string(b), srvB.URL) {
		t.Fatalf("master_locator.json does not hold the migrated URL: %s", b)
	}
}

// ---- F16 negative: a FORGED locator is never adopted ----

func TestForgedLocatorNeverAdopted(t *testing.T) {
	ctrlDir := t.TempDir()
	ctrl, _, anchor := newControllerOpen(t, ctrlDir)

	// an EVIL controller URL that must never receive traffic
	var evilHits atomic.Int32
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
		fmt.Fprint(w, "evil")
	}))
	t.Cleanup(evil.Close)

	// a peer that pushes snapshots "signed" by a FOREIGN key claiming the
	// controller moved to the evil URL at an absurd revision
	_, evilPriv, _ := ed25519.GenerateKey(rand.Reader)
	doc := swarm.SnapshotDoc{
		NetworkID: "net-fake",
		Revision:  999999,
		MasterAPI: evil.URL,
		IssuedAt:  time.Now().Unix(),
		Members: []swarm.Member{{
			ID: "n-forgedmember", Endpoint: evil.URL, Role: "node",
			Epoch: 1, LastSeen: time.Now(), Health: "healthy",
		}},
	}
	payload, _ := json.Marshal(doc)
	fakeEnv := swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(evilPriv, payload)}
	peer, hits := gossipPeer(t, func() *swarm.GossipState {
		return &swarm.GossipState{From: "n-evilpeer", SeenAt: time.Now().Unix(), Snapshot: &fakeEnv}
	})
	enrollHandNode(t, ctrl.URL, peer.URL)

	nodeDir := t.TempDir()
	agent := agentWithHook(t, nodeDir, ctrl.URL, anchor, "https://forged-locator.example:8080", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)

	// the controller dies; the ONLY peer pushes the forged locator
	ctrl.Close()
	waitForState(t, agent, "pending", 5*time.Second)
	waitHitsGrow(t, hits, 0, 3*time.Second)
	if hits.Load() == 0 {
		t.Fatal("peer never contacted — test setup broken")
	}
	time.Sleep(600 * time.Millisecond) // several forged exchanges processed

	// nothing forged was adopted: no traffic to the evil URL, no enrollment
	// through it, nothing forged persisted or applied
	if evilHits.Load() != 0 {
		t.Fatalf("forged locator was adopted: %d requests reached the evil URL", evilHits.Load())
	}
	if agent.State() == "enrolled" {
		t.Fatal("agent enrolled through a forged locator")
	}
	if _, ok := agent.Registry().Get("n-forgedmember"); ok {
		t.Fatal("forged member record applied from an unverified envelope")
	}
	if b, err := os.ReadFile(filepath.Join(nodeDir, "master_locator.json")); err == nil {
		if strings.Contains(string(b), evil.URL) {
			t.Fatalf("forged locator persisted: %s", b)
		}
	}
}

// ---- F18: the agent's sequence must be durable across restart ----

func TestHeartbeatSeqDurableAcrossRestart(t *testing.T) {
	ctrlDir := t.TempDir()
	ctrl, _, anchor := newControllerOpen(t, ctrlDir)
	nodeDir := t.TempDir()

	var maxSeq atomic.Int64
	agent := agentWithHook(t, nodeDir, ctrl.URL, anchor, "https://seq-node.example:8080", func(hb swarm.HeartbeatRequest) {
		if hb.Seq > maxSeq.Load() {
			maxSeq.Store(hb.Seq)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)

	// several successful heartbeats advance the durable counter
	deadline := time.Now().Add(5 * time.Second)
	for maxSeq.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if maxSeq.Load() < 3 {
		t.Fatalf("not enough heartbeats observed: %d", maxSeq.Load())
	}
	cancel()

	// QUIESCE: wait until the durable counter stops moving — the cancelled
	// agent's in-flight heartbeat/sync can still allocate one more sequence
	// and fire its hook AFTER cancel() (the hook fires before the send, and
	// the goroutine only observes ctx cancellation at its next tick). A
	// restart before quiescence races the late allocation and can make the
	// restarted agent's first sequence EQUAL the late pre-restart one (the
	// file, not the observed hook, is the durable authority — no actual
	// replay window exists; the controller high-water still rejects any
	// duplicate). Quiescence removes the race deterministically.
	seqFile := filepath.Join(nodeDir, "agent_seq.json")
	readSeq := func() int64 {
		b, err := os.ReadFile(seqFile)
		if err != nil {
			return -1
		}
		var v struct {
			Seq int64 `json:"seq"`
		}
		if json.Unmarshal(b, &v) != nil {
			return -1
		}
		return v.Seq
	}
	var pre int64
	qDeadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(qDeadline) {
		a := readSeq()
		time.Sleep(250 * time.Millisecond)
		b := readSeq()
		if a >= 3 && a == b { // stable across two reads
			pre = a
			break
		}
	}
	if pre < 3 {
		t.Fatalf("durable sequence did not quiesce: %d", pre)
	}

	// RESTART with the same state dir: the next sequence must continue
	// ABOVE the pre-restart durable high-water (F18 — no replay window).
	var firstSeq atomic.Int64
	agent2 := agentWithHook(t, nodeDir, ctrl.URL, anchor, "https://seq-node.example:8080", func(hb swarm.HeartbeatRequest) {
		firstSeq.CompareAndSwap(0, hb.Seq)
	})
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitForState(t, agent2, "enrolled", 5*time.Second)
	deadline = time.Now().Add(5 * time.Second)
	for firstSeq.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if firstSeq.Load() == 0 {
		t.Fatal("no heartbeat after restart")
	}
	if firstSeq.Load() <= pre {
		t.Fatalf("sequence regressed across restart: durable pre=%d post=%d", pre, firstSeq.Load())
	}
	// the durable sequence file matches the counter
	b, err := os.ReadFile(filepath.Join(nodeDir, "agent_seq.json"))
	if err != nil {
		t.Fatalf("agent_seq.json missing: %v", err)
	}
	var sf struct {
		Seq int64 `json:"seq"`
	}
	if err := json.Unmarshal(b, &sf); err != nil {
		t.Fatalf("agent_seq.json corrupt: %v", err)
	}
	if sf.Seq < firstSeq.Load() {
		t.Fatalf("agent_seq.json behind the sent sequence: file=%d sent=%d", sf.Seq, firstSeq.Load())
	}
}
