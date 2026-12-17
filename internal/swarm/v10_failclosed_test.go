package swarm_test

// V10 fail-closed regression matrix: a PEER-sourced snapshot must NEVER be
// applied when the node has no pinned controller trust anchor (STS_TRUST_PUB
// unset / bootstrap off), while the MASTER-DIRECT channel (enroll/heartbeat/
// sync responses over the operator-configured locator) remains the one
// sanctioned anchor-less apply path for hand-configured nodes.
//
//   1. Agent.ApplyInbound (the inbound POST /swarm/v1/gossip apply) refuses
//      without an anchor — even a structurally valid envelope.
//   2. control.NodeMux's gossiper-only path (legacy/lab surface + main's
//      agent-less fallback mux) answers 403 and applies nothing.
//   3. Gossiper.Apply (peer GossipState) applies nothing without an anchor.
//   4. Master-direct enrollment still applies the controller snapshot with
//      no anchor (documented pre-V10 behavior — regression-guarded here so
//      the fail-closed fix cannot overreach into the sanctioned path).
//
// Pre-fix behavior: all three peer ingress points fell through
// Gossiper.ApplyEnvelope's "verify only when an anchor exists" branch and
// merged the UNVERIFIED peer snapshot into the registry — which, with
// STS_DISTRIBUTOR_FROM_SWARM=1, steered relay backends with attacker-chosen
// addresses.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// v10Env builds a snapshot envelope carrying an arbitrary member, signed by
// an arbitrary key: the nil-anchor refusal is UNCONDITIONAL (it happens
// before any signature verification), so signature validity must not matter.
func v10Env(t *testing.T, network string, rev int64) *swarm.Signed {
	t.Helper()
	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	doc := swarm.SnapshotDoc{
		NetworkID: network,
		Revision:  rev,
		MasterAPI: "http://v10-evil-controller:8080",
		IssuedAt:  time.Now().Unix(),
		Members: []swarm.Member{{
			ID: "n-evil", Endpoint: "http://v10-evil-node:8080", Role: "node",
			Epoch: 99, LastSeen: time.Now(), Health: "healthy",
		}},
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return &swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(signer, payload)}
}

// 1 + 4: the anchor-less agent — master-direct enrollment applies the
// controller snapshot (sanctioned), a peer-sourced ApplyInbound is refused
// and the verified gossip state is left untouched.
func TestV10AnchorlessAgentRefusesPeerSnapshots(t *testing.T) {
	ctrlDir := t.TempDir()
	srvA, apiA, _ := v7bController(t, ctrlDir)
	nodeDir := t.TempDir()

	agent := v7bAgent(t, nodeDir, srvA.URL, nil, "http://placeholder-v10:8080")
	// exactly cmd/speedtestserver/main.go's anchor-less wiring: mux with a
	// nil anchor + the agent's ApplyInbound
	srv := httptest.NewServer(control.NodeMuxApplier(agent.Gossiper(), nil, agent.ApplyInbound, nil, nil))
	t.Cleanup(srv.Close)
	agent.SetEndpoint(srv.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 10*time.Second)

	// the master-direct apply happened without an anchor (sanctioned path)
	if agent.Gossiper().EnvelopeRevision() == 0 {
		t.Fatal("master-direct snapshot was not applied during enrollment")
	}
	envBefore := agent.Gossiper().Envelope()
	revBefore := agent.Gossiper().EnvelopeRevision()

	// peer-sourced envelope: refused, verified state unchanged
	err := agent.ApplyInbound(v10Env(t, apiA.NetworkID(), revBefore+1000))
	if err == nil {
		t.Fatal("anchor-less agent accepted a PEER-sourced snapshot via ApplyInbound")
	}
	if agent.Gossiper().Envelope() != envBefore || agent.Gossiper().EnvelopeRevision() != revBefore {
		t.Fatal("verified gossip state changed on a refused inbound envelope")
	}
}

// 2: the gossiper-only mux (legacy/lab surface, agent-less fallback in main)
// must refuse a peer snapshot with 403 when no anchor is configured, while
// still serving health and its own state.
func TestV10NodeMuxNilAnchorRefusesSnapshot(t *testing.T) {
	gos := swarm.NewGossiper("", swarm.NewRegistry())
	srv := httptest.NewServer(control.NodeMux(gos, nil))
	t.Cleanup(srv.Close)

	// health still served
	resp, err := http.Get(srv.URL + "/swarm/v1/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health probe: err=%v status=%v", err, resp)
	}
	resp.Body.Close()

	body, err := json.Marshal(swarm.GossipState{From: "n-peer", SeenAt: time.Now().Unix(), Snapshot: v10Env(t, "net-any", 1)})
	if err != nil {
		t.Fatal(err)
	}
	resp, err = http.Post(srv.URL+"/swarm/v1/gossip", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("nil-anchor mux: want 403, got %d", resp.StatusCode)
	}
	if gos.Envelope() != nil || gos.EnvelopeRevision() != 0 {
		t.Fatal("nil-anchor mux applied a peer snapshot")
	}
}

// 3: Gossiper.Apply with a nil anchor applies nothing.
func TestV10GossiperApplyNilAnchorAppliesNothing(t *testing.T) {
	g := swarm.NewGossiper("", swarm.NewRegistry())
	gs := &swarm.GossipState{From: "n-peer", SeenAt: time.Now().Unix(), Snapshot: v10Env(t, "net-any", 1)}
	if n := g.Apply(gs, nil); n != 0 {
		t.Fatalf("Gossiper.Apply applied %d records without an anchor", n)
	}
	if g.Envelope() != nil {
		t.Fatal("gossip state holds an envelope applied without an anchor")
	}
}
