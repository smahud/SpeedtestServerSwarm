package swarm

// S04 negative tests (Phase-A obligations):
//   G1 stale write-back: an older-Epoch record must NOT overwrite a newer one
//   G2 tombstone: a revoked member cannot be revived by any later record
//   G3 identity persistence: LoadIdentity is stable across restarts and
//      refuses a corrupted/over-permissive key file (fail closed)

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// G1: stale write-back rejected — monotonic epoch rule.
func TestRegistryStaleWritebackRejected(t *testing.T) {
	r := NewRegistry()
	now := time.Now()
	r.Upsert(Member{ID: "m1", Epoch: 5, Health: "healthy", LastSeen: now})
	r.Upsert(Member{ID: "m1", Epoch: 3, Health: "healthy", LastSeen: now.Add(time.Hour)})
	m, _ := r.Get("m1")
	if m.Epoch != 5 {
		t.Fatalf("stale epoch overwrote newer: got epoch %d", m.Epoch)
	}
	// same epoch + older LastSeen is a no-op too
	r.Upsert(Member{ID: "m1", Epoch: 5, Health: "healthy", LastSeen: now.Add(-time.Hour)})
	m, _ = r.Get("m1")
	if !m.LastSeen.Equal(now) {
		t.Fatal("same-epoch stale lastSeen overwrote")
	}
	// higher epoch applies
	r.Upsert(Member{ID: "m1", Epoch: 6, Health: "healthy", LastSeen: now})
	m, _ = r.Get("m1")
	if m.Epoch != 6 {
		t.Fatal("higher epoch not applied")
	}
}

// G2: revocation tombstone cannot be revived by gossip.
func TestRevokedTombstoneNotRevived(t *testing.T) {
	r := NewRegistry()
	now := time.Now()
	r.Upsert(Member{ID: "m1", Epoch: 5, Health: "healthy", LastSeen: now})
	r.Upsert(Member{ID: "m1", Epoch: 6, Health: "revoked", LastSeen: now})
	// gossip tries to bring it back healthy at ANY epoch
	r.Upsert(Member{ID: "m1", Epoch: 99, Health: "healthy", LastSeen: now.Add(time.Hour)})
	m, _ := r.Get("m1")
	if m.Health != "revoked" {
		t.Fatalf("revived revoked member: %+v", m)
	}
}

// G3: durable identity — stable NodeID across reload; fail-closed on
// world-readable key material.
func TestIdentityPersistence(t *testing.T) {
	dir := t.TempDir()
	id1, err := LoadIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	id2, err := LoadIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	if id1.NodeID() != id2.NodeID() {
		t.Fatal("NodeID not stable across reload")
	}
	if string(id1.Priv) != string(id2.Priv) {
		t.Fatal("private key not stable across reload")
	}
	// fail closed: chmod 0644 identity file must be refused
	if err := os.Chmod(filepath.Join(dir, "identity.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIdentity(dir); err == nil {
		t.Fatal("world-readable identity file accepted")
	}
	// fail closed: corrupt file refused (no silent re-mint)
	os.Chmod(filepath.Join(dir, "identity.json"), 0o600)
	os.WriteFile(filepath.Join(dir, "identity.json"), []byte(`{"priv":"zz"}`), 0o600)
	if _, err := LoadIdentity(dir); err == nil {
		t.Fatal("corrupt identity file accepted — a second identity would be minted")
	}
}

// ChallengeStore single-use semantics through the swarm API directly.
func TestChallengeSingleUse(t *testing.T) {
	cs := NewChallengeStore(time.Minute)
	cs.Issue("n-a", 1000)
	if _, ok := cs.Consume("n-a", 1001); !ok {
		t.Fatal("fresh challenge not consumable")
	}
	if _, ok := cs.Consume("n-a", 1002); ok {
		t.Fatal("challenge consumed twice")
	}
	// expiry
	cs.Issue("n-b", 1000)
	if _, ok := cs.Consume("n-b", 1000+61); ok {
		t.Fatal("expired challenge accepted")
	}
	// wrong node binding
	cs.Issue("n-c", 1000)
	if _, ok := cs.Consume("n-other", 1001); ok {
		t.Fatal("challenge issued for one node consumed by another")
	}
}
