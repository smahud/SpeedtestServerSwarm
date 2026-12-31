package wgtunnel

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.zx2c4.com/wireguard/conn"
)

// tunnelEndpoint implementations satisfy conn.Endpoint for the shared-socket
// bind.
//
//   - plainEndpoint: a direct UDP peer address (normal WireGuard operation).
//   - relayEndpoint: a peer reached THROUGH a relay — the endpoint carries
//     the relay's real UDP address plus the destination peer's public key.
//     Every datagram the engine sends to this endpoint is wrapped in a
//     "WGR1" relay frame addressed to dstPub; the relay forwards the OPAQUE
//     encrypted datagram (it holds no private key and can never decrypt).
//
// The endpoint object flows through the engine's roaming machinery
// unchanged, so relay mode is sticky and symmetric for the whole session
// without any global state: the engine hands the same object back to
// Bind.Send, which re-wraps.

type tunnelEndpoint interface {
	conn.Endpoint
	isRelayRoute() bool
	relayDest() [KeyLen]byte
	udpAddr() *net.UDPAddr
}

// plainEndpoint is a direct peer address.
type plainEndpoint struct {
	addr *net.UDPAddr
}

func (e plainEndpoint) ClearSrc()           {}
func (e plainEndpoint) SrcToString() string { return "" }
func (e plainEndpoint) DstToString() string { return e.addr.String() }
func (e plainEndpoint) DstToBytes() []byte {
	b, _ := e.addr.AddrPort().Addr().MarshalBinary()
	return b
}
func (e plainEndpoint) DstIP() netip.Addr       { return e.addr.AddrPort().Addr() }
func (e plainEndpoint) SrcIP() netip.Addr       { return netip.Addr{} }
func (e plainEndpoint) isRelayRoute() bool      { return false }
func (e plainEndpoint) relayDest() [KeyLen]byte { return [KeyLen]byte{} }
func (e plainEndpoint) udpAddr() *net.UDPAddr   { return e.addr }
func (e plainEndpoint) String() string          { return e.addr.String() }

// relayEndpoint is a relay-routed peer: real = the RELAY's address; dstPub =
// the actual peer's WireGuard public key.
type relayEndpoint struct {
	addr   *net.UDPAddr
	dstPub [KeyLen]byte
}

func (e relayEndpoint) ClearSrc()           {}
func (e relayEndpoint) SrcToString() string { return "" }

// DstToString carries the FULL route form ("relay-addr/<dst pub hex>") so
// the engine's endpoint dump is unambiguous: V62's roaming detection
// distinguishes "engine roamed this peer DIRECT" (plain address) from "the
// live path is still the relay route" (the "/" suffix) — a plain address
// here would misclassify every healthy relay session as a direct restore.
func (e relayEndpoint) DstToString() string {
	return e.addr.String() + "/" + fmt.Sprintf("%x", e.dstPub[:])
}
func (e relayEndpoint) DstToBytes() []byte {
	b, _ := e.addr.AddrPort().Addr().MarshalBinary()
	return b
}
func (e relayEndpoint) DstIP() netip.Addr       { return e.addr.AddrPort().Addr() }
func (e relayEndpoint) SrcIP() netip.Addr       { return netip.Addr{} }
func (e relayEndpoint) isRelayRoute() bool      { return true }
func (e relayEndpoint) relayDest() [KeyLen]byte { return e.dstPub }
func (e relayEndpoint) udpAddr() *net.UDPAddr   { return e.addr }
func (e relayEndpoint) String() string {
	return e.addr.String() + "/" + fmt.Sprintf("%x", e.dstPub[:8])
}

// endpointString renders an endpoint into the textual form ParseEndpoint
// understands (the peer manager uses it in IpcSet endpoint= lines):
//
//	direct:      "host:port"
//	relay route: "host:port/<64-hex dst public key>"
func endpointString(ep tunnelEndpoint) string {
	if re, ok := ep.(relayEndpoint); ok {
		return re.addr.String() + "/" + fmt.Sprintf("%x", re.dstPub[:])
	}
	return ep.udpAddr().String()
}

// sharedBind implements conn.Bind on top of the shared native UDP socket.
// Open() does NOT create any socket: the native plane owns it. The receive
// funcs pull packets the demux classified as WireGuard; Send() writes
// through the demux (plain or relay-wrapped).
//
// CLOSE/OPEN GENERATIONS: the engine's BindUpdate calls Close() before
// every Open() (device Up/Down, listen_port changes). A close-once channel
// would kill every later receive generation — so Close() closes the
// CURRENT generation channel and Open() installs a FRESH one (the exact
// reset semantics of wireguard-go's StdNetBind).
type sharedBind struct {
	demux   *udpDemux
	selfPub [KeyLen]byte
	port    uint16

	mu     sync.Mutex
	closed chan struct{}
}

func newSharedBind(demux *udpDemux, selfPub [KeyLen]byte) *sharedBind {
	return &sharedBind{demux: demux, selfPub: selfPub, closed: make(chan struct{})}
}

// Open puts the bind into listening state. port is IGNORED on purpose — the
// actual port is the one the native plane bound (8080); the returned
// actualPort is read from the attached socket so the engine reports the
// truth.
func (b *sharedBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	b.closed = make(chan struct{}) // fresh receive generation (BindUpdate's Close must not kill it)
	b.mu.Unlock()
	actual := uint16(b.demux.wgPort)
	if c := b.currentConn(); c != nil {
		if la := c.LocalAddr(); la != nil {
			if _, p, err := net.SplitHostPort(la.String()); err == nil {
				if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
					actual = uint16(n)
				}
			}
		}
	}
	b.port = actual
	return []conn.ReceiveFunc{b.receive}, actual, nil
}

func (b *sharedBind) currentConn() *net.UDPConn {
	b.demux.mu.Lock()
	defer b.demux.mu.Unlock()
	return b.demux.sendC
}

// receive is the single ReceiveFunc: one classified datagram per call from
// the demux channel, with its endpoint object (plain or relay route).
func (b *sharedBind) receive(packets [][]byte, sizes []int, eps []conn.Endpoint) (int, error) {
	b.mu.Lock()
	closed := b.closed
	b.mu.Unlock()
	select {
	case p := <-b.demux.wgCh:
		if len(p.data) > len(packets[0]) {
			// structurally valid WireGuard but oversized for the engine
			// pool — drop silently (never reaches the native lane).
			return 0, nil
		}
		copy(packets[0], p.data)
		sizes[0] = len(p.data)
		eps[0] = p.ep
		return 1, nil
	case <-closed:
		return 0, net.ErrClosed
	case <-b.demux.wgClosed:
		return 0, net.ErrClosed
	}
}

// Send writes one or more WireGuard datagrams to ep. A relayEndpoint wraps
// each datagram in an AUTHENTICATED relay frame addressed to the real peer;
// a plain endpoint sends the datagram as-is (direct P2P — the preferred
// path).
//
// V65 WGR3 (Workstream C): when THIS node holds its ed25519 relay-sign key
// AND the DESTINATION peer's controller-signed record publishes a
// relay-sign public key, the datagram travels in a SIGNED "WGR3" frame
// (per-origin asymmetric identity — no member can forge another member's
// frames). Otherwise it falls back to the V62 "WGR2" HMAC frame (rolling
// upgrade); with neither key authorized, relay frames cannot be
// authenticated at all and are dropped rather than sent unverifiable.
func (b *sharedBind) Send(bufs [][]byte, ep conn.Endpoint) error {
	te, ok := ep.(tunnelEndpoint)
	if !ok {
		return conn.ErrWrongEndpointType
	}
	addr := te.udpAddr()
	if addr == nil {
		return errors.New("wgtunnel: nil endpoint address")
	}
	for _, buf := range bufs {
		if re, isRelay := te.(relayEndpoint); isRelay {
			// WGR3 when this node signs AND the DESTINATION peer published a
			// relay-sign key (its presence in the SIGNED snapshot is the
			// peer's WGR3 capability signal). LOCK-FREE snapshot read —
			// this runs on the engine's send goroutine, where a peer-
			// manager callback would be a lock inversion (see demux.go).
			if _, peerHas := b.demux.relaySignFor(re.dstPub); b.demux.haveSelfSignKey && peerHas {
				frame := EncodeRelay3Frame(b.selfPub, re.dstPub, b.demux.selfRelaySignPriv, time.Now(), nextRelayNonce(), buf)
				if err := b.demux.send(frame, addr); err != nil {
					return err
				}
				continue
			}
			if !b.demux.haveSelfKey {
				// no relay key authorized yet (old controller or fresh
				// snapshot pending): relay frames cannot be signed —
				// drop rather than send unverifiable traffic
				b.demux.nRelayDrop.Add(1)
				continue
			}
			frame := EncodeRelayFrame(b.selfPub, re.dstPub, b.demux.selfRelayKey, time.Now(), nextRelayNonce(), buf)
			if err := b.demux.send(frame, addr); err != nil {
				return err
			}
		} else {
			if err := b.demux.send(buf, addr); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseEndpoint builds an endpoint from its textual form. Direct:
// "host:port". Relay route: "host:port/<64-hex dst public key>".
func (b *sharedBind) ParseEndpoint(s string) (conn.Endpoint, error) {
	hostport := s
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		hostport = s[:idx]
		pubhex := strings.TrimSpace(s[idx+1:])
		var dst [KeyLen]byte
		raw, err := decodeHex(pubhex)
		if err != nil || len(raw) != KeyLen {
			return nil, fmt.Errorf("wgtunnel: bad relay route public key in endpoint %q", s)
		}
		copy(dst[:], raw)
		addr, err := net.ResolveUDPAddr("udp", hostport)
		if err != nil {
			return nil, err
		}
		return relayEndpoint{addr: addr, dstPub: dst}, nil
	}
	addr, err := net.ResolveUDPAddr("udp", hostport)
	if err != nil {
		return nil, err
	}
	return plainEndpoint{addr: addr}, nil
}

func (b *sharedBind) SetMark(mark uint32) error { return nil } // no fwmark in userspace sharing

func (b *sharedBind) BatchSize() int { return 1 }

// Close stops the CURRENT receive generation (idempotent, race-free). The
// engine observes net.ErrClosed on the next receive — the exact contract
// conn.Bind requires. A subsequent Open() installs a fresh generation.
func (b *sharedBind) Close() error {
	b.mu.Lock()
	select {
	case <-b.closed:
		// already closed
	default:
		close(b.closed)
	}
	b.mu.Unlock()
	return nil
}

// decodeHex decodes a hex string (lower or upper case).
func decodeHex(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, errors.New("wgtunnel: odd hex length")
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, ok1 := hexVal(s[i*2])
		lo, ok2 := hexVal(s[i*2+1])
		if !ok1 || !ok2 {
			return nil, errors.New("wgtunnel: bad hex digit")
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
