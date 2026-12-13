package native

// lossmeta_test.go — V17 §5 loss-channel correctness tests:
//   1. exact-session PLOSS correlation (the connection's own HI UUID, not
//      global-latest / latest-by-IP heuristics — the V16-02 regression
//      case: a MORE RECENT session from the SAME IP must not steal the
//      PLOSS answer);
//   2. RemoteLossLookup merge (metadata-only cross-worker aggregation);
//   3. actual-byte DOWNLOAD/UPLOAD accounting (dl_done after the send,
//      real bytes, interrupted transfers reported);
//   4. per-flow UDP attribution event fields (uuid, port, seq, echo, recv).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type memSink struct {
	mu     sync.Mutex
	events []map[string]any
}

func (m *memSink) Event(kind string, fields map[string]any) {
	rec := map[string]any{"event": kind}
	for k, v := range fields {
		rec[k] = v
	}
	m.mu.Lock()
	m.events = append(m.events, rec)
	m.mu.Unlock()
}
func (m *memSink) Close() {}

func (m *memSink) find(kind string) []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []map[string]any
	for _, e := range m.events {
		if e["event"] == kind {
			out = append(out, e)
		}
	}
	return out
}

func TestPlossExactSessionCorrelation(t *testing.T) {
	// The loss connection announces session A, then a DIFFERENT session B
	// (same IP) becomes the most recently active one. PLOSS on the A-bound
	// connection must answer A's stats — not B's.
	port, s, done := serveOne(t, nil)
	defer done()
	c := dialTo(t, port)
	defer c.Close()
	uuidA := "AAAAAAAA-1111-2222-3333-444444444444"
	uuidB := "BBBBBBBB-1111-2222-3333-444444444444"
	ip := "127.0.0.1"
	// session A: 3 datagrams from the client (1-based seqs, matching the
	// observed client behavior for the first datagram of a flow)
	for i := 1; i <= 3; i++ {
		s.udpCount(fmt.Sprint(i), uuidA, ip)
	}
	// the connection announces A and arms it
	if r := roundTrip(t, c, "HI "+uuidA+"\n"); !strings.HasPrefix(r, "HELLO ") {
		t.Fatalf("hello: %q", r)
	}
	if r := roundTrip(t, c, "INITPLOSS\n"); r != "OK\n" {
		t.Fatalf("initploss: %q", r)
	}
	// session B becomes more recent (global-latest would now pick B)
	for i := 1; i <= 7; i++ {
		s.udpCount(fmt.Sprint(i), uuidB, ip)
	}
	r := roundTrip(t, c, "PLOSS\n")
	// A's stats: count=3, dupes=0, maxSeq=3 (B has count 7, maxSeq 7)
	if r != "PLOSS 3 0 3\n" {
		t.Fatalf("exact-session PLOSS must report session A's stats, got %q", r)
	}
}

func TestPlossRemoteMerge(t *testing.T) {
	port, s, done := serveOne(t, func(c *Config) {
		c.RemoteLossLookup = func(uuid string) (int64, int64, int64, bool) {
			if uuid == "CCCCCCCC-1111-2222-3333-444444444444" {
				return 5, 1, 9, true // the peers' aggregate
			}
			return 0, 0, 0, false
		}
	})
	defer done()
	c := dialTo(t, port)
	defer c.Close()
	uuid := "CCCCCCCC-1111-2222-3333-444444444444"
	roundTrip(t, c, "HI "+uuid+"\n")
	roundTrip(t, c, "INITPLOSS\n")
	s.udpCount("1", uuid, "127.0.0.1")
	s.udpCount("2", uuid, "127.0.0.1")
	r := roundTrip(t, c, "PLOSS\n")
	// local count=2 maxSeq=2 + remote count=5 dupes=1 maxSeq=9 => 7 1 9
	if r != "PLOSS 7 1 9\n" {
		t.Fatalf("merged PLOSS expected 7 1 9, got %q", r)
	}
}

func TestDownloadActualByteAccounting(t *testing.T) {
	var sink memSink
	port, _, done := serveOne(t, func(c *Config) { c.MetricsSink = &sink })
	defer done()
	c := dialTo(t, port)
	defer c.Close()
	roundTrip(t, c, "HI\n")
	// read the full download payload
	c.Write([]byte("DOWNLOAD 300000\n"))
	br := bufio.NewReader(c)
	total := 0
	deadline := time.Now().Add(3 * time.Second)
	c.SetReadDeadline(deadline)
	for total < 300000 {
		b := make([]byte, 4096)
		n, err := br.Read(b)
		total += n
		if err != nil {
			break
		}
	}
	// the event is emitted immediately AFTER the final write returns —
	// poll briefly (the client can observe the last byte before the emit
	// lands; a CI-timing race, not a server defect)
	var evs []map[string]any
	for i := 0; i < 100; i++ {
		evs = sink.find(EventDownload)
		if len(evs) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(evs) != 1 {
		t.Fatalf("exactly one dl_done expected, got %d", len(evs))
	}
	ev := evs[0]
	if ev["bytes"].(int64) != 300000 {
		t.Fatalf("dl_done must report ACTUAL bytes=300000, got %v", ev["bytes"])
	}
	if ev["requested"].(int64) != 300000 {
		t.Fatalf("dl_done requested field: %v", ev["requested"])
	}
	if ev["port"] == nil || ev["port"].(int) == 0 {
		t.Fatalf("dl_done must carry the client port, got %v", ev["port"])
	}
	if total != 300000 {
		t.Fatalf("client read %d, expected 300000", total)
	}
}

func TestUploadActualByteAndAttribution(t *testing.T) {
	var sink memSink
	port, _, done := serveOne(t, func(c *Config) { c.MetricsSink = &sink })
	defer done()
	c := dialTo(t, port)
	defer c.Close()
	uuid := "DDDDDDDD-1111-2222-3333-444444444444"
	roundTrip(t, c, "HI "+uuid+"\n")
	n := 40000
	payload := []byte(fmt.Sprintf("UPLOAD %d\n", n))
	for len(payload) < n {
		payload = append(payload, 'A')
	}
	c.Write(payload)
	r := roundTrip(t, c, "") // read OK reply (already buffered after payload)
	if !strings.HasPrefix(r, "OK 40000 ") {
		t.Fatalf("upload reply: %q", r)
	}
	evs := sink.find(EventUpload)
	if len(evs) != 1 {
		t.Fatalf("one ul_done expected, got %d", len(evs))
	}
	ev := evs[0]
	if ev["bytes"].(int64) != int64(n) {
		t.Fatalf("ul_done bytes must be the ACTUAL received count, got %v", ev["bytes"])
	}
	if ev["uuid"] != uuid {
		t.Fatalf("ul_done must carry the session uuid, got %v", ev["uuid"])
	}
}

func TestUDPFlowAttributionEvents(t *testing.T) {
	var sink memSink
	s, err := NewServer(Config{MetricsSink: &sink})
	if err != nil {
		t.Fatal(err)
	}
	uuid := "EEEEEEEE-1111-2222-3333-444444444444"
	c, cl := udpPair(t)
	defer c.Close()
	defer cl.Close()
	go s.ServeUDP(c)
	sa := c.LocalAddr().(*net.UDPAddr)
	// echo datagram
	cl.WriteToUDP([]byte("LOSS 111 5 "+uuid+" 222\n"), sa)
	buf := make([]byte, 128)
	c2read(cl, buf)
	// no-echo datagram
	cl.WriteToUDP([]byte("LOSS 111 6 "+uuid+"\n"), sa)
	time.Sleep(50 * time.Millisecond)
	evs := sink.find(EventUdpLoss)
	if len(evs) != 2 {
		t.Fatalf("two udp_loss events expected, got %d", len(evs))
	}
	var echo, plain map[string]any
	for _, e := range evs {
		if e["echo"].(bool) {
			echo = e
		} else {
			plain = e
		}
	}
	if echo == nil || plain == nil {
		t.Fatalf("expected one echo and one non-echo event: %v", evs)
	}
	if echo["uuid"] != uuid || echo["seq"] != "5" {
		t.Fatalf("echo event attribution: %v", echo)
	}
	if echo["recv"] != "ok" {
		t.Fatalf("echo event must record the RECV write result, got %v", echo["recv"])
	}
	if plain["recv"] != "none" {
		t.Fatalf("non-echo event recv: %v", plain["recv"])
	}
	if _, ok := echo["port"].(int); !ok || echo["port"].(int) <= 0 {
		t.Fatalf("udp_loss events must carry the client port: %v", echo["port"])
	}
}

func TestLossSummariesExport(t *testing.T) {
	s, _ := NewServer(Config{})
	uuid := "FFFFFFFF-1111-2222-3333-444444444444"
	for i := 0; i < 4; i++ {
		s.udpCount(fmt.Sprint(i), uuid, "127.0.0.1")
	}
	sums := s.LossSummaries(16)
	if len(sums) != 1 {
		t.Fatalf("one summary expected, got %d", len(sums))
	}
	if sums[0].UUID != uuid || sums[0].Count != 4 || sums[0].MaxSeq != 3 {
		t.Fatalf("summary: %+v", sums[0])
	}
	// JSON round-trip must match the swarm report shape
	b, _ := json.Marshal(sums[0])
	if !strings.Contains(string(b), `"max_seq":3`) {
		t.Fatalf("summary json: %s", b)
	}
}
