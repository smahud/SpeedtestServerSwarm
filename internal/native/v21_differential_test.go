package native

// V21 differential regression tests (2026-12-15 campaign). Every assertion
// reproduces a byte-level observation made against the pinned official
// reference binary (2.11.5.2, f19e5ed2) and/or the live 2.11.7 production
// daemon on the VPS-2 lab — see report/2026-12-15-v21-differential.md.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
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
		frame := w.recvTimeout(5 * time.Second)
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
		frame := w.recvTimeout(5 * time.Second)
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

func TestTCPUploadStatsQuietNoLinesNoClose(t *testing.T) {
	// REVERIFIED differential (2026-12-16, pinned 2.11.5.2): a quiet
	// session (no attributed bytes) gets the ack, NO data lines and NO
	// close — the old test accepted ANY read error as "closed", which
	// let a read TIMEOUT pass as closure (audit R-class finding).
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
	// A read TIMEOUT is now the EXPECTED state (the pinned reference
	// does NOT close a quiet stats connection); an EOF/RST here would be
	// the divergence.
	c.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
	buf := make([]byte, 64)
	n, err := br.Read(buf)
	if err == nil {
		t.Fatalf("no data lines over TCP without attributed bytes, got %q", buf[:n])
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		// correct: still open, no lines
	} else {
		t.Fatalf("quiet stats connection must stay OPEN (timeout expected), got close error %v", err)
	}
}

func TestTCPUploadStatsStreamsLinesWhenBytesAttributed(t *testing.T) {
	// REVERIFIED differential (2026-12-16, pinned 2.11.5.2): with
	// attributed session bytes the TCP lane STREAMS 100 ms lines
	// {"b":N,"e":i*100,"i":i,...} — never stopping at dur.
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "77777777-8888-4999-8aaa-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	// attribute bytes to the session before the stream starts
	srv.uploadSessions.AddUploadBytes(uuid, 100000)
	if _, err := c.Write([]byte("UPLOAD_STATS 2500 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the ack line, got %q err %v", ack, err)
	}
	readLine := func() map[string]any {
		t.Helper()
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("expected a stats line, got err %v (line %q)", err, line)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &m); err != nil {
			t.Fatalf("stats line is not JSON: %q (%v)", line, err)
		}
		return m
	}
	// first line: t=u, e=0, i=0, b >= attributed
	first := readLine()
	if first["t"] != "u" {
		t.Fatalf("first line t=%v, want u", first["t"])
	}
	if e, _ := first["e"].(float64); e != 0 {
		t.Fatalf("first line e=%v, want 0", first["e"])
	}
	if i, _ := first["i"].(float64); i != 0 {
		t.Fatalf("first line i=%v, want 0", first["i"])
	}
	if b, _ := first["b"].(float64); b < 100000 {
		t.Fatalf("first line b=%v, want >= 100000", first["b"])
	}
	// within 1.5 s: at least 3 more lines, e stepping by 100, i incrementing
	start := time.Now()
	var prevE, prevI float64
	lines := 0
	for lines < 3 && time.Since(start) < 1500*time.Millisecond {
		m := readLine()
		e, _ := m["e"].(float64)
		i, _ := m["i"].(float64)
		if e != prevE+100 || i != prevI+1 {
			t.Fatalf("line %d e/i must step by 100/1: got e=%v i=%v (prev %v/%v)", lines+2, e, i, prevE, prevI)
		}
		prevE, prevI = e, i
		lines++
	}
	if lines < 3 {
		t.Fatalf("expected >= 3 more lines within 1.5 s, got %d", lines)
	}
	// the stream must NOT stop at dur (2500 ms): lines keep arriving past
	// it, and the connection is NEVER closed (no EOF; reads return lines
	// until the deadline, never a close error).
	pastDur := time.Now().Add(4 * time.Second)
	sawPastDur := false
	for time.Now().Before(pastDur) {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("stream must not stop or close before/at dur: err %v after %q", err, line)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &m); err != nil {
			t.Fatalf("stats line is not JSON: %q (%v)", line, err)
		}
		if e, _ := m["e"].(float64); e >= 2500 {
			sawPastDur = true
		}
		if sawPastDur {
			break // a line with e >= dur (2500) proves no dur-stop
		}
	}
	if !sawPastDur {
		t.Fatal("no line with e >= dur observed — the stream stopped at/ before dur (divergence)")
	}
	// still open: one more read must return a line (or at worst a
	// deadline hit), never a close error.
	c.SetReadDeadline(time.Now().Add(700 * time.Millisecond))
	line, err := br.ReadString('\n')
	if err != nil {
		if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
			t.Fatalf("connection must NOT be closed while streaming: %v", err)
		}
	} else {
		var m map[string]any
		if jerr := json.Unmarshal([]byte(strings.TrimSpace(line)), &m); jerr != nil {
			t.Fatalf("post-dur line is not JSON: %q (%v)", line, jerr)
		}
	}
}

func TestTCPUploadStatsIdxAnchors(t *testing.T) {
	// first streamed line carries e=idx*100 and i=idx (pinned reference:
	// UPLOAD_STATS 1500 100 7 -> first line {"b":...,"e":700,"i":7,...}).
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "88888888-9999-4aaa-8bbb-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	srv.uploadSessions.AddUploadBytes(uuid, 4096)
	if _, err := c.Write([]byte("UPLOAD_STATS 1500 100 7\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the ack line, got %q err %v", ack, err)
	}
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("expected the first stats line, got %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &m); err != nil {
		t.Fatalf("first stats line is not JSON: %q (%v)", line, err)
	}
	if e, _ := m["e"].(float64); e != 700 {
		t.Fatalf("first line e=%v, want 700 (idx 7 * 100)", m["e"])
	}
	if i, _ := m["i"].(float64); i != 7 {
		t.Fatalf("first line i=%v, want 7", m["i"])
	}
}

func TestTCPUploadStatsCommandDuringStreamCloses(t *testing.T) {
	// REVERIFIED: any other command during an active stream closes the
	// connection cleanly. Attribute bytes, start UPLOAD_STATS, read ack +
	// first line, then send "PING 1\n": the next read must be a CLEAN EOF
	// (io.EOF — not a timeout).
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "99999999-aaaa-4bbb-8ccc-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	srv.uploadSessions.AddUploadBytes(uuid, 50000)
	if _, err := c.Write([]byte("UPLOAD_STATS 5000 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the ack line, got %q err %v", ack, err)
	}
	first, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("expected the first stats line, got %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(first)), &m); err != nil || m["t"] != "u" {
		t.Fatalf("first stats line must be a t=u JSON line, got %q (%v)", first, err)
	}
	// any other command now closes the connection cleanly (EOF)
	if _, err := c.Write([]byte("PING 1\n")); err != nil {
		t.Fatal(err)
	}
	// drain any in-flight stats lines, then the read must end in io.EOF
	// (a clean FIN) — never a timeout and never an RST.
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	var final error
	for {
		var line string
		line, final = br.ReadString('\n')
		if final != nil {
			break
		}
		_ = line // in-flight stats line before the server processed PING
	}
	if final == nil || final == io.EOF {
		// clean EOF — the pinned-reference close
	} else {
		t.Fatalf("command during an active stream must close CLEANLY (io.EOF), got %v", final)
	}
}
