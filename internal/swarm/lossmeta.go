package swarm

// lossmeta.go — V17 §5 loss-channel cross-worker METADATA coordination.
//
// The worker that terminates a session's PLOSS TCP connection is not
// necessarily the worker that terminates that session's UDP loss flows
// (per-flow ECMP hashing splits independent flows across workers). The
// client-visible loss figure is unaffected — it is computed from the RECV
// echoes each UDP flow's own worker answers directly (parent evidence
// F8a/F8b). The SERVER-side PLOSS aggregate, however, is only correct if
// the PLOSS-owning worker can see the peers' per-UUID accounting.
//
// This file implements exactly that, as METADATA ONLY (Constitution §7.4:
// "exchange only the minimal session metadata needed for coherence"):
//
//   - lossSessionsDigest: a SHA-256 over the canonical JSON of the loss
//     session reports, signed inside the heartbeat Binder — integrity
//     without bloating the canonical proof string.
//   - Agent.LossPeers(uuid): a short-TTL cached, node-key-signed query to
//     the controller's aggregation. The controller answers with the MERGED
//     stats of OTHER workers for that UUID (the caller merges its own
//     local stats itself — it is the authority for its own flows).
//
// Failure semantics: any error (controller outage, signature rejection,
// transport failure) returns ok=false; the caller degrades the PLOSS
// answer to local-only stats and records the fallback in its event
// stream. The measurement data plane NEVER depends on this channel.

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// lossQueryCacheTTL bounds how stale a peer-summary cache entry may be
// (PLOSS polls every ~500 ms; 1 s keeps the aggregate at most one poll
// behind while never flooding the controller).
const lossQueryCacheTTL = time.Second

// lossSessionsDigest is the canonical integrity digest over the loss
// session reports (deterministic: fixed struct field order marshals
// canonically; the slice is bounded).
func lossSessionsDigest(reps []LossSessionReport) string {
	if len(reps) == 0 {
		return "" // empty stays empty: older nodes remain wire-compatible
	}
	b, err := json.Marshal(reps)
	if err != nil {
		return "!" + err.Error() // never silently valid on marshal failure
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// LossQueryRequest is the node-key-signed query for the peer aggregate of
// one session UUID (same durable-sequence discipline as SyncRequest).
type LossQueryRequest struct {
	NodeID string `json:"node_id"`
	At     int64  `json:"at"`
	Seq    int64  `json:"seq"`
	UUID   string `json:"uuid"`
	Sig    []byte `json:"sig"` // over Binder()
}

// Binder is the canonical loss-query proof message.
func (q LossQueryRequest) Binder() string {
	return q.NodeID + "|" + fmtInt(q.At) + "|" + fmtInt(q.Seq) + "|" + q.UUID
}

// LossQueryResult is the controller's merged answer for OTHER workers.
type LossQueryResult struct {
	OK           bool   `json:"ok"`
	Reason       string `json:"reason,omitempty"`
	UUID         string `json:"uuid,omitempty"`
	Count        int64  `json:"count,omitempty"`
	Dupes        int64  `json:"dupes,omitempty"`
	MaxSeq       int64  `json:"max_seq,omitempty"`
	UploadBytes  int64  `json:"upload_bytes,omitempty"` // V20: merged PEER upload bytes for the UUID
	Contributors int    `json:"contributors,omitempty"` // peers that reported this UUID
}

type lossCacheEntry struct {
	at     time.Time
	result LossQueryResult
	ok     bool
}

// lossPeersCache guards the per-UUID TTL cache (bounded: entries are only
// created for PLOSS-active sessions; the GC is time-based on read).
var lossPeersMu sync.Mutex

// LossPeers returns the merged per-UUID loss stats reported by OTHER
// workers (ok=false when unavailable — the caller degrades to local-only).
// It is the RemoteLossLookup the daemon uses for PLOSS aggregation.
func (a *Agent) LossPeers(uuid string) (count, dupes, maxSeq int64, ok bool) {
	if uuid == "" {
		return 0, 0, 0, false
	}
	a.lossMu.Lock()
	if a.lossCache == nil {
		a.lossCache = map[string]lossCacheEntry{}
	}
	if e, hit := a.lossCache[uuid]; hit && time.Since(e.at) < lossQueryCacheTTL {
		a.lossMu.Unlock()
		if e.ok {
			return e.result.Count, e.result.Dupes, e.result.MaxSeq, true
		}
		return 0, 0, 0, false
	}
	a.lossMu.Unlock()

	res, err := a.lossQueryOnce(uuid)
	entry := lossCacheEntry{at: time.Now(), result: res, ok: err == nil && res.OK}
	a.lossMu.Lock()
	a.lossCache[uuid] = entry
	a.lossMu.Unlock()
	if entry.ok {
		return res.Count, res.Dupes, res.MaxSeq, true
	}
	return 0, 0, 0, false
}

// UploadBytesPeers returns the merged upload-byte total for the UUID as
// reported by OTHER workers (V20: UPLOAD_STATS {"b"} coherence behind a
// multi-worker fabric; the caller adds its own local registry itself).
// Same cache and failure semantics as LossPeers — metadata only.
func (a *Agent) UploadBytesPeers(uuid string) (int64, bool) {
	if uuid == "" {
		return 0, false
	}
	if _, _, _, ok := a.LossPeers(uuid); ok {
		a.lossMu.Lock()
		e, hit := a.lossCache[uuid]
		a.lossMu.Unlock()
		if hit && e.ok {
			return e.result.UploadBytes, true
		}
	}
	return 0, false
}

// lossQueryOnce performs one signed loss-aggregate query to the master.
func (a *Agent) lossQueryOnce(uuid string) (LossQueryResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	seq, err := a.nextSeq()
	if err != nil {
		return LossQueryResult{}, err
	}
	req := LossQueryRequest{
		NodeID: string(a.id.NodeID()),
		At:     time.Now().Unix(),
		Seq:    seq,
		UUID:   uuid,
	}
	req.Sig = ed25519.Sign(a.id.Priv, []byte(req.Binder()))
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := a.postJSON(ctx, client, a.master(), "/swarm/v1/loss", mustJSON(req))
	if err != nil {
		return LossQueryResult{}, err
	}
	var res LossQueryResult
	if err := json.Unmarshal(body, &res); err != nil {
		return LossQueryResult{}, err
	}
	if !res.OK {
		return res, fmt.Errorf("loss query rejected: %s", res.Reason)
	}
	return res, nil
}
