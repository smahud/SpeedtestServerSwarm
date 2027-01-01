// Package httpapi implements the HTTP surface parity of the upstream
// OoklaServer 2.11.5.2 daemon, byte-for-byte where verified: the request
// validation chain (missing User-Agent → minimal 500; optional 11-pattern
// bad-UA blocklist → 500 with Date; non-JWT Bearer token → minimal 500),
// the endpoint matrix (/, /hi, /latency.txt, crossdomain.xml, random{N}x{N}.jpg,
// upload.php POST-only, OPTIONS/HEAD semantics, 404 close), and the
// allowedDomains effective list (CSP connect-src, crossdomain.xml, CORS
// Origin reflection). Served on the same ports as NetGauge via the
// multiplexer. See validation/PROTOCOL_CONTRACT.md §4 in the pinned
// upstream reference for the observed facts.
//
// REVERIFIED DIFFERENTIAL (2026-12-16, pinned reference 2.11.5.2 f19e5ed2,
// HEP-18): the pinned daemon serves EVERY Host header — missing Host,
// mismatched DNS, IP literals, SNI mismatches, all 200 OK over both plain
// HTTP and TLS, in BOTH cert-less and cert-bearing modes. NO Host
// validation runs here; the former cert-gated 307 / missing-Host-500 lane
// was live 2.11.7 production behavior (version-qualified deviation).
package httpapi

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// Version mirrors the native daemon version string.
var Version = "2.11 (2.11.5) 2026-06-04.1737.7d0993d"

// Options carries the parity-relevant configuration for the HTTP surface.
type Options struct {
	// VersionString reported by /hi (defaults to Version).
	VersionString string
	// HTTPIdleSeconds (V49-N3, anti-slowloris): bounds the time waiting for
	// each request HEAD on a keep-alive connection (and the first request
	// after the multiplexer handed the conn over). 0 -> 30. Cleared as soon
	// as the head is parsed — request bodies (the upload lane) are NOT
	// bounded by this.
	HTTPIdleSeconds int
	// AllowedDomains is OoklaServer.allowedDomains (nil/empty -> ["*"]).
	AllowedDomains []string
	// ExcludeDefaultDomains is OoklaServer.excludeDefaultDomains.
	ExcludeDefaultDomains bool
	// UserAgentFilterEnabled is OoklaServer.userAgentFilterEnabled (F-26,
	// default false — official template ships the key commented).
	UserAgentFilterEnabled bool
	// Ports is the served TCP port list (crossdomain.xml to-ports).
	Ports []int
	// AllowedHosts: certificate SAN-style host list. RETAINED for
	// configuration/observability only — the pinned reference 2.11.5.2
	// serves every Host (HEP-18 REVERIFIED 2026-12-16), so no entry here
	// gates serving anymore.
	AllowedHosts []string
	// SlowUploadResponseMs: early-answer window for slow POST uploads
	// (0 = strict full-body parity). See upstream HttpApi.ts rationale.
	SlowUploadResponseMs int
	// MaxHeadersSize carries the parsed OoklaServer.http.maxHeadersSize
	// value (documentation/observability only). V21 differential F4d: the
	// key is INERT in the official binary — the enforced bound is the fixed
	// official per-header-value constant (see officialMaxHeaderValueBytes).
	MaxHeadersSize int
	// HasCustomCert marks that a custom TLS pair is loaded. It gates the
	// CERT-BEARING surface deltas only (HSTS max-age derivation and the
	// CSP upgrade-insecure-requests suffix). REVERIFIED 2026-12-16 (HEP-18,
	// pinned 2.11.5.2): it does NOT gate Host validation — the pinned
	// reference serves every Host even with a custom pair loaded.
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
	// DownloadSessions (optional, V63): attributes GET /download bytes
	// tagged "?guid=<uuid>" to the native per-run-GUID DOWNLOAD registry.
	// The official web engine tags every XHR download request with the
	// session GUID (verified live 2026-12-31: GET /download?nocache=…&
	// size=N&guid=<session-uuid>), exactly like the upload lane — but the
	// reference daemon keeps no per-session server accounting, so this is
	// PURELY additive product observability (the reply bytes, status and
	// timing are unchanged; a missing or malformed guid never alters the
	// response — the guid-400 parity shape is upload-family-specific per
	// the V24 differential). nil disables attribution.
	DownloadSessions DownloadAttributer
	// ControlMux serves the isolated /swarm/v1 management namespace
	// (http.ServeMux from internal/control). Nil disables the namespace.
	ControlMux *http.ServeMux
	// WebEvent (optional, nil by default) records the payload of every
	// GET /download and POST upload under the session UUID the official
	// web client already sends as ?guid= — see webevent.go. Nil keeps the
	// lane exactly as before: same bytes on the wire, no metrics lines.
	WebEvent WebEventFunc
	// DelegatedSession (optional, nil by default) reports whether another
	// swarm member handed this session UUID over to this node. Only then
	// is "Origin: null" (what a browser sends after a cross-origin
	// redirect) reflected, and only on the payload paths. Nil keeps the
	// official behavior: a null Origin is never reflected.
	DelegatedSession func(guid string) bool
	// SessionActivity (V68, optional, nil by default) receives the
	// session GUID of every measurement/control request (?guid=) — fired
	// POST-VALIDATION (V70 Phase 3 / F70-03: a request rejected by a
	// UA/Bearer/guid gate never counts) — so the daemon's
	// measurement-session registry reflects live web sessions, not only
	// completed transfers. Nil keeps the lane unchanged.
	SessionActivity func(guid, activity string)
	// SessionPayload (V70 Phase 3 / F70-02, optional, nil by default)
	// brackets every ACTUAL HTTP-lane payload transfer as one exact
	// in-flight payload connection. V70-3D (defect D1): the begin side
	// now RETURNS the end bracket — an idempotent closer bound to the
	// exact registry entry the begin admitted (the daemon wires it to
	// MeasurementSessions.PayloadBegin(...).End) — so the HTTP bridge
	// follows the same identity and exactly-once principles as the
	// native lanes' per-connection handles: a refused admission yields an
	// inert closer that never decrements another connection's slot, a
	// duplicate close is a no-op, and a stale generation (the entry was
	// collected and a NEW entry now owns the UUID) never closes the new
	// entry. The closer MUST be called when the transfer completes or is
	// interrupted (more than once is safe).
	SessionPayload func(guid, activity string) (end func())
	// HTTPPayloadSeconds (V70-3D defect D2): bounds each payload-transfer
	// read/write op (upload body drains, download body writes, the
	// slow-upload background drain) by an INACTIVITY deadline with the
	// same semantics as the native lanes' MaxConnectionSeconds (per-op
	// bound, refreshed on progress): a long transfer is never cut while
	// it makes progress; a peer that stops reading (or writing) for this
	// long is provably dead to the transfer, so its end bracket fires
	// from the handler's own error path — not from a TTL guess. 0 -> 3600
	// (the native lane default). This closes the V70-3C hole where the
	// HTTP lane's transfer lifetime was unbounded, which made the 24 h
	// lost-release proof an assumption instead of a bound.
	HTTPPayloadSeconds int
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
			// V49-N3: bound the wait for the next request head on this
			// keep-alive connection — previously a client could hold the
			// socket (and its native-lane admission slot) open forever
			// between requests. Cleared immediately after the head is
			// parsed so streaming upload bodies stay unbounded by it.
			idle := opts.HTTPIdleSeconds
			if idle <= 0 {
				idle = 30
			}
			_ = c.SetReadDeadline(time.Now().Add(time.Duration(idle) * time.Second))
			if !serveOneHTTP(c, br, opts, domains, portsList, pool, version) {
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
func serveOneHTTP(c net.Conn, br *bufio.Reader, opts *Options, domains []string, portsList string, pool []byte, version string) bool {
	req, err := http.ReadRequest(br)
	if err != nil {
		return false
	}
	// V49-N3: request head parsed — clear the idle deadline before any
	// body streaming (the upload lane manages its own holds).
	_ = c.SetReadDeadline(time.Time{})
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

	// 1. Host check — REVERIFIED DIFFERENTIAL (2026-12-16, pinned reference
	// 2.11.5.2 f19e5ed2, custom cert pair loaded and verified): the pinned
	// daemon serves EVERY Host header — missing Host, mismatched DNS, IP
	// literals and SNI mismatches all answered 200 OK over both plain HTTP
	// and TLS, in BOTH cert-less and cert-bearing modes. The former
	// 307/missing-Host-500 behavior was a 2.11.7 production observation
	// (version-qualified), not the pinned reference; per the V20 parity
	// mandate the pinned binary is authoritative, so NO Host validation
	// runs here. REGISTERED DEVIATION vs 2.11.7 — revisit if the operator
	// re-pins a >=2.11.7 reference or Host Tester (U-15) evidence requires.
	path := normalizedPath(req)
	// V70 Phase 3 (F70-03): session activity is recorded ONLY after the
	// request's validation passed — a request rejected by the no-UA 500,
	// the bad-UA 500, the Bearer-shape 500, the WS-without-upgrade close or
	// a guid/size gate never counts as session activity, and it never
	// grows the registry (see internal/native/sessions.go). The per-request
	// touch points moved to the endpoint handlers below, past their own
	// gates; payload endpoints additionally bracket the ACTUAL transfer as
	// an exact in-flight payload connection (Options.SessionPayload).
	activity := func(kind string) {
		if opts.SessionActivity != nil {
			if g := req.URL.Query().Get("guid"); g != "" {
				opts.SessionActivity(g, kind)
			}
		}
	}
	// payload returns the begin/end bracket for one HTTP-lane payload
	// transfer (direction kind); begin fires post-validation at the start
	// of the actual body/payload transfer, end when it completes or is
	// interrupted. V70-3D (defect D1): the begin call now hands back the
	// registry's own identity-safe end closer (Options.SessionPayload), so
	// the bracket references the exact entry generation it admitted — a
	// duplicate end delivery is a no-op inside the closer itself, and an
	// end for a refused admission (or a replaced generation) can never
	// consume another request's in-flight slot for the same guid.
	payload := func(kind string) func(begin bool) {
		var end func()
		return func(begin bool) {
			if begin {
				activity(kind) // admitted payload request: direction-honest touch
				if opts.SessionPayload != nil {
					if g := req.URL.Query().Get("guid"); g != "" {
						end = opts.SessionPayload(g, kind)
					}
				}
				return
			}
			if end != nil {
				end() // idempotent closer: duplicate delivery is a no-op
			}
		}
	}
	// progress returns a throttled activity touch for long transfers
	// (V70-3D defect D2): each successful payload chunk refreshes the
	// session entry's direction activity (at most ~1/s), so an entry with
	// an in-flight payload connection that is ACTUALLY moving keeps fresh
	// timestamps for the GC/lost-release age rules — a flowing transfer is
	// never reconciled as lost, and a lost release is only ever
	// reconciled when nothing moved for the full 24 h.
	progress := func(kind string) func() {
		guid := req.URL.Query().Get("guid")
		if opts.SessionActivity == nil || guid == "" {
			return func() {}
		}
		var last atomic.Int64
		return func() {
			now := time.Now().UnixNano()
			prev := last.Load()
			if now-prev < int64(time.Second) {
				return // throttled: one touch per second is plenty for age rules
			}
			if last.CompareAndSwap(prev, now) {
				opts.SessionActivity(guid, kind)
			}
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

	// management namespace: /swarm/v1/* goes to the control mux (isolated
	// from the speedtest surface; auth is enforced inside the mux).
	if strings.HasPrefix(path, "/swarm/") && opts.ControlMux != nil {
		serveControl(c, br, req, opts.ControlMux)
		return false
	}

	// CORS Origin reflection (verified F-23/F-37): appended to every
	// response that carries the security headers (2xx, the 404 and the
	// 400), never to the minimal 500s (the 307 lane is gone — HEP-18).
	cors := corsHeaders(req, domains)
	if cors == "" {
		cors = delegatedCORS(req, path, opts.DelegatedSession)
	}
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
		// F70-03: control activity only now — past the guid gate.
		activity("control")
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
		activity("control") // F70-03: post-admission control touch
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
		// application/octet-stream. The DIRECT EDGE 307 handoff lane was
		// REMOVED (F01 zero-relay mandate) — this endpoint always serves
		// locally.
		t0 := time.Now()
		// F70-02/F70-03: the ACTUAL payload transfer is bracketed as one
		// exact in-flight DL connection — begin fires inside
		// serveDownloadEndpoint after the size gate, on validation-passed
		// GET requests only.
		sent, size := serveDownloadEndpoint(c, req, method, pool, kk, cors, opts.DownloadSessions, payload("download"), progress("download"), opts.httpPayloadDeadline())
		if method == "GET" {
			opts.webPayload(c, req, webDownload, sent, size, t0)
		}
	case path == "/upload-stats" && methodAllowed(method):
		// Verified 2026-11-27 (production 2.11.5/2.11.7): 400 Bad Request,
		// empty body — the web client measures uploads via the WebSocket
		// UPLOAD_STATS command instead.
		activity("control") // F70-03: control-only touch post-admission
		writeUploadStats400(c, cors)
		return false
	case isUploadRequest(path):
		t0 := time.Now()
		// F70-02/F70-03: serveUpload fires the bracket after its guid gate
		// (begin) and at each body end (completion/interruption).
		keepAfter := serveUpload(c, req, method, opts.SlowUploadResponseMs, kk, cors, opts.UploadSessions, payload("upload"), progress("upload"), opts.httpPayloadDeadline(), func(received int64) {
			opts.webPayload(c, req, webUpload, received, req.ContentLength, t0)
		})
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

// httpPayloadDeadline returns the per-op inactivity bound for HTTP payload
// transfers (V70-3D defect D2); 0 -> 3600 s, mirroring the native lanes'
// MaxConnectionSeconds default so the HTTP lane's transfer lifetime is
// bounded by the same class of per-op proof. Refreshed on progress by the
// deadlineReader / per-write setters in respond.go.
func (o *Options) httpPayloadDeadline() time.Duration {
	if o == nil || o.HTTPPayloadSeconds <= 0 {
		return 3600 * time.Second
	}
	return time.Duration(o.HTTPPayloadSeconds) * time.Second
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

// DownloadAttributer attributes served download bytes to a run GUID
// (implemented by native.UploadSessionRegistry.AddBytes — the same registry
// the NetGauge TCP lane and the WS lane feed; V63 closes the last blind
// lane, the web XHR GET /download path).
type DownloadAttributer interface {
	AddBytes(guid string, n int64)
}

const indexBody = "<html><head><title>OoklaServer</title></head><body><h1>OoklaServer</h1><p>It worked!<br /></p></body></html>\n"
