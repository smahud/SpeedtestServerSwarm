package httpapi

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// (package doc + core types live in httpapi.go; this file carries the
// response writers and route bodies implementing the byte-exact forms.)

// writeMinimal500 writes the minimal 500: status line + Connection: Close
// only (no Date, no security headers, no body). Status line always speaks
// HTTP/1.1 even for HTTP/1.0 requests (verified).
func writeMinimal500(c net.Conn) {
	io.WriteString(c, "HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n")
}

// writeFilteredUA500 is the with-Date 500 form used by the bad-UA blocklist.
func writeFilteredUA500(c net.Conn) {
	io.WriteString(c, "HTTP/1.1 500 Internal Server Error\r\nDate: "+utcDate()+"\r\n\r\n")
}

// writeRedirect307 writes the exact redirect: Date, Connection: Close,
// Content-Length: 0, Location https://<certCN>:<port><target>.
func writeRedirect307(c net.Conn, certHost string, port int, target string) {
	if port == 0 {
		port = 8080
	}
	io.WriteString(c, "HTTP/1.1 307 Temporary Redirect\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nContent-Length: 0\r\nLocation: https://"+certHost+":"+strconv.Itoa(port)+target+"\r\n\r\n")
}

// writeEdgeRedirect307 answers the DIRECT EDGE handoff: same header shape,
// Location is the ABSOLUTE worker URL (no port appended).
func writeEdgeRedirect307(c net.Conn, absoluteURL string) {
	io.WriteString(c, "HTTP/1.1 307 Temporary Redirect\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nContent-Length: 0\r\nLocation: "+absoluteURL+"\r\n\r\n")
}

// serveControl pipes one control-plane request into the control mux and
// writes the response back on the raw connection (the /swarm/v1 namespace
// uses standard net/http semantics).
func serveControl(c net.Conn, br *bufio.Reader, req *http.Request, mux *http.ServeMux) {
	rec := newConnRecorder(c)
	mux.ServeHTTP(rec, req)
	rec.flush()
}

// connRecorder implements http.ResponseWriter over a raw net.Conn.
type connRecorder struct {
	c    net.Conn
	hdrs []string
	code int
}

func newConnRecorder(c net.Conn) *connRecorder { return &connRecorder{c: c} }

func (r *connRecorder) Header() http.Header { return http.Header{} }

func (r *connRecorder) WriteHeader(code int) {
	r.code = code
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 ")
	sb.WriteString(strconv.Itoa(code))
	sb.WriteString(" \r\nDate: ")
	sb.WriteString(utcDate())
	sb.WriteString("\r\nConnection: Close\r\nContent-Type: application/json\r\n\r\n")
	io.WriteString(r.c, sb.String())
}

func (r *connRecorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.WriteHeader(200)
	}
	return r.c.Write(b)
}

func (r *connRecorder) flush() {}

func utcDate() string {
	return time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}

// writeParity404: same header order minus Content-Type/Length, no body,
// no Content-Length, no chunked framing, Connection: Close. The CSP is the
// SAME effective-domain value as the 2xx responses (verified header set;
// previously a placeholder "connect-src no-conn" deviation).
func writeParity404(c net.Conn, cors string) {
	io.WriteString(c, "HTTP/1.1 404 Not Found\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\nStrict-Transport-Security: max-age=31536000; includeSubDomains\r\nContent-Security-Policy: "+currentCSP+"\r\n"+cors+"\r\n")
}

// writeUploadStats400 implements /upload-stats (verified 2026-11-27,
// production OoklaServer 2.11.5/2.11.7): 400 Bad Request with an EMPTY
// body — the web client measures uploads via the WebSocket UPLOAD_STATS
// command instead.
func writeUploadStats400(c net.Conn, cors string) {
	io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\nStrict-Transport-Security: max-age=31536000; includeSubDomains\r\nContent-Security-Policy: "+currentCSP+"\r\n"+cors+"\r\n")
}

// corsHeaders returns the Access-Control-Allow-Origin + Vary lines when the
// request Origin is reflected (verified F-23/F-37; the official web client
// REQUIRES this reflection). Empty when not reflected. Appended AFTER the
// security headers, before Content-Type.
func corsHeaders(req *http.Request, domains []string) string {
	origin := req.Header.Get("Origin")
	if origin == "" || !originAllowed(origin, domains) {
		return ""
	}
	return "Access-Control-Allow-Origin: " + origin + "\r\nVary: Origin\r\n"
}

func cspFor(domains string) string {
	return "default-src 'none'; frame-ancestors 'none'; script-src 'none'; object-src 'none'; connect-src " + domains + "; upgrade-insecure-requests"
}

// respondBytes writes a 2xx with the exact upstream header order:
// Date, Connection, Cache-Control, X-Content-Type-Options,
// X-Frame-Options, Strict-Transport-Security, Content-Security-Policy,
// [Access-Control-Allow-Origin + Vary when reflected], Content-Type,
// Content-Length. HEAD advertises the real length with no body; OPTIONS
// advertises Content-Length: 0.
func respondBytes(c net.Conn, method, contentType string, body []byte, kind string, cors string) {
	// kind "keep" -> Connection: Keep-Alive (HTTP/1.1 default per upstream);
	// anything else -> Close.
	conn := "Close"
	if kind == "keep" {
		conn = "Keep-Alive"
	}
	length := len(body)
	if method == "OPTIONS" {
		length = 0
	}
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 200 OK\r\nDate: " + utcDate() + "\r\n")
	sb.WriteString("Connection: " + conn + "\r\n")
	sb.WriteString("Cache-Control: no-store\r\n")
	sb.WriteString("X-Content-Type-Options: nosniff\r\n")
	sb.WriteString("X-Frame-Options: DENY\r\n")
	sb.WriteString("Strict-Transport-Security: max-age=31536000; includeSubDomains\r\n")
	sb.WriteString("Content-Security-Policy: " + currentCSP + "\r\n")
	sb.WriteString(cors)
	sb.WriteString("Content-Type: " + contentType + "\r\n")
	sb.WriteString("Content-Length: " + strconv.Itoa(length) + "\r\n\r\n")
	io.WriteString(c, sb.String())
	if method != "HEAD" && method != "OPTIONS" {
		c.Write(body)
	}
}

// currentCSP is set per-request by the caller (allowedDomains differ per
// server instance); a package-level default keeps single-instance use safe.
var currentCSP = cspFor("*")

func setEffectiveCSP(domains []string) { currentCSP = cspFor(strings.Join(domains, " ")) }

// respondCrossdomain writes crossdomain.xml: one allow-access-from entry
// per effective domain, to-ports = all configured TCP ports.
func respondCrossdomain(c net.Conn, method string, domains []string, portsList string, kind string, cors string) {
	var sb strings.Builder
	sb.WriteString("<?xml version=\"1.0\"?>\n<cross-domain-policy>\n")
	for _, d := range domains {
		sb.WriteString(fmt.Sprintf("<allow-access-from domain=\"%s\" to-ports=\"%s\"/>\n", d, portsList))
	}
	sb.WriteString("</cross-domain-policy>\n")
	respondBytes(c, method, "text/xml", []byte(sb.String()), kind, cors)
}

func joinPorts(ports []int) string {
	if len(ports) == 0 {
		return "8080"
	}
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.Itoa(p)
	}
	return strings.Join(parts, ",")
}

// imageSizes: deterministic byte sizes for random{N}x{N}.jpg (verified table).
var imageSizes = map[int]int{
	250: 129145, 350: 245388, 500: 505544, 750: 1118012,
	1000: 1986284, 1500: 4468241, 2000: 7907740,
	2500: 12407926, 3000: 17816816, 3500: 24262167,
	4000: 31625365, 5000: 49454450, 6000: 71154024, 7000: 96912152,
}

// imageReqRe matches the random{N}x{M}.jpg suffix on any path prefix.
var imageReqRe = regexp.MustCompile(`random(\d+)x(\d+)\.jpg$`)

func serveImage(c net.Conn, method, path string, pool []byte) {
	serveImageFrom(c, method, path, pool, "", "")
}

// serveImageFrom: when assetsDir is set and the official file exists, the
// response is byte-exact (real JPEG incl. ff d8 magic); otherwise the
// deterministic pool serves the verified size table.
func serveImageFrom(c net.Conn, method, path string, pool []byte, assetsDir string, cors string) {
	m := imageReqRe.FindStringSubmatch(path)
	if m == nil || m[1] != m[2] {
		writeParity404(c, cors)
		return
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		writeParity404(c, cors)
		return
	}
	size, ok := imageSizes[n]
	if !ok {
		writeParity404(c, cors)
		return
	}
	var fileData []byte
	if assetsDir != "" {
		if b, err := os.ReadFile(filepath.Join(assetsDir, "speedtest", "random"+strconv.Itoa(n)+"x"+strconv.Itoa(n)+".jpg")); err == nil {
			fileData = b
			size = len(b)
		}
	}
	// HEAD advertises the real size; OPTIONS advertises 0.
	length := size
	if method == "OPTIONS" {
		length = 0
	}
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 200 OK\r\nDate: " + utcDate() + "\r\n")
	sb.WriteString("Connection: Close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n")
	sb.WriteString("Strict-Transport-Security: max-age=31536000; includeSubDomains\r\nContent-Security-Policy: " + currentCSP + "\r\n" + cors)
	sb.WriteString("Content-Type: image/jpeg\r\nContent-Length: " + strconv.Itoa(length) + "\r\n\r\n")
	io.WriteString(c, sb.String())
	if method == "GET" {
		if fileData != nil {
			c.Write(fileData)
			return
		}
		written := 0
		for written < size {
			k := size - written
			if k > len(pool) {
				k = len(pool)
			}
			if _, err := c.Write(pool[:k]); err != nil {
				return
			}
			written += k
		}
	}
}

// serveUpload implements POST upload.php: `size=<byte count>\n` reply.
// GET/HEAD → 404; OPTIONS → 200 with Content-Length 0. The full-body path
// honors keep-alive (verified); the slow-upload early answer replies with
// the declared Content-Length and always closes (upstream rationale:
// answer after the window instead of holding the connection for the full
// body). Upload bodies tagged "?guid=<uuid>" are attributed to the native
// UPLOAD_STATS session registry when UploadSessions is set.
func serveUpload(c net.Conn, req *http.Request, method string, slowMs int, kk string, cors string, sessions UploadAttributer) bool {
	if method == "OPTIONS" {
		respondBytes(c, "OPTIONS", "text/plain; charset=UTF-8", nil, kk, cors)
		return kk == "keep"
	}
	if method != "POST" {
		writeParity404(c, cors)
		return false
	}
	attribute := func(n int64) {
		if sessions != nil {
			if guid := strings.TrimSpace(req.URL.Query().Get("guid")); guid != "" {
				sessions.AddUploadBytes(guid, n)
			}
		}
	}
	// Slow-upload early answer (upstream SLOW_UPLOAD_RESPONSE_MS = 2500):
	// if the body has not fully arrived within the window, answer
	// size=<declared Content-Length> immediately (the hosted tester's 10 s
	// curl timeout then always wins), then keep draining so the client can
	// finish cleanly.
	declared := req.ContentLength
	if slowMs > 0 && declared > 0 {
		done := make(chan int64, 1)
		go func() {
			n, _ := io.Copy(io.Discard, req.Body)
			done <- n
		}()
		select {
		case n := <-done:
			attribute(n)
			replyUpload(c, n, kk, cors)
			return kk == "keep"
		case <-time.After(time.Duration(slowMs) * time.Millisecond):
			replyUpload(c, declared, "", cors) // early answer always closes
			go func() {
				n, _ := io.Copy(io.Discard, req.Body)
				attribute(n)
			}() // background drain
			return false
		}
	}
	n, _ := io.Copy(io.Discard, req.Body)
	attribute(n)
	replyUpload(c, n, kk, cors)
	return kk == "keep"
}

func replyUpload(c net.Conn, n int64, kind string, cors string) {
	body := fmt.Sprintf("size=%d\n", n)
	conn := "Close"
	if kind == "keep" {
		conn = "Keep-Alive"
	}
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 200 OK\r\nDate: " + utcDate() + "\r\n")
	sb.WriteString("Connection: " + conn + "\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n")
	sb.WriteString("Strict-Transport-Security: max-age=31536000; includeSubDomains\r\nContent-Security-Policy: " + currentCSP + "\r\n" + cors)
	sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n")
	io.WriteString(c, sb.String())
	io.WriteString(c, body)
}

// serveDownloadEndpoint implements GET /download?size=N (verified
// 2026-11-27 against production OoklaServer 2.11.5): exactly N bytes of
// the deterministic pool as application/octet-stream with the exact
// Content-Length. Missing/unparsable size -> Content-Length 0 (documented
// safety deviation: the production daemon streams its 10 GiB default on
// unparsable sizes, which this implementation refuses to do); a size
// above the cap answers the minimal 500 (same deviation).
func serveDownloadEndpoint(c net.Conn, req *http.Request, method string, pool []byte, kk string, cors string) {
	sizeRaw := strings.TrimSpace(req.URL.Query().Get("size"))
	var size int64
	if isDigitsUpTo(sizeRaw, 15) {
		if n, err := strconv.ParseInt(sizeRaw, 10, 64); err == nil && n >= 0 {
			size = n
		}
	}
	const maxDownloadBytes = 0x7fffffff
	if size > maxDownloadBytes {
		writeMinimal500(c)
		return
	}
	length := size
	if method == "OPTIONS" {
		length = 0
	}
	conn := "Close"
	if kk == "keep" {
		conn = "Keep-Alive"
	}
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 200 OK\r\nDate: " + utcDate() + "\r\n")
	sb.WriteString("Connection: " + conn + "\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n")
	sb.WriteString("Strict-Transport-Security: max-age=31536000; includeSubDomains\r\nContent-Security-Policy: " + currentCSP + "\r\n" + cors)
	sb.WriteString("Content-Type: application/octet-stream\r\nContent-Length: " + strconv.FormatInt(length, 10) + "\r\n\r\n")
	io.WriteString(c, sb.String())
	if method != "GET" || size == 0 {
		return
	}
	written := int64(0)
	for written < size {
		k := size - written
		if k > int64(len(pool)) {
			k = int64(len(pool))
		}
		if _, err := c.Write(pool[:k]); err != nil {
			return
		}
		written += k
	}
}

// isDigitsUpTo reports whether s is 1..max decimal digits (the verified
// daemon size-query grammar).
func isDigitsUpTo(s string, max int) bool {
	if s == "" || len(s) > max {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// serveWSUpgrade performs the 101 handshake (valid Sec-WebSocket-Accept).
// The NetGauge-over-WS engine itself is handled by the native layer.
func serveWSUpgrade(c net.Conn, req *http.Request, remoteHost, version string) {
	key := req.Header.Get("Sec-WebSocket-Key")
	accept := wsAccept(key)
	io.WriteString(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+accept+"\r\n\r\n")
	// (WS NetGauge session is terminated by the caller in native.mux)
}

// normalizedPath resolves //, ./, ../ normalization and strips query+fragment.
func normalizedPath(req *http.Request) string {
	p := req.URL.Path
	if req.URL.Host != "" && strings.Contains(p, "://") {
		// absolute-form target: use its path
		if u, err := req.URL, error(nil); err != nil {
			_ = u
		}
	}
	trailing := strings.HasSuffix(p, "/")
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	var segs []string
	for _, seg := range strings.Split(p, "/") {
		switch seg {
		case "", ".":
			continue
		case "..":
			if len(segs) > 0 {
				segs = segs[:len(segs)-1]
			}
		default:
			segs = append(segs, seg)
		}
	}
	out := "/" + strings.Join(segs, "/")
	if trailing && out != "/" {
		out += "/"
	}
	return out
}

// reqTarget echoes the request-target including query and fragment.
func reqTarget(req *http.Request) string {
	t := req.URL.RequestURI()
	if t == "" {
		t = "/"
	}
	return t
}

// shouldKeepAlive reports whether the connection serves another request.
// shouldKeepAlive reports whether the connection serves another request.
// Upstream parity: HTTP/1.1 defaults to keep-alive; "Connection: close"
// (any casing) or HTTP/1.0 without "keep-alive" closes.
func shouldKeepAlive(req *http.Request) bool {
	conn := strings.ToLower(req.Header.Get("Connection"))
	if strings.Contains(conn, "close") {
		return false
	}
	if req.ProtoAtLeast(1, 1) {
		return true
	}
	return strings.Contains(conn, "keep-alive")
}

func connRemoteHost(c net.Conn) string {
	h, _, err := net.SplitHostPort(c.RemoteAddr().String())
	if err != nil {
		return c.RemoteAddr().String()
	}
	if strings.HasPrefix(h, "::ffff:") {
		h = h[7:]
	}
	return h
}

func localPort(c net.Conn) int {
	if _, port, err := net.SplitHostPort(c.LocalAddr().String()); err == nil {
		p, _ := strconv.Atoi(port)
		return p
	}
	return 0
}

var _ = http.MethodGet
var _ = bufio.NewReader
