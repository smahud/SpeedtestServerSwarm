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
	"sync/atomic"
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

// maxHoldDuration bounds the HEP-30 chunked-upload hold (the official
// holds until the client gives up; the daemon caps the hold at one hour —
// the documented maxConnectionSeconds class).
const maxHoldDuration = time.Hour

// deadlineBody refreshes the per-op inactivity deadline before every
// underlying Read of a payload body (V70-3D defect D2): a transfer that
// keeps making progress re-arms its own bound, so a legitimately slow or
// long transfer is never cut; a peer that stops sending for the bound is
// provably dead to the transfer and the drain fails on its own — the end
// bracket then fires from the handler's error path, not a TTL guess.
type deadlineBody struct {
	r io.Reader
	c net.Conn
	d time.Duration
}

func (b *deadlineBody) Read(p []byte) (int, error) {
	_ = b.c.SetReadDeadline(time.Now().Add(b.d))
	return b.r.Read(p)
}

// deadlineWrite issues one payload write under the per-op inactivity
// bound (V70-3D defect D2): progress is self-refreshing because every
// write re-arms the deadline; a stalled reader fails the write in at
// most one bound. The deadline is cleared by clearPayloadWriteDeadline
// when the transfer ends so later keep-alive responses are unaffected.
func deadlineWrite(c net.Conn, b []byte, d time.Duration) (int, error) {
	_ = c.SetWriteDeadline(time.Now().Add(d))
	return c.Write(b)
}

func clearPayloadWriteDeadline(c net.Conn) {
	_ = c.SetWriteDeadline(time.Time{})
}

// officialMaxHeaderValueBytes is the official per-header-value bound (V21
// differential U-02/HEP-31, 2026-12-15: value 8192 accepted, 8193 rejected
// — and two 5 KB header values pass, so the bound is PER HEADER VALUE, not
// the total block; the documented OoklaServer.http.maxHeadersSize key is
// INERT in the binary — configured 65536 still rejects at the same point).
const officialMaxHeaderValueBytes = 8192

// writeBadRequest400 answers the exact official oversize-header shape
// (47 bytes, no Date, no security headers): `400 Bad Request\r\n
// Connection: Close\r\n\r\n` — then the connection closes.
func writeBadRequest400(c net.Conn) {
	io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nConnection: Close\r\n\r\n")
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
	io.WriteString(c, "HTTP/1.1 404 Not Found\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n"+currentHSTS+"Content-Security-Policy: "+currentCSP+"\r\n"+cors+"\r\n")
}

// writeParity404Keep answers the 404 with Connection: Keep-Alive (V21
// differential 2026-12-15, official 2.11.5.2 — the official keeps the
// connection alive after a HEAD request's 404; GET/POST 404s close).
func writeParity404Keep(c net.Conn, cors string) {
	io.WriteString(c, "HTTP/1.1 404 Not Found\r\nDate: "+utcDate()+"\r\nConnection: Keep-Alive\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n"+currentHSTS+"Content-Security-Policy: "+currentCSP+"\r\n"+cors+"\r\n")
}

// writeUploadStats400 implements /upload-stats (verified 2026-11-27,
// production OoklaServer 2.11.5/2.11.7): 400 Bad Request with an EMPTY
// body — the web client measures uploads via the WebSocket UPLOAD_STATS
// command instead.
func writeUploadStats400(c net.Conn, cors string) {
	io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nDate: "+utcDate()+"\r\nConnection: Close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\n"+currentHSTS+"Content-Security-Policy: "+currentCSP+"\r\n"+cors+"\r\n")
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

// cspFor builds the official CSP byte-shape (V21 differential 2026-12-15:
// the official emits `object-src 'none';  connect-src` with a DOUBLE space;
// the `; upgrade-insecure-requests` suffix appears ONLY on a cert-bearing
// daemon - the cert-less 2.11.5.2 lab serves the CSP without it).
func cspFor(domains string, cert bool) string {
	base := "default-src 'none'; frame-ancestors 'none'; script-src 'none'; object-src 'none';  connect-src " + domains
	if cert {
		return base + "; upgrade-insecure-requests"
	}
	return base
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
	sb.WriteString(currentHSTS)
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
var currentCSP = cspFor("*", false)

func setEffectiveCSP(domains []string, cert bool) {
	currentCSP = cspFor(strings.Join(domains, " "), cert)
}

// currentHSTS is the (possibly empty) Strict-Transport-Security header
// line. V21 differential (2026-12-15, official 2.11.7 with a real pair):
// the official emits HSTS ONLY on the cert-bearing lane, with a DYNAMIC
// max-age - the seconds remaining until the certificate expires (observed
// max-age=4356446 for a pair ~50.4 days from expiry). The cert-less lab
// (2.11.5.2) never sends the header at all.
var currentHSTS = ""

func setHSTS(cert bool, notAfter time.Time) {
	if !cert || notAfter.IsZero() {
		currentHSTS = ""
		return
	}
	s := int64(time.Until(notAfter).Seconds())
	if s < 0 {
		s = 0
	}
	currentHSTS = "Strict-Transport-Security: max-age=" + strconv.FormatInt(s, 10) + "; includeSubDomains\r\n"
}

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
	write404 := func() {
		if method == "HEAD" {
			writeParity404Keep(c, cors)
			return
		}
		writeParity404(c, cors)
	}
	m := imageReqRe.FindStringSubmatch(path)
	if m == nil || m[1] != m[2] {
		write404()
		return
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		write404()
		return
	}
	size, ok := imageSizes[n]
	if !ok {
		write404()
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
	sb.WriteString(currentHSTS + "Content-Security-Policy: " + currentCSP + "\r\n" + cors)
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
// attrReader (V45, 2026-12-25) is the per-chunk upload-body attributer:
// it forwards reads and calls f(n) for every chunk actually received, so
// the UPLOAD_STATS session registry grows INCREMENTALLY while POST bodies
// are still in flight — the production-capture shape (V21 differential:
// first stats line carrying b=8192 pre-completion bytes) that the web
// engine's upload measurement depends on at real RTT.
type attrReader struct {
	r io.Reader
	f func(int64)
}

func (a *attrReader) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	if n > 0 && a.f != nil {
		a.f(int64(n))
	}
	return n, err
}

// onBody (optional) is called once per POST with the number of body bytes
// this node actually received, after the body ended or the client went away.
//
// V70 Phase 3 (F70-02/F70-03): payload(begin=true/false) brackets the ACTUAL
// POST body transfer as one exact in-flight payload connection. begin fires
// after the guid gate and the POST-method check passed (validation), before
// the first body byte is read; end fires when the body ended or the client
// went away — on every path, including the slow-upload background drain.
//
// V70-3D (defect D2): progress (optional, throttled by the caller) refreshes
// the session entry's direction activity per chunk of a moving transfer, and
// every body drain runs under the per-op inactivity deadline (deadlineBody)
// — a live-but-stalled peer is failed by its own deadline and the end bracket
// fires from the handler's path; a moving transfer never ages out.
func serveUpload(c net.Conn, req *http.Request, method string, slowMs int, kk string, cors string, sessions UploadAttributer, payload func(begin bool), progress func(), deadline time.Duration, onBody func(received int64)) bool {
	// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14 campaign):
	// the ?guid= gate applies to the whole upload family (OPTIONS and POST,
	// /upload and the legacy upload.php paths): a PRESENT but non-UUID guid
	// answers the guid-400 shape before anything else.
	if gvals := req.URL.Query()["guid"]; len(gvals) > 0 && !isUUIDShape(gvals[0]) {
		writeGuid400(c)
		return false
	}
	if method == "OPTIONS" {
		respondBytes(c, "OPTIONS", "text/plain; charset=UTF-8", nil, kk, cors)
		return kk == "keep"
	}
	if method != "POST" {
		// V21 differential: HEAD 404s keep the connection alive (official).
		if method == "HEAD" {
			writeParity404Keep(c, cors)
			return true
		}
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
	// V45 (2026-12-25, U-14 live-lane defect): attribution must be
	// INCREMENTAL, not completion-only. The production capture (V21
	// differential, 2026-11-26) shows the UPLOAD_STATS first line carrying
	// b=8192 — bytes attributed BEFORE any POST completes: the official
	// daemon counts body chunks as they arrive. Completion-only attribution
	// starves the WS upload-stats stream at its first tick (idle-close at
	// interval, F2c-2117) whenever POST bodies take longer than one tick to
	// COMPLETE — on real-RTT live paths (engine POSTs take seconds) the
	// current web engine's upload measurement dies with UL=0.00 (observed
	// live 2026-12-25: 4 engine POSTs delivered data, 11 WS stats lanes
	// idle-closed with lines:0; the V24 sandbox campaign passed only because
	// localhost POSTs complete within the 50 ms first tick). Fix: wrap the
	// body reader with the per-chunk attributing reader (attrReader below);
	// the completion-time attribute is removed (the incremental counts
	// total the same n bytes, including interrupted reads — matching the
	// {b} counter semantics).
	var received atomic.Int64
	if onBody == nil {
		onBody = func(int64) {}
	}
	if progress == nil {
		progress = func() {}
	}
	if deadline <= 0 {
		deadline = 3600 * time.Second
	}
	attribBody := func(body io.Reader) io.Reader {
		// V70-3D D2: every body read runs under the per-op inactivity
		// deadline — progress re-arms the bound, a stalled peer fails it.
		body = &deadlineBody{r: body, c: c, d: deadline}
		body = &attrReader{r: body, f: func(n int64) { received.Add(n); progress() }}
		if sessions == nil {
			return body
		}
		guid := strings.TrimSpace(req.URL.Query().Get("guid"))
		if guid == "" {
			return body
		}
		return &attrReader{r: body, f: attribute}
	}

	// V70 Phase 3 (F70-02): validation passed (guid gate + POST) — the
	// POST body transfer is ONE exact in-flight UL payload connection
	// from here until the body ended or the client went away.
	if payload != nil {
		payload(true)
	}

	// HEP-30 differential (2026-12-15, official 2.11.5.2): a chunked upload
	// body (Transfer-Encoding: chunked — ContentLength < 0) NEVER gets a
	// response: the official holds the connection silently until the client
	// gives up (the registered hold, now byte-verified — empty reply, no
	// error, no size line; the official was still holding at the probe's
	// 6 s give-up). Drain the body, then HOLD the connection reading
	// (bounded by the server's connection deadline) without answering.
	// chunked upload bodies — no response path: nothing to attribute yet.
	if req.ContentLength < 0 {
		attribute(int64(0))
		io.Copy(io.Discard, attribBody(req.Body))
		if payload != nil {
			payload(false) // the body ended; the hold below is not payload
		}
		onBody(received.Load())
		// hold: keep consuming whatever arrives until the client closes or
		// the connection deadline expires — never a byte of response.
		if rc, ok := c.(interface{ SetReadDeadline(time.Time) error }); ok {
			rc.SetReadDeadline(time.Now().Add(maxHoldDuration))
		}
		buf := make([]byte, 32<<10)
		for {
			if _, err := c.Read(buf); err != nil {
				return false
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
		// V70-3D (defect D2 race closure): there is exactly ONE body
		// reader on this path. The copy goroutine below drains the body
		// (now under the per-op inactivity deadline — a stalled peer is
		// failed by its own bound); the early-answer branch waits for IT
		// (no second concurrent io.Copy on the same bufio-backed body:
		// bufio.Reader is not goroutine-safe, and two drains could also
		// double-consume one client's chunk accounting).
		done := make(chan int64, 1)
		go func() {
			n, _ := io.Copy(io.Discard, attribBody(req.Body))
			done <- n
		}()
		select {
		case n := <-done:
			if payload != nil {
				payload(false)
			}
			onBody(received.Load())
			replyUpload(c, n, kk, cors)
			return kk == "keep"
		case <-time.After(time.Duration(slowMs) * time.Millisecond):
			replyUpload(c, declared, "", cors) // early answer always closes
			go func() {
				// attribution already landed per chunk (V45 incremental)
				<-done // the single drain copy owns the body; count its end
				if payload != nil {
					payload(false) // the drain finished (completed OR failed)
				}
				onBody(received.Load())
			}() // completion watcher
			return false
		}
	}
	n, _ := io.Copy(io.Discard, attribBody(req.Body))
	if payload != nil {
		payload(false)
	}
	onBody(received.Load())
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
	sb.WriteString(currentHSTS + "Content-Security-Policy: " + currentCSP + "\r\n" + cors)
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
//
// V63 (2026-12-31 live finding): the official web engine tags every XHR
// download request with the session GUID (?guid=<uuid>) exactly like the
// upload lane. When sessions is non-nil and the guid is present and
// UUID-shaped, the bytes ACTUALLY written are attributed to that run
// GUID in the per-session DOWNLOAD registry (the same registry the
// NetGauge TCP and WS lanes feed). Purely additive observability: the
// response is byte-identical with or without a guid (the guid-400 parity
// shape is upload-family-specific per the V24 differential), and a
// mid-stream write error still attributes what was actually served.
//
// g3 (V67 reconstruction): it additionally returns the payload bytes
// handed to the socket and the size asked for, so the web-lane event
// hook (webevent.go) can emit dl_done/ul_done for what THIS node served.
//
// V70 Phase 3 (F70-02/F70-03): payload(begin=true/false) brackets the
// ACTUAL transfer as one exact in-flight payload connection. begin fires
// only after the size gate passed, on a GET that will actually move
// bytes (size > 0); end fires on completion and on interruption.
//
// V70-3D (defect D2): every payload write runs under the per-op
// inactivity deadline (progress re-arms the bound) and each moving chunk
// refreshes the session entry's direction activity (progress) — a
// stalled reader is failed by its own deadline and the end bracket
// fires from this handler's path; a moving transfer never ages out.
func serveDownloadEndpoint(c net.Conn, req *http.Request, method string, pool []byte, kk string, cors string, sessions DownloadAttributer, payload func(begin bool), progress func(), deadline time.Duration) (sent, size int64) {
	sizeRaw := strings.TrimSpace(req.URL.Query().Get("size"))
	if isDigitsUpTo(sizeRaw, 15) {
		if n, err := strconv.ParseInt(sizeRaw, 10, 64); err == nil && n >= 0 {
			size = n
		}
	}
	const maxDownloadBytes = 0x7fffffff
	if size > maxDownloadBytes {
		writeMinimal500(c)
		return 0, 0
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
	sb.WriteString(currentHSTS + "Content-Security-Policy: " + currentCSP + "\r\n" + cors)
	sb.WriteString("Content-Type: application/octet-stream\r\nContent-Length: " + strconv.FormatInt(length, 10) + "\r\n\r\n")
	io.WriteString(c, sb.String())
	if method != "GET" || size == 0 {
		return 0, 0
	}
	if payload != nil {
		payload(true) // validated: exactly one in-flight payload connection begins
	}
	attribute := func(n int64) {
		if sessions == nil || n <= 0 {
			return
		}
		if guid := strings.TrimSpace(req.URL.Query().Get("guid")); guid != "" && isUUIDShape(guid) {
			sessions.AddBytes(guid, n)
		}
	}
	if progress == nil {
		progress = func() {}
	}
	if deadline <= 0 {
		deadline = 3600 * time.Second
	}
	defer clearPayloadWriteDeadline(c) // never leak the per-op deadline into later keep-alive responses
	for sent < size {
		k := size - sent
		if k > int64(len(pool)) {
			k = int64(len(pool))
		}
		n, err := deadlineWrite(c, pool[:k], deadline)
		sent += int64(n)
		if n > 0 {
			progress() // V70-3D D2: a moving transfer keeps its entry fresh
		}
		if err != nil {
			attribute(sent) // interrupted: what actually went out still counts
			if payload != nil {
				payload(false)
			}
			return sent, size
		}
	}
	attribute(sent)
	if payload != nil {
		payload(false)
	}
	return sent, size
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

// isUUIDShape mirrors the native lane's validUUID (36 chars, dashes at
// 8/13/18/23, alphanumerics elsewhere) for the /hello guid gate.
func isUUIDShape(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, ch := range s {
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')) {
				return false
			}
		}
	}
	return true
}

// writeGuid400 answers the official's guid-validation 400 shape (the
// /hi, /hello and the whole upload family share it): status line + Date +
// Connection: Close, no body, no security headers, no CORS (verified
// against 2.11.5.2 in the lab, 2026-12-15 — a distinct byte shape from the
// 47-byte minimal 400 of the oversize-header gate).
func writeGuid400(c net.Conn) {
	io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nDate: "+time.Now().UTC().Format(http.TimeFormat)+"\r\nConnection: Close\r\n\r\n")
}

// preflightHeaders builds the OPTIONS-preflight acknowledgement lines
// (V24 differential, 2026-12-15, official 2.11.5.2 lab, U-14 campaign):
// when Access-Control-Request-Method is present the answer carries
// Access-Control-Allow-Methods "OPTIONS, <the path's own method>" (the
// upload lane answers POST, the GET lanes answer GET — the requested
// method is NOT echoed); when Access-Control-Request-Headers is present
// Access-Control-Allow-Headers ECHOES its value VERBATIM (any value,
// including empty and comma lists, case preserved). The lines precede the
// reflected Origin block and appear even without an Origin header.
// Without this the real web client's upload POST is refused by the
// browser preflight check (net::ERR_FAILED
// HeaderDisallowedByPreflightResponse — the exact U-14 upload failure).
func preflightHeaders(req *http.Request, path string) string {
	if req.Method != "OPTIONS" {
		return ""
	}
	var b strings.Builder
	if req.Header.Get("Access-Control-Request-Method") != "" {
		own := "GET"
		if isUploadRequest(path) {
			own = "POST"
		}
		b.WriteString("Access-Control-Allow-Methods: OPTIONS, " + own + "\r\n")
	}
	if _, ok := req.Header["Access-Control-Request-Headers"]; ok {
		b.WriteString("Access-Control-Allow-Headers: " + req.Header.Get("Access-Control-Request-Headers") + "\r\n")
	}
	return b.String()
}

// serveWSUpgrade performs the 101 handshake (valid Sec-WebSocket-Accept).
// The NetGauge-over-WS engine itself is handled by the native layer.
func serveWSUpgrade(c net.Conn, req *http.Request, remoteHost, version string) {
	// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14 campaign):
	// a WS upgrade WITHOUT a User-Agent header is dropped during the
	// handshake (no 101); present with any value — including empty — is
	// accepted.
	if len(req.Header["User-Agent"]) == 0 {
		return
	}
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

var _ = http.MethodGet
var _ = bufio.NewReader
