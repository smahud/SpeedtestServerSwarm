package wgtunnel

import (
	"crypto/ed25519"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// udpDemux mediates the native UDP 8080 socket between the OoklaServer
// native responder and the WireGuard engine (plus the in-band STUN client
// and relay frames). The native package hands every datagram to Intercept
// BEFORE its own handler; anything the classifier does not claim falls
// through untouched, byte-for-byte, with exactly one added branch on the
// native hot path and zero added copies.
//
// Socket ownership STAYS with the native plane: it binds, suspends, resumes
// and closes; the demux only borrows the *net.UDPConn for sends and never
// reads from it directly (reads happen in the native ServeUDP loop).
type udpDemux struct {
	wgPort int // the UDP port WireGuard rides (8080; the advertised port)

	mu      sync.Mutex
	conns   map[*net.UDPConn]struct{}
	sendC   *net.UDPConn // current preferred send socket (last attached)
	selfPub [KeyLen]byte

	wgCh      chan inPacket // classified WireGuard datagrams -> bind receive funcs
	stunCh    chan inPacket // STUN responses -> stun client
	wgClosed  chan struct{}
	closeOnce sync.Once

	stun        *stunClient // optional (nil when STUN is off)
	relay       *relaySvc   // optional (nil when this node is not a relay)
	relayEPLook func(pub [KeyLen]byte) *net.UDPAddr

	// V62 WG-SEC-02/03: relay-key provider — resolves a member's
	// controller-issued relay key by public key (from the SIGNED snapshot
	// specs; the SUBSYSTEM owns it). Inbound relay frames are verified
	// BEFORE any cache update or engine handoff.
	relayKeys func(pub [KeyLen]byte) ([32]byte, bool)
	// this node's OWN relay key (for signing outbound frames).
	selfRelayKey [32]byte
	haveSelfKey  bool

	// V65 WGR3 (Workstream C): per-origin ASYMMETRIC relay identity.
	//
	// The relay-SIGN public keys live in a LOCK-FREE copy-on-write snapshot
	// (atomic pointer, swapped whole on every Reconcile from the
	// controller-SIGNED member records). This is deliberately NOT a
	// callback into the peer manager: the send-side lookup runs on the
	// WIREGUARD ENGINE's send goroutine, and the peer manager holds its
	// own mutex across engine IpcSet calls (Reconcile/refreshStats) — a
	// callback there is a lock inversion that deadlocks the engine
	// (found by TestTunnelRelayFallback under the full suite; fixed by
	// design, not by narrowing a race window). The snapshot map is the
	// ONLY source for both the inbound verification and the outbound
	// format choice; a key absent from the SIGNED records never
	// verifies, and a peer absent from it keeps receiving WGR2.
	signPubs atomic.Pointer[map[[KeyLen]byte]ed25519.PublicKey]
	// this node's OWN relay-sign keypair (private signs outbound WGR3
	// frames; it never leaves the node).
	selfRelaySignPriv ed25519.PrivateKey
	haveSelfSignKey   bool

	// per-source relay-frame nonce replay cache (bounded rings; a replayed
	// nonce inside the freshness window is dropped — WG-SEC-03)
	nonceMu  sync.Mutex
	nonces   map[[KeyLen]byte][]uint64
	nonceMax int

	// counters (observability; atomic)
	nWG        atomic.Int64
	nSTUN      atomic.Int64
	nRelayIn   atomic.Int64
	nRelay3In  atomic.Int64 // V65 WGR3 frames verified+accepted (format split)
	nRelayFwd  atomic.Int64
	nRelayDrop atomic.Int64
	nNoSock    atomic.Int64
	nSend      atomic.Int64
	nSendErr   atomic.Int64
}

// inPacket is one classified datagram with its source address.
type inPacket struct {
	data []byte
	addr *net.UDPAddr
	ep   tunnelEndpoint // the endpoint object the engine should associate
}

func newUDPDemux(wgPort int, selfPub [KeyLen]byte) *udpDemux {
	return &udpDemux{
		wgPort:   wgPort,
		conns:    map[*net.UDPConn]struct{}{},
		selfPub:  selfPub,
		wgCh:     make(chan inPacket, 256),
		stunCh:   make(chan inPacket, 64),
		wgClosed: make(chan struct{}),
		nonces:   map[[KeyLen]byte][]uint64{},
		nonceMax: 256,
	}
}

// nonceReplayed records one authenticated relay frame's nonce for a source
// and reports whether it was already seen (replay).
func (d *udpDemux) nonceReplayed(src [KeyLen]byte, nonce uint64) bool {
	d.nonceMu.Lock()
	defer d.nonceMu.Unlock()
	ring := d.nonces[src]
	for _, n := range ring {
		if n == nonce {
			return true
		}
	}
	ring = append(ring, nonce)
	if len(ring) > d.nonceMax {
		ring = ring[len(ring)-d.nonceMax:]
	}
	d.nonces[src] = ring
	return false
}

// AttachUDP registers a native-bound UDP socket (the native plane's bind
// path calls it for every bound UDP port). Only the WireGuard port's
// socket becomes the SEND path — an install binding extra UDP ports
// (5060) keeps those pure Ookla lanes on the send side. Attachment across
// suspend/resume is seamless for the engine (the bind stays open; only
// the send path changes).
func (d *udpDemux) AttachUDP(port int, c *net.UDPConn) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.conns[c] = struct{}{}
	if port == d.wgPort {
		d.sendC = c
	}
}

// DetachUDP forgets a closed native UDP socket (suspend/resume/close
// path).
func (d *udpDemux) DetachUDP(c *net.UDPConn) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.conns, c)
	if d.sendC == c {
		d.sendC = nil
		for other := range d.conns {
			d.sendC = other
			break
		}
	}
}

// compile-time conformance to the native plane's hook contract.
var _ interface {
	Intercept(b []byte, addr *net.UDPAddr) bool
	AttachUDP(port int, c *net.UDPConn)
	DetachUDP(c *net.UDPConn)
} = (*udpDemux)(nil)

// Intercept classifies one inbound datagram. Returns true when the packet is
// consumed by the overlay (WireGuard / STUN / relay frame); false = the
// native OoklaServer handler processes it exactly as before.
//
// Classification order is cheapest-and-most-structured first; every class is
// a VALIDATED protocol header shape (see classify.go), never payload
// sniffing. A datagram can belong to exactly one class by construction:
// byte 0 alone separates WireGuard (0x01-0x04), STUN (0x00/0x01 + nonzero
// byte 1), relay ('W') and the ASCII Ookla lane.
func (d *udpDemux) Intercept(b []byte, addr *net.UDPAddr) bool {
	switch {
	case IsWireGuardDatagram(b):
		d.nWG.Add(1)
		// The native read loop REUSES its buffer (2048-byte udpMaxDatagram
		// slice) — every classified packet must be COPIED before crossing a
		// channel boundary. In-tunnel MTU 1420 + WG overhead keeps every
		// structurally valid datagram well under the 2048 bound.
		cp := append([]byte(nil), b...)
		select {
		case d.wgCh <- inPacket{data: cp, addr: addr, ep: plainEndpoint{addr: addr}}:
		case <-d.wgClosed:
		default: // overflow: drop rather than block the native read loop
		}
		return true
	case IsRelay3Frame(b):
		// V65 WGR3: per-origin ed25519 signature verification (identical
		// pipeline discipline: the header's keys are CLAIMS until the
		// SIGNATURE verifies against the SIGNED-record public key; an
		// unverified frame never reaches the engine, the relay forwarder,
		// or ANY cache).
		d.nRelayIn.Add(1)
		d.nRelay3In.Add(1)
		srcPub, ok := relay3FrameSrc(b)
		if !ok {
			d.nRelayDrop.Add(1)
			return true // structurally invalid: consumed, never native
		}
		srcSignPub, haveSignPub := d.relaySignFor(srcPub)
		f, ok := DecodeRelay3Frame(b, srcSignPub, time.Now())
		if !ok || !haveSignPub || d.nonceReplayed(f.src, f.nonce) {
			d.nRelayDrop.Add(1)
			return true // unauthenticated/stale/replayed: dropped
		}
		return d.relayFrameDeliver(f, b, addr)
	case IsRelayFrame(b):
		d.nRelayIn.Add(1)
		// V62 WG-SEC-02: the header's public keys are CLAIMS until the
		// sender's relay key verifies the HMAC — decode is VERIFY (an
		// unverified frame never reaches the engine, the relay forwarder,
		// or ANY cache). The unverified header is used for ONE thing only:
		// selecting the key to verify against (the map lookup itself leaks
		// nothing — an unknown key simply fails verification).
		srcPub, ok := relayFrameSrc(b)
		if !ok {
			d.nRelayDrop.Add(1)
			return true // structurally invalid: consumed, never native
		}
		srcKey, haveSrcKey := [32]byte{}, false
		if d.relayKeys != nil {
			srcKey, haveSrcKey = d.relayKeys(srcPub)
		}
		f, ok := DecodeRelayFrame(b, srcKey, time.Now())
		if !ok || !haveSrcKey || d.nonceReplayed(f.src, f.nonce) {
			d.nRelayDrop.Add(1)
			return true // unauthenticated/stale/replayed: dropped
		}
		return d.relayFrameDeliver(f, b, addr)
	case IsSTUNMessage(b):
		d.nSTUN.Add(1)
		if d.stun != nil {
			d.stun.inbound(inPacket{data: append([]byte(nil), b...), addr: addr})
		}
		return true
	default:
		return false // OoklaServer native lane — untouched
	}
}

// setRelaySignPubs swaps the ENTIRE relay-SIGN public-key snapshot (whole-map
// copy-on-write under the atomic pointer; called by Reconcile from the
// controller-SIGNED member specs — plus this node's own key).
func (d *udpDemux) setRelaySignPubs(m map[[KeyLen]byte]ed25519.PublicKey) {
	d.signPubs.Store(&m)
}

// relaySignFor resolves a member's relay-SIGN public key from the snapshot
// (LOCK-FREE read — safe on both the native read path and the engine's
// send path). ok=false when the member has published none.
func (d *udpDemux) relaySignFor(pub [KeyLen]byte) (ed25519.PublicKey, bool) {
	if m := d.signPubs.Load(); m != nil {
		if p, ok := (*m)[pub]; ok {
			return p, true
		}
	}
	return nil, false
}

// relayFrameDeliver routes ONE fully verified relay frame (WGR2 or WGR3 —
// the format is irrelevant past verification): addressed to THIS node →
// unwrap and feed the engine with a relay-route endpoint; else → hand to
// the relay forwarder (or drop when this node is not relay-capable).
func (d *udpDemux) relayFrameDeliver(f relayFrame, raw []byte, addr *net.UDPAddr) bool {
	if f.dst == d.selfPub {
		// Addressed to THIS node: unwrap and feed the engine with a
		// relay-route endpoint so every reply for this peer also goes
		// back through the relay (symmetric, stateless relay mode).
		cp := append([]byte(nil), f.datagram...)
		select {
		case d.wgCh <- inPacket{data: cp, addr: addr, ep: relayEndpoint{addr: addr, dstPub: f.src}}:
		case <-d.wgClosed:
		default:
		}
		return true
	}
	if d.relay != nil {
		frame := append([]byte(nil), raw...)
		d.relay.forward(f, frame, addr)
	} else {
		d.nRelayDrop.Add(1)
	}
	return true
}

// send writes one datagram out through the shared native socket. Used by the
// WireGuard bind, the STUN client and the relay forwarder. The send uses the
// SAME socket the native plane bound so the kernel source address matches
// what peers observe (essential for NAT mapping consistency and STUN
// correctness).
func (d *udpDemux) send(b []byte, addr *net.UDPAddr) error {
	d.mu.Lock()
	c := d.sendC
	d.mu.Unlock()
	if c == nil {
		d.nNoSock.Add(1)
		return errNoSocket
	}
	_, err := c.WriteToUDP(b, addr)
	if err != nil {
		d.nSendErr.Add(1)
	} else {
		d.nSend.Add(1)
	}
	return err
}

var errNoSocket = &net.OpError{Op: "write", Err: errNoSocketInner{}}

type errNoSocketInner struct{}

func (errNoSocketInner) Error() string {
	return "wgtunnel: native UDP socket not attached (suspended or starting)"
}

// close stops the receive path toward the engine (the bind observes
// net.ErrClosed semantics via wgClosed).
func (d *udpDemux) close() {
	d.closeOnce.Do(func() { close(d.wgClosed) })
}

// statsSnapshot returns demux counters for observability.
func (d *udpDemux) statsSnapshot() (wg, stun, relayIn, relayFwd, relayDrop, noSock, sent, sendErr int64) {
	return d.nWG.Load(), d.nSTUN.Load(), d.nRelayIn.Load(), d.nRelayFwd.Load(),
		d.nRelayDrop.Load(), d.nNoSock.Load(), d.nSend.Load(), d.nSendErr.Load()
}
