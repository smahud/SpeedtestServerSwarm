package native

// sessions_test.go — V68 Phase 1 + V70 P0.4 regressions: the REAL
// measurement-session registry. V70 semantics under test:
//   - control-only activity (HI/PING/loss probes) NEVER counts as an
//     active payload session;
//   - direction-specific legs (DL/UL) count independently;
//   - completion (dl_done/ul_done/interrupted) ends the leg after the
//     done grace instead of the whole idle window;
//   - bounded memory with oldest-idle eviction + GC;
//   - the heartbeat "msess" evidence chain still carries the honest total.

import (
	"bufio"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestMeasurementSessionsControlOnlyNeverCounts(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.TouchControl(u)
	m.TouchControl(u)
	if got := m.ActiveCount(time.Minute); got != 0 {
		t.Fatalf("control-only activity must NOT count as an active payload session, got %d", got)
	}
	if got := m.ActiveDL(time.Minute); got != 0 || m.ActiveUL(time.Minute) != 0 {
		t.Fatalf("control-only legs must stay inactive, got dl=%d ul=%d", got, m.ActiveUL(time.Minute))
	}
	// the session is SEEN though (correlation/GC surface)
	if snap := m.Snapshot(); snap[u].IsZero() {
		t.Fatal("a control-touched session must be in the seen snapshot")
	}
}

func TestMeasurementSessionsDirections(t *testing.T) {
	m := NewMeasurementSessions()
	dlOnly := "11111111-2222-3333-4444-555555555555"
	ulOnly := "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE"
	both := "99999999-9999-9999-9999-999999999999"
	m.TouchDownload(dlOnly)
	m.TouchUpload(ulOnly)
	m.TouchDownload(both)
	m.TouchUpload(both)
	if got := m.ActiveCount(time.Minute); got != 3 {
		t.Fatalf("all three sessions must be active, got %d", got)
	}
	if got := m.ActiveDL(time.Minute); got != 2 {
		t.Fatalf("DL legs: dlOnly+both expected, got %d", got)
	}
	if got := m.ActiveUL(time.Minute); got != 2 {
		t.Fatalf("UL legs: ulOnly+both expected, got %d", got)
	}
}

func TestMeasurementSessionsCompletionGrace(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.TouchDownload(u)
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("active DL before completion, got %d", got)
	}
	// completion event: the leg keeps counting for the grace window
	// (multi-chunk transfers emit dl_done per command)
	m.DoneDownload(u)
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("within the done grace the leg must still count, got %d", got)
	}
	// ... and then goes quiet past the grace — completion is KNOWN, the
	// leg must stop counting long before the 90 s idle window
	// (ONE captured timestamp: separate Now() calls would land lastDL
	// nanoseconds after doneDL and read as "payload after completion")
	e := m.entries[u]
	aged := time.Now().Add(-2 * SessionDoneGrace)
	m.mu.Lock()
	e.doneDL = aged
	e.lastDL = aged
	m.mu.Unlock()
	if got := m.ActiveDL(time.Minute); got != 0 {
		t.Fatalf("a completed leg past the grace must not count, got %d", got)
	}
	// the OTHER direction is unaffected and the idle window is NOT the
	// limiter here (2×grace << window)
	if got := m.ActiveCount(DefaultSessionActiveWindow); got != 0 {
		t.Fatalf("session with only a completed DL leg must be inactive, got %d", got)
	}
	// a NEW payload touch after completion reactivates the leg (next phase)
	m.TouchDownload(u)
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("new payload after completion must reactivate, got %d", got)
	}
}

func TestMeasurementSessionsInterruptedEndsLeg(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.TouchUpload(u)
	e := m.entries[u]
	aged := time.Now().Add(-30 * time.Second) // ul_interrupted 30 s ago
	m.mu.Lock()
	e.lastUL = aged
	e.doneUL = aged
	m.mu.Unlock()
	// 30 s < window(90) but > grace(15): an interrupted leg is NOT active
	if got := m.ActiveUL(time.Minute); got != 0 {
		t.Fatalf("an interrupted UL leg past the grace must not count, got %d", got)
	}
}

func TestMeasurementSessionsGCAndShapes(t *testing.T) {
	m := NewMeasurementSessions()
	m.TouchControl("11111111-2222-3333-4444-555555555555")
	m.TouchDownload("22222222-3333-4444-5555-666666666666")
	m.TouchControl("")           // never fabricate evidence
	m.TouchControl("not-a-uuid") // invalid shape ignored
	if got := m.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("only the DL session counts (control excluded), got %d", got)
	}
	dropped := m.GC(time.Nanosecond)
	if dropped != 2 || m.ActiveCount(time.Minute) != 0 {
		t.Fatalf("GC must drop both aged entries (dropped %d, active %d)", dropped, m.ActiveCount(time.Minute))
	}
	// nil registry is a no-op everywhere (typed-nil discipline)
	var nilM *MeasurementSessions
	nilM.TouchControl("11111111-2222-3333-4444-555555555555")
	nilM.TouchDownload("11111111-2222-3333-4444-555555555555")
	nilM.TouchUpload("11111111-2222-3333-4444-555555555555")
	nilM.DoneDownload("11111111-2222-3333-4444-555555555555")
	if nilM.ActiveCount(time.Minute) != 0 || nilM.GC(time.Minute) != 0 ||
		nilM.Snapshot() != nil || nilM.SnapshotDetail() != nil {
		t.Fatal("nil registry must be inert")
	}
}

func TestMeasurementSessionsBoundedEviction(t *testing.T) {
	m := NewMeasurementSessions()
	m.max = 4 // tiny bound for the test
	m.TouchControl("11111111-1111-1111-1111-111111111111")
	m.TouchControl("22222222-2222-2222-2222-222222222222")
	m.TouchControl("33333333-3333-3333-3333-333333333333")
	m.TouchControl("44444444-4444-4444-4444-444444444444")
	if len(m.entries) != 4 {
		t.Fatalf("bound setup: %d entries", len(m.entries))
	}
	// a 5th UUID evicts the oldest-idle entry, never overflows
	m.TouchControl("55555555-5555-5555-5555-555555555555")
	if len(m.entries) > 4 {
		t.Fatalf("bound must hold, got %d entries", len(m.entries))
	}
	// active payload sessions survive eviction pressure: age the four
	// control entries, add an active DL one, then overflow with junk —
	// the evicted entries must be the idle ones
	for k, e := range m.entries {
		m.mu.Lock()
		e.lastControl = time.Now().Add(-time.Hour)
		m.mu.Unlock()
		_ = k
		break
	}
	m.mu.Lock()
	for _, e := range m.entries {
		e.lastControl = time.Now().Add(-time.Hour)
	}
	m.mu.Unlock()
	_ = m // (entries all idle now)
	m.TouchDownload("66666666-6666-6666-6666-666666666666")
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("the active DL session must survive (bound %d), got %d", m.max, got)
	}
}

func TestMeasurementSessionsTouchedByLanes(t *testing.T) {
	// The REAL registry must be touched by every measurement lane —
	// this drives the TCP NetGauge lane (HI + DOWNLOAD) and checks the
	// direction-honest count through the server accessors.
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
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()
	br := bufio.NewReader(c)

	u := "12345678-1234-1234-1234-123456789012"
	writeLine(t, c, "HI "+u+"\n")
	if line := readLine(t, br); len(line) == 0 || line[0] != 'H' {
		t.Fatalf("hello: %q", line)
	}
	// V70: session CREATION alone (HI) is control-only — NOT an active
	// payload session until a DL/UL command actually moves.
	if got := s.MeasurementSessionsActive(); got != 0 {
		t.Fatalf("HI must NOT count as an active payload session, got %d", got)
	}
	if snap := s.MeasurementSessionsRegistry().Snapshot(); snap[u].IsZero() {
		t.Fatal("the session UUID must be in the registry snapshot (seen)")
	}
	// PING is control-only too (rides the session connection)
	writeLine(t, c, "PING\n")
	_ = readLine(t, br)
	if got := s.MeasurementSessionsActive(); got != 0 {
		t.Fatalf("PING must NOT count as an active payload session, got %d", got)
	}
	// a DOWNLOAD command is DL payload activity: drain the transfer so
	// the command has actually been dispatched (writeLine alone returns
	// before the server reads the line)
	const dn = 1 << 16
	writeLine(t, c, "DOWNLOAD "+strconv.Itoa(dn)+"\n")
	got := 0
	buf := make([]byte, 32*1024)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	for got < dn {
		n, rerr := c.Read(buf)
		if n > 0 {
			got += n
		}
		if rerr != nil {
			break
		}
	}
	if got != dn {
		t.Fatalf("download drain: got %d of %d bytes", got, dn)
	}
	time.Sleep(100 * time.Millisecond) // let the dl_done emit land
	if got := s.MeasurementSessionsActiveDL(); got != 1 {
		t.Fatalf("DOWNLOAD must mark the DL leg active, got %d", got)
	}
	if got := s.MeasurementSessionsActiveUL(); got != 0 {
		t.Fatalf("no UL leg yet, got %d", got)
	}
	// after the window passes with no activity the session stops counting
	m := s.msessions
	m.mu.Lock()
	e := m.entries[u]
	now := time.Now()
	e.lastDL = now.Add(-2 * DefaultSessionActiveWindow)
	e.doneDL = now.Add(-2 * DefaultSessionActiveWindow)
	m.mu.Unlock()
	if got := s.MeasurementSessionsActive(); got != 0 {
		t.Fatalf("an idle session must stop being counted, got %d", got)
	}
}

func TestMeasurementSessionsEmitTouch(t *testing.T) {
	// every payload EVENT carrying a uuid touches the registry in its
	// DIRECTION and records completion (the HTTP web lane's events
	// arrive through the sink path).
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u := "87654321-4321-4321-4321-210987654321"
	s.emit(EventDownload, map[string]any{"uuid": u, "bytes": 100})
	if got := s.msessions.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("a DL payload event must mark the DL leg, got %d", got)
	}
	// within the grace the completed leg still counts (chunk semantics)
	if got := s.msessions.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("within the done grace the session counts, got %d", got)
	}
	// non-string / missing uuid never fabricates a session
	s.emit(EventUpload, map[string]any{"bytes": 100})
	s.emit(EventDownload, map[string]any{"uuid": 42, "bytes": 100})
	if got := s.msessions.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("junk uuid fields must not create sessions, got %d", got)
	}
	// control-class events never create payload legs
	s.emit(EventPloss, map[string]any{"uuid": u, "count": 5})
	if got := s.msessions.ActiveUL(time.Minute); got != 0 {
		t.Fatalf("a loss event must not mark the UL leg, got %d", got)
	}
}
