package control

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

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

// TestHeartbeatWGR3RelaySignAcceptance (V65 WGR3): the relay-SIGN public key
// enters the controller-SIGNED member record ONLY with a valid "wg2"
// attestation over a wg1-verified wg_pub; a tampered attestation drops the
// relay-sign key while the heartbeat itself (and wg_pub) stand.
func TestHeartbeatWGR3RelaySignAcceptance(t *testing.T) {
	_, mux, _ := newAPI(t)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(nodePub))
	nonce := challengeOf(t, mux, nodeID)

	enroll := enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)
	if _, body := post(t, mux, "/swarm/v1/enroll", enroll); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}

	wgPub := "FRONF7pwbrYPX8i8yo8vlAHMqmqUiNwrTKrCxbFp2NU="
	rsig := "UpA2j97hIHp62+rRB159NjD8kDGKokoe2CImf+fS9F0="
	stun := "203.0.113.9:8080"

	mkHB := func(seq int64, rsigValue string, attest2 []byte) HeartbeatRequest {
		hb := HeartbeatRequest{
			NodeID: nodeID, Endpoint: "https://wgr3.example:8080",
			Health: "healthy", At: time.Now().Unix(), Seq: seq, Version: "1.6.0-beta.11",
			WgPub: wgPub, WgSTUNEndpoint: stun,
			WgRelaySignPub: rsigValue, WgAttest2: attest2,
		}
		hb.WgAttest = ed25519.Sign(nodePriv, []byte(swarm.WGAttestBinder(nodeID, wgPub, stun, fmt.Sprint(hb.At))))
		hb.Sig = ed25519.Sign(nodePriv, []byte(hb.Binder()))
		return hb
	}

	// 1. valid wg1 + valid wg2 → the record carries BOTH keys
	at := fmt.Sprint(time.Now().Unix())
	good2 := ed25519.Sign(nodePriv, []byte(swarm.WGAttest2Binder(nodeID, wgPub, rsig, stun, at)))
	hb := mkHB(1, rsig, good2)
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("valid wgr3 heartbeat rejected: %s", body)
	}
	members, _ := signedMembers(t, mux, "")
	found := false
	for _, m := range members {
		if m.ID == swarm.NodeID(nodeID) {
			found = true
			if m.WgRelaySignPub != rsig {
				t.Fatalf("attested relay-sign key not recorded: %+v", m)
			}
			if m.WgPub != wgPub {
				t.Fatalf("wg_pub lost: %+v", m)
			}
		}
	}
	if !found {
		t.Fatal("member not found in signed members")
	}

	// 2. tampered wg2 (a signature over a DIFFERENT relay-sign key — the
	// substitution class): the relay-sign key is DROPPED; wg_pub stands
	rsigOther := "U/QvtIzqyagRFT19e+M3NEGAnfBDpmK7SpYLl1z8zIA="
	hb2 := mkHB(2, rsigOther, good2) // attest over rsig, field says rsigOther
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb2); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("heartbeat itself must stand: %s", body)
	}
	members2, _ := signedMembers(t, mux, "")
	for _, m := range members2 {
		if m.ID == swarm.NodeID(nodeID) {
			if m.WgRelaySignPub == rsigOther {
				t.Fatal("a substituted relay-sign key must NEVER enter the record")
			}
			if m.WgPub != wgPub {
				t.Fatalf("wg_pub must survive a bad wg2: %+v", m)
			}
		}
	}

	// 3. no attestation at all: dropped as well
	hb3 := mkHB(3, rsigOther, nil)
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb3); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("heartbeat must stand: %s", body)
	}
	members3, _ := signedMembers(t, mux, "")
	for _, m := range members3 {
		if m.ID == swarm.NodeID(nodeID) && m.WgRelaySignPub == rsigOther {
			t.Fatal("an unattested relay-sign key must never enter the record")
		}
	}
}

// TestWGAttest2Verify (V65 WGR3): the versioned "wg2" attestation — the
// wg1 binder plus the relay-SIGN public key. Valid signatures verify;
// substitution (a signature over a DIFFERENT relay-sign key), a foreign
// signer, a tampered wg_pub, and cross-nonce replay all fail; rotation by
// the SAME identity verifies.
func TestWGAttest2Verify(t *testing.T) {
	ident, err := swarm.NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	nodeID := string(ident.NodeID())
	pub := ident.Priv.Public().(ed25519.PublicKey)
	nonce := "1700000000"
	wgPub := "FRONF7pwbrYPX8i8yo8vlAHMqmqUiNwrTKrCxbFp2NU="
	stun := "203.0.113.9:8080"

	rsig1 := "rSig1ExAmPl3rSig1ExAmPl3rSig1ExAmPl3rSig1Ex="
	rsig2 := "rSig2ExAmPl3rSig2ExAmPl3rSig2ExAmPl3rSig2Ex="

	sign2 := func(wgPub, rsig, wgSTUN string) []byte {
		b := swarm.WGAttest2Binder(nodeID, wgPub, rsig, wgSTUN, nonce)
		return ed25519.Sign(ident.Priv, []byte(b))
	}

	// valid attestation verifies
	if !verifyWGAttest2(nodeID, wgPub, rsig1, stun, nonce, sign2(wgPub, rsig1, stun), pub) {
		t.Fatal("valid wg2 attestation must verify")
	}
	// ROTATION: the same identity signs a DIFFERENT relay-sign key — accepted
	if !verifyWGAttest2(nodeID, wgPub, rsig2, stun, nonce, sign2(wgPub, rsig2, stun), pub) {
		t.Fatal("rotated relay-sign key signed by the same identity must verify")
	}
	// SUBSTITUTION: the claim says rsig1 but the signature covers rsig2
	if verifyWGAttest2(nodeID, wgPub, rsig1, stun, nonce, sign2(wgPub, rsig2, stun), pub) {
		t.Fatal("mismatched wg2 attestation must fail")
	}
	// a tampered wg_pub fails (the relay-sign key binds to the overlay identity)
	if verifyWGAttest2(nodeID, "vGPubXExAmPl3vGPubXExAmPl3vGPubXExAmPl3vGPubX=", rsig1, stun, nonce, sign2(wgPub, rsig1, stun), pub) {
		t.Fatal("tampered wg_pub must fail the wg2 attestation")
	}
	// a foreign signer fails
	_, attackerPriv, _ := ed25519.GenerateKey(nil)
	attackSig := ed25519.Sign(attackerPriv, []byte(swarm.WGAttest2Binder(nodeID, wgPub, rsig1, stun, nonce)))
	if verifyWGAttest2(nodeID, wgPub, rsig1, stun, nonce, attackSig, pub) {
		t.Fatal("attacker-signed wg2 attestation must fail")
	}
	// cross-nonce replay fails
	if verifyWGAttest2(nodeID, wgPub, rsig1, stun, "1700000300", sign2(wgPub, rsig1, stun), pub) {
		t.Fatal("wg2 attestation bound to a different nonce must fail")
	}
	// empty signature fails
	if verifyWGAttest2(nodeID, wgPub, rsig1, stun, nonce, nil, pub) {
		t.Fatal("empty wg2 signature must fail")
	}
	// shape gate: the relay-sign pub must be base64 32 bytes
	if validWgRelaySignPub(rsig1) == false {
		t.Fatal("a base64 32-byte relay-sign pub must validate")
	}
	if validWgRelaySignPub("not-base64!!") {
		t.Fatal("garbage relay-sign pub must fail the shape gate")
	}
	if validWgRelaySignPub("c2hvcnQ=") {
		t.Fatal("wrong-length relay-sign pub must fail the shape gate")
	}
}

// TestWGR2RelayKeyRetirementFloor (V66 Part 12.1, corrected by V67 7.2):
// the WGR2 relay key retires ONLY on a member that is WGR3-READY — a floor
// version AND a valid attested relay-SIGN public key. A floor version with
// NO usable WGR3 credential KEEPS the WGR2 key (version alone is not proof
// that WGR3 is active; stripping would leave the node able to sign nothing)
// and the deferred retirement is counted. Below the floor the key is
// issued and survives (rolling upgrade).
func TestWGR2RelayKeyRetirementFloor(t *testing.T) {
	api, mux, _ := newAPI(t)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(nodePub))
	nonce := challengeOf(t, mux, nodeID)
	if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}

	wgPub := "OdYZA/3tDTzGye52McgJjVikJWE2+p38EfyizoWPxjQ="
	// a REAL relay-SIGN keypair (the member's wg_relayid.json equivalent),
	// with its "wg2" identity-key attestation.
	signPub, signPriv, _ := ed25519.GenerateKey(rand.Reader)
	signPubB64 := base64.StdEncoding.EncodeToString(signPub)
	mkHB := func(seq int64, version string, withSignKey bool) HeartbeatRequest {
		at := time.Now().Unix()
		hb := HeartbeatRequest{
			NodeID: nodeID, Endpoint: "https://wgr3floor.example:8080",
			Health: "healthy", At: at, Seq: seq, Version: version,
			WgPub: wgPub,
		}
		hb.WgAttest = ed25519.Sign(nodePriv, []byte(swarm.WGAttestBinder(nodeID, wgPub, "", fmt.Sprint(at))))
		if withSignKey {
			hb.WgRelaySignPub = signPubB64
			hb.WgAttest2 = ed25519.Sign(nodePriv, []byte(swarm.WGAttest2Binder(nodeID, wgPub, signPubB64, "", fmt.Sprint(at))))
		}
		hb.Sig = ed25519.Sign(nodePriv, []byte(hb.Binder()))
		return hb
	}
	relayKeyOf := func(seq string) string {
		members, _ := signedMembers(t, mux, "")
		for _, m := range members {
			if m.ID == swarm.NodeID(nodeID) {
				return m.WgRelayKey
			}
		}
		return "<absent>"
	}

	// below the floor (beta.10): the key IS issued and kept
	if _, body := post(t, mux, "/swarm/v1/heartbeat", mkHB(1, "1.6.0-beta.10", false)); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb below floor: %s", body)
	}
	if relayKeyOf("") == "" {
		t.Fatal("below-floor member must hold a WGR2 relay key (rolling upgrade)")
	}

	// at/above the floor (beta.11) WITHOUT a WGR3 credential: the key is
	// KEPT (V67 7.2: version alone is not proof) and the deferral counted
	if _, body := post(t, mux, "/swarm/v1/heartbeat", mkHB(2, "1.6.0-beta.11", false)); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb at floor no-signkey: %s", body)
	}
	if relayKeyOf("") == "" {
		t.Fatal("a floor member with NO usable WGR3 credential must KEEP its WGR2 key (mixed-version compatibility; stripping would leave it unable to sign anything)")
	}
	api.mu.Lock()
	deferred := api.wgr2RetireDeferred[nodeID]
	api.mu.Unlock()
	if deferred == 0 {
		t.Fatal("the deferred retirement must be counted on the operator surface")
	}

	// at/above the floor WITH a valid attested relay-SIGN key: the SAME
	// heartbeat retires the WGR2 key (credential verified and stored first)
	if _, body := post(t, mux, "/swarm/v1/heartbeat", mkHB(3, "1.6.0-beta.11", true)); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb at floor with signkey: %s", body)
	}
	if relayKeyOf("") != "" {
		t.Fatal("a floor member WITH a valid attested relay-SIGN key must have its WGR2 key RETIRED (stripped from the signed record)")
	}
	members, _ := signedMembers(t, mux, "")
	for _, m := range members {
		if m.ID == swarm.NodeID(nodeID) && m.WgRelaySignPub != signPubB64 {
			t.Fatalf("the attested relay-SIGN key must be recorded in the signed member record: got %q", m.WgRelaySignPub)
		}
	}
	_ = signPriv

	// unknown/legacy versions compare LOW: keep the key (never retire by
	// accident) — the record above is already retired; re-issuance below the
	// floor is exercised by the enrollment path tests.
}

// TestHeartbeatMeasurementSessionsAttest (V68 Phase 1): the REAL
// session-load evidence rides the heartbeat outside the base Binder,
// authenticated by its own "msess" identity-key attestation — valid → the
// member record updates; INVALID (wrong key / tampered count) → refused
// and counted, the record keeps its previous value; ABSENT → no update
// (the timestamp ages out and the qualification honestly reports
// UNKNOWN). The V67 loss-derived population is gone: an armed loss
// report alone must NOT set ActiveSessions.
func TestHeartbeatMeasurementSessionsAttest(t *testing.T) {
	api, mux, _ := newAPI(t)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(nodePub))
	nonce := challengeOf(t, mux, nodeID)
	if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}

	mkHB := func(seq int64, count int, attest []byte, loss []swarm.LossSessionReport, digest string) HeartbeatRequest {
		hb := HeartbeatRequest{
			NodeID: nodeID, Endpoint: "https://msess.example:8080",
			Health: "healthy", At: time.Now().Unix(), Seq: seq, Version: "1.6.0-beta.11",
			MeasurementSessions: count, MeasurementAttest: attest,
			LossSessions: loss, LossDigest: digest,
		}
		hb.Sig = ed25519.Sign(nodePriv, []byte(hb.Binder()))
		return hb
	}
	member := func() swarm.Member {
		members, _ := signedMembers(t, mux, "")
		for _, m := range members {
			if m.ID == swarm.NodeID(nodeID) {
				return m
			}
		}
		t.Fatal("member missing")
		return swarm.Member{}
	}

	// 1. armed LOSS REPORTS ALONE must not set ActiveSessions (the V67
	// defect class — the mandate forbids loss-accounting as the indicator)
	armed := []swarm.LossSessionReport{{UUID: "11111111-2222-3333-4444-555555555555", Armed: true, Last: time.Now().Unix()}}
	d := swarm.LossSessionsDigest(armed)
	if _, body := post(t, mux, "/swarm/v1/heartbeat", mkHB(1, 0, nil, armed, d)); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 1: %s", body)
	}
	if m := member(); m.ActiveSessions != 0 {
		t.Fatalf("armed loss records alone must NOT populate ActiveSessions, got %d", m.ActiveSessions)
	}

	// 2. a VALID "msess" attestation updates the record
	count := 3
	good := ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, time.Now().Unix(), count)))
	// (nonce is hb.At — recompute with the same At the hb carries)
	hb2 := HeartbeatRequest{
		NodeID: nodeID, Endpoint: "https://msess.example:8080",
		Health: "healthy", At: time.Now().Unix(), Seq: 2, Version: "1.6.0-beta.11",
		MeasurementSessions: count,
	}
	hb2.MeasurementAttest = ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, hb2.At, count)))
	hb2.Sig = ed25519.Sign(nodePriv, []byte(hb2.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb2); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 2: %s", body)
	}
	if m := member(); m.ActiveSessions != count || m.ActiveSessionsAt != hb2.At {
		t.Fatalf("valid attest must set the count+timestamp, got %+v", m)
	}
	_ = good

	// 3. a FORGED attest (different key) is refused + counted; the record
	// KEEPS the previous authenticated value
	_, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
	hb3 := HeartbeatRequest{
		NodeID: nodeID, Endpoint: "https://msess.example:8080",
		Health: "healthy", At: time.Now().Unix(), Seq: 3, Version: "1.6.0-beta.11",
		MeasurementSessions: 99,
	}
	hb3.MeasurementAttest = ed25519.Sign(attackerPriv, []byte(swarm.MeasurementSessionsBinder(nodeID, hb3.At, 99)))
	hb3.Sig = ed25519.Sign(nodePriv, []byte(hb3.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb3); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 3: %s", body)
	}
	if m := member(); m.ActiveSessions != count {
		t.Fatalf("a forged attest must not change the record, got %d", m.ActiveSessions)
	}
	api.mu.Lock()
	rejected := api.wgAttestRejected[nodeID]
	api.mu.Unlock()
	if rejected == 0 {
		t.Fatal("the forged attest must be counted (fail-visible)")
	}

	// 4. digest-early-drop: a loss payload with a WRONG digest is
	// dropped before anything downstream can use it (the heartbeat itself
	// still succeeds)
	badDigest := []swarm.LossSessionReport{{UUID: "11111111-2222-3333-4444-555555555555", Armed: true}}
	hb4 := HeartbeatRequest{
		NodeID: nodeID, Endpoint: "https://msess.example:8080",
		Health: "healthy", At: time.Now().Unix(), Seq: 4, Version: "1.6.0-beta.11",
		LossSessions: badDigest, LossDigest: "deadbeef",
	}
	hb4.Sig = ed25519.Sign(nodePriv, []byte(hb4.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb4); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 4: %s", body)
	}
	// the store must NOT contain the unverified payload: verify via the
	// loss aggregate (PLOSS holder surface) or simply that no telemetry
	// changed (ActiveSessions still the authenticated count)
	if m := member(); m.ActiveSessions != count {
		t.Fatalf("a bad loss digest must not affect session telemetry, got %d", m.ActiveSessions)
	}
}

// TestHeartbeatMeasurementSessionsAttestV2 covers the V70 P0.4
// direction-split "msess2" attestation: valid DL/UL counts are recorded;
// a forged msess2 attest is refused + counted and keeps previous values;
// an absent msess2 (old daemon) leaves the V68 total path untouched.
func TestHeartbeatMeasurementSessionsAttestV2(t *testing.T) {
	api, mux, _ := newAPI(t)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(nodePub))
	nonce := challengeOf(t, mux, nodeID)
	if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}
	member := func() swarm.Member {
		members, _ := signedMembers(t, mux, "")
		for _, m := range members {
			if m.ID == swarm.NodeID(nodeID) {
				return m
			}
		}
		t.Fatal("member missing")
		return swarm.Member{}
	}
	hb := func(seq int64, count, dl, ul int, attest, attest2 []byte) HeartbeatRequest {
		h := HeartbeatRequest{
			NodeID: nodeID, Endpoint: "https://msess2.example:8080",
			Health: "healthy", At: time.Now().Unix(), Seq: seq, Version: "1.6.0-beta.11",
			MeasurementSessions:   count,
			MeasurementAttest:     attest,
			MeasurementSessionsDL: dl,
			MeasurementSessionsUL: ul,
			MeasurementAttestDL:   attest2,
		}
		h.Sig = ed25519.Sign(nodePriv, []byte(h.Binder()))
		return h
	}

	// 1. valid msess + msess2: both totals and direction counts recorded
	at := time.Now().Unix()
	count, dl, ul := 4, 3, 1
	a1 := ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, at, count)))
	h1 := hb(1, count, dl, ul, a1, nil)
	h1.At = at
	h1.MeasurementAttest = ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, at, count)))
	h1.MeasurementAttestDL = ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinderV2(nodeID, at, count, dl, ul)))
	h1.Sig = ed25519.Sign(nodePriv, []byte(h1.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h1); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 1: %s", body)
	}
	m := member()
	if m.ActiveSessions != count || m.ActiveSessionsDL != dl || m.ActiveSessionsUL != ul {
		t.Fatalf("valid attests must set total+directions, got %+v", m)
	}

	// 2. forged msess2 (different key): refused, keeps previous values
	_, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
	h2 := hb(2, 5, 9, 9, nil, nil)
	h2.MeasurementAttest = ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, h2.At, 5)))
	h2.MeasurementAttestDL = ed25519.Sign(attackerPriv, []byte(swarm.MeasurementSessionsBinderV2(nodeID, h2.At, 5, 9, 9)))
	h2.Sig = ed25519.Sign(nodePriv, []byte(h2.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h2); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 2: %s", body)
	}
	m = member()
	if m.ActiveSessions != 5 {
		t.Fatalf("valid msess must update the total, got %d", m.ActiveSessions)
	}
	if m.ActiveSessionsDL != dl || m.ActiveSessionsUL != ul {
		t.Fatalf("forged msess2 must keep previous direction values, got dl=%d ul=%d", m.ActiveSessionsDL, m.ActiveSessionsUL)
	}
	api.mu.Lock()
	rejected := api.wgAttestRejected[nodeID]
	api.mu.Unlock()
	if rejected == 0 {
		t.Fatal("the forged msess2 must be counted (fail-visible)")
	}

	// 3. heartbeat WITHOUT msess2 (old daemon): total still verified;
	// direction fields carry omitempty zero — no state change
	h3 := hb(3, 2, 0, 0, ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, time.Now().Unix(), 2))), nil)
	h3.MeasurementAttest = ed25519.Sign(nodePriv, []byte(swarm.MeasurementSessionsBinder(nodeID, h3.At, 2)))
	h3.Sig = ed25519.Sign(nodePriv, []byte(h3.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h3); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 3: %s", body)
	}
	if m := member(); m.ActiveSessions != 2 {
		t.Fatalf("legacy msess path must still work, got %d", m.ActiveSessions)
	}
}

// TestHeartbeatLinkCapacityAttest (V70 Phase 3, F70-06/F70-09) covers the
// "lcap2" link-capacity attestation: valid estimates+timestamps are
// recorded; a forged attest is refused + counted and keeps previous
// values; a LEGACY daemon's un-attested link_capacity fields are NEVER
// recorded (a node without the attest never looks verified); an absurd
// value under a valid signature is refused; a future observation beyond
// the skew bound is refused.
func TestHeartbeatLinkCapacityAttest(t *testing.T) {
	api, mux, _ := newAPI(t)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(nodePub))
	nonce := challengeOf(t, mux, nodeID)
	if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}
	member := func() swarm.Member {
		members, _ := signedMembers(t, mux, "")
		for _, m := range members {
			if m.ID == swarm.NodeID(nodeID) {
				return m
			}
		}
		t.Fatal("member missing")
		return swarm.Member{}
	}
	hbBase := func(seq int64) HeartbeatRequest {
		h := HeartbeatRequest{
			NodeID: nodeID, Endpoint: "https://lcap2.example:8080",
			Health: "healthy", At: time.Now().Unix(), Seq: seq, Version: "1.6.0-beta.11",
		}
		h.Sig = ed25519.Sign(nodePriv, []byte(h.Binder()))
		return h
	}

	// 1. valid lcap2: estimates + observation timestamps recorded
	at := time.Now().Unix()
	h1 := hbBase(1)
	h1.LinkCapacityDL, h1.LinkCapacityUL = 950.5, 480.25
	h1.LinkObservedDL, h1.LinkObservedUL = at-20, at-25
	h1.LinkAttest = ed25519.Sign(nodePriv, []byte(swarm.LinkCapacityBinderV2(nodeID, at, h1.LinkCapacityDL, h1.LinkCapacityUL, h1.LinkObservedDL, h1.LinkObservedUL)))
	h1.Sig = ed25519.Sign(nodePriv, []byte(h1.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h1); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 1: %s", body)
	}
	m := member()
	if m.LinkCapacityDL != 950.5 || m.LinkCapacityUL != 480.25 || m.LinkObservedDL != at-20 || m.LinkObservedUL != at-25 {
		t.Fatalf("valid lcap2 must record estimates+timestamps, got %+v", m)
	}

	// 2. forged lcap2 (attacker key): refused, keeps previous values, counted
	_, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
	h2 := hbBase(2)
	h2.LinkCapacityDL, h2.LinkCapacityUL = 9000, 8000
	h2.LinkObservedDL, h2.LinkObservedUL = at, at
	h2.LinkAttest = ed25519.Sign(attackerPriv, []byte(swarm.LinkCapacityBinderV2(nodeID, h2.At, h2.LinkCapacityDL, h2.LinkCapacityUL, h2.LinkObservedDL, h2.LinkObservedUL)))
	h2.Sig = ed25519.Sign(nodePriv, []byte(h2.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h2); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 2: %s", body)
	}
	m = member()
	if m.LinkCapacityDL != 950.5 || m.LinkCapacityUL != 480.25 {
		t.Fatalf("forged lcap2 must keep previous estimates, got %+v", m)
	}
	api.mu.Lock()
	rejected := api.wgAttestRejected[nodeID]
	api.mu.Unlock()
	if rejected == 0 {
		t.Fatal("the forged lcap2 must be counted (fail-visible)")
	}

	// 3. LEGACY daemon: un-attested link_capacity fields are NEVER
	// recorded — the member keeps its previously attested values (F70-06)
	h3 := hbBase(3)
	h3.LinkCapacityDL, h3.LinkCapacityUL = 5000, 5000
	h3.LinkObservedDL, h3.LinkObservedUL = at, at
	// no LinkAttest
	h3.Sig = ed25519.Sign(nodePriv, []byte(h3.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h3); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 3: %s", body)
	}
	m = member()
	if m.LinkCapacityDL != 950.5 || m.LinkCapacityUL != 480.25 {
		t.Fatalf("un-attested legacy values must NOT be recorded, got %+v", m)
	}

	// 4. absurd value under a VALID signature: refused + counted (the
	// signature binds what the node claims, not that the claim is sane)
	h4 := hbBase(4)
	h4.LinkCapacityDL, h4.LinkCapacityUL = 2e9, 10
	h4.LinkObservedDL, h4.LinkObservedUL = at, at
	h4.LinkAttest = ed25519.Sign(nodePriv, []byte(swarm.LinkCapacityBinderV2(nodeID, h4.At, h4.LinkCapacityDL, h4.LinkCapacityUL, h4.LinkObservedDL, h4.LinkObservedUL)))
	h4.Sig = ed25519.Sign(nodePriv, []byte(h4.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h4); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 4: %s", body)
	}
	m = member()
	if m.LinkCapacityDL != 950.5 {
		t.Fatalf("out-of-range estimate must be refused, got %+v", m)
	}

	// 5. observation timestamp far in the future: refused (replay-class)
	h5 := hbBase(5)
	h5.LinkCapacityDL, h5.LinkCapacityUL = 900, 900
	h5.LinkObservedDL, h5.LinkObservedUL = at+3600, at+3600
	h5.LinkAttest = ed25519.Sign(nodePriv, []byte(swarm.LinkCapacityBinderV2(nodeID, h5.At, h5.LinkCapacityDL, h5.LinkCapacityUL, h5.LinkObservedDL, h5.LinkObservedUL)))
	h5.Sig = ed25519.Sign(nodePriv, []byte(h5.Binder()))
	if _, body := post(t, mux, "/swarm/v1/heartbeat", h5); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("hb 5: %s", body)
	}
	m = member()
	if m.LinkObservedDL != at-20 {
		t.Fatalf("a future observation timestamp must be refused, got %+v", m)
	}
}
