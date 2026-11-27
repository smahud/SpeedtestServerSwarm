package control

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func newAPI(t *testing.T) (*APIServer, ed25519.PrivateKey) {
	t.Helper()
	rootPub, rootPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, policyPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tr := &swarm.Trust{RootPub: rootPub, MasterPub: rootPub}
	return NewAPIServer(tr, policyPriv, "tos-2026-11-27"), rootPriv
}

// C01: automatic enrollment after explicit consent, no manual approval.
func TestEnrollAcceptedWithConsent(t *testing.T) {
	api, rootPriv := newAPI(t)
	mux := api.Mux(nil)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := "n-test-01"
	// get challenge
	req := httptest.NewRequest("GET", "/swarm/v1/challenge?node="+nodeID, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("challenge: %d", w.Code)
	}
	// identity proof: sign nodeID with node key (simple deterministic proof)
	sig := ed25519.Sign(nodePriv, []byte(nodeID))
	en := Enrollment{
		NodeID: nodeID, PubKey: nodePub, Endpoint: "https://node1.example:8080",
		Role: "node", ConsentVersion: "tos-2026-11-27", TermsAccepted: true,
		ChallengeSig: sig,
	}
	body, _ := json.Marshal(en)
	req = httptest.NewRequest("POST", "/swarm/v1/enroll", strings.NewReader(string(body)))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res EnrollResult
	json.Unmarshal(w.Body.Bytes(), &res)
	if !res.Accepted {
		t.Fatalf("enroll rejected: %+v", res)
	}
	// member list contains the node
	req = httptest.NewRequest("GET", "/swarm/v1/members", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var members []swarm.Member
	json.Unmarshal(w.Body.Bytes(), &members)
	if len(members) != 1 || string(members[0].ID) != nodeID {
		t.Fatalf("members = %+v", members)
	}
	_ = rootPriv
}

// enrollment without consent terms is rejected (C01 gate)
func TestEnrollRejectedWithoutConsent(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(nil)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	sig := ed25519.Sign(nodePriv, []byte("n-x"))
	en := Enrollment{
		NodeID: "n-x", PubKey: nodePub, TermsAccepted: false,
		ChallengeSig: sig,
	}
	body, _ := json.Marshal(en)
	req := httptest.NewRequest("POST", "/swarm/v1/enroll", strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res EnrollResult
	json.Unmarshal(w.Body.Bytes(), &res)
	if res.Accepted {
		t.Fatal("enroll without consent accepted")
	}
	if !strings.Contains(res.Reason, "terms") {
		t.Fatalf("reason = %q", res.Reason)
	}
}

// enrollment with wrong consent version rejected
func TestEnrollWrongConsentVersion(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(nil)
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	sig := ed25519.Sign(nodePriv, []byte("n-y"))
	en := Enrollment{
		NodeID: "n-y", PubKey: nodePub, TermsAccepted: true,
		ConsentVersion: "tos-1999-01-01", ChallengeSig: sig,
	}
	body, _ := json.Marshal(en)
	req := httptest.NewRequest("POST", "/swarm/v1/enroll", strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res EnrollResult
	json.Unmarshal(w.Body.Bytes(), &res)
	if res.Accepted {
		t.Fatal("enroll with stale consent version accepted")
	}
}

// bad identity proof rejected
func TestEnrollBadProof(t *testing.T) {
	api, _ := newAPI(t)
	mux := api.Mux(nil)
	nodePub, _, _ := ed25519.GenerateKey(rand.Reader)
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	sig := ed25519.Sign(otherPriv, []byte("n-z")) // signed by attacker key
	en := Enrollment{
		NodeID: "n-z", PubKey: nodePub, TermsAccepted: true,
		ConsentVersion: "tos-2026-11-27", ChallengeSig: sig,
	}
	body, _ := json.Marshal(en)
	req := httptest.NewRequest("POST", "/swarm/v1/enroll", strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res EnrollResult
	json.Unmarshal(w.Body.Bytes(), &res)
	if res.Accepted {
		t.Fatal("bad identity proof accepted")
	}
}

// auth middleware: requests without bearer token are 401
func TestAuthRequired(t *testing.T) {
	api, _ := newAPI(t)
	auth := func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer test-token"
	}
	mux := api.Mux(auth)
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

var _ = fmt.Sprintf
