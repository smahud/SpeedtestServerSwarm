package control

// steerscheduler_test.go — V64 Workstream A+C regressions: scheduler
// validation, target-identity gating, target-bound lease issuance,
// allow-list enforcement, identity-rotation rebind, and fail-closed
// withdrawal when the target identity goes stale.

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/targetid"
)

func steerTestSetup(t *testing.T, workers []string) (*APIServer, ed25519.PrivateKey) {
	t.Helper()
	dir := t.TempDir()
	a, _, signer := mustAPI(t, dir)
	if err := a.SetSteerScheduler(SteerSchedulerConfig{
		Enabled: true, TargetHostname: "speedtest.lumajangnetworks.my.id",
		TargetServerID: "75239", Workers: workers,
		Transport: routeplan.TransportFouIPIP, Iface: "tunl0",
		LocalPort: 8080, TTL: 240,
	}); err != nil {
		t.Fatal(err)
	}
	return a, signer
}

// injectC3Target writes a fresh serving-eligible target record (the
// keeper's committed state), mimicking one observation cycle.
func injectC3Target(t *testing.T, a *APIServer, signer ed25519.PrivateKey, ip string) targetid.Record {
	t.Helper()
	now := time.Now().Unix()
	rec := targetid.Record{
		Version: targetid.RecordVersion, NetworkID: a.networkID,
		NodeID:        "n-target",
		ServerID:      "75239",
		Hostname:      "speedtest.lumajangnetworks.my.id",
		Port:          8080,
		IPv4:          ip,
		TlsSHA256:     strings.Repeat("cd", 32),
		TlsNotAfter:   now + 86400,
		TlsSANs:       []string{"speedtest.lumajangnetworks.my.id"},
		DnsTTL:        300,
		DnsObservedAt: now,
		DnsResolvers:  []string{"1.1.1.1:53", "8.8.8.8:53"},
		DnsQuorum:     true,
		Reachable:     true,
		Rev:           1,
		IssuedAt:      now,
		ExpiresAt:     now + 300,
		Nonce:         "0123456789abcdef",
	}
	env, err := targetid.SignRecord(signer, rec)
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.c3Target = c3TargetState{Record: rec, Envelope: env}
	if err := a.saveC3TargetLocked(); err != nil {
		t.Fatal(err)
	}
	a.mu.Unlock()
	return rec
}

func pendingSteer(a *APIServer, nodeID string) (pendingOp, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.opsPending[nodeID]
	return p, ok
}

// registerWorker mirrors the production heartbeat path: a scheduled member
// is always a REGISTRY member (the C-3′ eligibility is registry-driven).
func registerWorker(a *APIServer, id string) {
	a.mu.Lock()
	a.members[id] = swarm.Member{ID: swarm.NodeID(id), Endpoint: "https://" + id + ".example:8080", Role: "node", Health: "healthy", Reachable: true}
	a.mu.Unlock()
}

func TestSteerSchedulerValidation(t *testing.T) {
	dir := t.TempDir()
	a, _, _ := mustAPI(t, dir)
	bad := []SteerSchedulerConfig{
		{Enabled: true, TargetHostname: "45.126.249.250", TargetServerID: "75239", Workers: []string{"n-1"}, Transport: routeplan.TransportFouIPIP, Iface: "tunl0"},
		{Enabled: true, TargetHostname: "", TargetServerID: "75239", Workers: []string{"n-1"}, Transport: routeplan.TransportFouIPIP, Iface: "tunl0"},
		{Enabled: true, TargetHostname: "ok.example", TargetServerID: "75239", Workers: []string{"n-1"}, Transport: "gre", Iface: "tunl0"},
		{Enabled: true, TargetHostname: "ok.example", TargetServerID: "75239", Workers: []string{"n-1"}, Transport: routeplan.TransportFouIPIP, Iface: "bad iface"},
		// V65-4.5A: an official target without its Server ID is refused
		{Enabled: true, TargetHostname: "ok.example", Workers: []string{"n-1"}, Transport: routeplan.TransportFouIPIP, Iface: "tunl0"},
		// V65-4.5A: the Server ID must be the numeric Ookla ID
		{Enabled: true, TargetHostname: "ok.example", TargetServerID: "seven-five", Workers: []string{"n-1"}, Transport: routeplan.TransportFouIPIP, Iface: "tunl0"},
	}
	for i, cfg := range bad {
		if err := a.SetSteerScheduler(cfg); err == nil {
			t.Fatalf("case %d: invalid c3 config accepted", i)
		}
	}
	good := SteerSchedulerConfig{Enabled: true, TargetHostname: "ok.example", TargetServerID: "75239", Workers: []string{"n-1"}, Transport: routeplan.TransportVXLAN, Iface: "vx61"}
	if err := a.SetSteerScheduler(good); err != nil {
		t.Fatalf("valid c3 config refused: %v", err)
	}
	// V65-4.6: an EMPTY worker list is now VALID (the default is dynamic
	// registry eligibility — no manual per-node list required)
	goodDyn := SteerSchedulerConfig{Enabled: true, TargetHostname: "ok.example", TargetServerID: "75239", Workers: nil, Transport: routeplan.TransportFouIPIP, Iface: "tunl0"}
	if err := a.SetSteerScheduler(goodDyn); err != nil {
		t.Fatalf("dynamic-eligibility c3 config refused: %v", err)
	}
	// disabled is always fine
	if err := a.SetSteerScheduler(SteerSchedulerConfig{}); err != nil {
		t.Fatal(err)
	}
}

func TestSteerSchedulerNoTargetIdentityIssuesNothing(t *testing.T) {
	a, _ := steerTestSetup(t, []string{"n-scheduler"})
	a.scheduleSteerLocked("n-scheduler", healthyWorker(90, 40), time.Now().Unix())
	if _, ok := pendingSteer(a, "n-scheduler"); ok {
		t.Fatal("steer directive queued WITHOUT an audited target identity (must fail closed)")
	}
}

func TestSteerSchedulerIssuesTargetBoundLease(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-scheduler"})
	registerWorker(a, "n-scheduler")
	rec := injectC3Target(t, a, signer, "45.126.249.250")
	now := time.Now().Unix()
	a.scheduleSteerLocked("n-scheduler", healthyWorker(90, 40), now)

	p, ok := pendingSteer(a, "n-scheduler")
	if !ok {
		t.Fatal("no steer directive queued for an authorized healthy worker")
	}
	if p.Action != swarm.ActionSteerAnnounce {
		t.Fatalf("queued action = %s", p.Action)
	}
	var envSigned swarm.Signed
	if err := json.Unmarshal(p.Env, &envSigned); err != nil {
		t.Fatal(err)
	}
	var d swarm.MaintenanceDirective
	if err := json.Unmarshal(envSigned.Payload, &d); err != nil {
		t.Fatal(err)
	}
	if d.Route == nil {
		t.Fatal("steer directive carries no lease envelope")
	}
	lease, err := routeplan.VerifySteering(signer.Public().(ed25519.PublicKey), *d.Route)
	if err != nil {
		t.Fatalf("steer lease failed verification: %v", err)
	}
	if lease.NodeID != "n-scheduler" {
		t.Fatalf("worker binding = %s", lease.NodeID)
	}
	if lease.TargetHostname != "speedtest.lumajangnetworks.my.id" || lease.TargetServerID != "75239" {
		t.Fatalf("target binding = %+v", lease)
	}
	if lease.VIP != "45.126.249.250" || lease.TargetIdentitySHA != rec.Digest() {
		t.Fatalf("lease not bound to the audited target: vip=%s sha=%.12s want=%.12s", lease.VIP, lease.TargetIdentitySHA, rec.Digest())
	}
	if lease.Iface != "tunl0" || lease.LocalPort != 8080 || lease.Transport != routeplan.TransportFouIPIP {
		t.Fatalf("serving contract = %+v", lease)
	}
	// durable state
	a.mu.Lock()
	iss := a.steers["n-scheduler"]
	a.mu.Unlock()
	if iss.Rev != 1 || iss.TargetSHA != rec.Digest() {
		t.Fatalf("steers state = %+v", iss)
	}
	if _, err := os.Stat(filepath.Join(a.stateDir, steersFile)); err != nil {
		t.Fatalf("%s missing: %v", steersFile, err)
	}
}

func TestSteerSchedulerAllowListEnforced(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-authorized"})
	registerWorker(a, "n-authorized")
	registerWorker(a, "n-stranger")
	registerWorker(a, "n-sick")
	injectC3Target(t, a, signer, "45.126.249.250")
	now := time.Now().Unix()
	// an unauthorized healthy worker gets NOTHING
	a.scheduleSteerLocked("n-stranger", healthyWorker(90, 90), now)
	if _, ok := pendingSteer(a, "n-stranger"); ok {
		t.Fatal("unauthorized worker received a steer lease (allow-list violated)")
	}
	// the target ITSELF is never a C-3' worker (it is the ingress)
	a.mu.Lock()
	targetMember := swarm.Member{ID: "n-target", Role: "node", Health: "healthy", Reachable: true}
	a.members["n-target"] = targetMember
	a.mu.Unlock()
	a.scheduleSteerLocked("n-target", targetMember, now)
	if _, ok := pendingSteer(a, "n-target"); ok {
		t.Fatal("the TARGET itself received a steer lease (it serves via localnode, not DNAT)")
	}
	// an unhealthy authorized worker gets nothing either
	a.scheduleSteerLocked("n-sick", swarm.Member{ID: "n-sick", Role: "node", Health: "down", Reachable: true}, now)
	if _, ok := pendingSteer(a, "n-sick"); ok {
		t.Fatal("unhealthy worker received a steer lease")
	}
}

func TestSteerSchedulerTargetRotationRebinds(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-w"})
	registerWorker(a, "n-w")
	now := time.Now().Unix()
	injectC3Target(t, a, signer, "45.126.249.250")
	a.scheduleSteerLocked("n-w", healthyWorker(50, 50), now)
	// DNS rotation: a NEW identity revision for a NEW address
	a.mu.Lock()
	prevSHA := a.steers["n-w"].TargetSHA
	a.mu.Unlock()
	newRec := injectC3Target(t, a, signer, "203.0.113.200")
	if newRec.Digest() == prevSHA {
		// ensure the record differs (rev bumped inside injectC3Target would be 1
		// again — force rev 2)
		a.mu.Lock()
		r2 := a.c3Target.Record
		r2.Rev = 2
		env2, err := targetid.SignRecord(signer, r2)
		if err != nil {
			t.Fatal(err)
		}
		a.c3Target = c3TargetState{Record: r2, Envelope: env2}
		a.mu.Unlock()
		newRec = r2
	}
	a.scheduleSteerLocked("n-w", healthyWorker(50, 50), time.Now().Unix())
	a.mu.Lock()
	iss := a.steers["n-w"]
	a.mu.Unlock()
	if iss.TargetSHA != newRec.Digest() || iss.VIP != "203.0.113.200" {
		t.Fatalf("target rotation did not rebind the lease: %+v", iss)
	}
	if iss.Rev != 2 {
		t.Fatalf("lease rev must advance on rebind, got %d", iss.Rev)
	}
}

func TestSteerSchedulerStaleTargetWithdraws(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-w"})
	registerWorker(a, "n-w")
	injectC3Target(t, a, signer, "45.126.249.250")
	now := time.Now().Unix()
	a.scheduleSteerLocked("n-w", healthyWorker(50, 50), now)
	if _, ok := pendingSteer(a, "n-w"); !ok {
		t.Fatal("expected initial lease")
	}
	// the identity's DNS window lapses (stale observation)
	a.mu.Lock()
	stale := a.c3Target.Record
	stale.DnsObservedAt = now - 7200
	env, err := targetid.SignRecord(signer, stale)
	if err != nil {
		t.Fatal(err)
	}
	a.c3Target = c3TargetState{Record: stale, Envelope: env}
	a.mu.Unlock()
	a.scheduleSteerLocked("n-w", healthyWorker(50, 50), time.Now().Unix())
	p, ok := pendingSteer(a, "n-w")
	if !ok || p.Action != swarm.ActionSteerWithdraw {
		t.Fatalf("stale target identity must WITHDRAW the worker lease, got %+v", p)
	}
	a.mu.Lock()
	iss := a.steers["n-w"]
	a.mu.Unlock()
	if !iss.Withdrawn {
		t.Fatal("durable state must record the withdrawal")
	}
}

func TestSteerSchedulerRespectsPendingNonSteerDirective(t *testing.T) {
	a, signer := steerTestSetup(t, []string{"n-w"})
	registerWorker(a, "n-w")
	injectC3Target(t, a, signer, "45.126.249.250")
	now := time.Now().Unix()
	// simulate a pending drain directive (non-steer)
	a.mu.Lock()
	a.opsPending["n-w"] = pendingOp{Action: swarm.ActionDrain, OpID: 77, IssuedAt: now, ExpiresAt: now + 900}
	a.mu.Unlock()
	a.scheduleSteerLocked("n-w", healthyWorker(50, 50), now)
	p, ok := pendingSteer(a, "n-w")
	if !ok || p.Action != swarm.ActionDrain {
		t.Fatalf("scheduler must not supersede a pending non-steer directive: %+v", p)
	}
}

func TestResolveTargetNodeIDByEndpoint(t *testing.T) {
	a, _ := steerTestSetup(t, []string{"n-w"})
	a.mu.Lock()
	a.members["n-real-target"] = swarm.Member{
		ID: "n-real-target", Role: "node",
		Endpoint: "https://speedtest.lumajangnetworks.my.id:8080",
	}
	a.mu.Unlock()
	cfg := a.steerCfgCopy()
	if got := a.resolveTargetNodeIDLocked(cfg); got != "n-real-target" {
		t.Fatalf("endpoint match failed: %q", got)
	}
	// V66 P0-02: an explicit binding is VALIDATED, never trusted — it must
	// name a real, unrevoked member whose endpoint advertises the target
	// hostname.
	a.mu.Lock()
	a.members["n-explicit"] = swarm.Member{
		ID: "n-explicit", Role: "node",
		Endpoint: "https://speedtest.lumajangnetworks.my.id:8080",
	}
	a.mu.Unlock()
	cfg.TargetNodeID = "n-explicit"
	if got := a.resolveTargetNodeIDLocked(cfg); got != "n-explicit" {
		t.Fatalf("explicit binding ignored: %q", got)
	}
	// an explicit binding that names a GHOST (not a member) never resolves
	cfg.TargetNodeID = "n-ghost"
	if got := a.resolveTargetNodeIDLocked(cfg); got != "" {
		t.Fatalf("a ghost explicit binding must never resolve, got %q", got)
	}
	// an explicit binding that names a member whose endpoint does NOT
	// advertise the target hostname never resolves (membership alone is
	// not authority to represent the F-Node)
	a.mu.Lock()
	a.members["n-wrong-endpoint"] = swarm.Member{
		ID: "n-wrong-endpoint", Role: "node",
		Endpoint: "https://other.example:8080",
	}
	a.mu.Unlock()
	cfg.TargetNodeID = "n-wrong-endpoint"
	if got := a.resolveTargetNodeIDLocked(cfg); got != "" {
		t.Fatalf("a mismatched explicit binding must never resolve, got %q", got)
	}
	cfg.TargetNodeID = "n-explicit"
	// unknown hostname with NO explicit binding → empty (refuse to issue)
	cfg.TargetHostname = "unknown.example"
	cfg.TargetNodeID = ""
	if got := a.resolveTargetNodeIDLocked(cfg); got != "" {
		t.Fatalf("unknown target must resolve empty, got %q", got)
	}
	// V65-4.5B: a member whose endpoint hostname merely CONTAINS the target
	// hostname as a substring (the old strings.Contains match class) must
	// NEVER steal the target binding — only EXACT host equality matches.
	cfg.TargetHostname = "speedtest.lumajangnetworks.my.id"
	a.mu.Lock()
	a.members["n-suffix-thief"] = swarm.Member{
		ID: "n-suffix-thief", Role: "node",
		Endpoint: "https://notspeedtest.lumajangnetworks.my.id:8080",
	}
	delete(a.members, "n-real-target")
	delete(a.members, "n-explicit") // only the thief (and no exact match) remains
	a.mu.Unlock()
	if got := a.resolveTargetNodeIDLocked(cfg); got != "" {
		t.Fatalf("substring endpoint must not match the target binding, got %q", got)
	}
}

func TestSteerSchedulerDurableAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := api.SetSteerScheduler(SteerSchedulerConfig{
		Enabled: true, TargetHostname: "speedtest.lumajangnetworks.my.id",
		TargetServerID: "75239", Workers: []string{"n-w"}, Transport: routeplan.TransportFouIPIP,
		Iface: "tunl0", LocalPort: 8080, TTL: 240,
	}); err != nil {
		t.Fatal(err)
	}
	// the member must exist durably (the load sweep removes records for
	// members absent from the registry)
	api.mu.Lock()
	api.members["n-w"] = swarm.Member{ID: "n-w", Endpoint: "https://w.example:8080", Role: "node", Health: "healthy"}
	if err := api.saveMembers(); err != nil {
		t.Fatal(err)
	}
	api.mu.Unlock()
	injectC3Target(t, api, signer, "45.126.249.250")
	api.scheduleSteerLocked("n-w", healthyWorker(50, 50), time.Now().Unix())

	// restart on the same state dir: both records survive
	api2, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	api2.mu.Lock()
	iss := api2.steers["n-w"]
	rec := api2.c3Target.Record
	api2.mu.Unlock()
	if iss.VIP != "45.126.249.250" || iss.Rev != 1 || iss.TargetSHA == "" {
		t.Fatalf("steers state lost across restart: %+v", iss)
	}
	if rec.IPv4 != "45.126.249.250" || rec.Hostname != "speedtest.lumajangnetworks.my.id" {
		t.Fatalf("target identity lost across restart: %+v", rec)
	}
}

// keeper regressions: the commit path (compare → sign → persist → audit)
// exercised without network I/O.
func TestC3TargetKeeperCommitRotation(t *testing.T) {
	a, _ := steerTestSetup(t, []string{"n-w"})
	a.mu.Lock()
	a.members["n-target"] = swarm.Member{ID: "n-target", Role: "node",
		Endpoint: "https://speedtest.lumajangnetworks.my.id:8080"}
	a.mu.Unlock()
	now := time.Now().Unix()
	// first observation: a record is signed + persisted
	obs := &targetid.Observation{Hostname: "speedtest.lumajangnetworks.my.id",
		IPv4: "45.126.249.250", TTL: 300, QueriedAt: now, Resolvers: []string{"1.1.1.1:53"},
		Quorum: true}
	tlsID := &targetid.TlsIdentity{SHA256: strings.Repeat("cd", 32),
		NotAfter: now + 86400, SANs: []string{"speedtest.lumajangnetworks.my.id"}}
	a.commitC3Target(a.steerCfgCopy(), obs, tlsID, nil)
	a.mu.Lock()
	rec1 := a.c3Target.Record
	a.mu.Unlock()
	if rec1.Version != targetid.RecordVersion || rec1.IPv4 != "45.126.249.250" || rec1.Rev != 1 {
		t.Fatalf("first commit wrong: %+v", rec1)
	}
	if rec1.NodeID != "n-target" {
		t.Fatalf("target node binding not resolved from the endpoint: %+v", rec1)
	}
	if !rec1.DnsQuorum {
		t.Fatalf("quorum observation must be recorded on the record: %+v", rec1)
	}
	// V65-4.5C: the record's signed life equals its own TTL window (300s),
	// never a synthetic margin
	if rec1.ExpiresAt-rec1.IssuedAt != 300 {
		t.Fatalf("record life must equal the TTL window, got %d", rec1.ExpiresAt-rec1.IssuedAt)
	}
	// identical observation: no re-issue (rev stays 1)
	a.commitC3Target(a.steerCfgCopy(), obs, tlsID, nil)
	a.mu.Lock()
	if a.c3Target.Record.Rev != 1 {
		t.Fatalf("unchanged observation must not bump rev: %d", a.c3Target.Record.Rev)
	}
	a.mu.Unlock()
	// DNS rotation: new address → rev 2, persisted
	obs2 := &targetid.Observation{Hostname: obs.Hostname, IPv4: "203.0.113.200",
		TTL: 300, QueriedAt: time.Now().Unix(), Resolvers: obs.Resolvers, Quorum: true}
	a.commitC3Target(a.steerCfgCopy(), obs2, tlsID, nil)
	a.mu.Lock()
	rec2 := a.c3Target.Record
	a.mu.Unlock()
	if rec2.Rev != 2 || rec2.IPv4 != "203.0.113.200" {
		t.Fatalf("rotation commit wrong: %+v", rec2)
	}
	// quorum LOSS (below-quorum consensus): the record is re-signed with
	// DnsQuorum=false — the honest observation, fail-closed for serving
	obs3 := &targetid.Observation{Hostname: obs.Hostname, IPv4: "203.0.113.200",
		TTL: 300, QueriedAt: time.Now().Unix(), Resolvers: obs.Resolvers, Quorum: false}
	a.commitC3Target(a.steerCfgCopy(), obs3, tlsID, nil)
	a.mu.Lock()
	rec3 := a.c3Target.Record
	a.mu.Unlock()
	if rec3.Rev != 3 || rec3.DnsQuorum {
		t.Fatalf("quorum loss must re-sign the record with DnsQuorum=false: %+v", rec3)
	}
	if err := rec3.ServingEligible(time.Now().Unix()); err == nil {
		t.Fatal("below-quorum record must fail the serving gate")
	}
	// failed observation: record kept, audit only
	a.commitC3Target(a.steerCfgCopy(), nil, nil, fmt.Errorf("resolver down"))
	a.mu.Lock()
	kept := a.c3Target.Record
	a.mu.Unlock()
	if kept.Rev != 3 || kept.IPv4 != "203.0.113.200" {
		t.Fatalf("failed observation must keep the previous record: %+v", kept)
	}
}

func TestSteerSchedulerDynamicEligibilityDefault(t *testing.T) {
	// V65-4.6: an EMPTY worker list (the default) = dynamic eligibility from
	// the controller-SIGNED registry — a healthy, reachable, worker-capable
	// member receives a lease with NO manual list. V67 7.1 CORRECTED
	// semantics: the CapacityEWMA is LOAD evidence, not capability — the
	// proven C-3′ lab path issues leases to IDLE workers, so "online" is
	// insufficient only in the honest sense (membership, health,
	// controller reachability and evidence freshness still gate), while a
	// member with NO measured EWMA is eligible for the research class
	// (idle ≠ incapable) and the verdict records the honest UNKNOWNs.
	a, signer := steerTestSetup(t, nil)
	injectC3Target(t, a, signer, "45.126.249.250")
	a.mu.Lock()
	a.members["n-dyn"] = swarm.Member{ID: "n-dyn", Endpoint: "https://dyn.example:8080", Role: "node", Health: "healthy", Reachable: true,
		CapacityDL: 100, CapacityUL: 40, ActiveSessions: 3, ActiveSessionsAt: time.Now().Unix(), LastSeen: time.Now()}
	a.members["n-idle"] = swarm.Member{ID: "n-idle", Endpoint: "https://idle.example:8080", Role: "node", Health: "healthy", Reachable: true,
		LastSeen: time.Now()}
	a.members["n-stale"] = swarm.Member{ID: "n-stale", Endpoint: "https://stale.example:8080", Role: "node", Health: "healthy", Reachable: true,
		CapacityDL: 100, CapacityUL: 40, LastSeen: time.Now().Add(-time.Hour)}
	a.mu.Unlock()
	a.scheduleSteerLocked("n-dyn", swarm.Member{ID: "n-dyn", Role: "node", Health: "healthy", Reachable: true,
		CapacityDL: 100, CapacityUL: 40, LastSeen: time.Now()}, time.Now().Unix())
	if _, ok := pendingSteer(a, "n-dyn"); !ok {
		t.Fatal("dynamic (registry) eligibility must issue a lease to a healthy reachable member with fresh evidence")
	}
	// V67 7.1: an IDLE member (no measured EWMA — the EWMA decays to 0
	// when idle) is eligible in the research class: the C-3′ lab path
	// (C01/C12/C02/C012 green) issues leases to idle workers. The V66
	// "online != qualified" inversion (busy looked MORE qualified) is
	// corrected: authorization/health/reach/freshness still gate.
	a.scheduleSteerLocked("n-idle", swarm.Member{ID: "n-idle", Role: "node", Health: "healthy", Reachable: true, LastSeen: time.Now()}, time.Now().Unix())
	if _, ok := pendingSteer(a, "n-idle"); !ok {
		t.Fatal("an idle healthy member must receive a steer lease in the research class (V67 7.1: EWMA is load, not capability)")
	}
	// STALE heartbeat evidence (an hour old) still never qualifies.
	a.scheduleSteerLocked("n-stale", swarm.Member{ID: "n-stale", Role: "node", Health: "healthy", Reachable: true,
		CapacityDL: 100, CapacityUL: 40, LastSeen: time.Now().Add(-time.Hour)}, time.Now().Unix())
	if _, ok := pendingSteer(a, "n-stale"); ok {
		t.Fatal("a member with stale capability evidence must never receive a steer lease (evidence must be fresh)")
	}
	// a node NOT in the registry (ghost) is never eligible — the explicit
	// allow-list can only RESTRICT, never conjure authority
	a.scheduleSteerLocked("n-ghost", swarm.Member{ID: "n-ghost", Role: "node", Health: "healthy", Reachable: true, CapacityDL: 100, LastSeen: time.Now()}, time.Now().Unix())
	if _, ok := pendingSteer(a, "n-ghost"); ok {
		t.Fatal("a non-registry node must never receive a steer lease")
	}
}

func TestC3TargetRevalidationOnConfig(t *testing.T) {
	// V65-4.5E: a persisted target record is re-verified (signature, network,
	// target triple, serving gates) when the scheduler config installs — a
	// mismatched/stale persisted record is discarded, never trusted by
	// deserialization alone.
	dir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	rec := targetid.Record{
		Version: targetid.RecordVersion, NetworkID: api.networkID,
		NodeID: "n-target", ServerID: "75239", Hostname: "speedtest.lumajangnetworks.my.id",
		Port: 8080, IPv4: "45.126.249.250",
		TlsSHA256: strings.Repeat("cd", 32), TlsNotAfter: now + 86400,
		DnsTTL: 300, DnsObservedAt: now, DnsResolvers: []string{"1.1.1.1:53", "8.8.8.8:53"},
		DnsQuorum: true, Reachable: true, Rev: 1, IssuedAt: now, ExpiresAt: now + 300,
		Nonce: "0123456789abcdef",
	}
	env, err := targetid.SignRecord(signer, rec)
	if err != nil {
		t.Fatal(err)
	}
	api.mu.Lock()
	api.c3Target = c3TargetState{Record: rec, Envelope: env}
	if err := api.saveC3TargetLocked(); err != nil {
		t.Fatal(err)
	}
	api.mu.Unlock()
	// matching config: the record survives re-validation
	if err := api.SetSteerScheduler(SteerSchedulerConfig{Enabled: true,
		TargetHostname: "speedtest.lumajangnetworks.my.id", TargetServerID: "75239",
		Transport: routeplan.TransportFouIPIP, Iface: "tunl0", LocalPort: 8080, TTL: 240}); err != nil {
		t.Fatal(err)
	}
	api.mu.Lock()
	kept := api.c3Target.Record
	api.mu.Unlock()
	if kept.Rev != 1 || kept.IPv4 != "45.126.249.250" {
		t.Fatalf("matching config must keep the valid persisted record: %+v", kept)
	}
	// a DIFFERENT target config: the persisted record is rejected
	if err := api.SetSteerScheduler(SteerSchedulerConfig{Enabled: true,
		TargetHostname: "kudus.an-group.my.id", TargetServerID: "16143",
		Transport: routeplan.TransportFouIPIP, Iface: "tunl0", LocalPort: 8080, TTL: 240}); err != nil {
		t.Fatal(err)
	}
	api.mu.Lock()
	dropped := api.c3Target.Record
	api.mu.Unlock()
	if dropped.Version != 0 {
		t.Fatalf("persisted record for a different target must be discarded: %+v", dropped)
	}
}
