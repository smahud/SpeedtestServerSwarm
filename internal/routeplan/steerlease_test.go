package routeplan

// steerlease_test.go — V64 Workstream C regressions: the C-3′
// target-bound steering lease (validation, signing, binding, and the
// V15-lease separation invariants).

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"
)

func testSteerLease() SteeringLease {
	return SteeringLease{
		Version:           SteeringLeaseVersion,
		NetworkID:         "net-test",
		NodeID:            "n-worker",
		TargetHostname:    "speedtest.lumajangnetworks.my.id",
		TargetServerID:    "75239",
		TargetNodeID:      "n-target",
		VIP:               "45.126.249.250",
		TargetIdentityRev: 7,
		TargetIdentitySHA: strings.Repeat("cd", 32),
		TargetDnsTTL:      300,
		TargetDnsObserved: time.Now().Unix(),
		Transport:         TransportVXLAN,
		Iface:             "vx61",
		LocalPort:         8080,
		Rev:               1,
		Weight:            2,
		IssuedAt:          time.Now().Unix(),
		ExpiresAt:         time.Now().Unix() + 240,
		Nonce:             "0123456789abcdef",
	}
}

func TestSteerLeaseValidate(t *testing.T) {
	if err := testSteerLease().Validate(); err != nil {
		t.Fatalf("valid steering lease rejected: %v", err)
	}
	bad := []func(*SteeringLease){
		func(l *SteeringLease) { l.Version = 1 }, // the V15 namespace must never parse as a steer lease
		func(l *SteeringLease) { l.TargetHostname = "" },
		func(l *SteeringLease) { l.TargetHostname = "45.126.249.250" }, // IP literal banned
		func(l *SteeringLease) { l.TargetHostname = "UPPER.example" },
		func(l *SteeringLease) { l.TargetNodeID = "" },
		func(l *SteeringLease) { l.TargetIdentityRev = 0 }, // unaudited target
		func(l *SteeringLease) { l.TargetIdentitySHA = "" },
		func(l *SteeringLease) { l.TargetIdentitySHA = "short" },
		func(l *SteeringLease) { l.VIP = "10.0.0.1" }, // private target must be refused
		func(l *SteeringLease) { l.VIP = "not-an-ip" },
		func(l *SteeringLease) { l.Transport = "gre" }, // closed set
		func(l *SteeringLease) { l.Transport = "" },
		func(l *SteeringLease) { l.Iface = "bad iface;rm" }, // closed iface shape
		func(l *SteeringLease) { l.Iface = "" },
		func(l *SteeringLease) { l.LocalPort = 0 },
		func(l *SteeringLease) { l.LocalPort = 70000 },
		func(l *SteeringLease) { l.Weight = 0 },
		func(l *SteeringLease) { l.Nonce = "" },
		func(l *SteeringLease) { l.TargetDnsObserved = 0 },
		func(l *SteeringLease) { l.IssuedAt = 10; l.ExpiresAt = 10 },
	}
	for i, mutate := range bad {
		l := testSteerLease()
		mutate(&l)
		if err := l.Validate(); err == nil {
			t.Fatalf("case %d: invalid steering lease accepted", i)
		}
	}
}

func TestSteerLeaseSignVerifyRoundtrip(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	l := testSteerLease()
	env, err := SignSteering(priv, l)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifySteering(pub, env)
	if err != nil {
		t.Fatal(err)
	}
	if got.TargetHostname != l.TargetHostname || got.NodeID != l.NodeID || got.VIP != l.VIP || got.Transport != l.Transport {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	// tamper
	env.Payload[5] ^= 1
	if _, err := VerifySteering(pub, env); err == nil {
		t.Fatal("tampered steer lease accepted")
	}
	// wrong anchor
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	env2, _ := SignSteering(priv, l)
	if _, err := VerifySteering(otherPub, env2); err == nil {
		t.Fatal("wrong anchor accepted for steer lease")
	}
}

func TestSteerLeaseBoundToWorkerNotTarget(t *testing.T) {
	l := testSteerLease()
	if err := l.BoundTo("net-test", "n-worker"); err != nil {
		t.Fatalf("worker binding failed: %v", err)
	}
	// the TARGET node must NOT be bound (the lease grants the WORKER)
	if err := l.BoundTo("net-test", "n-target"); err == nil {
		t.Fatal("steering lease must bind the worker, not the target")
	}
	if err := l.BoundTo("other-net", "n-worker"); err == nil {
		t.Fatal("network binding must fail closed")
	}
}

func TestV15LeaseAndSteerLeaseNamespacesSeparate(t *testing.T) {
	// A signed V15 RouteLease envelope must NEVER verify as a SteeringLease
	// and vice versa (version namespaces are disjoint).
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	rl := RouteLease{
		Version: LeaseVersion, NetworkID: "net", NodeID: "n", VIP: "198.51.100.100",
		PrefixLen: 32, Iface: "lo", Rev: 1, Weight: 1,
		IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Unix() + 240, Nonce: "abc",
	}
	env, err := SignLease(priv, rl)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifySteering(pub, env); err == nil {
		t.Fatal("V15 lease envelope verified as a steering lease (namespace leak)")
	}
	slEnv, err := SignSteering(priv, testSteerLease())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyLease(pub, slEnv); err == nil {
		t.Fatal("steering lease envelope verified as a V15 lease (namespace leak)")
	}
}

func TestSteerLeaseExpiredAndSnapshot(t *testing.T) {
	l := testSteerLease()
	if l.Expired(time.Now().Unix()) {
		t.Fatal("fresh lease must not be expired")
	}
	l.ExpiresAt = time.Now().Unix() - 4000
	if !l.Expired(time.Now().Unix()) {
		t.Fatal("old lease must be expired")
	}
	rec := SteeringLeaseRecord{Applied: true, Lease: testSteerLease(), AppliedAt: time.Now().Unix()}
	snap := rec.Snapshot()
	if !snap.Announced || snap.VIP != "45.126.249.250" || !strings.Contains(snap.LastNote, "c3 ") {
		t.Fatalf("snapshot wrong: %+v", snap)
	}
	if s := (SteeringLeaseRecord{}).Snapshot(); s.Announced {
		t.Fatal("unapplied record must snapshot as not announced")
	}
}
