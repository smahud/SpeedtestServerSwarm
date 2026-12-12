package native

// udploss_attrib_test.go — V17 regressions for the V16-02/V16-16 loss-
// channel session attribution: exact-UUID arming (no latest-by-IP
// mis-attribution), invalid datagrams recorded as negative events, and
// the RECV send outcome recorded.

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

type recordingSink struct {
	mu     sync.Mutex
	events []map[string]any
}

func (r *recordingSink) Event(kind string, fields map[string]any) {
	rec := map[string]any{"event": kind}
	for k, v := range fields {
		rec[k] = v
	}
	r.mu.Lock()
	r.events = append(r.events, rec)
	r.mu.Unlock()
}

func (r *recordingSink) Close() {}

func (r *recordingSink) find(kind string, pred func(map[string]any) bool) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.events {
		if e["event"] == kind && (pred == nil || pred(e)) {
			return e
		}
	}
	return nil
}

func (r *recordingSink) count(kind string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.events {
		if e["event"] == kind {
			n++
		}
	}
	return n
}

// TestLossSessionExactUUIDAttribution (V16-02): two concurrent sessions
// from the SAME client IP must account independently — INITPLOSS/PLOSS on
// the connection that announced UUID-A and UDP datagrams carrying UUID-B
// never mix (the old latest-by-IP/global-latest heuristics returned
// whichever session was touched last).
func TestLossSessionExactUUIDAttribution(t *testing.T) {
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	addr := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 50001}
	ip := "127.0.0.1"

	// two sessions register from the same IP
	s.registerSession("11111111-2222-3333-4444-555555555555", addr)
	s.registerSession("aaaaaaa1-bbbb-cccc-dddd-eeeeeeeeeeee", addr)

	// the loss connection for session A arms A exactly (INITPLOSS analog)
	s.armLossSession("11111111-2222-3333-4444-555555555555", addr)
	// UDP datagrams arrive for session A
	for i := 0; i < 3; i++ {
		s.udpCount(fmt.Sprint(i), "11111111-2222-3333-4444-555555555555", ip)
	}

	// PLOSS on session B's connection must report B's (empty) stats — NOT
	// A's counts, even though A was touched last (same IP).
	c, d, m := s.lossStatsFor("aaaaaaa1-bbbb-cccc-dddd-eeeeeeeeeeee")
	if c != 0 || d != 0 || m != 0 {
		t.Fatalf("session B stats contaminated by session A: count=%d dupes=%d maxSeq=%d", c, d, m)
	}
	// PLOSS on session A's connection reports exactly A's stats
	c, d, m = s.lossStatsFor("11111111-2222-3333-4444-555555555555")
	if c != 3 || m != 2 {
		t.Fatalf("session A stats wrong: count=%d dupes=%d maxSeq=%d", c, d, m)
	}

	// arming from a different IP is refused (spoof guard)
	spoof := &net.TCPAddr{IP: net.ParseIP("198.51.100.7"), Port: 50002}
	s.armLossSession("aaaaaaa1-bbbb-cccc-dddd-eeeeeeeeeeee", spoof)
	c, _, _ = s.lossStatsFor("aaaaaaa1-bbbb-cccc-dddd-eeeeeeeeeeee")
	if c != 0 {
		t.Fatalf("spoofed arming contaminated session B: count=%d", c)
	}
}

// TestServeUDPAttributionEvents (V16-02): valid LOSS datagrams emit
// udp_loss with the session UUID+port; malformed datagrams emit
// udp_loss_invalid (never udp_loss); a 5-field echo datagram additionally
// records the RECV send outcome (udp_recv, sent=true).
func TestServeUDPAttributionEvents(t *testing.T) {
	sink := &recordingSink{}
	s, err := NewServer(Config{MetricsSink: sink})
	if err != nil {
		t.Fatal(err)
	}
	uc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	defer uc.Close()
	go s.ServeUDP(uc)

	client, err := net.DialUDP("udp4", nil, uc.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	uuid := "11111111-2222-3333-4444-555555555555"
	// malformed datagram (wrong field count)
	client.Write([]byte("LOSS 1 2 3 4 5 6 7\n"))
	// malformed datagram (bad uuid)
	client.Write([]byte("LOSS 1 2 not-a-uuid 4321\n"))
	// valid 4-field datagram (LOSS <timer> <seq> <uuid>)
	client.Write([]byte("LOSS 1 7 " + uuid + "\n"))
	// valid 5-field echo datagram (LOSS <timer> <seq> <uuid> <clientTimer>)
	client.Write([]byte("LOSS 1 9 " + uuid + " 4321\n"))
	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 128)
	_, _ = client.Read(buf) // the RECV reply

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if sink.count("udp_loss") >= 2 && sink.count("udp_loss_invalid") >= 2 && sink.count("udp_recv") >= 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if got := sink.count("udp_loss_invalid"); got < 2 {
		t.Fatalf("malformed datagrams not recorded as udp_loss_invalid: %d", got)
	}
	if got := sink.count("udp_loss"); got != 2 {
		t.Fatalf("valid datagram count wrong: %d", got)
	}
	e := sink.find("udp_loss", func(e map[string]any) bool { return e["uuid"] == uuid && e["echo"] == true })
	if e == nil {
		t.Fatalf("echo datagram not attributed with uuid: %+v", sink.events)
	}
	if p, ok := e["port"].(int); !ok || p == 0 {
		t.Fatalf("udp_loss event missing source port: %+v", e)
	}
	recv := sink.find("udp_recv", nil)
	if recv == nil {
		t.Fatal("RECV send outcome not recorded")
	}
	if recv["sent"] != true {
		t.Fatalf("RECV not sent: %+v", recv)
	}
	if recv["uuid"] != uuid {
		t.Fatalf("udp_recv not attributed: %+v", recv)
	}
	// negative events never carry a uuid (they are unattributable by
	// definition)
	if bad := sink.find("udp_loss_invalid", nil); bad != nil {
		if _, has := bad["uuid"]; has {
			t.Fatalf("udp_loss_invalid must not claim a uuid: %+v", bad)
		}
	}
}

// TestInitPlossPlossEventsCarryUUID (V16-16): the TCP loss-channel events
// carry the session UUID and source port announced on that connection.
func TestInitPlossPlossEventsCarryUUID(t *testing.T) {
	sink := &recordingSink{}
	s, err := NewServer(Config{MetricsSink: sink, Ports: []int{0}, BindHost: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	uuid := "22222222-3333-4444-5555-666666666666"
	// simulate the loss connection: HI <uuid> then INITPLOSS then PLOSS via
	// a real loopback connection through serveNetGauge
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		s.serveNetGauge(c)
	}()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	rd := json.NewDecoder(nil)
	_ = rd
	write := func(line string) {
		c.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := c.Write([]byte(line + "\n")); err != nil {
			t.Fatalf("write %q: %v", line, err)
		}
	}
	read := func() string {
		c.SetDeadline(time.Now().Add(3 * time.Second))
		buf := make([]byte, 128)
		n, err := c.Read(buf)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		return string(buf[:n])
	}
	write("HI " + uuid)
	read() // HELLO
	write("INITPLOSS")
	if r := read(); r != "OK\n" {
		t.Fatalf("INITPLOSS reply = %q", r)
	}
	write("PLOSS")
	if r := read(); len(r) == 0 || r[:5] != "PLOSS" {
		t.Fatalf("PLOSS reply = %q", r)
	}

	deadline := time.Now().Add(2 * time.Second)
	var initEv, plossEv map[string]any
	for time.Now().Before(deadline) && (initEv == nil || plossEv == nil) {
		initEv = sink.find("tcp_initploss", func(e map[string]any) bool { return e["uuid"] == uuid })
		plossEv = sink.find("tcp_ploss", func(e map[string]any) bool { return e["uuid"] == uuid })
		time.Sleep(20 * time.Millisecond)
	}
	if initEv == nil {
		t.Fatal("tcp_initploss event not emitted with the session uuid")
	}
	if plossEv == nil {
		t.Fatal("tcp_ploss event not emitted with the session uuid")
	}
	if _, ok := initEv["port"].(int); !ok {
		t.Fatalf("tcp_initploss missing port: %+v", initEv)
	}
}
