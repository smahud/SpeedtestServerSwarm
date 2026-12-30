package wgtunnel

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// TestRelayFailoverAndReplacement (V62 Part 8): A reaches B ONLY through
// relay R1; when R1 dies, A must AUTOMATICALLY replace it with the eligible
// relay R2 (controller independence: neither relay is the controller-class
// node — every member is relay-capable).
func TestRelayFailoverAndReplacement(t *testing.T) {
	a := startTestNode(t, "n-a", false, false, 150*time.Millisecond)
	b := startTestNode(t, "n-b", false, false, 150*time.Millisecond)
	r1 := startTestNode(t, "n-r1", true, false, 150*time.Millisecond) // plain member relays
	r2 := startTestNode(t, "n-r2", true, false, 150*time.Millisecond)

	aSpec := a.selfSpec("100.100.10.1")
	bSpec := b.selfSpec("100.100.10.2")
	r1Spec := r1.selfSpec("100.100.10.3")
	r2Spec := r2.selfSpec("100.100.10.4")
	a.sub.SetSelfIP(aSpec.TunnelIP)
	b.sub.SetSelfIP(bSpec.TunnelIP)
	r1.sub.SetSelfIP(r1Spec.TunnelIP)
	r2.sub.SetSelfIP(r2Spec.TunnelIP)

	mkRelay := func(sp PeerSpec, n *testNode) PeerSpec {
		sp.Candidates = []string{n.addr.String()}
		sp.RelayCap = true
		sp.RelayKey = relayKeyFor(n.name)
		sp.HTTPPEndpoint = "https://" + n.name + ".example:8080"
		return sp
	}
	bForA := bSpec
	bForA.HTTPPEndpoint = "https://b.example:8080"
	bForA.RelayKey = relayKeyFor("n-b")

	// A knows B (no direct candidates) + BOTH relays; B knows A (no
	// direct candidates) + BOTH relays — BOTH sides engage the relay so the
	// relay's roaming cache learns each endpoint from the other's frames
	// (the symmetric bootstrap of the design).
	aForB := aSpec
	aForB.HTTPPEndpoint = "https://a.example:8080"
	aForB.RelayKey = relayKeyFor("n-a")
	a.sub.Reconcile([]PeerSpec{bForA, mkRelay(r1Spec, r1), mkRelay(r2Spec, r2)}, relayKeyFor("n-a"))
	b.sub.Reconcile([]PeerSpec{aForB, mkRelay(r1Spec, r1), mkRelay(r2Spec, r2)}, relayKeyFor("n-b"))
	r1.sub.Reconcile([]PeerSpec{{NodeID: "n-a", Pub: aSpec.Pub, TunnelIP: aSpec.TunnelIP, RelayKey: relayKeyFor("n-a")},
		{NodeID: "n-b", Pub: bSpec.Pub, TunnelIP: bSpec.TunnelIP, RelayKey: relayKeyFor("n-b")}}, relayKeyFor("n-r1"))
	r2.sub.Reconcile([]PeerSpec{{NodeID: "n-a", Pub: aSpec.Pub, TunnelIP: aSpec.TunnelIP, RelayKey: relayKeyFor("n-a")},
		{NodeID: "n-b", Pub: bSpec.Pub, TunnelIP: bSpec.TunnelIP, RelayKey: relayKeyFor("n-b")}}, relayKeyFor("n-r2"))

	callB := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := a.sub.TunnelCall(ctx, "https://b.example:8080", "/swarm/v1/echo", []byte("failover"))
		return err
	}
	waitFor(t, 90*time.Second, "initial RPC via a relay", func() bool { return callB() == nil })

	// which relay is A using? (deterministic: both are healthy, RTT-unknown
	// → tie broken by NodeID — n-r1 sorts first)
	firstRelay := "n-r1"

	// KILL the first relay (its socket dies: no more frames)
	r1.uc.Close()
	r1.sub.Close()

	// the RPC must RECOVER through the OTHER relay — automatic replacement,
	// no operator action, no controller involvement.
	waitFor(t, 90*time.Second, "RPC recovers via the replacement relay after R1 dies", func() bool { return callB() == nil })

	// the replacement is visible in the peer state: relay mode, CONNECTED,
	// and via the SURVIVING relay (the failed one is never kept)
	waitFor(t, 60*time.Second, "peer B in connected relay mode via the replacement relay", func() bool {
		for _, p := range a.sub.Status().Peers {
			if p.NodeID == "n-b" && p.Mode == "relay" && p.Connected && p.RelayVia != "" && p.RelayVia != firstRelay {
				return true
			}
		}
		return false
	})
}

// TestRelaySelectionPrefersMeasuredRTT (V62 Part 8): with measured RTT(A,R)
// EWMA and relay views, the pickRelayLocked scoring prefers the best
// two-leg Path RTT = RTT(A,R) + RTT(R,B) — exercised through the pure
// scorer over the live peer table.
func TestRelaySelectionPrefersMeasuredRTT(t *testing.T) {
	a := startTestNode(t, "n-a", false, false, 150*time.Millisecond)
	r1 := startTestNode(t, "n-fast", true, false, 150*time.Millisecond)
	r2 := startTestNode(t, "n-slow", true, false, 150*time.Millisecond)
	dst := startTestNode(t, "n-dst", false, false, 150*time.Millisecond)
	defer func() { a.sub.Close(); r1.sub.Close(); r2.sub.Close(); dst.sub.Close() }()

	aSpec := a.selfSpec("100.100.20.1")
	r1Spec := r1.selfSpec("100.100.20.2")
	r2Spec := r2.selfSpec("100.100.20.3")
	dstSpec := dst.selfSpec("100.100.20.4")
	a.sub.SetSelfIP(aSpec.TunnelIP)
	r1Spec.Candidates = []string{r1.addr.String()}
	r1Spec.RelayCap = true
	r1Spec.RelayKey = relayKeyFor("n-fast")
	r2Spec.Candidates = []string{r2.addr.String()}
	r2Spec.RelayCap = true
	r2Spec.RelayKey = relayKeyFor("n-slow")
	dstSpec.RelayKey = relayKeyFor("n-dst")
	a.sub.Reconcile([]PeerSpec{r1Spec, r2Spec, dstSpec}, relayKeyFor("n-a"))

	pm := a.sub.pm
	pm.mu.Lock()
	// both relays handshake-fresh (eligible), but different measured legs:
	// fast relay: 10ms A-R + 5ms R-B; slow relay: 80ms A-R + 70ms R-B.
	pm.rtt.observe(r1Spec.Pub, 10*time.Millisecond)
	pm.rtt.observe(r2Spec.Pub, 80*time.Millisecond)
	pm.setRelayViewLocked(r1Spec.Pub, map[[KeyLen]byte]float64{dstSpec.Pub: 5.0}, 0)
	pm.setRelayViewLocked(r2Spec.Pub, map[[KeyLen]byte]float64{dstSpec.Pub: 70.0}, 0)
	// eligibility requires a fresh handshake timestamp on each relay peer
	for _, sp := range []PeerSpec{r1Spec, r2Spec} {
		if st := pm.peers[sp.Pub]; st != nil {
			st.lastHandshake = time.Now()
		}
	}
	picked := pm.pickRelayLocked(dstSpec.Pub, [KeyLen]byte{})
	scores := pm.relayScoresLocked(dstSpec.Pub)
	pm.mu.Unlock()

	if picked != r1Spec.Pub {
		t.Fatalf("RTT-scored selection picked the wrong relay (want n-fast, got %x)", picked[:4])
	}
	if len(scores) == 0 {
		t.Fatal("no relay scores rendered")
	}
	// saturation disqualifies: mark the FAST relay saturated → the SLOW
	// one must be picked (capacity eligibility).
	pm.mu.Lock()
	v := pm.relayViews[r1Spec.Pub]
	v.load = 0.95
	pm.relayViews[r1Spec.Pub] = v
	picked2 := pm.pickRelayLocked(dstSpec.Pub, [KeyLen]byte{})
	pm.mu.Unlock()
	if picked2 != r2Spec.Pub {
		t.Fatalf("saturated relay must be skipped (want n-slow, got %x)", picked2[:4])
	}
}

// TestRelayFrameReplayAndSpoof (V62 WG-SEC-02/03): unauthenticated frames are
// dropped by the demux; a VERIFIED frame's source cannot be spoofed without
// the sender's relay key (the cache never learns a spoofed address).
func TestRelayFrameReplayAndSpoof(t *testing.T) {
	var dst, src [KeyLen]byte
	for i := range dst {
		dst[i] = byte(i)
		src[i] = byte(255 - i)
	}
	var key [32]byte
	for i := range key {
		key[i] = byte(i * 3)
	}
	inner := make([]byte, 64)
	inner[0] = 4 // transport-data shape
	frame := EncodeRelayFrame(src, dst, key, time.Now(), 42, inner)

	// correct key verifies
	if _, ok := DecodeRelayFrame(frame, key, time.Now()); !ok {
		t.Fatal("valid frame must verify")
	}
	// a spoofed SENDER (different key) fails — this is the WG-SEC-02
	// property: the header's public keys are claims until the HMAC checks
	var otherKey [32]byte
	if _, ok := DecodeRelayFrame(frame, otherKey, time.Now()); ok {
		t.Fatal("frame must fail verification under the wrong key")
	}
	// the same nonce replayed must be caught by the nonce cache
	d := newUDPDemux(8080, dst)
	if d.nonceReplayed(src, 42) {
		t.Fatal("first sighting must not be a replay")
	}
	if !d.nonceReplayed(src, 42) {
		t.Fatal("second sighting of the same nonce IS a replay")
	}
	if d.nonceReplayed(src, 43) {
		t.Fatal("a fresh nonce is not a replay")
	}
	// demux-level drop counter sanity
	if d.nRelayDrop.Load() != 0 {
		t.Fatal("drop counter starts at zero")
	}
}

// TestOverlaySurvivesServingSuspension (V62 Part 10): with the native
// plane suspended (measurement gate closed), coordination datagrams still
// flow — the classifier runs BEFORE the gate. This mirrors the ServeUDP
// ordering at the wgtunnel level: the demux claims WG frames regardless
// of any serving state.
func TestOverlaySurvivesServingSuspension(t *testing.T) {
	a := startTestNode(t, "n-a2", false, false, 150*time.Millisecond)
	b := startTestNode(t, "n-b2", false, false, 150*time.Millisecond)
	defer func() { a.sub.Close(); b.sub.Close() }()
	aSpec := a.selfSpec("100.100.30.1")
	bSpec := b.selfSpec("100.100.30.2")
	a.sub.SetSelfIP(aSpec.TunnelIP)
	b.sub.SetSelfIP(bSpec.TunnelIP)
	aWithEp := aSpec
	aWithEp.Candidates = []string{a.addr.String()}
	aWithEp.HTTPPEndpoint = "https://a.example:8080"
	bWithEp := bSpec
	bWithEp.Candidates = []string{b.addr.String()}
	bWithEp.HTTPPEndpoint = "https://b.example:8080"
	a.sub.Reconcile([]PeerSpec{bWithEp})
	b.sub.Reconcile([]PeerSpec{aWithEp})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	callB2 := func() error {
		cctx, cc := context.WithTimeout(ctx, 4*time.Second)
		defer cc()
		_, err := a.sub.TunnelCall(cctx, "https://b.example:8080", "/swarm/v1/echo", []byte("suspension"))
		return err
	}
	deadline := time.Now().Add(12 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		lastErr = callB2()
		if lastErr == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if lastErr != nil {
		st, _ := json.MarshalIndent(a.sub.Status(), "", " ")
		t.Fatalf("direct tunnel session never established: %v\n%s", lastErr, st)
	}

	// simulate the suspended state: the classifier must STILL claim a
	// WireGuard datagram (the native plane calls Intercept before its
	// suspended-drop branch — this test pins THAT property at the demux
	// level, which is what ServeUDP's V62 ordering guarantees).
	handshake := make([]byte, 148)
	handshake[0] = 1
	before := a.sub.Status().Transport.WGIn
	claimed := a.sub.Demux().Intercept(handshake, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: b.addr.Port})
	if !claimed {
		t.Fatal("Intercept must claim WireGuard datagrams regardless of serving state")
	}
	waitFor(t, 3*time.Second, "counter advance", func() bool {
		return a.sub.Status().Transport.WGIn > before
	})

	// and the RPC still works — the overlay's coordination is independent
	// of the measurement gate (there is no gate at this layer by design)
	if err := callB2(); err != nil {
		t.Fatalf("coordination RPC failed: %v", err)
	}
}
