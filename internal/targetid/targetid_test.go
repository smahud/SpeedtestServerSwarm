package targetid

// targetid_test.go — V64 Workstream A regressions: record validation,
// sign/verify, freshness gates, raw DNS wire parsing, multi-vantage
// resolution (agreement + split-horizon), and the TLS identity probe.

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

// selfSignedCert mints a throwaway self-signed leaf for probe tests.
func selfSignedCert(t *testing.T, host string) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: host},
		DNSNames:     []string{host},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, _ := x509.MarshalECPrivateKey(key)
	cert, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func testRecord() Record {
	return Record{
		Version:       RecordVersion,
		NetworkID:     "net-test",
		NodeID:        "n-target",
		ServerID:      "16143",
		Hostname:      "kudus.an-group.my.id",
		Port:          8080,
		IPv4:          "203.0.113.10",
		TlsSHA256:     strings.Repeat("ab", 32),
		TlsNotAfter:   time.Now().Add(90 * 24 * time.Hour).Unix(),
		TlsSANs:       []string{"kudus.an-group.my.id"},
		DnsTTL:        300,
		DnsObservedAt: time.Now().Unix(),
		DnsResolvers:  []string{"1.1.1.1:53", "8.8.8.8:53"},
		DnsQuorum:     true, // V65-4.5C: two independent public vantages agreed
		Reachable:     true,
		Rev:           1,
		IssuedAt:      time.Now().Unix(),
		ExpiresAt:     time.Now().Unix() + 300,
		Nonce:         "0123456789abcdef",
	}
}

func TestRecordValidate(t *testing.T) {
	if err := testRecord().Validate(); err != nil {
		t.Fatalf("valid record rejected: %v", err)
	}
	bad := []func(r *Record){
		func(r *Record) { r.Version = 99 },
		func(r *Record) { r.Hostname = "" },
		func(r *Record) { r.Hostname = "NotLowercase.Example" },
		func(r *Record) { r.Hostname = "single-label" },
		func(r *Record) { r.Hostname = "203.0.113.10" }, // IP literal banned
		func(r *Record) { r.Hostname = "-bad.example" },
		func(r *Record) { r.IPv4 = "not-an-ip" },
		func(r *Record) { r.IPv4 = "10.0.0.5" },    // private
		func(r *Record) { r.IPv4 = "127.0.0.1" },   // loopback
		func(r *Record) { r.IPv4 = "224.0.0.1" },   // multicast
		func(r *Record) { r.IPv4 = "169.254.1.1" }, // link-local
		func(r *Record) { r.Port = 0 },
		func(r *Record) { r.Port = 70000 },
		func(r *Record) { r.NodeID = "" },
		func(r *Record) { r.NetworkID = "" },
		func(r *Record) { r.IssuedAt = 10; r.ExpiresAt = 10 },
		func(r *Record) { r.Nonce = "" },
		func(r *Record) { r.DnsObservedAt = 0 },
	}
	for i, mutate := range bad {
		r := testRecord()
		mutate(&r)
		if err := r.Validate(); err == nil {
			t.Fatalf("case %d: invalid record accepted", i)
		}
	}
}

func TestRecordSignVerifyRoundtrip(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := testRecord()
	env, err := SignRecord(priv, r)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyRecord(pub, env)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hostname != r.Hostname || got.IPv4 != r.IPv4 || got.ServerID != r.ServerID {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	// tamper detection
	env.Payload[10] ^= 0x01
	if _, err := VerifyRecord(pub, env); err == nil {
		t.Fatal("tampered payload accepted")
	}
	// wrong anchor
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	env2, _ := SignRecord(priv, r)
	if _, err := VerifyRecord(otherPub, env2); err == nil {
		t.Fatal("wrong anchor accepted")
	}
}

func TestRecordDigestBinding(t *testing.T) {
	r := testRecord()
	d1 := r.Digest()
	sum := sha256.Sum256(r.Canonical())
	if d1 != hex.EncodeToString(sum[:]) {
		t.Fatal("digest mismatch with sha256(canonical)")
	}
	r.Rev++
	if r.Digest() == d1 {
		t.Fatal("digest must change with content")
	}
}

func TestTTLWindowClamping(t *testing.T) {
	r := testRecord()
	// V65-4.5C: an authoritative 1-second TTL is honored EXACTLY (window 1s),
	// never padded to a 60s floor that outlives the DNS truth.
	r.DnsTTL = 1
	if r.TTLWindow() != 1 {
		t.Fatalf("ttl=1 must yield window 1 (authoritative TTL honored), got %d", r.TTLWindow())
	}
	r.DnsTTL = 0
	if r.TTLWindow() != DefaultTTLWindow {
		t.Fatalf("ttl=0 must use DefaultTTLWindow, got %d", r.TTLWindow())
	}
	r.DnsTTL = 99999
	if r.TTLWindow() != MaxTTLWindow {
		t.Fatalf("huge ttl must clamp to MaxTTLWindow, got %d", r.TTLWindow())
	}
	r.DnsTTL = 120
	if r.TTLWindow() != 120 {
		t.Fatalf("sane ttl must pass through, got %d", r.TTLWindow())
	}
}

func TestServingEligibleGates(t *testing.T) {
	now := time.Now().Unix()
	r := testRecord()
	if err := r.ServingEligible(now); err != nil {
		t.Fatalf("healthy record not eligible: %v", err)
	}
	cases := map[string]func(*Record){
		"expired record":  func(x *Record) { x.ExpiresAt = now - 3600 },
		"stale dns":       func(x *Record) { x.DnsObservedAt = now - 7200 },
		"split horizon":   func(x *Record) { x.DnsSplitHorizon = true },
		"quorum not met":  func(x *Record) { x.DnsQuorum = false },
		"server id empty": func(x *Record) { x.ServerID = "" },
		"server id junk":  func(x *Record) { x.ServerID = "not-numeric" },
		"unreachable":     func(x *Record) { x.Reachable = false },
		"expired tls":     func(x *Record) { x.TlsNotAfter = now - 86400 },
	}
	for name, mutate := range cases {
		x := testRecord()
		mutate(&x)
		if err := x.ServingEligible(now); err == nil {
			t.Fatalf("%s must fail the serving gate", name)
		}
	}
}

// --- raw DNS wire ---

func dnsAAnswer(q []byte, ip net.IP, ttl uint32) []byte {
	resp := append([]byte(nil), q[:2]...) // same id
	resp = append(resp, 0x81, 0x80)       // response, RD, RA
	resp = append(resp, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
	question := q[12:]
	resp = append(resp, question...) // echo question verbatim
	// answer: pointer to the question name (compression)
	resp = append(resp, 0xC0, 0x0C)
	resp = append(resp, 0x00, 0x01) // A
	resp = append(resp, 0x00, 0x01) // IN
	var ttlb [4]byte
	binary.BigEndian.PutUint32(ttlb[:], ttl)
	resp = append(resp, ttlb[:]...)
	resp = append(resp, 0x00, 0x04)
	resp = append(resp, ip.To4()...)
	return resp
}

func startFakeDNS(t *testing.T, ip net.IP, ttl uint32) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			_, _ = pc.WriteTo(dnsAAnswer(buf[:n], ip, ttl), from)
		}
	}()
	return pc.LocalAddr().String()
}

func TestQueryAParsesTTLAndCompression(t *testing.T) {
	addr := startFakeDNS(t, net.IPv4(198, 51, 100, 7), 300)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ip, ttl, err := queryA(ctx, addr, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ip) != 1 || ip[0] != "198.51.100.7" {
		t.Fatalf("wrong ip set: %v", ip)
	}
	if ttl != 300 {
		t.Fatalf("wrong ttl: %d", ttl)
	}
}

func TestQueryAVantageDown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// 127.0.0.1:9 (discard) — no DNS answer, must error
	if _, _, err := queryA(ctx, "127.0.0.1:9", "example.invalid"); err == nil {
		t.Fatal("dead vantage must error")
	}
}

// startCraftyDNS runs a fake vantage that transforms each query's response
// with mutate before answering (forging malformed/mismatched responses).
func startCraftyDNS(t *testing.T, mutate func(q []byte) []byte) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			_, _ = pc.WriteTo(mutate(append([]byte(nil), buf[:n]...)), from)
		}
	}()
	return pc.LocalAddr().String()
}

func TestQueryARejectsMismatchedTxID(t *testing.T) {
	addr := startCraftyDNS(t, func(q []byte) []byte {
		r := dnsAAnswer(q, net.IPv4(198, 51, 100, 7), 300)
		r[1] ^= 0x01 // different transaction id
		return r
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := queryA(ctx, addr, "kudus.an-group.my.id"); err == nil {
		t.Fatal("mismatched transaction id must be rejected")
	}
}

func TestQueryARejectsWrongQuestion(t *testing.T) {
	addr := startCraftyDNS(t, func(q []byte) []byte {
		r := dnsAAnswer(q, net.IPv4(198, 51, 100, 7), 300)
		// corrupt one byte of the echoed question section (the label)
		r[13] ^= 0x01
		return r
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := queryA(ctx, addr, "kudus.an-group.my.id"); err == nil {
		t.Fatal("question-section mismatch must be rejected")
	}
}

func TestQueryARejectsForeignOwner(t *testing.T) {
	addr := startCraftyDNS(t, func(q []byte) []byte {
		// answer whose OWNER is a different name ("evil.example")
		resp := append([]byte(nil), q[:2]...)
		resp = append(resp, 0x81, 0x80)
		resp = append(resp, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
		resp = append(resp, q[12:]...)
		resp = append(resp, 0x04, 'e', 'v', 'i', 'l', 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x00)
		resp = append(resp, 0x00, 0x01)             // A
		resp = append(resp, 0x00, 0x01)             // IN
		resp = append(resp, 0x00, 0x00, 0x01, 0x2c) // ttl 300
		resp = append(resp, 0x00, 0x04)             // rdlength
		resp = append(resp, 198, 51, 100, 7)
		return resp
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := queryA(ctx, addr, "kudus.an-group.my.id"); err == nil {
		t.Fatal("A record owned by a foreign name must be rejected")
	}
}

func TestQueryARejectsRCODEError(t *testing.T) {
	addr := startCraftyDNS(t, func(q []byte) []byte {
		r := dnsAAnswer(q, net.IPv4(198, 51, 100, 7), 300)
		r[3] = 0x03 // NXDOMAIN
		r[7] = 0x00 // an=0 to match the header
		return r
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := queryA(ctx, addr, "kudus.an-group.my.id"); err == nil {
		t.Fatal("RCODE error must be rejected")
	}
}

func TestQueryAFollowsCNAMEChain(t *testing.T) {
	// The answer carries CNAME kudus.an-group.my.id -> alias.example, then
	// an A record owned by alias.example: one message, standard resolver
	// shape. TTL must be the MINIMUM across the traversed records.
	addr := startCraftyDNS(t, func(q []byte) []byte {
		resp := append([]byte(nil), q[:2]...)
		resp = append(resp, 0x81, 0x80)
		resp = append(resp, 0x00, 0x01, 0x00, 0x02, 0x00, 0x00, 0x00, 0x00)
		resp = append(resp, q[12:]...) // question verbatim
		// CNAME record for the queried name
		resp = append(resp, 0xC0, 0x0C)
		resp = append(resp, 0x00, 0x05)             // CNAME
		resp = append(resp, 0x00, 0x01)             // IN
		resp = append(resp, 0x00, 0x00, 0x00, 0x1e) // ttl 30
		resp = append(resp, 0x00, 0x0f)             // rdlength 15
		resp = append(resp, 0x05, 'a', 'l', 'i', 'a', 's', 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x00)
		// A record owned by alias.example
		resp = append(resp, 0x05, 'a', 'l', 'i', 'a', 's', 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x00)
		resp = append(resp, 0x00, 0x01)             // A
		resp = append(resp, 0x00, 0x01)             // IN
		resp = append(resp, 0x00, 0x00, 0x01, 0x2c) // ttl 300
		resp = append(resp, 0x00, 0x04)
		resp = append(resp, 198, 51, 100, 9)
		return resp
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ip, ttl, err := queryA(ctx, addr, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ip) != 1 || ip[0] != "198.51.100.9" {
		t.Fatalf("cname chain not followed: ip %v", ip)
	}
	if ttl != 30 {
		t.Fatalf("chain ttl must be the minimum across records, got %d", ttl)
	}
}

func TestQueryAFollowsCNAMEAcrossMessages(t *testing.T) {
	// First message: CNAME only (no A). Second query for the target
	// returns the A. The vantage must follow.
	addr := startCraftyDNS(t, func(q []byte) []byte {
		// decode the question name from the query to see which name is asked
		name, _, err := skipName(q, 12)
		if err != nil || name == "" {
			return dnsAAnswer(q, net.IPv4(198, 51, 100, 7), 300)
		}
		if strings.EqualFold(name, "alias.example") {
			return dnsAAnswer(q, net.IPv4(198, 51, 100, 8), 300)
		}
		// answer the first name with a bare CNAME to alias.example
		resp := append([]byte(nil), q[:2]...)
		resp = append(resp, 0x81, 0x80)
		resp = append(resp, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
		resp = append(resp, q[12:]...)
		resp = append(resp, 0xC0, 0x0C)
		resp = append(resp, 0x00, 0x05)
		resp = append(resp, 0x00, 0x01)
		resp = append(resp, 0x00, 0x00, 0x00, 0x3c)
		resp = append(resp, 0x00, 0x0f)
		resp = append(resp, 0x05, 'a', 'l', 'i', 'a', 's', 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x00)
		return resp
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ip, ttl, err := queryA(ctx, addr, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ip) != 1 || ip[0] != "198.51.100.8" {
		t.Fatalf("cross-message cname not followed: ip %v", ip)
	}
	if ttl != 60 {
		t.Fatalf("expected chain minimum ttl 60, got %d", ttl)
	}
}

// --- V66 P0-03: multi-address (round-robin) handling ---

// dnsMultiAAnswer builds a response carrying MULTIPLE A records for the
// queried name (a round-robin zone's normal shape).
func dnsMultiAAnswer(q []byte, ips []net.IP, ttl uint32) []byte {
	resp := append([]byte(nil), q[:2]...)
	resp = append(resp, 0x81, 0x80)
	resp = append(resp, 0x00, 0x01, byte(len(ips)>>8), byte(len(ips)), 0x00, 0x00, 0x00, 0x00)
	resp = append(resp, q[12:]...) // echo question verbatim
	var ttlb [4]byte
	binary.BigEndian.PutUint32(ttlb[:], ttl)
	for _, ip := range ips {
		resp = append(resp, 0xC0, 0x0C) // owner: pointer to the question name
		resp = append(resp, 0x00, 0x01) // A
		resp = append(resp, 0x00, 0x01) // IN
		resp = append(resp, ttlb[:]...)
		resp = append(resp, 0x00, 0x04)
		resp = append(resp, ip.To4()...)
	}
	return resp
}

func TestQueryACollectsAllARecords(t *testing.T) {
	// A round-robin zone answer: TWO A records for the name. queryA must
	// return the COMPLETE set in answer order (V66 P0-03: comparing only
	// the first record per vantage false-positives split-horizon).
	addr := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(198, 51, 100, 7), net.IPv4(203, 0, 113, 14)}, 120)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, ttl, err := queryA(ctx, addr, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 2 || ips[0] != "198.51.100.7" || ips[1] != "203.0.113.14" {
		t.Fatalf("multi-A answer must return the full set in order, got %v", ips)
	}
	if ttl != 120 {
		t.Fatalf("wrong ttl: %d", ttl)
	}
}

func TestQueryADedupesRepeatedARecord(t *testing.T) {
	// Some resolvers repeat the same A record; the set semantics must dedup.
	addr := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(198, 51, 100, 7), net.IPv4(198, 51, 100, 7)}, 300)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, _, err := queryA(ctx, addr, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 1 || ips[0] != "198.51.100.7" {
		t.Fatalf("duplicated A record must dedup, got %v", ips)
	}
}

func TestResolveMultiARoundRobinNotSplitHorizon(t *testing.T) {
	// Two vantages return the SAME two-address set in DIFFERENT order (a
	// round-robined zone). V64/V65 compared only the first record per
	// vantage and false-positived this as split-horizon; V66 P0-03 compares
	// SETS: no split-horizon, MultiA recorded, quorum still met.
	a := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(198, 51, 100, 7), net.IPv4(203, 0, 113, 14)}, 300)
	})
	b := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(203, 0, 113, 14), net.IPv4(198, 51, 100, 7)}, 60)
	})
	oldRead := readFileEtcResolv
	oldPub := PublicResolvers
	readFileEtcResolv = func() ([]byte, error) { return nil, fmt.Errorf("no resolv.conf") }
	PublicResolvers = []string{a, b}
	t.Cleanup(func() {
		readFileEtcResolv = oldRead
		PublicResolvers = oldPub
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	obs, err := Resolve(ctx, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if obs.SplitHorizon {
		t.Fatal("same address set in different order must NOT be split-horizon")
	}
	if !obs.MultiA {
		t.Fatal("two distinct addresses must set MultiA")
	}
	if !obs.Quorum {
		t.Fatal("two agreeing public vantages must meet quorum")
	}
	if len(obs.AllIPv4) != 2 || obs.AllIPv4[0] != "198.51.100.7" || obs.AllIPv4[1] != "203.0.113.14" {
		t.Fatalf("AllIPv4 must be the sorted union, got %v", obs.AllIPv4)
	}
	if obs.IPv4 != "198.51.100.7" {
		t.Fatalf("IPv4 must be the first vantage's first address, got %s", obs.IPv4)
	}
	if obs.TTL != 60 { // minimum across vantages
		t.Fatalf("expected min ttl 60, got %d", obs.TTL)
	}
	// the record built from a MultiA observation fails the serving gate
	rec := testRecord()
	rec.DnsMultiA = obs.MultiA
	rec.DnsAllIPv4 = obs.AllIPv4
	if err := rec.ServingEligible(time.Now().Unix()); err == nil {
		t.Fatal("MultiA record must never be serving-eligible (client pins one resolver-chosen address)")
	}
}

func TestResolveMultiADifferentSetsIsSplitHorizon(t *testing.T) {
	// Vantage disagreement over the SET (not just the order) is still
	// split-horizon: {7,14} vs {7,99}.
	a := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(198, 51, 100, 7), net.IPv4(203, 0, 113, 14)}, 300)
	})
	b := startCraftyDNS(t, func(q []byte) []byte {
		return dnsMultiAAnswer(q, []net.IP{net.IPv4(198, 51, 100, 7), net.IPv4(203, 0, 113, 99)}, 300)
	})
	oldRead := readFileEtcResolv
	oldPub := PublicResolvers
	readFileEtcResolv = func() ([]byte, error) { return nil, fmt.Errorf("no resolv.conf") }
	PublicResolvers = []string{a, b}
	t.Cleanup(func() {
		readFileEtcResolv = oldRead
		PublicResolvers = oldPub
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	obs, err := Resolve(ctx, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if !obs.SplitHorizon {
		t.Fatal("different address SETS across vantages must record split-horizon")
	}
	if obs.Quorum {
		t.Fatal("split-horizon must void quorum")
	}
}

func TestResolveConsensus(t *testing.T) {
	a := startFakeDNS(t, net.IPv4(198, 51, 100, 7), 300)
	b := startFakeDNS(t, net.IPv4(198, 51, 100, 7), 60)
	oldRead := readFileEtcResolv
	oldPub := PublicResolvers
	readFileEtcResolv = func() ([]byte, error) { return []byte("nameserver 127.0.0.11\n"), nil }
	PublicResolvers = []string{a, b}
	t.Cleanup(func() {
		readFileEtcResolv = oldRead
		PublicResolvers = oldPub
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	obs, err := Resolve(ctx, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if obs.IPv4 != "198.51.100.7" {
		t.Fatalf("wrong ip: %s", obs.IPv4)
	}
	if obs.SplitHorizon {
		t.Fatal("agreement must not flag split horizon")
	}
	if obs.TTL != 60 { // minimum across vantages
		t.Fatalf("expected min ttl 60, got %d", obs.TTL)
	}
	// The host-configured vantage (127.0.0.11) may or may not answer in the
	// test environment; the two injected public vantages MUST be in consensus.
	if len(obs.Resolvers) < 2 {
		t.Fatalf("expected >=2 consensus resolvers, got %v", obs.Resolvers)
	}
	if !obs.Quorum {
		t.Fatalf("two agreeing independent public vantages must meet quorum (resolvers %v)", obs.Resolvers)
	}
}

func TestResolveQuorumNotMetFailsClosed(t *testing.T) {
	// V65-4.5C: ONE answering vantage is never quorum — the observation
	// stands but a record built from it is NOT serving-eligible.
	a := startFakeDNS(t, net.IPv4(198, 51, 100, 7), 300)
	oldRead := readFileEtcResolv
	oldPub := PublicResolvers
	readFileEtcResolv = func() ([]byte, error) { return nil, fmt.Errorf("no resolv.conf") }
	PublicResolvers = []string{a}
	t.Cleanup(func() {
		readFileEtcResolv = oldRead
		PublicResolvers = oldPub
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	obs, err := Resolve(ctx, "kudus.an-group.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if obs.Quorum {
		t.Fatal("a single answering vantage must never meet quorum")
	}
	rec := testRecord()
	rec.DnsQuorum = obs.Quorum
	if err := rec.ServingEligible(time.Now().Unix()); err == nil {
		t.Fatal("below-quorum observation must fail the serving gate")
	}
}

func TestResolveSplitHorizonFailsClosed(t *testing.T) {
	a := startFakeDNS(t, net.IPv4(198, 51, 100, 7), 300)
	b := startFakeDNS(t, net.IPv4(203, 0, 113, 99), 300)
	oldRead := readFileEtcResolv
	oldPub := PublicResolvers
	readFileEtcResolv = func() ([]byte, error) { return nil, fmt.Errorf("no resolv.conf") }
	PublicResolvers = []string{a, b}
	t.Cleanup(func() {
		readFileEtcResolv = oldRead
		PublicResolvers = oldPub
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	obs, err := Resolve(ctx, "speedtest.example")
	if err != nil {
		t.Fatal(err)
	}
	if !obs.SplitHorizon {
		t.Fatal("disagreement must be recorded")
	}
	// and a record built from it must never be serving-eligible
	rec := testRecord()
	rec.DnsSplitHorizon = obs.SplitHorizon
	if err := rec.ServingEligible(time.Now().Unix()); err == nil {
		t.Fatal("split-horizon record must fail the serving gate")
	}
}

// --- TLS probe ---

func TestProbeTLSCapturesIdentity(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cert := selfSignedCert(t, "probe.example")
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}})
				_ = tc.Handshake()
				tc.Close()
			}(c)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	// The probe defaults to FULL verification; the test hook relaxes it to
	// exercise the identity-capture path against the self-signed leaf.
	oldTls := tlsClient
	tlsClient = func(hostname string) *tls.Config {
		return &tls.Config{ServerName: hostname, MinVersion: tls.VersionTLS12, InsecureSkipVerify: true}
	}
	t.Cleanup(func() { tlsClient = oldTls })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	id, err := ProbeTLS(ctx, "probe.example", "127.0.0.1", ln.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	if len(id.SANs) == 0 || id.SANs[0] != "probe.example" {
		t.Fatalf("SAN capture failed: %v", id.SANs)
	}
	if id.NotAfter == 0 || id.SHA256 == "" {
		t.Fatal("identity capture incomplete")
	}
}

func TestProbeTLSFullVerificationRejectsSelfSigned(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cert := selfSignedCert(t, "probe.example")
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}})
				_ = tc.Handshake()
				tc.Close()
			}(c)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	// default tlsClient (nil) = full verification: a self-signed leaf must
	// FAIL the probe (the identity lane never silently accepts).
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := ProbeTLS(ctx, "probe.example", "127.0.0.1", ln.Addr().(*net.TCPAddr).Port); err == nil {
		t.Fatal("self-signed leaf must fail full verification")
	}
}

func TestProbeTLSUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	if _, err := ProbeTLS(ctx, "probe.example", "127.0.0.1", 9); err == nil {
		t.Fatal("unreachable probe must error")
	}
}

func TestEnvelopeJSONShape(t *testing.T) {
	// The envelope must stay the routeplan shape (payload/sig/key_id) —
	// one discipline across the control plane.
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	env, err := SignRecord(priv, testRecord())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(env)
	for _, k := range []string{"payload", "sig", "key_id"} {
		if !strings.Contains(string(b), `"`+k+`"`) {
			t.Fatalf("envelope missing %q: %s", k, b)
		}
	}
}
