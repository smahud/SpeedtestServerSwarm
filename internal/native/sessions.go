package native

// sessions.go — V68 Phase 1 + V70 P0.4 + V70 Phase 3 (F70-01..F70-05) +
// V70 Phase 3 CORRECTIVE (audit defects A/B/C): the
// REAL measurement-session registry, direction-aware with EXACT in-flight
// payload-connection accounting and completion handling.
//
// V68: every measurement lane touches one registry per session UUID; the
// swarm heartbeat reports the count under the "msess" attestation.
//
// V70 P0.4 corrected the lifecycle semantics (control-only activity never
// counts; completion is known, not just idle; bounded memory + periodic GC).
//
// V70 Phase 3 (register F70-01/F70-02/F70-04) completes the correction:
//
//   - EXACT IN-FLIGHT PAYLOAD CONNECTION COUNT. Measurement handlers call
//     PayloadBegin/PayloadEnd around each ACTUAL payload transfer unit
//     (one validated DOWNLOAD/UPLOAD command on the NetGauge lane, one
//     validated /download or /upload request on the HTTP lane, one framed
//     payload stream on the WS lane). The registry therefore knows the
//     number of ACTIVE measurement connections per UUID and direction —
//     parallel connections are counted exactly, and "one connection
//     finished" never reads as "the whole direction finished".
//
//   - COMPLETION IS CONNECTION-DRIVEN. A direction leg whose in-flight
//     count reaches zero is complete after a short quiet grace (the
//     anti-flicker window between sequential chunks of one transfer — a
//     done event per chunk is the official clients' multi-chunk
//     behavior), not after the whole idle window. The idle window stays
//     the SAFETY cleanup for a vanished client; the done-grace stays the
//     fallback for lanes that only report completed events.
//
//   - BOUNDED ADMISSION WITHOUT REPEATED FULL SCANS. On overflow the
//     registry evicts the OLDEST-ADMITTED IDLE entry through an
//     admission-order list (O(1) per admission, no per-admission full-map
//     scan under the mutex; a rate-limited GC pass bounds it further).
//     When every candidate is an ACTIVE session the registry REFUSES the
//     new UUID (honest bound: the newcomer is simply untracked until the
//     sweeper frees space) — an active session is never evicted by the
//     admission path.
//
// The registry holds ONLY timestamps and counters — no payload, no
// addresses, no loss data. It is observability for the swarm (heartbeat
// session-load evidence) and for the operator status surface.
//
// V70 Phase 3 CORRECTIVE (defects A/B/C from the independent audit):
//
//   - A (completion ordering): the production call order is now
//     PayloadEnd BEFORE the done/interrupted emit on EVERY measurement
//     lane (netgauge TCP, WS, HTTP) — the completion event must land
//     AFTER the final activity accounting, so lastDL/lastUL can never be
//     newer than doneDL/doneUL for a completed leg. The end bracket is
//     the LAST payload word; the done event is the completion.
//
//   - B (GC never drops in-flight sessions): periodic GC (and the
//     overflow path's GC) SKIP entries with in-flight payload
//     connections. A release that was provably lost (no activity for
//     lostReleaseAge — beyond any connection deadline the server
//     enforces) is reconciled by resetting the stale counters, never by
//     silently keeping the entry alive forever.
//
//   - C (exactly-once close): PayloadBegin returns a *PayloadConn
//     per-connection handle; End() releases that ONE connection exactly
//     once. A duplicate close of connection A can never decrement
//     connection B's slot. The legacy uuid-keyed PayloadEnd pair remains
//     only for callers whose brackets are structurally once-per-request.
//
// V70-3D CORRECTIVE (defects D1/D2 from the V70-3D audit):
//
//   - D1 (admission + identity): a handle now knows whether its
//     PayloadBegin actually secured a registry entry (Admitted()), and
//     it references the EXACT entry instance it was admitted against —
//     a generation, not just the UUID. A handle whose entry is gone (or
//     was replaced by a NEW entry that now owns the same UUID) can never
//     decrement the new entry's counters: only the map entry that is
//     pointer-identical to the handle's own generation is released. A
//     refused-admission handle (registry full / invalid UUID) is inert.
//     The legacy uuid-keyed PayloadEnd is LOOKUP-ONLY: an end bracket for
//     a session that was refused admission or already collected is an
//     honest no-op — it never creates, resurrects or fabricates activity
//     for an entry.
//
//   - D2 (lost-release provability): every measurement lane now bounds
//     each payload read/write op by the same inactivity deadline
//     (netgauge/WS: cfg.MaxConnectionSeconds per frame; HTTP lane:
//     Options.HTTPPayloadSeconds per body read / body write). A payload
//     connection therefore cannot make progress without either
//     refreshing the entry's activity (progress touches) or failing its
//     op deadline — which makes the 24 h lostReleaseAge a PROOF (no op
//     could be live that long without activity), not an assumption.

import (
	"container/list"
	"sync"
	"time"
)

// DefaultSessionActiveWindow is the SAFETY idle window: a session whose
// lanes show no movement at all for 90 s (three heartbeat cadences) is
// dropped by GC even if no completion event was ever observed (vanished
// client). It is NOT the definition of "active" — payload legs go inactive
// much earlier through the completion path (in-flight count 0 + grace).
const DefaultSessionActiveWindow = 90 * time.Second

// SessionDoneGrace is how long a completed/interrupted direction leg keeps
// counting after its last in-flight connection ended (multi-chunk transfers
// issue one payload command per chunk; a quiet leg past this grace is
// finished, not active). It bounds the EXACT completion signal's smoothing,
// never replaces it.
const SessionDoneGrace = 15 * time.Second

// MaxTrackedSessions bounds registry memory (abuse resistance: a caller
// spraying random UUIDs can only displace idle entries; active payload
// sessions always have in-flight connections or fresh timestamps and are
// never evicted by admission).
const MaxTrackedSessions = 100000

// Session activity kinds (httpapi hook bridge).
const (
	ActivityControl  = "control"
	ActivityDownload = "download"
	ActivityUpload   = "upload"
)

// overflowGCInterval bounds how often the OVERFLOW admission path may run a
// full GC pass: at most one full scan per interval no matter the UUID
// churn rate (F70-04 — no repeated full-map scans under the global mutex).
const overflowGCInterval = 10 * time.Second

// evictAttempts bounds the idle-first eviction walk over the
// admission-order list before the admission gives up (refusal is honest and
// O(1); the periodic sweeper frees idle entries on its own cadence).
const evictAttempts = 32

// lostReleaseAge is the PROVABLE bound for a lost release (defect B
// correction, made sound by the V70-3D per-op deadlines): every
// measurement connection the server serves is hard-bounded per
// read/write op (netgauge/WS lanes: MaxConnectionSeconds per frame,
// default 3600 s; HTTP lane: HTTPPayloadSeconds per body read and per
// body write), and a transfer that makes progress refreshes the entry's
// activity (per-chunk progress touches), so an in-flight payload counter
// with NO activity of ANY kind for 24 h cannot belong to a connection
// whose op could still be live — every op would have failed its deadline
// long before. It is a release that was lost (a path that ended without
// its bracket), and the honest reconcile is to reset the stale counters
// and let the normal GC age rules drop the entry. Entries are never kept
// alive forever to avoid the GC, and no arbitrary timeout cuts a live
// transfer: a transfer that MOVES keeps its entry alive indefinitely.
const lostReleaseAge = 24 * time.Hour

// sessionEntry is the per-UUID lifecycle record (timestamps + counters).
type sessionEntry struct {
	lastControl time.Time     // handshake/ping/loss-probe/stats activity
	lastDL      time.Time     // DL payload activity (command/request/progress)
	lastUL      time.Time     // UL payload activity
	doneDL      time.Time     // last dl_done / dl_interrupted
	doneUL      time.Time     // last ul_done / ul_interrupted
	connDL      int           // EXACT in-flight DL payload connections (F70-02)
	connUL      int           // EXACT in-flight UL payload connections
	admitted    *list.Element // admission-order handle (eviction candidate)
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

// dlActive reports whether the DL leg is active at time now: an in-flight
// payload connection is DEFINITIVE activity; without one (unwired lane or
// between chunks) the completed-event heuristic applies — payload activity
// within the window AND within the done grace of the last completion.
func (e *sessionEntry) dlActive(now time.Time, window, grace time.Duration) bool {
	if e.connDL > 0 {
		return true // EXACT: a payload connection is in flight
	}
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
	if e.connUL > 0 {
		return true
	}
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

	// admission order (F70-04): front = oldest admitted. Eviction walks
	// from the front and only removes IDLE entries; entries removed by
	// GC unlink themselves.
	order *list.List

	lastOverflowGC time.Time

	gcOnce  sync.Once
	gcStop  chan struct{}
	gcStopC sync.Once
}

// NewMeasurementSessions returns an empty registry.
func NewMeasurementSessions() *MeasurementSessions {
	return &MeasurementSessions{entries: map[string]*sessionEntry{}, max: MaxTrackedSessions, order: list.New()}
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
			if !m.makeRoomLocked() {
				return nil // honest refusal: bound held, all candidates active
			}
		}
		e = &sessionEntry{}
		m.entries[uuid] = e
		e.admitted = m.order.PushBack(uuid)
	}
	return e
}

// makeRoomLocked frees one slot for a new UUID (caller holds m.mu, entry
// count == max). It NEVER evicts an active session: a rate-limited GC pass
// first (at most one full scan per overflowGCInterval — no repeated
// full-map scans on the admission path), then a bounded walk of the
// admission-order list evicting the OLDEST-ADMITTED IDLE entry. Returns
// false when every candidate is active — the caller then refuses the new
// UUID (the periodic sweeper will free idle entries on its own cadence).
func (m *MeasurementSessions) makeRoomLocked() bool {
	now := time.Now()
	if now.Sub(m.lastOverflowGC) >= overflowGCInterval {
		m.gcLocked(DefaultSessionActiveWindow)
		m.lastOverflowGC = now
		if len(m.entries) < m.max {
			return true
		}
	}
	for el, tries := m.order.Front(), evictAttempts; el != nil && tries > 0; el, tries = el.Next(), tries-1 {
		uuid, _ := el.Value.(string)
		if e, ok := m.entries[uuid]; !ok {
			m.order.Remove(el) // stale handle (GC removed the entry)
		} else if !e.dlActive(now, DefaultSessionActiveWindow, SessionDoneGrace) &&
			!e.ulActive(now, DefaultSessionActiveWindow, SessionDoneGrace) {
			// oldest-admitted IDLE entry: evict it (never an active session)
			m.unlinkLocked(uuid, e)
			return true
		}
	}
	return false
}

// unlinkLocked removes one entry (and its admission-order handle).
func (m *MeasurementSessions) unlinkLocked(uuid string, e *sessionEntry) {
	if e.admitted != nil {
		m.order.Remove(e.admitted)
		e.admitted = nil
	}
	delete(m.entries, uuid)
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

// PayloadConn is ONE in-flight payload connection's exactly-once release
// handle (defect C correction): the handle identifies the connection, not
// just the UUID+direction pair, so a duplicate close of connection A can
// never consume connection B's slot. End() is idempotent — the first call
// releases the connection, every later call is a no-op — which makes the
// safe pattern "defer handle.End()" plus explicit ends on early paths.
//
// V70-3D (defect D1): the handle carries the EXACT sessionEntry instance
// it was admitted against (its generation). End() releases that entry only
// while it is still the map's current owner of the UUID — a handle that
// outlives its entry (GC) or that meets a NEW entry re-admitted under the
// same UUID after a slot freed up never decrements the new entry's
// counters. A handle from a refused admission (registry full, invalid
// UUID, nil registry) carries no entry: Admitted() is false and End() is
// inert.
type PayloadConn struct {
	m     *MeasurementSessions
	uuid  string
	kind  string
	entry *sessionEntry // the generation this handle was admitted against (guarded by m.mu)
	done  bool          // guarded by m.mu
}

// Admitted reports whether this handle's PayloadBegin actually secured a
// registry entry (admission success). Nil-safety: a nil handle is never
// admitted. The measurement lanes do not NEED to branch on this — an
// unadmitted handle is inert by construction — but tests and operators
// can verify honest refusals instead of guessing.
func (p *PayloadConn) Admitted() bool {
	if p == nil || p.m == nil {
		return false
	}
	m := p.m
	m.mu.Lock()
	defer m.mu.Unlock()
	return p.entry != nil
}

// End releases the ONE payload connection this handle tracks, exactly once
// (completion, interruption, connection close — all the same honest end).
// A nil handle (invalid UUID, refused admission, nil registry) is a no-op.
// A handle whose entry generation no longer owns the UUID (entry collected,
// or a NEW entry admitted under the same UUID after the slot freed) is a
// full no-op: it never touches the new entry's counters (V70-3D D1).
func (p *PayloadConn) End() {
	if p == nil || p.m == nil {
		return
	}
	m := p.m
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.done {
		return // exactly-once: duplicate close is a no-op, never another connection's slot
	}
	p.done = true
	if p.entry == nil {
		return // refused admission: an inert handle decrements nothing
	}
	e, ok := m.entries[p.uuid]
	if !ok || e == nil || e != p.entry {
		return // entry gone (GC), or a NEW generation now owns this UUID:
		// the stale handle must not close the new entry's slot
	}
	switch p.kind {
	case ActivityDownload:
		if e.connDL > 0 {
			e.connDL--
		}
		e.lastDL = time.Now()
	case ActivityUpload:
		if e.connUL > 0 {
			e.connUL--
		}
		e.lastUL = time.Now()
	}
}

// PayloadBegin records the start of ONE actual payload connection unit for
// uuid+kind and returns its exactly-once release handle — called by the
// measurement handlers ONLY after the request passed its validation
// (F70-03: a rejected request never counts). kind is ActivityDownload or
// ActivityUpload; any other kind is control-only (the handle is then inert).
// The measurement lanes MUST release through the handle (End), not the
// legacy uuid-keyed PayloadEnd. When admission is REFUSED (registry full
// with every candidate active, invalid UUID, nil registry) the returned
// handle is inert: Admitted()==false and End() can never decrement any
// entry — the caller tracks nothing until the sweeper frees a slot.
func (m *MeasurementSessions) PayloadBegin(uuid, kind string) *PayloadConn {
	if m == nil {
		return &PayloadConn{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	h := &PayloadConn{m: m, uuid: uuid, kind: kind}
	e := m.entry(uuid)
	if e == nil {
		return h // refused admission: inert handle (D1)
	}
	h.entry = e // bind the handle to THIS entry generation (D1)
	switch kind {
	case ActivityDownload:
		e.connDL++
		e.lastDL = time.Now()
	case ActivityUpload:
		e.connUL++
		e.lastUL = time.Now()
	default:
		e.lastControl = time.Now()
	}
	return h
}

// PayloadEnd is the LEGACY uuid-keyed end bracket — retained for callers
// whose begin/end pair is structurally once-per-request and that cannot
// hold the per-connection handle (the httpapi bridge wires its per-request
// closer to PayloadBegin in production; mixed-version nodes may still use
// this pair). V70-3D (defect D1): it is LOOKUP-ONLY — an end for a UUID the
// registry does not currently hold (admission was refused, or the entry was
// already collected) is an honest no-op: it never CREATES an entry, never
// resurrects a collected one, and never fabricates activity for it. The
// counter floors at zero: a duplicate close never underflows.
func (m *MeasurementSessions) PayloadEnd(uuid, kind string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[uuid]
	if !ok || e == nil {
		return // lookup-only: no entry is created or resurrected by an end
	}
	switch kind {
	case ActivityDownload:
		if e.connDL > 0 {
			e.connDL--
		}
		e.lastDL = time.Now() // anchor the completion heuristic
	case ActivityUpload:
		if e.connUL > 0 {
			e.connUL--
		}
		e.lastUL = time.Now()
	default:
		e.lastControl = time.Now()
	}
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

// ActiveConnections reports the EXACT total in-flight payload connections
// (DL+UL) across all tracked sessions (operator surface; F70-02).
func (m *MeasurementSessions) ActiveConnections() (dl, ul int) {
	if m == nil {
		return 0, 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.entries {
		if e.connDL > 0 {
			dl += e.connDL
		}
		if e.connUL > 0 {
			ul += e.connUL
		}
	}
	return dl, ul
}

// gcLocked drops entries whose last activity of any kind is older than the
// window — EXCEPT entries with in-flight payload connections (defect B
// correction: a session whose connection is still open is never dropped,
// however stale its timestamps; a live long transfer cannot be cut by GC).
// A release that was provably lost (no activity of any kind for
// lostReleaseAge, far beyond every connection deadline the server
// enforces) is reconciled: the stale counters are reset to zero and the
// entry then falls to the normal age rules. Caller holds m.mu.
func (m *MeasurementSessions) gcLocked(window time.Duration) {
	now := time.Now()
	cut := now.Add(-window)
	lostCut := now.Add(-lostReleaseAge)
	for k, e := range m.entries {
		last := e.lastAny()
		if last.After(cut) {
			continue // fresh enough: stays
		}
		if e.connDL > 0 || e.connUL > 0 {
			if last.After(lostCut) {
				continue // in-flight connection: NEVER dropped by periodic GC
			}
			// provably-lost release: the connection deadline bound makes a
			// live connection impossible this old — reset the stale counters
			// (the entry now falls through to the normal age rules below).
			e.connDL, e.connUL = 0, 0
		}
		if !last.After(cut) {
			m.unlinkLocked(k, e)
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
	ConnDL      int       `json:"conn_dl,omitempty"` // EXACT in-flight DL payload connections
	ConnUL      int       `json:"conn_ul,omitempty"` // EXACT in-flight UL payload connections
}

// SnapshotDetail returns the full per-UUID lifecycle view (operator/test
// surface; timestamps and counters only, no payload).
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
			ConnDL:   e.connDL, ConnUL: e.connUL,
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
