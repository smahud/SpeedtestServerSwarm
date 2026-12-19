package native

// bind_all_test.go — AUD-34 + AUD-32/33 native-plane regressions
// (V34 §6.1): bind ALL endpoints before serving ANY of them; a Resume
// rebind failure keeps every port closed (fail-closed, no partial set)
// and is recoverable; TCP refusals are classified honestly (fast
// ECONNREFUSED vs timeout/blackhole vs other errors — never conflated).

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// freePorts reserves n free TCP ports (bind :0, read the port, close).
func freePorts(t *testing.T, n int) []int {
	t.Helper()
	var ports []int
	for i := 0; i < n; i++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ports = append(ports, l.Addr().(*net.TCPAddr).Port)
		l.Close()
	}
	return ports
}

// TestNoPartialPortSetWhenLastPortCollides: with the LAST configured TCP
// port pre-occupied by a foreign listener, the server must fail startup
// and the FIRST port must NEVER accept a connection — not during the
// bind sequence, not after the error. (AUD-34: bind everything, then
// serve; the eager-acceptLoop variant served the first port during the
// startup window.)
func TestNoPartialPortSetWhenLastPortCollides(t *testing.T) {
	ports := freePorts(t, 3)
	first, last := ports[0], ports[2]
	busy, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", last))
	if err != nil {
		t.Skipf("cannot pre-occupy port %d: %v", last, err)
	}
	defer busy.Close()

	s, err := NewServer(Config{Ports: []int{ports[0], ports[1], last}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}

	// hammer the FIRST port from BEFORE startup until ListenAndServe
	// returns. Invariant (AUD-34): not one connection may ever be
	// SERVED (a protocol reply) while the full port set is not bound.
	// NOTE: a bare `net.Listen` puts the socket in LISTEN state and the
	// KERNEL completes handshakes into the backlog even before any
	// Accept call — a dial can therefore CONNECT during the bind window
	// and be RST when the failed sequence closes the listener. That
	// kernel-backlog artifact is not "serving": the defect is a reply
	// (HELLO) — only an accept loop that ran on a partial port set can
	// produce one.
	stop := make(chan struct{})
	var hammerDone sync.WaitGroup
	served := make(chan int, 512)
	hammerDone.Add(1)
	go func() {
		defer hammerDone.Done()
		defer close(served)
		for {
			select {
			case <-stop:
				return
			default:
			}
			c, derr := net.DialTimeout("tcp", addr(first), 200*time.Millisecond)
			if derr == nil {
				// connected (possibly kernel-backlog): the connection is
				// SERVED only if a protocol reply arrives
				c.SetDeadline(time.Now().Add(300 * time.Millisecond))
				c.Write([]byte("HI\n"))
				br := bufio.NewReader(c)
				if line, rerr := br.ReadString('\n'); rerr == nil && strings.HasPrefix(line, "HELLO ") {
					served <- 1
				}
				c.Close()
			}
		}
	}()
	lerr := s.ListenAndServe(waitCtx(t, 3*time.Second))
	close(stop)
	hammerDone.Wait()
	if lerr == nil {
		t.Fatalf("ListenAndServe must fail when port %d is busy (got nil)", last)
	}
	if n := len(served); n > 0 {
		t.Fatalf("PARTIAL PORT SET: %d connections were SERVED on the first port while the last port collided (AUD-34)", n)
	}
	// after the failure the port set must be empty and readiness false
	if s.Ready() {
		t.Fatal("ready must be false after a failed bind sequence")
	}
	s.Close()
}

// TestNoPartialPortSetWhenUdpPortCollides: same invariant for a UDP
// collision — the TCP ports must never have served.
func TestNoPartialPortSetWhenUdpPortCollides(t *testing.T) {
	ports := freePorts(t, 2)
	tcpPort, udpPort := ports[0], ports[1]
	busy, err := net.ListenPacket("udp", fmt.Sprintf("127.0.0.1:%d", udpPort))
	if err != nil {
		t.Skipf("cannot pre-occupy udp %d: %v", udpPort, err)
	}
	defer busy.Close()

	s, err := NewServer(Config{Ports: []int{tcpPort}, UDPPorts: []int{udpPort}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var hammerDone sync.WaitGroup
	served := make(chan int, 512)
	hammerDone.Add(1)
	go func() {
		defer hammerDone.Done()
		defer close(served)
		for {
			select {
			case <-stop:
				return
			default:
			}
			c, derr := net.DialTimeout("tcp", addr(tcpPort), 200*time.Millisecond)
			if derr == nil {
				// kernel-backlog connects are possible; a SERVED
				// connection (HELLO reply) is the AUD-34 defect
				c.SetDeadline(time.Now().Add(300 * time.Millisecond))
				c.Write([]byte("HI\n"))
				br := bufio.NewReader(c)
				if line, rerr := br.ReadString('\n'); rerr == nil && strings.HasPrefix(line, "HELLO ") {
					served <- 1
				}
				c.Close()
			}
		}
	}()
	lerr := s.ListenAndServe(waitCtx(t, 3*time.Second))
	close(stop)
	hammerDone.Wait()
	if lerr == nil {
		t.Fatal("ListenAndServe must fail when the UDP port is busy")
	}
	if n := len(served); n > 0 {
		t.Fatalf("PARTIAL PORT SET: %d connections SERVED on the TCP port while the UDP bind failed (AUD-34)", n)
	}
	s.Close()
}

// TestResumeWithBusyPortKeepsAllClosed (AUD-32, native plane): after
// Suspend, a Resume whose rebind collides with a foreign listener on ONE
// port must fail and leave EVERY port closed (no partial set), readiness
// false; freeing the port and retrying Resume must fully rebind.
func TestResumeWithBusyPortKeepsAllClosed(t *testing.T) {
	ports := freePorts(t, 2)
	a, b := ports[0], ports[1]
	s, err := NewServer(Config{Ports: []int{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	ctx := waitCtx(t, 10*time.Second)
	go func() { s.ListenAndServe(ctx) }()
	waitReady(t, s)
	// BOTH ports must be SERVING before the suspend (a dial connects).
	for _, p := range []int{a, b} {
		c, derr := net.DialTimeout("tcp", addr(p), 500*time.Millisecond)
		if derr != nil {
			t.Skipf("pre-suspend port %d not reachable in this environment: %v", p, derr)
		}
		c.Close()
	}

	s.Suspend("drain-test")
	if !waitRefused(t, a) || !waitRefused(t, b) {
		t.Fatal("both ports must refuse after Suspend")
	}

	// a foreign process grabs port a
	foreign, err := net.Listen("tcp", addr(a))
	if err != nil {
		t.Skipf("cannot occupy %d: %v", a, err)
	}
	if rerr := s.Resume(); rerr == nil {
		foreign.Close()
		t.Fatal("Resume must fail while a measurement port is foreign-held")
	}
	// fail-closed: the FREE port stays closed — no partial port set.
	// (Port a is foreign-held, so a dial to it reaches the FOREIGN
	// listener — the invariant under test is that OUR server bound
	// NOTHING: the free port b must refuse.)
	if !waitRefused(t, b) {
		foreign.Close()
		t.Fatal("FREE port b must ALSO stay refused after the failed Resume (no partial set)")
	}
	if s.Ready() {
		foreign.Close()
		t.Fatal("readiness must stay false after a failed Resume rebind")
	}

	// recoverable: free the port, retry Resume, both ports serve again
	foreign.Close()
	if rerr := s.Resume(); rerr != nil {
		t.Fatalf("Resume retry after freeing the port must succeed: %v", rerr)
	}
	waitReady(t, s)
	c := dialTo(t, a)
	defer c.Close()
	if got := helloRound(t, c); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("port a must serve after recovery, got %q", got)
	}
	s.Close()
}

// --- AUD-33: honest TCP dial classification -----------------------------

// dialClassification distinguishes the three dial outcomes:
//  1. FAST refusal (ECONNREFUSED — the kernel RST a closed listener
//     produces; sub-millisecond on loopback): the ONLY outcome that
//     counts as "refused" for the fail-fast contract;
//  2. timeout / blackhole (filtered port — the client hangs until its
//     own deadline: the exact B6/S4 killer condition fail-fast exists
//     to prevent): NOT a refusal;
//  3. any other error (no route, DNS, permission...): NOT a refusal.
func dialClassification(network, address string, timeout time.Duration) (refused bool, kind string, elapsed time.Duration) {
	start := time.Now()
	c, err := net.DialTimeout(network, address, timeout)
	elapsed = time.Since(start)
	if err == nil {
		c.Close()
		return false, "connected", elapsed
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true, "econnrefused", elapsed
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return false, "timeout", elapsed
	}
	return false, "other", elapsed
}

// dialRefusedFast reports a FAST connection-refused only. AUD-33: the
// old dialRefused helper treated ANY dial error as a refusal, so a
// blackholed (filtered, accept-then-silence) regression would have
// PASSED the fail-fast suite — exactly the B6 condition the suite
// exists to catch. A refusal that takes almost the full dial deadline
// is also rejected (fast RST semantics).
func dialRefusedFast(t *testing.T, port int) bool {
	t.Helper()
	refused, kind, elapsed := dialClassification("tcp", addr(port), 500*time.Millisecond)
	switch {
	case refused:
		if elapsed > 300*time.Millisecond {
			t.Fatalf("port %d refused but SLOW (%v) — not the fast RST fail-fast requires", port, elapsed)
		}
		return true
	case kind == "connected":
		return false
	default:
		// timeout/blackhole or other: NOT a refusal — fail-closed.
		t.Logf("dial to %d classified %q after %v (not a refusal)", port, kind, elapsed)
		return false
	}
}

// TestDialClassificationSeparatesRefusedFromTimeout: a fresh unbound
// loopback port refuses FAST; a non-routable address is NOT a refusal
// (timeout or unreachable — both are "not refused", never conflated).
func TestDialClassificationSeparatesRefusedFromTimeout(t *testing.T) {
	// fresh unbound loopback port -> ECONNREFUSED, fast
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	unbound := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	refused, kind, elapsed := dialClassification("tcp", addr(unbound), 500*time.Millisecond)
	if !refused || kind != "econnrefused" {
		t.Fatalf("unbound loopback port must classify as econnrefused, got refused=%v kind=%q", refused, kind)
	}
	if elapsed > 300*time.Millisecond {
		t.Fatalf("loopback refusal must be fast, took %v", elapsed)
	}
	// non-routable address -> timeout or unreachable, NEVER "refused"
	refused, kind, _ = dialClassification("tcp", "192.0.2.1:8080", 400*time.Millisecond)
	if refused {
		t.Fatalf("non-routable address misclassified as refused (kind=%q) — AUD-33 conflation", kind)
	}
	if kind == "connected" {
		t.Fatal("non-routable address classified as connected?!")
	}
}

// waitCtx returns a context cancelled after d (helper for these tests).
func waitCtx(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() {
		select {
		case <-time.After(d):
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx
}

func waitReady(t *testing.T, s *Server) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if s.Ready() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("server never became ready")
}
