package native

// v49_hardening_test.go — V49 Workstream A hardening regressions
// (2026-12-27). Every test here pins a defect fixed in the V49 cycle:
//
//   N1  WS 64-bit frame length with the high bit set -> int64 underflow
//       past the limit check -> make([]byte, negative) PANIC (remote
//       unauthenticated daemon kill). Fixed in readWSFrame.
//   N2  The LIVE TCP lane (serveNetGaugeReader) registered connections
//       into the distribution guard at HI but never unregistered them
//       (only the dead serveNetGauge loop and the WS lane had the defer)
//       — an unbounded guardConns leak under STS_DISTRIBUTION_GUARD=1.
//   N3  No deadline existed between TCP accept and the first read chunk
//       (nor for the TLS handshake / WS upgrade headers / HTTP keep-alive
//       head wait): a silent socket held its MaxConnections slot forever.
//   N4  The UUID-less PLOSS fallback scanned ALL sessions globally while
//       the event mode claimed "ip-latest-fallback" — a cross-session
//       information leak (one client could read another client's loss
//       counters).
//   N6  The WS UPLOAD_STATS stream had no ~15 s cap (the TCP lane's
//       AUD-38 reference parity cap) — a hostile dur kept the stream
//       alive as long as the client read.
//   N7  Every WS connection was admitted TWICE into the per-IP stats
//       (muxConn + serveNetGaugeWS), halving the effective per-IP
//       connection cap for the WS lane.

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// ---- V49-N1: the negative 64-bit WS frame length must never panic ----

func TestV49WSFrame64BitHighBitLengthNoPanic(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()

	// One healthy WS round-trip first (proves the lane works).
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("HI"))
	if got := string(w.recv()); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("control HELLO, got %q", got)
	}

	// The attack frame: FIN+text, masked, extended 64-bit length with the
	// high bit set (>= 2^63). int64(uint64) is NEGATIVE, which used to
	// slip past `plen > limit` and reach make([]byte, plen) -> panic ->
	// process death.
	w.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	w.c.Write([]byte{0x81, 0xFF})
	var ext [8]byte
	binary.BigEndian.PutUint64(ext[:], 0x8000000000000000)
	w.c.Write(ext[:])
	w.c.Write([]byte{1, 2, 3, 4}) // mask bytes; payload never arrives

	// The server must simply drop the connection (oversize/RST class) —
	// and the daemon must still be alive.
	w.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 16)
	if _, err := w.c.Read(buf); err == nil {
		// any response (or clean close) is fine; a RESET is expected
		_ = err
	}
	w.close()

	// Survival probe: a fresh connection still gets a HELLO.
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("HI\n")); err != nil {
		t.Fatalf("server did not survive the 64-bit length frame: %v", err)
	}
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "HELLO ") {
		t.Fatalf("post-attack HELLO: %q err=%v — the daemon appears dead", line, err)
	}
}

// ---- V49-N2: the live TCP lane must unregister from the guard ----

func TestV49TCPLaneGuardUnregistersOnClose(t *testing.T) {
	s, err := NewServer(Config{
		DistributionGuard: true,
		GuardMinBytes:     1000,
		Ports:             []int{8080},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()

	uuid := "EEEEEEEE-1111-2222-3333-444444444444"
	c := dialTo(t, port)
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("HI " + uuid + "\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "HELLO ") {
		t.Fatalf("TCP HI: %q err=%v", line, err)
	}

	waitFor := func(cond bool) bool {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			s.guardMu.Lock()
			_, tracked := s.guardConns[uuid]
			s.guardMu.Unlock()
			if tracked == cond {
				return true
			}
			time.Sleep(10 * time.Millisecond)
		}
		return false
	}
	if !waitFor(true) {
		t.Fatal("TCP HI must register the connection with the guard")
	}
	c.Close()
	if !waitFor(false) {
		t.Fatal("V49-N2 regression: the TCP lane leaked the guard registration after close (guardConns entry retained forever)")
	}
}

// ---- V49-N3: accept→first-byte deadline ----

func TestV49FirstByteDeadlineClosesSilentSocket(t *testing.T) {
	port, _, stop := serveOne(t, func(c *Config) { c.FirstByteSeconds = 1 })
	defer stop()

	c := dialTo(t, port)
	defer c.Close()
	start := time.Now()
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 16)
	_, err := c.Read(buf)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("silent socket should have been closed by the first-byte deadline")
	}
	if elapsed > 4*time.Second {
		t.Fatalf("first-byte close took %v, want ~1s (deadline not applied?)", elapsed)
	}

	// Control: a client that speaks immediately is unaffected.
	c2 := dialTo(t, port)
	defer c2.Close()
	c2.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c2.Write([]byte("HI\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c2)
	line, err := br.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "HELLO ") {
		t.Fatalf("immediate client must be served: %q err=%v", line, err)
	}
}

// ---- V49-N4: the UUID-less PLOSS fallback is IP-filtered ----

func TestV49PLOSSFallbackDoesNotLeakForeignSessions(t *testing.T) {
	port, s, stop := serveOne(t, nil)
	defer stop()

	// A "foreign" session (different source IP) with nonzero counters,
	// registered directly through the same entry the HI lane uses.
	foreign := "ABABABAB-1111-2222-3333-444444444444"
	s.registerSession(foreign, &net.TCPAddr{IP: net.ParseIP("203.0.113.7"), Port: 1})
	s.mu.Lock()
	if sess, ok := s.sessions[foreign]; ok {
		sess.mu.Lock()
		sess.count, sess.dupes, sess.maxSeq = 42, 3, 99
		sess.last = time.Now()
		sess.mu.Unlock()
	}
	s.mu.Unlock()

	// A UUID-less connection from 127.0.0.1 asks PLOSS: it must NOT see
	// the foreign session's numbers (pre-V49: PLOSS 42 3 99).
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("PLOSS\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(line) != "PLOSS 0 0 0" {
		t.Fatalf("V49-N4 regression: UUID-less PLOSS answered %q — the global fallback leaked the foreign session", line)
	}
}

// ---- V49-N6: the WS UPLOAD_STATS stream is capped at ~15 s ----

func TestV49WSUploadStatsStreamCap(t *testing.T) {
	port, s, stop := serveOne(t, nil)
	defer stop()

	uuid := "ACACACAC-1111-2222-3333-444444444444"

	// Attribute session bytes BEFORE opening the stats stream (the
	// production shape; otherwise the stream closes at the first tick).
	c2 := dialTo(t, port)
	defer c2.Close()
	c2.SetDeadline(time.Now().Add(25 * time.Second))
	br2 := bufio.NewReader(c2)
	if _, err := c2.Write([]byte("HI " + uuid + "\n")); err != nil {
		t.Fatal(err)
	}
	if line, err := br2.ReadString('\n'); err != nil || !strings.HasPrefix(line, "HELLO ") {
		t.Fatalf("HELLO: %q err=%v", line, err)
	}
	s.uploadSessions.AddUploadBytes(uuid, 8192)

	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	defer w.close()
	// The WS stream needs a session on its OWN connection (cs.uuid).
	w.send([]byte("HI " + uuid))
	if got := string(w.recvTimeout(2 * time.Second)); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("WS HELLO, got %q", got)
	}
	w.send([]byte("UPLOAD_STATS 9223372036854775807 100"))
	// ack line
	if got := string(w.recvTimeout(2 * time.Second)); !strings.Contains(got, `"t":"u"`) {
		t.Fatalf("ack expected, got %q", got)
	}

	// Read frames until the server closes the stream. Without the cap the
	// stream would run essentially forever (dur = max int64); with the
	// AUD-38 parity cap it must end within ~16.5 s.
	w.c.SetReadDeadline(time.Now().Add(17 * time.Second))
	n := 0
	closed := false
	for {
		buf := make([]byte, 1)
		if _, err := w.c.Read(buf); err != nil {
			closed = true
			break
		}
		n++
		if n > 1<<20 {
			t.Fatal("stream produced > 1 MiB without closing — cap not applied")
		}
	}
	if !closed {
		t.Fatal("stream did not close")
	}
}

// ---- V49-N7: a WS connection is admitted ONCE into per-IP stats ----

func TestV49WSPerIPAdmissionCountedOnce(t *testing.T) {
	port, s, stop := serveOne(t, nil)
	defer stop()

	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	defer w.close()
	w.send([]byte("HI"))
	if got := string(w.recvTimeout(2 * time.Second)); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO, got %q", got)
	}

	// Allow the conn_open bookkeeping to settle.
	time.Sleep(50 * time.Millisecond)
	snap := s.ipStats.Snapshot()
	st, ok := snap["127.0.0.1"]
	if !ok {
		t.Fatal("per-IP stats missing for 127.0.0.1")
	}
	if st[0] != 1 {
		t.Fatalf("V49-N7 regression: one live WS connection counted as %d per-IP slots (want 1)", st[0])
	}
}
