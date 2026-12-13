package control

// routescheduler.go — V15 zero-relay data plane: the controller-side
// AUTOMATIC route-lease scheduler (operator mandate MASTER_PROMPT_V15 §21,
// §22, §28; CONTRACT §0.7 final).
//
// The controller is the ONLY lease authority. On every accepted heartbeat
// it evaluates the member's live state and, with NO operator action and NO
// per-session configuration:
//
//   - a HEALTHY, REACHABLE, worker-capable member receives (or has
//     refreshed) a signed route lease for the shared serving VIP, weighted
//     by its REAL measured capacity;
//   - a member that stops being eligible (unhealthy, unreachable,
//     draining, revoked, left) has its lease withdrawn;
//   - the lease rides the SAME pending-until-acked directive channel as
//     every typed maintenance op (F28 supersede/expiry/audit rules);
//   - the scheduler never touches payload: it only issues, refreshes and
//     revokes routing metadata (mandate §24: the Controller is not a
//     data-plane dependency — an outage leaves existing leases serving
//     until they fail closed at the node).
//
// Durability: scheduler state is stateDir/routes.json (atomic, 0600);
// a restart continues rev numbering without replay surprises.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// RouteSchedulerConfig is the operator-wired scheduler policy (env-driven,
// set once at daemon start; never gossip-visible).
type RouteSchedulerConfig struct {
	Enabled   bool
	VIP       string
	PrefixLen int
	Iface     string
	TTL       int64 // lease lifetime seconds (default routeplan.FreshLeaseTTL)
}

// routeIssue is the scheduler's durable per-node record (routes.json).
type routeIssue struct {
	VIP       string `json:"vip"`
	Rev       int64  `json:"rev"`
	Weight    int    `json:"weight"`
	IssuedAt  int64  `json:"issued_at"`
	ExpiresAt int64  `json:"expires_at"`
	Withdrawn bool   `json:"withdrawn,omitempty"`
}

// routesFile is the durable scheduler state.
const routesFile = "routes.json"

// SetRouteScheduler installs the scheduler policy (main.go env wiring).
// The VIP is validated ONCE here — a malformed operator configuration
// fails closed at startup, never at first issuance.
func (a *APIServer) SetRouteScheduler(cfg RouteSchedulerConfig) error {
	if !cfg.Enabled {
		a.routeCfg = RouteSchedulerConfig{Enabled: false}
		return nil
	}
	if cfg.TTL <= 0 {
		cfg.TTL = routeplan.FreshLeaseTTL
	}
	if cfg.PrefixLen <= 0 {
		cfg.PrefixLen = 32
	}
	if cfg.Iface == "" {
		cfg.Iface = "lo"
	}
	if err := routeplan.ValidateVIP(cfg.VIP, cfg.PrefixLen); err != nil {
		return fmt.Errorf("route scheduler: %w", err)
	}
	a.routeCfg = cfg
	return nil
}

// workerCapable reports whether the member role can serve payload.
func workerCapable(role string) bool {
	for _, r := range []string{"node", "controller+node", "node+guest"} {
		if role == r {
			return true
		}
	}
	return false
}

// scheduleRouteLocked runs INSIDE the heartbeat handler's critical section:
// the automatic eligibility decision for one member (mandate §21 steps 4-7).
func (a *APIServer) scheduleRouteLocked(nodeID string, m swarm.Member, now int64) {
	cfg := a.routeCfg
	if !cfg.Enabled || nodeID == "" {
		return
	}
	// A pending NON-ROUTE directive is never superseded by the scheduler
	// (drain/restart/repair take precedence over route maintenance). A
	// pending ROUTE directive is superseded ONLY when the decision below
	// actually changed (queueDirectiveLocked implements the F28 supersede).
	if p, ok := a.opsPending[nodeID]; ok {
		if !swarm.RouteAction(p.Action) {
			return
		}
	}
	// V17 (V16-22): the revoked check was redundant — health "healthy" and
	// health "revoked" are mutually exclusive; eligibility is exactly
	// healthy ∧ reachable ∧ worker-capable.
	eligible := m.Health == "healthy" && m.Reachable && workerCapable(m.Role)
	issued, has := a.routes[nodeID]
	prev, hadRoute := issued, has
	if eligible {
		weight := routeplan.NormalizeWeight(m.CapacityDL, m.CapacityUL)
		// V17c anti-churn: a WEIGHT-ONLY reissue is rate-limited. Every
		// weight reissue forces the fabric to replace the kernel ECMP route
		// mid-flight; measurement noise (EWMA drift, the fleet clamp
		// following the minimum) must not flap routes under live sessions
		// (live-observed: weight oscillated 4->16->4 within 18s and the
		// mid-session acceptance sessions died on the rehashed flows).
		// Expiry refreshes are NEVER rate-limited.
		// V17b anti-monopoly fleet clamp (routeplan.MaxFleetWeightRatio):
		// a capacity-derived weight may not exceed 4x the fleet's minimum
		// issued weight. Without the clamp the measured-throughput rule is
		// self-fulfilling — the worker that attracts the first traffic
		// measures high capacity, its weight spikes, and the peers starve
		// (live-observed in the V17 CI lab: weight 256 vs 1 pinned every
		// session onto one worker; the peers never measured any capacity).
		minW := 0 // sentinel: the fleet's true minimum issued weight
		for id, iss := range a.routes {
			if id == nodeID || iss.Withdrawn || iss.Weight <= 0 {
				continue
			}
			if minW == 0 || iss.Weight < minW {
				minW = iss.Weight
			}
		}
		if minW == 0 {
			minW = routeplan.MinWeight // no other issued workers: default floor
		}
		if maxW := routeplan.MaxFleetWeightRatio * minW; weight > maxW {
			weight = maxW
		}
		needIssue := !has || issued.Withdrawn
		if !needIssue {
			// refresh when less than half the TTL remains (never rate-limited),
			// or on a material weight change (>=2 steps) that is past the
			// anti-churn cooldown (V17c)
			expiryDue := issued.ExpiresAt-now < routeplan.RefreshWithin(cfg.TTL)
			weightChanged := abs64(int64(weight)-int64(issued.Weight)) >= 2
			if expiryDue {
				needIssue = true
			} else if weightChanged && now-issued.IssuedAt >= WeightReissueCooldownSec {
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
		lease := routeplan.RouteLease{
			Version:   routeplan.LeaseVersion,
			NetworkID: a.networkID,
			NodeID:    nodeID,
			VIP:       cfg.VIP,
			PrefixLen: cfg.PrefixLen,
			Iface:     cfg.Iface,
			Rev:       rev,
			Weight:    weight,
			IssuedAt:  now,
			ExpiresAt: now + cfg.TTL,
			Nonce:     routeplan.NewNonce(),
			Note:      "auto: healthy reachable worker (capacity-weighted)",
		}
		env, err := routeplan.SignLease(a.signer, lease)
		if err != nil {
			a.appendAuditLocked("route_sign_failed", nodeID, fmt.Sprint("rev ", rev), 0)
			return
		}
		d := swarm.MaintenanceDirective{
			// V17 (V16-23): the single-writer OpID contract lives in ONE
			// function (nextOpIDLocked) shared by the scheduler and the
			// admin API — the two call sites previously each assigned AND
			// incremented opsNext independently (regression-prone).
			OpID:      a.nextOpIDLocked(),
			NodeID:    nodeID,
			Action:    swarm.ActionRouteAnnounce,
			IssuedAt:  now,
			ExpiresAt: now + swarm.DirectiveExpirySec,
			Note:      "route lease (auto)",
			Route:     &env,
		}
		if err := a.queueDirectiveLocked(d); err != nil {
			a.appendAuditLocked("route_queue_failed", nodeID, swarm.ActionRouteAnnounce, d.OpID)
			return
		}
		a.routes[nodeID] = routeIssue{VIP: cfg.VIP, Rev: rev, Weight: weight, IssuedAt: now, ExpiresAt: lease.ExpiresAt}
		if serr := a.saveRoutesLocked(); serr != nil {
			// V17 (V16-04): roll BOTH sides back — the routes entry AND the
			// just-queued pending directive (persisted) — so memory, routes.json
			// and ops.json cannot disagree; the scheduler genuinely retries on
			// the next heartbeat (the old in-memory-only delete left ops.json
			// carrying a directive the controller believed it had not queued).
			a.rollbackRouteDirectiveLocked(nodeID, prev, hadRoute, swarm.ActionRouteAnnounce, d.OpID)
			return
		}
		a.appendAuditLocked("route_lease_issued", nodeID, swarm.ActionRouteAnnounce, d.OpID)
	} else if has && !issued.Withdrawn {
		// the member lost eligibility: withdraw (delivered while it still
		// heartbeats; expiry bounds the disconnected case)
		d := swarm.MaintenanceDirective{
			OpID:      a.nextOpIDLocked(), // V16-23: single-writer contract
			NodeID:    nodeID,
			Action:    swarm.ActionRouteWithdraw,
			IssuedAt:  now,
			ExpiresAt: now + swarm.DirectiveExpirySec,
			Note:      "route lease withdrawn (auto: eligibility lost)",
		}
		if err := a.queueDirectiveLocked(d); err != nil {
			a.appendAuditLocked("route_queue_failed", nodeID, swarm.ActionRouteWithdraw, d.OpID)
			return
		}
		issued.Withdrawn = true
		a.routes[nodeID] = issued
		if serr := a.saveRoutesLocked(); serr != nil {
			a.rollbackRouteDirectiveLocked(nodeID, prev, hadRoute, swarm.ActionRouteWithdraw, d.OpID)
			return
		}
		a.appendAuditLocked("route_withdrawn", nodeID, swarm.ActionRouteWithdraw, d.OpID)
	}
}

// WeightReissueCooldownSec rate-limits WEIGHT-ONLY lease re-issues (V17c
// anti-churn): the fabric replaces the kernel ECMP route on every weight
// change, so measurement noise must not translate into route flaps under
// live sessions. Expiry refreshes are exempt.
const WeightReissueCooldownSec = 60

// nextOpIDLocked is the SINGLE writer of the directive OpID counter (V17,
// V16-23): it assigns and advances a.opsNext in one place. Both the
// automatic scheduler and the admin API MUST route through it — the
// single-writer contract is what the node-side F22 replay guard depends on.
func (a *APIServer) nextOpIDLocked() int64 {
	id := a.opsNext
	a.opsNext++
	return id
}

// rollbackRouteDirectiveLocked (V17, V16-04): undoes a just-queued route
// directive whose routes.json persistence failed. The routes entry rolls
// back to its previous state, the pending directive is removed AND that
// removal is persisted (a failed saveOpsLocked keeps the in-memory pending
// entry and records the inconsistency — the audit event is the fail-visible
// surface). After the rollback the scheduler truly retries on the next
// heartbeat (previously has=true masked the retry forever).
func (a *APIServer) rollbackRouteDirectiveLocked(nodeID string, prev routeIssue, hadRoute bool, action string, opID int64) {
	if hadRoute {
		a.routes[nodeID] = prev
	} else {
		delete(a.routes, nodeID)
	}
	if p, ok := a.opsPending[nodeID]; ok {
		delete(a.opsPending, nodeID)
		if oerr := a.saveOpsLocked(); oerr != nil {
			a.opsPending[nodeID] = p // ops.json could not be updated; keep memory aligned with the durable file
		}
	}
	a.appendAuditLocked("route_state_persist_failed", nodeID, action, opID)
}

// queueDirectiveLocked is the shared F28 queue path (single writer, one
// pending directive per node, durable BEFORE the handler replies).
func (a *APIServer) queueDirectiveLocked(d swarm.MaintenanceDirective) error {
	env, err := a.signJSON(d)
	if err != nil {
		return err
	}
	if prev, ok := a.opsPending[d.NodeID]; ok && prev.OpID != d.OpID {
		delete(a.opsPending, d.NodeID)
		if serr := a.saveOpsLocked(); serr != nil {
			a.opsPending[d.NodeID] = prev
			return serr
		}
		a.appendAuditLocked("superseded", d.NodeID, prev.Action, prev.OpID)
	}
	a.opsPending[d.NodeID] = pendingOp{Env: env, Action: d.Action, OpID: d.OpID, IssuedAt: d.IssuedAt, ExpiresAt: d.ExpiresAt}
	if serr := a.saveOpsLocked(); serr != nil {
		delete(a.opsPending, d.NodeID)
		return serr
	}
	return nil
}

// dropRouteLocked removes the scheduler record on member leave/revocation
// (no directive can be delivered anymore; audit-only).
func (a *APIServer) dropRouteLocked(nodeID, reason string) {
	if _, ok := a.routes[nodeID]; !ok {
		return
	}
	delete(a.routes, nodeID)
	if err := a.saveRoutesLocked(); err == nil {
		a.appendAuditLocked("route_dropped", nodeID, reason, 0)
	}
}

// loadRoutes restores the durable scheduler state (NewAPIServerState path).
// V17 (V16-14): stale records — members that have left or been revoked —
// are dropped at load: they could never be re-issued (a revoked member
// cannot heartbeat, so the scheduler never runs for them again) and
// previously accumulated in routes.json forever.
func (a *APIServer) loadRoutes() error {
	b, err := os.ReadFile(filepath.Join(a.stateDir, routesFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("routes.json: %w", err)
	}
	var m map[string]routeIssue
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("corrupt routes.json: %w", err)
	}
	a.routes = m
	// V17 (V16-14): drop REVOKED members' scheduler records at load — a
	// revoked member can never heartbeat again, so its entry could never be
	// re-issued and previously accumulated forever. Absent-but-not-revoked
	// IDs are deliberately KEPT (members.json is append/tombstone-only; an
	// absent entry means a data anomaly, and destroying scheduler state on
	// an anomaly is worse than carrying it).
	stale := false
	for id := range a.routes {
		if m, ok := a.members[id]; ok && m.Health == "revoked" {
			delete(a.routes, id)
			stale = true
		}
	}
	if stale {
		if err := a.saveRoutesLocked(); err != nil {
			return fmt.Errorf("routes.json stale-cleanup persist: %w", err)
		}
	}
	return nil
}

// saveRoutesLocked persists the scheduler state atomically.
func (a *APIServer) saveRoutesLocked() error {
	if a.stateDir == "" {
		return nil
	}
	b, err := json.Marshal(a.routes)
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.stateDir, routesFile+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.stateDir, routesFile))
}

// RouteSchedulerState is the operator diagnostic view (bearer-authed).
func (a *APIServer) RouteSchedulerState() map[string]routeIssue {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]routeIssue, len(a.routes))
	for k, v := range a.routes {
		out[k] = v
	}
	return out
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// routePolicyEnabled is a small status accessor for the status surface.
func (a *APIServer) routePolicyEnabled() bool { return a.routeCfg.Enabled }

var _ = time.Now // keep time importable for future cadence knobs
