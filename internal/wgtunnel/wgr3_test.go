package wgtunnel

// wgr3_test.go — V65 Workstream C regressions: the asymmetric relay
// identity. Codec round-trips and tamper/replay/wrong-key rejections live
// in classify_test.go; here the FULL pipeline is exercised over real
// loopback UDP sockets (encode → demux.send → Intercept → signature
// verify → engine delivery), plus the durable key-file discipline.

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// wgr3Pipeline builds two demuxes on real loopback sockets (A sends, B
// receives) with B verifying A's relay-sign key.
func wgr3Pipeline(t *testing.T) (a, b *udpDemux, signPrivA ed25519.PrivateKey, signPubA ed25519.PublicKey, pubA, pubB [KeyLen]byte, addrB *net.UDPAddr) {
	t.Helper()
	connA, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connA.Close() })
	connB, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connB.Close() })
	addrB = connB.LocalAddr().(*net.UDPAddr)

	if _, err := rand.Read(pubA[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(pubB[:]); err != nil {
		t.Fatal(err)
	}
	signPubA, signPrivA, err = ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	portA := connA.LocalAddr().(*net.UDPAddr).Port
	portB := connB.LocalAddr().(*net.UDPAddr).Port
	a = newUDPDemux(portA, pubA)
	b = newUDPDemux(portB, pubB)
	a.AttachUDP(portA, connA)
	b.AttachUDP(portB, connB)
	// B resolves relay-SIGN keys exactly like the production wiring: the
	// LOCK-FREE snapshot map swapped at Reconcile from the controller-
	// SIGNED member records (here: A's key is known, C's is not — A IS a
	// member, an unknown peer never verifies).
	b.setRelaySignPubs(map[[KeyLen]byte]ed25519.PublicKey{pubA: signPubA})
	return a, b, signPrivA, signPubA, pubA, pubB, addrB
}

// wgr3Receive reads one datagram on B's socket and runs it through the
// classifier (the native plane's read-loop contract).
func wgr3Receive(t *testing.T, b *udpDemux, conn *net.UDPConn) bool {
	t.Helper()
	buf := make([]byte, 2048)
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, from, err := conn.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("B read: %v", err)
	}
	return b.Intercept(buf[:n], from)
}

func TestWGR3PipelineDeliversToEngine(t *testing.T) {
	a, b, signPrivA, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	inner := make([]byte, 64)
	inner[0] = 4 // transport-data shape (opaque to the relay)

	frame := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 42, inner)
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("WGR3 frame must be consumed by the overlay (never native)")
	}
	// the engine channel receives the inner datagram with a relay-route
	// endpoint pointing back at the sender
	select {
	case p := <-b.wgCh:
		if string(p.data) != string(inner) {
			t.Fatalf("inner datagram corrupted: %x", p.data)
		}
		re, ok := p.ep.(relayEndpoint)
		if !ok || re.dstPub != pubA {
			t.Fatalf("engine endpoint must be the relay route back to the sender: %#v", p.ep)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("verified WGR3 frame never reached the engine")
	}
}

func TestWGR3PipelineRejectsUnknownSigner(t *testing.T) {
	a, b, signPrivA, _, _, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	// a frame whose CLAIMED source is NOT a signed-record member: the
	// sign-pub lookup fails → dropped, never delivered
	var pubC [KeyLen]byte
	if _, err := rand.Read(pubC[:]); err != nil {
		t.Fatal(err)
	}
	frame := EncodeRelay3Frame(pubC, pubB, signPrivA, time.Now(), 7, []byte("opaque"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("frame consumed (dropped by the overlay, never native)")
	}
	select {
	case <-b.wgCh:
		t.Fatal("an unverified WGR3 frame must NEVER reach the engine")
	case <-time.After(300 * time.Millisecond):
	}
	if d := b.nRelayDrop.Load(); d == 0 {
		t.Fatal("drop counter must advance for an unverified frame")
	}
}

func TestWGR3PipelineRejectsWrongSignerKey(t *testing.T) {
	a, b, _, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	// a frame signed by a DIFFERENT private key than the one the record
	// publishes (the WGR2 forgery class, now impossible: the attacker
	// never holds the member's private key)
	_, attackerPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	frame := EncodeRelay3Frame(pubA, pubB, attackerPriv, time.Now(), 9, []byte("forged"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("frame consumed")
	}
	select {
	case <-b.wgCh:
		t.Fatal("a frame signed by the wrong key must NEVER reach the engine")
	case <-time.After(300 * time.Millisecond):
	}
}

func TestWGR3PipelineRejectsReplay(t *testing.T) {
	a, b, signPrivA, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	frame := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 0xC0FFEE, []byte("nonce-once"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("first delivery must succeed")
	}
	select {
	case <-b.wgCh:
	case <-time.After(2 * time.Second):
		t.Fatal("first delivery never reached the engine")
	}
	// the SAME frame again (replay): the nonce ring drops it — a signature
	// alone does not stop replay (V65-4.8 anti-replay requirement)
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("replayed frame consumed")
	}
	select {
	case <-b.wgCh:
		t.Fatal("a replayed WGR3 frame must be dropped by the nonce ring")
	case <-time.After(300 * time.Millisecond):
	}
}

func TestWGR2StillAcceptedAlongsideWGR3(t *testing.T) {
	// Rolling upgrade: a WGR2 frame from a peer with a VALID controller-
	// issued relay key still verifies while WGR3 is deployed (the mixed
	// fleet window).
	a, b, _, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	var keyA [32]byte
	for i := range keyA {
		keyA[i] = byte(i * 3)
	}
	b.relayKeys = func(pub [KeyLen]byte) ([32]byte, bool) {
		if pub == pubA {
			return keyA, true
		}
		return [32]byte{}, false
	}
	frame := EncodeRelayFrame(pubA, pubB, keyA, time.Now(), 5, []byte("legacy"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("WGR2 frame must be consumed")
	}
	select {
	case p := <-b.wgCh:
		if string(p.data) != "legacy" {
			t.Fatalf("WGR2 inner datagram corrupted: %q", p.data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("valid WGR2 frame must still reach the engine (rolling upgrade)")
	}
}

func TestRelaySignKeysFileDiscipline(t *testing.T) {
	dir := t.TempDir()
	k1, err := LoadOrCreateRelaySignKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(k1.Priv) != ed25519.PrivateKeySize || len(k1.Pub) != ed25519.PublicKeySize {
		t.Fatalf("bad key sizes: priv %d pub %d", len(k1.Priv), len(k1.Pub))
	}
	if k1.RelaySignPubBase64() == "" {
		t.Fatal("pub b64 must be non-empty")
	}
	// reload: SAME identity (never a silent second mint)
	k2, err := LoadOrCreateRelaySignKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if string(k1.Priv) != string(k2.Priv) || string(k1.Pub) != string(k2.Pub) {
		t.Fatal("reload minted a DIFFERENT identity")
	}
	// file mode must be 0600
	st, err := os.Stat(filepath.Join(dir, relaySignKeyFile))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("relay-sign key file must be 0600, got %v", st.Mode().Perm())
	}
	// corrupt file: fail closed
	if err := os.WriteFile(filepath.Join(dir, relaySignKeyFile), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateRelaySignKeys(dir); err == nil {
		t.Fatal("corrupt relay-sign identity must fail closed, never re-mint")
	}
	// ParseRelaySignPubBase64 round-trip
	parsed, err := ParseRelaySignPubBase64(k1.RelaySignPubBase64())
	if err != nil || string(parsed) != string(k1.Pub) {
		t.Fatalf("pub parse round-trip failed: %v", err)
	}
	if _, err := ParseRelaySignPubBase64("not base64!!"); err == nil {
		t.Fatal("garbage pub must fail")
	}
	if _, err := ParseRelaySignPubBase64("c2hvcnQ="); err == nil {
		t.Fatal("wrong-length pub must fail")
	}
}

// TestWGR2RejectedAfterRetirement (V66 Part 12.1 downgrade resistance):
// a peer whose controller-SIGNED spec carries a relay-SIGN key but NO
// WGR2 relay key (the retirement floor) can no longer authenticate a WGR2
// frame — its WGR3 frames still verify. This is the enforced capability
// state: "verified WGR3 support never falls back to WGR2 authentication".
func TestWGR2RejectedAfterRetirement(t *testing.T) {
	a, b, signPrivA, signPubA, pubA, pubB, addrB := wgr3Pipeline(t)
	_ = a
	_ = signPrivA
	_ = signPubA
	connB := b.sendC
	// build a WGR2 frame with a key the RECEIVER would accept for a
	// below-floor peer — but the sender's spec in the receiver's snapshot
	// is RETIRED (relay-sign present, no relay key): verification must fail.
	var legacyKeyA [32]byte
	for i := range legacyKeyA {
		legacyKeyA[i] = byte(i * 5)
	}
	// retired spec: sign key present, relay key absent (the floor state)
	b.setRelaySignPubs(map[[KeyLen]byte]ed25519.PublicKey{pubA: signPubA})
	b.relayKeys = func(pub [KeyLen]byte) ([32]byte, bool) {
		if pub == pubA {
			return [32]byte{}, false // RETIRED: no WGR2 key in the signed record
		}
		return legacyKeyA, false
	}
	frame := EncodeRelayFrame(pubA, pubB, legacyKeyA, time.Now(), 3, []byte("downgrade"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("frame consumed (dropped)")
	}
	select {
	case <-b.wgCh:
		t.Fatal("a WGR2 frame from a RETIRED (fully-WGR3) peer must be rejected — downgrade resistance")
	case <-time.After(300 * time.Millisecond):
	}
	// the same peer's WGR3 frame still verifies and delivers
	f3 := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 4, []byte("wgr3-ok"))
	if err := a.send(f3, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("frame consumed")
	}
	select {
	case p := <-b.wgCh:
		if string(p.data) != "wgr3-ok" {
			t.Fatalf("unexpected payload: %q", p.data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the retired peer's WGR3 frame must still be accepted")
	}
}

// TestWGR2AcceptedDuringRollingUpgrade (V66 Part 12.2 mixed-version): a
// peer whose spec carries BOTH keys (the transition window) accepts WGR2
// toward/from below-floor peers — the rolling upgrade never strands relay
// coordination while the fleet is mixed.
func TestWGR2AcceptedDuringRollingUpgrade(t *testing.T) {
	a, b, _, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	var keyA [32]byte
	for i := range keyA {
		keyA[i] = byte(i)
	}
	// transition state: sign key present AND relay key present
	b.setRelaySignPubs(map[[KeyLen]byte]ed25519.PublicKey{pubA: signStub(t)})
	b.relayKeys = func(pub [KeyLen]byte) ([32]byte, bool) {
		if pub == pubA {
			return keyA, true // still issued (below floor)
		}
		return [32]byte{}, false
	}
	frame := EncodeRelayFrame(pubA, pubB, keyA, time.Now(), 5, []byte("transition"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("frame consumed")
	}
	select {
	case p := <-b.wgCh:
		if string(p.data) != "transition" {
			t.Fatalf("unexpected payload: %q", p.data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WGR2 must remain valid during the rolling-upgrade window")
	}
}

// signStub returns a throwaway ed25519 public key for spec filling.
func signStub(t *testing.T) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub
}

// --- V66 Part 12.3: network identity binding (adversarial) ---

func TestWGR3RejectedAfterMembershipRevocation(t *testing.T) {
	// A's sign key is in B's snapshot → the frame verifies. Then the
	// controller-SIGNED snapshot swaps WITHOUT A (revocation/leave): the
	// verification key vanishes and a FRESH frame (new nonce — the replay
	// ring is not the rejector) from A's key is dropped. Revoked members
	// cannot keep relaying on a previously-valid key.
	a, b, signPrivA, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	frame1 := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 3001, []byte("member"))
	if err := a.send(frame1, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("pre-revocation frame must be consumed")
	}
	select {
	case <-b.wgCh:
	case <-time.After(2 * time.Second):
		t.Fatal("pre-revocation delivery must reach the engine")
	}
	// revocation: the next signed snapshot carries no key for A
	b.setRelaySignPubs(map[[KeyLen]byte]ed25519.PublicKey{})
	frame2 := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 3002, []byte("revoked"))
	if err := a.send(frame2, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("post-revocation frame consumed")
	}
	select {
	case <-b.wgCh:
		t.Fatal("a frame from a REVOKED member must NEVER reach the engine")
	case <-time.After(300 * time.Millisecond):
	}
	if d := b.nRelayDrop.Load(); d < 1 {
		t.Fatal("the revocation drop must be counted (observable)")
	}
}

func TestWGR3CrossNetworkIsolation(t *testing.T) {
	// The same legitimately-attested member key pair (C, signed by ITS
	// controller in network N2) is INVISIBLE to network N1's B — WGR3
	// acceptance is bound to the controller-SIGNED membership snapshot of
	// the RECEIVING network, never to key validity alone (network identity
	// binding). A second network accepting C does not open N1.
	a, b, signPrivA, _, pubA, pubB, addrB := wgr3Pipeline(t)
	connB := b.sendC
	// C: a fully legitimate N2 member with its own attested sign key
	_, signPrivC, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var pubC [KeyLen]byte
	if _, err := rand.Read(pubC[:]); err != nil {
		t.Fatal(err)
	}
	// network N1's B knows ONLY A's key (its controller never signed C in)
	// N1: C's frame (correctly signed by C's own attested key) — rejected
	frame := EncodeRelay3Frame(pubC, pubB, signPrivC, time.Now(), 3003, []byte("cross-net"))
	if err := a.send(frame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("cross-network frame consumed")
	}
	select {
	case <-b.wgCh:
		t.Fatal("a frame from a member of ANOTHER network must NEVER reach N1's engine")
	case <-time.After(300 * time.Millisecond):
	}
	// sanity: N1 still works — a frame signed by the key N1's controller
	// DID publish (A's key) verifies. The isolation is membership-snapshot
	// bound, not key-algorithm-bound.
	okFrame := EncodeRelay3Frame(pubA, pubB, signPrivA, time.Now(), 3004, []byte("same-net"))
	if err := a.send(okFrame, addrB); err != nil {
		t.Fatal(err)
	}
	if !wgr3Receive(t, b, connB) {
		t.Fatal("same-network frame consumed")
	}
	select {
	case <-b.wgCh:
	case <-time.After(2 * time.Second):
		t.Fatal("same-network frame must verify and deliver")
	}
}

// --- V66 Part 12.5: coordination-only negative evidence ---

func TestTunnelRouterRefusesNonCoordinationPayload(t *testing.T) {
	// The in-tunnel plane is COORDINATION-ONLY by construction: a packet
	// whose destination is not THIS node's tunnel IP, or whose UDP port is
	// not the coordination port, is DROPPED with a counter — even a
	// fully-authenticated member cannot use the encrypted overlay as a
	// measurement-payload transit (the zero-relay invariant holds inside
	// the tunnel too).
	r := newTunnelRouter(net.ParseIP("100.64.0.1"))
	own := net.ParseIP("100.64.0.1")
	// (a) wrong destination: addressed to a PUBLIC internet IP
	pubDst := net.ParseIP("203.0.113.50")
	pktPub, err := buildIPv4UDP(own, pubDst, 40000, tunnelCoordPort, []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if r.consume(pktPub) {
		t.Fatal("a packet addressed to a public IP must be dropped by the in-tunnel router")
	}
	// (b) wrong port: addressed to US but to a non-coordination port (the
	// arbitrary-payload transit class)
	pktPort, err := buildIPv4UDP(own, own, 40000, 53, []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if r.consume(pktPort) {
		t.Fatal("a packet to a non-coordination port must be dropped")
	}
	// (c) garbage (not even IPv4+UDP)
	if r.consume([]byte("not a packet")) {
		t.Fatal("garbage must be dropped")
	}
	// the drops are OBSERVABLE (counters, not silent)
	r.mu.Lock()
	drops := r.drop
	r.mu.Unlock()
	if drops < 3 {
		t.Fatalf("every refused packet must advance the drop counter, got %d", drops)
	}
	// (d) the coordination plane itself is still served: dst=own,
	// port=coord, with an attached RPC — consumed (true) even with a
	// garbage RPC chunk (reassembly drops it later, transport-layer).
	rpc := newTunnelRPC(nil, r, nil, nil)
	r.attach(rpc)
	pktOK, err := buildIPv4UDP(own, own, 40000, tunnelCoordPort, []byte("chunk"))
	if err != nil {
		t.Fatal(err)
	}
	if !r.consume(pktOK) {
		t.Fatal("a coordination-plane packet must be consumed by the router")
	}
}
