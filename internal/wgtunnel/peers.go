package wgtunnel

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"golang.zx2c4.com/wireguard/device"
)

// PeerSpec is one AUTHORIZED overlay peer, derived exclusively from the
// controller-SIGNED membership snapshot (integration converts swarm.Member
// records). A peer without both wg_pub and wg_ip never appears here —
// knowing an address or a public key is never enough (V61 §10).
type PeerSpec struct {
	NodeID        string
	Pub           [KeyLen]byte
	TunnelIP      net.IP
	Candidates    []string // direct UDP endpoint candidates (advertised/observed)
	RelayCap      bool     // the peer advertises relay capability
	HTTPPEndpoint string   // the member's public https endpoint (transport preference map)
}

// peerState is the reconciler's live view of one configured peer.
type peerState struct {
	spec          PeerSpec
	mode          string // "direct" | "relay"
	candIdx       int
	endpoint      string // current IpcSet endpoint string
	failSince     time.Time
	lastHandshake time.Time
	lastActive    time.Time // last successful coordination RPC over the tunnel
	rx, tx        int64
	keepaliveOn   bool
	relayVia      [KeyLen]byte // set when mode == "relay"
}

// peerStats is the per-peer observability row (never a secret).
type peerStats struct {
	NodeID        string    `json:"node_id"`
	PubHex        string    `json:"pub_hex"`
	TunnelIP      string    `json:"tunnel_ip"`
	Mode          string    `json:"mode"` // direct | relay
	Endpoint      string    `json:"endpoint"`
	Connected     bool      `json:"connected"`
	LastHandshake time.Time `json:"last_handshake"`
	RXBytes       int64     `json:"rx_bytes"`
	TXBytes       int64     `json:"tx_bytes"`
	Candidates    int       `json:"candidates"`
}

const (
	maxOverlayPeers   = 256
	handshakeFreshFor = 3 * time.Minute  // WireGuard RejectAfterTime class
	directFailoverIn  = 20 * time.Second // advance to next candidate after this long without a handshake
	keepaliveInterval = 25               // seconds; only for ACTIVE peers (idle paths stay silent)
)

// peerManager owns the wireguard-go peer table. ALL mutations flow through
// the device UAPI (IpcSet) — the same configuration path wg(8) uses, so the
// engine's internal invariants (key uniqueness, AllowedIPs trie) are
// enforced by the engine itself, never by a parallel data structure.
type peerManager struct {
	mu      sync.Mutex
	dev     *device.Device
	bind    *sharedBind
	selfPub [KeyLen]byte
	selfID  string
	peers   map[[KeyLen]byte]*peerState
	byIP    map[string][KeyLen]byte
	relay   [KeyLen]byte // preferred relay peer (zero = none)
	events  func(kind string, fields map[string]any)
}

func newPeerManager(dev *device.Device, bind *sharedBind, selfPub [KeyLen]byte, selfID string, events func(kind string, fields map[string]any)) *peerManager {
	return &peerManager{
		dev:     dev,
		bind:    bind,
		selfPub: selfPub,
		selfID:  selfID,
		peers:   map[[KeyLen]byte]*peerState{},
		byIP:    map[string][KeyLen]byte{},
		events:  events,
	}
}

// Reconcile converges the device peer table to the authorized spec set.
// Idempotent, additive-safe (spec unchanged = no device writes), and
// fail-closed: a spec missing pubkey or tunnel IP is skipped, duplicate
// pubkeys or duplicate tunnel IPs are rejected (first wins), self is never
// configured, and the peer bound respects maxOverlayPeers.
func (m *peerManager) Reconcile(specs []PeerSpec) {
	m.mu.Lock()
	defer m.mu.Unlock()

	seenPub := map[[KeyLen]byte]bool{}
	seenIP := map[string]bool{}
	desired := map[[KeyLen]byte]PeerSpec{}
	relay := [KeyLen]byte{}
	for _, s := range specs {
		if s.NodeID == m.selfID {
			continue
		}
		if s.Pub == m.selfPub {
			continue
		}
		if seenPub[s.Pub] || seenIP[s.TunnelIP.String()] {
			if m.events != nil {
				m.events("wg_peer_conflict", map[string]any{"node_id": s.NodeID})
			}
			continue
		}
		if s.TunnelIP == nil || s.Pub == ([KeyLen]byte{}) {
			continue
		}
		seenPub[s.Pub] = true
		seenIP[s.TunnelIP.String()] = true
		desired[s.Pub] = s
		if s.RelayCap && relay == ([KeyLen]byte{}) {
			relay = s.Pub
		}
	}
	m.relay = relay

	// removals + updates
	var toRemove [][KeyLen]byte
	for pub, st := range m.peers {
		spec, ok := desired[pub]
		if !ok {
			toRemove = append(toRemove, pub)
			continue
		}
		if !st.spec.TunnelIP.Equal(spec.TunnelIP) || len(st.spec.Candidates) != len(spec.Candidates) {
			// structural change: re-add the peer (allowed_ip swap is
			// remove+add in the UAPI model)
			toRemove = append(toRemove, pub)
		}
	}
	for _, pub := range toRemove {
		m.removePeerLocked(pub)
	}
	// additions
	for pub, spec := range desired {
		if _, ok := m.peers[pub]; ok {
			continue
		}
		if len(m.peers) >= maxOverlayPeers {
			if m.events != nil {
				m.events("wg_peer_bound", map[string]any{"max": maxOverlayPeers})
			}
			break
		}
		m.addPeerLocked(spec)
	}
	// stabilization pass: map iteration order is random, so a peer without
	// direct candidates may have been added BEFORE the relay peer existed
	// (relayRouteLocked found nothing). Give every endpoint-less peer its
	// best available path NOW that the full authorized set is installed.
	for _, st := range m.peers {
		if st.endpoint != "" {
			continue
		}
		if len(st.spec.Candidates) > 0 {
			st.mode = "direct"
			st.endpoint = st.spec.Candidates[0]
			m.setEndpointLocked(st)
			continue
		}
		if rEp := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = m.relay
			m.setEndpointLocked(st)
		}
	}
}

// removePeerLocked deletes a peer from the device and the local state.
func (m *peerManager) removePeerLocked(pub [KeyLen]byte) {
	st, ok := m.peers[pub]
	if !ok {
		return
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "public_key=%x\nremove=true\n", pub[:])
	if err := m.dev.IpcSet(sb.String()); err != nil {
		if m.events != nil {
			m.events("wg_peer_remove_error", map[string]any{"error": err.Error()})
		}
		return
	}
	delete(m.byIP, st.spec.TunnelIP.String())
	delete(m.peers, pub)
	if m.events != nil {
		m.events("wg_peer_removed", map[string]any{"node_id": st.spec.NodeID})
	}
}

// addPeerLocked installs one peer with its first direct endpoint candidate
// (or the relay route when no direct candidate exists and a relay is
// available).
func (m *peerManager) addPeerLocked(spec PeerSpec) {
	st := &peerState{spec: spec}
	if len(spec.Candidates) > 0 {
		st.mode = "direct"
		st.endpoint = spec.Candidates[0]
	} else if rEp := m.relayRouteLocked(spec.Pub); rEp != "" {
		st.mode = "relay"
		st.endpoint = rEp
		st.relayVia = m.relay
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "public_key=%x\n", spec.Pub[:])
	if st.endpoint != "" {
		fmt.Fprintf(&sb, "endpoint=%s\n", st.endpoint)
	}
	fmt.Fprintf(&sb, "allowed_ip=%s/32\n", spec.TunnelIP.String())
	sb.WriteString("persistent_keepalive_interval=0\n") // idle until activity (set by health loop)
	if err := m.dev.IpcSet(sb.String()); err != nil {
		if m.events != nil {
			m.events("wg_peer_add_error", map[string]any{"node_id": spec.NodeID, "error": err.Error()})
		}
		return
	}
	m.peers[spec.Pub] = st
	m.byIP[spec.TunnelIP.String()] = spec.Pub
	if m.events != nil {
		m.events("wg_peer_added", map[string]any{"node_id": spec.NodeID, "mode": st.mode})
	}
}

// relayRouteLocked renders the relay-route endpoint string for reaching
// dstPub through the CURRENT preferred relay ("relayHost:port/<dstPubHex>")
// — the bind turns the route into a WGR1 frame addressed to dstPub at send
// time (the relay itself can neither rewrite nor decrypt it).
func (m *peerManager) relayRouteLocked(dstPub [KeyLen]byte) string {
	if m.relay == ([KeyLen]byte{}) || dstPub == m.relay {
		return ""
	}
	rst, ok := m.peers[m.relay]
	if !ok || rst.endpoint == "" || strings.Contains(rst.endpoint, "/") {
		return ""
	}
	return rst.endpoint + "/" + fmt.Sprintf("%x", dstPub[:])
}

// refreshStats pulls the engine's per-peer counters (IpcGet — the standard
// UAPI dump) and applies the direct/relay/keepalive policy. Called by the
// health loop.
func (m *peerManager) refreshStats() {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, err := m.dev.IpcGet()
	if err != nil {
		return
	}
	var cur [KeyLen]byte
	valid := false
	var hsSec, hsNsec int64
	var rx, tx int64
	var endpoint string
	flush := func() {
		if !valid {
			return
		}
		if st, ok := m.peers[cur]; ok {
			if hsSec > 0 {
				st.lastHandshake = time.Unix(hsSec, hsNsec)
			}
			st.rx, st.tx = rx, tx
			if endpoint != "" && st.endpoint == "" {
				st.endpoint = endpoint
			}
			m.applyPolicyLocked(st)
		}
		valid = false
		hsSec, hsNsec, rx, tx, endpoint = 0, 0, 0, 0, ""
	}
	for _, line := range strings.Split(state, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch k {
		case "public_key":
			flush()
			raw, err := decodeHex(v)
			if err == nil && len(raw) == KeyLen {
				copy(cur[:], raw)
				valid = true
			}
		case "endpoint":
			endpoint = v
		case "last_handshake_time_sec":
			fmt.Sscanf(v, "%d", &hsSec)
		case "last_handshake_time_nsec":
			fmt.Sscanf(v, "%d", &hsNsec)
		case "rx_bytes":
			fmt.Sscanf(v, "%d", &rx)
		case "tx_bytes":
			fmt.Sscanf(v, "%d", &tx)
		}
	}
	flush()
}

// applyPolicyLocked enforces the per-peer path policy after stats refresh:
//
//   - connected  = fresh handshake (handshakeFreshFor)
//   - direct peer failing (no handshake since add / since failSince):
//     rotate the endpoint candidate every directFailoverIn; after the LAST
//     candidate, fall back to the relay route (symmetric-NAT class) — the
//     relay path is sticky for the peer's lifetime unless a NEW snapshot
//     changes its candidates (reconcile re-adds it cleanly).
//   - keepalive: 25s ONLY for peers whose coordination traffic is recent
//     (the RPC layer marks activity); idle peers emit NOTHING (a quiet
//     overlay costs zero — scale-lab/CPU discipline).
func (m *peerManager) applyPolicyLocked(st *peerState) {
	connected := time.Since(st.lastHandshake) < handshakeFreshFor
	if connected {
		st.failSince = time.Time{}
		return
	}
	if st.failSince.IsZero() {
		st.failSince = time.Now()
		return
	}
	if time.Since(st.failSince) < directFailoverIn {
		return
	}
	st.failSince = time.Now()
	switch {
	case st.endpoint == "" && len(st.spec.Candidates) > 0:
		// endpoint-less peer that gained candidates since add: start them
		st.mode = "direct"
		st.endpoint = st.spec.Candidates[0]
		m.setEndpointLocked(st)
	case st.endpoint == "":
		// no direct path at all: relay is the only possible route
		if rEp := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = m.relay
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_relay_engaged", map[string]any{"node_id": st.spec.NodeID})
			}
		}
	case st.mode == "direct" && len(st.spec.Candidates) > 0:
		next := st.candIdx + 1
		if next < len(st.spec.Candidates) {
			st.candIdx = next
			st.endpoint = st.spec.Candidates[next]
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_endpoint_rotate", map[string]any{
					"node_id": st.spec.NodeID, "candidate": next + 1, "of": len(st.spec.Candidates)})
			}
			return
		}
		// direct candidates exhausted → relay fallback (never the default
		// while a direct path works; only when every candidate failed)
		if rEp := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = m.relay
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_relay_engaged", map[string]any{"node_id": st.spec.NodeID})
			}
		}
	}
}

// setEndpointLocked rewrites one peer's endpoint through the UAPI. Relay
// routes keep the engine unaware: the endpoint STRING carries the route and
// the bind turns it into a WGR1 frame at send time.
func (m *peerManager) setEndpointLocked(st *peerState) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "public_key=%x\nendpoint=%s\n", st.spec.Pub[:], st.endpoint)
	if err := m.dev.IpcSet(sb.String()); err != nil && m.events != nil {
		m.events("wg_peer_endpoint_error", map[string]any{"node_id": st.spec.NodeID, "error": err.Error()})
	}
}

// setKeepaliveLocked (exported via SetKeepalive) turns a peer's persistent
// keepalive on/off by public key (used by the RPC layer on activity).
func (m *peerManager) setKeepalive(pub [KeyLen]byte, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.peers[pub]
	if !ok || st.keepaliveOn == on {
		return
	}
	st.keepaliveOn = on
	var sb strings.Builder
	fmt.Fprintf(&sb, "public_key=%x\npersistent_keepalive_interval=%d\n", pub[:], keepaliveB(on))
	if err := m.dev.IpcSet(sb.String()); err != nil && m.events != nil {
		m.events("wg_peer_keepalive_error", map[string]any{"error": err.Error()})
	}
}

func keepaliveB(on bool) int {
	if on {
		return keepaliveInterval
	}
	return 0
}

// lookupByIP resolves a configured peer by tunnel IP (RPC layer).
func (m *peerManager) lookupByIP(ip net.IP) (pub [KeyLen]byte, st *peerState, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pub, ok = m.byIP[ip.String()]
	if !ok {
		return pub, nil, false
	}
	return pub, m.peers[pub], true
}

// Stats returns the per-peer observability rows (sorted for stable output).
func (m *peerManager) Stats() []peerStats {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]peerStats, 0, len(m.peers))
	for _, st := range m.peers {
		connected := time.Since(st.lastHandshake) < handshakeFreshFor
		out = append(out, peerStats{
			NodeID:        st.spec.NodeID,
			PubHex:        fmt.Sprintf("%x", st.spec.Pub[:8]),
			TunnelIP:      st.spec.TunnelIP.String(),
			Mode:          st.mode,
			Endpoint:      st.endpoint,
			Connected:     connected,
			LastHandshake: st.lastHandshake,
			RXBytes:       st.rx,
			TXBytes:       st.tx,
			Candidates:    len(st.spec.Candidates),
		})
	}
	return out
}

// Count returns the configured peer count.
func (m *peerManager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.peers)
}

// RelayPub returns the preferred relay public key (zero when none).
func (m *peerManager) RelayPub() [KeyLen]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.relay
}

// authorizedPubs returns the authorized peer public keys (relay service
// forwarding set — same signed-snapshot authorization).
func (m *peerManager) authorizedPubs() [][KeyLen]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([][KeyLen]byte, 0, len(m.peers)+1)
	for pub := range m.peers {
		out = append(out, pub)
	}
	out = append(out, m.selfPub)
	return out
}

// epLookupForRelay adapts peer endpoints for the relay forwarder: the
// device's current (roamed) endpoint for a peer, else its configured one.
// The endpoint string is copied under the lock; resolution happens outside.
func (m *peerManager) epLookupForRelay(pub [KeyLen]byte) *net.UDPAddr {
	m.mu.Lock()
	st, ok := m.peers[pub]
	epStr := ""
	if ok {
		epStr = st.endpoint
	}
	m.mu.Unlock()
	if epStr == "" || strings.Contains(epStr, "/") {
		return nil
	}
	addr, err := net.ResolveUDPAddr("udp", epStr)
	if err != nil {
		return nil
	}
	return addr
}

// peerConnected reports whether the peer has a fresh handshake (a LIVE
// tunnel session — the honest "connected" signal, never process status).
func (m *peerManager) peerConnected(pub [KeyLen]byte) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.peers[pub]
	return ok && time.Since(st.lastHandshake) < handshakeFreshFor
}

// noteActivity records successful coordination traffic for a peer (drives
// the adaptive keepalive: an active path stays NAT-warm, an idle path goes
// fully silent within two keepalive windows).
func (m *peerManager) noteActivity(pub [KeyLen]byte) {
	m.mu.Lock()
	if st, ok := m.peers[pub]; ok {
		st.lastActive = time.Now()
	}
	m.mu.Unlock()
}

// pruneIdleKeepalives turns the persistent keepalive OFF for peers whose
// last coordination activity is older than two keepalive windows (the
// overlay's steady-state cost for idle peers is exactly zero datagrams).
func (m *peerManager) pruneIdleKeepalives() {
	cutoff := time.Now().Add(-2 * keepaliveInterval * time.Second)
	m.mu.Lock()
	var toOff [][KeyLen]byte
	for pub, st := range m.peers {
		if st.keepaliveOn && st.lastActive.Before(cutoff) && !st.lastActive.IsZero() {
			toOff = append(toOff, pub)
		}
	}
	m.mu.Unlock()
	for _, pub := range toOff {
		m.setKeepalive(pub, false)
	}
}
