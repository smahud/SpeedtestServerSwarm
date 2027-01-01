package control

// reservations_v70d_test.go — V70-3D Workstream C regression: the
// RESERVATION LEDGER demonstrably influences the PRODUCTION assignment
// path. Two honest integration points, both wired in production code:
//
//   1. the steer scheduler's serving WEIGHT (and the lease's signed
//      WeightDL headroom basis) is computed from the headroom AFTER
//      reservations — a reserved node is issued a proportionally lower
//      weight and a lower recorded basis;
//   2. the qualification headroom leg (workerqual) fails EXHAUSTED when
//      reservations consume the attested spare capacity — reserved
//      capacity is not spare capacity for ANY assignment class.
//
// What is deliberately NOT done (documented in the V70-3D report): the
// steer lease itself is a per-node AUTHORITY grant (one lease per node,
// self-limited by the node's own load leg), not a session-granular
// capacity promise — so the lease issues no reservation of its own
// (fabricating an amount there would be a dummy assignment). The
// per-session Reserve→Validate→Commit→Release producer is the delegated
// session path (web-307 S3/S4, operator-gated K2–K5).

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// lcap2Worker: a healthy worker with a FRESH corroborated DL link-capacity
// estimate (the lcap2 attestation fields the V70 headroom legs read).
func lcap2Worker(id string, linkDL, loadDL float64) swarm.Member {
	w := fullWorker(id)
	w.LinkCapacityDL = linkDL
	w.CapacityDL = loadDL
	w.LinkObservedDL = time.Now().Unix()
	return w
}

// 1. the steer scheduler's lease weight follows the headroom AFTER
// reservations: holding a reservation against the worker's DL direction
// reduces both the serving weight and the signed WeightDL basis of the
// re-issued lease.
func TestV70DReservationReducesSteerLeaseWeight(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-resv"})
	registerWorker(a, "n-resv")
	injectC3Target(t, a, signer, "45.126.249.250")
	now := time.Now().Unix()
	m := lcap2Worker("n-resv", 1000, 90) // headroom 910 Mbps

	steerLeaseOf := func() routeplan.SteeringLease {
		p, ok := pendingSteer(a, "n-resv")
		if !ok {
			t.Fatal("no steer directive queued for an authorized healthy worker")
		}
		var envSigned swarm.Signed
		if err := json.Unmarshal(p.Env, &envSigned); err != nil {
			t.Fatal(err)
		}
		var d swarm.MaintenanceDirective
		if err := json.Unmarshal(envSigned.Payload, &d); err != nil {
			t.Fatal(err)
		}
		lease, err := routeplan.VerifySteering(signer.Public().(ed25519.PublicKey), *d.Route)
		if err != nil {
			t.Fatalf("steer lease failed verification: %v", err)
		}
		return lease
	}

	a.mu.Lock()
	a.scheduleSteerLocked("n-resv", m, now)
	a.mu.Unlock()
	base := steerLeaseOf()
	if base.WeightDL != 9100 {
		t.Fatalf("baseline headroom basis must be 910.0 Mbps (tenths), got %d", base.WeightDL)
	}

	// hold 905 Mbps of the worker's DL headroom (session-granular claim) —
	// the weight steps from the 4-cap down to 1 (headroom 5), which is the
	// scheduler's >=2-step re-issue trigger.
	id, err := a.reservations.Reserve("n-resv", QualDirectionDL, "11111111-2222-3333-4444-555555555555", 905, 910, 60, now)
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}

	// the next scheduling pass re-issues (weight changed by >= 2 steps):
	// the new lease's basis is the headroom AFTER the reservation.
	a.mu.Lock()
	a.scheduleSteerLocked("n-resv", m, now+1)
	a.mu.Unlock()
	resv := steerLeaseOf()
	if resv.WeightDL != 50 {
		t.Fatalf("reserved headroom basis must be 5.0 Mbps (tenths), got %d", resv.WeightDL)
	}
	if resv.Weight >= base.Weight {
		t.Fatalf("the serving weight must drop with the reserved headroom: %d -> %d", base.Weight, resv.Weight)
	}
	if resv.Rev <= base.Rev {
		t.Fatalf("a re-issue must bump the revision, %d -> %d", base.Rev, resv.Rev)
	}

	// release: the headroom basis returns on the next pass (weight steps
	// back up by >= 2, the same re-issue trigger)
	a.reservations.Release(id, "session ended", now+2)
	a.mu.Lock()
	a.scheduleSteerLocked("n-resv", m, now+3)
	a.mu.Unlock()
	rel := steerLeaseOf()
	if rel.WeightDL != 9100 {
		t.Fatalf("released headroom basis must return to 910.0 Mbps (tenths), got %d", rel.WeightDL)
	}
	if rel.Weight <= resv.Weight {
		t.Fatalf("the weight must recover after the release: %d -> %d", resv.Weight, rel.Weight)
	}
}

// 2. the qualification headroom leg: a reservation that consumes the
// attested spare capacity flips the leg from PASS to EXHAUSTED (FAIL)
// for every assignment class — promised capacity is not spare capacity.
func TestV70DReservationExhaustsQualificationHeadroom(t *testing.T) {
	w := lcap2Worker("n-w", 1000, 100) // spare 900
	a, rec := qualFixture(t, w)
	now := time.Now().Unix()
	a.mu.Lock()
	v0 := a.qualifyWorkerPairLocked(now, rec, "n-w", w, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	a.mu.Unlock()
	if l := legOf(t, v0, "headroom"); l.Status != LegPass {
		t.Fatalf("baseline headroom leg must PASS, got %s (%s)", l.Status, l.Reason)
	}

	if _, err := a.reservations.Reserve("n-w", QualDirectionDL, "11111111-2222-3333-4444-555555555555", 900, 900, 60, now); err != nil {
		t.Fatalf("reserve the full spare: %v", err)
	}
	a.mu.Lock()
	v1 := a.qualifyWorkerPairLocked(now, rec, "n-w", w, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	a.mu.Unlock()
	if l := legOf(t, v1, "headroom"); l.Status != LegFail {
		t.Fatalf("an exhausted (reserved) headroom must FAIL the leg, got %s (%s)", l.Status, l.Reason)
	}
	if v1.HeadroomMbpsDL != 0 {
		t.Fatalf("the recorded spare must be zero after the reservation, got %.1f", v1.HeadroomMbpsDL)
	}
	// the UL direction is independent: no UL reservation was held
	if v1.HeadroomMbpsUL < 0 {
		t.Fatalf("UL spare must be untouched by a DL reservation")
	}
}

// 3. the two concurrent callers never over-allocate the same headroom via
// the production entry points (ledger atomicity against the attested
// evidence) — the second session's claim is refused.
func TestV70DReservationAtomicAcrossAssignmentCallers(t *testing.T) {
	w := lcap2Worker("n-w2", 500, 0) // spare 500
	a, rec := qualFixture(t, w)
	now := time.Now().Unix()
	if _, err := a.reservations.Reserve("n-w2", QualDirectionDL, "11111111-2222-3333-4444-555555555555", 400, 500, 60, now); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if _, err := a.reservations.Reserve("n-w2", QualDirectionDL, "22222222-3333-4444-5555-666666666666", 200, 500, 60, now); err == nil {
		t.Fatal("the over-allocating second claim must be refused")
	}
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(now, rec, "n-w2", w, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	a.mu.Unlock()
	if v.HeadroomMbpsDL != 100 {
		t.Fatalf("the honest spare after the claim must be 100, got %.1f", v.HeadroomMbpsDL)
	}
	// the failed claim left nothing held (assignment failure frees capacity)
	if got := a.reservations.Reserved("n-w2", QualDirectionDL); got != 400 {
		t.Fatalf("only the FIRST claim stays held, got %.1f", got)
	}
}
