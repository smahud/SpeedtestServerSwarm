package native

// V21 differential regression tests (2026-12-15 campaign). Every assertion
// reproduces a byte-level observation made against the pinned official
// reference binary (2.11.5.2, f19e5ed2) and/or the live 2.11.7 production
// daemon on the VPS-2 lab — see report/2026-12-15-v21-differential.md.

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestInitplossRequiresSession(t *testing.T) {
	// F3 differential: without a HI-with-UUID session on the connection the
	// official answers ERROR for EVERY INITPLOSS variant (bare, 1-arg,
	// 2-arg, 3-arg, garbage).
	port, _, stop := serveOne(t, nil)
	defer stop()
	for _, cmd := range []string{"INITPLOSS", "INITPLOSS 20", "INITPLOSS 20 1000", "INITPLOSS 20 1000 50", "INITPLOSS a b c"} {
		c := dialTo(t, port)
		c.SetDeadline(time.Now().Add(3 * time.Second))
		if got := roundTrip(t, c, cmd+"\n"); got != "ERROR\n" {
			t.Fatalf("no-session %q must answer ERROR, got %q", cmd, got)
		}
		c.Close()
	}
}

func TestInitplossWithSessionAllVariantsOK(t *testing.T) {
	// F3b differential: with a session every variant answers OK (args are
	// not shape-validated by the official).
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if got := roundTrip(t, c, "HI 33333333-4444-4555-8666-555555555555\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	for _, cmd := range []string{"INITPLOSS", "INITPLOSS 20", "INITPLOSS 20 1000", "INITPLOSS 20 1000 50", "INITPLOSS a b c"} {
		if got := roundTrip(t, c, cmd+"\n"); got != "OK\n" {
			t.Fatalf("with-session %q must answer OK, got %q", cmd, got)
		}
	}
}

func TestWSFrameNewlineGlue(t *testing.T) {
	// F1d/F1c differential — official WS frame line rules:
	//   single-token frame + trailing \n  -> stripped ("GETIP\n" -> YOURIP)
	//   multi-token frame + trailing \n    -> \n stays glued to the last
	//   argument; the strict parsers answer ERROR ("HI <uuid>\n",
	//   "UPLOAD_STATS <a> <b>\n"), tolerant ones accept ("PING 1\n")
	//   first line only ("GETIP\nJUNK" -> YOURIP)
	//   empty line ("\n") -> ERROR
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("GETIP\n"))
	if reply := w.recv(); !strings.HasPrefix(string(reply), "YOURIP ") {
		t.Fatalf("GETIP\\n must strip the newline: %q", reply)
	}
	w.send([]byte("GETIP\nJUNK"))
	if reply := w.recv(); !strings.HasPrefix(string(reply), "YOURIP ") {
		t.Fatalf("first-line-only rule: %q", reply)
	}
	w.send([]byte("HI 44444444-5555-4666-8777-555555555555\n"))
	if reply := w.recv(); string(reply) != "ERROR\n" {
		t.Fatalf("HI <uuid>\\n must answer ERROR (glued uuid): %q", reply)
	}
	w.send([]byte("UPLOAD_STATS 300 100\n"))
	if reply := w.recv(); string(reply) != "ERROR\n" {
		t.Fatalf("UPLOAD_STATS with glued last arg must answer ERROR: %q", reply)
	}
	w.send([]byte("PING 1\n"))
	if reply := w.recv(); !strings.HasPrefix(string(reply), "PONG ") {
		t.Fatalf("PING 1\\n must be accepted (tolerant parser): %q", reply)
	}
	w.send([]byte("\n"))
	if reply := w.recv(); string(reply) != "ERROR\n" {
		t.Fatalf("empty line frame must answer ERROR: %q", reply)
	}
}

func TestWSDownloadSingleFrame(t *testing.T) {
	// F1e differential: the official streams the WHOLE WS DOWNLOAD payload
	// as ONE binary frame (observed 10 KB / 300 KB / 1 MB single frames).
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("DOWNLOAD 10000"))
	total := 0
	frames := 0
	deadline := time.Now().Add(3 * time.Second)
	for total < 10000 && time.Now().Before(deadline) {
		frame := w.recvTimeout(1500 * time.Millisecond)
		if frame == nil {
			break
		}
		frames++
		total += len(frame)
	}
	if total != 10000 {
		t.Fatalf("framed DOWNLOAD must total 10000 bytes, got %d", total)
	}
	if frames != 1 {
		t.Fatalf("WS DOWNLOAD must be ONE binary frame, got %d frames", frames)
	}
}

func TestWSUploadStatsIdleClose(t *testing.T) {
	// F2c-2117 differential: with NO attributed bytes the WS stats stream
	// closes at the FIRST tick (close code 1000) without any data frame.
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("HI 55555555-6666-4777-8888-555555555555"))
	_ = w.recv()
	w.send([]byte("UPLOAD_STATS 5000 100 0"))
	if ack := w.recv(); string(ack) != "{\"t\":\"u\"}\n" {
		t.Fatalf("expected the bare ack frame, got %q", ack)
	}
	deadline := time.Now().Add(3 * time.Second)
	sawData := false
	for time.Now().Before(deadline) {
		frame := w.recvTimeout(1500 * time.Millisecond)
		if frame == nil {
			continue
		}
		if strings.Contains(string(frame), "\"t\":\"u\"") && !strings.Contains(string(frame), "ack") {
			if string(frame) != "{\"t\":\"u\"}\n" {
				sawData = true
			}
			continue
		}
		break
	}
	if sawData {
		t.Fatalf("no data frames may be emitted without attributed bytes")
	}
}

func TestTCPUploadStatsAckOnlyNoLines(t *testing.T) {
	// F1 differential: the official NEVER streams stats data lines over
	// TCP — ack only, then the quiescence/idle close.
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	if got := roundTrip(t, c, "HI 66666666-7777-4888-9999-555555555555\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 400 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected ack only, got %q err %v", ack, err)
	}
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	if n, err := br.Read(buf); err == nil {
		t.Fatalf("no data lines over TCP, got %q", buf[:n])
	}
}
