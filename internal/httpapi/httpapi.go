// Package httpapi implements the HTTP surface parity of the upstream
// OoklaServer 2.11.5.2 daemon, byte-for-byte where verified: the request
// validation chain (missing Host → minimal 500; Host not in allowed hosts →
// 307 to cert CN; missing User-Agent → minimal 500; optional 11-pattern
// bad-UA blocklist → 500 with Date; non-JWT Bearer token → minimal 500),
// the endpoint matrix (/, /hi, /latency.txt, crossdomain.xml, random{N}x{N}.jpg,
// upload.php POST-only, OPTIONS/HEAD semantics, 404 close), and the
// allowedDomains effective list (CSP connect-src, crossdomain.xml, CORS
// Origin reflection). Served on the same ports as NetGauge via the
// multiplexer. See validation/PROTOCOL_CONTRACT.md §4 in the pinned
// upstream reference for the observed facts.
package httpapi

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Version mirrors the native daemon version string.
var Version = "2.11 (2.11.5) 2026-06-04.1737.7d0993d"

// Options carries the parity-relevant configuration for the HTTP surface.
type Options struct {
	// VersionString reported by /hi (defaults to Version).
	VersionString string
	// AllowedDomains is OoklaServer.allowedDomains (nil/empty -> ["*"]).
	AllowedDomains []string
	// ExcludeDefaultDomains is OoklaServer.excludeDefaultDomains.
	ExcludeDefaultDomains bool
	// UserAgentFilterEnabled is OoklaServer.userAgentFilterEnabled (F-26,
	// default false — official template ships the key commented).
	UserAgentFilterEnabled bool
	// Ports is the served TCP port list (crossdomain.xml to-ports).
	Ports []int
	// AllowedHosts: certificate SAN-style host list for the Host check.
	// Empty -> single-label wildcard fallback (see hostMatches).
	AllowedHosts []string
	// CertPrimaryHost: certificate CN used as 307 redirect target host.
	CertPrimaryHost string
	// SlowUploadResponseMs: early-answer window for slow POST uploads
	// (0 = strict full-body parity). See upstream HttpApi.ts rationale.
	SlowUploadResponseMs int
	// MaxHeadersSize carries the parsed OoklaServer.http.maxHeadersSize
	// value (documentation/observability only). V21 differential F4d: the
	// key is INERT in the official binary — the enforced bound is the fixed
	// official per-header-value constant (see officialMaxHeaderValueBytes).
	MaxHeadersSize int
	// HasCustomCert marks that a custom TLS pair is loaded: the official
	// daemon gates its Host-header validation on the certificate (V21
	// differential — cert-less serves every Host; cert-bearing validates
	// and 307s mismatches). HTTP host validation only runs when true.
	HasCustomCert bool
	// CertNotAfter is the loaded custom certificate's expiry — the official
	// derives the HSTS max-age from it (seconds to expiry; observed
	// max-age=4356446 ≈ 50.4 days before expiry on 2.11.7).
	CertNotAfter time.Time
	// LegacyAssetsDir serves the official http_legacy_fallback images
	// byte-exact (random{N}x{N}.jpg under <dir>/speedtest/) when set;
	// the deterministic pool is the fallback. OoklaServer property:
	// OoklaServer.legacyAssetsDir.
	LegacyAssetsDir string
	// UploadSessions (optional): attributes POST upload bodies tagged
	// "?guid=<uuid>" to the native UPLOAD_STATS session registry (the
	// web client's remote upload measurement lane). nil disables
	// attribution.
	UploadSessions UploadAttributer
	// ControlMux serves the isolated /swarm/v1 management namespace
	// (http.ServeMux from internal/control). Nil disables the namespace.
	ControlMux *http.ServeMux
	// EdgeHandoffURL enables the DIRECT EDGE lane for the official web
	// client: GET /download?size=N and POST /upload answer with a 307 to
	// this base URL (worker __down/__up). The node NEVER relays payload
	// bytes (LARANGAN RELAY contract). Empty disables the handoff.
	EdgeHandoffURL string
}

// defaultPool mirrors the native 2 MiB deterministic printable pool.
func defaultPool() []byte {
	const n = 2 << 20
	pool := make([]byte, n)
	seed := uint32(0x9e3779b9)
	for i := range pool {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		pool[i] = byte(0x20 + (seed % 0x5f))
	}
	return pool
}

// UA_BLOCKLIST_PATTERNS is the built-in bad-User-Agent blocklist (verified
// F-26: case-sensitive full-string regex matches, OWS-trimmed value).
var UA_BLOCKLIST_PATTERNS = []string{
	`libcurl-.*`,
	`AndroidSpeedtest`,
	`Wi-Fi Maximiser`,
	`SPEEDTEST_CLIENT`,
	`Python-urllib`,
	`ubnt-test`,
	`check_http`,
	`curl/.*`,
	`LuaSocket.*`,
	`showwin/speedtest-go.*`,
	`Go-http-client/.*`,
}

var uaBlocklistRes = compileFullMatch(UA_BLOCKLIST_PATTERNS)

func compileFullMatch(pats []string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(pats))
	for i, p := range pats {
		out[i] = regexp.MustCompile(`^(?:` + p + `)$`)
	}
	return out
}

func isFilteredUserAgent(ua string) bool {
	for _, re := range uaBlocklistRes {
		if re.MatchString(ua) {
			return true
		}
	}
	return false
}

// jwtShapeRe approximates the three-dot JWT shape check (base64 segments).
var jwtShapeRe = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*$`)

// jwtStructurallyValid implements the V21 differential (2026-12-15, HEP-21,
// official 2.11.5.2 lab): the official's clientAuthToken gate PARSES the
// token — a three-dot shape alone is NOT enough; `Bearer garbage.token.value`
// answers the minimal 500 (shape-only would pass it). The observable
// contract: segments 1 and 2 must base64url-DECODE and each parse as a JSON
// object (the JWT header/payload). Cryptographic validation remains vendor
// infrastructure (documented deviation CFG-19) — this is the structural
// boundary the official enforces before serving.
func jwtStructurallyValid(token string) bool {
	if !jwtShapeRe.MatchString(token) {
		return false
	}
	parts := strings.Split(token, ".")
	for _, seg := range parts[:2] {
		raw, err := base64.RawURLEncoding.DecodeString(seg)
		if err != nil || len(raw) == 0 {
			return false
		}
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil || len(obj) == 0 {
			return false
		}
	}
	return true
}

// effectiveDomains computes allowedDomains ∪ defaults (unless excluded).
// Upstream-verified semantics (F-22): the wildcard entry COLLAPSES the whole
// list to ["*"] (defaults are never appended next to a wildcard), and an
// absent/empty list is the wildcard default.
func effectiveDomains(cfg []string, excludeDefaults bool) []string {
	out := append([]string(nil), cfg...)
	hasWildcard := false
	for _, d := range out {
		if d == "*" {
			hasWildcard = true
			break
		}
	}
	if len(out) == 0 || hasWildcard {
		return []string{"*"}
	}
	if !excludeDefaults {
		for _, d := range []string{"*.ookla.com", "*.speedtest.net", "*.speedtestcustom.com"} {
			dup := false
			for _, e := range out {
				if e == d {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, d)
			}
		}
	}
	return out
}

// originAllowed reports whether the request Origin is reflected into
// Access-Control-Allow-Origin (verified F-23/F-37, and REQUIRED by the
// official web client). The origin's host must match the effective domain
// list: "*.example.org" matches subdomains but NOT the bare domain; ports
// are ignored; matching is case-insensitive; "null" never matches (not a
// parseable URI).
func originAllowed(origin string, domains []string) bool {
	if origin == "" || origin == "null" {
		return false
	}
	for _, d := range domains {
		if d == "*" {
			return true
		}
	}
	m := originSchemeRe.FindStringSubmatch(origin)
	if m == nil {
		return false
	}
	host := strings.ToLower(m[1])
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	} else if colon := strings.LastIndex(host, ":"); colon != -1 && strings.Index(host, ":") == colon {
		host = host[:colon] // strip :port (not an IPv6 literal)
	}
	for _, d := range domains {
		p := strings.ToLower(d)
		if p == "*" {
			return true
		}
		if strings.HasPrefix(p, "*.") {
			if strings.HasSuffix(host, p[1:]) { // ".domain" — subdomain only
				return true
			}
		} else if host == p {
			return true
		}
	}
	return false
}

var originSchemeRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://([^/?#]+)`)

// hostMatches reports whether host (port stripped, lower-cased) matches the
// allowed hosts list: exact match, or single-label wildcard `*.domain`
// covering `foo.domain` (NOT the bare domain — upstream verified semantics).
func hostMatches(host string, allowed []string) bool {
	if h, _, err := splitHostPort(host); err == nil {
		host = h // ignore port when present
	}
	host = strings.ToLower(host)
	for _, a := range allowed {
		aa := strings.ToLower(a)
		if aa == host {
			return true
		}
		if strings.HasPrefix(aa, "*.") {
			suffix := aa[1:] // ".domain"
			if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
				return true
			}
		}
	}
	return false
}

func splitHostPort(hostport string) (string, string, error) {
	// handle [v6]:port and host:port; no port -> error
	if i := strings.LastIndex(hostport, ":"); i > 0 {
		if hostport[0] == '[' {
			if j := strings.Index(hostport, "]"); j >= 0 && i > j {
				return strings.ToLower(hostport[1:j]), hostport[j+2:], nil
			}
		} else if strings.Count(hostport, ":") == 1 {
			return strings.ToLower(hostport[:i]), hostport[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("no port")
}

// New builds the parity HTTP handler implementing the full validation
// chain + endpoint matrix on a raw connection basis.
func New(opts *Options) func(net.Conn) {
	if opts == nil {
		opts = &Options{}
	}
	version := opts.VersionString
	if version == "" {
		version = Version
	}
	domains := effectiveDomains(opts.AllowedDomains, opts.ExcludeDefaultDomains)
	// CSP connect-src reflects the EFFECTIVE domain list (verified F-22);
	// previously the package default (connect-src *) was never replaced —
	// a real parity deviation for any configured allowedDomains.
	setEffectiveCSP(domains, opts.HasCustomCert)
	setHSTS(opts.HasCustomCert, opts.CertNotAfter)
	portsList := joinPorts(opts.Ports)
	certHost := opts.CertPrimaryHost
	if certHost == "" && len(opts.AllowedHosts) > 0 {
		certHost = opts.AllowedHosts[0]
	} else if certHost == "" {
		certHost = "localhost"
	}
	pool := defaultPool()

	return func(c net.Conn) {
		defer c.Close()
		// the native multiplexer may hand us a conn whose first bytes were
		// already buffered by ITS bufio.Reader — accept a pre-buffered
		// reader when provided (native.bufioConn) and otherwise create one.
		var br *bufio.Reader
		if bc, ok := c.(interface {
			net.Conn
			Buffered() *bufio.Reader
		}); ok {
			br = bc.Buffered()
		} else {
			br = bufio.NewReaderSize(c, 64<<10)
		}
		for {
			if !serveOneHTTP(c, br, opts, domains, portsList, certHost, pool, version) {
				return
			}
		}
	}
}

// protoConn rewrites the leading "HTTP/1.1" of the FIRST response write to
// the REQUEST's own HTTP version (V21 differential HEP-26b, 2026-12-15,
// official 2.11.5.2: an HTTP/1.0 request is answered "HTTP/1.0 200 OK" —
// the official echoes the request version in the status line).
type protoConn struct {
	net.Conn
	proto string
	done  bool
}

func (p *protoConn) Write(b []byte) (int, error) {
	if !p.done {
		p.done = true
		if len(b) >= 8 && string(b[:8]) == "HTTP/1.1" && p.proto != "" && p.proto != "HTTP/1.1" {
			rep := make([]byte, len(b))
			copy(rep, b)
			copy(rep, []byte(p.proto))
			if len(p.proto) < 8 {
				// shift the remainder left to keep the byte count
				copy(rep[len(p.proto):], b[8:])
				rep = rep[:len(b)-(8-len(p.proto))]
			}
			return p.Conn.Write(rep)
		}
	}
	return p.Conn.Write(b)
}

// serveOneHTTP processes one request; returns false to end the connection.
func serveOneHTTP(c net.Conn, br *bufio.Reader, opts *Options, domains []string, portsList, certHost string, pool []byte, version string) bool {
	req, err := http.ReadRequest(br)
	if err != nil {
		return false
	}
	// V21 differential HEP-26b: echo the request's HTTP version in the
	// response status line (official parity).
	c = &protoConn{Conn: c, proto: req.Proto}
	remoteHost := connRemoteHost(c)

	// V21 differential (U-02/HEP-31, 2026-12-15, official 2.11.5.2 + 2.11.7):
	// the official enforces a PER-HEADER-VALUE bound of 8192 bytes and answers
	// the minimal `400 Bad Request\r\nConnection: Close\r\n\r\n` (47 B) for
	// any single header value above it — two 5 KB headers pass (F4e), one
	// 8193-byte value does not (F4b). The OoklaServer.http.maxHeadersSize key
	// is INERT in the official binary (F4d: 65536 configured, 16 KB still
	// rejected) — the enforcement limit is the official constant.
	for _, vals := range req.Header {
		for _, v := range vals {
			if len(v) > officialMaxHeaderValueBytes {
				writeBadRequest400(c)
				return false
			}
		}
	}

	// 1. Host check — V21 differential (F-series, 2026-12-15): the official
	// daemon validates the Host header ONLY when a custom certificate pair
	// is loaded (2.11.7 with a real pair: any mismatched Host, including IP
	// hosts, answers 307 to https://<CN>:<port><target> with
	// Connection: Keep-Alive — and a MISSING Host answers the minimal 500).
	// A cert-less daemon (self-signed fallback) serves EVERY Host normally
	// (2.11.5.2 lab: 200 for 127.0.0.1, evil.com and even the missing Host).
	// EXCEPTION — the /swarm/ management namespace: the control plane is
	// authenticated by the mux itself (bearer, fail-closed) and must be
	// reachable from loopback/IP tooling regardless of the speedtest Host
	// allowlist.
	path := normalizedPath(req)
	if opts.HasCustomCert && !strings.HasPrefix(path, "/swarm/") {
		if req.Host == "" {
			// official-with-cert: missing Host header -> minimal 500 (F1d/F9
			// differential; the pre-V21 307-for-missing-Host was wrong).
			writeMinimal500(c)
			return false
		}
		if !hostMatches(req.Host, opts.AllowedHosts) {
			// official-with-cert: 307 Keep-Alive (2.11.7 differential —
			// D-10 closed), and the connection CONTINUES serving (HEP-32:
			// the official answers the pipelined next request too).
			writeRedirect307(c, certHost, localPort(c), reqTarget(req))
			return true
		}
	}
	// 3. User-Agent required (empty value counts as present).
	ua := req.Header.Get("User-Agent")
	if _, ok := req.Header["User-Agent"]; !ok {
		// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14
		// campaign): a WS UPGRADE without a User-Agent is dropped during
		// the handshake (no response at all) — it never reaches the
		// minimal-500 answer that every other no-UA request gets.
		if isWsUpgrade(req, path) {
			return false
		}
		writeMinimal500(c)
		return false
	}
	// 3.5. Optional bad-UA blocklist → 500 WITH Date (different form).
	if opts.UserAgentFilterEnabled && isFilteredUserAgent(strings.TrimSpace(ua)) {
		writeFilteredUA500(c)
		return false
	}
	// 4. Authorization: Bearer <non-JWT-shaped> → minimal 500.
	// EXCEPTION — the /swarm/ management namespace: its bearer token is
	// the control-plane credential (opaque, not a JWT) and is verified by
	// the control mux itself; the speedtest JWT-shape gate must not eat
	// control-plane authentication.
	if authz := req.Header.Get("Authorization"); strings.HasPrefix(authz, "Bearer ") && !strings.HasPrefix(path, "/swarm/") {
		token := strings.TrimSpace(authz[7:])
		if !jwtStructurallyValid(token) {
			writeMinimal500(c)
			return false
		}
	}
	// 5. GET /ws without an upgrade request → silent close.
	if path == "/ws" && req.Header.Get("Upgrade") == "" {
		return false
	}

	// DIRECT EDGE handoff (official web client XHR lanes): the node answers
	// 307 to the worker; the payload then flows client <-> CF edge directly.
	if opts.EdgeHandoffURL != "" {
		method := req.Method
		if method == "GET" && (path == "/download" || strings.HasPrefix(path, "/download?")) {
			writeEdgeRedirect307(c, opts.EdgeHandoffURL+"/__down"+queryOf(req))
			return false
		}
		if method == "POST" && (path == "/upload" || strings.HasPrefix(path, "/upload?")) {
			writeEdgeRedirect307(c, opts.EdgeHandoffURL+"/__up"+queryOf(req))
			return false
		}
	}

	// management namespace: /swarm/v1/* goes to the control mux (isolated
	// from the speedtest surface; auth is enforced inside the mux).
	if strings.HasPrefix(path, "/swarm/") && opts.ControlMux != nil {
		serveControl(c, br, req, opts.ControlMux)
		return false
	}

	// CORS Origin reflection (verified F-23/F-37): appended to every
	// response that carries the security headers (2xx, the 404 and the
	// 400), never to the minimal 500s or the 307.
	cors := corsHeaders(req, domains)
	// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14
	// campaign): every OPTIONS preflight answer acknowledges the
	// requested method and headers BEFORE the reflected Origin block.
	cors = preflightHeaders(req, path) + cors

	method := req.Method
	// Connection mode parity (upstream HttpApi): "Connection: close" (or
	// HTTP/1.0 without keep-alive) -> Close; otherwise Keep-Alive.
	keep := shouldKeepAlive(req)
	kk := ""
	if keep {
		kk = "keep"
	}
	switch {
	case path == "/" && methodAllowed(method):
		respondBytes(c, method, "text/html", []byte(indexBody), kk, cors)
	case (path == "/hi" || path == "/hello") && methodAllowed(method):
		// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14
		// campaign): a PRESENT but non-UUID-shaped ?guid= answers 400
		// Bad Request (Date + Connection: Close, no body — a distinct
		// shape from the minimal 400). nocache is NOT validated and
		// absent params are fine.
		if gvals := req.URL.Query()["guid"]; len(gvals) > 0 && !isUUIDShape(gvals[0]) {
			writeGuid400(c)
			return false
		}
		// /hello is a verified exact alias of /hi (PROTOCOL_CONTRACT).
		respondBytes(c, method, "text/plain; charset=UTF-8", []byte("hello "+version+"\n"), kk, cors)
	case path == "/getip" && methodAllowed(method):
		// Verified 2026-11-27 (production 2.11.5/2.11.7): "<peer-ip>\n" —
		// the XHR twin of the native GETIP command.
		respondBytes(c, method, "text/plain; charset=UTF-8", []byte(remoteHost+"\n"), kk, cors)
	case path == "/capabilities" && methodAllowed(method):
		// Verified 2026-11-27 (production): lowercase "capabilities ...\n".
		respondBytes(c, method, "text/plain; charset=UTF-8", []byte("capabilities SERVER_HOST_AUTH UPLOAD_STATS\n"), kk, cors)
	case path == "/ping" && methodAllowed(method):
		// Verified 2026-11-27 (production): lowercase "pong\n", 5 bytes —
		// NOT the native PING/PONG <epoch-ms> form.
		respondBytes(c, method, "text/plain; charset=UTF-8", []byte("pong\n"), kk, cors)
	case (path == "/latency.txt" || path == "/speedtest/latency.txt") && methodAllowed(method):
		respondBytes(c, method, "text/plain; charset=UTF-8", []byte("test=test\n"), kk, cors)
	case strings.HasSuffix(path, "/crossdomain.xml") && methodAllowed(method):
		respondCrossdomain(c, method, domains, portsList, kk, cors)
	case isImageRequest(path) && methodAllowed(method):
		serveImageFrom(c, method, path, pool, opts.LegacyAssetsDir, cors)
	case path == "/download" && methodAllowed(method):
		// Official web-client XHR download lane (verified 2026-11-27,
		// production 2.11.5): ?size=N -> exactly N bytes,
		// application/octet-stream. The DIRECT EDGE lane above (307 to the
		// worker) takes precedence when configured.
		serveDownloadEndpoint(c, req, method, pool, kk, cors)
	case path == "/upload-stats" && methodAllowed(method):
		// Verified 2026-11-27 (production 2.11.5/2.11.7): 400 Bad Request,
		// empty body — the web client measures uploads via the WebSocket
		// UPLOAD_STATS command instead.
		writeUploadStats400(c, cors)
		return false
	case isUploadRequest(path):
		keepAfter := serveUpload(c, req, method, opts.SlowUploadResponseMs, kk, cors, opts.UploadSessions)
		// upload replies: the full-body path honors keep-alive (verified);
		// the slow-upload early answer always closes (replyUpload rationale).
		return keepAfter
	case isWsUpgrade(req, path):
		serveWSUpgrade(c, req, remoteHost, version)
	default:
		// V21 differential (2026-12-15, official 2.11.5.2): a 404 answering a
		// HEAD request keeps the connection alive; other methods close.
		if method == "HEAD" {
			writeParity404Keep(c, cors)
			return true
		}
		writeParity404(c, cors)
		return false
	}
	// keep-alive: honor unless 404 (already closed above)
	return keep
}

func methodAllowed(m string) bool {
	return m == "GET" || m == "HEAD" || m == "OPTIONS"
}

func queryOf(req *http.Request) string {
	if req.URL.RawQuery != "" {
		return "?" + req.URL.RawQuery
	}
	return ""
}

func edgeHost(base string) string {
	u := strings.TrimPrefix(strings.TrimSuffix(base, "/"), "https://")
	u = strings.TrimPrefix(u, "http://")
	return u
}

func isUploadRequest(path string) bool {
	return strings.HasSuffix(path, "/upload.php") || strings.HasSuffix(path, "/upload")
}

func isImageRequest(path string) bool {
	return imageRe.MatchString(path)
}

var imageRe = regexp.MustCompile(`random(\d+)x(\d+)\.jpg$`)

func isWsUpgrade(req *http.Request, path string) bool {
	return path == "/ws" && req.Header.Get("Upgrade") != ""
}

// UploadAttributer attributes upload body bytes to a run GUID (implemented
// by native.UploadSessionRegistry; feeds the UPLOAD_STATS {"b"} counter).
type UploadAttributer interface {
	AddUploadBytes(guid string, n int64)
}

const indexBody = "<html><head><title>OoklaServer</title></head><body><h1>OoklaServer</h1><p>It worked!<br /></p></body></html>\n"
