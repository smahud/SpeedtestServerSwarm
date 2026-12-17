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
// GET /swarm/v1/admin/tasks/{id}). The route performs NO authorization of
// its own: it forwards the RAW sealed bytes over the root-owned unix
// socket, and the executor independently verifies the administration
// signature, network/target binding, expiry, replay state and disable
// markers. A missing executor is an honest 503 (fail visible). This keeps
// the approved 8080 boundary — the envelope itself is end-to-end sealed
// to the node identity, so no plaintext authority ever crosses this
// surface even over plain HTTP.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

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
	m.HandleFunc("GET /swarm/v1/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	m.HandleFunc("POST /swarm/v1/gossip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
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
		resp, err := exec.Status(id)
		if err != nil || !resp.OK {
			jsonRespNode(w, http.StatusNotFound, map[string]any{"ok": false, "error": "unknown task or executor unreachable"})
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
