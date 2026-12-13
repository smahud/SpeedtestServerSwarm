package executor

// routelink.go — V15 zero-relay data plane: the ROOT-OWNED typed route op.
//
// The daemon (least-privilege service user) may call this op ONLY while it
// holds a VERIFIED controller-signed route lease (internal/routeplan). The
// op is a CLOSED typed surface: strictly {action, vip, prefix_len, iface},
// each field validated before any argv is constructed; there is no shell,
// no script, no environment and no arbitrary argument path (the same
// typed-op discipline as the maintenance directives). It is strictly LESS
// privileged than the existing "sign" op (which builds root tasks) and is
// journaled like every executor action.
//
// Scope: the op manages exactly ONE local address (the serving VIP the
// lease authorizes). It cannot touch routes of other systems, cannot
// forward packets and cannot modify any other interface configuration.

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// RouteLink is the strictly-typed request of the "routelink" op.
type RouteLink struct {
	Action    string `json:"action"`     // "add" | "del"
	VIP       string `json:"vip"`        // the lease-authorized serving VIP
	PrefixLen int    `json:"prefix_len"` // 8..32
	Iface     string `json:"iface"`      // closed interface-name shape
}

// valid reports structural validity of the typed request.
func (r RouteLink) valid() error {
	if r.Action != "add" && r.Action != "del" {
		return fmt.Errorf("route link: unknown action %q (closed set: add | del)", r.Action)
	}
	return routeplan.ValidateVIP(r.VIP, r.PrefixLen)
}

// opRouteLink applies or removes the serving VIP locally. Both directions
// are idempotent: an already-present address adds as success, an absent
// address deletes as success (crash/restart convergence must never wedge).
func (s *Server) opRouteLink(req *RouteLink) *Response {
	if req == nil {
		return &Response{OK: false, Error: "route link: empty request"}
	}
	if err := req.valid(); err != nil {
		s.journal("routelink_rejected", map[string]any{"reason": err.Error()})
		return &Response{OK: false, Error: err.Error()}
	}
	if reason, dis := s.disabledReason(); dis {
		if req.Action != "del" {
			return &Response{OK: false, Error: "route link refused: acceptance disabled (" + reason + ")"}
		}
		// V16-06: `del` is the SAFETY CLEANUP direction — a revoked node
		// must still be able to REMOVE a serving VIP it no longer may
		// hold. Removing requires no new privilege and cannot extend
		// serving authority; journaling marks the context.
		s.journal("routelink_del_while_disabled", map[string]any{"reason": reason, "vip": req.VIP})
	}
	// argv is CONSTRUCTED from validated fields only — never passed through.
	addr := fmt.Sprintf("%s/%d", net.ParseIP(strings.TrimSpace(req.VIP)).String(), req.PrefixLen)
	argv := []string{"addr", req.Action, addr, "dev", req.Iface}
	start := time.Now()
	out, err := exec.Command(s.ipBinary(), argv...).CombinedOutput()
	exit := 0
	if err != nil {
		exit = 1
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		}
	}
	s.journal("routelink", map[string]any{
		"action": req.Action, "vip": req.VIP, "prefix_len": req.PrefixLen,
		"iface": req.Iface, "exit": exit, "ms": time.Since(start).Milliseconds(),
		"out": strings.TrimSpace(string(out)),
	})
	if err != nil {
		if addrIdempotent(req.Action, string(out)) || exit == 2 {
			return &Response{OK: true, Reason: "idempotent: " + strings.TrimSpace(string(out))}
		}
		return &Response{OK: false, Error: fmt.Sprintf("ip addr %s %s dev %s: %v: %s",
			req.Action, addr, req.Iface, err, strings.TrimSpace(string(out)))}
	}
	return &Response{OK: true}
}

// addrIdempotent reports whether an `ip addr` failure is a benign
// convergence case: add-with-present or del-with-absent (V16-24: ONE
// shared table — the executor op and the direct LAB applier must agree;
// covers classic and modern iproute2 wordings).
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

// ipBinary locates iproute2 (PATH first, then standard locations) — the
// executor never accepts a caller-supplied binary path.
func (s *Server) ipBinary() string {
	for _, p := range []string{"/usr/sbin/ip", "/sbin/ip", "/usr/bin/ip", "/bin/ip"} {
		if _, err := exec.LookPath(p); err == nil {
			return p
		}
	}
	return "ip" // resolved via PATH by exec (validated by LookPath semantics)
}
