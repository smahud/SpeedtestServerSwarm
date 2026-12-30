package wgtunnel

import (
	"net"
	"sync"
	"sync/atomic"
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

	// counters (observability; atomic)
	nWG        atomic.Int64
	nSTUN      atomic.Int64
	nRelayIn   atomic.Int64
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
	}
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
	case IsRelayFrame(b):
		d.nRelayIn.Add(1)
		dst, src, inner, ok := DecodeRelayFrame(b)
		if !ok {
			return true // classified relay garbage: consumed, never native
		}
		if dst == d.selfPub {
			// Addressed to THIS node: unwrap and feed the engine with a
			// relay-route endpoint so every reply for this peer also goes
			// back through the relay (symmetric, stateless relay mode).
			cp := append([]byte(nil), inner...)
			select {
			case d.wgCh <- inPacket{data: cp, addr: addr, ep: relayEndpoint{addr: addr, dstPub: src}}:
			case <-d.wgClosed:
			default:
			}
			return true
		}
		if d.relay != nil {
			frame := append([]byte(nil), b...)
			d.relay.forward(dst, src, frame, addr, d.relayEPLook)
		} else {
			d.nRelayDrop.Add(1)
		}
		return true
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
