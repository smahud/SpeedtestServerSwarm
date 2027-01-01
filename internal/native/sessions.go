package native

// sessions.go — V68 Phase 1 + V70 P0.4 correction: the REAL measurement-session
// registry, direction-aware with completion handling.
//
// V68: every measurement lane touches one registry per session UUID; the
// swarm heartbeat reports the count under the "msess" attestation.
//
// V70 (§9.1 / P0.4) corrects the lifecycle semantics:
//
//   - CONTROL-ONLY ACTIVITY DOES NOT COUNT. PING/handshake/GETIP/loss-probe
//     and similar control traffic updates the "seen" timestamp (session
//     correlation) but never marks a session as an active payload session.
//     Only DL payload activity (DOWNLOAD command, /download request,
//     dl_done) and UL payload activity (UPLOAD command, /upload request,
//     ul_done) make a leg active.
//
//   - COMPLETION IS KNOWN, NOT JUST IDLE. A dl_done/dl_interrupted (or
//     ul_done/ul_interrupted) event completes that direction's leg: the leg
//     stops counting as active once the DoneGrace quiet period passes with
//     no further payload — instead of lingering for the whole idle window.
//     The idle window remains the SAFETY cleanup (a vanished client), not
//     the definition of an active session.
//
//   - BOUNDED MEMORY + PERIODIC GC. Entries are capped; on overflow the
//     registry GCs first and then evicts the oldest-idle entry. A periodic
//     sweeper (started by the long-lived server path) runs GC on its own
//     instead of relying solely on opportunistic access.
//
// The registry holds ONLY timestamps — no payload, no addresses, no loss
// counters. It is observability for the swarm (heartbeat session-load
// evidence) and for the operator status surface.

import (
	"sync"
	"time"
)

// DefaultSessionActiveWindow is the SAFETY idle window: a session whose
// lanes show no movement at all for 90 s (three heartbeat cadences) is
// dropped by GC even if no completion event was ever observed (vanished
// client). It is NOT the definition of "active" — payload legs go inactive
// much earlier through the completion path (DoneGrace below).
const DefaultSessionActiveWindow = 90 * time.Second

// SessionDoneGrace is how long a completed/interrupted direction leg keeps
// counting after its last done event (multi-chunk transfers emit dl_done per
// command; a quiet leg past this grace is finished, not active).
const SessionDoneGrace = 15 * time.Second

// MaxTrackedSessions bounds registry memory (abuse resistance: a caller
// spraying random UUIDs can evict only the oldest-idle entries; active
// payload sessions always have fresh timestamps and survive).
const MaxTrackedSessions = 100000

// Session activity kinds (httpapi hook bridge).
const (
	ActivityControl   = "control"
	ActivityDownload  = "download"
	ActivityUpload    = "upload"
)

// sessionEntry is the per-UUID lifecycle record (timestamps only).
type sessionEntry struct {
	lastControl time.Time // handshake/ping/loss-probe/stats activity
	lastDL      time.Time // DL payload activity (command/request/progress)
	lastUL      time.Time // UL payload activity
	doneDL      time.Time // last dl_done / dl_interrupted
	doneUL      time.Time // last ul_done / ul_interrupted
}

func (e *sessionEntry) lastAny() time.Time {
	t := e.lastControl
	if e.lastDL.After(t) {
		t = e.lastDL
	}
	if e.lastUL.After(t) {
		t = e.lastUL
	}
	if e.doneDL.After(t) {
		t = e.doneDL
	}
	if e.doneUL.After(t) {
		t = e.doneUL
	}
	return t
}

// dlActive reports whether the DL leg is active at time now: payload
// activity within the window AND (activity after the last completion OR
// the completion itself within the done grace — mid-transfer chunks).
func (e *sessionEntry) dlActive(now time.Time, window, grace time.Duration) bool {
	if e.lastDL.IsZero() || !e.lastDL.After(now.Add(-window)) {
		return false
	}
	if e.doneDL.IsZero() || e.lastDL.After(e.doneDL) {
		// no completion, or payload flowed after the last completion
		return true
	}
	// the leg's last word was a completion (done >= last payload):
	// count only within the done grace, then it is finished
	return e.doneDL.After(now.Add(-grace))
}

func (e *sessionEntry) ulActive(now time.Time, window, grace time.Duration) bool {
	if e.lastUL.IsZero() || !e.lastUL.After(now.Add(-window)) {
		return false
	}
	if e.doneUL.IsZero() || e.lastUL.After(e.doneUL) {
		return true
	}
	return e.doneUL.After(now.Add(-grace))
}

// MeasurementSessions tracks per-session-UUID lifecycle across every
// measurement lane. Safe for concurrent use.
type MeasurementSessions struct {
	mu      sync.Mutex
	entries map[string]*sessionEntry
	max     int

	gcOnce  sync.Once
	gcStop  chan struct{}
	gcStopC sync.Once
}

// NewMeasurementSessions returns an empty registry.
func NewMeasurementSessions() *MeasurementSessions {
	return &MeasurementSessions{entries: map[string]*sessionEntry{}, max: MaxTrackedSessions}
}

// entry returns (creating if needed) the entry for uuid under lock; nil-safe
// and shape-gated (never fabricate evidence for junk UUIDs).
func (m *MeasurementSessions) entry(uuid string) *sessionEntry {
	if m == nil || uuid == "" || !validUUID(uuid) {
		return nil
	}
	e, ok := m.entries[uuid]
	if !ok {
		if len(m.entries) >= m.max {
			// bound: GC first (cheap), then evict oldest-idle
			m.gcLocked(DefaultSessionActiveWindow)
			if len(m.entries) >= m.max && len(m.entries) > 0 {
				var oldestK string
				var oldestT time.Time
				first := true
				for k, v := range m.entries {
					t := v.lastAny()
					if first || t.Before(oldestT) {
						oldestK, oldestT, first = k, t, false
					}
				}
				delete(m.entries, oldestK)
			}
		}
		e = &sessionEntry{}
		m.entries[uuid] = e
	}
	return e
}

// TouchControl records control-only activity (handshake, PING, GETIP,
// loss probes, stats): the session is SEEN but is NOT an active payload
// session.
func (m *MeasurementSessions) TouchControl(uuid string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if e := m.entry(uuid); e != nil {
		e.lastControl = time.Now()
	}
	m.mu.Unlock()
}

// TouchDownload records DL payload activity for a session UUID.
func (m *MeasurementSessions) TouchDownload(uuid string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if e := m.entry(uuid); e != nil {
		e.lastDL = time.Now()
	}
	m.mu.Unlock()
}

// TouchUpload records UL payload activity for a session UUID.
func (m *MeasurementSessions) TouchUpload(uuid string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if e := m.entry(uuid); e != nil {
		e.lastUL = time.Now()
	}
	m.mu.Unlock()
}

// DoneDownload records a completed/interrupted DL leg (dl_done /
// dl_interrupted): after SessionDoneGrace with no further DL payload the
// leg stops counting as active.
func (m *MeasurementSessions) DoneDownload(uuid string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if e := m.entry(uuid); e != nil {
		e.doneDL = time.Now()
	}
	m.mu.Unlock()
}

// DoneUpload records a completed/interrupted UL leg.
func (m *MeasurementSessions) DoneUpload(uuid string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if e := m.entry(uuid); e != nil {
		e.doneUL = time.Now()
	}
	m.mu.Unlock()
}

// TouchByKind is the httpapi hook bridge: kind is one of the Activity*
// constants (unknown kinds fall back to control — fail toward NOT counting).
func (m *MeasurementSessions) TouchByKind(uuid, kind string) {
	switch kind {
	case ActivityDownload:
		m.TouchDownload(uuid)
	case ActivityUpload:
		m.TouchUpload(uuid)
	default:
		m.TouchControl(uuid)
	}
}

// Touch is retained for callers that only know "some activity happened"
// (e.g. generic control-plane touches): it records CONTROL activity only —
// payload lanes must use the direction-specific methods.
func (m *MeasurementSessions) Touch(uuid string) {
	m.TouchControl(uuid)
}

// ActiveCount reports how many distinct session UUIDs have an ACTIVE
// payload leg (DL or UL) — control-only sessions are excluded by design.
func (m *MeasurementSessions) ActiveCount(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, e := range m.entries {
		if e.dlActive(now, window, SessionDoneGrace) || e.ulActive(now, window, SessionDoneGrace) {
			n++
		}
	}
	return n
}

// ActiveDL reports sessions with an active DL payload leg.
func (m *MeasurementSessions) ActiveDL(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, e := range m.entries {
		if e.dlActive(now, window, SessionDoneGrace) {
			n++
		}
	}
	return n
}

// ActiveUL reports sessions with an active UL payload leg.
func (m *MeasurementSessions) ActiveUL(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, e := range m.entries {
		if e.ulActive(now, window, SessionDoneGrace) {
			n++
		}
	}
	return n
}

// gcLocked drops entries whose last activity of any kind is older than the
// window. Caller holds m.mu.
func (m *MeasurementSessions) gcLocked(window time.Duration) {
	cut := time.Now().Add(-window)
	for k, e := range m.entries {
		if !e.lastAny().After(cut) {
			delete(m.entries, k)
		}
	}
}

// GC drops entries idle past the window and returns the number dropped.
func (m *MeasurementSessions) GC(window time.Duration) int {
	if m == nil {
		return 0
	}
	if window <= 0 {
		window = DefaultSessionActiveWindow
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	before := len(m.entries)
	m.gcLocked(window)
	return before - len(m.entries)
}

// StartPeriodicGC starts the background sweeper (every 30 s). It is
// started by the long-lived server path (ListenAndServe) and stopped by
// Close; starting twice is a no-op. The interval is min(window/3, 30s).
func (m *MeasurementSessions) StartPeriodicGC() {
	if m == nil {
		return
	}
	m.gcOnce.Do(func() {
		m.gcStop = make(chan struct{})
		every := DefaultSessionActiveWindow / 3
		if every > 30*time.Second || every <= 0 {
			every = 30 * time.Second
		}
		go func() {
			t := time.NewTicker(every)
			defer t.Stop()
			for {
				select {
				case <-m.gcStop:
					return
				case <-t.C:
					m.GC(DefaultSessionActiveWindow)
				}
			}
		}()
	})
}

// StopPeriodicGC stops the background sweeper (idempotent).
func (m *MeasurementSessions) StopPeriodicGC() {
	if m == nil {
		return
	}
	m.gcStopC.Do(func() {
		if m.gcStop != nil {
			close(m.gcStop)
		}
	})
}

// SessionState describes one session's lifecycle (operator/test surface).
type SessionState struct {
	LastControl time.Time `json:"last_control,omitempty"`
	LastDL      time.Time `json:"last_dl,omitempty"`
	LastUL      time.Time `json:"last_ul,omitempty"`
	DoneDL      time.Time `json:"done_dl,omitempty"`
	DoneUL      time.Time `json:"done_ul,omitempty"`
	ActiveDL    bool      `json:"active_dl"`
	ActiveUL    bool      `json:"active_ul"`
}

// SnapshotDetail returns the full per-UUID lifecycle view (operator/test
// surface; timestamps only, no payload).
func (m *MeasurementSessions) SnapshotDetail() map[string]SessionState {
	if m == nil {
		return nil
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]SessionState, len(m.entries))
	for k, e := range m.entries {
		out[k] = SessionState{
			LastControl: e.lastControl, LastDL: e.lastDL, LastUL: e.lastUL,
			DoneDL: e.doneDL, DoneUL: e.doneUL,
			ActiveDL: e.dlActive(now, DefaultSessionActiveWindow, SessionDoneGrace),
			ActiveUL: e.ulActive(now, DefaultSessionActiveWindow, SessionDoneGrace),
		}
	}
	return out
}

// Snapshot returns uuid->lastActivity (any kind) for compatibility with the
// V68 operator surface.
func (m *MeasurementSessions) Snapshot() map[string]time.Time {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]time.Time, len(m.entries))
	for k, v := range m.entries {
		out[k] = v.lastAny()
	}
	return out
}

// Server accessors (the daemon's agent callback reads these every
// heartbeat; nil-safe).

// MeasurementSessionsActive reports sessions with an active payload leg
// (DL or UL) — the V68 total, now direction-honest.
func (s *Server) MeasurementSessionsActive() int {
	return s.msessions.ActiveCount(DefaultSessionActiveWindow)
}

// MeasurementSessionsActiveDL reports sessions with an active DL leg.
func (s *Server) MeasurementSessionsActiveDL() int {
	return s.msessions.ActiveDL(DefaultSessionActiveWindow)
}

// MeasurementSessionsActiveUL reports sessions with an active UL leg.
func (s *Server) MeasurementSessionsActiveUL() int {
	return s.msessions.ActiveUL(DefaultSessionActiveWindow)
}

// MeasurementSessionsRegistry exposes the shared registry (operator
// surfaces, labs; nil-safe).
func (s *Server) MeasurementSessionsRegistry() *MeasurementSessions {
	return s.msessions
}
