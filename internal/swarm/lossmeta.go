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
	"io"
	"net/http"
	"sort"
	"strings"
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

// LossSessionsDigest exposes the canonical digest for controller-side
// early verification (V68 Phase 1: the digest is checked BEFORE any
// telemetry derived from the payload is updated).
func LossSessionsDigest(reps []LossSessionReport) string { return lossSessionsDigest(reps) }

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
	OK            bool   `json:"ok"`
	Reason        string `json:"reason,omitempty"`
	UUID          string `json:"uuid,omitempty"`
	Count         int64  `json:"count,omitempty"`
	Dupes         int64  `json:"dupes,omitempty"`
	MaxSeq        int64  `json:"max_seq,omitempty"`
	UploadBytes   int64  `json:"upload_bytes,omitempty"`   // V20: merged PEER upload bytes for the UUID
	DownloadBytes int64  `json:"download_bytes,omitempty"` // V27 continuation: merged PEER download bytes (P2P round)
	Contributors  int    `json:"contributors,omitempty"`   // peers that reported this UUID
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

// SessionSummary is the live per-UUID server-side accounting snapshot the
// daemon's NativeSessionSummary callback returns (loss registry entry plus
// the upload/download byte registries; metadata only — no payload). It is
// the swarm-side mirror of the native server's summary; the daemon wiring
// adapts between the two.
type SessionSummary struct {
	UUID          string
	Count         int64
	Dupes         int64
	MaxSeq        int64
	UploadBytes   int64
	DownloadBytes int64
}

// lossQueryOnce performs one signed loss-aggregate query to the master.
// Called ONLY from the lossKick background goroutine (never from a
// measurement handler — V23 §3.3).
func (a *Agent) lossQueryOnce(uuid string) (LossQueryResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// V27 (run 50222525139): the COMPLETE P2P round runs FIRST. The
	// controller aggregate rides the peers' HEARTBEAT reports (the lab
	// pins the cadence at 2 s) — at multi-Gbit/s session rates that
	// staleness alone was 15-20% of a session's upload bytes, and the
	// client's UPLOAD_STATS {"b"} (its upload.bytes) lagged the fleet
	// total past the attribution ceiling even on a healthy stream that
	// ran to the very end (D1 a3: node 3648 MB vs client 3072 MB =
	// 118.8% done-only; during the controller-outage C1 phase the same
	// {"b"} rode the P2P fallback and reconciled at 102.5% — the P2P
	// answers read the peers' LIVE per-UUID registries). Preference
	// order: a COMPLETE P2P round (every healthy candidate answered —
	// during F1 the survivors ARE the complete set, the dead worker
	// never served the post-outage session), then the controller's
	// complete-but-stale aggregate, then any partial P2P answers, then
	// the honest local-only degradation (error).
	pctx, pcancel := context.WithTimeout(context.Background(), 3*time.Second)
	pres, cands, answers := a.peerLossRoundChecked(pctx, uuid, "")
	pcancel()
	if pres.OK && len(answers) > 0 && a.lossRoundEffectivelyComplete(cands, answers) {
		return pres, nil
	}
	res, err := a.lossQueryMaster(ctx, uuid)
	if err == nil && res.OK {
		return res, nil
	}
	// C1 coherence fix (V27 continuation, run 50147658770 finding): the
	// controller aggregate is unavailable during a controller outage, and
	// UPLOAD_STATS {"b"} collapsed to the answering worker's LOCAL bytes
	// (client upload.bytes matched exactly one worker while 2+ served the
	// UUID — 213.8%-377.8% attribution). The peer P2P round below keeps the
	// measurement metadata coherent WITHOUT the controller: the data plane
	// never depended on it; now the metadata plane does not either.
	// Bounded (peerLossRound), signed, metadata-only — same failure
	// semantics (an empty round keeps the local-only degradation honest).
	if pres.OK {
		return pres, nil // partial round: better than local-only, never silent
	}
	return LossQueryResult{}, err
}

// lossQueryMaster performs the controller query (the pre-fallback path).
func (a *Agent) lossQueryMaster(ctx context.Context, uuid string) (LossQueryResult, error) {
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

// deadlineOf is a tiny helper (ctx deadline remaining).
func deadlineOf(ctx context.Context) time.Time {
	if d, ok := ctx.Deadline(); ok {
		return d
	}
	return time.Now()
}

// ---- F04/C1 P2P peer-loss channel (V27 continuation) ---------------------
//
// PeerLossRequest is the node-key-signed per-UUID query one node answers for
// another DIRECTLY (POST /swarm/v1/peerloss on the node control surface).
// It carries the same durable-sequence discipline as LossQueryRequest; the
// answer is a PeerLossAnswer signed by the ANSWERING node's identity key,
// verified by the querier against the controller-signed registry member
// record (a peer can never inflate or spoof another node's share).
type PeerLossRequest struct {
	NodeID string `json:"node_id"` // querier
	At     int64  `json:"at"`
	Seq    int64  `json:"seq"`
	UUID   string `json:"uuid"`
	// VIP, when set, scopes the Announced flag: the peer reports whether it
	// holds an APPLIED, unexpired route lease for exactly this VIP. Empty
	// = any applied lease (ServingEligible).
	VIP string `json:"vip,omitempty"`
	Sig []byte `json:"sig"` // over Binder()
}

// Binder is the canonical peer-loss query proof message.
func (q PeerLossRequest) Binder() string {
	return q.NodeID + "|" + fmtInt(q.At) + "|" + fmtInt(q.Seq) + "|" + q.UUID + "|" + q.VIP
}

// PeerLossAnswer is the answering node's OWN live per-UUID summary
// (metadata only; no payload). Count/Dupes/MaxSeq mirror the loss registry;
// Upload/DownloadBytes are the live per-session byte registries; Announced
// reflects the node's applied route-lease state for the queried VIP.
type PeerLossAnswer struct {
	NodeID        string `json:"node_id"`
	UUID          string `json:"uuid"`
	At            int64  `json:"at"`
	Count         int64  `json:"count"`
	Dupes         int64  `json:"dupes"`
	MaxSeq        int64  `json:"max_seq"`
	UploadBytes   int64  `json:"upload_bytes"`
	DownloadBytes int64  `json:"download_bytes"`
	Announced     bool   `json:"announced"`
	Sig           []byte `json:"sig"` // over Binder()
}

// Binder is the canonical peer-loss answer proof message.
func (r PeerLossAnswer) Binder() string {
	return r.NodeID + "|" + r.UUID + "|" + fmtInt(r.At) + "|" +
		fmtInt(r.Count) + "|" + fmtInt(r.Dupes) + "|" + fmtInt(r.MaxSeq) + "|" +
		fmtInt(r.UploadBytes) + "|" + fmtInt(r.DownloadBytes) + "|" +
		fmt.Sprint(r.Announced)
}

// peerLossMaxPeers bounds the P2P round's peer count (deterministic order:
// sorted by NodeID; the lab fabric has 3 workers — all are asked, so the
// merged answer stays complete for the acceptance topology).
const peerLossMaxPeers = 16

// peerLossSeq guards cheap replay detection per peer (advisory, in-memory
// only: the answer is an idempotent READ of live registries).
type peerLossSeqMap struct {
	mu  sync.Mutex
	seq map[string]int64
}

var peerLossLastSeq peerLossSeqMap

// HandlePeerLoss verifies a signed peer query and answers with THIS node's
// live per-UUID summary. Wired to POST /swarm/v1/peerloss on the node
// control surface (internal/control/node_mux.go). Errors are fail-visible:
// the querier treats them as a non-answer.
func (a *Agent) HandlePeerLoss(body []byte) (PeerLossAnswer, error) {
	var q PeerLossRequest
	if err := json.Unmarshal(body, &q); err != nil {
		return PeerLossAnswer{}, fmt.Errorf("bad json: %w", err)
	}
	for _, f := range []string{q.NodeID, q.UUID} {
		if f == "" || len(f) > 64 || strings.Contains(f, "|") {
			return PeerLossAnswer{}, fmt.Errorf("invalid field")
		}
	}
	if q.VIP != "" && (len(q.VIP) > 64 || strings.Contains(q.VIP, "|")) {
		return PeerLossAnswer{}, fmt.Errorf("invalid vip")
	}
	skew := time.Now().Unix() - q.At
	if skew < 0 {
		skew = -skew
	}
	if skew > 300 {
		return PeerLossAnswer{}, fmt.Errorf("clock skew too large")
	}
	m, ok := a.reg.Get(NodeID(q.NodeID))
	if !ok || len(m.PubKey) == 0 {
		return PeerLossAnswer{}, fmt.Errorf("not enrolled")
	}
	if m.Health == "revoked" {
		return PeerLossAnswer{}, fmt.Errorf("node is revoked")
	}
	if !ed25519.Verify(ed25519.PublicKey(m.PubKey), []byte(q.Binder()), q.Sig) {
		return PeerLossAnswer{}, fmt.Errorf("signature invalid")
	}
	peerLossLastSeq.mu.Lock()
	if peerLossLastSeq.seq == nil {
		peerLossLastSeq.seq = map[string]int64{}
	}
	if q.Seq <= peerLossLastSeq.seq[q.NodeID] {
		peerLossLastSeq.mu.Unlock()
		return PeerLossAnswer{}, fmt.Errorf("stale or replayed sequence")
	}
	peerLossLastSeq.seq[q.NodeID] = q.Seq
	peerLossLastSeq.mu.Unlock()
	return a.PeerLossLocal(q.VIP, q.UUID), nil
}

// PeerLossLocal builds and signs this node's live answer for the UUID.
func (a *Agent) PeerLossLocal(vip, uuid string) PeerLossAnswer {
	ans := PeerLossAnswer{
		NodeID: string(a.id.NodeID()),
		UUID:   uuid,
		At:     time.Now().Unix(),
	}
	if a.cfg.NativeSessionSummary != nil {
		s := a.cfg.NativeSessionSummary(uuid)
		ans.Count, ans.Dupes, ans.MaxSeq = s.Count, s.Dupes, s.MaxSeq
		ans.UploadBytes, ans.DownloadBytes = s.UploadBytes, s.DownloadBytes
	}
	ans.Announced = a.AnnouncedForVIP(vip)
	ans.Sig = ed25519.Sign(a.id.Priv, []byte(ans.Binder()))
	return ans
}

// GuardCensus is the merged per-UUID view of the PEER workers (the daemon's
// F04 distribution guard consults it; metadata only).
type GuardCensus struct {
	Peers     int   // fabric-active peers that answered
	Announced int   // answers from peers holding an applied lease
	DL        int64 // summed peer download bytes for the UUID
	UL        int64 // summed peer upload bytes for the UUID
	Complete  bool  // every FABRIC-ACTIVE peer answered
}

// PeerCensus asks every ACTIVE fabric nexthop DIRECTLY for its live
// per-UUID summary and merges the signed answers. The ACTIVE SET comes
// from the FABRIC (GET {announcer}/state — the same authority that
// programs the ECMP route): a dead worker's nexthop is withdrawn within
// seconds (service-level probe), long before the registry's 90 s suspect
// threshold, so an outage-phase census is COMPLETE over exactly the peers
// that can serve (green-run 50179881582 lesson: F1's dead worker kept the
// registry-based census forever incomplete and let concentrated survivor
// sessions SUCCEED — standing violations). Fabric state unavailable →
// ok=false (the guard fails open; the b-counter fallback is unaffected).
func (a *Agent) PeerCensus(vip, uuid string) (GuardCensus, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.peerCensusCtx(ctx, vip, uuid)
}

func (a *Agent) peerCensusCtx(ctx context.Context, vip, uuid string) (GuardCensus, bool) {
	active, ok := a.fabricActivePeers(ctx)
	if !ok {
		return GuardCensus{}, false
	}
	// candidates: fabric-active node peers (minus self) that the local
	// registry can address (endpoint + pubkey for the signed round).
	self := string(a.id.NodeID())
	cands := make([]Member, 0, len(active))
	for _, id := range active {
		if id == self {
			continue
		}
		m, found := a.reg.Get(NodeID(id))
		if !found || m.Endpoint == "" || isControllerRole(m.Role) {
			continue
		}
		cands = append(cands, m)
	}
	answers := a.peerLossQuery(ctx, cands, vip, uuid)
	var out GuardCensus
	if len(cands) == 0 {
		// no other active nexthop: single-path topology — the guard must
		// fail open (A0 baseline, rollback-to-single-path).
		return out, false
	}
	for _, ans := range answers {
		out.Peers++
		if ans.Announced {
			out.Announced++
		}
		out.DL += ans.DownloadBytes
		out.UL += ans.UploadBytes
	}
	out.Complete = len(answers) == len(cands)
	return out, true
}

// peerLossRound runs one bounded P2P round over the registry's healthy
// node peers and merges it into the controller-compatible LossQueryResult
// shape (the b-counter fallback path). The BROADER set is intentional: a
// withdrawn-but-answering peer that still drains flows contributes its
// bytes to the UPLOAD_STATS {"b"} total.
func (a *Agent) peerLossRound(ctx context.Context, uuid, vip string) (LossQueryResult, bool) {
	res, _, answers := a.peerLossRoundChecked(ctx, uuid, vip)
	return res, len(answers) > 0
}

// peerLossRoundChecked is peerLossRound with the evidence the
// loss-refresh preference needs: the candidate set and the verified
// answers (completeness is judged by the caller — strictly, or
// effectively via the fabric's active set).
func (a *Agent) peerLossRoundChecked(ctx context.Context, uuid, vip string) (LossQueryResult, []Member, []PeerLossAnswer) {
	cands := a.peerLossCandidates()
	if len(cands) == 0 {
		return LossQueryResult{}, nil, nil
	}
	answers := a.peerLossQuery(ctx, cands, vip, uuid)
	if len(answers) == 0 {
		return LossQueryResult{}, cands, nil
	}
	res := LossQueryResult{OK: true, UUID: uuid}
	for _, ans := range answers {
		res.Count += ans.Count
		res.Dupes += ans.Dupes
		res.UploadBytes += ans.UploadBytes
		res.DownloadBytes += ans.DownloadBytes
		if ans.MaxSeq > res.MaxSeq {
			res.MaxSeq = ans.MaxSeq
		}
		res.Contributors++
	}
	return res, cands, answers
}

// lossRoundEffectivelyComplete decides whether a (possibly partial) P2P
// round is still the view to PREFER over the controller's heartbeat-borne
// aggregate (V27, run 50227145644): a dead worker lingers in the local
// registry's healthy list until membership propagation catches up, and its
// silence demoted every post-outage session's {b} merge to the stale
// controller path (F1 a1: a live 14.2 s stream whose last {b} was 489 MB
// behind the fleet = 117.6% attribution on a run whose code was identical
// to the green one — only the registry staleness differed). A peer that
// the FABRIC withdrew cannot receive NEW flows — for a session opened
// after the withdrawal its share is necessarily zero, so its silence
// costs the round nothing. A withdrawn-but-draining peer that still
// ANSWERS contributes its bytes to the round as before. An ACTIVE
// (still-routed) candidate that stayed silent makes the round genuinely
// incomplete; a fabric-state fetch failure is conservative (not
// complete).
func (a *Agent) lossRoundEffectivelyComplete(cands []Member, answers []PeerLossAnswer) bool {
	if len(cands) == 0 || len(answers) >= len(cands) {
		return true
	}
	if a.cfg.RouteAnnouncer == "" {
		return false // no fabric authority: only strict completeness counts
	}
	actx, acancel := context.WithTimeout(context.Background(), time.Second)
	defer acancel()
	active, ok := a.fabricActivePeers(actx)
	if !ok {
		return false // conservative: cannot prove the silent peer is inactive
	}
	act := make(map[string]bool, len(active))
	for _, id := range active {
		act[id] = true
	}
	answered := make(map[string]bool, len(answers))
	for i := range answers {
		answered[answers[i].NodeID] = true
	}
	for _, m := range cands {
		if !answered[string(m.ID)] && act[string(m.ID)] {
			return false // an ACTIVE (still-routed) peer stayed silent
		}
	}
	return true
}

// peerLossCandidates returns the bounded deterministic peer set (healthy
// node-role members with an endpoint, excluding self and controller-ish
// members) and the signed request bytes for the round.
func (a *Agent) peerLossCandidates() []Member {
	self := string(a.id.NodeID())
	cands := make([]Member, 0, 8)
	for _, m := range a.reg.Healthy() {
		if string(m.ID) == self || m.Endpoint == "" {
			continue
		}
		// Controller-ish roles never serve the NODE mux (their ports carry
		// the controller API), so they can never answer the peerloss route —
		// counting one as a candidate would make every census incomplete
		// and permanently fail the guard open. The F03 self-VPS0 daemon
		// (controller+node) will need the peerloss route on its node
		// surface before it can join a census — follow-up registered.
		if isControllerRole(m.Role) {
			continue
		}
		cands = append(cands, m)
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	if len(cands) > peerLossMaxPeers {
		cands = cands[:peerLossMaxPeers]
	}
	return cands
}

// isControllerRole reports whether the member role serves the controller
// control surface instead of the node mux.
func isControllerRole(role string) bool {
	return strings.HasPrefix(role, "controller") || role == "master"
}

// fabricActivePeers fetches the FABRIC's active nexthop node IDs (the
// same authority that programs the ECMP route; a dead worker is withdrawn
// within seconds by the service-level probe). The announcer URL's base
// carries the state endpoint (GET {base}/state). Empty announcer, fetch or
// parse failure → ok=false (the census fails open — the guard never
// guesses the active set).
func (a *Agent) fabricActivePeers(ctx context.Context) ([]string, bool) {
	if a.cfg.RouteAnnouncer == "" {
		return nil, false
	}
	u := strings.TrimSuffix(a.cfg.RouteAnnouncer, "/")
	u = strings.TrimSuffix(u, "/announce")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u+"/state", nil)
	if err != nil {
		return nil, false
	}
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	var st struct {
		Workers map[string]json.RawMessage `json:"workers"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&st); err != nil {
		return nil, false
	}
	ids := make([]string, 0, len(st.Workers))
	for id := range st.Workers {
		if id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, true
}

// peerLossAnswers queries every candidate peer, verifies each answer's
// identity+signature, and returns the verified answers (the candidate
// count is the caller's len(cands) — completeness is judged over the
// FABRIC-ACTIVE set for the guard census, over the registry-healthy set
// for the b-counter fallback).
func (a *Agent) peerLossAnswers(ctx context.Context, vip, uuid string) ([]PeerLossAnswer, int) {
	cands := a.peerLossCandidates()
	if len(cands) == 0 {
		return nil, 0
	}
	return a.peerLossQuery(ctx, cands, vip, uuid), len(cands)
}

// peerLossQuery runs the signed P2P round over one explicit candidate set.
func (a *Agent) peerLossQuery(ctx context.Context, cands []Member, vip, uuid string) []PeerLossAnswer {
	if len(cands) == 0 {
		return nil
	}
	seq, err := a.nextSeq()
	if err != nil {
		return nil
	}
	q := PeerLossRequest{
		NodeID: string(a.id.NodeID()),
		At:     time.Now().Unix(),
		Seq:    seq,
		UUID:   uuid,
		VIP:    vip,
	}
	q.Sig = ed25519.Sign(a.id.Priv, []byte(q.Binder()))
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	var (
		mu      sync.Mutex
		answers []PeerLossAnswer
		wg      sync.WaitGroup
	)
	for _, m := range cands {
		m := m
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := a.postTo(ctx, client, m.Endpoint, "/swarm/v1/peerloss", mustJSON(q))
			if err != nil {
				return
			}
			var ans PeerLossAnswer
			if err := json.Unmarshal(body, &ans); err != nil {
				return
			}
			// identity: the answer must come from the peer we asked
			if ans.NodeID != string(m.ID) || len(m.PubKey) == 0 {
				return
			}
			skew := time.Now().Unix() - ans.At
			if skew < 0 {
				skew = -skew
			}
			if skew > 300 {
				return
			}
			if !ed25519.Verify(ed25519.PublicKey(m.PubKey), []byte(ans.Binder()), ans.Sig) {
				return
			}
			if ans.UUID != uuid {
				return
			}
			mu.Lock()
			answers = append(answers, ans)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return answers
}
