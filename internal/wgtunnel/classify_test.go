package wgtunnel

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestClassifyWireGuardAllTypes(t *testing.T) {
	cases := []struct {
		typ byte
		n   int
	}{
		{1, wgSizeInitiation},
		{2, wgSizeResponse},
		{3, wgSizeCookie},
		{4, wgSizeTransport},
		{4, 1400},
	}
	for _, c := range cases {
		b := make([]byte, c.n)
		b[0] = c.typ // reserved bytes stay zero
		if !IsWireGuardDatagram(b) {
			t.Fatalf("type %d len %d: expected classified as WireGuard", c.typ, c.n)
		}
	}
}

func TestClassifyRejectsNonWireGuard(t *testing.T) {
	negatives := [][]byte{
		[]byte("LOSS 123 4 some-uuid"),            // Ookla native UDP lane
		[]byte("RECV 4 99 [1 4 0]\n"),             // Ookla reply shape
		[]byte{0x4C, 0x4F, 0x53, 0x53},            // "LOSS"
		[]byte{0x01, 0x01, 0x00, 0x00},            // STUN binding success (byte1!=0)
		[]byte{0x00, 0x01, 0x00, 0x00},            // STUN request (byte0=0)
		[]byte("WGR1" + string(make([]byte, 64))), // relay frame
		[]byte{0x01, 0x00, 0x00, 0x01},            // reserved bytes nonzero
		[]byte{0x05, 0x00, 0x00, 0x00},            // type out of range
		make([]byte, 3),                           // too short
	}
	for i, b := range negatives {
		if IsWireGuardDatagram(b) {
			t.Fatalf("negative %d (%q) misclassified as WireGuard", i, b)
		}
	}
}

func TestClassifyWrongLengthsRejected(t *testing.T) {
	for _, n := range []int{4, 63, 65, 91, 93, 147, 149} {
		b := make([]byte, n)
		b[0] = 1
		if n == 4 {
			continue
		}
		if IsWireGuardDatagram(b) {
			t.Fatalf("initiation with wrong length %d accepted", n)
		}
	}
}

func TestRelayFrameRoundtrip(t *testing.T) {
	var dst, src [KeyLen]byte
	for i := range dst {
		dst[i] = byte(i)
		src[i] = byte(255 - i)
	}
	inner := make([]byte, 96)
	inner[0] = 1 // handshake initiation shape (opaque to the relay)
	var key [32]byte
	for i := range key {
		key[i] = byte(i * 7)
	}
	now := time.Now().Add(-2 * time.Second)
	frame := EncodeRelayFrame(src, dst, key, now, 0xABCD1234, inner)
	if !IsRelayFrame(frame) {
		t.Fatal("encoded frame not classified")
	}
	if IsWireGuardDatagram(frame) {
		t.Fatal("relay frame must never look like WireGuard (byte0 'W')")
	}
	// V62: decode is VERIFY — the right key succeeds, wrong keys and stale
	// frames fail, and every field round-trips.
	f, ok := DecodeRelayFrame(frame, key, time.Now())
	if !ok || f.src != src || f.dst != dst || f.nonce != 0xABCD1234 || !bytes.Equal(f.datagram, inner) {
		t.Fatal("roundtrip mismatch")
	}
	var badKey [32]byte
	if _, ok := DecodeRelayFrame(frame, badKey, time.Now()); ok {
		t.Fatal("wrong relay key must fail HMAC verification")
	}
	if _, ok := DecodeRelayFrame(frame, key, now.Add(10*time.Minute)); ok {
		t.Fatal("stale frame (ts outside the freshness window) must be rejected")
	}
	// tampered payload must fail
	tampered := append([]byte(nil), frame...)
	tampered[len(tampered)-1] ^= 0x01
	if _, ok := DecodeRelayFrame(tampered, key, time.Now()); ok {
		t.Fatal("tampered datagram must fail HMAC verification")
	}
}

func TestSTUNClassificationAndParse(t *testing.T) {
	// build a synthetic binding success with XOR-MAPPED-ADDRESS 203.0.113.7:4242
	var msg bytes.Buffer
	var h [20]byte
	binary.BigEndian.PutUint16(h[0:2], stunBindingResp)
	binary.BigEndian.PutUint16(h[2:4], 12) // one 12-byte padded attribute
	binary.BigEndian.PutUint32(h[4:8], stunMagicCookie)
	binary.BigEndian.PutUint32(h[8:20], 0x11223344) // txid
	msg.Write(h[:])
	var attr [12]byte
	binary.BigEndian.PutUint16(attr[0:2], 0x0020) // XOR-MAPPED-ADDRESS
	binary.BigEndian.PutUint16(attr[2:4], 7)      // value length (family+port+addr)
	attr[4] = 0x01                                // family IPv4
	port := uint16(4242)
	ip := net.IPv4(203, 0, 113, 7).To4()
	magic := uint32(stunMagicCookie)
	binary.BigEndian.PutUint16(attr[5:7], port^uint16(magic>>16))
	for i := 0; i < 4; i++ {
		attr[7+i] = ip[i] ^ byte(magic>>(24-8*i))
	}
	msg.Write(attr[:])

	if !IsSTUNMessage(msg.Bytes()) {
		t.Fatal("valid STUN response not classified")
	}
	if IsWireGuardDatagram(msg.Bytes()) {
		t.Fatal("STUN misclassified as WireGuard")
	}
	addr := parseSTUNMappedAddress(msg.Bytes())
	if addr == nil || addr.String() != "203.0.113.7:4242" {
		t.Fatalf("XOR-MAPPED-ADDRESS parse got %v", addr)
	}
}
