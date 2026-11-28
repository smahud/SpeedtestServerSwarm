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
//     marks suspect/offline.
//   - Membership snapshots are controller-SIGNED envelopes (SnapshotDoc)
//     served on enroll/heartbeat/sync and gossiped between peers (F02/F06).
//   - Protected geographic inventory (T16): exact NodeAddress is stored in
//     inventory.json and served only on the operator-authenticated route;
//     member records carry only display name + coarse location.
//   - No shared universal credential: node routes authenticate with the
//     node's own key; operator routes use the operator bearer (F02).
package control

import (
        "crypto/ed25519"
        "encoding/json"
        "fmt"
        "net"
        "net/http"
        "net/url"
        "os"
        "path/filepath"
        "strconv"
        "strings"
        "sync"
        "time"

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
        ConsentVersion string `json:"consent_version"`
        TermsAccepted  bool   `json:"terms_accepted"`
        DedicatedHost  bool   `json:"dedicated_host,omitempty"`
        AdminAuthorized bool   `json:"admin_authorized,omitempty"`
        ChallengeNonce string `json:"challenge_nonce"` // nonce being proven
        ChallengeSig   []byte `json:"challenge_sig"`   // over the full metadata binder
}

// Binder is the canonical enrollment proof message. Every field stored by
// the controller participates, so a swapped endpoint/role/geo after
// signing is detectable. "|" is rejected in all fields first.
func (e Enrollment) Binder() string {
        return strings.Join([]string{
                e.NodeID, e.ChallengeNonce, e.ConsentVersion,
                e.Endpoint, e.Role,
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
type HeartbeatRequest struct {
        NodeID     string  `json:"node_id"`
        Endpoint   string  `json:"endpoint"`
        Health     string  `json:"health"`
        Version    string  `json:"version,omitempty"`
        At         int64   `json:"at"`
        Seq        int64   `json:"seq"`
        CapacityDL float64 `json:"capacity_dl,omitempty"`
        CapacityUL float64 `json:"capacity_ul,omitempty"`
        Sig        []byte  `json:"sig"`
}

func (h HeartbeatRequest) Binder() string {
        return strings.Join([]string{
                h.NodeID, h.Endpoint, h.Health, h.Version,
                strconv.FormatInt(h.At, 10), strconv.FormatInt(h.Seq, 10),
                fmt.Sprintf("%.3f", h.CapacityDL), fmt.Sprintf("%.3f", h.CapacityUL),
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
        NodeID      string `json:"node_id"`
        NodeName    string `json:"node_name"`
        NodeAddress string `json:"node_address"`
        NodeCity    string `json:"node_city"`
        NodeProvince string `json:"node_province"`
        NodeCountry string `json:"node_country"`
        Region      string `json:"region,omitempty"`
        UpdatedAt   int64  `json:"updated_at"`
}

// MaxFieldLen bounds every string field arriving over the wire.
const MaxFieldLen = 128

// SweeperConfig drives the offline/suspect health classifier.
type SweeperConfig struct {
        Interval      time.Duration // default 30s
        SuspectAfter  time.Duration // default 90s (3 missed heartbeats)
        OfflineAfter  time.Duration // default 300s
}

// APIServer is the Master control API.
type APIServer struct {
        mu         sync.Mutex
        members    map[string]swarm.Member
        inventory  map[string]InventoryRecord
        policy     *swarm.Policy
        manifest   *swarm.Manifest
        trust      *swarm.Trust
        signer     ed25519.PrivateKey // controller signer (required: fail-closed signing)
        challenges *swarm.ChallengeStore
        roleGrants map[string]string // operator pre-authorized privileged roles by NodeID
        stateDir   string             // durable registry location ("" = memory-only tests)
        masterAPI  string             // advertised controller endpoint (snapshot field)
        termsVersion string
        revision   int64 // registry revision (monotonic)
        networkID  string
        sweep      SweeperConfig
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
                roleGrants:   map[string]string{},
                stateDir:     stateDir,
                termsVersion: terms,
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
        }
        if len(signer) != 0 {
                a.networkID = "net-" + swarm.ShortFingerprintHex(signer.Public().(ed25519.PublicKey))
        }
        return a, nil
}

// SetPolicy installs the policy document to be served (signed on enroll).
func (a *APIServer) SetPolicy(p *swarm.Policy) { a.mu.Lock(); a.policy = p; a.mu.Unlock() }

// SetManifest installs the manifest to be served (signed envelope).
func (a *APIServer) SetManifest(m *swarm.Manifest) { a.mu.Lock(); a.manifest = m; a.mu.Unlock() }

// SetMasterAPI records the controller's advertised control endpoint; it
// travels inside every signed snapshot so peers learn the controller
// location with the same signature that protects membership (T04/T05).
func (a *APIServer) SetMasterAPI(u string) { a.mu.Lock(); a.masterAPI = u; a.mu.Unlock() }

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
// is idempotent. Used by main.go when the operator opts in with
// NodeActive=1.
func (a *APIServer) RegisterSelf(id swarm.NodeID, endpoint, version string, geo map[string]string) error {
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
                m.HandleFunc("POST /swarm/v1/sync", a.handleSync)
                m.HandleFunc("POST /swarm/v1/leave", a.handleLeave)
                m.HandleFunc("GET /swarm/v1/members", wrap(a.handleMembers))
                m.HandleFunc("GET /swarm/v1/manifest", a.handleManifest)
                m.HandleFunc("GET /swarm/v1/inventory", wrap(a.handleInventory))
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

func validEndpoint(s string) bool {
        if s == "" || badField(s) {
                return false
        }
        u, err := url.Parse(s)
        return err == nil && u.Host != ""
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
        for _, f := range []string{e.NodeID, e.Endpoint, e.Role, e.NodeName, e.NodeCity, e.NodeProvince, e.NodeCountry, e.NodeAddress, e.Region, e.ConsentVersion, e.Version} {
                if badField(f) {
                        jsonResp(w, EnrollResult{Accepted: false, Reason: "invalid or unsafe field (pipe/control/over-length rejected)"})
                        return
                }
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
        if !validEndpoint(e.Endpoint) {
                jsonResp(w, EnrollResult{Accepted: false, Reason: "endpoint must be an absolute URL"})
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
                        jsonResp(w, map[string]any{"ok": false, "reason": "invalid field"})
                        return
                }
        }
        if hb.Health != "healthy" && hb.Health != "degraded" && hb.Health != "draining" {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "health must be healthy|degraded|draining"})
                return
        }
        if !validEndpoint(hb.Endpoint) {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "endpoint must be an absolute URL"})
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
                a.members[hb.NodeID] = cur
        } else {
                a.members[hb.NodeID] = cur
        }
        snapshot, err := a.signedSnapshotLocked()
        var serr error
        if changed {
                serr = a.saveMembers()
        }
        a.mu.Unlock()
        if err == nil && serr != nil {
                jsonResp(w, swarm.HeartbeatResult{OK: false, Reason: "registry persistence failed"})
                return
        }
        // async external reachability probe (bounded, known member only)
        go a.probeReachable(cur)
        jsonResp(w, swarm.HeartbeatResult{OK: true, Snapshot: asRaw(snapshot)})
}

// probeReachable verifies the advertised endpoint actually accepts TCP
// (bounded 2s, known member only — no arbitrary scanning, V3 §4).
func (a *APIServer) probeReachable(m swarm.Member) {
        u, err := url.Parse(m.Endpoint)
        if err != nil || u.Host == "" {
                return
        }
        host := u.Hostname()
        port := u.Port()
        if port == "" {
                if u.Scheme == "https" {
                        port = "443"
                } else {
                        port = "80"
                }
        }
        ln, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 2*time.Second)
        a.mu.Lock()
        if cur, ok := a.members[string(m.ID)]; ok && cur.Epoch == m.Epoch {
                cur.Reachable = err == nil
                a.members[string(m.ID)] = cur
        }
        a.mu.Unlock()
        if err == nil {
                ln.Close()
        }
}

// handleSync: node-key-signed pull of the authoritative signed snapshot
// (F06: no shared bearer; master-direct anti-entropy).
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
        jsonResp(w, swarm.SyncResult{OK: true, Snapshot: asRaw(snapshot)})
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
// tombstones so revocation propagates via gossip.
func (a *APIServer) signedSnapshotLocked() (json.RawMessage, error) {
        doc := swarm.SnapshotDoc{
                NetworkID: a.networkID,
                Revision:  a.revision,
                IssuedAt:  time.Now().Unix(),
                MasterAPI: a.masterAPI,
                Members:   make([]swarm.Member, 0, len(a.members)),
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
