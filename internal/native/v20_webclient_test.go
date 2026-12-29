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
	// REVERIFIED 2026-12-16 (pinned 2.11.5.2): with attributed session
	// bytes the TCP lane STREAMS {"b","e","i","t":"u"} lines every 100 ms
	// — the former "no data lines, close on quiescence" V21 reading was
	// the official's transient early-close race. The stream has NO idle
	// close: it keeps emitting lines after the attributed growth stops.
	port, srv, stop := serveOne(t, nil)
	defer stop()
	uuid := "11111111-2222-4333-8444-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(8 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 450 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	ack, err := br.ReadString('\n')
	if err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the bare ack, got %q err %v", ack, err)
	}
	// first line arrives at the first tick; b reflects the registry total
	srv.uploadSessions.AddUploadBytes(uuid, 100)
	first, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("expected the first stats line, got %v", err)
	}
	if !strings.Contains(first, `"b":100`) || !strings.Contains(first, `"e":0`) {
		t.Fatalf("first line must carry the attributed total at e=0: %q", first)
	}
	// keep the attributed bytes growing: later lines must carry the larger b
	for i := 0; i < 3; i++ {
		srv.uploadSessions.AddUploadBytes(uuid, 100)
		time.Sleep(120 * time.Millisecond)
	}
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("expected a later stats line, got %v", err)
	}
	if !strings.Contains(line, `"b":4`) && !strings.Contains(line, `"b":2`) && !strings.Contains(line, `"b":3`) {
		t.Fatalf("later lines must carry the grown attributed total: %q", line)
	}
	// after the growth STOPS the stream must NOT close: the next read
	// returns another line (or at worst a deadline hit), never EOF.
	c.SetReadDeadline(time.Now().Add(800 * time.Millisecond))
	line, err = br.ReadString('\n')
	if err != nil {
		if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
			t.Fatalf("no idle close: the stream must stay open after quiescence, got %v", err)
		}
	}
}

func TestUploadStatsTCPQuietStaysOpen(t *testing.T) {
	// REVERIFIED 2026-12-16 (pinned 2.11.5.2): no attributed bytes at all —
	// the ack is answered and the connection is KEPT OPEN (no data lines,
	// no close; the former "close about one interval later" was the
	// official's transient early-close race).
	port, _, stop := serveOne(t, nil)
	defer stop()
	uuid := "22222222-3333-4444-8555-555555555555"
	c := dialTo(t, port)
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if got := roundTrip(t, c, "HI "+uuid+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	if _, err := c.Write([]byte("UPLOAD_STATS 5000 100 0\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	if ack, err := br.ReadString('\n'); err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {
		t.Fatalf("expected the bare ack, got %q err %v", ack, err)
	}
	c.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
	buf := make([]byte, 64)
	n, err := br.Read(buf)
	if err == nil {
		t.Fatalf("no data lines without attributed bytes, got %q", buf[:n])
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		// correct: quiet session stays open
	} else {
		t.Fatalf("quiet stats connection must stay OPEN (timeout expected), got close error %v", err)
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
	// V27 continuation (run 50204278728 flake): the readiness poll dropped
	// ListenAndServe's return value, so a BIND failure (the classic
	// ephemeral-port race — another socket grabs a free() port between the
	// probe and the bind) surfaced only as "server not ready" after the
	// full 30 s deadline. Start with FRESH ports and a bounded retry: a
	// genuine bind error fails the test FAST with the real reason; a slow
	// bind under -race load still gets the widened deadline (V21, run
	// 49380210839); a NO-error starvation timeout retries with fresh ports
	// too before failing (V58, the V55b run 52410736374 class —
	// environmental runner starvation, disclosed in the test log, never
	// silently swallowed).
	var (
		srv          *Server
		a, b, shared int
		started      bool
	)
	for try := 0; try < 3 && !started; try++ {
		a, b, shared = free(), free(), free()
		s, err := NewServer(Config{Ports: []int{a, shared}, UDPPorts: []int{b, shared}})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() { errCh <- s.ListenAndServe(ctx) }()
		deadline := time.Now().Add(30 * time.Second)
		for !s.Ready() && time.Now().Before(deadline) {
			select {
			case err := <-errCh:
				if err != nil {
					deadline = time.Now() // bind failed: retry with fresh ports
					continue
				}
			default:
			}
			time.Sleep(10 * time.Millisecond)
		}
		if s.Ready() {
			srv, started = s, true
			defer cancel()
			defer func() { srv.Close() }()
		} else {
			select {
			case err := <-errCh:
				if err == nil {
					t.Fatal("listener never became ready without an error")
				}
				// bind failed after retries of its own: try fresh ports
			default:
				// V58: a full 30 s wait with NO error from ListenAndServe is
				// the environmental starvation class (V55b flake, run
				// 52410736374: a loaded shared runner starved the readiness
				// poll — no bind error anywhere), not a code defect. Retry
				// with a fresh port set under the same disclosed-retry
				// discipline as the bind-error path; only after the budget
				// is exhausted do we fail, with the honest reason.
				if try < 2 {
					t.Logf("readiness starvation without a bind error on try %d — retrying with fresh ports (V58)", try+1)
					cancel()
					continue
				}
				t.Fatal("server not ready (no bind error — starvation beyond 30 s on every fresh-port try)")
			}
			cancel()
		}
	}
	if !started {
		t.Fatal("server did not start after 3 port sets (bind races)")
	}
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
	// V21 differential (F1d, 2026-12-15): CAPABILITIES, SERVERID and UPTIME
	// also carry NO trailing newline over WS (official 2.11.5.2 + 2.11.7);
	// PONG/YOURIP/ERROR/OK keep theirs.
	w.send([]byte("CAPABILITIES"))
	if reply = w.recv(); string(reply) != "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS" {
		t.Fatalf("WS CAPABILITIES reply must have no newline: %q", reply)
	}
	w.send([]byte("SERVERID"))
	if reply = w.recv(); !strings.HasPrefix(string(reply), "SERVERID ") || strings.HasSuffix(string(reply), "\n") {
		t.Fatalf("WS SERVERID reply must have no newline: %q", reply)
	}
	w.send([]byte("UPTIME"))
	if reply = w.recv(); !strings.HasPrefix(string(reply), "UPTIME ") || strings.HasSuffix(string(reply), "\n") {
		t.Fatalf("WS UPTIME reply must have no newline: %q", reply)
	}
	w.send([]byte("PING 1"))
	if reply = w.recv(); !strings.HasPrefix(string(reply), "PONG ") || !strings.HasSuffix(string(reply), "\n") {
		t.Fatalf("WS PONG reply keeps its newline: %q", reply)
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
	// V20 cross-worker coherence, V21 WS-lane semantics: the {"b"} counter
	// merges the PEER workers' upload bytes (RemoteUploadLookup — heartbeat
	// metadata through the controller) with the local registry, measured on
	// the WS lane (the official never streams stats lines over TCP — F1).
	// Official stream rules (F2c + production capture): the FIRST data line
	// lands on the first tick with bytes attributed (e=0, clock starts
	// there), one line per tick afterwards, close code 1000 at dur.
	var remote int64
	port, srv, stop := serveOne(t, func(c *Config) {
		c.RemoteUploadLookup = func(uuid string) (int64, bool) {
			return atomic.LoadInt64(&remote), true
		}
	})
	defer stop()
	uuid := "99999999-8888-4333-8444-555555555555"
	w := dialWS(t, fmt.Sprintf("127.0.0.1:%d", port))
	w.send([]byte("HI " + uuid))
	if reply := w.recv(); !strings.HasPrefix(string(reply), "HELLO") {
		t.Fatalf("WS HI -> %q", reply)
	}
	// attribute local bytes BEFORE the stream so the first tick sees b>0
	srv.uploadSessions.AddUploadBytes(uuid, 200)
	w.send([]byte("UPLOAD_STATS 600 100 0"))
	if ack := w.recv(); string(ack) != "{\"t\":\"u\"}\n" {
		t.Fatalf("expected the bare ack frame, got %q", ack)
	}
	// first data line at the FIRST tick (100ms), e=0, carrying the local
	// share
	first := w.recvTimeout(1500 * time.Millisecond)
	if !strings.Contains(string(first), `"b":200`) || !strings.Contains(string(first), `"e":0`) || !strings.Contains(string(first), `"i":0`) {
		t.Fatalf("first data line must carry the local share at e=0: %q", first)
	}
	// the PEER share grows mid-stream; the merged delta must follow
	atomic.StoreInt64(&remote, 1000)
	sawMerged := false
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		line := w.recvTimeout(1500 * time.Millisecond)
		if line == nil {
			break
		}
		if strings.Contains(string(line), `"b":1200`) {
			sawMerged = true
			break
		}
	}
	if !sawMerged {
		t.Fatalf("interval lines must merge local+remote: %q", first)
	}
}
