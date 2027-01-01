package swarm

// Node agent — the runtime swarm loop (V3 §3/§4; V4 F15/F16/F18 hardening).
// One agent per daemon process:
//
//   node: consent-gated discovery+enroll against the controller, then
//         authenticated heartbeats, controller-signed snapshot sync from
//         the master, and push-pull gossip with a bounded peer set.
//         Retries with exponential backoff + jitter while
//         standalone/pending. Registry (peer cache) is durable.
//
//   controller: no agent when controller-only (NodeActive absent/0); with
//         NodeActive=1 the daemon registers itself locally as a native
//         node candidate (see control.RegisterSelf) and still serves the
//         control API — no network loop is required for that identity.
//
// The agent is strictly best-effort: it NEVER fails the native data plane.
// If the controller is unreachable the node logs `standalone / pending
// enrollment` and retries with backoff. All requests are bounded (timeout,
// max body) and run in their own goroutine.
//
// V4 hardening:
//
//   F15 INDEPENDENT control schedules: enrollment retry, heartbeat, master
//   sync and peer gossip each run on their OWN goroutine with their OWN
//   timer, so a failure or slowness in one activity can no longer starve
//   the others (a slow controller handler used to block the single select
//   loop for the full network duration). Peer gossip runs in EVERY agent
//   state (pending and freshly restarted included) — a controller outage
//   never freezes P2P knowledge flow; the durable peer cache keeps feeding
//   known, verified peers.
//
//   F16 DYNAMIC controller locator: every verified snapshot envelope
//   carries the controller's MasterAPI. The agent adopts it ONLY from
//   strictly fresher (revision-monotonic) VERIFIED envelopes, keeps a
//   durable last-known-good copy (stateDir/master_locator.json), restores
//   it on cold restart, and tries [active locator, operator seed] as
//   enrollment candidates — a stale DNS seed no longer strands the node.
//
//   F18 DURABLE request sequence: the per-agent heartbeat/sync sequence
//   is persisted BEFORE each signed request (stateDir/agent_seq.json), so
//   a restarting node continues above the controller's accepted
//   high-water — pre-restart traffic cannot be replayed. The heartbeat
//   self-report is HONEST (selfHealth: draining|degraded|healthy — the
//   hardcoded "healthy" is gone).
//
//   F22 TYPED maintenance directives: the heartbeat response may carry a
//   controller-SIGNED directive envelope (Op). applyDirectiveOp verifies
//   it against the same pinned anchor as membership snapshots, checks
//   node-target + closed action set + OpID monotonicity, and requires the
//   node's own durable admin-authorized consent — see maintenance.go.
//   Failures fail closed and surface as diagnostics, never as state.
//
// CONSENT (F01): enrollment happens ONLY after the durable, explicit ToS
// acceptance passes (RequireConsent hook, wired to internal/consent by
// main). No hardcoded acceptance exists here: the enroll request's
// TermsAccepted=true reflects a verified durable record, nothing else.
//
// P2P (F06): member records enter this node ONLY through controller-SIGNED
// snapshot envelopes (enroll response, /sync, peer gossip). With no trust
// anchor configured, peer gossip is disabled and only direct master sync
// over the operator-configured TLS channel is used.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// AgentConfig controls the runtime loop.
type AgentConfig struct {
	MasterAPI      string        // e.g. https://speedtest.yapsidarussalam.or.id:8080 ("" = standalone)
	Role           string        // requested role (only "node" is public-enrollable)
	Endpoint       string        // this node's advertised endpoint
	Version        string        // daemon version string
	StateDir       string        // durable identity/registry dir
	EnrollEvery    time.Duration // retry cadence while standalone/pending (default 30s)
	GossipEvery    time.Duration // peer exchange cadence once enrolled (default 60s)
	HeartbeatEvery time.Duration // heartbeat cadence once enrolled (default 30s)
	HTTPClient     *http.Client  // transport (TLS policy); nil = 10s default client

	// NodeActive-style display/geo inventory (T16). NodeAddress is the
	// EXACT physical address: it travels to the controller's protected
	// inventory only, never into gossip-visible member records.
	NodeName     string
	NodeAddress  string
	NodeCity     string
	NodeProvince string
	NodeCountry  string
	Region       string

	// TrustPub pins the controller signer (hex form via env). When set,
	// peer gossip and snapshot verification are active; without it the
	// agent only syncs directly from the configured master channel.
	TrustPub ed25519.PublicKey

	// RequireConsent gates enrollment on durable explicit ToS acceptance.
	// When nil, enrollment is REFUSED (fail closed — no implicit consent).
	RequireConsent func() error

	// NetworkIDConsent (P0-A) is the NetworkID bound into the durable
	// consent record. Every applied controller-signed snapshot MUST carry
	// exactly this NetworkID: consent is fleet-bound and a signed document
	// from any other network is refused (fail closed). Empty = the pure
	// control-plane test fixtures that predate fleet-bound consent.
	NetworkIDConsent string

	// OnRevoked (P0-C) fires ONCE when a VERIFIED controller-signed
	// snapshot tombstones THIS node (health "revoked") — the daemon wires
	// it to the local executor disable so privileged task acceptance stops
	// immediately, offline leave included (ToS §8).
	OnRevoked func(reason string)

	// OnDirective, if set, is invoked INSIDE the durable application
	// critical path (AUD-32, V34 §6.1): it performs the listener
	// transition for drain/resume. A non-nil error REFUSES the whole
	// directive — nothing is applied, acked or persisted, the previous
	// drain state and listeners stay in place, and the controller sees
	// the op still pending (idempotent retry). A successful transition
	// whose durable persist later fails is compensated by a second
	// invocation with the opposite action, so the listener never
	// diverges from the durable state.
	OnDirective func(MaintenanceDirective) error

	// OnHeartbeat, if set, is invoked after each heartbeat request is
	// built (observers see the honest self-reported health).
	OnHeartbeat func(HeartbeatRequest)

	// NativeHealthy reports whether the native measurement plane is
	// actually serving (listener bound + not closed). nil = assume true
	// (pure control-plane tests). F29: selfHealth reports "healthy" only
	// when enrolled AND native-healthy — never from enrollment alone.
	NativeHealthy func() bool

	// SelfRestart performs a graceful process restart (main wires it to
	// self-SIGTERM: the systemd unit's Restart=always brings the service
	// back; an intentional systemctl stop is still respected by systemd).
	// nil = restart directives are REFUSED (fail closed — nothing may
	// exit a process that has no restart supervisor wired).
	SelfRestart func()

	// NativeStats reports the node's RECENT REAL measured serving
	// throughput in Mbps (download, upload) from the native plane
	// (V8 §7: actual DL/UL capacity reporting — the audit finding was
	// that the heartbeat capacity fields existed but were never
	// populated). Called once per heartbeat; nil keeps the fields
	// empty (wire-compatible with older nodes).
	NativeStats func() (dlMbps, ulMbps float64)

	// NativeLossSummaries (V17 §5, metadata-only coordination) reports
	// this node's per-session server-side loss accounting snapshots to
	// the controller inside the signed heartbeat. The controller
	// aggregates them READ-ONLY so the worker holding a session's
	// PLOSS connection can answer with fleet-wide, per-UUID stats —
	// METADATA ONLY: no measurement payload ever moves through this
	// channel, and a controller outage merely degrades the PLOSS
	// aggregate to local stats (the client-visible loss figure comes
	// from the per-flow RECV echoes each worker answers directly).
	// nil keeps the heartbeat wire-compatible with older nodes.
	NativeLossSummaries func() []LossSessionReport

	// NativeMeasurementSessions (V68 Phase 1: the REAL session-load
	// evidence — mandate 6.3/3.5 "ActiveSessions wajib menghitung
	// measurement session yang benar-benar aktif") reports THIS node's
	// count of measurement sessions with lane activity inside the
	// active window (the native registry — see
	// internal/native/sessions.go). It rides the heartbeat OUTSIDE the
	// base Binder under its own identity-key attestation ("msess" —
	// the V65 WGR3 pattern), so old controllers keep verifying the
	// heartbeat unchanged (unknown fields drop) while new controllers
	// get authenticated session-load telemetry. nil = not wired (the
	// heartbeat carries no session evidence; the qualification treats
	// that as UNKNOWN, never as zero).
	NativeMeasurementSessions func() int
	// NativeLinkCapacity (V70 P0.4): optional per-direction link-capacity
	// ESTIMATE in Mbps (the node's observed high-water mark) WITH the
	// per-direction evidence timestamps — the unix seconds of the last
	// material corroboration (0 = never / unknown — V70 Phase 3, F70-09).
	// Carried next to the load EWMA under the "lcap2" attestation (V70
	// Phase 3, F70-06) so a new controller only ever trusts a
	// signed-for estimate; nil keeps the V66-era behavior (capacity
	// fields = load only).
	NativeLinkCapacity func() (dl, ul float64, observedDL, observedUL int64)
	// NativeMeasurementSessionsDL/UL (V70 P0.4): optional direction-split
	// payload-session counts. When both are set the heartbeat additionally
	// carries measurement_sessions_dl/ul under their own "msess2"
	// attestation (fields outside the base Binder — wire-compatible).
	NativeMeasurementSessionsDL func() int
	NativeMeasurementSessionsUL func() int

	// NativeSessionSummary (V27 continuation, F04/C1 metadata-only
	// coordination) reports THIS node's LIVE per-UUID server-side
	// summary (loss counts + upload/download byte registries) to the
	// signed P2P peer-loss round (POST /swarm/v1/peerloss) — the
	// controller-independent channel that keeps UPLOAD_STATS {"b"}
	// coherent and feeds the distribution guard's census during a
	// controller outage. nil degrades the P2P answers to lease state
	// only (fail-visible, never fabricated).
	NativeSessionSummary func(uuid string) SessionSummary

	// RouteApply (V15 §28) applies or removes the lease-authorized serving
	// VIP through the local privileged path. Production wires it to the
	// root-owned executor's typed "routelink" op (internal/executor); the
	// LAB may wire a direct netlink applier (runs as root; loudly labeled).
	// nil = the node REFUSES route directives (fail closed — it cannot
	// honor a lease it is unable to apply).
	// V50-S3: the envelope is passed through so the root-owned executor can
	// independently re-verify the controller-signed lease ("add" only).
	RouteApply func(vip string, prefixLen int, iface string, on bool, env *routeplan.LeaseEnvelope) error

	// RouteAnnouncer is the OPTIONAL fabric-side announcement endpoint
	// (V15): production = the operator's routing arrangement (BGP fabric
	// integration); LAB = the fabric agent that emulates provider anycast
	// ECMP. Empty = no announcer (the lease still applies locally).
	RouteAnnouncer string

	// OnRouteEvent observes route-lease lifecycle events (announced/
	// withdrawn/announcer state); the daemon wires it to the metrics sink.
	OnRouteEvent func(kind string, fields map[string]any)

	// SteerApply (V64 Workstream C) applies or removes the C-3′
	// DNAT-to-local steering rules through the local privileged path.
	// Production wires it to the root-owned executor's typed "steerlink"
	// op; nil = the node REFUSES steering directives (fail closed).
	// The envelope is passed through so the root-owned executor can
	// independently re-verify the controller-signed steering lease
	// ("add" only — V50-S3 discipline).
	SteerApply func(lease routeplan.SteeringLease, on bool, env *routeplan.LeaseEnvelope) error

	// SteerReconcile (V66 P0-06) runs the executor's restart
	// reconciliation at daemon startup with the LIVE keep-set (the
	// re-verified durable leases): every MARKED C-3′ rule that backs
	// nothing in the keep-set is deleted — crash-window leftovers can
	// never outlive the durable state, and FOREIGN unmarked rules are
	// never touched. nil = no privileged path (nothing to reconcile).
	SteerReconcile func(live []routeplan.SteeringLease) error

	// OnSteerEvent observes steering-lease lifecycle events (the same
	// metrics-sink discipline as OnRouteEvent).
	OnSteerEvent func(kind string, fields map[string]any)

	// GuestBootstrap (F17, CONTRACT §0.3) is the LAST-RESORT verified
	// recovery path: Guest Discovery worker URLs whose signed discovery
	// document (verified against the same pinned anchor as snapshots) can
	// yield a controller locator when every configured/learned path is
	// dead. Empty = no guest path (pure no-CF operation).
	GuestBootstrap []string

	// TunnelTransport (V61 native WireGuard overlay) is the in-process
	// overlay adapter (the wgtunnel subsystem). When set, coordination
	// requests PREFER the encrypted tunnel for members whose session is
	// LIVE (TunnelReady is an instant decision — never a wait) and fall
	// back to the public HTTPS path otherwise; heartbeats/enrollments
	// also advertise the node's WireGuard public key and STUN-observed
	// endpoint. nil = no overlay (pure pre-V61 behavior).
	TunnelTransport TunnelTransport

	// OnTunnelSnapshot (V61) fires after EVERY successfully applied
	// controller-signed snapshot (enroll/heartbeat/sync/gossip ingress)
	// so the overlay can reconcile its authorized peer set from the
	// verified member records. nil = no overlay.
	OnTunnelSnapshot func()
}

// TunnelTransport is the overlay surface the agent uses (implemented by
// the wgtunnel subsystem in cmd/speedtestserver's wiring — the swarm
// package stays overlay-agnostic).
type TunnelTransport interface {
	// SelfPubB64 returns this node's WireGuard public key ("" = none).
	SelfPubB64() string
	// RelaySignPubB64 returns this node's WGR3 relay-SIGN public key
	// ("" = none / overlay absent). V65 Workstream C.
	RelaySignPubB64() string
	// STUNObserved returns the self-observed mapped UDP endpoint
	// ("ip:port"; "" when not yet observed).
	STUNObserved() string
	// Ready reports whether the member behind the public endpoint has a
	// LIVE tunnel session (fresh handshake). Instant; never blocks.
	Ready(endpoint string) bool
	// Call performs one coordination request over the tunnel. Any error
	// means the caller falls back to the public path.
	Call(ctx context.Context, endpoint, path string, body []byte) ([]byte, error)
}

// Agent is the per-daemon swarm client loop.
type Agent struct {
	cfg     AgentConfig
	id      *Identity
	reg     *Registry
	gos     *Gossiper
	mu      sync.Mutex
	state   string // standalone | pending | enrolled | draining | left
	lastErr error
	hbSeq   int64
	// F16: the ACTIVE controller locator. Initialized from cfg.MasterAPI,
	// overridden by the durable last-known-good locator file, and advanced
	// only by VERIFIED snapshot envelopes with strictly fresher revisions
	// (or by a successful enrollment against a candidate). Guarded by mu.
	masterURL string
	masterRev int64
	// F30/T19 (V7b): the INDEPENDENT durable locator revision carried by
	// signed snapshots. Adopted locator state (fallbacks + guests) is kept
	// with it and persisted in master_locator.json. locatorRev==0 means
	// the active locator came from a legacy envelope/seed (no locator
	// state yet) — adoption then still falls back to masterRev ordering.
	locatorRev int64
	fallbacks  []string
	guests     []string
	// F22: drain state + applied directive high-water (durable via
	// stateDir/maintenance.json — a restart keeps draining and the OpID
	// replay guard survives). Guarded by mu.
	draining bool
	opHigh   int64
	// F28: the highest directive OpID whose application is DURABLE
	// (maintenance.json persisted). This is the value acked to the
	// controller in the next signed heartbeat (AppliedOp) — the controller
	// keeps the directive pending until this ack arrives, so a lost HTTP
	// response can no longer lose a command.
	appliedOp int64
	// encPub (P0-C) caches the derived X25519 public half.
	encPub string
	// revokedSeen (P0-C) ensures OnRevoked fires at most once per process
	// for a given observed revocation.
	revokedSeen bool
	// V15 route-lease state (durable via stateDir/route_lease.json). The
	// routeMu guards only the lease record; directive ordering stays under
	// mu (the critical path persists both together — durable-before-ack).
	routeMu        sync.Mutex
	routeLease     routeplan.LeaseRecord
	lastRouteEvent string
	// V64 C-3' steering-lease state (durable via stateDir/steer_lease.json;
	// same routeMu discipline — the directive critical path holds a.mu).
	steerLease     routeplan.SteeringLeaseRecord
	lastSteerEvent string
	// V17 §5 loss metadata: per-UUID peer aggregate cache (TTL-bounded;
	// see lossmeta.go). lossMu guards only this map.
	lossMu    sync.Mutex
	lossCache map[string]lossCacheEntry
}

// NewAgent provisions the durable identity (state dir) and restores the
// durable peer cache (registry.json). It never dials the network — call
// Run(ctx). A corrupt registry is a hard error (fail closed) rather than a
// silently emptied directory. The durable request-sequence high-water
// (agent_seq.json), the last-known-good controller locator
// (master_locator.json) and the maintenance state (maintenance.json) are
// restored the same way (F16/F18/F22).
func NewAgent(cfg AgentConfig) (*Agent, error) {
	if cfg.StateDir == "" {
		return nil, errors.New("agent: state dir required")
	}
	if cfg.RequireConsent == nil {
		return nil, errors.New("agent: consent gate required (refusing implicit consent)")
	}
	id, err := LoadIdentity(cfg.StateDir)
	if err != nil {
		return nil, fmt.Errorf("agent: identity: %w", err)
	}
	reg, err := LoadRegistry(cfg.StateDir)
	if err != nil {
		return nil, fmt.Errorf("agent: %w", err)
	}
	if cfg.EnrollEvery <= 0 {
		cfg.EnrollEvery = 30 * time.Second
	}
	if cfg.GossipEvery <= 0 {
		cfg.GossipEvery = 60 * time.Second
	}
	if cfg.HeartbeatEvery <= 0 {
		cfg.HeartbeatEvery = 30 * time.Second
	}
	ag := &Agent{
		cfg:       cfg,
		id:        id,
		reg:       reg,
		gos:       NewGossiper(id.NodeID(), reg),
		state:     "standalone",
		masterURL: cfg.MasterAPI,
	}
	// F18: restore the durable request-sequence high-water so a
	// restarting node continues above its pre-restart traffic.
	if err := ag.loadSeq(); err != nil {
		return nil, err
	}
	// F16: restore the durable last-known-good controller locator (a
	// cold restart with a stale DNS seed still finds the moved
	// controller through any verified path that recorded it).
	if err := ag.loadLocator(); err != nil {
		return nil, err
	}
	// F22: restore the durable maintenance state (drain + OpID high-water).
	if err := ag.loadMaintenance(); err != nil {
		return nil, err
	}
	// V15: restore + RE-VERIFY the durable route lease (an expired or
	// unverifiable lease is withdrawn BEFORE the node serves with it).
	ag.loadRouteLeaseSafe()
	// V64: same discipline for the C-3' steering lease.
	ag.loadSteerLeaseSafe()
	return ag, nil
}

// State returns the current agent state (for status surface/logging).
func (a *Agent) State() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

// Draining reports the current durable drain state (F22, V33 Phase 4):
// true after a verified drain directive is durably applied — including
// the state restored across a restart — until a resume directive lands.
// The daemon consults it BEFORE the native server starts so a node
// restarting into drain never opens its measurement port (fail-fast:
// closed port / RST, never accept-then-idle).
func (a *Agent) Draining() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.draining
}

func (a *Agent) setState(s string, err error) {
	a.mu.Lock()
	a.state, a.lastErr = s, err
	a.mu.Unlock()
	// durable status surface: the installer/operator reads
	// <state>/agent_state.json (never a secret) to distinguish
	// NATIVE_READY_PENDING_ENROLLMENT from ENROLLED.
	if a.cfg.StateDir != "" {
		st := struct {
			State   string `json:"state"`
			LastErr string `json:"last_error,omitempty"`
			At      int64  `json:"at"`
		}{State: s, At: time.Now().Unix()}
		if err != nil {
			st.LastErr = err.Error()
		}
		if b, jerr := json.Marshal(st); jerr == nil {
			_ = os.WriteFile(a.cfg.StateDir+"/agent_state.json", b, 0o644)
		}
	}
}

// LastErr returns the last loop error (diagnostics).
func (a *Agent) LastErr() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastErr
}

// NodeID returns the durable node identity.
func (a *Agent) NodeID() NodeID { return a.id.NodeID() }

// SetEndpoint updates the advertised endpoint (used when the operator or
// runtime learns the correct external address after construction; changes
// reach the controller under our key via the next signed heartbeat).
func (a *Agent) SetEndpoint(ep string) {
	a.mu.Lock()
	a.cfg.Endpoint = ep
	a.mu.Unlock()
}

// Endpoint returns the advertised endpoint (mutex-guarded: the loop
// goroutines must not read a.cfg directly — SetEndpoint may race them).
func (a *Agent) Endpoint() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Endpoint
}

// Registry exposes the converged membership view (read-only use).
func (a *Agent) Registry() *Registry { return a.reg }

// SetGuestBootstrap updates the last-resort Guest Discovery locator list
// (runtime configuration; the operator may also set STS_GUEST_BOOTSTRAP).
func (a *Agent) SetGuestBootstrap(urls []string) {
	a.mu.Lock()
	a.cfg.GuestBootstrap = append([]string(nil), urls...)
	a.mu.Unlock()
}

// Gossiper exposes the gossip engine (node control mux wiring).
func (a *Agent) Gossiper() *Gossiper { return a.gos }

// selfHealth is the HONEST heartbeat self-report (F18 residual + F29):
// draining when a verified drain directive holds; degraded when the
// control plane is not enrolled OR the native measurement plane is not
// actually serving; healthy only when BOTH are true. The previous code
// reported "healthy" from enrollment state alone — a node whose native
// listeners were dead still claimed healthy. The native check is wired
// from the real server (main.go: native.Server.Ready), never assumed.
func (a *Agent) selfHealth() string {
	a.mu.Lock()
	draining := a.draining
	state := a.state
	a.mu.Unlock()
	nativeOK := a.cfg.NativeHealthy == nil || a.cfg.NativeHealthy()
	switch {
	case draining:
		return "draining"
	case state == "enrolled" && nativeOK:
		return "healthy"
	default:
		return "degraded"
	}
}

// Run drives the control loop with FOUR INDEPENDENT per-activity
// goroutines (F15): enrollment retry, heartbeat, master sync and peer
// gossip each own their timer AND their goroutine, so a slow or failed
// network call in one activity can no longer starve the others (the
// original single select loop blocked every heartbeat/sync tick for the
// full duration of a slow enroll/gossip round). Peer gossip runs in EVERY
// agent state — a pending or freshly restarted node keeps exchanging
// controller-signed snapshots with its durable peer set, so a controller
// outage never freezes P2P knowledge flow (the native data plane is a
// separate surface and was always independent). It returns when ctx is
// done. It NEVER returns an error that callers should treat as fatal:
// native service runs regardless (prompt §8.1).
func (a *Agent) Run(ctx context.Context) {
	if a.cfg.MasterAPI == "" && len(a.cfg.GuestBootstrap) == 0 {
		a.setState("standalone", errors.New("no controller configured"))
		return
	}
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); a.enrollLoop(ctx, client) }()
	go func() { defer wg.Done(); a.heartbeatLoop(ctx, client) }()
	go func() { defer wg.Done(); a.syncLoop(ctx, client) }()
	go func() { defer wg.Done(); a.gossipLoop(ctx, client) }()
	if a.cfg.RouteApply != nil {
		// V15: the fail-closed lease expiry watch (an expired lease is
		// withdrawn automatically; a controller outage never leaves an
		// un-authorized announcement behind).
		wg.Add(1)
		go func() { defer wg.Done(); a.routeLeaseLoop(ctx) }()
	}
	if a.cfg.SteerApply != nil {
		// V64: the same fail-closed expiry watch for the C-3' steering
		// rules (an expired steer lease removes the DNAT — a controller
		// outage never leaves un-authorized target serving behind).
		wg.Add(1)
		go func() { defer wg.Done(); a.steerLeaseLoop(ctx) }()
	}
	wg.Wait()
}

// enrollLoop owns the enrollment retry schedule (F15): immediate
// kickstart, then its own timer with the exponential backoff policy. Only
// standalone/pending states retry; an enrolled or draining node has
// nothing to enroll.
func (a *Agent) enrollLoop(ctx context.Context, client *http.Client) {
	t := time.NewTicker(a.cfg.EnrollEvery)
	defer t.Stop()
	backoff := a.cfg.EnrollEvery
	if err := a.attemptEnroll(ctx, client); err != nil {
		backoff = a.nextBackoff(backoff)
		t.Reset(backoff)
	}
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			switch a.State() {
			case "standalone", "pending":
			default:
				continue // enrolled/draining/left: nothing to enroll
			}
			if err := a.attemptEnroll(ctx, client); err != nil {
				backoff = a.nextBackoff(backoff)
				t.Reset(backoff)
			} else {
				backoff = a.cfg.EnrollEvery
				t.Reset(backoff)
			}
		}
	}
}

// heartbeatLoop owns the heartbeat schedule (F15). A draining node KEEPS
// heartbeating (its honest "draining" self-report and the delivery path
// for a later resume directive both depend on it). Three consecutive
// failures move the agent to pending (membership confirmation retried);
// gossip and sync keep running on their own goroutines.
func (a *Agent) heartbeatLoop(ctx context.Context, client *http.Client) {
	t := time.NewTicker(a.cfg.HeartbeatEvery)
	defer t.Stop()
	hbFails := 0
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			switch a.State() {
			case "enrolled", "draining":
			default:
				continue
			}
			if err := a.heartbeatOnce(ctx, client); err != nil {
				hbFails++
				if hbFails >= 3 {
					// three consecutive failures → re-enroll path
					// resumes; gossip keeps running on its own
					// goroutine (F15 — only membership confirmation
					// is retried, P2P knowledge flow continues).
					a.setState("pending", err)
					hbFails = 0
				}
			} else {
				hbFails = 0
			}
		}
	}
}

// syncLoop owns the master sync schedule (F15): the signed snapshot pull
// no longer shares a goroutine (or a timer) with heartbeat or gossip.
func (a *Agent) syncLoop(ctx context.Context, client *http.Client) {
	t := time.NewTicker(a.cfg.GossipEvery)
	defer t.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if a.State() == "enrolled" {
				_ = a.syncOnce(ctx, client)
			}
		}
	}
}

// gossipLoop owns the peer gossip schedule (F15): runs in EVERY agent
// state except "left" — during a controller outage or re-enrollment
// backoff the node still pushes its last verified snapshot and applies
// peer envelopes (including any fresher controller locator they carry).
func (a *Agent) gossipLoop(ctx context.Context, client *http.Client) {
	t := time.NewTicker(a.cfg.GossipEvery)
	defer t.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if a.State() == "left" {
				continue
			}
			a.gossipRound(ctx, client)
		}
	}
}

// nextBackoff grows the enroll retry backoff (bounded at 10x the base
// cadence) with jitter — the original sequential-loop policy, preserved.
func (a *Agent) nextBackoff(cur time.Duration) time.Duration {
	ceiling := a.cfg.EnrollEvery * 10
	if cur < ceiling {
		cur *= 2
		if cur > ceiling {
			cur = ceiling
		}
	}
	return cur + time.Duration(rand.Int63n(int64(a.cfg.EnrollEvery)/4+1))
}

// attemptEnroll tries enrollment against the ordered controller locator
// candidates (F16): the active locator first (the durable last-known-good
// learned from verified snapshots), then the operator-configured seed.
// First success wins, marks the agent enrolled (or draining, if a drain
// directive still holds) and makes that target the active master for
// heartbeat/sync traffic. All-candidates-failed keeps the agent pending —
// never standalone-with-fresh-identity.
func (a *Agent) attemptEnroll(ctx context.Context, client *http.Client) error {
	var lastErr error
	for _, target := range a.masterCandidates() {
		err := a.enrollOnce(ctx, client, target)
		if err == nil {
			a.noteMaster(target)
			a.mu.Lock()
			draining := a.draining
			a.mu.Unlock()
			if draining {
				a.setState("draining", nil)
			} else {
				a.setState("enrolled", nil)
			}
			return nil
		}
		lastErr = err
	}
	// F17 guest bootstrap (LAST RESORT): every configured/learned locator
	// failed — ask each Guest Discovery worker for its VERIFIED signed
	// discovery document and try the controller locator it carries. A
	// forged document never verifies against the pinned anchor, so a
	// malicious guest cannot redirect enrollment (fail closed).
	for _, guest := range a.guestCandidates() {
		target, gerr := a.guestLearnedMaster(ctx, client, guest)
		if gerr != nil || target == "" {
			if gerr != nil && lastErr == nil {
				lastErr = gerr
			}
			continue
		}
		if err := a.enrollOnce(ctx, client, target); err == nil {
			a.noteMaster(target) // proof-by-interaction: this IS the controller
			a.mu.Lock()
			draining := a.draining
			a.mu.Unlock()
			if draining {
				a.setState("draining", nil)
			} else {
				a.setState("enrolled", nil)
			}
			return nil
		} else {
			lastErr = err
		}
	}
	a.setState("pending", lastErr)
	return lastErr
}

// guestCandidates returns the controller-announced (verified, signed
// snapshot) Guest URLs MERGED with the operator-configured bootstrap list
// (F31/T20: nodes do not need manual .env edits after registration — the
// approved list propagates inside the signed snapshot/discovery state).
// Bounded, deduplicated against the active locator.
func (a *Agent) guestCandidates() []string {
	a.mu.Lock()
	learned := append([]string(nil), a.guests...)
	bootstrap := append([]string(nil), a.cfg.GuestBootstrap...)
	a.mu.Unlock()
	act := a.master()
	out := make([]string, 0, len(learned)+len(bootstrap))
	add := func(g string) {
		if g == "" || g == act {
			return
		}
		for _, e := range out {
			if e == g {
				return
			}
		}
		if len(out) >= 8 {
			return // bounded
		}
		out = append(out, g)
	}
	// announced (verified) list first, operator bootstrap as extra fallback
	for _, g := range learned {
		add(g)
	}
	for _, g := range bootstrap {
		add(g)
	}
	return out
}

// guestLearnedMaster fetches the guest's discovery document, VERIFIES the
// controller signature against the pinned anchor (same rule as snapshots)
// and returns the master_api locator it carries. Fail-closed: any error,
// missing anchor, or unverified document returns no locator (never
// adopted).
//
// V7b (F31/T20 §5.3 consumer validation): the verified document must ALSO
// pass the full consumer policy BEFORE its locator is used — NetworkID
// must match this swarm (when known from verified snapshots), the record
// must be fresh (UpdatedAt within the discovery lease), not expired
// (ExpiresAt), and carry locator state (LocatorRev > 0) that is not older
// than the agent's applied revision. A cached Guest document never counts
// as proof the controller is online — it only yields a candidate locator
// that still has to survive proof-by-interaction enrollment.
func (a *Agent) guestLearnedMaster(ctx context.Context, client *http.Client, guest string) (string, error) {
	anchor := a.anchor()
	if anchor == nil {
		return "", nil // no anchor: the guest path cannot be trusted — skip
	}
	body, err := a.getJSON(ctx, client, guest, "/discovery")
	if err != nil {
		return "", err
	}
	var doc struct {
		Payload    json.RawMessage `json:"payload"`
		Signature  string          `json:"signature"`
		PayloadB64 string          `json:"payload_b64"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", err
	}
	sig, err := base64.StdEncoding.DecodeString(doc.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return "", errors.New("guest: bad signature encoding")
	}
	payload, err := base64.StdEncoding.DecodeString(doc.PayloadB64)
	if err != nil {
		return "", errors.New("guest: bad payload encoding")
	}
	if err := anchor.Verify(&Signed{Payload: payload, Signature: sig}); err != nil {
		return "", errors.New("guest: signature verification failed (record ignored)")
	}
	var d struct {
		NetworkID  string   `json:"network_id"`
		MasterAPI  string   `json:"master_api"`
		LocatorRev int64    `json:"locator_rev"`
		Fallbacks  []string `json:"fallbacks"`
		ExpiresAt  int64    `json:"expires_at"`
		UpdatedAt  int64    `json:"updated_at"`
	}
	if err := json.Unmarshal(payload, &d); err != nil {
		return "", err
	}
	if d.MasterAPI == "" {
		return "", errors.New("guest: verified document carries no master_api")
	}
	// F31 consumer validation (fail closed):
	now := time.Now().Unix()
	if d.NetworkID != "" {
		if known := a.gos.NetworkID(); known != "" && d.NetworkID != known {
			return "", fmt.Errorf("guest: foreign network id %q (want %q) — ignored", d.NetworkID, known)
		}
	}
	if d.UpdatedAt > 0 && now-d.UpdatedAt > maxGuestDiscoveryAge {
		return "", fmt.Errorf("guest: discovery record stale (updated_at %d, now %d) — ignored", d.UpdatedAt, now)
	}
	if d.ExpiresAt > 0 && now > d.ExpiresAt {
		return "", errors.New("guest: discovery record expired — ignored")
	}
	a.mu.Lock()
	appliedRev := a.locatorRev
	a.mu.Unlock()
	if d.LocatorRev > 0 && appliedRev > 0 && d.LocatorRev < appliedRev {
		return "", fmt.Errorf("guest: discovery record locator_rev %d older than applied %d — ignored", d.LocatorRev, appliedRev)
	}
	if err := SafeLocatorURL(d.MasterAPI); err != nil {
		return "", fmt.Errorf("guest: %w", err)
	}
	return d.MasterAPI, nil
}

// maxGuestDiscoveryAge bounds how old a Guest-served signed discovery
// document may be before the consumer treats it as stale (the Guest is a
// cache, never an authority: bounded staleness lease, CONTRACT §0.2.1).
const maxGuestDiscoveryAge = 7 * 24 * int64(time.Hour/time.Second)

// masterCandidates returns the deduped, ordered controller locator list
// (F16 + F30/T19 fallbacks): active last-known-good first, then the
// verified bounded fallback locators from the newest signed announcement,
// then the operator-configured seed last (bootstrap seed never overrides a
// newer signed locator).
func (a *Agent) masterCandidates() []string {
	act := a.master()
	var out []string
	add := func(u string) {
		if u == "" {
			return
		}
		for _, e := range out {
			if e == u {
				return
			}
		}
		out = append(out, u)
	}
	add(act)
	for _, f := range a.fallbackList() {
		add(f)
	}
	add(a.cfg.MasterAPI)
	return out
}

// fallbackList returns the verified fallback locators from the newest
// applied announcement (mutex-guarded copy).
func (a *Agent) fallbackList() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.fallbacks...)
}

// master returns the active controller locator (mutex-guarded: the loop
// goroutines read it while adoption may update it from verified snapshots).
func (a *Agent) master() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.masterURL
}

// noteMaster records a target that just successfully accepted our
// enrollment as the active locator (proof-by-interaction, F16: a live
// authority that accepted our proof IS the controller).
func (a *Agent) noteMaster(target string) {
	if target == "" {
		return
	}
	a.mu.Lock()
	a.masterURL = target
	a.persistLocatorLocked()
	a.mu.Unlock()
}

// enrollBinder is the canonical enrollment proof message: EVERY metadata
// field the controller will store is bound into the signed challenge proof
// (F03: endpoint and all metadata bound to signature). "|" is rejected in
// every field upstream, so the join is unambiguous.
func (a *Agent) enrollBinder(nonce string) string {
	return strings.Join([]string{
		string(a.id.NodeID()), nonce, ToSVersion,
		a.Endpoint(), a.cfg.Role, a.encPubHex(),
		a.cfg.NodeName, a.cfg.NodeCity, a.cfg.NodeProvince, a.cfg.NodeCountry,
		a.cfg.Region, a.cfg.NodeAddress,
	}, "|")
}

// encPubHex returns this identity's X25519 public half (64 hex) for the
// P0-C sealed admin-task channel; "" if the derivation fails (enrollment
// will then be refused server-side with a clear reason).
func (a *Agent) encPubHex() string {
	a.mu.Lock()
	cached := a.encPub
	a.mu.Unlock()
	if cached != "" {
		return cached
	}
	hx, err := a.id.X25519PubHex()
	if err != nil {
		return ""
	}
	a.mu.Lock()
	a.encPub = hx
	a.mu.Unlock()
	return hx
}

// enrollOnce performs challenge → durable-consent check → consent-signed
// enroll in one pass against the given controller locator target.
func (a *Agent) enrollOnce(ctx context.Context, client *http.Client, target string) error {
	// consent gate FIRST: without durable explicit acceptance there is no
	// enrollment request at all (F01).
	if err := a.cfg.RequireConsent(); err != nil {
		return fmt.Errorf("consent: %w", err)
	}
	// 1. challenge (nonce bound to our durable NodeID)
	nonce, err := a.getJSON(ctx, client, target, "/swarm/v1/challenge?node="+string(a.id.NodeID()))
	if err != nil {
		return fmt.Errorf("challenge: %w", err)
	}
	var nonceStr struct {
		Nonce string `json:"nonce"`
	}
	// challenge endpoint answers plain text nonce (no JSON wrapper)
	if err := json.Unmarshal(nonce, &nonceStr); err == nil && nonceStr.Nonce != "" {
		nonce = []byte(nonceStr.Nonce)
	}
	// 2. sign the full enrollment binder (nodeID|nonce|consent|endpoint|…)
	msg := []byte(a.enrollBinder(string(nonce)))
	sig := ed25519.Sign(a.id.Priv, msg)
	// 3. POST enrollment
	enrollReq := EnrollRequest{
		NodeID:         string(a.id.NodeID()),
		PubKey:         a.id.Pub,
		Endpoint:       a.Endpoint(),
		Role:           a.cfg.Role,
		NodeName:       a.cfg.NodeName,
		NodeCity:       a.cfg.NodeCity,
		NodeProvince:   a.cfg.NodeProvince,
		NodeCountry:    a.cfg.NodeCountry,
		NodeAddress:    a.cfg.NodeAddress,
		Region:         a.cfg.Region,
		EncPub:         a.encPubHex(),
		ConsentVersion: ToSVersion,
		TermsAccepted:  true, // backed by the verified durable record above
		ChallengeNonce: string(nonce),
		ChallengeSig:   sig,
		Version:        a.cfg.Version,
	}
	if a.cfg.TunnelTransport != nil {
		// V61: enroll the overlay public key with the membership identity
		// (the controller allocates the tunnel IP and signs both into the
		// snapshot every peer reconciles from).
		enrollReq.WgPub = a.cfg.TunnelTransport.SelfPubB64()
		// V62 WG-SEC-01: the overlay fields are additionally SIGNED by the
		// node identity key (versioned "wg1" attestation — the controller
		// requires it from the attest-floor version onward; below the floor
		// the legacy unsigned wire contract keeps rolling upgrades working).
		enrollReq.WgAttest = a.signWGAttest(enrollReq.WgPub, "", "n:"+enrollReq.ChallengeNonce)
		// V65 WGR3 (Workstream C): the relay-SIGN public key with its own
		// versioned "wg2" attestation (see the heartbeat comment).
		enrollReq.WgRelaySignPub = a.cfg.TunnelTransport.RelaySignPubB64()
		if enrollReq.WgRelaySignPub != "" {
			enrollReq.WgAttest2 = a.signWGAttest2(enrollReq.WgPub, enrollReq.WgRelaySignPub, "", "n:"+enrollReq.ChallengeNonce)
		}
	}
	reqBody, _ := json.Marshal(enrollReq)
	body, err := a.postJSON(ctx, client, target, "/swarm/v1/enroll", reqBody)
	if err != nil {
		return fmt.Errorf("enroll: %w", err)
	}
	var res EnrollResult
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("enroll parse: %w", err)
	}
	if !res.Accepted {
		return fmt.Errorf("enroll rejected: %s", res.Reason)
	}
	// 4. apply the controller-SIGNED member snapshot (never raw records)
	if len(res.Snapshot) > 0 {
		var env Signed
		if err := json.Unmarshal(res.Snapshot, &env); err != nil {
			return fmt.Errorf("enroll snapshot parse: %w", err)
		}
		if err := a.applyEnvelope(&env); err != nil {
			return fmt.Errorf("enroll snapshot: %w", err)
		}
	}
	a.persistRegistry()
	return nil
}

// heartbeatOnce proves liveness and moves endpoint/health under our key.
// The sequence is allocated from the DURABLE counter (F18), the health
// self-report is HONEST (selfHealth), the request goes to the ACTIVE
// controller locator (F16), and the response may carry a controller-
// signed maintenance directive (F22) which is verified+applied here.
func (a *Agent) heartbeatOnce(ctx context.Context, client *http.Client) error {
	// F29: the durable sequence is allocated SERIALLY (under the agent
	// mutex) and must PERSIST before the request exists - a failed durable
	// write means the request is NOT sent (fail visible; the native plane
	// is untouched and the next tick retries).
	seq, err := a.nextSeq()
	if err != nil {
		return err
	}
	a.mu.Lock()
	appliedOp := a.appliedOp
	locatorRev := a.locatorRev
	a.mu.Unlock()
	hb := HeartbeatRequest{
		NodeID:     string(a.id.NodeID()),
		Endpoint:   a.Endpoint(),
		Version:    a.cfg.Version,
		Health:     a.selfHealth(),
		At:         time.Now().Unix(),
		Seq:        seq,
		AppliedOp:  appliedOp,  // F28: ack of durably-applied directives (signed in Binder)
		LocatorRev: locatorRev, // F30/T19: ack of the APPLIED locator announcement revision (signed in Binder)
	}
	if a.cfg.NativeStats != nil {
		// V8 §7: REAL measured capacity from the native plane
		// replaces the always-empty placeholder (audit finding:
		// the fields existed but were never populated). Set BEFORE
		// signing — the values are covered by the Binder.
		hb.CapacityDL, hb.CapacityUL = a.cfg.NativeStats()
	}
	if a.cfg.NativeLossSummaries != nil {
		// V17 §5: bounded per-session loss accounting metadata. The
		// digest is signed inside the Binder; the controller recomputes
		// it over the received array and drops the payload (not the
		// heartbeat) on mismatch.
		hb.LossSessions = a.cfg.NativeLossSummaries()
		hb.LossDigest = lossSessionsDigest(hb.LossSessions)
	}
	if a.cfg.NativeMeasurementSessions != nil {
		// V68 Phase 1: the REAL session-load evidence, authenticated by
		// its own identity-key attestation (NOT part of the base Binder —
		// wire-compatible; a controller that does not know the field
		// drops it silently while the heartbeat still verifies).
		hb.MeasurementSessions = a.cfg.NativeMeasurementSessions()
		hb.MeasurementAttest = ed25519.Sign(a.id.Priv, []byte(MeasurementSessionsBinder(string(a.id.NodeID()), hb.At, hb.MeasurementSessions)))
	}
	if a.cfg.NativeLinkCapacity != nil {
		// V70 P0.4: link-capacity estimate (wire-safe: OUTSIDE the base
		// Binder, same posture as the V68 session fields — an old
		// controller's Binder() is unchanged so the heartbeat signature
		// still verifies; the fields ride the same authenticated
		// heartbeat envelope as everything else the controller trusts
		// from this member).
		// V70 Phase 3 (F70-06): the values additionally carry their own
		// "lcap2" identity-key attestation binding estimate + freshness
		// — a new controller records them ONLY with a valid signature, so
		// a legacy daemon (no attest) never presents unverified capacity.
		hb.LinkCapacityDL, hb.LinkCapacityUL, hb.LinkObservedDL, hb.LinkObservedUL = a.cfg.NativeLinkCapacity()
		hb.LinkAttest = ed25519.Sign(a.id.Priv, []byte(LinkCapacityBinderV2(string(a.id.NodeID()), hb.At, hb.LinkCapacityDL, hb.LinkCapacityUL, hb.LinkObservedDL, hb.LinkObservedUL)))
	}
	if a.cfg.NativeMeasurementSessionsDL != nil && a.cfg.NativeMeasurementSessionsUL != nil {
		// V70 P0.4: direction-split payload-session counts under a
		// separate "msess2" attestation (its own identity-key signature,
		// also outside the base Binder). Old controllers verify the V68
		// msess attest unchanged and ignore these fields; new
		// controllers can record direction-specific load.
		hb.MeasurementSessionsDL = a.cfg.NativeMeasurementSessionsDL()
		hb.MeasurementSessionsUL = a.cfg.NativeMeasurementSessionsUL()
		hb.MeasurementAttestDL = ed25519.Sign(a.id.Priv, []byte(MeasurementSessionsBinderV2(string(a.id.NodeID()), hb.At, hb.MeasurementSessions, hb.MeasurementSessionsDL, hb.MeasurementSessionsUL)))
	}
	if a.cfg.TunnelTransport != nil {
		// V61: advertise the overlay identity + self-observed endpoint so
		// the controller can authorize peers and publish live endpoint
		// candidates. V62 WG-SEC-01: the pair now carries an identity-key
		// signature (versioned attestation "wg1") — the controller refuses
		// SUBSTITUTION (a forged key cannot produce it) while accepting
		// legitimate rotation (the same identity key signs the new key).
		hb.WgPub = a.cfg.TunnelTransport.SelfPubB64()
		hb.WgSTUNEndpoint = a.cfg.TunnelTransport.STUNObserved()
		hb.WgAttest = a.signWGAttest(hb.WgPub, hb.WgSTUNEndpoint, fmtInt(hb.At))
		// V65 WGR3 (Workstream C): the relay-SIGN public key + its own
		// versioned "wg2" attestation. The "wg1" attestation above stays
		// EXACTLY as it was (an old controller keeps verifying wg_pub with
		// it — rolling-upgrade safe); "wg2" additionally binds the
		// relay-sign key so a substituted wg_rsig_pub cannot ride the
		// heartbeat into the controller-signed record.
		hb.WgRelaySignPub = a.cfg.TunnelTransport.RelaySignPubB64()
		if hb.WgRelaySignPub != "" {
			hb.WgAttest2 = a.signWGAttest2(hb.WgPub, hb.WgRelaySignPub, hb.WgSTUNEndpoint, fmtInt(hb.At))
		}
	}
	hb.Sig = ed25519.Sign(a.id.Priv, []byte(hb.Binder()))
	if a.cfg.OnHeartbeat != nil {
		a.cfg.OnHeartbeat(hb)
	}
	body, err := a.postJSON(ctx, client, a.master(), "/swarm/v1/heartbeat", mustJSON(hb))
	if err != nil {
		return err
	}
	var res HeartbeatResult
	if err := json.Unmarshal(body, &res); err != nil {
		return err
	}
	if !res.OK {
		return fmt.Errorf("heartbeat rejected: %s", res.Reason)
	}
	// the heartbeat response carries the fresh signed snapshot — apply it,
	// UNLESS our registry already holds exactly this revision (F23 measured
	// optimization: steady-state heartbeats no longer re-verify/re-apply an
	// unchanged N-member envelope).
	if len(res.Snapshot) > 0 && !(res.SnapshotRev > 0 && res.SnapshotRev == a.gos.EnvelopeRevision()) {
		var env Signed
		if err := json.Unmarshal(res.Snapshot, &env); err != nil {
			return fmt.Errorf("heartbeat snapshot parse: %w", err)
		}
		if err := a.applyEnvelope(&env); err != nil {
			return fmt.Errorf("heartbeat snapshot: %w", err)
		}
	}
	// F22: a controller-signed typed maintenance directive rides the same
	// response. Verified and applied (or refused, fail closed) inline.
	if len(res.Op) > 0 {
		var opEnv Signed
		if err := json.Unmarshal(res.Op, &opEnv); err == nil {
			a.applyDirectiveOp(&opEnv)
		}
	}
	return nil
}

// syncOnce pulls the authoritative signed member snapshot from the master
// with a node-key-signed request (no shared bearer: F02).
func (a *Agent) syncOnce(ctx context.Context, client *http.Client) error {
	seq, err := a.nextSeq() // F29: same durable-before-send rule as heartbeat
	if err != nil {
		return err
	}
	req := SyncRequest{
		NodeID: string(a.id.NodeID()),
		At:     time.Now().Unix(),
		Seq:    seq,
	}
	req.Sig = ed25519.Sign(a.id.Priv, []byte(req.Binder()))
	body, err := a.postJSON(ctx, client, a.master(), "/swarm/v1/sync", mustJSON(req))
	if err != nil {
		return err
	}
	var res SyncResult
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("sync parse: %w", err)
	}
	// F23: skip re-verify/re-apply when we already hold this revision
	if len(res.Snapshot) > 0 && !(res.SnapshotRev > 0 && res.SnapshotRev == a.gos.EnvelopeRevision()) {
		var env Signed
		if err := json.Unmarshal(res.Snapshot, &env); err != nil {
			return fmt.Errorf("sync snapshot parse: %w", err)
		}
		if err := a.applyEnvelope(&env); err != nil {
			return fmt.Errorf("sync snapshot: %w", err)
		}
	}
	a.persistRegistry()
	return nil
}

// gossipRound exchanges controller-signed snapshots with a bounded set of
// known peers (push ours, apply theirs). Peers come from the local
// registry (durable peer cache) — only known membership endpoints, never
// arbitrary destinations (V3 §4). Requires a configured trust anchor.
// Runs in EVERY agent state except "left" (F15): during controller outage
// or re-enrollment backoff, the node still pushes its last verified
// snapshot and applies peer envelopes — including any fresher controller
// locator they carry (F16).
func (a *Agent) gossipRound(ctx context.Context, client *http.Client) {
	if len(a.cfg.TrustPub) == 0 {
		return // no anchor: P2P gossip disabled (master-direct sync only)
	}
	self := string(a.id.NodeID())
	candidates := make([]Member, 0, 8)
	for _, m := range a.reg.Healthy() {
		if string(m.ID) == self || m.Endpoint == "" {
			continue
		}
		if m.Role == "controller" { // controller-only members are not native peers
			continue
		}
		candidates = append(candidates, m)
	}
	// bounded neighbor set: up to 4 peers per round, randomized
	if len(candidates) > 4 {
		rand.Shuffle(len(candidates), func(i, j int) {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		})
		candidates = candidates[:4]
	}
	out := a.gos.Snapshot()
	for _, m := range candidates {
		if ctx.Err() != nil {
			return
		}
		if !a.gos.RateOK(m.Endpoint, time.Now()) {
			continue
		}
		body, err := a.postTo(ctx, client, m.Endpoint, "/swarm/v1/gossip", mustJSON(out))
		if err != nil {
			a.gos.PeerFailed(m.Endpoint)
			continue
		}
		var resp GossipState
		if err := json.Unmarshal(body, &resp); err != nil {
			continue
		}
		if resp.Rev > 0 && resp.Rev <= a.gos.EnvelopeRevision() {
			// the peer holds the same-or-older revision: nothing to apply (F23)
			a.gos.PeerOK(m.Endpoint)
			continue
		}
		if err := a.applyEnvelope(resp.Snapshot); err == nil {
			a.gos.PeerOK(m.Endpoint)
		}
	}
	a.persistRegistry()
}

// applyEnvelope merges a controller-signed snapshot (from ANY source:
// enroll/heartbeat/sync response or peer gossip) through the anchored
// verification path, then adopts the verified controller locator when the
// snapshot revision is strictly fresher (F16). An envelope that does not
// verify is applied as NOTHING (fail closed).
func (a *Agent) applyEnvelope(env *Signed) error {
	if env == nil || len(env.Payload) == 0 {
		return nil
	}
	if _, err := a.gos.ApplyEnvelope(env, a.anchor()); err != nil {
		return err
	}
	var doc SnapshotDoc
	if err := json.Unmarshal(env.Payload, &doc); err != nil {
		return nil // verified but opaque — nothing to adopt
	}
	// P0-A: consent is FLEET-BOUND — a verified snapshot from any other
	// NetworkID than the one in the durable consent record is refused.
	if a.cfg.NetworkIDConsent != "" && doc.NetworkID != a.cfg.NetworkIDConsent {
		return fmt.Errorf("snapshot network %q does not match the consent-bound network %q (refused)", doc.NetworkID, a.cfg.NetworkIDConsent)
	}
	a.adoptLocator(&doc)
	// V61: every successfully applied (verified, consent-bound) snapshot
	// is the overlay's authorization event — the peer set reconciles from
	// the SAME controller-signed records the registry just absorbed. The
	// callback is best-effort and never gates the apply itself (an overlay
	// failure degrades the tunnel path, never membership).
	if a.cfg.OnTunnelSnapshot != nil {
		a.cfg.OnTunnelSnapshot()
	}
	// P0-C: observe OUR OWN tombstone in a VERIFIED snapshot — local
	// privileged task acceptance must stop immediately (ToS §8).
	if m, ok := a.reg.Get(a.id.NodeID()); ok && m.Health == "revoked" {
		a.mu.Lock()
		seen := a.revokedSeen
		a.revokedSeen = true
		a.mu.Unlock()
		if !seen {
			a.setState("left", errors.New("revoked by the controller (observed in a signed snapshot)"))
			if a.cfg.OnRevoked != nil {
				go a.cfg.OnRevoked("controller revocation observed in a signed snapshot")
			}
		}
	}
	return nil
}

// ApplyInbound is the SINGLE verified apply mechanism for EVERY ingress
// path (F30/T19 critical ingress correction): the node's inbound gossip
// handler (control.NodeMux) and any future push surface route envelopes
// through this method so a snapshot received INBOUND updates BOTH the
// verified Gossip state AND the Agent's active controller locator, and
// persists the last-known-good locator (the previous NodeMux wiring only
// fed the Gossiper — the active locator could go stale). Same verification
// rule as every other path: no anchor, no apply.
//
// V10 fail-closed correction: an inbound envelope arrives from a PEER —
// an untrusted source that can POST /swarm/v1/gossip freely. The nil-
// anchor case previously fell through Gossiper.ApplyEnvelope's "verify
// only when an anchor exists" path and merged the UNVERIFIED snapshot
// into the registry (and, with STS_DISTRIBUTOR_FROM_SWARM=1, steered
// relay backends with attacker-chosen addresses). Master-direct responses
// (enroll/heartbeat/sync — the operator-configured TLS channel) remain
// the ONLY snapshots applied without a pinned anchor.
func (a *Agent) ApplyInbound(env *Signed) error {
	if a.anchor() == nil {
		return errors.New("inbound peer snapshot refused: no trust anchor configured (fail closed)")
	}
	return a.applyEnvelope(env)
}

// ---- F22: typed maintenance directives (see maintenance.go) ----

// applyDirectiveOp verifies and applies a controller-issued typed
// maintenance directive carried inside a heartbeat response. EVERY step
// fails closed — a refused directive is ignored and surfaced as a
// diagnostic (state unchanged, lastErr visible):
//
//  1. envelope signature against the SAME pinned anchor that protects
//     membership snapshots (a foreign key never passes),
//  2. node-target match + closed action set + OpID monotonicity
//     (replay of an already-applied OpID — even with a flipped action —
//     is refused),
//  3. the node's own durable admin-authorized consent record.
//
// Only then the (idempotent) action applies and the state persists
// durably (maintenance.json: draining + op_high survive a restart).
func (a *Agent) applyDirectiveOp(env *Signed) {
	if env == nil || len(env.Payload) == 0 {
		return
	}
	anchor := a.anchor()
	if anchor == nil {
		a.setState(a.State(), errors.New("directive refused: no trust anchor configured"))
		return
	}
	if err := anchor.Verify(env); err != nil {
		a.setState(a.State(), fmt.Errorf("directive refused: signature: %v", err))
		return
	}
	var d MaintenanceDirective
	if err := json.Unmarshal(env.Payload, &d); err != nil {
		a.setState(a.State(), errors.New("directive refused: unparseable directive"))
		return
	}
	if d.NodeID != string(a.id.NodeID()) {
		a.setState(a.State(), fmt.Errorf("directive refused: targeted at %s, not this node", d.NodeID))
		return
	}
	if !ValidMaintenanceAction(d.Action) {
		a.setState(a.State(), fmt.Errorf("directive refused: action %q not in the closed set", d.Action))
		return
	}
	// F28: expiry check - a directive older than its bound is never
	// applied (the controller-side queue drops it with an audit event;
	// the node-side check protects against late delivery of stale ops).
	if DirectiveExpired(d, time.Now().Unix()) {
		a.setState(a.State(), fmt.Errorf("directive refused: expired (OpID %d, expires_at %d)", d.OpID, d.ExpiresAt))
		return
	}
	// P0-A: the legacy separate admin-consent gate is REMOVED — typed
	// maintenance directives are convenience wrappers under the SAME
	// single ToS consent (there is no second --admin-authorized
	// permission under tos-2026-12-10). The anchor signature, target
	// binding, closed action set, expiry and OpID replay guard above
	// remain the authorization chain.
	// F22 restart: a node with no restart supervisor wired REFUSES the
	// directive (fail closed) - nothing may exit a process that nobody
	// will bring back.
	if d.Action == ActionRestart && a.cfg.SelfRestart == nil {
		a.setState(a.State(), errors.New("directive refused: restart requested but no restart supervisor is wired"))
		return
	}
	// DURABLE APPLICATION BEFORE ACK (F28): the state change and the
	// ack high-water advance TOGETHER inside maintenance.json; if the
	// durable write fails, the in-memory change ROLLS BACK - the node
	// never acks an application it could not persist, and the
	// controller keeps the directive pending (idempotent retry).
	a.mu.Lock()
	if d.OpID <= a.opHigh { // replay guard (checked under the lock)
		a.mu.Unlock()
		a.setState(a.State(), fmt.Errorf("directive refused: replayed OpID %d (high-water %d)", d.OpID, a.opHigh))
		return
	}
	prevDraining, prevOpHigh, prevApplied := a.draining, a.opHigh, a.appliedOp
	a.opHigh = d.OpID
	a.appliedOp = d.OpID
	switch d.Action {
	case ActionDrain:
		a.draining = true
	case ActionResume:
		a.draining = false
	default: // restart | repair | route_*: drain state unchanged
	}
	// V15 route actions: the lease state machine runs INSIDE the same
	// durable-before-ack critical path — a lease that cannot verify,
	// bind, apply or persist NEVER advances the ack watermark (the
	// directive stays pending and the controller retries).
	var prevRoute routeplan.LeaseRecord
	var compensate func() // V16-04: kernel/announcement compensation on persist failure
	// V64 C-3′ steer actions: the identical discipline with its own
	// record + compensation (a failed persist UNDOES the DNAT).
	var prevSteer routeplan.SteeringLeaseRecord
	var steerCompensate func()
	if SteerAction(d.Action) {
		prevSteer = a.steerLease
		rec, err := a.applySteerDirective(d)
		if err != nil {
			a.opHigh, a.appliedOp, a.draining = prevOpHigh, prevApplied, prevDraining
			a.mu.Unlock()
			a.setState(a.State(), fmt.Errorf("steer directive refused: %v", err))
			return
		}
		a.setSteerLease(rec)
		if d.Action == ActionSteerAnnounce {
			steerCompensate = func() {
				if a.cfg.SteerApply != nil {
					if cerr := a.cfg.SteerApply(rec.Lease, false, nil); cerr != nil {
						a.steerEvent("steer_compensate_error", map[string]any{"vip": rec.Lease.VIP, "error": cerr.Error()})
					} else {
						a.steerEvent("steer_compensated", map[string]any{"vip": rec.Lease.VIP, "phase": "announce-persist-failed"})
					}
				}
			}
		} else {
			steerCompensate = func() {
				prevEnv := prevSteer.Envelope
				if prevSteer.Applied && !prevSteer.Lease.Expired(time.Now().Unix()) && TargetFresh(prevSteer.Lease, time.Now().Unix()) && a.cfg.SteerApply != nil {
					if cerr := a.cfg.SteerApply(prevSteer.Lease, true, &prevEnv); cerr != nil {
						a.steerEvent("steer_compensate_error", map[string]any{"vip": prevSteer.Lease.VIP, "error": cerr.Error()})
					} else {
						a.steerEvent("steer_compensated", map[string]any{"vip": prevSteer.Lease.VIP, "phase": "withdraw-persist-failed"})
					}
				} else if prevSteer.Applied {
					a.steerEvent("steer_compensate_skipped", map[string]any{"vip": prevSteer.Lease.VIP, "reason": "prior lease no longer valid (fail-closed)"})
				}
			}
		}
	}
	if RouteAction(d.Action) {
		prevRoute = a.routeLease
		rec, err := a.applyRouteDirective(d)
		if err != nil {
			a.opHigh, a.appliedOp, a.draining = prevOpHigh, prevApplied, prevDraining
			a.mu.Unlock()
			a.setState(a.State(), fmt.Errorf("route directive refused: %v", err))
			return
		}
		a.setRouteLease(rec)
		if d.Action == ActionRouteAnnounce {
			// the kernel now serves the VIP: a failed persist must UNDO it
			// (kernel and durable state never diverge silently)
			compensate = func() {
				if a.cfg.RouteApply != nil {
					if cerr := a.cfg.RouteApply(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface, false, nil); cerr != nil {
						a.routeEvent("route_compensate_error", map[string]any{"vip": rec.Lease.VIP, "error": cerr.Error()})
					} else {
						a.routeEvent("route_compensated", map[string]any{"vip": rec.Lease.VIP, "phase": "announce-persist-failed"})
					}
				}
				a.withdrawAnnouncement(rec.Lease.VIP)
			}
		} else {
			// the kernel no longer serves the VIP: a failed persist restores
			// the PREVIOUS authorized state when its lease is still valid
			// (an expired/invalid prior lease leaves the kernel clean — the
			// fail-closed outcome). The pending directive is re-delivered.
			compensate = func() {
				prevEnv := prevRoute.Envelope
				if prevRoute.Applied && !prevRoute.Lease.Expired(time.Now().Unix()) && a.cfg.RouteApply != nil {
					if cerr := a.cfg.RouteApply(prevRoute.Lease.VIP, prevRoute.Lease.PrefixLen, prevRoute.Lease.Iface, true, &prevEnv); cerr != nil {
						a.routeEvent("route_compensate_error", map[string]any{"vip": prevRoute.Lease.VIP, "error": cerr.Error()})
					} else {
						a.routeEvent("route_compensated", map[string]any{"vip": prevRoute.Lease.VIP, "phase": "withdraw-persist-failed"})
						a.announceLease(prevRoute)
					}
				} else if prevRoute.Applied {
					a.routeEvent("route_compensate_skipped", map[string]any{"vip": prevRoute.Lease.VIP, "reason": "prior lease no longer valid (fail-closed)"})
				}
			}
		}
	}
	a.mu.Unlock()
	// AUD-32 (V34 §6.1): the listener transition is part of the
	// application. A failed transition (e.g. a Resume rebind refused
	// because a port is busy) refuses the directive: no durable write,
	// no ack advance, the drain state and the closed port stay — the
	// controller sees the op pending and retries (recoverable).
	if a.cfg.OnDirective != nil {
		if herr := a.cfg.OnDirective(d); herr != nil {
			a.mu.Lock()
			a.draining, a.opHigh, a.appliedOp = prevDraining, prevOpHigh, prevApplied
			a.mu.Unlock()
			a.setState(a.State(), fmt.Errorf("directive refused: listener transition failed (OpID %d): %v", d.OpID, herr))
			return
		}
	}
	if err := a.persistMaintenance(); err != nil {
		// rollback: NOT applied, NOT acked (fail-visible; the
		// controller re-delivers on the next heartbeat). V16-04: the
		// KERNEL mutation is compensated so kernel/durable/memory agree.
		if compensate != nil {
			compensate()
		}
		if steerCompensate != nil {
			steerCompensate()
		}
		a.mu.Lock()
		a.draining, a.opHigh, a.appliedOp = prevDraining, prevOpHigh, prevApplied
		if RouteAction(d.Action) {
			a.setRouteLease(prevRoute)
		}
		if SteerAction(d.Action) {
			a.setSteerLease(prevSteer)
		}
		a.mu.Unlock()
		// AUD-32: the listener already transitioned — compensate it
		// back to the PREVIOUS drain state (Resume-done → re-Suspend,
		// Drain-done → re-Resume) so the listener never diverges from
		// the rolled-back durable state.
		if a.cfg.OnDirective != nil && (d.Action == ActionResume || d.Action == ActionDrain) {
			revert := MaintenanceDirective{NodeID: string(a.id.NodeID()), OpID: d.OpID, Action: ActionDrain}
			if d.Action == ActionDrain {
				revert.Action = ActionResume
			}
			if cerr := a.cfg.OnDirective(revert); cerr != nil {
				a.setState(a.State(), fmt.Errorf("directive rollback: listener compensation failed (OpID %d): %v", d.OpID, cerr))
				return
			}
		}
		a.setState(a.State(), fmt.Errorf("directive refused: durable application failed (OpID %d): %v", d.OpID, err))
		return
	}
	// V15: the route-lease state persists with the SAME durability
	// guarantee (failure rolls the whole application back — the directive
	// is never acked un-durably). V16-04: kernel compensation included.
	if RouteAction(d.Action) {
		if err := a.persistRouteLease(); err != nil {
			if compensate != nil {
				compensate()
			}
			a.mu.Lock()
			a.draining, a.opHigh, a.appliedOp = prevDraining, prevOpHigh, prevApplied
			a.mu.Unlock()
			a.setRouteLease(prevRoute)
			a.setState(a.State(), fmt.Errorf("directive refused: durable route-lease write failed (OpID %d): %v", d.OpID, err))
			return
		}
	}
	// V64: the steering-lease state persists with the same guarantee.
	if SteerAction(d.Action) {
		if err := a.persistSteerLease(); err != nil {
			if steerCompensate != nil {
				steerCompensate()
			}
			a.mu.Lock()
			a.draining, a.opHigh, a.appliedOp = prevDraining, prevOpHigh, prevApplied
			a.mu.Unlock()
			a.setSteerLease(prevSteer)
			a.setState(a.State(), fmt.Errorf("directive refused: durable steer-lease write failed (OpID %d): %v", d.OpID, err))
			return
		}
	}
	// durably applied - the next heartbeat acks it (AppliedOp)
	switch d.Action {
	case ActionDrain:
		a.setState("draining", nil)
	case ActionResume:
		a.setState("enrolled", nil)
	case ActionRepair:
		a.runRepair(d)
	case ActionRestart:
		a.setState("restarting", nil)
		go func() {
			// small grace: let this heartbeat response finish and
			// the state flush land before the graceful exit; the
			// ack of THIS OpID is carried by the FIRST heartbeat
			// after the restart (idempotent retry, F28).
			time.Sleep(2 * time.Second)
			a.cfg.SelfRestart()
		}()
	}
	if RouteAction(d.Action) {
		a.routeEvent("route_"+d.Action+"_applied", map[string]any{"op_id": d.OpID, "note": d.Note})
	}
}

// runRepair performs the bounded, typed self-repair checks (F22): native
// measurement readiness, durable state integrity and a re-persist of the
// peer registry. Findings land in stateDir/maintenance_report.json (never
// a secret) and in the agent diagnostics; nothing here is a generic
// command - the checks are a fixed, closed set.
func (a *Agent) runRepair(d MaintenanceDirective) {
	report := struct {
		OpID          int64    `json:"op_id"`
		At            int64    `json:"at"`
		Action        string   `json:"action"`
		NativeHealthy bool     `json:"native_healthy"`
		RegistryOK    bool     `json:"registry_ok"`
		RegistrySize  int      `json:"registry_members"`
		ConsentOK     bool     `json:"consent_ok"`
		Errors        []string `json:"errors,omitempty"`
	}{OpID: d.OpID, At: time.Now().Unix(), Action: ActionRepair}
	if a.cfg.NativeHealthy != nil {
		report.NativeHealthy = a.cfg.NativeHealthy()
	} else {
		report.NativeHealthy = true // no native plane wired (control-plane test)
	}
	if err := a.reg.Save(a.cfg.StateDir); err != nil {
		report.Errors = append(report.Errors, "registry re-persist failed: "+err.Error())
	} else {
		report.RegistryOK = true
	}
	report.RegistrySize = a.reg.Len()
	if a.cfg.RequireConsent != nil {
		if err := a.cfg.RequireConsent(); err != nil {
			report.Errors = append(report.Errors, "consent record check failed: "+err.Error())
		} else {
			report.ConsentOK = true
		}
	}
	if b, err := json.Marshal(report); err == nil && a.cfg.StateDir != "" {
		_ = os.WriteFile(a.cfg.StateDir+"/maintenance_report.json", b, 0o644)
	}
	if len(report.Errors) > 0 {
		a.setState(a.State(), errors.New("repair completed with findings: "+strings.Join(report.Errors, "; ")))
	}
}

// maintenanceFile is the durable F22/F28 state: the drain flag, the applied
// directive OpID high-water (replay guard across restarts) and the DURABLY-
// APPLIED ack high-water (the value acked to the controller in heartbeats).
type maintenanceFile struct {
	Draining  bool  `json:"draining"`
	OpHigh    int64 `json:"op_high"`
	AppliedOp int64 `json:"applied_op"`
}

// persistMaintenance writes the durable maintenance state atomically.
// F28: errors are RETURNED (never swallowed) — a directive that cannot be
// persisted is not applied and not acked (fail-visible rollback upstream).
func (a *Agent) persistMaintenance() error {
	if a.cfg.StateDir == "" {
		return nil
	}
	a.mu.Lock()
	st := maintenanceFile{Draining: a.draining, OpHigh: a.opHigh, AppliedOp: a.appliedOp}
	a.mu.Unlock()
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	// V50-S5: durable (fsync) write — directive ack state is transactional.
	if err := durable.WriteFileAtomic(filepath.Join(a.cfg.StateDir, "maintenance.json"), b, 0o600); err != nil {
		return fmt.Errorf("write maintenance.json: %w", err)
	}
	return nil
}

// loadMaintenance restores the durable maintenance state (NewAgent path).
// A corrupt file is a hard error (fail closed, like a corrupt registry).
func (a *Agent) loadMaintenance() error {
	b, err := os.ReadFile(filepath.Join(a.cfg.StateDir, "maintenance.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("agent: maintenance.json: %w", err)
	}
	var m maintenanceFile
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("agent: corrupt maintenance.json: %w", err)
	}
	a.draining = m.Draining
	a.opHigh = m.OpHigh
	a.appliedOp = m.AppliedOp
	if a.appliedOp > a.opHigh {
		a.appliedOp = a.opHigh // never ack beyond the applied high-water
	}
	if a.draining {
		a.state = "draining"
	}
	return nil
}

// masterLocator is the durable last-known-good controller locator file
// (stateDir/master_locator.json, written only from VERIFIED snapshots).
// V7b (F30/T19): carries the INDEPENDENT locator revision, the bounded
// fallback locators and the approved Guest list from the newest verified
// announcement, so a cold restart restores the complete locator state.
type masterLocator struct {
	MasterAPI  string   `json:"master_api"`
	Revision   int64    `json:"revision"`
	UpdatedAt  int64    `json:"updated_at"`
	LocatorRev int64    `json:"locator_rev,omitempty"`
	Fallbacks  []string `json:"fallbacks,omitempty"`
	Guests     []string `json:"guest_locators,omitempty"`
}

// loadLocator restores the durable controller locator (NewAgent path).
// A corrupt file is a hard error (fail closed, like a corrupt registry).
func (a *Agent) loadLocator() error {
	b, err := os.ReadFile(filepath.Join(a.cfg.StateDir, "master_locator.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("agent: master_locator.json: %w", err)
	}
	var loc masterLocator
	if err := json.Unmarshal(b, &loc); err != nil {
		return fmt.Errorf("agent: corrupt master_locator.json: %w", err)
	}
	if loc.MasterAPI != "" {
		// written only from VERIFIED snapshots or proof-by-interaction
		// enrollments — restore unconditionally (F16/F17)
		a.masterURL = loc.MasterAPI
		a.masterRev = loc.Revision
		a.locatorRev = loc.LocatorRev
		a.fallbacks = append([]string(nil), loc.Fallbacks...)
		a.guests = append([]string(nil), loc.Guests...)
	}
	return nil
}

// persistLocatorLocked atomically rewrites master_locator.json from the
// current in-memory locator state. Best-effort (in-memory state still
// advances); the durable copy is what makes cold restarts recover.
func (a *Agent) persistLocatorLocked() {
	if a.cfg.StateDir == "" {
		return
	}
	b, err := json.Marshal(masterLocator{
		MasterAPI:  a.masterURL,
		Revision:   a.masterRev,
		UpdatedAt:  time.Now().Unix(),
		LocatorRev: a.locatorRev,
		Fallbacks:  append([]string(nil), a.fallbacks...),
		Guests:     append([]string(nil), a.guests...),
	})
	if err != nil {
		return
	}
	// V50-S5: durable (fsync) write.
	if durable.WriteFileAtomic(filepath.Join(a.cfg.StateDir, "master_locator.json"), b, 0o600) != nil {
		return
	}
}

// LocatorState returns the agent's currently APPLIED locator state (F30/T19
// diagnostics/ack surface): the active URL, the independent locator
// revision and the verified fallback list.
func (a *Agent) LocatorState() (master string, locatorRev int64, fallbacks []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.masterURL, a.locatorRev, append([]string(nil), a.fallbacks...)
}

// GuestLocators returns the approved Guest Discovery URLs learned from the
// newest verified announcement (F31/T20): merged at bootstrap with the
// operator-configured STS_GUEST_BOOTSTRAP list (announced list wins as the
// verified source; the operator list remains a local last-resort seed).
func (a *Agent) GuestLocators() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.guests...)
}

// SafeLocatorURL validates the shape of a controller locator URL before it
// is adopted or dialed (F30/T19 endpoint safety, agent side): absolute
// http(s) URL, host present, explicit port optional but no userinfo,
// query or fragment, bounded length. DNS/public-address/TLS preflight is
// enforced CONTROLLER-side before an announcement is signed (see
// control locator preflight); the agent-side check is the last line of
// defense against malformed locators inside otherwise valid envelopes.
func SafeLocatorURL(u string) error {
	if u == "" {
		return errors.New("swarm: empty locator")
	}
	if len(u) > 2048 {
		return errors.New("swarm: locator too long")
	}
	p, err := url.Parse(u)
	if err != nil {
		return fmt.Errorf("swarm: locator parse: %w", err)
	}
	if p.Scheme != "http" && p.Scheme != "https" {
		return fmt.Errorf("swarm: locator scheme must be http or https, got %q", p.Scheme)
	}
	if p.Host == "" {
		return errors.New("swarm: locator missing host")
	}
	if p.User != nil || p.RawQuery != "" || p.Fragment != "" || p.RawFragment != "" {
		return errors.New("swarm: locator must not carry userinfo/query/fragment")
	}
	return nil
}

// adoptLocator applies the locator state of a VERIFIED snapshot envelope
// (F16 + F30/T19). Adoption is keyed on the INDEPENDENT LocatorRev when the
// envelope carries locator state (rev > 0): strictly-newer revisions apply
// (locator-only changes and manual force re-announcements advance it even
// when the membership Revision is unchanged); equal or older revisions and
// conflicting same-revision claims never move it. Legacy envelopes without
// locator state (rev == 0) keep the original Revision-monotonic behavior.
// Expiry is honored: an announcement whose lease has ended is never adopted
// (the last-known-good locator is kept; the controller is reported via
// health state, not fabricated). The durable last-known-good copy is
// rewritten atomically so a cold restart with a stale seed still recovers.
func (a *Agent) adoptLocator(doc *SnapshotDoc) {
	if doc == nil || doc.MasterAPI == "" {
		return
	}
	if err := SafeLocatorURL(doc.MasterAPI); err != nil {
		// malformed locator inside a VERIFIED envelope: refuse to adopt
		// (fail closed) and surface it as the loop error
		a.setState(a.State(), fmt.Errorf("locator refused: %v", err))
		return
	}
	for _, f := range doc.Fallbacks {
		if err := SafeLocatorURL(f); err != nil {
			a.setState(a.State(), fmt.Errorf("fallback locator refused: %v", err))
			return
		}
	}
	a.mu.Lock()
	newer := false
	if doc.LocatorRev > 0 {
		// V7b: independent locator revision governs
		if doc.LocatorRev > a.locatorRev {
			newer = true
		}
	} else if doc.Revision > a.masterRev {
		// legacy envelope: membership-revision monotonic fallback (F16)
		newer = true
	}
	if !newer {
		a.mu.Unlock()
		return
	}
	if doc.LocatorExpiresAt > 0 && time.Now().Unix() > doc.LocatorExpiresAt {
		// expired announcement: keep last-known-good, never adopt
		a.mu.Unlock()
		a.setState(a.State(), errors.New("locator refused: announcement expired"))
		return
	}
	a.masterURL = doc.MasterAPI
	a.masterRev = doc.Revision
	a.locatorRev = doc.LocatorRev
	a.fallbacks = boundedStrs(doc.Fallbacks, maxFallbackLocators)
	a.guests = boundedStrs(doc.Guests, maxGuestLocators)
	a.persistLocatorLocked()
	a.mu.Unlock()
}

// maxFallbackLocators / maxGuestLocators bound the adopted lists (bounded
// announcement state, CONTRACT §0.2.1).
const (
	maxFallbackLocators = 4
	maxGuestLocators    = 8
)

// boundedStrs returns a deduplicated, bounded copy of s.
func boundedStrs(s []string, max int) []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, 0, len(s))
	seen := map[string]bool{}
	for _, v := range s {
		if v == "" || seen[v] || len(out) >= max {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// nextSeq allocates the next per-agent request sequence from the DURABLE
// counter and persists it BEFORE the request is signed and sent (F18): a
// restarting node continues above its pre-restart traffic, so captured
// pre-restart heartbeats can never be replayed against the controller's
// accepted high-water.
// F29: the increment AND the durable write are one serialized critical
// section (the heartbeat and sync loops allocate concurrently — the old
// code wrote the SAME tmp path outside the lock, racing and corrupting
// each other). A failed durable write rolls the counter back and returns
// an error: the supposedly-durable request is NOT sent (fail visible; the
// native plane is untouched and the next tick retries).
func (a *Agent) nextSeq() (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hbSeq++
	n := a.hbSeq
	if a.cfg.StateDir != "" {
		if err := a.persistSeqLocked(n); err != nil {
			a.hbSeq-- // the durable counter did NOT advance
			return 0, fmt.Errorf("agent: durable sequence persist failed (request NOT sent): %w", err)
		}
	}
	return n, nil
}

// persistSeqLocked records the sequence high-water durably (atomic
// tmp+rename, 0600). Must be called with a.mu held (F29 serialization);
// errors propagate to nextSeq which refuses to send the request.
func (a *Agent) persistSeqLocked(n int64) error {
	b, err := json.Marshal(struct {
		Seq int64 `json:"seq"`
		At  int64 `json:"at"`
	}{Seq: n, At: time.Now().Unix()})
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.cfg.StateDir, "agent_seq.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.cfg.StateDir, "agent_seq.json"))
}

// loadSeq restores the durable request-sequence high-water (NewAgent path).
// A corrupt file is a hard error (fail closed).
func (a *Agent) loadSeq() error {
	b, err := os.ReadFile(filepath.Join(a.cfg.StateDir, "agent_seq.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("agent: agent_seq.json: %w", err)
	}
	var s struct {
		Seq int64 `json:"seq"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("agent: corrupt agent_seq.json: %w", err)
	}
	if s.Seq > 0 {
		a.hbSeq = s.Seq
	}
	return nil
}

// anchor adapts the configured trust anchor to the Anchor interface.
func (a *Agent) anchor() Anchor {
	if len(a.cfg.TrustPub) == 0 {
		return nil
	}
	return SingleAnchor{Pub: a.cfg.TrustPub}
}

func (a *Agent) persistRegistry() {
	if err := a.reg.Save(a.cfg.StateDir); err != nil {
		// best-effort: native plane unaffected; surfaced in diagnostics
		_ = err
	}
}

// ---- transport helpers (bounded) ----

func (a *Agent) getJSON(ctx context.Context, client *http.Client, base, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	return a.do(ctx, client, req)
}

func (a *Agent) postJSON(ctx context.Context, client *http.Client, base, path string, body []byte) ([]byte, error) {
	// V61: the encrypted overlay is the PREFERRED transport for members
	// with a live tunnel session (same request bytes, same signatures —
	// only the carrier changes). Ready() is an instant decision, so an
	// unestablished path costs nothing here; any tunnel error falls back
	// to the public HTTPS path in the same call.
	if a.cfg.TunnelTransport != nil && a.cfg.TunnelTransport.Ready(base) {
		if resp, err := a.cfg.TunnelTransport.Call(ctx, base, path, body); err == nil {
			return resp, nil
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(base, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return a.do(ctx, client, req)
}

// postTo posts body to an absolute peer endpoint + path. (V61: prefers
// the encrypted overlay for live sessions, same fallback discipline as
// postJSON.)
func (a *Agent) postTo(ctx context.Context, client *http.Client, endpoint, path string, body []byte) ([]byte, error) {
	if a.cfg.TunnelTransport != nil && a.cfg.TunnelTransport.Ready(endpoint) {
		if resp, err := a.cfg.TunnelTransport.Call(ctx, endpoint, path, body); err == nil {
			return resp, nil
		}
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(u.String(), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return a.do(ctx, client, req)
}

func (a *Agent) do(ctx context.Context, client *http.Client, req *http.Request) ([]byte, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(io.LimitReader(resp.Body, 1<<20)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func fmtInt(v int64) string { return fmt.Sprintf("%d", v) }

func fmtF64(v float64) string { return fmt.Sprintf("%.3f", v) }

// ---- wire types (client-side copies; control package mirrors) ----

// EnrollResult mirrors control.EnrollResult for the client side (kept in
// swarm package so the agent has no import cycle with control).
type EnrollResult struct {
	Accepted bool            `json:"accepted"`
	Reason   string          `json:"reason,omitempty"`
	Member   json.RawMessage `json:"member,omitempty"`
	Snapshot json.RawMessage `json:"snapshot,omitempty"` // controller-SIGNED member list (Signed envelope)
	Policy   json.RawMessage `json:"policy,omitempty"`   // signed envelope
}

// EnrollRequest mirrors control.Enrollment (client-side copy, no cycle).
type EnrollRequest struct {
	NodeID         string `json:"node_id"`
	PubKey         []byte `json:"pub_key"`
	Endpoint       string `json:"endpoint"`
	Role           string `json:"role"`
	NodeName       string `json:"node_name,omitempty"`
	NodeCity       string `json:"node_city,omitempty"`
	NodeProvince   string `json:"node_province,omitempty"`
	NodeCountry    string `json:"node_country,omitempty"`
	NodeAddress    string `json:"node_address,omitempty"` // exact — controller inventory only
	Region         string `json:"region,omitempty"`
	Version        string `json:"version,omitempty"`
	EncPub         string `json:"enc_pub"` // P0-C: X25519 pub half for sealed admin tasks
	ConsentVersion string `json:"consent_version"`
	TermsAccepted  bool   `json:"terms_accepted"`
	ChallengeNonce string `json:"challenge_nonce"`
	ChallengeSig   []byte `json:"challenge_sig"`
	// V61: the node's WireGuard public key (base64). UNSIGNED on the wire
	// like Version/DedicatedHost (adding it to the binder would break
	// every deployed binary's enrollment signature); TLS-protected on the
	// public path, and inside the overlay the key possession itself is
	// proven cryptographically by every completed handshake (a forged
	// wg_pub yields a peer that can never come up — fail closed).
	// V62 WG-SEC-01: WgAttest additionally signs pub with the node identity
	// key (versioned "wg1" binder; separate from the enrollment binder so
	// old controllers keep verifying enrollments — rolling upgrade safe).
	WgPub    string `json:"wg_pub,omitempty"`
	WgAttest []byte `json:"wg_attest,omitempty"`
	// V65 WGR3 (Workstream C): the relay-SIGN public key + "wg2"
	// attestation. UNSIGNED field on the wire (the same rolling-upgrade
	// constraint as wg_pub — adding it to the enrollment binder would
	// break every deployed binary's signature); the attest binds it to
	// the node identity and controllers at/above this version refuse a
	// mismatched pair.
	WgRelaySignPub string `json:"wg_rsig_pub,omitempty"`
	WgAttest2      []byte `json:"wg_attest2,omitempty"`
}

// HeartbeatRequest is the signed liveness update (F05). AppliedOp (F28)
// acks the highest durably-applied maintenance directive OpID — the
// controller drops its pending directive only when this ack arrives, so a
// lost HTTP response can no longer lose a delivered command.
// LocatorRev (F30/T19) acks the highest APPLIED controller locator
// announcement revision — the controller's re-announce status surface uses
// it to report truthful acknowledgement coverage per member.
type HeartbeatRequest struct {
	NodeID     string  `json:"node_id"`
	Endpoint   string  `json:"endpoint"`
	Health     string  `json:"health"` // node self-report: healthy|degraded|draining
	Version    string  `json:"version,omitempty"`
	At         int64   `json:"at"`                    // unix seconds (skew-bounded)
	Seq        int64   `json:"seq"`                   // per-node monotonic (durable across restart, F18)
	AppliedOp  int64   `json:"applied_op,omitempty"`  // F28: durable-application ack (signed)
	LocatorRev int64   `json:"locator_rev,omitempty"` // F30/T19: applied locator revision ack (signed)
	CapacityDL float64 `json:"capacity_dl,omitempty"`
	CapacityUL float64 `json:"capacity_ul,omitempty"`
	// V17 §5: per-session loss accounting metadata (bounded; digest
	// signed via Binder). Advisory metadata — membership semantics never
	// depend on it.
	LossSessions []LossSessionReport `json:"loss_sessions,omitempty"`
	LossDigest   string              `json:"loss_digest,omitempty"` // sha256 hex over canonical JSON of LossSessions
	// V61: overlay coordination fields. V62 WG-SEC-01: WgAttest is the
	// identity-key signature over the versioned attestation string (see
	// signWGAttest) — required by controllers at/above the attest floor.
	WgPub          string `json:"wg_pub,omitempty"`           // this node's WireGuard public key (base64)
	WgSTUNEndpoint string `json:"wg_stun_endpoint,omitempty"` // self-observed mapped UDP endpoint "ip:port" (advisory)
	WgAttest       []byte `json:"wg_attest,omitempty"`        // V62: ed25519 over WGAttestBinder()
	// V65 WGR3 (Workstream C): the node's relay-SIGN public key (base64)
	// with its "wg2" attestation (ed25519 over WGAttest2Binder). The field
	// rides the heartbeat unsigned — the attest binds it to the identity.
	WgRelaySignPub string `json:"wg_rsig_pub,omitempty"` // V65: ed25519 relay-sign pub (base64)
	WgAttest2      []byte `json:"wg_attest2,omitempty"`  // V65: ed25519 over WGAttest2Binder()
	// V68 session-load evidence (wire-safe: OUTSIDE the base Binder —
	// an old controller's Binder() is unchanged, so the heartbeat
	// signature still verifies; a NEW controller additionally verifies
	// the attestation before trusting the count).
	MeasurementSessions int    `json:"measurement_sessions,omitempty"`
	MeasurementAttest   []byte `json:"measurement_attest,omitempty"` // ed25519 over MeasurementSessionsBinder()
	// V70 P0.4: per-direction LINK CAPACITY ESTIMATE (Mbps; the node's
	// observed high-water mark, slowly decaying) — OUTSIDE the base
	// Binder (wire-compatible), distinct from capacity_dl/ul which are
	// the CURRENT LOAD EWMA.
	LinkCapacityDL float64 `json:"link_capacity_dl,omitempty"`
	LinkCapacityUL float64 `json:"link_capacity_ul,omitempty"`
	// V70 Phase 3 (F70-09): per-direction evidence freshness — the unix
	// seconds of the last MATERIAL CORROBORATION of each estimate (a
	// sample that rose the high-water mark or demonstrated a substantial
	// fraction of it). 0 = estimate present but never corroborated /
	// legacy pre-V70.3 daemon (UNKNOWN freshness — qualification treats
	// such evidence as stale, never fresh).
	LinkObservedDL int64 `json:"link_observed_dl,omitempty"`
	LinkObservedUL int64 `json:"link_observed_ul,omitempty"`
	// V70 Phase 3 (F70-06): the "lcap2" attestation — the identity-key
	// signature over LinkCapacityBinderV2 binding BOTH estimates and
	// BOTH observation timestamps to this member and this heartbeat.
	// A controller at/above V70.3 records link capacity ONLY from a
	// valid lcap2 (a value without it stays unrecorded — a legacy node
	// never looks verified).
	LinkAttest []byte `json:"link_attest,omitempty"`
	// V70 P0.4: direction-split counts under their own "msess2" attest.
	MeasurementSessionsDL int    `json:"measurement_sessions_dl,omitempty"`
	MeasurementSessionsUL int    `json:"measurement_sessions_ul,omitempty"`
	MeasurementAttestDL   []byte `json:"measurement_attest_dl,omitempty"` // ed25519 over MeasurementSessionsBinderV2()
	Sig                   []byte `json:"sig"`                             // over Binder()
}

// MeasurementSessionsBinder is the canonical V68 "msess" attestation
// message: the node's identity-key signature over its REAL active
// measurement-session count. Nonce = fmtInt(hb.At) (skew-bounded, replay
// window shared with the heartbeat). "|" is rejected in NodeID by the
// controller, so the join is unambiguous.
func MeasurementSessionsBinder(nodeID string, at int64, count int) string {
	return strings.Join([]string{"msess", nodeID, fmtInt(at), fmtInt(int64(count))}, "|")
}

// MeasurementSessionsBinderV2 is the V70 direction-split "msess2"
// attestation string (total + per-direction counts). It exists only when
// the sender provides DL/UL counts; the V68 binder above stays canonical
// for the total.
func MeasurementSessionsBinderV2(nodeID string, at int64, count, dl, ul int) string {
	return strings.Join([]string{"msess2", nodeID, fmtInt(at), fmtInt(int64(count)), fmtInt(int64(dl)), fmtInt(int64(ul))}, "|")
}

// LinkCapacityBinderV2 is the V70 Phase-3 "lcap2" attestation string: the
// node's identity-key signature over BOTH per-direction link-capacity
// estimates AND their observation timestamps (F70-06/F70-09). Floats use a
// fixed 3-decimal format so both sides sign byte-identical strings.
func LinkCapacityBinderV2(nodeID string, at int64, linkDL, linkUL float64, observedDL, observedUL int64) string {
	return strings.Join([]string{"lcap2", nodeID, fmtInt(at),
		fmtMbps(linkDL), fmtMbps(linkUL), fmtInt(observedDL), fmtInt(observedUL)}, "|")
}

// fmtMbps renders a capacity value deterministically for the lcap2 binder
// (both signer and verifier use this exact format).
func fmtMbps(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}

// WGAttestBinder is the canonical V62 WG-SEC-01 attestation message. "|"
// is rejected in every covered field by the controller, so the join is
// unambiguous. The version tag makes the format explicit on the wire.
//   - heartbeat: nonce = fmtInt(hb.At) — the carrying message's
//     skew-bounded timestamp (replays fail the 300s bound).
//   - enrollment: nonce = "n:" + the controller-issued challenge nonce —
//     bound to the very challenge the enrollment itself just proved.
func WGAttestBinder(nodeID, wgPub, wgSTUNEndpoint, nonce string) string {
	return strings.Join([]string{"wg1", nodeID, wgPub, wgSTUNEndpoint, nonce}, "|")
}

// WGAttest2Binder is the canonical V65 WGR3 attestation message ("wg2" —
// the wg1 attestation is UNCHANGED so old controllers keep verifying; this
// binder additionally covers the relay-SIGN public key). Same "|" rules.
func WGAttest2Binder(nodeID, wgPub, wgRelaySignPub, wgSTUNEndpoint, nonce string) string {
	return strings.Join([]string{"wg2", nodeID, wgPub, wgRelaySignPub, wgSTUNEndpoint, nonce}, "|")
}

// signWGAttest produces the identity-key signature over the versioned
// attestation (WG-SEC-01: a substituted wg_pub cannot produce it; rotation
// by the SAME identity is a fresh, valid signature).
func (a *Agent) signWGAttest(wgPub, wgSTUN, nonce string) []byte {
	if a == nil || a.id == nil {
		return nil
	}
	return ed25519.Sign(a.id.Priv, []byte(WGAttestBinder(string(a.id.NodeID()), wgPub, wgSTUN, nonce)))
}

// signWGAttest2 produces the identity-key signature over the V65 "wg2"
// attestation (a substituted wg_rsig_pub cannot produce it; rotation by
// the SAME identity is a fresh, valid signature).
func (a *Agent) signWGAttest2(wgPub, wgRelaySignPub, wgSTUN, nonce string) []byte {
	if a == nil || a.id == nil {
		return nil
	}
	return ed25519.Sign(a.id.Priv, []byte(WGAttest2Binder(string(a.id.NodeID()), wgPub, wgRelaySignPub, wgSTUN, nonce)))
}

// LossSessionReport is one session's loss accounting as reported by one
// worker (the native plane's per-UUID snapshot; json shape identical to
// native.LossSummary by design).
type LossSessionReport struct {
	UUID        string `json:"uuid"`
	IP          string `json:"ip"`
	Count       int64  `json:"count"`
	Dupes       int64  `json:"dupes"`
	MaxSeq      int64  `json:"max_seq"`
	Armed       bool   `json:"armed"`
	Last        int64  `json:"last"`
	UploadBytes int64  `json:"upload_bytes,omitempty"` // V20: per-UUID upload-byte share (UPLOAD_STATS {"b"} coherence)
}

// Binder is the canonical heartbeat proof message. "|" is rejected in
// every field by the controller, so the join is unambiguous.
func (h HeartbeatRequest) Binder() string {
	return strings.Join([]string{
		h.NodeID, h.Endpoint, h.Health, h.Version,
		fmtInt(h.At), fmtInt(h.Seq), fmtInt(h.AppliedOp), fmtInt(h.LocatorRev),
		fmtF64(h.CapacityDL), fmtF64(h.CapacityUL),
		h.LossDigest,
	}, "|")
}

// HeartbeatResult acknowledges + carries the fresh signed snapshot, and
// (F22) may carry ONE controller-signed typed maintenance directive
// envelope in Op — delivered exactly once by the controller.
type HeartbeatResult struct {
	OK          bool            `json:"ok"`
	Reason      string          `json:"reason,omitempty"`
	Snapshot    json.RawMessage `json:"snapshot,omitempty"`     // Signed envelope
	SnapshotRev int64           `json:"snapshot_rev,omitempty"` // F23: skip re-applying identical revisions
	Op          json.RawMessage `json:"op,omitempty"`           // Signed MaintenanceDirective envelope
}

// SyncRequest is the signed pull of the authoritative member snapshot.
type SyncRequest struct {
	NodeID string `json:"node_id"`
	At     int64  `json:"at"`
	Seq    int64  `json:"seq"`
	Sig    []byte `json:"sig"`
}

func (s SyncRequest) Binder() string {
	return strings.Join([]string{s.NodeID, fmtInt(s.At), fmtInt(s.Seq)}, "|")
}

// SyncResult carries the controller-signed snapshot.
type SyncResult struct {
	OK          bool            `json:"ok"`
	Reason      string          `json:"reason,omitempty"`
	Snapshot    json.RawMessage `json:"snapshot,omitempty"`     // Signed envelope
	SnapshotRev int64           `json:"snapshot_rev,omitempty"` // F23: skip re-applying identical revisions
}
