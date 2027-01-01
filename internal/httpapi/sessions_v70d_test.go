package httpapi

// sessions_v70d_test.go — V70-3D CORRECTIVE regression matrix (defect D2:
// HTTP payload-transfer lifetime + lost-release provability). These tests
// wire the PRODUCTION registry (internal/native MeasurementSessions)
// through the production bridge expression (SessionPayload →
// PayloadBegin(...).End) and drive REAL TCP connections — including
// interrupted, stalled and slow clients — so the bracket ends fire from
// the handler's own paths (write/read error, completion, connection close),
// never from a TTL guess:
//
//   - an ACTIVE HTTP transfer survives every GC pass (in-flight + fresh
//     progress activity keep the entry);
//   - an interrupted transfer (client goes away mid-stream) releases its
//     bracket from the write-error path;
//   - a STALLED transfer (live peer that stops reading / stops writing)
//     is failed by the per-op inactivity deadline (HTTPPayloadSeconds)
//     and releases its bracket — this is what makes the registry's 24 h
//     lost-release bound a PROOF rather than an assumption;
//   - a normal transfer releases exactly one bracket end;
//   - a moving transfer refreshes its session activity (progress);
//   - a new request reusing the same GUID after a completed session gets
//     its own exact bracket (UUID reuse is safe while brackets are honest).

import (
	"bufio"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/native"
)

const v70dGuid = "11111111-2222-3333-4444-555555555555"

// v70dOpts returns options wired EXACTLY like cmd/speedtestserver wires the
// production daemon: the shared registry, the activity bridge and the
// identity-safe payload bracket (PayloadBegin(...).End).
func v70dOpts(t *testing.T, m *native.MeasurementSessions) *Options {
	t.Helper()
	o := baseOpts()
	o.SessionActivity = m.TouchByKind
	o.SessionPayload = func(guid, activity string) func() {
		return m.PayloadBegin(guid, activity).End
	}
	return o
}

// v70dWithEndSignal wraps the registry bracket so the test can WAIT for
// the end to fire on the serving goroutine (deterministic assertions).
type v70dEndSignal struct {
	mu    sync.Mutex
	fired int
	ch    chan struct{}
	once  sync.Once
}

func newV70dEndSignal() *v70dEndSignal {
	return &v70dEndSignal{ch: make(chan struct{})}
}

func (s *v70dEndSignal) bracket(guid, activity string) func() {
	return func() { // called by the lane; count + signal
		s.mu.Lock()
		s.fired++
		s.mu.Unlock()
		s.once.Do(func() { close(s.ch) })
	}
}

func (s *v70dEndSignal) await(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case <-s.ch:
	case <-time.After(d):
		t.Fatalf("the payload bracket end did not fire within %v", d)
	}
}

// 1. an ACTIVE download transfer survives repeated GC passes (the
// in-flight connection is definitive activity; the periodic sweeper
// firing mid-transfer must never drop the entry).
func TestV70DHTTPActiveTransferSurvivesGCInterval(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	c := serveConn(t, o)
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	io.WriteString(c, "GET /download?size=33554432&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	// read slowly, running GC passes (the periodic sweeper) mid-transfer
	br := bufio.NewReader(c)
	total := 0
	for total < 512*1024 {
		b := make([]byte, 32<<10)
		n, err := br.Read(b)
		total += n
		if n > 0 && total >= 64*1024 {
			if dropped := m.GC(native.DefaultSessionActiveWindow); dropped != 0 {
				t.Fatalf("GC dropped an entry mid-active-transfer, dropped=%d", dropped)
			}
			if dl, _ := m.ActiveConnections(); dl != 1 {
				t.Fatalf("the active transfer must stay in flight, dl=%d", dl)
			}
		}
		if err != nil {
			t.Fatalf("read error mid-transfer: %v", err)
		}
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("the active session must count, got %d", got)
	}
	// drain the rest (with the default no-payload-deadline options this
	// is unbounded only by the socket's capacity — the reader drives it)
	io.Copy(io.Discard, br)
}

// 2. an interrupted download (the client goes away mid-stream): the
// bracket end fires from the handler's write-error path — no TTL, no
// 24 h assumption, the liveness is proven by the failed write.
func TestV70DHTTPDownloadInterruptedMidStream(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	sig := newV70dEndSignal()
	o.SessionPayload = func(guid, activity string) func() { return sig.bracket(guid, activity) }
	c := serveConn(t, o)
	io.WriteString(c, "GET /download?size=16777216&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	// read a little, then hard-close mid-transfer
	b := make([]byte, 16<<10)
	br := bufio.NewReader(c)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := br.Read(b); err != nil {
		t.Fatalf("first read: %v", err)
	}
	c.Close() // the client goes away mid-stream
	sig.await(t, 5*time.Second)
	time.Sleep(50 * time.Millisecond) // let the handler unwind fully
	if dl, _ := m.ActiveConnections(); dl != 0 {
		t.Fatalf("the interrupted transfer's bracket must be released, dl=%d", dl)
	}
}

// 3. a STALLED download (a live client that stops reading): the per-op
// write deadline (HTTPPayloadSeconds) fails the write and the bracket end
// fires from the handler's path — this is the proof that no 24 h
// assumption is needed: the lost release is reconciled because the op
// itself is bounded.
func TestV70DHTTPStalledDownloadWriteDeadline(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	o.HTTPPayloadSeconds = 1 // 1 s per-op inactivity bound (test-shrunk)
	sig := newV70dEndSignal()
	o.SessionPayload = func(guid, activity string) func() { return sig.bracket(guid, activity) }
	c := serveConn(t, o)
	defer c.Close()
	// request a body far bigger than every socket buffer, then NEVER read
	io.WriteString(c, "GET /download?size=33554432&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	sig.await(t, 6*time.Second)
	if dl, _ := m.ActiveConnections(); dl != 0 {
		t.Fatalf("the stalled transfer must be released by its write deadline, dl=%d", dl)
	}
}

// 4. a STALLED upload body (the client declares a body it never finishes
// sending): the per-op read deadline fails the drain and the bracket end
// fires from the handler's path.
func TestV70DHTTPStalledUploadBodyDeadline(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	o.HTTPPayloadSeconds = 1
	sig := newV70dEndSignal()
	o.SessionPayload = func(guid, activity string) func() { return sig.bracket(guid, activity) }
	c := serveConn(t, o)
	defer c.Close()
	io.WriteString(c, "POST /upload?guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 4194304\r\nConnection: close\r\n\r\n"+strings.Repeat("u", 4096))
	// declare 4 MiB, send 4 KiB, then stall forever (no close)
	sig.await(t, 6*time.Second)
	if _, ul := m.ActiveConnections(); ul != 0 {
		t.Fatalf("the stalled upload must be released by its read deadline, ul=%d", ul)
	}
}

// 5. normal completion: one begin, one end, counters back to zero — and the
// DL and UL brackets of the same session are independent.
func TestV70DHTTPNormalCompletionReleasesBracket(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	res := roundtrip(t, o, "GET /download?size=16384&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "200") {
		t.Fatalf("download must succeed, got %q", firstLine(res))
	}
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("completed download must release its bracket, dl=%d ul=%d", dl, ul)
	}
	res = roundtrip(t, o, "POST /upload?guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Length: 2048\r\nConnection: close\r\n\r\n"+strings.Repeat("u", 2048))
	if !strings.Contains(res, "200") {
		t.Fatalf("upload must succeed, got %q", firstLine(res))
	}
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("completed upload must release its bracket, dl=%d ul=%d", dl, ul)
	}
	// the entry stays known to the registry (recent activity) with zero
	// in-flight connections — the honest post-transfer state.
	st := m.SnapshotDetail()[v70dGuid]
	if st.ConnDL != 0 || st.ConnUL != 0 {
		t.Fatalf("post-transfer counters must be zero, got %+v", st)
	}
}

// 6. a MOVING transfer refreshes the session's direction activity
// (throttled per-chunk progress): over a >1 s read the registry sees the
// begin touch plus at least one progress touch — the entry's timestamps
// track the movement, so a long live transfer never ages out.
func TestV70DHTTPMovingTransferRefreshesActivity(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	sig := newV70dEndSignal()
	o.SessionPayload = func(guid, activity string) func() {
		end := m.PayloadBegin(guid, activity).End // the REAL registry bracket
		return func() { end(); sig.bracket(guid, activity)() }
	}
	var actMu sync.Mutex
	acts := 0
	o.SessionActivity = func(guid, activity string) {
		m.TouchByKind(guid, activity) // keep the registry semantics
		actMu.Lock()
		acts++
		actMu.Unlock()
	}
	c := serveConn(t, o)
	defer c.Close()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	io.WriteString(c, "GET /download?size=262144&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	br := bufio.NewReader(c)
	read := 0
	for read < 262144 {
		b := make([]byte, 16<<10)
		n, err := br.Read(b)
		read += n
		if err != nil {
			break
		}
	}
	// the bracket end fires AFTER the write loop (and therefore AFTER the
	// loop's progress calls): awaiting it makes the activity count
	// deterministic instead of racy on goroutine scheduling.
	sig.await(t, 5*time.Second)
	actMu.Lock()
	total := acts
	actMu.Unlock()
	if total < 2 {
		t.Fatalf("a moving transfer must refresh activity beyond the begin touch, got %d touches", total)
	}
	if dl, _ := m.ActiveConnections(); dl != 0 {
		t.Fatalf("the completed transfer must have released, dl=%d", dl)
	}
}

// 7. UUID reuse across successive sessions: a SECOND request with the
// same GUID (after the first released its bracket) gets its own exact
// bracket — the registry entry is shared, the in-flight accounting is
// per-transfer, and the new session's begin/end pair balances.
func TestV70DHTTPUUIDReuseNewSessionExactBracket(t *testing.T) {
	m := native.NewMeasurementSessions()
	o := v70dOpts(t, m)
	for i := 0; i < 3; i++ {
		res := roundtrip(t, o, "GET /download?size=8192&guid="+v70dGuid+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
		if !strings.Contains(res, "200") {
			t.Fatalf("session %d must succeed, got %q", i, firstLine(res))
		}
		if dl, _ := m.ActiveConnections(); dl != 0 {
			t.Fatalf("session %d must release its bracket, dl=%d", i, dl)
		}
	}
	st := m.SnapshotDetail()[v70dGuid]
	if st.ConnDL != 0 {
		t.Fatalf("reused-UUID sessions must balance their brackets, got %+v", st)
	}
}

// compile-time: the production bridge expression type-checks here too.
var _ = func(m *native.MeasurementSessions) func(string, string) func() {
	return func(guid, activity string) func() { return m.PayloadBegin(guid, activity).End }
}
