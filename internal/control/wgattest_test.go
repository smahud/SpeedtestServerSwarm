package control

import (
	"testing"

	"crypto/ed25519"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// TestWGAttestVerify (V62 WG-SEC-01): the versioned "wg1" attestation —
// valid signature verifies; a DIFFERENT signer (key substitution), a
// tampered field, and replay across messages all fail; legitimate
// rotation by the SAME identity is a fresh valid signature.
func TestWGAttestVerify(t *testing.T) {
	ident, err := swarm.NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	nodeID := string(ident.NodeID())
	pub := ident.Priv.Public().(ed25519.PublicKey)
	nonce := "1700000000"

	sign := func(wgPub, wgSTUN string) []byte {
		b := swarm.WGAttestBinder(nodeID, wgPub, wgSTUN, nonce)
		return ed25519.Sign(ident.Priv, []byte(b))
	}

	wgPub1 := "vGPub1ExAmPl3vGPub1ExAmPl3vGPub1ExAmPl3vGPub1="
	wgPub2 := "vGPub2ExAmPl3vGPub2ExAmPl3vGPub2ExAmPl3vGPub2="
	stun := "203.0.113.9:8080"

	// valid attestation verifies
	if !verifyWGAttest(nodeID, wgPub1, stun, nonce, sign(wgPub1, stun), pub) {
		t.Fatal("valid attestation must verify")
	}
	// ROTATION: the same identity signs a DIFFERENT key — accepted (this is
	// the legitimate-rotation property)
	if !verifyWGAttest(nodeID, wgPub2, stun, nonce, sign(wgPub2, stun), pub) {
		t.Fatal("rotated key signed by the same identity must verify")
	}
	// SUBSTITUTION: the claim says wgPub1 but the signature covers wgPub2
	if verifyWGAttest(nodeID, wgPub1, stun, nonce, sign(wgPub2, stun), pub) {
		t.Fatal("mismatched attestation (signature over a different key) must fail")
	}
	// a DIFFERENT signer (the attacker's identity) never verifies
	_, attackerPriv, _ := ed25519.GenerateKey(nil)
	attackSig := ed25519.Sign(attackerPriv, []byte(swarm.WGAttestBinder(nodeID, wgPub1, stun, nonce)))
	if verifyWGAttest(nodeID, wgPub1, stun, nonce, attackSig, pub) {
		t.Fatal("attacker-signed attestation must fail")
	}
	// endpoint tampering fails
	if verifyWGAttest(nodeID, wgPub1, "198.51.100.1:8080", nonce, sign(wgPub1, stun), pub) {
		t.Fatal("tampered endpoint must fail")
	}
	// a different nonce (replay across messages) fails
	if verifyWGAttest(nodeID, wgPub1, stun, "1700000300", sign(wgPub1, stun), pub) {
		t.Fatal("attestation bound to a different nonce must fail")
	}
	// empty signature fails
	if verifyWGAttest(nodeID, wgPub1, stun, nonce, nil, pub) {
		t.Fatal("empty signature must fail")
	}
}

// TestWGAttestVersionFloor (V62 WG-SEC-01 versioned enforcement): versions
// at/above the floor require the attestation; older versions keep the
// legacy unsigned contract (rolling upgrade).
func TestWGAttestVersionFloor(t *testing.T) {
	if !wgAttestRequired("1.6.0-beta.10") {
		t.Fatal("the floor version itself must require attestation")
	}
	if !wgAttestRequired("1.6.0-beta.11") {
		t.Fatal("beta.11 > beta.10 (numeric suffix compare) must require")
	}
	if !wgAttestRequired("1.6.0") {
		t.Fatal("the release form must require (prerelease < release)")
	}
	if !wgAttestRequired("1.7.0") {
		t.Fatal("1.7.0 must require")
	}
	if !wgAttestRequired("garbage-version") {
		t.Fatal("unknown/unparseable versions must require (fail toward the new contract)")
	}
	if wgAttestRequired("1.6.0-beta.9") {
		t.Fatal("beta.9 < beta.10 (numeric suffix compare) must keep the legacy path")
	}
	if wgAttestRequired("1.5.9") {
		t.Fatal("1.5.9 must keep the legacy path")
	}
	// the comparator's core cases
	if !versionLess("1.6.0-beta.9", "1.6.0-beta.10") {
		t.Fatal("beta.9 < beta.10")
	}
	if versionLess("1.6.0-beta.10", "1.6.0-beta.9") {
		t.Fatal("asymmetry: beta.10 must not be < beta.9")
	}
	if !versionLess("1.6.0-beta.10", "1.6.0") {
		t.Fatal("prerelease < release")
	}
	if versionLess("1.6.0", "1.6.0") {
		t.Fatal("equal versions are not less")
	}
}

// TestNewWGRelayKey (V62 WG-SEC-02): issued keys are 32-byte base64, unique
// per issue, and never empty (a crypto/rand failure would return EMPTY —
// fail-closed, not a predictable key).
func TestNewWGRelayKey(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 64; i++ {
		k := newWGRelayKey()
		if k == "" {
			t.Fatal("relay key generation returned empty (fail-closed path)")
		}
		if seen[k] {
			t.Fatal("duplicate relay key issued")
		}
		seen[k] = true
	}
}
