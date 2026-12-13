package control

// lossmeta_test.go — V17 §5 controller-side loss-metadata channel tests:
//   - heartbeat loss sessions are stored when the digest verifies;
//   - a digest mismatch drops ONLY the metadata (membership unaffected);
//   - the loss query answers the merged stats of OTHER workers and
//     excludes the querier's own contribution;
//   - unsigned/unenrolled/revoked queries are refused.

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func hbReqLoss(nodeID string, priv ed25519.PrivateKey, endpoint string, seq int64, at int64, reps []swarm.LossSessionReport) HeartbeatRequest {
	hb := HeartbeatRequest{
		NodeID:   nodeID,
		Endpoint: endpoint,
		Health:   "healthy",
		At:       at,
		Seq:      seq,
	}
	if reps != nil {
		hb.LossSessions = reps
		hb.LossDigest = swarmDigestForTest(reps)
	}
	hb.Sig = ed25519.Sign(priv, []byte(hb.Binder()))
	return hb
}

func swarmDigestForTest(reps []swarm.LossSessionReport) string {
	// same canonicalization as swarm.lossSessionsDigest
	b, err := json.Marshal(reps)
	if err != nil {
		return "!err"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestLossMetadataStoredAndQueried(t *testing.T) {
	_, mux, _ := newAPI(t)
	holderID, _, holderPriv := enrollNode(t, mux) // the PLOSS holder
	peerID, _, peerPriv := enrollNode(t, mux)     // the worker holding the UDP flows
	otherID, _, otherPriv := enrollNode(t, mux)   // an unrelated worker

	uuid := "12345678-1111-2222-3333-444444444444"
	now := time.Now().Unix()
	// peer reports 40 datagrams for the session
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReqLoss(peerID, peerPriv, "https://h.example:8080", 5, now,
		[]swarm.LossSessionReport{{UUID: uuid, IP: "10.99.0.2", Count: 40, Dupes: 2, MaxSeq: 44, Armed: true, Last: now}})); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("peer heartbeat: %s", body)
	}
	// unrelated worker reports a different session
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReqLoss(otherID, otherPriv, "https://h.example:8080", 5, now,
		[]swarm.LossSessionReport{{UUID: "99999999-1111-2222-3333-444444444444", IP: "10.99.0.9", Count: 9, MaxSeq: 9, Last: now}})); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("other heartbeat: %s", body)
	}
	// holder reports its own 10 (its own contribution must be EXCLUDED from its answer)
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReqLoss(holderID, holderPriv, "https://h.example:8080", 5, now,
		[]swarm.LossSessionReport{{UUID: uuid, IP: "10.99.0.2", Count: 10, MaxSeq: 10, Armed: true, Last: now}})); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("holder heartbeat: %s", body)
	}

	// the holder queries the aggregate
	q := swarm.LossQueryRequest{NodeID: holderID, At: time.Now().Unix(), Seq: 6, UUID: uuid}
	q.Sig = ed25519.Sign(holderPriv, []byte(q.Binder()))
	_, body := post(t, mux, "/swarm/v1/loss", q)
	if !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("loss query: %s", body)
	}
	var res swarm.LossQueryResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatal(err)
	}
	if res.Count != 40 || res.Dupes != 2 || res.MaxSeq != 44 || res.Contributors != 1 {
		t.Fatalf("merged peer stats wrong: %+v (expected count 40 dupes 2 maxseq 44 contributors 1)", res)
	}
}

func TestLossMetadataDigestMismatchDropsMetadataOnly(t *testing.T) {
	_, mux, _ := newAPI(t)
	nodeID, _, priv := enrollNode(t, mux)
	now := time.Now().Unix()
	hb := hbReqLoss(nodeID, priv, "https://h.example:8080", 5, now,
		[]swarm.LossSessionReport{{UUID: "12345678-1111-2222-3333-444444444444", Count: 40, MaxSeq: 44, Last: now}})
	// tamper: report says 40, digest was computed over the untampered array
	hb.LossSessions[0].Count = 400
	if _, body := post(t, mux, "/swarm/v1/heartbeat", hb); !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("membership must still be accepted: %s", body)
	}
	// but the metadata must be GONE
	q := swarm.LossQueryRequest{NodeID: nodeID, At: time.Now().Unix(), Seq: 6, UUID: "12345678-1111-2222-3333-444444444444"}
	q.Sig = ed25519.Sign(priv, []byte(q.Binder()))
	_, body := post(t, mux, "/swarm/v1/loss", q)
	var res swarm.LossQueryResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatal(err)
	}
	if res.Count != 0 {
		t.Fatalf("tampered metadata must be dropped, got %+v", res)
	}
}

func TestLossQueryRefusedForUnenrolled(t *testing.T) {
	_, mux, _ := newAPI(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	q := swarm.LossQueryRequest{NodeID: string(swarm.IDFromKey(pub)), At: time.Now().Unix(), Seq: 1, UUID: "x"}
	q.Sig = ed25519.Sign(priv, []byte(q.Binder()))
	_, body := post(t, mux, "/swarm/v1/loss", q)
	if !strings.Contains(string(body), "not enrolled") {
		t.Fatalf("expected not-enrolled refusal, got %s", body)
	}
}

func TestLossQuerySequenceReplayRefused(t *testing.T) {
	_, mux, _ := newAPI(t)
	nodeID, _, priv := enrollNode(t, mux)
	// burn sequence 1 via a heartbeat
	post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 1, time.Now().Unix()))
	// a loss query reusing the consumed sequence must be refused (the loss
	// channel shares the node's durable sequence space)
	q := swarm.LossQueryRequest{NodeID: nodeID, At: time.Now().Unix(), Seq: 1, UUID: "12345678-1111-2222-3333-444444444444"}
	q.Sig = ed25519.Sign(priv, []byte(q.Binder()))
	_, body := post(t, mux, "/swarm/v1/loss", q)
	if strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("replayed loss query accepted: %s", body)
	}
}
