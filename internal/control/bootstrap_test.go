package control

import (
        "crypto/ed25519"
        "crypto/rand"
        "encoding/base64"
        "encoding/hex"
        "encoding/json"
        "net/http"
        "net/http/httptest"
        "testing"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// bootstrapEnvelope is the wire form of GET /swarm/v1/discovery.
type bootstrapEnvelope struct {
        Payload   json.RawMessage `json:"payload"`
        KeyID     string          `json:"key_id"`
        Signature string          `json:"signature"`
        PayloadB6 string          `json:"payload_b64"`
        SignerPub string          `json:"signer_pub"`
}

// V10 trust bootstrap (operator instruction 2026-12-07, master prompt §6.4):
// the discovery envelope must carry the controller signer PUBLIC KEY so a
// node installer can verify the document self-consistently and pin the
// anchor (STS_TRUST_PUB). The release-signing anchor is a different key.
func TestDiscoveryEnvelopeSignerPub(t *testing.T) {
        api, mux, signer := newAPI(t)
        api.SetMasterAPI("http://controller.example:8080")

        req := httptest.NewRequest("GET", "/swarm/v1/discovery", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != http.StatusOK {
                t.Fatalf("discovery: %d", w.Code)
        }
        var env bootstrapEnvelope
        if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
                t.Fatalf("envelope: %v", err)
        }
        if env.KeyID != "controller" {
                t.Fatalf("key_id = %q", env.KeyID)
        }
        // signer_pub must be the signer's public half, 64 hex.
        rawPub, err := hex.DecodeString(env.SignerPub)
        if err != nil || len(rawPub) != ed25519.PublicKeySize {
                t.Fatalf("signer_pub not a 64-hex ed25519 key: %q", env.SignerPub)
        }
        want := signer.Public().(ed25519.PublicKey)
        if hex.EncodeToString(want) != env.SignerPub {
                t.Fatalf("signer_pub mismatch: got %s want %s", env.SignerPub, hex.EncodeToString(want))
        }
        // Self-consistency: the signature must verify WITH signer_pub over the
        // exact payload_b64 bytes (what the installer bootstrap checks).
        payload, err := base64.StdEncoding.DecodeString(env.PayloadB6)
        if err != nil {
                t.Fatalf("payload_b64: %v", err)
        }
        sig, err := base64.StdEncoding.DecodeString(env.Signature)
        if err != nil {
                t.Fatalf("signature: %v", err)
        }
        if !ed25519.Verify(ed25519.PublicKey(rawPub), payload, sig) {
                t.Fatal("signature does not verify with signer_pub over payload_b64")
        }
        // The payload must advertise the controller locator (bootstrap binds
        // the anchor to the locator it dialed).
        var doc map[string]any
        if err := json.Unmarshal(payload, &doc); err != nil {
                t.Fatalf("payload: %v", err)
        }
        if ma, _ := doc["master_api"].(string); ma == "" {
                t.Fatal("payload carries no master_api")
        }
}

// A tampered signature must NOT verify — the installer bootstrap path
// relies on this fail-closed property.
func TestDiscoveryEnvelopeTamperRefused(t *testing.T) {
        _, mux, _ := newAPI(t)

        req := httptest.NewRequest("GET", "/swarm/v1/discovery", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        var env bootstrapEnvelope
        if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
                t.Fatalf("envelope: %v", err)
        }
        payload, _ := base64.StdEncoding.DecodeString(env.PayloadB6)
        // Deterministic tamper: flip one payload byte — the ORIGINAL signature
        // must then fail (the bootstrap path refuses modified documents).
        tampered := append([]byte(nil), payload...)
        tampered[0] ^= 0x01
        sig, err := base64.StdEncoding.DecodeString(env.Signature)
        if err != nil {
                t.Fatalf("signature: %v", err)
        }
        pub, err := hex.DecodeString(env.SignerPub)
        if err != nil {
                t.Fatalf("signer_pub: %v", err)
        }
        if ed25519.Verify(ed25519.PublicKey(pub), tampered, sig) {
                t.Fatal("tampered signature verified")
        }
        if !ed25519.Verify(ed25519.PublicKey(pub), payload, sig) {
                t.Fatal("pristine signature did not verify (sanity)")
        }
}

// SignedDiscoveryEnvelope (used by the guest publisher too) must expose the
// same signer_pub field.
func TestSignedDiscoveryEnvelopeSignerPub(t *testing.T) {
        _, priv, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                t.Fatal(err)
        }
        api, err := NewAPIServerState(nil, priv, swarm.ToSVersion, "")
        if err != nil {
                t.Fatal(err)
        }
        body, err := api.SignedDiscoveryEnvelope()
        if err != nil {
                t.Fatal(err)
        }
        var env bootstrapEnvelope
        if err := json.Unmarshal(body, &env); err != nil {
                t.Fatalf("envelope: %v", err)
        }
        if env.SignerPub != hex.EncodeToString(priv.Public().(ed25519.PublicKey)) {
                t.Fatalf("signer_pub mismatch: %s", env.SignerPub)
        }
        payload, _ := base64.StdEncoding.DecodeString(env.PayloadB6)
        sig, _ := base64.StdEncoding.DecodeString(env.Signature)
        if !ed25519.Verify(priv.Public().(ed25519.PublicKey), payload, sig) {
                t.Fatal("signature does not verify")
        }
}
