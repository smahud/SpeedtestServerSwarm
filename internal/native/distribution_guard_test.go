package native

// distribution_guard_test.go — V27 continuation (F04) regression tests:
// the distribution guard must close a CONCENTRATED session's connections
// only after a complete, announced, zero-share census confirms
// concentration for guardKillTicks consecutive ticks, and must FAIL OPEN
// on incomplete censuses, no announced peers, present peer shares, or a
// not-ok callback. The download registry must count ACTUAL written bytes
// (the same honesty rule as dl_done).

import (
	"bytes"
	"net"
	"testing"
	"time"
)

// guardTestServer builds a guard-enabled server with a stub census.
func guardTestServer(t *testing.T, census func(uuid string) (GuardCensus, bool)) (*Server, *memSink) {
	t.Helper()
	var sink memSink
	s, err := NewServer(Config{
		MetricsSink:       &sink,
		DistributionGuard: true,
		GuardMinBytes:     1000,
		RemoteGuardCensus: census,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, &sink
}

func concentratedCensus(string) (GuardCensus, bool) {
	return GuardCensus{Peers: 2, Announced: 2, DL: 0, UL: 0, Complete: true}, true
}

func TestDistributionGuardKillsConcentratedSession(t *testing.T) {
	s, sink := guardTestServer(t, concentratedCensus)
	uuid := "AAAAAAAA-1111-2222-3333-444444444444"

	// two live tracked connections for the session (pipe ends observable)
	c1, p1 := net.Pipe()
	defer p1.Close()
	c2, p2 := net.Pipe()
	defer p2.Close()
	s.GuardRegisterConn(uuid, c1)
	s.GuardRegisterConn(uuid, c2)

	// local DL bytes above the threshold
	s.downloadSessions.AddBytes(uuid, 4096)

	// two ticks: debounce (not yet)
	s.guardTick()
	s.guardTick()
	if evs := sink.find(EventDistributionGuard); len(evs) != 0 {
		t.Fatalf("guard killed before the debounce window: %v", evs)
	}
	p1.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	if _, err := p1.Read(make([]byte, 1)); err == nil {
		t.Fatal("connection must still be open during the debounce window")
	}

	// third consecutive concentrated tick: the session's connections close
	s.guardTick()
	for _, p := range []net.Conn{p1, p2} {
		p.SetReadDeadline(time.Now().Add(2 * time.Second))
		if _, err := p.Read(make([]byte, 1)); err == nil {
			t.Fatal("guard must have closed the session's connections")
		}
	}

	evs := sink.find(EventDistributionGuard)
	if len(evs) != 1 {
		t.Fatalf("exactly one distribution_guard event expected, got %d", len(evs))
	}
	ev := evs[0]
	if ev["reason"] != "concentrated-dl" || ev["uuid"] != uuid {
		t.Fatalf("event fields wrong: %v", ev)
	}
	if ev["local_dl"].(int64) != 4096 || ev["peer_dl"].(int64) != 0 {
		t.Fatalf("event byte accounting wrong: %v", ev)
	}
}

func TestDistributionGuardFailsOpen(t *testing.T) {
	uuid := "BBBBBBBB-1111-2222-3333-444444444444"
	cases := []struct {
		name   string
		census func(uuid string) (GuardCensus, bool)
	}{
		{"incomplete census", func(string) (GuardCensus, bool) {
			return GuardCensus{Peers: 1, Announced: 1, DL: 0, UL: 0, Complete: false}, true
		}},
		{"no announced peer", func(string) (GuardCensus, bool) {
			return GuardCensus{Peers: 2, Announced: 0, DL: 0, UL: 0, Complete: true}, true
		}},
		{"peer share present", func(string) (GuardCensus, bool) {
			return GuardCensus{Peers: 2, Announced: 2, DL: 512, UL: 512, Complete: true}, true
		}},
		{"census unavailable", func(string) (GuardCensus, bool) {
			return GuardCensus{}, false
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, sink := guardTestServer(t, tc.census)
			c, p := net.Pipe()
			defer p.Close()
			s.GuardRegisterConn(uuid, c)
			s.downloadSessions.AddBytes(uuid, 4096)
			s.uploadSessions.AddUploadBytes(uuid, 4096)
			for i := 0; i < guardKillTicks+2; i++ {
				s.guardTick()
			}
			if evs := sink.find(EventDistributionGuard); len(evs) != 0 {
				t.Fatalf("guard must fail open (%s): %v", tc.name, evs)
			}
			p.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			if _, err := p.Read(make([]byte, 1)); err == nil {
				t.Fatalf("guard must not close a healthy session (%s)", tc.name)
			}
		})
	}
}

func TestDistributionGuardBelowThresholdNoCensus(t *testing.T) {
	var called int
	s, sink := guardTestServer(t, func(string) (GuardCensus, bool) {
		called++
		return concentratedCensus("")
	})
	uuid := "CCCCCCCC-1111-2222-3333-444444444444"
	c, p := net.Pipe()
	defer p.Close()
	s.GuardRegisterConn(uuid, c)
	s.downloadSessions.AddBytes(uuid, 999) // below the 1000-byte threshold
	s.guardTick()
	if called != 0 {
		t.Fatal("below-threshold sessions must not trigger a census")
	}
	if evs := sink.find(EventDistributionGuard); len(evs) != 0 {
		t.Fatalf("no kill expected: %v", evs)
	}
}

func TestDistributionGuardIgnoresDeadSessions(t *testing.T) {
	// The byte registries are cumulative for the daemon's whole life; a
	// session that ENDED concentrated (the A0 single-path baseline is the
	// canonical case) must never be re-judged against the CURRENT peer
	// set — observed as posthumous distribution_guard events on the green
	// run 50179881582. A dead session can no longer succeed; killing it
	// is meaningless noise.
	var called int
	s, sink := guardTestServer(t, func(string) (GuardCensus, bool) {
		called++
		return concentratedCensus("")
	})
	uuid := "EEEEEEEE-1111-2222-3333-444444444444"
	// bytes FAR above the threshold but NO registered connection (the
	// session ended long ago)
	s.downloadSessions.AddBytes(uuid, 1<<30)
	s.uploadSessions.AddUploadBytes(uuid, 1<<30)
	for i := 0; i < guardKillTicks+2; i++ {
		s.guardTick()
	}
	if called != 0 {
		t.Fatal("a dead session must never trigger a census (liveness filter)")
	}
	if evs := sink.find(EventDistributionGuard); len(evs) != 0 {
		t.Fatalf("posthumous kill events must not exist: %v", evs)
	}
}

func TestDownloadRegistryCountsActualWrittenBytes(t *testing.T) {
	port, s, done := serveOne(t, nil)
	defer done()
	c := dialTo(t, port)
	defer c.Close()
	uuid := "DDDDDDDD-1111-2222-3333-444444444444"
	if r := roundTrip(t, c, "HI "+uuid+"\n"); len(r) == 0 {
		t.Fatal("no hello")
	}
	// full download: the registry must end at exactly the written total.
	// The byte accounting completes asynchronously by definition: c.Write
	// returns once the kernel owns the bytes, so the client can READ them
	// a moment before the hook's counter line runs — poll for the settled
	// total instead of asserting immediately after the read loop.
	buf := make([]byte, 4096)
	total := 0
	if _, err := c.Write([]byte("DOWNLOAD 3000\n")); err != nil {
		t.Fatal(err)
	}
	for total < 3000 {
		n, err := c.Read(buf)
		if err != nil {
			t.Fatalf("read %d: %v", total, err)
		}
		total += n
	}
	deadline := time.Now().Add(2 * time.Second)
	for s.downloadSessions.Bytes(uuid) != 3000 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if got := s.downloadSessions.Bytes(uuid); got != 3000 {
		t.Fatalf("download registry = %d, want the ACTUAL written total 3000", got)
	}
	if got := s.SessionSummary(uuid); got.DownloadBytes != 3000 {
		t.Fatalf("SessionSummary.DownloadBytes = %d, want 3000", got.DownloadBytes)
	}
}

// V27 (run 50210912285): after a kill the session's registered connection
// set is PURGED. A serving goroutine that never returns (a write blocked on
// a stalled peer) holds its deferred unregister hostage — the stale entry
// pinned a DEAD session "live" in guardActive and the guard re-killed six
// such sessions every rekill window (10 s) for the rest of the run.
func TestGuardKillPurgesConnectionSet(t *testing.T) {
	s, sink := guardTestServer(t, concentratedCensus)
	uuid := "CCCCCCCC-1111-2222-3333-444444444444"

	c1, p1 := net.Pipe()
	defer p1.Close()
	c2, p2 := net.Pipe()
	defer p2.Close()
	s.GuardRegisterConn(uuid, c1)
	s.GuardRegisterConn(uuid, c2)
	s.downloadSessions.AddBytes(uuid, 4096)

	for i := 0; i < guardKillTicks; i++ {
		s.guardTick()
	}
	if evs := sink.find(EventDistributionGuard); len(evs) != 1 {
		t.Fatalf("exactly one distribution_guard event expected, got %d", len(evs))
	}
	s.guardMu.Lock()
	_, stillTracked := s.guardConns[uuid]
	s.guardMu.Unlock()
	if stillTracked {
		t.Fatal("guard must purge the session's connection set after a kill")
	}
	// a dead session can no longer be re-judged: no further ticks census it
	for i := 0; i < guardKillTicks+2; i++ {
		s.guardTick()
	}
	if evs := sink.find(EventDistributionGuard); len(evs) != 1 {
		t.Fatalf("re-kill of a purged dead session: %d events", len(evs))
	}
}

// The WS lane registers its connections at HI (via dispatchCommand) and must
// unregister them when the handler ends (the TCP lane always did).
func TestGuardWSLaneUnregistersOnClose(t *testing.T) {
	var sink memSink
	s, err := NewServer(Config{
		MetricsSink:       &sink,
		DistributionGuard: true,
		GuardMinBytes:     1000,
		Ports:             []int{8080},
	})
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
	defer ln.Close()

	uuid := "DDDDDDDD-1111-2222-3333-444444444444"
	w := dialWS(t, ln.Addr().String())
	// no trailing \n: the official's strict WS parser rejects the glued form
	w.send([]byte("HI " + uuid))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("HELLO ")) {
		t.Fatalf("WS HI <uuid>: %q", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s.guardMu.Lock()
		_, tracked := s.guardConns[uuid]
		s.guardMu.Unlock()
		if tracked {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.guardMu.Lock()
	_, tracked := s.guardConns[uuid]
	s.guardMu.Unlock()
	if !tracked {
		t.Fatal("WS HI must register the connection with the guard")
	}
	w.close()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s.guardMu.Lock()
		_, tracked = s.guardConns[uuid]
		s.guardMu.Unlock()
		if !tracked {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if tracked {
		t.Fatal("WS handler must unregister its connection when it ends")
	}
}
