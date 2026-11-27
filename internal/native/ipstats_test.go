package native

import (
	"net"
	"testing"
	"time"
)

func TestIpStatsMaxConnPerIp(t *testing.T) {
	m := NewIpStatsManager(IpTrackingConfig{MaxConnPerIp: 3, SlidingWindowBucketMinutes: 5, MaxConnPerBucketPerIp: 100, MaxIdleAgeMinutes: 35})
	for i := 0; i < 3; i++ {
		ok, reason := m.RecordConnection("1.2.3.4")
		if !ok {
			t.Fatalf("conn %d should be admitted, got %q", i, reason)
		}
	}
	ok, reason := m.RecordConnection("1.2.3.4")
	if ok || reason != "max_connections_exceeded" {
		t.Fatalf("4th conn must be refused with max_connections_exceeded, got ok=%v reason=%q", ok, reason)
	}
	// close one -> admitted again
	m.RecordClose("1.2.3.4")
	ok, _ = m.RecordConnection("1.2.3.4")
	if !ok {
		t.Fatal("after close, a slot must free up")
	}
}

func TestIpStatsRateLimitBucket(t *testing.T) {
	m := NewIpStatsManager(IpTrackingConfig{MaxConnPerIp: 500, SlidingWindowBucketMinutes: 5, MaxConnPerBucketPerIp: 4, MaxIdleAgeMinutes: 35})
	for i := 0; i < 4; i++ {
		ok, reason := m.RecordConnection("9.9.9.9")
		if !ok {
			t.Fatalf("conn %d admitted, got %q", i, reason)
		}
	}
	ok, reason := m.RecordConnection("9.9.9.9")
	if ok || reason != "rate_limit_exceeded" {
		t.Fatalf("5th in bucket must hit rate_limit_exceeded, got ok=%v reason=%q", ok, reason)
	}
}

func TestIpStatsGCTotal(t *testing.T) {
	// totals are per-live-entry; GC of an idle IP forgets its counters
	m := NewIpStatsManager(IpTrackingConfig{MaxConnPerIp: 500, SlidingWindowBucketMinutes: 5, MaxConnPerBucketPerIp: 20000, MaxIdleAgeMinutes: 35})
	m.RecordConnection("5.5.5.5")
	m.stats["5.5.5.5"].lastActivity = time.Now().Add(-2 * time.Hour)
	m.GC()
	if _, ok := m.stats["5.5.5.5"]; ok {
		t.Fatal("idle IP must be GC'd")
	}
}

func TestIpStatsSnapshotTransfer(t *testing.T) {
	m := NewIpStatsManager(DefaultIpTracking())
	m.RecordConnection("7.7.7.7")
	m.RecordTransfer("7.7.7.7", 1000, 2000)
	snap := m.Snapshot()
	got, ok := snap["7.7.7.7"]
	if !ok {
		t.Fatal("snapshot must contain the IP")
	}
	if got[1] != 1000 || got[2] != 2000 {
		t.Fatalf("transfer accounting: sent=%d recv=%d", got[1], got[2])
	}
}

func TestIpStatsNormalize(t *testing.T) {
	cases := map[string]string{
		"1.2.3.4:5678":        "1.2.3.4",
		"[::1]:80":            "::1",
		"[::ffff:1.2.3.4]:80": "1.2.3.4",
	}
	for in, want := range cases {
		if got := normalizeIP(in); got != want {
			t.Fatalf("normalizeIP(%q) = %q want %q", in, got, want)
		}
	}
}

// TestMuxRefusesOverCap verifies end-to-end admission: conns beyond
// maxConnPerIp from one source die without a reply (reference parity).
func TestMuxRefusesOverCap(t *testing.T) {
	cfg := Config{Ports: []int{8080}, IpTracking: IpTrackingConfig{MaxConnPerIp: 2, SlidingWindowBucketMinutes: 5, MaxConnPerBucketPerIp: 20000, MaxIdleAgeMinutes: 35}}
	s, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()

	var conns []net.Conn
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	for i := 0; i < 3; i++ {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
		time.Sleep(50 * time.Millisecond) // let each accept+admission land
	}
	time.Sleep(200 * time.Millisecond)
	// the third connection must be dead (EOF on write/read)
	conns[2].SetDeadline(time.Now().Add(time.Second))
	if _, err := conns[2].Write([]byte("HI\n")); err == nil {
		buf := make([]byte, 64)
		if n, rerr := conns[2].Read(buf); rerr == nil && n > 0 {
			t.Fatalf("3rd conn over cap must be dead, got reply %q", buf[:n])
		}
	}
	// the first two still work
	conns[0].SetDeadline(time.Now().Add(2 * time.Second))
	conns[0].Write([]byte("HI\n"))
	buf := make([]byte, 128)
	if n, rerr := conns[0].Read(buf); rerr != nil || n == 0 {
		t.Fatalf("1st conn must still be served: n=%d err=%v", n, rerr)
	}
}
