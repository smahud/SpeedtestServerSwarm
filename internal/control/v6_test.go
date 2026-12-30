package control

// V6 controller-side regression tests (F29 endpoint policy + hardened
// probe, F28 expiry/supersede, controller+node sweeper refresh).
//
// On the pre-V6 source these fail:
//   - validEndpoint accepted ANY url with a host (ftp://, missing port,
//     private IP literals, cloud metadata addresses, arbitrary ports);
//   - probeReachable followed redirects and ignored the HTTP status (a 302
//     to anywhere or a 500 with body "ok" counted as reachable);
//   - the sweeper aged the controller's own NodeActive=1 member record to
//     suspect/offline while the daemon was alive.

import (
	"crypto/ed25519"
	"crypto/rand"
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

func TestV6EndpointPolicyStrict(t *testing.T) {
	pol := StrictEndpointPolicy()
	cases := []struct {
		ep   string
		want bool
		why  string
	}{
		{"http://speedtest.example.com:8080", true, "public hostname, allowed port"},
		{"https://speedtest.example.com:8080", true, "https public"},
		{"http://127.0.0.1:8080", false, "loopback IP literal"},
		{"http://10.0.0.5:8080", false, "RFC1918 literal"},
		{"http://192.168.1.10:8080", false, "RFC1918 literal"},
		{"http://172.16.9.9:8080", false, "RFC1918 literal"},
		{"http://169.254.169.254:8080", false, "cloud metadata link-local"},
		{"http://100.64.1.1:8080", false, "CGNAT range"},
		{"http://192.0.2.9:8080", false, "TEST-NET-1"},
		{"http://[fd00::1]:8080", false, "IPv6 unique-local"},
		{"http://[::1]:8080", false, "IPv6 loopback"},
		{"http://224.0.0.1:8080", false, "multicast"},
		{"http://0.0.0.0:8080", false, "unspecified"},
		{"http://speedtest.example.com:9999", false, "port not in allowed set"},
		{"http://speedtest.example.com", false, "no explicit port"},
		{"http://speedtest.example.com:8080/path", true, "path is fine"},
		{"ftp://speedtest.example.com:8080", false, "bad scheme"},
		{"file:///etc/passwd", false, "file scheme"},
		{"http://user:pass@speedtest.example.com:8080", false, "userinfo"},
		{"http://speedtest.example.com:8080/?x=1", false, "query"},
		{"http://speedtest.example.com:8080#frag", false, "fragment"},
		{"", false, "empty"},
		{"http://" + strings.Repeat("a", 200) + ".example.com:8080", false, "over-length (badField)"},
	}
	for _, c := range cases {
		if got := validEndpointPolicy(c.ep, pol); got != c.want {
			t.Errorf("validEndpointPolicy(%q)=%v, want %v (%s)", c.ep, got, c.want, c.why)
		}
	}
	pol2 := StrictEndpointPolicy(5060)
	if !validEndpointPolicy("https://node.example.com:5060", pol2) {
		t.Error("explicitly allowed extra port 5060 must pass")
	}
	if validEndpointPolicy("https://node.example.com:9999", pol2) {
		t.Error("non-allowed port must still fail with extras configured")
	}
	lab := LabEndpointPolicy()
	if !validEndpointPolicy("http://127.0.0.1:38001", lab) {
		t.Error("lab policy must allow loopback with any port")
	}
}

// TestV6EndpointPolicyEnforcedOnEnrollAndHeartbeat: with the STRICT policy
// installed, an enrollment or heartbeat carrying a private-range endpoint
// is rejected at the door (SSRF admission control, F29).
func TestV6EndpointPolicyEnforcedOnEnrollAndHeartbeat(t *testing.T) {
	api, mux, _ := mustAPI(t, t.TempDir())
	api.SetEndpointPolicy(StrictEndpointPolicy())

	// enrollment with a private endpoint is rejected
	nodeID, _ := enrollNodeAtExpect(t, mux, "http://10.1.2.3:8080", false)
	if nodeID != "" {
		// a rejection means no enrollment; helper returns "" on reject
	}
	// enrollment with a metadata endpoint is rejected
	enrollNodeAtExpect(t, mux, "http://169.254.169.254:8080", false)

	// enrollment with a public endpoint is accepted
	pubID, priv := enrollNodeAtExpect(t, mux, "https://pub-v6.example.com:8080", true)

	// heartbeat moving the endpoint to a private address is rejected
	hb := hbReq(pubID, priv, "http://192.168.0.9:8080", 1, time.Now().Unix())
	_, body := post(t, mux, "/swarm/v1/heartbeat", hb)
	if !strings.Contains(string(body), `"ok":false`) {
		t.Fatalf("private endpoint move must be rejected: %s", body)
	}
	// and the member's endpoint did NOT move
	api.mu.Lock()
	ep := api.members[pubID].Endpoint
	api.mu.Unlock()
	if ep != "https://pub-v6.example.com:8080" {
		t.Fatalf("endpoint moved despite policy rejection: %s", ep)
	}
}

// TestV6ProbeRejectsRedirectAndWrongStatus (F29): the reachability probe
// must NOT follow redirects and MUST require HTTP 200 + body "ok". On the
// pre-V6 source a 302 to ANYwhere and a 500 with body "ok" both counted
// as reachable.
func TestV6ProbeRejectsRedirectAndWrongStatus(t *testing.T) {
	api, _, _ := mustAPI(t, t.TempDir())
	api.SetEndpointPolicy(LabEndpointPolicy()) // probe the local test servers

	redirHits := 0
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirHits++
		http.Redirect(w, r, "http://example.invalid/ok", http.StatusFound)
	}))
	defer redir.Close()

	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer okSrv.Close()

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "ok") // the OLD probe counted this reachable
	}))
	defer badSrv.Close()

	for _, tc := range []struct {
		url  string
		want bool
	}{{okSrv.URL, true}, {badSrv.URL, false}, {redir.URL, false}} {
		// enroll a member carrying the endpoint, then run the probe
		mux := api.Mux(nil, "controller")
		id, _ := enrollNodeAt(t, mux, tc.url)
		api.mu.Lock()
		m := api.members[id]
		api.mu.Unlock()
		api.probeReachable(m)
		api.mu.Lock()
		got := api.members[id].Reachable
		api.mu.Unlock()
		if got != tc.want {
			t.Errorf("probe(%s) reachable=%v, want %v", tc.url, got, tc.want)
		}
	}
	if redirHits < 1 {
		t.Error("redirect server was never hit (probe URL mismatch)")
	}
}

// TestV6OpsExpiryAndSupersede (F28): a directive that is never acked
// expires with an audit event; a newer directive supersedes an unacked
// one; only the newest is delivered.
func TestV6OpsExpiryAndSupersede(t *testing.T) {
	dir := t.TempDir()
	api, mux, _ := mustAPI(t, dir)
	nodeID, priv := enrollNodeAt(t, mux, "https://v6-ops.example:8080")

	// queue drain
	if code, body := postOps(t, mux, opToken, map[string]string{"action": "drain", "node_id": nodeID}); code != 200 || !strings.Contains(string(body), `"queued":true`) {
		t.Fatalf("queue drain: %d %s", code, body)
	}
	// force the pending op into the past (simulated unacked lifetime)
	api.mu.Lock()
	if p, ok := api.opsPending[nodeID]; ok {
		p.ExpiresAt = time.Now().Unix() - 1
		api.opsPending[nodeID] = p
	} else {
		api.mu.Unlock()
		t.Fatal("no pending op after queue")
	}
	api.mu.Unlock()

	// heartbeat: the expired op is NOT delivered
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://v6-ops.example:8080", 1, time.Now().Unix())); strings.Contains(string(body), `"op":{`) {
		t.Fatalf("expired directive must not be delivered: %s", body)
	}

	// queue resume → then drain again (supersedes the unacked resume)
	if code, body := postOps(t, mux, opToken, map[string]string{"action": "resume", "node_id": nodeID}); code != 200 {
		t.Fatalf("queue resume: %d %s", code, body)
	}
	if code, body := postOps(t, mux, opToken, map[string]string{"action": "drain", "node_id": nodeID}); code != 200 {
		t.Fatalf("queue drain2: %d %s", code, body)
	}
	// the delivered directive must be the SECOND drain (newest OpID)
	_, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://v6-ops.example:8080", 2, time.Now().Unix()))
	if !strings.Contains(string(body), `"op":{`) || !strings.Contains(string(body), `"action":"drain"`) {
		t.Fatalf("superseding directive must be delivered: %s", body)
	}
	// the delivered OpID must be the newest (3), not the superseded resume (2)
	if !strings.Contains(string(body), `"op_id":3`) {
		t.Fatalf("delivered directive is not the newest OpID: %s", body)
	}
	// audit shows expired + superseded events
	audit, err := os.ReadFile(filepath.Join(dir, "ops_audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"event":"expired"`, `"event":"superseded"`, `"event":"queued"`, `"event":"delivered"`} {
		if !strings.Contains(string(audit), want) {
			t.Fatalf("audit missing %s: %s", want, audit)
		}
	}
}

// TestV6SweeperRefreshesControllerSelf: the controller's own NodeActive=1
// record must never age to suspect/offline while the daemon runs (the
// pre-V6 sweeper degraded it after SuspectAfter because no heartbeat loop
// refreshes it).
func TestV6SweeperRefreshesControllerSelf(t *testing.T) {
	api, _, _ := mustAPI(t, t.TempDir())
	api.sweep = SweeperConfig{Interval: 30 * time.Millisecond, SuspectAfter: 80 * time.Millisecond, OfflineAfter: 150 * time.Millisecond}

	id, err := swarm.NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if err := api.RegisterSelf(id.NodeID(), "https://ctrl-v6.example.com:8080", "v6", testEncPub, "", map[string]string{}); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	api.StartSweeper(v6TestCtx{done: done})
	defer close(done)

	// wait past OfflineAfter: the self record must STILL be healthy
	time.Sleep(400 * time.Millisecond)
	api.mu.Lock()
	m, ok := api.members[string(id.NodeID())]
	api.mu.Unlock()
	if !ok {
		t.Fatal("self record missing")
	}
	if m.Health != "healthy" {
		t.Fatalf("controller self record decayed to %q while its own daemon runs (must stay healthy)", m.Health)
	}
}

type v6TestCtx struct{ done chan struct{} }

func (c v6TestCtx) Done() <-chan struct{} { return c.done }

// enrollNodeAtExpect enrolls with a custom endpoint and expects acceptance
// or rejection; returns the nodeID (or "" when rejected).
func enrollNodeAtExpect(t *testing.T, mux *http.ServeMux, endpoint string, wantAccepted bool) (string, ed25519.PrivateKey) {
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
	_, body := post(t, mux, "/swarm/v1/enroll", e)
	accepted := strings.Contains(string(body), `"accepted":true`)
	if accepted != wantAccepted {
		t.Fatalf("enroll(%s) accepted=%v, want %v: %s", endpoint, accepted, wantAccepted, body)
	}
	if !accepted {
		return "", priv
	}
	return nodeID, priv
}
