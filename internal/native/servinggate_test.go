package native

// servinggate_test.go — F02 fail-closed serving gate (negative + positive
// proofs): with a gate wired and closed, EVERY measurement entry path is
// refused — TCP conns close with ZERO bytes readable before any client
// input is consumed (the gate must not depend on client bytes), UDP loss
// datagrams are dropped, and the TLS lane never completes a handshake.
// With the gate open, the same lanes serve exactly as ungated. The gate
// applies at accept time only (mid-session migration is out of scope by
// design: the wire shape is the admission-refusal silent close).

import (
	"bufio"
	"crypto/tls"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// gatedServer is a serveOne-style TCP fixture with a serving gate whose
// open/closed state is an atomic bool (runtime-toggleable) plus a memSink
// capturing the structured events.
func gatedServer(t *testing.T, open *atomic.Bool, reason string, mutate func(*Config)) (int, *Server, *memSink, func()) {
	t.Helper()
	sink := &memSink{}
	cfg := Config{
		ServingGate: func() (bool, string) { return open.Load(), reason },
		MetricsSink: sink,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	s, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	return port, s, sink, func() { ln.Close() }
}

// TestServingGateRefusesTCP: with the gate closed, a dialed connection is
// closed with ZERO bytes readable — EOF arrives without the server ever
// consuming client input (the client writes nothing at all), and the
// serving_gate refusal event is emitted to the metrics sink.
func TestServingGateRefusesTCP(t *testing.T) {
	open := atomic.Bool{} // closed
	port, _, sink, stop := gatedServer(t, &open, "no-lease", nil)
	defer stop()

	c := dialTo(t, port)
	defer c.Close()
	// deliberately NO write: the gate decision must not depend on any
	// client bytes.
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	n, err := c.Read(buf)
	if n != 0 {
		t.Fatalf("gate must close with zero bytes; got %q", buf[:n])
	}
	if err != io.EOF {
		t.Fatalf("gate must close the connection (immediate EOF); read err = %v", err)
	}
	// the refusal is visible in the structured event stream
	evs := sink.find(EventServingGate)
	if len(evs) == 0 {
		t.Fatalf("no %s event emitted", EventServingGate)
	}
	e := evs[len(evs)-1]
	if e["allowed"] != false || e["reason"] != "no-lease" {
		t.Fatalf("gate event = %v (want allowed=false reason=no-lease)", e)
	}
	if e["ip"] != "127.0.0.1" {
		t.Fatalf("gate event ip = %v (want the remote endpoint)", e["ip"])
	}
}

// TestServingGateRefusesUDP: with the gate closed, a valid 5-field LOSS
// echo datagram gets NO answer within 500 ms; opening the gate makes the
// SAME datagram answer RECV (positive control).
func TestServingGateRefusesUDP(t *testing.T) {
	open := atomic.Bool{} // closed
	s, err := NewServer(Config{
		ServingGate: func() (bool, string) { return open.Load(), "no-lease" },
	})
	if err != nil {
		t.Fatal(err)
	}
	uuid := "ABCDEF12-3456-7890-ABCD-EF1234567890"
	s.registerSession(uuid, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 5555})
	c, cl := udpPair(t)
	defer c.Close()
	defer cl.Close()
	go s.ServeUDP(c)

	msg := []byte("LOSS 111 7 " + uuid + " 222\n")
	if _, err := cl.WriteToUDP(msg, c.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	// closed: no RECV answer within 500 ms (the datagram is dropped)
	cl.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	buf := make([]byte, 128)
	if n, _, err := cl.ReadFromUDP(buf); err == nil {
		t.Fatalf("gate closed: UDP must not answer; got %q", buf[:n])
	}
	// open (positive control): the same datagram answers RECV
	open.Store(true)
	if _, err := cl.WriteToUDP(msg, c.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	n, rerr := c2read(cl, buf)
	if rerr != nil {
		t.Fatalf("gate open: UDP echo failed: %v", rerr)
	}
	if got := string(buf[:n]); got != "RECV 7 222 [1 7 0]\n" {
		t.Fatalf("gate open: UDP echo = %q", got)
	}
}

// TestServingGateAllowsWhenOpen: with the gate open, normal measurement
// traffic serves (GETIP roundtrip).
func TestServingGateAllowsWhenOpen(t *testing.T) {
	open := atomic.Bool{}
	open.Store(true)
	port, _, _, stop := gatedServer(t, &open, "ok", nil)
	defer stop()

	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "GETIP\n"); got != "YOURIP 127.0.0.1\n" {
		t.Fatalf("GETIP with open gate -> %q", got)
	}
}

// TestServingGateTogglesAtRuntime: the gate is consulted per accepted
// connection — open serves, a later flip to closed refuses the NEXT
// accepted connection with zero bytes, and flipping open again restores
// serving. (Mid-session migration is intentionally out of scope: the gate
// applies at accept time only.)
func TestServingGateTogglesAtRuntime(t *testing.T) {
	open := atomic.Bool{}
	open.Store(true)
	port, _, _, stop := gatedServer(t, &open, "no-active-fabric-lease", nil)
	defer stop()

	// open: serves
	c1 := dialTo(t, port)
	if got := roundTrip(t, c1, "GETIP\n"); got != "YOURIP 127.0.0.1\n" {
		t.Fatalf("GETIP (open) -> %q", got)
	}
	c1.Close()

	// closed: the NEXT accepted connection closes with zero bytes
	open.Store(false)
	c2 := dialTo(t, port)
	defer c2.Close()
	c2.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	n, err := c2.Read(buf)
	if n != 0 || err != io.EOF {
		t.Fatalf("gate closed mid-runtime: want zero-byte EOF close; got n=%d err=%v", n, err)
	}

	// open again: new connections serve
	open.Store(true)
	c3 := dialTo(t, port)
	defer c3.Close()
	if got := roundTrip(t, c3, "GETIP\n"); got != "YOURIP 127.0.0.1\n" {
		t.Fatalf("GETIP (re-opened) -> %q", got)
	}
}

// TestServingGateTLSRefused: with TLS configured and the gate closed, the
// TLS ClientHello never reaches a handshake (the connection is closed
// before the gate's downstream first-read/TLS lane); with the gate open
// the same fixture completes the handshake and answers (positive control).
func TestServingGateTLSRefused(t *testing.T) {
	cert := selfSignedCert(t, []string{"speedtest.test", "localhost", "127.0.0.1"})
	open := atomic.Bool{} // closed
	port, _, _, stop := gatedServer(t, &open, "no-lease", func(cfg *Config) {
		cfg.TLSCert = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	})
	defer stop()
	serverAddr := "127.0.0.1:" + itoa(int64(port))

	// closed: the handshake must fail (connection closed before handshake)
	raw, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	raw.SetDeadline(time.Now().Add(3 * time.Second))
	tc := tls.Client(raw, &tls.Config{
		ServerName: "speedtest.test", InsecureSkipVerify: true, MinVersion: tls.VersionTLS12,
	})
	if err := tc.Handshake(); err == nil {
		t.Fatalf("gate closed: TLS handshake must be refused (completed instead)")
	}
	tc.Close()

	// open (positive control): same fixture serves TLS NetGauge
	open.Store(true)
	raw2, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("dial (open): %v", err)
	}
	defer raw2.Close()
	tc2 := tls.Client(raw2, &tls.Config{
		ServerName: "speedtest.test", InsecureSkipVerify: true, MinVersion: tls.VersionTLS12,
	})
	tc2.SetDeadline(time.Now().Add(5 * time.Second))
	if err := tc2.Handshake(); err != nil {
		t.Fatalf("gate open: TLS handshake failed: %v", err)
	}
	if _, err := tc2.Write([]byte("GETIP\n")); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(tc2).ReadString('\n')
	if err != nil || line != "YOURIP 127.0.0.1\n" {
		t.Fatalf("gate open: TLS GETIP -> %q err=%v", line, err)
	}
}
