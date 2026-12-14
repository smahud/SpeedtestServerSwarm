package httpapi

// V21 differential regression tests (2026-12-15 campaign) — HTTP surface.
// Every assertion reproduces a byte-level observation made against the
// pinned official reference (2.11.5.2, f19e5ed2) and the live 2.11.7
// production daemon on the VPS-2 lab — see report/2026-12-15-v21-differential.md.

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func rtRaw(t *testing.T, opts *Options, raw string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	handler := New(opts)
	done := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			done <- ""
			return
		}
		handler(c)
	}()
	c, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	if _, err := c.Write([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
	br := bufio.NewReader(c)
	var sb strings.Builder
	for {
		b := make([]byte, 8192)
		n, err := br.Read(b)
		sb.Write(b[:n])
		if err != nil || n == 0 {
			break
		}
	}
	l.Close()
	return sb.String()
}

func TestMaxHeadersPerHeaderValue(t *testing.T) {
	// U-02/HEP-31 differential (F4b/F4c/F4e, 2026-12-15): the official
	// enforces a PER-HEADER-VALUE bound of 8192 bytes — a single 8192-byte
	// value passes, 8193 answers the minimal 400
	// (`400 Bad Request\r\nConnection: Close\r\n\r\n`), and TWO 5000-byte
	// headers pass (the bound is per header value, not the total block).
	opts := baseOpts()
	pad := func(n int, name string) string {
		return "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\n" + name + ": " + strings.Repeat("a", n) + "\r\n\r\n"
	}
	res := rtRaw(t, opts, pad(8192, "X-Pad"))
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("8192-byte header value must pass: %q", res[:min(len(res), 80)])
	}
	res = rtRaw(t, opts, pad(8193, "X-Pad"))
	if res != "HTTP/1.1 400 Bad Request\r\nConnection: Close\r\n\r\n" {
		t.Fatalf("8193-byte header value must answer the exact minimal 400: %q", res[:min(len(res), 80)])
	}
	res = rtRaw(t, opts, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nX-P1: "+strings.Repeat("a", 5000)+"\r\nX-P2: "+strings.Repeat("b", 5000)+"\r\n\r\n")
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("two 5000-byte header values must pass (per-header bound): %q", res[:min(len(res), 80)])
	}
}

func TestChunkedUploadHold(t *testing.T) {
	// HEP-30 differential (2026-12-15, official 2.11.5.2): a chunked upload
	// body NEVER gets a response — the official holds the connection
	// silently until the client gives up. Empty reply, no error, no size.
	opts := baseOpts()
	res := rtRaw(t, opts, "POST /upload.php HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nTransfer-Encoding: chunked\r\n\r\n5\r\nhello\r\n6\r\n world\r\n0\r\n\r\n")
	if res != "" {
		t.Fatalf("chunked upload must hold without any response, got %q", res[:min(len(res), 80)])
	}
}

func TestHostMismatch307KeepsServing(t *testing.T) {
	// HEP-32 differential (2026-12-15, official 2.11.7): the 307 is
	// Keep-Alive and the connection CONTINUES serving — a pipelined next
	// request is answered on the same connection.
	opts := baseOpts()
	opts.CertPrimaryHost = "cnhost.local"
	res := rtRaw(t, opts, "GET / HTTP/1.1\r\nHost: evil.example.org\r\nUser-Agent: probe\r\n\r\nGET /latency.txt HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\n\r\n")
	if !strings.Contains(res, "307 Temporary Redirect") {
		t.Fatalf("expected the 307, got %q", res[:min(len(res), 120)])
	}
	if !strings.Contains(res, "Connection: Keep-Alive") {
		t.Fatalf("the 307 must be Keep-Alive: %q", res[:min(len(res), 200)])
	}
	if !strings.Contains(res, "test=test") {
		t.Fatalf("the pipelined second request must be answered after the 307: %q", res[:min(len(res), 400)])
	}
}
