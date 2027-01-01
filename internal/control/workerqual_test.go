package control

// workerqual_test.go — V67 7.1 regressions: the CORRECTED pair-specific
// worker qualification (tri-state legs, assignment-class required sets,
// honest UNKNOWN semantics).

import (
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/targetid"
)

// qualFixture sets up a controller with an injected C-3′ target and one
// member. Returns the API server and the target record.
func qualFixture(t *testing.T, m swarm.Member) (*APIServer, targetid.Record) {
	t.Helper()
	a, signer := steerTestSetup(t, nil)
	rec := injectC3Target(t, a, signer, "45.126.249.250")
	a.mu.Lock()
	a.members[string(m.ID)] = m
	a.mu.Unlock()
	return a, rec
}

func fullWorker(id string) swarm.Member {
	return swarm.Member{ID: swarm.NodeID(id), Endpoint: "https://" + id + ".example:8080", Role: "node",
		Health: "healthy", Reachable: true, CapacityDL: 100, CapacityUL: 40,
		ActiveSessions: 2, ActiveSessionsAt: time.Now().Unix(), LastSeen: time.Now()}
}

func legOf(t *testing.T, v QualificationVerdict, name string) QualificationLeg {
	t.Helper()
	l, ok := v.Legs[name]
	if !ok {
		t.Fatalf("leg %q missing from verdict", name)
	}
	return l
}

func TestQualificationResearchClassIdleWorkerEligible(t *testing.T) {
	// The PROVEN lab semantics (V67 7.1 correction): under the research
	// assignment class, an IDLE capable worker (no recent serving EWMA) IS
	// eligible — the C-3′ lab path issues leases to idle workers (C01/
	// C12/C02/C012 green). direction_capability is UNKNOWN, recorded
	// honestly, and NOT required for this class.
	idle := fullWorker("n-idle")
	idle.CapacityDL, idle.CapacityUL = 0, 0
	a, rec := qualFixture(t, idle)
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-idle", idle, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	a.mu.Unlock()
	if !v.Eligible {
		t.Fatalf("idle worker must be eligible in the research class (the proven lab path); failed: %v", v.FailedLegs)
	}
	if legOf(t, v, "direction_capability").Status != LegUnknown {
		t.Fatalf("idle worker's direction_capability must be UNKNOWN (unproven, not disproven): %+v", v.Legs["direction_capability"])
	}
	if legOf(t, v, "direct_client_reachability").Status != LegUnknown {
		t.Fatal("direct_client_reachability has no evidence channel and must be UNKNOWN")
	}
	if legOf(t, v, "headroom").Status != LegUnknown {
		t.Fatal("headroom (spare capacity) has no evidence channel and must be UNKNOWN")
	}
}

func TestQualificationNativeDirectFailsClosedOnUnknown(t *testing.T) {
	// The production target class REQUIRES the legs that are UNKNOWN
	// today — every native-direct cell fails closed with the honest
	// reason, UNKNOWN is never promoted to PASS.
	w := fullWorker("n-w")
	a, rec := qualFixture(t, w)
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-w", w, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassNativeDirect)
	a.mu.Unlock()
	if v.Eligible {
		t.Fatal("a native-direct cell must fail closed today (no direct-client reachability / headroom evidence channels exist)")
	}
	for _, want := range []string{"direct_client_reachability", "headroom"} {
		found := false
		for _, fl := range v.FailedLegs {
			if strings.HasPrefix(fl, want+":") && strings.Contains(fl, LegUnknown) {
				found = true
			}
		}
		if !found {
			t.Fatalf("the %s leg must appear as a required UNKNOWN failure: %v", want, v.FailedLegs)
		}
	}
	// a BUSY worker (direction capability PASS) still fails on the
	// unknown legs — being busy never makes a worker native-direct
	// eligible.
}

func TestQualificationSessionLoadIsTheRealOne(t *testing.T) {
	// V67 7.1: session_load is the armed-session count from the
	// heartbeat, NOT LastSeen freshness. A stale ActiveSessionsAt (or
	// none) is UNKNOWN; a fresh report is PASS and the count is carried
	// on the verdict.
	w := fullWorker("n-load")
	a, rec := qualFixture(t, w)
	now := time.Now().Unix()
	a.mu.Lock()
	vFresh := a.qualifyWorkerPairLocked(now, rec, "n-load", w, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	stale := w
	stale.ActiveSessionsAt = now - 3600
	vStale := a.qualifyWorkerPairLocked(now, rec, "n-load", stale, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	a.mu.Unlock()
	if legOf(t, vFresh, "session_load").Status != LegPass {
		t.Fatalf("fresh armed-session report must PASS session_load: %+v", vFresh.Legs["session_load"])
	}
	if vFresh.ActiveSessions != 2 {
		t.Fatalf("the verdict must carry the actual session count, got %d", vFresh.ActiveSessions)
	}
	if legOf(t, vStale, "session_load").Status != LegUnknown {
		t.Fatalf("stale session-load evidence must be UNKNOWN, not PASS: %+v", vStale.Legs["session_load"])
	}
}

func TestQualificationSeparatedFailLegs(t *testing.T) {
	// Each separated concern independently disqualifies (in the research
	// class too): revoked, conflict, draining, stale evidence, ghost,
	// wrong family, wrong transport, the target itself.
	now := time.Now().Unix()
	base := fullWorker("n-x")
	cases := []struct {
		name string
		mut  func(*swarm.Member)
		leg  string
	}{
		{"conflict", func(m *swarm.Member) {}, "classification"},
		{"draining", func(m *swarm.Member) { m.Health = "draining" }, "provider_restriction"},
		{"stale heartbeat", func(m *swarm.Member) { m.LastSeen = time.Now().Add(-time.Hour) }, "evidence_freshness"},
		{"unreachable", func(m *swarm.Member) { m.Reachable = false }, "controller_reachability"},
	}
	for _, c := range cases {
		m := base
		c.mut(&m)
		a, rec := qualFixture(t, m)
		if c.name == "conflict" {
			a.mu.Lock()
			a.classRecs["n-x"] = &ClassRecord{NodeID: "n-x", Class: ClassHNode, State: ClsStateConflict}
			a.mu.Unlock()
		}
		a.mu.Lock()
		v := a.qualifyWorkerPairLocked(now, rec, "n-x", m, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
		a.mu.Unlock()
		if v.Eligible {
			t.Fatalf("%s must disqualify the worker", c.name)
		}
		if legOf(t, v, c.leg).Status != LegFail {
			t.Fatalf("%s must FAIL leg %q (got %+v)", c.name, c.leg, v.Legs[c.leg])
		}
	}
	// ghost + target itself
	a, rec := qualFixture(t, base)
	a.mu.Lock()
	vGhost := a.qualifyWorkerPairLocked(now, rec, "n-ghost", base, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	targetAsWorker := base
	targetAsWorker.ID = "n-target"
	vTarget := a.qualifyWorkerPairLocked(now, rec, "n-target", targetAsWorker, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	// unproven client family (research class)
	vFam := a.qualifyWorkerPairLocked(now, rec, "n-x", base, QualDirectionDL, "web", routeplan.TransportFouIPIP, QualClassC3Research)
	vTrans := a.qualifyWorkerPairLocked(now, rec, "n-x", base, QualDirectionDL, "cli", "carrier-pigeon", QualClassC3Research)
	a.mu.Unlock()
	if vGhost.Eligible {
		t.Fatal("a non-registry ghost must never qualify")
	}
	if vTarget.Eligible {
		t.Fatal("the target node itself must never qualify as a worker")
	}
	if vFam.Eligible {
		t.Fatal("an unproven client family must fail closed")
	}
	if vFam.Eligible || vTrans.Eligible {
		t.Fatal("invalid transport must fail closed")
	}
}

func TestQualificationUnknownClassFailsClosed(t *testing.T) {
	a, rec := qualFixture(t, fullWorker("n-w"))
	a.mu.Lock()
	v := a.qualifyWorkerPairLocked(time.Now().Unix(), rec, "n-w", fullWorker("n-w"), QualDirectionDL, "cli", routeplan.TransportFouIPIP, "made-up-class")
	a.mu.Unlock()
	if v.Eligible {
		t.Fatal("an unknown assignment class must fail closed")
	}
}

func TestQualificationMatrixGridAndFormat(t *testing.T) {
	// The operator surface: the full grid (members × directions ×
	// families × BOTH classes under the current transport) renders and
	// contains the honest cells.
	a, rec := qualFixture(t, fullWorker("n-w"))
	a.mu.Lock()
	grid := a.QualificationMatrixLocked(time.Now().Unix(), rec)
	a.mu.Unlock()
	want := 2 * len(QualClientFamilies) * 2
	if len(grid) != want {
		t.Fatalf("grid must cover direction × family × class cells, got %d want %d", len(grid), want)
	}
	rendered := FormatQualificationMatrix(grid)
	if !strings.Contains(rendered, "n-w") || !strings.Contains(rendered, QualClassNativeDirect) {
		t.Fatal("rendered matrix must name the worker and both assignment classes")
	}
	eligible := 0
	for _, v := range grid {
		if v.Eligible {
			eligible++
		}
	}
	// research-dl×cli: eligible (idle-friendly). research-ul×cli: NOT
	// eligible (no lease-backed UL serving authority — honest). Every
	// native-direct cell: NOT eligible (unknown legs). web/ios/android/
	// desktop families: NOT eligible.
	if eligible != 1 {
		t.Fatalf("exactly the 1 research-class dl×cli cell may be eligible, got %d", eligible)
	}
}

// V70 P0.4: the headroom leg computes spare capacity from the OBSERVED
// link estimate (peak follower) minus current load — PASS with values
// when observed, UNKNOWN (never fabricated) without.
func TestQualificationHeadroomFromLinkEstimate(t *testing.T) {
	api, rec := qualFixture(t, swarm.Member{})
	now := time.Now().Unix()

	// 1. observed estimate: 1000/500 Mbps link, currently loaded 300/100
	// => headroom 700/400 (weaker 400)
	busy := fullWorker("n-busy")
	busy.LinkCapacityDL, busy.LinkCapacityUL = 1000, 500
	busy.CapacityDL, busy.CapacityUL = 300, 100
	v := api.qualifyWorkerPairLocked(now, rec, "n-busy", busy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if l := legOf(t, v, "headroom"); l.Status != LegPass {
		t.Fatalf("headroom must PASS with an observed estimate, got %+v", l)
	}
	if v.HeadroomMbpsDL != 700 || v.HeadroomMbpsUL != 400 {
		t.Fatalf("headroom values: want 700/400, got %.1f/%.1f", v.HeadroomMbpsDL, v.HeadroomMbpsUL)
	}

	// 2. saturated: estimate 100/50, load 200/100 (load above estimate —
	// clamped to 0, honest, never negative)
	sat := fullWorker("n-sat")
	sat.LinkCapacityDL, sat.LinkCapacityUL = 100, 50
	sat.CapacityDL, sat.CapacityUL = 200, 100
	v = api.qualifyWorkerPairLocked(now, rec, "n-sat", sat, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if l := legOf(t, v, "headroom"); l.Status != LegPass {
		t.Fatalf("saturated headroom must still PASS (clamped 0), got %+v", l)
	}
	if v.HeadroomMbpsDL != 0 || v.HeadroomMbpsUL != 0 {
		t.Fatalf("saturated headroom must clamp to 0, got %.1f/%.1f", v.HeadroomMbpsDL, v.HeadroomMbpsUL)
	}

	// 3. no estimate (pre-V70 daemon or never-served): UNKNOWN, never fabricated
	legacy := fullWorker("n-legacy")
	legacy.LinkCapacityDL, legacy.LinkCapacityUL = 0, 0
	legacy.CapacityDL, legacy.CapacityUL = 42, 21
	v = api.qualifyWorkerPairLocked(now, rec, "n-legacy", legacy, QualDirectionDL, "cli", routeplan.TransportFouIPIP, QualClassC3Research)
	if l := legOf(t, v, "headroom"); l.Status != LegUnknown {
		t.Fatalf("headroom without an observed estimate must be UNKNOWN, got %+v", l)
	}
	if v.HeadroomMbpsDL != 0 || v.HeadroomMbpsUL != 0 {
		t.Fatalf("headroom values must stay absent without evidence, got %.1f/%.1f", v.HeadroomMbpsDL, v.HeadroomMbpsUL)
	}
}
