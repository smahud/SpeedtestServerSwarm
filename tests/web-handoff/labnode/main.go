// Command labnode is one "physical node" of the web-handoff lab. LAB ONLY: it
// is not part of the product and is never released.
//
// It runs the repository's own native server and web lane and adds the pieces
// the design in docs/architecture/web-handoff-307.md still has to bring into
// the product:
//
//   - dispatch lane: on the registered hostname the node offers HTTP/2 and
//     answers GET /download and POST /upload with 307 to a payload node;
//   - payload lane: every node serves /download and /upload itself over
//     HTTP/1.1 on its own hostname, with its own certificate;
//   - metadata: the endpoint tells the payload nodes which session UUID they
//     may serve and reads their upload byte counters for UPLOAD_STATS.
//
// No payload ever crosses a second node. The metadata channel here is plain
// HTTP on a lab network; the product must use the signed swarm channel.
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
)

func main() {
	bind := flag.String("bind", "", "address of this node")
	cert := flag.String("cert", "", "certificate for the node's public hostname")
	key := flag.String("key", "", "private key (one lab key for all certificates)")
	metrics := flag.String("metrics", "", "metrics JSONL file")
	meta := flag.String("meta", ":18080", "metadata listener port (lab stand-in for the signed P2P channel)")

	host := flag.String("dispatch-host", "", "registered hostname: offer HTTP/2 here and hand payload over (empty = payload node only)")
	targets := flag.String("targets", "", "payload nodes, https://host:port=weight,...")
	payloadCert := flag.String("payload-cert", "", "certificate of this node's OWN payload hostname; it must not cover -dispatch-host, or browsers coalesce both lanes onto one connection")
	window := flag.Int("window", 16<<10, "HTTP/2 receive window per upload on the dispatch lane: the most a browser can send before it sees the 307")
	peers := flag.String("peers", "", "metadata endpoints of the other nodes, host:port,...")
	every := flag.Duration("peer-refresh", 50*time.Millisecond, "how often peer upload counters are read")
	flag.Parse()

	node := mustPair(*cert, *key)
	tc := &tls.Config{Certificates: []tls.Certificate{node}, MinVersion: tls.VersionTLS12}
	sink, err := native.NewJSONLSink(*metrics, 1<<30)
	if err != nil {
		log.Fatal(err)
	}
	uploads := native.NewUploadSessionRegistry(0)
	// V68: the same REAL measurement-session registry as the product
	// daemon (session-load evidence for the lab nodes).
	msessions := native.NewMeasurementSessions()
	swarm := newSwarmMeta(uploads, split(*peers), *every)
	go func() { log.Fatal(http.ListenAndServe(*bind+*meta, swarm.handler())) }()

	cfg := native.Config{
		Ports: []int{8080}, BindHost: *bind, TLSCert: tc, MetricsSink: sink, UploadSessions: uploads,
		MeasurementSessions: msessions,
		HTTPHandler: httpapi.New(&httpapi.Options{
			AllowedDomains: []string{"*"}, Ports: []int{8080},
			HasCustomCert: true, CertNotAfter: node.Leaf.NotAfter,
			UploadSessions: uploads, ControlMux: http.NewServeMux(),
			WebEvent:         sink.Event,
			DelegatedSession: swarm.delegated,
			SessionActivity:  msessions.TouchByKind,
		}),
	}
	if *host != "" {
		cfg.RemoteUploadLookup = swarm.peerUploads
		d := &dispatcher{targets: parseTargets(*targets), swarm: swarm, event: sink.Event}
		cfg.TLSNextProto = map[string]func(*tls.Conn){"h2": serveH2(d, *window)}
		// Two lanes on one port, told apart by SNI: HTTP/2 for the registered
		// hostname, plain HTTP/1.1 (no flow-control window) for the payload
		// hostname. Clients without ALPN, such as the CLI, see no difference.
		dispatch, payload := tc.Clone(), tc.Clone()
		dispatch.NextProtos = []string{"h2", "http/1.1"}
		if *payloadCert != "" {
			payload.Certificates = []tls.Certificate{mustPair(*payloadCert, *key)}
		}
		tc.GetConfigForClient = func(ch *tls.ClientHelloInfo) (*tls.Config, error) {
			if strings.EqualFold(ch.ServerName, *host) {
				return dispatch, nil
			}
			return payload, nil
		}
	}
	srv, err := native.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Printf("labnode %s dispatch=%q targets=%q window=%d peer-refresh=%v", *bind, *host, *targets, *window, *every)
	if err := srv.ListenAndServe(ctx); err != nil {
		log.Fatal(err)
	}
}

func mustPair(cert, key string) tls.Certificate {
	p, err := tls.LoadX509KeyPair(cert, key)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
