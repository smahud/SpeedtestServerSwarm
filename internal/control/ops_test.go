package control

// F22 (V4 Phase B) typed maintenance substrate — controller-side acceptance
// tests:
//   - the admin ops route is fail-closed without the operator bearer (401)
//   - unknown actions (including command-looking payloads) are rejected;
//     unknown nodes are rejected; diagnostic returns the read-only view
//   - drain/resume queue a signed directive delivered exactly ONCE (in the
//     next heartbeat response), with a durable audit trail
//   - the functional reachability probe (F18 residual closure) marks a
//     member Reachable only when the REAL project health surface answers
//     "ok" — a 500 or a closed port is NOT reachable (a plain TCP dial
//     used to pass both).

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

const opToken = "lab-op-token"

func opsMux(t *testing.T, api *APIServer) *http.ServeMux {
	t.Helper()
	return api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+opToken
	}, "controller")
}

func postOps(t *testing.T, mux *http.ServeMux, token string, body any) (int, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/swarm/v1/admin/ops", strings.NewReader(string(b)))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// enrollNodeAt enrolls a synthetic node with a CUSTOM advertised endpoint
// (needed for the functional probe tests).
func enrollNodeAt(t *testing.T, mux *http.ServeMux, endpoint string) (string, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(pub))
	nonce := challengeOf(t, mux, nodeID)
	e := Enrollment{
		NodeID: nodeID, PubKey: pub, Endpoint: endpoint,
		Role: "node", ConsentVersion: swarm.ToSVersion, TermsAccepted: true,
		EncPub:         testEncPub,
		ChallengeNonce: nonce,
	}
	e.ChallengeSig = ed25519.Sign(priv, []byte(e.Binder()))
	if _, body := post(t, mux, "/swarm/v1/enroll", e); !strings.Contains(string(body), `"accepted":true`) {
		t.Fatalf("enroll: %s", body)
	}
	return nodeID, priv
}

func TestAdminOpsRouteFailClosed(t *testing.T) {
	api, _, _ := mustAPI(t, t.TempDir())
	mux := opsMux(t, api)
	// no token → 401
	code, _ := postOps(t, mux, "", map[string]string{"action": "drain", "node_id": "n-x"})
	if code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated ops call returned %d, want 401", code)
	}
}

func TestAdminOpsTypedActionsOnly(t *testing.T) {
	dir := t.TempDir()
	api, _, _ := mustAPI(t, dir)
	mux := opsMux(t, api)
	nodeID, priv := enrollNodeAt(t, mux, "https://only-actions.example:8080")

	// unknown / command-looking action → 400 (closed typed set)
	code, body := postOps(t, mux, opToken, map[string]string{"action": "exec /bin/sh", "node_id": nodeID})
	if code != http.StatusBadRequest {
		t.Fatalf("command-like action returned %d (%s), want 400", code, body)
	}
	// unknown node → 404
	code, body = postOps(t, mux, opToken, map[string]string{"action": "drain", "node_id": "n-notamember00000"})
	if code != http.StatusNotFound {
		t.Fatalf("unknown node returned %d (%s), want 404", code, body)
	}
	// diagnostic returns the read-only member view
	code, body = postOps(t, mux, opToken, map[string]string{"action": "diagnostic", "node_id": nodeID})
	if code != http.StatusOK || !strings.Contains(string(body), `"hb_high"`) {
		t.Fatalf("diagnostic: %d %s", code, body)
	}
	// drain queues the directive
	code, body = postOps(t, mux, opToken, map[string]string{"action": "drain", "node_id": nodeID})
	if code != http.StatusOK || !strings.Contains(string(body), `"queued":true`) {
		t.Fatalf("drain queue: %d %s", code, body)
	}
	// F28: the directive is delivered in the heartbeat response but STAYS
	// PENDING until the node ACKS durable application (applied_op) — a
	// lost HTTP response can no longer lose the command.
	if _, hb := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://only-actions.example:8080", 1, time.Now().Unix())); !strings.Contains(string(hb), `"op":`) {
		t.Fatalf("first heartbeat after queue must carry the directive: %s", hb)
	}
	// unacked → re-delivered (idempotent retry, F28 contract)
	if _, hb2 := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://only-actions.example:8080", 2, time.Now().Unix())); !strings.Contains(string(hb2), `"op":`) {
		t.Fatalf("unacked directive must be re-delivered until acked (F28): %s", hb2)
	}
	// ack (applied_op=1) retires the directive; no further delivery
	if _, hb3 := post(t, mux, "/swarm/v1/heartbeat", hbAckReq(nodeID, priv, "https://only-actions.example:8080", 3, time.Now().Unix(), 1)); strings.Contains(string(hb3), `"op":`) {
		t.Fatalf("acked directive must no longer be delivered: %s", hb3)
	}
	if _, hb4 := post(t, mux, "/swarm/v1/heartbeat", hbAckReq(nodeID, priv, "https://only-actions.example:8080", 4, time.Now().Unix(), 1)); strings.Contains(string(hb4), `"op":`) {
		t.Fatalf("repeated ack must be an idempotent no-op: %s", hb4)
	}
	// durable audit trail: queued → delivered → applied
	audit, err := os.ReadFile(filepath.Join(dir, "ops_audit.jsonl"))
	if err != nil {
		t.Fatalf("ops_audit.jsonl: %v", err)
	}
	for _, ev := range []string{`"event":"queued"`, `"event":"delivered"`, `"event":"applied"`} {
		if !strings.Contains(string(audit), ev) {
			t.Fatalf("audit incomplete (want %s): %s", ev, audit)
		}
	}
}

func TestProbeFunctionalHealth(t *testing.T) {
	dir := t.TempDir()
	api, _, _ := mustAPI(t, dir)
	mux := opsMux(t, api)

	// a real health surface answering "ok"
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/swarm/v1/health" {
			w.Write([]byte("ok"))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(okSrv.Close)
	// a wrong-status surface
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(badSrv.Close)
	// a definitely-closed port
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedURL := "http://" + ln.Addr().String()
	ln.Close()

	id1, priv1 := enrollNodeAt(t, mux, okSrv.URL)
	id2, priv2 := enrollNodeAt(t, mux, badSrv.URL)
	id3, priv3 := enrollNodeAt(t, mux, closedURL)

	post(t, mux, "/swarm/v1/heartbeat", hbReq(id1, priv1, okSrv.URL, 1, time.Now().Unix()))
	post(t, mux, "/swarm/v1/heartbeat", hbReq(id2, priv2, badSrv.URL, 1, time.Now().Unix()))
	post(t, mux, "/swarm/v1/heartbeat", hbReq(id3, priv3, closedURL, 1, time.Now().Unix()))

	// wait for the async probes, then read the operator members snapshot
	deadline := time.Now().Add(4 * time.Second)
	for {
		reach := readReachable(t, mux, id1, id2, id3)
		if reach[id1] && !reach[id2] && !reach[id3] {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("functional probe results wrong (ok=%v,500=%v,closed=%v): want true/false/false",
				reach[id1], reach[id2], reach[id3])
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// readReachable reads Reachable flags for the given members from the signed
// operator snapshot.
func readReachable(t *testing.T, mux *http.ServeMux, ids ...string) map[string]bool {
	t.Helper()
	req := httptest.NewRequest("GET", "/swarm/v1/members", nil)
	req.Header.Set("Authorization", "Bearer "+opToken)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var env swarm.Signed
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("members envelope: %v", err)
	}
	var doc swarm.SnapshotDoc
	if err := json.Unmarshal(env.Payload, &doc); err != nil {
		t.Fatalf("snapshot doc: %v", err)
	}
	out := map[string]bool{}
	for _, id := range ids {
		out[id] = false
	}
	for _, m := range doc.Members {
		if _, ok := out[string(m.ID)]; ok {
			out[string(m.ID)] = m.Reachable
		}
	}
	return out
}
