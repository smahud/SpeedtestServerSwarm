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

import (
        "encoding/json"
        "fmt"
        "net/http"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// NodeMux builds the node control mux around the daemon's gossiper with
// the Gossiper-only inbound apply (legacy/lab surface; see NodeMuxApplier).
func NodeMux(gos *swarm.Gossiper, anchor swarm.Anchor) *http.ServeMux {
        return NodeMuxApplier(gos, anchor, nil)
}

// NodeMuxApplier builds the node control mux routing INBOUND envelopes
// through the given verified apply function (the Agent's ApplyInbound) in
// addition to the Gossiper's own verification. apply may be nil.
func NodeMuxApplier(gos *swarm.Gossiper, anchor swarm.Anchor, apply func(*swarm.Signed) error) *http.ServeMux {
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
        return m
}
