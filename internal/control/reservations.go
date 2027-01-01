package control

// reservations.go — V70 Phase 3 CORRECTIVE (P0.4): per-node, per-direction
// capacity RESERVATION accounting on top of the EXISTING attested-capacity
// components (workerqual's lcap2-backed headroom leg and the heartbeat's
// signed member evidence). No new database, no new scheduler, no change to
// the frozen bound scheduler — the ledger is a small mutex-guarded map in
// the same style as the daemon's MeasurementSessions registry.
//
// WHY THIS EXISTS (the audit's P0.4 finding): the qualification path
// computed spare capacity (link estimate − load) but NOTHING decremented it
// when capacity was promised to a session, and nothing made two concurrent
// assignments atomic against the same headroom. The ledger closes exactly
// that:
//
//   - Reserve is ATOMIC against the available headroom the caller derived
//     from VERIFIED attestation evidence: two concurrent claims can never
//     over-allocate the same capacity (reserved sum + claim must fit).
//   - UNKNOWN capacity (available <= 0) is NEVER eligible — reservation
//     refuses it outright (fail closed, like every qualification leg).
//   - A reservation is DIRECTION-SPECIFIC and its amount is subtracted by
//     the headroom qualification leg, so an actively reserved node shows
//     honest reduced (or exhausted) headroom to the scheduler.
//   - Lifecycle: Create (Reserve) → Validate → Commit → Release / Expire /
//     Revoke → Reconcile. Release is idempotent (duplicate release is a
//     no-op). Reconcile enforces the restart rule: a reservation is only
//     trusted while the attested capacity evidence that justified it stays
//     valid — a node whose evidence for that direction became UNKNOWN or
//     STALE (a restart re-bases the capacity tracker to zero → est=0 →
//     UNKNOWN) has its reservations REVOKED until re-verified.
//   - The estimate vs utilization distinction is inherited unchanged:
//     the CALLER computes available = attested link estimate − current
//     load (both from the signed heartbeat), never a utilization EWMA
//     alone.
//
// The ledger is in-memory by design (observability/coordination state, the
// same lifetime class as the steer issue map; a controller restart loses
// reservations and every consumer re-derives them from fresh heartbeats —
// the node-side authority, the signed lease, is durable).

import (
	"fmt"
	"sort"
	"sync"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// Reservation lifecycle states.
const (
	ResvPending  = "pending"  // created, capacity held, not yet committed
	ResvActive   = "active"   // committed: belongs to a live assignment
	ResvReleased = "released" // released/expired/revoked (terminal, kept bounded)
)

// Reservation is one capacity claim against one node+direction.
type Reservation struct {
	ID          string  `json:"id"`
	NodeID      string  `json:"node_id"`
	Direction   string  `json:"direction"`         // dl | ul
	Session     string  `json:"session,omitempty"` // owning measurement session UUID ("" = unnamed)
	Mbps        float64 `json:"mbps"`
	IssuedAt    int64   `json:"issued_at"`
	ExpiresAt   int64   `json:"expires_at"`
	CommittedAt int64   `json:"committed_at,omitempty"`
	State       string  `json:"state"`
	Reason      string  `json:"reason,omitempty"` // terminal-state audit note
}

// terminalKeep bounds how many terminal (released) records are retained for
// audit — idempotent-release checks stay cheap, memory stays bounded.
const terminalKeep = 256

// ReservationLedger is the bounded per-node/per-direction reservation map.
// All methods are nil-safe (a nil ledger holds nothing — callers treat that
// as "no accounting", never as capacity).
type ReservationLedger struct {
	mu       sync.Mutex
	seq      int64
	byID     map[string]*Reservation
	terminal int // count of terminal records currently retained
}

// NewReservationLedger returns an empty ledger.
func NewReservationLedger() *ReservationLedger {
	return &ReservationLedger{byID: map[string]*Reservation{}}
}

// ErrNoCapacity is returned when the attested available headroom itself is
// not positive (UNKNOWN): unknown capacity is never reservable.
var ErrNoCapacity = fmt.Errorf("reservation: available capacity is UNKNOWN (<= 0) — not eligible")

// ErrExhausted is returned when active reservations plus the claim exceed
// the attested available headroom (over-allocation refused).
var ErrExhausted = fmt.Errorf("reservation: available headroom exhausted by existing reservations")

// Reserve atomically creates a reservation (Create + Validate + capacity
// check under one lock): it claims mbps of the AVAILABLE headroom the
// caller derived from VERIFIED attested evidence (estimate − load, the
// workerqual headroom computation). available <= 0 refuses (UNKNOWN never
// eligible); reservedActive + mbps > available refuses (no
// over-allocation, even under two concurrent callers). ttlSec bounds the
// reservation's life (it expires unless committed and released first).
func (l *ReservationLedger) Reserve(nodeID, direction, session string, mbps, available float64, ttlSec, now int64) (string, error) {
	if l == nil {
		return "", fmt.Errorf("reservation: no ledger")
	}
	if nodeID == "" || (direction != QualDirectionDL && direction != QualDirectionUL) {
		return "", fmt.Errorf("reservation: bad node/direction")
	}
	if mbps <= 0 {
		return "", fmt.Errorf("reservation: amount must be > 0")
	}
	if available <= 0 {
		return "", ErrNoCapacity
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.expireLocked(now)
	if l.reservedLocked(nodeID, direction)+mbps > available {
		return "", ErrExhausted
	}
	l.seq++
	id := fmt.Sprintf("resv-%d-%d", now, l.seq)
	l.byID[id] = &Reservation{
		ID: id, NodeID: nodeID, Direction: direction, Session: session,
		Mbps: mbps, IssuedAt: now, ExpiresAt: now + ttlSec, State: ResvPending,
	}
	return id, nil
}

// Validate re-checks an existing reservation against the CURRENT attested
// available headroom: it must still exist, not be terminal, and the
// reserved sum (including itself) must still fit the fresh evidence. Called
// before any state mutation that relies on the reservation (the assignment
// path's commit step).
func (l *ReservationLedger) Validate(id string, available float64, now int64) error {
	if l == nil {
		return fmt.Errorf("reservation: no ledger")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.byID[id]
	if !ok {
		return fmt.Errorf("reservation %s: unknown", id)
	}
	if r.State == ResvReleased {
		return fmt.Errorf("reservation %s: already released", id)
	}
	if now > r.ExpiresAt {
		return fmt.Errorf("reservation %s: expired", id)
	}
	if available <= 0 {
		return ErrNoCapacity
	}
	if l.reservedLocked(r.NodeID, r.Direction) > available {
		return ErrExhausted
	}
	return nil
}

// Commit finalizes a pending reservation into an ACTIVE one (the
// assignment that owns it is confirmed). Unknown/expired ids return false.
func (l *ReservationLedger) Commit(id string, now int64) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.byID[id]
	if !ok || r.State == ResvReleased || now > r.ExpiresAt {
		return false
	}
	r.State = ResvActive
	r.CommittedAt = now
	return true
}

// Release frees one reservation. IDempotent: releasing an unknown or
// already-released id is a no-op returning true for that terminal fact
// (duplicate release is safe — requirement 9).
func (l *ReservationLedger) Release(id, reason string, now int64) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.byID[id]
	if !ok {
		return true // unknown: nothing held — a duplicate release is a no-op
	}
	if r.State == ResvReleased {
		return true // already released: exactly-once semantics
	}
	r.State = ResvReleased
	r.Reason = boundedReason("released", reason)
	l.terminal++
	l.trimTerminalLocked()
	return true
}

// Revoke drops EVERY reservation held by one node (member left, revoked,
// or the node's capacity evidence failed re-verification). Idempotent.
// Returns the ids revoked this call.
func (l *ReservationLedger) Revoke(nodeID, reason string, now int64) []string {
	if l == nil || nodeID == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var ids []string
	for _, r := range l.byID {
		if r.NodeID == nodeID && r.State != ResvReleased {
			r.State = ResvReleased
			r.Reason = boundedReason("revoked", reason)
			ids = append(ids, r.ID)
		}
	}
	l.terminal += len(ids)
	l.trimTerminalLocked()
	return ids
}

// ReconcileMember enforces the restart/staleness rule for one member's
// reservations against its CURRENT attested capacity evidence: a
// reservation is trusted only while the direction's evidence stays KNOWN
// and FRESH (the same capEvidenceFreshSec window the headroom leg uses).
// A restarted node re-bases its capacity tracker — its estimate reads
// UNKNOWN (est <= 0) until re-attested — so its old reservations are
// revoked until the fresh evidence re-qualifies them; the caller must
// create NEW reservations against the new evidence (never trust stale
// ones). Returns revoked ids.
func (l *ReservationLedger) ReconcileMember(m swarm.Member, now int64) []string {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.expireLocked(now)
	var ids []string
	for _, r := range l.byID {
		if r.NodeID != string(m.ID) || r.State == ResvReleased {
			continue
		}
		var est, observedAt float64
		if r.Direction == QualDirectionUL {
			est, observedAt = m.LinkCapacityUL, float64(m.LinkObservedUL)
		} else {
			est, observedAt = m.LinkCapacityDL, float64(m.LinkObservedDL)
		}
		stale := observedAt <= 0 || now-int64(observedAt) > capEvidenceFreshSec
		if est <= 0 || stale {
			r.State = ResvReleased
			r.Reason = boundedReason("revoked", "capacity evidence UNKNOWN/STALE — node restarted or aged out (re-verify, never trust)")
			ids = append(ids, r.ID)
		}
	}
	l.terminal += len(ids)
	l.trimTerminalLocked()
	return ids
}

// Expire sweeps TTL-expired reservations to released. Returns ids expired.
func (l *ReservationLedger) Expire(now int64) []string {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.expireLocked(now)
}

// expireLocked is the unlocked sweep (caller holds l.mu).
func (l *ReservationLedger) expireLocked(now int64) []string {
	var ids []string
	for _, r := range l.byID {
		if r.State != ResvReleased && now > r.ExpiresAt {
			r.State = ResvReleased
			r.Reason = boundedReason("expired", "ttl passed")
			ids = append(ids, r.ID)
		}
	}
	l.terminal += len(ids)
	l.trimTerminalLocked()
	return ids
}

// Reserved reports the Mbps currently held (pending + active) for one
// node+direction — the amount the qualification headroom leg subtracts.
func (l *ReservationLedger) Reserved(nodeID, direction string) float64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reservedLocked(nodeID, direction)
}

// reservedLocked is the unlocked sum (caller holds l.mu).
func (l *ReservationLedger) reservedLocked(nodeID, direction string) float64 {
	var sum float64
	for _, r := range l.byID {
		if r.NodeID == nodeID && r.Direction == direction && r.State != ResvReleased {
			sum += r.Mbps
		}
	}
	return sum
}

// Reservations returns a stable (sorted) copy of the current records —
// the operator/test surface; no internal pointers escape.
func (l *ReservationLedger) Reservations() []Reservation {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Reservation, 0, len(l.byID))
	for _, r := range l.byID {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].NodeID != out[j].NodeID {
			return out[i].NodeID < out[j].NodeID
		}
		if out[i].Direction != out[j].Direction {
			return out[i].Direction < out[j].Direction
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// trimTerminalLocked keeps the terminal-record audit tail bounded.
func (l *ReservationLedger) trimTerminalLocked() {
	if l.terminal <= terminalKeep {
		return
	}
	// too many terminal records: drop the oldest by IssuedAt
	type key struct {
		id     string
		issued int64
	}
	var keys []key
	for _, r := range l.byID {
		if r.State == ResvReleased {
			keys = append(keys, key{r.ID, r.IssuedAt})
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].issued < keys[j].issued })
	drop := l.terminal - terminalKeep
	for i := 0; i < drop && i < len(keys); i++ {
		delete(l.byID, keys[i].id)
	}
	l.terminal -= drop
}

// boundedReason keeps the audit note short (same bound style as qual legs).
func boundedReason(action, reason string) string {
	s := action + ": " + reason
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}
