package wgtunnel

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.zx2c4.com/wireguard/device"
)

// WGPortDefault is the UDP port the overlay rides (the product's single
// port — V55 lock; the native plane binds it and the demux shares it).
const WGPortDefault = 8080

// Config assembles the subsystem. Every field the product can derive itself
// is derived — there is NO mandatory new operator input (V61 §B: .env is
// not the place for internal WireGuard configuration; the subsystem owns
// its own state files in the daemon state dir).
type Config struct {
	StateDir     string
	NodeID       string       // canonical swarm NodeID (display/binding only — identity stays ed25519)
	WGPort       int          // default 8080
	Handler      http.Handler // the daemon's EXISTING control surface mux, served verbatim over the tunnel
	RelayCapable bool         // this member accepts relay frames (controller default true)
	Controller   bool         // controller role: allocate tunnel IPs + observe relay endpoints
	Events       func(kind string, fields map[string]any)
	STUNServers  []string      // optional override of the built-in rotation
	HealthEvery  time.Duration // health/policy tick (default 10s; tests tighten it)
}

// Subsystem is the native WireGuard overlay for one daemon.
type Subsystem struct {
	cfg    Config
	km     *KeyManager
	demux  *udpDemux
	bind   *sharedBind
	tun    *virtualTUN
	dev    *device.Device
	router *tunnelRouter
	rpc    *tunnelRPC
	pm     *peerManager
	stun   *stunClient
	relay  *relaySvc
	alloc  *allocator

	// V65 WGR3 (Workstream C): the node's ED25519 relay-SIGN identity
	// (separate file/seed; the PRIVATE half signs outbound WGR3 frames
	// and never leaves this process; the public half is heartbeat-carried
	// into the controller-SIGNED member record).
	rsKM  RelaySignKeys
	rsSet bool

	selfIPMu sync.Mutex
	selfIP   net.IP

	// V62: liveness-ping in-flight guard (warmup + relay probes)
	warmMu   sync.Mutex
	warmBusy map[string]bool

	running atomic.Bool
	closed  chan struct{}
	stop    context.CancelFunc

	// endpoint -> peer pub/tunnelIP map for the agent transport preference
	// (filled by Reconcile via spec.HTTPPEndpoint).
	epMu  sync.Mutex
	epMap map[string]epTarget
}

type epTarget struct {
	pub    [KeyLen]byte
	tunnel net.IP
	nodeID string
}

// New builds (but does not start) the subsystem: keys load-or-create, the
// engine assembles, state initializes. Idempotent per daemon run.
func New(cfg Config) (*Subsystem, error) {
	if cfg.StateDir == "" {
		return nil, fmt.Errorf("wgtunnel: state dir required")
	}
	if cfg.WGPort == 0 {
		cfg.WGPort = WGPortDefault
	}
	km, err := NewKeyManager(cfg.StateDir)
	if err != nil {
		return nil, err
	}
	// V65 WGR3 (Workstream C): load-or-create the relay-sign identity
	// (fail-closed on a corrupt/mis-mode file — the same discipline as the
	// WireGuard identity; the node never mints a second identity over an
	// existing one).
	rsKM, err := LoadOrCreateRelaySignKeys(cfg.StateDir)
	if err != nil {
		return nil, err
	}
	s := &Subsystem{cfg: cfg, km: km, rsKM: rsKM, rsSet: true, closed: make(chan struct{}), epMap: map[string]epTarget{}}
	// Updatable STUN rotation WITHOUT a new .env contract: an operator may
	// drop wg_stun.json {"servers":["host:port",...]} into the state dir
	// (0600); absent/corrupt/empty falls back to the built-in defaults
	// (fail-open advisory, never fatal: STUN is a hint provider).
	if b, err := os.ReadFile(filepath.Join(cfg.StateDir, "wg_stun.json")); err == nil {
		var f struct {
			Servers []string `json:"servers"`
		}
		if json.Unmarshal(b, &f) == nil && len(f.Servers) > 0 {
			if lst, err := NormalizeSTUNList(strings.Join(f.Servers, ",")); err == nil && len(lst) > 0 {
				cfg.STUNServers = lst
			}
		}
	}
	if cfg.Controller {
		s.alloc, err = newAllocator(cfg.StateDir)
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Start brings the overlay up: engine created, private key installed,
// device Up, loops running. The overlay is fully functional but INERT until
// the first controller-signed snapshot is reconciled (no peers configured,
// zero traffic) — a fresh node costs nothing until the controller
// authorizes its peers.
func (s *Subsystem) Start(ctx context.Context) error {
	ctx, s.stop = context.WithCancel(ctx)
	k := s.km.Keys()

	s.demux = newUDPDemux(s.cfg.WGPort, k.Pub)
	s.bind = newSharedBind(s.demux, k.Pub)
	s.tun = newVirtualTUN(tunnelMTU)
	logLevel := device.LogLevelError
	if os.Getenv("STS_WG_DEBUG") == "1" {
		logLevel = device.LogLevelVerbose // operator diagnostics hatch (LAB/diagnostic use)
	}
	logger := device.NewLogger(logLevel, "wireguard: ")
	s.dev = device.NewDevice(s.tun, s.bind, logger)

	// private key via the standard UAPI (the engine clamps and derives)
	ipc := fmt.Sprintf("private_key=%x\n", k.Priv[:])
	if err := s.dev.IpcSet(ipc); err != nil {
		s.dev.Close()
		return fmt.Errorf("wgtunnel: engine key: %w", err)
	}
	if err := s.dev.Up(); err != nil {
		s.dev.Close()
		return fmt.Errorf("wgtunnel: engine up: %w", err)
	}
	s.tun.up()

	s.router = newTunnelRouter(nil) // ownIP set on first snapshot (SetSelfIP)
	s.rpc = newTunnelRPC(s.tun, s.router, s.cfg.Handler, s.onActive)
	s.pm = newPeerManager(s.dev, s.bind, k.Pub, s.cfg.NodeID, s.cfg.Events)

	// V65 WGR3 (Workstream C): install THIS node's relay-sign identity —
	// the demux signs outbound frames with the private half (the public
	// half enters the lock-free verification snapshot below, at Reconcile).
	if s.rsSet {
		s.demux.selfRelaySignPriv = s.rsKM.Priv
		s.demux.haveSelfSignKey = true
	}

	if s.cfg.RelayCapable {
		s.relay = newRelaySvc(s.demux, k.Pub)
		s.demux.relay = s.relay
	}
	s.demux.relayEPLook = func(pub [KeyLen]byte) *net.UDPAddr {
		return s.pm.epLookupForRelay(pub)
	}

	// STUN self-observation always runs (bounded cadence; multi-provider
	// rotation; no single-server dependency).
	s.stun = newSTUNClient(s.demux, s.cfg.STUNServers)
	s.demux.stun = s.stun

	// in-tunnel inbound pump: engine-decrypted packets -> router
	go func() {
		for {
			select {
			case p := <-s.tun.rx:
				s.router.consume(p)
			case <-s.closed:
				return
			}
		}
	}()

	go s.stun.loop(s.closed) // bounded self-observation cadence
	go s.healthLoop(ctx)     // stats refresh + path policy + warmup
	s.running.Store(true)
	if s.cfg.Events != nil {
		s.cfg.Events("wg_started", map[string]any{
			"pub": k.PubBase64(), "port": s.cfg.WGPort, "relay": s.cfg.RelayCapable,
		})
	}
	return nil
}

// onActive marks a peer's coordination path active (adaptive keepalive).
func (s *Subsystem) onActive(peerIP net.IP) {
	if pub, _, ok := s.pm.lookupByIP(peerIP); ok {
		s.pm.setKeepalive(pub, true)
		s.pm.noteActivity(pub)
	}
}

// SetSelfIP installs this node's tunnel IP once the controller-signed
// snapshot carries it (the router needs it to validate inbound in-tunnel
// destinations and to source outbound packets).
func (s *Subsystem) SetSelfIP(ip net.IP) {
	if s == nil || ip == nil || ip.To4() == nil {
		return
	}
	s.selfIPMu.Lock()
	cur := s.selfIP
	s.selfIPMu.Unlock()
	if cur != nil && cur.Equal(ip) {
		return
	}
	s.selfIPMu.Lock()
	s.selfIP = append(net.IP(nil), ip.To4()...)
	s.selfIPMu.Unlock()
	s.router.setOwnIP(ip)
	if s.cfg.Events != nil {
		s.cfg.Events("wg_self_ip", map[string]any{"ip": ip.String()})
	}
}

// SelfIP returns the node's tunnel IP (nil before the controller assigns).
// NIL-SAFE (see SelfPubB64).
func (s *Subsystem) SelfIP() net.IP {
	if s == nil {
		return nil
	}
	s.selfIPMu.Lock()
	defer s.selfIPMu.Unlock()
	if s.selfIP == nil {
		return nil
	}
	return append(net.IP(nil), s.selfIP...)
}

// Reconcile converges the overlay to a verified member set (the INTEGRATION
// converts controller-signed swarm members to peerSpecs — this package
// never trusts an unsigned source). The optional selfRelayKey is THIS
// node's controller-issued relay frame key (zero = not yet authorized).
func (s *Subsystem) Reconcile(specs []PeerSpec, selfRelayKey ...[32]byte) {
	if s == nil || !s.running.Load() {
		return
	}
	// refresh endpoint->peer map for the transport preference
	m := make(map[string]epTarget, len(specs))
	for _, sp := range specs {
		if sp.HTTPPEndpoint == "" || sp.TunnelIP == nil {
			continue
		}
		m[sp.HTTPPEndpoint] = epTarget{pub: sp.Pub, tunnel: sp.TunnelIP, nodeID: sp.NodeID}
	}
	s.epMu.Lock()
	s.epMap = m
	s.epMu.Unlock()
	// peers FIRST (the relay's authorized-forwarding set is derived from
	// the configured peer table — configuring it before the peers exist
	// would authorize nothing and silently drop every frame)
	s.pm.Reconcile(specs)
	// V62 WG-SEC-02: relay-key plumbing (self key signs our frames; the
	// per-member keys verify theirs — both from the SIGNED snapshot)
	var key [32]byte
	if len(selfRelayKey) > 0 {
		key = selfRelayKey[0]
	}
	s.pm.setSelfRelayKey(key)
	if s.demux != nil {
		s.demux.selfRelayKey = key
		s.demux.haveSelfKey = key != ([32]byte{})
		s.demux.relayKeys = s.pm.relayKeyFor
		// V65 WGR3: swap the WHOLE relay-SIGN verification snapshot from
		// the controller-SIGNED specs (plus this node's own key — the
		// lock-free copy-on-write map; see demux.go for why this is not a
		// peer-manager callback). A peer absent from the SIGNED records
		// never verifies; a peer without a published key keeps WGR2.
		signMap := map[[KeyLen]byte]ed25519.PublicKey{}
		for _, sp := range specs {
			if sp.RelaySignPub != nil {
				signMap[sp.Pub] = sp.RelaySignPub
			}
		}
		if s.rsSet {
			signMap[s.km.Keys().Pub] = s.rsKM.Pub
		}
		s.demux.setRelaySignPubs(signMap)
	}
	if s.relay != nil {
		s.relay.setAuthorized(s.pm.authorizedPubs())
	}
}

// RelaySignPubB64 returns THIS node's WGR3 relay-sign public key (base64)
// for the agent's heartbeat/enrollment fields — the controller-SIGNED
// member record carries it to every peer. Empty when the overlay is absent
// (the heartbeat then simply does not publish the field).
func (s *Subsystem) RelaySignPubB64() string {
	if s == nil || !s.rsSet {
		return ""
	}
	return s.rsKM.RelaySignPubBase64()
}

// Ready is the swarm.TunnelTransport name for TunnelReady. NIL-SAFE.
func (s *Subsystem) Ready(endpoint string) bool {
	if s == nil {
		return false
	}
	return s.TunnelReady(endpoint)
}

// TunnelReady reports whether the member behind the public HTTPS endpoint
// has a LIVE tunnel session (fresh handshake). The agent uses this for the
// transport preference: tunnel when ready, public path otherwise — an
// instant decision, never a wait (convergence budgets stay intact).
func (s *Subsystem) TunnelReady(endpoint string) bool {
	if s == nil || !s.running.Load() {
		return false
	}
	s.epMu.Lock()
	t, ok := s.epMap[endpoint]
	s.epMu.Unlock()
	if !ok {
		return false
	}
	return s.pm.peerConnected(t.pub)
}

// TunnelCall performs one coordination request over the tunnel to the
// member behind endpoint. Errors never block the caller long: the public
// path is the documented fallback (the subsystem's degraded status shows
// exactly which paths fell back).
func (s *Subsystem) TunnelCall(ctx context.Context, endpoint, path string, body []byte) ([]byte, error) {
	if s == nil || !s.running.Load() {
		return nil, fmt.Errorf("wgtunnel: not running")
	}
	s.epMu.Lock()
	t, ok := s.epMap[endpoint]
	s.epMu.Unlock()
	if !ok {
		return nil, fmt.Errorf("wgtunnel: no tunnel route for %s", endpoint)
	}
	t0 := time.Now()
	status, resp, err := s.rpc.Call(ctx, t.tunnel, http.MethodPost, path, body)
	// V62 Part 8: the RTT(A,B) measurement — every successful in-tunnel RPC
	// feeds the per-peer EWMA (the actual coordination path, authenticated
	// by construction: it IS the tunnel).
	if err == nil {
		s.pm.ObserveRTT(t.pub, time.Since(t0))
	}
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("wgtunnel: tunnel rpc %s: status %d", path, status)
	}
	return resp, nil
}

// healthLoop refreshes engine stats, applies the path policy, prunes idle
// keepalives and warms cold peers with a tiny GET /swarm/v1/health (the
// handshake carries no secrets; it only proves the path).
func (s *Subsystem) healthLoop(ctx context.Context) {
	every := s.cfg.HealthEvery
	if every <= 0 {
		every = 10 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.closed:
			return
		case <-t.C:
		}
		if !s.running.Load() {
			return
		}
		s.pm.refreshStats()
		s.pm.pruneIdleKeepalives()
		s.warmColdPeers(ctx)
		s.probeInUseRelays(ctx)
		s.refreshRelayViews(ctx)
	}
}

// probeInUseRelays runs the bounded authenticated in-tunnel liveness probe
// against every relay that currently carries at least one route (fast
// relay-death detection: residual handshake freshness would otherwise mask
// a dead relay for the full 3-minute staleness window — the CI race job
// proved that failure mode live). The probe rides the ACTUAL coordination
// path (an in-tunnel RPC — the mandate's app-level ping, never ICMP), two
// consecutive failures mark the relay dead, and the next policy pass
// replaces it. Successes feed the RTT(A,R) EWMA, keeping the selection
// score's first leg fresh for exactly the relays in use. Concurrent and
// jittered like warmColdPeers (same anti-phase-lock rationale).
func (s *Subsystem) probeInUseRelays(ctx context.Context) {
	for pub, ip := range s.pm.inUseRelays() {
		if ip == nil {
			continue
		}
		key := "p:" + fmt.Sprintf("%x", pub[:])
		if s.pingInFlight(key) {
			continue
		}
		go func(pub [KeyLen]byte, ip net.IP, key string) {
			defer s.pingDone(key)
			pingJitter()
			cctx, cancel := context.WithTimeout(ctx, relayProbeTimeout)
			defer cancel()
			t0 := time.Now()
			_, _, err := s.rpc.Call(cctx, ip, http.MethodGet, "/swarm/v1/health", nil)
			if err == nil {
				s.pm.ObserveRTT(pub, time.Since(t0))
				s.pm.markRelayProbe(pub, true)
			} else {
				s.pm.markRelayProbe(pub, false)
			}
		}(pub, ip, key)
	}
}

// warmColdPeers sends a bounded liveness ping to peers without a fresh
// handshake (the only background overlay traffic; it establishes the
// on-demand session and rotates candidates via the path policy).
//
// V62 CI root-cause fix: the pings run CONCURRENTLY (one goroutine per
// peer, one in-flight ping per target) with a small random launch jitter.
// The previous serial, tick-blocking form phase-locked the two ends'
// engine handshake initiations (the stretched tick acted as a common
// clock; wireguard-go answers a simultaneous-open with a response computed
// under a REPLACED ephemeral — the interleaved responder role overwrites
// peer.handshake.localEphemeral — so two phase-locked initiators
// invalidate each other's responses indefinitely: observed in CI as 8
// initiations + 8 responses exchanged, zero completions). The RPC ping
// schedule must not defeat the engine's own 334ms retransmit jitter by
// re-arming at the 5s guard boundary with deterministic offsets.
func (s *Subsystem) warmColdPeers(ctx context.Context) {
	for _, st := range s.pm.Stats() {
		if st.Connected {
			continue
		}
		ip := net.ParseIP(st.TunnelIP)
		if ip == nil {
			continue
		}
		key := "w:" + st.NodeID
		if s.pingInFlight(key) {
			continue
		}
		go func(nodeID string, ip net.IP, key string) {
			defer s.pingDone(key)
			pingJitter()
			cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			t0 := time.Now()
			_, _, err := s.rpc.Call(cctx, ip, http.MethodGet, "/swarm/v1/health", nil)
			if err == nil {
				s.pm.ObserveRTTByName(nodeID, time.Since(t0))
			}
		}(st.NodeID, ip, key)
	}
}

// warmupJitterMs bounds the random launch delay of a liveness ping (the
// anti-phase-lock measure; see warmColdPeers).
const warmupJitterMs = 250

// pingJitter sleeps the random launch interval.
func pingJitter() {
	time.Sleep(time.Duration(rand.Intn(warmupJitterMs)) * time.Millisecond)
}

// pingInFlight records a liveness ping launch and reports whether one is
// already running for the target (bounded concurrency: a slow or dead
// target never piles goroutines at the health-loop cadence). pingDone
// releases the slot.
func (s *Subsystem) pingInFlight(key string) bool {
	s.warmMu.Lock()
	defer s.warmMu.Unlock()
	if s.warmBusy[key] {
		return true
	}
	if s.warmBusy == nil {
		s.warmBusy = map[string]bool{}
	}
	s.warmBusy[key] = true
	return false
}

func (s *Subsystem) pingDone(key string) {
	s.warmMu.Lock()
	delete(s.warmBusy, key)
	s.warmMu.Unlock()
}

// refreshRelayViews lazily fetches relay-capable peers' advertised RTT views
// (their per-peer EWMA + frame load) over the AUTHENTICATED IN-TUNNEL RPC —
// the RTT(R,B) leg of the mandate's Path RTT = RTT(A,R) + RTT(R,B) selection.
// V63 (V62-audit finding 2): the fetch previously rode plain HTTP on the
// peer's public status surface with no authentication — an on-path attacker
// could poison the relay-selection inputs (RTT views, load fractions) and
// enumerate fleet topology. It now rides the WireGuard tunnel itself
// (authenticated by construction: tunnel-IP↔pubkey binding from the signed
// snapshot; responses are caller-matched, so replays cannot land), the
// server stamps issued_at and the client refuses stale views, and there is
// NO plain-HTTP fallback (a relay without a fresh handshake is already
// ineligible and unmeasured legs score honestly via rttUnknownPen).
// Bounded: one fetch per relay peer per relayViewEvery, 3s timeout, only
// for peers whose view is stale. Controller-independent (peer-to-peer).
func (s *Subsystem) refreshRelayViews(ctx context.Context) {
	for _, st := range s.pm.Stats() {
		if !s.pm.PeerRelayCapByNode(st.NodeID) {
			continue
		}
		if s.pm.RelayViewFreshByNode(st.NodeID) {
			continue
		}
		key := "rv:" + st.NodeID
		if s.pingInFlight(key) {
			continue
		}
		go func(nodeID, key string) {
			defer s.pingDone(key)
			ip := s.pm.PeerTunnelIPByNode(nodeID)
			if ip == nil {
				return
			}
			pingJitter()
			cctx, cancel := context.WithTimeout(ctx, relayProbeTimeout)
			defer cancel()
			_, body, err := s.rpc.Call(cctx, ip, http.MethodGet, "/swarm/v1/wireguard", nil)
			if err != nil {
				return
			}
			doc, ok := decodeRelayView(body, time.Now())
			if !ok {
				return
			}
			byName := map[string]float64{}
			for _, p := range doc.Peers {
				if p.RTTEwma >= 0 {
					byName[p.NodeID] = p.RTTEwma
				}
			}
			// map node IDs back to pub keys (the view is keyed by name on
			// the wire; we resolve names through our own peer table)
			s.pm.ApplyRelayViewByName(nodeID, byName, doc.Relay)
		}(st.NodeID, key)
	}
}

// relayViewDoc is the subset of the peer status document a relay view is
// built from (IssuedAt added V63 for end-to-end freshness).
type relayViewDoc struct {
	IssuedAt int64 `json:"issued_at"`
	Peers    []struct {
		NodeID  string  `json:"node_id"`
		RTTEwma float64 `json:"rtt_ewma_ms"`
	} `json:"peers"`
	Relay *struct {
		Load float64 `json:"load_fraction"`
	} `json:"relay"`
}

// decodeRelayView parses one peer's status document and reports whether the
// view is fresh enough to apply. A server-issued issued_at older than the
// view TTL is refused (V63 freshness); a ZERO issued_at comes from an older
// peer binary and is accepted, falling back to the client-side apply-time
// freshness bound (rolling-upgrade compatibility).
func decodeRelayView(body []byte, now time.Time) (*relayViewDoc, bool) {
	var d relayViewDoc
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, false
	}
	if d.IssuedAt > 0 && now.Unix()-d.IssuedAt > int64(relayViewTTL/time.Second) {
		return nil, false
	}
	return &d, true
}

// Status is the full observability document (no private key material ever).
type Status struct {
	Running      bool             `json:"running"`
	NodeID       string           `json:"node_id"`
	PubB64       string           `json:"pub_b64"`
	SelfIP       string           `json:"self_ip,omitempty"`
	RelayCapable bool             `json:"relay_capable"`
	PeerCount    int              `json:"peer_count"`
	Peers        []peerStats      `json:"peers"`
	IssuedAt     int64            `json:"issued_at"` // V63: server-issued freshness for relay-view consumers
	STUN         *stunObservation `json:"stun,omitempty"`
	STUNErr      string           `json:"stun_err,omitempty"`
	Relay        *relayStatus     `json:"relay,omitempty"`
	Transport    transportStatus  `json:"transport"`
}

type relayStatus struct {
	Forwarded int64   `json:"forwarded"`
	Dropped   int64   `json:"dropped"`
	CacheLen  int     `json:"cache_entries"`
	AuthLen   int     `json:"authorized"`
	LoadFrac  float64 `json:"load_fraction"` // V62: relay budget utilization (intelligent selection)
}

type transportStatus struct {
	WGIn      int64 `json:"wg_datagrams_in"`
	STUNIn    int64 `json:"stun_in"`
	RelayIn   int64 `json:"relay_in"`
	Sent      int64 `json:"datagrams_sent"`
	SendErr   int64 `json:"send_errors"`
	NoSocket  int64 `json:"no_socket"`
	RPCDrop   int64 `json:"rpc_dropped"`
	RPCServed int64 `json:"rpc_served"`
	InTunDrop int64 `json:"in_tunnel_dropped"`
}

// Status returns the subsystem snapshot for observability surfaces
// (--status, admin routes, reports).
func (s *Subsystem) Status() Status {
	if s == nil {
		return Status{}
	}
	st := Status{
		Running:      s.running.Load(),
		NodeID:       s.cfg.NodeID,
		PubB64:       s.km.PubBase64(),
		RelayCapable: s.cfg.RelayCapable,
		IssuedAt:     time.Now().Unix(),
	}
	if ip := s.SelfIP(); ip != nil {
		st.SelfIP = ip.String()
	}
	if s.pm != nil {
		st.PeerCount = s.pm.Count()
		st.Peers = s.pm.Stats()
	}
	if s.stun != nil {
		_, last, serr := s.stun.status()
		st.STUN = last
		st.STUNErr = serr
	}
	if s.relay != nil {
		fwd, drop, cache, auth := s.relay.snapshot()
		st.Relay = &relayStatus{Forwarded: fwd, Dropped: drop, CacheLen: cache, AuthLen: auth, LoadFrac: s.relay.loadFraction()}
	}
	if s.demux != nil {
		wg, stunIn, relayIn, relayFwd, relayDrop, noSock, sent, sendErr := s.demux.statsSnapshot()
		_ = relayFwd
		_ = relayDrop
		st.Transport = transportStatus{
			WGIn: wg, STUNIn: stunIn, RelayIn: relayIn,
			Sent: sent, SendErr: sendErr, NoSocket: noSock,
		}
	}
	if s.rpc != nil {
		drop, served := s.rpc.stats()
		st.Transport.RPCDrop = drop
		st.Transport.RPCServed = served
	}
	if s.router != nil {
		s.router.mu.Lock()
		st.Transport.InTunDrop = s.router.drop
		s.router.mu.Unlock()
	}
	return st
}

// Demux exposes the shared-socket demultiplexer for the native plane.
// NIL-SAFE (a nil subsystem must never wire a hook into the native plane).
func (s *Subsystem) Demux() *udpDemux {
	if s == nil {
		return nil
	}
	return s.demux
}

// SelfPubB64 returns this node's WireGuard public key (base64).
// NIL-SAFE (typed-nil interface discipline): a disabled/failed subsystem
// travels as a non-nil interface holding a nil pointer — every
// TunnelTransport method must behave as "no overlay", never panic.
func (s *Subsystem) SelfPubB64() string {
	if s == nil {
		return ""
	}
	return s.km.PubBase64()
}

// STUNObserved returns the self-observed mapped endpoint ("ip:port") for
// the heartbeat field, or "" when not yet observed. NIL-SAFE (see
// SelfPubB64).
func (s *Subsystem) STUNObserved() string {
	if s == nil || s.stun == nil {
		return ""
	}
	if o := s.stun.LastObservation(); o != nil {
		return o.MappedAddr
	}
	return ""
}

// RelayObserved returns the relay-observed UDP endpoint for a member's
// WireGuard public key (controller-side endpoint discovery for NAT-fronted
// peers; "" when not recently seen). NIL-SAFE.
func (s *Subsystem) RelayObserved(pubB64 string) string {
	if s == nil || s.relay == nil {
		return ""
	}
	pub, err := ParsePubBase64(pubB64)
	if err != nil {
		return ""
	}
	if a := s.relay.ObservedEndpoint(pub); a != nil {
		return a.String()
	}
	return ""
}

// Allocator exposes the controller-side tunnel IP allocator (nil on nodes
// and on a nil subsystem).
func (s *Subsystem) Allocator() *allocator {
	if s == nil {
		return nil
	}
	return s.alloc
}

// Keys exposes the key manager (rotation support for the admin surface).
// NIL-SAFE.
func (s *Subsystem) Keys() *KeyManager {
	if s == nil {
		return nil
	}
	return s.km
}

// SetHandler installs the daemon's control-surface mux as the tunnel's
// request handler (deferred wiring for roles where the mux is built after
// the subsystem).
func (s *Subsystem) SetHandler(h http.Handler) {
	if s == nil || s.rpc == nil {
		return
	}
	s.rpc.SetHandler(h)
}

// Call is the swarm.TunnelTransport method set entry (alias of TunnelCall
// with the interface's exact shape). NIL-SAFE.
func (s *Subsystem) Call(ctx context.Context, endpoint, path string, body []byte) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("wgtunnel: not running")
	}
	return s.TunnelCall(ctx, endpoint, path, body)
}

// compile-time interface conformance: the subsystem IS the agent transport.
var _ interface {
	SelfPubB64() string
	STUNObserved() string
	Ready(endpoint string) bool
	Call(ctx context.Context, endpoint, path string, body []byte) ([]byte, error)
} = (*Subsystem)(nil)

// Close performs a graceful shutdown: loops stop, engine down+close, demux
// closed. The native UDP socket is NOT touched (it belongs to the native
// plane — it keeps serving Ookla traffic exactly as before).
func (s *Subsystem) Close() {
	if s == nil || !s.running.Swap(false) {
		return
	}
	if s.stop != nil {
		s.stop()
	}
	close(s.closed)
	if s.dev != nil {
		s.dev.Down()
		s.dev.Close()
	}
	if s.demux != nil {
		s.demux.close()
	}
	if s.cfg.Events != nil {
		s.cfg.Events("wg_stopped", nil)
	}
}
