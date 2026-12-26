package control

// NodeMux is the control surface a NODE daemon serves on its native 8080
// port: the public health probe and the peer gossip exchange (V3 §4).
//
// Gossip exchange protocol (POST /swarm/v1/gossip):
//   request  swarm.GossipState {from, seen_at, snapshot?}
//   response swarm.GossipState {from: this node, seen_at, snapshot: ours}
//
// The incoming snapshot is applied ONLY after its controller signature
// verifies against the node's pinned trust anchor — a malicious peer can
// never inject membership records. When no anchor is configured the handler
// still answers with our own (empty) state and REFUSES the peer's snapshot
// with 403: gossip without trust simply carries nothing (fail closed,
// F02/F06 — enforced at this ingress since the V10 correction; before it,
// the nil-anchor case fell through and applied unverified).
//
// V7b (F30/T19 critical ingress correction): when the daemon runs a real
// Agent, inbound envelopes are routed through the Agent's SINGLE verified
// apply mechanism (agent.ApplyInbound) so an INBOUND snapshot updates BOTH
// the verified Gossip state AND the Agent's active controller locator, and
// persists the last-known-good locator. The previous wiring fed only the
// Gossiper, so a node whose peers all learned a moved controller could
// keep dialing a dead locator. A nil apply keeps the Gossiper-only behavior
// (gossiper-only labs and the controller-only fallback mux in main).
//
// No admin routes live here. No measurement payload crosses this surface.
//
// P0-C: the node surface additionally relays privileged admin task
// envelopes to the LOCAL root-owned executor (POST /swarm/v1/admin/tasks,
// GET /swarm/v1/admin/tasks/{id}). The POST route performs NO
// authorization of its own: it forwards the RAW sealed bytes over the
// root-owned unix socket, and the executor independently verifies the
// administration signature, network/target binding, expiry, replay state
// and disable markers. A missing executor is an honest 503 (fail visible).
// This keeps the approved 8080 boundary — the envelope itself is
// end-to-end sealed to the node identity, so no plaintext authority ever
// crosses this surface even over plain HTTP.
//
// V50-S1: the GET status route is AUTHENTICATED. It previously served
// task state, redacted root-command output, exit codes and failure
// reasons to ANY unauthenticated caller on the mandatory-open 8080
// surface (V49-Q2 HIGH item 1). It now requires a controller-SIGNED
// status query (X-Status-Query header) which the root-owned executor
// verifies: administration signature, network/target/task binding, short
// validity window and nonce replay. Unsigned callers receive a uniform
// 401 with NO task-existence information (the enumeration oracle is
// closed).
//
// V50-S4: the unauthenticated peer endpoints (gossip, peerloss) are
// rate-limited per source IP (token bucket) — every request costs a JSON
// decode and, for snapshot-carrying gossip, an ed25519 verification, so a
// single address must not be able to drive CPU amplification.

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// ---------------------------------------------------------------------------
// V50-S4 (V49-Q2 item 4): inbound per-IP rate limiting on the unauthenticated
// peer endpoints. POST /swarm/v1/gossip and /swarm/v1/peerloss are reachable
// by design on the mandatory-open 8080 surface; every request costs a JSON
// decode and (for gossip with a snapshot) an ed25519 signature verification.
// A token bucket per source IP bounds CPU amplification from any single
// address. The DEFAULT budget is 600 requests/minute per IP (10/s) with a
// burst of 300 — two orders of magnitude above the per-peer gossip cadence
// (60 s per peer by design), headroom for the 100-daemon scale-lab
// convergence profile (2 s gossip interval over loopback aliases) and for
// legitimate peers aggregated behind a provider proxy, while still a
// ~1000x reduction of single-source signature-verification load versus an
// unthrottled surface. Operators tune it with STS_GOSSIP_RATE_PER_MIN /
// STS_GOSSIP_RATE_BURST (0 disables limiting — labs only).
// ---------------------------------------------------------------------------
const (
	gossipRatePerMinDefault = 600
	gossipRateBurstDefault  = 300
	gossipTrackMax          = 8192 // bounded per-IP table (pruned by expiry)
)

// parseRateBudget reads the operator-tunable budget from the environment
// (fail-safe on malformed values). Read at LIMITER CONSTRUCTION so test
// harnesses (and operators) can scope the setting per process launch.
func parseRateBudget() (perMin, burst int) {
	perMin, burst = gossipRatePerMinDefault, gossipRateBurstDefault
	if v := strings.TrimSpace(os.Getenv("STS_GOSSIP_RATE_PER_MIN")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			perMin = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("STS_GOSSIP_RATE_BURST")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			burst = n
		}
	}
	if burst > perMin && perMin > 0 {
		burst = perMin
	}
	return perMin, burst
}

type gossipLimiter struct {
	mu     sync.Mutex
	tokens map[string]*ipBucket
	now    func() time.Time
	perMin int
	burst  int
}

type ipBucket struct {
	tokens float64
	last   time.Time
}

func newGossipLimiter() *gossipLimiter {
	perMin, burst := parseRateBudget()
	return &gossipLimiter{
		tokens: map[string]*ipBucket{},
		now:    time.Now,
		perMin: perMin,
		burst:  burst,
	}
}

// allow reports whether one request from ip is within the budget.
func (l *gossipLimiter) allow(ip string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.perMin == 0 {
		return true // limiting disabled (explicit operator/lab configuration)
	}
	b, ok := l.tokens[ip]
	if !ok {
		if len(l.tokens) >= gossipTrackMax {
			// prune expired buckets first, then drop a quarter of the
			// oldest (bounded memory; an attacker cannot grow the table
			// without limit)
			for k, v := range l.tokens {
				if now.Sub(v.last) > 10*time.Minute {
					delete(l.tokens, k)
				}
			}
			if len(l.tokens) >= gossipTrackMax {
				i := 0
				for k := range l.tokens {
					if i >= gossipTrackMax/4 {
						break
					}
					delete(l.tokens, k)
					i++
				}
			}
		}
		b = &ipBucket{tokens: float64(l.burst), last: now}
		l.tokens[ip] = b
	}
	// refill at perMin/60 per second, cap at burst
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * (float64(l.perMin) / 60.0)
	if b.tokens > float64(l.burst) {
		b.tokens = float64(l.burst)
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// clientIP extracts the remote address host portion for rate accounting.
func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// NodeMux builds the node control mux around the daemon's gossiper with
// the Gossiper-only inbound apply (legacy/lab surface; see NodeMuxApplier).
func NodeMux(gos *swarm.Gossiper, anchor swarm.Anchor) *http.ServeMux {
	return NodeMuxApplier(gos, anchor, nil, nil, nil)
}

// PeerLossFunc answers a signed per-UUID peer-loss query body with THIS
// node's live summary (the swarm agent's HandlePeerLoss). nil = 503.
type PeerLossFunc func(body []byte) (swarm.PeerLossAnswer, error)

// NodeMuxApplier builds the node control mux routing INBOUND envelopes
// through the given verified apply function (the Agent's ApplyInbound) in
// addition to the Gossiper's own verification. apply may be nil. exec is
// the optional local root-executor client for the P0-C admin task relay.
// peerLoss (V27 continuation) serves POST /swarm/v1/peerloss — the signed
// P2P metadata channel (F04 distribution guard census + UPLOAD_STATS
// coherence under a controller outage); nil = honest 503.
func NodeMuxApplier(gos *swarm.Gossiper, anchor swarm.Anchor, apply func(*swarm.Signed) error, exec *executor.Client, peerLoss PeerLossFunc) *http.ServeMux {
	m := http.NewServeMux()
	limiter := newGossipLimiter()
	m.HandleFunc("GET /swarm/v1/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	m.HandleFunc("POST /swarm/v1/gossip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !limiter.allow(clientIP(r)) {
			http.Error(w, "rate limit", http.StatusTooManyRequests)
			return
		}
		var in swarm.GossipState
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if in.From == "" {
			http.Error(w, "from required", http.StatusBadRequest)
			return
		}
		if in.Snapshot != nil {
			if apply != nil {
				// F30/T19: the Agent's single verified apply — signature,
				// network identity, revision monotonicity, registry merge,
				// ACTIVE locator adoption and durable persistence, all in
				// one place. A rejected envelope rejects the exchange.
				if err := apply(in.Snapshot); err != nil {
					http.Error(w, "unverified snapshot: "+err.Error(), http.StatusForbidden)
					return
				}
			} else if anchor == nil {
				// V10 fail-closed correction: the gossiper-only path
				// (legacy/lab surface, incl. main's agent-less fallback
				// mux) previously fell through to ApplyEnvelope's
				// verify-only-with-anchor branch and merged a peer's
				// UNVERIFIED snapshot into the registry. A peer-sourced
				// envelope without a pinned controller key is refused.
				http.Error(w, "unverified snapshot: no trust anchor configured", http.StatusForbidden)
				return
			} else if _, err := gos.ApplyEnvelope(in.Snapshot, anchor); err != nil {
				// invalid signature: reject the exchange entirely — never
				// apply unverified data (fail closed)
				http.Error(w, "unverified snapshot: "+err.Error(), http.StatusForbidden)
				return
			}
		}
		out := gos.Snapshot()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	// ---- V27 continuation: signed P2P per-UUID metadata channel -------
	m.HandleFunc("POST /swarm/v1/peerloss", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !limiter.allow(clientIP(r)) {
			http.Error(w, "rate limit", http.StatusTooManyRequests)
			return
		}
		if peerLoss == nil {
			http.Error(w, "peer loss channel not configured on this node", http.StatusServiceUnavailable)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
		if err != nil || len(body) == 0 {
			http.Error(w, "empty or oversized query", http.StatusBadRequest)
			return
		}
		ans, err := peerLoss(body)
		if err != nil {
			http.Error(w, "peer loss query rejected: "+err.Error(), http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ans)
	})
	// ---- P0-C: privileged task relay (executor does ALL validation) ----
	m.HandleFunc("POST /swarm/v1/admin/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if exec == nil {
			http.Error(w, "privileged executor unavailable (not installed on this host)", http.StatusServiceUnavailable)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, admintask.MaxWireBytes+1024))
		if err != nil || len(body) == 0 {
			http.Error(w, "empty or oversized envelope", http.StatusBadRequest)
			return
		}
		resp, err := exec.Submit(body)
		if err != nil {
			jsonRespNode(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "executor unreachable: " + err.Error()})
			return
		}
		if !resp.OK {
			jsonRespNode(w, http.StatusForbidden, map[string]any{"ok": false, "error": resp.Error, "task_id": resp.TaskID})
			return
		}
		jsonRespNode(w, http.StatusOK, map[string]any{"ok": true, "state": resp.State, "task_id": resp.TaskID, "reason": resp.Reason})
	})
	// V50-S1: status reads are AUTHENTICATED (see the package comment).
	m.HandleFunc("GET /swarm/v1/admin/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		if exec == nil {
			http.Error(w, "privileged executor unavailable", http.StatusServiceUnavailable)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/swarm/v1/admin/tasks/")
		if id == "" || strings.Contains(id, "/") {
			jsonRespNode(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "task id required"})
			return
		}
		q := strings.TrimSpace(r.Header.Get("X-Status-Query"))
		if q == "" {
			jsonRespNode(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "signed status query required (X-Status-Query)"})
			return
		}
		if len(q) > admintask.MaxStatusBytes*2 {
			jsonRespNode(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "status query oversized"})
			return
		}
		resp, err := exec.StatusSigned(id, []byte(q))
		if err != nil || !resp.OK {
			jsonRespNode(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "status query rejected"})
			return
		}
		jsonRespNode(w, http.StatusOK, map[string]any{
			"ok": true, "task_id": resp.TaskID, "state": resp.State,
			"exit_code": resp.ExitCode, "output": resp.Output, "reason": resp.Reason,
		})
	})
	return m
}

func jsonRespNode(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
