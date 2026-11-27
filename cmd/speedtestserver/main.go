// Command speedtestserver is the single native binary for all roles
// (master / node / node+guest). It runs the OoklaServer-compatible native
// data plane plus the swarm agent; role selection is pure configuration.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
)

func main() {
	var (
		ports   = flag.String("ports", "8080", "comma-separated TCP+UDP ports (8080 required for lab; 5060 for official hosting parity)")
		role    = flag.String("role", "node", "role: node | master | node+guest")
		version = flag.String("version", "", "override daemon version string")
	)
	flag.Parse()

	portList := []int{}
	for _, p := range strings.Split(*ports, ",") {
		var n int
		if _, err := fmt.Sscanf(strings.TrimSpace(p), "%d", &n); err != nil {
			log.Fatalf("bad port %q", p)
		}
		portList = append(portList, n)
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

var daemonVersion = "0.1.0"
