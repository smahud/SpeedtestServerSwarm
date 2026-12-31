package native

// sessions.go — V68 Phase 1 (mandate 6.3 + 3.5): the REAL measurement-session
// registry.
//
// The V67 worker qualification derived its session-load leg from the
// loss-accounting report (armed records) — the V68 mandate forbids exactly
// that: "Jangan menggunakan status Armed dari loss-accounting sebagai
// pengganti indikator measurement session yang masih aktif." This registry
// is the correct indicator: EVERY measurement lane touches it as payload
// flows, and "active" means "payload-bearing activity for this session
// UUID within the active window":
//
//   - TCP NetGauge lane: session creation at HI (registerSession) and
//     every command dispatched on a session connection (the engine's probe
//     connections — PING/PLOSS — carry the SAME session UUID, so a live
//     session keeps touching throughout its lifetime);
//   - WebSocket lane: same dispatchCommand path (the WS lane runs the
//     identical command parser);
//   - UDP loss lane: every loss probe datagram (INITPLOSS/PLOSS) touches
//     its UUID — a live session's probes flow continuously;
//   - HTTP web lane: every /download, /upload, /hello and /ping request
//     carrying ?guid= touches at arrival (httpapi Options.SessionActivity)
//     and every completed/interrupted payload event touches again through
//     the metrics sink.
//
// The registry holds ONLY uuid->lastActivity timestamps — no payload, no
// addresses, no loss counters. It is observability for the swarm
// (heartbeat session-load evidence via the "msess" attestation) and for
// the operator status surface.

import (
	"sync"
	"time"
)

// MeasurementSessions tracks per-session-UUID last activity across every
// measurement lane. Safe for concurrent use.
type MeasurementSessions struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// NewMeasurementSessions returns an empty registry.
func NewMeasurementSessions() *MeasurementSessions {
	return &MeasurementSessions{last: map[string]time.Time{}}
}

// Touch records activity for a session UUID. Empty/invalid-shape UUIDs
// are ignored (never fabricate evidence).
func (m *MeasurementSessions) Touch(uuid string) {
	if m == nil || uuid == "" || !validUUID(uuid) {
		return
	}
	m.mu.Lock()
	m.last[uuid] = time.Now()
	m.mu.Unlock()
}

// ActiveCount reports how many distinct session UUIDs had activity within
// the given window (the honest "concurrent measurement sessions" number;
// a session that went quiet longer than the window is no longer counted,
// even if its connection object still exists).
func (m *MeasurementSessions) ActiveCount(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	cut := time.Now().Add(-window)
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, t := range m.last {
		if t.After(cut) {
			n++
		}
	}
	return n
}

// GC drops entries older than the window (call opportunistically; bounded
// memory). Returns the number of dropped entries.
func (m *MeasurementSessions) GC(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	cut := time.Now().Add(-window)
	m.mu.Lock()
	defer m.mu.Unlock()
	dropped := 0
	for k, t := range m.last {
		if !t.After(cut) {
			delete(m.last, k)
			dropped++
		}
	}
	return dropped
}

// Snapshot returns the uuid->lastActivity map copy (operator surface).
func (m *MeasurementSessions) Snapshot() map[string]time.Time {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]time.Time, len(m.last))
	for k, v := range m.last {
		out[k] = v
	}
	return out
}

// DefaultSessionActiveWindow is the activity window that defines "an
// active measurement session": 90 s = three heartbeat cadences (30 s) — a
// session is counted while its lanes show any movement in the last three
// heartbeats, and stops being counted the moment they do not.
const DefaultSessionActiveWindow = 90 * time.Second

// Server accessor (the daemon's agent callback reads this every
// heartbeat; nil-safe).
func (s *Server) MeasurementSessionsActive() int {
	return s.msessions.ActiveCount(DefaultSessionActiveWindow)
}

// MeasurementSessionsRegistry exposes the shared registry (operator
// surfaces, labs; nil-safe).
func (s *Server) MeasurementSessionsRegistry() *MeasurementSessions {
	return s.msessions
}
