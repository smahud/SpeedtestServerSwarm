package httpapi

// sessions_v70pc_test.go — V70 Phase 3 CORRECTIVE (audit defect A on the
// HTTP lane + duplicate-close at the bracket):
//
//   - the payload bracket END fires BEFORE the lane's done event
//     (webevent's dl_done / ul_done — the completion record): the
//     completion must land after the final activity accounting;
//   - the bracket is EXACTLY-ONCE per request: a duplicate end delivery
//     is a no-op and can never consume another request's in-flight slot.

import (
	"strings"
	"sync"
	"testing"
	"time"
)

type orderedRecorder struct {
	mu   sync.Mutex
	log  []string // "payload:download:begin", "webevent:dl_done", ...
	dups int
}

// onPayload records the begin side of the V70-3D bracket API and returns
// the end closer the lane must invoke (ordering assertions depend on the
// end landing BEFORE the webevent completion record).
func (r *orderedRecorder) onPayload(guid, kind string) func() {
	r.mu.Lock()
	r.log = append(r.log, "payload:"+kind+":begin")
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		r.log = append(r.log, "payload:"+kind+":end")
		r.mu.Unlock()
	}
}

func (r *orderedRecorder) onWebEvent(event string, fields map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.log = append(r.log, "webevent:"+event)
}

func (r *orderedRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.log...)
}

func orderedOpts() (*Options, *orderedRecorder) {
	r := &orderedRecorder{}
	o := baseOpts()
	o.SessionPayload = r.onPayload
	o.WebEvent = r.onWebEvent
	return o, r
}

// A completed /download: the END bracket precedes the dl_done event.
func TestV70PCHTTPOrderingDownload(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"
	o, r := orderedOpts()
	res := roundtrip(t, o, "GET /download?size=200000&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200") {
		t.Fatalf("download must serve, got %q", firstLine(res))
	}
	log := r.snapshot()
	if len(log) != 3 {
		t.Fatalf("expected begin + end + dl_done, got %v", log)
	}
	if log[0] != "payload:download:begin" || log[1] != "payload:download:end" {
		t.Fatalf("the bracket must complete before the done event, got %v", log)
	}
	if log[2] != "webevent:dl_done" {
		t.Fatalf("the done event must follow the bracket END, got %v", log)
	}
}

// A completed upload POST: the END bracket precedes the ul_done event
// (the audit's ordering defect — the onBody done callback used to fire
// BEFORE the bracket end).
func TestV70PCHTTPOrderingUpload(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"
	o, r := orderedOpts()
	res := roundtrip(t, o, "POST /upload?guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 16384\r\nConnection: close\r\n\r\n"+strings.Repeat("x", 16384))
	if !strings.Contains(res, "size=") {
		t.Fatalf("upload must answer size=, got %q", firstLine(res))
	}
	log := r.snapshot()
	// for a small body: activity touch, bracket begin, bracket END, then
	// the done event. The invariant: the LAST payload word (end) precedes
	// the completion (ul_done).
	endIdx, doneIdx := -1, -1
	for i, e := range log {
		if e == "payload:upload:end" {
			endIdx = i
		}
		if e == "webevent:ul_done" {
			doneIdx = i
		}
	}
	if endIdx == -1 || doneIdx == -1 {
		t.Fatalf("upload must record the bracket end and the done event, got %v", log)
	}
	if endIdx > doneIdx {
		t.Fatalf("defect A (http upload): bracket end (%d) must precede ul_done (%d): %v", endIdx, doneIdx, log)
	}
}

// An INTERRUPTED upload (body cut short): the bracket still closes
// (exactly-once), and the interrupted event lands after it.
func TestV70PCHTTPOrderingInterruptedUpload(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"
	o, r := orderedOpts()
	// drive the connection manually: declared 8192, delivered 1024, then
	// the client drops the connection — the server's body read errors and
	// unwinds the bracket + interrupted event
	c := serveConn(t, o)
	req := "POST /upload?guid=" + guid + " HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 8192\r\nConnection: close\r\n\r\n"
	c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Write([]byte(req + strings.Repeat("x", 1024))); err != nil {
		t.Fatal(err)
	}
	c.Close() // the interruption: client goes away mid-body
	var log []string
	deadline := time.Now().Add(5 * time.Second)
	for {
		log = r.snapshot()
		if len(log) >= 3 {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	endIdx, intIdx := -1, -1
	for i, e := range log {
		if e == "payload:upload:end" {
			endIdx = i
		}
		if e == "webevent:ul_interrupted" {
			intIdx = i
		}
	}
	if endIdx == -1 {
		t.Fatalf("interrupted upload must still close the bracket, got %v", log)
	}
	if intIdx != -1 && endIdx > intIdx {
		t.Fatalf("defect A (interrupted): bracket end (%d) must precede ul_interrupted (%d): %v", endIdx, intIdx, log)
	}
	if intIdx == -1 {
		t.Fatalf("the cut-short body must report ul_interrupted, got %v", log)
	}
}

// duplicate close at the bracket: a second end delivery for the SAME
// request is suppressed exactly-once (defect C at the httpapi layer).
func TestV70PCHTTPDuplicateEndSuppressed(t *testing.T) {
	const guid = "038c7db5-3f0a-4c52-9b36-2f6c1c9f1a10"
	o, r := orderedOpts()
	res := roundtrip(t, o, "GET /download?size=100000&guid="+guid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200") {
		t.Fatalf("download must serve, got %q", firstLine(res))
	}
	log := r.snapshot()
	ends := 0
	for _, e := range log {
		if e == "payload:download:end" {
			ends++
		}
	}
	if ends != 1 {
		t.Fatalf("the bracket must end exactly once per request, got %d ends in %v", ends, log)
	}
}
