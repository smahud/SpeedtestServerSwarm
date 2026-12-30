package wgtunnel

import (
	"encoding/binary"
)

// WireGuard wire format (locked by the WireGuard whitepaper; wireguard-go
// device/noise-protocol.go):
//
//	message type: 1 = handshake initiation (exactly 148 bytes)
//	              2 = handshake response  (exactly  92 bytes)
//	              3 = cookie reply        (exactly  64 bytes)
//	              4 = transport data      (>= 32 bytes: 16 header + 16 tag)
//	followed by three zero RESERVED bytes (bytes 1..3 of every message).
//
// The OoklaServer native UDP lane is an ASCII line protocol whose datagrams
// begin with printable text ("LOSS ..."): byte 0 is never 0x01..0x04 and
// bytes 1..3 are never NUL, so the two protocols are provably disjoint on
// the shared socket. A random 4-byte collision with the pattern has
// probability < 2^-23 — and even a collision is then rejected INSIDE the
// WireGuard engine (unknown receiver index / MAC failure), never by the
// native handler. This is classification by validated protocol structure,
// not payload inspection or guessing.
const (
	wgTypeInitiation = 1
	wgTypeResponse   = 2
	wgTypeCookie     = 3
	wgTypeTransport  = 4

	wgSizeInitiation = 148
	wgSizeResponse   = 92
	wgSizeCookie     = 64
	wgSizeTransport  = 32 // 4 type + 4 receiver + 8 counter + 16 poly1305 tag
)

// wgMaxDatagram is the largest datagram the classifier will hand to the
// engine (wireguard-go's own bound; larger inputs are not WireGuard).
const wgMaxDatagram = 65535

// IsWireGuardDatagram reports whether b is a structurally valid WireGuard
// datagram (validated header + per-type length bound).
func IsWireGuardDatagram(b []byte) bool {
	if len(b) < 4 || len(b) > wgMaxDatagram {
		return false
	}
	t := b[0]
	if t < wgTypeInitiation || t > wgTypeTransport {
		return false
	}
	if b[1] != 0 || b[2] != 0 || b[3] != 0 { // reserved bytes are always zero
		return false
	}
	switch t {
	case wgTypeInitiation:
		return len(b) == wgSizeInitiation
	case wgTypeResponse:
		return len(b) == wgSizeResponse
	case wgTypeCookie:
		return len(b) == wgSizeCookie
	default: // transport
		return len(b) >= wgSizeTransport
	}
}

// STUN (RFC 5389/8489) classification for the in-band STUN client: a STUN
// message is 20-byte-header, magic cookie 0x2112A442 at bytes 4..7; binding
// success = 0x0101 (byte0 0x01, byte1 0x01), binding error = 0x0111. The
// byte1 != 0 alone already excludes the WireGuard pattern (and vice versa:
// WireGuard's zero byte 1 can never be a STUN type).
const (
	stunMagicCookie  = 0x2112A442
	stunBindingResp  = 0x0101
	stunBindingError = 0x0111
	stunHeaderLen    = 20
)

// IsSTUNMessage reports whether b is a structurally valid STUN response
// datagram (magic cookie + binding response/error type + multiple-of-4
// length per RFC).
func IsSTUNMessage(b []byte) bool {
	if len(b) < stunHeaderLen {
		return false
	}
	typ := binary.BigEndian.Uint16(b[0:2])
	if typ != stunBindingResp && typ != stunBindingError {
		return false
	}
	if binary.BigEndian.Uint32(b[4:8]) != stunMagicCookie {
		return false
	}
	mlen := int(binary.BigEndian.Uint16(b[2:4]))
	return mlen%4 == 0 && stunHeaderLen+mlen <= len(b)
}

// Relay frame: the encrypted-datagram relay fallback. A relay-capable peer
// (the controller by default) forwards OPAQUE WireGuard datagrams between
// two peers that cannot reach each other directly (symmetric NAT etc.).
//
//	"WGR1" | dstPub[32] | srcPub[32] | <raw WireGuard datagram>
//
// The relay can NEVER decrypt the inner datagram (it holds no private key of
// either peer); it only forwards bytes. The frame header is printable ASCII
// ('W','G','R','1' = 0x57 0x47 0x52 0x31): byte0 0x57 is neither a WireGuard
// type (1..4) nor an Ookla "LOSS..." line nor a STUN type — disjoint from
// every protocol on the shared socket by construction.
const (
	relayMagic       = "WGR1"
	relayHeaderLen   = len(relayMagic) + 32 + 32
	relayMaxDatagram = wgMaxDatagram
	relayMaxFrameLen = relayHeaderLen + relayMaxDatagram
)

// IsRelayFrame reports whether b is a structurally valid relay frame.
func IsRelayFrame(b []byte) bool {
	return len(b) >= relayHeaderLen && len(b) <= relayMaxFrameLen && string(b[:4]) == relayMagic
}

// EncodeRelayFrame builds one relay frame.
func EncodeRelayFrame(dstPub, srcPub [KeyLen]byte, wgDatagram []byte) []byte {
	out := make([]byte, 0, relayHeaderLen+len(wgDatagram))
	out = append(out, relayMagic...)
	out = append(out, dstPub[:]...)
	out = append(out, srcPub[:]...)
	return append(out, wgDatagram...)
}

// DecodeRelayFrame parses one relay frame; the returned datagram aliases the
// input buffer (no copy).
func DecodeRelayFrame(b []byte) (dstPub, srcPub [KeyLen]byte, datagram []byte, ok bool) {
	if !IsRelayFrame(b) {
		return dstPub, srcPub, nil, false
	}
	copy(dstPub[:], b[4:36])
	copy(srcPub[:], b[36:68])
	return dstPub, srcPub, b[relayHeaderLen:], true
}
