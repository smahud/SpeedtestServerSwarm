package native

// failfast_lifecycle_test.go — V33 Phase 4 + the F1 regression proof.
//
// F1 evidence (run 50393120119, v15-lab, artifact 17270145493): the
// daemon's post-SIGTERM window still ACCEPTED a new connection
// (conn_open at +40 ms, 371 µs lifetime, source = a swarm peer) because
// Close() never closed the listeners. The repair (mux.go) makes Close
// actually unbind, and adds Suspend/Resume so the durable drain state
// (F22) translates into a CLOSED measurement port — the wire shape the
// official client can fail over from (B5/S3: RST at connect time),
// instead of the blackhole that kills client tests (B6/S4).
//
// All tests here are hermetic fixtures: no netns, no official client,
// no external process. PASS_LAB scope: the daemon's own listener
// lifecycle contract.

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

// startServing spins a REAL server on a reserved ephemeral port using
// the production bind path (bindAllLocked — exactly what ListenAndServe
// and Resume call), so Suspend/Resume cycle the same port. A
// StartSuspended server binds nothing until Resume().
func startServing(t *testing.T, mutate func(*Config)) (int, *Server, *memSink, func()) {
	t.Helper()
	sink := &memSink{}
	cfg := Config{MetricsSink: sink}
	if mutate != nil {
		mutate(&cfg)
	}
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	if len(cfg.Ports) == 0 {
		cfg.Ports = []int{port}
	}
	s, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !s.suspended {
		s.closeMu.Lock()
		if err := s.bindAllLocked(); err != nil {
			s.closeMu.Unlock()
			t.Fatal(err)
		}
		s.closeMu.Unlock()
	}
	return port, s, sink, func() { s.Close() }
}

func addr(port int) string {
	return (&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: port}).String()
}

// helloRound sends HI and reads the reply line.
func helloRound(t *testing.T, c net.Conn) string {
	t.Helper()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("HI\n")); err != nil {
		t.Fatalf("write HI: %v", err)
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		t.Fatalf("read HELLO: %v", err)
	}
	return strings.TrimSpace(line)
}

// dialRefused reports whether a TCP dial to the port is REFUSED FAST
// (ECONNREFUSED — the kernel RST of a closed listener). AUD-33 (V34
// §6.1): the old helper treated ANY dial error as a refusal, so a
// BLACKHOLED port (timeout — filtered or accept-then-silence, the exact
// B6/S4 killer condition) would have passed as "refused". Now the
// outcome classes are distinct: fast econnrefused = refused; timeout or
// any other error = NOT refused (fail-closed: the test fails, it never
// silently passes).
func dialRefused(port int) bool {
	c, err := net.DialTimeout("tcp", addr(port), 500*time.Millisecond)
	if err == nil {
		c.Close()
		return false
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

// waitRefused polls until the port refuses or the deadline passes.
func waitRefused(t *testing.T, port int) bool {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if dialRefused(port) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// TestCloseRefusesNewConnections is the F1 regression: after Close(),
// a dial must be REFUSED (connection refused / RST), never accepted,
// and no conn_open may be recorded post-close.
func TestCloseRefusesNewConnections(t *testing.T) {
	port, s, sink, stop := startServing(t, nil)
	defer stop()

	c := dialTo(t, port)
	defer c.Close()
	if got := helloRound(t, c); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("pre-close reply = %q", got)
	}
	c.Close()

	nBefore := len(sink.find(EventConnOpen))
	if nBefore == 0 {
		t.Fatalf("expected the pre-close conn_open event")
	}
	s.Close()
	if !waitRefused(t, port) {
		t.Fatalf("post-close dial still succeeded: the listener stayed bound (F1 regression)")
	}
	// refused dials never reach the daemon: no new conn_open
	if nAfter := len(sink.find(EventConnOpen)); nAfter != nBefore {
		t.Fatalf("conn_open count changed after Close (before=%d after=%d)", nBefore, nAfter)
	}
}

// TestSuspendRefusesFastThenResumeRebinds: Suspend closes the port
// (refused fast — never accepted-then-idle), an in-flight connection
// keeps serving (drain semantics), Resume rebinds the SAME port and
// serves again, and the state transitions are observable in the
// serving_gate events.
func TestSuspendRefusesFastThenResumeRebinds(t *testing.T) {
	port, s, sink, stop := startServing(t, nil)
	defer stop()

	// in-flight session BEFORE suspension
	c := dialTo(t, port)
	defer c.Close()
	if got := helloRound(t, c); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("pre-suspend reply = %q", got)
	}

	s.Suspend("maintenance-drain")

	// new connections refused FAST (never accepted-then-idle)
	if !waitRefused(t, port) {
		t.Fatalf("post-suspend dial still accepted — port must be closed (B6)")
	}

	// in-flight connection is NOT killed and still answers
	if got := helloRound(t, c); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("in-flight connection broken by Suspend: reply = %q (must keep draining)", got)
	}

	// the suspend transition is observable
	evs := sink.find(EventServingGate)
	if len(evs) == 0 || evs[len(evs)-1]["allowed"] != false || evs[len(evs)-1]["reason"] != "maintenance-drain" {
		t.Fatalf("serving_gate transition = %v (want allowed=false reason=maintenance-drain)", evs)
	}
	if s.Ready() {
		t.Fatalf("ready must be false while suspended (F29 honesty)")
	}

	// Resume rebinds and serves again
	if err := s.Resume(); err != nil {
		t.Fatalf("resume: %v", err)
	}
	c3 := dialTo(t, port)
	defer c3.Close()
	if got := helloRound(t, c3); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("post-resume reply = %q", got)
	}
	if !s.Ready() {
		t.Fatalf("ready must be true after Resume")
	}
	evs = sink.find(EventServingGate)
	if evs[len(evs)-1]["allowed"] != true {
		t.Fatalf("serving_gate after resume = %v (want allowed=true)", evs[len(evs)-1])
	}

	// idempotence: double Suspend / Resume are no-ops
	s.Suspend("again")
	s.Suspend("again")
	if err := s.Resume(); err != nil {
		t.Fatalf("second resume: %v", err)
	}
	if err := s.Resume(); err != nil {
		t.Fatalf("resume when not suspended must be a no-op, got %v", err)
	}
}

// TestStartSuspendedNeverBinds: a server constructed with
// StartSuspended runs ListenAndServe WITHOUT ever binding; the port
// stays closed until Resume() succeeds, the start-suspended refusal
// event is emitted on the real serve path, and Resume after Close
// fails closed.
func TestStartSuspendedNeverBinds(t *testing.T) {
	port, s, sink, stop := startServing(t, func(c *Config) { c.StartSuspended = true })
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serveDone := make(chan error, 1)
	go func() { serveDone <- s.ListenAndServe(ctx) }()

	// give the serve path a moment, then confirm nothing ever bound
	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if len(sink.find(EventServingGate)) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s.Ready() {
		t.Fatalf("start-suspended server must not report ready")
	}
	if len(s.listeners) != 0 || len(s.udps) != 0 {
		t.Fatalf("start-suspended server must have no bound sockets")
	}
	if !dialRefused(port) {
		t.Fatalf("start-suspended server must refuse connections (port closed)")
	}
	evs := sink.find(EventServingGate)
	if len(evs) == 0 || evs[len(evs)-1]["allowed"] != false {
		t.Fatalf("start-suspended must emit a refusal event, got %v", evs)
	}
	if evs[len(evs)-1]["reason"] != "start-suspended:durable-drain" {
		t.Fatalf("start-suspended reason = %v", evs[len(evs)-1]["reason"])
	}

	// Resume binds and serves on the REAL serve path
	if err := s.Resume(); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if len(s.listeners) != 1 {
		t.Fatalf("resume must bind the configured port")
	}
	c := dialTo(t, port)
	defer c.Close()
	if got := helloRound(t, c); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("post-resume reply = %q", got)
	}

	// shutdown via the real path (ctx cancel -> Close) then Resume fails
	cancel()
	select {
	case <-serveDone:
	case <-time.After(3 * time.Second):
		t.Fatalf("ListenAndServe did not return after cancel")
	}
	if err := s.Resume(); err == nil {
		t.Fatalf("resume after Close must fail")
	}
}

// TestSuspendDoesNotBlockClose: Close after Suspend terminates cleanly.
func TestSuspendDoesNotBlockClose(t *testing.T) {
	_, s, _, stop := startServing(t, nil)
	defer stop()
	s.Suspend("x")
	done := make(chan struct{})
	go func() { s.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Close deadlocked after Suspend")
	}
}

// TestSuspendedUDPAlsoRefused: Suspend closes the UDP responder too —
// a valid LOSS datagram on the server's OWN bound port gets no answer
// while suspended (bounded wait), and answers again after Resume.
func TestSuspendedUDPAlsoRefused(t *testing.T) {
	port, s, _, stop := startServing(t, nil)
	defer stop()
	uuid := "ABCDEF12-3456-7890-ABCD-EF1234567890"
	s.registerSession(uuid, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 5555})
	msg := []byte("LOSS 111 7 " + uuid + " 222\n")

	ask := func(wait time.Duration) bool {
		c, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.SetWriteDeadline(time.Now().Add(time.Second))
		if _, err := c.WriteTo(msg, (&net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: port})); err != nil {
			t.Fatal(err)
		}
		c.SetReadDeadline(time.Now().Add(wait))
		buf := make([]byte, 128)
		_, _, err = c.ReadFrom(buf)
		return err == nil
	}

	if !ask(2 * time.Second) {
		t.Fatalf("pre-suspend LOSS echo missing")
	}
	s.Suspend("drain")
	if ask(700 * time.Millisecond) {
		t.Fatalf("LOSS answered while suspended — the UDP responder must be closed")
	}
	if err := s.Resume(); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if !ask(2 * time.Second) {
		t.Fatalf("LOSS echo missing after Resume — the UDP responder must rebind")
	}
}
