package swarm

// lossmeta.go — V17 §5 loss-channel cross-worker METADATA coordination,
// reworked in V23 §3.3 to a fully ASYNCHRONOUS refresh model.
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
//   - Agent.LossPeers(uuid): serves the last controller aggregate from a
//     per-UUID cache and schedules ONE background refresh when the cached
//     value is no longer fresh. It NEVER performs a synchronous remote
//     lookup on the measurement hot path (V23 §3.3: the TCP UPLOAD_STATS /
//     PLOSS / UDP-loss handlers call this on every tick and must never
//     block on controller I/O). Freshness/staleness rules:
//
//       * < lossQueryCacheTTL since the last success — serve ok=true.
//       * fresh-expires .. lossQueryStaleTTL — serve the stale ok=true value
//         AND kick one single-flight background refresh (safe staleness:
//         the peer summaries themselves reach the controller as heartbeat
//         metadata, so a few extra seconds are inside the design envelope).
//       * beyond the stale window, or no value yet, or the last refresh
//         failed — serve ok=false; the caller degrades the PLOSS/UPLOAD_STATS
//         answer to local-only stats and records the fallback in its event
//         stream. A controller outage therefore SLOWS nothing: the session
//         keeps its exact single-node semantics.
//
// Failure semantics: any error (controller outage, signature rejection,
// transport failure) leaves ok=false semantics to the caller and applies a
// per-UUID failure backoff so a dead controller is never hammered by the
// per-poll handlers. The measurement data plane NEVER depends on this
// channel; the background refresh runs on its own goroutines under a
// global in-flight bound.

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

// lossQueryCacheTTL bounds how fresh a successful aggregate must be before
// a background refresh is kicked (PLOSS polls every ~500 ms; 1 s keeps the
// aggregate at most one poll behind while never flooding the controller).
const lossQueryCacheTTL = time.Second

// lossQueryStaleTTL bounds how long the last SUCCESSFUL aggregate may still
// be served while its single-flight refresh is in flight (V23 §3.3 "safe
// stale-value handling" + "bounded cache lifetime").
const lossQueryStaleTTL = 30 * time.Second

// lossQueryFailBackoff bounds retry attempts after a FAILED refresh
// (controller outage): at most one background attempt per UUID per window
// — a dead controller is never hammered by per-poll handlers.
const lossQueryFailBackoff = 15 * time.Second

// lossQueryMaxInFlight bounds concurrent background refreshes for the whole
// agent (per-UUID single-flight above, global bound here — V23 §3.3
// "bounded concurrency").
const lossQueryMaxInFlight = 8

// lossCacheMax bounds the per-UUID cache map (idle entries pruned on access;
// active sessions are bounded by the server's own session registries).
const lossCacheMax = 4096

// lossRefreshSem is the PROCESS-WIDE bound on concurrent background
// refreshes (one agent per daemon process shares it; test agents share it
// too — the cap is global by design, V23 §3.3 "bounded concurrency").
var lossRefreshSem struct {
	sync.Once
	ch chan struct{}
}

func lossRefreshSlots() chan struct{} {
	lossRefreshSem.Do(func() { lossRefreshSem.ch = make(chan struct{}, lossQueryMaxInFlight) })
	return lossRefreshSem.ch
}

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
	at         time.Time // last refresh attempt COMPLETION (success or failure)
	ok         bool      // the last refresh SUCCEEDED and result is servable
	lastOK     time.Time // last successful refresh (zero = never)
	result     LossQueryResult
	refreshing bool // single-flight flag: a background refresh is running
}

// LossPeers returns the merged per-UUID loss stats reported by OTHER
// workers (ok=false when unavailable — the caller degrades to local-only).
// It is the RemoteLossLookup the daemon uses for PLOSS aggregation.
//
// V23 §3.3: this call NEVER performs synchronous remote I/O. It serves the
// cached aggregate (fresh window, then a bounded stale window while the
// single-flight background refresh runs) and otherwise returns local-only.
func (a *Agent) LossPeers(uuid string) (count, dupes, maxSeq int64, ok bool) {
	if uuid == "" {
		return 0, 0, 0, false
	}
	a.lossMu.Lock()
	if a.lossCache == nil {
		a.lossCache = map[string]lossCacheEntry{}
	}
	e, hit := a.lossCache[uuid]
	if hit && e.ok {
		if age := time.Since(e.lastOK); age < lossQueryStaleTTL {
			fresh := age < lossQueryCacheTTL
			a.lossPruneLocked()
			a.lossMu.Unlock()
			if !fresh {
				a.lossKick(uuid) // background single-flight refresh (never blocks)
			}
			return e.result.Count, e.result.Dupes, e.result.MaxSeq, true
		}
	}
	a.lossPruneLocked()
	a.lossMu.Unlock()
	a.lossKick(uuid)
	return 0, 0, 0, false
}

// lossKick schedules ONE asynchronous background refresh for uuid (per-UUID
// single-flight, global in-flight bound, failure backoff). It NEVER blocks
// the caller — the remote query runs on its own goroutine, off the
// measurement handlers entirely (V23 §3.3).
func (a *Agent) lossKick(uuid string) {
	a.lossMu.Lock()
	if a.lossCache == nil {
		a.lossCache = map[string]lossCacheEntry{}
	}
	e := a.lossCache[uuid]
	if e.refreshing {
		a.lossMu.Unlock()
		return
	}
	// failure backoff: the last attempt FAILED (completed after the last
	// success) — do not retry inside the backoff window.
	if !e.at.IsZero() && e.at.After(e.lastOK) && time.Since(e.at) < lossQueryFailBackoff {
		a.lossMu.Unlock()
		return
	}
	e.refreshing = true
	sem := lossRefreshSlots()
	a.lossCache[uuid] = e
	a.lossMu.Unlock()

	select {
	case sem <- struct{}{}:
	default:
		// global bound reached: drop this refresh; the next poll retries
		a.lossMu.Lock()
		e2 := a.lossCache[uuid]
		e2.refreshing = false
		a.lossCache[uuid] = e2
		a.lossMu.Unlock()
		return
	}
	go func() {
		defer func() { <-sem }()
		res, err := a.lossQueryOnce(uuid)
		a.lossMu.Lock()
		e3 := a.lossCache[uuid]
		e3.refreshing = false
		e3.at = time.Now()
		if err == nil && res.OK {
			e3.result = res
			e3.ok = true
			e3.lastOK = time.Now()
		}
		a.lossCache[uuid] = e3
		a.lossMu.Unlock()
	}()
}

// lossPruneLocked keeps the per-UUID cache bounded: beyond lossCacheMax,
// idle entries (no refresh in flight, last success older than the stale
// window — including never-ok entries) are removed. Caller holds lossMu.
func (a *Agent) lossPruneLocked() {
	if len(a.lossCache) <= lossCacheMax {
		return
	}
	cutoff := time.Now().Add(-lossQueryStaleTTL)
	for k, e := range a.lossCache {
		if !e.refreshing && e.lastOK.Before(cutoff) {
			delete(a.lossCache, k)
		}
	}
}

// UploadBytesPeers returns the merged upload-byte total for the UUID as
// reported by OTHER workers (V20: UPLOAD_STATS {"b"} coherence behind a
// multi-worker fabric; the caller adds its own local registry itself).
// Same async cache and failure semantics as LossPeers — metadata only;
// never a synchronous remote lookup on the UPLOAD_STATS hot path (V23 §3.3).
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

// MergeUploadBytesIntoReports merges per-UUID upload byte totals into the
// bounded session-report list (F07 fix, audit 2026-12-16): a report ALREADY
// in the list is ALWAYS updated regardless of map iteration order; only NEW
// upload-only entries respect the bound. The previous `break` on len>=limit
// skipped remaining map entries, so whether an existing session got its
// UploadBytes update depended on Go's randomized map order.
func MergeUploadBytesIntoReports(reports []LossSessionReport, uploads map[string]int64, limit int) []LossSessionReport {
	if limit <= 0 {
		limit = 16
	}
	seen := make(map[string]int, len(reports))
	for i := range reports {
		seen[reports[i].UUID] = i
	}
	out := reports
	for uuid, n := range uploads {
		if i, ok := seen[uuid]; ok {
			out[i].UploadBytes = n
			continue
		}
		if len(out) >= limit {
			continue // bound applies to NEW upload-only entries only
		}
		out = append(out, LossSessionReport{UUID: uuid, Last: time.Now().Unix(), UploadBytes: n})
	}
	return out
}

// lossQueryOnce performs one signed loss-aggregate query to the master.
// Called ONLY from the lossKick background goroutine (never from a
// measurement handler — V23 §3.3).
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
		client = &http.Client{Timeout: 5 * time.Second} // bounded: background-only (V23 §3.3)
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
