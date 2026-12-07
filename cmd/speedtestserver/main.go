// Command speedtestserver is the single native binary for all roles
// (controller / controller+node / node). It runs the OoklaServer-compatible
// native data plane plus the swarm control plane; role selection is pure
// configuration (V3 §2).
//
// PORT SOURCE (binding operator decision, inherited):
// OoklaServer.properties is the ONLY port source. Port 8080 is mandatory
// for every service need of the project; startup fails closed without it.
// The -ports flag remains as an override for tests but ALSO enforces the
// 8080 mandatory rule.
//
// NodeActive (V3 §2.1 — opt-in, absent by default):
//
//      controller, NodeActive absent or 0 → controller-only: control plane on
//        8080, NO native measurement service, no native candidate.
//      controller, NodeActive=1 → controller AND native node on the same 8080
//        (single member record "controller+node", counted once).
//      controller, anything else → CONFIG_INVALID exit 78, no service.
//
// Consent (F01): a node (or controller with NodeActive=1) enrolls ONLY with
// a durable explicit ToS acceptance in the state dir (consent.json). Use
// `speedtestserver --accept-terms [--admin-authorized]` (run by the
// installer's consent step or by hand) to record it.
package main

import (
        "bytes"
        "context"
        "crypto/ed25519"
        "crypto/rand"
        "crypto/rsa"
        "crypto/tls"
        "crypto/x509"
        "crypto/x509/pkix"
        "encoding/hex"
        "encoding/json"
        "flag"
        "fmt"
        "log"
        "math/big"
        "net/http"
        "os"
        "os/signal"
        "path/filepath"
        "strconv"
        "strings"
        "sync/atomic"
        "syscall"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/configfile"
        "github.com/smahud/SpeedtestServerSwarm/internal/consent"
        "github.com/smahud/SpeedtestServerSwarm/internal/control"
        "github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
        "github.com/smahud/SpeedtestServerSwarm/internal/native"
        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// exit codes (documented in README; installer maps these to statuses)
const (
        exitConfigInvalid = 78 // EX_CONFIG: reject configuration clearly, start nothing
)

func main() {
        var (
                propsPath   = flag.String("config", "OoklaServer.properties", "OoklaServer.properties path (single port source; 8080 mandatory)")
                ports       = flag.String("ports", "", "comma-separated TCP+UDP ports override (rare; still requires 8080)")
                roleFlag    = flag.String("role", "", "role: node | controller | master (alias) — default: STS_ROLE env, then node")
                version     = flag.String("version", "", "override daemon version string")
                stateDir    = flag.String("state", "", "durable state dir (identity, registry, consent) — default: STS_STATE_DIR env")
                leave       = flag.Bool("leave", false, "best-effort leave announcement to the controller, then exit (used by uninstall)")
                acceptTerms = flag.Bool("accept-terms", false, "record durable explicit ToS acceptance for THIS node identity, then exit")
                adminAuth   = flag.Bool("admin-authorized", false, "with --accept-terms: operator authorizes controller-side typed administration")
                status      = flag.Bool("status", false, "print runtime status (role, identity, consent, agent state, registry size), then exit")
        )
        flag.Parse()

        // ---- configuration resolution (env first, flags override, legacy
        // SPEEDTESTSERVER_* names map explicitly with a deprecation note) ----
        role := firstNonEmpty(*roleFlag, envOr("STS_ROLE", "SPEEDTESTSERVER_ROLE", "node"))
        switch role {
        case "master": // legacy alias
                role = "controller"
        case "controller", "node":
        default:
                log.Printf("CONFIG_INVALID: unknown role %q (want node or controller)", role)
                os.Exit(exitConfigInvalid)
        }

        state := firstNonEmpty(*stateDir, envOr("STS_STATE_DIR", "SPEEDTESTSERVER_STATE_DIR", ""), defaultStateDir(role))
        if err := os.MkdirAll(state, 0o700); err != nil {
                log.Printf("CONFIG_INVALID: state dir %s: %v", state, err)
                os.Exit(exitConfigInvalid)
        }

        if *status {
                statusAndExit(state)
        }

        if *acceptTerms {
                acceptTermsAndExit(state, *adminAuth)
        }
        if *leave {
                leaveAndExit(state)
        }

        // ---- ports (properties = single source) ----
        var portList []int
        var props *configfile.Properties
        if *ports != "" {
                for _, p := range strings.Split(*ports, ",") {
                        n, err := strconv.Atoi(strings.TrimSpace(p))
                        if err != nil || n < 1 || n > 65535 {
                                log.Printf("CONFIG_INVALID: bad port %q", p)
                                os.Exit(exitConfigInvalid)
                        }
                        portList = append(portList, n)
                }
                if !hasPort(portList, configfile.MandatoryPort) {
                        log.Printf("CONFIG_INVALID: port 8080 is mandatory (got %v)", portList)
                        os.Exit(exitConfigInvalid)
                }
        } else {
                p, err := configfile.Load(*propsPath)
                if err != nil {
                        log.Printf("CONFIG_INVALID: config %s: %v", *propsPath, err)
                        os.Exit(exitConfigInvalid)
                }
                props = p
                portList = props.TCPPorts
                log.Printf("ports from %s: tcp=%v udp=%v http=%v", *propsPath, props.TCPPorts, props.UDPPorts, props.HTTPPorts)
        }

        // ---- geo/identity fields (exact names, T16) ----
        geo := map[string]string{
                "NodeName":     os.Getenv("NodeName"),
                "NodeAddress":  os.Getenv("NodeAddress"),
                "NodeCity":     os.Getenv("NodeCity"),
                "NodeProvince": os.Getenv("NodeProvince"),
                "NodeCountry":  os.Getenv("NodeCountry"),
                "Region":       firstNonEmpty(os.Getenv("STS_REGION"), envOr("SPEEDTESTSERVER_REGION", "", "")),
        }
        for k, v := range geo {
                if len(v) > 128 || strings.ContainsAny(v, "|\r\n\x00") {
                        log.Printf("CONFIG_INVALID: %s has unsafe characters or exceeds 128 chars", k)
                        os.Exit(exitConfigInvalid)
                }
        }

        // ---- NodeActive matrix (V3 §2.1) ----
        nodeActive := false
        if role == "controller" {
                switch os.Getenv("NodeActive") {
                case "", "0":
                        nodeActive = false
                case "1":
                        nodeActive = true
                default:
                        log.Printf("CONFIG_INVALID: NodeActive=%q (valid: unset | 0 | 1; malformed values never silently activate the node role)", os.Getenv("NodeActive"))
                        os.Exit(exitConfigInvalid)
                }
        }

        // ---- TLS intent from properties (unchanged official parity) ----
        var allowedDomains []string
        uaFilter := false
        if props != nil {
                allowedDomains = strings.Split(strings.TrimSpace(props.Raw["OoklaServer.allowedDomains"]), ",")
                for i := range allowedDomains {
                        allowedDomains[i] = strings.TrimSpace(allowedDomains[i])
                }
                if len(allowedDomains) == 1 && allowedDomains[0] == "" {
                        allowedDomains = nil
                }
                uaFilter = strings.TrimSpace(props.Raw["OoklaServer.userAgentFilterEnabled"]) == "true"
        }
        tlsConf, certHosts, certPrimaryHost := buildTLS(props, allowedDomains)
        if len(certHosts) == 0 {
                certHosts = allowedDomains
        }

        // ---- controller control plane (or node gossip plane) ----
        // The controller runs the control API. With NodeActive absent/0 it is
        // controller-ONLY: the native measurement plane is not started.
        masterAPI := firstNonEmpty(os.Getenv("STS_MASTER_API"), envOr("SPEEDTESTSERVER_MASTER_API", "", ""), envOr("STS_DISCOVERY", "SPEEDTESTSERVER_DISCOVERY", ""))
        advertise := firstNonEmpty(os.Getenv("STS_ADVERTISE_ENDPOINT"), envOr("SPEEDTESTSERVER_ADVERTISE_ENDPOINT", "", ""))

        var ctrlMux *http.ServeMux
        var ctrl *control.APIServer

        if role == "controller" {
                ctrlSigner, err := swarm.LoadOrCreateSigningKey(filepath.Join(state, "controller_signer.json"))
                if err != nil {
                        log.Printf("CONFIG_INVALID: controller signer: %v", err)
                        os.Exit(exitConfigInvalid)
                }
                // distinct-scope release signing key (updates; not used by control)
                if _, err := swarm.LoadOrCreateSigningKey(filepath.Join(state, "release_signer.json")); err != nil {
                        log.Printf("CONFIG_INVALID: release signer: %v", err)
                        os.Exit(exitConfigInvalid)
                }
                var cerr error
                ctrl, cerr = control.NewAPIServerState(nil, ctrlSigner, swarm.ToSVersion, state)
                if cerr != nil {
                        log.Printf("CONFIG_INVALID: controller registry: %v", cerr)
                        os.Exit(exitConfigInvalid)
                }
                // F29: production endpoint admission policy — STRICT by default
                // (public addresses, port 8080 only, plus explicitly configured
                // optional advertised ports). The single loud lab allowance is
                // STS_ALLOW_PRIVATE_ENDPOINTS=1 (loopback lab on this same host).
                ctrl.SetEndpointPolicy(controllerEndpointPolicy())
                ctrl.SetMasterAPI(firstNonEmpty(advertise, masterAPI))
                // F17: operator-configured Guest Discovery locators travel inside the
                // signed discovery document, and republication to them is rate-bounded
                // (revision-change driven, never per heartbeat). Optional: no guests
                // configured = pure no-CF operation (nothing changes for the swarm).
                if guests := csvEnv("STS_GUEST_URLS"); len(guests) > 0 {
                        ctrl.SetGuestLocators(guests)
                        log.Printf("guest discovery: %d locator(s) served in the signed discovery document", len(guests))
                }
                ctrl.SetPolicy(&swarm.Policy{
                        NetworkID:    ctrl.NetworkID(),
                        Revision:     1,
                        ValidAfter:   time.Now().Add(-time.Hour).Unix(),
                        MaxMembers:   128,
                        AllowedRoles: []string{"node", "controller+node", "master", "node+guest"},
                })
                ctrl.SetManifest(&swarm.Manifest{
                        NetworkID:   ctrl.NetworkID(),
                        Revision:    1,
                        MasterAPI:   firstNonEmpty(advertise, masterAPI),
                        PublishedAt: time.Now().Unix(),
                        Policy: swarm.Policy{
                                NetworkID:  ctrl.NetworkID(),
                                Revision:   1,
                                ValidAfter: time.Now().Add(-time.Hour).Unix(),
                                MaxMembers: 128,
                        },
                })
                authFn := operatorAuth()
                ctrlMux = ctrl.Mux(authFn, "controller")

                if nodeActive {
                        // consent gate applies to the controller's own node role too
                        if err := consent.NewStore(state).Check(""); err != nil {
                                log.Printf("CONFIG_INVALID: NodeActive=1 requires explicit ToS acceptance: %v", err)
                                os.Exit(exitConfigInvalid)
                        }
                        id, err := swarm.LoadIdentity(state)
                        if err != nil {
                                log.Printf("CONFIG_INVALID: controller identity: %v", err)
                                os.Exit(exitConfigInvalid)
                        }
                        if err := ctrl.RegisterSelf(id.NodeID(), firstNonEmpty(advertise, masterAPI), daemonVersion, geo); err != nil {
                                log.Printf("CONFIG_INVALID: register self: %v", err)
                                os.Exit(exitConfigInvalid)
                        }
                        log.Printf("NodeActive=1: controller+node registered once (id=%s)", id.NodeID())
                } else {
                        log.Printf("NodeActive: not set → controller-only (control plane on 8080, no native candidate)")
                }
        }

        // ---- controller-only mode: 8080 control only, no native plane ----
        if role == "controller" && !nodeActive {
                bind := os.Getenv("STS_BIND_HOST") // same option as the native plane (multi-homed hosts / lab aliases)
                addr := bind + ":" + strconv.Itoa(portList[0])
                srv := &http.Server{Addr: addr, Handler: ctrlMux}
                if tlsConf != nil {
                        srv.TLSConfig = tlsConf
                }
                log.Printf("speedtestserver %s starting: role=controller (control-only) addr=%s", daemonVersion, addr)
                ctx, cancel := context.WithCancel(context.Background())
                defer cancel()
                sigs := make(chan os.Signal, 1)
                signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
                go func() { <-sigs; cancel() }()
                ctrl.StartSweeper(ctx)
                ctrl.StartGuestPublisher(ctx, 60*time.Second, func(u string, err error) {
                        log.Printf("guest publish %s: %v", u, err)
                })
                go func() {
                        <-ctx.Done()
                        shutdownWithTimeout(srv)
                }()
                var err error
                if tlsConf != nil {
                        err = srv.ListenAndServeTLS("", "")
                } else {
                        err = srv.ListenAndServe()
                }
                if err != nil && err != http.ErrServerClosed {
                        log.Fatal(err)
                }
                return
        }

        // ---- node (or controller+node): native data plane + control/gossip
        // surface muxed on the same ports ----
        var edgeURL, legacyAssets string
        if props != nil {
                edgeURL = strings.TrimSpace(props.Raw["OoklaServer.edgeHandoffUrl"])
                legacyAssets = strings.TrimSpace(props.Raw["OoklaServer.legacyAssetsDir"])
        }
        if v := os.Getenv("SPEEDTESTSERVER_EDGE_URL"); v != "" {
                edgeURL = v
        }
        if v := os.Getenv("SPEEDTESTSERVER_LEGACY_ASSETS"); v != "" {
                legacyAssets = v
        }
        if legacyAssets != "" {
                if st, err := os.Stat(filepath.Join(legacyAssets, "speedtest")); err == nil && st.IsDir() {
                        log.Printf("legacy assets: %s (byte-exact random*.jpg)", legacyAssets)
                } else {
                        log.Printf("legacy assets dir invalid (pool fallback): %s", legacyAssets)
                        legacyAssets = ""
                }
        }

        // node agent (consent-gated) + node control mux with gossip
        var nodeAgent *swarm.Agent
        var gossipMux *http.ServeMux
        if role == "node" {
                if masterAPI == "" {
                        log.Printf("swarm agent: standalone (no STS_MASTER_API configured; native service unaffected)")
                } else {
                        var cerr error
                        nodeAgent, cerr = newConsentedAgent(state, masterAPI, advertise, geo)
                        if cerr != nil {
                                log.Printf("CONFIG_INVALID: swarm agent: %v", cerr)
                                os.Exit(exitConfigInvalid)
                        }
                        log.Printf("swarm agent: node=%s state=%s master=%s anchor=%v", nodeAgent.NodeID(), nodeAgent.State(), masterAPI, len(trustAnchor()) > 0)
                }
        }
        if nodeAgent != nil {
                // F30/T19 (V7b): inbound gossip envelopes route through the
                // Agent's SINGLE verified apply so a moved controller learned
                // from peers updates the ACTIVE locator (not only the
                // Gossiper registry) and persists last-known-good state.
                gossipMux = control.NodeMuxApplier(nodeAgent.Gossiper(), swarmAnchor(), nodeAgent.ApplyInbound)
        } else {
                gossipMux = control.NodeMux(swarm.NewGossiper("", swarm.NewRegistry()), nil)
        }

        // which control mux rides the native ports?
        var ctrlSurface *http.ServeMux
        if role == "controller" {
                ctrlSurface = ctrlMux // controller+node: control API + native plane
        } else {
                ctrlSurface = gossipMux // plain node: health + gossip
        }

        handler := httpapi.New(&httpapi.Options{
                AllowedDomains:         allowedDomains,
                ExcludeDefaultDomains:  strings.TrimSpace(propsRaw(props, "OoklaServer.excludeDefaultDomains")) == "true",
                UserAgentFilterEnabled: uaFilter,
                Ports:                  portList,
                AllowedHosts:           certHosts,
                CertPrimaryHost:        certPrimaryHost,
                MaxHeadersSize:         int(propsInt(props, "OoklaServer.maxHeadersSize")),
                SlowUploadResponseMs:   int(propsInt(props, "OoklaServer.slowUploadResponseMs")),
                EdgeHandoffURL:         edgeURL,
                ControlMux:             ctrlSurface,
                LegacyAssetsDir:        legacyAssets,
        })

        // OoklaServer.ipTracking.* (defaults: 500 / 5 / 35 / 5 / 20000)
        ipTrack := native.DefaultIpTracking()
        if v := propsInt(props, "OoklaServer.ipTracking.maxConnPerIp"); v > 0 {
                ipTrack.MaxConnPerIp = v
        }
        if v := propsInt(props, "OoklaServer.ipTracking.gcIntervalMinutes"); v > 0 {
                ipTrack.GcIntervalMinutes = v
        }
        if v := propsInt(props, "OoklaServer.ipTracking.maxIdleAgeMinutes"); v > 0 {
                ipTrack.MaxIdleAgeMinutes = v
        }
        if v := propsInt(props, "OoklaServer.ipTracking.slidingWindowBucketLengthMinutes"); v > 0 {
                ipTrack.SlidingWindowBucketMinutes = v
        }
        if v := propsInt(props, "OoklaServer.ipTracking.maxConnPerBucketPerIp"); v > 0 {
                ipTrack.MaxConnPerBucketPerIp = v
        }

        // observability: JSONL event log
        var sink native.MetricsSink
        if p := os.Getenv("SPEEDTESTSERVER_METRICS"); p != "" {
                if ms, err := native.NewJSONLSink(p, 64<<20); err == nil {
                        sink = ms
                        defer ms.Close()
                        log.Printf("metrics JSONL: %s (rollover 64 MiB)", p)
                } else {
                        log.Printf("metrics JSONL disabled: %v", err)
                }
        }

        // ---- V8 single-session distribution (opt-in; nil = classic path) ----
        distCfg, distErr := buildDistribution(role, nodeActive, nodeAgent, ctrl)
        if distErr != nil {
                log.Printf("CONFIG_INVALID: %v", distErr)
                os.Exit(exitConfigInvalid)
        }

        cfg := native.Config{
                Ports:       portList,
                BindHost:    os.Getenv("STS_BIND_HOST"), // optional: one address (multi-homed hosts / lab aliases)
                HTTPHandler: handler,
                TLSCert:     tlsConf,
                IpTracking:  ipTrack,
                MetricsSink: sink,
                Distributor: distCfg,
        }
        if *version != "" {
                cfg.Version = *version
        }
        srv, err := native.NewServer(cfg)
        if err != nil {
                log.Fatal(err)
        }
        nativeSrvPtr.Store(srv) // F29: the agent readiness hook reads the REAL server

        ctx, cancel := context.WithCancel(context.Background())
        defer cancel()
        sigs := make(chan os.Signal, 1)
        signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
        go func() { <-sigs; cancel() }()

        if nodeAgent != nil {
                go nodeAgent.Run(ctx)
        }
        if ctrl != nil && role == "controller" {
                ctrl.StartSweeper(ctx)
                ctrl.StartGuestPublisher(ctx, 60*time.Second, func(u string, err error) {
                        log.Printf("guest publish %s: %v", u, err)
                })
        }
        if ctrl != nil && role == "controller" && nodeActive {
                // V8 §7: the controller+node ingress has no agent heartbeat
                // loop for its own record — a bounded ticker refreshes its
                // member capacity from the same REAL native counters.
                selfStats := newCapacityTracker(func() (int64, int64) {
                        if srv := nativeSrvPtr.Load(); srv != nil {
                                return srv.ThroughputTotals()
                        }
                        return 0, 0
                })
                go func() {
                        t := time.NewTicker(30 * time.Second)
                        defer t.Stop()
                        for {
                                select {
                                case <-ctx.Done():
                                        return
                                case <-t.C:
                                        dl, ul := selfStats.rates()
                                        ctrl.UpdateSelfCapacity(dl, ul)
                                }
                        }
                }()
        }

        log.Printf("speedtestserver %s starting: role=%s nodeActive=%v ports=%v", daemonVersion, role, nodeActive, portList)
        if distCfg != nil {
                log.Printf("distribution: enabled (local_weight=%d, static_backends=%d, swarm_derived=%v)", distCfg.LocalWeight, len(distCfg.Backends), distCfg.SwarmProvider != nil)
        }
        if err := srv.ListenAndServe(ctx); err != nil && err != context.Canceled {
                log.Fatal(err)
        }
        time.Sleep(50 * time.Millisecond)
}

// nativeSrvPtr holds the running native server so the agent's readiness
// hook (F29) can read the REAL listener state without ordering
// dependencies between agent start and server bind.
var nativeSrvPtr atomic.Pointer[native.Server]

// nativeReadyHook reports genuine native-plane readiness (F29): the agent
// reports "healthy" only when the measurement listeners are really bound.
func nativeReadyHook() bool {
        if srv := nativeSrvPtr.Load(); srv != nil {
                return srv.Ready()
        }
        return false // not started yet: honestly NOT healthy
}

// selfRestart performs the F22 `restart` typed maintenance action: a
// graceful self-termination through the normal signal path (ctx cancel,
// listener drain, clean exit). The systemd unit's Restart=always brings
// the service back; an intentional `systemctl stop` remains respected
// (systemd does not restart deliberate stops).
func selfRestart() {
        log.Printf("maintenance: restart directive - graceful self-restart (SIGTERM; supervisor restarts the unit)")
        _ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
}

// controllerEndpointPolicy (F29) builds the daemon's endpoint admission
// policy: STRICT in production (public addresses, port 8080 plus
// explicitly configured optional ports), with the single loud lab
// allowance STS_ALLOW_PRIVATE_ENDPOINTS=1 for the on-host loopback lab.
func controllerEndpointPolicy() control.EndpointPolicy {
        if os.Getenv("STS_ALLOW_PRIVATE_ENDPOINTS") == "1" {
                log.Printf("WARNING: STS_ALLOW_PRIVATE_ENDPOINTS=1 - private/loopback node endpoints ADMITTED (LAB ONLY; never use in production)")
                return control.LabEndpointPolicy()
        }
        var extra []int
        for _, v := range strings.Split(os.Getenv("STS_EXTRA_ENDPOINT_PORTS"), ",") {
                v = strings.TrimSpace(v)
                if v == "" {
                        continue
                }
                n, err := strconv.Atoi(v)
                if err != nil || n < 1 || n > 65535 {
                        log.Printf("CONFIG_INVALID: STS_EXTRA_ENDPOINT_PORTS has bad entry %q (comma-separated port numbers only)", v)
                        os.Exit(exitConfigInvalid)
                }
                if n != 8080 {
                        extra = append(extra, n)
                }
        }
        return control.StrictEndpointPolicy(extra...)
}

// operatorAuth builds the operator-auth predicate for admin routes: the
// STS_CONTROL_TOKEN bearer. No token configured → auth nil → admin routes
// fail closed (401). Node routes never use this credential (F02).
func operatorAuth() func(*http.Request) bool {
        tok := firstNonEmpty(os.Getenv("STS_CONTROL_TOKEN"), os.Getenv("SPEEDTESTSERVER_CONTROL_TOKEN"))
        if tok == "" {
                return nil
        }
        return func(r *http.Request) bool {
                return r.Header.Get("Authorization") == "Bearer "+tok
        }
}

// trustAnchor returns the pinned controller signer public key (hex env
// STS_TRUST_PUB) or nil when absent (P2P gossip disabled).
func trustAnchor() ed25519.PublicKey {
        hexPub := strings.TrimSpace(os.Getenv("STS_TRUST_PUB"))
        if hexPub == "" {
                return nil
        }
        raw, err := hex.DecodeString(hexPub)
        if err != nil || len(raw) != ed25519.PublicKeySize {
                log.Printf("CONFIG_INVALID: STS_TRUST_PUB is not a valid ed25519 public key (64 hex chars)")
                os.Exit(exitConfigInvalid)
        }
        return ed25519.PublicKey(raw)
}

func swarmAnchor() swarm.Anchor {
        pub := trustAnchor()
        if pub == nil {
                return nil
        }
        return swarm.SingleAnchor{Pub: pub}
}

// nodeHTTPClient builds the agent transport. Lab escape hatch
// STS_TLS_SKIP_VERIFY=1 is logged loudly and ONLY for lab self-signed
// control endpoints (V3: self-signed compatibility must not silently
// weaken protected control).
func nodeHTTPClient() *http.Client {
        if os.Getenv("STS_TLS_SKIP_VERIFY") == "1" {
                log.Printf("WARNING: STS_TLS_SKIP_VERIFY=1 — TLS verification DISABLED for the control channel (LAB ONLY; never use in production)")
                return &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
                        TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
                }}
        }
        return &http.Client{Timeout: 10 * time.Second}
}

// newConsentedAgent constructs the node agent with the durable consent
// gate wired in (F01). Missing/stale consent is a CONFIG-level error the
// installer surfaces as NATIVE_READY_PENDING_ENROLLMENT — the native plane
// itself is independent of it. F22: RequireAdminConsent gates typed
// maintenance directives on the SAME durable consent record — a directive
// applies only when the operator recorded admin authorization explicitly
// (--accept-terms --admin-authorized); nil wiring would refuse everything.
func newConsentedAgent(state, masterAPI, advertise string, geo map[string]string) (*swarm.Agent, error) {
        store := consent.NewStore(state)
        // V8 §7: REAL measured throughput (EWMA over the native plane's
        // cumulative byte counters, including distributor-relayed traffic)
        // populates the heartbeat capacity fields.
        capacityStats := newCapacityTracker(func() (int64, int64) {
                if srv := nativeSrvPtr.Load(); srv != nil {
                        return srv.ThroughputTotals()
                }
                return 0, 0
        })
        agent, err := swarm.NewAgent(swarm.AgentConfig{
                MasterAPI:  masterAPI,
                Role:       "node",
                Endpoint:   advertise,
                Version:    daemonVersion,
                StateDir:   state,
                HTTPClient: nodeHTTPClient(),
                // F17: last-resort verified locator recovery through Guest
                // Discovery (optional; empty = pure no-CF operation).
                GuestBootstrap: csvEnv("STS_GUEST_BOOTSTRAP"),
                // F29: honest selfHealth needs the REAL native readiness signal;
                // F22: restart directives need a graceful restart path (self-
                // SIGTERM — systemd Restart=always brings the unit back; an
                // intentional systemctl stop remains respected by systemd).
                NativeHealthy:  nativeReadyHook,
                SelfRestart:    selfRestart,
                // V8 §7: REAL measured throughput (EWMA over the native
                // plane's cumulative byte counters, including distributor-
                // relayed traffic) populates the heartbeat capacity fields
                // (audit finding: previously never populated).
                NativeStats:    capacityStats.rates,
                EnrollEvery:    durEnv("STS_ENROLL_INTERVAL", 30*time.Second),
                GossipEvery:    durEnv("STS_GOSSIP_INTERVAL", 60*time.Second),
                HeartbeatEvery: durEnv("STS_HEARTBEAT_INTERVAL", 30*time.Second),
                NodeName:       geo["NodeName"],
                NodeAddress:    geo["NodeAddress"],
                NodeCity:       geo["NodeCity"],
                NodeProvince:   geo["NodeProvince"],
                NodeCountry:    geo["NodeCountry"],
                Region:         geo["Region"],
                TrustPub:       trustAnchor(),
                RequireConsent: func() error { return store.Check("") },
                RequireAdminConsent: func() error {
                        rec, err := store.Load()
                        if err != nil {
                                return fmt.Errorf("admin consent: %w", err)
                        }
                        if rec == nil {
                                return fmt.Errorf("admin consent: no explicit ToS acceptance on record")
                        }
                        if !rec.AdminAuthorized {
                                return fmt.Errorf("admin consent: not recorded (--accept-terms --admin-authorized)")
                        }
                        return nil
                },
                OnDirective: func(d swarm.MaintenanceDirective) {
                        log.Printf("maintenance directive applied: op=%d action=%s note=%q", d.OpID, d.Action, d.Note)
                },
        })
        if err != nil {
                return nil, err
        }
        return agent, nil
}

// acceptTermsAndExit records the durable explicit consent (bound to this
// node's canonical identity) and exits 0. The dedicated-host declaration
// is always recorded; admin authorization only with --admin-authorized.
func acceptTermsAndExit(state string, adminAuthorized bool) {
        id, err := swarm.LoadIdentity(state)
        if err != nil {
                log.Fatalf("accept-terms: identity: %v", err)
        }
        store := consent.NewStore(state)
        if err := store.Accept(swarm.ToSVersion, string(id.NodeID()), true, adminAuthorized, time.Now()); err != nil {
                log.Fatalf("accept-terms: %v", err)
        }
        rec, _ := store.Load()
        log.Printf("consent recorded: version=%s node=%s adminAuthorized=%v", rec.Version, rec.NodeID, rec.AdminAuthorized)
        os.Exit(0)
}

// statusAndExit prints the durable status surface (used by installers and
// operators): role/env, identity, consent state, agent state, registry
// size. Prints STATUS_JSON=<single line JSON> for automation.
func statusAndExit(stateDir string) {
        id, idErr := swarm.LoadIdentity(stateDir)
        consentRec, consentErr := consent.NewStore(stateDir).Load()
        type stJSON struct {
                Version         string `json:"version"`
                Role            string `json:"role"`
                NodeID          string `json:"node_id,omitempty"`
                IdentityOK      bool   `json:"identity_ok"`
                Consent         string `json:"consent"` // ok | missing | stale | error
                ConsentVersion  string `json:"consent_version,omitempty"`
                AdminAuthorized bool   `json:"admin_authorized,omitempty"` // F22: typed-maintenance consent
                AgentState      string `json:"agent_state,omitempty"`
                AgentError      string `json:"agent_error,omitempty"`
                Draining        bool   `json:"draining,omitempty"` // F22: durable drain state
                OpHigh          int64  `json:"maintenance_op_high,omitempty"`
                Registry        int    `json:"registry_members"`
        }
        out := stJSON{Version: daemonVersion, Role: firstNonEmpty(envOr("STS_ROLE", "SPEEDTESTSERVER_ROLE", "node"), "node")}
        if idErr == nil && id != nil {
                out.NodeID = string(id.NodeID())
                out.IdentityOK = true
        }
        switch {
        case consentErr != nil:
                out.Consent = "error"
        case consentRec == nil:
                out.Consent = "missing"
        case consentRec.Version != swarm.ToSVersion:
                out.Consent = "stale"
        default:
                out.Consent = "ok"
                out.ConsentVersion = consentRec.Version
                out.AdminAuthorized = consentRec.AdminAuthorized
        }
        if b, err := os.ReadFile(filepath.Join(stateDir, "agent_state.json")); err == nil {
                var a struct {
                        State   string `json:"state"`
                        LastErr string `json:"last_error"`
                }
                if json.Unmarshal(b, &a) == nil {
                        out.AgentState = a.State
                        out.AgentError = a.LastErr
                }
        }
        if b, err := os.ReadFile(filepath.Join(stateDir, "maintenance.json")); err == nil {
                var m struct {
                        Draining bool  `json:"draining"`
                        OpHigh   int64 `json:"op_high"`
                }
                if json.Unmarshal(b, &m) == nil {
                        out.Draining = m.Draining
                        out.OpHigh = m.OpHigh
                }
        }
        if reg, err := swarm.LoadRegistry(stateDir); err == nil {
                out.Registry = reg.Len()
        }
        b, _ := json.Marshal(out)
        fmt.Printf("STATUS_JSON=%s\n", b)
        pretty, _ := json.MarshalIndent(out, "", "  ")
        fmt.Println(string(pretty))
        os.Exit(0)
}

// leaveAndExit performs the best-effort authenticated LEAVE announcement
// to the controller (if configured and reachable) and exits. It never
// blocks local teardown: any failure still exits 0 after stopping local
// management (prompt §2A: owner revocability, offline leave works).
func leaveAndExit(stateDir string) {
        master := firstNonEmpty(os.Getenv("STS_MASTER_API"), os.Getenv("SPEEDTESTSERVER_MASTER_API"))
        if master == "" || stateDir == "" {
                log.Printf("leave: no controller configured — local-only leave")
                os.Exit(0)
        }
        id, err := swarm.LoadIdentity(stateDir)
        if err != nil {
                log.Printf("leave: identity unavailable (%v) — local-only leave", err)
                os.Exit(0)
        }
        env, err := id.Sign(swarm.LeaveRequest{NodeID: string(id.NodeID()), At: time.Now().Unix()})
        if err != nil {
                os.Exit(0)
        }
        body, _ := json.Marshal(env)
        req, err := http.NewRequest(http.MethodPost, master+"/swarm/v1/leave", bytes.NewReader(body))
        if err != nil {
                os.Exit(0)
        }
        req.Header.Set("Content-Type", "application/json")
        client := nodeHTTPClient()
        resp, err := client.Do(req)
        if err != nil {
                log.Printf("leave: controller unreachable (%v) — local-only leave", err)
                os.Exit(0) // offline leave still succeeds locally
        }
        defer resp.Body.Close()
        log.Printf("leave: controller answered %s", resp.Status)
        os.Exit(0)
}

func shutdownWithTimeout(srv *http.Server) {
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        srv.Shutdown(ctx)
}

func hasPort(list []int, want int) bool {
        for _, p := range list {
                if p == want {
                        return true
                }
        }
        return false
}

func defaultStateDir(role string) string {
        if role == "controller" {
                return "/var/lib/speedtestserver"
        }
        return "/var/lib/speedtestserver-node"
}

// csvEnv reads a comma-separated env var into a clean bounded list.
func csvEnv(name string) []string {
        v := strings.TrimSpace(os.Getenv(name))
        if v == "" {
                return nil
        }
        parts := strings.Split(v, ",")
        out := make([]string, 0, len(parts))
        for _, p := range parts {
                p = strings.TrimSpace(p)
                if p != "" && len(p) <= 256 && len(out) < 8 {
                        out = append(out, p)
                }
        }
        return out
}

func envOr(newKey, legacyKey, def string) string {
        if v := os.Getenv(newKey); v != "" {
                return v
        }
        if legacyKey != "" {
                if v := os.Getenv(legacyKey); v != "" {
                        log.Printf("deprecation: %s is the legacy name for %s (still honored)", legacyKey, newKey)
                        return v
                }
        }
        return def
}

func durEnv(key string, def time.Duration) time.Duration {
        if v := os.Getenv(key); v != "" {
                if n, err := strconv.Atoi(v); err == nil && n > 0 {
                        return time.Duration(n) * time.Second
                }
                log.Printf("CONFIG note: %s=%q is not a positive integer of seconds; using default %s", key, v, def)
        }
        return def
}

func firstNonEmpty(vals ...string) string {
        for _, v := range vals {
                if v != "" {
                        return v
                }
        }
        return ""
}

// buildTLS assembles the TLS intent from properties (official binary
// parity semantics — see the comment in the previous revision; unchanged).
func buildTLS(props *configfile.Properties, allowedDomains []string) (*tls.Config, []string, string) {
        certFile := propsRaw(props, "openSSL.server.certificateFile")
        keyFile := propsRaw(props, "openSSL.server.privateKeyFile")
        useLE := strings.TrimSpace(propsRaw(props, "OoklaServer.ssl.useLetsEncrypt"))
        customPair := certFile != "" || keyFile != ""

        var tlsConf *tls.Config
        var certHosts []string
        var certPrimaryHost string

        selfSignedFallback := func(reason string) {
                host := "localhost"
                if len(allowedDomains) > 0 && allowedDomains[0] != "" {
                        host = allowedDomains[0]
                }
                log.Printf("TLS: generating self-signed certificate (%s) — official binary fallback parity; NOT publicly trusted", reason)
                cert, key, err := selfSignedCert(host)
                if err != nil {
                        log.Fatalf("self-signed certificate generation failed: %v", err)
                }
                tlsConf = &tls.Config{
                        Certificates: []tls.Certificate{cert},
                        MinVersion:   tls.VersionTLS12,
                        NextProtos:   []string{"http/1.1"},
                }
                certHosts = []string{host}
                certPrimaryHost = host
                _ = key
        }

        switch {
        case certFile != "" && keyFile != "":
                cert, err := tls.LoadX509KeyPair(certFile, keyFile)
                if err != nil {
                        log.Printf("Failed to initialize TLS context: %v", err)
                        selfSignedFallback(fmt.Sprintf("custom pair %s+%s failed to load", certFile, keyFile))
                } else {
                        tlsConf = &tls.Config{
                                Certificates: []tls.Certificate{cert},
                                MinVersion:   tls.VersionTLS12,
                                NextProtos:   []string{"http/1.1"},
                        }
                        if leaf, err := x509.ParseCertificate(cert.Certificate[0]); err == nil {
                                for _, dn := range leaf.DNSNames {
                                        certHosts = append(certHosts, dn)
                                }
                                for _, ip := range leaf.IPAddresses {
                                        certHosts = append(certHosts, ip.String())
                                }
                                certPrimaryHost = leaf.Subject.CommonName
                        }
                        n := len(cert.Certificate) - 1
                        log.Printf("Initializing TLS context with provided certificate '%s'", certFile)
                        log.Printf("Successfully loaded certificate chain with %d intermediate certificate(s)", n)
                        log.Printf("TLS context initialized using user-defined certificate (NetGauge-in-TLS + HTTPS on all ports)")
                }
        case customPair:
                missing := "openSSL.server.privateKeyFile"
                if certFile == "" {
                        missing = "openSSL.server.certificateFile"
                }
                log.Printf("Certificate and/or private key file not found for TLS: %s is unset — incomplete custom pair", missing)
                selfSignedFallback(fmt.Sprintf("incomplete custom pair (%s unset)", missing))
        case useLE == "false":
                log.Printf("TLS: useLetsEncrypt=false without a custom pair — TLS disabled (official parity: \"Can't accept TLS connection; TLS context is not initialized\")")
        default:
                log.Printf("TLS: no custom pair and useLetsEncrypt not disabled — generating self-signed certificate (official default parity; internal LE issuer unavailable in this daemon)")
                selfSignedFallback("no custom pair configured")
        }
        return tlsConf, certHosts, certPrimaryHost
}

// selfSignedCert mirrors the official binary's self-signed fallback: a
// throwaway cert for the given host (SAN+CN), short-lived, never written to
// disk — the properties file is never rewritten by the daemon.
func selfSignedCert(host string) (tls.Certificate, *rsa.PrivateKey, error) {
        key, err := rsa.GenerateKey(rand.Reader, 2048)
        if err != nil {
                return tls.Certificate{}, nil, err
        }
        tmpl := x509.Certificate{
                SerialNumber: big.NewInt(1),
                Subject:      pkix.Name{CommonName: host},
                DNSNames:     []string{host},
                NotBefore:    time.Now().Add(-time.Hour),
                NotAfter:     time.Now().Add(30 * 24 * time.Hour),
                KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
                ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
        }
        der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
        if err != nil {
                return tls.Certificate{}, nil, err
        }
        return tls.Certificate{
                Certificate: [][]byte{der},
                PrivateKey:  key,
        }, key, nil
}

func propsInt(p *configfile.Properties, key string) int64 {
        v := strings.TrimSpace(propsRaw(p, key))
        if v == "" {
                return 0
        }
        n, err := strconv.ParseInt(v, 10, 64)
        if err != nil {
                return 0
        }
        return n
}

func propsRaw(p *configfile.Properties, key string) string {
        if p == nil {
                return ""
        }
        return strings.TrimSpace(p.Raw[key])
}

var daemonVersion = "1.4.0-beta.3"
