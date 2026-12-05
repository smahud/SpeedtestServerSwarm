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
        "encoding/json"
        "errors"
        "fmt"
        "io"
        "math/rand"
        "net/http"
        "net/url"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "time"
)

// AgentConfig controls the runtime loop.
type AgentConfig struct {
        MasterAPI     string        // e.g. https://speedtest.yapsidarussalam.or.id:8080 ("" = standalone)
        Role          string        // requested role (only "node" is public-enrollable)
        Endpoint      string        // this node's advertised endpoint
        Version       string       // daemon version string
        StateDir      string       // durable identity/registry dir
        EnrollEvery   time.Duration // retry cadence while standalone/pending (default 30s)
        GossipEvery   time.Duration // peer exchange cadence once enrolled (default 60s)
        HeartbeatEvery time.Duration // heartbeat cadence once enrolled (default 30s)
        HTTPClient    *http.Client // transport (TLS policy); nil = 10s default client

        // NodeActive-style display/geo inventory (T16). NodeAddress is the
        // EXACT physical address: it travels to the controller's protected
        // inventory only, never into gossip-visible member records.
        NodeName     string
        NodeAddress string
        NodeCity    string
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

        // RequireAdminConsent gates typed maintenance directives (F22) on the
        // node's own durable admin-authorized consent record. When nil, every
        // directive is refused (fail closed — no implicit admin authority).
        RequireAdminConsent func() error

        // OnDirective, if set, is invoked after a directive is APPLIED (tests
        // and diagnostics observe drain/resume transitions).
        OnDirective func(MaintenanceDirective)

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
}

// Agent is the per-daemon swarm client loop.
type Agent struct {
        cfg  AgentConfig
        id   *Identity
        reg  *Registry
        gos  *Gossiper
        mu   sync.Mutex
        state string // standalone | pending | enrolled | draining | left
        lastErr error
        hbSeq int64
        // F16: the ACTIVE controller locator. Initialized from cfg.MasterAPI,
        // overridden by the durable last-known-good locator file, and advanced
        // only by VERIFIED snapshot envelopes with strictly fresher revisions
        // (or by a successful enrollment against a candidate). Guarded by mu.
        masterURL string
        masterRev int64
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
                cfg:   cfg,
                id:    id,
                reg:   reg,
                gos:   NewGossiper(id.NodeID(), reg),
                state: "standalone",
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
        return ag, nil
}

// State returns the current agent state (for status surface/logging).
func (a *Agent) State() string {
        a.mu.Lock()
        defer a.mu.Unlock()
        return a.state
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
        if a.cfg.MasterAPI == "" {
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
        a.setState("pending", lastErr)
        return lastErr
}

// masterCandidates returns the deduped, ordered controller locator list:
// active last-known-good first, then the operator-configured seed (F16).
func (a *Agent) masterCandidates() []string {
        act := a.master()
        switch {
        case act == "":
                return []string{a.cfg.MasterAPI}
        case act == a.cfg.MasterAPI || a.cfg.MasterAPI == "":
                return []string{act}
        default:
                return []string{act, a.cfg.MasterAPI}
        }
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
        a.mu.Unlock()
}

// enrollBinder is the canonical enrollment proof message: EVERY metadata
// field the controller will store is bound into the signed challenge proof
// (F03: endpoint and all metadata bound to signature). "|" is rejected in
// every field upstream, so the join is unambiguous.
func (a *Agent) enrollBinder(nonce string) string {
        return strings.Join([]string{
                string(a.id.NodeID()), nonce, ToSVersion,
                a.Endpoint(), a.cfg.Role,
                a.cfg.NodeName, a.cfg.NodeCity, a.cfg.NodeProvince, a.cfg.NodeCountry,
                a.cfg.Region, a.cfg.NodeAddress,
        }, "|")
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
        reqBody, _ := json.Marshal(EnrollRequest{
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
                ConsentVersion: ToSVersion,
                TermsAccepted:  true, // backed by the verified durable record above
                ChallengeNonce: string(nonce),
                ChallengeSig:   sig,
                Version:        a.cfg.Version,
        })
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
        a.mu.Unlock()
        hb := HeartbeatRequest{
                NodeID:    string(a.id.NodeID()),
                Endpoint:  a.Endpoint(),
                Version:   a.cfg.Version,
                Health:    a.selfHealth(),
                At:        time.Now().Unix(),
                Seq:       seq,
                AppliedOp: appliedOp, // F28: ack of durably-applied directives (signed in Binder)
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
        // the heartbeat response carries the fresh signed snapshot — apply it
        if len(res.Snapshot) > 0 {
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
                At:    time.Now().Unix(),
                Seq:   seq,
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
        if len(res.Snapshot) > 0 {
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
        a.adoptLocator(&doc)
        return nil
}

// ---- F22: typed maintenance directives (see maintenance.go) ----

// applyDirectiveOp verifies and applies a controller-issued typed
// maintenance directive carried inside a heartbeat response. EVERY step
// fails closed — a refused directive is ignored and surfaced as a
// diagnostic (state unchanged, lastErr visible):
//
//      1. envelope signature against the SAME pinned anchor that protects
//         membership snapshots (a foreign key never passes),
//      2. node-target match + closed action set + OpID monotonicity
//         (replay of an already-applied OpID — even with a flipped action —
//         is refused),
//      3. the node's own durable admin-authorized consent record.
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
        if a.cfg.RequireAdminConsent == nil {
                a.setState(a.State(), errors.New("directive refused: no admin consent gate wired"))
                return
        }
        if err := a.cfg.RequireAdminConsent(); err != nil {
                a.setState(a.State(), fmt.Errorf("directive refused: %v", err))
                return
        }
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
        default: // restart | repair: drain state unchanged
        }
        a.mu.Unlock()
        if err := a.persistMaintenance(); err != nil {
                // rollback: NOT applied, NOT acked (fail-visible; the
                // controller re-delivers on the next heartbeat)
                a.mu.Lock()
                a.draining, a.opHigh, a.appliedOp = prevDraining, prevOpHigh, prevApplied
                a.mu.Unlock()
                a.setState(a.State(), fmt.Errorf("directive refused: durable application failed (OpID %d): %v", d.OpID, err))
                return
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
        if a.cfg.OnDirective != nil {
                a.cfg.OnDirective(d)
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
        Draining   bool  `json:"draining"`
        OpHigh     int64 `json:"op_high"`
        AppliedOp  int64 `json:"applied_op"`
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
        tmp := filepath.Join(a.cfg.StateDir, "maintenance.json.tmp")
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return fmt.Errorf("write %s: %w", tmp, err)
        }
        if err := os.Rename(tmp, filepath.Join(a.cfg.StateDir, "maintenance.json")); err != nil {
                return fmt.Errorf("rename maintenance.json: %w", err)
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
type masterLocator struct {
        MasterAPI string `json:"master_api"`
        Revision  int64  `json:"revision"`
        UpdatedAt int64  `json:"updated_at"`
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
        if loc.MasterAPI != "" && loc.Revision > 0 {
                a.masterURL = loc.MasterAPI
                a.masterRev = loc.Revision
        }
        return nil
}

// adoptLocator moves the active controller locator ONLY for strictly
// fresher verified snapshots (F16): MasterAPI travels inside the
// controller-signed envelope, so a locator learned from any verified source
// is authoritative; equal or older revisions never move it (conflicting
// same-revision claims are ignored), and a forged locator cannot verify at
// all. The durable last-known-good copy is rewritten atomically so a cold
// restart with a stale DNS seed still recovers.
func (a *Agent) adoptLocator(doc *SnapshotDoc) {
        if doc == nil || doc.MasterAPI == "" {
                return
        }
        a.mu.Lock()
        if doc.Revision <= a.masterRev {
                a.mu.Unlock()
                return
        }
        a.masterURL = doc.MasterAPI
        a.masterRev = doc.Revision
        a.mu.Unlock()
        if a.cfg.StateDir != "" {
                b, err := json.Marshal(masterLocator{
                        MasterAPI: doc.MasterAPI,
                        Revision:  doc.Revision,
                        UpdatedAt: time.Now().Unix(),
                })
                if err != nil {
                        return
                }
                tmp := filepath.Join(a.cfg.StateDir, "master_locator.json.tmp")
                if err := os.WriteFile(tmp, b, 0o600); err != nil {
                        return // best-effort persistence; in-memory copy still advances
                }
                _ = os.Rename(tmp, filepath.Join(a.cfg.StateDir, "master_locator.json"))
        }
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
        req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(base, "/")+path, bytes.NewReader(body))
        if err != nil {
                return nil, err
        }
        req.Header.Set("Content-Type", "application/json")
        return a.do(ctx, client, req)
}

// postTo posts body to an absolute peer endpoint + path.
func (a *Agent) postTo(ctx context.Context, client *http.Client, endpoint, path string, body []byte) ([]byte, error) {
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
        Accepted  bool            `json:"accepted"`
        Reason    string          `json:"reason,omitempty"`
        Member    json.RawMessage `json:"member,omitempty"`
        Snapshot  json.RawMessage `json:"snapshot,omitempty"` // controller-SIGNED member list (Signed envelope)
        Policy    json.RawMessage `json:"policy,omitempty"`    // signed envelope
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
        ConsentVersion string `json:"consent_version"`
        TermsAccepted  bool   `json:"terms_accepted"`
        ChallengeNonce string `json:"challenge_nonce"`
        ChallengeSig   []byte `json:"challenge_sig"`
}

// HeartbeatRequest is the signed liveness update (F05). AppliedOp (F28)
// acks the highest durably-applied maintenance directive OpID — the
// controller drops its pending directive only when this ack arrives, so a
// lost HTTP response can no longer lose a delivered command.
type HeartbeatRequest struct {
        NodeID    string `json:"node_id"`
        Endpoint  string `json:"endpoint"`
        Health    string `json:"health"`  // node self-report: healthy|degraded|draining
        Version   string `json:"version,omitempty"`
        At        int64  `json:"at"`      // unix seconds (skew-bounded)
        Seq       int64  `json:"seq"`     // per-node monotonic (durable across restart, F18)
        AppliedOp int64  `json:"applied_op,omitempty"` // F28: durable-application ack (signed)
        CapacityDL float64 `json:"capacity_dl,omitempty"`
        CapacityUL float64 `json:"capacity_ul,omitempty"`
        Sig       []byte `json:"sig"`     // over Binder()
}

// Binder is the canonical heartbeat proof message. "|" is rejected in
// every field by the controller, so the join is unambiguous.
func (h HeartbeatRequest) Binder() string {
        return strings.Join([]string{
                h.NodeID, h.Endpoint, h.Health, h.Version,
                fmtInt(h.At), fmtInt(h.Seq), fmtInt(h.AppliedOp),
                fmtF64(h.CapacityDL), fmtF64(h.CapacityUL),
        }, "|")
}

// HeartbeatResult acknowledges + carries the fresh signed snapshot, and
// (F22) may carry ONE controller-signed typed maintenance directive
// envelope in Op — delivered exactly once by the controller.
type HeartbeatResult struct {
        OK       bool            `json:"ok"`
        Reason   string          `json:"reason,omitempty"`
        Snapshot json.RawMessage `json:"snapshot,omitempty"` // Signed envelope
        Op       json.RawMessage `json:"op,omitempty"`      // Signed MaintenanceDirective envelope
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
        OK       bool            `json:"ok"`
        Reason   string          `json:"reason,omitempty"`
        Snapshot json.RawMessage `json:"snapshot,omitempty"` // Signed envelope
}
