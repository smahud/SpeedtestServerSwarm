package native

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// V20 web-client lane tests: UPLOAD_STATS stream, raw WS upload frames,
// WS DOWNLOAD 0, the configurable WS frame limit, and independent
// tcp/udp listener lists. All semantics verified against production
// OoklaServer 2.11.5/2.11.7 on 2026-11-27 (upstream reference evidence).

func TestUploadStatsArglessError(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "HI\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	// argless form answers ERROR even WITH a session (verified).
	if got := roundTrip(t, c, "UPLOAD_STATS\n"); got != "ERROR\n" {
		t.Fatalf("argless UPLOAD_STATS -> %q", got)
	}
}

func TestUploadStatsNoSessionError(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	// bare HI (no uuid): no session accounting -> ERROR (verified).
	if got := roundTrip(t, c, "HI\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if got := roundTrip(t, c, "UPLOAD_STATS 300 100 0\n"); got != "ERROR\n" {
		t.Fatalf("no-session UPLOAD_STATS -> %q", got)
	}
}

func TestUploadStatsStreamTCP(t *testing.T) {
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "11111111-2222-4333-8444-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	// feed session bytes BEFORE the stream so the stream starts from a
	// non-zero baseline (the delta must still begin at 0).
	srv.uploadSessions.AddUploadBytes(uuid, 1234)
	if _, err := c.Write([]byte("UPLOAD_STATS 450 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	readLine := func() string {
		line, err := br.ReadString('\n')
		if err != nil {
			return ""
		}
		return strings.TrimSpace(line)
	}
	var lines []string
	// ack + first data line arrive immediately.
	lines = append(lines, readLine(), readLine())
	// bytes arriving AFTER the stream started accumulate into b (the
	// baseline is snapshotted at stream start — verified semantics).
	srv.uploadSessions.AddUploadBytes(uuid, 500)
	deadline := time.Now().Add(2 * time.Second)
	closed := false
	for time.Now().Before(deadline) {
		line := readLine()
		if line == "" {
			closed = true // transport closed after the duration (verified)
			break
		}
		lines = append(lines, line)
		if len(lines) > 10 {
			break
		}
	}
	if len(lines) < 3 {
		t.Fatalf("expected ack + first line + interval lines, got %v", lines)
	}
	if lines[0] != `{"t":"u"}` {
		t.Fatalf("first line must be the bare ack, got %q", lines[0])
	}
	if lines[1] != `{"b":0,"e":0,"i":0,"t":"u"}` {
		t.Fatalf("first data line shape: %q", lines[1])
	}
	var sawBytes bool
	for _, l := range lines[2:] {
		if strings.Contains(l, `"b":500`) {
			sawBytes = true
		}
	}
	if !sawBytes {
		t.Fatalf("interval lines must reflect the session byte delta: %v", lines)
	}
	// the interval lines advance i and e (100ms cadence).
	if !strings.Contains(lines[2], `"e":100`) || !strings.Contains(lines[2], `"i":1`) {
		t.Fatalf("second data line: %q", lines[2])
	}
	if !closed {
		t.Fatalf("transport must be closed after the stream duration")
	}
}

func TestWSRawUploadFrame(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	// a 9-byte "UPLOAD 50" frame is answered OK 9 <epoch> (verified on
	// production 2.11.5/2.11.7 — the CLI size-command form does not exist
	// over WS).
	w.send([]byte("UPLOAD 50"))
	reply := w.recv()
	if string(reply) != "ERROR\n" && !strings.HasPrefix(string(reply), "OK 9 ") {
		t.Fatalf("raw upload frame reply: %q", reply)
	}
	if string(reply) == "ERROR\n" {
		t.Fatalf("raw upload frame must not be parsed as the size command")
	}
}

func TestWSDownloadZeroError(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("DOWNLOAD 0"))
	reply := w.recv()
	if string(reply) != "ERROR\n" {
		t.Fatalf("DOWNLOAD 0 over WS must answer ERROR (verified), got %q", reply)
	}
}

func TestWSFrameLimitConfigured(t *testing.T) {
	// OoklaServer.websocket.frameSizeLimitBytes is honored (V20): with a
	// limit of 64 bytes, a 64-byte frame is served and a 65-byte frame
	// resets the connection (verified boundary semantics, rev-5 evidence).
	port, _, stop := serveOne(t, func(c *Config) { c.WSFrameLimitBytes = 64 })
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte(strings.Repeat("A", 62) + "\n")) // 63-byte frame
	if r := w.recv(); r == nil {
		t.Fatalf("63-byte frame within a 64-byte limit must be served")
	}
	w.send([]byte(strings.Repeat("B", 63) + "\n")) // 64-byte frame (at the limit)
	if r := w.recv(); r == nil {
		t.Fatalf("64-byte frame at the limit must be served")
	}
	w.send([]byte(strings.Repeat("C", 64) + "\n")) // 65-byte frame (above)
	if r := w.recv(); r != nil {
		t.Fatalf("65-byte frame above the limit must reset (no reply), got %q", r)
	}
}

func TestUDPPortsIndependentBinding(t *testing.T) {
	// Official semantics: TCP and UDP bind their OWN lists (V20). TCP on
	// {A, shared}, UDP on {B, shared}: B is reachable over UDP only.
	free := func() int {
		l, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return l.LocalAddr().(*net.UDPAddr).Port
	}
	a, b, shared := free(), free(), free()
	srv, err := NewServer(Config{Ports: []int{a, shared}, UDPPorts: []int{b, shared}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go srv.ListenAndServe(ctx)
	deadline := time.Now().Add(3 * time.Second)
	for !srv.Ready() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !srv.Ready() {
		t.Fatal("server not ready")
	}
	defer func() { srv.Close() }()
	if len(srv.listeners) != 2 || len(srv.udps) != 2 {
		t.Fatalf("listener inventories: tcp=%d udp=%d", len(srv.listeners), len(srv.udps))
	}
	tcpPorts := map[int]bool{}
	for _, l := range srv.listeners {
		tcpPorts[l.Addr().(*net.TCPAddr).Port] = true
	}
	udpPorts := map[int]bool{}
	for _, u := range srv.udps {
		udpPorts[u.LocalAddr().(*net.UDPAddr).Port] = true
	}
	if !tcpPorts[a] || !tcpPorts[shared] || tcpPorts[b] {
		t.Fatalf("tcp ports must be exactly {A,shared}: %v", tcpPorts)
	}
	if !udpPorts[b] || !udpPorts[shared] || udpPorts[a] {
		t.Fatalf("udp ports must be exactly {B,shared}: %v", udpPorts)
	}
}

func TestWSHelloFrameNoNewline(t *testing.T) {
	// verified (upstream capture): the WS HELLO reply frame carries NO
	// trailing newline (43 B); other replies keep it.
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("HI\n"))
	reply := w.recv()
	want := "HELLO " + DefaultVersion
	if len(reply) != len(want) || string(reply) != want {
		t.Fatalf("WS HELLO frame must be %d bytes without newline, got %d: %q", len(want), len(reply), reply)
	}
	// every OTHER reply keeps its newline.
	w.send([]byte("CAPABILITIES\n"))
	reply = w.recv()
	if string(reply) != "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n" {
		t.Fatalf("other replies keep the newline: %q", reply)
	}
}

func TestWSDownloadFramedBinary(t *testing.T) {
	// over WS the DOWNLOAD payload streams as BINARY frames (never the
	// unframed TCP byte stream).
	port, _, stop := serveOne(t, nil)
	defer stop()
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("DOWNLOAD 100\n"))
	total := 0
	first := w.recv()
	if len(first) == 0 || !strings.HasPrefix(string(first), "DOWNLOAD ") {
		t.Fatalf("first frame must start with the DOWNLOAD prefix: %q", first)
	}
	total += len(first)
	for total < 100 {
		f := w.recv()
		if f == nil {
			t.Fatalf("stream ended after %d bytes", total)
		}
		total += len(f)
	}
	if total != 100 {
		t.Fatalf("framed DOWNLOAD must total exactly 100 bytes, got %d", total)
	}
}

func TestUploadStatsRemoteMerge(t *testing.T) {
	// V20 cross-worker coherence: the {"b"} counter merges the PEER
	// workers' upload bytes (RemoteUploadLookup — heartbeat metadata
	// through the controller) with the local registry. A not-ok lookup
	// degrades to local-only.
	var remote int64
	port, _, stop := serveOne(t, func(c *Config) {
		c.RemoteUploadLookup = func(uuid string) (int64, bool) {
			return atomic.LoadInt64(&remote), true
		}
	})
	defer stop()
	uuid := "99999999-8888-4333-8444-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 450 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	readLine := func() string {
		line, err := br.ReadString('\n')
		if err != nil {
			return ""
		}
		return strings.TrimSpace(line)
	}
	var lines []string
	lines = append(lines, readLine(), readLine())
	if lines[1] != `{"b":0,"e":0,"i":0,"t":"u"}` {
		t.Fatalf("first data line must start from a zero delta: %q", lines[1])
	}
	// the PEER share grows mid-stream; the delta must follow.
	atomic.StoreInt64(&remote, 1000)
	sawMerged := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if line := readLine(); line == "" {
			break
		} else {
			lines = append(lines, line)
			if strings.Contains(line, `"b":1000`) {
				sawMerged = true
				break
			}
		}
	}
	if !sawMerged {
		t.Fatalf("interval lines must merge local+remote: %v", lines)
	}
}
