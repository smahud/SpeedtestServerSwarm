package control

// steerscheduler.go — V64 Workstreams A+C: the controller-side C-3′
// target-identity keeper and TARGET-BOUND steering-lease scheduler.
//
// Two cooperating pieces, both controller-authoritative:
//
//  1. The TARGET-IDENTITY KEEPER (Workstream A): periodically resolves the
//     official target hostname from MULTIPLE vantage points (the host's
//     own resolvers + independent public resolvers — split-horizon/
//     poisoning disagreement fails CLOSED), probes the resolved address
//     with a FULL-VERIFICATION TLS handshake, and re-signs the audited
//     targetid.Record (monotonic rev, bounded life, nonce). The record is
//     durable (c3_target.json) and every steering lease binds to its
//     revision by sha256 digest. DNS is never trusted alone: an address
//     that does not serve the target's TLS identity is never recorded as
//     serving-eligible.
//
//  2. The STEERING SCHEDULER (Workstream C): on every accepted heartbeat,
//     each OPERATOR-AUTHORIZED worker (explicit NodeID allow-list —
//     source-address serving authority is granted per worker, never by
//     membership alone; the TARGET itself is excluded — it IS the ingress)
//     receives (or has refreshed) a signed SteeringLease bound to the
//     fresh target identity; a worker that loses eligibility has its lease
//     withdrawn; a target identity that goes stale/expired/unreachable
//     withdraws EVERY lease (fail closed — a DNS-moved address is never
//     served by the swarm).
//
// The scheduler never touches payload and never provisions the ingress
// side (the target node's own per-connection steering stays host
// configuration under the V61 recipe; UL inbound transit remains
// research-only per the V63 reference lock).

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/targetid"
)

// SteerSchedulerConfig is the operator-wired C-3′ scheduler policy.
type SteerSchedulerConfig struct {
	Enabled        bool
	TargetHostname string   // the OFFICIAL registered FQDN (never an IP)
	TargetServerID string   // official Ookla Server ID (REQUIRED: serving-eligible records carry it)
	TargetNodeID   string   // optional explicit binding (else matched by endpoint)
	Workers        []string // OPTIONAL operator override: explicit worker NodeID allow-list. Empty (default) = dynamic eligibility from the controller-SIGNED registry (V65-4.6: taxonomy + capability + health + reachability; no manual per-node lists)
	Transport      string   // fou-ipip | vxlan | direct (NO default: explicit operator choice, research-only paths)
	Iface          string   // the steering iface the lease authorizes on the worker
	LocalPort      int      // worker daemon measurement port
	TTL            int64    // lease lifetime seconds
}

// steerIssue is the durable per-worker steering record (c3_steers.json).
type steerIssue struct {
	VIP       string `json:"vip"`
	Rev       int64  `json:"rev"`
	Weight    int    `json:"weight"`
	IssuedAt  int64  `json:"issued_at"`
	ExpiresAt int64  `json:"expires_at"`
	Withdrawn bool   `json:"withdrawn,omitempty"`
	TargetRev int64  `json:"target_rev"`
	TargetSHA string `json:"target_sha256"`
}

const (
	steersFile    = "c3_steers.json"
	c3TargetFile  = "c3_target.json"
	c3KeeperEvery = 30 * time.Second // keeper cadence (bounded by the record's own TTL window)
)

// c3TargetState is the durable keeper state.
type c3TargetState struct {
	Record   targetid.Record   `json:"record"`
	Envelope targetid.Envelope `json:"envelope"`
}

// SetSteerScheduler installs the C-3′ scheduler policy (main.go env
// wiring). All structural validation happens HERE — a malformed operator
// configuration fails closed at startup, never at first issuance.
func (a *APIServer) SetSteerScheduler(cfg SteerSchedulerConfig) error {
	if !cfg.Enabled {
		a.steerCfg = SteerSchedulerConfig{Enabled: false}
		return nil
	}
	if err := targetid.ValidateHostname(cfg.TargetHostname); err != nil {
		return fmt.Errorf("c3 scheduler: %w", err)
	}
	// V65-4.5A: an OFFICIAL target without its Ookla Server ID is never a
	// valid steering target — serving-eligible records REQUIRE it, so the
	// config refusing it early keeps the keeper from issuing records that
	// can never pass their own gate.
	if cfg.TargetServerID == "" {
		return fmt.Errorf("c3 scheduler: STS_C3_SERVER_ID is required (the official Ookla Server ID of the target F-Node; empty = unaudited target, fail closed)")
	}
	for _, c := range cfg.TargetServerID {
		if c < '0' || c > '9' {
			return fmt.Errorf("c3 scheduler: STS_C3_SERVER_ID must be the numeric Ookla Server ID (got %q)", cfg.TargetServerID)
		}
	}
	if !routeplan.ValidSteerTransport(cfg.Transport) {
		return fmt.Errorf("c3 scheduler: STS_C3_TRANSPORT must be one of fou-ipip | vxlan | direct (got %q; no default — an explicit operator choice; tunnel transports are research-only non-production paths)", cfg.Transport)
	}
	if err := routeplan.ValidateIface(cfg.Iface); err != nil {
		return fmt.Errorf("c3 scheduler: %w", err)
	}
	// V66 P0-02: an EXPLICIT TargetNodeID is a BINDING CLAIM, never trusted
	// by configuration alone — it must resolve to a live registry member
	// whose advertised endpoint hostname EQUALS the configured target
	// hostname (the exact-match rule). Swarm membership alone never
	// authorizes representing an F-Node; a NodeID that names another
	// member (or a ghost) is a misconfiguration, fail closed at startup.
	if cfg.TargetNodeID != "" {
		m, ok := a.members[cfg.TargetNodeID]
		if !ok {
			return fmt.Errorf("c3 scheduler: STS_C3_TARGET_NODE_ID %q is not a registry member (an explicit binding must name the member that advertises %q)", cfg.TargetNodeID, cfg.TargetHostname)
		}
		if m.Health == "revoked" {
			return fmt.Errorf("c3 scheduler: STS_C3_TARGET_NODE_ID %q names a REVOKED member", cfg.TargetNodeID)
		}
		if err := endpointHostMatches(m.Endpoint, cfg.TargetHostname); err != nil {
			return fmt.Errorf("c3 scheduler: STS_C3_TARGET_NODE_ID binding mismatch: member %q advertises endpoint %q: %v", cfg.TargetNodeID, m.Endpoint, err)
		}
	}
	// STS_C3_WORKERS is an OPTIONAL operator override. V65-4.6/8.1: the
	// DEFAULT (empty) is dynamic eligibility from the controller-SIGNED
	// registry (member + worker-capable + healthy + reachable + not the
	// target); an explicit list RESTRICTS serving authority to exactly the
	// listed NodeIDs — never expands it beyond eligibility.
	if cfg.LocalPort <= 0 {
		cfg.LocalPort = 8080
	}
	if cfg.TTL <= 0 {
		cfg.TTL = routeplan.FreshLeaseTTL
	}
	for i, w := range cfg.Workers {
		cfg.Workers[i] = strings.TrimSpace(w)
	}
	a.steerCfg = cfg
	// V65-4.5E: re-verify any persisted target identity NOW that the config
	// is known (signature, network binding, target binding, serving gates)
	// — deserialized JSON alone is never trusted; a stale/rolled-back
	// record is discarded and re-observed by the keeper.
	a.revalidateC3TargetLocked(cfg)
	return nil
}

// StartC3TargetKeeper runs the background target-identity refresh loop
// (Workstream A): multi-vantage DNS resolution + full-verification TLS
// probe + re-sign. Runs ONLY when the scheduler is enabled. The cadence is
// ADAPTIVE (V65-4.5C): the record's DNS-freshness window is the observed
// authoritative TTL — a short-TTL target is re-observed at window/3 (floor
// 1s, cap 30s) so a fresh record is always available for heartbeats; when
// the keeper cannot keep up, the record lapses and leases withdraw (fail
// closed, never padded).
func (a *APIServer) StartC3TargetKeeper(ctx context.Context) {
	if !a.steerCfg.Enabled {
		return
	}
	go func() {
		a.refreshC3Target(ctx) // immediate first observation
		for {
			next := a.c3KeeperInterval()
			t := time.NewTimer(next)
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-t.C:
				a.refreshC3Target(ctx)
			}
		}
	}()
}

// c3KeeperInterval derives the next observation interval from the committed
// record's DNS-freshness window: TTL/3 clamped to [1s, 30s]. No record yet
// (or an unusable TTL) keeps the historical 30s cadence.
func (a *APIServer) c3KeeperInterval() time.Duration {
	a.mu.Lock()
	r := a.c3Target.Record
	a.mu.Unlock()
	if r.Version == 0 {
		return c3KeeperEvery
	}
	third := time.Duration(r.TTLWindow()/3) * time.Second
	if third < time.Second {
		third = time.Second
	}
	if third > c3KeeperEvery {
		third = c3KeeperEvery
	}
	return third
}

// refreshC3Target performs ONE observation cycle outside the API lock
// (network I/O never holds a.mu), then commits via commitC3Target.
func (a *APIServer) refreshC3Target(ctx context.Context) {
	cfg := a.steerCfgCopy()
	if !cfg.Enabled {
		return
	}
	oc, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	obs, tlsID, err := targetid.Observe(oc, cfg.TargetHostname, 8080)
	a.commitC3Target(cfg, obs, tlsID, err)
}

// commitC3Target compares one observation against the committed record
// and, when anything material changed (address, TLS identity, split-
// horizon, staleness), signs + persists the new record revision.
// Observation failures keep the previous record (its own freshness
// window bounds the staleness — and the scheduler withdraws leases once
// it lapses: fail closed, never frozen open).
func (a *APIServer) commitC3Target(cfg SteerSchedulerConfig, obs *targetid.Observation, tlsID *targetid.TlsIdentity, obsErr error) {
	a.mu.Lock()
	cur := a.c3Target
	a.mu.Unlock()
	now := time.Now().Unix()
	if obsErr != nil || obs == nil {
		// honest observation failure: surface it; the record's own
		// freshness/expiry gates drive the fail-closed withdrawal.
		reason := "no observation"
		if obsErr != nil {
			reason = obsErr.Error()
		}
		a.mu.Lock()
		a.appendAuditLocked("c3_target_observe_failed", "", reason, 0)
		a.mu.Unlock()
		return
	}
	// Unchanged address + still-fresh + reachable + TLS intact + quorum
	// and multi-address state unchanged: nothing to do
	if cur.Record.Version == targetid.RecordVersion && cur.Record.IPv4 == obs.IPv4 &&
		cur.Record.Reachable && tlsID != nil && cur.Record.TlsSHA256 == tlsID.SHA256 &&
		!cur.Record.Expired(now) && cur.Record.DnsFresh(now) &&
		cur.Record.DnsQuorum == obs.Quorum && !obs.SplitHorizon &&
		cur.Record.DnsMultiA == obs.MultiA {
		return
	}
	rev := cur.Record.Rev + 1
	if cur.Record.Rev == 0 {
		rev = 1
	}
	// registry reads (members + networkID) under the lock — the keeper's
	// network phase ran outside it, this phase must not race heartbeats.
	a.mu.Lock()
	nodeID := a.resolveTargetNodeIDLocked(cfg)
	network := a.networkID
	a.mu.Unlock()
	rec := targetid.Record{
		Version:         targetid.RecordVersion,
		NetworkID:       network,
		NodeID:          nodeID,
		ServerID:        cfg.TargetServerID,
		Hostname:        cfg.TargetHostname,
		Port:            8080,
		IPv4:            obs.IPv4,
		DnsTTL:          obs.TTL,
		DnsObservedAt:   obs.QueriedAt,
		DnsResolvers:    obs.Resolvers,
		DnsSplitHorizon: obs.SplitHorizon,
		DnsQuorum:       obs.Quorum,
		DnsMultiA:       obs.MultiA,
		DnsAllIPv4:      obs.AllIPv4,
		Reachable:       tlsID != nil,
		Rev:             rev,
		IssuedAt:        now,
		ExpiresAt:       now + 0, // set below: the record's own TTL window
		Nonce:           targetid.NewNonce(),
		Note:            "c3 target keeper (multi-vantage dns + full-verify tls probe)",
	}
	// V65-4.5C: the signed life never outlives the DNS observation by a
	// synthetic margin — it is exactly the record's effective TTL window
	// (observed TTL honored, clamped [1s..3600]; unusable TTL → 300s
	// conservative default). No freshness tolerance is added on top.
	rec.ExpiresAt = now + rec.TTLWindow()
	if tlsID != nil {
		rec.TlsSHA256 = tlsID.SHA256
		rec.TlsNotAfter = tlsID.NotAfter
		rec.TlsSANs = tlsID.SANs
	}
	env, err := targetid.SignRecord(a.signer, rec)
	if err != nil {
		a.mu.Lock()
		a.appendAuditLocked("c3_target_sign_failed", "", err.Error(), 0)
		a.mu.Unlock()
		return
	}
	a.mu.Lock()
	a.c3Target = c3TargetState{Record: rec, Envelope: env}
	if err := a.saveC3TargetLocked(); err != nil {
		a.c3Target = cur // rollback (the next cycle retries)
		a.appendAuditLocked("c3_target_persist_failed", "", err.Error(), 0)
	} else {
		a.appendAuditLocked("c3_target_observed", rec.NodeID,
			fmt.Sprintf("rev %d ip %s reachable=%v split=%v multiA=%v tls=%s", rec.Rev, rec.IPv4, rec.Reachable, rec.DnsSplitHorizon, rec.DnsMultiA, rec.TlsSHA256[:12]), 0)
	}
	a.mu.Unlock()
}

// steerCfgCopy returns the scheduler config under the lock.
func (a *APIServer) steerCfgCopy() SteerSchedulerConfig {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.steerCfg
}

// resolveTargetNodeIDLocked maps the target hostname to its swarm NodeID
// by EXACT endpoint-host equality (V65-4.5B: the member endpoint is PARSED
// and its hostname compared EXACTLY — substring/Contains matching let any
// member whose endpoint merely CONTAINS the target hostname as a suffix
// (e.g. "not" + target-host) steal the target binding). Fall back to the
// configured explicit binding — WHICH IS RE-VALIDATED HERE (V66 P0-02:
// the member must still exist, be unrevoked, and advertise the target
// hostname; the startup check is not assumed to still hold at resolution
// time). Empty when unresolvable — the scheduler then refuses to issue
// (an unaudited target is never served).
func (a *APIServer) resolveTargetNodeIDLocked(cfg SteerSchedulerConfig) string {
	if cfg.TargetNodeID != "" {
		m, ok := a.members[cfg.TargetNodeID]
		if !ok || m.Health == "revoked" {
			return "" // ghost/revoked explicit binding: never resolved (fail closed)
		}
		if endpointHostMatches(m.Endpoint, cfg.TargetHostname) != nil {
			return "" // binding no longer matches the member's endpoint
		}
		return cfg.TargetNodeID
	}
	host := strings.ToLower(strings.TrimSpace(cfg.TargetHostname))
	for id, m := range a.members {
		if m.Endpoint == "" {
			continue
		}
		u, err := url.Parse(strings.TrimSpace(m.Endpoint))
		if err != nil || u.Hostname() == "" {
			continue
		}
		if strings.ToLower(u.Hostname()) == host {
			return id
		}
	}
	return ""
}

// endpointHostMatches checks that a member's advertised endpoint's host is
// EXACTLY the given target hostname (the V65-4.5B rule, factored out for the
// V66 P0-02 explicit-binding validation).
func endpointHostMatches(endpoint, targetHostname string) error {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Hostname() == "" {
		return fmt.Errorf("unparseable endpoint")
	}
	got := strings.ToLower(u.Hostname())
	want := strings.ToLower(strings.TrimSpace(targetHostname))
	if got != want {
		return fmt.Errorf("endpoint host %q does not equal the target hostname %q", got, want)
	}
	return nil
}

// revalidateC3TargetLocked re-verifies a PERSISTED target-identity record
// before the scheduler will ever rely on it (V65-4.5E): signature against
// the controller's own signer, network binding, version, the configured
// target triple (hostname + server id), and the serving gate. A record
// that fails ANY leg is DISCARDED (the keeper re-observes from scratch) —
// deserialized JSON is never trusted, and rollback to an older record is
// rejected by its own expired/stale gates.
func (a *APIServer) revalidateC3TargetLocked(cfg SteerSchedulerConfig) {
	if a.c3Target.Envelope.Payload == nil && a.c3Target.Record.Version == 0 {
		return // nothing persisted
	}
	rec := a.c3Target.Record
	reject := func(reason string) {
		a.c3Target = c3TargetState{}
		a.appendAuditLocked("c3_target_rejected", rec.NodeID, "persisted record failed re-verification: "+reason, 0)
	}
	if rec.Version != targetid.RecordVersion {
		reject(fmt.Sprintf("version %d", rec.Version))
		return
	}
	if rec.Hostname != strings.ToLower(strings.TrimSpace(cfg.TargetHostname)) {
		reject("hostname does not match the configured target")
		return
	}
	if rec.ServerID != cfg.TargetServerID {
		reject("server id does not match the configured target")
		return
	}
	if err := rec.BoundTo(a.networkID); err != nil {
		reject("network binding")
		return
	}
	got, err := targetid.VerifyRecord(a.signer.Public().(ed25519.PublicKey), a.c3Target.Envelope)
	if err != nil || got.Digest() != rec.Digest() {
		reject("signature verification")
		return
	}
	if err := rec.ServingEligible(time.Now().Unix()); err != nil {
		// Honest note: an expired/stale-but-well-signed record is dropped
		// for re-observation rather than kept usable (fail closed).
		reject("serving gate: " + err.Error())
		return
	}
}

// c3TargetEligibleLocked reports whether the current target record passes
// the serving gate (fresh + consensus + reachable + valid TLS).
func (a *APIServer) c3TargetEligibleLocked(now int64) (targetid.Record, error) {
	rec := a.c3Target.Record
	if rec.Version != targetid.RecordVersion {
		return rec, fmt.Errorf("no audited target identity yet")
	}
	if err := rec.ServingEligible(now); err != nil {
		return rec, err
	}
	if a.c3Target.Envelope.Payload == nil {
		return rec, fmt.Errorf("target identity envelope missing")
	}
	return rec, nil
}

// scheduleSteerLocked runs INSIDE the heartbeat handler's critical
// section: the per-worker C-3′ lease decision (the steer twin of
// scheduleRouteLocked).
func (a *APIServer) scheduleSteerLocked(nodeID string, m swarm.Member, now int64) {
	cfg := a.steerCfg
	if !cfg.Enabled || nodeID == "" {
		return
	}
	// A pending NON-STEER directive is never superseded by this scheduler.
	if p, ok := a.opsPending[nodeID]; ok {
		if !swarm.SteerAction(p.Action) {
			return
		}
	}
	target, terr := a.c3TargetEligibleLocked(now)
	issued, has := a.steers[nodeID]
	qualified, qualFail := a.steerWorkerQualifiedDLLocked(now, target, nodeID, m)
	eligible := terr == nil && qualified
	if !eligible {
		if has && !issued.Withdrawn {
			reason := fmt.Sprintf("%v", terr)
			if terr == nil {
				reason = "worker qualification failed: " + strings.Join(qualFail, "; ")
			} else if len(qualFail) > 0 {
				reason = fmt.Sprintf("%v; worker qualification failed: %s", terr, strings.Join(qualFail, "; "))
			}
			wopID := a.nextOpIDLocked()
			d := swarm.MaintenanceDirective{
				OpID: wopID, NodeID: nodeID, Action: swarm.ActionSteerWithdraw,
				IssuedAt: now, ExpiresAt: now + swarm.DirectiveExpirySec,
				Note: fmt.Sprintf("c3 lease withdrawn (auto: %s)", reason),
			}
			if err := a.queueDirectiveLocked(d); err != nil {
				a.appendAuditLocked("steer_queue_failed", nodeID, swarm.ActionSteerWithdraw, d.OpID)
				return
			}
			prevIssue := issued
			issued.Withdrawn = true
			a.steers[nodeID] = issued
			if serr := a.saveSteersLocked(); serr != nil {
				a.steers[nodeID] = prevIssue
				a.appendAuditLocked("steer_state_persist_failed", nodeID, swarm.ActionSteerWithdraw, d.OpID)
				return
			}
			a.appendAuditLocked("steer_withdrawn", nodeID, swarm.ActionSteerWithdraw, d.OpID)
		}
		return
	}
	// eligible: refresh when needed (V65-8.2: the steering lease is a DL
	// serving authority — V70 P0.4: the weight follows the node's
	// available DL capacity (link estimate − current load), not the load
	// EWMA itself (utilization inversion fix); the signed WeightDL/WeightUL
	// fields keep the headroom values the weight was computed from).
	// V70-3D (Workstream C): RESERVED capacity is subtracted here too —
	// the scheduler must use the headroom AFTER reservations once any
	// producer feeds the ledger. The steer lease itself is an AUTHORITY
	// grant, not a session-granular capacity promise (one lease per node,
	// self-limited by the node's own load leg), so the lease does not hold
	// a reservation of its own; but every reservation another assignment
	// path legitimately holds against this node+direction reduces its
	// serving weight and its recorded headroom basis, keeping the weight
	// and the qualification headroom leg consistent.
	reservedDL := a.reservations.Reserved(nodeID, QualDirectionDL)
	weight := routeplan.NormalizeHeadroomDL(m.LinkCapacityDL, m.CapacityDL+reservedDL)
	needIssue := !has || issued.Withdrawn ||
		issued.TargetSHA != target.Digest() || // target identity rotated → rebind
		issued.VIP != target.IPv4
	if !needIssue {
		if issued.ExpiresAt-now < routeplan.RefreshWithin(cfg.TTL) {
			needIssue = true
		}
		if abs64(int64(weight)-int64(issued.Weight)) >= 2 {
			needIssue = true
		}
	}
	if !needIssue {
		return
	}
	rev := int64(1)
	if has {
		rev = issued.Rev + 1
	}
	lease := routeplan.SteeringLease{
		Version:           routeplan.SteeringLeaseVersion,
		NetworkID:         a.networkID,
		NodeID:            nodeID,
		TargetHostname:    target.Hostname,
		TargetServerID:    target.ServerID,
		TargetNodeID:      target.NodeID,
		VIP:               target.IPv4,
		TargetIdentityRev: target.Rev,
		TargetIdentitySHA: target.Digest(),
		TargetDnsTTL:      target.DnsTTL,
		TargetDnsObserved: target.DnsObservedAt,
		Transport:         cfg.Transport,
		Iface:             cfg.Iface,
		LocalPort:         cfg.LocalPort,
		Rev:               rev,
		Weight:            weight,
		IssuedAt:          now,
		ExpiresAt:         now + cfg.TTL,
		Nonce:             routeplan.NewNonce(),
		Note:              "auto: authorized healthy worker, target-fresh (headroom-weighted: link estimate - load - reservations)",
		WeightDL:          capacityTenths(m.LinkCapacityDL - m.CapacityDL - reservedDL),
		WeightUL:          capacityTenths(m.LinkCapacityUL - m.CapacityUL),
	}
	env, err := routeplan.SignSteering(a.signer, lease)
	if err != nil {
		a.appendAuditLocked("steer_sign_failed", nodeID, fmt.Sprint("rev ", rev), 0)
		return
	}
	opID := a.nextOpIDLocked()
	d := swarm.MaintenanceDirective{
		OpID: opID, NodeID: nodeID, Action: swarm.ActionSteerAnnounce,
		IssuedAt: now, ExpiresAt: now + swarm.DirectiveExpirySec,
		Note: "c3 steering lease (auto)", Route: &env,
	}
	if err := a.queueDirectiveLocked(d); err != nil {
		a.appendAuditLocked("steer_queue_failed", nodeID, swarm.ActionSteerAnnounce, d.OpID)
		return
	}
	prevIssue, hadIssue := a.steers[nodeID]
	a.steers[nodeID] = steerIssue{
		VIP: target.IPv4, Rev: rev, Weight: weight,
		IssuedAt: now, ExpiresAt: lease.ExpiresAt,
		TargetRev: target.Rev, TargetSHA: target.Digest(),
	}
	if serr := a.saveSteersLocked(); serr != nil {
		if hadIssue {
			a.steers[nodeID] = prevIssue
		} else {
			delete(a.steers, nodeID)
		}
		a.appendAuditLocked("steer_state_persist_failed", nodeID, swarm.ActionSteerAnnounce, d.OpID)
		return
	}
	a.appendAuditLocked("steer_lease_issued", nodeID, swarm.ActionSteerAnnounce, d.OpID)
}

// dropSteerLocked removes the scheduler record on member leave/revocation.
func (a *APIServer) dropSteerLocked(nodeID, reason string) {
	if _, ok := a.steers[nodeID]; !ok {
		return
	}
	delete(a.steers, nodeID)
	if err := a.saveSteersLocked(); err == nil {
		a.appendAuditLocked("steer_dropped", nodeID, reason, 0)
	}
}

// loadSteers restores the durable scheduler state.
func (a *APIServer) loadSteers() error {
	b, err := os.ReadFile(filepath.Join(a.stateDir, steersFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("%s: %w", steersFile, err)
	}
	var m map[string]steerIssue
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("corrupt %s: %w", steersFile, err)
	}
	stale := 0
	for id := range m {
		if _, ok := a.members[id]; !ok {
			delete(m, id)
			stale++
		}
	}
	a.steers = m
	if stale > 0 {
		if err := a.saveSteersLocked(); err == nil {
			a.appendAuditLocked("steer_stale_swept", "", fmt.Sprintf("%d stale c3 record(s) removed at load", stale), 0)
		}
	}
	return nil
}

// loadC3Target restores the durable target-identity state.
func (a *APIServer) loadC3Target() error {
	b, err := os.ReadFile(filepath.Join(a.stateDir, c3TargetFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("%s: %w", c3TargetFile, err)
	}
	var st c3TargetState
	if err := json.Unmarshal(b, &st); err != nil {
		return fmt.Errorf("corrupt %s: %w", c3TargetFile, err)
	}
	a.c3Target = st
	return nil
}

// saveSteersLocked persists the scheduler state atomically.
func (a *APIServer) saveSteersLocked() error {
	return a.saveStateFileLocked(steersFile, a.steers)
}

// saveC3TargetLocked persists the target-identity state atomically.
func (a *APIServer) saveC3TargetLocked() error {
	return a.saveStateFileLocked(c3TargetFile, a.c3Target)
}

// saveStateFileLocked is the shared atomic-state writer (0600, fsync
// discipline handled by the durable package on callers' behalf where
// transactional guarantees require it).
func (a *APIServer) saveStateFileLocked(name string, v any) error {
	if a.stateDir == "" {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.stateDir, name+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.stateDir, name))
}

// SteerSchedulerState is the operator diagnostic view (bearer-authed).
func (a *APIServer) SteerSchedulerState() (map[string]steerIssue, targetid.Record) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]steerIssue, len(a.steers))
	for k, v := range a.steers {
		out[k] = v
	}
	return out, a.c3Target.Record
}

// C3TargetFingerprint returns a short operator-facing target summary
// (never a secret; empty when unobserved).
func (a *APIServer) C3TargetFingerprint() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := a.c3Target.Record
	if r.Version == 0 {
		return ""
	}
	elig := ""
	if err := r.ServingEligible(time.Now().Unix()); err != nil {
		elig = " INELIGIBLE(" + err.Error() + ")"
	}
	return fmt.Sprintf("%s#%s rev%d %s%s", r.Hostname, r.ServerID, r.Rev, r.IPv4, elig)
}

var (
	_ = log.Printf
	_ = sort.Strings
	_ sync.Mutex
)
