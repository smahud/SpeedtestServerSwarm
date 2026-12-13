package control

// lossmeta.go — V17 §5 controller-side loss-metadata aggregation.
//
// Workers report bounded per-session loss accounting snapshots inside
// their SIGNED heartbeats (digest covered by the Binder). The controller
// keeps a TTL-bounded, read-only index and answers node-key-signed
// aggregate queries so the worker terminating a session's PLOSS TCP
// connection can include the peers' per-UUID accounting in its answer.
//
// HARD BOUNDS (metadata discipline):
//   - the index is in-memory only, never persisted, never gossip-visible;
//   - total UUIDs are capped; per-heartbeat reports are capped;
//   - entries expire after lossIdxTTL (longer than the slowest heartbeat
//     cadence plus skew, shorter than a session);
//   - a digest mismatch or malformed report drops ONLY the metadata;
//   - the querying node's OWN report is excluded from its answer (the
//     querier is the authority over its own local stats).
//
// This channel is METADATA ONLY (Constitution §7.4): no measurement
// payload, no relay, and a controller outage degrades PLOSS answers to
// local-only stats — never the client-visible loss figure (which comes
// from per-flow RECV echoes answered directly by each flow's worker).

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

const (
	lossIdxTTL     = 180 * time.Second // seconds, compared as unix time
	lossIdxMaxUUID = 1024              // total tracked sessions
	lossIdxMaxRep  = 16                // reports accepted per heartbeat
)

// storeLossSessionsLocked verifies the digest of the reported loss
// sessions and merges them into the index (caller holds a.mu).
func (a *APIServer) storeLossSessionsLocked(nodeID string, reps []swarm.LossSessionReport, digest string) {
	now := time.Now().Unix()
	// expire stale entries first (cheap bounded sweep on every heartbeat)
	for uuid, at := range a.lossAt {
		if now-at > int64(lossIdxTTL/time.Second) {
			delete(a.lossAt, uuid)
			delete(a.lossIdx, uuid)
		}
	}
	if len(reps) == 0 {
		// a worker with nothing to report still clears its own prior
		// contributions (its sessions ended)
		for uuid, perNode := range a.lossIdx {
			delete(perNode, nodeID)
			if len(perNode) == 0 {
				delete(a.lossIdx, uuid)
				delete(a.lossAt, uuid)
			}
		}
		return
	}
	if digest == "" {
		return // unsigned payload: drop (fail-visible via event below)
	}
	b, err := json.Marshal(reps)
	if err != nil {
		return
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != digest {
		// integrity failure: drop the metadata only; the heartbeat itself
		// was already signature-verified as a whole.
		a.appendAuditLocked("loss_meta_dropped", nodeID, "digest mismatch", 0)
		return
	}
	if len(reps) > lossIdxMaxRep {
		reps = reps[:lossIdxMaxRep]
	}
	for _, r := range reps {
		if r.UUID == "" || len(r.UUID) > 64 {
			continue
		}
		if a.lossIdx == nil {
			a.lossIdx = map[string]map[string]swarm.LossSessionReport{}
			a.lossAt = map[string]int64{}
		}
		if _, ok := a.lossIdx[r.UUID]; !ok {
			if len(a.lossIdx) >= lossIdxMaxUUID {
				// bounded: refuse new sessions beyond the cap
				continue
			}
			a.lossIdx[r.UUID] = map[string]swarm.LossSessionReport{}
		}
		a.lossIdx[r.UUID][nodeID] = r
		a.lossAt[r.UUID] = now
	}
}

// handleLossQuery answers a node-key-signed aggregate query for one
// session UUID with the MERGED stats of OTHER workers (the querier's own
// contribution is excluded — it merges its local stats itself).
func (a *APIServer) handleLossQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var q swarm.LossQueryRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&q); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	for _, f := range []string{q.NodeID, q.UUID} {
		if f == "" || len(f) > 64 || containsPipe(f) {
			jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "invalid field"})
			return
		}
	}
	skew := time.Now().Unix() - q.At
	if skew < 0 {
		skew = -skew
	}
	if skew > 300 {
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "clock skew too large"})
		return
	}
	a.mu.Lock()
	cur, ok := a.members[q.NodeID]
	if !ok || len(cur.PubKey) == 0 {
		a.mu.Unlock()
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "not enrolled"})
		return
	}
	if cur.Health == "revoked" {
		a.mu.Unlock()
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "node is revoked"})
		return
	}
	if !ed25519.Verify(ed25519.PublicKey(cur.PubKey), []byte(q.Binder()), q.Sig) {
		a.mu.Unlock()
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "signature invalid"})
		return
	}
	// sequence guards (two cheap checks, no registry write on this
	// read-only path):
	//   1) q.Seq must exceed the DURABLE heartbeat high-water — the agent
	//      draws heartbeat/sync/loss sequences from one durable space, so
	//      a seq at or below the accepted heartbeat high-water is a
	//      replay or reuse;
	//   2) q.Seq must strictly increase within this controller process
	//      (in-memory last-seen per node — advisory read path; a restart
	//      clears it, which is safe: the answer is idempotent).
	if q.Seq <= a.hbHigh[q.NodeID] {
		a.mu.Unlock()
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "stale or replayed sequence"})
		return
	}
	if q.Seq <= a.lossQSeq[q.NodeID] {
		a.mu.Unlock()
		jsonResp(w, swarm.LossQueryResult{OK: false, Reason: "stale or replayed loss query"})
		return
	}
	if a.lossQSeq == nil {
		a.lossQSeq = map[string]int64{}
	}
	a.lossQSeq[q.NodeID] = q.Seq
	perNode, tracked := a.lossIdx[q.UUID]
	res := swarm.LossQueryResult{OK: true, UUID: q.UUID}
	if tracked {
		for nodeID, rep := range perNode {
			if nodeID == q.NodeID {
				continue // the querier's own contribution stays local
			}
			res.Count += rep.Count
			res.Dupes += rep.Dupes
			res.UploadBytes += rep.UploadBytes
			if rep.MaxSeq > res.MaxSeq {
				res.MaxSeq = rep.MaxSeq
			}
			res.Contributors++
		}
	}
	a.mu.Unlock()
	jsonResp(w, res)
}

// containsPipe reports whether the field contains the Binder separator.
func containsPipe(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '|' {
			return true
		}
	}
	return false
}
