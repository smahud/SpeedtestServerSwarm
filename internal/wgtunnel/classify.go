package wgtunnel

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"time"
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

// Relay frame (V62 WG-SEC-02/03): the authenticated encrypted-datagram
// relay fallback. A relay-capable member forwards OPAQUE WireGuard
// datagrams between two peers that cannot reach each other directly
// (symmetric NAT etc.).
//
//	"WGR2" | srcPub[32] | dstPub[32] | tsSec[8] | nonce[8] | hmac[32] | <wg datagram>
//
// The HMAC is SHA-256 over the whole frame minus the tag itself, keyed with
// the SENDER's controller-issued relay key (wg_rkey, carried in the
// controller-SIGNED membership snapshot — outsiders never hold it). This
// is SOURCE AUTHENTICATION for the relay (WG-SEC-02: the public key in the
// header is a CLAIM until the HMAC verifies), FRESHNESS (ts within
// relayFreshWindow; per-source nonce replay cache — WG-SEC-03), and
// integrity for the opaque datagram. The relay can NEVER decrypt the inner
// datagram (it holds no WireGuard private key of either peer); it only
// forwards authenticated bytes. The header is printable ASCII
// ('W','G','R','2' = 0x57 0x47 0x52 0x32): byte0 0x57 is neither a WireGuard
// type (1..4) nor an Ookla "LOSS..." line nor a STUN type — disjoint from
// every protocol on the shared socket by construction. (The unauthenticated
// V61 "WGR1" format is REJECTED by the classifier's magic check — it falls
// to the Ookla ASCII lane and dies as a malformed command, never relayed.)
const (
	relayMagic       = "WGR2"
	relayHdrFixed    = 4 + 32 + 32 + 8 + 8 // magic|src|dst|ts|nonce
	relayHeaderLen   = relayHdrFixed + 32  // + hmac tag
	relayMaxDatagram = wgMaxDatagram
	relayMaxFrameLen = relayHeaderLen + relayMaxDatagram
	relayFreshWindow = 90 * time.Second // max |frame ts - now| (NTP-skew tolerant, bounded)
)

// IsRelayFrame reports whether b is a structurally valid relay frame.
func IsRelayFrame(b []byte) bool {
	return len(b) >= relayHeaderLen && len(b) <= relayMaxFrameLen && string(b[:4]) == relayMagic
}

// EncodeRelayFrame builds one AUTHENTICATED relay frame.
//   - srcPub: the sender (this node) — its relay key MACs the frame.
//   - dstPub: the final destination peer.
//   - relayKey: the SENDER's controller-issued relay key.
//   - now: the sender's clock (freshness).
//   - nonce: per-frame random value (replay defense).
func EncodeRelayFrame(srcPub, dstPub [KeyLen]byte, relayKey [32]byte, now time.Time, nonce uint64, wgDatagram []byte) []byte {
	if len(wgDatagram) > relayMaxDatagram {
		wgDatagram = wgDatagram[:relayMaxDatagram] // never in practice (MTU-bounded)
	}
	out := make([]byte, 0, relayHeaderLen+len(wgDatagram))
	out = append(out, relayMagic...)
	out = append(out, srcPub[:]...)
	out = append(out, dstPub[:]...)
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(now.Unix()))
	out = append(out, ts[:]...)
	var nc [8]byte
	binary.BigEndian.PutUint64(nc[:], nonce)
	out = append(out, nc[:]...)
	mac := hmac.New(sha256.New, relayKey[:])
	mac.Write(out)
	mac.Write(wgDatagram)
	out = mac.Sum(out)
	return append(out, wgDatagram...)
}

// relayFrameSrc extracts the CLAIMED source public key without
// verification — used ONLY to select the verification key (WG-SEC-02:
// the claim is never trusted for routing, cache updates, or engine
// delivery; those all happen after DecodeRelayFrame's HMAC check).
func relayFrameSrc(b []byte) (src [KeyLen]byte, ok bool) {
	if !IsRelayFrame(b) {
		return src, false
	}
	copy(src[:], b[4:36])
	return src, true
}

// relayFrame is the parsed, HMAC-verified view of one relay frame.
type relayFrame struct {
	src, dst [KeyLen]byte
	ts       time.Time
	nonce    uint64
	datagram []byte // aliases the input buffer
}

// DecodeRelayFrame parses and VERIFIES one relay frame (source key needed).
// The returned datagram aliases the input buffer (no copy). A frame whose
// ts is outside the freshness window is rejected WITHOUT a key (cheap
// pre-filter); a wrong/absent key fails the HMAC check.
func DecodeRelayFrame(b []byte, srcKey [32]byte, now time.Time) (f relayFrame, ok bool) {
	if !IsRelayFrame(b) {
		return f, false
	}
	copy(f.src[:], b[4:36])
	copy(f.dst[:], b[36:68])
	f.ts = time.Unix(int64(binary.BigEndian.Uint64(b[68:76])), 0)
	f.nonce = binary.BigEndian.Uint64(b[76:84])
	// freshness pre-filter: rejects replays/stale frames before any crypto
	if d := now.Sub(f.ts); d > relayFreshWindow || d < -relayFreshWindow {
		return f, false
	}
	mac := hmac.New(sha256.New, srcKey[:])
	mac.Write(b[:relayHdrFixed])
	mac.Write(b[relayHeaderLen:])
	if !hmac.Equal(b[relayHdrFixed:relayHeaderLen], mac.Sum(nil)) {
		return f, false
	}
	f.datagram = b[relayHeaderLen:]
	return f, true
}

// WGR3 frame (V65 Workstream C, the V63 WG-SEC design): the asymmetric
// replacement for the WGR2 HMAC. The WGR2 per-member relay keys are
// controller-issued and carried in the controller-SIGNED snapshot — but
// every member HOLDS every other member's key, so ANY member can forge
// frames in another member's name (the V65-4.8 finding). WGR3 replaces the
// shared-secret proof with a per-origin ED25519 SIGNATURE whose private
// half never leaves the originating node:
//
//	"WGR3" | srcPub[32] | dstPub[32] | tsSec[8] | nonce[8] | sig[64] | <wg datagram>
//
// sig = ed25519(self relay-sign private key) over the whole frame minus the
// signature itself (magic + src + dst + ts + nonce + datagram). The public
// half rides the controller-SIGNED member record (wg_rsig_pub, additive
// omitempty — same by-construction safety as wg_pub). FRESHNESS window and
// the per-source nonce replay ring REMAIN (a signature does not stop
// replay). The header is printable ASCII ('W','G','R','3'): byte0 0x57
// keeps the disjointness from WireGuard (1..4), STUN and the Ookla ASCII
// lane — and from the WGR2 magic itself (byte 3 differs).
//
// Rolling upgrade: BOTH formats are accepted on the wire during the
// transition; the SENDER picks WGR3 only when the DESTINATION peer's
// record carries wg_rsig_pub (a node that publishes one necessarily
// understands it), else falls back to WGR2. wg_rkey is removed at a future
// version floor (operator decision).
const (
	relay3Magic       = "WGR3"
	relay3HdrFixed    = 4 + 32 + 32 + 8 + 8 // magic|src|dst|ts|nonce
	relay3SigLen      = 64                  // ed25519
	relay3HeaderLen   = relay3HdrFixed + relay3SigLen
	relay3MaxFrameLen = relay3HeaderLen + relayMaxDatagram
)

// IsRelay3Frame reports whether b is a structurally valid WGR3 frame.
func IsRelay3Frame(b []byte) bool {
	return len(b) >= relay3HeaderLen && len(b) <= relay3MaxFrameLen && string(b[:4]) == relay3Magic
}

// EncodeRelay3Frame builds one SIGNED relay frame.
//   - srcPub: the sender (this node) — its relay-sign private key signs.
//   - dstPub: the final destination peer.
//   - signPriv: the SENDER's ed25519 relay-sign private key (local only).
//   - now / nonce: freshness + replay defense (same discipline as WGR2).
func EncodeRelay3Frame(srcPub, dstPub [KeyLen]byte, signPriv ed25519.PrivateKey, now time.Time, nonce uint64, wgDatagram []byte) []byte {
	if len(wgDatagram) > relayMaxDatagram {
		wgDatagram = wgDatagram[:relayMaxDatagram] // never in practice (MTU-bounded)
	}
	out := make([]byte, 0, relay3HeaderLen+len(wgDatagram))
	out = append(out, relay3Magic...)
	out = append(out, srcPub[:]...)
	out = append(out, dstPub[:]...)
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(now.Unix()))
	out = append(out, ts[:]...)
	var nc [8]byte
	binary.BigEndian.PutUint64(nc[:], nonce)
	out = append(out, nc[:]...)
	sig := ed25519.Sign(signPriv, append(out, wgDatagram...))
	out = append(out, sig...)
	return append(out, wgDatagram...)
}

// relay3FrameSrc extracts the CLAIMED source public key without
// verification (same rule as WGR2: the claim selects the verification key
// and is never trusted for routing, cache updates or engine delivery).
func relay3FrameSrc(b []byte) (src [KeyLen]byte, ok bool) {
	if !IsRelay3Frame(b) {
		return src, false
	}
	copy(src[:], b[4:36])
	return src, true
}

// DecodeRelay3Frame parses and VERIFIES one WGR3 frame (source ed25519
// relay-sign public key needed, from the controller-SIGNED member record).
// The returned datagram aliases the input buffer (no copy). Freshness is
// pre-filtered before any crypto; a wrong/absent key fails the signature
// check.
func DecodeRelay3Frame(b []byte, signPub ed25519.PublicKey, now time.Time) (f relayFrame, ok bool) {
	if !IsRelay3Frame(b) {
		return f, false
	}
	if len(signPub) != ed25519.PublicKeySize {
		return f, false
	}
	copy(f.src[:], b[4:36])
	copy(f.dst[:], b[36:68])
	f.ts = time.Unix(int64(binary.BigEndian.Uint64(b[68:76])), 0)
	f.nonce = binary.BigEndian.Uint64(b[76:84])
	if d := now.Sub(f.ts); d > relayFreshWindow || d < -relayFreshWindow {
		return f, false
	}
	signed := make([]byte, 0, len(b)-relay3SigLen)
	signed = append(signed, b[:relay3HdrFixed]...)
	signed = append(signed, b[relay3HeaderLen:]...)
	if !ed25519.Verify(signPub, signed, b[relay3HdrFixed:relay3HeaderLen]) {
		return f, false
	}
	f.datagram = b[relay3HeaderLen:]
	return f, true
}
