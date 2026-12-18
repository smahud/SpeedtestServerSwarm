package swarm

// peerloss_test.go — V27 continuation regression tests for the signed P2P
// peer-loss channel (F04/C1):
//
//   - HandlePeerLoss answers a verified peer query with THIS node's live
//     summary and rejects bad signatures, replays and unknown nodes;
//   - PeerCensus merges the peers' signed answers and reports completeness
//     (a dead peer keeps the census incomplete — the guard must fail open);
//   - lossQueryOnce falls back to the P2P round when the controller is
//     unreachable (the C1 coherence fix: UPLOAD_STATS {"b"} no longer
//     collapses to local-only during a controller outage).

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// peerLossTestAgent builds a same-package test agent (no loops running).
func peerLossTestAgent(t *testing.T) *Agent {
	t.Helper()
	signer, _, _ := ed25519.GenerateKey(rand.Reader)
	ag, err := NewAgent(AgentConfig{
		MasterAPI:        "http://127.0.0.1:1", // nothing listens: controller DOWN
		Role:             "node",
		Endpoint:         "https://peerloss-test.example:8080",
		Version:          "peerloss-test",
		StateDir:         t.TempDir(),
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         signer,
		NodeName:         "peerloss-test",
		NetworkIDConsent: "net-peerloss-test",
		RequireConsent:   func() error { return nil },
		NativeSessionSummary: func(uuid string) SessionSummary {
			return SessionSummary{UUID: uuid, Count: 7, Dupes: 1, MaxSeq: 5,
				UploadBytes: 1234, DownloadBytes: 5678}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return ag
}

// registerPeer upserts a member record for the given key into ag's registry.
func registerPeer(ag *Agent, pub ed25519.PublicKey, endpoint string) NodeID {
	id := IDFromKey(pub)
	ag.reg.Upsert(Member{
		ID: id, Endpoint: endpoint, Role: "node", PubKey: pub,
		Epoch: time.Now().UnixNano(), LastSeen: time.Now(), Health: "healthy",
	})
	return id
}

// signedPeerAnswer builds a correctly signed PeerLossAnswer.
func signedPeerAnswer(priv ed25519.PrivateKey, nodeID NodeID, uuid string, ul, dl int64, announced bool) PeerLossAnswer {
	ans := PeerLossAnswer{
		NodeID: string(nodeID), UUID: uuid, At: time.Now().Unix(),
		UploadBytes: ul, DownloadBytes: dl, Announced: announced,
	}
	ans.Sig = ed25519.Sign(priv, []byte(ans.Binder()))
	return ans
}

func TestHandlePeerLossVerifiesAndAnswers(t *testing.T) {
	ag := peerLossTestAgent(t)

	qpub, qpriv, _ := ed25519.GenerateKey(rand.Reader)
	qid := registerPeer(ag, qpub, "https://querier.example:8080")

	var seq atomic.Int64
	seq.Store(time.Now().UnixNano())
	mkReq := func() []byte {
		q := PeerLossRequest{
			NodeID: string(qid), At: time.Now().Unix(), Seq: seq.Add(1),
			UUID: "11111111-2222-3333-4444-555555555555",
		}
		q.Sig = ed25519.Sign(qpriv, []byte(q.Binder()))
		return mustJSON(q)
	}

	ans, err := ag.HandlePeerLoss(mkReq())
	if err != nil {
		t.Fatalf("valid query rejected: %v", err)
	}
	if ans.NodeID != string(ag.id.NodeID()) || ans.UUID != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("answer identity wrong: %+v", ans)
	}
	if ans.Count != 7 || ans.Dupes != 1 || ans.MaxSeq != 5 || ans.UploadBytes != 1234 || ans.DownloadBytes != 5678 {
		t.Fatalf("local summary not carried: %+v", ans)
	}
	if ans.Announced {
		t.Fatal("no route lease applied — Announced must be false")
	}
	// the answer's own signature must verify against the agent's key
	selfPub, _ := ag.id.Priv.Public().(ed25519.PublicKey)
	if !ed25519.Verify(selfPub, []byte(ans.Binder()), ans.Sig) {
		t.Fatal("answer signature invalid")
	}

	// unknown querier
	badPub, badPriv, _ := ed25519.GenerateKey(rand.Reader)
	bq := PeerLossRequest{NodeID: string(IDFromKey(badPub)), At: time.Now().Unix(), Seq: 2,
		UUID: "11111111-2222-3333-4444-555555555555"}
	bq.Sig = ed25519.Sign(badPriv, []byte(bq.Binder()))
	if _, err := ag.HandlePeerLoss(mustJSON(bq)); err == nil {
		t.Fatal("query from an unenrolled node must be rejected")
	}

	// tampered signature
	tq := PeerLossRequest{NodeID: string(qid), At: time.Now().Unix(), Seq: time.Now().UnixNano(),
		UUID: "11111111-2222-3333-4444-555555555555"}
	tq.Sig = []byte("garbage")
	if _, err := ag.HandlePeerLoss(mustJSON(tq)); err == nil {
		t.Fatal("bad signature must be rejected")
	}

	// replay: the SAME request a second time must fail the seq monotonicity
	body := mkReq()
	if _, err := ag.HandlePeerLoss(body); err != nil {
		t.Fatalf("fresh request must pass: %v", err)
	}
	if _, err := ag.HandlePeerLoss(body); err == nil {
		t.Fatal("replayed sequence must be rejected")
	}
}

func TestPeerCensusMergesSignedAnswers(t *testing.T) {
	ag := peerLossTestAgent(t)
	uuid := "11111111-2222-3333-4444-555555555555"

	p1pub, p1priv, _ := ed25519.GenerateKey(rand.Reader)
	p2pub, p2priv, _ := ed25519.GenerateKey(rand.Reader)
	// a DEAD peer (never answers) — the fabric withdrew its nexthop
	p3pub, _, _ := ed25519.GenerateKey(rand.Reader)

	peerSrv := func(ans PeerLossAnswer) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/swarm/v1/peerloss" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(ans)
		}))
	}
	s1 := peerSrv(signedPeerAnswer(p1priv, IDFromKey(p1pub), uuid, 1000, 2000, true))
	defer s1.Close()
	s2 := peerSrv(signedPeerAnswer(p2priv, IDFromKey(p2pub), uuid, 40, 80, false))
	defer s2.Close()

	registerPeer(ag, p1pub, s1.URL)
	registerPeer(ag, p2pub, s2.URL)
	registerPeer(ag, p3pub, "http://127.0.0.1:1") // dead: registered but withdrawn from the fabric

	// the FABRIC state view: the dead peer's nexthop is WITHDRAWN (it is
	// absent from the active set); a controller+node member is never a
	// candidate (its ports carry the controller API, not the node mux).
	fabric := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/state" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"vip": "198.51.100.100",
			"workers": map[string]any{
				string(IDFromKey(p1pub)): map[string]any{},
				string(IDFromKey(p2pub)): map[string]any{},
				// p3 (dead) deliberately absent — withdrawn
			},
		})
	}))
	defer fabric.Close()
	ag.cfg.RouteAnnouncer = fabric.URL + "/announce"

	cen, ok := ag.PeerCensus("", uuid)
	if !ok {
		t.Fatal("census with live peers must be ok")
	}
	if !cen.Complete || cen.Peers != 2 {
		t.Fatalf("census incomplete over the fabric-active set: %+v", cen)
	}
	if cen.Announced != 1 {
		t.Fatalf("announced count wrong: %+v", cen)
	}
	if cen.UL != 1040 || cen.DL != 2080 {
		t.Fatalf("merged shares wrong: %+v", cen)
	}

	// F1-class outage (green-run 50179881582 lesson): one ACTIVE peer dies
	// WITHOUT a fabric withdrawal refresh yet — the census must be
	// INCOMPLETE (fail-open), never a guess.
	s2.Close()
	cen, ok = ag.PeerCensus("", uuid)
	if !ok {
		t.Fatal("census must still be ok=true (active candidates exist)")
	}
	if cen.Complete {
		t.Fatal("a dead ACTIVE peer must keep the census incomplete — the guard must fail open")
	}
	if cen.Peers != 1 || cen.Announced != 1 {
		t.Fatalf("partial answers wrong: %+v", cen)
	}

	// no announcer configured: the guard fails open (never guesses).
	ag.cfg.RouteAnnouncer = ""
	if _, ok := ag.PeerCensus("", uuid); ok {
		t.Fatal("no fabric state available must fail the census open")
	}
}

func TestLossQueryFallsBackToPeersWhenControllerDown(t *testing.T) {
	ag := peerLossTestAgent(t) // master: 127.0.0.1:1 — nothing listens
	uuid := "11111111-2222-3333-4444-555555555555"

	p1pub, p1priv, _ := ed25519.GenerateKey(rand.Reader)
	p2pub, p2priv, _ := ed25519.GenerateKey(rand.Reader)
	s1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swarm/v1/peerloss" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		a := signedPeerAnswer(p1priv, IDFromKey(p1pub), uuid, 1000, 0, false)
		a.Count, a.Dupes, a.MaxSeq = 7, 1, 5
		a.Sig = ed25519.Sign(p1priv, []byte(a.Binder()))
		_ = json.NewEncoder(w).Encode(a)
	}))
	defer s1.Close()
	s2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swarm/v1/peerloss" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		a := signedPeerAnswer(p2priv, IDFromKey(p2pub), uuid, 2000, 0, false)
		a.Count, a.Dupes, a.MaxSeq = 7, 1, 5
		a.Sig = ed25519.Sign(p2priv, []byte(a.Binder()))
		_ = json.NewEncoder(w).Encode(a)
	}))
	defer s2.Close()
	registerPeer(ag, p1pub, s1.URL)
	registerPeer(ag, p2pub, s2.URL)

	res, err := ag.lossQueryOnce(uuid)
	if err != nil {
		t.Fatalf("P2P fallback failed under a controller outage: %v", err)
	}
	if !res.OK || res.Contributors != 2 {
		t.Fatalf("fallback result wrong: %+v", res)
	}
	if res.UploadBytes != 3000 {
		t.Fatalf("merged upload bytes wrong: %+v (want w1+w2 = 3000)", res)
	}
	if res.Count != 14 || res.Dupes != 2 || res.MaxSeq != 5 {
		t.Fatalf("merged loss stats wrong: %+v", res)
	}

	// no peers at all: honest local-only degradation (error), never a
	// fabricated aggregate.
	ag2 := peerLossTestAgent(t)
	if _, err := ag2.lossQueryOnce(uuid); err == nil {
		t.Fatal("controller AND peers unavailable must stay an error (local-only degradation)")
	}
}

// V27 (run 50222525139): a COMPLETE P2P round is PREFERRED over the
// controller's heartbeat-borne aggregate. The controller view rides peer
// heartbeats (the lab pins 2 s) — at multi-Gbit/s rates that staleness
// alone breached the attribution ceiling on a healthy stream (D1 a3:
// 118.8% done-only), while the controller-outage phase (C1) — served by
// the P2P path — reconciled at 102.5%. The P2P answers read the peers'
// LIVE registries.
func TestLossQueryPrefersCompleteP2PFreshView(t *testing.T) {
	var hits atomic.Int64
	master := lossTestServer(t, &hits, 0, http.StatusOK,
		`{"ok":true,"uuid":"uuid-pref","count":7,"dupes":1,"max_seq":5,"upload_bytes":42,"contributors":1}`)
	ag := lossAsyncAgent(t, master.URL)

	p1pub, p1priv, _ := ed25519.GenerateKey(rand.Reader)
	p2pub, p2priv, _ := ed25519.GenerateKey(rand.Reader)
	uuid := "33333333-4444-5555-6666-777777777777"
	s1 := peerLossPeerServer(t, p1priv, IDFromKey(p1pub), uuid, 1000, 7)
	s2 := peerLossPeerServer(t, p2priv, IDFromKey(p2pub), uuid, 2000, 7)
	registerPeer(ag, p1pub, s1.URL)
	registerPeer(ag, p2pub, s2.URL)

	res, err := ag.lossQueryOnce(uuid)
	if err != nil {
		t.Fatalf("complete P2P round must succeed: %v", err)
	}
	if !res.OK || res.UploadBytes != 3000 || res.Contributors != 2 || res.Count != 14 {
		t.Fatalf("the fresh complete P2P view must win: %+v", res)
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("the stale controller aggregate was queried (%d hits) although a complete P2P round was available", n)
	}
}

// A PARTIAL P2P round (a candidate silent) is an under-counted view: the
// controller's complete (stale) aggregate is preferred over it, and only
// a controller outage serves the partial answers.
func TestLossQueryPartialP2PFallsBackToController(t *testing.T) {
	var hits atomic.Int64
	master := lossTestServer(t, &hits, 0, http.StatusOK,
		`{"ok":true,"uuid":"uuid-part","count":3,"dupes":0,"max_seq":2,"upload_bytes":777,"contributors":1}`)
	ag := lossAsyncAgent(t, master.URL)

	p1pub, p1priv, _ := ed25519.GenerateKey(rand.Reader)
	p2pub, _, _ := ed25519.GenerateKey(rand.Reader)
	uuid := "44444444-5555-6666-7777-888888888888"
	s1 := peerLossPeerServer(t, p1priv, IDFromKey(p1pub), uuid, 1000, 7)
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound) // the second candidate never answers
	}))
	t.Cleanup(dead.Close)
	registerPeer(ag, p1pub, s1.URL)
	registerPeer(ag, p2pub, dead.URL)

	res, err := ag.lossQueryOnce(uuid)
	if err != nil {
		t.Fatalf("controller fallback must succeed: %v", err)
	}
	if !res.OK || res.UploadBytes != 777 {
		t.Fatalf("the complete controller view must beat the partial P2P round: %+v", res)
	}
	if hits.Load() == 0 {
		t.Fatal("the controller must have been consulted for the partial round")
	}
}

// peerLossPeerServer answers one signed /swarm/v1/peerloss query for the
// uuid with the given live upload bytes (the fresh-registry stand-in).
func peerLossPeerServer(t *testing.T, priv ed25519.PrivateKey, nodeID NodeID, uuid string, ul int64, count int64) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swarm/v1/peerloss" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		a := signedPeerAnswer(priv, nodeID, uuid, ul, 0, false)
		a.Count = count
		a.Sig = ed25519.Sign(priv, []byte(a.Binder()))
		_ = json.NewEncoder(w).Encode(a)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// V27 (run 50227145644): a SILENT candidate that the fabric WITHDREW is
// effectively-complete — a dead worker lingers in the registry's healthy
// list until membership propagation catches up, and its silence must not
// demote the post-outage {b} merge to the stale controller aggregate (F1
// a1: a live 14.2 s stream, last {b} 489 MB behind the fleet, 117.6%).
func TestLossQuerySilentWithdrawnPeerStillFresh(t *testing.T) {
	var hits atomic.Int64
	master := lossTestServer(t, &hits, 0, http.StatusOK,
		`{"ok":true,"uuid":"uuid-wd","count":9,"dupes":0,"max_seq":4,"upload_bytes":42,"contributors":1}`)
	ag := lossAsyncAgent(t, master.URL)

	p1pub, p1priv, _ := ed25519.GenerateKey(rand.Reader)
	deadPub, _, _ := ed25519.GenerateKey(rand.Reader)
	uuid := "55555555-6666-7777-8888-999999999999"
	live := peerLossPeerServer(t, p1priv, IDFromKey(p1pub), uuid, 2500, 5)
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound) // the withdrawn worker never answers
	}))
	t.Cleanup(silent.Close)
	liveID := registerPeer(ag, p1pub, live.URL)
	registerPeer(ag, deadPub, silent.URL)

	// the fabric's active set contains ONLY the live peer (the dead one is withdrawn)
	fabric := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/state" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"vip": "198.51.100.100",
			"workers": map[string]any{
				string(liveID): map[string]any{}, // active; the dead peer is NOT in the set
			},
		})
	}))
	t.Cleanup(fabric.Close)
	ag.cfg.RouteAnnouncer = fabric.URL + "/announce"

	res, err := ag.lossQueryOnce(uuid)
	if err != nil {
		t.Fatalf("effectively-complete round must succeed: %v", err)
	}
	if !res.OK || res.UploadBytes != 2500 || res.Contributors != 1 {
		t.Fatalf("the fresh P2P view must win over the stale controller: %+v", res)
	}
	if hits.Load() != 0 {
		t.Fatalf("controller consulted (%d hits) despite an effectively-complete round", hits.Load())
	}
}
