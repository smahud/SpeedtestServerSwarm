package control

// C01 positive flow (updated to V3 semantics): automatic enrollment after
// explicit consent with the full-metadata proof; signed snapshot served;
// sync endpoint with node-key authentication; challenge public.

import (
        "crypto/ed25519"
        "crypto/rand"
        "encoding/json"
        "net/http"
        "net/http/httptest"
        "strings"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// TestEnrollAcceptedWithConsent: the canonical positive enrollment.
func TestEnrollAcceptedWithConsent(t *testing.T) {
        _, mux, signer := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)
        en.NodeName = "Surabaya-01"
        en.NodeCity = "Surabaya"
        en.NodeProvince = "Jawa Timur"
        en.NodeCountry = "Indonesia"
        en.ChallengeSig = ed25519.Sign(nodePriv, []byte(en.Binder())) // bind the full metadata
        if _, body := post(t, mux, "/swarm/v1/enroll", en); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll rejected: %s", body)
        }
        // member list (admin view) is the controller-SIGNED snapshot envelope
        req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        var env swarm.Signed
        if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
                t.Fatalf("members not signed: %v", err)
        }
        if !ed25519.Verify(signer.Public().(ed25519.PublicKey), env.Payload, env.Signature) {
                t.Fatal("members envelope signature invalid")
        }
        var doc swarm.SnapshotDoc
        if err := json.Unmarshal(env.Payload, &doc); err != nil {
                t.Fatal(err)
        }
        if len(doc.Members) != 1 || string(doc.Members[0].ID) != nodeID || doc.Members[0].Name != "Surabaya-01" {
                t.Fatalf("members = %+v", doc.Members)
        }
}

// enrollment without consent terms is rejected (C01 gate)
func TestEnrollRejectedWithoutConsent(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)
        en.TermsAccepted = false
        // re-sign with the swapped field to prove the gate is the flag, not the sig
        en.ChallengeSig = ed25519.Sign(nodePriv, []byte(en.Binder()))
        _, body := post(t, mux, "/swarm/v1/enroll", en)
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("enroll without consent accepted")
        }
        if !strings.Contains(string(body), "terms") {
                t.Fatalf("reason = %s", body)
        }
}

// enrollment with wrong consent version rejected
func TestEnrollWrongConsentVersion(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", "tos-1999-01-01", nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("enroll with stale consent version accepted")
        }
}

// bad identity proof rejected
func TestEnrollBadProof(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, _, _ := ed25519.GenerateKey(rand.Reader)
        _, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, nodePub, otherPriv, "node", swarm.ToSVersion, nonce) // signed by attacker key
        _, body := post(t, mux, "/swarm/v1/enroll", en)
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("bad identity proof accepted")
        }
}

// auth middleware: admin requests without bearer token are 401
func TestAuthRequired(t *testing.T) {
        api, _, _ := newAPI(t)
        auth := func(r *http.Request) bool {
                return r.Header.Get("Authorization") == "Bearer test-token"
        }
        mux := api.Mux(auth, "master")
        req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != http.StatusUnauthorized {
                t.Fatalf("no auth -> %d", w.Code)
        }
        req = httptest.NewRequest("GET", "/swarm/v1/members", nil)
        req.Header.Set("Authorization", "Bearer test-token")
        w = httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != http.StatusOK {
                t.Fatalf("with auth -> %d", w.Code)
        }
}

// sync endpoint: node-key-signed request returns the signed snapshot.
func TestSyncWithNodeKey(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        s := SyncRequest{NodeID: nodeID, At: time.Now().Unix(), Seq: 1}
        s.Sig = ed25519.Sign(nodePriv, []byte(s.Binder()))
        if _, body := post(t, mux, "/swarm/v1/sync", s); !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("sync rejected: %s", body)
        }
        // wrong-key sync fails
        _, attacker, _ := ed25519.GenerateKey(rand.Reader)
        s2 := SyncRequest{NodeID: nodeID, At: time.Now().Unix(), Seq: 2}
        s2.Sig = ed25519.Sign(attacker, []byte(s2.Binder()))
        if _, body := post(t, mux, "/swarm/v1/sync", s2); strings.Contains(string(body), `"ok":true`) {
                t.Fatal("attacker sync accepted")
        }
}
