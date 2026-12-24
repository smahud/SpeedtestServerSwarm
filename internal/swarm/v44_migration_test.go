package swarm_test

// V44 fleet-migration regression (operator mandate 2026-12-25, Test G):
// replicate the LIVE control-plane split-brain found on the fleet
// (V42/V43) and prove the designed recovery end-to-end with real
// controller, real agent and a mock Guest worker:
//
//   1. a node enrolls at controller URL A (the stale legacy locator) with
//      the approved Guest list learned from the signed snapshot — exactly
//      the live nodes' master_locator.json state;
//   2. the Controller moves to URL B (the canonical VPS-0 locator — same
//      signer, same NetworkID, same durable state) and force-announces B;
//      the announcement publishes the fresh signed discovery to the Guest;
//   3. URL A dies and the node's configured SEED still points at A
//      (no per-node .env edit — the operator mandate forbids manual edits);
//      the controller's direct push also cannot reach the node (dead
//      registered endpoint) so the GUEST path is the only trusted path;
//   4. the node's retry loop MUST self-migrate: fetch the Guest document,
//      verify signature/NetworkID/freshness, enroll at B, persist the new
//      locator durably — no restart, no manual intervention;
//   5. NetworkID, signer anchor and node identity are unchanged.
//
// This is the exact live-fleet condition (VPS-1/VPS-2 pending against a
// dead legacy domain) and the exact recovery the V44 correction enables.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestV44LegacyLocatorFleetMigrationViaGuest(t *testing.T) {
	ctrlDir := t.TempDir()
	srvA, apiA, anchor := v7bController(t, ctrlDir)

	// approved Guest worker (real contract surface: /publish + /discovery)
	guest := &mockGuest{}
	guestSrv := httptest.NewServer(guest.handler())
	t.Cleanup(guestSrv.Close)
	apiA.SetGuestLocators([]string{guestSrv.URL})

	// the node enrolls at A with a DEAD registered endpoint (the direct
	// push path cannot reach it; recovery must run through the Guest).
	nodeDir := t.TempDir()
	agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v44-migration:8080")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitForState(t, agent, "enrolled", 5*time.Second)
	networkIDBefore := agentNetworkID(t, agent)
	locatorBefore := apiA.DiscoveryStatus()

	// the node learned + persisted the approved guest list (live-fleet state)
	deadline := time.Now().Add(5 * time.Second)
	for len(agent.GuestLocators()) == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if gl := agent.GuestLocators(); len(gl) != 1 || gl[0] != guestSrv.URL {
		t.Fatalf("approved guest list not learned from the signed snapshot: %v", gl)
	}

	// ---- the Controller relocates to URL B (same signer + durable state)
	srvA.Close()
	apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
	t.Cleanup(srvB.Close)
	apiB.SetGuestLocators([]string{guestSrv.URL})
	apiB.SetMasterAPI(srvB.URL)
	res := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
	if !res.OK {
		t.Fatalf("canonical re-announce failed: %+v", res)
	}
	if res.LocatorRev <= locatorBefore.LocatorRev {
		t.Fatalf("re-announce did not advance the locator revision: %d -> %d", locatorBefore.LocatorRev, res.LocatorRev)
	}
	if res.GuestsPushed != 1 {
		t.Fatalf("re-announce did not publish to the approved guest: %+v", res)
	}

	// ---- the node self-migrates through the Guest path (no restart, no
	// manual edit; seed still points at the now-dead A)
	migDur := waitForLocator(t, agent, res.LocatorRev, srvB.URL, 20*time.Second)
	waitForState(t, agent, "enrolled", 20*time.Second)

	// identity invariants across the migration
	if id := agentNetworkID(t, agent); id != networkIDBefore {
		t.Fatalf("agent network identity changed across migration: %q -> %q", networkIDBefore, id)
	}
	if m, r, _ := agent.LocatorState(); m != srvB.URL || r != res.LocatorRev {
		t.Fatalf("applied locator not the canonical announcement: (%q, rev %d) want (%q, rev %d)", m, r, srvB.URL, res.LocatorRev)
	}

	// durable migration: master_locator.json now carries the canonical locator
	b, err := os.ReadFile(filepath.Join(nodeDir, "master_locator.json"))
	if err != nil {
		t.Fatal(err)
	}
	var loc struct {
		MasterAPI  string   `json:"master_api"`
		LocatorRev int64    `json:"locator_rev"`
		Guests     []string `json:"guest_locators"`
	}
	if err := json.Unmarshal(b, &loc); err != nil {
		t.Fatal(err)
	}
	if loc.MasterAPI != srvB.URL || loc.LocatorRev != res.LocatorRev {
		t.Fatalf("durable master_locator.json not migrated: %+v", loc)
	}
	if len(loc.Guests) != 1 || loc.Guests[0] != guestSrv.URL {
		t.Fatalf("durable guest list lost on migration: %+v", loc)
	}

	// the node heartbeats at B (proof-by-interaction completed)
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		st := apiB.DiscoveryStatus()
		if st.Acked >= 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if st := apiB.DiscoveryStatus(); st.Acked < 1 {
		t.Fatalf("node never acked the canonical announcement: %+v", st)
	}
	t.Logf("V44 fleet migration: node self-migrated to the canonical locator in %v via the Guest path (locator rev %d -> %d, seed still the dead legacy URL)",
		migDur, locatorBefore.LocatorRev, res.LocatorRev)
}

// agentNetworkID reads the agent's durable identity's swarm view of the
// NetworkID (from the gossiper — set when a verified snapshot was applied).
func agentNetworkID(t *testing.T, a *swarm.Agent) string {
	t.Helper()
	// the NetworkID is visible through the anchor-verified snapshot state;
	// use the agent's own identity file + registry instead of a wire call.
	return a.Gossiper().NetworkID()
}
