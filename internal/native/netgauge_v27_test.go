package native

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// V27 (§4.3, audit 2026-12-17 master prompt "pekerjaan produk" 3):
// netgauge.go previously recorded lines=0 on a stats-stream write failure
// with no proof of the frames that preceded it. Every UPLOAD_STATS stream
// must now leave a TERMINAL observation: the ACTUAL successful-frame
// count, the LAST frame's metadata (never a body), both connection
// endpoints and an explicit reason.

// collectStatsTerminals returns every upload_stats_done event decoded.
func collectStatsTerminals(t *testing.T, path string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var out []map[string]any
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.Contains(line, `"event":"upload_stats_done"`) {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err == nil {
			out = append(out, m)
		}
	}
	return out
}

func TestV27TCPStatsTerminalCountsSuccessfulFrames(t *testing.T) {
	metrics := filepath.Join(t.TempDir(), "m.jsonl")
	sink, err := NewJSONLSink(metrics, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	port, srv, stop := serveOne(t, func(c *Config) { c.MetricsSink = sink })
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
	// read the ack + at least three stats lines, then hang up mid-stream
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the ack line, got %q err %v", ack, err)
	}
	lines := 0
	deadline := time.Now().Add(3 * time.Second)
	for lines < 3 && time.Now().Before(deadline) {
		if _, err := br.ReadString('\n'); err != nil {
			break
		}
		lines++
	}
	if lines < 3 {
		t.Fatalf("expected >=3 stats lines before the hangup, got %d", lines)
	}
	c.Close() // mid-stream client hangup

	// the terminal must arrive (the write fails on the next 100 ms tick)
	deadline = time.Now().Add(5 * time.Second)
	var terminal map[string]any
	for time.Now().Before(deadline) {
		ts := collectStatsTerminals(t, metrics)
		if len(ts) > 0 {
			terminal = ts[len(ts)-1]
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if terminal == nil {
		t.Fatal("no upload_stats_done terminal observed after the mid-stream hangup")
	}
	if reason, _ := terminal["reason"].(string); reason != "client-close" {
		t.Fatalf("terminal reason = %v, want client-close", terminal["reason"])
	}
	gotLines, _ := terminal["lines"].(float64)
	if int(gotLines) < 3 {
		t.Fatalf("terminal lines = %v, want >= 3 (the frames that actually landed; the pre-V27 code recorded 0)", terminal["lines"])
	}
	if _, ok := terminal["last_frame"].(map[string]any); !ok {
		t.Fatalf("terminal must carry the LAST frame metadata: %v", terminal)
	}
	if local, _ := terminal["local"].(string); local == "" || local == "-" {
		t.Fatalf("terminal must carry the local endpoint: %v", terminal["local"])
	}
	if remote, _ := terminal["remote"].(string); !strings.HasPrefix(remote, "127.0.0.1:") {
		t.Fatalf("terminal must carry the remote endpoint: %v", terminal["remote"])
	}
	if lane, _ := terminal["lane"].(string); lane != "tcp" {
		t.Fatalf("terminal lane = %v, want tcp", terminal["lane"])
	}
}

func TestV27TCPStatsSecondStreamCommandDiscarded(t *testing.T) {
	// CORRECTED differential (2026-12-19): a second UPLOAD_STATS on a
	// connection with an active TCP stream is DISCARDED — no second
	// ack, no replacement, no 'replaced' terminal. The stream runs
	// until the client hangs up, which leaves the 'client-close'
	// terminal (V27 §4.3 observation intact).
	metrics := filepath.Join(t.TempDir(), "m.jsonl")
	sink, err := NewJSONLSink(metrics, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	port, srv, stop := serveOne(t, func(c *Config) { c.MetricsSink = sink })
	defer stop()

	uuid := "88888888-aaaa-4bbb-8ccc-555555555555"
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
	if _, err := br.ReadString('\n'); err != nil { // ack
		t.Fatal(err)
	}
	if _, err := br.ReadString('\n'); err != nil { // first line
		t.Fatal(err)
	}
	// a second UPLOAD_STATS must be DISCARDED: no second ack line.
	if _, err := c.Write([]byte("UPLOAD_STATS 5000 100 5\n")); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break // still streaming, connection open — correct
			}
			t.Fatalf("connection must stay open after a discarded second stream, got %v", err)
		}
		if strings.TrimSpace(line) == `{"t":"u"}` {
			t.Fatal("a second UPLOAD_STATS must NOT be acked (discard semantics)")
		}
	}
	c.Close() // mid-stream client hangup

	deadline := time.Now().Add(5 * time.Second)
	var terminal map[string]any
	for time.Now().Before(deadline) {
		for _, tm := range collectStatsTerminals(t, metrics) {
			if r, _ := tm["reason"].(string); r == "client-close" {
				terminal = tm
			}
		}
		if terminal != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if terminal == nil {
		t.Fatal("the hung-up stream must leave a 'client-close' terminal")
	}
	if got, _ := terminal["lines"].(float64); int(got) < 1 {
		t.Fatalf("client-close terminal lines = %v, want >= 1 (frames that actually landed)", terminal["lines"])
	}
	for _, tm := range collectStatsTerminals(t, metrics) {
		if r, _ := tm["reason"].(string); r == "replaced" {
			t.Fatalf("no 'replaced' terminal may exist on the TCP lane (discard semantics): %v", tm)
		}
	}
}

func TestV27StatsDiagnosticsDisable(t *testing.T) {
	// STS_NETGAUGE_DIAG=0 / DisableNetGaugeDiag: the bounded observation
	// (and its terminal events) must be absent — the wire behavior is
	// unchanged, only the diagnostic events disappear.
	metrics := filepath.Join(t.TempDir(), "m.jsonl")
	sink, err := NewJSONLSink(metrics, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	port, srv, stop := serveOne(t, func(c *Config) {
		c.MetricsSink = sink
		c.DisableNetGaugeDiag = true
	})
	defer stop()

	uuid := "77777777-aaaa-4bbb-8ccc-555555555555"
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
		t.Fatalf("the ACK is wire behavior, not diagnostics: %q err %v", ack, err)
	}
	if _, err := br.ReadString('\n'); err != nil { // first stats line
		t.Fatal(err)
	}
	c.Close()
	time.Sleep(500 * time.Millisecond) // a write-failure tick would land here
	if ts := collectStatsTerminals(t, metrics); len(ts) != 0 {
		t.Fatalf("diagnostics disabled but upload_stats_done events present: %v", ts)
	}
}
