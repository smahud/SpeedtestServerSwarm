package executor

// statusquery.go — V50-S1: SIGNED status queries over the daemon relay.
//
// The node's PUBLIC HTTP surface relays status reads to this executor.
// Before V50-S1 that relay was unauthenticated (any internet caller could
// read task state, redacted root-command output and exit codes, and the
// 404-vs-200 split was a task-id enumeration oracle). The relay now
// carries a controller-SIGNED StatusQuery which THIS root-owned component
// verifies against its pinned administration anchor — the same
// "executor independently re-verifies everything" discipline as task
// submission. The local plain "status" op remains for the controller
// daemon's SELF-target refresh path (unix-socket IPC, group-restricted);
// the public relay must use status_signed.

import (
	"crypto/ed25519"
	"encoding/hex"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
)

// statusNonceMax bounds the replay cache (pruned by expiry on insert; the
// entry count is bounded independently so a burst of distinct valid
// queries cannot grow it without limit).
const statusNonceMax = 4096

// opStatusSigned answers a status read ONLY for a validly SIGNED,
// bound, unexpired, non-replayed StatusQuery (V50-S1).
func (s *Server) opStatusSigned(req Request) *Response {
	if s.anchor == nil {
		return &Response{OK: false, Error: "executor anchor missing (fail closed)"}
	}
	rawPub, err := hex.DecodeString(s.anchor.AdminPub)
	if err != nil || len(rawPub) != ed25519.PublicKeySize {
		return &Response{OK: false, Error: "executor administration anchor invalid"}
	}
	if len(req.StatusQuery) == 0 {
		return &Response{OK: false, Error: "status read refused: signed status query required (V50-S1)"}
	}
	vq, err := admintask.ParseStatusQuery(req.StatusQuery, ed25519.PublicKey(rawPub))
	if err != nil {
		s.journal("status_query_rejected", map[string]any{"reason": err.Error()})
		return &Response{OK: false, Error: err.Error()}
	}
	if err := admintask.ValidateStatusQuery(vq.Query, admintask.StatusQueryValidateParams{
		NetworkID:  s.anchor.NetworkID,
		TargetNode: string(s.nodeID),
		TaskID:     req.TaskID,
		AdminPub:   ed25519.PublicKey(rawPub),
		Now:        s.cfg.Now().Unix(),
	}); err != nil {
		s.journal("status_query_rejected", map[string]any{"reason": err.Error(), "query_id": vq.Query.QueryID})
		return &Response{OK: false, Error: err.Error()}
	}
	if !s.consumeStatusNonce(vq.Query) {
		s.journal("status_query_replay", map[string]any{"query_id": vq.Query.QueryID})
		return &Response{OK: false, Error: "status query replay rejected"}
	}
	return s.opStatus(vq.Query.TaskID)
}

// consumeStatusNonce records a query id in the bounded replay cache and
// reports whether it was previously unseen. Entries expire with the query
// itself; the cache is pruned on insert.
func (s *Server) consumeStatusNonce(q *admintask.StatusQuery) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if exp, seen := s.statusNonces[q.QueryID]; seen && exp > time.Now().Unix() {
		return false
	}
	if len(s.statusNonces) >= statusNonceMax {
		now := time.Now().Unix()
		for k, v := range s.statusNonces {
			if v <= now {
				delete(s.statusNonces, k)
			}
		}
		// still full after pruning: drop the oldest quarter by expiry value
		if len(s.statusNonces) >= statusNonceMax {
			type kv struct {
				k string
				v int64
			}
			entries := make([]kv, 0, len(s.statusNonces))
			for k, v := range s.statusNonces {
				entries = append(entries, kv{k, v})
			}
			for i := 1; i < len(entries); i++ { // small-n insertion sort by expiry
				for j := i; j > 0 && entries[j].v < entries[j-1].v; j-- {
					entries[j], entries[j-1] = entries[j-1], entries[j]
				}
			}
			for i := 0; i < len(entries)/4; i++ {
				delete(s.statusNonces, entries[i].k)
			}
		}
	}
	s.statusNonces[q.QueryID] = q.ExpiresAt
	return true
}

// opSignStatus mints a SIGNED status query with the root-held
// administration signer (CONTROLLER role only — a node-role executor can
// never mint read authority). The daemon supplies only the target node and
// task id from its verified registry; the signer, clock and query
// identity stay in root-owned space.
func (s *Server) opSignStatus(req Request) *Response {
	if len(s.adminPriv) != ed25519.PrivateKeySize {
		return &Response{OK: false, Error: "status query signing refused: controller-role signer not held by this executor"}
	}
	if req.StatusTarget == nil || req.StatusTarget.TargetNode == "" || req.StatusTarget.TaskID == "" {
		return &Response{OK: false, Error: "sign_status: status_target{target_node,task_id} required"}
	}
	pub, _ := s.adminPriv.Public().(ed25519.PublicKey)
	netID := s.anchorNetwork()
	if netID == "" {
		return &Response{OK: false, Error: "sign_status: no pinned network id"}
	}
	q, err := admintask.BuildStatusQuery(pub, netID, req.StatusTarget.TargetNode, req.StatusTarget.TaskID, s.cfg.Now())
	if err != nil {
		return &Response{OK: false, Error: err.Error()}
	}
	body, err := admintask.SignStatusQuery(s.adminPriv, q)
	if err != nil {
		return &Response{OK: false, Error: err.Error()}
	}
	s.journal("status_query_signed", map[string]any{
		"query_id": q.QueryID, "target_node": q.TargetNode, "task_id": q.TaskID,
	})
	return &Response{OK: true, SignedQuery: string(body)}
}
