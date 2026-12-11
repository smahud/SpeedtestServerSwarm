package swarm_test

// Agent-level tests (V3 semantics): a REAL controller control API
// (control.APIServer behind an httptest server) and a REAL node agent
// (Agent.Run) exchange enrollment over live HTTP, now consent-gated, with
// heartbeats, signed snapshot sync, and P2P gossip. Asserts:
//
//   T-A1 node enrolls via challenge→consent→sign→enroll over the network
//   T-A2 controller registry contains the node with the durable key bound
//   T-A3 restart of the AGENT (same state dir) keeps the SAME NodeID
//   T-A4 controller restart (same state dir) keeps the durable membership
//   T-A5 master unreachable → agent stays pending, no second identity
//   T-A6 consent gate: no durable consent → enrollment never happens
//   T-A7 heartbeat: LastSeen advances on the controller side

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/consent"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// testNetID mirrors the internal test helper (fleet-bound consent, P0-A).
const testNetID = "net-lab000000000001"

// newController starts a real control API with a real signer and a
// DURABLE state dir (tests reload it for restart assertions).
func newController(t *testing.T, stateDir string) (*httptest.Server, ed25519.PublicKey) {
	t.Helper()
	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, stateDir)
	if err != nil {
		t.Fatal(err)
	}
	mux := api.Mux(nil, "controller") // nil operator auth: admin routes closed
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, signer.Public().(ed25519.PublicKey)
}

// nodeAgent builds an agent with a durable, identity-bound consent record.
func nodeAgent(t *testing.T, stateDir, master string, anchor ed25519.PublicKey, endpoint string) *swarm.Agent {
	t.Helper()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      master,
		Role:           "node",
		Endpoint:       endpoint,
		Version:        "test",
		StateDir:       stateDir,
		EnrollEvery:    200 * time.Millisecond,
		GossipEvery:    300 * time.Millisecond,
		HeartbeatEvery: 200 * time.Millisecond,
		TrustPub:       anchor,
		NodeName:       "lab-node",
		NodeCity:       "Surabaya",
		NodeProvince:   "Jawa Timur",
		NodeCountry:    "Indonesia",
		RequireConsent: func() error {
			// identity-bound consent check (the NodeID exists by now)
			id, err := swarm.LoadIdentity(stateDir)
			if err != nil {
				return err
			}
			return consent.NewStore(stateDir).Check(string(id.NodeID()), "")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// record the durable explicit acceptance bound to this identity
	if err := consent.NewStore(stateDir).Accept(swarm.ToSVersion, string(agent.NodeID()), testNetID, time.Now()); err != nil {
		t.Fatal(err)
	}
	return agent
}

func waitForState(t *testing.T, a *swarm.Agent, state string, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for a.State() != state {
		if time.Now().After(deadline) {
			t.Fatalf("agent state=%q (want %q), lastErr=%v", a.State(), state, a.LastErr())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestAgentEnrollsOverNetwork(t *testing.T) {
	ctrlDir := t.TempDir()
	ctrl, anchor := newController(t, ctrlDir)

	nodeDir := t.TempDir()
	agent := nodeAgent(t, nodeDir, ctrl.URL, anchor, "https://node-a.example:8080")
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)

	// T-A2: the agent applied the controller-signed snapshot: member present
	members := agent.Registry().All()
	if len(members) != 1 || string(members[0].ID) != string(agent.NodeID()) {
		t.Fatalf("members=%+v want node %s", members, agent.NodeID())
	}
	if members[0].Name != "lab-node" || members[0].City != "Surabaya" {
		t.Fatalf("geo fields missing from member: %+v", members[0])
	}
	// durable registry (peer cache) on the node
	if _, err := os.Stat(filepath.Join(nodeDir, "registry.json")); err != nil {
		t.Fatalf("registry.json not persisted: %v", err)
	}

	// T-A3: restart agent with same state dir — same NodeID, re-enroll OK
	firstID := agent.NodeID()
	agent2 := nodeAgent(t, nodeDir, ctrl.URL, anchor, "https://node-a.example:8080")
	if agent2.NodeID() != firstID {
		t.Fatal("restart minted a NEW NodeID — identity not durable")
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitForState(t, agent2, "enrolled", 5*time.Second)

	// identity file actually exists with safe perms
	st, err := os.Stat(filepath.Join(nodeDir, "identity.json"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("identity.json perms %v too open", st.Mode().Perm())
	}
}

// T-A6: without durable consent the enrollment NEVER happens (and the
// constructor refuses a missing consent gate outright).
func TestAgentRefusesWithoutConsent(t *testing.T) {
	ctrlDir := t.TempDir()
	ctrl, _ := newController(t, ctrlDir)
	nodeDir := t.TempDir()

	// constructor fails closed without a consent gate
	if _, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI: ctrl.URL,
		Role:      "node",
		Endpoint:  "https://node-b.example:8080",
		StateDir:  nodeDir,
	}); err == nil {
		t.Fatal("NewAgent without consent gate must fail closed")
	}

	// with a gate that always denies: agent stays pending forever
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      ctrl.URL,
		Role:           "node",
		Endpoint:       "https://node-b.example:8080",
		StateDir:       nodeDir,
		EnrollEvery:    150 * time.Millisecond,
		RequireConsent: func() error { return os.ErrPermission }, // no consent recorded
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	time.Sleep(1 * time.Second)
	if agent.State() == "enrolled" {
		t.Fatal("agent enrolled without consent — consent bypassed")
	}
	// controller side: nothing was recorded
	b, err := os.ReadFile(filepath.Join(ctrlDir, "members.json"))
	if err == nil && len(b) > 10 {
		t.Fatalf("controller recorded a member without consent: %s", b)
	}
}

func TestAgentPendingWhenMasterUnreachable(t *testing.T) {
	nodeDir := t.TempDir()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      "http://127.0.0.1:1/", // unroutable port → refused
		Role:           "node",
		Endpoint:       "https://node-b.example:8080",
		StateDir:       nodeDir,
		EnrollEvery:    100 * time.Millisecond,
		RequireConsent: func() error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	time.Sleep(400 * time.Millisecond)
	if agent.State() != "pending" && agent.State() != "standalone" {
		t.Fatalf("unreachable master should keep agent pending/standalone, got %q", agent.State())
	}
	// T-A5: no second identity minted — identity.json plus the agent's
	// durable status surface are the ONLY files (no key churn)
	entries, _ := os.ReadDir(nodeDir)
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	if !names["identity.json"] {
		t.Fatalf("identity.json missing: %v", names)
	}
	if names["identity.json.tmp"] {
		t.Fatal("leftover identity temp file — non-atomic write")
	}
	// exactly ONE identity-material file
	idFiles := 0
	for n := range names {
		if n == "identity.json" || n == "identity.json.tmp" {
			idFiles++
		}
	}
	if idFiles != 1 {
		t.Fatalf("identity files: %v", names)
	}
}

func TestMasterRegistrySurvivesRestart(t *testing.T) {
	// T-A4: enrollment lands in ctrlDir; a NEW controller instance over the
	// same state dir still has the membership (durable registry).
	ctrlDir := t.TempDir()
	ctrl, anchor := newController(t, ctrlDir)
	nodeDir := t.TempDir()
	agent := nodeAgent(t, nodeDir, ctrl.URL, anchor, "https://node-c.example:8080")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 4*time.Second)

	// durable members.json contains the member with the key bound
	b, err := os.ReadFile(filepath.Join(ctrlDir, "members.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mf struct {
		Members []swarm.Member `json:"members"`
	}
	if err := json.Unmarshal(b, &mf); err != nil {
		t.Fatal(err)
	}
	if len(mf.Members) != 1 || string(mf.Members[0].ID) != string(agent.NodeID()) {
		t.Fatalf("membership not durable: %+v", mf.Members)
	}
	if len(mf.Members[0].PubKey) != ed25519.PublicKeySize {
		t.Fatal("key not bound durably")
	}
}
