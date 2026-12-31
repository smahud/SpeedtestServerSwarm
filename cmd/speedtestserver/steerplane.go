package main

// steerplane.go — V64 Workstream C: daemon-side C-3′ wiring.
//
// Controller side (role=controller): STS_C3_ENABLED=1 turns on the
// TARGET-BOUND steering-lease scheduler plus the target-identity keeper
// (internal/control/steerscheduler.go). The target is configured by its
// OFFICIAL HOSTNAME — never an IP literal: the keeper resolves it live
// (multi-vantage DNS + full-verification TLS probe) and the workers
// receive leases bound to the audited identity revision. Configuration is
// validated at startup — malformed config fails closed with exit 78.
//
// Node side (role=node): the steer applier wires the agent's steering
// state machine to the root-owned executor's typed "steerlink" op (the
// P0 security model — the least-privilege daemon never performs
// privileged netfilter operations itself). The DNAT destination is the
// daemon's OWN local serving address (STS_C3_LOCAL_IP, default
// auto-detected primary IPv4) and the backend is per-host (STS_C3_BACKEND
// = iptables | nft; the VPS-2 LXC class is nft-only).

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// steerSchedulerConfigFromEnv resolves the controller-side C-3′ scheduler
// policy. The TARGET IS A HOSTNAME (Part 5.4 V64: the target is identified
// by its official identity, resolved dynamically — an IP literal is
// refused, the exact anti-pattern the reference addendum bans).
//
// V65-4.3/4.5A/4.6:
//   - STS_C3_SERVER_ID is REQUIRED (an official target without its Ookla
//     Server ID is unaudited and fails closed);
//   - STS_C3_TRANSPORT has NO DEFAULT (the V64 silent fou-ipip default is
//     REMOVED — tunnel transports are research-only non-production paths
//     and an explicit operator choice is required to arm any of them);
//   - STS_C3_WORKERS is an OPTIONAL operator override (the default is
//     dynamic registry eligibility — no manual per-node lists).
//
// V66 P0-05 (production transport enforcement): EVERY C-3′ transport is
// RESEARCH-ONLY today — the ingress side remains a transit for steered
// packets, which the zero-relay final form does not accept, and tunnel
// transports additionally violate the production posture outright. A
// WARNING is not enough: production runtimes now REFUSE to start the
// scheduler without the explicit research acknowledgment
// STS_C3_RESEARCH=1 (CONFIG_INVALID, exit 78). The lab (tests/v53) and
// other controlled research harnesses set it deliberately; a production
// .env that carries STS_C3_* without the acknowledgment fails closed.
func steerSchedulerConfigFromEnv() (workers []string, transport, iface, hostname, serverID, targetNodeID string, localPort int, ttl int64, enabled bool, err error) {
	if strings.TrimSpace(os.Getenv("STS_C3_ENABLED")) != "1" {
		return nil, "", "", "", "", "", 0, 0, false, nil
	}
	if strings.TrimSpace(os.Getenv("STS_C3_RESEARCH")) != "1" {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_ENABLED=1 requires STS_C3_RESEARCH=1: every C-3' transport (fou-ipip | vxlan | direct) is a RESEARCH-ONLY mechanism (the ingress remains a transit for steered packets — not the zero-relay production form). Production runtimes refuse this configuration outright; set STS_C3_RESEARCH=1 only in the authorized research/lab posture")
	}
	hostname = strings.ToLower(strings.TrimSpace(os.Getenv("STS_C3_TARGET_HOSTNAME")))
	if hostname == "" {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_ENABLED=1 requires STS_C3_TARGET_HOSTNAME (the official registered FQDN of the target F-Node; never an IP literal)")
	}
	if net.ParseIP(hostname) != nil {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_TARGET_HOSTNAME must be the registered FQDN (got the IP literal %q — dynamic DNS-bound identity is the whole point)", hostname)
	}
	serverID = strings.TrimSpace(os.Getenv("STS_C3_SERVER_ID"))
	if serverID == "" {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_ENABLED=1 requires STS_C3_SERVER_ID (the official Ookla Server ID of the target; an unaudited target is never served)")
	}
	targetNodeID = strings.TrimSpace(os.Getenv("STS_C3_TARGET_NODE_ID"))
	transport = strings.TrimSpace(os.Getenv("STS_C3_TRANSPORT"))
	if transport == "" {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_ENABLED=1 requires STS_C3_TRANSPORT (fou-ipip | vxlan | direct — explicit operator choice; the V64 silent fou-ipip default was removed: tunnel transports are research-only non-production paths, never a default)")
	}
	if !routeplan.ValidSteerTransport(transport) {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_TRANSPORT must be fou-ipip | vxlan | direct (got %q)", transport)
	}
	if transport != routeplan.TransportDirect {
		log.Printf("WARNING: C-3' transport %q is a RESEARCH-ONLY non-production path (V65-4.3: the target ingress remains a transit for steered packets; the zero-relay final form requires a native client-side mechanism that is not yet proven)", transport)
	}
	iface = strings.TrimSpace(os.Getenv("STS_C3_IFACE"))
	if iface == "" {
		return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_ENABLED=1 requires STS_C3_IFACE (the worker-side steering interface for transport %q — no silent default)", transport)
	}
	localPort = 8080
	if v := strings.TrimSpace(os.Getenv("STS_C3_LOCAL_PORT")); v != "" {
		n, perr := strconv.Atoi(v)
		if perr != nil || n < 1 || n > 65535 {
			return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_LOCAL_PORT must be 1..65535 (got %q)", v)
		}
		localPort = n
	}
	ttl = routeplan.FreshLeaseTTL
	if v := strings.TrimSpace(os.Getenv("STS_C3_TTL_SEC")); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 60 || n > 86400 {
			return nil, "", "", "", "", "", 0, 0, false, fmt.Errorf("STS_C3_TTL_SEC must be 60..86400 seconds (got %q)", v)
		}
		ttl = n
	}
	for _, w := range strings.Split(os.Getenv("STS_C3_WORKERS"), ",") {
		if w = strings.TrimSpace(w); w != "" {
			workers = append(workers, w)
		}
	}
	// STS_C3_WORKERS unset/empty = the V65 default: DYNAMIC registry
	// eligibility (healthy + reachable + worker-capable + not the target);
	// an explicit list RESTRICTS serving authority to the listed NodeIDs.
	return workers, transport, iface, hostname, serverID, targetNodeID, localPort, ttl, true, nil
}

// buildSteerReconciler wires the daemon's restart reconciliation (V66
// P0-06) to the root-owned executor's typed "steerreconcile" op: at every
// daemon start, every MARKED C-3′ rule that backs no LIVE (re-verified
// durable) lease is deleted — crash-window leftovers never outlive the
// durable state, and FOREIGN unmarked rules are never touched. nil = no
// privileged path (nothing to reconcile; the honest research posture).
func buildSteerReconciler() func(live []routeplan.SteeringLease) error {
	sock := strings.TrimSpace(os.Getenv("STS_EXECUTOR_SOCKET"))
	if sock == "" {
		return nil
	}
	localIP, err := steerLocalServingIP()
	if err != nil {
		log.Printf("WARNING: C-3' steer reconciliation not wired: %v (stale marked rules, if any, stay)", err)
		return nil
	}
	backend := strings.TrimSpace(os.Getenv("STS_C3_BACKEND"))
	if backend == "" {
		backend = executor.SteerBackendIPTables
	}
	cli := executor.NewClient(sock)
	return func(live []routeplan.SteeringLease) error {
		keep := make([]executor.SteerLive, 0, len(live))
		for _, l := range live {
			keep = append(keep, executor.SteerLive{
				VIP: l.VIP, Iface: l.Iface, LocalIP: localIP, LocalPort: l.LocalPort,
			})
		}
		resp, err := cli.SteerReconcile(&executor.SteerReconcile{Backend: backend, Live: keep})
		if err != nil {
			return err
		}
		if !resp.OK {
			return fmt.Errorf("executor steerreconcile: %s", resp.Error)
		}
		if resp.Removed > 0 {
			log.Printf("c3 steer agent: startup reconciliation removed %d stale marked rule(s)", resp.Removed)
		}
		return nil
	}
}

// steerLocalServingIP resolves the DNAT destination: the operator-pinned
// STS_C3_LOCAL_IP, or the daemon's auto-detected primary IPv4 (the
// address its own serving sockets answer on).
func steerLocalServingIP() (string, error) {
	if v := strings.TrimSpace(os.Getenv("STS_C3_LOCAL_IP")); v != "" {
		ip := net.ParseIP(v)
		if ip == nil || ip.To4() == nil {
			return "", fmt.Errorf("STS_C3_LOCAL_IP is not an IPv4 address: %q", v)
		}
		return ip.To4().String(), nil
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	var fallback string
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagLoopback != 0 || ifc.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
				return n.IP.String(), nil
			}
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() == nil && fallback == "" {
				// keep the first non-loopback v6 as a last report only
				_ = n
			}
		}
	}
	return "", fmt.Errorf("no non-loopback IPv4 serving address found (set STS_C3_LOCAL_IP explicitly)")
}

// buildSteerApplier returns the worker's C-3′ applier wired to the
// root-owned executor typed "steerlink" op.
func buildSteerApplier() (func(lease routeplan.SteeringLease, on bool, env *routeplan.LeaseEnvelope) error, string) {
	sock := strings.TrimSpace(os.Getenv("STS_EXECUTOR_SOCKET"))
	if sock == "" {
		return nil, "none"
	}
	localIP, err := steerLocalServingIP()
	if err != nil {
		log.Printf("WARNING: C-3' steer applier not wired: %v (steering directives will be refused)", err)
		return nil, "no-local-ip"
	}
	backend := strings.TrimSpace(os.Getenv("STS_C3_BACKEND"))
	if backend == "" {
		backend = executor.SteerBackendIPTables
	}
	cli := executor.NewClient(sock)
	return func(lease routeplan.SteeringLease, on bool, env *routeplan.LeaseEnvelope) error {
		action := "del"
		if on {
			action = "add"
		}
		req := &executor.SteerLink{
			Action:    action,
			VIP:       lease.VIP,
			Iface:     lease.Iface,
			LocalIP:   localIP,
			LocalPort: lease.LocalPort,
			Backend:   backend,
		}
		var rawLease []byte
		if on && env != nil {
			b, err := json.Marshal(env)
			if err != nil {
				return fmt.Errorf("executor steerlink: lease marshal: %w", err)
			}
			rawLease = b
		}
		resp, err := cli.SteerApplyLease(req, rawLease)
		if err != nil {
			return err
		}
		if !resp.OK {
			return fmt.Errorf("executor steerlink: %s", resp.Error)
		}
		return nil
	}, "executor"
}
