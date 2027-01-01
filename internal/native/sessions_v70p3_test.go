package native

// sessions_v70p3_test.go — V70 Phase 3 (F70-01..F70-05) regression matrix
// from the work plan (Part 10.5): EXACT parallel payload-connection
// accounting per UUID and direction, connection-driven completion,
// interrupted/duplicate-close safety, admission-after-validation, race
// safety, bounded churn, GC safety and fresh-registry honesty.

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func uuidN(i int) string {
	// deterministic distinct UUIDs on the valid 8-4-4-4-12 shape
	return "0000000" + strconv.Itoa(i) + "-0000-0000-0000-00000000000" + strconv.Itoa(i%10)
}

// 1+2+3: two DL connections on one UUID; one finishes, the registry still
// counts the session active; the exact in-flight count is visible.
func TestV70P3ParallelConnectionsExact(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.PayloadBegin(u, ActivityDownload)
	m.PayloadBegin(u, ActivityDownload)
	snap := m.SnapshotDetail()[u]
	if snap.ConnDL != 2 {
		t.Fatalf("two in-flight DL connections must count exactly, got %d", snap.ConnDL)
	}
	if m.ActiveDL(time.Minute) != 1 {
		t.Fatalf("one session active with two connections, got %d", m.ActiveDL(time.Minute))
	}
	// one connection ends: the OTHER still keeps the session active
	m.PayloadEnd(u, ActivityDownload)
	snap = m.SnapshotDetail()[u]
	if snap.ConnDL != 1 || !snap.ActiveDL {
		t.Fatalf("one connection left: conn=%d active=%v", snap.ConnDL, snap.ActiveDL)
	}
	dl, ul := m.ActiveConnections()
	if dl != 1 || ul != 0 {
		t.Fatalf("aggregate in-flight: dl=%d ul=%d, want 1/0", dl, ul)
	}
}

// 4: when ALL connections of the direction ended, the leg is no longer
// active (after the bounded done-grace — the anti-flicker window between
// sequential chunks of one transfer, not the 90 s idle window).
func TestV70P3CompletionWhenAllConnectionsEnded(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.PayloadBegin(u, ActivityDownload)
	m.PayloadEnd(u, ActivityDownload)
	m.DoneDownload(u) // dl_done lands with the last connection end
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("within the done grace the leg still counts (chunk semantics), got %d", got)
	}
	// age past the grace: the leg is complete — long before the idle window
	e := m.entries[u]
	aged := time.Now().Add(-2 * SessionDoneGrace)
	m.mu.Lock()
	e.lastDL = aged
	e.doneDL = aged
	m.mu.Unlock()
	if got := m.ActiveDL(time.Minute); got != 0 {
		t.Fatalf("all connections ended + grace passed: leg must be inactive, got %d", got)
	}
	if got := m.ActiveCount(DefaultSessionActiveWindow); got != 0 {
		t.Fatalf("the session must be inactive, got %d", got)
	}
}

// 5+6: DL and UL concurrent; the DL leg finishing never stops the UL leg.
func TestV70P3DirectionsIndependent(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.PayloadBegin(u, ActivityDownload)
	m.PayloadBegin(u, ActivityUpload)
	if m.ActiveDL(time.Minute) != 1 || m.ActiveUL(time.Minute) != 1 {
		t.Fatalf("both legs must be active, dl=%d ul=%d", m.ActiveDL(time.Minute), m.ActiveUL(time.Minute))
	}
	m.PayloadEnd(u, ActivityDownload)
	m.DoneDownload(u)
	// the DL leg's in-flight count is exactly zero (its connections all
	// ended); the leg itself stays counted through the bounded done-grace
	// (anti-flicker between sequential chunks) — and the UL leg is fully
	// unaffected by the DL completion.
	snap := m.SnapshotDetail()[u]
	if snap.ConnDL != 0 || snap.ConnUL != 1 {
		t.Fatalf("DL connections all ended, UL still in flight: conn_dl=%d conn_ul=%d", snap.ConnDL, snap.ConnUL)
	}
	if m.ActiveUL(time.Minute) != 1 {
		t.Fatalf("UL leg must still be active after DL completed, got %d", m.ActiveUL(time.Minute))
	}
	// age the DL leg past the grace: the completed direction stops
	// counting while the UL leg keeps going
	e := m.entries[u]
	aged := time.Now().Add(-2 * SessionDoneGrace)
	m.mu.Lock()
	e.lastDL = aged
	e.doneDL = aged
	m.mu.Unlock()
	if got := m.ActiveDL(time.Minute); got != 0 {
		t.Fatalf("completed DL leg must stop counting, got %d", got)
	}
	if got := m.ActiveUL(time.Minute); got != 1 {
		t.Fatalf("UL leg unaffected, got %d", got)
	}
}

// 7+8: an interrupted connection is cleaned up; a duplicate close never
// underflows (no negative counters, no stolen slots).
func TestV70P3InterruptedAndDuplicateCloseSafe(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.PayloadBegin(u, ActivityUpload)
	m.PayloadBegin(u, ActivityUpload)
	// interrupted connection ends once...
	m.PayloadEnd(u, ActivityUpload)
	// ...and the close event is delivered AGAIN (duplicate close)
	m.PayloadEnd(u, ActivityUpload)
	m.PayloadEnd(u, ActivityUpload)
	m.PayloadEnd(u, ActivityUpload)
	snap := m.SnapshotDetail()[u]
	if snap.ConnUL != 0 {
		t.Fatalf("duplicate close must floor at zero, got %d", snap.ConnUL)
	}
	if snap.ConnUL < 0 {
		t.Fatalf("negative counter")
	}
	// a fresh connection after the churn is still counted exactly
	m.PayloadBegin(u, ActivityUpload)
	if got := m.SnapshotDetail()[u].ConnUL; got != 1 {
		t.Fatalf("fresh connection after duplicate closes, got %d", got)
	}
}

// 9: a request that fails validation never counts (real TCP lane: a
// malformed DOWNLOAD argument answers ERROR before any payload).
func TestV70P3InvalidRequestNotCounted(t *testing.T) {
	port := freePorts(t, 1)[0]
	s, err := NewServer(Config{Ports: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	ctx := waitCtx(t, 10*time.Second)
	go func() { _ = s.ListenAndServe(ctx) }()
	waitReady(t, s)
	defer s.Close()
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	u := "12345678-1234-1234-1234-123456789012"
	writeLine(t, c, "HI "+u+"\n")
	if line := readLine(t, br); len(line) == 0 || line[0] != 'H' {
		t.Fatalf("hello: %q", line)
	}
	// invalid DOWNLOAD (non-numeric size): ERROR, no payload activity
	writeLine(t, c, "DOWNLOAD notanumber\n")
	if line := strings.TrimSpace(readLine(t, br)); line != "ERROR" {
		t.Fatalf("invalid DOWNLOAD must answer ERROR, got %q", line)
	}
	// out-of-range DOWNLOAD (negative): ERROR, no payload activity
	writeLine(t, c, "DOWNLOAD -1\n")
	if line := strings.TrimSpace(readLine(t, br)); line != "ERROR" {
		t.Fatalf("negative DOWNLOAD must answer ERROR, got %q", line)
	}
	if got := s.MeasurementSessionsActiveDL(); got != 0 {
		t.Fatalf("invalid requests must not count as DL activity, got %d", got)
	}
	// a VALID download counts exactly one connection WHILE it is in
	// flight: a transfer large enough that the socket buffers cannot
	// hold it — the server is still writing when the client has read its
	// first chunk, so the exact in-flight count must be visible mid-air.
	const dn = 64 << 20
	writeLine(t, c, "DOWNLOAD "+strconv.Itoa(dn)+"\n")
	buf := make([]byte, 64*1024)
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	read := 0
	for read < 256<<10 {
		n, rerr := c.Read(buf)
		read += n
		if rerr != nil {
			t.Fatalf("mid-transfer read failed after %d bytes: %v", read, rerr)
		}
	}
	if dl, ul := s.msessions.ActiveConnections(); dl != 1 || ul != 0 {
		t.Fatalf("one exact in-flight DL connection expected mid-transfer, got dl=%d ul=%d", dl, ul)
	}
	// interrupt the transfer (client goes away): the connection ends and
	// the exact count is cleaned up
	c.Close()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if dl, _ := s.msessions.ActiveConnections(); dl == 0 {
			return // cleaned up: interrupted connection removed
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("interrupted connection must be cleaned up (in-flight DL still > 0)")
}

// 10: control-only requests never count (registry level; the lane-level
// proofs live in sessions_test.go — this pins the hook contract).
func TestV70P3ControlOnlyRequestsNotCounted(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.TouchByKind(u, "control")
	m.TouchByKind(u, "ping")
	m.TouchByKind(u, "") // unknown kinds fail toward control, never payload
	if m.ActiveCount(time.Minute) != 0 {
		t.Fatal("control-only kinds must never count")
	}
	m.TouchByKind(u, ActivityDownload)
	if m.ActiveDL(time.Minute) != 1 {
		t.Fatal("download kind must count")
	}
}

// 11: concurrent use is race-safe (run under -race).
func TestV70P3ConcurrentAccess(t *testing.T) {
	m := NewMeasurementSessions()
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			u := uuidN(w)
			for i := 0; i < 200; i++ {
				m.PayloadBegin(u, ActivityDownload)
				m.PayloadBegin(u, ActivityUpload)
				m.TouchControl(u)
				m.ActiveCount(time.Minute)
				m.ActiveConnections()
				m.SnapshotDetail()
				m.PayloadEnd(u, ActivityDownload)
				m.PayloadEnd(u, ActivityUpload)
			}
		}(w)
	}
	wg.Wait()
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("all connections ended: dl=%d ul=%d", dl, ul)
	}
}

// 12: high UUID churn keeps the registry bounded (and never needs a
// per-admission full-map scan — admission is O(1) plus the bounded walk).
func TestV70P3BoundedUnderChurn(t *testing.T) {
	m := NewMeasurementSessions()
	m.max = 16
	for i := 0; i < 200; i++ {
		m.TouchControl(uuidN(i)) // churn: distinct UUIDs, all going idle
	}
	if len(m.entries) > m.max {
		t.Fatalf("bound must hold under churn, got %d > %d", len(m.entries), m.max)
	}
	m.lastOverflowGC = time.Time{} // force the overflow path's GC branch
	for i := 200; i < 260; i++ {
		m.PayloadBegin(uuidN(i), ActivityDownload)
	}
	if len(m.entries) > m.max {
		t.Fatalf("bound must hold under payload churn, got %d > %d", len(m.entries), m.max)
	}
}

// 13 (companion to TestMeasurementSessionsBoundedEviction): when every
// candidate is an ACTIVE session, admission is refused — an active session
// is never evicted, and the bound still holds.
func TestV70P3RefusesWhenAllActive(t *testing.T) {
	m := NewMeasurementSessions()
	m.max = 4
	uuids := []string{
		"11111111-1111-1111-1111-111111111111",
		"22222222-2222-2222-2222-222222222222",
		"33333333-3333-3333-3333-333333333333",
		"44444444-4444-4444-4444-444444444444",
	}
	for _, u := range uuids {
		m.PayloadBegin(u, ActivityDownload)
	}
	// overflow with every slot active: the new UUID is REFUSED (no
	// registry growth, no eviction of an active session)
	m.PayloadBegin("55555555-5555-5555-5555-555555555555", ActivityDownload)
	if len(m.entries) != 4 {
		t.Fatalf("bound held but active sessions must not be evicted, got %d entries", len(m.entries))
	}
	if got := m.ActiveDL(time.Minute); got != 4 {
		t.Fatalf("all four active sessions must survive, got %d", got)
	}
	// once one goes idle (its connection ends + grace), a new UUID fits again
	m.PayloadEnd(uuids[0], ActivityDownload)
	e := m.entries[uuids[0]]
	aged := time.Now().Add(-2 * SessionDoneGrace)
	m.mu.Lock()
	e.lastDL = aged
	e.doneDL = aged
	m.mu.Unlock()
	m.lastOverflowGC = time.Time{} // allow the overflow GC branch to run
	m.PayloadBegin("66666666-6666-6666-6666-666666666666", ActivityDownload)
	if len(m.entries) > 4 {
		t.Fatalf("bound must hold, got %d", len(m.entries))
	}
	if got := m.ActiveDL(time.Minute); got != 4 {
		t.Fatalf("three old actives + one newcomer expected, got %d", got)
	}
}

// 14: a fresh registry (process restart) reports zero active sessions —
// no phantom active session can exist from stale state.
func TestV70P3FreshRegistryHasNoPhantomSessions(t *testing.T) {
	m := NewMeasurementSessions()
	if got := m.ActiveCount(time.Minute); got != 0 {
		t.Fatalf("fresh registry must start at zero, got %d", got)
	}
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("fresh registry in-flight: dl=%d ul=%d", dl, ul)
	}
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.MeasurementSessionsActive() != 0 || s.MeasurementSessionsActiveDL() != 0 || s.MeasurementSessionsActiveUL() != 0 {
		t.Fatal("a restarted daemon starts with no active measurement sessions")
	}
}
