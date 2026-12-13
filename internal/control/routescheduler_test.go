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

func pendingRoute(a *APIServer, nodeID string) (pendingOp, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.opsPending[nodeID]
	return p, ok
}

func TestRouteSchedulerIssuesCapacityWeightedLease(t *testing.T) {
	a, signer := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	a.scheduleRouteLocked("n-scheduler", healthyWorker(90, 40), now)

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
	// V17b: the fleet clamp applies — a single-worker fleet clamps the
	// capacity weight (NormalizeWeight(90,40)=5) to MaxFleetWeightRatio x the
	// default floor (4x1) so a lone busy worker can never run away.
	wantW := routeplan.NormalizeWeight(90, 40)
	if maxW := routeplan.MaxFleetWeightRatio * routeplan.MinWeight; wantW > maxW {
		wantW = maxW
	}
	if lease.Weight != wantW {
		t.Fatalf("weight = %d, want %d", lease.Weight, wantW)
	}
	if lease.ExpiresAt != now+240 {
		t.Fatalf("expiry = %d", lease.ExpiresAt)
	}
	// durable scheduler state
	a.mu.Lock()
	iss := a.routes["n-scheduler"]
	a.mu.Unlock()
	if iss.Rev != 1 || iss.Weight != lease.Weight {
		t.Fatalf("routes state = %+v", iss)
	}
	if _, err := os.Stat(filepath.Join(a.stateDir, "routes.json")); err != nil {
		t.Fatalf("routes.json missing: %v", err)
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
	// V17c: the weight-change reissue must be past the anti-churn cooldown
	a.mu.Lock()
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: 1, Weight: 2, IssuedAt: now - WeightReissueCooldownSec - 5, ExpiresAt: now + 240}
	a.mu.Unlock()
	// capacity grew 90->500: weight moves >= 2 steps -> reissue
	a.scheduleRouteLocked("n-scheduler", healthyWorker(500, 100), now)
	if p, ok := pendingRoute(a, "n-scheduler"); !ok || p.Action != swarm.ActionRouteAnnounce {
		t.Fatalf("weight-change reissue missing: %+v ok=%v", p, ok)
	}
	// a tiny change (below the 2-step threshold) must NOT churn the fabric.
	// V17b: the recorded weight is the fleet-CLAMPED weight (single-worker
	// fleet -> MaxFleetWeightRatio), and the 505-capacity re-clamp produces
	// the same value: no delta, no churn.
	a.mu.Lock()
	a.routes["n-scheduler"] = routeIssue{VIP: "198.51.100.100", Rev: 2, Weight: routeplan.MaxFleetWeightRatio, IssuedAt: now - WeightReissueCooldownSec - 5, ExpiresAt: now + 240}
	delete(a.opsPending, "n-scheduler")
	a.mu.Unlock()
	a.scheduleRouteLocked("n-scheduler", healthyWorker(505, 100), now)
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

// TestRouteSchedulerRevokedRecordDroppedAtLoad (V16-14 regression): a
// REVOKED member's scheduler record is cleaned up when routes.json is
// loaded — it can never be re-issued and previously accumulated forever.
// An absent-but-not-revoked entry is deliberately kept.
func TestRouteSchedulerRevokedRecordDroppedAtLoad(t *testing.T) {
	dir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	// one healthy member, one revoked member, plus a route record for a
	// member id that does not exist at all
	mf := membersFile{Members: []swarm.Member{
		{ID: "n-live", Role: "node", Health: "healthy", Reachable: true, LastSeen: time.Now()},
		{ID: "n-gone", Role: "node", Health: "revoked", Reachable: false, LastSeen: time.Now()},
	}}
	mb, _ := json.Marshal(mf)
	if err := os.WriteFile(filepath.Join(dir, "members.json"), mb, 0o600); err != nil {
		t.Fatal(err)
	}
	routes := map[string]routeIssue{
		"n-live":    {VIP: "198.51.100.100", Rev: 1, Weight: 5, IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Unix() + 240},
		"n-gone":    {VIP: "198.51.100.100", Rev: 3, Weight: 5, IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Unix() + 240},
		"n-anomaly": {VIP: "198.51.100.100", Rev: 9, Weight: 5, IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Unix() + 240},
	}
	rb, _ := json.Marshal(routes)
	if err := os.WriteFile(filepath.Join(dir, routesFile), rb, 0o600); err != nil {
		t.Fatal(err)
	}

	a, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.routes["n-gone"]; ok {
		t.Fatal("revoked member's scheduler record survived the load (stale accumulation)")
	}
	if _, ok := a.routes["n-live"]; !ok {
		t.Fatal("live member's scheduler record was wrongly dropped")
	}
	if _, ok := a.routes["n-anomaly"]; !ok {
		t.Fatal("absent-but-not-revoked record was destroyed on an anomaly (kept deliberately)")
	}
	// the cleanup was persisted
	b, _ := os.ReadFile(filepath.Join(dir, routesFile))
	var persisted map[string]routeIssue
	_ = json.Unmarshal(b, &persisted)
	if _, ok := persisted["n-gone"]; ok {
		t.Fatal("revoked member's record not removed from routes.json")
	}
}

// TestRouteSchedulerRollbackOnRoutesPersistFailure (V16-04 regression):
// when routes.json cannot be persisted after a directive was queued, BOTH
// sides roll back — the routes entry AND the persisted pending directive —
// so memory, routes.json and ops.json stay consistent.
func TestRouteSchedulerRollbackOnRoutesPersistFailure(t *testing.T) {
	a, _ := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// first issue at the minimum weight (idle worker) so the V17b fleet
	// clamp still leaves a >=2-step delta for the heavy re-issue below;
	// age the record past the V17c weight-reissue cooldown so the delta is
	// actually eligible to re-issue
	a.scheduleRouteLocked("n-scheduler", healthyWorker(10, 5), now)
	a.mu.Lock()
	iss := a.routes["n-scheduler"]
	iss.IssuedAt = now - WeightReissueCooldownSec - 5
	a.routes["n-scheduler"] = iss
	a.mu.Unlock()
	issued := func() routeIssue {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.routes["n-scheduler"]
	}
	first := issued()
	if first.Rev == 0 {
		t.Fatal("precondition: first lease not issued")
	}

	// make routes.json unwritable in the server's REAL state dir: replace
	// it with a directory so the atomic rename fails
	routesPath := filepath.Join(a.stateDir, routesFile)
	os.Remove(routesPath)
	if err := os.Mkdir(routesPath, 0o700); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(routesPath)

	// trigger a re-issue (weight change >= 2 steps)
	heavy := healthyWorker(90, 40)
	heavy.CapacityDL, heavy.CapacityUL = 400, 400
	a.scheduleRouteLocked("n-scheduler", heavy, now)

	// the routes entry rolled back to the previous rev (not the new one)
	got := issued()
	if got.Rev != first.Rev {
		t.Fatalf("routes entry not rolled back: rev %d, want %d", got.Rev, first.Rev)
	}
	// the pending directive was REMOVED and that removal persisted —
	// ops.json must not carry the un-issued directive
	if _, ok := pendingRoute(a, "n-scheduler"); ok {
		t.Fatal("pending directive survived the routes-persist rollback (ops.json inconsistency)")
	}
}

// TestRouteSchedulerWeightBoundedSkew (V17b regression): capacity-derived
// weights are fleet-clamped to MaxFleetWeightRatio x the minimum issued
// weight. The measured-throughput rule is self-fulfilling — the worker
// that attracts the first traffic is the only one measuring capacity — so
// an unbounded linear rule starves the peers (observed live in the V17 CI
// lab: weight 256 vs 1 pinned every session onto one worker). With the
// clamp the busy worker saturates at 4x the idle peers' weight, keeping a
// ~20% flow share available to them so they can measure and converge.
func TestRouteSchedulerWeightBoundedSkew(t *testing.T) {
	a, signer := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// two already-issued idle workers at weight 1
	a.mu.Lock()
	a.routes["n-idle1"] = routeIssue{VIP: "198.51.100.100", Rev: 1, Weight: 1, IssuedAt: now, ExpiresAt: now + 240}
	a.routes["n-idle2"] = routeIssue{VIP: "198.51.100.100", Rev: 1, Weight: 1, IssuedAt: now, ExpiresAt: now + 240}
	a.mu.Unlock()

	// a busy worker reports 25 Gbps measured both directions — the
	// unclamped min(DL,UL) weight would be 2501 -> clamped to MaxWeight 256
	// -> fleet-clamped to 4x the idle minimum = 4.
	busy := healthyWorker(25000, 25000)
	busy.ID = "n-busy"
	a.scheduleRouteLocked("n-busy", busy, now)

	p, ok := pendingRoute(a, "n-busy")
	if !ok {
		t.Fatal("no lease queued for the busy worker")
	}
	var envSigned swarm.Signed
	if err := json.Unmarshal(p.Env, &envSigned); err != nil {
		t.Fatal(err)
	}
	var d swarm.MaintenanceDirective
	if err := json.Unmarshal(envSigned.Payload, &d); err != nil {
		t.Fatal(err)
	}
	lease, err := routeplan.VerifyLease(signer.Public().(ed25519.PublicKey), *d.Route)
	if err != nil {
		t.Fatalf("lease verification: %v", err)
	}
	if lease.Weight != routeplan.MaxFleetWeightRatio {
		t.Fatalf("busy worker weight = %d, want the fleet-clamped %d (anti-monopoly)", lease.Weight, routeplan.MaxFleetWeightRatio)
	}
}

// TestRouteSchedulerWeightConvergesWhenAllMeasured (V17b): when every
// worker measures capacity, the fleet minimum rises with them, so the
// clamp follows the fleet upward (bounded 4:1 proportional, not a fixed
// ceiling).
func TestRouteSchedulerWeightConvergesWhenAllMeasured(t *testing.T) {
	a, signer := routeTestSetup(t, true, "198.51.100.100")
	now := time.Now().Unix()
	// all three workers already issued at weight 64 (all measured)
	a.mu.Lock()
	for _, id := range []string{"n-a", "n-b", "n-c"} {
		a.routes[id] = routeIssue{VIP: "198.51.100.100", Rev: 1, Weight: 64, IssuedAt: now, ExpiresAt: now + 240}
	}
	a.mu.Unlock()
	// n-a heartbeats with a big capacity: unclamped 256, fleet-clamped
	// 4x64 = 256 — allowed (fleet min rose).
	busy := healthyWorker(25000, 25000)
	busy.ID = "n-a"
	// force a re-issue via expiry proximity
	a.mu.Lock()
	iss := a.routes["n-a"]
	iss.ExpiresAt = now + 10 // within refresh window
	a.routes["n-a"] = iss
	a.mu.Unlock()
	a.scheduleRouteLocked("n-a", busy, now)

	p, ok := pendingRoute(a, "n-a")
	if !ok {
		t.Fatal("no refresh lease queued")
	}
	var envSigned swarm.Signed
	if err := json.Unmarshal(p.Env, &envSigned); err != nil {
		t.Fatal(err)
	}
	var d swarm.MaintenanceDirective
	if err := json.Unmarshal(envSigned.Payload, &d); err != nil {
		t.Fatal(err)
	}
	lease, err := routeplan.VerifyLease(signer.Public().(ed25519.PublicKey), *d.Route)
	if err != nil {
		t.Fatal(err)
	}
	if lease.Weight != 256 {
		t.Fatalf("fleet-converged weight = %d, want 256 (4x64 allowed)", lease.Weight)
	}
}
