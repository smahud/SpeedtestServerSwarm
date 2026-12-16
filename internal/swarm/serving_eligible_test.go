package swarm

// serving_eligible_test.go — F02 serving gate signal: ServingEligible must
// track EXACTLY the route-lease state machine (true only while a
// controller-signed lease is applied and unexpired; false on no lease,
// after withdraw, and for an applied-but-expired lease — the live expiry
// check fails closed in the window before the 15 s routeLeaseLoop sweep).

import (
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

func TestServingEligibleReflectsLeaseState(t *testing.T) {
	dir := t.TempDir()
	ag, priv, _ := routeTestAgent(t, dir, true)
	now := time.Now().Unix()

	// 1) no lease applied -> NOT eligible (fail closed)
	if ag.ServingEligible() {
		t.Fatal("ServingEligible=true with no lease applied (must fail closed)")
	}

	// 2) a valid lease applied through the REAL directive path -> eligible
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 100, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test"))))
	if !ag.ServingEligible() {
		t.Fatal("ServingEligible=false while an active route lease is applied")
	}

	// 3) withdraw -> NOT eligible again
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 101, ActionRouteWithdraw, nil))
	if ag.ServingEligible() {
		t.Fatal("ServingEligible=true after route withdraw")
	}

	// 4) an APPLIED but EXPIRED lease is NOT eligible (fail closed even in
	// the window before the background expiry loop withdraws it)
	expired := routeLeaseFor(ag, now-7200, 60, "net-v15test") // expired ~1h59m ago
	ag.setRouteLease(routeplan.LeaseRecord{Applied: true, Lease: expired, Envelope: routeplan.LeaseEnvelope{}, AppliedAt: now - 7200})
	if ag.ServingEligible() {
		t.Fatal("ServingEligible=true with an applied-but-EXPIRED lease (fail-closed violation)")
	}
}
