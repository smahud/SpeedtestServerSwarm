package executor

// steerlink.go — V64 Workstream C: the ROOT-OWNED typed C-3′ steering op.
//
// The V15 routelink op announces a shared VIP ON LOOPBACK — the form V61
// BANNED on real-fleet workers (the local-table hijack: a real target VIP
// on lo captures ALL worker→target traffic). The C-3′ real-fleet form is
// DNAT-TO-LOCAL: packets arriving on the steering interface addressed to
// the TARGET's public IP are rewritten to the worker daemon's local
// address; the daemon terminates the connection itself and conntrack's
// reverse translation egresses the replies with the target IP as source
// (direct-server-return). The op NEVER assigns an address and NEVER
// touches any interface configuration — it manages exactly one bounded
// pair of nat/PREROUTING rules (tcp + udp, the NetGauge + loss lanes).
//
// Security model (V50-S3 discipline, identical to routelink):
//   - "add" — the ONLY privilege-granting direction — requires the raw
//     controller-SIGNED SteeringLease envelope and re-verifies it HERE
//     against the root-owned pinned controller signer: signature,
//     network binding, WORKER binding, expiry, and an EXACT match of
//     {vip, iface, local_port} between lease and typed request;
//   - LocalIP must be an address ASSIGNED TO THIS HOST (a real serving
//     interface address, not loopback) — the op can never be turned into
//     an arbitrary redirector;
//   - "del" is the safety-cleanup direction: removing a DNAT grants no
//     privilege and stays available to a disabled/revoked node (V16-06
//     precedent), journaled as such;
//   - every invocation is journaled with the validated field summary.
//
// Backends (closed set, operator-selected per host):
//   - iptables — the VPS-0-class path (check-then-add; "Bad rule" on
//     delete is the benign absent case);
//   - nft — the VPS-2 LXC path (V61: the LXC nat table is nft-only;
//     rules carry a `sts-c3 <vip>` comment and deletes are
//     handle-exact, never spec-blind).

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// steerExecTimeout bounds every backend invocation.
const steerExecTimeout = 15 * time.Second

// SteerLink is the strictly-typed request of the "steerlink" op.
type SteerLink struct {
	Action    string `json:"action"`     // "add" | "del"
	VIP       string `json:"vip"`        // the TARGET's public IPv4 (DNAT match)
	Iface     string `json:"iface"`      // the steering interface (lease-matched)
	LocalIP   string `json:"local_ip"`   // worker-local daemon address (must be local)
	LocalPort int    `json:"local_port"` // daemon measurement port (lease-matched)
	Backend   string `json:"backend"`    // "iptables" | "nft"
}

// steerBackends is the closed backend set.
const (
	SteerBackendIPTables = "iptables"
	SteerBackendNft      = "nft"
)

// steerCommentPrefix is the nft rule marker (comment "sts-c3 <vip>").
const steerCommentPrefix = "sts-c3"

func (r SteerLink) valid() error {
	if r.Action != "add" && r.Action != "del" {
		return fmt.Errorf("steer link: unknown action %q (closed set: add | del)", r.Action)
	}
	if err := routeplan.ValidateVIP(r.VIP, 32); err != nil {
		return fmt.Errorf("steer link (target vip): %w", err)
	}
	if ip := net.ParseIP(strings.TrimSpace(r.VIP)); ip != nil && ip.To4().IsPrivate() {
		return fmt.Errorf("steer link: target vip %q is private", r.VIP)
	}
	if err := routeplan.ValidateIface(r.Iface); err != nil {
		return fmt.Errorf("steer link: %w", err)
	}
	lip := net.ParseIP(strings.TrimSpace(r.LocalIP))
	if lip == nil || lip.To4() == nil {
		return fmt.Errorf("steer link: local ip %q is not an IPv4 address", r.LocalIP)
	}
	if lip.To4().IsLoopback() || lip.To4().IsMulticast() || lip.To4().IsLinkLocalUnicast() || lip.To4().IsUnspecified() {
		return fmt.Errorf("steer link: local ip %q must be a real serving interface address", r.LocalIP)
	}
	if r.LocalPort < 1 || r.LocalPort > 65535 {
		return fmt.Errorf("steer link: local port %d out of bounds", r.LocalPort)
	}
	if r.Backend != SteerBackendIPTables && r.Backend != SteerBackendNft {
		return fmt.Errorf("steer link: unknown backend %q (closed set: iptables | nft)", r.Backend)
	}
	return nil
}

// opSteerLink applies or removes the C-3′ DNAT-to-local steering rules.
// rawLease is the raw controller-SIGNED routeplan LeaseEnvelope (carrying
// a SteeringLease payload) from the socket request.
func (s *Server) opSteerLink(req *SteerLink, rawLease json.RawMessage) *Response {
	if req == nil {
		return &Response{OK: false, Error: "steer link: empty request"}
	}
	if err := req.valid(); err != nil {
		s.journal("steerlink_rejected", map[string]any{"reason": err.Error()})
		return &Response{OK: false, Error: err.Error()}
	}
	if reason, dis := s.disabledReason(); dis {
		if req.Action != "del" {
			return &Response{OK: false, Error: "steer link refused: acceptance disabled (" + reason + ")"}
		}
		s.journal("steerlink_del_while_disabled", map[string]any{"reason": reason, "vip": req.VIP})
	}
	if req.Action == "add" {
		if err := s.verifySteeringLease(req, rawLease); err != nil {
			s.journal("steerlink_rejected", map[string]any{"reason": err.Error()})
			return &Response{OK: false, Error: err.Error()}
		}
		if !s.isLocalAddress(req.LocalIP) {
			s.journal("steerlink_rejected", map[string]any{
				"reason": "local ip not assigned on this host", "local_ip": req.LocalIP,
			})
			return &Response{OK: false, Error: fmt.Sprintf("steer link refused: %q is not an address of this host (fail closed)", req.LocalIP)}
		}
	}
	var err error
	switch req.Backend {
	case SteerBackendIPTables:
		err = s.steerIPTables(req)
	case SteerBackendNft:
		err = s.steerNft(req)
	}
	if err != nil {
		return &Response{OK: false, Error: err.Error()}
	}
	return &Response{OK: true}
}

// verifySteeringLease re-verifies the controller-signed steering lease
// against the executor's own root-owned pinned trust (V50-S3 pattern).
func (s *Server) verifySteeringLease(req *SteerLink, rawLease json.RawMessage) error {
	s.mu.Lock()
	anchor := s.anchor
	s.mu.Unlock()
	if anchor == nil || anchor.ControllerPub == "" {
		return fmt.Errorf("steer link add refused: no pinned controller signer (fail closed)")
	}
	if len(rawLease) == 0 {
		return fmt.Errorf("steer link add refused: controller-signed steering lease envelope required")
	}
	pub, err := hex.DecodeString(anchor.ControllerPub)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("steer link add refused: pinned controller signer invalid")
	}
	var env routeplan.LeaseEnvelope
	if err := json.Unmarshal(rawLease, &env); err != nil {
		return fmt.Errorf("steer lease: envelope parse: %v", err)
	}
	lease, err := routeplan.VerifySteering(ed25519.PublicKey(pub), env)
	if err != nil {
		return fmt.Errorf("steer lease: %v", err)
	}
	if err := lease.BoundTo(anchor.NetworkID, string(s.nodeID)); err != nil {
		return fmt.Errorf("steer lease: %v", err)
	}
	if lease.Expired(time.Now().Unix()) {
		return fmt.Errorf("steer lease: expired (expires_at %d)", lease.ExpiresAt)
	}
	if lease.VIP != req.VIP || lease.Iface != req.Iface || lease.LocalPort != req.LocalPort {
		return fmt.Errorf("steer link add refused: typed fields do not match the lease (lease vip=%s iface=%s port=%d; request vip=%s iface=%s port=%d)",
			lease.VIP, lease.Iface, lease.LocalPort, req.VIP, req.Iface, req.LocalPort)
	}
	return nil
}

// isLocalAddress reports whether ip is currently assigned on this host
// (the DNAT destination must be the daemon's own serving address).
func (s *Server) isLocalAddress(ip string) bool {
	want := net.ParseIP(strings.TrimSpace(ip))
	if want == nil {
		return false
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, ifc := range ifaces {
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ipnet *net.IPNet
			if n, ok := a.(*net.IPNet); ok {
				ipnet = n
			} else if ipa, ok := a.(*net.IPAddr); ok {
				ipnet = &net.IPNet{IP: ipa.IP}
			}
			if ipnet != nil && ipnet.IP.Equal(want) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// iptables backend

// iptablesRuleArgv builds the full argv for one iptables rule operation
// (op ∈ {"-A","-C","-D"}), every element derived from validated fields.
func iptablesRuleArgv(op, proto string, req *SteerLink) []string {
	to := net.ParseIP(strings.TrimSpace(req.LocalIP)).String() + ":" + strconv.Itoa(req.LocalPort)
	return []string{
		"-t", "nat", op, "PREROUTING",
		"-i", req.Iface,
		"-d", req.VIP,
		"-p", proto,
		"--dport", strconv.Itoa(req.LocalPort),
		"-j", "DNAT",
		"--to-destination", to,
	}
}

// steerIPTables manages the two PREROUTING DNAT rules (tcp + udp) with
// check-then-add semantics and absent-as-success deletes.
func (s *Server) steerIPTables(req *SteerLink) error {
	for _, proto := range []string{"tcp", "udp"} {
		start := time.Now()
		if req.Action == "add" {
			// check first: an identical rule present => idempotent success
			out, code, _ := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-C", proto, req)...))
			if code == 0 {
				s.journalSteer(req, proto, "iptables", "present", 0, time.Since(start).Milliseconds(), "")
				continue
			}
			if code != 1 {
				// anything but "rule absent" (exit 1) is a real failure
				// (permissions, missing table, …) — fail closed.
				return fmt.Errorf("iptables -C %s: exit %d: %s", req.VIP, code, strings.TrimSpace(out))
			}
			out, code, err := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-A", proto, req)...))
			s.journalSteer(req, proto, "iptables", req.Action, code, time.Since(start).Milliseconds(), out)
			if err != nil {
				return fmt.Errorf("iptables add (%s) %s: %s", proto, req.VIP, strings.TrimSpace(out))
			}
		} else {
			out, code, err := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-D", proto, req)...))
			benign := err != nil && steerDelIdempotent(code, out)
			s.journalSteer(req, proto, "iptables", req.Action, code, time.Since(start).Milliseconds(), out)
			if err != nil && !benign {
				return fmt.Errorf("iptables del (%s) %s: %s", proto, req.VIP, strings.TrimSpace(out))
			}
		}
	}
	return nil
}

// steerDelIdempotent reports the benign delete cases: rule absent
// ("Bad rule" — iptables exit 1) or exit 2 on locked/permissionless hosts
// where the daemon/test appliers run unprivileged (the iproute2
// convergence class; a REAL host failure surfaces as a different code).
func steerDelIdempotent(code int, out string) bool {
	low := strings.ToLower(out)
	return strings.Contains(low, "bad rule") ||
		strings.Contains(low, "does a matching rule exist") ||
		code == 2
}

// ---------------------------------------------------------------------------
// nft backend (VPS-2 LXC class: the nat table is nft-only)

// steerNft manages the marked `ip nat PREROUTING` rules. Adds are
// present-checked via a chain listing; deletes are handle-exact (parse
// the handles of rules carrying OUR marker, then delete each).
func (s *Server) steerNft(req *SteerLink) error {
	marker := fmt.Sprintf("%s %s", steerCommentPrefix, req.VIP)
	start := time.Now()
	for _, proto := range []string{"tcp", "udp"} {
		spec := fmt.Sprintf("iifname %q ip daddr %s %s dport %d dnat to %s",
			req.Iface, req.VIP, proto, req.LocalPort,
			net.ParseIP(strings.TrimSpace(req.LocalIP)).String()+":"+strconv.Itoa(req.LocalPort))
		if req.Action == "add" {
			present, err := s.nftRulePresent(marker, spec)
			if err != nil {
				return fmt.Errorf("nft list %s: %v", req.VIP, err)
			}
			if present {
				s.journalSteer(req, proto, "nft", "present", 0, time.Since(start).Milliseconds(), "")
				continue
			}
			argv := []string{nftBinary(), "add", "rule", "ip", "nat", "PREROUTING", spec,
				"comment", strconv.Quote(marker)}
			out, code, err := s.steerRun(argv)
			s.journalSteer(req, proto, "nft", req.Action, code, time.Since(start).Milliseconds(), out)
			if err != nil {
				return fmt.Errorf("nft add (%s) %s: %s", proto, req.VIP, strings.TrimSpace(out))
			}
		} else {
			handles, err := s.nftRuleHandles(marker)
			if err != nil {
				return fmt.Errorf("nft list %s: %v", req.VIP, err)
			}
			if len(handles) == 0 {
				// absent: idempotent success (nothing of ours to remove)
				s.journalSteer(req, proto, "nft", "absent", 0, time.Since(start).Milliseconds(), "")
				continue
			}
			for _, h := range handles {
				out, code, err := s.steerRun([]string{nftBinary(), "delete", "rule", "ip", "nat", "PREROUTING", "handle", strconv.FormatInt(h, 10)})
				s.journalSteer(req, proto, "nft", req.Action, code, time.Since(start).Milliseconds(), out)
				if err != nil {
					return fmt.Errorf("nft delete handle %d: %s", h, strings.TrimSpace(out))
				}
			}
		}
	}
	return nil
}

// nftRulePresent reports whether a rule carrying BOTH our marker comment
// and the exact spec exists in ip nat PREROUTING.
func (s *Server) nftRulePresent(marker, spec string) (bool, error) {
	out, _, err := s.steerRun([]string{nftBinary(), "-a", "list", "chain", "ip", "nat", "PREROUTING"})
	if err != nil {
		return false, err
	}
	return strings.Contains(out, marker) && strings.Contains(out, spec), nil
}

// nftRuleHandles extracts the rule handles carrying our marker comment.
func (s *Server) nftRuleHandles(marker string) ([]int64, error) {
	out, _, err := s.steerRun([]string{nftBinary(), "-a", "list", "chain", "ip", "nat", "PREROUTING"})
	if err != nil {
		return nil, err
	}
	var handles []int64
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, marker) {
			continue
		}
		i := strings.LastIndex(line, "handle")
		if i < 0 {
			continue
		}
		fields := strings.Fields(line[i:])
		if len(fields) >= 2 {
			if h, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				handles = append(handles, h)
			}
		}
	}
	return handles, nil
}

// journalSteer records one bounded backend action.
func (s *Server) journalSteer(req *SteerLink, proto, backend, phase string, code int, ms int64, out string) {
	s.journal("steerlink", map[string]any{
		"action": req.Action, "phase": phase, "proto": proto, "backend": backend,
		"vip": req.VIP, "iface": req.Iface, "local_ip": req.LocalIP,
		"local_port": req.LocalPort, "exit": code, "ms": ms,
		"out": strings.TrimSpace(out),
	})
}

// steerRun executes one backend command with a bounded context and
// returns (combined output, exit code, error).
func (s *Server) steerRun(argv []string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), steerExecTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		code = 1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
	}
	return string(out), code, err
}

// iptablesBinary / nftBinary locate the backend binaries (PATH first,
// then standard locations — the executor never accepts caller-supplied
// paths; package vars so tests can stub them without root privileges).
var (
	iptablesBinary = func() string {
		for _, p := range []string{"/usr/sbin/iptables", "/sbin/iptables", "/usr/bin/iptables", "/bin/iptables"} {
			if _, err := exec.LookPath(p); err == nil {
				return p
			}
		}
		return "iptables"
	}
	nftBinary = func() string {
		for _, p := range []string{"/usr/sbin/nft", "/sbin/nft", "/usr/bin/nft", "/bin/nft"} {
			if _, err := exec.LookPath(p); err == nil {
				return p
			}
		}
		return "nft"
	}
)
