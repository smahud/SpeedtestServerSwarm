package swarm

// Typed maintenance operations (F22). The controller is the ONLY initiator
// of project maintenance; operations are TYPED — a closed enum with fixed
// payloads, never an arbitrary command, script or shell — and travel to
// exactly one node inside a controller-SIGNED envelope carried by the
// heartbeat response. The node applies a directive ONLY after:
//
//  1. envelope signature verification against its pinned trust anchor
//     (the same anchor that protects membership snapshots),
//  2. node-target match, action-set membership, OpID monotonicity (replay
//     guard) and expiry check (a stale directive is never applied), and
//  3. its own durable admin-authorized consent record.
//
// Any failure fails closed: the directive is ignored and surfaced as a
// diagnostic. There is no generic remote execution surface by construction.
//
// F28 reliability contract: the controller keeps a directive PENDING until
// the node ACKS it applied (AppliedOp in the next signed heartbeat), so a
// lost HTTP response can no longer lose the command. Application is durable
// BEFORE the ack: maintenance.json (draining + op_high + applied_op) must
// persist before the ack value advances.

import (
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// Closed set of maintenance actions. Adding an action is a protocol change
// and must be reflected in CONTRACT.md.
const (
	ActionDrain   = "drain"   // node reports health "draining"; membership drains
	ActionResume  = "resume"  // clear the drain state; membership healthy again
	ActionRestart = "restart" // graceful self-restart via the system manager (systemd Restart=always)
	ActionRepair  = "repair"  // bounded self-repair: re-check native readiness, re-persist state, write a report

	// V15 zero-relay data plane (operator mandate MASTER_PROMPT_V15 §28):
	// the route actions authorize a node's DIRECT serving announcement.
	// They extend the SAME closed typed set with the SAME envelope
	// discipline (signature, target binding, expiry, OpID replay guard,
	// durable-before-ack). The lease payload itself is carried in Route
	// and re-verified field by field; nothing about route actions relaxes
	// the "no generic remote execution surface" invariant.
	ActionRouteAnnounce = "route_announce" // apply the signed route lease (announce the serving VIP)
	ActionRouteWithdraw = "route_withdraw" // remove the serving VIP (controller-revoked)

	// V64 Workstream C (C-3′ productionization): the steering actions
	// authorize a WORKER's DNAT-to-local serving of TARGET-destined
	// measurement connections (routeplan.SteeringLease in the Route
	// envelope field). Same closed typed set, same envelope discipline —
	// signature, worker binding, expiry, OpID replay guard, durable-
	// before-ack; and the same "no generic remote execution surface"
	// invariant (the executor op is separately typed and lease-gated).
	ActionSteerAnnounce = "steer_announce" // apply the signed C-3' steering lease (DNAT-to-local)
	ActionSteerWithdraw = "steer_withdraw" // remove the C-3' DNAT steering (controller-revoked)
)

// DirectiveExpiry is how long a queued directive stays deliverable. A node
// that never acks (offline past the bound) has the directive expire on the
// controller with an audit event — the operator re-issues if still wanted.
const DirectiveExpirySec = 900 // 15 minutes

// MaintenanceDirective is the single directive shape delivered inside a
// heartbeat response (Op field), controller-signed like all other
// controller-authored data.
type MaintenanceDirective struct {
	OpID      int64  `json:"op_id"`          // controller-wide monotonic id (replay guard)
	NodeID    string `json:"node_id"`        // target: exactly one node
	Action    string `json:"action"`         // drain | resume | restart | repair | route_announce | route_withdraw
	IssuedAt  int64  `json:"issued_at"`      // unix seconds
	ExpiresAt int64  `json:"expires_at"`     // unix seconds; node refuses past it (+skew bound)
	Note      string `json:"note,omitempty"` // operator-visible reason (bounded)
	// Route carries the signed route lease for ActionRouteAnnounce (nil for
	// every other action). V15 §28: the lease is the authorization to
	// announce the shared serving VIP; the node re-verifies the embedded
	// ed25519 signature against the pinned trust anchor, the NetworkID/
	// NodeID binding and the lease expiry BEFORE any local application.
	Route *routeplan.LeaseEnvelope `json:"route,omitempty"`
}

// ValidMaintenanceAction reports whether the action is in the closed set.
func ValidMaintenanceAction(action string) bool {
	return action == ActionDrain || action == ActionResume ||
		action == ActionRestart || action == ActionRepair ||
		action == ActionRouteAnnounce || action == ActionRouteWithdraw ||
		action == ActionSteerAnnounce || action == ActionSteerWithdraw
}

// RouteAction reports whether the directive is one of the V15 route actions.
func RouteAction(action string) bool {
	return action == ActionRouteAnnounce || action == ActionRouteWithdraw
}

// SteerAction reports whether the directive is one of the V64 C-3'
// steering actions.
func SteerAction(action string) bool {
	return action == ActionSteerAnnounce || action == ActionSteerWithdraw
}

// DirectiveExpired reports whether the directive is past its expiry bound
// at time now, allowing the same ±300s clock-skew window the control plane
// uses elsewhere (a node with slight skew neither applies long-expired
// directives nor drops fresh ones).
func DirectiveExpired(d MaintenanceDirective, now int64) bool {
	if d.ExpiresAt <= 0 {
		return false
	}
	return now-d.ExpiresAt > 300
}
