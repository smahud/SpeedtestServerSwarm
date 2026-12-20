// cand_native is the V35 differential-campaign candidate harness: the
// production native data-plane engine (internal/native — the same engine
// cmd/speedtestserver wires) served standalone on one loopback port for
// side-by-side differential testing against the pinned OoklaServer
// reference binary. It is a LAB INSTRUMENT, not a product entrypoint,
// and is never run by CI (the reference binary is not in this repo).
//
// Usage: cand_native -port 38080 [-bind 127.0.0.1]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/smahud/SpeedtestServerSwarm/internal/native"
)

func main() {
	port := flag.Int("port", 38080, "TCP port to serve")
	bind := flag.String("bind", "127.0.0.1", "bind host")
	flag.Parse()

	cfg := native.Config{Ports: []int{*port}, BindHost: *bind}
	s, err := native.NewServer(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cand_native: %v\n", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(os.Stderr, "cand_native serving on %s:%d (native engine, version %s)\n", *bind, *port, cfg.Version)
	if err := s.ListenAndServe(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "cand_native: %v\n", err)
		os.Exit(1)
	}
}
