package control

// workerqual_test.go — V66 P0-04 regressions: the PAIR-SPECIFIC worker
// qualification matrix (TARGET × WORKER × DIRECTION × CLIENT_FAMILY ×
// TRANSPORT) with separated legs.

import (
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/targetid"
)

// qualFixture sets up a controller with an injected C-3′ target and one
// fully-qualified worker member.
func qualFixture(t *testing.T) (*APIServer, targetid.Record) {
	t.Helper()
	a, signer := steerTestSetup(t, nil)
	rec := injectC3Target(t, a, signer, "45.126.249.250")
	a.mu.Lock()
	a.members["n-w"] = swarm.Member{ID: "n-w", Endpoint: "https://w.example:8080", Role: "node",
		Health: "healthy", Reachable: true, CapacityDL: 100, CapacityUL: 40, LastSeen: time.Now()}
	a.mu.Unlock()
	return a, rec
}

func TestQualificationMatrixDLCLIQualified(t *testing.T) {
	// The PROVEN cell: target × worker × dl × cli × transport passes every
	// separated leg.
	a, rec := qualFixture(t)
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-w", a.members["n-w"], QualDirectionDL, "cli", routeplan.TransportFouIPIP)
	a.mu.Unlock()
	if !v.Eligible {
		t.Fatalf("the proven dl/cli cell must qualify; failed legs: %v", v.FailedLegs)
	}
	for _, leg := range []struct {
		name string
		ok   bool
	}{
		{"membership", v.MembershipOK}, {"classification", v.ClassificationOK},
		{"health", v.HealthOK}, {"reachability", v.ReachabilityOK},
		{"measurement", v.MeasurementOK}, {"direct-client", v.DirectClientOK},
		{"provider", v.ProviderOK}, {"tls-identity", v.TLSIdentityOK},
		{"dl-eligibility", v.DLEligibleOK}, {"capacity", v.CapacityOK},
		{"session-load", v.SessionLoadOK},
	} {
		if !leg.ok {
			t.Fatalf("leg %s must pass for a fully-qualified worker", leg.name)
		}
	}
	if v.Key.Direction != QualDirectionDL || v.Key.ClientFamily != "cli" || v.Key.Transport != routeplan.TransportFouIPIP {
		t.Fatalf("verdict key must carry the axes: %+v", v.Key)
	}
}

func TestQualificationMatrixULFailsClosedHonest(t *testing.T) {
	// The UL cell: NO worker is UL-qualified today — the official client's
	// UL stream terminates at the target's resolved address; worker-side UL
	// authority needs an unproven client-side mechanism. This is a
	// PER-PAIR status with the honest reason recorded, not a universal
	// no-go declaration.
	a, rec := qualFixture(t)
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-w", a.members["n-w"], QualDirectionUL, "cli", routeplan.TransportFouIPIP)
	a.mu.Unlock()
	if v.Eligible {
		t.Fatal("no worker may be UL-qualified today (client-side steering mechanism unproven)")
	}
	found := false
	for _, fl := range v.FailedLegs {
		if strings.Contains(fl, "ul-eligibility") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the ul-eligibility leg failure must be recorded: %v", v.FailedLegs)
	}
	// the measurement/capacity legs still evaluate HONESTLY (the member
	// carries UL capacity evidence — only the authority leg fails)
	if !v.MeasurementOK || !v.CapacityOK {
		t.Fatalf("the UL measurement/capacity legs must still evaluate honestly: %v", v.FailedLegs)
	}
	if v.ULEligibleOK {
		t.Fatal("ULEligibleOK must be false")
	}
}

func TestQualificationMatrixUnprovenClientFamiliesFailClosed(t *testing.T) {
	// Client families without qualification evidence (web / android /
	// ios / desktop) fail closed — honest per-family status, revisited as
	// evidence lands.
	a, rec := qualFixture(t)
	for _, fam := range []string{"web", "android", "ios", "desktop"} {
		a.mu.Lock()
		v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-w", a.members["n-w"], QualDirectionDL, fam, routeplan.TransportFouIPIP)
		a.mu.Unlock()
		if v.Eligible {
			t.Fatalf("client family %q has no qualification evidence and must fail closed", fam)
		}
		found := false
		for _, fl := range v.FailedLegs {
			if strings.Contains(fl, "client-family") {
				found = true
			}
		}
		if !found {
			t.Fatalf("family %q: the client-family leg failure must be recorded: %v", fam, v.FailedLegs)
		}
	}
}

func TestQualificationMatrixSeparationOfLegs(t *testing.T) {
	// Each separated concern independently disqualifies:
	//   classification conflict / draining / stale evidence / no capacity.
	a, rec := qualFixture(t)
	now := time.Now().Unix()

	// classification conflict (node-intelligence) blocks serving
	a.mu.Lock()
	a.classRecs["n-w"] = &ClassRecord{NodeID: "n-w", Class: ClassHNode, State: ClsStateConflict}
	vConflict := a.qualifyWorkerPairLocked(now, rec, "n-w", a.members["n-w"], QualDirectionDL, "cli", routeplan.TransportFouIPIP)
	delete(a.classRecs, "n-w")
	// draining (operator load-shed) blocks
	mDrain := a.members["n-w"]
	mDrain.Health = "draining"
	vDrain := a.qualifyWorkerPairLocked(now, rec, "n-w", mDrain, QualDirectionDL, "cli", routeplan.TransportFouIPIP)
	// stale evidence blocks
	mStale := a.members["n-w"]
	mStale.LastSeen = time.Now().Add(-time.Hour)
	vStale := a.qualifyWorkerPairLocked(now, rec, "n-w", mStale, QualDirectionDL, "cli", routeplan.TransportFouIPIP)
	// no measured capacity blocks
	mBare := a.members["n-w"]
	mBare.CapacityDL = 0
	vBare := a.qualifyWorkerPairLocked(now, rec, "n-w", mBare, QualDirectionDL, "cli", routeplan.TransportFouIPIP)
	a.mu.Unlock()

	for name, v := range map[string]QualificationVerdict{
		"classification conflict": vConflict,
		"draining":                vDrain,
		"stale evidence":          vStale,
		"no capacity evidence":    vBare,
	} {
		if v.Eligible {
			t.Fatalf("%s must disqualify the worker", name)
		}
		if len(v.FailedLegs) == 0 {
			t.Fatalf("%s must record its failed leg(s)", name)
		}
	}
	if vConflict.ClassificationOK {
		t.Fatal("conflict state must fail the classification leg")
	}
	if vDrain.DirectClientOK || vDrain.ProviderOK {
		t.Fatal("draining must fail the direct-client and provider legs")
	}
	if vStale.SessionLoadOK {
		t.Fatal("stale evidence must fail the session-load leg")
	}
	if vBare.MeasurementOK || vBare.CapacityOK {
		t.Fatal("no capacity evidence must fail the measurement and capacity legs")
	}
}

func TestQualificationMatrixGridAndFormat(t *testing.T) {
	// The operator surface: the full grid (members × directions ×
	// families under the current transport) renders and contains the
	// proven cell plus the honest failures.
	a, rec := qualFixture(t)
	a.mu.Lock()
	grid := a.QualificationMatrixLocked(time.Now().Unix(), rec)
	a.mu.Unlock()
	if len(grid) != 2 /*directions*/ *len(QualClientFamilies) {
		t.Fatalf("grid must cover every direction × family cell for each member, got %d", len(grid))
	}
	rendered := FormatQualificationMatrix(grid)
	if !strings.Contains(rendered, "n-w") || !strings.Contains(rendered, "cli") {
		t.Fatal("rendered matrix must name the worker and family axes")
	}
	eligible := 0
	for _, v := range grid {
		if v.Eligible {
			eligible++
		}
	}
	if eligible != 1 {
		t.Fatalf("exactly ONE cell (dl×cli) may be eligible today, got %d", eligible)
	}
}
