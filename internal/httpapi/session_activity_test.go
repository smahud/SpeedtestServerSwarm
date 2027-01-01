package httpapi

// session_activity_test.go — V70 Phase 3 (F70-02/F70-03): session activity
// and the exact payload-connection bracket fire only AFTER the request's
// validation passed. A request rejected by the no-UA 500, the bad-UA 500,
// the Bearer-shape 500 or a guid/size gate never counts, and the ACTUAL
// payload transfer is bracketed as one in-flight connection.

import (
	"strings"
	"sync"
	"testing"
)

type activityRecorder struct {
	mu        sync.Mutex
	activity  []string // "kind:guid"
	payload   []string // "kind:guid:begin|end"
	uaBlocked bool
}

func (r *activityRecorder) onActivity(guid, kind string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.activity = append(r.activity, kind+":"+guid)
}

// onPayload records the begin side of the V70-3D bracket API and returns
// the end closer the lane must invoke (identity-safe by construction in the
// product wiring; the recorder keeps its own log for assertions).
func (r *activityRecorder) onPayload(guid, kind string) func() {
	r.mu.Lock()
	r.payload = append(r.payload, kind+":"+guid+":begin")
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		r.payload = append(r.payload, kind+":"+guid+":end")
		r.mu.Unlock()
	}
}

// snapshot copies both logs under the mutex: the hooks run on the SERVING
// goroutine while assertions run on the test goroutine (race-safe reads).
func (r *activityRecorder) snapshot() (activity, payload []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.activity...), append([]string(nil), r.payload...)
}

func activityOpts() (*Options, *activityRecorder) {
	r := &activityRecorder{}
	o := baseOpts()
	o.SessionActivity = r.onActivity
	o.SessionPayload = r.onPayload
	return o, r
}

// F70-03: requests rejected by validation never record session activity.
func TestSessionActivityOnlyAfterValidation(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"

	// no User-Agent at all -> minimal 500, never counted
	o, r := activityOpts()
	res := roundtrip(t, o, "GET /download?size=100&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "500") {
		t.Fatalf("no-UA request must be rejected, got %q", firstLine(res))
	}
	if a, p := r.snapshot(); len(a) != 0 || len(p) != 0 {
		t.Fatalf("rejected request must not record activity, got %v / %v", a, p)
	}

	// non-JWT-shaped Bearer -> minimal 500, never counted
	o, r = activityOpts()
	res = roundtrip(t, o, "GET /ping?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nAuthorization: Bearer not-a-jwt\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "500") {
		t.Fatalf("bad Bearer request must be rejected, got %q", firstLine(res))
	}
	if a, p := r.snapshot(); len(a) != 0 || len(p) != 0 {
		t.Fatalf("rejected request must not record activity, got %v / %v", a, p)
	}

	// malformed guid on /hi -> guid-400 BEFORE any control touch
	o, r = activityOpts()
	res = roundtrip(t, o, "GET /hi?guid=not-a-uuid HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "400") {
		t.Fatalf("non-UUID guid must be rejected, got %q", firstLine(res))
	}
	if a, _ := r.snapshot(); len(a) != 0 {
		t.Fatalf("guid-400 must not record activity, got %v", a)
	}

	// malformed guid on the upload family -> guid-400 before payload
	o, r = activityOpts()
	res = roundtrip(t, o, "POST /upload?guid=not-a-uuid HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 4\r\nConnection: close\r\n\r\nabcd")
	if !strings.Contains(res, "400") {
		t.Fatalf("upload with bad guid must be rejected, got %q", firstLine(res))
	}
	if a, p := r.snapshot(); len(a) != 0 || len(p) != 0 {
		t.Fatalf("rejected upload must not record activity/payload, got %v / %v", a, p)
	}

	// VALID control request records exactly one control touch
	o, r = activityOpts()
	roundtrip(t, o, "GET /ping?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if a, p := r.snapshot(); len(a) != 1 || a[0] != "control:"+guid {
		t.Fatalf("valid /ping must record one control touch, got %v", a)
	} else if len(p) != 0 {
		t.Fatalf("control requests never bracket payload, got %v", p)
	}

	// valid /hi with a GOOD guid: control touch AFTER the guid gate
	o, r = activityOpts()
	roundtrip(t, o, "GET /hi?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if a, _ := r.snapshot(); len(a) != 1 || a[0] != "control:"+guid {
		t.Fatalf("valid /hi must record one control touch, got %v", a)
	}
}

// F70-02: the actual /download payload is bracketed as one exact
// in-flight connection (begin before the first payload byte, end at
// completion); non-payload variants never bracket.
func TestSessionPayloadBracketDownload(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"

	o, r := activityOpts()
	res := roundtrip(t, o, "GET /download?size=2048&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200") {
		t.Fatalf("valid download must succeed, got %q", firstLine(res))
	}
	want := []string{"download:" + guid + ":begin", "download:" + guid + ":end"}
	_, got := r.snapshot()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("download bracket, got %v want %v", got, want)
	}
	// V70-3D D2: a moving transfer also refreshes direction activity
	// (throttled per-chunk progress), so ≥1 activity touch is expected —
	// every touch must be the post-validation kind:guid.
	a, _ := r.snapshot()
	if len(a) < 1 || a[0] != "download:"+guid {
		t.Fatalf("post-validation activity touches, got %v", a)
	}
	for _, act := range a {
		if act != "download:"+guid {
			t.Fatalf("unexpected activity record %q (want only download:%s)", act, guid)
		}
	}

	// size=0 (no payload moved): no bracket, no activity
	o, r = activityOpts()
	roundtrip(t, o, "GET /download?size=0&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if p, a := r.snapshot(); len(p) != 0 || len(a) != 0 {
		t.Fatalf("zero-size download moves no payload: %v / %v", p, a)
	}

	// HEAD /download: no payload, no activity
	o, r = activityOpts()
	roundtrip(t, o, "HEAD /download?size=2048&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if p, a := r.snapshot(); len(p) != 0 || len(a) != 0 {
		t.Fatalf("HEAD moves no payload: %v / %v", p, a)
	}

	// above the size cap: minimal 500 BEFORE the bracket
	o, r = activityOpts()
	roundtrip(t, o, "GET /download?size=99999999999999999&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if p, a := r.snapshot(); len(p) != 0 || len(a) != 0 {
		t.Fatalf("rejected size must not bracket payload: %v / %v", p, a)
	}
}

// F70-02: the actual POST /upload body is bracketed as one exact
// in-flight connection; the guid-400 rejection never brackets.
func TestSessionPayloadBracketUpload(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"

	o, r := activityOpts()
	res := roundtrip(t, o, "POST /upload?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 512\r\nConnection: close\r\n\r\n"+strings.Repeat("u", 512))
	if !strings.Contains(res, "200") {
		t.Fatalf("valid upload must succeed, got %q", firstLine(res))
	}
	want := []string{"upload:" + guid + ":begin", "upload:" + guid + ":end"}
	_, got := r.snapshot()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("upload bracket, got %v want %v", got, want)
	}
	// V70-3D D2: a moving transfer also refreshes direction activity
	// (throttled per-chunk progress), so ≥1 activity touch is expected —
	// but every touch must be the post-validation kind:guid (a rejected
	// request would have recorded nothing at all, asserted below).
	a, _ := r.snapshot()
	if len(a) < 1 || a[0] != "upload:"+guid {
		t.Fatalf("post-validation activity touches, got %v", a)
	}
	for _, act := range a {
		if act != "upload:"+guid {
			t.Fatalf("unexpected activity record %q (want only upload:%s)", act, guid)
		}
	}

	// OPTIONS upload preflight: no body, no bracket, no activity
	o, r = activityOpts()
	roundtrip(t, o, "OPTIONS /upload?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if p, a := r.snapshot(); len(p) != 0 || len(a) != 0 {
		t.Fatalf("preflight moves no payload: %v / %v", p, a)
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i > 0 {
		return s[:i]
	}
	return s
}
