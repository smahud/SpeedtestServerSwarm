package httpapi

// webevent.go — payload accounting and session delegation for the web lane.
//
// WHY THIS EXISTS. internal/sessioneval credits a node only through dl_done /
// ul_done events that carry the session UUID. internal/native emits them for
// the TCP and WebSocket lanes. GET /download and POST /upload, the two
// requests the official speedtest.net client measures with, emitted nothing,
// so a complete web session was judged "sessions=0, NOT_VERIFIED" (evidence:
// report/evidence/g3-web-handoff-2026-12-31, run w0_single_base).
//
// STATUS. Both hooks are nil by default and cmd/speedtestserver does not set
// them: merging this file changes no response byte and no metrics line.
// Wiring them is slice S1/S3 of docs/architecture/web-handoff-307.md.

import (
	"net"
	"net/http"
	"strconv"
	"time"
)

// WebEventFunc receives one record per web-lane payload request. The event
// names and the ip/port/uuid/bytes/requested/elapsed_ms fields are those of
// the TCP lane (internal/native), so the evaluator reads both the same way.
// "lane":"http" tells them apart.
type WebEventFunc func(event string, fields map[string]any)

type webDirection struct{ done, interrupted string }

var (
	webDownload = webDirection{done: "dl_done", interrupted: "dl_interrupted"}
	webUpload   = webDirection{done: "ul_done", interrupted: "ul_interrupted"}
)

// webPayload reports the payload bytes THIS node moved for one request.
// Bytes of a transfer the client cut short are reported as interrupted, never
// rounded up to the requested size.
func (o *Options) webPayload(c net.Conn, req *http.Request, dir webDirection, moved, size int64, t0 time.Time) {
	if o.WebEvent == nil || (moved == 0 && size <= 0) {
		return
	}
	port := 0
	if _, p, err := net.SplitHostPort(c.RemoteAddr().String()); err == nil {
		port, _ = strconv.Atoi(p)
	}
	ev := map[string]any{
		"ip": connRemoteHost(c), "port": port, "uuid": webSession(req), "lane": "http",
		"bytes": moved, "requested": size,
		"elapsed_ms": time.Since(t0).Milliseconds(),
	}
	if size >= 0 && moved >= size {
		o.WebEvent(dir.done, ev)
		return
	}
	ev["error"] = true
	o.WebEvent(dir.interrupted, ev)
}

// webSession returns the session UUID of a request, or "" when the client
// sent none. An empty UUID is reported as it is: the evaluator treats
// unattributed payload as an integrity problem (R7), never as zero.
func webSession(req *http.Request) string {
	if guid := req.URL.Query().Get("guid"); isUUIDShape(guid) {
		return guid
	}
	return ""
}

// delegatedCORS reflects "Origin: null" for a session that another member
// handed over to this node. A browser that follows a cross-origin redirect
// sends a null Origin; without this answer it discards the measurement. The
// scope is narrow on purpose: payload paths only, delegated sessions only.
func delegatedCORS(req *http.Request, path string, delegated func(guid string) bool) string {
	if delegated == nil || req.Header.Get("Origin") != "null" {
		return ""
	}
	if path != "/download" && !isUploadRequest(path) {
		return ""
	}
	if guid := webSession(req); guid == "" || !delegated(guid) {
		return ""
	}
	return "Access-Control-Allow-Origin: null\r\nVary: Origin\r\n"
}
