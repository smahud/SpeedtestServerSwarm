// Command speedtestserver is the single native binary for all roles
// (master / node / node+guest). It runs the OoklaServer-compatible native
// data plane plus the swarm agent; role selection is pure configuration.
//
// PORT SOURCE (binding operator decision, inherited from the old repo):
// OoklaServer.properties is the ONLY port source. Default list: 5060,8080.
// Port 8080 is mandatory for every service need of the project; startup
// fails closed without it. The -ports flag remains as an override for tests
// but ALSO enforces the 8080 mandatory rule.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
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
	"syscall"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/configfile"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func main() {
	var (
		propsPath = flag.String("config", "OoklaServer.properties", "OoklaServer.properties path (single port source; default 5060,8080; 8080 mandatory)")
		ports     = flag.String("ports", "", "comma-separated TCP+UDP ports override (rare; still requires 8080)")
		role      = flag.String("role", "node", "role: node | master | node+guest")
		version   = flag.String("version", "", "override daemon version string")
		stateDir  = flag.String("state", "/var/lib/speedtestserver", "durable state dir (identity, membership snapshot)")
		leave     = flag.Bool("leave", false, "best-effort leave announcement to the controller, then exit (used by uninstall)")
	)
	flag.Parse()

	if *leave {
		// Local stop always wins; the announcement is best-effort only and
		// never blocks teardown (prompt §2A revocability).
		leaveAndExit(*stateDir)
	}

	var portList []int
	var props *configfile.Properties
	if *ports != "" {
		for _, p := range strings.Split(*ports, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 1 || n > 65535 {
				log.Fatalf("bad port %q", p)
			}
			portList = append(portList, n)
		}
		if !hasPort(portList, configfile.MandatoryPort) {
			log.Fatalf("port 8080 is mandatory (got %v)", portList)
		}
	} else {
		p, err := configfile.Load(*propsPath)
		if err != nil {
			log.Fatalf("config %s: %v", *propsPath, err)
		}
		props = p
		// data plane binds tcpPorts (=udpPorts); HTTP parity rides the same ports.
		portList = props.TCPPorts
		log.Printf("ports from %s: tcp=%v udp=%v http=%v", *propsPath, props.TCPPorts, props.UDPPorts, props.HTTPPorts)
	}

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

	// TLS (openSSL.server.* parity): cert+key files enable TLS-wrapped
	// NetGauge + HTTPS on every configured port via the multiplexer.
	//
	// Official binary semantics (empirically verified against
	// OoklaServer-linux-x86_64 2.11.5.2 in this repo's lab):
	//   1. certificateFile+privateKeyFile valid   -> used, chain loaded
	//      ("Successfully loaded certificate chain with %u intermediate
	//      certificate(s)"), LetsEncrypt path inactive.
	//   2. cert/key file missing or pair invalid   -> error is logged,
	//      then a SELF-SIGNED certificate is generated as fallback
	//      ("Generating self-signed certificate"); the server keeps
	//      serving TLS (does NOT exit).
	//   3. only one of the pair configured         -> same as 2 (missing
	//      file: "Cannot open certificate file" + fallback).
	//   4. useLetsEncrypt=true (default, commented out) and no custom
	//      pair -> tries the internal LE issuer ("%s/le/generate",
	//      host password/token) then falls back to self-signed.
	//   5. useLetsEncrypt=false and no custom pair -> TLS context is NOT
	//      initialized at all ("Can't accept TLS connection; TLS context
	//      is not initialized"): port stays plaintext NetGauge/HTTP.
	// The smahud reference deviates by design (fail-closed, §9.3): one
	// half of the pair is fatal there. This daemon follows the OFFICIAL
	// binary (fallback keeps 8080 alive for the hosted tester).
	var tlsConf *tls.Config
	var certHosts []string
	var certPrimaryHost string
	certFile := propsRaw(props, "openSSL.server.certificateFile")
	keyFile := propsRaw(props, "openSSL.server.privateKeyFile")
	useLE := strings.TrimSpace(propsRaw(props, "OoklaServer.ssl.useLetsEncrypt"))
	customPair := certFile != "" || keyFile != ""

	// selfSignedFallback mirrors the official TLSCertificateGenerator:
	// ephemeral in-memory cert, CN from the first allowed domain (default
	// "localhost"), announced loudly in the log just like the binary.
	selfSignedFallback := func(reason string) {
		host := "localhost"
		if len(allowedDomains) > 0 && allowedDomains[0] != "" {
			host = allowedDomains[0]
		}
		log.Printf("TLS: generating self-signed certificate (%s) — official binary fallback parity; NOT publicly trusted", reason)
		cert, key, err := selfSignedCert(host)
		if err != nil {
			// official binary exits only when even self-signed fails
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
			// official parity: log the failure, keep serving (self-signed)
			log.Printf("Failed to initialize TLS context: %v", err)
			selfSignedFallback(fmt.Sprintf("custom pair %s+%s failed to load", certFile, keyFile))
		} else {
			tlsConf = &tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tls.VersionTLS12, // daemon parity: minimumTLSProtocol default 1.2
				// ALPN parity: the daemon surface is HTTP/1.1 + NetGauge only
				// (reference TLSSocket has no ALPN callback; official Poco
				// binary serves none). Advertising h2 without an HTTP/2
				// implementation makes real h2-preferring clients (the hosted
				// tester / browsers) negotiate h2 then fail on the preface —
				// so advertise ONLY http/1.1.
				NextProtos: []string{"http/1.1"},
			}
			// Host-check parity: certificate SAN entries are the accepted Host
			// list; the certificate CN is the 307 redirect target host.
			if leaf, err := x509.ParseCertificate(cert.Certificate[0]); err == nil {
				for _, dn := range leaf.DNSNames {
					certHosts = append(certHosts, dn)
				}
				for _, ip := range leaf.IPAddresses {
					certHosts = append(certHosts, ip.String())
				}
				certPrimaryHost = leaf.Subject.CommonName
			}
			n := len(cert.Certificate) - 1 // fullchain.pem: leaf + intermediates
			log.Printf("Initializing TLS context with provided certificate '%s'", certFile)
			log.Printf("Successfully loaded certificate chain with %d intermediate certificate(s)", n)
			log.Printf("TLS context initialized using user-defined certificate (NetGauge-in-TLS + HTTPS on all ports)")
		}
	case customPair:
		// one half of the pair configured: official binary logs the missing
		// file error and falls back to self-signed (stays up).
		missing := "openSSL.server.privateKeyFile"
		if certFile == "" {
			missing = "openSSL.server.certificateFile"
		}
		log.Printf("Certificate and/or private key file not found for TLS: %s is unset — incomplete custom pair", missing)
		selfSignedFallback(fmt.Sprintf("incomplete custom pair (%s unset)", missing))
	case useLE == "false":
		// useLetsEncrypt=false + no custom pair: official binary leaves the
		// TLS context uninitialized — plaintext only, no fallback cert.
		log.Printf("TLS: useLetsEncrypt=false without a custom pair — TLS disabled (official parity: \"Can't accept TLS connection; TLS context is not initialized\")")
	default:
		// no TLS intent expressed (default, commented-out useLetsEncrypt):
		// official binary tries the internal LE issuer, then self-signed.
		log.Printf("TLS: no custom pair and useLetsEncrypt not disabled — generating self-signed certificate (official default parity; internal LE issuer unavailable in this daemon)")
		selfSignedFallback("no custom pair configured")
	}

	if len(certHosts) == 0 {
		// no certificate: properties allowedDomains stand in as the host list
		certHosts = allowedDomains
	}
	// DIRECT EDGE lane (worker handoff): SPEEDTESTSERVER_EDGE_URL env or
	// OoklaServer.edgeHandoffUrl property; empty keeps the node standalone.
	edgeURL := os.Getenv("SPEEDTESTSERVER_EDGE_URL")
	if edgeURL == "" {
		edgeURL = propsRaw(props, "OoklaServer.edgeHandoffUrl")
	}
	if edgeURL != "" {
		log.Printf("edge handoff: %s (GET /download + POST /upload -> 307)", edgeURL)
	}

	// control-plane namespace (management isolated from speedtest paths):
	// role=master exposes enroll/members/manifest/challenge under
	// /swarm/v1/*; nodes expose read-only health. AUTH IS FAIL-CLOSED:
	// with no operator auth configured, /swarm/v1 enrollment, member and
	// manifest routes answer 401 — never anonymous (S01 fix).
	// ToS version pin (S08): the consent gate compares against this string;
	// TERMS_OF_SERVICE.md content digest is recorded in the validation doc.
	// Durable master registry: membership + role grants survive restart
	// (S03/S07 at the production wiring level; lab default state dir).
	ctrlState := os.Getenv("SPEEDTESTSERVER_STATE_DIR")
	if ctrlState == "" {
		ctrlState = *stateDir
	}
	if err := os.MkdirAll(ctrlState, 0o700); err != nil {
		log.Printf("control state dir %s unavailable: %v (registry NOT durable)", ctrlState, err)
	}
	ctrl := control.NewAPIServerState(nil, nil, swarm.ToSVersion, ctrlState)
	authFn := func(r *http.Request) bool {
		tok := os.Getenv("SPEEDTESTSERVER_CONTROL_TOKEN")
		h := r.Header.Get("Authorization")
		if tok != "" && h == "Bearer "+tok {
			return true
		}
		// TOFU enrollment pass: only the first node bootstrap may enroll
		// with a shared enrollment credential when no per-node auth exists.
		return tok != "" && r.Header.Get("X-Enrollment-Credential") == tok
	}
	if os.Getenv("SPEEDTESTSERVER_CONTROL_TOKEN") == "" {
		// no operator token configured: control routes stay closed
		authFn = nil
	}
	ctrlMux := ctrl.Mux(authFn, *role)

	// legacy assets (official http_legacy_fallback images, byte-exact):
	// SPEEDTESTSERVER_LEGACY_ASSETS env or OoklaServer.legacyAssetsDir
	legacyAssets := os.Getenv("SPEEDTESTSERVER_LEGACY_ASSETS")
	if legacyAssets == "" {
		legacyAssets = propsRaw(props, "OoklaServer.legacyAssetsDir")
	}
	if legacyAssets != "" {
		if st, err := os.Stat(filepath.Join(legacyAssets, "speedtest")); err == nil && st.IsDir() {
			log.Printf("legacy assets: %s (byte-exact random*.jpg)", legacyAssets)
		} else {
			log.Printf("legacy assets dir invalid (pool fallback): %s", legacyAssets)
			legacyAssets = ""
		}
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
		ControlMux:            ctrlMux,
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

	// observability: JSONL event log (SPEEDTESTSERVER_METRICS env or default
	// /var/lib/speedtestserver/metrics.jsonl when writable; disabled otherwise)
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

	cfg := native.Config{
		Ports:       portList,
		HTTPHandler: handler,
		TLSCert:     tlsConf,
		IpTracking:  ipTrack,
		MetricsSink: sink,
	}
	if *version != "" {
		cfg.Version = *version
	}
	srv, err := native.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		cancel()
	}()

	// ---- swarm node agent (A02: real runtime loop, best-effort) ----
	// Only when a master is configured; the native data plane NEVER
	// depends on it. Nodes persist identity under the state dir and
	// re-join automatically after restart (no new NodeID, no re-consent).
	if masterAPI := os.Getenv("SPEEDTESTSERVER_MASTER_API"); masterAPI != "" && *role != "master" {
		agent, err := swarm.NewAgent(swarm.AgentConfig{
			MasterAPI:    masterAPI,
			ControlToken: os.Getenv("SPEEDTESTSERVER_CONTROL_TOKEN"),
			Role:         *role,
			Endpoint:     os.Getenv("SPEEDTESTSERVER_ADVERTISE_ENDPOINT"),
			Version:      daemonVersion,
			StateDir:     *stateDir,
		})
		if err != nil {
			log.Printf("swarm agent disabled: %v", err)
		} else {
			log.Printf("swarm agent: node=%s state=%s master=%s", agent.NodeID(), agent.State(), masterAPI)
			go agent.Run(ctx)
		}
	} else if *role == "master" {
		log.Printf("swarm: role=master (control API on /swarm/v1/*, auth fail-closed)")
	} else {
		log.Printf("swarm agent: standalone (no SPEEDTESTSERVER_MASTER_API configured)")
	}

	log.Printf("speedtestserver %s starting: role=%s ports=%v", daemonVersion, *role, portList)
	if err := srv.ListenAndServe(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
	// grace
	time.Sleep(50 * time.Millisecond)
}

func hasPort(list []int, want int) bool {
	for _, p := range list {
		if p == want {
			return true
		}
	}
	return false
}

// leaveAndExit performs the best-effort authenticated LEAVE announcement
// to the controller (if configured and reachable) and exits. It never
// blocks local teardown: any failure still exits 0 after stopping local
// management (prompt §2A: owner revocability, offline leave works).
func leaveAndExit(stateDir string) {
	// controller locator from env (operator-provided bootstrap)
	master := os.Getenv("SPEEDTESTSERVER_MASTER_API")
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
	if tok := os.Getenv("SPEEDTESTSERVER_CONTROL_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("leave: controller unreachable (%v) — local-only leave", err)
		os.Exit(0) // offline leave still succeeds locally
	}
	defer resp.Body.Close()
	log.Printf("leave: controller answered %s", resp.Status)
	os.Exit(0)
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
		Subject:     pkix.Name{CommonName: host},
		DNSNames:    []string{host},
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

var _ = fmt.Sprintf
var daemonVersion = "1.2.0"
