package swarm

import (
        "crypto/ed25519"
        "encoding/json"
        "errors"
        "fmt"
        "sync"
        "time"
)

// Anchor abstracts "can verify a controller-signed envelope": either a full
// Trust (root+master anchors) or a SingleAnchor (the one pinned controller
// signer key). Peer gossip applies records ONLY through a verified anchor.
type Anchor interface {
        Verify(*Signed) error
}

// SingleAnchor pins exactly one controller signer public key (the hex form
// is distributed to nodes out-of-band via STS_TRUST_PUB).
type SingleAnchor struct{ Pub ed25519.PublicKey }

func (a SingleAnchor) Verify(s *Signed) error {
        if len(a.Pub) == 0 {
                return errors.New("swarm: no trust anchor configured")
        }
        if !ed25519.Verify(a.Pub, s.Payload, s.Signature) {
                return ErrBadSignature
        }
        return nil
}

// VerifyWithAnchor verifies a Signed envelope against one specific
// controller signer public key (the pinned trust anchor distributed to
// nodes out-of-band). No anchor, no trust — fail closed.
func VerifyWithAnchor(anchor ed25519.PublicKey, s *Signed) error {
        return SingleAnchor{Pub: anchor}.Verify(s)
}

// GossipState is the anti-entropy exchange unit between peers. The payload
// that matters is the controller-SIGNED snapshot envelope: peers apply
// member records ONLY after the envelope signature verifies against the
// pinned controller trust anchor — a malicious peer cannot inject or forge
// membership records (V3 §4 "signed membership").
type GossipState struct {
        From   NodeID `json:"from"`
        SeenAt int64  `json:"seen_at"`
        // Rev is the revision of the embedded snapshot (F23 optimization): a
        // receiver whose current revision is >= Rev skips parsing/verifying the
        // identical payload — additive field, wire-compatible.
        Rev      int64   `json:"rev,omitempty"`
        Snapshot *Signed `json:"snapshot,omitempty"` // controller-signed SnapshotDoc envelope we hold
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
        lastPush map[string]int64       // dedup: last seenAt applied per peer
        env      *Signed                // last VERIFIED controller-signed snapshot
        envRev   int64                  // its revision (monotonic guard)
        // netID is the network identity learned from the first VERIFIED
        // envelope (F30/T19): a foreign-NetworkID envelope is a DIFFERENT
        // swarm — rejected at this single apply point regardless of a
        // valid-looking signature from a foreign authority.
        netID    string
}

// PeerState tracks a gossip neighbor.
type PeerState struct {
        Addr   string
        Fails  int
        LastOK time.Time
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

// Peers returns the current bounded neighbor endpoints (copy).
func (g *Gossiper) Peers() []string {
        g.mu.Lock()
        defer g.mu.Unlock()
        out := make([]string, 0, len(g.peers))
        for a := range g.peers {
                out = append(out, a)
        }
        return out
}

// PeerOK records a successful exchange with addr.
func (g *Gossiper) PeerOK(addr string) {
        g.mu.Lock()
        defer g.mu.Unlock()
        st := g.peers[addr]
        st.Fails = 0
        st.LastOK = time.Now()
        g.peers[addr] = st
}

// PeerFailed records a failed exchange with addr (eviction candidate).
func (g *Gossiper) PeerFailed(addr string) {
        g.mu.Lock()
        defer g.mu.Unlock()
        st := g.peers[addr]
        st.Fails++
        g.peers[addr] = st
}

// ApplyEnvelope verifies a controller-signed snapshot with the given
// anchor, enforces revision monotonicity and network identity, and merges
// the members into the local registry (per-record MONOTONIC rules +
// revocation tombstones in Registry.Upsert). Returns the number of records
// applied, or an error when the envelope does not verify — in which case
// NOTHING is applied. V7b (F30/T19): an envelope whose NetworkID differs
// from the first-verified one is a FOREIGN SWARM and is rejected whole
// (fail closed), never partially merged.
//
// TRUST DOMAINS (V10 clarification, enforced by the callers): a nil anchor
// skips signature verification and is ONLY acceptable on the MASTER-DIRECT
// channel (enroll/heartbeat/sync responses over the operator-configured
// TLS locator). PEER-sourced envelopes (inbound gossip handler, GossipState
// Apply, gossip-loop responses) must be refused by their ingress when no
// anchor is pinned — Agent.ApplyInbound and control.NodeMuxApplier do so.
func (g *Gossiper) ApplyEnvelope(s *Signed, anchor Anchor) (int, error) {
        if s == nil || len(s.Payload) == 0 {
                return 0, nil
        }
        if anchor != nil {
                if err := anchor.Verify(s); err != nil {
                        return 0, err
                }
        }
        var doc SnapshotDoc
        if err := json.Unmarshal(s.Payload, &doc); err != nil {
                return 0, fmt.Errorf("gossip: snapshot parse: %w", err)
        }
        g.mu.Lock()
        if doc.NetworkID != "" && g.netID != "" && doc.NetworkID != g.netID {
                g.mu.Unlock()
                return 0, fmt.Errorf("gossip: foreign network id %q rejected (this node is %q)", doc.NetworkID, g.netID)
        }
        if doc.NetworkID != "" && g.netID == "" {
                g.netID = doc.NetworkID // first verified envelope defines the swarm
        }
        if doc.Revision < g.envRev {
                g.mu.Unlock()
                return 0, nil // stale snapshot — anti-entropy drop
        }
        applied := 0
        for _, m := range doc.Members {
                if m.ID == "" {
                        continue
                }
                if g.reg.advances(m) {
                        g.reg.Upsert(m)
                        applied++
                }
        }
        g.env = s
        g.envRev = doc.Revision
        g.mu.Unlock()
        return applied, nil
}

// NetworkID returns the network identity learned from the first verified
// envelope ("" until one is applied) — the consumer-side identity bound
// for Guest discovery validation and foreign-record rejection.
func (g *Gossiper) NetworkID() string {
        g.mu.Lock()
        defer g.mu.Unlock()
        return g.netID
}

// Envelope returns the last VERIFIED controller-signed snapshot this node
// holds (nil before the first verified exchange).
func (g *Gossiper) Envelope() *Signed {
        g.mu.Lock()
        defer g.mu.Unlock()
        return g.env
}

// EnvelopeRevision returns the revision of the held envelope (0 = none).
func (g *Gossiper) EnvelopeRevision() int64 {
        g.mu.Lock()
        defer g.mu.Unlock()
        return g.envRev
}

// Apply merges a received peer GossipState: the per-peer SeenAt dedup
// guard, then (only) the embedded SIGNED snapshot through ApplyEnvelope.
// Unsigned member records from peers are NEVER applied — records enter a
// node only through a controller-signed envelope (V3 §3/§4).
func (g *Gossiper) Apply(gs *GossipState, anchor Anchor) int {
        if gs == nil || gs.From == "" {
                return 0
        }
        if anchor == nil {
                return 0 // peer-sourced state without an anchor: nothing applies (fail closed)
        }
        g.mu.Lock()
        last := g.lastPush[string(gs.From)]
        dedup := gs.SeenAt > last
        g.lastPush[string(gs.From)] = gs.SeenAt
        g.mu.Unlock()
        if !dedup {
                return 0
        }
        n, _ := g.ApplyEnvelope(gs.Snapshot, anchor)
        return n
}

// Snapshot builds the outbound gossip state (push our last verified
// controller-signed snapshot; never raw records).
func (g *Gossiper) Snapshot() *GossipState {
        g.mu.Lock()
        env := g.env
        rev := g.envRev
        g.mu.Unlock()
        return &GossipState{
                From:     g.id,
                SeenAt:   time.Now().Unix(),
                Rev:      rev,
                Snapshot: env,
        }
}
