package httpapi

// download_attrib_test.go — V63 regression for the web XHR download
// attribution lane. Live finding 2026-12-31 (official web session pinned to
// 75239, result 20084867851): the engine tags every GET /download request
// with ?guid=<session-uuid> (exactly like the upload lane), but the lane
// served ~628 MB with ZERO server-side per-session attribution while the
// upload lane was fully attributed. These tests pin the closed gap:
// attributed bytes == actually served bytes; missing/malformed guid never
// alters the response or the registries.

import (
	"strings"
	"sync"
	"testing"
)

type fakeDownloadRegistry struct {
	mu   sync.Mutex
	byID map[string]int64
}

func (f *fakeDownloadRegistry) AddBytes(guid string, n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.byID == nil {
		f.byID = map[string]int64{}
	}
	f.byID[guid] += n
}

func (f *fakeDownloadRegistry) get(guid string) int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.byID[guid]
}

const v63TestGUID = "B0792CA3-DAE2-4286-B766-66403959BA29"

func TestDownloadAttributionByGuid(t *testing.T) {
	reg := &fakeDownloadRegistry{}
	opts := baseOpts()
	opts.DownloadSessions = reg
	// Three requests, the live session's shape (sizes kept small: the
	// roundtrip helper buffers responses in memory).
	for _, size := range []string{"4096", "1024", "65536"} {
		res := get(t, opts, "GET /download?nocache=x&size="+size+"&guid="+v63TestGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
		if !strings.Contains(res, "200 OK") {
			t.Fatalf("guid-tagged download must serve 200 (additive observability, never a response change): %.160q", res)
		}
	}
	if got := reg.get(v63TestGUID); got != 4096+1024+65536 {
		t.Fatalf("attributed %d bytes, want %d", got, 4096+1024+65536)
	}
}

func TestDownloadAttributionRequiresValidGuid(t *testing.T) {
	reg := &fakeDownloadRegistry{}
	opts := baseOpts()
	opts.DownloadSessions = reg
	// No guid: served, never attributed.
	res := get(t, opts, "GET /download?size=1024 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200 OK") || !strings.Contains(res, "Content-Length: 1024") {
		t.Fatalf("no-guid download response changed: %.160q", res)
	}
	// Malformed guid: the response stays the plain 200 (the guid-400 parity
	// shape is UPLOAD-family-specific per the V24 differential) and nothing
	// is attributed.
	res = get(t, opts, "GET /download?size=1024&guid=not-a-uuid HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200 OK") {
		t.Fatalf("bad-guid download must still serve 200: %.160q", res)
	}
	if got := reg.get("not-a-uuid"); got != 0 {
		t.Fatalf("malformed guid must never be attributed, got %d", got)
	}
	// Nil registry: the lane stays fully functional.
	bare := baseOpts()
	if res := get(t, bare, "GET /download?size=512&guid="+v63TestGUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"); !strings.Contains(res, "Content-Length: 512") {
		t.Fatalf("nil-registry download response changed: %.160q", res)
	}
}
