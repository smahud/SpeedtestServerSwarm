package httpapi

import (
	"bufio"
	"net"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// serveConn spins the handler on a real TCP pipe and returns a client conn.
func serveConn(t *testing.T, opts *Options) net.Conn {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		handler(c)
		l.Close()
	}()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func roundtrip(t *testing.T, opts *Options, raw string) string {
	t.Helper()
	c := serveConn(t, opts)
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	var sb strings.Builder
	c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	for {
		b := make([]byte, 4096)
		n, err := br.Read(b)
		sb.Write(b[:n])
		if err != nil || n == 0 {
			break
		}
		if sb.Len() > 200<<10 {
			break
		}
	}
	return sb.String()
}

func baseOpts() *Options {
	return &Options{
		AllowedHosts:   []string{"speedtest.lumajangnetworks.my.id", "localhost"},
		AllowedDomains: []string{"*.lumajangnetworks.my.id"},
		Ports:          []int{5060, 8080},
	}
}

func TestMissingHostRedirect307(t *testing.T) {
	// no Host header at all: upstream hostMatches(undefined) is false, so
	// the daemon answers with the 307 redirect (NOT a 500 — the minimal-500
	// form belongs to malformed requests the reference never reaches here).
	res := roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 307 Temporary Redirect") {
		t.Fatalf("missing Host must redirect 307: %q", res[:min(len(res), 120)])
	}
	if !strings.Contains(res, "Location: https://") {
		t.Fatalf("307 without Location: %q", res[:min(len(res), 200)])
	}
}

func TestHostMismatch307(t *testing.T) {
	opts := baseOpts()
	opts.CertPrimaryHost = "cnhost.local"
	// bind a listener on a known port to assert the redirect port parity
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	handler := New(opts)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		handler(c)
		l.Close()
	}()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	c.Write([]byte("GET /hi HTTP/1.1\r\nHost: foo.example.org\r\nUser-Agent: probe\r\n\r\n"))
	br := bufio.NewReader(c)
	var sb strings.Builder
	c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	for {
		b := make([]byte, 4096)
		n, err := br.Read(b)
		sb.Write(b[:n])
		if err != nil || n == 0 {
			break
		}
	}
	res := sb.String()
	if !strings.Contains(res, "307 Temporary Redirect") {
		t.Fatalf("expected 307, got: %q", res[:min(len(res), 150)])
	}
	if !strings.Contains(res, "Location: https://cnhost.local:"+strconv.Itoa(port)+"/hi") {
		t.Fatalf("Location must use cert CN + listening port %d: %q", port, res[:min(len(res), 300)])
	}
	if !strings.Contains(res, "Content-Length: 0") {
		t.Fatalf("307 must have Content-Length: 0")
	}
}

func TestHostWildcardMatchServes(t *testing.T) {
	// wildcard allowedDomains-style host list: foo.lumajangnetworks.my.id allowed
	opts := &Options{
		AllowedHosts:   []string{"*.lumajangnetworks.my.id"},
		AllowedDomains: []string{"*.lumajangnetworks.my.id"},
		Ports:          []int{8080},
	}
	res := roundtrip(t, opts, "GET /hi HTTP/1.1\r\nHost: speedtest.lumajangnetworks.my.id\r\nUser-Agent: probe\r\n\r\n")
	if !strings.Contains(res, "200 OK") || !strings.Contains(res, "hello 2.11") {
		t.Fatalf("wildcard host must serve /hi: %q", res[:min(len(res), 200)])
	}
	// bare domain must NOT match the wildcard
	res = roundtrip(t, opts, "GET /hi HTTP/1.1\r\nHost: lumajangnetworks.my.id\r\nUser-Agent: probe\r\n\r\n")
	if !strings.Contains(res, "307 Temporary Redirect") {
		t.Fatalf("bare domain must not match *.domain: %q", res[:min(len(res), 150)])
	}
}

func TestMissingUserAgent500(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 500") {
		t.Fatalf("missing UA must be minimal 500: %q", res[:min(len(res), 100)])
	}
}

func TestUABlocklist(t *testing.T) {
	opts := baseOpts()
	opts.UserAgentFilterEnabled = true
	// full-string matches only (verified F-26): Python-urllib/3.9 is NOT blocked
	for _, ua := range []string{"curl/7.88", "Go-http-client/1.1", "Python-urllib", "libcurl-abc"} {
		res := roundtrip(t, opts, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: "+ua+"\r\n\r\n")
		if !strings.Contains(res, "HTTP/1.1 500") || !strings.Contains(res, "Date:") {
			t.Fatalf("blocked UA %q must yield with-Date 500: %q", ua, res[:min(len(res), 150)])
		}
	}
	// non-blocked UA passes
	res := roundtrip(t, opts, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Ookla-Client\r\n\r\n")
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("clean UA must be served: %q", res[:min(len(res), 150)])
	}
	// trailing whitespace trimmed (verified F-26)
	res = roundtrip(t, opts, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: check_http \r\n\r\n")
	if !strings.Contains(res, "HTTP/1.1 500") {
		t.Fatalf("trailing-space UA must still be filtered: %q", res[:min(len(res), 150)])
	}
	// filter disabled by default
	res = roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: curl/8\r\n\r\n")
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("filter OFF must serve curl: %q", res[:min(len(res), 150)])
	}
}

func TestBearerNonJWT500(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\nAuthorization: Bearer notajwt\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 500") {
		t.Fatalf("non-JWT bearer must be minimal 500: %q", res[:min(len(res), 100)])
	}
	// JWT-shaped passes
	res = roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\nAuthorization: Bearer aa.bb.cc\r\n\r\n")
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("JWT-shaped bearer must pass: %q", res[:min(len(res), 150)])
	}
}

func TestHiEndpoint(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n") {
		t.Fatalf("body mismatch: %q", res[:min(len(res), 300)])
	}
	if !strings.Contains(res, "Content-Type: text/plain; charset=UTF-8") {
		t.Fatalf("content type: %q", res)
	}
	// HEAD: real length, no body
	res = roundtrip(t, baseOpts(), "HEAD /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "Content-Length: 44") || strings.Contains(res, "hello ") {
		t.Fatalf("HEAD /hi must advertise 44 with no body: %q", res)
	}
	// OPTIONS: Content-Length 0
	res = roundtrip(t, baseOpts(), "OPTIONS /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "Content-Length: 0") {
		t.Fatalf("OPTIONS must have CL 0: %q", res[:min(len(res), 200)])
	}
}

func TestLatencyTxt(t *testing.T) {
	for _, p := range []string{"/latency.txt", "/speedtest/latency.txt"} {
		res := roundtrip(t, baseOpts(), "GET "+p+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
		if !strings.Contains(res, "test=test\n") {
			t.Fatalf("%s body mismatch: %q", p, res[:min(len(res), 200)])
		}
	}
}

func TestIndexPage(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "<h1>OoklaServer</h1>") {
		t.Fatalf("index body mismatch: %q", res[:min(len(res), 300)])
	}
	if !strings.Contains(res, "Content-Type: text/html") {
		t.Fatalf("index content type: %q", res)
	}
}

func TestUnknown404(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /nope HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 404 Not Found") {
		t.Fatalf("404 expected: %q", res[:min(len(res), 100)])
	}
	if strings.Contains(res, "Content-Length:") {
		t.Fatalf("404 must NOT carry Content-Length: %q", res)
	}
	if !strings.Contains(res, "Connection: Close") {
		t.Fatalf("404 must close: %q", res)
	}
}

func TestPutDelete404(t *testing.T) {
	for _, m := range []string{"PUT", "DELETE", "PATCH"} {
		res := roundtrip(t, baseOpts(), m+" /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
		if !strings.HasPrefix(res, "HTTP/1.1 404") {
			t.Fatalf("%s on text endpoint must 404: %q", m, res[:min(len(res), 100)])
		}
	}
}

func TestCrossdomainXML(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /crossdomain.xml HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, `<allow-access-from domain="*.lumajangnetworks.my.id" to-ports="5060,8080"/>`) {
		t.Fatalf("crossdomain entry mismatch: %q", res[:min(len(res), 400)])
	}
	// defaults appended (unless excluded)
	if !strings.Contains(res, `domain="*.ookla.com"`) || !strings.Contains(res, `domain="*.speedtest.net"`) {
		t.Fatalf("default domains must be appended: %q", res[:min(len(res), 400)])
	}
}

func TestRandomImage(t *testing.T) {
	// GET serves exactly the deterministic size
	res := roundtrip(t, baseOpts(), "GET /speedtest/random350x350.jpg HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "Content-Type: image/jpeg") {
		t.Fatalf("jpeg content type: %q", res[:min(len(res), 200)])
	}
	if !strings.Contains(res, "Content-Length: 245388") {
		t.Fatalf("random350 size mismatch: %q", res[:min(len(res), 300)])
	}
	// HEAD advertises real size
	res = roundtrip(t, baseOpts(), "HEAD /speedtest/random350x350.jpg HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.Contains(res, "Content-Length: 245388") {
		t.Fatalf("HEAD image must advertise 245388: %q", res[:min(len(res), 300)])
	}
	// mismatched dims -> 404
	res = roundtrip(t, baseOpts(), "GET /random350x500.jpg HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 404") {
		t.Fatalf("NxM mismatch must 404: %q", res[:min(len(res), 100)])
	}
	// unsupported N -> 404
	res = roundtrip(t, baseOpts(), "GET /random123x123.jpg HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 404") {
		t.Fatalf("unsupported N must 404: %q", res[:min(len(res), 100)])
	}
}

func TestUpload(t *testing.T) {
	res := roundtrip(t, baseOpts(), "POST /speedtest/upload.php HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\nContent-Length: 11\r\n\r\n0123456789\n")
	if !strings.Contains(res, "size=11") {
		t.Fatalf("upload reply mismatch: %q", res[:min(len(res), 300)])
	}
	// GET upload.php -> 404
	res = roundtrip(t, baseOpts(), "GET /upload.php HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 404") {
		t.Fatalf("GET upload.php must 404: %q", res[:min(len(res), 100)])
	}
}

func TestWsPlainDropped(t *testing.T) {
	// GET /ws without Upgrade: silent close (no response bytes)
	res := roundtrip(t, baseOpts(), "GET /ws HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if res != "" {
		t.Fatalf("/ws without upgrade must be silently dropped, got %q", res[:min(len(res), 100)])
	}
}

func TestPathNormalization(t *testing.T) {
	for _, p := range []string{"//hi", "/./hi", "/a/../hi"} {
		res := roundtrip(t, baseOpts(), "GET "+p+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
		if !strings.Contains(res, "200 OK") {
			t.Fatalf("%s must normalize to /hi: %q", p, res[:min(len(res), 100)])
		}
	}
	// trailing slash NOT collapsed
	res := roundtrip(t, baseOpts(), "GET /hi/ HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 404") {
		t.Fatalf("/hi/ must 404: %q", res[:min(len(res), 100)])
	}
}

func TestSecurityHeadersOrder(t *testing.T) {
	res := roundtrip(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: x\r\n\r\n")
	iDate := strings.Index(res, "Date:")
	// HTTP/1.1 without "Connection: close" keeps the socket alive (upstream parity)
	iConn := strings.Index(res, "Connection: Keep-Alive")
	iCache := strings.Index(res, "Cache-Control: no-store")
	iXCTO := strings.Index(res, "X-Content-Type-Options: nosniff")
	iXFO := strings.Index(res, "X-Frame-Options: DENY")
	iHSTS := strings.Index(res, "Strict-Transport-Security: max-age=31536000; includeSubDomains")
	iCSP := strings.Index(res, "Content-Security-Policy:")
	iCT := strings.Index(res, "Content-Type:")
	iCL := strings.Index(res, "Content-Length:")
	for name, idx := range map[string]int{"Date": iDate, "Connection": iConn, "Cache-Control": iCache,
		"X-Content-Type-Options": iXCTO, "X-Frame-Options": iXFO, "HSTS": iHSTS, "CSP": iCSP, "Content-Type": iCT, "Content-Length": iCL} {
		if idx < 0 {
			t.Fatalf("header %s missing", name)
		}
	}
	if !(iDate < iConn && iConn < iCache && iCache < iXCTO && iXCTO < iXFO && iXFO < iHSTS && iHSTS < iCSP && iCSP < iCT && iCT < iCL) {
		t.Fatalf("header order mismatch in:\n%s", res[:min(len(res), 400)])
	}
}

// httptest import shim (keeps test compile stable if unused later)
var _ = httptest.NewRecorder

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
