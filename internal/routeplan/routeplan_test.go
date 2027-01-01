package routeplan

import (
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func freshLease(now int64) RouteLease {
	return RouteLease{
		Version:   LeaseVersion,
		NetworkID: "net-cab5e1b2",
		NodeID:    "n-41c463c2d06460e7cff251881742b4fa",
		VIP:       "198.51.100.100",
		PrefixLen: 32,
		Iface:     "lo",
		Rev:       1,
		Weight:    4,
		IssuedAt:  now,
		ExpiresAt: now + FreshLeaseTTL,
		Nonce:     NewNonce(),
		Note:      "v15 test",
	}
}

func TestLeaseSignVerifyRoundTrip(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	l := freshLease(time.Now().Unix())
	env, err := SignLease(priv, l)
	if err != nil {
		t.Fatalf("SignLease: %v", err)
	}
	got, err := VerifyLease(pub, env)
	if err != nil {
		t.Fatalf("VerifyLease: %v", err)
	}
	if got.VIP != l.VIP || got.NodeID != l.NodeID || got.Rev != l.Rev || got.Weight != l.Weight {
		t.Fatalf("round trip mismatch: %+v vs %+v", got, l)
	}
}

func TestLeaseTamperFails(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	l := freshLease(time.Now().Unix())
	env, _ := SignLease(priv, l)
	// flip the VIP inside the payload
	var m map[string]any
	if err := json.Unmarshal(env.Payload, &m); err != nil {
		t.Fatal(err)
	}
	m["vip"] = "203.0.113.7"
	env.Payload, _ = json.Marshal(m)
	if _, err := VerifyLease(pub, env); err == nil {
		t.Fatal("tampered payload verified: FAIL-CLOSED violation")
	}
	// wrong key
	otherPub, _, _ := ed25519.GenerateKey(nil)
	if _, err := VerifyLease(otherPub, env); err == nil {
		t.Fatal("foreign key verified: FAIL-CLOSED violation")
	}
}

func TestLeaseValidation(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name    string
		mut     func(*RouteLease)
		wantErr string
	}{
		{"ok", func(*RouteLease) {}, ""},
		{"version", func(l *RouteLease) { l.Version = 2 }, "unsupported version"},
		{"vip loopback", func(l *RouteLease) { l.VIP = "127.0.0.1" }, "not a global unicast"},
		{"vip multicast", func(l *RouteLease) { l.VIP = "224.0.0.5" }, "not a global unicast"},
		{"vip linklocal", func(l *RouteLease) { l.VIP = "169.254.1.1" }, "not a global unicast"},
		{"vip junk", func(l *RouteLease) { l.VIP = "not-an-ip" }, "not an IPv4 address"},
		{"prefix", func(l *RouteLease) { l.PrefixLen = 64 }, "prefix length"},
		{"iface meta", func(l *RouteLease) { l.Iface = "eth0;rm" }, "invalid characters"},
		{"iface path", func(l *RouteLease) { l.Iface = "../x" }, "invalid characters"},
		{"iface long", func(l *RouteLease) { l.Iface = strings.Repeat("e", 20) }, "too long"},
		{"weight low", func(l *RouteLease) { l.Weight = 0 }, "out of bounds"},
		{"weight high", func(l *RouteLease) { l.Weight = 999 }, "out of bounds"},
		{"window", func(l *RouteLease) { l.ExpiresAt = l.IssuedAt - 1 }, "bad issued/expiry"},
		{"nonce", func(l *RouteLease) { l.Nonce = "" }, "nonce"},
	}
	for _, c := range cases {
		l := freshLease(now)
		c.mut(&l)
		err := l.Validate()
		if c.wantErr == "" && err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
		}
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%s: want %q got %v", c.name, c.wantErr, err)
		}
	}
}

func TestLeaseExpiryFailClosed(t *testing.T) {
	now := time.Now().Unix()
	l := freshLease(now)
	l.ExpiresAt = now - LeaseSkewSec - 10
	if !l.Expired(now) {
		t.Fatal("expired lease (beyond skew) reported not expired")
	}
	// within skew it is still honored (fresh delivery / small clock skew)
	l.ExpiresAt = now - LeaseSkewSec/2
	if l.Expired(now) {
		t.Fatal("lease within skew window expired early")
	}
	// zero expiry can never mean forever
	l.ExpiresAt = 0
	if !l.Expired(now) {
		t.Fatal("zero expiry must fail closed")
	}
}

func TestLeaseBinding(t *testing.T) {
	now := time.Now().Unix()
	l := freshLease(now)
	if err := l.BoundTo("net-cab5e1b2", "n-41c463c2d06460e7cff251881742b4fa"); err != nil {
		t.Fatalf("correct binding rejected: %v", err)
	}
	if err := l.BoundTo("other", "n-41c463c2d06460e7cff251881742b4fa"); err == nil {
		t.Fatal("foreign network accepted")
	}
	if err := l.BoundTo("net-cab5e1b2", "n-other"); err == nil {
		t.Fatal("foreign node accepted")
	}
}

func TestNormalizeWeight(t *testing.T) {
	// V16-13: the weight follows the WEAKER direction (both DL and UL
	// flows hash onto the same nexthop set; a one-direction-strong node
	// must not receive a share its weak direction cannot carry).
	cases := []struct {
		dl, ul float64
		want   int
	}{
		{0, 0, 1},       // unknown capacity: minimum, never exclusion
		{-1, 0, 1},      // bad telemetry: minimum
		{5, 3, 1},       // below first step
		{20, 90, 3},     // min=20 -> step 3 (below the cap)
		{80, 90, 4},     // min=80 -> step 9, BOUNDED at 4
		{450, 140, 4},   // min=140 -> 15, BOUNDED at 4
		{5000, 0, 1},    // no measured UL: conservative floor (was 256 under max())
		{100, 1000, 4},  // min=100 -> 11, BOUNDED at 4
		{5000, 5000, 4}, // bounded at 4 (Constitution §7.6 conservative cap)
	}
	for _, c := range cases {
		if got := NormalizeWeight(c.dl, c.ul); got != c.want {
			t.Errorf("NormalizeWeight(%v,%v)=%d want %d", c.dl, c.ul, got, c.want)
		}
	}
}

func TestEnvelopeRefuseForeignAndMalformed(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	l := freshLease(time.Now().Unix())
	env, _ := SignLease(priv, l)
	env.Sig = []byte("short")
	if _, err := VerifyLease(pub, env); err == nil {
		t.Fatal("malformed sig accepted")
	}
	if _, err := VerifyLease(nil, LeaseEnvelope{Payload: []byte("x")}); err == nil {
		t.Fatal("nil key accepted")
	}
}

func TestRecordSnapshot(t *testing.T) {
	l := freshLease(time.Now().Unix())
	r := LeaseRecord{Applied: true, Lease: l, AppliedAt: time.Now().Unix()}
	s := r.Snapshot()
	if !s.Announced || s.VIP != l.VIP || s.Weight != l.Weight {
		t.Fatalf("snapshot mismatch: %+v", s)
	}
	var withdrawn LeaseRecord
	if withdrawn.Snapshot().Announced {
		t.Fatal("withdrawn record reports announced")
	}
}

func TestRefreshWithin(t *testing.T) {
	if got := RefreshWithin(0); got != FreshLeaseTTL/2 {
		t.Fatalf("RefreshWithin(0)=%d", got)
	}
	if got := RefreshWithin(100); got != 50 {
		t.Fatalf("RefreshWithin(100)=%d", got)
	}
}

// V70 P0.4: headroom weighting restores the intended semantics — the
// node with the most SPARE weaker-direction capacity gets the largest
// share; a busy node no longer grows heavier by being busy; a node with
// no observed capability honestly maps to the floor.
func TestNormalizeHeadroomInversionFix(t *testing.T) {
	// busy-but-capable node: link 1000/500, load 950/490 => headroom
	// 50/10 => weight follows the weaker spare (10 => 2)
	busy := NormalizeHeadroom(1000, 950, 500, 490)
	// idle node with a remembered estimate: link 500/500, load 0
	// => headroom 500/500 => weight 51 (capped by bounds)
	idle := NormalizeHeadroom(500, 0, 500, 0)
	if busy >= idle {
		t.Fatalf("headroom weighting inverted: busy=%d idle=%d", busy, idle)
	}
	// never observed (pre-V70 daemon): estimate 0, load whatever
	legacy := NormalizeHeadroom(0, 950, 0, 490)
	if legacy != MinWeight {
		t.Fatalf("no observed capability must map to MinWeight, got %d", legacy)
	}
	// saturated (load > estimate) clamps to 0 => MinWeight
	sat := NormalizeHeadroom(100, 200, 50, 100)
	if sat != MinWeight {
		t.Fatalf("saturated node must clamp to MinWeight, got %d", sat)
	}
}

func TestNormalizeHeadroomDL(t *testing.T) {
	// (values chosen below the MaxWeightBounded compression so the
	// ordering stays observable: busy spare 5 Mbps -> weight 1; idle
	// capable spare 100 Mbps -> weight 4)
	if NormalizeHeadroomDL(100, 95) >= NormalizeHeadroomDL(100, 0) {
		t.Fatal("DL headroom inversion: busy node weighed >= idle capable node")
	}
	if NormalizeHeadroomDL(0, 50) != MinWeight {
		t.Fatal("unknown capability must map to MinWeight")
	}
	if NormalizeHeadroomDL(100, 200) != MinWeight {
		t.Fatal("saturated must clamp to MinWeight")
	}
}
