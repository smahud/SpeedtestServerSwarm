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
	"context"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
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
)

func main() {
	var (
		propsPath = flag.String("config", "OoklaServer.properties", "OoklaServer.properties path (single port source; default 5060,8080; 8080 mandatory)")
		ports     = flag.String("ports", "", "comma-separated TCP+UDP ports override (rare; still requires 8080)")
		role      = flag.String("role", "node", "role: node | master | node+guest")
		version   = flag.String("version", "", "override daemon version string")
	)
	flag.Parse()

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
	var tlsConf *tls.Config
	var certHosts []string
	var certPrimaryHost string
	certFile := propsRaw(props, "openSSL.server.certificateFile")
	keyFile := propsRaw(props, "openSSL.server.privateKeyFile")
	if certFile != "" && keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Fatalf("load TLS cert: %v", err)
		}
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
		log.Printf("TLS enabled: cert=%s SAN=%v CN=%s (NetGauge-in-TLS + HTTPS on all ports)", certFile, certHosts, certPrimaryHost)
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
	// role=master exposes enroll/members/manifest/challenge/health under
	// /swarm/v1/*; nodes expose read-only health.
	ctrl := control.NewAPIServer(nil, nil, "tos-2026-11-27")
	ctrlMux := ctrl.Mux(nil)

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
var daemonVersion = "1.1.1"
