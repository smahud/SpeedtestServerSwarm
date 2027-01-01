package control

// V15 route-scheduler tests (routescheduler.go): the automatic, capacity-
// weighted, fail-closed lease issuance that runs on every heartbeat.

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func routeTestSetup(t *testing.T, enabled bool, vip string) (*APIServer, ed25519.PrivateKey) {
	t.Helper()
	dir := t.TempDir()
	a, _, signer := mustAPI(t, dir)
	if err := a.SetRouteScheduler(RouteSchedulerConfig{
		Enabled: enabled, VIP: vip, PrefixLen: 32, Iface: "lo", TTL: 240,
	}); err != nil {
		t.Fatal(err)
	}
	return a, signer
}

func healthyWorker(capDL, capUL float64) swarm.Member {
	return swarm.Member{
		ID: "n-scheduler", Role: "node", Health: "healthy", Reachable: true,
		CapacityDL: capDL, CapacityUL: capUL, LastSeen: time.Now(),
	}
}

// capableWorker: a healthy worker WITH an observed link-capacity estimate
// (V70 P0.4: the peak follower). linkDL/UL = estimate; loadDL/UL = the
// current load EWMA (the legacy capacity fields).
func capableWorker(linkDL, loadDL, linkUL, loadUL float64) swarm.Member {
	w := healthyWorker(loadDL, loadUL)
	w.LinkCapacityDL, w.LinkCapacityUL = linkDL, linkUL
	return w
}

func pendingRoute(a *APIServer, nodeID string) (pendingOp, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.opsPending[nodeID]
	return p, ok
}

func TestRouteSchedulerIssuesHeadroomWeightedLease(t *testing.T) {
	a, signer := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// V70 P0.4: the weight follows HEADROOM (link estimate - load). This
	// worker: estimate 1000/500, load 90/40 => spare 910/460 => the
	// weaker spare (460) bounds the share.
	a.scheduleRouteLocked("n-scheduler", capableWorker(1000, 90, 500, 40), now)

	p, ok := pendingRoute(a, "n-scheduler")
	if !ok {
		t.Fatal("no route directive queued for a healthy reachable worker")
	}
	if p.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("queued action = %s", p.Action)
	}
	// decode the Signed directive envelope -> directive -> lease envelope
	var envSigned swarm.Signed
	if err := json.Unmarshal(p.Env, &envSigned); err != nil {
		t.Fatal(err)
	}
	var d swarm.MaintenanceDirective
	if err := json.Unmarshal(envSigned.Payload, &d); err != nil {
		t.Fatal(err)
	}
	if d.Route == nil {
		t.Fatal("route directive carries no lease envelope")
	}
	lease, err := routeplan.VerifyLease(signer.Public().(ed25519.PublicKey), *d.Route)
	if err != nil {
		t.Fatalf("lease failed verification: %v", err)
	}
	if lease.VIP != "198.51.100.100" || lease.NodeID != "n-scheduler" || lease.Iface != "lo" {
		t.Fatalf("lease = %+v", lease)
	}
	if lease.Weight != routeplan.NormalizeHeadroom(1000, 90, 500, 40) {
		t.Fatalf("weight = %d, want %d (headroom)", lease.Weight, routeplan.NormalizeHeadroom(1000, 90, 500, 40))
	}
	if lease.ExpiresAt != now+240 {
		t.Fatalf("expiry = %d", lease.ExpiresAt)
	}
	// durable scheduler state (checked before the legacy-worker reissue
	// below bumps the revision)
	a.mu.Lock()
	iss := a.routes["n-scheduler"]
	a.mu.Unlock()
	if iss.Rev != 1 || iss.Weight != lease.Weight {
		t.Fatalf("routes state = %+v", iss)
	}
	if _, err := os.Stat(filepath.Join(a.stateDir, "routes.json")); err != nil {
		t.Fatalf("routes.json missing: %v", err)
	}
	// a worker with NO observed estimate (pre-V70 daemon / never served)
	// honestly maps to the floor — even while busy
	a.mu.Lock()
	delete(a.routes, "n-scheduler")
	delete(a.opsPending, "n-scheduler")
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", healthyWorker(90, 40), now)
	p2, ok := pendingRoute(a, "n-scheduler")
	if !ok {
		t.Fatal("legacy worker (no estimate) must still receive a lease (MinWeight)")
	}
	var env2 swarm.Signed
	if err := json.Unmarshal(p2.Env, &env2); err != nil {
		t.Fatal(err)
	}
	var d2 swarm.MaintenanceDirective
	if err := json.Unmarshal(env2.Payload, &d2); err != nil {
		t.Fatal(err)
	}
	lease2, err := routeplan.VerifyLease(signer.Public().(ed25519.PublicKey), *d2.Route)
	if err != nil {
		t.Fatal(err)
	}
	if lease2.Weight != routeplan.MinWeight {
		t.Fatalf("legacy busy worker must get MinWeight, got %d", lease2.Weight)
	}
}
func TestRouteSchedulerRefusesIneligibleAndWithdraws(t *testing.T) {
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()

	// unreachable: no lease
	m := healthyWorker(50, 50)
	m.Reachable = false
	a.scheduleRouteLocked("n-scheduler", m, now)
	if _, ok := pendingRoute(a, "n-scheduler"); ok {
		t.Fatal("lease issued for an unreachable member")
	}
	// draining/suspect: no lease
	m2 := healthyWorker(50, 50)
	m2.Health = "draining"
	a.scheduleRouteLocked("n-scheduler", m2, now)
	if _, ok := pendingRoute(a, "n-scheduler"); ok {
		t.Fatal("lease issued for a draining member")
	}
	// healthy: lease
	a.scheduleRouteLocked("n-scheduler", healthyWorker(50, 50), now)
	if _, ok := pendingRoute(a, "n-scheduler"); !ok {
		t.Fatal("healthy worker got no lease")
	}
	// simulate the issued state, then lose eligibility: withdraw must be queued
	a.mu.Lock()
	issued := a.routes["n-scheduler"]
	issued.ExpiresAt = now + 240
	a.routes["n-scheduler"] = issued
	a.mu.Unlock()
	m3 := healthyWorker(50, 50)
	m3.Health = "offline"
	a.scheduleRouteLocked("n-scheduler", m3, now)
	p, ok := pendingRoute(a, "n-scheduler")
	if !ok || p.Action != swarm.ActionRouteWithdraw {
		t.Fatalf("withdraw not queued: %+v ok=%v", p, ok)
	}
	a.mu.Lock()
	w := a.routes["n-scheduler"].Withdrawn
	a.mu.Unlock()
	if !w {
		t.Fatal("scheduler state not marked withdrawn")
	}
}

func TestRouteSchedulerRespectsPendingNonRouteDirective(t *testing.T) {
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// a drain directive in flight: the route scheduler must not supersede it
	a.mu.Lock()
	a.opsPending["n-scheduler"] = pendingOp{Action: swarm.ActionDrain, OpID: 9, IssuedAt: now, ExpiresAt: now + 600}
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", healthyWorker(50, 50), now)
	a.mu.Lock()
	p := a.opsPending["n-scheduler"]
	a.mu.Unlock()
	if p.Action != swarm.ActionDrain {
		t.Fatalf("drain directive superseded by route scheduler: %+v", p)
	}
}

func TestRouteSchedulerRefreshNearExpiry(t *testing.T) {
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// an existing lease with only 30s of life left (TTL 240, refresh at 120)
	a.mu.Lock()
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: 3, Weight: 5, IssuedAt: now - 210, ExpiresAt: now + 30}
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", healthyWorker(90, 40), now)
	p, ok := pendingRoute(a, "n-scheduler")
	if !ok || p.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("refresh not queued: %+v ok=%v", p, ok)
	}
	a.mu.Lock()
	rev := a.routes["n-scheduler"].Rev
	a.mu.Unlock()
	if rev != 4 {
		t.Fatalf("refresh rev = %d, want 4 (monotonic)", rev)
	}
}

func TestRouteSchedulerOpIdsMonotonic(t *testing.T) {
	// Regression (found live in the C1 lab run): the scheduler must CONSUME
	// an op id per directive (single-writer contract with queueDirective-
	// Locked). Reusing an id would make the node-side F22 replay guard
	// refuse every auto lease after the first — renewals would never apply.
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	node := healthyWorker(90, 40)

	// first issuance
	a.scheduleRouteLocked("n-scheduler", node, now)
	p1, ok := pendingRoute(a, "n-scheduler")
	if !ok || p1.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("first issue missing: %+v ok=%v", p1, ok)
	}
	// simulate the node acking the first directive, then trigger a refresh
	a.mu.Lock()
	delete(a.opsPending, "n-scheduler")
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: p1.OpID, Weight: 9,
		IssuedAt: now - 210, ExpiresAt: now + 30}
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", node, now)
	p2, ok := pendingRoute(a, "n-scheduler")
	if !ok || p2.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("refresh issue missing: %+v ok=%v", p2, ok)
	}
	if p2.OpID <= p1.OpID {
		t.Fatalf("scheduler reused op id: first=%d second=%d (replay guard would refuse the renewal)", p1.OpID, p2.OpID)
	}
	// the durable ops file must carry the advanced counter so a controller
	// restart cannot hand out already-consumed ids either
	a.mu.Lock()
	next := a.opsNext
	a.mu.Unlock()
	b, err := os.ReadFile(a.opsPath())
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		NextOpID int64 `json:"next_op_id"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if f.NextOpID < next {
		t.Fatalf("durable next_op_id=%d < in-memory opsNext=%d", f.NextOpID, next)
	}
}

func TestRouteSchedulerWeightChangeReissues(t *testing.T) {
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	a.mu.Lock()
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: 1, Weight: 2, IssuedAt: now, ExpiresAt: now + 240}
	a.mu.Unlock()
	// V70 P0.4: headroom GREW (the load dropped 500->100 while the
	// estimate held): weight moves >= 2 steps -> reissue
	a.scheduleRouteLocked("n-scheduler", capableWorker(600, 100, 600, 100), now)
	if p, ok := pendingRoute(a, "n-scheduler"); !ok || p.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("weight-change reissue missing: %+v ok=%v", p, ok)
	}
	// a tiny change (below the 2-step threshold) must NOT churn the fabric
	// headroom 500/500 vs 505/500: NormalizeWeight caps both at the bound
	a.mu.Lock()
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: 2, Weight: routeplan.NormalizeHeadroom(600, 100, 600, 100), IssuedAt: now, ExpiresAt: now + 240}
	delete(a.opsPending, "n-scheduler")
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", capableWorker(605, 100, 600, 100), now)
	if _, ok := pendingRoute(a, "n-scheduler"); ok {
		t.Fatal("immaterial weight change reissued the lease (churn)")
	}
}

func TestRouteSchedulerDisabledAndBadVIP(t *testing.T) {
	// disabled: nothing ever queued
	a, _ := routeTestSetup(t, false, "")
	a.scheduleRouteLocked("n-scheduler", healthyWorker(50, 50), time.Now().Unix())
	if _, ok := pendingRoute(a, "n-scheduler"); ok {
		t.Fatal("disabled scheduler issued a lease")
	}
	// bad VIP: configuration fails closed
	b, _, _ := mustAPI(t, t.TempDir())
	if err := b.SetRouteScheduler(RouteSchedulerConfig{Enabled: true, VIP: "127.0.0.1", PrefixLen: 32, Iface: "lo"}); err == nil {
		t.Fatal("loopback VIP accepted by scheduler config")
	}
	if err := b.SetRouteScheduler(RouteSchedulerConfig{Enabled: true, VIP: "not-an-ip", PrefixLen: 32}); err == nil {
		t.Fatal("malformed VIP accepted by scheduler config")
	}
}

func TestRouteSchedulerDurableAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := api.SetRouteScheduler(RouteSchedulerConfig{Enabled: true, VIP: "198.51.100.100", PrefixLen: 32, Iface: "lo", TTL: 240}); err != nil {
		t.Fatal(err)
	}
	// the member must exist durably (the V16-14 stale sweep removes
	// scheduler records for members absent from the registry)
	api.mu.Lock()
	api.members["n-scheduler"] = swarm.Member{ID: "n-scheduler", Endpoint: "https://h.example:8080", Role: "node", Health: "healthy"}
	if err := api.saveMembers(); err != nil {
		t.Fatal(err)
	}
	api.mu.Unlock()
	now := time.Now().Unix()
	api.scheduleRouteLocked("n-scheduler", healthyWorker(90, 40), now)
	api.mu.Lock()
	rev := api.routes["n-scheduler"].Rev
	api.mu.Unlock()

	// restart on the same state dir: the issued record survives
	api2, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := api2.SetRouteScheduler(RouteSchedulerConfig{Enabled: true, VIP: "198.51.100.100", PrefixLen: 32, Iface: "lo", TTL: 240}); err != nil {
		t.Fatal(err)
	}
	api2.mu.Lock()
	iss := api2.routes["n-scheduler"]
	api2.mu.Unlock()
	if iss.Rev != rev || iss.Weight == 0 {
		t.Fatalf("scheduler state lost across restart: %+v", iss)
	}
}
