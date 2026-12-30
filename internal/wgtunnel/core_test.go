package wgtunnel

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestAllocatorUniqueAndStable(t *testing.T) {
	dir := t.TempDir()
	a, err := newAllocator(dir)
	if err != nil {
		t.Fatal(err)
	}
	ip1, err := a.Allocate("n-1")
	if err != nil {
		t.Fatal(err)
	}
	if ip1 != "100.100.0.1" {
		t.Fatalf("first allocation %q, want 100.100.0.1", ip1)
	}
	// same member: stable
	again, _ := a.Allocate("n-1")
	if again != ip1 {
		t.Fatal("allocation not stable for the same member")
	}
	ip2, _ := a.Allocate("n-2")
	if ip2 == ip1 {
		t.Fatal("duplicate allocation")
	}
	if net.ParseIP(ip2) == nil || !net.ParseIP(ip2).Equal(net.ParseIP("100.100.0.2")) {
		t.Fatalf("second allocation %q, want 100.100.0.2", ip2)
	}
	// release then rejoin: the documented semantics — a released address
	// returns to the pool but is NOT immediately reused for a different
	// member (stale-peer safety); the rejoining member gets a fresh one and
	// never collides with a still-held assignment.
	a.Release("n-2")
	ip2b, err := a.Allocate("n-2")
	if err != nil {
		t.Fatal(err)
	}
	if ip2b == ip1 {
		t.Fatal("rejoin collided with a still-held member address")
	}
	if _, ok := a.Assigned()["n-2"]; !ok {
		t.Fatal("rejoin must be assigned")
	}
}

func TestAllocatorDurableAcrossReload(t *testing.T) {
	dir := t.TempDir()
	a, err := newAllocator(dir)
	if err != nil {
		t.Fatal(err)
	}
	ip, err := a.Allocate("n-x")
	if err != nil {
		t.Fatal(err)
	}
	a2, err := newAllocator(dir)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := a2.Allocate("n-x")
	if again != ip {
		t.Fatalf("allocation not durable: %q vs %q", again, ip)
	}
	nxt, _ := a2.Allocate("n-y")
	if nxt == ip {
		t.Fatal("durable reload reused a taken address")
	}
}

func TestAllocatorFailClosedOnCorrupt(t *testing.T) {
	dir := t.TempDir()
	if _, err := newAllocator(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, allocFile)
	if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newAllocator(dir); err == nil {
		t.Fatal("expected fail-closed on corrupt allocator state")
	}
}

func TestAllocatorRejectsForeignSubnetEntries(t *testing.T) {
	dir := t.TempDir()
	if _, err := newAllocator(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, allocFile)
	if err := os.WriteFile(path, []byte(`{"subnet":"10.99.0.0/16","assigned":{"n-1":"10.99.0.1"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := newAllocator(dir)
	if err == nil {
		t.Fatal("expected fail-closed on subnet change mid-fleet")
	}
}

func TestRouterIPv4UDPRoundtrip(t *testing.T) {
	src := net.ParseIP("100.100.0.1").To4()
	dst := net.ParseIP("100.100.0.2").To4()
	payload := []byte("coordination-frame")
	pkt, err := buildIPv4UDP(src, dst, 30001, tunnelCoordPort, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkt) > tunnelMTU {
		t.Fatalf("packet %d exceeds MTU", len(pkt))
	}
	gs, gd, gsp, gdp, gpl, err := parseIPv4UDP(pkt)
	if err != nil {
		t.Fatal(err)
	}
	if !gs.Equal(src) || !gd.Equal(dst) || gsp != 30001 || gdp != tunnelCoordPort || string(gpl) != string(payload) {
		t.Fatalf("roundtrip mismatch: %v %v %d %d", gs, gd, gsp, gdp)
	}
}

func TestRouterRejectsOversized(t *testing.T) {
	big := make([]byte, tunnelMTU) // +28 headers > MTU
	if _, err := buildIPv4UDP(net.IP{100, 100, 0, 1}, net.IP{100, 100, 0, 2}, 1, 2, big); err == nil {
		t.Fatal("oversized payload accepted")
	}
}

func TestRouterDropsForeignDestination(t *testing.T) {
	r := newTunnelRouter(net.ParseIP("100.100.0.1"))
	r.attach(nil)
	// packet addressed to SOMEONE ELSE's tunnel IP must never reach the RPC
	pkt, err := buildIPv4UDP(net.ParseIP("100.100.0.2").To4(), net.ParseIP("100.100.0.9").To4(), 1, tunnelCoordPort, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if r.consume(pkt) {
		t.Fatal("foreign destination consumed")
	}
	if r.drop != 1 {
		t.Fatalf("drop counter %d, want 1", r.drop)
	}
}
