package wgtunnel

import (
	"crypto/ed25519"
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
	// V62 WG-SEC-02: the member's controller-issued relay key (from the
	// SIGNED snapshot) — authenticates its relay frames. Zero = the member
	// has no relay key yet (older controller); its frames are unverifiable
	// and relay-mode operation degrades to direct-only.
	RelayKey [32]byte
	// V65 WGR3 (Workstream C): the member's ED25519 relay-SIGN public key
	// (from the SIGNED snapshot, field wg_rsig_pub) — verifies its WGR3
	// frames. Nil = the member has not published one (pre-V65 binary or
	// not yet heartbeat-carried); its WGR2 frames still verify, and the
	// send side falls back to WGR2 toward it (rolling upgrade).
	RelaySignPub ed25519.PublicKey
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
	relayVia      [KeyLen]byte  // set when mode == "relay"
	reprobeAfter  time.Duration // V62: direct-path reprobe backoff while in relay mode
	reprobeAt     time.Time     // V62: next permitted direct reprobe
	engineEp      string        // V62: the engine's CURRENT endpoint (IpcGet; roaming detection)
	// V62 fast relay failover: the health loop's authenticated in-tunnel
	// liveness probe state. Two CONSECUTIVE probe failures mark the relay
	// dead (residual handshake freshness would otherwise mask a dead relay
	// for the full 3-minute staleness window); ANY successful in-tunnel RPC
	// clears the mark (recovery — see ObserveRTT/ObserveRTTByName).
	relayProbeDead  bool
	relayProbeFails int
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
	RTTEwmaMS     float64   `json:"rtt_ewma_ms"` // V62: authenticated in-tunnel RPC EWMA (-1 unknown)
	RelayVia      string    `json:"relay_via,omitempty"`
	ProbeDead     bool      `json:"probe_dead,omitempty"` // V62: relay marked dead by the liveness probe (fast failover state)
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
	events  func(kind string, fields map[string]any)

	// V62 Part 8 — intelligent relay state (replaces the V61 single
	// first-candidate global relay): per-destination relay choice,
	// RTT-scored from authenticated in-tunnel measurements.
	rtt          *rttTracker                   // per-peer RPC RTT EWMA (the RTT(A,R) leg)
	relayViews   map[[KeyLen]byte]relayView    // relay pub -> advertised RTT view + load
	relayFor     map[[KeyLen]byte][KeyLen]byte // dst pub -> chosen relay pub
	selfRelayKey [32]byte                      // this node's controller-issued relay key (signed snapshot)
}

func newPeerManager(dev *device.Device, bind *sharedBind, selfPub [KeyLen]byte, selfID string, events func(kind string, fields map[string]any)) *peerManager {
	return &peerManager{
		dev:        dev,
		bind:       bind,
		selfPub:    selfPub,
		selfID:     selfID,
		peers:      map[[KeyLen]byte]*peerState{},
		byIP:       map[string][KeyLen]byte{},
		events:     events,
		rtt:        newRTTTracker(),
		relayViews: map[[KeyLen]byte]relayView{},
		relayFor:   map[[KeyLen]byte][KeyLen]byte{},
	}
}

// ObserveRTT records one authenticated in-tunnel RPC round trip for a peer
// (the RTT(A,R) measurement — the actual coordination path; called by the
// subsystem's RPC call sites). A successful round trip is POSITIVE liveness
// evidence for the path: it clears a stale probe-death mark (relay recovery).
func (m *peerManager) ObserveRTT(pub [KeyLen]byte, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rtt.observe(pub, d)
	if st, ok := m.peers[pub]; ok && st.relayProbeDead {
		st.relayProbeDead = false
		st.relayProbeFails = 0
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
		// V62: NO global relay is chosen here — relay selection is
		// per-destination, RTT-scored, and re-evaluated on failure
		// (pickRelayLocked). The V61 first-candidate global relay is gone.
	}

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
	// direct candidates may have been added BEFORE any relay peer existed
	// (pickRelayLocked found nothing). Give every endpoint-less peer its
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
		if rEp, via := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = via
			m.setEndpointLocked(st)
		}
	}
	// dropped members leave no stale relay state behind
	for dst := range m.relayFor {
		if _, ok := m.peers[dst]; !ok {
			delete(m.relayFor, dst)
		}
	}
	for r := range m.relayViews {
		if _, ok := m.peers[r]; !ok {
			delete(m.relayViews, r)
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
	st := &peerState{spec: spec, reprobeAfter: relayReprobeMin}
	if len(spec.Candidates) > 0 {
		st.mode = "direct"
		st.endpoint = spec.Candidates[0]
	} else if rEp, via := m.relayRouteLocked(spec.Pub); rEp != "" {
		st.mode = "relay"
		st.endpoint = rEp
		st.relayVia = via
		m.relayFor[spec.Pub] = via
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
// dstPub through the best ELIGIBLE relay ("relayHost:port/<dstPubHex>") —
// the bind turns the route into an authenticated relay frame addressed to
// dstPub at send time (the relay can neither rewrite nor decrypt it).
// V62: the relay is chosen PER DESTINATION by RTT score (pickRelayLocked),
// never a fixed global candidate. Returns "" when no eligible relay exists.
func (m *peerManager) relayRouteLocked(dstPub [KeyLen]byte) (route string, via [KeyLen]byte) {
	relay := m.pickRelayLocked(dstPub, [KeyLen]byte{})
	if relay == ([KeyLen]byte{}) {
		return "", relay
	}
	rst, ok := m.peers[relay]
	if !ok || rst.endpoint == "" || strings.Contains(rst.endpoint, "/") {
		// the relay peer itself must be on a DIRECT route — relaying into
		// another relay route would chain (loop prevention)
		return "", [KeyLen]byte{}
	}
	return rst.endpoint + "/" + fmt.Sprintf("%x", dstPub[:]), relay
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
			if endpoint != "" {
				st.engineEp = endpoint
				if st.endpoint == "" {
					st.endpoint = endpoint
				}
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

// applyPolicyLocked enforces the per-peer path policy after stats refresh.
// V62 Part 8 — the full relay lifecycle:
//
//   - connected = fresh handshake (handshakeFreshFor).
//   - DIRECT peer failing: rotate the endpoint candidate every
//     directFailoverIn; after the LAST candidate, engage the RTT-best
//     eligible relay (never the default while a direct path works).
//   - RELAY-mode peer: (a) if the chosen relay itself died (no fresh
//     handshake) → automatic relay replacement (next-best eligible relay,
//     excluding the failed one); (b) periodic direct-path REPROBE with
//     backoff (relayReprobeMin → ×2 → cap relayReprobeMax) — when a direct
//     candidate completes a handshake, the peer RETURNS TO P2P
//     (wg_peer_direct_restored) and the backoff resets; (c) if the engine
//     roamed this peer to a plain direct endpoint on its own (the peer
//     initiated from a new address), the state follows it.
//   - Hysteresis: a WORKING relay is never replaced for a small RTT delta
//     (relaySwitchMargin) — only failure or a decisive improvement moves it.
//   - keepalive: 25s ONLY for peers whose coordination traffic is recent
//     (the RPC layer marks activity); idle peers emit NOTHING.
func (m *peerManager) applyPolicyLocked(st *peerState) {
	connected := time.Since(st.lastHandshake) < handshakeFreshFor
	// V62 fast relay failover: replace a dead relay EVEN WHILE the session
	// still looks live — residual handshake freshness masks the death for
	// up to handshakeFreshFor (3 min), yet no frame can flow through a dead
	// relay. relayPeerDeadLocked demands POSITIVE death evidence (probe
	// mark, or a handshake that existed once and went stale): a relay peer
	// that simply has not handshaked YET is bootstrapping, never dead.
	if st.mode == "relay" && st.relayVia != ([KeyLen]byte{}) {
		if rst, has := m.peers[st.relayVia]; !has || relayPeerDeadLocked(rst) {
			exclude := st.relayVia
			if rEp, via := m.relayRouteExcludedLocked(st.spec.Pub, exclude); rEp != "" {
				st.endpoint = rEp
				st.relayVia = via
				m.relayFor[st.spec.Pub] = via
				m.setEndpointLocked(st)
				if m.events != nil {
					m.events("wg_peer_relay_replaced", map[string]any{"node_id": st.spec.NodeID, "reason": "relay-dead"})
				}
			} else {
				// no live replacement: unpin the destination from the dead
				// relay (the reprobe / re-engage paths below take over)
				m.relayFor[st.spec.Pub] = [KeyLen]byte{}
				st.relayVia = [KeyLen]byte{}
			}
		}
	}
	if connected {
		st.failSince = time.Time{}
		// engine-roamed direct restoration: our IpcSet endpoint was a relay
		// route, but the ENGINE now reports a PLAIN endpoint (the peer
		// initiated direct — roaming). Follow it: the state must tell the
		// truth about the live path.
		if st.mode == "relay" && st.engineEp != "" && !strings.Contains(st.engineEp, "/") {
			m.relayFor[st.spec.Pub] = [KeyLen]byte{}
			st.relayVia = [KeyLen]byte{}
			st.mode = "direct"
			st.endpoint = st.engineEp
			st.reprobeAfter = relayReprobeMin
			if m.events != nil {
				m.events("wg_peer_direct_restored", map[string]any{"node_id": st.spec.NodeID, "via": "roaming"})
			}
		}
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
		if rEp, via := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = via
			m.relayFor[st.spec.Pub] = via
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_relay_engaged", map[string]any{"node_id": st.spec.NodeID})
			}
		}
	case st.mode == "relay":
		// relay path failing: FIRST check whether the chosen relay itself
		// died (replace it, excluding the failed one), THEN honor the
		// bounded direct reprobe.
		rst, hasRelay := m.peers[st.relayVia]
		// a relay is DEAD on positive evidence only: the probe mark (fast
		// failover — set within seconds of the relay becoming unreachable,
		// via the authenticated in-tunnel liveness probe) or an established
		// handshake that went stale. The failing candidate must be replaced
		// at the failover cadence, never kept.
		relayDead := !hasRelay || relayPeerDeadLocked(rst)
		if relayDead {
			exclude := st.relayVia
			if rEp, via := m.relayRouteExcludedLocked(st.spec.Pub, exclude); rEp != "" {
				st.endpoint = rEp
				st.relayVia = via
				m.relayFor[st.spec.Pub] = via
				m.setEndpointLocked(st)
				if m.events != nil {
					m.events("wg_peer_relay_replaced", map[string]any{"node_id": st.spec.NodeID})
				}
				return
			}
			// no replacement relay available → drop to direct reprobe
			// (falls into the reprobe branch below) or endpoint-less.
			m.relayFor[st.spec.Pub] = [KeyLen]byte{}
			st.relayVia = [KeyLen]byte{}
		}
		if len(st.spec.Candidates) > 0 && (st.reprobeAt.IsZero() || !time.Now().Before(st.reprobeAt)) {
			// direct-path reprobe (bounded, with backoff): rotate to the
			// next untried candidate and schedule the following probe with
			// the grown interval. A fresh handshake restores P2P (above).
			st.mode = "direct"
			st.candIdx = (st.candIdx + 1) % len(st.spec.Candidates)
			st.endpoint = st.spec.Candidates[st.candIdx]
			if st.reprobeAfter < relayReprobeMax {
				st.reprobeAfter *= 2
				if st.reprobeAfter > relayReprobeMax {
					st.reprobeAfter = relayReprobeMax
				}
			}
			st.reprobeAt = time.Now().Add(st.reprobeAfter)
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_direct_reprobe", map[string]any{
					"node_id": st.spec.NodeID, "next_in": st.reprobeAfter.String()})
			}
			return
		}
		// reprobe not due yet and relay not dead: re-render the route
		// against the relay's CURRENT endpoint (roaming relay → fresh route)
		if hasRelay && rst.endpoint != "" && !strings.Contains(rst.endpoint, "/") {
			fresh := rst.endpoint + "/" + fmt.Sprintf("%x", st.spec.Pub[:])
			if fresh != st.endpoint {
				st.endpoint = fresh
				m.setEndpointLocked(st)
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
		if rEp, via := m.relayRouteLocked(st.spec.Pub); rEp != "" {
			st.mode = "relay"
			st.endpoint = rEp
			st.relayVia = via
			m.relayFor[st.spec.Pub] = via
			st.reprobeAt = time.Now().Add(st.reprobeAfter)
			m.setEndpointLocked(st)
			if m.events != nil {
				m.events("wg_peer_relay_engaged", map[string]any{"node_id": st.spec.NodeID})
			}
		}
	}
}

// relayPeerDeadLocked reports whether the relay peer rst is dead RIGHT NOW,
// on POSITIVE evidence only (the caller holds m.mu):
//
//   - probe-marked dead — the health loop's authenticated in-tunnel liveness
//     probe failed relayProbeFailsMax times consecutively (fast failover:
//     seconds, not the 3-minute handshake staleness window);
//   - a handshake that existed once and went stale.
//
// A relay peer whose handshake is still ZERO is BOOTSTRAPPING, not dead —
// treating it as dead would tear down fresh routes at startup (the warmup
// ping has simply not completed yet).
func relayPeerDeadLocked(rst *peerState) bool {
	if rst.lastHandshake.IsZero() {
		return false
	}
	if rst.relayProbeDead {
		return true
	}
	return time.Since(rst.lastHandshake) > handshakeFreshFor
}

// markRelayProbe records one outcome of the health loop's authenticated
// in-tunnel liveness probe against an in-use relay. relayProbeFailsMax
// CONSECUTIVE failures mark the relay dead (replacement follows at the next
// policy pass); a success resets the failure count and clears the mark
// (recovery). Every successful in-tunnel RPC ALSO clears the mark (see
// ObserveRTT/ObserveRTTByName) — a mark can only persist on a relay no
// coordination path can currently reach.
func (m *peerManager) markRelayProbe(pub [KeyLen]byte, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, has := m.peers[pub]
	if !has {
		return
	}
	if ok {
		if st.relayProbeDead || st.relayProbeFails > 0 {
			st.relayProbeDead = false
			st.relayProbeFails = 0
			if m.events != nil {
				m.events("wg_relay_probe_recovered", map[string]any{"node_id": st.spec.NodeID})
			}
		}
		return
	}
	st.relayProbeFails++
	if !st.relayProbeDead && st.relayProbeFails >= relayProbeFailsMax {
		st.relayProbeDead = true
		if m.events != nil {
			m.events("wg_relay_probe_dead", map[string]any{"node_id": st.spec.NodeID})
		}
	}
}

// inUseRelays returns the relays currently carrying at least one route,
// with their tunnel IPs — the health loop's bounded probe set (only in-use
// relays are probed, so the steady-state cost scales with actual relay
// usage, never with fleet size).
func (m *peerManager) inUseRelays() map[[KeyLen]byte]net.IP {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[[KeyLen]byte]net.IP{}
	for _, relay := range m.relayFor {
		if relay == ([KeyLen]byte{}) {
			continue
		}
		if st, ok := m.peers[relay]; ok {
			if _, dup := out[relay]; !dup {
				out[relay] = st.spec.TunnelIP
			}
		}
	}
	return out
}

// relayRouteExcludedLocked is relayRouteLocked with one relay excluded from
// candidacy (automatic relay replacement after failure).
func (m *peerManager) relayRouteExcludedLocked(dstPub, exclude [KeyLen]byte) (route string, via [KeyLen]byte) {
	relay := m.pickRelayLocked(dstPub, exclude)
	if relay == ([KeyLen]byte{}) {
		return "", [KeyLen]byte{}
	}
	rst, ok := m.peers[relay]
	if !ok || rst.endpoint == "" || strings.Contains(rst.endpoint, "/") {
		return "", [KeyLen]byte{}
	}
	return rst.endpoint + "/" + fmt.Sprintf("%x", dstPub[:]), relay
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
		row := peerStats{
			NodeID:        st.spec.NodeID,
			PubHex:        fmtHex8(st.spec.Pub),
			TunnelIP:      st.spec.TunnelIP.String(),
			Mode:          st.mode,
			Endpoint:      st.endpoint,
			Connected:     connected,
			LastHandshake: st.lastHandshake,
			RXBytes:       st.rx,
			TXBytes:       st.tx,
			Candidates:    len(st.spec.Candidates),
			RTTEwmaMS:     m.rtt.value(st.spec.Pub),
			ProbeDead:     st.relayProbeDead,
		}
		if st.mode == "relay" && st.relayVia != ([KeyLen]byte{}) {
			if rst, ok := m.peers[st.relayVia]; ok {
				row.RelayVia = rst.spec.NodeID
			}
		}
		out = append(out, row)
	}
	return out
}

// Count returns the configured peer count.
func (m *peerManager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.peers)
}

// RelayScores renders the current relay-selection table for one
// destination (observability; never a secret).
func (m *peerManager) RelayScores(dstPub [KeyLen]byte) []relayScore {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.relayScoresLocked(dstPub)
}

// SetRelayView stores a relay peer's advertised RTT view (fetched from its
// authenticated status surface by the subsystem's health loop).
func (m *peerManager) SetRelayView(pub [KeyLen]byte, peers map[[KeyLen]byte]float64, load float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.peers[pub]; !ok {
		return // only configured peers carry views
	}
	m.setRelayViewLocked(pub, peers, load)
}

// RelayViewPeers exports this node's per-peer RTT EWMA for the relay-view
// advertisement (the authenticated status surface reads this).
func (m *peerManager) RelayViewPeers() map[[KeyLen]byte]float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[[KeyLen]byte]float64{}
	for pub := range m.peers {
		if v := m.rtt.value(pub); v >= 0 {
			out[pub] = v
		}
	}
	return out
}

// fmtHex8 renders the first 8 bytes of a public key (display form only).
func fmtHex8(pub [KeyLen]byte) string {
	return fmt.Sprintf("%x", pub[:8])
}

// ---- V62 relay-view plumbing (name-indexed helpers; all lock-safe) ----

// ObserveRTTByName records an RTT observation resolved by node ID (the
// warmup pings know the peer by name). Success clears a stale probe-death
// mark on that peer (same liveness semantics as ObserveRTT).
func (m *peerManager) ObserveRTTByName(nodeID string, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for pub, st := range m.peers {
		if st.spec.NodeID == nodeID {
			m.rtt.observe(pub, d)
			if st.relayProbeDead {
				st.relayProbeDead = false
				st.relayProbeFails = 0
			}
			return
		}
	}
}

// PeerRelayCapByNode reports whether a member advertises relay capability.
func (m *peerManager) PeerRelayCapByNode(nodeID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, st := range m.peers {
		if st.spec.NodeID == nodeID {
			return st.spec.RelayCap
		}
	}
	return false
}

// PeerEndpointByNode returns a member's public HTTPS endpoint ("" unknown).
func (m *peerManager) PeerEndpointByNode(nodeID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, st := range m.peers {
		if st.spec.NodeID == nodeID {
			return st.spec.HTTPPEndpoint
		}
	}
	return ""
}

// PeerTunnelIPByNode resolves a member's overlay tunnel IP by node ID (the
// authenticated in-tunnel RPC destination; nil when unknown). V63: the
// relay-view fetch rides the tunnel instead of the public HTTP surface.
func (m *peerManager) PeerTunnelIPByNode(nodeID string) net.IP {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, st := range m.peers {
		if st.spec.NodeID == nodeID {
			return st.spec.TunnelIP
		}
	}
	return nil
}

// RelayViewFreshByNode reports whether a relay peer's fetched view is still
// within the TTL (no refetch needed).
func (m *peerManager) RelayViewFreshByNode(nodeID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for pub, st := range m.peers {
		if st.spec.NodeID == nodeID {
			v, ok := m.relayViews[pub]
			return ok && time.Since(v.at) <= relayViewTTL
		}
	}
	return false
}

// ApplyRelayViewByName stores one relay's advertised view, keyed by the
// remote's node IDs (resolved to OUR pub keys; unknown names are skipped).
func (m *peerManager) ApplyRelayViewByName(relayNodeID string, byName map[string]float64, load *struct {
	Load float64 `json:"load_fraction"`
}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var relayPub *[KeyLen]byte
	for pub, st := range m.peers {
		if st.spec.NodeID == relayNodeID {
			relayPub = &pub
			break
		}
	}
	if relayPub == nil {
		return
	}
	peers := map[[KeyLen]byte]float64{}
	for pub, st := range m.peers {
		if ms, ok := byName[st.spec.NodeID]; ok && ms >= 0 {
			peers[pub] = ms
		}
	}
	l := 0.0
	if load != nil && load.Load > 0 {
		l = load.Load
	}
	m.relayViews[*relayPub] = relayView{peers: peers, at: time.Now(), load: l}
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

// relayKeyFor resolves a member's controller-issued relay key (V62
// WG-SEC-02: the demux verifies inbound relay frames with it). ok=false
// when the member has no key yet (older controller / not authorized).
func (m *peerManager) relayKeyFor(pub [KeyLen]byte) ([32]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if pub == m.selfPub {
		return m.selfRelayKey, m.selfRelayKey != ([32]byte{})
	}
	st, ok := m.peers[pub]
	if !ok || st.spec.RelayKey == ([32]byte{}) {
		return [32]byte{}, false
	}
	return st.spec.RelayKey, true
}

// setSelfRelayKey installs THIS node's relay key (from the signed snapshot's
// own member record; zero = none yet).
func (m *peerManager) setSelfRelayKey(k [32]byte) {
	m.mu.Lock()
	m.selfRelayKey = k
	m.mu.Unlock()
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
