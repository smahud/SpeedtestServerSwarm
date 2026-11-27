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
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/configfile"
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
		props, err := configfile.Load(*propsPath)
		if err != nil {
			log.Fatalf("config %s: %v", *propsPath, err)
		}
		// data plane binds tcpPorts (=udpPorts); HTTP parity rides the same ports.
		portList = props.TCPPorts
		log.Printf("ports from %s: tcp=%v udp=%v http=%v", *propsPath, props.TCPPorts, props.UDPPorts, props.HTTPPorts)
	}

	cfg := native.Config{
		Ports:       portList,
		HTTPHandler: httpapi.ServeConn(httpapi.New(nil, portList, nil)),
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

var _ = fmt.Sprintf
var daemonVersion = "0.1.0"
