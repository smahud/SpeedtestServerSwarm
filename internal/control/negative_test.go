package control

// Phase-A negative tests (master prompt §4, acceptance obligations):
//   N1 nonce replay            — same enrollment twice, second MUST fail
//   N2 role forgery            — role=master without grant MUST be rejected
//   N3 duplicate ID/other key   — MUST be rejected, not overwrite
//   N4 fail-closed auth        — Mux(nil) MUST 401 every control route
//   N5 role-gated mux          — node role MUST NOT expose enroll/members
//   N6 durable registry        — members + role grants survive restart
//   N7 manifest signed         — response is a Signed envelope, not raw

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func allowAll(r *http.Request) bool { return true }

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

func post(t *testing.T, mux *http.ServeMux, path string, body any) EnrollResult {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, strings.NewReader(string(b)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res EnrollResult
	json.Unmarshal(w.Body.Bytes(), &res)
	return res
}

func enrollReq(nodeID string, pub ed25519.PublicKey, priv ed25519.PrivateKey, role, consent, nonce string) Enrollment {
	msg := []byte(nodeID + "|" + nonce + "|" + consent)
	return Enrollment{
		NodeID: nodeID, PubKey: pub, Endpoint: "https://" + nodeID + ".example:8080",
		Role: role, ConsentVersion: consent, TermsAccepted: true,
		ChallengeNonce: nonce, ChallengeSig: ed25519.Sign(priv, msg),
	}
}

// N1: a replayed enrollment (same nonce, same signature) must be rejected.
func TestNonceReplayRejected(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(allowAll, "master")
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nonce := challengeOf(t, mux, "n-replay")
	en := enrollReq("n-replay", nodePub, nodePriv, "node", "tos-2026-11-27", nonce)
	if res := post(t, mux, "/swarm/v1/enroll", en); !res.Accepted {
		t.Fatalf("first enroll rejected: %+v", res)
	}
	// replay: identical bytes
	if res := post(t, mux, "/swarm/v1/enroll", en); res.Accepted {
		t.Fatal("replayed enrollment accepted")
	}
}

// N2: requesting a privileged role without an operator grant is rejected.
func TestRoleForgeryRejected(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(allowAll, "master")
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nonce := challengeOf(t, mux, "n-forgy")
	res := post(t, mux, "/swarm/v1/enroll", enrollReq("n-forgy", nodePub, nodePriv, "master", "tos-2026-11-27", nonce))
	if res.Accepted {
		t.Fatal("role=master without grant accepted")
	}
	if !strings.Contains(res.Reason, "grant") {
		t.Fatalf("reason = %q", res.Reason)
	}
	// with a pre-authorized grant the same request is accepted
	if err := api.GrantRole("n-forgy", "master"); err != nil {
		t.Fatal(err)
	}
	nonce = challengeOf(t, mux, "n-forgy")
	res = post(t, mux, "/swarm/v1/enroll", enrollReq("n-forgy", nodePub, nodePriv, "master", "tos-2026-11-27", nonce))
	if !res.Accepted {
		t.Fatalf("granted master rejected: %+v", res)
	}
}

// N3: duplicate NodeID with a different key must be rejected, never overwritten.
func TestDuplicateIDKeyMismatchRejected(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(allowAll, "master")
	pubA, privA, _ := ed25519.GenerateKey(rand.Reader)
	pubB, privB, _ := ed25519.GenerateKey(rand.Reader)
	nonce := challengeOf(t, mux, "n-dup")
	if res := post(t, mux, "/swarm/v1/enroll", enrollReq("n-dup", pubA, privA, "node", "tos-2026-11-27", nonce)); !res.Accepted {
		t.Fatalf("first: %+v", res)
	}
	nonce = challengeOf(t, mux, "n-dup")
	res := post(t, mux, "/swarm/v1/enroll", enrollReq("n-dup", pubB, privB, "node", "tos-2026-11-27", nonce))
	if res.Accepted {
		t.Fatal("duplicate ID with different key accepted")
	}
	// registry still holds the ORIGINAL key
	req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var members []swarm.Member
	json.Unmarshal(w.Body.Bytes(), &members)
	if len(members) != 1 || string(members[0].PubKey) != string(pubA) {
		t.Fatalf("member overwritten: %+v", members)
	}
}

// N4: fail-closed — Mux(nil, ...) must 401 every protected route.
func TestFailClosedAuth(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(nil, "master")
	for _, path := range []string{
		"GET /swarm/v1/members", "GET /swarm/v1/manifest",
		"POST /swarm/v1/enroll", "GET /swarm/v1/challenge",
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
}

// N5: node role must not mount enroll/members/manifest at all.
func TestNodeRoleMuxIsReadOnly(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(allowAll, "node")
	for _, path := range []string{
		"POST /swarm/v1/enroll", "GET /swarm/v1/members", "GET /swarm/v1/manifest",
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
	rootPub, _, _ := ed25519.GenerateKey(rand.Reader)
	_, policyPriv, _ := ed25519.GenerateKey(rand.Reader)
	tr := &swarm.Trust{RootPub: rootPub, MasterPub: rootPub}
	api := NewAPIServerState(tr, policyPriv, "tos-2026-11-27", dir)
	mux := api.Mux(allowAll, "master")
	if err := api.GrantRole("n-durable", "node+guest"); err != nil {
		t.Fatal(err)
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	nonce := challengeOf(t, mux, "n-durable")
	if res := post(t, mux, "/swarm/v1/enroll", enrollReq("n-durable", pub, priv, "node+guest", "tos-2026-11-27", nonce)); !res.Accepted {
		t.Fatalf("enroll: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dir, "members.json")); err != nil {
		t.Fatalf("members.json not written: %v", err)
	}
	// restart: new instance from the same state dir
	api2 := NewAPIServerState(tr, policyPriv, "tos-2026-11-27", dir)
	mux2 := api2.Mux(allowAll, "master")
	req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
	w := httptest.NewRecorder()
	mux2.ServeHTTP(w, req)
	var members []swarm.Member
	json.Unmarshal(w.Body.Bytes(), &members)
	if len(members) != 1 || string(members[0].ID) != "n-durable" {
		t.Fatalf("members after restart = %+v", members)
	}
	if string(members[0].PubKey) != string(pub) {
		t.Fatal("pub key not durable")
	}
	// the grant survived too: re-enroll with same ID+key+granted role passes
	nonce = challengeOf(t, mux2, "n-durable")
	res := post(t, mux2, "/swarm/v1/enroll", enrollReq("n-durable", pub, priv, "node+guest", "tos-2026-11-27", nonce))
	if !res.Accepted {
		t.Fatalf("re-enroll with durable grant rejected: %+v", res)
	}
}

// N7: manifest responses are signed envelopes (Signed JSON with signature).
func TestManifestResponseIsSignedEnvelope(t *testing.T) {
	api, _ := newAPI(t)
	api.SetManifest(&swarm.Manifest{NetworkID: "net1", Revision: 1, MasterAPI: "https://m.example:8080"})
	mux := api.Mux(allowAll, "master")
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
	// and the payload parses as a Manifest
	var m swarm.Manifest
	if err := json.Unmarshal(env.Payload, &m); err != nil || m.NetworkID != "net1" {
		t.Fatalf("payload not a manifest: %v %+v", err, m)
	}
}

// N8: leave requires proof of possession of the ENROLLED key — a leave
// signed by a different key is rejected 403, never processed.
func TestLeaveWrongKeyRejected(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(allowAll, "master")
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nonce := challengeOf(t, mux, "n-leave")
	if res := post(t, mux, "/swarm/v1/enroll", enrollReq("n-leave", nodePub, nodePriv, "node", "tos-2026-11-27", nonce)); !res.Accepted {
		t.Fatalf("enroll: %+v", res)
	}
	_, attackerPriv, _ := ed25519.GenerateKey(rand.Reader)
	lr := swarm.LeaveRequest{NodeID: "n-leave", At: 1}
	b, _ := json.Marshal(lr)
	env := swarm.Signed{Payload: b, KeyID: "n-leave", Signature: ed25519.Sign(attackerPriv, b)}
	body, _ := json.Marshal(env)
	req := httptest.NewRequest("POST", "/swarm/v1/leave", strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("leave with attacker key -> %d (want 403)", w.Code)
	}
	// member is still enrolled and healthy
	req = httptest.NewRequest("GET", "/swarm/v1/members", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var members []swarm.Member
	json.Unmarshal(w.Body.Bytes(), &members)
	if len(members) != 1 || members[0].Health == "revoked" {
		t.Fatalf("attacker leave tombstoned the member: %+v", members)
	}
	// the REAL key leaves successfully and tombstones durably
	env2 := swarm.Signed{Payload: b, KeyID: "n-leave", Signature: ed25519.Sign(nodePriv, b)}
	body2, _ := json.Marshal(env2)
	req = httptest.NewRequest("POST", "/swarm/v1/leave", strings.NewReader(string(body2)))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("legitimate leave -> %d", w.Code)
	}
	req = httptest.NewRequest("GET", "/swarm/v1/members", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	json.Unmarshal(w.Body.Bytes(), &members)
	if len(members) != 1 || members[0].Health != "revoked" {
		t.Fatalf("leave did not tombstone: %+v", members)
	}
}
