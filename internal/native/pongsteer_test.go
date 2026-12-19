package native

// pongsteer_test.go — V33 Phase 3 regression suite for the bounded,
// load-based PONG steering policy (B2/E5b) and its probe-vs-session
// discriminator. Hermetic fixtures only: PASS_LAB scope — the policy
// contract, not official-client behavior (that is B1–B14 evidence).
//
// The mandated case matrix (master prompt Phase 3 item 9): normal,
// busy, threshold boundary, hysteresis, recovery, missing metric
// (disabled policy), stale/no metric behavior, concurrent probes, and
// established-measurement-unaffected.

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// newFastSteer builds a policy with a test-shrunk dwell (the production
// steerDwell is 5 s; the seams are identical, the clock is not).
func newFastSteer(capacityMbps float64) *PongSteer {
	p := NewPongSteer(capacityMbps)
	p.dwell = 50 * time.Millisecond
	return p
}

// tick advances the policy by one cadence step.
func tick(p *PongSteer, dl, ul float64) {
	p.Observe(dl, ul)
	time.Sleep(10 * time.Millisecond)
}

// TestSteerDisabledWithoutCapacity: a nil policy and a zero-capacity
// policy never delay anything (fail-safe: no fabricated "busy").
func TestSteerDisabledWithoutCapacity(t *testing.T) {
	var nilPolicy *PongSteer
	if d := nilPolicy.Delay(); d != 0 {
		t.Fatalf("nil policy delayed: %v", d)
	}
	p := NewPongSteer(0)
	if p.Enabled() {
		t.Fatalf("zero capacity must disable")
	}
	for i := 0; i < 12; i++ {
		tick(p, 1e6, 1e6) // absurd load on a disabled policy
	}
	if p.Busy() || p.Delay() != 0 {
		t.Fatalf("disabled policy steered (busy=%v)", p.Busy())
	}
}

// TestSteerBusyEnterAndExit: sustained >=70% enters busy after the
// dwell; the band between 50% and 70% keeps busy (hysteresis); only
// sustained <50% exits.
func TestSteerBusyEnterAndExit(t *testing.T) {
	p := newFastSteer(1000) // 1000 Mbps capacity
	// idle: never busy
	for i := 0; i < 8; i++ {
		tick(p, 10, 10)
	}
	if p.Busy() {
		t.Fatalf("idle node went busy")
	}
	// 69%: below entry — never busy
	for i := 0; i < 8; i++ {
		tick(p, 690, 0)
	}
	if p.Busy() {
		t.Fatalf("69%% (below the 70%% entry) went busy")
	}
	// 71% sustained: busy after the dwell, delay = the E5b bound
	for i := 0; i < 8; i++ {
		tick(p, 710, 0)
	}
	if !p.Busy() {
		t.Fatalf("71%% sustained never went busy")
	}
	if d := p.Delay(); d != steerDelay {
		t.Fatalf("busy delay = %v, want the E5b bound %v", d, steerDelay)
	}
	// 60% (inside the hysteresis band): STILL busy
	for i := 0; i < 8; i++ {
		tick(p, 600, 0)
	}
	if !p.Busy() {
		t.Fatalf("hysteresis broken: 60%% flipped busy off without <50%%")
	}
	// 49% sustained: exits
	for i := 0; i < 8; i++ {
		tick(p, 490, 0)
	}
	if p.Busy() {
		t.Fatalf("49%% sustained never exited busy")
	}
	if d := p.Delay(); d != 0 {
		t.Fatalf("delay after exit = %v", d)
	}
}

// TestSteerDwellRequiresSustainedCondition: a 5-tick burst of overload
// followed by idle never enters busy (dwell = 5s at the 1s cadence; 4
// ticks must not flip).
func TestSteerDwellRequiresSustainedCondition(t *testing.T) {
	p := newFastSteer(100)
	for i := 0; i < 4; i++ { // 4 consecutive overloaded ticks only
		tick(p, 500, 0)
	}
	if p.Busy() {
		t.Fatalf("4 overloaded ticks entered busy without the 5s dwell")
	}
	for i := 0; i < 3; i++ {
		tick(p, 0, 0)
	}
	for i := 0; i < 4; i++ {
		tick(p, 500, 0)
	}
	if p.Busy() {
		t.Fatalf("non-sustained bursts flipped busy (oscillation guard broken)")
	}
}

// TestSteerNegativeRatesClamped: counter restarts (process-global
// counters reset) clamp to zero and never invent busy.
func TestSteerNegativeRatesClamped(t *testing.T) {
	p := NewPongSteer(100)
	for i := 0; i < 10; i++ {
		tick(p, -500, -500)
	}
	if p.Busy() {
		t.Fatalf("negative rates went busy")
	}
	if busy, dl, ul, cap := p.Snapshot(); busy || dl != 0 || ul != 0 || cap != 100 {
		t.Fatalf("snapshot = (%v, %v, %v, %v)", busy, dl, ul, cap)
	}
}

// TestSteerConcurrentProbesSafe: Delay() from many connection goroutines
// while Observe ticks is race-free (go test -race covers the rest).
func TestSteerConcurrentProbesSafe(t *testing.T) {
	p := newFastSteer(100)
	var probes sync.WaitGroup
	var observer sync.WaitGroup
	stop := make(chan struct{})
	observer.Add(1)
	go func() {
		defer observer.Done()
		tk := time.NewTicker(5 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				p.Observe(500, 0)
			}
		}
	}()
	for i := 0; i < 32; i++ {
		probes.Add(1)
		go func() {
			defer probes.Done()
			for j := 0; j < 50; j++ {
				p.Delay()
				p.Busy()
				p.Snapshot()
			}
		}()
	}
	done := make(chan struct{})
	go func() { probes.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatalf("concurrent probe consults deadlocked")
	}
	close(stop)
	observer.Wait()
}

// steerServer: a real TCP server with the steering policy wired and a
// memSink, on an ephemeral port.
func steerServer(t *testing.T, p *PongSteer) (int, *Server, *memSink, func()) {
	t.Helper()
	sink := &memSink{}
	s, err := NewServer(Config{MetricsSink: sink, PongSteer: p})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	return ln.Addr().(*net.TCPAddr).Port, s, sink, func() { s.Close() }
}

// readReply writes one command line and returns the trimmed reply.
func sendCmd(t *testing.T, c net.Conn, cmd string) (string, time.Duration) {
	t.Helper()
	start := time.Now()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Write([]byte(cmd + "\n")); err != nil {
		t.Fatalf("write %q: %v", cmd, err)
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		t.Fatalf("read after %q: %v", cmd, err)
	}
	return strings.TrimSpace(line), time.Since(start)
}

// TestSteerDelaysProbeShapedPingsOnly: with the policy BUSY, a
// probe-shaped connection (HI -> PING, the E0/B2 shape) sees the
// bounded delay on its pongs, while a session connection (GETIP
// before PING — the d1/c1/f1 capture shape) is never delayed, and a
// measurement DOWNLOAD is never delayed.
func TestSteerDelaysProbeShapedPingsOnly(t *testing.T) {
	p := newFastSteer(100)
	for i := 0; i < 8; i++ {
		tick(p, 5000, 0) // deep overload, sustained
	}
	if !p.Busy() {
		t.Fatalf("fixture not busy")
	}
	port, _, _, stop := steerServer(t, p)
	defer stop()

	// probe-shaped connection: HI then PINGs — delayed
	c := dialTo(t, port)
	defer c.Close()
	if rep, d := sendCmd(t, c, "HI"); !strings.HasPrefix(rep, "HELLO ") || d > 100*time.Millisecond {
		t.Fatalf("probe HI reply=%q d=%v (HELLO must never be delayed)", rep, d)
	}
	rep, d := sendCmd(t, c, "PING 1")
	if rep != "PONG "+strings.SplitN(rep, " ", 2)[1] && !strings.HasPrefix(rep, "PONG ") {
		t.Fatalf("probe PING reply = %q", rep)
	}
	if d < steerDelay {
		t.Fatalf("busy probe PING not steered: d=%v (want >= %v)", d, steerDelay)
	}
	if d > 2*steerDelay {
		t.Fatalf("steering exceeded its bound: d=%v", d)
	}

	// session connection: GETIP first — its pongs are NEVER delayed
	c2 := dialTo(t, port)
	defer c2.Close()
	if rep, d := sendCmd(t, c2, "GETIP"); !strings.HasPrefix(rep, "YOURIP ") || d > 100*time.Millisecond {
		t.Fatalf("session GETIP reply=%q d=%v", rep, d)
	}
	rep, d = sendCmd(t, c2, "PING 1")
	if !strings.HasPrefix(rep, "PONG ") {
		t.Fatalf("session PING reply = %q", rep)
	}
	if d > 100*time.Millisecond {
		t.Fatalf("session-latency PING was steered (discriminator broken): d=%v", d)
	}

	// measurement traffic is never delayed: DOWNLOAD answers instantly
	c3 := dialTo(t, port)
	defer c3.Close()
	sendCmd(t, c3, "HI 11111111-2222-3333-4444-555555555555")
	rep, d = sendCmd(t, c3, "DOWNLOAD 5")
	if !strings.HasPrefix(rep, "DOWN") || d > 500*time.Millisecond {
		t.Fatalf("DOWNLOAD reply=%q d=%v (measurement must not be delayed)", rep, d)
	}
}

// TestSteerPerConnectionPongCap: a probe connection that pings more
// than the cap sees undelayed pongs afterwards (bounded exposure).
func TestSteerPerConnectionPongCap(t *testing.T) {
	p := newFastSteer(100)
	for i := 0; i < 8; i++ {
		tick(p, 5000, 0)
	}
	port, _, _, stop := steerServer(t, p)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	steered := 0
	plain := 0
	for i := 0; i < steerMaxPongs+3; i++ {
		_, d := sendCmd(t, c, "PING 1")
		if d >= steerDelay {
			steered++
		} else {
			plain++
		}
	}
	if steered != steerMaxPongs {
		t.Fatalf("steered pongs = %d, want the cap %d", steered, steerMaxPongs)
	}
	if plain != 3 {
		t.Fatalf("post-cap pongs = %d, want 3", plain)
	}
}

// TestSteerIdleNodeNeverDelays: a configured-but-idle node (not busy)
// answers probe pongs normally — the default path is untouched.
func TestSteerIdleNodeNeverDelays(t *testing.T) {
	p := NewPongSteer(1000)
	port, _, _, stop := steerServer(t, p)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	sendCmd(t, c, "HI")
	rep, d := sendCmd(t, c, "PING 1")
	if !strings.HasPrefix(rep, "PONG ") || d > 100*time.Millisecond {
		t.Fatalf("idle node steered a probe: reply=%q d=%v", rep, d)
	}
}
