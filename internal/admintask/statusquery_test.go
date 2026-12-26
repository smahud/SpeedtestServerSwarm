package admintask

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

// V50-S1 regression battery: the signed status-query envelope.

func signTestQuery(t *testing.T, adminPriv ed25519.PrivateKey, networkID, targetNode, taskID string, issued, expires int64) []byte {
	t.Helper()
	q := &StatusQuery{
		QueryID:    "q-" + "0123456789abcdef0123456789abcdef",
		NetworkID:  networkID,
		TargetNode: targetNode,
		TaskID:     taskID,
		Issuer:     IssuerFingerprint(adminPriv.Public().(ed25519.PublicKey)),
		IssuedAt:   issued,
		ExpiresAt:  expires,
		Nonce:      "0123456789abcdef0123456789abcdef",
		Kind:       KindStatus,
	}
	body, err := SignStatusQuery(adminPriv, q)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestV50StatusQuerySignVerifyRoundTrip(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	body := signTestQuery(t, priv, "net-a", "n-target", "t-1", now.Unix(), now.Add(90*time.Second).Unix())

	vq, err := ParseStatusQuery(body, pub)
	if err != nil {
		t.Fatalf("valid query rejected: %v", err)
	}
	if vq.Query.TaskID != "t-1" || vq.Query.TargetNode != "n-target" || vq.Query.NetworkID != "net-a" {
		t.Fatalf("wrong parsed fields: %+v", vq.Query)
	}
	if err := ValidateStatusQuery(vq.Query, StatusQueryValidateParams{
		NetworkID: "net-a", TargetNode: "n-target", TaskID: "t-1",
		AdminPub: pub, Now: now.Unix(),
	}); err != nil {
		t.Fatalf("valid query failed validation: %v", err)
	}
}

func TestV50StatusQueryForeignSignatureRejected(t *testing.T) {
	_, wrongPriv, _ := ed25519.GenerateKey(nil)
	realPub, _, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	body := signTestQuery(t, wrongPriv, "net-a", "n-target", "t-1", now.Unix(), now.Add(90*time.Second).Unix())
	if _, err := ParseStatusQuery(body, realPub); err == nil {
		t.Fatal("foreign-signature query accepted")
	}
}

func TestV50StatusQueryExpiredRejected(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	body := signTestQuery(t, priv, "net-a", "n-target", "t-1", now.Add(-10*time.Minute).Unix(), now.Add(-9*time.Minute).Unix())
	vq, err := ParseStatusQuery(body, pub)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := ValidateStatusQuery(vq.Query, StatusQueryValidateParams{
		NetworkID: "net-a", TargetNode: "n-target", TaskID: "t-1",
		AdminPub: pub, Now: now.Unix(),
	}); err == nil {
		t.Fatal("expired query accepted")
	}
}

func TestV50StatusQueryBindingFailures(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	body := signTestQuery(t, priv, "net-a", "n-target", "t-1", now.Unix(), now.Add(90*time.Second).Unix())
	vq, err := ParseStatusQuery(body, pub)
	if err != nil {
		t.Fatal(err)
	}
	p := StatusQueryValidateParams{NetworkID: "net-a", TargetNode: "n-target", TaskID: "t-1", AdminPub: pub, Now: now.Unix()}

	// wrong network
	bad := p
	bad.NetworkID = "net-other"
	if err := ValidateStatusQuery(vq.Query, bad); err == nil {
		t.Fatal("wrong network accepted")
	}
	// wrong target node
	bad = p
	bad.TargetNode = "n-other"
	if err := ValidateStatusQuery(vq.Query, bad); err == nil {
		t.Fatal("wrong target accepted")
	}
	// request names a different task than the query
	bad = p
	bad.TaskID = "t-2"
	if err := ValidateStatusQuery(vq.Query, bad); err == nil {
		t.Fatal("task-id mismatch accepted")
	}
	// wrong issuer fingerprint
	bad = p
	q := *vq.Query
	q.Issuer = "a-deadbeefdeadbeef"
	if err := ValidateStatusQuery(&q, bad); err == nil {
		t.Fatal("wrong issuer accepted")
	}
}

func TestV50StatusQueryTTLCap(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	// window larger than MaxStatusTTL must be rejected even when not expired
	body := signTestQuery(t, priv, "net-a", "n-target", "t-1", now.Unix(), now.Add(30*time.Minute).Unix())
	vq, err := ParseStatusQuery(body, pub)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateStatusQuery(vq.Query, StatusQueryValidateParams{
		NetworkID: "net-a", TargetNode: "n-target", TaskID: "t-1",
		AdminPub: pub, Now: now.Unix(),
	}); err == nil {
		t.Fatal("oversized TTL window accepted")
	}
}

func TestV50StatusQueryTamperedBytesRejected(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	body := signTestQuery(t, priv, "net-a", "n-target", "t-1", now.Unix(), now.Add(90*time.Second).Unix())

	var sb statusBody
	if err := json.Unmarshal(body, &sb); err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(sb.QueryB64)
	raw[len(raw)-3] = 'X' // flip the last task-id character (inside signed bytes)
	sb.QueryB64 = base64.StdEncoding.EncodeToString(raw)
	tampered, _ := json.Marshal(sb)
	if _, err := ParseStatusQuery(tampered, pub); err == nil {
		t.Fatal("tampered query bytes accepted")
	}
	// sanity: the round trip still works on the ORIGINAL bytes
	if _, err := ParseStatusQuery(body, pub); err != nil {
		t.Fatalf("original rejected after tamper test: %v", err)
	}
	_ = bytes.MinRead
}
