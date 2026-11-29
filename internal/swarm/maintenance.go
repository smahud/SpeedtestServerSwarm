package swarm

// Typed maintenance operations (F22 substrate). The controller is the ONLY
// initiator of project maintenance; operations are TYPED — a closed enum
// with fixed payloads, never an arbitrary command, script or shell — and
// travel to exactly one node inside a controller-SIGNED envelope carried by
// the heartbeat response. The node applies a directive ONLY after:
//
//   1. envelope signature verification against its pinned trust anchor
//      (the same anchor that protects membership snapshots),
//   2. node-target match, action-set membership and OpID monotonicity
//      (replay guard), and
//   3. its own durable admin-authorized consent record.
//
// Any failure fails closed: the directive is ignored and surfaced as a
// diagnostic. There is no generic remote execution surface by construction.

// Closed set of maintenance actions. Adding an action is a protocol change
// and must be reflected in CONTRACT.md.
const (
	ActionDrain  = "drain"  // node reports health "draining"; membership drains
	ActionResume = "resume" // clear the drain state; membership healthy again
)

// MaintenanceDirective is the single directive shape delivered inside a
// heartbeat response (Op field), controller-signed like all other
// controller-authored data.
type MaintenanceDirective struct {
	OpID     int64  `json:"op_id"` // controller-wide monotonic id (replay guard)
	NodeID   string `json:"node_id"`
	Action   string `json:"action"` // drain | resume
	IssuedAt int64  `json:"issued_at"`
	Note     string `json:"note,omitempty"` // operator-visible reason (bounded)
}

// ValidMaintenanceAction reports whether the action is in the closed set.
func ValidMaintenanceAction(action string) bool {
	return action == ActionDrain || action == ActionResume
}
