package control

// Phase-A negative tests + V3 P0 additions (acceptance obligations):
//   N1  nonce replay             — same enrollment twice, second MUST fail
//   N2  role forgery              — role=master without grant MUST be rejected
//   N3  duplicate ID/other key    — MUST be rejected, never overwrite
//   N4  fail-closed admin auth    — Mux(nil) MUST 401 admin routes
//   N5  role-gated mux            — node role MUST NOT expose enroll/members
//   N6  durable registry          — members + role grants survive restart
//   N7  manifest signed           — response is a Signed envelope, not raw
//   N8  leave key possession      — leave signed by another key MUST 403
//   N9  NodeID↔key binding        — NodeID not equal fingerprint(PubKey) rejected
//   N10 revoked re-enrollment     — MUST be rejected (revocation not bypassable)
//   N11 endpoint bound in proof   — proof over other endpoint MUST fail
//   N12 heartbeat wrong key      — MUST fail; heartbeat updates record
//   N13 persistence failure      — enrollment not acknowledged when the
//                                    durable write fails (fail visible)
//   N14 inventory protected       — NodeAddress never in member records;
//                                    inventory route is operator-auth only

import (
        "crypto/ed25519"
        "crypto/rand"
        "encoding/base64"
        "encoding/json"
        "fmt"
        "net/http"
        "net/http/httptest"
        "os"
        "path/filepath"
        "strings"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func allowAll(r *http.Request) bool { return true }

func mustAPI(t *testing.T, stateDir string) (*APIServer, *http.ServeMux, ed25519.PrivateKey) {
        t.Helper()
        _, signer, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                t.Fatal(err)
        }
        api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, stateDir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        return api, mux, signer
}

func newAPI(t *testing.T) (*APIServer, *http.ServeMux, ed25519.PrivateKey) {
        return mustAPI(t, "")
}

func challengeOf(t *testing.T, mux *http.ServeMux, nodeID string) string {
        t.Helper()
        req := httptest.NewRequest("GET", "/swarm/v1/challenge?node="+nodeID, nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 {
                t.Fatalf("challenge: %d", w.Code)
        }
        return strings.TrimSpace(w.Body.String())
}

func post(t *testing.T, mux *http.ServeMux, path string, body any) (int, []byte) {
        t.Helper()
        b, _ := json.Marshal(body)
        req := httptest.NewRequest("POST", path, strings.NewReader(string(b)))
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        return w.Code, w.Body.Bytes()
}

func enrollReq(nodeID string, pub ed25519.PublicKey, priv ed25519.PrivateKey, role, consent, nonce string) Enrollment {
        e := Enrollment{
                NodeID: nodeID, PubKey: pub, Endpoint: "https://" + nodeID + ".example:8080",
                Role: role, ConsentVersion: consent, TermsAccepted: true,
                EncPub:         testEncPub,
                ChallengeNonce: nonce,
        }
        e.ChallengeSig = ed25519.Sign(priv, []byte(e.Binder()))
        return e
}

// signedMembers decodes the controller-signed members snapshot envelope.
func signedMembers(t *testing.T, mux *http.ServeMux, token string) ([]swarm.Member, *swarm.Signed) {
        t.Helper()
        req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
        if token != "" {
                req.Header.Set("Authorization", "Bearer "+token)
        }
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        var env swarm.Signed
        if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
                t.Fatalf("members not a Signed envelope: %v (%s)", err, w.Body.String())
        }
        var doc swarm.SnapshotDoc
        if err := json.Unmarshal(env.Payload, &doc); err != nil {
                t.Fatalf("payload not SnapshotDoc: %v", err)
        }
        return doc.Members, &env
}

// N1: a replayed enrollment (same nonce, same signature) must be rejected.
func TestNonceReplayRejected(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)
        if _, body := post(t, mux, "/swarm/v1/enroll", en); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("first enroll rejected: %s", body)
        }
        // replay: identical bytes
        _, body := post(t, mux, "/swarm/v1/enroll", en)
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("replayed enrollment accepted")
        }
}

// N2: requesting a privileged role without an operator grant is rejected.
func TestRoleForgeryRejected(t *testing.T) {
        api, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "master", swarm.ToSVersion, nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("role=master without grant accepted")
        }
        if !strings.Contains(string(body), "grant") {
                t.Fatalf("reason = %s", body)
        }
        // with a pre-authorized grant the same request is accepted
        if err := api.GrantRole(nodeID, "master"); err != nil {
                t.Fatal(err)
        }
        nonce = challengeOf(t, mux, nodeID)
        _, body = post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "master", swarm.ToSVersion, nonce))
        if !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("granted master rejected: %s", body)
        }
}

// N3: duplicate NodeID with a different key must be rejected, never overwritten.
func TestDuplicateIDKeyMismatchRejected(t *testing.T) {
        _, mux, _ := newAPI(t)
        pubA, privA, _ := ed25519.GenerateKey(rand.Reader)
        pubB, privB, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pubA))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pubA, privA, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("first: %s", body)
        }
        // pubB's fingerprint differs — attacking with same NodeID but new key
        nonce = challengeOf(t, mux, nodeID)
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pubB, privB, "node", swarm.ToSVersion, nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("duplicate ID with different key accepted")
        }
        // registry still holds the ORIGINAL key
        members, _ := signedMembers(t, mux, "")
        if len(members) != 1 || string(members[0].PubKey) != string(pubA) {
                t.Fatalf("member overwritten: %+v", members)
        }
}

// N9 (F03): NodeID that does not equal fingerprint(PubKey) is rejected.
func TestNodeIDFingerprintBinding(t *testing.T) {
        _, mux, _ := newAPI(t)
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nonce := challengeOf(t, mux, "n-fakeid")
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq("n-fakeid", pub, priv, "node", swarm.ToSVersion, nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("node id not bound to key fingerprint accepted")
        }
        if !strings.Contains(string(body), "fingerprint") {
                t.Fatalf("reason = %s", string(body))
        }
}

// N10: a revoked (left) member cannot re-enroll — revocation is not
// bypassable by re-running the enrollment flow.
func TestRevokedReenrollRejected(t *testing.T) {
        _, mux, _ := newAPI(t)
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        // legitimate leave
        lr := swarm.LeaveRequest{NodeID: nodeID, At: 1}
        b, _ := json.Marshal(lr)
        env := swarm.Signed{Payload: b, KeyID: nodeID, Signature: ed25519.Sign(priv, b)}
        if code, _ := post(t, mux, "/swarm/v1/leave", env); code != 200 {
                t.Fatalf("legitimate leave -> %d", code)
        }
        // re-enroll must fail
        nonce = challengeOf(t, mux, nodeID)
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("revoked member re-enrolled")
        }
        if !strings.Contains(string(body), "revoked") {
                t.Fatalf("reason = %s", body)
        }
}

// N11 (F03): the challenge proof binds the endpoint — a signature made
// over a different endpoint must fail when the request swaps it.
func TestEndpointBoundToProof(t *testing.T) {
        _, mux, _ := newAPI(t)
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        nonce := challengeOf(t, mux, nodeID)
        good := enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce)
        good.Endpoint = "https://innocent.example:8080" // swap AFTER signing
        _, body := post(t, mux, "/swarm/v1/enroll", good)
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("endpoint swapped after signing accepted")
        }
}

// N4: fail-closed — Mux(nil, ...) must 401 ADMIN routes; self-authenticating
// node routes (challenge/enroll) remain reachable but still gated by the
// cryptographic proof; health and manifest are public signed discovery.
func TestFailClosedAuth(t *testing.T) {
        api, _, _ := newAPI(t)
        mux := api.Mux(nil, "master") // nil auth predicate: admin routes fail closed
        for _, path := range []string{
                "GET /swarm/v1/members", "GET /swarm/v1/inventory",
        } {
                method, p, _ := strings.Cut(path, " ")
                req := httptest.NewRequest(method, p, nil)
                w := httptest.NewRecorder()
                mux.ServeHTTP(w, req)
                if w.Code != http.StatusUnauthorized {
                        t.Fatalf("%s with nil auth -> %d (want 401)", path, w.Code)
                }
        }
        // health stays public on every role
        req := httptest.NewRequest("GET", "/swarm/v1/health", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 || w.Body.String() != "ok" {
                t.Fatalf("health = %d %q", w.Code, w.Body.String())
        }
        // challenge is public (bootstrap; carries no secrets)
        req = httptest.NewRequest("GET", "/swarm/v1/challenge?node=n-a", nil)
        w = httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 {
                t.Fatalf("challenge with nil auth -> %d", w.Code)
        }
}

// N5: node role must not mount enroll/members/manifest/inventory at all.
func TestNodeRoleMuxIsReadOnly(t *testing.T) {
        api, _, _ := newAPI(t)
        mux := api.Mux(allowAll, "node") // node role: only health mounted
        for _, path := range []string{
                "POST /swarm/v1/enroll", "GET /swarm/v1/members", "GET /swarm/v1/manifest",
                "GET /swarm/v1/inventory", "POST /swarm/v1/heartbeat",
        } {
                method, p, _ := strings.Cut(path, " ")
                req := httptest.NewRequest(method, p, nil)
                w := httptest.NewRecorder()
                mux.ServeHTTP(w, req)
                if w.Code != http.StatusNotFound {
                        t.Fatalf("%s on node role -> %d (want 404)", path, w.Code)
                }
        }
}

// N6: durable registry — members and grants survive a restart (reload).
func TestDurableRegistrySurvivesRestart(t *testing.T) {
        dir := t.TempDir()
        _, privSigner, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, privSigner, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        if err := api.GrantRole(nodeID, "node+guest"); err != nil {
                t.Fatal(err)
        }
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node+guest", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        if _, err := os.Stat(filepath.Join(dir, "members.json")); err != nil {
                t.Fatalf("members.json not written: %v", err)
        }
        // restart: new instance from the same state dir
        api2, err := NewAPIServerState(nil, privSigner, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux2 := api2.Mux(allowAll, "master")
        members, _ := signedMembers(t, mux2, "")
        if len(members) != 1 || string(members[0].ID) != nodeID {
                t.Fatalf("members after restart = %+v", members)
        }
        if string(members[0].PubKey) != string(pub) {
                t.Fatal("pub key not durable")
        }
        // the grant survived too: re-enroll with same ID+key+granted role passes
        nonce = challengeOf(t, mux2, nodeID)
        if _, body := post(t, mux2, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node+guest", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("re-enroll with durable grant rejected: %s", body)
        }
}

// N7: manifest responses are signed envelopes (Signed JSON with signature).
func TestManifestResponseIsSignedEnvelope(t *testing.T) {
        api, mux, signer := newAPI(t)
        api.SetManifest(&swarm.Manifest{NetworkID: "net1", Revision: 1, MasterAPI: "https://m.example:8080"})
        req := httptest.NewRequest("GET", "/swarm/v1/manifest", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        var env swarm.Signed
        if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
                t.Fatalf("not a Signed envelope: %v", err)
        }
        if len(env.Signature) != 64 || len(env.Payload) == 0 {
                t.Fatalf("bad envelope: %+v", env)
        }
        if !ed25519.Verify(signer.Public().(ed25519.PublicKey), env.Payload, env.Signature) {
                t.Fatal("manifest signature does not verify against controller signer")
        }
        var m swarm.Manifest
        if err := json.Unmarshal(env.Payload, &m); err != nil || m.NetworkID != "net1" {
                t.Fatalf("payload not a manifest: %v %+v", err, m)
        }
}

// N8: leave requires proof of possession of the ENROLLED key — a leave
// signed by a different key is rejected 403, never processed.
func TestLeaveWrongKeyRejected(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        _, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
        lr := swarm.LeaveRequest{NodeID: nodeID, At: 1}
        b, _ := json.Marshal(lr)
        env := swarm.Signed{Payload: b, KeyID: nodeID, Signature: ed25519.Sign(attackerPriv, b)}
        if code, _ := post(t, mux, "/swarm/v1/leave", env); code != http.StatusForbidden {
                t.Fatalf("leave with attacker key -> %d (want 403)", code)
        }
        members, _ := signedMembers(t, mux, "")
        if len(members) != 1 || members[0].Health == "revoked" {
                t.Fatalf("attacker leave tombstoned the member: %+v", members)
        }
        // the REAL key leaves successfully and tombstones durably
        env2 := swarm.Signed{Payload: b, KeyID: nodeID, Signature: ed25519.Sign(nodePriv, b)}
        if code, _ := post(t, mux, "/swarm/v1/leave", env2); code != http.StatusOK {
                t.Fatalf("legitimate leave -> %d", code)
        }
        members, _ = signedMembers(t, mux, "")
        if len(members) != 1 || members[0].Health != "revoked" {
                t.Fatalf("leave did not tombstone: %+v", members)
        }
}

// N12 (F05): heartbeats authenticate with the enrolled key; a wrong key
// or oversized clock skew fails; a valid heartbeat refreshes LastSeen and
// moves the endpoint under the node's key (T05).
func TestHeartbeatAuthAndEndpointMove(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        hb := HeartbeatRequest{
                NodeID: nodeID, Endpoint: "https://new-endpoint.example:8080",
                Health: "healthy", At: time.Now().Unix(), Seq: 1,
        }
        hb.Sig = ed25519.Sign(nodePriv, []byte(hb.Binder()))
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("valid heartbeat rejected: %s", body)
        }
        // endpoint moved under the node's key
        members, _ := signedMembers(t, mux, "")
        if len(members) != 1 || members[0].Endpoint != hb.Endpoint {
                t.Fatalf("endpoint not moved: %+v", members)
        }
        // wrong key
        _, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
        hb2 := hb
        hb2.Seq = 2
        hb2.Sig = ed25519.Sign(attackerPriv, []byte(hb2.Binder()))
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hb2); strings.Contains(string(body), `"ok":true`) {
                t.Fatal("attacker heartbeat accepted")
        }
        // skew beyond bound
        hb3 := hb
        hb3.Seq = 3
        hb3.At = time.Now().Unix() - 3600
        hb3.Sig = ed25519.Sign(nodePriv, []byte(hb3.Binder()))
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hb3); strings.Contains(string(body), `"ok":true`) {
                t.Fatal("skewed heartbeat accepted")
        }
        // unknown node
        hb4 := HeartbeatRequest{NodeID: "n-ghost", Endpoint: "https://g:8080", Health: "healthy", At: time.Now().Unix(), Seq: 1}
        hb4.Sig = ed25519.Sign(nodePriv, []byte(hb4.Binder()))
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hb4); strings.Contains(string(body), `"ok":true`) {
                t.Fatal("unknown node heartbeat accepted")
        }
}

// N13 (F04): when the durable write fails, the enrollment is NOT
// acknowledged (no phantom membership). We simulate a full disk by making
// the state dir read-only after construction.
func TestPersistenceFailureNotAcknowledged(t *testing.T) {
        dir := t.TempDir()
        _, privSigner, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, privSigner, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        nonce := challengeOf(t, mux, nodeID)
        // break durability: members.json becomes unwritable
        bad := filepath.Join(dir, "members.json")
        if err := os.WriteFile(bad, []byte("{}"), 0o600); err != nil {
                t.Fatal(err)
        }
        if err := os.Chmod(dir, 0o500); err != nil { // write denied in dir
                t.Fatal(err)
        }
        if os.Geteuid() == 0 {
                // root bypasses directory permissions: the injection would not
                // fail as designed (root lab, e.g. the operator's VPS-0 lab).
                os.Chmod(dir, 0o700)
                t.Skip("durable-write failure injection requires a non-root user (chmod 0500 does not block root)")
        }
        defer os.Chmod(dir, 0o700)
        _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce))
        if strings.Contains(string(body), `"accepted":true`) {
                t.Fatal("enrollment acknowledged despite persistence failure")
        }
        if !strings.Contains(string(body), "persistence") {
                t.Fatalf("reason should mention persistence: %s", body)
        }
        // in-memory state rolled back: not a member afterwards either
        os.Chmod(dir, 0o700)
        nonce = challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("retry after restoring writability failed: %s", body)
        }
}

// N14 (T16): exact NodeAddress never appears in member records or the
// signed snapshot; the inventory route is operator-auth only.
func TestInventoryProtected(t *testing.T) {
        dir := t.TempDir()
        _, privSigner, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, privSigner, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce)
        en.NodeName = "Lumajang-01"
        en.NodeCity = "Lumajang"
        en.NodeProvince = "Jawa Timur"
        en.NodeCountry = "Indonesia"
        en.NodeAddress = "Jl. Raya Umum No. 1, Lumajang"          // exact — protected
        en.ChallengeSig = ed25519.Sign(priv, []byte(en.Binder())) // bind full metadata
        if _, body := post(t, mux, "/swarm/v1/enroll", en); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        // member records/snapshot carry coarse fields but NOT NodeAddress
        membersN14, envN14 := signedMembers(t, mux, "")
        blob, _ := json.Marshal(membersN14)
        _ = envN14
        if strings.Contains(string(blob), "Jl. Raya Umum") {
                t.Fatal("exact address leaked into member snapshot")
        }
        if !strings.Contains(string(blob), "Lumajang") {
                t.Fatal("coarse city missing from member snapshot")
        }
        // inventory carries it, operator-auth only
        req := httptest.NewRequest("GET", "/swarm/v1/inventory", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 { // allowAll auth in this test
                t.Fatalf("inventory with auth -> %d", w.Code)
        }
        if !strings.Contains(w.Body.String(), "Jl. Raya Umum") {
                t.Fatalf("inventory missing exact address: %s", w.Body.String())
        }
        if _, err := os.Stat(filepath.Join(dir, "inventory.json")); err != nil {
                t.Fatalf("inventory.json not durable: %v", err)
        }
}

// N15: NodeActive-style self registration — RegisterSelf counts the
// controller once with role controller+node and is idempotent.
func TestRegisterSelfIdempotent(t *testing.T) {
        dir := t.TempDir()
        _, privSigner, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, privSigner, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        id := swarm.NodeID("n-controller01")
        geo := map[string]string{"NodeName": "VPS0", "NodeCity": "Pasuruan"}
        if err := api.RegisterSelf(id, "https://ctrl.example:8080", "1.3.0", testEncPub, geo); err != nil {
                t.Fatal(err)
        }
        if err := api.RegisterSelf(id, "https://ctrl2.example:8080", "1.3.0", testEncPub, geo); err != nil {
                t.Fatal(err)
        }
        members, _ := signedMembers(t, mux, "")
        if len(members) != 1 {
                t.Fatalf("self registration not idempotent: %+v", members)
        }
        if members[0].Role != "controller+node" || members[0].Endpoint != "https://ctrl2.example:8080" {
                t.Fatalf("self record wrong: %+v", members[0])
        }
}

// N16: no-signer authority fails closed: every control route answers 503.
func TestNoSignerFailsClosed(t *testing.T) {
        api, err := NewAPIServerState(nil, nil, swarm.ToSVersion, "")
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        for _, path := range []string{"GET /swarm/v1/challenge?node=n-a", "POST /swarm/v1/enroll", "GET /swarm/v1/members"} {
                method, p, _ := strings.Cut(path, " ")
                req := httptest.NewRequest(method, p, nil)
                w := httptest.NewRecorder()
                mux.ServeHTTP(w, req)
                if w.Code != http.StatusServiceUnavailable {
                        t.Fatalf("%s with nil signer -> %d (want 503)", path, w.Code)
                }
        }
        // health still answers (liveness)
        req := httptest.NewRequest("GET", "/swarm/v1/health", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 {
                t.Fatalf("health -> %d", w.Code)
        }
}

var _ = fmt.Sprintf

// N17 (F08/T07): the public discovery doc is controller-SIGNED, carries
// exact payload bytes for thin-client verification, and leaks neither
// endpoints nor exact addresses nor public keys.
func TestDiscoveryDocCoarseAndSigned(t *testing.T) {
        _, mux, signer := newAPI(t)
        nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(nodePub))
        nonce := challengeOf(t, mux, nodeID)
        en := enrollReq(nodeID, nodePub, nodePriv, "node", swarm.ToSVersion, nonce)
        en.NodeName = "Secrecy-Node"
        en.NodeCity = "Bandung"
        en.NodeAddress = "Jl. Rahasia No. 7"
        en.ChallengeSig = ed25519.Sign(nodePriv, []byte(en.Binder()))
        if _, body := post(t, mux, "/swarm/v1/enroll", en); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        req := httptest.NewRequest("GET", "/swarm/v1/discovery", nil)
        w := httptest.NewRecorder()
        mux.ServeHTTP(w, req)
        if w.Code != 200 {
                t.Fatalf("discovery: %d", w.Code)
        }
        blob := w.Body.String()
        for _, leak := range []string{"Jl. Rahasia", nodeID, "endpoint"} {
                if strings.Contains(blob, leak) {
                        t.Fatalf("discovery doc leaks %q: %s", leak, blob)
                }
        }
        if !strings.Contains(blob, `"node_count":1`) || !strings.Contains(blob, `"payload_b64"`) {
                t.Fatalf("discovery doc shape wrong: %s", blob)
        }
        // the exact bytes verify against the controller signer
        var resp struct {
                Payload    json.RawMessage `json:"payload"`
                Signature  string          `json:"signature"`
                PayloadB64 string          `json:"payload_b64"`
        }
        if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
                t.Fatal(err)
        }
        sig, err := base64.StdEncoding.DecodeString(resp.Signature)
        if err != nil {
                t.Fatal(err)
        }
        if !ed25519.Verify(signer.Public().(ed25519.PublicKey), resp.Payload, sig) {
                t.Fatal("discovery signature does not verify against controller signer")
        }
        // the declared payload_b64 is the exact signed byte string
        b64, err := base64.StdEncoding.DecodeString(resp.PayloadB64)
        if err != nil || string(b64) != string(resp.Payload) {
                t.Fatalf("payload_b64 is not the exact payload: %v", err)
        }
}
