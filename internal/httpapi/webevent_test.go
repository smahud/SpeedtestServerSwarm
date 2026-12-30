package httpapi

// Web-lane payload accounting and session delegation (webevent.go). Each test
// states the property the G3 evaluator or the official browser depends on.

import (
	"bufio"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

const webGUID = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"

type webRecorder struct {
	mu  sync.Mutex
	got []map[string]any
}

func (r *webRecorder) event(kind string, f map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f["event"] = kind
	r.got = append(r.got, f)
}

// wait returns the recorded events once n arrived (they are emitted after the
// last byte moved, so the client can be a moment ahead).
func (r *webRecorder) wait(t *testing.T, n int) []map[string]any {
	t.Helper()
	for i := 0; i < 300; i++ {
		r.mu.Lock()
		if len(r.got) >= n {
			out := append([]map[string]any(nil), r.got...)
			r.mu.Unlock()
			return out
		}
		r.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("want %d web events, got %v", n, r.got)
	return nil
}

func webOpts(r *webRecorder) *Options {
	o := baseOpts()
	if r != nil {
		o.WebEvent = r.event
	}
	return o
}

func wantWebEvent(t *testing.T, ev map[string]any, kind, uuid string, bytes, requested int64) {
	t.Helper()
	if ev["event"] != kind || ev["uuid"] != uuid || ev["bytes"] != bytes || ev["requested"] != requested || ev["lane"] != "http" {
		t.Fatalf("want %s uuid=%q bytes=%d requested=%d lane=http, got %v", kind, uuid, bytes, requested, ev)
	}
	if ev["ip"] != "127.0.0.1" || ev["port"] == 0 {
		t.Fatalf("event must carry the client endpoint, got ip=%v port=%v", ev["ip"], ev["port"])
	}
}

func TestWebEventCountsPayloadNotHeaders(t *testing.T) {
	r := &webRecorder{}
	res := roundtrip(t, webOpts(r), "GET /download?size=5000&guid="+webGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if body := stripHeaders(res); len(body) != 5000 {
		t.Fatalf("client must receive 5000 payload bytes, got %d", len(body))
	}
	wantWebEvent(t, r.wait(t, 1)[0], "dl_done", webGUID, 5000, 5000)

	r = &webRecorder{}
	roundtrip(t, webOpts(r), "POST /upload?guid="+webGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 1234\r\nConnection: close\r\n\r\n"+strings.Repeat("u", 1234))
	wantWebEvent(t, r.wait(t, 1)[0], "ul_done", webGUID, 1234, 1234)
}

// A transfer the client cut short must never be rounded up to the requested
// size: the evaluator credits a host only for completed payload.
func TestWebEventInterruptedReportsRealBytes(t *testing.T) {
	r := &webRecorder{}
	const size = 64 << 20
	c := serveConn(t, webOpts(r))
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "GET /download?size=67108864&guid="+webGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\n\r\n")
	if _, err := io.ReadFull(c, make([]byte, 256<<10)); err != nil {
		t.Fatal(err)
	}
	c.Close()
	ev := r.wait(t, 1)[0]
	if n := ev["bytes"].(int64); ev["event"] != "dl_interrupted" || n <= 0 || n >= size || ev["error"] != true {
		t.Fatalf("want dl_interrupted with 0 < bytes < %d, got %v", size, ev)
	}

	r = &webRecorder{}
	c = serveConn(t, webOpts(r))
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "POST /upload?guid="+webGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 100000\r\n\r\n"+strings.Repeat("u", 40000))
	c.Close()
	wantWebEvent(t, r.wait(t, 1)[0], "ul_interrupted", webGUID, 40000, 100000)
}

// The slow-upload early answer replies with the DECLARED length before the
// body arrived. The event must still carry what this node received.
func TestWebEventSlowUploadCountsReceivedBytes(t *testing.T) {
	r := &webRecorder{}
	o := webOpts(r)
	o.SlowUploadResponseMs = 50
	c := serveConn(t, o)
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "POST /upload?guid="+webGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 100000\r\n\r\n"+strings.Repeat("u", 30000))
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(resp.Body); string(b) != "size=100000\n" {
		t.Fatalf("early answer must be unchanged, got %q", b)
	}
	c.Close()
	wantWebEvent(t, r.wait(t, 1)[0], "ul_interrupted", webGUID, 30000, 100000)
}

// Payload without a session stays visible as unattributed (evaluator rule R7).
func TestWebEventWithoutGuidIsUnattributed(t *testing.T) {
	r := &webRecorder{}
	roundtrip(t, webOpts(r), "GET /download?size=100 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	wantWebEvent(t, r.wait(t, 1)[0], "dl_done", "", 100, 100)
}

// HEAD, OPTIONS and control requests move no payload and must not be counted.
func TestWebEventIgnoresNonPayloadRequests(t *testing.T) {
	r := &webRecorder{}
	for _, raw := range []string{
		"HEAD /download?size=5000&guid=" + webGUID,
		"OPTIONS /download?size=5000&guid=" + webGUID,
		"OPTIONS /upload?guid=" + webGUID,
		"GET /hello?guid=" + webGUID,
		"GET /download?size=0&guid=" + webGUID,
	} {
		roundtrip(t, webOpts(r), raw+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.got) != 0 {
		t.Fatalf("no payload moved, got events %v", r.got)
	}
}

// A browser that follows a cross-origin 307 sends "Origin: null". The answer
// is reflected for delegated sessions on the payload paths, and nowhere else.
func TestNullOriginOnlyForDelegatedSessions(t *testing.T) {
	const allow = "\r\nAccess-Control-Allow-Origin: null\r\nVary: Origin\r\n"
	other := "11111111-2222-3333-4444-555555555555"
	delegated := func(guid string) bool { return guid == webGUID }
	cases := []struct {
		name, target string
		hook         func(string) bool
		want         bool
	}{
		{"default: never", "GET /download?size=1&guid=" + webGUID, nil, false},
		{"delegated download", "GET /download?size=1&guid=" + webGUID, delegated, true},
		{"delegated upload preflight", "OPTIONS /upload?guid=" + webGUID, delegated, true},
		{"another session", "GET /download?size=1&guid=" + other, delegated, false},
		{"no session", "GET /download?size=1", delegated, false},
		{"control path", "GET /hello?guid=" + webGUID, delegated, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := baseOpts()
			o.DelegatedSession = tc.hook
			res := roundtrip(t, o, tc.target+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: null\r\nConnection: close\r\n\r\n")
			if !strings.HasPrefix(res, "HTTP/1.1 200 OK") || strings.Contains(res, allow) != tc.want {
				t.Fatalf("null Origin reflected=%v, want %v; got %q", !tc.want, tc.want, res[:min(len(res), 420)])
			}
		})
	}
}
