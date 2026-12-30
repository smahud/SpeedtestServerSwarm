package control

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// ---- V59 Part 5 classification regression suite ----
//
// The engine is driven through the SAME paths the daemon uses
// (enroll/declare/tick/admin routes), with an injectable platform
// lookup so NO test performs network I/O.

// fakePlatform is a deterministic PlatformLookup.
type fakePlatform struct {
	calls     atomic.Int64
	responses map[string][]PlatformServer // hostname -> servers
	errFor    map[string]error            // hostname -> lookup failure
}

func (f *fakePlatform) LookupServer(_ context.Context, hostname string) ([]PlatformServer, error) {
	f.calls.Add(1)
	if err, ok := f.errFor[hostname]; ok {
		return nil, err
	}
	return append([]PlatformServer(nil), f.responses[hostname]...), nil
}

// tickNow runs one bounded verification pass at a fixed instant.
func tickNow(t *testing.T, api *APIServer, lookup PlatformLookup, at time.Time) {
	t.Helper()
	api.nodeIntelTickAt(context.Background(), lookup, at)
}

// tickLater runs the pass at a LATER instant so cadence due-ness triggers
// deterministically (no sleeps).
func tickLater(t *testing.T, api *APIServer, lookup PlatformLookup) {
	t.Helper()
	api.mu.Lock()
	d := api.intel.Interval
	api.mu.Unlock()
	api.nodeIntelTickAt(context.Background(), lookup, time.Now().Add(2*d+time.Second))
}

func TestNodeClassAutoDiscoveryFNodeVerified(t *testing.T) {
	// state dir so persistence is exercised end-to-end
	dir := t.TempDir()
	a2, mux2, _ := mustAPI(t, dir)
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode1.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"fnode1.example": {{ID: "75239", Host: "fnode1.example:8080", Sponsor: "LUMAJANG NETWORKS", HostFunctional: "1"}},
	}}
	tickNow(t, a2, plat, time.Now())
	rec := a2.classRecs[nodeID]
	if rec == nil {
		t.Fatal("no classification record created for enrolled member")
	}
	if rec.Class != ClassFNode || rec.State != ClsStateVerified {
		t.Fatalf("auto discovery: want fnode/verified, got %q/%q", rec.Class, rec.State)
	}
	if rec.ServerID != "75239" || rec.Sponsor != "LUMAJANG NETWORKS" || !rec.Listed {
		t.Fatalf("evidence not recorded: %+v", rec)
	}
	// durable on disk
	b, err := os.ReadFile(filepath.Join(dir, "classifications.json"))
	if err != nil {
		t.Fatalf("classifications.json missing: %v", err)
	}
	if !strings.Contains(string(b), "75239") {
		t.Fatalf("server id not persisted: %s", b)
	}
}

func TestNodeClassUnlistedUndeclaredStaysPendingNotHNode(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://plain.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{}}
	tickNow(t, a2, plat, time.Now())
	rec := a2.classRecs[nodeID]
	if rec.Class != "" || rec.State != ClsStatePending {
		t.Fatalf("undeclared+unlisted must stay pending, got %q/%q (never a default H-Node)", rec.Class, rec.State)
	}
}

func TestNodeClassOperatorConfirmedSurvivesSourceFailure(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode2.example:8080")
	if err := a2.DeclareClassification(nodeID, ClassFNode, "75239"); err != nil {
		t.Fatal(err)
	}
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"fnode2.example": {{ID: "75239", Host: "fnode2.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())
	// source now FAILS (platform outage — the V56 incident class)
	plat.errFor = map[string]error{"fnode2.example": errors.New("dial timeout")}
	tickLater(t, a2, plat)
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassFNode {
		t.Fatalf("external source failure must not revoke a confirmed class: %+v", rec)
	}
	if rec.State != ClsStateSrcFail {
		t.Fatalf("source failure must be recorded truthfully: %q", rec.State)
	}
	if rec.ServerID != "75239" || rec.LastVerifiedAt == 0 {
		t.Fatal("last verified facts must be retained")
	}
}

func TestNodeClassNoDemotionWhenListingAbsentButOperatorConfirmed(t *testing.T) {
	// node-model §3.10: listing absence (health delisting during an
	// outage) must NOT demote an operator-confirmed F-Node.
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode3.example:8080")
	a2.DeclareClassification(nodeID, ClassFNode, "75239")
	plat := &fakePlatform{responses: map[string][]PlatformServer{}} // listing GONE
	tickNow(t, a2, plat, time.Now())
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassFNode || rec.State != ClsStateOperator {
		t.Fatalf("no-demotion rule violated: %+v", rec)
	}
	if rec.Listed {
		t.Fatal("listed must be false")
	}
}

func TestNodeClassPlatformVerifiedGoesStaleWhenListingDisappears(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode4.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"fnode4.example": {{ID: "75239", Host: "fnode4.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())
	plat.responses = map[string][]PlatformServer{} // delisted
	tickLater(t, a2, plat)
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassFNode || rec.State != ClsStateStale {
		t.Fatalf("platform-verified F-Node without operator confirmation: class kept + stale evidence, got %+v", rec)
	}
}

func TestNodeClassDuplicateServerIDConflict(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	id1, _ := enrollNodeAt(t, mux2, "https://dup1.example:8080")
	id2, _ := enrollNodeAt(t, mux2, "https://dup2.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"dup1.example": {{ID: "16143", Host: "dup1.example:8080"}},
		"dup2.example": {{ID: "16143", Host: "dup2.example:8080"}}, // SAME Server ID, different members
	}}
	tickNow(t, a2, plat, time.Now())
	for _, id := range []string{id1, id2} {
		if a2.classRecs[id].State != ClsStateConflict {
			t.Fatalf("duplicate Server ID claims must be conflict: %+v", a2.classRecs[id])
		}
	}
}

func TestNodeClassDeclaredServerIDMismatchConflict(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode5.example:8080")
	a2.DeclareClassification(nodeID, ClassFNode, "11111") // operator expects 11111
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"fnode5.example": {{ID: "75239", Host: "fnode5.example:8080"}}, // platform says 75239
	}}
	tickNow(t, a2, plat, time.Now())
	if a2.classRecs[nodeID].State != ClsStateConflict {
		t.Fatalf("declared-vs-platform Server ID mismatch must be conflict: %+v", a2.classRecs[nodeID])
	}
}

func TestNodeClassSTCWithLiveRegistrationRecordsPromotionEvidence(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://stc1.example:8080")
	a2.DeclareClassification(nodeID, ClassSTC, "")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"stc1.example": {{ID: "99999", Host: "stc1.example:8080", Sponsor: "STC HOST"}},
	}}
	tickNow(t, a2, plat, time.Now())
	rec := a2.classRecs[nodeID]
	// class stays STC until the operator confirms the promotion (genuine
	// external approval required); evidence recorded honestly.
	if rec.Class != ClassSTC || rec.State != ClsStateOperator {
		t.Fatalf("promotion must stay operator-confirmed: %+v", rec)
	}
	if rec.ServerID != "99999" || !strings.Contains(rec.CheckNote, "promotion evidence") {
		t.Fatalf("promotion evidence not recorded: %+v", rec)
	}
}

func TestNodeClassHNodeDeclarationNoAuthority(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://helper1.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{}}
	tickNow(t, a2, plat, time.Now()) // pending first
	a2.DeclareClassification(nodeID, ClassHNode, "")
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassHNode || rec.State != ClsStateOperator {
		t.Fatalf("H-Node declaration: %+v", rec)
	}
	// classification NEVER grants administrative authority: role/roleGrants untouched
	if _, ok := a2.roleGrants[nodeID]; ok {
		t.Fatal("classification must never create a role grant")
	}
	if a2.members[nodeID].Role != "node" {
		t.Fatalf("member role must stay node: %q", a2.members[nodeID].Role)
	}
}

func TestNodeClassDurabilityAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	a2, mux2, signer := mustAPI(t, dir)
	nodeID, _ := enrollNodeAt(t, mux2, "https://fnode6.example:8080")
	a2.DeclareClassification(nodeID, ClassFNode, "75239")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"fnode6.example": {{ID: "75239", Host: "fnode6.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())

	// restart (same signer + state dir)
	a3, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	rec := a3.classRecs[nodeID]
	if rec == nil || rec.Class != ClassFNode || rec.ServerID != "75239" || rec.DeclaredClass != ClassFNode {
		t.Fatalf("classification record must survive restart: %+v", rec)
	}
	// forceCheck is never persisted (restart resets the cadence honestly)
	if rec.forceCheck {
		t.Fatal("forceCheck must not persist")
	}
}

func TestNodeClassNoLookupPerHeartbeat(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://hb.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{}}
	// one initial pass to put the member on cadence
	tickNow(t, a2, plat, time.Now())
	before := plat.calls.Load()
	// 5 heartbeats — ZERO additional platform queries (V59 Part 18)
	for seq := int64(1); seq <= 5; seq++ {
		hb := hbReq(nodeID, priv, "https://hb.example:8080", seq, time.Now().Unix())
		if _, body := post(t, mux2, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
			t.Fatalf("heartbeat %d rejected: %s", seq, body)
		}
	}
	if got := plat.calls.Load(); got != before {
		t.Fatalf("heartbeat path performed platform lookups: %d -> %d", before, got)
	}
}

func TestNodeClassEnrollmentCreatesPendingForcedRecord(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://new1.example:8080")
	rec := a2.classRecs[nodeID]
	if rec == nil || rec.State != ClsStatePending {
		t.Fatalf("new enrollment must create a pending record: %+v", rec)
	}
	// the next tick verifies it even within the interval (forceCheck)
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"new1.example": {{ID: "75239", Host: "new1.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())
	if a2.classRecs[nodeID].Class != ClassFNode {
		t.Fatalf("forced verification after enrollment did not run: %+v", a2.classRecs[nodeID])
	}
}

func TestNodeClassBackoffBounded(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://backoff.example:8080")
	plat := &fakePlatform{errFor: map[string]error{"backoff.example": errors.New("unreachable")}}
	now := time.Now()
	a2.verifyOne(context.Background(), plat, nodeID, "backoff.example", now)
	rec := a2.classRecs[nodeID]
	first := rec.NextCheckAt - now.Unix()
	if first <= 0 || first > int64(a2.intel.Interval.Seconds()) {
		t.Fatalf("first failure backoff out of bounds: %d s", first)
	}
	// repeated failures cap at 4x interval
	for i := 0; i < 10; i++ {
		a2.verifyOne(context.Background(), plat, nodeID, "backoff.example", now)
	}
	capped := rec.NextCheckAt - now.Unix()
	if capped > 4*int64(a2.intel.Interval.Seconds()) {
		t.Fatalf("failure backoff not capped at 4x: %d s", capped)
	}
}

func TestNodeClassIPLiteralEndpointHonestPending(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://192.0.2.10:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{}}
	tickNow(t, a2, plat, time.Now())
	rec := a2.classRecs[nodeID]
	if rec.Class != "" || rec.State != ClsStatePending {
		t.Fatalf("IP-literal endpoint must stay pending (hostname-keyed listing): %+v", rec)
	}
	if plat.calls.Load() != 0 {
		t.Fatalf("no platform query for IP-literal endpoints: %d", plat.calls.Load())
	}
}

func TestNodeClassAdminRoutesAuthAndLifecycle(t *testing.T) {
	a2, muxOp, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, muxOp, "https://fnode7.example:8080")

	// unauthenticated surface must fail closed: use a token-guarded mux
	tokenMux := a2.Mux(func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer op" }, "controller")
	if code, _ := doReq(t, tokenMux, http.MethodGet, "/swarm/v1/admin/nodes", nil); code != http.StatusUnauthorized {
		t.Fatalf("admin nodes without token: %d", code)
	}
	if code, _ := doReq(t, tokenMux, http.MethodPut, "/swarm/v1/admin/classification", []byte(`{}`)); code != http.StatusUnauthorized {
		t.Fatalf("classify without token: %d", code)
	}
	// unknown member rejected
	if code, _ := doReqAuth(t, tokenMux, http.MethodPut, "/swarm/v1/admin/classification", []byte(`{"node_id":"n-unknown","class":"fnode"}`)); code != http.StatusBadRequest {
		t.Fatalf("classify unknown member must 400: %d", code)
	}
	// invalid class rejected (pending is a STATE, not a class)
	if code, _ := doReqAuth(t, tokenMux, http.MethodPut, "/swarm/v1/admin/classification", []byte(`{"node_id":"`+nodeID+`","class":"pending"}`)); code != http.StatusBadRequest {
		t.Fatalf("class pending must 400: %d", code)
	}
	// valid declaration
	if code, _ := doReqAuth(t, tokenMux, http.MethodPut, "/swarm/v1/admin/classification", []byte(`{"node_id":"`+nodeID+`","class":"fnode","server_id":"75239"}`)); code != http.StatusNoContent {
		t.Fatalf("valid declaration: %d", code)
	}
	// platform evidence gathered by one tick: the declared Server ID must
	// corroborate (75239 on this member's own hostname)
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"fnode7.example": {{ID: "75239", Host: "fnode7.example:8080"}},
	}}, time.Now())
	// merged admin view exposes the full runtime intelligence
	code, body := doReqAuth(t, tokenMux, http.MethodGet, "/swarm/v1/admin/nodes", nil)
	if code != http.StatusOK {
		t.Fatalf("admin nodes: %d", code)
	}
	var views []NodeIntelView
	if err := json.Unmarshal(body, &views); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range views {
		if v.NodeID == nodeID {
			found = true
			if v.Class != ClassFNode || v.Declared != ClassFNode || v.ServerID != "75239" {
				t.Fatalf("view fields: %+v", v)
			}
			if v.Role != "node" || v.Health != "healthy" {
				t.Fatalf("view must keep role/health axes separate: %+v", v)
			}
			// honest basis: reachability is controller-probed, still unprobed here
			if v.EligibilityBasis != "not_eligible_reachability_unprobed" {
				t.Fatalf("unprobed member basis must be honest: %q", v.EligibilityBasis)
			}
		}
	}
	if !found {
		t.Fatal("member missing from admin node-intel view")
	}
	// once the controller HAS probed the member reachable, the same
	// healthy declared F-Node becomes an assistance candidate
	a2.mu.Lock()
	m := a2.members[nodeID]
	m.Reachable = true
	a2.members[nodeID] = m
	a2.mu.Unlock()
	for _, v := range a2.NodeIntelViews() {
		if v.NodeID == nodeID && v.EligibilityBasis != "assistance_candidate" {
			t.Fatalf("probed+healthy declared member basis: %q", v.EligibilityBasis)
		}
	}
	// clear declaration
	if code, _ := doReqAuth(t, tokenMux, http.MethodPut, "/swarm/v1/admin/classification", []byte(`{"node_id":"`+nodeID+`","class":""}`)); code != http.StatusNoContent {
		t.Fatalf("clear declaration: %d", code)
	}
	if a2.classRecs[nodeID].DeclaredClass != "" || a2.classRecs[nodeID].Class != ClassFNode {
		t.Fatalf("clearing a declaration must keep platform-verified evidence: %+v", a2.classRecs[nodeID])
	}
}

func TestNodeClassReEnrollChangedEndpointReverifies(t *testing.T) {
	// V59 5.5 "members with changed public endpoints": a re-enrollment
	// with a NEW endpoint must force a fresh verification even when the
	// existing record is still on a not-yet-due cadence. Driven through
	// the REAL enroll HTTP path (same identity, new challenge, new
	// endpoint — the epoch-advance re-join path).
	a2, mux2, _ := mustAPI(t, t.TempDir())
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	nodeID := string(swarm.IDFromKey(pub))
	enrollWith := func(endpoint string) {
		t.Helper()
		nonce := challengeOf(t, mux2, nodeID)
		e := Enrollment{
			NodeID: nodeID, PubKey: pub, Endpoint: endpoint,
			Role: "node", ConsentVersion: swarm.ToSVersion, TermsAccepted: true,
			EncPub:         testEncPub,
			ChallengeNonce: nonce,
		}
		e.ChallengeSig = ed25519.Sign(priv, []byte(e.Binder()))
		if _, body := post(t, mux2, "/swarm/v1/enroll", e); !strings.Contains(string(body), `"accepted":true`) {
			t.Fatalf("enroll %s: %s", endpoint, body)
		}
	}
	enrollWith("https://old.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"old.example": {{ID: "75239", Host: "old.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())
	if rec := a2.classRecs[nodeID]; rec.ServerID != "75239" {
		t.Fatalf("initial verify: %+v", rec)
	}
	// re-enroll under a CHANGED endpoint (real epoch-advance path)
	enrollWith("https://new.example:8080")
	plat.responses = map[string][]PlatformServer{
		"new.example": {{ID: "16143", Host: "new.example:8080"}},
	}
	tickLater(t, a2, plat) // only runs because the hook forced the recheck
	rec := a2.classRecs[nodeID]
	if rec.RegHost != "new.example:8080" || rec.ServerID != "16143" {
		t.Fatalf("endpoint-change re-verification did not run: %+v", rec)
	}
}

func TestNodeClassLeaveDropsRecord(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://gone.example:8080")
	tickNow(t, a2, &fakePlatform{}, time.Now())
	if a2.classRecs[nodeID] == nil {
		t.Fatal("record expected")
	}
	// signed leave (swarm.Signed over swarm.LeaveRequest)
	lr := swarm.LeaveRequest{NodeID: nodeID, At: time.Now().Unix()}
	payload, _ := json.Marshal(lr)
	env := swarm.Signed{Payload: payload, KeyID: nodeID, Signature: ed25519.Sign(priv, payload)}
	if code, body := post(t, mux2, "/swarm/v1/leave", env); code != http.StatusOK {
		t.Fatalf("leave: %d %s", code, body)
	}
	if a2.classRecs[nodeID] != nil {
		t.Fatal("classification record must be dropped on leave")
	}
}

func TestNodeClassEAndUnknownNeverEligible(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://edge1.example:8080")
	a2.DeclareClassification(nodeID, ClassENode, "")
	views := a2.NodeIntelViews()
	for _, v := range views {
		if v.NodeID == nodeID {
			if v.EligibilityBasis != "not_eligible_enode_never" {
				t.Fatalf("E-Node must never be eligible: %q", v.EligibilityBasis)
			}
		}
	}
	// pending class member
	nodeID2, _ := enrollNodeAt(t, mux2, "https://edge2.example:8080")
	_ = nodeID2
	views = a2.NodeIntelViews()
	for _, v := range views {
		if v.Class == "" && v.EligibilityBasis != "not_eligible_pending_class" {
			t.Fatalf("pending member basis: %+v", v)
		}
	}
}

func TestPlatformHTTPParsesOfficialShape(t *testing.T) {
	// exact live-shape payload of the official config API (V55c/V56
	// evidence form) — pins the parser against drift.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("serverhost") != "speedtest.lumajangnetworks.my.id" {
			t.Errorf("unexpected serverhost: %s", r.URL.RawQuery)
		}
		fmt.Fprint(w, `{"servers":[{"id":"75239","host":"speedtest.lumajangnetworks.my.id:8080","name":"Lumajang","country":"Indonesia","sponsor":"LUMAJANG NETWORKS","sponsored":false,"host_functional":"1"}]}`)
	}))
	defer srv.Close()
	p := &PlatformHTTP{Base: srv.URL + "/config", UA: "test", Client: srv.Client()}
	servers, err := p.LookupServer(context.Background(), "speedtest.lumajangnetworks.my.id")
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 1 || servers[0].ID != "75239" || servers[0].Host != "speedtest.lumajangnetworks.my.id:8080" {
		t.Fatalf("parser drift: %+v", servers)
	}
}

func TestPlatformHTTPErrorsBounded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	p := &PlatformHTTP{Base: srv.URL, UA: "test", Client: srv.Client()}
	if _, err := p.LookupServer(context.Background(), "x.example"); err == nil {
		t.Fatal("HTTP 403 must be an error, never silent empty success")
	}
}

// ---- small helpers ----

func doReq(t *testing.T, mux *http.ServeMux, method, path string, body []byte) (int, []byte) {
	t.Helper()
	var rd *strings.Reader
	if body != nil {
		rd = strings.NewReader(string(body))
	} else {
		rd = strings.NewReader("")
	}
	req, _ := http.NewRequest(method, "http://test"+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func doReqAuth(t *testing.T, mux *http.ServeMux, method, path string, body []byte) (int, []byte) {
	t.Helper()
	var rd *strings.Reader
	if body != nil {
		rd = strings.NewReader(string(body))
	} else {
		rd = strings.NewReader("")
	}
	req, _ := http.NewRequest(method, "http://test"+path, rd)
	req.Header.Set("Authorization", "Bearer op")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}
