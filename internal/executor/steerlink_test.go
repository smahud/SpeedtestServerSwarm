package executor

// steerlink_test.go — V64 Workstream C regressions for the typed C-3′
// DNAT-to-local op: lease enforcement (V50-S3 discipline), the local-IP
// gate, backend idempotency, and the disabled-node cleanup path. The
// backends are STUBBED via the package binary locators (tests must never
// require root/iptables on the runner).

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// stubBackend writes a stateful python3 stub emulating iptables/nft rule
// accounting and returns (stubPath, argvLogPath).
func stubBackend(t *testing.T, kind string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, kind)
	log := filepath.Join(dir, kind+".argv.log")
	state := filepath.Join(dir, kind+".state")
	script := `#!/usr/bin/env python3
import sys, os
argv = sys.argv[1:]
log = os.environ["STEER_LOG"]; state = os.environ["STEER_STATE"]
with open(log, "a") as f: f.write(" ".join(argv) + "\n")
present = set()
if os.path.exists(state):
    present = set(l for l in open(state).read().splitlines() if l)
# simulated failure knobs (transactionality regressions): fail the -A/-D
# for ONE protocol while leaving the rule untouched (kernel-state honest)
fail_op = os.environ.get("STEER_FAIL_OP", ""); fail_proto = os.environ.get("STEER_FAIL_PROTO", "")
if fail_op and fail_proto and os.environ.get("STEER_KIND") != "nft":
    joined = " ".join(argv)
    if (" -A " in joined or " -D " in joined) and " -p " + fail_proto + " " in joined:
        want_op = "-A" if fail_op == "add" else "-D"
        if want_op in joined:
            print("iptables: simulated %s failure for %s" % (fail_op, fail_proto), file=sys.stderr)
            sys.exit(4)
if os.environ.get("STEER_KIND") == "nft":
    sub = argv[0]
    if sub == "-a":  # -a list chain ip nat PREROUTING
        out = ["table ip nat {", " chain PREROUTING {"]
        h = 40
        for rule in sorted(present):
            out.append("  %s # handle %d" % (rule, h)); h += 1
        out.append(" }")
        out.append("}")
        print("\n".join(out))
        sys.exit(0)
    if sub == "add":
        rule = " ".join(argv[3:5+ (len(argv)-5)])  # keep the full spec tail
        spec = " ".join(argv[5:])
        present.add(spec)
        open(state, "w").write("\n".join(present))
        sys.exit(0)
    if sub == "delete":
        # argv: delete rule ip nat PREROUTING handle N — handles are the
        # sorted-position ids the -a listing assigns (40+i)
        h = int(argv[-1])
        rules = sorted(present)
        idx = h - 40
        if 0 <= idx < len(rules):
            present.discard(rules[idx])
            open(state, "w").write("\n".join(present))
        sys.exit(0)
    sys.exit(0)
# iptables semantics
op = argv[2]
key = " ".join(argv[3:])
if op == "-S":
    for rule in sorted(present):
        print("-A " + rule)
    sys.exit(0)
if op == "-C":
    sys.exit(0 if key in present else 1)
if op == "-A":
    present.add(key)
    open(state, "w").write("\n".join(present))
    sys.exit(0)
if op == "-D":
    if key in present:
        present.discard(key)
        open(state, "w").write("\n".join(present))
        sys.exit(0)
    print("iptables: Bad rule (does a matching rule exist in that chain?).", file=sys.stderr)
    sys.exit(1)
sys.exit(0)
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STEER_LOG", log)
	t.Setenv("STEER_STATE", state)
	t.Setenv("STEER_KIND", kind)
	restore := func(name string, orig func() string) {
		t.Cleanup(func() {
			switch name {
			case "iptables":
				iptablesBinary = orig
			case "nft":
				nftBinary = orig
			}
		})
	}
	if kind == "iptables" {
		orig := iptablesBinary
		iptablesBinary = func() string { return stub }
		restore(kind, orig)
	} else {
		orig := nftBinary
		nftBinary = func() string { return stub }
		restore(kind, orig)
	}
	return stub, log
}

func localIPv4(t *testing.T) string {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
			return n.IP.String()
		}
	}
	t.Fatal("no non-loopback local IPv4 found for the local-IP gate test")
	return ""
}

func steerFixture(t *testing.T, backend string) (*execFixture, *ed25519.PrivateKey, *Client, string, string) {
	t.Helper()
	f := newFixture(t, "node")
	_, controllerPriv, _ := ed25519.GenerateKey(rand.Reader)
	writeControllerAnchor(t, f, controllerPriv.Public().(ed25519.PublicKey))
	srv := f.serve(t)
	_ = srv
	stub, log := stubBackend(t, backend)
	return f, &controllerPriv, f.client(), stub, log
}

func signedSteerLease(t *testing.T, priv ed25519.PrivateKey, network, worker string, mutate func(*routeplan.SteeringLease)) routeplan.LeaseEnvelope {
	t.Helper()
	l := routeplan.SteeringLease{
		Version:           routeplan.SteeringLeaseVersion,
		NetworkID:         network,
		NodeID:            worker,
		TargetHostname:    "speedtest.lumajangnetworks.my.id",
		TargetServerID:    "75239",
		TargetNodeID:      "n-target",
		VIP:               "45.126.249.250",
		TargetIdentityRev: 3,
		TargetIdentitySHA: strings.Repeat("ab", 32),
		TargetDnsTTL:      300,
		TargetDnsObserved: time.Now().Unix(),
		Transport:         routeplan.TransportFouIPIP,
		Iface:             "tunl0",
		LocalPort:         8080,
		Rev:               1,
		Weight:            2,
		IssuedAt:          time.Now().Unix(),
		ExpiresAt:         time.Now().Unix() + 240,
		Nonce:             "0123456789abcdef",
	}
	if mutate != nil {
		mutate(&l)
	}
	env, err := routeplan.SignSteering(priv, l)
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func steerReq(action, backend, localIP string) *SteerLink {
	return &SteerLink{
		Action: action, VIP: "45.126.249.250", Iface: "tunl0",
		LocalIP: localIP, LocalPort: 8080, Backend: backend,
	}
}

func TestSteerLinkAddRequiresValidLease(t *testing.T) {
	f, priv, c, _, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)

	// 1. no envelope → refused
	resp, _ := c.SteerApplyLease(steerReq("add", "iptables", localIP), nil)
	if resp.OK {
		t.Fatal("unleased steer add accepted")
	}
	// 2. wrong anchor → refused
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	foreign := signedSteerLease(t, otherPriv, "net-test00000001", string(f.nodeID), nil)
	fraw, _ := json.Marshal(foreign)
	resp, _ = c.SteerApplyLease(steerReq("add", "iptables", localIP), fraw)
	if resp.OK {
		t.Fatal("foreign-key steer lease accepted")
	}
	// 3. wrong worker binding → refused
	otherNode := signedSteerLease(t, *priv, "net-test00000001", "n-someone-else", nil)
	oraw, _ := json.Marshal(otherNode)
	resp, _ = c.SteerApplyLease(steerReq("add", "iptables", localIP), oraw)
	if resp.OK {
		t.Fatal("lease bound to another worker accepted")
	}
	// 4. request/lease field mismatch (iface) → refused
	mism := &SteerLink{Action: "add", VIP: "45.126.249.250", Iface: "vx61", LocalIP: localIP, LocalPort: 8080, Backend: "iptables"}
	resp, _ = c.SteerApplyLease(mism, raw)
	if resp.OK {
		t.Fatal("request/lease iface mismatch accepted")
	}
	// 5. LocalIP not assigned on this host → refused
	resp, _ = c.SteerApplyLease(steerReq("add", "iptables", "203.0.113.99"), raw)
	if resp.OK {
		t.Fatal("non-local DNAT destination accepted")
	}
	if !strings.Contains(resp.Error, "not an address of this host") {
		t.Fatalf("refusal must name the local gate: %s", resp.Error)
	}
	// 6. V15 route lease envelope presented to steerlink → refused (namespace)
	v15 := routeplan.RouteLease{
		Version: routeplan.LeaseVersion, NetworkID: "net-test00000001", NodeID: string(f.nodeID),
		VIP: "198.51.100.100", PrefixLen: 32, Iface: "lo", Rev: 1, Weight: 1,
		IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Unix() + 240, Nonce: "abc",
	}
	v15env, err := routeplan.SignLease(*priv, v15)
	if err != nil {
		t.Fatal(err)
	}
	vraw, _ := json.Marshal(v15env)
	resp, _ = c.SteerApplyLease(steerReq("add", "iptables", localIP), vraw)
	if resp.OK {
		t.Fatal("V15 lease envelope accepted for the steer op (namespace leak)")
	}
	// 7. expired steer lease → refused. The window must stay well-formed
	// for Validate (ExpiresAt > IssuedAt), so the lease is built with a
	// fully past-but-ordered window and signed directly with ed25519 (the
	// signer helper would also accept it — Validate does not check the
	// window against wall-clock time; the EXPIRY gate is the consumer's).
	past := routeplan.SteeringLease{
		Version: routeplan.SteeringLeaseVersion, NetworkID: "net-test00000001",
		NodeID:            string(f.nodeID),
		TargetHostname:    "speedtest.lumajangnetworks.my.id",
		TargetServerID:    "75239",
		TargetNodeID:      "n-target",
		VIP:               "45.126.249.250",
		TargetIdentityRev: 3,
		TargetIdentitySHA: strings.Repeat("ab", 32),
		TargetDnsTTL:      300,
		TargetDnsObserved: time.Now().Unix() - 5000,
		Transport:         routeplan.TransportFouIPIP,
		Iface:             "tunl0",
		LocalPort:         8080,
		Rev:               1,
		Weight:            2,
		IssuedAt:          time.Now().Unix() - 5000,
		ExpiresAt:         time.Now().Unix() - 4000,
		Nonce:             "0123456789abcdef",
	}
	pastEnv, err := routeplan.SignSteering(*priv, past)
	if err != nil {
		t.Fatal(err)
	}
	expRaw, _ := json.Marshal(pastEnv)
	resp, _ = c.SteerApplyLease(steerReq("add", "iptables", localIP), expRaw)
	if resp.OK {
		t.Fatal("expired steer lease accepted")
	}
	if !strings.Contains(resp.Error, "expired") {
		t.Fatalf("refusal must name expiry: %s", resp.Error)
	}
	// 8. the fully-valid add → OK
	finalResp, finalErr := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw)
	if finalErr != nil || !finalResp.OK {
		t.Fatalf("valid steer add refused: %v %+v", finalErr, finalResp)
	}
}

func TestSteerLinkIPTablesIdempotencyAndArgv(t *testing.T) {
	f, priv, c, _, log := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add 1: %v %+v", err, resp)
	}
	// second add: -C finds present → idempotent success, no duplicate -A
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add 2 (idempotent): %v %+v", err, resp)
	}
	// delete twice: absent-as-success
	if resp, err := c.SteerApplyLease(steerReq("del", "iptables", localIP), nil); err != nil || !resp.OK {
		t.Fatalf("del 1: %v %+v", err, resp)
	}
	if resp, err := c.SteerApplyLease(steerReq("del", "iptables", localIP), nil); err != nil || !resp.OK {
		t.Fatalf("del 2 (absent): %v %+v", err, resp)
	}
	// argv discipline: every logged argv must be the typed DNAT shape
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) == 0 {
		t.Fatal("stub backend never invoked")
	}
	for _, ln := range lines {
		fields := strings.Fields(ln)
		if len(fields) < 8 {
			t.Fatalf("suspicious short argv: %q", ln)
		}
		if fields[0] != "-t" || fields[1] != "nat" {
			t.Fatalf("argv must start with -t nat: %q", ln)
		}
		if !strings.Contains(ln, "-j DNAT --to-destination "+localIP+":8080") {
			t.Fatalf("argv must be the typed DNAT form: %q", ln)
		}
	}
	// both protocols covered on the add path
	tcp, udp := false, false
	for _, ln := range lines {
		if strings.Contains(ln, "-p tcp") {
			tcp = true
		}
		if strings.Contains(ln, "-p udp") {
			udp = true
		}
	}
	if !tcp || !udp {
		t.Fatalf("both tcp and udp lanes must be steered (tcp=%v udp=%v)", tcp, udp)
	}
}

func TestSteerLinkIPTablesAddIsTransactional(t *testing.T) {
	// V65-4.7: when the SECOND protocol's add fails, the FIRST protocol's
	// freshly-added rule is rolled back — a failed request leaves the
	// kernel in its prior state (verified against the stub's rule state,
	// which is the simulated kernel).
	f, priv, c, stub, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	statePath := stub + ".state"

	// udp add fails (exit 4, rule untouched): tcp add must be rolled back
	t.Setenv("STEER_FAIL_OP", "add")
	t.Setenv("STEER_FAIL_PROTO", "udp")
	resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw)
	if err == nil && resp.OK {
		t.Fatal("a failed second-lane add must surface an error")
	}
	b, rerr := os.ReadFile(statePath)
	if rerr != nil && !os.IsNotExist(rerr) {
		t.Fatal(rerr)
	}
	if strings.Contains(string(b), "-p tcp") {
		t.Fatalf("partial application: the tcp rule SURVIVED a failed request (state %q)", string(b))
	}
	if strings.Contains(string(b), "-p udp") {
		t.Fatalf("the failed udp rule must never exist (state %q)", string(b))
	}

	// clear the failure: the same add now succeeds end-to-end
	t.Setenv("STEER_FAIL_OP", "")
	t.Setenv("STEER_FAIL_PROTO", "")
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("clean add after rollback: %v %+v", err, resp)
	}
	b2, _ := os.ReadFile(statePath)
	if !strings.Contains(string(b2), "-p tcp") || !strings.Contains(string(b2), "-p udp") {
		t.Fatalf("clean add must leave both lanes (state %q)", string(b2))
	}
}

func TestSteerLinkIPTablesDelFailureIsFailVisible(t *testing.T) {
	// V65-4.7: a delete that reports failure while the rule REMAINS is a
	// REAL failure (the historical exit-2 blind-benign class is demoted to
	// verify-by-probe) — never reported as success.
	f, priv, c, stub, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	statePath := stub + ".state"

	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add: %v %+v", err, resp)
	}

	// udp del fails (exit 4, rule REMAINS): the op must be fail-visible
	t.Setenv("STEER_FAIL_OP", "del")
	t.Setenv("STEER_FAIL_PROTO", "udp")
	resp, err := c.SteerApplyLease(steerReq("del", "iptables", localIP), nil)
	if err == nil && resp.OK {
		t.Fatal("a delete whose rule REMAINS must fail visibly, not pass by exit code")
	}
	// the tcp lane was deleted; the udp lane remains (operator/agent retries)
	b, _ := os.ReadFile(statePath)
	if strings.Contains(string(b), "-p tcp") {
		t.Fatalf("tcp lane must have been deleted (state %q)", string(b))
	}
	if !strings.Contains(string(b), "-p udp") {
		t.Fatalf("udp lane must remain for retry (state %q)", string(b))
	}
}

func TestSteerLinkNftBackend(t *testing.T) {
	f, priv, c, _, _ := steerFixture(t, "nft")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "nft", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("nft add: %v %+v", err, resp)
	}
	// idempotent re-add
	if resp, err := c.SteerApplyLease(steerReq("add", "nft", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("nft re-add: %v %+v", err, resp)
	}
	// delete (handle-based)
	if resp, err := c.SteerApplyLease(steerReq("del", "nft", localIP), nil); err != nil || !resp.OK {
		t.Fatalf("nft del: %v %+v", err, resp)
	}
	// delete again: absent-as-success
	if resp, err := c.SteerApplyLease(steerReq("del", "nft", localIP), nil); err != nil || !resp.OK {
		t.Fatalf("nft del absent: %v %+v", err, resp)
	}
}

func TestSteerLinkDisabledAllowsDelRefusesAdd(t *testing.T) {
	f, priv, c, _, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	// pre-install the rule while enabled so the disabled delete has state
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("pre-add: %v %+v", err, resp)
	}
	if err := c.DisableRequest("revocation test (V16-06 analog)"); err != nil {
		t.Fatal(err)
	}
	resp, _ := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw)
	if resp.OK {
		t.Fatal("steer ADD must be refused while disabled")
	}
	resp2, err := c.SteerApplyLease(steerReq("del", "iptables", localIP), nil)
	if err != nil || !resp2.OK {
		t.Fatalf("steer DEL must remain the safety-cleanup path: %v %+v", err, resp2)
	}
}

func TestSteerLinkStructuralValidation(t *testing.T) {
	bad := []SteerLink{
		{Action: "frobnicate", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "10.0.0.1", LocalPort: 8080, Backend: "iptables"},
		{Action: "add", VIP: "not-an-ip", Iface: "tunl0", LocalIP: "10.0.0.1", LocalPort: 8080, Backend: "iptables"},
		{Action: "add", VIP: "10.0.0.1", Iface: "tunl0", LocalIP: "10.0.0.1", LocalPort: 8080, Backend: "iptables"}, // private target
		{Action: "add", VIP: "45.126.249.250", Iface: "eth0; rm -rf /", LocalIP: "10.0.0.1", LocalPort: 8080, Backend: "iptables"},
		{Action: "add", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "127.0.0.1", LocalPort: 8080, Backend: "iptables"}, // loopback local
		{Action: "add", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "not-an-ip", LocalPort: 8080, Backend: "iptables"},
		{Action: "add", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "10.0.0.1", LocalPort: 0, Backend: "iptables"},
		{Action: "add", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "10.0.0.1", LocalPort: 8080, Backend: "ebtables"},
	}
	for i, r := range bad {
		if err := r.valid(); err == nil {
			t.Fatalf("case %d: invalid steer request accepted", i)
		}
	}
	// a good one passes shape (the lease/authority gates are separate tests)
	good := SteerLink{Action: "add", VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "192.0.2.10", LocalPort: 8080, Backend: "nft"}
	if err := good.valid(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
}

func TestSteerLinkLeaseNetworkBinding(t *testing.T) {
	f, priv, c, _, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	// lease signed for a DIFFERENT network than the pinned anchor
	env := signedSteerLease(t, *priv, "net-other", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	resp, _ := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw)
	if resp.OK {
		t.Fatal("cross-network steer lease accepted")
	}
	if !strings.Contains(resp.Error, "network") {
		t.Fatalf("refusal must name the binding: %s", resp.Error)
	}
}

var _ = fmt.Sprintf
var _ = hex.EncodeToString

// --- V66 P0-06: ownership marker + restart reconciliation ---

func TestSteerLinkIPTablesRulesCarryOwnershipMarker(t *testing.T) {
	// V66 P0-06 (rule ownership): every iptables rule the executor adds
	// carries the `sts-c3 <vip>` comment — the marker reconcile relies on
	// to tell OUR stale rules from a FOREIGN rule in the same chain.
	f, priv, c, _, log := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add: %v %+v", err, resp)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	adds := 0
	for _, ln := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if !strings.Contains(ln, " -A ") {
			continue
		}
		adds++
		if !strings.Contains(ln, "-m comment --comment sts-c3 45.126.249.250 ") {
			t.Fatalf("added rule must carry the ownership marker: %q", ln)
		}
	}
	if adds == 0 {
		t.Fatal("no add invocations logged")
	}
}

func seedIptablesState(t *testing.T, statePath string, lines ...string) {
	t.Helper()
	var cur []string
	if b, err := os.ReadFile(statePath); err == nil {
		cur = strings.Split(strings.TrimSpace(string(b)), "\n")
		if strings.TrimSpace(string(b)) == "" {
			cur = nil
		}
	}
	cur = append(cur, lines...)
	if err := os.WriteFile(statePath, []byte(strings.Join(cur, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSteerReconcileIPTablesRemovesStaleKeepsLiveAndForeign(t *testing.T) {
	// V66 P0-06 (restart reconciliation + stale rule removal + rule
	// ownership): after an add, the kernel state holds the LIVE rules for
	// VIP 45.126.249.250. A crash-window STALE rule for a DIFFERENT vip and
	// a FOREIGN (untagged) DNAT rule are seeded next to them. Reconcile
	// with the live keep-set {45.126.249.250} must remove ONLY the stale
	// MARKED rule — the live pair stays, the foreign rule is untouched.
	f, priv, c, stub, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	statePath := stub + ".state"
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add: %v %+v", err, resp)
	}
	// a STALE marked rule from a crashed rotate (vip 203.0.113.99) and a
	// FOREIGN untagged DNAT rule owned by someone else
	seedIptablesState(t, statePath,
		"PREROUTING -i tunl0 -d 203.0.113.99 -p tcp --dport 8080 -m comment --comment sts-c3 203.0.113.99 -j DNAT --to-destination "+localIP+":8080",
		"PREROUTING -i tunl0 -d 198.51.100.1 -p tcp --dport 8080 -j DNAT --to-destination "+localIP+":8080",
	)
	live := []SteerLive{{VIP: "45.126.249.250", Iface: "tunl0", LocalIP: localIP, LocalPort: 8080}}
	resp, err := c.SteerReconcile(&SteerReconcile{Backend: "iptables", Live: live})
	if err != nil || !resp.OK {
		t.Fatalf("reconcile: %v %+v", err, resp)
	}
	if resp.Removed != 1 {
		t.Fatalf("exactly the stale MARKED rule must be removed, got %d", resp.Removed)
	}
	b, _ := os.ReadFile(statePath)
	got := string(b)
	if strings.Contains(got, "203.0.113.99") {
		t.Fatalf("stale marked rule must be removed (state %q)", got)
	}
	if !strings.Contains(got, "45.126.249.250") {
		t.Fatalf("live rule must survive reconciliation (state %q)", got)
	}
	if !strings.Contains(got, "198.51.100.1") {
		t.Fatalf("FOREIGN untagged rule must NEVER be touched (state %q)", got)
	}
	// idempotent: re-running the same reconcile removes nothing further
	resp2, err := c.SteerReconcile(&SteerReconcile{Backend: "iptables", Live: live})
	if err != nil || !resp2.OK || resp2.Removed != 0 {
		t.Fatalf("reconcile must be idempotent: %v %+v", err, resp2)
	}
	// empty keep-set (full withdrawal): every MARKED rule goes, the
	// foreign rule STILL stays
	resp3, err := c.SteerReconcile(&SteerReconcile{Backend: "iptables"})
	if err != nil || !resp3.OK {
		t.Fatalf("reconcile empty: %v %+v", err, resp3)
	}
	if resp3.Removed != 2 {
		t.Fatalf("both live lanes must go with an empty keep-set, got %d", resp3.Removed)
	}
	b3, _ := os.ReadFile(statePath)
	if !strings.Contains(string(b3), "198.51.100.1") {
		t.Fatalf("foreign rule must survive even a full withdrawal (state %q)", string(b3))
	}
}

func TestSteerReconcileNftRemovesStaleKeepsLiveAndForeign(t *testing.T) {
	// Same semantics on the nft backend: handle-exact delete of MARKED
	// stale rules only.
	f, priv, c, stub, _ := steerFixture(t, "nft")
	localIP := localIPv4(t)
	statePath := stub + ".state"
	_ = statePath
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "nft", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add: %v %+v", err, resp)
	}
	marker := fmt.Sprintf("comment %q", "sts-c3 203.0.113.99")
	seedIptablesState(t, statePath,
		"iifname \"tunl0\" ip daddr 203.0.113.99 tcp dport 8080 dnat to "+localIP+":8080 "+marker,
		"iifname \"tunl0\" ip daddr 198.51.100.1 tcp dport 8080 dnat to "+localIP+":8080",
	)
	live := []SteerLive{{VIP: "45.126.249.250", Iface: "tunl0", LocalIP: localIP, LocalPort: 8080}}
	resp, err := c.SteerReconcile(&SteerReconcile{Backend: "nft", Live: live})
	if err != nil || !resp.OK {
		t.Fatalf("reconcile: %v %+v", err, resp)
	}
	if resp.Removed != 1 {
		t.Fatalf("exactly the stale MARKED nft rule must be removed, got %d", resp.Removed)
	}
	b, _ := os.ReadFile(statePath)
	if strings.Contains(string(b), "203.0.113.99") {
		t.Fatalf("stale marked nft rule must be removed (state %q)", string(b))
	}
	if !strings.Contains(string(b), "45.126.249.250") {
		t.Fatalf("live nft rules must survive (state %q)", string(b))
	}
	if !strings.Contains(string(b), "198.51.100.1") {
		t.Fatalf("FOREIGN untagged nft rule must never be touched (state %q)", string(b))
	}
}

func TestSteerReconcileValidationFailsClosed(t *testing.T) {
	_, _, c, _, _ := steerFixture(t, "iptables")
	cases := []SteerReconcile{
		{Backend: "ipset"}, // unknown backend
		{Backend: "iptables", Live: []SteerLive{{VIP: "10.0.0.1", Iface: "tunl0", LocalIP: "10.1.1.1", LocalPort: 8080}}},        // private vip
		{Backend: "iptables", Live: []SteerLive{{VIP: "45.126.249.250", Iface: "tunl0", LocalIP: "127.0.0.1", LocalPort: 8080}}}, // loopback local

	}
	for i, r := range cases {
		if resp, err := c.SteerReconcile(&r); err == nil && resp.OK {
			t.Fatalf("case %d must fail closed", i)
		}
	}
}

func TestSteerReconcileRunsWhileDisabled(t *testing.T) {
	// The reconcile direction is delete-only cleanup: it stays available
	// while acceptance is disabled (same class as "del" — V16-06).
	f, priv, c, _, _ := steerFixture(t, "iptables")
	localIP := localIPv4(t)
	env := signedSteerLease(t, *priv, "net-test00000001", string(f.nodeID), nil)
	raw, _ := json.Marshal(env)
	if resp, err := c.SteerApplyLease(steerReq("add", "iptables", localIP), raw); err != nil || !resp.OK {
		t.Fatalf("add: %v %+v", err, resp)
	}
	if err := c.DisableRequest("maintenance window"); err != nil {
		t.Fatalf("disable: %v", err)
	}
	resp, err := c.SteerReconcile(&SteerReconcile{Backend: "iptables"})
	if err != nil || !resp.OK {
		t.Fatalf("reconcile must run while disabled (cleanup direction): %v %+v", err, resp)
	}
	if resp.Removed != 2 {
		t.Fatalf("empty keep-set must remove both marked lanes, got %d", resp.Removed)
	}
}
