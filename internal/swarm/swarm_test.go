package swarm

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"testing"
	"time"
)

func testKeys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func signEnv(t *testing.T, priv ed25519.PrivateKey, v any) *Signed {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &Signed{Payload: b, KeyID: "test", Signature: ed25519.Sign(priv, b)}
}

func mkPolicy(rev int64) Policy {
	return Policy{NetworkID: "net1", Revision: rev, ValidAfter: time.Now().Unix(), ValidUntil: time.Now().Unix() + 3600, MaxMembers: 1000, AllowedRoles: []string{"node", "master"}}
}

// S01: bad signature rejected
func TestTrustRejectsBadSignature(t *testing.T) {
	rootPub, rootPriv := testKeys(t)
	_, otherPriv := testKeys(t)
	tr := &Trust{RootPub: rootPub}
	env := signEnv(t, otherPriv, mkPolicy(1)) // signed by WRONG key
	if err := tr.Verify(env); err == nil {
		t.Fatal("bad signature accepted")
	}
	envOK := signEnv(t, rootPriv, mkPolicy(1))
	if err := tr.Verify(envOK); err != nil {
		t.Fatalf("good signature rejected: %v", err)
	}
}

// C03: rollback and replay rejected
func TestManifestRollbackRejected(t *testing.T) {
	rootPub, rootPriv := testKeys(t)
	tr := &Trust{RootPub: rootPub}
	cur := &Manifest{NetworkID: "net1", Revision: 5}
	envOld := signEnv(t, rootPriv, Manifest{NetworkID: "net1", Revision: 4, MasterAPI: "https://a", Policy: mkPolicy(4)})
	if _, err := VerifyManifest(tr, envOld, cur, time.Now()); err == nil {
		t.Fatal("rollback accepted")
	}
	// same revision, different master => conflict
	envConf := signEnv(t, rootPriv, Manifest{NetworkID: "net1", Revision: 5, MasterAPI: "https://b", Policy: mkPolicy(5)})
	if _, err := VerifyManifest(tr, envConf, cur, time.Now()); err == nil {
		t.Fatal("conflicting same-revision accepted")
	}
	// legit newer revision passes
	envNew := signEnv(t, rootPriv, Manifest{NetworkID: "net1", Revision: 6, MasterAPI: "https://c", Policy: mkPolicy(6)})
	if _, err := VerifyManifest(tr, envNew, cur, time.Now()); err != nil {
		t.Fatalf("newer manifest rejected: %v", err)
	}
}

// stale/expired manifest rejected
func TestManifestExpiry(t *testing.T) {
	rootPub, rootPriv := testKeys(t)
	tr := &Trust{RootPub: rootPub}
	p := mkPolicy(1)
	p.ValidUntil = time.Now().Add(-time.Hour).Unix() // expired
	env := signEnv(t, rootPriv, Manifest{NetworkID: "net1", Revision: 1, Policy: p})
	if _, err := VerifyManifest(tr, env, nil, time.Now()); err == nil {
		t.Fatal("expired manifest accepted")
	}
}

// foreign network id rejected
func TestManifestForeignNetwork(t *testing.T) {
	rootPub, rootPriv := testKeys(t)
	tr := &Trust{RootPub: rootPub}
	cur := &Manifest{NetworkID: "net1", Revision: 5}
	env := signEnv(t, rootPriv, Manifest{NetworkID: "other", Revision: 6, Policy: mkPolicy(6)})
	if _, err := VerifyManifest(tr, env, cur, time.Now()); err == nil {
		t.Fatal("network id change accepted")
	}
}

// C04 (V3 semantics): gossip convergence between two peers through
// controller-SIGNED snapshot envelopes. A malicious peer pushing an
// unsigned or wrongly-signed envelope changes nothing.
func TestGossipConvergence(t *testing.T) {
	_, signerPriv := testKeys(t)
	anchorPub := signerPriv.Public().(ed25519.PublicKey)
	anchor := SingleAnchor{Pub: anchorPub}
	regA := NewRegistry()
	regB := NewRegistry()
	gB := NewGossiper("node-b", regB)
	now := time.Now()
	// A knows two members (as if from a verified controller snapshot)
	regA.Upsert(Member{ID: "m1", Health: "healthy", LastSeen: now})
	regA.Upsert(Member{ID: "m2", Health: "healthy", LastSeen: now})
	doc := SnapshotDoc{NetworkID: "net1", Revision: 3, IssuedAt: now.Unix(), Members: regA.All()}
	env := signEnv(t, signerPriv, doc)
	// A pushes the signed envelope to B
	gs := &GossipState{From: "node-a", SeenAt: now.Unix(), Snapshot: env}
	applied := gB.Apply(gs, anchor)
	if applied != 2 {
		t.Fatalf("B applied %d, want 2", applied)
	}
	if regB.Len() != 2 {
		t.Fatalf("B has %d members, want 2", regB.Len())
	}
	// replay of the same state: dedup -> 0 applied
	if gB.Apply(gs, anchor) != 0 {
		t.Fatal("duplicate gossip applied again")
	}
	// forged envelope (signed by a NON-controller key): nothing applied
	_, attacker := testKeys(t)
	fake := signEnv(t, attacker, doc)
	if n := gB.Apply(&GossipState{From: "node-a", SeenAt: now.Unix() + 5, Snapshot: fake}, anchor); n != 0 {
		t.Fatalf("forged envelope applied %d records", n)
	}
	if regB.Len() != 2 {
		t.Fatalf("forged envelope changed membership: %d", regB.Len())
	}
	// stale revision (anti-entropy drop)
	old := signEnv(t, signerPriv, SnapshotDoc{NetworkID: "net1", Revision: 1, IssuedAt: now.Unix(), Members: []Member{{ID: "m1", Health: "healthy", LastSeen: now}}})
	if n := gB.Apply(&GossipState{From: "node-a", SeenAt: now.Unix() + 6, Snapshot: old}, anchor); n != 0 {
		t.Fatalf("stale revision applied %d", n)
	}
	// unsigned raw records: never applied (no envelope, no application)
	if n := gB.Apply(&GossipState{From: "node-a", SeenAt: now.Unix() + 7}, anchor); n != 0 {
		t.Fatalf("empty state applied %d", n)
	}
	// rate limit: 7th exchange within a minute is dropped
	n := 0
	for i := 0; i < 8; i++ {
		if gB.RateOK("peer-x", now) {
			n++
		}
	}
	if n > PerPeerPerMinute {
		t.Fatalf("rate limit allowed %d > %d", n, PerPeerPerMinute)
	}
}

// advances() reporting (F06 fix): a fresh record and a genuinely newer
// record both count; a duplicate does not.
func TestRegistryAdvancesCounts(t *testing.T) {
	r := NewRegistry()
	now := time.Now()
	m1 := Member{ID: "m1", Epoch: 1, Health: "healthy", LastSeen: now}
	if !r.advances(m1) {
		t.Fatal("insert should advance")
	}
	r.Upsert(m1)
	if r.advances(m1) {
		t.Fatal("duplicate should not advance")
	}
	if !r.advances(Member{ID: "m1", Epoch: 2, Health: "healthy", LastSeen: now}) {
		t.Fatal("newer epoch should advance")
	}
	if !r.advances(Member{ID: "m1", Epoch: 1, Health: "healthy", LastSeen: now.Add(time.Second)}) {
		t.Fatal("fresher lastSeen should advance")
	}
}

// C06: health classification hysteresis
func TestHealthHysteresis(t *testing.T) {
	reg := NewRegistry()
	now := time.Now()
	reg.Upsert(Member{ID: "m1", Health: "healthy", LastSeen: now})
	reg.Upsert(Member{ID: "m2", Health: "offline", LastSeen: now})
	reg.Upsert(Member{ID: "m3", Health: "quarantined", LastSeen: now})
	healthy := reg.Healthy()
	if len(healthy) != 1 || healthy[0].ID != "m1" {
		t.Fatalf("healthy = %v", healthy)
	}
}

// identity signing round-trip
func TestIdentitySignVerify(t *testing.T) {
	id, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	env, err := id.Sign(map[string]string{"k": "v"})
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(id.Pub, env.Payload, env.Signature) {
		t.Fatal("identity signature invalid")
	}
	if id.NodeID() == "" {
		t.Fatal("empty node id")
	}
}
