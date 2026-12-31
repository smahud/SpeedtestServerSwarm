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
// V66 P0-06 (rule ownership): every rule carries the SAME `-m comment`
// marker the nft backend uses ("sts-c3 <vip>") — an untagged iptables rule
// could never be attributed to this executor, which is exactly what
// restart reconciliation needs to identify OUR stale rules while a
// FOREIGN rule in the same chain is untouchable.
func iptablesRuleArgv(op, proto string, req *SteerLink) []string {
	to := net.ParseIP(strings.TrimSpace(req.LocalIP)).String() + ":" + strconv.Itoa(req.LocalPort)
	return []string{
		"-t", "nat", op, "PREROUTING",
		"-i", req.Iface,
		"-d", req.VIP,
		"-p", proto,
		"--dport", strconv.Itoa(req.LocalPort),
		"-m", "comment", "--comment", steerCommentPrefix + " " + req.VIP,
		"-j", "DNAT",
		"--to-destination", to,
	}
}

// steerIPTables manages the two PREROUTING DNAT rules (tcp + udp) with
// check-then-add semantics and absent-as-success deletes.
//
// V65-4.7 transactionality: the add direction is ALL-OR-NOTHING — when
// the second protocol's rule fails, the FIRST protocol's freshly-added
// rule is rolled back (journaled) so a failed request leaves the kernel in
// its prior state; the delete direction verifies ABSENCE after the
// operation (an exit code alone never proves the rule is gone — the
// failed delete class is fail-visible, not benign-by-code).
func (s *Server) steerIPTables(req *SteerLink) error {
	applied := []string{}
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
				// V65-4.7: roll back every rule this request already added
				s.rollbackSteerIPTables(req, applied)
				return fmt.Errorf("iptables add (%s) %s: %s", proto, req.VIP, strings.TrimSpace(out))
			}
			applied = append(applied, proto)
		} else {
			out, code, err := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-D", proto, req)...))
			s.journalSteer(req, proto, "iptables", req.Action, code, time.Since(start).Milliseconds(), out)
			if err != nil {
				// absent is success; anything else must be VERIFIED: a delete
				// that reports failure while the rule is actually still
				// present is a real failure (fail-visible), never assumed
				// benign from the exit code alone.
				if !steerDelAbsent(code, out) {
					if s.steerIPTablesRulePresent(req, proto) {
						return fmt.Errorf("iptables del (%s) %s failed and the rule REMAINS: %s", proto, req.VIP, strings.TrimSpace(out))
					}
					s.journalSteer(req, proto, "iptables", "verified-absent", code, time.Since(start).Milliseconds(), out)
				}
			} else if s.steerIPTablesRulePresent(req, proto) {
				// exit 0 but the rule is somehow still there — verify, never
				// trust the exit code (state mismatch is fail-visible).
				return fmt.Errorf("iptables del (%s) %s reported success but the rule is still present", proto, req.VIP)
			}
		}
	}
	return nil
}

// rollbackSteerIPTables removes rules freshly added by THIS request
// (V65-4.7: partial application is repaired measurably — journaled,
// best-effort, and any rollback failure is surfaced in the journal).
func (s *Server) rollbackSteerIPTables(req *SteerLink, protos []string) {
	for _, proto := range protos {
		start := time.Now()
		out, code, err := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-D", proto, req)...))
		s.journalSteer(req, proto, "iptables", "rollback", code, time.Since(start).Milliseconds(), out)
		if err != nil && !steerDelAbsent(code, out) {
			s.journalSteer(req, proto, "iptables", "rollback-failed", code, time.Since(start).Milliseconds(), out)
		}
	}
}

// steerIPTablesRulePresent checks whether the DNAT rule for one protocol
// exists right now (the post-condition probe).
func (s *Server) steerIPTablesRulePresent(req *SteerLink, proto string) bool {
	_, code, _ := s.steerRun(append([]string{iptablesBinary()}, iptablesRuleArgv("-C", proto, req)...))
	return code == 0
}

// steerDelAbsent reports the clearly-benign "rule did not exist" delete
// outcomes (iptables "Bad rule" wording). Everything else — including the
// historical exit-2 class, which V65-4.7 demotes from blind-benign to
// VERIFY-BY-PROBE — is handled by the caller via a presence check (no exit
// code is success without observing the actual kernel state).
func steerDelAbsent(code int, out string) bool {
	low := strings.ToLower(out)
	return strings.Contains(low, "bad rule") ||
		strings.Contains(low, "does a matching rule exist")
}

// ---------------------------------------------------------------------------
// nft backend (VPS-2 LXC class: the nat table is nft-only)

// steerNft manages the marked `ip nat PREROUTING` rules. Adds are
// present-checked via a chain listing; deletes are handle-exact (parse
// the handles of rules carrying OUR marker, then delete each). V65-4.7:
// the add direction is ALL-OR-NOTHING — a second-lane failure rolls back
// the first lane's freshly-added rule (journaled, handle-exact).
func (s *Server) steerNft(req *SteerLink) error {
	marker := fmt.Sprintf("%s %s", steerCommentPrefix, req.VIP)
	start := time.Now()
	applied := []string{}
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
				// V65-4.7: roll back every rule this request already added
				s.rollbackSteerNft(req, marker, applied)
				return fmt.Errorf("nft add (%s) %s: %s", proto, req.VIP, strings.TrimSpace(out))
			}
			applied = append(applied, proto)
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

// rollbackSteerNft removes the rules freshly added by THIS request
// (V65-4.7: handle-exact, journaled, best-effort).
func (s *Server) rollbackSteerNft(req *SteerLink, marker string, protos []string) {
	if len(protos) == 0 {
		return
	}
	handles, err := s.nftRuleHandles(marker)
	if err != nil {
		s.journalSteer(req, protos[0], "nft", "rollback-list-failed", 1, 0, err.Error())
		return
	}
	for _, h := range handles {
		out, code, err := s.steerRun([]string{nftBinary(), "delete", "rule", "ip", "nat", "PREROUTING", "handle", strconv.FormatInt(h, 10)})
		s.journalSteer(req, protos[0], "nft", "rollback", code, 0, out)
		if err != nil {
			s.journalSteer(req, protos[0], "nft", "rollback-failed", code, 0, out)
		}
	}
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

// ---------------------------------------------------------------------------
// V66 P0-06 — steerreconcile: restart reconciliation + stale rule removal
// + rule ownership.

// SteerLive is one LIVE lease entry of a reconciliation keep-set: the
// (vip, iface, local port, local ip) tuple a rule must match to stay.
type SteerLive struct {
	VIP       string `json:"vip"`
	Iface     string `json:"iface"`
	LocalIP   string `json:"local_ip"`
	LocalPort int    `json:"local_port"`
}

// SteerReconcile is the typed restart-reconciliation request: every
// MARKED rule (comment "sts-c3 …") in nat PREROUTING that does not match
// ANY live entry is deleted; UNMARKED (foreign) rules are NEVER touched
// (rule ownership). This is the crash-window cleanup class — rules that
// exist in the kernel without a backing durable lease (an executor or
// daemon death between "add" and the durable persist, or a lease that
// rotated to a new VIP) — and the operator/daemon-driven repair after an
// executor restart. The direction is DELETE-ONLY: it grants no privilege
// and stays available while acceptance is disabled (V16-06 precedent).
type SteerReconcile struct {
	Backend string      `json:"backend"` // "iptables" | "nft"
	Live    []SteerLive `json:"live"`    // the keep-set (may be empty)
}

func (r SteerReconcile) valid() error {
	if r.Backend != SteerBackendIPTables && r.Backend != SteerBackendNft {
		return fmt.Errorf("steer reconcile: unknown backend %q (closed set: iptables | nft)", r.Backend)
	}
	if len(r.Live) > 512 {
		return fmt.Errorf("steer reconcile: live set too large (%d)", len(r.Live))
	}
	for i, l := range r.Live {
		if err := routeplan.ValidateVIP(l.VIP, 32); err != nil {
			return fmt.Errorf("steer reconcile: live[%d] vip: %w", i, err)
		}
		if ip := net.ParseIP(strings.TrimSpace(l.VIP)); ip != nil && ip.To4().IsPrivate() {
			return fmt.Errorf("steer reconcile: live[%d] vip %q is private", i, l.VIP)
		}
		if err := routeplan.ValidateIface(l.Iface); err != nil {
			return fmt.Errorf("steer reconcile: live[%d]: %w", i, err)
		}
		lip := net.ParseIP(strings.TrimSpace(l.LocalIP))
		if lip == nil || lip.To4() == nil || lip.To4().IsLoopback() {
			return fmt.Errorf("steer reconcile: live[%d] local ip %q invalid", i, l.LocalIP)
		}
		if l.LocalPort < 1 || l.LocalPort > 65535 {
			return fmt.Errorf("steer reconcile: live[%d] port %d out of bounds", i, l.LocalPort)
		}
	}
	return nil
}

// opSteerReconcile runs the reconciliation (delete-only cleanup direction).
func (s *Server) opSteerReconcile(req *SteerReconcile) *Response {
	if req == nil {
		return &Response{OK: false, Error: "steer reconcile: empty request"}
	}
	if err := req.valid(); err != nil {
		s.journal("steerreconcile_rejected", map[string]any{"reason": err.Error()})
		return &Response{OK: false, Error: err.Error()}
	}
	if reason, dis := s.disabledReason(); dis {
		s.journal("steerreconcile_while_disabled", map[string]any{"reason": reason})
	}
	var removed int
	var err error
	switch req.Backend {
	case SteerBackendIPTables:
		removed, err = s.steerReconcileIPTables(req)
	case SteerBackendNft:
		removed, err = s.steerReconcileNft(req)
	}
	if err != nil {
		return &Response{OK: false, Error: err.Error()}
	}
	s.journal("steerreconcile", map[string]any{
		"backend": req.Backend, "live": len(req.Live), "removed": removed,
	})
	return &Response{OK: true, Removed: removed}
}

// steerReconcileIPTables lists nat PREROUTING, deletes every MARKED rule
// not in the live set, and never touches anything unmarked.
func (s *Server) steerReconcileIPTables(req *SteerReconcile) (int, error) {
	out, _, err := s.steerRun([]string{iptablesBinary(), "-t", "nat", "-S", "PREROUTING"})
	if err != nil {
		return 0, fmt.Errorf("iptables -S PREROUTING: %s", strings.TrimSpace(out))
	}
	removed := 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "-A ") {
			continue
		}
		toks := splitShellLine(line)
		// find our marker: -m comment --comment sts-c3 <vip>
		marked, vip := steerLineMarker(toks)
		if !marked {
			continue // FOREIGN rule — never touched (ownership)
		}
		live := false
		for _, l := range req.Live {
			if l.VIP == vip && l.Iface == steerLineFlag(toks, "-i") &&
				strconv.Itoa(l.LocalPort) == steerLineFlag(toks, "--dport") &&
				l.LocalIP+":"+strconv.Itoa(l.LocalPort) == steerLineFlag(toks, "--to-destination") {
				live = true
				break
			}
		}
		if live {
			continue
		}
		// stale OUR rule: delete by EXACT spec (the -S line minus the
		// "-A PREROUTING" prefix — check-then-delete for idempotency)
		argv := append([]string{iptablesBinary(), "-t", "nat", "-D", "PREROUTING"}, toks[2:]...)
		dout, dcode, derr := s.steerRun(argv)
		s.journal("steerreconcile_del", map[string]any{
			"backend": "iptables", "vip": vip, "exit": dcode, "out": strings.TrimSpace(dout),
		})
		if derr != nil && !steerDelAbsent(dcode, dout) {
			return removed, fmt.Errorf("iptables reconcile delete %s: %s", vip, strings.TrimSpace(dout))
		}
		removed++
	}
	return removed, nil
}

// steerReconcileNft lists the marked PREROUTING rules and deletes
// (handle-exact) every one not in the live set.
func (s *Server) steerReconcileNft(req *SteerReconcile) (int, error) {
	out, _, err := s.steerRun([]string{nftBinary(), "-a", "list", "chain", "ip", "nat", "PREROUTING"})
	if err != nil {
		return 0, fmt.Errorf("nft list chain: %s", strings.TrimSpace(out))
	}
	removed := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, steerCommentPrefix) {
			continue // FOREIGN rule — never touched (ownership)
		}
		toks := splitShellLine(line)
		// the handle: "# handle N"
		hIdx := -1
		for i, t := range toks {
			if t == "handle" && i > 0 && toks[i-1] == "#" {
				hIdx = i
				break
			}
		}
		if hIdx < 0 || hIdx+1 >= len(toks) {
			continue
		}
		h, herr := strconv.ParseInt(toks[hIdx+1], 10, 64)
		if herr != nil {
			continue
		}
		vip := steerNftLineVIP(line)
		if vip == "" {
			continue
		}
		live := false
		for _, l := range req.Live {
			if l.VIP == vip && l.Iface == steerNftLineIface(line) &&
				strconv.Itoa(l.LocalPort) == steerNftLineField(line, "dport") &&
				l.LocalIP+":"+strconv.Itoa(l.LocalPort) == steerNftLineField(line, "dnat to") {
				live = true
				break
			}
		}
		if live {
			continue
		}
		dout, dcode, derr := s.steerRun([]string{nftBinary(), "delete", "rule", "ip", "nat", "PREROUTING", "handle", strconv.FormatInt(h, 10)})
		s.journal("steerreconcile_del", map[string]any{
			"backend": "nft", "vip": vip, "handle": h, "exit": dcode, "out": strings.TrimSpace(dout),
		})
		if derr != nil {
			return removed, fmt.Errorf("nft reconcile delete handle %d: %s", h, strings.TrimSpace(dout))
		}
		removed++
	}
	return removed, nil
}

// splitShellLine splits a line into tokens honoring double quotes
// (iptables -S prints `--comment "sts-c3 1.2.3.4"`; the comment value
// itself contains a space).
func splitShellLine(line string) []string {
	var toks []string
	var cur strings.Builder
	inQ := false
	for _, r := range line {
		switch {
		case r == '"':
			inQ = !inQ
		case r == ' ' && !inQ:
			if cur.Len() > 0 {
				toks = append(toks, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		toks = append(toks, cur.String())
	}
	return toks
}

// steerLineMarker reports whether the token stream carries our comment
// marker and returns the VIP it names ("sts-c3 <vip>"). The comment value
// itself contains a space and may arrive as one token (quoted -S output)
// or several (unquoted), so tokens are joined until the next flag.
func steerLineMarker(toks []string) (bool, string) {
	for i := 0; i+2 < len(toks); i++ {
		if toks[i] == "-m" && toks[i+1] == "comment" && toks[i+2] == "--comment" {
			var parts []string
			for j := i + 3; j < len(toks) && !strings.HasPrefix(toks[j], "-"); j++ {
				parts = append(parts, toks[j])
			}
			v := strings.Join(parts, " ")
			if strings.HasPrefix(v, steerCommentPrefix+" ") {
				return true, strings.TrimPrefix(v, steerCommentPrefix+" ")
			}
			return false, ""
		}
	}
	return false, ""
}

// steerLineFlag returns the value following flag ("-i", "--dport", …).
func steerLineFlag(toks []string, flag string) string {
	for i := 0; i+1 < len(toks); i++ {
		if toks[i] == flag {
			return toks[i+1]
		}
	}
	return ""
}

// steerNftLineVIP extracts the VIP from a marked nft listing line
// (comment "sts-c3 <vip>").
func steerNftLineVIP(line string) string {
	i := strings.Index(line, "comment")
	if i < 0 {
		return ""
	}
	rest := strings.TrimSpace(line[i+len("comment"):])
	rest = strings.TrimPrefix(rest, "\"")
	if j := strings.Index(rest, "\""); j >= 0 {
		rest = rest[:j]
	}
	if strings.HasPrefix(rest, steerCommentPrefix+" ") {
		return strings.TrimPrefix(rest, steerCommentPrefix+" ")
	}
	return ""
}

// steerNftLineIface extracts iifname "x" from a marked nft line.
func steerNftLineIface(line string) string {
	i := strings.Index(line, "iifname")
	if i < 0 {
		return ""
	}
	rest := strings.TrimSpace(line[i+len("iifname"):])
	rest = strings.TrimPrefix(rest, "\"")
	if j := strings.Index(rest, "\""); j >= 0 {
		return rest[:j]
	}
	return ""
}

// steerNftLineField extracts the value after a keyword ("dport",
// "dnat to") from a marked nft line.
func steerNftLineField(line, kw string) string {
	i := strings.Index(line, kw)
	if i < 0 {
		return ""
	}
	rest := line[i+len(kw):]
	f := strings.Fields(rest)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}
