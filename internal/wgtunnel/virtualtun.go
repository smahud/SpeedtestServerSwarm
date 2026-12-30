package wgtunnel

import (
	"errors"
	"net"
	"os"
	"sync"

	"golang.zx2c4.com/wireguard/tun"
)

// virtualTUN is a fully in-process tun.Device: the "tunnel interface" of the
// coordination overlay lives INSIDE the daemon. No kernel TUN device is
// opened, no interface is created, no route is touched — the decrypted
// plaintext packets written by the wireguard-go engine are delivered to this
// device and consumed by the in-process router (router.go); outbound
// coordination payloads are injected through Read. This is what makes the
// overlay safe on any VPS (including LXC containers where kernel tunnel
// modules are unavailable, V54 evidence) and why the subsystem can never
// disturb the host's default route or measurement plane.
type virtualTUN struct {
	mtu       int
	name      string
	events    chan tun.Event
	closeOnce sync.Once
	closed    chan struct{}

	mu  sync.Mutex
	rx  chan []byte // engine -> router (decrypted inbound packets)
	tx  chan []byte // router -> engine (outbound plaintext packets)
	err error
}

// newVirtualTUN builds the in-process device. MTU must fit the coordination
// framing budget (RPC chunks are sized below it).
func newVirtualTUN(mtu int) *virtualTUN {
	if mtu <= 0 {
		mtu = tunnelMTU
	}
	return &virtualTUN{
		mtu:    mtu,
		name:   "swarmwg0",
		events: make(chan tun.Event, 8),
		closed: make(chan struct{}),
		rx:     make(chan []byte, 128),
		tx:     make(chan []byte, 128),
	}
}

// up signals EventUp exactly once (the device starts "up" from the engine's
// perspective; there is no kernel link state to wait for).
func (t *virtualTUN) up() {
	select {
	case t.events <- tun.EventUp:
	default:
	}
}

// Read implements tun.Device: the engine's RoutineReadFromTUN reads outbound
// plaintext IP packets here and encrypts them to the peer owning dstIP.
func (t *virtualTUN) Read(bufs [][]byte, sizes []int, offset int) (n int, err error) {
	select {
	case p := <-t.tx:
		if offset+len(p) > len(bufs[0]) {
			return 0, errors.New("wgtunnel: tun read: packet larger than buffer")
		}
		copy(bufs[0][offset:], p)
		sizes[0] = len(p)
		return 1, nil
	case <-t.closed:
		return 0, os.ErrClosed
	}
}

// Write implements tun.Device: the engine writes DECRYPTED inbound IP
// packets here; the in-process router consumes them via readInbound.
func (t *virtualTUN) Write(bufs [][]byte, offset int) (n int, err error) {
	select {
	case <-t.closed:
		return 0, os.ErrClosed
	default:
	}
	for i, b := range bufs {
		p := make([]byte, len(b)-offset)
		copy(p, b[offset:])
		select {
		case t.rx <- p:
		case <-t.closed:
			return i, os.ErrClosed
		}
	}
	return len(bufs), nil
}

// writeOutbound enqueues one plaintext IP packet for the engine to encrypt
// (router -> engine). Returns false when the device is closed.
func (t *virtualTUN) writeOutbound(p []byte) bool {
	select {
	case t.tx <- p:
		return true
	case <-t.closed:
		return false
	}
}

func (t *virtualTUN) MTU() (int, error) { return t.mtu, nil }

func (t *virtualTUN) Name() (string, error) { return t.name, nil }

func (t *virtualTUN) Events() <-chan tun.Event { return t.events }

func (t *virtualTUN) BatchSize() int { return 1 }

func (t *virtualTUN) File() *os.File { return nil }

func (t *virtualTUN) Close() error {
	t.closeOnce.Do(func() {
		close(t.closed)
	})
	return nil
}

// ensure net.Addr helper used by the router compiles in this file's
// dependency set (kept local; the router converts UDPAddr values).
var _ net.Addr = (*net.UDPAddr)(nil)
