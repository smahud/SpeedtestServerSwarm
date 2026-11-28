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
// still answers with our own (empty) state: gossip without trust simply
// carries nothing (fail closed, F02/F06).
//
// No admin routes live here. No measurement payload crosses this surface.

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// NodeMux builds the node control mux around the daemon's gossiper.
func NodeMux(gos *swarm.Gossiper, anchor swarm.Anchor) *http.ServeMux {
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
			if _, err := gos.ApplyEnvelope(in.Snapshot, anchor); err != nil {
				// invalid signature: reject the exchange entirely — never
				// apply unverified data (fail closed)
				http.Error(w, "unverified snapshot", http.StatusForbidden)
				return
			}
		}
		out := gos.Snapshot()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	return m
}
