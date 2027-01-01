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
// NodeActive (P0-INSTALL-04): production Controllers are ALWAYS
// controller+node. NodeActive=1 is mandatory for role=controller in
// production; absent or 0 is CONFIG_INVALID exit 78 (a controller-only
// process may exist only inside the isolated test harnesses via the loud
// lab hatch STS_ALLOW_CONTROLLER_ONLY=1, never in a production install).
//
// Consent (P0-A): a node (or controller) enrolls ONLY with a durable,
// identity- AND network-bound acceptance of tos-2026-12-10 in the state
// dir (consent.json). Use `speedtestserver --accept-terms --network-id
// <net-...>` (the installer's same-invocation consent step) or the
// existing-host migration `speedtestserver --migrate-consent
// --approval-source SSC-DEC-2026-12-10 --approval-effective 2026-12-10`
// (operator-approved, never prompted). There is NO separate
// --admin-authorized permission: full Controller root administration is
// part of the same ToS and rides the secure P0-C task channel.
//
// Executor (P0-C): `speedtestserver -executor ...` runs the ROOT-OWNED
// privileged executor service (see internal/executor) — the only component
// allowed to hold the administration signer (controller host) and to
// execute Controller-signed privileged tasks.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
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
	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/wgtunnel"
)

// exit codes (documented in README; installer maps these to statuses)
const (
	exitConfigInvalid = 78 // EX_CONFIG: reject configuration clearly, start nothing
)

func main() {
	var (
		propsPath      = flag.String("config", "OoklaServer.properties", "OoklaServer.properties path (single port source; 8080 mandatory)")
		ports          = flag.String("ports", "", "comma-separated TCP+UDP ports override (rare; still requires 8080)")
		roleFlag       = flag.String("role", "", "role: node | controller | master (alias) — default: STS_ROLE env, then node")
		version        = flag.String("version", "", "override daemon version string")
		stateDir       = flag.String("state", "", "durable state dir (identity, registry, consent) — default: STS_STATE_DIR env")
		leave          = flag.Bool("leave", false, "best-effort leave announcement to the controller, then disable local privileged acceptance, then exit")
		acceptTerms    = flag.Bool("accept-terms", false, "record durable explicit tos-2026-12-10 acceptance for THIS node identity (same-invocation installer consent), then exit")
		migrateConsent = flag.Bool("migrate-consent", false, "existing-host migration: persist the operator-approved tos-2026-12-10 acceptance for this identity without a prompt, then exit")
		approvalSrc    = flag.String("approval-source", "", "with --migrate-consent: the operator decision id (e.g. SSC-DEC-2026-12-10)")
		approvalEff    = flag.String("approval-effective", "", "with --migrate-consent: the approval EFFECTIVE date YYYY-MM-DD (decision date, not the write time)")
		networkID      = flag.String("network-id", "", "canonical NetworkID to bind the consent record to (required for --accept-terms/--migrate-consent on nodes; controller derives its own)")
		status         = flag.Bool("status", false, "print runtime status (role, identity, consent, agent state, registry size, executor), then exit")
		runExec        = flag.Bool("executor", false, "run the ROOT-OWNED privileged executor service instead of the daemon (systemd unit; see internal/executor)")
		execState      = flag.String("exec-state", "", "with -executor: root-owned executor state dir")
		execNodeState  = flag.String("node-state", "", "with -executor: the daemon state dir holding identity.json")
		execSocket     = flag.String("socket", "", "with -executor: unix socket path; else STS_EXECUTOR_SOCKET for the daemon's admin relay")
		execGroup      = flag.String("socket-group", "", "with -executor: daemon group granted socket connect access (production)")
		execPing       = flag.Bool("executor-ping", false, "probe the local privileged executor and print its state, then exit")
		execEnable     = flag.Bool("executor-enable", false, "operator (root) action: clear the executor disable marker (never reachable from the socket)")
	)
	flag.Parse()

	// ---- P0-C executor modes dispatch FIRST: the root-owned privileged
	// executor, its probes and the operator enable action never depend on
	// the daemon state dir / role resolution (fail fast with clear errors).
	if *execEnable {
		if err := executor.Enable(executorStateDir(firstNonEmpty(os.Getenv("STS_ROLE"), "node"))); err != nil {
			log.Printf("executor-enable: %v (nothing to clear?)", err)
			os.Exit(1)
		}
		log.Printf("executor-enable: acceptance re-enabled by the operator (root)")
		os.Exit(0)
	}
	if *execPing {
		executorPingAndExit(defaultExecutorSocket(firstNonEmpty(os.Getenv("STS_ROLE"), *roleFlag, "node")))
	}
	if *runExec {
		if *execNodeState == "" {
			log.Fatalf("-executor requires -node-state (the daemon state dir holding identity.json)")
		}
		runExecutorAndExit(*execState, *execNodeState, *execSocket, *execGroup)
	}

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

	if *migrateConsent {
		migrateConsentAndExit(state, role, *networkID, *approvalSrc, *approvalEff)
	}
	if *acceptTerms {
		acceptTermsAndExit(state, role, *networkID)
	}
	if *leave {
		leaveAndExit(state)
	}

	// ---- ports (properties = single source) ----
	var portList []int
	var udpPortList []int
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
		udpPortList = portList // -ports override: same set for both
	} else {
		p, err := configfile.Load(*propsPath)
		if err != nil {
			log.Printf("CONFIG_INVALID: config %s: %v", *propsPath, err)
			os.Exit(exitConfigInvalid)
		}
		props = p
		portList = props.TCPPorts
		// V20: UDP listeners bind the INDEPENDENT udpPorts list
		// (official semantics; previously dead configuration).
		udpPortList = props.UDPPorts
		log.Printf("ports from %s: tcp=%v udp=%v http=%v", *propsPath, props.TCPPorts, props.UDPPorts, props.HTTPPorts)
	}

	// ---- address family + explicit addresses (V20) ----
	// Official semantics (F-29 listener inventories): useIPv4/useIPv6
	// select the family wildcard; `addresses` binds explicit addresses.
	// The official daemon's `addresses` handling is a verified defect
	// (F-28: listed IPv4 never bound) — this implementation accepts ONLY
	// the default wildcard value and fails closed on anything else
	// (never silently "supported").
	bindHost := os.Getenv("STS_BIND_HOST")
	if props != nil {
		useV4, useV6 := true, true
		if v := strings.TrimSpace(props.Raw["OoklaServer.useIPv4"]); v != "" {
			useV4 = v == "true"
		}
		if v := strings.TrimSpace(props.Raw["OoklaServer.useIPv6"]); v != "" {
			useV6 = v == "true"
		}
		if addr := strings.TrimSpace(props.Raw["OoklaServer.addresses"]); addr != "" && !isDefaultAddresses(addr) {
			log.Printf("CONFIG_INVALID: OoklaServer.addresses = %q — explicit multi-address binding is not supported (the official daemon's handling of this key is a verified defect, F-28); use STS_BIND_HOST or the default wildcard", addr)
			os.Exit(exitConfigInvalid)
		}
		if !useV4 && !useV6 {
			log.Printf("CONFIG_INVALID: both OoklaServer.useIPv4 and OoklaServer.useIPv6 are false — no listener family remains")
			os.Exit(exitConfigInvalid)
		}
		if bindHost == "" {
			switch {
			case useV4 && useV6:
				// dual-stack wildcard (unchanged default)
			case useV4:
				bindHost = "0.0.0.0"
			case useV6:
				bindHost = "::"
			}
		}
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

	// ---- NodeActive (P0-INSTALL-04): production Controllers are ALWAYS
	// controller+node. absent/0 is CONFIG_INVALID; the ONLY escape is the
	// loud lab hatch for isolated test harnesses (never production). ----
	nodeActive := false
	if role == "controller" {
		switch os.Getenv("NodeActive") {
		case "1":
			nodeActive = true
		case "", "0":
			if os.Getenv("STS_ALLOW_CONTROLLER_ONLY") == "1" {
				log.Printf("WARNING: STS_ALLOW_CONTROLLER_ONLY=1 — controller-only TEST FIXTURE accepted (LAB ONLY; never a production install; no native member record)")
				nodeActive = false
			} else {
				log.Printf("CONFIG_INVALID: production Controllers are always controller+node: set NodeActive=1 (absent/0 is invalid; isolated test fixtures must set STS_ALLOW_CONTROLLER_ONLY=1)")
				os.Exit(exitConfigInvalid)
			}
		default:
			log.Printf("CONFIG_INVALID: NodeActive=%q (valid: 1; malformed values never silently activate the node role)", os.Getenv("NodeActive"))
			os.Exit(exitConfigInvalid)
		}
	}

	// ---- F01 zero-relay guard (batch-A audit: moved up from the native
	// plane setup, right after the role/NodeActive parsing): every legacy
	// relay key is rejected BEFORE any bind or TLS/properties work —
	// the controller-only early-return branch below binds its HTTP
	// server too, so the guard must run before EVERY path; the V8
	// ingress-relay no longer exists in the product. ----
	if relayErr := validateNoRelayConfig(); relayErr != nil {
		log.Printf("CONFIG_INVALID: %v", relayErr)
		os.Exit(exitConfigInvalid)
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
	tlsConf, certHosts, _, hasCustomCert, certNotAfter := buildTLS(props, allowedDomains)
	// REVERIFIED DIFFERENTIAL (2026-12-16, HEP-18, pinned 2.11.5.2): the
	// pinned daemon serves EVERY Host header in BOTH cert-less and
	// cert-bearing modes — no HTTP Host validation is wired at all (the
	// former cert-gated 307/missing-Host-500 lane was live 2.11.7
	// behavior, version-qualified). certHosts remains in use only for
	// the advertise-endpoint SAN coverage WARNING below.
	// ---- controller control plane (or node gossip plane) ----
	// The controller runs the control API. With NodeActive absent/0 it is
	// controller-ONLY: the native measurement plane is not started.
	masterAPI := firstNonEmpty(os.Getenv("STS_MASTER_API"), envOr("SPEEDTESTSERVER_MASTER_API", "", ""), envOr("STS_DISCOVERY", "SPEEDTESTSERVER_DISCOVERY", ""))
	advertise := firstNonEmpty(os.Getenv("STS_ADVERTISE_ENDPOINT"), envOr("SPEEDTESTSERVER_ADVERTISE_ENDPOINT", "", ""))
	// V20 5.3: the advertised https hostname must be covered by the
	// certificate SAN — otherwise every client fails TLS validation.
	// Loud startup warning (the installer fails CLOSED pre-mutation; the
	// runtime keeps serving the pair — official fallback parity, but
	// never silently).
	if tlsConf != nil && strings.HasPrefix(advertise, "https://") {
		if host := endpointHost(advertise); host != "" && len(certHosts) > 0 && !hostCoveredByCert(host, certHosts) {
			log.Printf("TLS WARNING: advertise endpoint host %q is NOT covered by the certificate SAN %v — clients will fail TLS validation (the installer preflight should have refused this configuration)", host, certHosts)
		}
	}

	var ctrlMux *http.ServeMux
	var ctrl *control.APIServer
	// V61: the native WireGuard overlay subsystem (nil when disabled or
	// failed to start — coordination then uses the public path honestly).
	var wgSub *wgtunnel.Subsystem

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
		// V15: automatic capacity-weighted route-lease scheduler (zero-relay
		// data plane). Configuration validated at startup (fail closed).
		if rVIP, rIface, rTTL, rEnabled, rerr := routeSchedulerConfigFromEnv(); rerr != nil {
			log.Printf("CONFIG_INVALID: route scheduler: %v", rerr)
			os.Exit(exitConfigInvalid)
		} else if rEnabled {
			if serr := ctrl.SetRouteScheduler(control.RouteSchedulerConfig{
				Enabled: true, VIP: rVIP, PrefixLen: 32, Iface: rIface, TTL: rTTL,
			}); serr != nil {
				log.Printf("CONFIG_INVALID: route scheduler: %v", serr)
				os.Exit(exitConfigInvalid)
			}
			log.Printf("route scheduler: ENABLED — serving VIP %s on %s, lease TTL %ds (automatic eligibility, capacity-weighted, fail-closed)", rVIP, rIface, rTTL)
		}
		// V64 Workstream C: the C-3' TARGET-BOUND steering scheduler +
		// the DNS-bound target-identity keeper (hostname-configured,
		// multi-vantage resolution, fail-closed startup validation).
		if c3Workers, c3Transport, c3Iface, c3Host, c3SID, c3TNode, c3Port, c3TTL, c3Enabled, c3err := steerSchedulerConfigFromEnv(); c3err != nil {
			log.Printf("CONFIG_INVALID: c3 steer scheduler: %v", c3err)
			os.Exit(exitConfigInvalid)
		} else if c3Enabled {
			if serr := ctrl.SetSteerScheduler(control.SteerSchedulerConfig{
				Enabled: true, TargetHostname: c3Host, TargetServerID: c3SID,
				TargetNodeID: c3TNode, Workers: c3Workers, Transport: c3Transport,
				Iface: c3Iface, LocalPort: c3Port, TTL: c3TTL,
			}); serr != nil {
				log.Printf("CONFIG_INVALID: c3 steer scheduler: %v", serr)
				os.Exit(exitConfigInvalid)
			}
			ctrl.StartC3TargetKeeper(context.Background()) // daemon-lifetime keeper
			log.Printf("c3 steer scheduler: ENABLED — target %s (transport %s, iface %s, port %d, lease TTL %ds, %d authorized worker(s)); target identity kept fresh by DNS+TLS observation", c3Host, c3Transport, c3Iface, c3Port, c3TTL, len(c3Workers))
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

		// P0-C: wire the administration channel through the local
		// root-owned executor (holds the admin signer + performs
		// self-target execution). Missing executor = admin routes
		// answer honestly (fail closed) instead of pretending.
		execClient := executor.NewClient(defaultExecutorSocket("controller"))
		ctrl.SetAdminChannel(execClient, "")

		if nodeActive {
			// consent gate applies to the controller's own node role too:
			// fleet-bound against the controller's OWN network id.
			id, err := swarm.LoadIdentity(state)
			if err != nil {
				log.Printf("CONFIG_INVALID: controller identity: %v", err)
				os.Exit(exitConfigInvalid)
			}
			if err := consent.NewStore(state).Check(string(id.NodeID()), ctrl.NetworkID()); err != nil {
				log.Printf("CONFIG_INVALID: NodeActive=1 requires explicit fleet-bound ToS acceptance: %v", err)
				os.Exit(exitConfigInvalid)
			}
			encPub, err := id.X25519PubHex()
			if err != nil {
				log.Printf("CONFIG_INVALID: controller identity X25519 derivation: %v", err)
				os.Exit(exitConfigInvalid)
			}
			// V61: start the native WireGuard overlay for the
			// controller+node BEFORE self-registration so its public key
			// is part of the controller's own signed member record. The
			// controller is the default encrypted-datagram relay and owns
			// the durable tunnel-IP allocator.
			if wgEnabled() {
				wgSub = startWireguardSubsystem(state, string(id.NodeID()), "controller", nil)
				if wgSub != nil {
					wgSub.SetHandler(ctrlMux)
					ctrl.SetWireguard(wgSub.Allocator(), wgSub.RelayObserved)
					ctrl.SetWireguardStatus(func() any { return wgSub.Status() })
					defer wgSub.Close()
				}
			} else {
				log.Printf("wireguard: DISABLED by STS_WIREGUARD=0 (lab posture)")
			}
			wgPubSelf := ""
			if wgSub != nil {
				wgPubSelf = wgSub.SelfPubB64()
			}
			wgRelaySignSelf := ""
			if wgSub != nil {
				wgRelaySignSelf = wgSub.RelaySignPubB64() // V65 WGR3: the controller+node's relay-SIGN identity rides its own signed record
			}
			if err := ctrl.RegisterSelfWGR3(id.NodeID(), firstNonEmpty(advertise, masterAPI), daemonVersion, encPub, wgPubSelf, wgRelaySignSelf, geo); err != nil {
				log.Printf("CONFIG_INVALID: register self: %v", err)
				os.Exit(exitConfigInvalid)
			}
			ctrl.SetAdminChannel(execClient, string(id.NodeID()))
			log.Printf("NodeActive=1: controller+node registered once (id=%s)", id.NodeID())
		} else if wgEnabled() {
			// V62: controller-ONLY fixtures (the scale lab's class) still
			// run the coordination overlay — the tunnel-IP allocator and
			// relay-endpoint observation live on the daemon's subsystem
			// regardless of the native-node role; without this, a lab
			// controller could never authorize peers (no wg_ip, empty
			// overlay peer tables). No member record is created (the
			// fixture stays control-plane-only), so the controller itself
			// is not an overlay PEER for nodes.
			if id, err := swarm.LoadIdentity(state); err == nil {
				wgSub = startWireguardSubsystem(state, string(id.NodeID()), "controller", nil)
				if wgSub != nil {
					wgSub.SetHandler(ctrlMux)
					ctrl.SetWireguard(wgSub.Allocator(), wgSub.RelayObserved)
					ctrl.SetWireguardStatus(func() any { return wgSub.Status() })
					defer wgSub.Close()
				}
			} else {
				log.Printf("wireguard: DISABLED (controller-only fixture identity unavailable: %v)", err)
			}
		}
		// P0-C: learn the administration signer public half from the
		// root executor's pinned anchor and serve it in the signed
		// discovery/snapshot documents (nodes pin it in their own root
		// executors through the verified installer path). The executor
		// is a SEPARATE unit — it may come up after the daemon, so the
		// pin is retried in the background until it lands.
		if resp, err := execClient.Ping(); err == nil && resp.OK && resp.Anchor {
			ctrl.SetAdminPub(resp.AdminPub)
			log.Printf("administration channel: executor anchor pinned (admin_pub=%s role=%s)", shortPub(resp.AdminPub), resp.Role)
		} else {
			log.Printf("administration channel: executor not answering yet — retrying in the background; admin routes stay fail-closed until the root executor is up")
			go func() {
				for {
					time.Sleep(5 * time.Second)
					if r, err := execClient.Ping(); err == nil && r.OK && r.Anchor {
						ctrl.SetAdminPub(r.AdminPub)
						log.Printf("administration channel: executor anchor pinned (admin_pub=%s role=%s)", shortPub(r.AdminPub), r.Role)
						return
					}
				}
			}()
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
		// V59 Part 5: verified node intelligence engine — bounded
		// classification + official-registration verification (fixed
		// platform target, no heartbeat-path queries). Disabled only by
		// explicit STS_NODE_INTEL=0 (the "no external queries" lab
		// posture); cadence via STS_NODE_INTEL_INTERVAL (default 30m).
		if envOr("STS_NODE_INTEL", "", "1") == "1" {
			if d, derr := time.ParseDuration(strings.TrimSpace(envOr("STS_NODE_INTEL_INTERVAL", "", "30m"))); derr == nil && d > 0 {
				ctrl.SetNodeIntelInterval(d)
			}
			ctrl.StartNodeIntel(ctx, control.NewPlatformHTTP(), control.NewTLSDialProber(controllerEndpointPolicy().AllowPrivate, 5*time.Second))
			log.Printf("node intelligence: classification/registration verification engine started (interval %s)", envOr("STS_NODE_INTEL_INTERVAL", "", "30m"))
		}
		ctrl.StartGuestPublisher(ctx, 60*time.Second, func(u string, err error) {
			log.Printf("guest publish %s: %v", u, err)
		})
		ctrl.StartAnnouncementLeaseKeeper(ctx, 30*time.Minute, func(newRev int64, err error) {
			if err != nil {
				log.Printf("locator lease renewal: %v (will retry)", err)
			} else {
				log.Printf("locator lease renewal: re-announced the current locator at revision %d (fresh lease; same URL, same signer — V44 keeper)", newRev)
			}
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
	var legacyAssets string
	if props != nil {
		legacyAssets = strings.TrimSpace(props.Raw["OoklaServer.legacyAssetsDir"])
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
		// V61: start the overlay first (deferred handler wiring — the
		// gossip mux is built FROM the agent below), then hand it to the
		// agent as the tunnel transport + the snapshot reconcile hook.
		if wgEnabled() {
			if id, ierr := swarm.LoadIdentity(state); ierr == nil {
				wgSub = startWireguardSubsystem(state, string(id.NodeID()), "node", nil)
				if wgSub != nil {
					defer wgSub.Close()
				}
			} else {
				log.Printf("wireguard: DISABLED (identity unavailable: %v)", ierr)
			}
		} else {
			log.Printf("wireguard: DISABLED by STS_WIREGUARD=0 (lab posture)")
		}
		if masterAPI == "" {
			log.Printf("swarm agent: standalone (no STS_MASTER_API configured; native service unaffected)")
		} else {
			var cerr error
			nodeAgent, cerr = newConsentedAgent(state, masterAPI, advertise, geo, wgSub, func() {
				// the closure runs only on the agent's OWN apply path (the
				// variable is assigned before any snapshot can arrive)
				wgReconcileNode(wgSub, nodeAgent.Registry(), nodeAgent.NodeID())
			})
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
		// P0-C: the local root-executor client relays privileged task
		// envelopes; the executor performs every authorization check.
		// V27 continuation: the same surface answers the signed P2P
		// peer-loss channel (F04 guard census + UPLOAD_STATS
		// coherence under a controller outage).
		gossipMux = control.NodeMuxApplier(nodeAgent.Gossiper(), swarmAnchor(), nodeAgent.ApplyInbound, executor.NewClient(os.Getenv("STS_EXECUTOR_SOCKET")), nodeAgent.HandlePeerLoss)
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

	// V61: the control surface is ALSO the tunnel's request handler — the
	// same mux, the same handlers, the same signatures, transported inside
	// the encrypted overlay (deferred wiring completes here for the node
	// role; the controller role set it right after ctrlMux was built).
	if wgSub != nil {
		wgSub.SetHandler(ctrlSurface)
		if role == "controller" {
			wgStatusRoute(ctrlSurface, wgSub, operatorAuth())
		} else {
			wgStatusRoute(ctrlSurface, wgSub, nil)
		}
	}

	// V20: shared upload-session registry — the SAME instance feeds the
	// native WS/TCP UPLOAD_STATS lane and the HTTP "?guid=" attribution.
	uploadSessions := native.NewUploadSessionRegistry(0)
	// V68 Phase 1: the REAL measurement-session registry (one instance,
	// shared by the native + HTTP lanes; the agent reports its count in
	// the heartbeat's "msess" attestation).
	msessions := native.NewMeasurementSessions()
	// V27 continuation (F04): the per-UUID download byte registry — the
	// same bounded type, feeding the distribution guard census evidence.
	downloadSessions := native.NewUploadSessionRegistry(0)
	// V49-N5: the single resolved version string for BOTH lanes (the
	// -version flag overrides, otherwise the native default banner).
	resolvedVersion := strings.TrimSpace(*version)
	if resolvedVersion == "" {
		resolvedVersion = native.DefaultVersion
	}
	// observability: JSONL event log (moved above the HTTP handler
	// construction so the web-lane WebEvent bridge can feed the SAME
	// sink as the native lanes — V70 Phase 3 corrective / P0.3 S1).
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
	handler := httpapi.New(&httpapi.Options{
		AllowedDomains:         allowedDomains,
		ExcludeDefaultDomains:  strings.TrimSpace(propsRaw(props, "OoklaServer.excludeDefaultDomains")) == "true",
		UserAgentFilterEnabled: uaFilter,
		Ports:                  portList,
		AllowedHosts:           certHosts,
		// V49-N5 (version drift, 2026-12-27): the -version flag previously
		// overrode ONLY the native TCP HELLO banner — the HTTP /hi and /hello
		// parity surface kept the package default, so a -version override
		// reported DIFFERENT versions on the two lanes of the same daemon.
		// Both lanes now report the same resolved version string.
		VersionString: resolvedVersion,
		// V49-N3: HTTP keep-alive idle deadline (same knob as the native
		// first-byte bound; default 30).
		HTTPIdleSeconds: int(int64Env("STS_FIRST_BYTE_SECONDS", 0)),
		// REVERIFIED 2026-12-16 (HEP-18, pinned 2.11.5.2): HasCustomCert
		// gates ONLY the cert-bearing surface deltas (HSTS/CSP suffix) —
		// the pinned reference serves every Host even with a pair loaded.
		HasCustomCert:        hasCustomCert,
		CertNotAfter:         certNotAfter,
		MaxHeadersSize:       int(propsIntAny(props, "OoklaServer.http.maxHeadersSize", "OoklaServer.maxHeadersSize")),
		SlowUploadResponseMs: int(propsInt(props, "OoklaServer.slowUploadResponseMs")),
		ControlMux:           ctrlSurface,
		LegacyAssetsDir:      legacyAssets,
		UploadSessions:       uploadSessions,
		DownloadSessions:     downloadSessions,
		// V68: web-lane session activity feeds the shared registry
		// (V70 Phase 3: post-validation touch points, and the exact
		// in-flight payload-connection bracket for the /download and
		// upload lanes — F70-02/F70-03).
		SessionActivity: msessions.TouchByKind,
		// V70-3D (defect D1): the HTTP-lane payload bracket now carries
		// the registry's own identity-safe, exactly-once end closer —
		// the SAME PayloadConn handle the native lanes use — so a
		// refused admission is inert, a duplicate close is a no-op, and
		// a stale generation (a new entry re-admitted under the same UUID
		// after a slot freed) is never closed by an old bracket.
		SessionPayload: func(guid, activity string) func() {
			return msessions.PayloadBegin(guid, activity).End
		},
		// V70-3D (defect D2): the HTTP payload lanes run under the same
		// per-op inactivity bound class as the native lanes'
		// cfg.MaxConnectionSeconds (unset here -> both default 3600 s;
		// keep the two coupled if the native value ever becomes
		// configurable) — the 24 h lost-release bound is therefore a
		// proof, not an assumption.
		// V70 Phase 3 corrective → P0.3 S1: the web-lane payload events
		// (dl_done / ul_done / *_interrupted, emitted by webevent.go for
		// what THIS node actually moved) now feed the SHARED session
		// registry and the SAME JSONL sink as the native TCP/WS lanes —
		// sessioneval credits the HTTP lane exactly like the others. The
		// registry semantics mirror native Server.emit() 1:1 (payload
		// event → direction touch + completion; interrupted → completion;
		// anything else → control-only touch); a nil sink is fine.
		WebEvent: func(event string, fields map[string]any) {
			if uuid, ok := fields["uuid"].(string); ok && uuid != "" {
				switch event {
				case "dl_done":
					msessions.TouchDownload(uuid)
					msessions.DoneDownload(uuid)
				case "ul_done":
					msessions.TouchUpload(uuid)
					msessions.DoneUpload(uuid)
				case "dl_interrupted":
					msessions.DoneDownload(uuid)
				case "ul_interrupted":
					msessions.DoneUpload(uuid)
				default:
					msessions.TouchControl(uuid)
				}
			}
			if sink != nil {
				sink.Event(event, fields)
			}
		},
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

	// ---- F01 zero-relay guard: moved up, right after the role/NodeActive
	// parsing, so EVERY path (including the controller-only lab hatch)
	// enforces the rejection BEFORE any bind. ----

	// V20: OoklaServer.websocket.frameSizeLimitBytes (official default
	// 5242880) — previously hard-coded; a non-default value is now honored
	// (or refused when invalid), never silently ignored.
	wsFrameLimit := 0
	if v := propsInt(props, "OoklaServer.websocket.frameSizeLimitBytes"); v != 0 {
		wsFrameLimit = int(v)
	}
	if wsFrameLimit < 0 {
		log.Printf("CONFIG_INVALID: OoklaServer.websocket.frameSizeLimitBytes must be a positive integer (got %d)", wsFrameLimit)
		os.Exit(exitConfigInvalid)
	}

	// F02 fail-closed serving gate (opt-in; the fabric decision F05 is
	// open, so this is NOT yet a production template default): with
	// STS_SERVING_GATE=1 the measurement plane refuses all traffic until
	// the swarm route agent reports an ACTIVE fabric lease. Without an
	// enrolled agent the gate stays CLOSED — a node that cannot prove
	// serving eligibility never silently serves alone.
	var servingGate func() (bool, string)
	if strings.TrimSpace(os.Getenv("STS_SERVING_GATE")) == "1" {
		servingGate = func() (bool, string) {
			if ag := nodeAgentPtr.Load(); ag != nil && ag.ServingEligible() {
				return true, "fabric-lease-active"
			}
			return false, "no-active-fabric-lease"
		}
		log.Printf("serving gate: ENABLED (fail-closed; measurement refused until an active fabric route lease exists)")
	}

	// ---- AUD-35 (V34 §2): artificial selection-delay steering REMOVED ----
	// The V33 bounded PONG-delay steering (B2/E5b) is prohibited by the
	// V34 mandate: an artificial delay that influences official-client
	// server selection is ranking/latency manipulation, banned in both
	// production and evidence runs. The knob STS_PONG_STEER_CAPACITY_MBPS
	// is now CONFIG_INVALID for ANY value, so a legacy .env can never
	// silently re-enable it. The legitimate capacity telemetry (the
	// shared capacityTracker EWMA feeding heartbeat capacity fields) is
	// unchanged. See validateNoSelectionDelayConfig (distribution.go).
	if steerErr := validateNoSelectionDelayConfig(); steerErr != nil {
		log.Printf("CONFIG_INVALID: %v", steerErr)
		os.Exit(exitConfigInvalid)
	}

	if nodeAgent != nil && nodeAgent.Draining() {
		// V33 Phase 4: durable drain restored across the restart — the
		// measurement port must not open until a resume directive lands.
		log.Printf("fail-fast: node restarted into DURABLE DRAIN — measurement listeners start SUSPENDED (port closed, RST) until resume")
	}
	wgSubGlobal = wgSub // V61: the native plane's demux reads this before binding
	cfg := native.Config{
		Ports:             portList,
		UDPPorts:          udpPortList,
		WSFrameLimitBytes: wsFrameLimit,
		UploadSessions:    uploadSessions,
		DownloadSessions:  downloadSessions,
		// V68 Phase 1: the REAL measurement-session registry — one
		// instance shared by the native lanes and the HTTP lane (the
		// handler's SessionActivity hook below feeds it the web GUIDs).
		MeasurementSessions: msessions,
		BindHost:            bindHost, // STS_BIND_HOST or the useIPv4/useIPv6 family wildcard (V20)
		HTTPHandler:         handler,
		TLSCert:             tlsConf,
		IpTracking:          ipTrack,
		MetricsSink:         sink,
		// V49-N3: accept→first-byte / TLS-handshake / WS-upgrade deadline
		// (anti-slowloris; env STS_FIRST_BYTE_SECONDS, default 30).
		FirstByteSeconds: int(int64Env("STS_FIRST_BYTE_SECONDS", 0)),
		// V17 §5: metadata-only cross-worker PLOSS aggregation. The
		// agent pointer is wired after the agent is built (the native
		// server starts first); before that, lookups degrade to
		// local-only (ok=false). Controller outage has the same
		// bounded, honest degradation.
		RemoteLossLookup: func(uuid string) (int64, int64, int64, bool) {
			if ag := nodeAgentPtr.Load(); ag != nil {
				return ag.LossPeers(uuid)
			}
			return 0, 0, 0, false
		},
		// V20: UPLOAD_STATS {"b"} cross-worker coherence (metadata only -
		// the same heartbeat aggregation channel as the loss summaries;
		// never payload).
		RemoteUploadLookup: func(uuid string) (int64, bool) {
			if ag := nodeAgentPtr.Load(); ag != nil {
				return ag.UploadBytesPeers(uuid)
			}
			return 0, false
		},
		// F02 fail-closed serving gate (nil when STS_SERVING_GATE is not
		// set — default dev behavior unchanged). The server starts BEFORE
		// nodeAgent.Run is launched: the closure reads the atomic pointer
		// live, exactly like RemoteLossLookup above.
		ServingGate: servingGate,
		// V27 §4.3: STS_NETGAUGE_DIAG=0 disables the per-connection
		// UPLOAD_STATS terminal diagnostics (bounded observation: successful
		// frames, last-frame metadata, endpoints, reason; bodies never
		// stored). Default ON — the observation is the V15 evidence for
		// stream-terminal reconciliation.
		DisableNetGaugeDiag: os.Getenv("STS_NETGAUGE_DIAG") == "0",
		// F04 runtime distribution guard (V27 continuation, opt-in via
		// STS_DISTRIBUTION_GUARD=1): the signed P2P census runs on the
		// guard's own background goroutine and FAILS OPEN (no kill) when
		// the census is incomplete, no peer holds an applied lease, or
		// the agent is absent. Default off keeps dev behavior unchanged.
		DistributionGuard: os.Getenv("STS_DISTRIBUTION_GUARD") == "1",
		// V33 Phase 4 (fail-fast): a node restarting into a durable
		// drain state never opens its measurement port; Resume()
		// (resume directive) rebinds after the health preflight.
		StartSuspended: nodeAgent != nil && nodeAgent.Draining(),
		RemoteGuardCensus: func(uuid string) (native.GuardCensus, bool) {
			ag := nodeAgentPtr.Load()
			if ag == nil {
				return native.GuardCensus{}, false
			}
			vip := ag.AppliedVIP()
			if vip == "" {
				// not announced: the node cannot claim peers
				// should share the session — fail open.
				return native.GuardCensus{}, false
			}
			cen, ok := ag.PeerCensus(vip, uuid)
			if !ok {
				return native.GuardCensus{}, false
			}
			return native.GuardCensus{
				Peers: cen.Peers, Announced: cen.Announced,
				DL: cen.DL, UL: cen.UL, Complete: cen.Complete,
			}, true
		},
		GuardMinBytes: int64Env("STS_DISTRIBUTION_GUARD_MIN_BYTES", 0),
		// V61: the native WireGuard overlay shares this daemon's UDP
		// sockets (classifier hook — see native.WGPacketDemux; nil when
		// the subsystem is disabled or failed to start).
		WGDemux: wgNativeDemux(),
	}
	if *version != "" {
		cfg.Version = resolvedVersion
	}
	srv, err := native.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}
	nativeSrvPtr.Store(srv) // F29: the agent readiness hook reads the REAL server
	// F04 guard loop (no-op unless STS_DISTRIBUTION_GUARD=1).
	srv.StartDistributionGuard()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-sigs; cancel() }()

	// V61: the controller holds no agent — a bounded ticker converges its
	// overlay peer set from the same records it signs for everyone else.
	if wgSub != nil && role == "controller" && ctrl != nil {
		wgReconcileController(ctx, wgSub, ctrl.MembersList, swarm.NodeID(ctrl.SelfID()))
	}

	if nodeAgent != nil {
		nodeAgentPtr.Store(nodeAgent) // V17 §5: native RemoteLossLookup -> LossPeers
		go nodeAgent.Run(ctx)
	}
	if ctrl != nil && role == "controller" {
		ctrl.StartSweeper(ctx)
		// V59 Part 5: verified node intelligence engine — bounded
		// classification + official-registration verification (fixed
		// platform target, no heartbeat-path queries). Disabled only by
		// explicit STS_NODE_INTEL=0 (the "no external queries" lab
		// posture); cadence via STS_NODE_INTEL_INTERVAL (default 30m).
		if envOr("STS_NODE_INTEL", "", "1") == "1" {
			if d, derr := time.ParseDuration(strings.TrimSpace(envOr("STS_NODE_INTEL_INTERVAL", "", "30m"))); derr == nil && d > 0 {
				ctrl.SetNodeIntelInterval(d)
			}
			ctrl.StartNodeIntel(ctx, control.NewPlatformHTTP(), control.NewTLSDialProber(controllerEndpointPolicy().AllowPrivate, 5*time.Second))
			log.Printf("node intelligence: classification/registration verification engine started (interval %s)", envOr("STS_NODE_INTEL_INTERVAL", "", "30m"))
		}
		ctrl.StartGuestPublisher(ctx, 60*time.Second, func(u string, err error) {
			log.Printf("guest publish %s: %v", u, err)
		})
		// V44: keep the signed announcement lease fresh (same URL,
		// new revision + fresh lease through the full honest
		// announce path) so recovery paths never rot on a healthy
		// controller.
		ctrl.StartAnnouncementLeaseKeeper(ctx, 30*time.Minute, func(newRev int64, err error) {
			if err != nil {
				log.Printf("locator lease renewal: %v (will retry)", err)
			} else {
				log.Printf("locator lease renewal: re-announced the current locator at revision %d (fresh lease; same URL, same signer — V44 keeper)", newRev)
			}
		})
	}
	if ctrl != nil && role == "controller" && nodeActive {
		// the controller+node daemon has no agent heartbeat loop for
		// its own record — a bounded ticker refreshes its member
		// capacity from the same REAL native counters.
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
	if err := srv.ListenAndServe(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
}

// nodeAgentPtr holds the running swarm agent so the native plane's
// RemoteLossLookup can reach the controller's loss aggregation (V17 §5).
var nodeAgentPtr atomic.Pointer[swarm.Agent]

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
	want := []byte("Bearer " + tok)
	return func(r *http.Request) bool {
		// V49-C2 (2026-12-27): constant-time comparison — the previous
		// plain == on the header gave a remote timing oracle on the token
		// (noisy but real). crypto/subtle collapses the early-exit leak.
		got := []byte(r.Header.Get("Authorization"))
		if len(got) != len(want) {
			// still burn a comparison of equal length to keep the timing flat
			subtle.ConstantTimeCompare(got, got)
			return false
		}
		return subtle.ConstantTimeCompare(got, want) == 1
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
// V33 Phase 4 → AUD-35: the agent-internal capacityTracker feeds the
// heartbeat capacity fields (the agent's REAL measured-throughput EWMA).
// The V33 second consumer (PONG steering) was REMOVED with the steering
// policy itself; the tracker stays inside the agent wiring.
func newConsentedAgent(state, masterAPI, advertise string, geo map[string]string, tunnel swarm.TunnelTransport, onTunnelSnapshot func()) (*swarm.Agent, error) {
	store := consent.NewStore(state)
	id, err := swarm.LoadIdentity(state)
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	// P0-A: the consent record's fleet binding is enforced on every
	// applied snapshot (a verified document from a foreign network is
	// refused); the enrollment gate itself checks the same record.
	consentRec, err := store.Load()
	if err != nil {
		return nil, fmt.Errorf("consent: %w", err)
	}
	if consentRec == nil {
		return nil, fmt.Errorf("consent: no explicit ToS acceptance on record")
	}
	execClient := executor.NewClient(os.Getenv("STS_EXECUTOR_SOCKET"))
	// REAL measured throughput (EWMA over the native plane's cumulative
	// byte counters) populates the heartbeat capacity fields.
	capacityStats := newCapacityTracker(func() (int64, int64) {
		if srv := nativeSrvPtr.Load(); srv != nil {
			return srv.ThroughputTotals()
		}
		return 0, 0
	})
	routeApply, routeMode := buildRouteApplier()
	if routeMode == routeApplyExec {
		log.Printf("route agent: applier=executor (root-owned typed routelink op)")
	} else if routeMode == routeApplyDirect {
		log.Printf("route agent: applier=direct netlink (LAB)")
	} else {
		log.Printf("route agent: no route applier configured (route directives will be refused; set STS_EXECUTOR_SOCKET or the LAB STS_ROUTE_DIRECT=1)")
	}
	routeAnnouncer := strings.TrimSpace(os.Getenv("STS_ROUTE_ANNOUNCER"))
	if routeAnnouncer != "" {
		log.Printf("route agent: fabric announcer %s (lease metadata only; never payload)", routeAnnouncer)
	}
	// V64 Workstream C: the C-3' steer applier (executor typed op; the
	// worker's own local serving address + per-host backend).
	steerApply, steerMode := buildSteerApplier()
	steerReconcile := buildSteerReconciler()
	switch steerMode {
	case "executor":
		log.Printf("c3 steer agent: applier=executor (root-owned typed steerlink op)")
		if steerReconcile != nil {
			log.Printf("c3 steer agent: startup reconciliation wired (steerreconcile op; stale marked rules are swept at every restart)")
		}
	case "no-local-ip":
		// buildSteerApplier already logged the WARNING
	default:
		log.Printf("c3 steer agent: no steer applier configured (steering directives will be refused; set STS_EXECUTOR_SOCKET)")
	}
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:  masterAPI,
		Role:       "node",
		Endpoint:   advertise,
		Version:    daemonVersion,
		StateDir:   state,
		HTTPClient: nodeHTTPClient(),
		// V15 zero-relay data plane: the route-lease appliance wiring.
		RouteApply:     routeApply,
		RouteAnnouncer: routeAnnouncer,
		OnRouteEvent: func(kind string, fields map[string]any) {
			log.Printf("route: %s %v", kind, fields)
		},
		// V64 Workstream C: the C-3' steering appliance wiring.
		// V66 P0-06: SteerReconcile sweeps MARKED rules that back no live
		// lease at every daemon restart (crash-window leftovers).
		SteerApply:     steerApply,
		SteerReconcile: steerReconcile,
		OnSteerEvent: func(kind string, fields map[string]any) {
			log.Printf("c3steer: %s %v", kind, fields)
		},
		// F17: last-resort verified locator recovery through Guest
		// Discovery (optional; empty = pure no-CF operation).
		GuestBootstrap: csvEnv("STS_GUEST_BOOTSTRAP"),
		// V61 native WireGuard overlay: the agent advertises the overlay
		// public key + STUN self-observation with every enrollment and
		// heartbeat, PREFERS the encrypted tunnel for members with a live
		// session (instant decision, public-path fallback) and reconciles
		// the authorized peer set after every applied controller-signed
		// snapshot.
		TunnelTransport:  tunnel,
		OnTunnelSnapshot: onTunnelSnapshot,
		// F29: honest selfHealth needs the REAL native readiness signal;
		// F22: restart directives need a graceful restart path (self-
		// SIGTERM — systemd Restart=always brings the unit back; an
		// intentional systemctl stop remains respected by systemd).
		NativeHealthy: nativeReadyHook,
		SelfRestart:   selfRestart,
		// REAL measured throughput (EWMA over the native
		// plane's cumulative byte counters) populates the heartbeat
		// capacity fields (audit finding: previously never populated).
		NativeStats: capacityStats.rates,
		// V70 P0.4: the per-direction LINK CAPACITY ESTIMATE (peak
		// follower) rides the heartbeat next to the load EWMA — the
		// controller can then weigh nodes by HEADROOM (estimate − load)
		// instead of the utilization inversion.
		NativeLinkCapacity: capacityStats.estimates,
		// V68 Phase 1: the REAL measurement-session count (the registry
		// every lane touches) rides the heartbeat's "msess" attestation —
		// replacing the V67 loss-accounting derivation.
		NativeMeasurementSessions: func() int {
			if srv := nativeSrvPtr.Load(); srv != nil {
				return srv.MeasurementSessionsActive()
			}
			return 0
		},
		// V70 P0.4: direction-split payload-session counts under the
		// "msess2" attestation (own identity-key signature, wire-compatible).
		NativeMeasurementSessionsDL: func() int {
			if srv := nativeSrvPtr.Load(); srv != nil {
				return srv.MeasurementSessionsActiveDL()
			}
			return 0
		},
		NativeMeasurementSessionsUL: func() int {
			if srv := nativeSrvPtr.Load(); srv != nil {
				return srv.MeasurementSessionsActiveUL()
			}
			return 0
		},
		// V17 §5: bounded per-session loss accounting snapshots ride the
		// SIGNED heartbeat as digest-covered metadata (controller
		// aggregation; PLOSS holders query it — metadata only, never
		// payload).
		NativeLossSummaries: func() []swarm.LossSessionReport {
			if srv := nativeSrvPtr.Load(); srv != nil {
				reps := srv.LossSummaries(16)
				out := make([]swarm.LossSessionReport, 0, len(reps))
				for _, r := range reps {
					out = append(out, swarm.LossSessionReport{
						UUID: r.UUID, IP: r.IP, Count: r.Count,
						Dupes: r.Dupes, MaxSeq: r.MaxSeq, Armed: r.Armed, Last: r.Last,
					})
				}
				// F07: bounded merge — existing sessions are ALWAYS
				// updated; only new upload-only entries respect the 16 cap.
				return swarm.MergeUploadBytesIntoReports(out, srv.UploadSummaries(), 16)
			}
			return nil
		},
		// V27 continuation (F04/C1): the LIVE per-UUID summary the
		// signed P2P peer-loss round answers with (loss counts +
		// upload/download byte registries; metadata only, never
		// payload). The native server pointer is stored before any
		// request can arrive; nil-safe by construction.
		NativeSessionSummary: func(uuid string) swarm.SessionSummary {
			if srv := nativeSrvPtr.Load(); srv != nil {
				s := srv.SessionSummary(uuid)
				return swarm.SessionSummary{
					UUID: s.UUID, Count: s.Count, Dupes: s.Dupes, MaxSeq: s.MaxSeq,
					UploadBytes: s.UploadBytes, DownloadBytes: s.DownloadBytes,
				}
			}
			return swarm.SessionSummary{UUID: uuid}
		},
		EnrollEvery:      durEnv("STS_ENROLL_INTERVAL", 30*time.Second),
		GossipEvery:      durEnv("STS_GOSSIP_INTERVAL", 60*time.Second),
		HeartbeatEvery:   durEnv("STS_HEARTBEAT_INTERVAL", 30*time.Second),
		NodeName:         geo["NodeName"],
		NodeAddress:      geo["NodeAddress"],
		NodeCity:         geo["NodeCity"],
		NodeProvince:     geo["NodeProvince"],
		NodeCountry:      geo["NodeCountry"],
		Region:           geo["Region"],
		TrustPub:         trustAnchor(),
		RequireConsent:   func() error { return store.Check(string(id.NodeID()), "") },
		NetworkIDConsent: consentRec.NetworkID,
		OnRevoked: func(reason string) {
			// P0-C (ToS §8): a verified revocation disables local
			// privileged task acceptance immediately.
			log.Printf("revocation observed: %s — disabling local privileged task acceptance", reason)
			if c := execClient; c != nil && c.SocketPath() != "" {
				if err := c.DisableRequest(reason); err != nil {
					log.Printf("executor disable failed (operator must clear acceptance manually): %v", err)
				}
			}
		},
		OnDirective: func(d swarm.MaintenanceDirective) error {
			// AUD-32 (V34 §6.1): the listener transition is part of the
			// durable application — a FAILED transition refuses the whole
			// directive (no ack advance, drain state kept, the controller
			// re-delivers). This keeps acknowledgment, durable status,
			// readiness and listeners CONSISTENT even when a rebind fails
			// (e.g. a port still busy): the controller sees the op pending
			// instead of a false "applied".
			log.Printf("maintenance directive applying: op=%d action=%s note=%q", d.OpID, d.Action, d.Note)
			// V33 Phase 4 (fail-fast, operator addendum 2026-12-19 §4.4):
			// translate the DURABLE drain/resume state into the measurement
			// LISTENER. A draining node must refuse new connections with a
			// CLOSED PORT (RST / connection-refused) — never accept-then-idle
			// (B6: a blackholed port kills client tests) — while in-flight
			// sessions keep draining on their own connections. A resumed node
			// rebinds only when the bind succeeds; a bind failure REFUSES the
			// directive (port stays closed, fail-closed, no partial port set).
			switch d.Action {
			case swarm.ActionDrain:
				if srv := nativeSrvPtr.Load(); srv != nil {
					srv.Suspend("maintenance-drain")
					log.Printf("fail-fast: measurement listeners CLOSED (drain) — new connections refused (RST), in-flight sessions drain")
				}
				return nil
			case swarm.ActionResume:
				if srv := nativeSrvPtr.Load(); srv != nil {
					if err := srv.Resume(); err != nil {
						log.Printf("fail-fast: resume rebind FAILED — directive refused, port stays closed, drain state kept: %v", err)
						return fmt.Errorf("resume rebind failed (port stays closed, fail-closed): %w", err)
					}
					log.Printf("fail-fast: measurement listeners REBOUND (resume) — port open again")
				}
				return nil
			}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}
	return agent, nil
}

// resolveConsentNetworkID returns the canonical NetworkID a consent record
// on this host must be bound to. The controller derives its own (it IS the
// network authority); a node requires the explicit --network-id value the
// installer obtained from the VERIFIED signed discovery document (fail
// closed: consent is never bound to a guessed network).
func resolveConsentNetworkID(role, state, explicit string) (string, error) {
	if role == "controller" {
		if state == "" {
			state = defaultStateDir("controller")
		}
		signer, err := swarm.LoadOrCreateSigningKey(filepath.Join(state, "controller_signer.json"))
		if err != nil {
			return "", fmt.Errorf("controller signer: %w", err)
		}
		pub := signer.Public().(ed25519.PublicKey)
		return "net-" + swarm.ShortFingerprintHex(pub), nil
	}
	explicit = strings.TrimSpace(explicit)
	if !strings.HasPrefix(explicit, "net-") || len(explicit) > 34 {
		return "", fmt.Errorf("--network-id required for the %s role: the canonical NetworkID from the verified signed discovery document (e.g. net-ab12cd34)", role)
	}
	return explicit, nil
}

// acceptTermsAndExit records the durable explicit consent (bound to this
// node's canonical identity AND the single canonical NetworkID) and exits
// 0. This is the installer's same-invocation acceptance path; there is no
// separate admin-authorization step under tos-2026-12-10.
func acceptTermsAndExit(state, role, networkIDArg string) {
	id, err := swarm.LoadIdentity(state)
	if err != nil {
		log.Fatalf("accept-terms: identity: %v", err)
	}
	netID, err := resolveConsentNetworkID(role, state, networkIDArg)
	if err != nil {
		log.Fatalf("accept-terms: %v", err)
	}
	store := consent.NewStore(state)
	if err := store.Accept(swarm.ToSVersion, string(id.NodeID()), netID, time.Now()); err != nil {
		log.Fatalf("accept-terms: %v", err)
	}
	printConsentSummary(store, "accept-terms")
	if role == "controller" {
		materializeAdminSignerAndExit(netID)
	}
	os.Exit(0)
}

// migrateConsentAndExit persists the OPERATOR-APPROVED tos-2026-12-10
// acceptance for an EXISTING host (VPS-0/VPS-1) against its existing durable
// identity, without any prompt and without regenerating anything. The
// provenance is honest: the approval SOURCE and EFFECTIVE date come from the
// operator decision; AcceptedAt is the real write time. On the controller
// host this also materializes the administration signer in the root-owned
// executor state and prints its public half for the installer to pin.
func migrateConsentAndExit(state, role, networkIDArg, source, effective string) {
	if source == "" {
		log.Fatalf("migrate-consent: --approval-source required (the operator decision id, e.g. SSC-DEC-2026-12-10)")
	}
	eff, err := time.Parse("2006-01-02", strings.TrimSpace(effective))
	if err != nil {
		log.Fatalf("migrate-consent: --approval-effective must be YYYY-MM-DD (the decision's effective date, NOT the write time)")
	}
	id, err := swarm.LoadIdentity(state)
	if err != nil {
		log.Fatalf("migrate-consent: identity: %v (existing hosts must keep their durable identity)", err)
	}
	netID, err := resolveConsentNetworkID(role, state, networkIDArg)
	if err != nil {
		log.Fatalf("migrate-consent: %v", err)
	}
	store := consent.NewStore(state)
	if err := store.AcceptOperatorApproved(swarm.ToSVersion, string(id.NodeID()), netID, source, eff, time.Now()); err != nil {
		log.Fatalf("migrate-consent: %v", err)
	}
	printConsentSummary(store, "migrate-consent")
	if role == "controller" {
		materializeAdminSignerAndExit(netID)
	}
	os.Exit(0)
}

// materializeAdminSignerAndExit creates (once) the ROOT-OWNED administration
// signer inside the controller executor state dir and prints the values the
// installer pins into the executor anchor. Run as ROOT during the
// operator-controlled install/migration path only.
func materializeAdminSignerAndExit(netID string) {
	execState := executorStateDir("controller")
	if err := os.MkdirAll(execState, 0o700); err != nil {
		log.Fatalf("executor state: %v", err)
	}
	priv, err := swarm.LoadOrCreateSigningKey(filepath.Join(execState, executorSignerFile))
	if err != nil {
		log.Fatalf("admin signer: %v", err)
	}
	pub := priv.Public().(ed25519.PublicKey)
	log.Printf("MIGRATE_ADMIN_PUB=%s", hex.EncodeToString(pub))
	log.Printf("MIGRATE_NETWORK_ID=%s", netID)
}

// printConsentSummary prints the durable record for the installer to parse.
func printConsentSummary(store *consent.Store, who string) {
	rec, _ := store.Load()
	if rec == nil {
		return
	}
	log.Printf("consent recorded (%s): version=%s node=%s network=%s source=%s effective=%d accepted_at=%d dedicated_host=%v",
		who, rec.Version, rec.NodeID, rec.NetworkID, rec.ApprovalSource, rec.ApprovalEffectiveAt, rec.AcceptedAt, rec.DedicatedHost)
}

// defaultExecutorSocket returns the canonical executor socket path per role.
func defaultExecutorSocket(role string) string {
	if v := os.Getenv("STS_EXECUTOR_SOCKET"); v != "" {
		return v
	}
	if role == "controller" {
		return "/run/speedtestserver-executor/executor.sock"
	}
	return "/run/speedtestserver-executor-node/executor.sock"
}

// executorStateDir returns the root-owned executor state dir per role
// (STS_EXEC_STATE override for prefixed lab layouts; production uses the
// deterministic default).
func executorStateDir(role string) string {
	if v := os.Getenv("STS_EXEC_STATE"); v != "" {
		return v
	}
	if role == "controller" {
		return "/var/lib/speedtestserver-executor"
	}
	return "/var/lib/speedtestserver-node-executor"
}

const executorSignerFile = "admin_signer.json"

// executorPingAndExit probes the local privileged executor (installer
// verification; honest exit code).
func executorPingAndExit(socket string) {
	c := executor.NewClient(socket)
	resp, err := c.Ping()
	if err != nil {
		log.Printf("EXECUTOR_OK=0 (%v)", err)
		os.Exit(1)
	}
	disabled := 0
	if resp.Disabled {
		disabled = 1
	}
	log.Printf("EXECUTOR_OK=%d anchor=%d disabled=%d role=%s node=%s network=%s version=%s",
		boolToInt(resp.OK), boolToInt(resp.Anchor), disabled, resp.Role, resp.NodeID, resp.NetworkID, resp.Version)
	if !resp.OK || resp.Disabled {
		os.Exit(1)
	}
	os.Exit(0)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// runExecutorAndExit runs the root-owned privileged executor service (its
// own systemd unit). It never starts the daemon planes.
func runExecutorAndExit(execState, nodeState, socket, group string) {
	if execState == "" {
		role := firstNonEmpty(os.Getenv("STS_ROLE"), "node")
		execState = executorStateDir(role)
	}
	if socket == "" {
		socket = defaultExecutorSocket(firstNonEmpty(os.Getenv("STS_ROLE"), "node"))
	}
	srv, err := executor.New(executor.Config{
		StateDir:    execState,
		NodeState:   nodeState,
		SocketPath:  socket,
		SocketGroup: group,
		Version:     daemonVersion,
	})
	if err != nil {
		log.Fatalf("executor: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-sigs; cancel() }()
	log.Printf("executor %s starting: socket=%s state=%s node_state=%s", daemonVersion, socket, execState, nodeState)
	if err := srv.ListenAndServe(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
	os.Exit(0)
}

func shortPub(pubHex string) string {
	if len(pubHex) > 12 {
		return pubHex[:12] + "…"
	}
	return pubHex
}

// statusAndExit prints the durable status surface (used by installers and
// operators): role/env, identity, consent state, agent state, registry
// size. Prints STATUS_JSON=<single line JSON> for automation.
func statusAndExit(stateDir string) {
	id, idErr := swarm.LoadIdentity(stateDir)
	consentRec, consentErr := consent.NewStore(stateDir).Load()
	type stJSON struct {
		Version          string `json:"version"`
		Role             string `json:"role"`
		NodeID           string `json:"node_id,omitempty"`
		IdentityOK       bool   `json:"identity_ok"`
		Consent          string `json:"consent"` // ok | missing | stale | error
		ConsentVersion   string `json:"consent_version,omitempty"`
		ConsentNetwork   string `json:"consent_network,omitempty"`
		ConsentSource    string `json:"consent_source,omitempty"`
		AdminAuthorized  bool   `json:"admin_authorized,omitempty"` // LEGACY field kept as false for old -status parsers (P0 removed the concept)
		AgentState       string `json:"agent_state,omitempty"`
		AgentError       string `json:"agent_error,omitempty"`
		Draining         bool   `json:"draining,omitempty"` // F22: durable drain state
		OpHigh           int64  `json:"maintenance_op_high,omitempty"`
		Registry         int    `json:"registry_members"`
		ExecutorOK       bool   `json:"executor_ok,omitempty"`
		ExecutorAnchor   bool   `json:"executor_anchor,omitempty"`
		ExecutorDisabled bool   `json:"executor_disabled,omitempty"`
		ExecutorRole     string `json:"executor_role,omitempty"`
		// V61: durable overlay identity (the PUBLIC key only; the private
		// half never leaves the 0600 state file). The tunnel IP is the
		// controller-signed self record in the durable registry cache.
		WireguardPub string `json:"wireguard_pub,omitempty"`
		WireguardIP  string `json:"wireguard_ip,omitempty"`
	}
	out := stJSON{Version: daemonVersion, Role: firstNonEmpty(envOr("STS_ROLE", "SPEEDTESTSERVER_ROLE", "node"), "node")}
	if idErr == nil && id != nil {
		out.NodeID = string(id.NodeID())
		out.IdentityOK = true
	}
	// V61: overlay identity display (public key only — the private half is
	// never read into any status surface).
	if wgk, err := wgtunnel.LoadOrCreateKeys(stateDir); err == nil {
		out.WireguardPub = wgk.PubBase64()
		if id != nil && idErr == nil {
			if reg, rerr := swarm.LoadRegistry(stateDir); rerr == nil {
				if m, ok := reg.Get(id.NodeID()); ok && m.WgIP != "" {
					out.WireguardIP = m.WgIP
				}
			}
		}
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
		out.ConsentNetwork = consentRec.NetworkID
		out.ConsentSource = consentRec.ApprovalSource
	}
	// P0-C: probe the local privileged executor (honest; absent = false)
	if c := executor.NewClient(defaultExecutorSocket(firstNonEmpty(out.Role, "node"))); c != nil {
		if resp, err := c.Ping(); err == nil && resp.OK {
			out.ExecutorOK = true
			out.ExecutorAnchor = resp.Anchor
			out.ExecutorDisabled = resp.Disabled
			out.ExecutorRole = resp.Role
		}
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
	// P0-C (ToS §8): a LOCAL leave disables local privileged task
	// acceptance IMMEDIATELY, offline included. The root-owned marker can
	// only be cleared by the operator (root), never by the daemon.
	if sock := defaultExecutorSocket(firstNonEmpty(envOr("STS_ROLE", "SPEEDTESTSERVER_ROLE", "node"), "node")); sock != "" {
		if c := executor.NewClient(sock); c != nil {
			if err := c.DisableRequest("local leave"); err != nil {
				log.Printf("leave: executor disable failed: %v (operator must disable acceptance manually)", err)
			} else {
				log.Printf("leave: local privileged task acceptance disabled (root-owned marker)")
			}
		}
	}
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

// int64Env reads a non-negative integer env override (V27 continuation:
// STS_DISTRIBUTION_GUARD_MIN_BYTES; 0/absent/invalid = the default).
func int64Env(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
		log.Printf("CONFIG note: %s=%q is not a positive integer; using default %d", key, v, def)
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

// isDefaultAddresses reports whether the OoklaServer.addresses value is
// exactly the official default wildcard set ("0.0.0.0, ::" in any order
// and spacing). Anything else is unsupported and fails closed (V20).
func isDefaultAddresses(v string) bool {
	seen := map[string]bool{}
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			seen[strings.ToLower(p)] = true
		}
	}
	return len(seen) == 2 && seen["0.0.0.0"] && seen["::"]
}

// endpointHost extracts the host (no port, no path) from an endpoint URL.
func endpointHost(ep string) string {
	u := strings.TrimPrefix(strings.TrimPrefix(ep, "https://"), "http://")
	if i := strings.IndexAny(u, "/?#"); i >= 0 {
		u = u[:i]
	}
	if h, _, err := net.SplitHostPort(u); err == nil {
		return h
	}
	return u
}

// hostCoveredByCert reports whether host is covered by the certificate
// hosts (exact or single-label wildcard — the same semantics as the HTTP
// Host validation).
func hostCoveredByCert(host string, certHosts []string) bool {
	host = strings.ToLower(host)
	for _, a := range certHosts {
		aa := strings.ToLower(a)
		if aa == host {
			return true
		}
		if strings.HasPrefix(aa, "*.") && strings.HasSuffix(host, aa[1:]) && len(host) > len(aa[1:]) {
			return true
		}
	}
	return false
}

// buildTLS assembles the TLS intent from properties (official binary
// parity semantics — see the comment in the previous revision; unchanged
// except minimumTLSProtocol, V19 Part 5.5).
func buildTLS(props *configfile.Properties, allowedDomains []string) (*tls.Config, []string, string, bool, time.Time) {
	certFile := propsRaw(props, "openSSL.server.certificateFile")
	keyFile := propsRaw(props, "openSSL.server.privateKeyFile")
	useLE := strings.TrimSpace(propsRaw(props, "OoklaServer.ssl.useLetsEncrypt"))
	customPair := certFile != "" || keyFile != ""
	// openSSL.server.minimumTLSProtocol (official key; V19 5.5) — see
	// minTLSVersion for the exact semantics.
	minTLS := minTLSVersion(propsRaw(props, "openSSL.server.minimumTLSProtocol"))
	tlsMin := func() uint16 { return minTLS }

	var tlsConf *tls.Config
	var certHosts []string
	var certPrimaryHost string
	var customPairLoaded bool
	var certNotAfter time.Time

	selfSignedFallback := func(reason string) {
		// V21 differential (F6/F6b, 2026-12-15): the official fallback cert is
		// X509v1 / sha1WithRSA / serial 1 / C=US,O=OoklaServer,CN=localhost /
		// 2-year validity / no SAN — NOT a CN=<allowedDomain> v3 cert.
		log.Printf("TLS: generating self-signed certificate (%s) — official binary fallback parity; NOT publicly trusted", reason)
		der, key, err := officialFallbackCert()
		if err != nil {
			log.Fatalf("self-signed certificate generation failed: %v", err)
		}
		cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
		tlsConf = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tlsMin(),
			// V21 differential (F7/TLS-06, 2026-12-15): the official does NOT
			// negotiate ALPN at all (no ALPN extension in its ServerHello; an
			// h2-only client still completes the handshake and falls back to
			// HTTP/1.1). Setting NextProtos would both advertise ALPN and make
			// Go abort h2-only handshakes (no_application_protocol) — both
			// client-visible divergences.
			CipherSuites: officialCipherPreference(),
		}
		certHosts = nil
		certPrimaryHost = "localhost"
	}

	switch {
	case certFile != "" && keyFile != "":
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Printf("Failed to initialize TLS context: %v", err)
			selfSignedFallback(fmt.Sprintf("custom pair %s+%s failed to load", certFile, keyFile))
		} else {
			customPairLoaded = true
			tlsConf = &tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tlsMin(),
				// V21 differential (F7/TLS-06): no ALPN on the custom-pair lane
				// either (official parity: no ALPN extension, no h2 abort).
				CipherSuites: officialCipherPreference(),
			}
			if leaf, err := x509.ParseCertificate(cert.Certificate[0]); err == nil {
				for _, dn := range leaf.DNSNames {
					certHosts = append(certHosts, dn)
				}
				for _, ip := range leaf.IPAddresses {
					certHosts = append(certHosts, ip.String())
				}
				certPrimaryHost = leaf.Subject.CommonName
				certNotAfter = leaf.NotAfter
				// V20 5.3: loud expiry diagnostics (the official daemon keeps
				// serving a loaded-but-expired chain; the installer preflight is
				// the fail-closed gate).
				if time.Now().After(leaf.NotAfter) {
					log.Printf("TLS WARNING: certificate '%s' EXPIRED at %s — clients will reject it (renew the pair)", certFile, leaf.NotAfter.UTC().Format(time.RFC3339))
				} else if time.Until(leaf.NotAfter) < 7*24*time.Hour {
					log.Printf("TLS WARNING: certificate '%s' expires in less than 7 days (%s)", certFile, leaf.NotAfter.UTC().Format(time.RFC3339))
				}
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
	return tlsConf, certHosts, certPrimaryHost, customPairLoaded, certNotAfter
}

// officialCipherPreference matches the observed official TLS cipher
// selection (V21 differential TLS-07, 2026-12-15: with a client offering
// both, the official picks TLS_AES_256_GCM_SHA384; the pre-V21 Go default
// picked AES_128_GCM first). TLS 1.3 suites first (256-GCM leading), then
// the ECDHE-RSA 1.2 set.
func officialCipherPreference() []uint16 {
	return []uint16{
		tls.TLS_AES_256_GCM_SHA384,
		tls.TLS_CHACHA20_POLY1305_SHA256,
		tls.TLS_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
	}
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

// propsIntAny reads the FIRST key that has a non-empty value (official key
// first). V19 Part 5.5: the official OoklaServer.properties uses
// OoklaServer.http.maxHeadersSize; the project's earlier key was
// OoklaServer.maxHeadersSize. Both are accepted (official wins) so the
// installer, the deployment template and the Go runtime agree.
func propsIntAny(p *configfile.Properties, keys ...string) int64 {
	for _, k := range keys {
		if v := propsInt(p, k); v != 0 {
			return v
		}
	}
	return 0
}

func propsRaw(p *configfile.Properties, key string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(p.Raw[key])
}

var daemonVersion = "1.6.0-beta.10"

// minTLSVersion maps openSSL.server.minimumTLSProtocol (official key) to the
// daemon's TLS floor (V19 Part 5.5). 1.2 is the official default and this
// daemon's historical hard-coded minimum. 1.3 is honored. 1.1/1.0 are REFUSED
// with a loud log (insecure minimums are never silently accepted; Go's
// crypto/tls also gates them behind explicit opt-ins) — the effective floor
// stays TLS 1.2. Unrecognized values fall back to 1.2 with a log.
func minTLSVersion(value string) uint16 {
	v := strings.TrimSpace(value)
	switch v {
	case "":
		return tls.VersionTLS12 // absent: official default (unchanged behavior)
	case "1.3":
		return tls.VersionTLS13
	case "1.2":
		return tls.VersionTLS12
	case "1.1", "1.0":
		log.Printf("TLS: openSSL.server.minimumTLSProtocol=%s is REFUSED (insecure; effective minimum stays TLS 1.2)", v)
		return tls.VersionTLS12
	default:
		log.Printf("TLS: unrecognized openSSL.server.minimumTLSProtocol value %q — using the default TLS 1.2", v)
		return tls.VersionTLS12
	}
}
