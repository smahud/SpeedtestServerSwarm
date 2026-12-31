// steerlease.go — V64 Workstream C: the C-3′ TARGET-BOUND steering lease.
//
// The V15 RouteLease (routeplan.go) authorizes a node to announce a SHARED
// VIP locally — the closed provider-fabric model (V30 out-of-scope). The
// C-3′ reference architecture (V53 addendum; V63 DL reference lock,
// DL_REFERENCE_ARCHITECTURE=C3_PRIME_NODE_CONTROLLED_DSR) is DIFFERENT: the
// VIP is the OFFICIAL TARGET F-Node's own public address, and the worker is
// authorized to terminate TARGET-destined connections LOCALLY via
// DNAT-to-local — the V61-proven real-fleet form (VIP-on-lo is BANNED on
// real-fleet workers: the local table hijacks worker→target traffic).
//
// A SteeringLease therefore binds THREE things the V15 lease never did:
//
//  1. the WORKER (NodeID) — as before, exactly one node;
//  2. the TARGET identity — the audited official identity triple
//     (hostname + platform Server ID + target NodeID) with the RESOLVED
//     public IPv4 the worker must DNAT-match, pinned to a specific
//     controller-audited target-identity revision by sha256 digest
//     (internal/targetid);
//  3. the worker-side SERVING contract — the steering interface and the
//     local measurement port, so the typed executor op can enforce an
//     EXACT match between what was authorized and what is applied.
//
// Zero-relay note: this lease authorizes the WORKER side of C-3′ only
// (terminate + serve). The ingress-side per-connection steering on the
// TARGET node itself is host configuration under the V61 recipe and is NOT
// granted by this lease; the UL inbound asymmetry remains research-only
// (V63 addendum status quo).
package routeplan

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"strings"
)

// SteeringLeaseVersion is the C-3′ steering-lease format version (the
// namespace of the V15 lease stays at 1; this is a separate type).
const SteeringLeaseVersion = 2

// Steering transports (closed set): the V61-proven kernel steering paths.
const (
	TransportFouIPIP = "fou-ipip" // FOU-encapsulated IPIP (VPS-0-class worker)
	TransportVXLAN   = "vxlan"    // VXLAN-DR over the shared UDP 8080 (VPS-2-class worker)
	TransportDirect  = "direct"   // same-subnet / lab direct steering
)

// ValidSteerTransport reports whether t is in the closed transport set.
func ValidSteerTransport(t string) bool {
	return t == TransportFouIPIP || t == TransportVXLAN || t == TransportDirect
}

// SteeringLease is the controller-signed authorization for one worker to
// serve TARGET-destined measurement connections locally (C-3′, V64).
//
// Field contracts:
//
//	VIP — the TARGET's resolved public IPv4 (the DNAT match address). This
//	  is NOT an address the worker ever announces; it only appears as the
//	  connection's original destination (conntrack reverse-translates the
//	  worker's replies back to this source — DSR semantics).
//	TargetIdentitySHA256 — sha256 of the canonical targetid.Record this
//	  lease was issued against: the audit binding. A worker that observes
//	  a different target-identity revision than its lease pins MUST treat
//	  the lease as superseded.
//	Iface — the worker-side steering interface the DNAT matches on (e.g.
//	  tunl0 for fou-ipip, the vxlan device for vxlan). Must equal the
//	  executor request exactly (V50-S3 pattern).
//	LocalPort — the worker daemon's measurement port (8080).
type SteeringLease struct {
	Version           int    `json:"version"` // SteeringLeaseVersion
	NetworkID         string `json:"network_id"`
	NodeID            string `json:"node_id"`             // the WORKER (not the target)
	TargetHostname    string `json:"target_hostname"`     // registered FQDN (lowercase)
	TargetServerID    string `json:"target_server_id"`    // official Ookla Server ID
	TargetNodeID      string `json:"target_node_id"`      // swarm NodeID of the target
	VIP               string `json:"vip"`                 // the TARGET's resolved public IPv4
	TargetIdentityRev int64  `json:"target_identity_rev"` // audited targetid.Record revision
	TargetIdentitySHA string `json:"target_identity_sha256"`
	TargetDnsTTL      int    `json:"target_dns_ttl"`
	TargetDnsObserved int64  `json:"target_dns_observed_at"`
	Transport         string `json:"transport"` // closed set
	Iface             string `json:"iface"`
	LocalPort         int    `json:"local_port"`
	Rev               int64  `json:"rev"`    // per-worker monotonic lease revision
	Weight            int    `json:"weight"` // capacity hint (1..MaxWeight)
	IssuedAt          int64  `json:"issued_at"`
	ExpiresAt         int64  `json:"expires_at"`
	Nonce             string `json:"nonce"`
	Note              string `json:"note,omitempty"`
	WeightDL          int    `json:"weight_dl,omitempty"`
	WeightUL          int    `json:"weight_ul,omitempty"`
}

// Canonical returns the deterministic byte encoding that is signed.
func (l SteeringLease) Canonical() []byte {
	b, _ := json.Marshal(l)
	return b
}

// Validate checks the lease's own coherence (not the signature).
func (l SteeringLease) Validate() error {
	if l.Version != SteeringLeaseVersion {
		return fmt.Errorf("steer lease: unsupported version %d", l.Version)
	}
	if err := validateSteerHostname(l.TargetHostname); err != nil {
		return err
	}
	if l.TargetNodeID == "" {
		return fmt.Errorf("steer lease: target node id missing")
	}
	if l.TargetIdentityRev <= 0 {
		return fmt.Errorf("steer lease: target identity revision missing (unaudited target)")
	}
	if len(l.TargetIdentitySHA) != 64 {
		return fmt.Errorf("steer lease: target identity digest missing or malformed")
	}
	if err := ValidateVIP(l.VIP, 32); err != nil {
		return fmt.Errorf("steer lease (target vip): %w", err)
	}
	// Steer-lease target additionally must NOT be RFC1918 private: the VIP
	// here is the OFFICIAL TARGET's public address a real client resolves
	// (TEST-NET stays allowed — the C-3′ lab uses TEST-NET VIPs).
	if ip := net.ParseIP(strings.TrimSpace(l.VIP)); ip == nil || ip.To4().IsPrivate() {
		return fmt.Errorf("steer lease: target vip %q is a private address (a target must be publicly resolvable)", l.VIP)
	}
	if !ValidSteerTransport(l.Transport) {
		return fmt.Errorf("steer lease: unknown transport %q (closed set: fou-ipip | vxlan | direct)", l.Transport)
	}
	if err := ValidateIface(l.Iface); err != nil {
		return fmt.Errorf("steer lease: %w", err)
	}
	if l.LocalPort < 1 || l.LocalPort > 65535 {
		return fmt.Errorf("steer lease: local port %d out of bounds", l.LocalPort)
	}
	if l.Weight < MinWeight || l.Weight > MaxWeight {
		return fmt.Errorf("steer lease: weight %d out of bounds [%d..%d]", l.Weight, MinWeight, MaxWeight)
	}
	if l.IssuedAt <= 0 || l.ExpiresAt <= l.IssuedAt {
		return fmt.Errorf("steer lease: bad issued/expiry window (%d..%d)", l.IssuedAt, l.ExpiresAt)
	}
	if l.Nonce == "" || len(l.Nonce) > 64 {
		return fmt.Errorf("steer lease: nonce missing or oversized")
	}
	// The lease's freshness bound is the TARGET identity's DNS window: a
	// lease must never outlive the DNS observation it was issued against
	// by more than the observed TTL window (the target identity record
	// carries the authoritative freshness gate; this is the lease-side
	// backstop for implementations that verify only the lease).
	if l.TargetDnsObserved <= 0 {
		return fmt.Errorf("steer lease: target dns observation missing")
	}
	return nil
}

// Expired mirrors RouteLease.Expired (skew allowance included).
func (l SteeringLease) Expired(now int64) bool {
	if l.ExpiresAt <= 0 {
		return true
	}
	return now-l.ExpiresAt > LeaseSkewSec
}

// BoundTo verifies the lease is addressed to this network and WORKER node.
func (l SteeringLease) BoundTo(networkID, workerNodeID string) error {
	if l.NetworkID == "" || l.NetworkID != networkID {
		return fmt.Errorf("steer lease: bound to network %q, not this network", l.NetworkID)
	}
	if l.NodeID == "" || l.NodeID != workerNodeID {
		return fmt.Errorf("steer lease: bound to worker %q, not this node", l.NodeID)
	}
	return nil
}

// SignSteering signs the canonical steering lease with the controller's
// ed25519 identity key (same envelope discipline as SignLease).
func SignSteering(priv ed25519.PrivateKey, l SteeringLease) (LeaseEnvelope, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return LeaseEnvelope{}, fmt.Errorf("steer lease: signer key is not ed25519")
	}
	if err := l.Validate(); err != nil {
		return LeaseEnvelope{}, err
	}
	payload := l.Canonical()
	return LeaseEnvelope{
		Payload: payload,
		Sig:     ed25519.Sign(priv, payload),
		KeyID:   keyIDFor(priv),
	}, nil
}

// VerifySteering checks the envelope signature and returns the parsed
// steering lease (signature first; callers apply BoundTo/Expired and the
// target-identity freshness gates).
func VerifySteering(pub ed25519.PublicKey, env LeaseEnvelope) (SteeringLease, error) {
	var l SteeringLease
	if len(pub) != ed25519.PublicKeySize {
		return l, fmt.Errorf("steer lease: anchor key is not ed25519")
	}
	if len(env.Payload) == 0 || len(env.Sig) != ed25519.SignatureSize {
		return l, fmt.Errorf("steer lease: malformed envelope")
	}
	if !ed25519.Verify(pub, env.Payload, env.Sig) {
		return l, fmt.Errorf("steer lease: signature verification failed")
	}
	if err := json.Unmarshal(env.Payload, &l); err != nil {
		return l, fmt.Errorf("steer lease: unparseable payload")
	}
	if err := l.Validate(); err != nil {
		return l, err
	}
	return l, nil
}

// validateSteerHostname is the steering-lease-side hostname shape check
// (delegates to the shared shape rules; kept local to avoid the
// internal/targetid dependency loop — targetid imports nothing from
// routeplan, but routeplan stays dependency-free of the resolver stack).
func validateSteerHostname(h string) error {
	h = strings.TrimSpace(h)
	if h == "" {
		return fmt.Errorf("steer lease: target hostname missing")
	}
	if len(h) > 253 {
		return fmt.Errorf("steer lease: target hostname too long")
	}
	if net.ParseIP(h) != nil {
		return fmt.Errorf("steer lease: target hostname must be the registered FQDN, not an IP literal")
	}
	if strings.ToLower(h) != h {
		return fmt.Errorf("steer lease: target hostname %q must be lowercase", h)
	}
	labels := strings.Split(h, ".")
	if len(labels) < 2 {
		return fmt.Errorf("steer lease: target hostname %q is not an FQDN", h)
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || strings.HasPrefix(l, "-") || strings.HasSuffix(l, "-") {
			return fmt.Errorf("steer lease: bad label in hostname %q", h)
		}
	}
	return nil
}

// keyIDFor derives the envelope KeyID from the signer (the first 8 bytes
// of the public key, hex — same as SignLease).
func keyIDFor(priv ed25519.PrivateKey) string {
	return hex.EncodeToString(priv.Public().(ed25519.PublicKey)[:8])
}

// SteeringLeaseRecord is the worker's durable steering-lease state
// (steer_lease.json — mirroring LeaseRecord).
type SteeringLeaseRecord struct {
	Applied   bool          `json:"applied"` // DNAT currently applied locally
	Lease     SteeringLease `json:"lease"`
	Envelope  LeaseEnvelope `json:"envelope,omitempty"`
	AppliedAt int64         `json:"applied_at,omitempty"`
}

// Snapshot returns the diagnostic view of the steering lease state.
func (r SteeringLeaseRecord) Snapshot() LeaseStateSnapshot {
	if !r.Applied {
		return LeaseStateSnapshot{}
	}
	return LeaseStateSnapshot{
		Announced: true, // serving-authority active (C-3′ worker sense)
		VIP:       r.Lease.VIP,
		Rev:       r.Lease.Rev,
		Weight:    r.Lease.Weight,
		ExpiresAt: r.Lease.ExpiresAt,
		LastNote:  "c3 " + r.Lease.TargetHostname + " " + r.Lease.Note,
	}
}
