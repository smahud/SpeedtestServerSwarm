package wgtunnel

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
)

// The in-process IP layer. The virtual TUN carries ordinary IPv4+UDP packets
// between the wireguard-go engine and the in-process router:
//
//   outbound: tunnelRouter.send(dstTunnelIP, payload)
//             -> IPv4(src=ownTunnelIP, dst=peerTunnelIP) + UDP(src=ephemeral,
//                dst=tunnelCoordPort) -> virtualTUN.writeOutbound -> engine
//                encrypts (AllowedIPs routes dst to the right peer)
//
//   inbound:  engine decrypts -> virtualTUN (Write) -> router consumes:
//             dst must equal THIS node's tunnel IP and the UDP port must be
//             the coordination port -> RPC frame reassembly -> handler.
//
// The engine performs its own AllowedIPs filtering (each peer is configured
// with exactly /32 of its tunnel IP), so a peer cannot spoof another
// peer's address inside the tunnel: a decrypted packet claiming a forged
// source is still attributed to the peer session that carried it, and a
// destination outside our /32 is dropped here.

// tunnelCoordPort is the UDP destination port of the coordination RPC
// INSIDE the tunnel (symmetry with the public 8080 plane).
const tunnelCoordPort = 8080

// tunnelMTU is the in-tunnel MTU (IPv4-friendly, no IP fragmentation:
// coordination RPC chunks are sized below it).
const tunnelMTU = 1420

// buildIPv4UDP constructs one IPv4+UDP packet around payload. Total length
// must stay <= tunnelMTU (the RPC layer chunks; this constructor refuses
// oversized payloads).
func buildIPv4UDP(src, dst net.IP, srcPort, dstPort int, payload []byte) ([]byte, error) {
	total := 20 + 8 + len(payload)
	if total > tunnelMTU {
		return nil, fmt.Errorf("wgtunnel: in-tunnel packet %d > MTU %d", total, tunnelMTU)
	}
	p := make([]byte, total)
	p[0] = 0x45 // IPv4, IHL 5
	p[1] = 0
	binary.BigEndian.PutUint16(p[2:4], uint16(total))
	binary.BigEndian.PutUint16(p[4:6], 0)      // id
	binary.BigEndian.PutUint16(p[6:8], 0x4000) // DF
	p[8] = 64
	p[9] = 17                               // UDP
	binary.BigEndian.PutUint16(p[10:12], 0) // checksum: zero is VALID for IPv4
	copy(p[12:16], src.To4())
	copy(p[16:20], dst.To4())
	off := 20
	binary.BigEndian.PutUint16(p[off:off+2], uint16(srcPort))
	binary.BigEndian.PutUint16(p[off+2:off+4], uint16(dstPort))
	binary.BigEndian.PutUint16(p[off+4:off+6], uint16(8+len(payload)))
	binary.BigEndian.PutUint16(p[off+6:off+8], 0) // UDP checksum 0 (allowed for IPv4)
	copy(p[off+8:], payload)
	return p, nil
}

// parseIPv4UDP extracts the payload of an IPv4+UDP packet plus its ports.
func parseIPv4UDP(p []byte) (src net.IP, dst net.IP, srcPort, dstPort int, payload []byte, err error) {
	if len(p) < 28 {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: short in-tunnel packet")
	}
	if p[0]>>4 != 4 {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: non-IPv4 in-tunnel packet")
	}
	ihl := int(p[0]&0x0f) * 4
	if ihl < 20 || len(p) < ihl+8 {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: bad IPv4 header in-tunnel")
	}
	total := int(binary.BigEndian.Uint16(p[2:4]))
	if total > len(p) {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: truncated in-tunnel packet")
	}
	if p[9] != 17 {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: non-UDP in-tunnel packet")
	}
	src = net.IPv4(p[12], p[13], p[14], p[15])
	dst = net.IPv4(p[16], p[17], p[18], p[19])
	srcPort = int(binary.BigEndian.Uint16(p[ihl : ihl+2]))
	dstPort = int(binary.BigEndian.Uint16(p[ihl+2 : ihl+4]))
	ulen := int(binary.BigEndian.Uint16(p[ihl+4 : ihl+6]))
	if ihl+ulen > total {
		return nil, nil, 0, 0, nil, errors.New("wgtunnel: bad UDP length in-tunnel")
	}
	payload = p[ihl+8 : ihl+ulen]
	return src, dst, srcPort, dstPort, payload, nil
}

// tunnelRouter moves RPC frames between the virtual TUN and the RPC layer.
type tunnelRouter struct {
	ownIP net.IP

	mu   sync.Mutex
	rpc  *tunnelRPC
	drop int64 // non-coordination in-tunnel packets (observability)
}

func newTunnelRouter(ownIP net.IP) *tunnelRouter {
	return &tunnelRouter{ownIP: ownIP}
}

// attach wires the RPC service (server + client) once built.
func (r *tunnelRouter) attach(rpc *tunnelRPC) {
	r.mu.Lock()
	r.rpc = rpc
	r.mu.Unlock()
}

// setOwnIP installs this node's tunnel IP (from the controller-signed
// snapshot). Inbound packets for any other destination are dropped.
func (r *tunnelRouter) setOwnIP(ip net.IP) {
	if ip == nil {
		return
	}
	r.mu.Lock()
	r.ownIP = append(net.IP(nil), ip.To4()...)
	r.mu.Unlock()
}

// consume handles one decrypted in-tunnel packet from the engine.
// Returns false when the packet is not for the coordination plane (dropped
// with a counter — never an error: a peer sending stray traffic cannot
// disrupt the overlay).
func (r *tunnelRouter) consume(p []byte) bool {
	src, dst, srcPort, dstPort, payload, err := parseIPv4UDP(p)
	if err != nil {
		r.mu.Lock()
		r.drop++
		r.mu.Unlock()
		return false
	}
	r.mu.Lock()
	own := r.ownIP
	rpc := r.rpc
	r.mu.Unlock()
	if own == nil || !dst.Equal(own) || dstPort != tunnelCoordPort {
		r.mu.Lock()
		r.drop++
		r.mu.Unlock()
		return false
	}
	if rpc == nil {
		r.mu.Lock()
		r.drop++
		r.mu.Unlock()
		return false
	}
	rpc.inboundChunk(src, srcPort, payload)
	return true
}

// send enqueues one RPC chunk to a peer tunnel IP (engine encrypts it
// according to AllowedIPs; an unknown/unauthorized destination simply never
// decrypts anywhere).
func (r *tunnelRouter) send(t *virtualTUN, dstIP net.IP, srcPort int, chunk []byte) error {
	pkt, err := buildIPv4UDP(r.ownIP, dstIP, srcPort, tunnelCoordPort, chunk)
	if err != nil {
		return err
	}
	if !t.writeOutbound(pkt) {
		return errors.New("wgtunnel: tun closed")
	}
	return nil
}
