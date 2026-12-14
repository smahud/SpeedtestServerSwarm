package httpapi

import (
	"bufio"
	"net"
	"strings"
	"testing"
)

// V20 web-client surface tests (all behaviors verified against production
// OoklaServer 2.11.5/2.11.7 on 2026-11-27 — see the upstream reference
// PROTOCOL_CONTRACT and the 2026-11-26 web-client reverse engineering).

func get(t *testing.T, opts *Options, raw string) string {
	t.Helper()
	return roundtrip(t, opts, raw)
}

func TestHelloAlias(t *testing.T) {
	res := get(t, baseOpts(), "GET /hello HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200 OK") || !strings.Contains(res, "hello "+Version+"\n") {
		t.Fatalf("/hello must be an exact alias of /hi: %.160q", res)
	}
}

func TestGetIpEndpoint(t *testing.T) {
	res := get(t, baseOpts(), "GET /getip HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200 OK") || !strings.Contains(res, "Content-Type: text/plain; charset=UTF-8") {
		t.Fatalf("/getip status: %.160q", res)
	}
	// body is "<peer-ip>\n" — loopback dial yields 127.0.0.1.
	if !strings.Contains(res, "\n127.0.0.1\n") && !strings.HasSuffix(stripHeaders(res), "127.0.0.1\n") {
		t.Fatalf("/getip body: %.200q", res)
	}
}

func TestPingEndpoint(t *testing.T) {
	res := get(t, baseOpts(), "GET /ping?nocache=1 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "pong\n") {
		t.Fatalf("/ping must answer lowercase pong: %.160q", res)
	}
}

func TestCapabilitiesEndpoint(t *testing.T) {
	res := get(t, baseOpts(), "GET /capabilities HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "capabilities SERVER_HOST_AUTH UPLOAD_STATS\n") {
		t.Fatalf("/capabilities body: %.160q", res)
	}
}

func TestUploadStats400(t *testing.T) {
	res := get(t, baseOpts(), "GET /upload-stats?testDurationMillis=15000&updatePeriodMillis=50&index=0 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.HasPrefix(res, "HTTP/1.1 400 Bad Request") {
		t.Fatalf("/upload-stats must answer 400: %.160q", res)
	}
	if strings.Contains(res, "Content-Length") {
		t.Fatalf("400 must carry no Content-Length (empty body): %.160q", res)
	}
}

func TestDownloadEndpoint(t *testing.T) {
	res := get(t, baseOpts(), "GET /download?size=1024 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200 OK") || !strings.Contains(res, "Content-Type: application/octet-stream") {
		t.Fatalf("/download status: %.160q", res)
	}
	if !strings.Contains(res, "Content-Length: 1024\r\n") {
		t.Fatalf("/download must advertise the exact size: %.160q", res)
	}
	if n := len(stripHeaders(res)); n != 1024 {
		t.Fatalf("/download body must be exactly 1024 bytes, got %d", n)
	}
	// HEAD advertises the size without a body.
	head := get(t, baseOpts(), "HEAD /download?size=2048 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(head, "Content-Length: 2048\r\n") {
		t.Fatalf("HEAD /download must advertise the size: %.160q", head)
	}
	// missing/unparsable size -> Content-Length 0 (documented deviation).
	none := get(t, baseOpts(), "GET /download?size=banana HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(none, "Content-Length: 0\r\n") {
		t.Fatalf("unparsable size must answer CL 0: %.160q", none)
	}
	// above the cap -> minimal 500 (documented safety deviation).
	cap := get(t, baseOpts(), "GET /download?size=2147483648 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.HasPrefix(cap, "HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n") {
		t.Fatalf("over-cap size must answer the minimal 500: %.160q", cap)
	}
}

func TestCorsReflection(t *testing.T) {
	// allowed subdomain origin -> reflected verbatim + Vary: Origin.
	res := get(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://www.speedtest.net\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "Access-Control-Allow-Origin: https://www.speedtest.net\r\n") || !strings.Contains(res, "Vary: Origin\r\n") {
		t.Fatalf("allowed origin must be reflected: %.200q", res)
	}
	// disallowed origin -> never reflected.
	res = get(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://evil.example.org\r\nConnection: close\r\n\r\n")
	if strings.Contains(res, "Access-Control-Allow-Origin") {
		t.Fatalf("disallowed origin must not be reflected: %.200q", res)
	}
	// Origin: null never reflects — even under the wildcard default.
	res = get(t, &Options{AllowedHosts: []string{"localhost"}}, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: null\r\nConnection: close\r\n\r\n")
	if strings.Contains(res, "Access-Control-Allow-Origin") {
		t.Fatalf("Origin null must never be reflected (F-37): %.200q", res)
	}
	// wildcard default (no allowedDomains) reflects any parseable origin.
	res = get(t, &Options{AllowedHosts: []string{"localhost"}}, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://anything.example.com\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "Access-Control-Allow-Origin: https://anything.example.com\r\n") {
		t.Fatalf("wildcard default must reflect parseable origins: %.200q", res)
	}
}

func TestCSPReflectsEffectiveDomains(t *testing.T) {
	// V21 differential: cert-gated CSP suffix + the official double-space
	// byte-shape ("object-src 'none';  connect-src"); the effective domain
	// list is reflected after it (F-22 semantics unchanged).
	res := get(t, baseOpts(), "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	want := "object-src 'none';  connect-src *.lumajangnetworks.my.id *.ookla.com *.speedtest.net *.speedtestcustom.com; upgrade-insecure-requests"
	if !strings.Contains(res, want) {
		t.Fatalf("CSP must reflect the effective domain list: %.300q", res)
	}
	// wildcard collapse: a list containing "*" is exactly ["*"] (F-22).
	res = get(t, &Options{AllowedHosts: []string{"localhost"}, AllowedDomains: []string{"*", "foo.com"}}, "GET /hi HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "connect-src *") || strings.Contains(res, "foo.com") {
		t.Fatalf("wildcard must collapse the effective list: %.260q", res)
	}
}

func TestRootKeepAlive(t *testing.T) {
	// HTTP/1.1 without "Connection: close" keeps the socket alive on / —
	// the reply carries Connection: Keep-Alive (previously a hard-coded
	// Close — a real parity deviation found by the V20 audit).
	res := get(t, baseOpts(), "GET / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\n\r\n")
	if !strings.Contains(res, "Connection: Keep-Alive") {
		t.Fatalf("/ must honor keep-alive: %.160q", res)
	}
}

func TestUploadFullBodyKeepAlive(t *testing.T) {
	// full-body upload replies honor keep-alive (verified); only the
	// slow-upload early answer always closes.
	res := get(t, baseOpts(), "POST /upload HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 5\r\nConnection: keep-alive\r\n\r\nhello")
	if !strings.Contains(res, "size=5") || !strings.Contains(res, "Connection: Keep-Alive") {
		t.Fatalf("full-body upload must honor keep-alive: %.200q", res)
	}
}

func stripHeaders(res string) string {
	if i := strings.Index(res, "\r\n\r\n"); i >= 0 {
		return res[i+4:]
	}
	return res
}

var _ = bufio.NewReader
var _ = net.Dial
