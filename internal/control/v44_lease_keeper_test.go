package control

// V44 (2026-12-25) announcement lease-keeper tests. The V7b design gives a
// signed announcement a bounded lease (7d) but nothing ever refreshed it: after
// seven days with no operator action, consumers (agent adoption, guest
// consumer policy) refuse the announcement and the recovery paths rot even
// while the controller is healthy. The keeper re-announces the SAME locator
// through the full honest path (preflight, persist, sign, push, publish) when
// the remaining lease drops below the margin.
//
// Covered:
//   1. no renewal while the lease is healthy
//   2. renewal when the lease is at/after expiry (same URL, revision+1,
//      fresh lease, audit entry)
//   3. renewal failure on a dead endpoint is fail-visible (state unchanged)
//   4. the keeper loop renews automatically on its tick

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func v44Controller(t *testing.T) (*httptest.Server, *APIServer) {
	t.Helper()
	signer, err := swarm.LoadOrCreateSigningKey(filepath.Join(t.TempDir(), "controller_signer.json"))
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(api.Mux(func(*http.Request) bool { return true }, "controller"))
	t.Cleanup(srv.Close)
	api.SetMasterAPI(srv.URL)
	return srv, api
}

// v44Announce announces the controller's own URL and returns the result.
func v44Announce(t *testing.T, srv *httptest.Server, api *APIServer) AnnounceResult {
	t.Helper()
	res := api.AnnounceLocator(context.Background(), AnnounceRequest{MasterAPI: srv.URL})
	if !res.OK {
		t.Fatalf("announce failed: %+v", res)
	}
	return res
}

func TestV44LeaseKeeperNoRenewalWhileHealthy(t *testing.T) {
	srv, api := v44Controller(t)
	v44Announce(t, srv, api)
	before := api.DiscoveryStatus()

	rev, renewed, err := api.renewLeaseIfNeeded(context.Background())
	if renewed {
		t.Fatalf("lease renewed while healthy: rev %d, err %v", rev, err)
	}
	if err != nil {
		t.Fatalf("healthy lease check errored: %v", err)
	}
	if rev != before.LocatorRev {
		t.Fatalf("revision moved without renewal: %d -> %d", before.LocatorRev, rev)
	}
	after := api.DiscoveryStatus()
	if after.LocatorRev != before.LocatorRev || after.MasterAPI != before.MasterAPI {
		t.Fatalf("locator state changed on a no-op check: %+v -> %+v", before, after)
	}
}

func TestV44LeaseKeeperRenewsExpiredAnnouncement(t *testing.T) {
	srv, api := v44Controller(t)
	v44Announce(t, srv, api)
	before := api.DiscoveryStatus()

	// simulate the live-fleet condition found on 2026-12-25: the announced
	// lease lapsed days ago while the controller kept serving
	// (the discovery doc carried expires_at 2026-12-19 against a live doc).
	api.mu.Lock()
	api.loc.ExpiresAt = time.Now().Add(-48 * time.Hour).Unix()
	api.mu.Unlock()

	rev, renewed, err := api.renewLeaseIfNeeded(context.Background())
	if !renewed {
		t.Fatalf("expired lease NOT renewed (rev %d): %v", rev, err)
	}
	if err != nil {
		t.Fatalf("renewal errored: %v", err)
	}
	if rev != before.LocatorRev+1 {
		t.Fatalf("renewal did not advance revision exactly once: %d -> %d", before.LocatorRev, rev)
	}
	after := api.DiscoveryStatus()
	if after.MasterAPI != before.MasterAPI {
		t.Fatalf("renewal MOVED the locator: %q -> %q (must re-announce the SAME URL)", before.MasterAPI, after.MasterAPI)
	}
	if after.ExpiresAt <= time.Now().Unix()+int64(locatorAnnounceLease/time.Second)-60 {
		t.Fatalf("renewal did not refresh the lease: expires_at %d", after.ExpiresAt)
	}
	// the durable state reflects the renewal (persist-before-publish)
	b, err := os.ReadFile(filepath.Join(api.stateDir, "locator.json"))
	if err != nil {
		t.Fatal(err)
	}
	var st LocatorState
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	if st.Revision != rev || st.MasterAPI != before.MasterAPI || st.Source != "announce" {
		t.Fatalf("durable locator state not the renewed announcement: %+v", st)
	}
}

func TestV44LeaseKeeperRenewalRefusesDeadEndpoint(t *testing.T) {
	srv, api := v44Controller(t)
	v44Announce(t, srv, api)

	// the endpoint dies AFTER the announcement (fail-visible check)
	srv.Close()

	api.mu.Lock()
	api.loc.ExpiresAt = time.Now().Add(-time.Hour).Unix()
	api.mu.Unlock()
	before := api.DiscoveryStatus()

	rev, renewed, err := api.renewLeaseIfNeeded(context.Background())
	if renewed || err == nil {
		t.Fatalf("renewal succeeded against a dead endpoint: renewed=%v err=%v (preflight must refuse)", renewed, err)
	}
	if rev != before.LocatorRev {
		t.Fatalf("revision reported moved on failed renewal: %d -> %d", before.LocatorRev, rev)
	}
	after := api.DiscoveryStatus()
	if after.LocatorRev != before.LocatorRev || after.MasterAPI != before.MasterAPI || after.ExpiresAt != before.ExpiresAt {
		t.Fatalf("locator state changed on a failed renewal: %+v -> %+v", before, after)
	}
}

func TestV44LeaseKeeperLoopRenewsAutomatically(t *testing.T) {
	srv, api := v44Controller(t)
	res := v44Announce(t, srv, api)
	_ = res

	// expire the lease, then let the keeper tick
	api.mu.Lock()
	api.loc.ExpiresAt = time.Now().Add(-time.Hour).Unix()
	api.mu.Unlock()

	done := make(chan int64, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	api.StartAnnouncementLeaseKeeper(ctx, 40*time.Millisecond, func(newRev int64, err error) {
		if err != nil {
			t.Errorf("keeper reported error: %v", err)
			return
		}
		select {
		case done <- newRev:
		default:
		}
	})

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("keeper did not renew the expired announcement within 5s")
	}
	st := api.DiscoveryStatus()
	if st.ExpiresAt <= time.Now().Unix() {
		t.Fatalf("keeper left the announcement expired: %+v", st)
	}
}

// TestV44RestartRestoresApprovedGuestList reproduces the live VPS-0 defect
// (2026-12-25): a controller restart left the approved Guest list in
// locator.json but NOT in memory, so the publisher went inert and the next
// announce persisted a state WITHOUT guests. loadLocator must restore the
// approved list from the durable state.
func TestV44RestartRestoresApprovedGuestList(t *testing.T) {
	srv, api := v44Controller(t)
	guestURL := "https://guest.example.com/worker"
	api.SetGuestLocators([]string{guestURL})
	if gl := api.DiscoveryStatus().Guests; len(gl) != 1 || gl[0] != guestURL {
		t.Fatalf("approved guest list not set: %v", gl)
	}

	// restart: a NEW APIServer over the SAME durable state dir (exactly
	// what the daemon does on `systemctl restart`).
	_ = srv
	signerPath := filepath.Join(api.stateDir, "controller_signer.json")
	signer, err := swarm.LoadOrCreateSigningKey(signerPath)
	if err != nil {
		t.Fatal(err)
	}
	api2, err := NewAPIServerState(nil, signer, swarm.ToSVersion, api.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	st2 := api2.DiscoveryStatus()
	if len(st2.Guests) != 1 || st2.Guests[0] != guestURL {
		t.Fatalf("approved guest list LOST across restart: %v (durable state had it)", st2.Guests)
	}
	// the PUBLISHER list (a.guests) is live again — proven by the next
	// announce carrying the guests (pre-fix this was 0: the live defect)
	// and by the durable state keeping the list after the announce.
	srv2 := httptest.NewServer(api2.Mux(func(*http.Request) bool { return true }, "controller"))
	defer srv2.Close()
	api2.SetMasterAPI(srv2.URL)
	res := api2.AnnounceLocator(context.Background(), AnnounceRequest{MasterAPI: srv2.URL})
	if !res.OK {
		t.Fatalf("announce after restart failed: %+v", res)
	}
	if res.Guests != 1 {
		t.Fatalf("announce after restart carried no guests: %+v", res)
	}
	b, err := os.ReadFile(filepath.Join(api2.stateDir, "locator.json"))
	if err != nil {
		t.Fatal(err)
	}
	var st LocatorState
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Guests) != 1 || st.Guests[0] != guestURL {
		t.Fatalf("durable locator.json lost the guest list on announce: %+v", st)
	}
}
