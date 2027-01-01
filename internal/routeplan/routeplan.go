// Package routeplan implements the V15 zero-relay data plane's control
// surface: controller-SIGNED route leases (CONTRACT §0.7 final target;
// operator mandate MASTER_PROMPT_V15 §28).
//
// A route lease is the Swarm's authorization for ONE node to announce the
// shared serving VIP as its own direct serving address (anycast-style).
// The fabric (provider ECMP in production; the LAB fabric agent or a BGP
// session to the provider) selects, PER FLOW, which announcing node serves
// each client connection. Every node terminates and serves its own
// connections directly — the Swarm never forwards another member's
// measurement payload (the V8 ingress-relay remains a distinctly labeled
// INTERMEDIATE mode and is prohibited in the final mode).
//
// Security model (P0 continuity):
//   - leases are ed25519-signed by the Controller identity key and verified
//     against the SAME pinned trust anchor as membership snapshots;
//   - a lease is bound to exactly one NetworkID + NodeID pair (a lease
//     issued for another network/node never applies);
//   - a lease carries a bounded life (ExpiresAt); the node FAILS CLOSED:
//     an expired, revoked or unverifiable lease is withdrawn, never
//     silently kept;
//   - the lease carries only routing metadata (VIP, prefix, iface, weight,
//     revision, nonce) — never measurement payload, never credentials.
package routeplan

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
)

// LeaseVersion is the current route-lease format version.
const LeaseVersion = 1

// LeaseSkewSec is the clock-skew allowance mirrored from the control plane
// (a node with slight skew neither keeps a long-expired lease nor drops a
// fresh one).
const LeaseSkewSec = 300

// Weight bounds for kernel ECMP nexthop weights (iproute2 1..256).
const (
	MinWeight = 1
	MaxWeight = 256
)

// MaxWeightBounded is the CONSERVATIVE cap applied by NormalizeWeight
// (Constitution §7.6 "prefer conservative bounded weights"): the strongest
// node may receive at most a 4:1 flow-share hint versus the weakest ACTIVE
// worker. Unbounded measured-capacity ratios (e.g. 72:1 after a busy node
// keeps its EWMA while peers idle) starve unmeasured-but-healthy workers
// of new flows entirely — reproduced live in the V17 lab (run 4: ALL flows
// hashed to one worker, no multi-worker session possible) and again on CI
// at 16:1 (all 4 upload flows on one worker, p≈62%/session). ECMP
// distributes FLOWS, not bytes: a bounded 4:1 hint preserves honest
// capacity preference while never claiming byte-level fairness; the SIGNED
// WeightDL/WeightUL evidence fields keep the TRUE measured values.
const MaxWeightBounded = 4

// RouteLease is the controller-signed authorization for one node to
// announce the shared serving VIP locally. It rides the existing signed
// maintenance-directive channel (F22/F28 envelope discipline) and is
// durable on the node as stateDir/route_lease.json BEFORE the ack.
type RouteLease struct {
	Version   int    `json:"version"`        // LeaseVersion
	NetworkID string `json:"network_id"`     // binding: exactly the swarm NetworkID
	NodeID    string `json:"node_id"`        // binding: exactly the target node
	VIP       string `json:"vip"`            // shared serving address (dotted quad)
	PrefixLen int    `json:"prefix_len"`     // 32 for a host route VIP
	Iface     string `json:"iface"`          // announce interface ("lo")
	Rev       int64  `json:"rev"`            // per-node monotonic lease revision
	Weight    int    `json:"weight"`         // fabric nexthop weight hint (1..256)
	IssuedAt  int64  `json:"issued_at"`      // unix seconds
	ExpiresAt int64  `json:"expires_at"`     // unix seconds; expiry fails closed
	Nonce     string `json:"nonce"`          // 16 hex random; distinguishes same-rev reissues
	Note      string `json:"note,omitempty"` // bounded operator-visible reason
	// V16-13/V17 §4.4: direction-specific capacity EVIDENCE (advisory,
	// signed): the measured Mbps inputs behind the weight, in tenths
	// (0.1 Mbps). Optional — envelopes without them verify unchanged.
	WeightDL int `json:"weight_dl,omitempty"` // measured download capacity ×10 (0.1 Mbps units)
	WeightUL int `json:"weight_ul,omitempty"` // measured upload capacity ×10 (0.1 Mbps units)
}

// Canonical returns the deterministic byte encoding that is signed.
func (l RouteLease) Canonical() []byte {
	b, _ := json.Marshal(l)
	return b
}

// Validate checks the lease's own coherence (not the signature): version,
// VIP syntax/scope, prefix length, interface name, weight bounds.
func (l RouteLease) Validate() error {
	if l.Version != LeaseVersion {
		return fmt.Errorf("route lease: unsupported version %d", l.Version)
	}
	if err := ValidateVIP(l.VIP, l.PrefixLen); err != nil {
		return err
	}
	if err := ValidateIface(l.Iface); err != nil {
		return err
	}
	if l.Weight < MinWeight || l.Weight > MaxWeight {
		return fmt.Errorf("route lease: weight %d out of bounds [%d..%d]", l.Weight, MinWeight, MaxWeight)
	}
	if l.IssuedAt <= 0 || l.ExpiresAt <= l.IssuedAt {
		return fmt.Errorf("route lease: bad issued/expiry window (%d..%d)", l.IssuedAt, l.ExpiresAt)
	}
	if l.Nonce == "" || len(l.Nonce) > 64 {
		return fmt.Errorf("route lease: nonce missing or oversized")
	}
	return nil
}

// Expired reports whether the lease is past its expiry bound at time now,
// with the shared skew allowance (LeaseSkewSec).
func (l RouteLease) Expired(now int64) bool {
	if l.ExpiresAt <= 0 {
		return true // no expiry bound can never mean "forever"
	}
	return now-l.ExpiresAt > LeaseSkewSec
}

// BoundTo verifies the lease is addressed to this network and node.
func (l RouteLease) BoundTo(networkID, nodeID string) error {
	if l.NetworkID == "" || l.NetworkID != networkID {
		return fmt.Errorf("route lease: bound to network %q, not this network", l.NetworkID)
	}
	if l.NodeID == "" || l.NodeID != nodeID {
		return fmt.Errorf("route lease: bound to node %q, not this node", l.NodeID)
	}
	return nil
}

// LeaseEnvelope is the signed transport form (mirrors swarm.Signed so the
// node verifies with the same pinned-anchor Verify path without importing
// the swarm package here — routeplan stays dependency-free).
type LeaseEnvelope struct {
	Payload []byte `json:"payload"` // canonical RouteLease JSON
	Sig     []byte `json:"sig"`     // ed25519 signature over Payload
	KeyID   string `json:"key_id,omitempty"`
}

// SignLease signs the canonical lease encoding with the controller's
// ed25519 identity key.
func SignLease(priv ed25519.PrivateKey, l RouteLease) (LeaseEnvelope, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return LeaseEnvelope{}, fmt.Errorf("route lease: signer key is not ed25519")
	}
	if err := l.Validate(); err != nil {
		return LeaseEnvelope{}, err
	}
	payload := l.Canonical()
	return LeaseEnvelope{
		Payload: payload,
		Sig:     ed25519.Sign(priv, payload),
		KeyID:   hex.EncodeToString(priv.Public().(ed25519.PublicKey)[:8]),
	}, nil
}

// VerifyLease checks the envelope signature against the pinned controller
// public key and returns the parsed lease. Signature failure is an error;
// callers apply further checks (Validate/BoundTo/Expired).
func VerifyLease(pub ed25519.PublicKey, env LeaseEnvelope) (RouteLease, error) {
	var l RouteLease
	if len(pub) != ed25519.PublicKeySize {
		return l, fmt.Errorf("route lease: anchor key is not ed25519")
	}
	if len(env.Payload) == 0 || len(env.Sig) != ed25519.SignatureSize {
		return l, fmt.Errorf("route lease: malformed envelope")
	}
	if !ed25519.Verify(pub, env.Payload, env.Sig) {
		return l, fmt.Errorf("route lease: signature verification failed")
	}
	if err := json.Unmarshal(env.Payload, &l); err != nil {
		return l, fmt.Errorf("route lease: unparseable payload")
	}
	if err := l.Validate(); err != nil {
		return l, err
	}
	return l, nil
}

// ValidateVIP enforces a strictly-typed serving VIP: IPv4, global unicast
// scope (TEST-NET ranges used by the LAB pass; loopback/multicast/link-local
// can never be an announcement VIP) and a sane prefix length.
func ValidateVIP(vip string, prefixLen int) error {
	ip := net.ParseIP(strings.TrimSpace(vip))
	if ip == nil || ip.To4() == nil {
		return fmt.Errorf("route lease: VIP %q is not an IPv4 address", vip)
	}
	if prefixLen < 8 || prefixLen > 32 {
		return fmt.Errorf("route lease: prefix length %d out of bounds [8..32]", prefixLen)
	}
	v4 := ip.To4()
	if v4.IsLoopback() || v4.IsMulticast() || v4.IsLinkLocalUnicast() || v4.IsUnspecified() || v4.Equal(net.IPv4bcast) {
		return fmt.Errorf("route lease: VIP %q is not a global unicast address", vip)
	}
	return nil
}

// ValidateIface enforces a closed interface-name shape (no shell metas,
// no path separators — the name is passed to a strictly typed executor op).
func ValidateIface(iface string) error {
	if iface == "" {
		return fmt.Errorf("route lease: interface name missing")
	}
	if len(iface) > 15 { // linux IFNAMSIZ
		return fmt.Errorf("route lease: interface name %q too long", iface)
	}
	for _, c := range iface {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-' || c == '@') {
			return fmt.Errorf("route lease: interface name %q has invalid characters", iface)
		}
	}
	return nil
}

// NormalizeWeight maps measured node capacity (Mbps, DIRECTION-
// INDEPENDENT inputs) to a bounded fabric nexthop weight (V16-13).
//
// Policy (capacity-aware, conservative):
//   - the weight follows the WEAKER direction: min(capDL, capUL). ECMP
//     distributes FLOWS, not bytes, and both DL and UL flows hash onto
//     the same nexthop set — a node strong in one direction only must not
//     receive a share its other direction cannot carry (the audit's
//     "overloading a low-capacity node because it is available");
//   - unknown/zero capacity maps to the minimum weight (a healthy node
//     is never excluded for lacking a measurement yet — the fail-safe
//     floor, not a claim of parity);
//   - 10 Mbps per step, capped at MaxWeightBounded (16:1 max spread —
//     conservative bounded weights, Constitution §7.6).
func NormalizeWeight(capDL, capUL float64) int {
	c := capDL
	if capUL < c {
		c = capUL // V16-13: the weaker direction bounds the share
	}
	if c <= 0 {
		return MinWeight
	}
	w := int(c/10.0) + 1 // 10 Mbps per step; >=1 always
	if w < MinWeight {
		w = MinWeight
	}
	if w > MaxWeightBounded {
		w = MaxWeightBounded
	}
	return w
}

// NormalizeHeadroom maps a node's AVAILABLE capacity (link-capacity
// estimate minus current load, per direction, clamped at 0) to a bounded
// serving weight — V70 P0.4: the route lease weight follows HEADROOM, not
// utilization. Under the old NormalizeWeight(capDL, capUL) call the input
// was the load EWMA, which INVERTED the truth: a busy node grew its weight
// the busier it got, and an idle capable node sat at the floor. Headroom
// restores the intended semantics: the node with the most demonstrably
// spare weaker-direction capacity receives the largest share. A node
// whose capability has never been observed (estimate 0 — including every
// daemon from before this field existed) honestly maps to MinWeight.
func NormalizeHeadroom(linkDL, loadDL, linkUL, loadUL float64) int {
	hd := linkDL - loadDL
	hu := linkUL - loadUL
	if hd < 0 {
		hd = 0
	}
	if hu < 0 {
		hu = 0
	}
	return NormalizeWeight(hd, hu)
}

// NormalizeHeadroomDL is the direction-specific variant (V65-8.2
// semantics preserved): a DL steering lease's weight follows the node's
// available DL capacity (estimate − load), clamped at 0.
func NormalizeHeadroomDL(linkDL, loadDL float64) int {
	hd := linkDL - loadDL
	if hd < 0 {
		hd = 0
	}
	return NormalizeWeightDL(hd)
}

// NormalizeWeightDL maps a node's measured DOWNLOAD capacity (Mbps) to a
// bounded serving weight for DIRECTION-SPECIFIC serving authority (V65-8.2:
// the scheduler is direction-aware — a C-3′ steering lease authorizes DL
// serving, so its weight follows the node's measured DL capacity, not the
// weaker-direction bound of the bidirectional V15 route lease). Same
// conservative floor/cap policy as NormalizeWeight: unknown/zero capacity
// maps to the minimum weight; 10 Mbps per step, capped at MaxWeightBounded.
func NormalizeWeightDL(capDL float64) int {
	c := capDL
	if c <= 0 {
		return MinWeight
	}
	w := int(c/10.0) + 1 // 10 Mbps per step; >=1 always
	if w < MinWeight {
		w = MinWeight
	}
	if w > MaxWeightBounded {
		w = MaxWeightBounded
	}
	return w
}

// NewNonce returns a fresh 16-hex lease nonce.
func NewNonce() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// LeaseRecord is the node's durable lease state (stateDir/route_lease.json,
// written atomically BEFORE the directive ack advances — the same
// durable-before-ack contract as maintenance.json).
type LeaseRecord struct {
	Applied   bool          `json:"applied"` // VIP currently announced locally
	Lease     RouteLease    `json:"lease"`
	Envelope  LeaseEnvelope `json:"envelope,omitempty"` // the signed form (for re-verification on restart)
	AppliedAt int64         `json:"applied_at,omitempty"`
}

// Withdrawal reasons for the fail-closed state machine.
const (
	ReasonExpired       = "lease expired"
	ReasonRevoked       = "lease withdrawn by controller"
	ReasonUnverif       = "lease failed verification"
	ReasonNotBound      = "lease not bound to this node/network"
	ReasonApplyError    = "local route application failed"
	ReasonWithdrawError = "local route withdrawal failed (fail-visible, directive stays pending)"
)

// FreshLeaseTTL is the default controller-side lease lifetime when no
// explicit operator TTL is configured. It is a multiple of the default
// heartbeat cadence (30s): one lost heartbeat can never expire a healthy
// node's lease, while a controller outage still fails closed within
// minutes, never hours.
const FreshLeaseTTL = 240 // seconds

// RefreshWithin returns the refresh point: the controller re-issues a
// lease when less than half its life remains (seconds before expiry at
// which a refresh is due).
func RefreshWithin(ttl int64) int64 {
	if ttl <= 0 {
		ttl = FreshLeaseTTL
	}
	return ttl / 2
}

// LeaseStateSnapshot is the diagnostic view served by the node status
// (never a secret).
type LeaseStateSnapshot struct {
	Announced bool   `json:"announced"`
	VIP       string `json:"vip,omitempty"`
	Rev       int64  `json:"rev,omitempty"`
	Weight    int    `json:"weight,omitempty"`
	ExpiresAt int64  `json:"expires_at,omitempty"`
	LastNote  string `json:"last_note,omitempty"`
}

// Snapshot returns the snapshot view of the lease record.
func (r LeaseRecord) Snapshot() LeaseStateSnapshot {
	if !r.Applied {
		return LeaseStateSnapshot{}
	}
	return LeaseStateSnapshot{
		Announced: true,
		VIP:       r.Lease.VIP,
		Rev:       r.Lease.Rev,
		Weight:    r.Lease.Weight,
		ExpiresAt: r.Lease.ExpiresAt,
		LastNote:  r.Lease.Note,
	}
}

// HumanLife renders the lease life for logs.
func (r LeaseRecord) HumanLife(now time.Time) string {
	if !r.Applied {
		return "no active lease"
	}
	d := time.Until(time.Unix(r.Lease.ExpiresAt, 0))
	return fmt.Sprintf("VIP %s rev %d weight %d (expires in ~%ds)", r.Lease.VIP, r.Lease.Rev, r.Lease.Weight, int(d.Seconds()))
}
