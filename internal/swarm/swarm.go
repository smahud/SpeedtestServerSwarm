// Package swarm implements the cooperative control plane: node identity,
// ed25519-signed policy/manifest verification, peer exchange (gossip), and
// the membership registry. No payload ever crosses this plane.
package swarm

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// NodeID is a stable node identifier (ed25519 public key fingerprint form).
type NodeID string

// Member is one enrolled swarm member.
type Member struct {
	ID         NodeID    `json:"id"`          // operator-certified node ID
	Endpoint   string    `json:"endpoint"`    // https://host:port (native service)
	Role       string    `json:"role"`        // master | node | node+guest
	Region     string    `json:"region"`      // ASN/cc hint (optional)
	Version    string    `json:"version"`     // software version
	PubKey     []byte   `json:"pub_key,omitempty"` // ed25519 identity key (bound to ID)
	Epoch      int64    `json:"epoch"`       // per-owner monotonic record version
	LastSeen   time.Time `json:"last_seen"`
	Health     string    `json:"health"`      // healthy|suspect|degraded|offline|draining|quarantined
	CapacityDL float64   `json:"capacity_dl"` // measured, Mbps (0 = unknown)
	CapacityUL float64   `json:"capacity_ul"`
}

// Policy is the signed central policy document.
type Policy struct {
	NetworkID    string   `json:"network_id"`    // swarm identity
	Revision     int64    `json:"revision"`      // monotonically increasing
	ValidAfter   int64    `json:"valid_after"`   // unix seconds
	ValidUntil   int64    `json:"valid_until"`  // expiry; 0 = no expiry
	MaxMembers   int      `json:"max_members"`
	AllowedRoles []string `json:"allowed_roles"`
	UpdateChannel string   `json:"update_channel"` // release manifest URL
}

// Manifest is the signed master/controller announcement (movable master).
type Manifest struct {
	NetworkID    string   `json:"network_id"`
	Revision     int64    `json:"revision"`
	MasterAPI    string   `json:"master_api"`    // https://host:port
	DiscoveryURL string   `json:"discovery_url"` // stable DNS name
	PublishedAt  int64    `json:"published_at"`
	Policy       Policy   `json:"policy"`
}

// Signed wraps a payload with an ed25519 signature + key id.
type Signed struct {
	Payload   json.RawMessage `json:"payload"`
	KeyID     string          `json:"key_id"`
	Signature []byte          `json:"signature"`
}

// ErrBadSignature is returned for invalid or stale signatures.
var ErrBadSignature = errors.New("swarm: bad signature")

// Trust holds verification keys: root public key and delegated master key.
type Trust struct {
	RootPub   ed25519.PublicKey
	MasterPub ed25519.PublicKey // may be nil until discovered via signed manifest
}

// Verify checks an ed25519 signature over the canonical JSON payload.
func (t *Trust) Verify(s *Signed) error {
	if len(t.MasterPub) == 0 && len(t.RootPub) == 0 {
		return errors.New("swarm: no trust anchors")
	}
	ok := false
	if len(t.MasterPub) > 0 {
		ok = ed25519.Verify(t.MasterPub, s.Payload, s.Signature)
	}
	if !ok && len(t.RootPub) > 0 {
		ok = ed25519.Verify(t.RootPub, s.Payload, s.Signature)
	}
	if !ok {
		return ErrBadSignature
	}
	return nil
}

// VerifyManifest verifies signature, network ID, expiry, and monotonic revision.
// It rejects replayed (older than current), stale (expired validity window),
// and foreign-network manifests.
func VerifyManifest(t *Trust, s *Signed, cur *Manifest, now time.Time) (*Manifest, error) {
	if err := t.Verify(s); err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(s.Payload, &m); err != nil {
		return nil, fmt.Errorf("swarm: manifest parse: %w", err)
	}
	if m.NetworkID == "" {
		return nil, errors.New("swarm: manifest missing network id")
	}
	if cur != nil {
		if m.NetworkID != cur.NetworkID {
			return nil, errors.New("swarm: network id change rejected")
		}
		if m.Revision < cur.Revision {
			return nil, errors.New("swarm: manifest revision rollback")
		}
		if m.Revision == cur.Revision && m.MasterAPI != cur.MasterAPI {
			return nil, errors.New("swarm: conflicting manifest at same revision")
		}
	}
	if m.Policy.ValidUntil > 0 && now.Unix() > m.Policy.ValidUntil {
		return nil, errors.New("swarm: manifest policy expired")
	}
	return &m, nil
}

// Registry is the local membership view (gossip-converged). Upsert is
// MONOTONIC on (Epoch, LastSeen): a record with an older or equal epoch
// never overwrites a newer one (S04 dedup regression — a replaying peer
// writing stale data back is a no-op, not a rollback).
type Registry struct {
	mu       sync.RWMutex
	members  map[NodeID]Member
	manifest *Manifest
}

func NewRegistry() *Registry { return &Registry{members: map[NodeID]Member{}} }

// Upsert installs m if it is newer than the current record per the
// monotonic rule: higher Epoch wins; equal Epoch resolves on LastSeen;
// a lower Epoch is a no-op. The one exception: revoked members are
// tombstoned and cannot be revived by any gossip record.
func (r *Registry) Upsert(m Member) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.members[m.ID]
	if ok {
		if cur.Health == "revoked" {
			return // tombstone: revoked members stay revoked
		}
		if m.Health == "revoked" {
			r.members[m.ID] = m // a revocation record always applies
			return
		}
		if m.Epoch < cur.Epoch {
			return // stale write-back rejected
		}
		if m.Epoch == cur.Epoch && !m.LastSeen.After(cur.LastSeen) {
			return // duplicate / stale dedup
		}
	}
	r.members[m.ID] = m
}

func (r *Registry) Get(id NodeID) (Member, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.members[id]
	return m, ok
}

func (r *Registry) All() []Member {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Member, 0, len(r.members))
	for _, m := range r.members {
		out = append(out, m)
	}
	return out
}

func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.members)
}

// Healthy returns members not marked offline/quarantined.
func (r *Registry) Healthy() []Member {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Member
	for _, m := range r.members {
		if m.Health == "healthy" || m.Health == "" {
			out = append(out, m)
		}
	}
	return out
}

// SetManifest installs a newly verified manifest (monotonic guard inside).
func (r *Registry) SetManifest(m *Manifest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.manifest != nil {
		if m.Revision < r.manifest.Revision {
			return errors.New("swarm: manifest rollback")
		}
		if r.manifest.NetworkID != m.NetworkID {
			return errors.New("swarm: network id change")
		}
	}
	r.manifest = m
	return nil
}

func (r *Registry) Manifest() *Manifest {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.manifest
}

// Health classification with hysteresis: one failed probe -> suspect,
// second consecutive -> offline; recovery -> healthy. Persistent offline
// (7d) -> quarantined (kept, not deleted).
type healthState struct {
	fails int
	last  time.Time
}

var _ = time.Now // keep import when healthState unused in tests
