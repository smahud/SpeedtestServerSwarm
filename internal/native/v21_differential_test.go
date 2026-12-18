package native

// V21 differential regression tests (2026-12-15 campaign). Every assertion
// reproduces a byte-level observation made against the pinned official
// reference binary (2.11.5.2, f19e5ed2) and/or the live 2.11.7 production
// daemon on the VPS-2 lab — see report/2026-12-15-v21-differential.md.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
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

func quietStreamCloseDelay(t *testing.T, durMs int64) (closeAfterMs int64, lines int) {
	t.Helper()
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if got := roundTrip(t, c, "HI 66666666-7777-4888-9999-555555555555\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte(fmt.Sprintf("UPLOAD_STATS %d 100 0\n", durMs))); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected ack only, got %q err %v", ack, err)
	}
	// CORRECTED differential (re-run 2026-12-19 against the re-verified
	// pinned 2.11.5.2; evidence report/evidence/v31b-differential-rerun/):
	// a quiet (b=0) TCP stats stream closes cleanly at EXACTLY dur/4 —
	// the V25 "no close" observation was an invalid-UUID probe artifact
	// (%02d rendered 13-char UUID groups; ack ERROR; session never
	// started). The old test pinned that disproven claim.
	start := time.Now()
	c.SetReadDeadline(start.Add(4 * time.Second))
	for {
		line, err := br.ReadString('\n')
		if err == nil {
			if strings.TrimSpace(line) != "" {
				lines++
			}
			continue
		}
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			t.Fatalf("quiet stream (dur=%dms) not closed within 4s", durMs)
		}
		// EOF (clean close) or RST both prove the close; only the
		// close is asserted here — the terminal event reason is
		// covered by the diagnostics test below.
		return time.Since(start).Milliseconds(), lines
	}
}

func TestTCPUploadStatsQuietClosesAtQuarterDuration(t *testing.T) {
	// Deterministic 7-point reference evidence (2026-12-19): close at
	// dur/4 (dur 2000→500 ms, 8000→2000 ms, ×3 reps each). Two scaled
	// durations prove the dur/4 timing, with tolerant windows to stay
	// flake-free under CI load while still excluding "no close" and
	// "close at dur" misreadings.
	got, lines := quietStreamCloseDelay(t, 2000)
	if lines != 0 {
		t.Fatalf("quiet stream must emit NO data lines, got %d", lines)
	}
	if got < 300 || got > 1500 {
		t.Fatalf("dur=2000 quiet close at %dms, want ~500ms (window 300..1500ms)", got)
	}
	got2, lines2 := quietStreamCloseDelay(t, 8000)
	if lines2 != 0 {
		t.Fatalf("quiet stream must emit NO data lines, got %d", lines2)
	}
	if got2 < 1200 || got2 > 3200 {
		t.Fatalf("dur=8000 quiet close at %dms, want ~2000ms (window 1200..3200ms)", got2)
	}
	if got2 <= got {
		t.Fatalf("close must scale with dur (dur/4): %dms then %dms", got, got2)
	}
}

func TestTCPUploadStatsLateBytesDoNotCancelIdleGrace(t *testing.T) {
	// Reference evidence R1 (2026-12-19): an UPLOAD command arriving
	// during the quiet grace (t < dur/4) is DISCARDED and does NOT
	// cancel the dur/4 close — the grace decision is made at stream
	// start, and in-stream commands never attribute bytes.
	port, _, stop := serveOne(t, nil)
	defer stop()
	uuid := "88888888-9999-4aaa-8bbb-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 2000 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the ack line, got %q err %v", ack, err)
	}
	// The UPLOAD command arrives AFTER the stream started (t≈0ms, well
	// before the 500 ms grace). Per the corrected reference semantics it
	// is DISCARDED (no attribution, no reply), so the quiet stream emits
	// NO lines and the grace STILL closes the connection at dur/4.
	if _, err := c.Write([]byte("UPLOAD 100000\n" + strings.Repeat("X", 100000-15))); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	c.SetReadDeadline(start.Add(4 * time.Second))
	lines := 0
	for {
		line, err := br.ReadString('\n')
		if err == nil {
			if strings.TrimSpace(line) != "" {
				lines++
			}
			continue
		}
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			t.Fatal("quiet stream not closed within 4s (grace must fire at dur/4 despite the discarded UPLOAD)")
		}
		if lines != 0 {
			t.Fatalf("the discarded UPLOAD must not attribute bytes, got %d data lines", lines)
		}
		got := time.Since(start).Milliseconds()
		if got > 1500 {
			t.Fatalf("close at %dms is too late for the dur/4 grace (want ~500ms)", got)
		}
		return
	}
}

func TestTCPUploadStatsQuietTerminalReasonIdleGrace(t *testing.T) {
	// The clean dur/4 close emits the upload_stats_done terminal with
	// reason "idle-grace" (diagnostic event; V27 §4.3 observation).
	metrics := filepath.Join(t.TempDir(), "m.jsonl")
	sink, err := NewJSONLSink(metrics, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	port, _, stop := serveOne(t, func(c *Config) { c.MetricsSink = sink })
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if got := roundTrip(t, c, "HI 99999999-aaaa-4bbb-8ccc-555555555555\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 800 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected ack only, got %q err %v", ack, err)
	}
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := br.ReadString('\n'); err == nil {
		t.Fatal("quiet stream must close at dur/4, got a data line")
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("quiet stream not closed within 3s")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if ts := collectStatsTerminals(t, metrics); len(ts) > 0 {
			if r, _ := ts[len(ts)-1]["reason"].(string); r == "idle-grace" {
				return
			}
			t.Fatalf("terminal reason = %v, want idle-grace", ts[len(ts)-1]["reason"])
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no upload_stats_done terminal observed after the idle-grace close")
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

func TestTCPUploadStatsCommandDuringStreamIgnored(t *testing.T) {
	// CORRECTED differential (re-run 2026-12-19, pinned 2.11.5.2): a
	// command arriving while a TCP-lane stats stream is active is
	// consumed and DISCARDED silently — no reply, no close, no
	// replacement. The V25 close-on-command claim came from the F-case
	// ambiguity (the dur/4 grace firing at 1.0s coincided with the
	// UPLOAD arrival on a dur=4000 quiet stream).
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "99999999-aaaa-4bbb-8ccc-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(8 * time.Second))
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
	// PING during the active stream: NO reply may come back for it and
	// the connection must NOT close — the stream keeps emitting lines.
	if _, err := c.Write([]byte("PING 1\n")); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
	gotLines := 0
	sawPingReply := false
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				// expected end of the observation window WITH the
				// connection still open
				break
			}
			t.Fatalf("connection must NOT close on an in-stream command, got %v", err)
		}
		gotLines++
		if !strings.Contains(line, "\"t\":\"u\"") {
			sawPingReply = true
		}
	}
	if sawPingReply {
		t.Fatal("the in-stream PING must be discarded with NO reply")
	}
	if gotLines < 3 {
		t.Fatalf("the stream must keep emitting lines after the discarded command, got %d", gotLines)
	}
}
