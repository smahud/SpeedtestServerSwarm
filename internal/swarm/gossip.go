package swarm

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"math/big"
	"crypto/rand"
	"sync"
	"time"
)

// Identity is this node's cryptographic identity (ed25519) with a stable
// NodeID derived from the public key fingerprint.
type Identity struct {
	Priv   ed25519.PrivateKey
	Pub    ed25519.PublicKey
	nodeID NodeID
}

// NewIdentity generates a fresh ed25519 identity for a fresh install.
func NewIdentity() (*Identity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	id := NodeID(fmt.Sprintf("n-%x", pub[:8]))
	return &Identity{Priv: priv, Pub: pub, nodeID: id}, nil
}

func (i *Identity) NodeID() NodeID { return i.nodeID }

// Sign produces a Signed envelope over canonical JSON of v.
func (i *Identity) Sign(v any) (*Signed, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(i.Priv, b)
	return &Signed{Payload: b, KeyID: string(i.nodeID), Signature: sig}, nil
}

// GossipState is the anti-entropy exchange unit between peers.
type GossipState struct {
	From      NodeID   `json:"from"`
	Members   []Member `json:"members"`
	Manifest  *Signed  `json:"manifest,omitempty"` // signed manifest envelope, if known
	SeenAt    int64    `json:"seen_at"`
}

// Gossiper exchanges membership state with a bounded neighbor set.
// Algorithm: push-pull anti-entropy with per-peer rate limits and
// deduplication by (from, seenAt); no full-mesh heartbeats.
type Gossiper struct {
	id       NodeID
	reg      *Registry
	mu       sync.Mutex
	peers    map[string]PeerState
	limiter  map[string][]time.Time // per-peer rate limit ring
	lastPush map[string]int64      // dedup: last seenAt applied per peer
}

// PeerState tracks a gossip neighbor.
type PeerState struct {
	Addr     string
	Fails    int
	LastOK   time.Time
}

func NewGossiper(id NodeID, reg *Registry) *Gossiper {
	return &Gossiper{
		id:       id,
		reg:      reg,
		peers:    map[string]PeerState{},
		limiter:  map[string][]time.Time{},
		lastPush: map[string]int64{},
	}
}

// MaxPeers bounds the neighbor set (avoid O(N^2) meshes).
const MaxPeers = 32

// PerPeerPerMinute bounds gossip exchanges per peer.
const PerPeerPerMinute = 6

// AddPeer registers a gossip neighbor (bounded).
func (g *Gossiper) AddPeer(addr string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.peers[addr]; ok {
		return
	}
	if len(g.peers) >= MaxPeers {
		// evict the peer with most consecutive failures
		worst := ""
		maxF := -1
		for a, st := range g.peers {
			if st.Fails > maxF {
				maxF, worst = st.Fails, a
			}
		}
		delete(g.peers, worst)
		delete(g.limiter, worst)
		delete(g.lastPush, worst)
	}
	g.peers[addr] = PeerState{Addr: addr}
}

// RateOK applies the per-peer rate limit; false = drop this exchange.
func (g *Gossiper) RateOK(addr string, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	w := g.limiter[addr]
	cutoff := now.Add(-time.Minute)
	keep := w[:0]
	for _, t := range w {
		if t.After(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= PerPeerPerMinute {
		g.limiter[addr] = keep
		return false
	}
	g.limiter[addr] = append(keep, now)
	return true
}

// Apply merges a received gossip state into the local registry with
// deduplication: applies only if seenAt is newer than the last applied
// from that peer. Returns the number of applied member updates.
func (g *Gossiper) Apply(gs *GossipState) int {
	if gs == nil || gs.From == "" {
		return 0
	}
	g.mu.Lock()
	last := g.lastPush[string(gs.From)]
	dedup := gs.SeenAt > last
	g.lastPush[string(gs.From)] = gs.SeenAt
	g.mu.Unlock()
	if !dedup {
		return 0
	}
	applied := 0
	for _, m := range gs.Members {
		if m.ID == "" {
			continue
		}
		cur, ok := g.reg.Get(m.ID)
		if !ok || m.LastSeen.After(cur.LastSeen) {
			g.reg.Upsert(m)
			applied++
		}
	}
	return applied
}

// Snapshot builds the outbound gossip state.
func (g *Gossiper) Snapshot() *GossipState {
	return &GossipState{
		From:    g.id,
		Members: g.reg.All(),
		SeenAt:  time.Now().Unix(),
	}
}

var _ = big.NewInt
