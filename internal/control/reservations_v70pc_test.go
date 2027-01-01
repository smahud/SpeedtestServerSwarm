package control

// reservations_v70pc_test.go — V70 Phase 3 CORRECTIVE (P0.4) reservation
// accounting regression: atomic claims against attested available headroom
// (no over-allocation under concurrency), direction independence, the
// full lifecycle (create → validate → commit → release/expire/revoke →
// reconcile), idempotent duplicate release, restart-staleness
// invalidation, UNKNOWN-capacity fail-closed, exhaustion, and the
// qualification integration (active reservations reduce the headroom leg).

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// two concurrent clients claiming the same headroom must never
// over-allocate: the atomic check admits fitting claims and refuses the
// overlapping remainder.
func TestV70PCTwoConcurrentClientsAtomic(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	const available = 100.0
	var ok1, ok2 int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := l.Reserve("n1", QualDirectionDL, "sess-a", 60, available, 600, now)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ok1++
			} else {
				ok2++
			}
		}(i)
	}
	wg.Wait()
	if ok1+ok2 != 2 {
		t.Fatalf("both calls must resolve")
	}
	if ok1 != 1 || ok2 != 1 {
		t.Fatalf("exactly one claim must fit (60+60 > 100), got admitted=%d refused=%d", ok1, ok2)
	}
	if got := l.Reserved("n1", QualDirectionDL); got != 60 {
		t.Fatalf("reserved amount must be the one admitted claim, got %.1f", got)
	}
}

// many concurrent clients: the sum of admitted claims never exceeds the
// available headroom, and every admitted claim is exactly accounted.
func TestV70PCManyConcurrentClientsNoOverAllocation(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	const available = 200.0
	var mu sync.Mutex
	admitted := 0.0
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := l.Reserve("n-many", QualDirectionDL, "s", 10, available, 600, now)
			if err == nil {
				mu.Lock()
				admitted += 10
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if admitted > available {
		t.Fatalf("over-allocation: admitted %.1f > available %.1f", admitted, available)
	}
	if got := l.Reserved("n-many", QualDirectionDL); got != admitted {
		t.Fatalf("ledger sum %.1f != admitted %.1f", got, admitted)
	}
}

// DL and UL reservations are INDEPENDENT: exhausting one direction never
// blocks the other.
func TestV70PCDirectionIndependence(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 100, 100, 600, now); err != nil {
		t.Fatalf("DL claim: %v", err)
	}
	if _, err := l.Reserve("n1", QualDirectionDL, "s2", 1, 100, 600, now); err == nil {
		t.Fatalf("DL exhaustion must refuse the extra claim")
	}
	// the UL direction is a separate dimension: still fully available
	if _, err := l.Reserve("n1", QualDirectionUL, "s3", 100, 100, 600, now); err != nil {
		t.Fatalf("UL claim must not be blocked by DL exhaustion: %v", err)
	}
	if got := l.Reserved("n1", QualDirectionUL); got != 100 {
		t.Fatalf("UL reserved, got %.1f", got)
	}
}

// reservation TTL expiry: an expired reservation frees the capacity.
func TestV70PCExpiryFreesCapacity(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 80, 100, 60, now); err != nil {
		t.Fatal(err)
	}
	if got := l.Reserved("n1", QualDirectionDL); got != 80 {
		t.Fatalf("reserved before expiry, got %.1f", got)
	}
	if ids := l.Expire(now + 61); len(ids) != 1 {
		t.Fatalf("expiry must sweep the TTL-passed reservation, got %v", ids)
	}
	if got := l.Reserved("n1", QualDirectionDL); got != 0 {
		t.Fatalf("expired reservation must free capacity, got %.1f", got)
	}
}

// worker disconnect: Revoke drops every reservation the node held.
func TestV70PCWorkerDisconnectRevokes(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	for i := 0; i < 3; i++ {
		if _, err := l.Reserve("gone", QualDirectionDL, "s", 10, 100, 600, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Reserve("gone", QualDirectionUL, "s", 10, 100, 600, now); err != nil {
		t.Fatal(err)
	}
	ids := l.Revoke("gone", "member left", now)
	if len(ids) != 4 {
		t.Fatalf("revoke must drop all 4 reservations, got %v", ids)
	}
	if got := l.Reserved("gone", QualDirectionDL) + l.Reserved("gone", QualDirectionUL); got != 0 {
		t.Fatalf("revoked node must hold no capacity, got %.1f", got)
	}
	// revoking again is a no-op (idempotent)
	if ids := l.Revoke("gone", "member left", now); len(ids) != 0 {
		t.Fatalf("second revoke must be a no-op, got %v", ids)
	}
}

// worker restart: the node's capacity evidence re-bases (est=0, UNKNOWN)
// — its old reservations must NOT be trusted without verification; the
// reconcile revokes them until new evidence exists.
func TestV70PCWorkerRestartRevokesStaleReservations(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	_ = swarm.Member{ID: swarm.NodeID("n1")}
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 300, 400, 3600, now); err != nil {
		t.Fatal(err)
	}
	// restart: the capacity tracker re-bases → estimate UNKNOWN (0)
	restarted := swarm.Member{ID: swarm.NodeID("n1"), LinkCapacityDL: 0, LinkObservedDL: 0}
	if ids := l.ReconcileMember(restarted, now+1); len(ids) != 1 {
		t.Fatalf("restart (UNKNOWN capacity) must revoke the stale reservation, got %v", ids)
	}
	if got := l.Reserved("n1", QualDirectionDL); got != 0 {
		t.Fatalf("restarted node must hold nothing until re-verified, got %.1f", got)
	}
}

// stale capacity evidence (old corroboration) invalidates reservations
// the same way — they are only trusted while fresh.
func TestV70PCStaleEvidenceRevokes(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	_ = swarm.Member{ID: swarm.NodeID("n1")}
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 100, 400, 3600, now); err != nil {
		t.Fatal(err)
	}
	stale := swarm.Member{ID: swarm.NodeID("n1"), LinkCapacityDL: 500,
		LinkObservedDL: now - capEvidenceFreshSec - 100}
	if ids := l.ReconcileMember(stale, now); len(ids) != 1 {
		t.Fatalf("stale corroboration must revoke, got %v", ids)
	}
	// fresh evidence keeps the reservation alive
	if _, err := l.Reserve("n1", QualDirectionUL, "s", 100, 400, 3600, now); err != nil {
		t.Fatal(err)
	}
	fresh := swarm.Member{ID: swarm.NodeID("n1"), LinkCapacityUL: 500, LinkObservedUL: now - 30}
	if ids := l.ReconcileMember(fresh, now); len(ids) != 0 {
		t.Fatalf("fresh evidence must keep the reservation, got %v", ids)
	}
}

// duplicate release is idempotent — never an error, never a second
// decrement of anything.
func TestV70PCDuplicateReleaseIdempotent(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	id, err := l.Reserve("n1", QualDirectionDL, "s", 50, 100, 600, now)
	if err != nil {
		t.Fatal(err)
	}
	if !l.Release(id, "done", now) {
		t.Fatal("first release must succeed")
	}
	for i := 0; i < 3; i++ {
		if !l.Release(id, "duplicate close", now) {
			t.Fatalf("duplicate release %d must be a no-op returning true", i)
		}
	}
	if got := l.Reserved("n1", QualDirectionDL); got != 0 {
		t.Fatalf("duplicate release must not re-free capacity, got %.1f", got)
	}
	// a validate/commit on the released id fails closed
	if err := l.Validate(id, 100, now); err == nil {
		t.Fatalf("validate on a released reservation must fail")
	}
	if l.Commit(id, now) {
		t.Fatalf("commit on a released reservation must fail")
	}
}

// UNKNOWN capacity is never eligible: available <= 0 refuses outright.
func TestV70PCUnknownCapacityNeverEligible(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 10, 0, 600, now); err != ErrNoCapacity {
		t.Fatalf("UNKNOWN capacity must refuse with ErrNoCapacity, got %v", err)
	}
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 10, -5, 600, now); err != ErrNoCapacity {
		t.Fatalf("negative capacity must refuse with ErrNoCapacity, got %v", err)
	}
}

// capacity exhaustion: overlapping claims cannot consume the same Mbps
// twice; a smaller claim that still fits can be admitted afterwards.
func TestV70PCCapacityExhaustionThenFit(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	if _, err := l.Reserve("n1", QualDirectionDL, "s", 70, 100, 600, now); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Reserve("n1", QualDirectionDL, "s2", 40, 100, 600, now); err != ErrExhausted {
		t.Fatalf("70+40 > 100 must refuse with ErrExhausted, got %v", err)
	}
	if _, err := l.Reserve("n1", QualDirectionDL, "s3", 30, 100, 600, now); err != nil {
		t.Fatalf("30 still fits (70+30=100), got %v", err)
	}
	if _, err := l.Reserve("n1", QualDirectionDL, "s4", 1, 100, 600, now); err != ErrExhausted {
		t.Fatalf("fully reserved: 1 more must refuse, got %v", err)
	}
}

// the lifecycle works end to end: create → validate → commit, and the
// committed state is visible in the operator surface.
func TestV70PCLifecycleCreateValidateCommit(t *testing.T) {
	l := NewReservationLedger()
	now := time.Now().Unix()
	id, err := l.Reserve("n1", QualDirectionDL, "sess-1", 40, 100, 600, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Validate(id, 100, now); err != nil {
		t.Fatalf("validate against the same evidence must pass, got %v", err)
	}
	if err := l.Validate(id, 30, now); err != ErrExhausted {
		t.Fatalf("validate against shrunken available must fail, got %v", err)
	}
	if !l.Commit(id, now) {
		t.Fatal("commit must finalize the reservation")
	}
	rs := l.Reservations()
	if len(rs) != 1 || rs[0].State != ResvActive || rs[0].Session != "sess-1" {
		t.Fatalf("committed record must be active and attributed, got %+v", rs)
	}
}

// qualification integration: an ACTIVE reservation reduces the headroom
// the verdict reports, and a fully reserved direction FAILS the headroom
// leg (not eligible for a NEW assignment).
func TestV70PCQualificationSubtractsReservations(t *testing.T) {
	api, rec := qualFixture(t, swarm.Member{})
	now := time.Now().Unix()
	busy := fullWorker("n-busy")
	busy.LinkCapacityDL, busy.LinkObservedDL = 1000, now-30
	busy.CapacityDL = 300 // headroom 700
	api.mu.Lock()
	api.members[string(busy.ID)] = busy
	api.mu.Unlock()

	// baseline: 700 spare
	v := api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if v.HeadroomMbpsDL != 700 {
		t.Fatalf("baseline headroom, want 700, got %.1f", v.HeadroomMbpsDL)
	}
	// reserve 500 through the ledger (atomically against the same evidence)
	if _, err := api.reservations.Reserve("n-busy", QualDirectionDL, "sess-x", 500, 700, 3600, now); err != nil {
		t.Fatal(err)
	}
	v = api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if v.HeadroomMbpsDL != 200 {
		t.Fatalf("reserved 500 must reduce the verdict headroom to 200, got %.1f", v.HeadroomMbpsDL)
	}
	if l := legOf(t, v, "headroom"); l.Status != LegPass {
		t.Fatalf("200 spare must still PASS, got %+v", l)
	}
	// reserve the remaining 200 (still within the SAME 700 available):
	// the direction is then exhausted for NEW work
	if _, err := api.reservations.Reserve("n-busy", QualDirectionDL, "sess-y", 200, 700, 3600, now); err != nil {
		t.Fatal(err)
	}
	v = api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if l := legOf(t, v, "headroom"); l.Status != LegFail {
		t.Fatalf("fully reserved direction must FAIL the headroom leg, got %+v", l)
	}
	// the native-direct class REQUIRES the headroom leg: the fully
	// reserved direction must be listed among its failed legs
	vd := api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassNativeDirect)
	if !strings.Contains(strings.Join(vd.FailedLegs, "; "), "headroom") {
		t.Fatalf("native-direct failed legs must list headroom: %v", vd.FailedLegs)
	}
	// the OTHER direction is untouched
	v = api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionUL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if l := legOf(t, v, "headroom"); l.Status == LegFail {
		t.Fatalf("UL leg must be unaffected by DL reservations, got %+v", l)
	}
}
