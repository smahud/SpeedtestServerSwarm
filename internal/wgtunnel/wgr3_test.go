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
