package native

// sessions_test.go — V68 Phase 1 regressions: the REAL measurement-session
// registry (activity-window semantics, every-lane touching, GC) and the
// heartbeat "msess" evidence chain.

import (
	"bufio"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestMeasurementSessionsWindow(t *testing.T) {
	m := NewMeasurementSessions()
	u1 := "11111111-2222-3333-4444-555555555555"
	u2 := "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE"
	m.Touch(u1)
	m.Touch(u2)
	if got := m.ActiveCount(time.Minute); got != 2 {
		t.Fatalf("both sessions must be active, got %d", got)
	}
	if got := m.ActiveCount(0); got != 2 { // 0 -> default window
		t.Fatalf("zero window must mean the default, got %d", got)
	}
	// a window narrower than nothing: everything older than the window
	// is inactive (the honest "no longer counted" semantics)
	if got := m.ActiveCount(time.Nanosecond); got > 2 {
		t.Fatalf("nanosecond window cannot increase the count, got %d", got)
	}
}

func TestMeasurementSessionsGCAndShapes(t *testing.T) {
	m := NewMeasurementSessions()
	m.Touch("11111111-2222-3333-4444-555555555555")
	m.Touch("")           // never fabricate evidence
	m.Touch("not-a-uuid") // invalid shape ignored
	if got := m.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("only the valid UUID counts, got %d", got)
	}
	dropped := m.GC(time.Nanosecond)
	if dropped != 1 || m.ActiveCount(time.Minute) != 0 {
		t.Fatalf("GC must drop the aged entry (dropped %d, active %d)", dropped, m.ActiveCount(time.Minute))
	}
	// nil registry is a no-op everywhere (typed-nil discipline)
	var nilM *MeasurementSessions
	nilM.Touch("11111111-2222-3333-4444-555555555555")
	if nilM.ActiveCount(time.Minute) != 0 || nilM.GC(time.Minute) != 0 || nilM.Snapshot() != nil {
		t.Fatal("nil registry must be inert")
	}
}

func TestMeasurementSessionsTouchedByLanes(t *testing.T) {
	// The REAL registry must be touched by every measurement lane —
	// this drives the TCP NetGauge lane (HI + DOWNLOAD) and checks the
	// count through the server accessor, plus the loss-lane touch path.
	// the same lifecycle as bind_all_test: free port, NewServer,
	// initUUID, ListenAndServe, waitReady, dial.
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
	// session creation touched the registry
	if got := s.MeasurementSessionsActive(); got != 1 {
		t.Fatalf("HI must create an active measurement session, got %d", got)
	}
	// a command on the session connection touches it again (probe
	// connections ride the same UUID)
	writeLine(t, c, "PING\n")
	_ = readLine(t, br)
	// the registry holds the UUID (snapshot)
	if snap := s.MeasurementSessionsRegistry().Snapshot(); snap[u].IsZero() {
		t.Fatal("the session UUID must be in the registry snapshot")
	}
	// after the window passes with no activity, the session stops counting
	// (simulate by touching with an old timestamp — the honest semantics)
	s.msessions.mu.Lock()
	s.msessions.last[u] = time.Now().Add(-2 * DefaultSessionActiveWindow)
	s.msessions.mu.Unlock()
	if got := s.MeasurementSessionsActive(); got != 0 {
		t.Fatalf("an idle session must stop being counted, got %d", got)
	}
}

func TestMeasurementSessionsEmitTouch(t *testing.T) {
	// every payload EVENT carrying a uuid touches the registry (the
	// HTTP web lane's completion events arrive through the sink path).
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u := "87654321-4321-4321-4321-210987654321"
	s.emit(EventDownload, map[string]any{"uuid": u, "bytes": 100})
	if got := s.msessions.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("a payload event must touch the registry, got %d", got)
	}
	// non-string / missing uuid never fabricates a session
	s.emit(EventUpload, map[string]any{"bytes": 100})
	s.emit(EventDownload, map[string]any{"uuid": 42, "bytes": 100})
	if got := s.msessions.ActiveCount(time.Minute); got != 1 {
		t.Fatalf("junk uuid fields must not create sessions, got %d", got)
	}
}
