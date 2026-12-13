// Package control implements the Master controller API (authenticated
// HTTPS): enrollment, heartbeats, discovery, signed membership snapshots,
// policy/manifest publication, protected inventory and revocation
// distribution. The control plane carries no measurement payload.
//
// V3 P0 hardening on top of Phase A:
//   - NodeID is validated against the public-key fingerprint (F03).
//   - EVERY enrollment metadata field is bound into the challenge proof
//     (F03: endpoint/geo/role cannot be swapped after signing).
//   - Revoked members cannot re-enroll (revocation is not bypassable).
//   - Durable registry write failures are VISIBLE: enrollment that cannot
//     persist answers not-accepted (F04) — never acknowledged membership
//     without the write.
//   - Heartbeats (F05): signed liveness with clock-skew bound; controller
//     tracks LastSeen/health transitions/endpoint moves; health sweeper
//     marks suspect/offline. V4 (F18): acceptance is replay-safe across
//     restarts via a durable per-member sequence high-water; failed
//     durable writes roll the in-memory record back; probes are role-aware
//     (controller-only members are not native-probed).
//   - Membership snapshots are controller-SIGNED envelopes (SnapshotDoc)
//     served on enroll/heartbeat/sync and gossiped between peers (F02/F06).
//   - Protected geographic inventory (T16): exact NodeAddress is stored in
//     inventory.json and served only on the operator-authenticated route;
//     member records carry only display name + coarse location.
//   - No shared universal credential: node routes authenticate with the
//     node's own key; operator routes use the operator bearer (F02).
package control

import (
        "bytes"
        "context"
        "crypto/ed25519"
        "encoding/base64"
        "encoding/hex"
        "encoding/json"
        "fmt"
        "io"
        "net"
        "net/http"
        "net/url"
        "os"
        "path/filepath"
        "sort"
        "strconv"
        "strings"
        "sync"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/executor"
        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// Enrollment is the request a fresh node sends to join the swarm.
// Admission is automatic after explicit durable consent (version match) AND
// a valid single-use challenge proof whose signature binds EVERY field
// stored by the controller.
type Enrollment struct {
        NodeID         string `json:"node_id"`
        PubKey         []byte `json:"pub_key"` // ed25519 public key
        Endpoint       string `json:"endpoint"`
        Role           string `json:"role"` // requested: node | master | node+guest
        NodeName       string `json:"node_name,omitempty"`
        NodeCity       string `json:"node_city,omitempty"`
        NodeProvince   string `json:"node_province,omitempty"`
        NodeCountry    string `json:"node_country,omitempty"`
        NodeAddress    string `json:"node_address,omitempty"` // exact — inventory only
        Region         string `json:"region,omitempty"`
        Version        string `json:"version,omitempty"`
        EncPub         string `json:"enc_pub"` // X25519 pub half (64 hex) for sealed admin tasks (P0-C, mandatory)
        ConsentVersion string `json:"consent_version"`
        TermsAccepted  bool   `json:"terms_accepted"`
        DedicatedHost  bool   `json:"dedicated_host,omitempty"`
        ChallengeNonce string `json:"challenge_nonce"` // nonce being proven
        ChallengeSig   []byte `json:"challenge_sig"`   // over the full metadata binder
}

// Binder is the canonical enrollment proof message. Every field stored by
// the controller participates, so a swapped endpoint/role/geo/enc-key after
// signing is detectable. "|" is rejected in all fields first.
func (e Enrollment) Binder() string {
        return strings.Join([]string{
                e.NodeID, e.ChallengeNonce, e.ConsentVersion,
                e.Endpoint, e.Role, e.EncPub,
                e.NodeName, e.NodeCity, e.NodeProvince, e.NodeCountry, e.Region, e.NodeAddress,
        }, "|")
}

// EnrollResult confirms membership + the current signed snapshot.
type EnrollResult struct {
        Accepted bool            `json:"accepted"`
        Reason   string          `json:"reason,omitempty"`
        Member   *swarm.Member   `json:"member,omitempty"`
        Snapshot json.RawMessage `json:"snapshot,omitempty"` // Signed envelope (SnapshotDoc)
        Policy   json.RawMessage `json:"policy,omitempty"`   // Signed envelope
}

// HeartbeatRequest mirrors swarm.HeartbeatRequest (no import cycle).
// AppliedOp (F28) acks the highest durably-applied maintenance directive.
// LocatorRev (F30/T19) acks the highest APPLIED controller locator
// announcement revision (signed in the Binder, tracked for truthful status).
type HeartbeatRequest struct {
        NodeID     string  `json:"node_id"`
        Endpoint   string  `json:"endpoint"`
        Health     string  `json:"health"`
        Version    string  `json:"version,omitempty"`
        At         int64   `json:"at"`
        Seq        int64   `json:"seq"`
        AppliedOp  int64   `json:"applied_op,omitempty"`  // F28 ack (signed in Binder)
        LocatorRev int64   `json:"locator_rev,omitempty"` // F30/T19 locator ack (signed in Binder)
        CapacityDL float64 `json:"capacity_dl,omitempty"`
        CapacityUL float64 `json:"capacity_ul,omitempty"`
        // V17 §5: per-session loss accounting metadata (advisory; digest
        // signed via Binder — integrity verified, membership unaffected).
        LossSessions []swarm.LossSessionReport `json:"loss_sessions,omitempty"`
        LossDigest   string                    `json:"loss_digest,omitempty"`
        Sig          []byte                    `json:"sig"`
}

func (h HeartbeatRequest) Binder() string {
        return strings.Join([]string{
                h.NodeID, h.Endpoint, h.Health, h.Version,
                strconv.FormatInt(h.At, 10), strconv.FormatInt(h.Seq, 10),
                strconv.FormatInt(h.AppliedOp, 10), strconv.FormatInt(h.LocatorRev, 10),
                fmt.Sprintf("%.3f", h.CapacityDL), fmt.Sprintf("%.3f", h.CapacityUL),
                h.LossDigest,
        }, "|")
}

// SyncRequest mirrors swarm.SyncRequest.
type SyncRequest struct {
        NodeID string `json:"node_id"`
        At     int64  `json:"at"`
        Seq    int64  `json:"seq"`
        Sig    []byte `json:"sig"`
}

func (s SyncRequest) Binder() string {
        return strings.Join([]string{s.NodeID, strconv.FormatInt(s.At, 10), strconv.FormatInt(s.Seq, 10)}, "|")
}

// InventoryRecord is the PROTECTED geographic record (T16): exact physical
// address and coordinates are operator-only data, never in members/gossip.
type InventoryRecord struct {
        NodeID       string `json:"node_id"`
        NodeName     string `json:"node_name"`
        NodeAddress  string `json:"node_address"`
        NodeCity     string `json:"node_city"`
        NodeProvince string `json:"node_province"`
        NodeCountry  string `json:"node_country"`
        Region       string `json:"region,omitempty"`
        UpdatedAt    int64  `json:"updated_at"`
}

// DiscoveryDoc is the COARSE public discovery document served on
// GET /swarm/v1/discovery (and cached by the optional CF guest): network
// identity, controller location, node count and coarse regions ONLY — no
// endpoints, no exact physical addresses, no public keys, no health detail.
// It is served inside a controller-SIGNED envelope (plus the exact payload
// bytes base64-encoded so thin clients can verify without re-serialization).
type DiscoveryDoc struct {
        NetworkID string   `json:"network_id"`
        MasterAPI string   `json:"master_api,omitempty"`
        NodeCount int      `json:"node_count"`
        Regions   []string `json:"regions,omitempty"`
        // Guest locators (F17/CONTRACT §0.3): the operator-configured Guest
        // Discovery workers serving THIS network's signed records. They travel
        // inside the SIGNED document, so every consumer (node, guest, thin
        // client) learns verified guest locators without a fixed controller-
        // origin dependency. Minimal public bootstrap metadata ONLY.
        Guests []string `json:"guest_locators,omitempty"`
        // AdminPub (P0-C): the Controller administration signer public key
        // (64 hex), inside the SIGNED document, so every verified consumer
        // (node executor anchor bootstrap, installer) learns it from the same
        // signature chain as the rest of the public metadata.
        AdminPub string `json:"admin_pub,omitempty"`
        // F30/T19 (V7b): independent locator revision, bounded fallbacks and
        // the announcement lease. Consumers (Agent Guest recovery, Guest
        // Worker origin refresh) MUST verify NetworkID, freshness, expiry
        // and monotonic revision before adopting the locator.
        LocatorRev int64    `json:"locator_rev,omitempty"`
        Fallbacks  []string `json:"fallbacks,omitempty"`
        ExpiresAt  int64    `json:"expires_at,omitempty"`
        UpdatedAt  int64    `json:"updated_at"`
}

// MaxFieldLen bounds every string field arriving over the wire.
const MaxFieldLen = 128

// SweeperConfig drives the offline/suspect health classifier.
type SweeperConfig struct {
        Interval     time.Duration // default 30s
        SuspectAfter time.Duration // default 90s (3 missed heartbeats)
        OfflineAfter time.Duration // default 300s
}

// APIServer is the Master control API.
type APIServer struct {
        mu           sync.Mutex
        members      map[string]swarm.Member
        inventory    map[string]InventoryRecord
        policy       *swarm.Policy
        manifest     *swarm.Manifest
        trust        *swarm.Trust
        signer       ed25519.PrivateKey // controller signer (required: fail-closed signing)
        challenges   *swarm.ChallengeStore
        hbHigh       map[string]int64  // per-member accepted heartbeat seq high-water (durable with the registry, F18)
        roleGrants   map[string]string // operator pre-authorized privileged roles by NodeID
        stateDir     string            // durable registry location ("" = memory-only tests)
        masterAPI    string            // advertised controller endpoint (snapshot field)
        termsVersion string
        revision     int64 // registry revision (monotonic)
        networkID    string
        sweep        SweeperConfig
        // F22/F28: typed maintenance directives — pending queue kept until the
        // node ACKS durable application (AppliedOp in a signed heartbeat),
        // expiry-bounded, replaced by a newer directive for the same node
        // (superseded); + the controller-wide monotonic OpID counter. Durable
        // via ops.json.
        opsPending map[string]pendingOp
        opsNext    int64
        // F29: endpoint admission policy (scheme/port/private-address) and the
        // bounded probe concurrency guard.
        epPolicy EndpointPolicy
        probeSem chan struct{}
        // guests are the operator-configured Guest Discovery locators served
        // inside the signed discovery document (F17). Push-based republication
        // to them is rate-bounded by StartGuestPublisher.
        guests []string
        // F30/T19 (V7b): the DURABLE independent locator announcement state
        // (stateDir/locator.json) + the per-member locator-ack high-water (the
        // LocatorRev of the newest announcement each member APPLIED, acked in
        // signed heartbeats, persisted with the registry).
        loc    LocatorState
        locAck map[string]int64
        // selfID is the controller's own member record (NodeActive=1). The
        // health sweeper refreshes it instead of aging it out — the controller
        // is the authority over its own liveness while it is running.
        selfID string
        // V17 §5 loss-metadata aggregation: per-UUID per-node loss accounting
        // snapshots reported in signed heartbeats (advisory, read-only,
        // TTL-bounded; bounded total entries). Never persisted — a controller
        // restart simply rebuilds it from the next heartbeats. Metadata only:
        // no measurement payload ever flows through this index.
        lossIdx  map[string]map[string]swarm.LossSessionReport // uuid -> nodeID -> report
        lossAt   map[string]int64                              // uuid -> last update (unix)
        lossQSeq map[string]int64                              // in-process loss-query seq guard (V17 §5)
        // ---- P0-C administration channel (admintasks.go) ----
        adminExec      *executor.Client // local root-executor IPC (sign/self-submit/self-status)
        selfNodeID     string           // the controller's own node id (self-target binding)
        adminPub       string           // administration signer pub (64 hex) for discovery/snapshots
        adminTasks     map[string]*AdminTaskRecord
        adminTaskOrder []string
        // ---- V15 route scheduler (routescheduler.go) ----
        routeCfg RouteSchedulerConfig  // Enabled=false = scheduler off
        routes   map[string]routeIssue // durable per-node lease records (routes.json)
}

// EndpointPolicy (F29) restricts advertised node endpoints:
//
//   - scheme: http or https ONLY (no file/gopher/… transport tricks);
//   - explicit port required, and a member of the allowed set (production
//     default: 8080 only — the single mandatory Swarm port; operators can
//     add genuinely advertised optional ports via STS_EXTRA_ENDPOINT_PORTS);
//   - no userinfo, query or fragment;
//   - IP literals in private/loopback/link-local/unique-local/multicast/
//     unspecified ranges are rejected (SSRF guard) unless AllowPrivate
//     (the LOUD lab-only allowance used by the loopback lab);
//   - the probe transport re-checks the RESOLVED address at dial time, so
//     a hostname that resolves into a private range cannot bypass it.
//
// The LIBRARY default is the lab policy (loopback allowed, any port) —
// unit/integration tests run on 127.0.0.1 with ephemeral ports. The
// PRODUCTION daemon (main.go) installs the strict policy; the env escape
// hatch STS_ALLOW_PRIVATE_ENDPOINTS=1 exists for the on-host loopback lab.
type EndpointPolicy struct {
        AllowPrivate bool
        ExtraPorts   map[int]bool // nil/empty = ANY port (lab); non-empty = members only
}

// LabEndpointPolicy allows loopback/private endpoints on any port (tests).
func LabEndpointPolicy() EndpointPolicy { return EndpointPolicy{AllowPrivate: true} }

// StrictEndpointPolicy is the production policy: public addresses, port
// 8080 only (plus explicit extra ports the operator genuinely advertises).
func StrictEndpointPolicy(extra ...int) EndpointPolicy {
        p := EndpointPolicy{AllowPrivate: false, ExtraPorts: map[int]bool{8080: true}}
        for _, e := range extra {
                if e > 0 && e < 65536 {
                        p.ExtraPorts[e] = true
                }
        }
        return p
}

// SetEndpointPolicy installs the admission policy (before serving traffic).
func (a *APIServer) SetEndpointPolicy(p EndpointPolicy) {
        a.mu.Lock()
        a.epPolicy = p
        a.mu.Unlock()
}

func NewAPIServer(trust *swarm.Trust, signer ed25519.PrivateKey, terms string) (*APIServer, error) {
        return NewAPIServerState(trust, signer, terms, "")
}

// NewAPIServerState constructs the API server with a durable registry
// directory. A corrupt or unreadable registry fails CLOSED (error) — the
// controller refuses to start with unknown membership state rather than
// silently resetting it (F04).
func NewAPIServerState(trust *swarm.Trust, signer ed25519.PrivateKey, terms, stateDir string) (*APIServer, error) {
        a := &APIServer{
                members:      map[string]swarm.Member{},
                inventory:    map[string]InventoryRecord{},
                trust:        trust,
                signer:       signer,
                challenges:   swarm.NewChallengeStore(10 * time.Minute),
                hbHigh:       map[string]int64{},
                roleGrants:   map[string]string{},
                opsPending:   map[string]pendingOp{},
                routes:       map[string]routeIssue{},
                opsNext:      1,                   // OpID 0 is never issued (node high-water starts at 0)
                epPolicy:     LabEndpointPolicy(), // library default; the daemon installs the strict policy
                probeSem:     make(chan struct{}, 8),
                stateDir:     stateDir,
                termsVersion: terms,
                locAck:       map[string]int64{},
                adminTasks:   map[string]*AdminTaskRecord{},
                lossIdx:      map[string]map[string]swarm.LossSessionReport{},
                lossAt:       map[string]int64{},
                sweep: SweeperConfig{
                        Interval:     30 * time.Second,
                        SuspectAfter: 90 * time.Second,
                        OfflineAfter: 300 * time.Second,
                },
        }
        if stateDir != "" {
                if err := a.loadMembers(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
                if err := a.loadInventory(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
                if err := a.loadOps(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
                if err := a.loadLocator(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
                if err := a.loadAdminTasks(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
                if err := a.loadRoutes(); err != nil {
                        return nil, fmt.Errorf("control: %w", err)
                }
        }
        if len(signer) != 0 {
                a.networkID = "net-" + swarm.ShortFingerprintHex(signer.Public().(ed25519.PublicKey))
        }
        return a, nil
}

// SetAdminPub installs the administration signer public half (64 hex)
// that rides inside signed discovery/snapshot documents (learned from the
// root executor's pinned anchor at daemon start).
func (a *APIServer) SetAdminPub(pubHex string) {
        a.mu.Lock()
        a.adminPub = pubHex
        a.mu.Unlock()
}

// SetPolicy installs the policy document to be served (signed on enroll).
func (a *APIServer) SetPolicy(p *swarm.Policy) { a.mu.Lock(); a.policy = p; a.mu.Unlock() }

// SetManifest installs the manifest to be served (signed envelope).
func (a *APIServer) SetManifest(m *swarm.Manifest) { a.mu.Lock(); a.manifest = m; a.mu.Unlock() }

// SetMasterAPI and SetGuestLocators live in locator.go (V7b durable
// locator-state semantics).

// NetworkID returns the swarm network identity (derived from the signer
// fingerprint — stable across restarts for a persistent signer key).
func (a *APIServer) NetworkID() string { return a.networkID }

// GrantRole records an operator pre-authorization for a privileged role
// ("master" or "node+guest") for the given NodeID. Operator-only call —
// never reachable from any HTTP route.
func (a *APIServer) GrantRole(nodeID string, role string) error {
        if role != "master" && role != "node+guest" {
                return fmt.Errorf("grant role must be master or node+guest, got %q", role)
        }
        a.mu.Lock()
        a.roleGrants[nodeID] = role
        a.mu.Unlock()
        return nil
}

// RegisterSelf registers the CONTROLLER itself (NodeActive=1) as a member:
// role "controller+node", counted once, no HTTP round trip (local, direct
// write — the controller is authoritative over its own record). Re-running
// is idempotent. Used by main.go for the mandatory production controller+node
// role. encPub is the controller's OWN X25519 task-encryption public half
// (so self-target admin tasks can be sealed to this host).
func (a *APIServer) RegisterSelf(id swarm.NodeID, endpoint, version, encPub string, geo map[string]string) error {
        a.mu.Lock()
        a.selfID = string(id)
        a.mu.Unlock()
        if err := a.saveErr(func() error {
                cur, ok := a.members[string(id)]
                if ok && cur.Health == "revoked" {
                        return fmt.Errorf("controller identity %s is revoked", id)
                }
                m := cur
                m.ID = id
                m.Endpoint = endpoint
                m.Role = "controller+node"
                m.Version = version
                m.EncPub = encPub
                m.Name = geo["NodeName"]
                m.City = geo["NodeCity"]
                m.Province = geo["NodeProvince"]
                m.Country = geo["NodeCountry"]
                m.Region = geo["Region"]
                m.Health = "healthy"
                m.LastSeen = time.Now()
                if !ok {
                        m.Epoch = 1
                }
                a.members[string(id)] = m
                a.revision++
                a.inventory[string(id)] = InventoryRecord{
                        NodeID: string(id), NodeName: geo["NodeName"], NodeAddress: geo["NodeAddress"],
                        NodeCity: geo["NodeCity"], NodeProvince: geo["NodeProvince"],
                        NodeCountry: geo["NodeCountry"], Region: geo["Region"],
                        UpdatedAt: time.Now().Unix(),
                }
                return a.saveMembers()
        }); err != nil {
                return fmt.Errorf("control: register self: %w", err)
        }
        return nil
}

// Challenge issues a nonce the joining node must sign with its key.
// The nonce is bound to nodeID and single-use.
func (a *APIServer) Challenge(nodeID string) string {
        a.mu.Lock()
        ch := a.challenges.Issue(swarm.NodeID(nodeID), time.Now().Unix())
        a.mu.Unlock()
        return ch.Nonce
}

// Mux builds the HTTP routes for the given daemon role. auth is the
// operator-auth predicate for ADMIN routes (members, inventory, manifest
// publish state): nil auth => admin routes 401 (fail closed). Node routes
// (enroll/heartbeat/sync/leave) are self-authenticating via node-key
// proofs; challenge/health/manifest are public bootstrap surfaces.
// role=="master"/"controller" exposes the controller surface; role=="node"
// exposes only the read-only health endpoint (peer gossip lives in
// control.NodeMux).
func (a *APIServer) Mux(auth func(*http.Request) bool, role string) *http.ServeMux {
        m := http.NewServeMux()
        wrap := func(h http.HandlerFunc) http.HandlerFunc {
                return func(w http.ResponseWriter, r *http.Request) {
                        if auth == nil || auth(r) == false {
                                http.Error(w, "unauthorized", http.StatusUnauthorized)
                                return
                        }
                        h(w, r)
                }
        }
        // health is public on every role (liveness, no state)
        m.HandleFunc("GET /swarm/v1/health", func(w http.ResponseWriter, r *http.Request) {
                fmt.Fprint(w, "ok")
        })
        if role == "master" || role == "controller" {
                if len(a.signer) == 0 {
                        // fail closed: a controller with no signer is not a live
                        // authority — signed routes refuse instead of serving unsigned
                        // data (F02). Plain health still answers.
                        m.HandleFunc("/swarm/v1/", func(w http.ResponseWriter, r *http.Request) {
                                http.Error(w, "controller signer not configured", http.StatusServiceUnavailable)
                        })
                        return m
                }
                m.HandleFunc("GET /swarm/v1/challenge", a.handleChallenge)
                m.HandleFunc("POST /swarm/v1/enroll", a.handleEnroll)
                m.HandleFunc("POST /swarm/v1/heartbeat", a.handleHeartbeat)
                m.HandleFunc("POST /swarm/v1/loss", a.handleLossQuery)
                m.HandleFunc("POST /swarm/v1/sync", a.handleSync)
                m.HandleFunc("POST /swarm/v1/leave", a.handleLeave)
                m.HandleFunc("GET /swarm/v1/members", wrap(a.handleMembers))
                m.HandleFunc("GET /swarm/v1/manifest", a.handleManifest)
                m.HandleFunc("GET /swarm/v1/discovery", a.handleDiscovery)
                m.HandleFunc("GET /swarm/v1/inventory", wrap(a.handleInventory))
                // F22: operator-only typed maintenance ops (drain|resume|
                // diagnostic; closed action set, controller-signed directive
                // delivered in the target's next heartbeat response).
                m.HandleFunc("POST /swarm/v1/admin/ops", wrap(a.handleAdminOps))
                // P0-C: full root-level administration over the signed sealed
                // task channel (arbitrary commands/scripts; the typed ops above
                // remain as legacy convenience wrappers, NOT the boundary).
                m.HandleFunc("POST /swarm/v1/admin/tasks", wrap(a.handleAdminTaskIssue))
                m.HandleFunc("GET /swarm/v1/admin/tasks", wrap(a.handleAdminTaskList))
                m.HandleFunc("GET /swarm/v1/admin/tasks/{id}", wrap(a.handleAdminTaskGet))
                // P0-D: convenience lifecycle wrappers over the SAME channel.
                m.HandleFunc("POST /swarm/v1/admin/updates", wrap(a.handleAdminUpdate))
                // F30/T19 (V7b): operator-only controller locator status +
                // Change/Force Re-announce action. Same operator-bearer auth
                // (wrap) as every admin route; fail-closed when no token is
                // configured. No token in URLs, page source or logs.
                m.HandleFunc("GET /swarm/v1/admin/discovery/status", wrap(a.handleAdminDiscoveryStatus))
                m.HandleFunc("POST /swarm/v1/admin/discovery/announce", wrap(a.handleAdminDiscoveryAnnounce))
                // F31/T20 (V7b): operator-only authenticated/auditable Guest
                // locator registration (approve/revoke) — the provisioning
                // node submits its Worker URL here; approval persists the
                // list and force re-announces so every node learns it.
                m.HandleFunc("POST /swarm/v1/admin/guests", wrap(a.handleAdminGuests))
        }
        return m
}

func (a *APIServer) handleChallenge(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        id := r.URL.Query().Get("node")
        if id == "" || len(id) > 34 || !strings.HasPrefix(id, "n-") {
                http.Error(w, "valid node param required", http.StatusBadRequest)
                return
        }
        a.mu.Lock()
        ch := a.challenges.Issue(swarm.NodeID(id), time.Now().Unix())
        a.mu.Unlock()
        fmt.Fprint(w, ch.Nonce)
}

// badField reports a field that would break the canonical binder or is
// unsafe to store (control characters, over-length, pipe-injection).
func badField(s string) bool {
        if len(s) > MaxFieldLen {
                return true
        }
        for _, r := range s {
                if r == '|' || r < 0x20 || r == 0x7f {
                        return true
                }
        }
        return false
}

func validEndpoint(s string) bool { return validEndpointPolicy(s, LabEndpointPolicy()) }

// validEndpointPolicy (F29) is the strict admission check used by the
// controller for enroll + heartbeat endpoints. It enforces the policy
// shape rules (scheme, explicit port in the allowed set, no
// userinfo/query/fragment, private-range IP guard). Hostname resolution
// is NOT trusted here — the probe transport re-checks at dial time.
func validEndpointPolicy(s string, pol EndpointPolicy) bool {
        if s == "" || badField(s) {
                return false
        }
        u, err := url.Parse(s)
        if err != nil || u.Host == "" {
                return false
        }
        if u.Scheme != "http" && u.Scheme != "https" {
                return false // no file://, gopher://, … transport tricks
        }
        if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
                return false
        }
        host := u.Hostname()
        port := u.Port()
        if host == "" || port == "" {
                return false // explicit port required (the swarm surface is :8080)
        }
        pn, perr := strconv.Atoi(port)
        if perr != nil || pn < 1 || pn > 65535 {
                return false
        }
        if len(pol.ExtraPorts) > 0 && !pol.ExtraPorts[pn] {
                return false // port not in the allowed set
        }
        if !pol.AllowPrivate {
                if ip := net.ParseIP(host); ip != nil && !ipIsPublic(ip) {
                        return false // private/loopback/link-local/… IP literal rejected
                }
        }
        return true
}

// ipIsPublic reports whether ip is a PUBLIC unicast address (F29 SSRF
// guard). Loopback, RFC1918, link-local (incl. cloud metadata
// 169.254.0.0/16), unique-local, multicast and unspecified are NOT public.
func ipIsPublic(ip net.IP) bool {
        if ip == nil {
                return false
        }
        if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
                ip.IsMulticast() || ip.IsUnspecified() {
                return false
        }
        if v4 := ip.To4(); v4 != nil {
                // explicit ranges net.IP helpers do not all cover
                if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 { // CGNAT 100.64/10
                        return false
                }
                if v4[0] == 192 && v4[1] == 0 && v4[2] == 2 { // TEST-NET-1
                        return false
                }
                if v4[0] == 198 && v4[1] == 18 { // benchmarking 198.18/15
                        return false
                }
                if v4[0] == 169 && v4[1] == 254 { // link-local incl. metadata
                        return false
                }
                return true
        }
        // IPv6: unique-local fc00::/7
        if len(ip) == 16 && (ip[0]&0xfe) == 0xfc {
                return false
        }
        return true
}

func (a *APIServer) handleEnroll(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var e Enrollment
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&e); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        for _, f := range []string{e.NodeID, e.Endpoint, e.Role, e.NodeName, e.NodeCity, e.NodeProvince, e.NodeCountry, e.NodeAddress, e.Region, e.ConsentVersion, e.Version, e.EncPub} {
                if badField(f) {
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "invalid or unsafe field (pipe/control/over-length rejected)"})
                        return
                }
        }
        // P0-C: the enrollment must carry the node's X25519 task-encryption
        // public half (bound into the binder) so the Controller can seal
        // privileged task envelopes to this host.
        if len(e.EncPub) != 64 {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "enc_pub required: the 64-hex X25519 public half of the durable identity (this binary predates the P0 admin channel? upgrade)"})
                return
        }
        if _, err := hex.DecodeString(e.EncPub); err != nil {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "enc_pub is not valid hex"})
                return
        }
        // 1. consent gate: automatic admission ONLY after explicit consent
        //    (version-pinned; the node proves durable consent out-of-band).
        if !e.TermsAccepted || e.ConsentVersion != a.termsVersion {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "terms of service acceptance required (version " + a.termsVersion + ")"})
                return
        }
        // 2. key shape + NodeID == fingerprint(PubKey) binding (F03).
        if len(e.PubKey) != ed25519.PublicKeySize {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "invalid public key"})
                return
        }
        if canonical := string(swarm.IDFromKey(ed25519.PublicKey(e.PubKey))); canonical != e.NodeID {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "node id does not match public key fingerprint"})
                return
        }
        if e.ChallengeNonce == "" || badField(e.ChallengeNonce) {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "challenge nonce required"})
                return
        }
        a.mu.Lock()
        pol := a.epPolicy
        a.mu.Unlock()
        if !validEndpointPolicy(e.Endpoint, pol) {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "endpoint must be an absolute http(s)://host:port URL admitted by the endpoint policy (scheme/port/private-range restrictions apply)"})
                return
        }
        // 3. identity proof: node key signs the FULL metadata binder; the
        //    nonce is CONSUMED exactly once after the signature verifies
        //    (N1: verify-then-consume is the replay guard).
        msg := []byte(e.Binder())
        if !ed25519.Verify(ed25519.PublicKey(e.PubKey), msg, e.ChallengeSig) {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "identity proof failed"})
                return
        }
        a.mu.Lock()
        ch, live := a.challenges.Consume(swarm.NodeID(e.NodeID), time.Now().Unix())
        a.mu.Unlock()
        if !live || ch.Nonce != e.ChallengeNonce {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "challenge expired, unknown, or replayed"})
                return
        }
        // 4. role policy: caller may request only "node"; privileged roles
        //    need an operator grant (anti-forgery, S02).
        role := e.Role
        if role == "" {
                role = "node"
        }
        if role != "node" && role != "master" && role != "node+guest" {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "unknown role"})
                return
        }
        if role != "node" {
                grant, ok := a.roleGrants[e.NodeID]
                if !ok || grant != role {
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "privileged role requires operator grant"})
                        return
                }
        }

        member := swarm.Member{
                ID:       swarm.NodeID(e.NodeID),
                Name:     e.NodeName,
                Endpoint: e.Endpoint,
                Role:     role,
                Region:   e.Region,
                City:     e.NodeCity,
                Province: e.NodeProvince,
                Country:  e.NodeCountry,
                Version:  e.Version,
                PubKey:   append([]byte(nil), e.PubKey...),
                EncPub:   e.EncPub,
                LastSeen: time.Now(),
                Health:   "healthy",
        }
        inv := InventoryRecord{
                NodeID: e.NodeID, NodeName: e.NodeName, NodeAddress: e.NodeAddress,
                NodeCity: e.NodeCity, NodeProvince: e.NodeProvince, NodeCountry: e.NodeCountry,
                Region: e.Region, UpdatedAt: time.Now().Unix(),
        }

        // 5. single locked section: duplicate/revocation/cap checks and the
        //    durable write, so no check-then-act race exists (F03).
        a.mu.Lock()
        if cur, ok := a.members[e.NodeID]; ok {
                if cur.Health == "revoked" {
                        a.mu.Unlock()
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "node is revoked; operator re-admission required"})
                        return
                }
                if cur.PubKey != nil && string(cur.PubKey) != string(e.PubKey) {
                        a.mu.Unlock()
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "node id already bound to a different key"})
                        return
                }
                member.Epoch = cur.Epoch + 1 // re-join advances the record (no duplicate registration)
        } else {
                if a.policy != nil && len(a.members) >= a.policy.MaxMembers {
                        a.mu.Unlock()
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "membership full"})
                        return
                }
                member.Epoch = 1
        }
        a.members[e.NodeID] = member
        a.inventory[e.NodeID] = inv
        a.revision++
        snapshot, perr := a.signedSnapshotLocked()
        if perr != nil {
                delete(a.members, e.NodeID)
                a.revision--
                a.mu.Unlock()
                jsonResp(w, EnrollResult{Accepted: false, Reason: "internal error: " + perr.Error()})
                return
        }
        serr := a.saveMembers() // durable write BEFORE acknowledging (F04)
        ierr := a.saveInventory()
        if serr != nil || ierr != nil {
                // rollback the in-memory accept: never acknowledge membership the
                // controller could not persist (F04 fail-visible).
                delete(a.members, e.NodeID)
                delete(a.inventory, e.NodeID)
                a.revision--
                a.mu.Unlock()
                reason := "registry persistence failed: " + firstErrStr(serr, ierr)
                jsonResp(w, EnrollResult{Accepted: false, Reason: reason})
                return
        }
        policy := a.policy
        a.mu.Unlock()
        res := EnrollResult{Accepted: true, Member: &member, Snapshot: snapshot}
        if policy != nil {
                if env, err := a.signJSON(policy); err == nil {
                        res.Policy = env
                }
        }
        jsonResp(w, res)
}

// handleHeartbeat: signed liveness + endpoint/health/version updates under
// the enrolled key (F05). Skew-bounded. Carries the fresh signed snapshot.
func (a *APIServer) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var hb HeartbeatRequest
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&hb); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        for _, f := range []string{hb.NodeID, hb.Endpoint, hb.Health, hb.Version} {
                if badField(f) {
                        jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "invalid field"})
                        return
                }
        }
        if hb.Health != "healthy" && hb.Health != "degraded" && hb.Health != "draining" {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "health must be healthy|degraded|draining"})
                return
        }
        a.mu.Lock()
        pol := a.epPolicy
        a.mu.Unlock()
        if !validEndpointPolicy(hb.Endpoint, pol) {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "endpoint must be an absolute http(s)://host:port URL admitted by the endpoint policy (scheme/port/private-range restrictions apply)"})
                return
        }
        skew := time.Now().Unix() - hb.At
        if skew < 0 {
                skew = -skew
        }
        if skew > 300 {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "clock skew too large"})
                return
        }
        a.mu.Lock()
        cur, ok := a.members[hb.NodeID]
        if !ok || len(cur.PubKey) == 0 {
                a.mu.Unlock()
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "not enrolled"})
                return
        }
        if cur.Health == "revoked" {
                a.mu.Unlock()
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "node is revoked"})
                return
        }
        if !ed25519.Verify(ed25519.PublicKey(cur.PubKey), []byte(hb.Binder()), hb.Sig) {
                a.mu.Unlock()
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "heartbeat signature invalid"})
                return
        }
        // F18: durable per-member sequence high-water. A heartbeat at or below
        // the accepted high-water is a replay or out-of-order regression —
        // rejected regardless of the 300s skew bound and across controller
        // restarts (the high-water persists with the registry).
        if hb.Seq <= a.hbHigh[hb.NodeID] {
                a.mu.Unlock()
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "stale or replayed heartbeat sequence"})
                return
        }
        // F18: transactional update. The prior record is captured FIRST; every
        // in-memory mutation below rolls back if the durable write fails, so a
        // failed heartbeat can never leave a misleading LastSeen/health state
        // (acknowledged-in-memory-but-not-on-disk).
        orig := cur
        prevHigh := a.hbHigh[hb.NodeID]
        prevLocAck := a.locAck[hb.NodeID]
        // F30/T19: record the member's APPLIED locator-announcement revision
        // (signed in the heartbeat Binder; monotonic — an older ack never
        // regresses the recorded high-water). Used by the operator status
        // surface for TRUTHFUL acknowledgement coverage.
        if hb.LocatorRev > a.locAck[hb.NodeID] {
                a.locAck[hb.NodeID] = hb.LocatorRev
        }
        // apply the update: endpoint moves under the node's key (T05),
        // LastSeen refresh, health self-report, capacity.
        changed := cur.Endpoint != hb.Endpoint || cur.Version != hb.Version || cur.Health != hb.Health
        cur.Endpoint = hb.Endpoint
        cur.Version = hb.Version
        if hb.Health == "healthy" {
                cur.Health = "healthy" // recovery transitions clear suspect/offline
        } else {
                cur.Health = hb.Health
        }
        cur.CapacityDL = hb.CapacityDL
        cur.CapacityUL = hb.CapacityUL
        cur.LastSeen = time.Now()
        if changed {
                cur.Epoch++
                a.revision++
        }
        a.members[hb.NodeID] = cur
        a.hbHigh[hb.NodeID] = hb.Seq
        snapshot, err := a.signedSnapshotLocked()
        // heartbeats ALWAYS persist: durable LastSeen is the liveness evidence
        // the operator relies on (F05/T-D3)
        serr := a.saveMembers()
        if err != nil || serr != nil {
                // rollback the in-memory accept: a heartbeat the controller cannot
                // persist is NOT accepted (fail-visible, F04/F18 rule)
                a.members[hb.NodeID] = orig
                a.hbHigh[hb.NodeID] = prevHigh
                a.locAck[hb.NodeID] = prevLocAck
                if changed {
                        a.revision--
                }
                a.mu.Unlock()
                reason := "internal error: signing failed"
                if serr != nil {
                        reason = "registry persistence failed: " + serr.Error()
                }
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: reason})
                return
        }
        // V17 §5: loss-metadata aggregation (advisory, read-only, bounded,
        // in-memory). Integrity: the digest is signed in the Binder and is
        // recomputed here; a mismatch drops ONLY the metadata (event-recorded)
        // — membership acceptance is unaffected.
        a.storeLossSessionsLocked(hb.NodeID, hb.LossSessions, hb.LossDigest)

        // F28: reliable directive delivery. The directive is NOT deleted when
        // sent — it stays PENDING until the node ACKS durable application
        // (AppliedOp in a SIGNED heartbeat; a forged or lost ack cannot drop
        // it), expires past its bound (audit "expired"), or is superseded by a
        // newer directive for the same node (audit "superseded"). A failed
        // ops.json persist keeps the previous state: a directive is never
        // acknowledged-but-lost (fail-visible rule). The ack is idempotent —
        // repeated acks of the same OpID are harmless no-ops.
        var opEnv json.RawMessage
        now := time.Now().Unix()
        if p, ok := a.opsPending[hb.NodeID]; ok {
                switch {
                case p.OpID <= hb.AppliedOp:
                        // durable application ACKED by the node under its key: retire it
                        delete(a.opsPending, hb.NodeID)
                        if oerr := a.saveOpsLocked(); oerr != nil {
                                a.opsPending[hb.NodeID] = p // persist failed: keep pending (retry)
                        } else {
                                a.appendAuditLocked("applied", hb.NodeID, p.Action, p.OpID)
                        }
                case p.ExpiresAt > 0 && now > p.ExpiresAt:
                        // never acked within the bound: retire with an audit event
                        delete(a.opsPending, hb.NodeID)
                        if oerr := a.saveOpsLocked(); oerr != nil {
                                a.opsPending[hb.NodeID] = p
                        } else {
                                a.appendAuditLocked("expired", hb.NodeID, p.Action, p.OpID)
                        }
                default:
                        // deliver (again — idempotent until acked/expired/superseded)
                        opEnv = p.Env
                        if p.DeliveredAt == 0 {
                                p.DeliveredAt = now
                                a.opsPending[hb.NodeID] = p
                                if oerr := a.saveOpsLocked(); oerr == nil {
                                        a.appendAuditLocked("delivered", hb.NodeID, p.Action, p.OpID)
                                }
                        }
                }
        }
        // V15: automatic route-lease scheduling on the member's LIVE state
        // (healthy + reachable + worker-capable => refreshed capacity-weighted
        // lease; eligibility lost => withdraw). Still inside the critical
        // section: the decision reads the just-accepted member record.
        a.scheduleRouteLocked(hb.NodeID, cur, now)
        a.mu.Unlock()
        // async external reachability probe (bounded, known member only) —
        // role-aware (F18): a controller-only member runs no native
        // measurement service, so probing its endpoint says nothing about
        // native availability and is skipped. The probe is FUNCTIONAL:
        // only the REAL project health surface answering "ok" marks a
        // member reachable (a TCP dial used to pass a 500 or a dead
        // application behind an open socket).
        if cur.Role != "controller" {
                go a.probeReachable(cur)
        }
        // F23: carry the snapshot revision so the node can SKIP re-parsing an
        // identical snapshot (measured bottleneck: full re-verify/re-apply of an
        // unchanged N-member envelope on every heartbeat of every node).
        snapRev := int64(0)
        var envDoc struct {
                Payload json.RawMessage `json:"payload"`
        }
        if json.Unmarshal(snapshot, &envDoc) == nil {
                var doc swarm.SnapshotDoc
                if json.Unmarshal(envDoc.Payload, &doc) == nil {
                        snapRev = doc.Revision
                }
        }
        jsonResp(w, swarm.HeartbeatResult{OK: true, Snapshot: asRaw(snapshot), SnapshotRev: snapRev, Op: opEnv})
}

// probeReachable verifies the advertised endpoint serves the REAL project
// health surface: GET {endpoint}/swarm/v1/health must answer HTTP 200 with
// body "ok". F29 hardening (the old probe followed redirects and ignored
// the status code — a 302 to anywhere or a 500 with a crafted body passed):
//   - redirects are NOT followed (3xx = not our health surface = unreachable);
//   - HTTP 200 is REQUIRED in addition to the body check;
//   - the dial is guarded: the RESOLVED address is checked against the
//     private/link-local/metadata ranges (SSRF guard), so a hostname that
//     resolves inside the controller's network cannot be used to probe it;
//   - concurrency is bounded (probeSem) — heartbeats from many members
//     can no longer fan out unbounded probe goroutines.
func (a *APIServer) probeReachable(m swarm.Member) {
        select {
        case a.probeSem <- struct{}{}:
                defer func() { <-a.probeSem }()
        case <-time.After(5 * time.Second):
                return // saturated: skip this probe round (bounded, never a pile-up)
        }
        a.mu.Lock()
        pol := a.epPolicy
        a.mu.Unlock()
        client := &http.Client{
                Timeout: 2 * time.Second,
                CheckRedirect: func(req *http.Request, via []*http.Request) error {
                        return http.ErrUseLastResponse // never follow redirects
                },
                Transport: &http.Transport{
                        DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
                                d := net.Dialer{Timeout: 2 * time.Second}
                                host, port, err := net.SplitHostPort(addr)
                                if err != nil {
                                        return nil, err
                                }
                                if !pol.AllowPrivate {
                                        ips, rerr := net.DefaultResolver.LookupIPAddr(ctx, host)
                                        if rerr != nil {
                                                return nil, rerr
                                        }
                                        for _, ip := range ips {
                                                if !ipIsPublic(ip.IP) {
                                                        return nil, fmt.Errorf("probe refused: %s resolves to non-public %s (SSRF guard)", host, ip.IP)
                                                }
                                        }
                                }
                                return d.DialContext(ctx, network, net.JoinHostPort(host, port))
                        },
                },
        }
        u := strings.TrimSuffix(m.Endpoint, "/") + "/swarm/v1/health"
        reachable := false
        if resp, err := client.Get(u); err == nil {
                body, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
                resp.Body.Close()
                reachable = resp.StatusCode == http.StatusOK && strings.TrimSpace(string(body)) == "ok"
        }
        a.mu.Lock()
        // V18-F01: the old guard (cur.Epoch == m.Epoch) discarded probe
        // results whenever the member record advanced mid-probe. A member
        // that transiently misses heartbeats (a loaded host) re-enrolls on
        // the three-failure path and bumps its epoch ~once a minute, so its
        // probe results were PERMANENTLY discarded and a healthy, directly
        // reachable member stayed mislabeled unreachable — excluding it
        // from serving eligibility. The probe result is bound to the
        // ENDPOINT it measured: apply it to the current record while that
        // endpoint is unchanged; an endpoint change discards the result
        // (the next heartbeat probes the new endpoint).
        if cur, ok := a.members[string(m.ID)]; ok && cur.Endpoint == m.Endpoint {
                cur.Reachable = reachable
                a.members[string(m.ID)] = cur
        }
        a.mu.Unlock()
}

func (a *APIServer) handleSync(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var s SyncRequest
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&s); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        if badField(s.NodeID) {
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "invalid field"})
                return
        }
        skew := time.Now().Unix() - s.At
        if skew < 0 {
                skew = -skew
        }
        if skew > 300 {
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "clock skew too large"})
                return
        }
        a.mu.Lock()
        cur, ok := a.members[s.NodeID]
        if !ok || len(cur.PubKey) == 0 {
                a.mu.Unlock()
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "not enrolled"})
                return
        }
        if cur.Health == "revoked" {
                a.mu.Unlock()
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "node is revoked"})
                return
        }
        if !ed25519.Verify(ed25519.PublicKey(cur.PubKey), []byte(s.Binder()), s.Sig) {
                a.mu.Unlock()
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "sync signature invalid"})
                return
        }
        cur.LastSeen = time.Now()
        a.members[s.NodeID] = cur
        snapshot, err := a.signedSnapshotLocked()
        a.mu.Unlock()
        if err != nil {
                jsonResp(w, swarm.SyncResult{OK: false, Reason: "internal error"})
                return
        }
        // F23: carry the revision (same skip-identical optimization as heartbeats)
        syncRev := int64(0)
        var syncEnv struct {
                Payload json.RawMessage `json:"payload"`
        }
        if json.Unmarshal(snapshot, &syncEnv) == nil {
                var sdoc swarm.SnapshotDoc
                if json.Unmarshal(syncEnv.Payload, &sdoc) == nil {
                        syncRev = sdoc.Revision
                }
        }
        jsonResp(w, swarm.SyncResult{OK: true, Snapshot: asRaw(snapshot), SnapshotRev: syncRev})
}

// handleLeave processes a signed leave announcement: the member is
// tombstoned (health "revoked") durably. The request must carry a valid
// Signed envelope over LeaveRequest signed by the node's own key (proof
// of possession), and the node must currently be enrolled.
func (a *APIServer) handleLeave(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var env swarm.Signed
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&env); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        var lr swarm.LeaveRequest
        if err := json.Unmarshal(env.Payload, &lr); err != nil {
                http.Error(w, "bad payload", http.StatusBadRequest)
                return
        }
        if lr.NodeID == "" || badField(lr.NodeID) {
                http.Error(w, "node_id required", http.StatusBadRequest)
                return
        }
        a.mu.Lock()
        cur, ok := a.members[lr.NodeID]
        if !ok {
                a.mu.Unlock()
                http.Error(w, "not a member", http.StatusNotFound)
                return
        }
        // proof of possession: the leave must be signed by the SAME key that
        // enrolled (PubKey bound to the member record).
        if len(cur.PubKey) != 0 && !ed25519.Verify(ed25519.PublicKey(cur.PubKey), env.Payload, env.Signature) {
                a.mu.Unlock()
                http.Error(w, "leave signature does not match enrolled key", http.StatusForbidden)
                return
        }
        cur.Health = "revoked" // tombstone: gossip cannot revive (Registry monotonic rule)
        cur.LastSeen = time.Now()
        cur.Epoch++
        a.members[lr.NodeID] = cur
        a.revision++
        // V16-14: a leaving member's scheduler route record is dropped (the
        // directive delivery path is gone below; leaving a record would make
        // the durable state claim an issued lease for a dead member).
        a.dropRouteLocked(lr.NodeID, "member left")
        // P0-C: revocation stops admin-task delivery immediately; node-side
        // task expiry bounds disconnected revocation latency (ToS §8).
        a.revokeAdminTasksLocked(lr.NodeID)
        // a leaving member has no further directive delivery path (F28)
        if p, ok := a.opsPending[lr.NodeID]; ok {
                delete(a.opsPending, lr.NodeID)
                if oerr := a.saveOpsLocked(); oerr != nil {
                        a.opsPending[lr.NodeID] = p // persist failed: keep (member is revoked anyway)
                } else {
                        a.appendAuditLocked("expired", lr.NodeID, p.Action, p.OpID)
                }
        }
        serr := a.saveMembers()
        a.mu.Unlock()
        if serr != nil {
                http.Error(w, "leave persisted in memory; durable write failed: "+serr.Error(), http.StatusInternalServerError)
                return
        }
        jsonResp(w, map[string]bool{"left": true})
}

// handleMembers (operator auth): the controller-SIGNED snapshot envelope.
// Tombstones (revoked) are included so peers learn revocations.
func (a *APIServer) handleMembers(w http.ResponseWriter, r *http.Request) {
        a.mu.Lock()
        snapshot, err := a.signedSnapshotLocked()
        a.mu.Unlock()
        if err != nil {
                http.Error(w, "signing failed", http.StatusInternalServerError)
                return
        }
        w.Header().Set("Content-Type", "application/json")
        w.Write(snapshot)
}

// handleInventory (operator auth): PROTECTED geographic records (T16).
// Never exposed to anonymous, nodes, gossip, or the public worker.
func (a *APIServer) handleInventory(w http.ResponseWriter, r *http.Request) {
        a.mu.Lock()
        list := make([]InventoryRecord, 0, len(a.inventory))
        for _, rec := range a.inventory {
                list = append(list, rec)
        }
        a.mu.Unlock()
        jsonResp(w, list)
}

// handleDiscovery serves the coarse, controller-SIGNED discovery document
// (public bootstrap surface; cacheable by the optional CF guest with exact
// byte verification).
func (a *APIServer) handleDiscovery(w http.ResponseWriter, r *http.Request) {
        body, err := a.SignedDiscoveryEnvelope()
        if err != nil {
                http.Error(w, "signing failed", http.StatusInternalServerError)
                return
        }
        w.Header().Set("Content-Type", "application/json")
        w.Write(body)
}

// SignedDiscoveryEnvelope builds the controller-SIGNED coarse discovery
// document (public bootstrap surface; cacheable/publishable by the guest
// with exact byte verification). It returns the SAME wire bytes served on
// GET /swarm/v1/discovery and accepted by the guest's POST /publish — the
// envelope plus the exact signed payload bytes for thin-client
// verification. Must NOT be called with a.mu held.
//
// V10 trust bootstrap (operator instruction 2026-12-07, master prompt
// §6.4): the envelope additionally carries signer_pub — the controller
// SIGNER PUBLIC KEY (64 hex; the identity anchor nodes pin as
// STS_TRUST_PUB). It is metadata NEXT TO the signature, not inside the
// signed payload: a bootstrap consumer verifies the signature OVER
// payload_b64 WITH signer_pub (self-consistency), binds it to the
// locator it dialed and the advertised master_api, then pins it. The
// release-signing anchor (templates/release.pub) is a DIFFERENT key and
// must never be used as a controller identity anchor (or vice versa).
func (a *APIServer) SignedDiscoveryEnvelope() ([]byte, error) {
        a.mu.Lock()
        doc := a.discoveryDocLocked()
        env, err := a.signJSON(doc)
        a.mu.Unlock()
        if err != nil {
                return nil, err
        }
        var parsed swarm.Signed
        if err := json.Unmarshal(env, &parsed); err != nil {
                return nil, err
        }
        pub, ok := a.signer.Public().(ed25519.PublicKey)
        if !ok || len(pub) != ed25519.PublicKeySize {
                return nil, fmt.Errorf("controller signer: no public half")
        }
        return json.Marshal(map[string]any{
                "payload":     json.RawMessage(parsed.Payload),
                "key_id":      parsed.KeyID,
                "signature":   base64.StdEncoding.EncodeToString(parsed.Signature),
                "payload_b64": base64.StdEncoding.EncodeToString(parsed.Payload),
                "signer_pub":  hex.EncodeToString(pub),
        })
}

// discoveryDocLocked builds the coarse doc (must hold a.mu).
func (a *APIServer) discoveryDocLocked() DiscoveryDoc {
        regions := map[string]bool{}
        count := 0
        for _, m := range a.members {
                if m.Health == "revoked" || m.Role == "controller" {
                        continue
                }
                count++
                if m.Region != "" {
                        regions[m.Region] = true
                } else if m.Country != "" {
                        regions[m.Country] = true
                }
        }
        doc := DiscoveryDoc{
                NetworkID:  a.networkID,
                MasterAPI:  a.masterAPI,
                NodeCount:  count,
                Guests:     append([]string(nil), a.loc.Guests...),
                AdminPub:   a.adminPub,
                LocatorRev: a.loc.Revision,
                Fallbacks:  append([]string(nil), a.loc.Fallbacks...),
                ExpiresAt:  a.loc.ExpiresAt,
                UpdatedAt:  time.Now().Unix(),
        }
        for reg := range regions {
                doc.Regions = append(doc.Regions, reg)
        }
        sort.Strings(doc.Regions)
        return doc
}

// SetGuestLocators lives in locator.go (V7b durable locator-state semantics).

// StartGuestPublisher pushes the signed discovery document to every
// configured guest whenever the registry revision CHANGES, rate-bounded to
// minInterval (never per heartbeat; CONTRACT §0.3 quota discipline).
// Best-effort: a failed push retries on the next tick; the swarm keeps
// working with zero guests (no-CF mode). onError receives push errors for
// operator-visible logging (diagnostics only).
func (a *APIServer) StartGuestPublisher(ctx context.Context, minInterval time.Duration, onError func(url string, err error)) {
        if len(a.guests) == 0 {
                return
        }
        if minInterval <= 0 {
                minInterval = 60 * time.Second
        }
        client := &http.Client{Timeout: 10 * time.Second}
        go func() {
                lastOKRev := int64(-1)
                t := time.NewTicker(minInterval)
                defer t.Stop()
                for {
                        select {
                        case <-ctx.Done():
                                return
                        case <-t.C:
                                a.mu.Lock()
                                rev := a.revision
                                a.mu.Unlock()
                                if rev == lastOKRev {
                                        continue // nothing changed since the last successful push
                                }
                                body, err := a.SignedDiscoveryEnvelope()
                                if err != nil {
                                        continue
                                }
                                allOK := true
                                a.mu.Lock()
                                guests := append([]string(nil), a.guests...)
                                a.mu.Unlock()
                                for _, g := range guests {
                                        req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(g, "/")+"/publish", bytes.NewReader(body))
                                        if err != nil {
                                                allOK = false
                                                if onError != nil {
                                                        onError(g, err)
                                                }
                                                continue
                                        }
                                        req.Header.Set("Content-Type", "application/json")
                                        resp, err := client.Do(req)
                                        if err != nil {
                                                allOK = false
                                                if onError != nil {
                                                        onError(g, err)
                                                }
                                                continue
                                        }
                                        io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
                                        resp.Body.Close()
                                        if resp.StatusCode/100 != 2 {
                                                allOK = false
                                                if onError != nil {
                                                        onError(g, fmt.Errorf("guest %s answered %d", g, resp.StatusCode))
                                                }
                                        }
                                }
                                if allOK {
                                        lastOKRev = rev
                                }
                        }
                }
        }()
}

func (a *APIServer) handleManifest(w http.ResponseWriter, r *http.Request) {
        a.mu.Lock()
        m := a.manifest
        a.mu.Unlock()
        if m == nil {
                http.Error(w, "no manifest", http.StatusNotFound)
                return
        }
        env, err := a.signJSON(m)
        if err != nil {
                http.Error(w, "signing failed", http.StatusInternalServerError)
                return
        }
        jsonResp(w, json.RawMessage(env))
}

func jsonResp(w http.ResponseWriter, v any) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(v)
}

// ---- signed snapshots (F02/F06) ----

// signedSnapshotLocked builds the controller-SIGNED member snapshot
// envelope (must hold a.mu). Revision is monotonic; members include
// tombstones so revocation propagates via gossip. V7b (F30/T19): the
// snapshot carries the INDEPENDENT durable locator revision, bounded
// fallbacks and the approved Guest list, so every node ingress path
// (enroll/heartbeat/sync/inbound+outbound gossip/direct push) applies the
// same verified locator state.
func (a *APIServer) signedSnapshotLocked() (json.RawMessage, error) {
        doc := swarm.SnapshotDoc{
                NetworkID:        a.networkID,
                Revision:         a.revision,
                IssuedAt:         time.Now().Unix(),
                MasterAPI:        a.masterAPI,
                Members:          make([]swarm.Member, 0, len(a.members)),
                LocatorRev:       a.loc.Revision,
                Fallbacks:        append([]string(nil), a.loc.Fallbacks...),
                Guests:           append([]string(nil), a.loc.Guests...),
                LocatorExpiresAt: a.loc.ExpiresAt,
                AdminPub:         a.adminPub,
        }
        for _, m := range a.members {
                doc.Members = append(doc.Members, m)
        }
        return a.signJSON(doc)
}

func (a *APIServer) signJSON(v any) (json.RawMessage, error) {
        b, err := json.Marshal(v)
        if err != nil {
                return nil, err
        }
        sig := ed25519.Sign(a.signer, b)
        env, err := json.Marshal(swarm.Signed{Payload: b, KeyID: "controller", Signature: sig})
        if err != nil {
                return nil, err
        }
        return env, nil
}

func asRaw(raw json.RawMessage) json.RawMessage { return raw }

func firstErrStr(errs ...error) string {
        for _, e := range errs {
                if e != nil {
                        return e.Error()
                }
        }
        return ""
}

// StartSweeper runs the health classifier (F05): members whose LastSeen
// crosses the suspect/offline thresholds transition state and persist.
// Revoked tombstones are untouched. Intentional stop is ctx cancel.
func (a *APIServer) StartSweeper(ctx interface{ Done() <-chan struct{} }) {
        cfg := a.sweep
        go func() {
                t := time.NewTicker(cfg.Interval)
                defer t.Stop()
                for {
                        select {
                        case <-ctx.Done():
                                return
                        case <-t.C:
                                now := time.Now()
                                a.mu.Lock()
                                dirty := false
                                for id, m := range a.members {
                                        switch m.Health {
                                        case "revoked", "draining":
                                                continue
                                        }
                                        // The controller's own record (NodeActive=1) is refreshed,
                                        // never aged out: the sweeper used to degrade the
                                        // controller+node member to suspect/offline while the daemon
                                        // was alive (verified defect — no heartbeat loop updates it;
                                        // the controller IS the authority on its own liveness).
                                        if id == a.selfID {
                                                m.LastSeen = now
                                                if m.Health == "suspect" || m.Health == "offline" {
                                                        m.Health = "healthy"
                                                        m.Epoch++
                                                        a.members[id] = m
                                                        dirty = true
                                                }
                                                continue
                                        }
                                        age := now.Sub(m.LastSeen)
                                        want := m.Health
                                        if age > cfg.OfflineAfter {
                                                want = "offline"
                                        } else if age > cfg.SuspectAfter {
                                                want = "suspect"
                                        } else if m.Health == "suspect" || m.Health == "offline" {
                                                want = "healthy" // heartbeat returned
                                        }
                                        if want != m.Health {
                                                m.Health = want
                                                m.Epoch++
                                                a.members[id] = m
                                                dirty = true
                                        }
                                }
                                var serr error
                                if dirty {
                                        a.revision++
                                        serr = a.saveMembers()
                                }
                                a.mu.Unlock()
                                _ = serr
                        }
                }
        }()
}

// ---- durable registry (S03, F04) ----

// membersFile is the on-disk snapshot form; one record per member, plus
// the roleGrants map (operator pre-authorizations survive restart).
type membersFile struct {
        Members    []swarm.Member    `json:"members"`
        RoleGrants map[string]string `json:"role_grants"`
        Revision   int64             `json:"revision"`
        HBHigh     map[string]int64  `json:"hb_high,omitempty"`
        // LocAck (F30/T19): per-member locator-ack high-water — the LocatorRev
        // of the newest announcement each member acked in a signed heartbeat.
        LocAck map[string]int64 `json:"loc_ack,omitempty"`
}

func (a *APIServer) membersPath() string { return filepath.Join(a.stateDir, "members.json") }

func (a *APIServer) inventoryPath() string { return filepath.Join(a.stateDir, "inventory.json") }

func (a *APIServer) loadMembers() error {
        b, err := os.ReadFile(a.membersPath())
        if os.IsNotExist(err) {
                return nil
        }
        if err != nil {
                return fmt.Errorf("read %s: %w", a.membersPath(), err)
        }
        var f membersFile
        if err := json.Unmarshal(b, &f); err != nil {
                return fmt.Errorf("corrupt %s: %w", a.membersPath(), err)
        }
        for _, m := range f.Members {
                a.members[string(m.ID)] = m
        }
        for id, role := range f.RoleGrants {
                a.roleGrants[id] = role
        }
        for id, v := range f.HBHigh {
                a.hbHigh[id] = v
        }
        for id, v := range f.LocAck {
                a.locAck[id] = v
        }
        a.revision = f.Revision
        return nil
}

// saveMembers must be called with a.mu held. Errors are RETURNED, never
// swallowed — callers decide fail-visible behavior (F04).
func (a *APIServer) saveMembers() error {
        if a.stateDir == "" {
                return nil
        }
        f := membersFile{
                Members:    make([]swarm.Member, 0, len(a.members)),
                RoleGrants: a.roleGrants,
                Revision:   a.revision,
                HBHigh:     a.hbHigh,
                LocAck:     a.locAck,
        }
        for _, m := range a.members {
                f.Members = append(f.Members, m)
        }
        b, err := json.Marshal(f)
        if err != nil {
                return err
        }
        tmp := a.membersPath() + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return fmt.Errorf("write %s: %w", tmp, err)
        }
        if err := os.Rename(tmp, a.membersPath()); err != nil {
                return fmt.Errorf("rename %s: %w", a.membersPath(), err)
        }
        return nil
}

// saveInventory must be called with a.mu held (same fail-visible rule).
func (a *APIServer) saveInventory() error {
        if a.stateDir == "" {
                return nil
        }
        list := make([]InventoryRecord, 0, len(a.inventory))
        for _, rec := range a.inventory {
                list = append(list, rec)
        }
        b, err := json.Marshal(list)
        if err != nil {
                return err
        }
        tmp := a.inventoryPath() + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return fmt.Errorf("write %s: %w", tmp, err)
        }
        if err := os.Rename(tmp, a.inventoryPath()); err != nil {
                return fmt.Errorf("rename %s: %w", a.inventoryPath(), err)
        }
        return nil
}

func (a *APIServer) loadInventory() error {
        b, err := os.ReadFile(a.inventoryPath())
        if os.IsNotExist(err) {
                return nil
        }
        if err != nil {
                return fmt.Errorf("read %s: %w", a.inventoryPath(), err)
        }
        var list []InventoryRecord
        if err := json.Unmarshal(b, &list); err != nil {
                return fmt.Errorf("corrupt %s: %w", a.inventoryPath(), err)
        }
        for _, rec := range list {
                a.inventory[rec.NodeID] = rec
        }
        return nil
}

// saveErr runs fn while holding a.mu and returns its error (helper for
// locally-invoked mutations like RegisterSelf).
func (a *APIServer) saveErr(fn func() error) error {
        a.mu.Lock()
        defer a.mu.Unlock()
        return fn()
}

// ---- F22: typed maintenance ops (operator-only route + durable queue) ----

// pendingOp is one queued maintenance directive. F28: it stays pending
// until the node ACKS durable application (AppliedOp), expires, or is
// superseded — it is NOT deleted merely because it was sent.
type pendingOp struct {
        Env         json.RawMessage `json:"env"`    // controller-Signed MaintenanceDirective envelope
        Action      string          `json:"action"` // drain | resume | restart | repair
        OpID        int64           `json:"op_id"`
        IssuedAt    int64           `json:"issued_at"`
        ExpiresAt   int64           `json:"expires_at"`
        DeliveredAt int64           `json:"delivered_at,omitempty"` // first delivery time (audit/diagnostics)
}

// opsFile is the durable ops state: the pending queue + the controller-
// wide monotonic OpID counter (never regresses, survives restarts).
type opsFile struct {
        Pending  map[string]pendingOp `json:"pending"`
        NextOpID int64                `json:"next_op_id"`
}

func (a *APIServer) opsPath() string   { return filepath.Join(a.stateDir, "ops.json") }
func (a *APIServer) auditPath() string { return filepath.Join(a.stateDir, "ops_audit.jsonl") }

// loadOps restores the durable ops state (NewAPIServerState path). A
// corrupt file is a hard error (fail closed, like members.json).
func (a *APIServer) loadOps() error {
        b, err := os.ReadFile(a.opsPath())
        if os.IsNotExist(err) {
                return nil
        }
        if err != nil {
                return fmt.Errorf("read %s: %w", a.opsPath(), err)
        }
        var f opsFile
        if err := json.Unmarshal(b, &f); err != nil {
                return fmt.Errorf("corrupt %s: %w", a.opsPath(), err)
        }
        for id, p := range f.Pending {
                a.opsPending[id] = p
        }
        if f.NextOpID > a.opsNext {
                a.opsNext = f.NextOpID
        }
        return nil
}

// saveOpsLocked persists the ops queue (must hold a.mu).
func (a *APIServer) saveOpsLocked() error {
        if a.stateDir == "" {
                return nil
        }
        f := opsFile{Pending: a.opsPending, NextOpID: a.opsNext}
        b, err := json.Marshal(f)
        if err != nil {
                return err
        }
        tmp := a.opsPath() + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return fmt.Errorf("write %s: %w", tmp, err)
        }
        if err := os.Rename(tmp, a.opsPath()); err != nil {
                return fmt.Errorf("rename %s: %w", a.opsPath(), err)
        }
        return nil
}

// appendAuditLocked appends one ops event to the bounded-ring durable
// audit log (ops_audit.jsonl, must hold a.mu). The ring keeps the last
// maxAuditEvents lines — the trail is bounded on disk, never unbounded.
const maxAuditEvents = 256

func (a *APIServer) appendAuditLocked(event, nodeID, action string, opID int64) {
        if a.stateDir == "" {
                return
        }
        line, err := json.Marshal(struct {
                Event  string `json:"event"` // queued | delivered
                Node   string `json:"node"`
                Action string `json:"action,omitempty"`
                OpID   int64  `json:"op_id"`
                At     int64  `json:"at"`
        }{Event: event, Node: nodeID, Action: action, OpID: opID, At: time.Now().Unix()})
        if err != nil {
                return
        }
        // bounded ring: keep the tail of the existing file, append the event
        existing := []string{}
        if b, err := os.ReadFile(a.auditPath()); err == nil {
                for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
                        if strings.TrimSpace(l) != "" {
                                existing = append(existing, l)
                        }
                }
        }
        if len(existing) > maxAuditEvents-1 {
                existing = existing[len(existing)-(maxAuditEvents-1):]
        }
        existing = append(existing, string(line))
        tmp := a.auditPath() + ".tmp"
        if err := os.WriteFile(tmp, []byte(strings.Join(existing, "\n")+"\n"), 0o600); err != nil {
                return
        }
        _ = os.Rename(tmp, a.auditPath())
}

// handleAdminOps is the operator-only typed maintenance route (F22):
// POST /swarm/v1/admin/ops {action, node_id, note} with the operator
// bearer. The action set is CLOSED (drain|resume|restart|repair|
// diagnostic) — anything else, including command-shaped payloads, is a
// 400. The four directive actions queue a controller-SIGNED, expiry-
// bounded directive (F28: kept pending until the node acks durable
// application); diagnostic is the read-only member view. No generic
// remote execution surface exists by construction.
func (a *APIServer) handleAdminOps(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var req struct {
                Action string `json:"action"`
                NodeID string `json:"node_id"`
                Note   string `json:"note,omitempty"`
        }
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        for _, f := range []string{req.Action, req.NodeID, req.Note} {
                if badField(f) {
                        http.Error(w, "invalid or unsafe field", http.StatusBadRequest)
                        return
                }
        }
        a.mu.Lock()
        defer a.mu.Unlock()
        switch req.Action {
        case "diagnostic":
                cur, ok := a.members[req.NodeID]
                if !ok {
                        http.Error(w, "not a member", http.StatusNotFound)
                        return
                }
                view := struct {
                        swarm.Member
                        HBHigh   int64  `json:"hb_high"`
                        Operator string `json:"operator"`
                }{Member: cur, HBHigh: a.hbHigh[req.NodeID], Operator: "diagnostic"}
                jsonResp(w, view)
        case swarm.ActionDrain, swarm.ActionResume, swarm.ActionRestart, swarm.ActionRepair:
                if _, ok := a.members[req.NodeID]; !ok {
                        http.Error(w, "not a member", http.StatusNotFound)
                        return
                }
                now := time.Now().Unix()
                opID := a.nextOpIDLocked() // V16-23: the ONE OpID writer
                d := swarm.MaintenanceDirective{
                        OpID:      opID,
                        NodeID:    req.NodeID,
                        Action:    req.Action,
                        IssuedAt:  now,
                        ExpiresAt: now + swarm.DirectiveExpirySec, // F28: bounded life, never infinite retry
                        Note:      req.Note,
                }
                env, err := a.signJSON(d)
                if err != nil {
                        http.Error(w, "signing failed", http.StatusInternalServerError)
                        return
                }
                // F28: a newer directive for the same node supersedes an unacked one
                // (the node's OpID replay guard makes double-application impossible).
                if prev, ok := a.opsPending[req.NodeID]; ok && prev.OpID != opID {
                        delete(a.opsPending, req.NodeID)
                        if serr := a.saveOpsLocked(); serr != nil {
                                a.opsPending[req.NodeID] = prev // persist failed: keep the old state
                                http.Error(w, "ops persistence failed: "+serr.Error(), http.StatusInternalServerError)
                                return
                        }
                        a.appendAuditLocked("superseded", req.NodeID, prev.Action, prev.OpID)
                }
                a.opsPending[req.NodeID] = pendingOp{Env: env, Action: req.Action, OpID: opID, IssuedAt: now, ExpiresAt: d.ExpiresAt}
                if serr := a.saveOpsLocked(); serr != nil {
                        // fail-visible: never acknowledge a directive the
                        // controller could not persist
                        delete(a.opsPending, req.NodeID)
                        http.Error(w, "ops persistence failed: "+serr.Error(), http.StatusInternalServerError)
                        return
                }
                a.appendAuditLocked("queued", req.NodeID, req.Action, opID)
                jsonResp(w, map[string]any{"queued": true, "op_id": opID, "action": req.Action, "node_id": req.NodeID, "expires_at": d.ExpiresAt})
        default:
                // closed typed set: unknown actions (including command-
                // looking payloads) are refused with 400 — never executed,
                // never logged as an operator intent.
                http.Error(w, fmt.Sprintf("unknown action %q (closed set: drain | resume | restart | repair | diagnostic)", req.Action), http.StatusBadRequest)
        }
}
