package control

// F18 (V4 audit) acceptance tests — heartbeat replay protection and
// transactional persistence:
//
//   - a heartbeat at or below the durable per-member sequence high-water is
//     rejected EVEN with a fresh timestamp and re-signature (the 300s skew
//     bound alone never prevented replay);
//   - the high-water persists in members.json, so a replay is still
//     rejected after a controller restart;
//   - a failed durable write rolls the in-memory record back — the
//     endpoint is not moved, LastSeen is not refreshed, the sequence is
//     not consumed, and the same sequence is reusable once writability
//     returns.

import (
        "crypto/ed25519"
        "crypto/rand"
        "net/http"
        "os"
        "strings"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// hbReq builds a correctly signed heartbeat at the given sequence.
// hbAckReq builds a heartbeat that ACKS durable application of directive
// opID (F28) — the ack is signed like every other heartbeat field.
func hbAckReq(nodeID string, priv ed25519.PrivateKey, endpoint string, seq int64, at int64, opID int64) HeartbeatRequest {
        hb := hbReq(nodeID, priv, endpoint, seq, at)
        hb.AppliedOp = opID
        hb.Sig = ed25519.Sign(priv, []byte(hb.Binder()))
        return hb
}

func hbReq(nodeID string, priv ed25519.PrivateKey, endpoint string, seq int64, at int64) HeartbeatRequest {
        hb := HeartbeatRequest{
                NodeID:   nodeID,
                Endpoint: endpoint,
                Health:   "healthy",
                At:       at,
                Seq:      seq,
        }
        hb.Sig = ed25519.Sign(priv, []byte(hb.Binder()))
        return hb
}

// enrollNode enrolls a synthetic node and returns its id + key pair.
func enrollNode(t *testing.T, mux *http.ServeMux) (string, ed25519.PublicKey, ed25519.PrivateKey) {
        t.Helper()
        pub, priv, _ := ed25519.GenerateKey(rand.Reader)
        nodeID := string(swarm.IDFromKey(pub))
        nonce := challengeOf(t, mux, nodeID)
        if _, body := post(t, mux, "/swarm/v1/enroll", enrollReq(nodeID, pub, priv, "node", swarm.ToSVersion, nonce)); !strings.Contains(string(body), `"accepted":true`) {
                t.Fatalf("enroll: %s", body)
        }
        return nodeID, pub, priv
}

// TestHeartbeatReplayRejected: same-sequence replay and out-of-order
// regression are rejected; a fresh sequence is accepted.
func TestHeartbeatReplayRejected(t *testing.T) {
        _, mux, _ := newAPI(t)
        nodeID, _, priv := enrollNode(t, mux)

        // seq 5 accepted
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 5, time.Now().Unix())); !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("seq 5 rejected: %s", body)
        }

        // TRUE REPLAY: same sequence, FRESH timestamp + re-signature — passes
        // the 300s skew bound, must still be rejected (F18: skew alone does
        // not prevent replay).
        _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 5, time.Now().Unix()))
        if strings.Contains(string(body), `"ok":true`) {
                t.Fatal("replayed heartbeat sequence accepted")
        }
        if !strings.Contains(string(body), "sequence") {
                t.Fatalf("reason should name the sequence rule: %s", body)
        }

        // out-of-order regression (seq 4) also rejected
        _, body4 := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 4, time.Now().Unix()))
        if strings.Contains(string(body4), `"ok":true`) {
                t.Fatal("out-of-order heartbeat sequence accepted")
        }

        // fresh seq 6 accepted
        if _, body6 := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 6, time.Now().Unix())); !strings.Contains(string(body6), `"ok":true`) {
                t.Fatalf("seq 6 rejected: %s", body6)
        }
}

// TestHeartbeatHighWaterSurvivesControllerRestart: the accepted sequence
// high-water is durable — a replay is still rejected by a RESTARTED
// controller (same signer + state dir), and only a fresh sequence passes.
func TestHeartbeatHighWaterSurvivesControllerRestart(t *testing.T) {
        dir := t.TempDir()
        _, signer, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        nodeID, _, priv := enrollNode(t, mux)
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 7, time.Now().Unix())); !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("seq 7: %s", body)
        }

        // controller RESTART with the same signer + durable state dir
        api2, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux2 := api2.Mux(allowAll, "master")

        // replay of seq 7 (fresh At + signature) is still rejected
        _, body := post(t, mux2, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 7, time.Now().Unix()))
        if strings.Contains(string(body), `"ok":true`) {
                t.Fatal("replayed sequence accepted after controller restart — high-water not durable")
        }
        // a FRESH sequence is accepted by the restarted controller
        if _, body8 := post(t, mux2, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://h.example:8080", 8, time.Now().Unix())); !strings.Contains(string(body8), `"ok":true`) {
                t.Fatalf("seq 8 after restart: %s", body8)
        }
}

// TestHeartbeatPersistFailRollsBack: a heartbeat the controller cannot
// persist is NOT acknowledged and leaves NO misleading in-memory state —
// the endpoint is not moved, LastSeen is not refreshed, and the rejected
// sequence is reusable once writability returns.
func TestHeartbeatPersistFailRollsBack(t *testing.T) {
        dir := t.TempDir()
        _, signer, _ := ed25519.GenerateKey(rand.Reader)
        api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, dir)
        if err != nil {
                t.Fatal(err)
        }
        mux := api.Mux(allowAll, "master")
        nodeID, _, priv := enrollNode(t, mux)

        // a first successful heartbeat with the ORIGINAL endpoint
        if _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://orig.example:8080", 1, time.Now().Unix())); !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("hb1: %s", body)
        }
        members, _ := signedMembers(t, mux, "")
        if len(members) != 1 {
                t.Fatalf("member missing: %+v", members)
        }
        orig := members[0]

        // break durability (writes denied in the state dir), then send a
        // heartbeat that MOVES the endpoint
        // root bypasses directory permissions, so the injection does not
        // fail as designed under a root lab (e.g. the operator's VPS-0 lab);
        // skip honestly there instead of failing spuriously.
        if os.Geteuid() == 0 {
                t.Skip("durable-write failure injection requires a non-root user (chmod 0500 does not block root)")
        }
        if err := os.Chmod(dir, 0o500); err != nil {
                t.Skipf("cannot chmod state dir (running as root?): %v", err)
        }
        _, body := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://moved.example:8080", 2, time.Now().Unix()))
        os.Chmod(dir, 0o700)
        if strings.Contains(string(body), `"ok":true`) {
                t.Fatal("heartbeat acknowledged despite persistence failure")
        }
        if !strings.Contains(string(body), "persistence") {
                t.Fatalf("reason should mention persistence: %s", body)
        }

        // in-memory state ROLLED BACK: endpoint not moved, LastSeen not
        // refreshed (no misleading status, F18)
        members2, _ := signedMembers(t, mux, "")
        if len(members2) != 1 {
                t.Fatalf("member vanished: %+v", members2)
        }
        if members2[0].Endpoint != orig.Endpoint {
                t.Fatalf("endpoint moved in-memory despite failed persist: %s -> %s", orig.Endpoint, members2[0].Endpoint)
        }
        if !members2[0].LastSeen.Equal(orig.LastSeen) {
                t.Fatalf("LastSeen advanced in-memory despite failed persist: %v -> %v", orig.LastSeen, members2[0].LastSeen)
        }

        // the rejected sequence was NOT consumed: seq 2 succeeds once
        // writability returns (the high-water did not advance on failure)
        if _, body2 := post(t, mux, "/swarm/v1/heartbeat", hbReq(nodeID, priv, "https://orig.example:8080", 2, time.Now().Unix())); !strings.Contains(string(body2), `"ok":true`) {
                t.Fatalf("seq 2 rejected after rollback (high-water advanced anyway?): %s", body2)
        }
}
