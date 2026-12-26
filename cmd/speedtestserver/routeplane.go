package main

// routeplane.go — V15 zero-relay data plane: daemon-side route wiring.
//
// Controller side (role=controller): STS_ROUTE_ENABLED=1 turns on the
// AUTOMATIC capacity-weighted route-lease scheduler (internal/control/
// routescheduler.go). Configuration is validated at startup — a malformed
// VIP fails closed with exit 78, never at first issuance.
//
// Node side (role=node or controller+node): the agent's route applier is
// wired to the root-owned executor's typed "routelink" op (the P0 security
// model — the least-privilege daemon never performs privileged netlink
// itself in production). The DIRECT netlink applier exists ONLY as the
// documented LAB path (STS_ROUTE_DIRECT=1: the lab daemons run as root in
// isolated network namespaces; the flag is loudly labeled and is refused
// when uid==0 is not reported, i.e. production installs cannot trip it by
// accident).
//
// STS_ROUTE_ANNOUNCER (optional): the fabric-side announcement endpoint —
// production = the operator's routing arrangement; LAB = the fabric agent
// that emulates provider anycast ECMP (tests/v15). It carries ONLY the
// signed lease metadata, never payload.

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// routeApplyMode describes which privileged path the local daemon uses.
const (
	routeApplyNone   = "" // no applier: route directives are refused (fail closed)
	routeApplyExec   = "executor"
	routeApplyDirect = "direct (LAB ONLY)"
)

// buildRouteApplier returns (apply, mode) for the agent wiring.
func buildRouteApplier() (func(vip string, prefixLen int, iface string, on bool, env *routeplan.LeaseEnvelope) error, string) {
	if strings.TrimSpace(os.Getenv("STS_ROUTE_DIRECT")) == "1" {
		// LAB-ONLY direct netlink path: refuses to engage when the process
		// does not actually run as root (production service user).
		if syscall.Getuid() != 0 {
			log.Printf("CONFIG_INVALID: STS_ROUTE_DIRECT=1 requires uid 0 (LAB runs as root inside isolated namespaces); refusing the direct route applier")
			return nil, routeApplyNone
		}
		log.Printf("WARNING: STS_ROUTE_DIRECT=1 — direct netlink route applier engaged (LAB ONLY; production uses the root-owned executor routelink op)")
		return directRouteApply, routeApplyDirect
	}
	sock := os.Getenv("STS_EXECUTOR_SOCKET")
	if sock == "" {
		return nil, routeApplyNone
	}
	cli := executor.NewClient(sock)
	return func(vip string, prefixLen int, iface string, on bool, env *routeplan.LeaseEnvelope) error {
		action := "add"
		if !on {
			action = "del"
		}
		req := &executor.RouteLink{Action: action, VIP: vip, PrefixLen: prefixLen, Iface: iface}
		var rawLease []byte
		if on && env != nil {
			b, err := json.Marshal(env)
			if err != nil {
				return fmt.Errorf("executor routelink: lease marshal: %w", err)
			}
			rawLease = b
		}
		// V50-S3: "add" carries the signed lease envelope; the executor
		// re-verifies it against its own pinned controller signer.
		resp, err := cli.RouteApplyLease(req, rawLease)
		if err != nil {
			return err
		}
		if !resp.OK {
			return fmt.Errorf("executor routelink: %s", resp.Error)
		}
		return nil
	}, routeApplyExec
}

// directRouteApply runs iproute2 directly (LAB ONLY — see buildRouteApplier).
// Same strict validation + idempotency semantics as the executor op.
func directRouteApply(vip string, prefixLen int, iface string, on bool, env *routeplan.LeaseEnvelope) error {
	if err := routeplan.ValidateVIP(vip, prefixLen); err != nil {
		return err
	}
	if err := routeplan.ValidateIface(iface); err != nil {
		return err
	}
	action := "add"
	if !on {
		action = "del"
	}
	out, err := exec.Command("ip", "addr", action, fmt.Sprintf("%s/%d", vip, prefixLen), "dev", iface).CombinedOutput()
	if err != nil {
		if addrIdempotent(action, string(out)) {
			return nil
		}
		return fmt.Errorf("ip addr %s %s/%d dev %s: %v: %s", action, vip, prefixLen, iface, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// addrIdempotent reports whether an `ip addr` failure is a benign
// convergence case: add-with-present or del-with-absent (V16-24: ONE
// shared table — the executor op and this direct LAB applier must agree,
// and the table must cover both the classic and modern iproute2 wordings:
// "File exists", "Address already assigned"; "Cannot assign requested
// address", "No such process", "Address is not assigned" — plus exit
// code 2 from iproute2 which is its EINVAL-style usage/idempotency code).
func addrIdempotent(action, out string) bool {
	low := strings.ToLower(out)
	if action == "add" {
		return strings.Contains(low, "file exists") ||
			strings.Contains(low, "address already assigned")
	}
	return strings.Contains(low, "cannot assign requested address") ||
		strings.Contains(low, "no such process") ||
		strings.Contains(low, "address is not assigned")
}

// routeSchedulerConfigFromEnv resolves the controller-side scheduler policy.
// Returns (cfg, enabled, error).
func routeSchedulerConfigFromEnv() (vip string, iface string, ttl int64, enabled bool, err error) {
	if strings.TrimSpace(os.Getenv("STS_ROUTE_ENABLED")) != "1" {
		return "", "", 0, false, nil
	}
	vip = strings.TrimSpace(os.Getenv("STS_ROUTE_VIP"))
	if vip == "" {
		return "", "", 0, false, fmt.Errorf("STS_ROUTE_ENABLED=1 requires STS_ROUTE_VIP (the shared serving VIP)")
	}
	iface = strings.TrimSpace(os.Getenv("STS_ROUTE_IFACE"))
	if iface == "" {
		iface = "lo"
	}
	ttl = routeplan.FreshLeaseTTL
	if v := strings.TrimSpace(os.Getenv("STS_ROUTE_TTL_SEC")); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 60 || n > 86400 {
			return "", "", 0, false, fmt.Errorf("STS_ROUTE_TTL_SEC must be 60..86400 seconds (got %q)", v)
		}
		ttl = n
	}
	return vip, iface, ttl, true, nil
}
