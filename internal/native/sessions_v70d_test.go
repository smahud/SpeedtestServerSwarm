package native

// sessions_v70d_test.go — V70-3D CORRECTIVE regression matrix (defect D1:
// admission-aware, identity/generation-safe payload-connection handles).
//
// The V70-3D audit's failure model, closed one property per test:
//
//   1. a handle must KNOW whether its PayloadBegin admission succeeded;
//   2. a handle references its exact entry GENERATION, not just the UUID;
//   3. a STALE handle (its entry was collected — e.g. the provably-lost
//      release path — and a NEW entry was later admitted under the same
//      UUID once a slot freed) can never decrement the new entry's
//      counters;
//   4. a REFUSED-admission handle (registry full of active sessions,
//      invalid UUID) is inert: no decrement, no entry creation;
//   5. duplicate close stays idempotent; release stays exactly-once;
//   6. the production HTTP-bridge wiring expression
//      (msessions.PayloadBegin(...).End) inherits all of the above.

import (
	"sync"
	"testing"
	"time"
)

// fillActiveLocked fills the registry to its bound with sessions that are
// ALL active (in-flight payload connections) so admission of a NEW UUID
// must be refused (an active session is never evicted by admission).
func fillActiveLocked(t *testing.T, m *MeasurementSessions) {
	t.Helper()
	for i := 0; len(m.entries) < m.max; i++ {
		u := uuidN(i)
		if h := m.PayloadBegin(u, ActivityDownload); !h.Admitted() {
			t.Fatalf("filler %d must admit while there is room", i)
		}
	}
	if len(m.entries) != m.max {
		t.Fatalf("registry must be exactly full, got %d/%d", len(m.entries), m.max)
	}
}

// Registry full of ACTIVE sessions → admission of a new UUID is REFUSED:
// the handle knows it (Admitted()==false), is inert (End decrements
// nothing, creates nothing), and no entry is fabricated for the UUID.
func TestV70DAdmissionRefusalYieldsInertHandle(t *testing.T) {
	m := NewMeasurementSessions()
	m.max = 8
	fillActiveLocked(t, m)
	const u = "99999999-8888-7777-6666-555555555555"
	h := m.PayloadBegin(u, ActivityDownload)
	if h.Admitted() {
		t.Fatalf("admission must be refused when every candidate is active")
	}
	if _, ok := m.entries[u]; ok {
		t.Fatalf("a refused admission must never create an entry")
	}
	h.End() // the refused handle must be inert
	h.End() // duplicate close of an inert handle is a no-op too
	if _, ok := m.entries[u]; ok {
		t.Fatalf("an inert handle must never create an entry")
	}
	if dl, _ := m.ActiveConnections(); dl != m.max {
		t.Fatalf("the in-flight counter total must be untouched, got dl=%d want %d", dl, m.max)
	}
	// an invalid-UUID begin is inert the same way
	bad := m.PayloadBegin("not-a-uuid", ActivityDownload)
	if bad.Admitted() {
		t.Fatalf("an invalid UUID is never admitted")
	}
	bad.End()
	// a nil registry yields an inert-but-usable handle (panic safety)
	var nilM *MeasurementSessions
	nh := nilM.PayloadBegin(u, ActivityDownload)
	if nh.Admitted() {
		t.Fatalf("a nil registry never admits")
	}
	nh.End()
}

// THE core generation scenario from the audit: a slot frees up AFTER a
// refused admission (or an entry is collected), the SAME UUID is admitted
// again as a NEW entry — the OLD handle must not close the new entry.
// Here the old entry disappears through the honest production path (the
// provably-lost release: 24 h of zero activity reconciles the counters
// and the entry), then the UUID is re-admitted while the old bracket is
// still unreleased.
func TestV70DStaleGenerationNeverClosesNewEntry(t *testing.T) {
	m := NewMeasurementSessions()
	const u = "11111111-2222-3333-4444-555555555555"
	old := m.PayloadBegin(u, ActivityDownload)
	if !old.Admitted() {
		t.Fatalf("the first admission must succeed (empty registry)")
	}
	// generation #1 loses its entry: the provably-lost release path (no
	// activity of any kind past lostReleaseAge → counters reset, entry
	// dropped by the age rules).
	m.mu.Lock()
	m.entries[u].lastDL = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.entries[u].lastControl = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.mu.Unlock()
	if dropped := m.GC(DefaultSessionActiveWindow); dropped != 1 {
		t.Fatalf("the lost release must be reconciled, dropped %d", dropped)
	}
	if _, ok := m.entries[u]; ok {
		t.Fatalf("generation #1 must be gone")
	}
	// the SAME UUID is admitted again once the slot is available: a new
	// generation with a LIVE new connection.
	fresh := m.PayloadBegin(u, ActivityDownload)
	if !fresh.Admitted() {
		t.Fatalf("the re-admission must succeed (slot available)")
	}
	if got := m.SnapshotDetail()[u].ConnDL; got != 1 {
		t.Fatalf("the new entry must carry exactly its own connection, got %d", got)
	}
	// the STALE handle's bracket finally ends: it must be a full no-op for
	// the new generation (no decrement, no activity touch on it).
	before := m.SnapshotDetail()[u]
	time.Sleep(2 * time.Millisecond) // ensure a timestamp delta would be visible
	old.End()
	old.End() // duplicate delivery of the stale bracket
	after := m.SnapshotDetail()[u]
	if after.ConnDL != 1 {
		t.Fatalf("the stale handle must never decrement the new entry, got connDL=%d (want 1)", after.ConnDL)
	}
	if !after.LastDL.Equal(before.LastDL) {
		t.Fatalf("the stale handle must not fabricate activity on the new entry")
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("the new connection must remain active through the stale close, got %d", got)
	}
	// the NEW handle still works exactly-once
	fresh.End()
	if got := m.SnapshotDetail()[u].ConnDL; got != 0 {
		t.Fatalf("the fresh handle must release its own connection, got %d", got)
	}
}

// The legacy uuid-keyed PayloadEnd follows the same principles (D1): it is
// LOOKUP-ONLY — an end for an absent UUID never creates or resurrects an
// entry and never fabricates activity.
func TestV70DPayloadEndLookupOnly(t *testing.T) {
	m := NewMeasurementSessions()
	const u = "11111111-2222-3333-4444-555555555555"
	// end for a never-admitted UUID: nothing happens, nothing is created
	m.PayloadEnd(u, ActivityDownload)
	if len(m.entries) != 0 {
		t.Fatalf("an end bracket must never create an entry, got %d entries", len(m.entries))
	}
	if m.SnapshotDetail()[u].ConnDL != 0 {
		t.Fatalf("no entry, no counters")
	}
	// refused admission + legacy end (mixed-version bridge): still nothing
	m.max = 4
	fillActiveLocked(t, m)
	m.PayloadEnd("99999999-8888-7777-6666-555555555555", ActivityUpload)
	if len(m.entries) != m.max {
		t.Fatalf("the legacy end must not fabricate a refused session, got %d entries", len(m.entries))
	}
	// a live entry: the legacy end anchors the completion heuristic
	m.max = 64
	h := m.PayloadBegin(u, ActivityUpload)
	if got := m.SnapshotDetail()[u].ConnUL; got != 1 {
		t.Fatalf("begin must count, got %d", got)
	}
	m.PayloadEnd(u, ActivityUpload)
	if got := m.SnapshotDetail()[u].ConnUL; got != 0 {
		t.Fatalf("the legacy end must release, got %d", got)
	}
	// a second legacy end (duplicate) floors at zero and does not resurrect
	m.PayloadEnd(u, ActivityUpload)
	if _, ok := m.entries[u]; !ok {
		t.Fatal("sanity: the entry is still present (fresh activity)")
	}
	if got := m.SnapshotDetail()[u].ConnUL; got != 0 {
		t.Fatalf("duplicate legacy end must floor at zero, got %d", got)
	}
	h.End() // the handle's own release: no-op after the legacy end consumed it
	if got := m.SnapshotDetail()[u].ConnUL; got != 0 {
		t.Fatalf("handle end after legacy end must stay floored, got %d", got)
	}
}

// DL and UL brackets on the same UUID are independent; two handles of the
// same direction closing CONCURRENTLY never corrupt the counters (the
// exactly-once + identity properties hold under the registry mutex).
func TestV70DConcurrentCloseDLULSimultaneous(t *testing.T) {
	m := NewMeasurementSessions()
	const u = "11111111-2222-3333-4444-555555555555"
	const n = 8
	handles := make([]*PayloadConn, 0, 2*n)
	for i := 0; i < n; i++ {
		handles = append(handles, m.PayloadBegin(u, ActivityDownload), m.PayloadBegin(u, ActivityUpload))
	}
	st := m.SnapshotDetail()[u]
	if st.ConnDL != n || st.ConnUL != n {
		t.Fatalf("in-flight counts must be exact, got dl=%d ul=%d", st.ConnDL, st.ConnUL)
	}
	var wg sync.WaitGroup
	for _, h := range handles {
		wg.Add(1)
		go func(h *PayloadConn) {
			defer wg.Done()
			h.End()
			h.End() // duplicate close under concurrency
		}(h)
	}
	wg.Wait()
	st = m.SnapshotDetail()[u]
	if st.ConnDL != 0 || st.ConnUL != 0 {
		t.Fatalf("concurrent closes must release every slot exactly once, got dl=%d ul=%d", st.ConnDL, st.ConnUL)
	}
}

// The PRODUCTION HTTP-bridge wiring expression (cmd/speedtestserver wires
// SessionPayload to `msessions.PayloadBegin(guid, activity).End`) inherits
// the identity semantics: refused → inert closer, stale generation → no-op,
// exactly-once release.
func TestV70DBridgeWiringClosureIdentity(t *testing.T) {
	m := NewMeasurementSessions()
	bridge := func(guid, activity string) func() {
		return m.PayloadBegin(guid, activity).End // the exact production expression
	}
	const u = "11111111-2222-3333-4444-555555555555"
	end := bridge(u, ActivityDownload)
	if m.SnapshotDetail()[u].ConnDL != 1 {
		t.Fatalf("the bridge begin must admit and count")
	}
	// generation loss + re-admission (as in the stale-generation test)
	m.mu.Lock()
	m.entries[u].lastDL = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.entries[u].lastControl = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.mu.Unlock()
	m.GC(DefaultSessionActiveWindow)
	end2 := bridge(u, ActivityDownload) // the new generation's bracket
	if got := m.SnapshotDetail()[u].ConnDL; got != 1 {
		t.Fatalf("the re-admitted generation must count its own connection, got %d", got)
	}
	end() // the STALE bracket ends
	if got := m.SnapshotDetail()[u].ConnDL; got != 1 {
		t.Fatalf("the stale bridge closer must not close the new entry, got %d", got)
	}
	end2()
	if got := m.SnapshotDetail()[u].ConnDL; got != 0 {
		t.Fatalf("the fresh bridge closer must release, got %d", got)
	}
	// refused admission through the bridge: inert closer, no entry
	mu2 := NewMeasurementSessions()
	mu2.max = 4
	fillActiveLocked(t, mu2)
	bridge2 := func(guid, activity string) func() { return mu2.PayloadBegin(guid, activity).End }
	const v = "99999999-8888-7777-6666-555555555555"
	refused := bridge2(v, ActivityUpload)
	refused() // must be inert
	if _, ok := mu2.entries[v]; ok {
		t.Fatalf("the refused bridge closer must never create an entry")
	}
	if ul, _ := mu2.ActiveConnections(); ul != 4 {
		t.Fatalf("the refused closer must not disturb the in-flight total, got ul=%d", ul)
	}
}
