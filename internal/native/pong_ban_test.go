package native

// pong_ban_test.go — AUD-35 regression (V34 §2, 2026-12-19): the V33
// bounded PONG-delay steering and its probe-shape discriminator were
// REMOVED from the product. An artificial delay that influences
// official-client server selection is ranking/latency manipulation —
// banned in production and in evidence runs alike. These tests prove
// from the REAL serving path that:
//
//   1. PONG is answered immediately, always — no load condition, no
//      command history, and no repetition count can introduce a
//      delay (the V33 policy delayed probe-shaped PINGs by 200 ms
//      after a dwell; that path no longer exists);
//   2. the PONG payload remains the true write-time timestamp.
//
// "Load" cannot be injected through a removed code path; what these
// tests guard is that no future reintroduction of an artificial
// PONG delay can pass CI silently: 25 consecutive PING round-trips on
// one connection (the official selection-probe shape is HI + 3-5
// PINGs; the old policy capped at 8 steered pongs) must each complete
// FAR below the E5b-proven 200 ms steering magnitude.

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPongNeverArtificiallyDelayed(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	br := bufio.NewReader(c)

	// Selection-probe shape: HI then a burst of PINGs.
	if got := roundTripBuf(t, c, br, "HI\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO expected, got %q", got)
	}
	const n = 25
	worst := time.Duration(0)
	for i := 0; i < n; i++ {
		start := time.Now()
		got := roundTripBuf(t, c, br, fmt.Sprintf("PING %d\n", time.Now().UnixMilli()))
		rtt := time.Since(start)
		if rtt > worst {
			worst = rtt
		}
		if !strings.HasPrefix(got, "PONG ") {
			t.Fatalf("PONG expected, got %q", got)
		}
		// the payload is the true write-time timestamp
		ts, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(got, "PONG ")), 10, 64)
		if err != nil {
			t.Fatalf("PONG payload not a timestamp: %q", got)
		}
		now := time.Now().UnixMilli()
		if ts > now || now-ts > 2000 {
			t.Fatalf("PONG timestamp not honest: payload=%d now=%d", ts, now)
		}
	}
	// Loopback RTTs are sub-millisecond; the E5b steering magnitude was
	// 200 ms. Anything at/above 150 ms means an artificial delay path
	// came back (worst observed loopback RTT under CI load stays far
	// below this bound).
	if worst >= 150*time.Millisecond {
		t.Fatalf("artificial PONG delay detected: worst RTT=%v over %d pings (AUD-35 forbids any)", worst, n)
	}
	t.Logf("worst PONG RTT over %d pings: %v (bound 150ms)", n, worst)
}

func TestPongImmediateAfterSessionCommandsToo(t *testing.T) {
	// The V33 discriminator delayed PINGs only on connections that had
	// NOT yet issued a session command. With the removal there must be
	// no asymmetry either way: PINGs after GETIP (session latency-lane
	// shape `GETIP|PING x5`) are equally immediate.
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	br := bufio.NewReader(c)
	if got := roundTripBuf(t, c, br, "GETIP\n"); !strings.HasPrefix(got, "YOURIP ") {
		t.Fatalf("YOURIP expected, got %q", got)
	}
	for i := 0; i < 10; i++ {
		start := time.Now()
		got := roundTripBuf(t, c, br, "PING x\n")
		if rtt := time.Since(start); rtt >= 150*time.Millisecond {
			t.Fatalf("artificial PONG delay after session command: RTT=%v", rtt)
		}
		if !strings.HasPrefix(got, "PONG ") {
			t.Fatalf("PONG expected, got %q", got)
		}
	}
}

// roundTripBuf is roundTrip over a persistent bufio.Reader (the
// per-call-reader variant in netgauge_test.go cannot be used for
// consecutive commands on one connection).
func roundTripBuf(t *testing.T, c net.Conn, br *bufio.Reader, send string) string {
	t.Helper()
	if _, err := c.Write([]byte(send)); err != nil {
		t.Fatalf("write %q: %v", send, err)
	}
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read after %q: %v", send, err)
	}
	return line
}
