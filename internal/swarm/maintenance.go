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

// Closed set of maintenance actions. Adding an action is a protocol change
// and must be reflected in CONTRACT.md.
const (
	ActionDrain   = "drain"   // node reports health "draining"; membership drains
	ActionResume  = "resume"  // clear the drain state; membership healthy again
	ActionRestart = "restart" // graceful self-restart via the system manager (systemd Restart=always)
	ActionRepair  = "repair"  // bounded self-repair: re-check native readiness, re-persist state, write a report
)

// DirectiveExpiry is how long a queued directive stays deliverable. A node
// that never acks (offline past the bound) has the directive expire on the
// controller with an audit event — the operator re-issues if still wanted.
const DirectiveExpirySec = 900 // 15 minutes

// MaintenanceDirective is the single directive shape delivered inside a
// heartbeat response (Op field), controller-signed like all other
// controller-authored data.
type MaintenanceDirective struct {
	OpID      int64  `json:"op_id"`               // controller-wide monotonic id (replay guard)
	NodeID    string `json:"node_id"`             // target: exactly one node
	Action    string `json:"action"`              // drain | resume | restart | repair
	IssuedAt  int64  `json:"issued_at"`           // unix seconds
	ExpiresAt int64  `json:"expires_at"`          // unix seconds; node refuses past it (+skew bound)
	Note      string `json:"note,omitempty"`      // operator-visible reason (bounded)
}

// ValidMaintenanceAction reports whether the action is in the closed set.
func ValidMaintenanceAction(action string) bool {
	return action == ActionDrain || action == ActionResume ||
		action == ActionRestart || action == ActionRepair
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
