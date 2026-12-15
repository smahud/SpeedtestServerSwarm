package native

// mux_bind_test.go — V23 §3.1 regression: the TCP and UDP listener addresses
// must be constructed with net.JoinHostPort so IPv6 bind hosts bind
// correctly on both listener sets. The legacy fmt.Sprintf("%s:%d")
// construction produced malformed addresses for every IPv6 literal
// ("::1:8080" is unparseable) — with the explicit useIPv6 wildcard or an
// IPv6 STS_BIND_HOST, ListenAndServe failed closed at bind time.

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"
)

// muxTestPort returns a currently-free TCP port (listen :0, read the port,
// close). Best-effort; the caller binds immediately after.
func muxTestPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// muxWaitReady polls the honest native-plane readiness signal with the
// bounded-retry pattern (30 s deadline, 10 ms poll — the repo's documented
// readiness discipline).
func muxWaitReady(t *testing.T, s *Server) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !s.Ready() {
		if time.Now().After(deadline) {
			t.Fatal("native plane never became ready — a listener bind failed (V23 §3.1)")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestListenAndServeIPv6LoopbackBindHost(t *testing.T) {
	// Environment guard: a host without an IPv6 stack cannot exercise this
	// regression (CI runners and fabric hosts are dual-stack).
	probe, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6 loopback in this environment: %v", err)
	}
	probe.Close()

	port := muxTestPort(t)
	s, err := NewServer(Config{BindHost: "::1", Ports: []int{port}, UDPPorts: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.ListenAndServe(ctx) }()
	muxWaitReady(t, s) // proves BOTH the TCP and the UDP bind on ::1 succeeded

	c, err := net.DialTimeout("tcp", net.JoinHostPort("::1", strconv.Itoa(port)), time.Second)
	if err != nil {
		t.Fatalf("tcp dial [::1]:%d: %v", port, err)
	}
	c.Close()
	s.Close()
}

func TestListenAndServeIPv6WildcardDualStack(t *testing.T) {
	probe, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6 loopback in this environment: %v", err)
	}
	probe.Close()

	port := muxTestPort(t)
	// No explicit UDPPorts: the documented same-set fallback applies.
	s, err := NewServer(Config{BindHost: "::", Ports: []int{port}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.ListenAndServe(ctx) }()
	muxWaitReady(t, s)

	for _, host := range []string{"127.0.0.1", "::1"} {
		c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), time.Second)
		if err != nil {
			t.Fatalf("dual-stack dial %s:%d: %v", host, port, err)
		}
		c.Close()
	}
	s.Close()
}
