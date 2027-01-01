package swarm

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ToSVersion is the CURRENT terms-of-service consent version. P0 baseline
// (operator decision SSC-DEC-2026-12-10, effective 2026-12-10): dedicated
// host, install-time inseparable membership, full Controller root-level host
// administration and secure privileged execution. Enrollment binds exactly
// this string; a material policy change ships a new version, which makes
// stale consent records fail closed. The old tos-2026-11-29 record alone is
// NOT the source of approval for this version.
const ToSVersion = "tos-2026-12-10"

// NodeID is a stable node identifier (ed25519 public key fingerprint form).
type NodeID string

// Member is one enrolled swarm member. This record travels via controller-
// signed snapshots (enroll response, /sync, gossip) — it therefore carries
// only gossip-safe fields: display name and COARSE location. The exact
// physical address (NodeAddress) NEVER enters Member; it lives only in the
// controller's protected inventory (T16).
type Member struct {
	ID         NodeID    `json:"id"`               // canonical node ID (key fingerprint)
	Name       string    `json:"name,omitempty"`   // display name (NodeName) — never used for auth
	Endpoint   string    `json:"endpoint"`         // https://host:port (native service)
	Role       string    `json:"role"`             // controller | controller+node | node | master | node+guest
	Region     string    `json:"region,omitempty"` // coarse region hint
	City       string    `json:"city,omitempty"`
	Province   string    `json:"province,omitempty"`
	Country    string    `json:"country,omitempty"`
	Version    string    `json:"version,omitempty"` // software version
	PubKey     []byte    `json:"pub_key,omitempty"` // ed25519 identity key (bound to ID)
	Epoch      int64     `json:"epoch"`             // per-owner monotonic record version
	LastSeen   time.Time `json:"last_seen"`
	Health     string    `json:"health"`    // healthy|suspect|degraded|offline|draining|revoked
	Reachable  bool      `json:"reachable"` // controller-verified external reachability
	CapacityDL float64   `json:"capacity_dl,omitempty"`
	CapacityUL float64   `json:"capacity_ul,omitempty"`
	// V67 7.1 (worker qualification correction): CapacityDL/UL are the EWMA
	// of MEASURED THROUGHPUT — the node's current LOAD, never its spare
	// capacity (see cmd/speedtestserver capacityTracker). The REAL
	// concurrent measurement-session count rides these fields:
	//   ActiveSessions    — armed measurement sessions in the last
	//                       heartbeat's loss-session report (bounded by
	//                       the report limit; 16 means 16+)
	//   ActiveSessionsAt  — the heartbeat's own At (evidence timestamp)
	ActiveSessions   int   `json:"active_sessions,omitempty"`
	ActiveSessionsAt int64 `json:"active_sessions_at,omitempty"`
	// V70 P0.4: direction-split payload-session counts (recorded only
	// from a valid "msess2" attestation; unknown stays 0/absent).
	ActiveSessionsDL int `json:"active_sessions_dl,omitempty"`
	ActiveSessionsUL int `json:"active_sessions_ul,omitempty"`
	// V70 P0.4: per-direction LINK CAPACITY ESTIMATE (Mbps) from the
	// heartbeat's out-of-Binder fields — recorded ONLY from a valid
	// "lcap2" attestation (V70 Phase 3 / F70-06: 0/absent = never
	// observed or unverified = UNKNOWN — never fabricated, and a legacy
	// pre-V70.3 daemon without the attest never looks verified).
	// Distinct from CapacityDL/UL (load).
	LinkCapacityDL float64 `json:"link_capacity_dl,omitempty"`
	LinkCapacityUL float64 `json:"link_capacity_ul,omitempty"`
	// V70 Phase 3 (F70-09): per-direction evidence freshness for the
	// estimates — the unix seconds of the last material corroboration
	// (from the same lcap2-attested heartbeat). 0 = estimate without a
	// recorded freshness (treated as stale by the qualification).
	LinkObservedDL int64 `json:"link_observed_dl,omitempty"`
	LinkObservedUL int64 `json:"link_observed_ul,omitempty"`
	// EncPub (P0-C) is the node's X25519 public-key half (64 hex)
	// derived from the durable identity seed. The Controller seals
	// privileged admin task envelopes to this key; it is bound into the
	// enrollment binder and proof signature so a substituted key cannot
	// pass enrollment.
	EncPub string `json:"enc_pub,omitempty"`
	// V61 native WireGuard overlay (additive, controller-signed through
	// this record — the ONLY way a peer ever becomes authorized):
	//   WgPub     — the node's WireGuard Curve25519 public key (base64,
	//               32 bytes; independent of the ed25519 identity, so key
	//               rotation never changes NodeID)
	//   WgIP      — the controller-allocated virtual tunnel IP (/32,
	//               durable per member, never touching host routing)
	//   WgEndpoint— the best-known direct UDP endpoint candidate for the
	//               overlay (controller-relay-observed when fresh, else
	//               the node's STUN self-observation; advisory)
	//   WgRelay   — the member accepts encrypted-datagram relay frames
	//               (the controller enables it by default)
	WgPub      string `json:"wg_pub,omitempty"`
	WgIP       string `json:"wg_ip,omitempty"`
	WgEndpoint string `json:"wg_endpoint,omitempty"`
	WgRelay    bool   `json:"wg_relay,omitempty"`
	// V62 WG-SEC-02: the member's controller-issued relay frame key
	// (base64, 32 bytes; random, generated at first wg_pub acceptance).
	// It rides ONLY this controller-signed record — member-to-member
	// distribution, outsiders never see it. It AUTHENTICATES the member's
	// relay frames (HMAC); it is NOT the WireGuard private key and cannot
	// decrypt anything. Empty = not yet issued (older controller).
	WgRelayKey string `json:"wg_rkey,omitempty"`
	// V65 WGR3 (Workstream C): the member's ED25519 relay-SIGN public key
	// (base64, 32 bytes; generated LOCALLY by the node — the private half
	// never leaves it; carried here heartbeat-by-heartbeat and distributed
	// ONLY inside this controller-signed record). It verifies the member's
	// WGR3 relay frames; possession of the private half is proven by every
	// validly-signed frame. Replaces the WGR2 trust model where every
	// member held every other member's HMAC key (any member could forge
	// another member's relay identity). Empty = pre-V65 binary (the
	// rolling-upgrade window: WGR2 still applies toward/from it).
	WgRelaySignPub string `json:"wg_rsig_pub,omitempty"`
}

// ShortFingerprint returns the first 8 hex chars of the fingerprint for
// human display ("NodeName/ab12cd34") — display only, never auth.
func (m Member) ShortFingerprint() string {
	s := string(m.ID)
	if len(s) > 10 {
		return s[2:10]
	}
	return s
}

// DisplayName is the dashboard-safe label: NodeName + short fingerprint.
func (m Member) DisplayName() string {
	if m.Name == "" {
		return string(m.ID)
	}
	return m.Name + "/" + m.ShortFingerprint()
}

// Policy is the signed central policy document.
type Policy struct {
	NetworkID     string   `json:"network_id"`
	Revision      int64    `json:"revision"`
	ValidAfter    int64    `json:"valid_after"`
	ValidUntil    int64    `json:"valid_until"`
	MaxMembers    int      `json:"max_members"`
	AllowedRoles  []string `json:"allowed_roles"`
	UpdateChannel string   `json:"update_channel"`
}

// Manifest is the signed master/controller announcement (movable master).
type Manifest struct {
	NetworkID    string `json:"network_id"`
	Revision     int64  `json:"revision"`
	MasterAPI    string `json:"master_api"`
	DiscoveryURL string `json:"discovery_url"`
	PublishedAt  int64  `json:"published_at"`
	Policy       Policy `json:"policy"`
}

// SnapshotDoc is the controller-signed authoritative membership snapshot
// served on enroll/sync and gossiped between peers. Signature over the
// canonical JSON of this document is what peers verify before applying.
type SnapshotDoc struct {
	NetworkID string   `json:"network_id"`
	Revision  int64    `json:"revision"` // controller registry revision (monotonic)
	IssuedAt  int64    `json:"issued_at"`
	MasterAPI string   `json:"master_api,omitempty"` // controller location (moves under the same signature, T05)
	Members   []Member `json:"members"`
	// ---- F30/T19 (V7b): independent durable locator revision + bounded
	// fallback locators + approved Guest locator list. LocatorRev is
	// MONOTONIC and INDEPENDENT of Revision: it advances on locator-only
	// changes and manual force re-announcements even when no node joins or
	// leaves. 0 = legacy envelope without locator state (pre-V7b wire
	// compatibility: consumers fall back to Revision-keyed adoption).
	LocatorRev       int64    `json:"locator_rev,omitempty"`
	Fallbacks        []string `json:"fallbacks,omitempty"`          // bounded controller API fallbacks (same signer)
	Guests           []string `json:"guest_locators,omitempty"`     // approved Guest Discovery URLs (F31/T20)
	LocatorExpiresAt int64    `json:"locator_expires_at,omitempty"` // announcement lease end (unix; 0 = none)
	// AdminPub (P0-C) is the Controller ADMINISTRATION signer public
	// key (64 hex) carried inside every controller-signed envelope. A
	// node's root executor pins it as the ONLY authority accepted for
	// privileged task envelopes (separate from the release signer and
	// from Cloudflare credentials). Empty = pre-P0 envelope.
	AdminPub string `json:"admin_pub,omitempty"`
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

// advances reports whether upserting m would actually change the record
// for m.ID (insert, newer epoch, or fresher LastSeen at equal epoch). This
// fixes the Phase-A `changed()` bug that always returned false for existing
// records, so the applied-update count was wrong (F06).
func (r *Registry) advances(m Member) bool {
	cur, ok := r.members[m.ID]
	if !ok {
		return true
	}
	if cur.Health == "revoked" || m.Health == "revoked" {
		return cur.Health != m.Health // tombstone transition is a change
	}
	if m.Epoch != cur.Epoch {
		return m.Epoch > cur.Epoch
	}
	return m.LastSeen.After(cur.LastSeen)
}

// Save persists the registry (durable peer cache / local directory) as
// stateDir/registry.json. Best-effort: the caller decides how visible the
// error must be (the node data plane never depends on it).
func (r *Registry) Save(stateDir string) error {
	b, err := json.Marshal(r.All())
	if err != nil {
		return err
	}
	// V50-S5: durable (fsync) write — the peer cache is recovery state.
	return durable.WriteFileAtomic(filepath.Join(stateDir, "registry.json"), b, 0o600)
}

// LoadRegistry restores a previously persisted registry (durable peer
// cache: a long-offline node still knows its last known members, V3 §4).
func LoadRegistry(stateDir string) (*Registry, error) {
	b, err := os.ReadFile(filepath.Join(stateDir, "registry.json"))
	if os.IsNotExist(err) {
		return NewRegistry(), nil
	}
	if err != nil {
		return nil, err
	}
	var members []Member
	if err := json.Unmarshal(b, &members); err != nil {
		return nil, fmt.Errorf("registry: corrupt %s registry.json: %w", stateDir, err)
	}
	r := NewRegistry()
	for _, m := range members {
		if m.ID != "" {
			r.members[m.ID] = m
		}
	}
	return r, nil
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
