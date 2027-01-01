package native

// sessions_v70pc_test.go — V70 Phase 3 CORRECTIVE regression matrix (the
// independent audit's defects A/B/C). Every test drives the PRODUCTION
// call path (real TCP/WS lane where the lane matters) or the registry
// primitive directly where the defect is a registry-level property:
//
//   A  completion ordering: end bracket BEFORE the done/interrupted event
//      on every lane (lastDL/lastUL can never be newer than
//      doneDL/doneUL for a completed leg — the completed leg ages out by
//      the done GRACE, not the 90 s idle window).
//   B  periodic GC never drops an entry with an in-flight connection; a
//      provably-lost release (idle beyond lostReleaseAge, past every
//      connection deadline) is reconciled, not kept forever.
//   C  exactly-once close: a duplicate close of connection A never
//      consumes connection B's in-flight slot.

import (
	"bufio"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"
)

// --- A: production ordering, lane by lane ---------------------------------

// production completion invariant on the native TCP lane: after a
// completed DL transfer the registry shows lastDL <= doneDL (the done event
// is the LAST word), and the leg goes inactive after the DONE GRACE —
// long before the idle window.
func TestV70PCProductionDLCompletionOrdering(t *testing.T) {
	port := freePorts(t, 1)[0]
	s, err := NewServer(Config{Ports: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	var events []string
	var evMu sync.Mutex
	s.sink = sinkFunc(func(kind string, fields map[string]any) {
		evMu.Lock()
		events = append(events, kind)
		evMu.Unlock()
	})
	ctx := waitCtx(t, 10*time.Second)
	go func() { _ = s.ListenAndServe(ctx) }()
	waitReady(t, s)
	defer s.Close()

	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	u := "12345678-1234-1234-1234-123456789012"
	writeLine(t, c, "HI "+u+"\n")
	if line := readLine(t, br); len(line) == 0 || line[0] != 'H' {
		t.Fatalf("hello: %q", line)
	}
	writeLine(t, c, "DOWNLOAD 100000\n")
	buf := make([]byte, 64*1024)
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	for got := 0; got < 100000; {
		n, rerr := c.Read(buf)
		got += n
		if rerr != nil && got < 100000 {
			t.Fatalf("read failed after %d bytes: %v", got, rerr)
		}
	}
	// the done event must have fired for the completed transfer
	deadline := time.Now().Add(5 * time.Second)
	for {
		evMu.Lock()
		sawDone := false
		for _, e := range events {
			if e == EventDownload {
				sawDone = true
			}
		}
		evMu.Unlock()
		if sawDone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("dl_done never fired; events=%v", events)
		}
		time.Sleep(20 * time.Millisecond)
	}
	// the invariant: the END bracket (lastDL) precedes the DONE event
	// (doneDL) — never the other way around
	e := s.msessions.entries[u]
	if e == nil {
		t.Fatalf("session entry missing after completed DL")
	}
	s.msessions.mu.Lock()
	lastDL, doneDL := e.lastDL, e.doneDL
	s.msessions.mu.Unlock()
	if doneDL.IsZero() {
		t.Fatalf("dl_done recorded no completion timestamp")
	}
	if lastDL.After(doneDL) {
		t.Fatalf("defect A: lastDL (%v) is newer than doneDL (%v) — the done event must follow the final activity accounting", lastDL, doneDL)
	}
	// within the done grace the leg still counts (chunk semantics)
	if got := s.MeasurementSessionsActiveDL(); got != 1 {
		t.Fatalf("within done grace the leg must count, got %d", got)
	}
	// age past the DONE GRACE (not the idle window): the completed leg
	// MUST already be inactive — this is exactly what defect A broke
	aged := time.Now().Add(-2 * SessionDoneGrace)
	s.msessions.mu.Lock()
	e.lastDL, e.doneDL = aged, aged
	s.msessions.mu.Unlock()
	if got := s.MeasurementSessionsActiveDL(); got != 0 {
		t.Fatalf("completed leg must age out by the done grace, not the idle window (got %d active)", got)
	}
	if got := s.msessions.ActiveCount(DefaultSessionActiveWindow); got != 0 {
		t.Fatalf("session must be inactive after done grace, got %d", got)
	}
}

// production completion invariant on the native TCP lane, upload side.
func TestV70PCProductionULCompletionOrdering(t *testing.T) {
	port := freePorts(t, 1)[0]
	s, err := NewServer(Config{Ports: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	var events []string
	var evMu sync.Mutex
	s.sink = sinkFunc(func(kind string, fields map[string]any) {
		evMu.Lock()
		events = append(events, kind)
		evMu.Unlock()
	})
	ctx := waitCtx(t, 10*time.Second)
	go func() { _ = s.ListenAndServe(ctx) }()
	waitReady(t, s)
	defer s.Close()

	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	u := "12345678-1234-1234-1234-123456789012"
	writeLine(t, c, "HI "+u+"\n")
	if line := readLine(t, br); len(line) == 0 || line[0] != 'H' {
		t.Fatalf("hello: %q", line)
	}
	const n = 200000
	cmd := "UPLOAD " + strconv.Itoa(n)
	writeLine(t, c, cmd+"\n")
	body := n - (len(cmd) + 1) // the command line itself counts toward n
	chunk := make([]byte, 4096)
	for sent := 0; sent < body; {
		w := body - sent
		if w > len(chunk) {
			w = len(chunk)
		}
		got, werr := c.Write(chunk[:w])
		if werr != nil {
			t.Fatalf("upload write failed: %v", werr)
		}
		sent += got
	}
	if line, _, rerr := br.ReadLine(); rerr != nil {
		t.Fatalf("upload OK line: %v", rerr)
	} else if len(line) < 2 || line[0] != 'O' {
		t.Fatalf("upload answer: %q", line)
	}
	// the done event must have fired and the invariant must hold
	deadline := time.Now().Add(5 * time.Second)
	for {
		evMu.Lock()
		saw := false
		for _, e := range events {
			if e == EventUpload {
				saw = true
			}
		}
		evMu.Unlock()
		if saw {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("ul_done never fired; events=%v", events)
		}
		time.Sleep(20 * time.Millisecond)
	}
	e := s.msessions.entries[u]
	if e == nil {
		t.Fatalf("session entry missing after completed UL")
	}
	s.msessions.mu.Lock()
	lastUL, doneUL := e.lastUL, e.doneUL
	s.msessions.mu.Unlock()
	if doneUL.IsZero() || lastUL.After(doneUL) {
		t.Fatalf("defect A (UL): lastUL (%v) newer than doneUL (%v, zero=%v)", lastUL, doneUL, doneUL.IsZero())
	}
	aged := time.Now().Add(-2 * SessionDoneGrace)
	s.msessions.mu.Lock()
	e.lastUL, e.doneUL = aged, aged
	s.msessions.mu.Unlock()
	if got := s.MeasurementSessionsActiveUL(); got != 0 {
		t.Fatalf("completed UL leg must age out by the done grace, got %d", got)
	}
}

// production completion invariant on the WS lane: DOWNLOAD command frame.
func TestV70PCProductionWSCompletionOrdering(t *testing.T) {
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	var events []string
	var evMu sync.Mutex
	s.sink = sinkFunc(func(kind string, fields map[string]any) {
		evMu.Lock()
		events = append(events, kind)
		evMu.Unlock()
	})
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()

	w := dialWS(t, ln.Addr().String())
	defer w.close()
	const sess = "D1886D3B-0A1B-4C2D-9E3F-112233445566"
	w.send([]byte("HI " + sess))
	if got := w.recv(); len(got) == 0 || got[0] != 'H' {
		t.Fatalf("WS hello: %q", got)
	}
	w.send([]byte("DOWNLOAD 5000"))
	frame := w.recv()
	if len(frame) < 100 {
		t.Fatalf("WS DOWNLOAD frame too small: %d", len(frame))
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		evMu.Lock()
		saw := false
		for _, e := range events {
			if e == EventDownload {
				saw = true
			}
		}
		evMu.Unlock()
		if saw {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("WS dl_done never fired; events=%v", events)
		}
		time.Sleep(20 * time.Millisecond)
	}
	e := s.msessions.entries[sess]
	if e == nil {
		t.Fatalf("WS session entry missing after completed DL")
	}
	s.msessions.mu.Lock()
	lastDL, doneDL, connDL := e.lastDL, e.doneDL, e.connDL
	s.msessions.mu.Unlock()
	if doneDL.IsZero() || lastDL.After(doneDL) {
		t.Fatalf("defect A (WS): lastDL (%v) newer than doneDL (%v, zero=%v)", lastDL, doneDL, doneDL.IsZero())
	}
	if connDL != 0 {
		t.Fatalf("WS in-flight DL must be released after completion, got %d", connDL)
	}
}

// interrupted transfer (client goes away mid-DL) on the real lane: the
// interrupted event records completion, the counters release exactly, and
// the ordering invariant still holds.
func TestV70PCInterruptedDLProductionOrdering(t *testing.T) {
	port := freePorts(t, 1)[0]
	s, err := NewServer(Config{Ports: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	var events []string
	var evMu sync.Mutex
	s.sink = sinkFunc(func(kind string, fields map[string]any) {
		evMu.Lock()
		events = append(events, kind)
		evMu.Unlock()
	})
	ctx := waitCtx(t, 10*time.Second)
	go func() { _ = s.ListenAndServe(ctx) }()
	waitReady(t, s)
	defer s.Close()

	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	u := "12345678-1234-1234-1234-123456789012"
	writeLine(t, c, "HI "+u+"\n")
	if line := readLine(t, br); len(line) == 0 || line[0] != 'H' {
		t.Fatalf("hello: %q", line)
	}
	const dn = 64 << 20
	writeLine(t, c, "DOWNLOAD "+strconv.Itoa(dn)+"\n")
	buf := make([]byte, 64*1024)
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	read := 0
	for read < 256<<10 {
		n, rerr := c.Read(buf)
		read += n
		if rerr != nil {
			t.Fatalf("mid-transfer read failed after %d bytes: %v", read, rerr)
		}
	}
	c.Close() // interrupt: client goes away mid-transfer
	deadline := time.Now().Add(5 * time.Second)
	for {
		if dl, _ := s.msessions.ActiveConnections(); dl == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("interrupted DL connection must release its in-flight slot")
		}
		time.Sleep(20 * time.Millisecond)
	}
	evMu.Lock()
	sawInt := false
	for _, e := range events {
		if e == EventDlInterrupted {
			sawInt = true
		}
	}
	evMu.Unlock()
	if !sawInt {
		t.Fatalf("dl_interrupted must be reported for the cut transfer, events=%v", events)
	}
	e := s.msessions.entries[u]
	if e == nil {
		return // entry aged out already: fine
	}
	s.msessions.mu.Lock()
	lastDL, doneDL := e.lastDL, e.doneDL
	s.msessions.mu.Unlock()
	if !doneDL.IsZero() && lastDL.After(doneDL) {
		t.Fatalf("defect A (interrupted): lastDL (%v) newer than doneDL (%v)", lastDL, doneDL)
	}
}

// --- B: GC never drops in-flight sessions ---------------------------------

func TestV70PCGCNeverDropsInFlightSessions(t *testing.T) {
	m := NewMeasurementSessions()
	uDL := "11111111-2222-3333-4444-555555555555"
	uUL := "22222222-3333-4444-5555-666666666666"
	hA := m.PayloadBegin(uDL, ActivityDownload)
	hB := m.PayloadBegin(uUL, ActivityUpload)
	// simulate a stalled long transfer: the connection is provably alive
	// (in flight) but its last activity is older than the idle window
	m.mu.Lock()
	m.entries[uDL].lastDL = time.Now().Add(-10 * time.Minute)
	m.entries[uUL].lastUL = time.Now().Add(-10 * time.Minute)
	m.mu.Unlock()
	if dropped := m.GC(DefaultSessionActiveWindow); dropped != 0 {
		t.Fatalf("GC must never drop in-flight sessions, dropped %d", dropped)
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("DL session with live connection must survive GC, got %d", got)
	}
	if got := m.ActiveUL(time.Minute); got != 1 {
		t.Fatalf("UL session with live connection must survive GC, got %d", got)
	}
	// both entries still exist with their connections intact
	if dl, ul := m.ActiveConnections(); dl != 1 || ul != 1 {
		t.Fatalf("in-flight counters must survive GC, dl=%d ul=%d", dl, ul)
	}
	// release path still works after the GC pass
	hA.End()
	hB.End()
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("released connections must free the counters, dl=%d ul=%d", dl, ul)
	}
}

// a provably-lost release (no activity of ANY kind far beyond every
// connection deadline the server enforces) is reconciled — counters reset,
// entry dropped by the normal age rules. Nothing is kept forever.
func TestV70PCLostReleaseReconcile(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	m.PayloadBegin(u, ActivityDownload)
	// a lost release: no End() ever fires, and the last activity is now
	// far beyond lostReleaseAge (24 h — past MaxConnectionSeconds on every
	// lane, so a live connection is impossible)
	m.mu.Lock()
	m.entries[u].lastDL = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.entries[u].lastControl = time.Now().Add(-(lostReleaseAge + time.Minute))
	m.mu.Unlock()
	if dropped := m.GC(DefaultSessionActiveWindow); dropped != 1 {
		t.Fatalf("the provably-lost release must be reconciled and dropped, dropped %d", dropped)
	}
	if dl, _ := m.ActiveConnections(); dl != 0 {
		t.Fatalf("reconciled counters must reset, got dl=%d", dl)
	}
	if _, ok := m.entries[u]; ok {
		t.Fatalf("the reconciled entry must be gone")
	}
}

// a genuinely active connection beyond 90 s (in flight, recent activity)
// is never cut by any GC age rule.
func TestV70PCConnectionActiveBeyondIdleWindow(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	h := m.PayloadBegin(u, ActivityDownload)
	// long transfer with FRESH progress but an overall age past the idle
	// window: PayloadBegin's touch is 2 minutes old — the transfer lives
	m.mu.Lock()
	m.entries[u].lastDL = time.Now().Add(-2 * time.Minute)
	m.mu.Unlock()
	for i := 0; i < 4; i++ { // periodic sweeper cadence
		if dropped := m.GC(DefaultSessionActiveWindow); dropped != 0 {
			t.Fatalf("in-flight connection cut by periodic GC (pass %d), dropped %d", i, dropped)
		}
		time.Sleep(2 * time.Millisecond)
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("the session must still count with its connection in flight, got %d", got)
	}
	h.End()
	if dl, _ := m.ActiveConnections(); dl != 0 {
		t.Fatalf("end must release the slot, got %d", dl)
	}
}

// --- C: exactly-once close -------------------------------------------------

// two connections in flight on one UUID; a duplicate close of connection
// A must never consume connection B's slot.
func TestV70PCDuplicateCloseNeverStealsSlot(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	connA := m.PayloadBegin(u, ActivityDownload)
	connB := m.PayloadBegin(u, ActivityDownload)
	if got := m.SnapshotDetail()[u].ConnDL; got != 2 {
		t.Fatalf("two in-flight connections expected, got %d", got)
	}
	// A's close event is delivered TWICE (duplicate close)
	connA.End()
	connA.End()
	connA.End()
	if got := m.SnapshotDetail()[u].ConnDL; got != 1 {
		t.Fatalf("duplicate close of A must leave B's slot intact, got %d (want 1)", got)
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("the session must stay active through B, got %d", got)
	}
	connB.End()
	connB.End()
	if got := m.SnapshotDetail()[u].ConnDL; got != 0 {
		t.Fatalf("B's release must free the last slot, got %d", got)
	}
	// upload side mirrors the property
	uu := "22222222-3333-4444-5555-666666666666"
	ulA := m.PayloadBegin(uu, ActivityUpload)
	ulB := m.PayloadBegin(uu, ActivityUpload)
	ulA.End()
	ulA.End()
	if got := m.SnapshotDetail()[uu].ConnUL; got != 1 {
		t.Fatalf("UL duplicate close must leave the other slot intact, got %d", got)
	}
	ulB.End()
	if got := m.SnapshotDetail()[uu].ConnUL; got != 0 {
		t.Fatalf("UL release must free the slot, got %d", got)
	}
}

// close after an error path (the handler unwinds without the OK answer):
// the bracket still releases exactly once.
func TestV70PCCloseAfterErrorPath(t *testing.T) {
	m := NewMeasurementSessions()
	u := "11111111-2222-3333-4444-555555555555"
	h := m.PayloadBegin(u, ActivityDownload)
	// error path: the transfer fails; the deferred/explicit release runs
	// AND the connection-close hook delivers it again
	h.End()
	h.End() // the duplicate from the close hook
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("error-path close must release exactly once, dl=%d ul=%d", dl, ul)
	}
	if got := m.ActiveDL(time.Minute); got != 1 {
		t.Fatalf("within the grace the errored leg still counts (interruption), got %d", got)
	}
}

// --- race: begin/end/GC/admission under concurrency ------------------------

func TestV70PCRaceBeginEndGCAdmission(t *testing.T) {
	m := NewMeasurementSessions()
	m.max = 64
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			u := uuidN(w)
			for i := 0; i < 300; i++ {
				h := m.PayloadBegin(u, ActivityDownload)
				m.PayloadBegin(u, ActivityUpload)
				m.TouchControl(u)
				m.ActiveCount(time.Minute)
				m.ActiveConnections()
				m.SnapshotDetail()
				m.GC(DefaultSessionActiveWindow)
				h.End()
				m.PayloadEnd(u, ActivityUpload)
				m.TouchByKind(uuidN(w*100+i%50), ActivityDownload) // admission churn
			}
		}(w)
	}
	wg.Wait()
	if dl, ul := m.ActiveConnections(); dl != 0 || ul != 0 {
		t.Fatalf("all brackets ended: dl=%d ul=%d", dl, ul)
	}
	if len(m.entries) > m.max {
		t.Fatalf("bound must hold under churn, got %d > %d", len(m.entries), m.max)
	}
}

// --- sinkFunc: minimal capture sink ----------------------------------------

type sinkFunc func(kind string, fields map[string]any)

func (f sinkFunc) Event(kind string, fields map[string]any) { f(kind, fields) }
func (f sinkFunc) Close()                                   {}
