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

// fakeTLSProber is a deterministic TLSProber (NI-03). The zero value
// verifies every https endpoint; per-hostname evidence overrides.
type fakeTLSProber struct {
	evidence map[string]TLSEvidence // hostname -> evidence
	calls    atomic.Int64
}

func (f *fakeTLSProber) ProbeTLS(_ context.Context, endpoint string) TLSEvidence {
	f.calls.Add(1)
	if !strings.HasPrefix(strings.TrimSpace(endpoint), "https://") {
		return TLSEvidence{Skipped: true, Note: "no TLS surface (non-https endpoint)"}
	}
	if f.evidence != nil {
		if ev, ok := f.evidence[hostnameOfEndpoint(endpoint)]; ok {
			return ev
		}
	}
	return TLSEvidence{Verified: true, NotAfter: time.Now().Add(24 * time.Hour).Unix(), Note: "endpoint TLS identity verified"}
}

// tickNow runs one bounded verification pass at a fixed instant (TLS
// identity verified by default — the NI-03 fake).
func tickNow(t *testing.T, api *APIServer, lookup PlatformLookup, at time.Time) {
	t.Helper()
	api.nodeIntelTickAt(context.Background(), lookup, &fakeTLSProber{}, at)
}

// tickNowTLS runs the pass with an EXPLICIT TLS prober (NI-03 paths).
func tickNowTLS(t *testing.T, api *APIServer, lookup PlatformLookup, prober TLSProber, at time.Time) {
	t.Helper()
	api.nodeIntelTickAt(context.Background(), lookup, prober, at)
}

// tickLaterTLS runs the pass at a LATER instant (cadence due-ness) with an
// EXPLICIT TLS prober.
func tickLaterTLS(t *testing.T, api *APIServer, lookup PlatformLookup, prober TLSProber) {
	t.Helper()
	api.mu.Lock()
	d := api.intel.Interval
	api.mu.Unlock()
	api.nodeIntelTickAt(context.Background(), lookup, prober, time.Now().Add(2*d+time.Second))
}

// tickLater runs the pass at a LATER instant so cadence due-ness triggers
// deterministically (no sleeps).
func tickLater(t *testing.T, api *APIServer, lookup PlatformLookup) {
	t.Helper()
	api.mu.Lock()
	d := api.intel.Interval
	api.mu.Unlock()
	api.nodeIntelTickAt(context.Background(), lookup, &fakeTLSProber{}, time.Now().Add(2*d+time.Second))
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
	job := intelJob{nodeID: nodeID, hostname: "backoff.example", endpoint: "https://backoff.example:8080"}
	a2.verifyOne(context.Background(), plat, &fakeTLSProber{}, job, now)
	rec := a2.classRecs[nodeID]
	first := rec.NextCheckAt - now.Unix()
	if first <= 0 || first > int64(a2.intel.Interval.Seconds()) {
		t.Fatalf("first failure backoff out of bounds: %d s", first)
	}
	// repeated failures cap at 4x interval
	for i := 0; i < 10; i++ {
		a2.verifyOne(context.Background(), plat, &fakeTLSProber{}, job, now)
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

// ---- V60 NI-01..NI-10 regression suite ----

// TestNodeClassNI01HeartbeatEndpointChangeReverifies: a SIGNED heartbeat
// that moves the member's endpoint must invalidate verification currency
// (pending + forced re-verification), exactly like a re-enrollment — and
// the re-verification of the NEW endpoint then lands (NI-01).
func TestNodeClassNI01HeartbeatEndpointChangeReverifies(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://hbmove1.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"hbmove1.example": {{ID: "75239", Host: "hbmove1.example:8080"}},
	}}
	tickNow(t, a2, plat, time.Now())
	if rec := a2.classRecs[nodeID]; rec.State != ClsStateVerified || rec.ServerID != "75239" {
		t.Fatalf("initial verify: %+v", rec)
	}
	// signed heartbeat MOVES the endpoint (the hot path itself performs NO
	// platform query — NI-01 discipline)
	before := plat.calls.Load()
	hb := hbReq(nodeID, priv, "https://hbmove2.example:8080", 1, time.Now().Unix())
	if _, body := post(t, mux2, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("endpoint-moving heartbeat rejected: %s", body)
	}
	if got := plat.calls.Load(); got != before {
		t.Fatalf("heartbeat path performed platform lookups: %d -> %d", before, got)
	}
	rec := a2.classRecs[nodeID]
	if rec.State != ClsStatePending || !rec.forceCheck {
		t.Fatalf("endpoint move must invalidate verification currency + force recheck: %+v", rec)
	}
	if rec.ServerID != "75239" {
		t.Fatalf("historical evidence must be retained across the endpoint move: %+v", rec)
	}
	if rec.TLSVerified {
		t.Fatal("old-endpoint TLS evidence must be invalidated on the move")
	}
	// the forced pass verifies the NEW endpoint
	plat.responses = map[string][]PlatformServer{
		"hbmove2.example": {{ID: "16143", Host: "hbmove2.example:8080"}},
	}
	tickNow(t, a2, plat, time.Now())
	rec = a2.classRecs[nodeID]
	if rec.RegHost != "hbmove2.example:8080" || rec.ServerID != "16143" || rec.State != ClsStateVerified {
		t.Fatalf("endpoint-change re-verification did not run: %+v", rec)
	}
}

// TestNodeClassNI02StaleResultDiscardedOnEndpointChange: an in-flight
// verification for the OLD endpoint must be discarded when the member has
// since moved — old evidence can never attach to the new endpoint.
func TestNodeClassNI02StaleResultDiscardedOnEndpointChange(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://stale1.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"stale1.example": {{ID: "75239", Host: "stale1.example:8080"}},
	}}, time.Now())
	// heartbeat moves the endpoint mid-"flight"
	hb := hbReq(nodeID, priv, "https://stale2.example:8080", 1, time.Now().Unix())
	if _, body := post(t, mux2, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("heartbeat rejected: %s", body)
	}
	// the STALE in-flight result (for the old endpoint, carrying DIFFERENT
	// evidence) completes now:
	applied := a2.verifyOne(context.Background(),
		&fakePlatform{responses: map[string][]PlatformServer{
			"stale1.example": {{ID: "99999", Host: "stale1.example:8080"}},
		}}, &fakeTLSProber{},
		intelJob{nodeID: nodeID, hostname: "stale1.example", endpoint: "https://stale1.example:8080"}, time.Now())
	if applied {
		t.Fatal("a result for a superseded endpoint generation must be discarded")
	}
	rec := a2.classRecs[nodeID]
	if rec.ServerID != "75239" {
		t.Fatalf("stale result leaked onto the record: %+v", rec)
	}
}

// TestNodeClassNI02LeaveDuringLookupNoRestore: a result arriving for a
// member that left mid-lookup must NOT restore the deleted record.
func TestNodeClassNI02LeaveDuringLookupNoRestore(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://stale3.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"stale3.example": {{ID: "75239", Host: "stale3.example:8080"}},
	}}, time.Now())
	// signed leave (drops the classification record)
	lr := swarm.LeaveRequest{NodeID: nodeID, At: time.Now().Unix()}
	payload, _ := json.Marshal(lr)
	env := swarm.Signed{Payload: payload, KeyID: nodeID, Signature: ed25519.Sign(priv, payload)}
	if code, body := post(t, mux2, "/swarm/v1/leave", env); code != http.StatusOK {
		t.Fatalf("leave: %d %s", code, body)
	}
	// the in-flight result arrives AFTER the leave
	applied := a2.verifyOne(context.Background(),
		&fakePlatform{responses: map[string][]PlatformServer{
			"stale3.example": {{ID: "75239", Host: "stale3.example:8080"}},
		}}, &fakeTLSProber{},
		intelJob{nodeID: nodeID, hostname: "stale3.example", endpoint: "https://stale3.example:8080"}, time.Now())
	if applied {
		t.Fatal("a result for a departed member must be discarded")
	}
	if a2.classRecs[nodeID] != nil {
		t.Fatal("stale result restored a deleted record (orphan)")
	}
}

// TestNodeClassNI03HostnameMatchAloneNeverGrantsVerified: without a
// CA-valid TLS identity covering the platform-listed hostname, a hostname
// match keeps the record pending (ownership not proven); a completed
// handshake for a DIFFERENT name is positive counter-evidence → conflict.
func TestNodeClassNI03HostnameMatchAloneNeverGrantsVerified(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://tls1.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"tls1.example": {{ID: "75239", Host: "tls1.example:8080"}},
	}}
	// TLS unreachable: honest pending, NOT verified, NEVER unregistered
	tickNowTLS(t, a2, plat, &fakeTLSProber{evidence: map[string]TLSEvidence{
		"tls1.example": {Unreachable: true, Note: "tls handshake did not complete: timeout"},
	}}, time.Now())
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassFNode || rec.State != ClsStatePending {
		t.Fatalf("unverified TLS identity must keep the grant pending: %+v", rec)
	}
	if !rec.Listed || rec.ServerID != "75239" {
		t.Fatalf("listing evidence must still be recorded: %+v", rec)
	}
	// TLS identity for a DIFFERENT name: positive counter-evidence → conflict
	tickLaterTLS(t, a2, plat, &fakeTLSProber{evidence: map[string]TLSEvidence{
		"tls1.example": {OtherName: true, Note: "different identity"},
	}})
	if rec := a2.classRecs[nodeID]; rec.State != ClsStateConflict {
		t.Fatalf("TLS identity contradiction must be conflict: %+v", rec)
	}
	// a CA-valid identity covering the hostname: the ownership binding
	// holds → verified
	a3, mux3, _ := mustAPI(t, t.TempDir())
	nodeID3, _ := enrollNodeAt(t, mux3, "https://tls2.example:8080")
	tickNow(t, a3, &fakePlatform{responses: map[string][]PlatformServer{
		"tls2.example": {{ID: "75239", Host: "tls2.example:8080"}},
	}}, time.Now())
	if rec := a3.classRecs[nodeID3]; rec.State != ClsStateVerified || !rec.TLSVerified {
		t.Fatalf("listing + CA-valid TLS identity must grant verified: %+v", rec)
	}
	// an http:// endpoint has no TLS surface: no verified grant either
	a4, mux4, _ := mustAPI(t, t.TempDir())
	nodeID4, _ := enrollNodeAt(t, mux4, "http://plain.example:8080")
	tickNow(t, a4, &fakePlatform{responses: map[string][]PlatformServer{
		"plain.example": {{ID: "75239", Host: "plain.example:8080"}},
	}}, time.Now())
	if rec := a4.classRecs[nodeID4]; rec.State == ClsStateVerified {
		t.Fatalf("http endpoint has no TLS identity to bind: %+v", rec)
	}
}

// TestNodeClassNI05IPLiteralTransitionRetainsVerifiedClass: a hostname →
// IP-literal endpoint move must NOT erase a previously verified
// classification — the class and evidence are retained with the reduced
// verification capability recorded honestly (pending state).
func TestNodeClassNI05IPLiteralTransitionRetainsVerifiedClass(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, priv := enrollNodeAt(t, mux2, "https://ipliteral.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"ipliteral.example": {{ID: "75239", Host: "ipliteral.example:8080"}},
	}}, time.Now())
	if rec := a2.classRecs[nodeID]; rec.State != ClsStateVerified {
		t.Fatalf("initial verify: %+v", rec)
	}
	// move the endpoint to an IP literal (heartbeat path)
	hb := hbReq(nodeID, priv, "https://192.0.2.10:8080", 1, time.Now().Unix())
	if _, body := post(t, mux2, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("ip-literal heartbeat rejected: %s", body)
	}
	tickNow(t, a2, &fakePlatform{}, time.Now()) // hostname == "" branch
	rec := a2.classRecs[nodeID]
	if rec.Class != ClassFNode {
		t.Fatalf("NI-05: previously verified class must be retained across the IP-literal transition: %+v", rec)
	}
	if rec.ServerID != "75239" {
		t.Fatalf("NI-05: registration evidence must be retained: %+v", rec)
	}
	if rec.State != ClsStatePending {
		t.Fatalf("NI-05: reduced verification capability must be honest (pending): %+v", rec)
	}
	if !strings.Contains(rec.CheckNote, "historical") {
		t.Fatalf("NI-05: the note must explain the historical semantics: %q", rec.CheckNote)
	}
}

// TestNodeClassNI07MalformedServerIDIsInconclusive: a listing entry whose
// Server ID is empty/malformed is an inconclusive response — never proof
// of being unregistered, never a verified grant.
func TestNodeClassNI07MalformedServerIDIsInconclusive(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://badid.example:8080")
	// first verify normally so retained-facts semantics are observable
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"badid.example": {{ID: "75239", Host: "badid.example:8080"}},
	}}, time.Now())
	// the platform now answers with a MATCHING entry carrying an empty ID
	tickLater(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"badid.example": {{ID: "", Host: "badid.example:8080"}},
	}})
	rec := a2.classRecs[nodeID]
	if rec.State != ClsStateSrcFail {
		t.Fatalf("malformed server id must be source_unavailable (inconclusive), got %+v", rec)
	}
	if rec.Class != ClassFNode || rec.ServerID != "75239" || !rec.Listed {
		t.Fatalf("inconclusive response must retain all prior facts: %+v", rec)
	}
}

// TestNodeClassNI07ListedPortMismatchConflict: the platform-listed host
// port differing from the enrolled endpoint port is contradictory evidence
// (the member is not serving on the registered endpoint).
func TestNodeClassNI07ListedPortMismatchConflict(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://portmismatch.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"portmismatch.example": {{ID: "75239", Host: "portmismatch.example:8081"}}, // different port
	}}, time.Now())
	rec := a2.classRecs[nodeID]
	if rec.State != ClsStateConflict {
		t.Fatalf("listed-port mismatch must be conflict: %+v", rec)
	}
	if !strings.Contains(rec.CheckNote, "port") {
		t.Fatalf("conflict note must name the port mismatch: %q", rec.CheckNote)
	}
}

// TestNodeClassNI06IntelErrSurfacedAndRollback: a failed durable write is
// (a) rolled back in memory for that record and (b) surfaced on the
// operator intel-status route — the operator can never receive a
// misleading view of durable classification state.
func TestNodeClassNI06IntelErrSurfacedAndRollback(t *testing.T) {
	dir := t.TempDir()
	a2, mux2, _ := mustAPI(t, dir)
	nodeID, _ := enrollNodeAt(t, mux2, "https://dur1.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"dur1.example": {{ID: "75239", Host: "dur1.example:8080"}},
	}}, time.Now())
	if rec := a2.classRecs[nodeID]; rec.State != ClsStateVerified {
		t.Fatalf("precondition verified: %+v", rec)
	}
	// break persistence: classifications.json path becomes a directory
	if err := os.Remove(filepath.Join(dir, "classifications.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "classifications.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	// the next pass mutates in memory, fails to persist, and rolls back
	tickLater(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"dur1.example": {{ID: "16143", Host: "dur1.example:8080"}},
	}})
	rec := a2.classRecs[nodeID]
	if rec.ServerID != "75239" || rec.State != ClsStateVerified {
		t.Fatalf("mutation must roll back to the durable state on save failure: %+v", rec)
	}
	// the failure is visible on the operator intel-status route
	tokenMux := a2.Mux(func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer op" }, "controller")
	code, body := doReqAuth(t, tokenMux, http.MethodGet, "/swarm/v1/admin/intel-status", nil)
	if code != http.StatusOK {
		t.Fatalf("intel-status: %d", code)
	}
	var st IntelStatus
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatal(err)
	}
	if st.IntelError == "" {
		t.Fatalf("the persistence failure must be surfaced: %s", body)
	}
	if st.Records == 0 || st.Revision == 0 {
		t.Fatalf("census missing: %s", body)
	}
	// repair persistence: the next successful save clears the error
	if err := os.Remove(filepath.Join(dir, "classifications.json")); err != nil {
		t.Fatal(err)
	}
	tickLater(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"dur1.example": {{ID: "16143", Host: "dur1.example:8080"}},
	}})
	_, body = doReqAuth(t, tokenMux, http.MethodGet, "/swarm/v1/admin/intel-status", nil)
	st = IntelStatus{}
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatal(err)
	}
	if st.IntelError != "" {
		t.Fatalf("recovered persistence must clear the error: %s", body)
	}
	if rec := a2.classRecs[nodeID]; rec.ServerID != "16143" {
		t.Fatalf("post-repair pass must apply: %+v", rec)
	}
}

// TestNodeClassNI06OrphanRecordsSurfacedNotConflicting: a durable record
// without a live member (a host that crashed without a signed leave) is
// surfaced on intel-status and can NOT conflict-mark live members.
func TestNodeClassNI06OrphanRecordsSurfacedNotConflicting(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://orphan1.example:8080")
	tickNow(t, a2, &fakePlatform{responses: map[string][]PlatformServer{
		"orphan1.example": {{ID: "75239", Host: "orphan1.example:8080"}},
	}}, time.Now())
	// simulate a crashed member: durable record present, member gone
	a2.mu.Lock()
	delete(a2.members, nodeID)
	a2.mu.Unlock()
	// a LIVE member claiming the same Server ID must NOT be conflict-marked
	// by the orphan
	liveID, _ := enrollNodeAt(t, mux2, "https://orphan2.example:8080")
	a2.nodeIntelTickAt(context.Background(),
		&fakePlatform{responses: map[string][]PlatformServer{
			"orphan2.example": {{ID: "75239", Host: "orphan2.example:8080"}},
		}}, &fakeTLSProber{}, time.Now())
	if rec := a2.classRecs[liveID]; rec.State == ClsStateConflict {
		t.Fatalf("an orphan record must not conflict-mark a live member: %+v", rec)
	}
	// the orphan is surfaced on intel-status
	st := a2.IntelStatusSnapshot()
	found := false
	for _, o := range st.OrphanRecords {
		if strings.Contains(o, shortID(nodeID)) {
			found = true
		}
	}
	if !found {
		t.Fatalf("orphan record must be surfaced on intel-status: %+v", st)
	}
}

// TestNodeClassNI08PassStatsAndBudget: the engine measures its own pass
// cost (jobs, lookups, TLS probes) and a tiny pass budget bounds the work.
func TestNodeClassNI08PassStatsAndBudget(t *testing.T) {
	a2, mux2, _ := mustAPI(t, t.TempDir())
	nodeID, _ := enrollNodeAt(t, mux2, "https://stats1.example:8080")
	plat := &fakePlatform{responses: map[string][]PlatformServer{
		"stats1.example": {{ID: "75239", Host: "stats1.example:8080"}},
	}}
	tls := &fakeTLSProber{}
	a2.nodeIntelTickAt(context.Background(), plat, tls, time.Now())
	st := a2.IntelStatusSnapshot()
	if st.Pass.LastPassJobs != 1 || st.Pass.LastPassLookups != 1 || st.Pass.LastPassTLSProbes != 1 {
		t.Fatalf("pass stats must be measured: %+v", st.Pass)
	}
	if st.Pass.LastPassMillis < 0 || st.Pass.LastPassAt == 0 {
		t.Fatalf("pass timing must be recorded: %+v", st.Pass)
	}
	if st.Enabled {
		t.Fatal("test API server engine is not armed")
	}
	if plat.calls.Load() != 1 || tls.calls.Load() != 1 {
		t.Fatalf("request volumes must be bounded (1 lookup + 1 TLS probe): %d %d", plat.calls.Load(), tls.calls.Load())
	}
	// tiny budget: the pass is budget-capped and records the hit
	a2.SetIntelPassBudget(time.Nanosecond)
	a2.mu.Lock()
	a2.classRecs[nodeID].forceCheck = true
	a2.mu.Unlock()
	a2.nodeIntelTickAt(context.Background(), plat, tls, time.Now())
	st = a2.IntelStatusSnapshot()
	if !st.Pass.LastPassBudgetHit {
		t.Fatalf("tiny budget must cap the pass: %+v", st.Pass)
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
