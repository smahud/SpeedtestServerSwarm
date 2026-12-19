//go:build ignore

// tests/v15/fabric-agent.go — V15 LAB fabric agent.
//
// This program emulates the PROVIDER-SIDE anycast ECMP fabric for the V15
// zero-relay data-plane lab (the role an ISP's ECMP routers play under
// real anycast/BGP). It is LAB-ONLY infrastructure, explicitly NOT a Swarm
// node (mandate §34: "If LAB1 is used as the endpoint, it must not become
// a relay... the actual payload must be served by the independently
// selected workers"): it carries NO payload, terminates NO client
// connection and only programs kernel ECMP nexthops from VERIFIED signed
// route leases — exactly like a provider programmed from authorized
// announcements.
//
// Behavior (provider model):
//   - POST /announce  {node_id, endpoint, lease, envelope, announce} — the
//     announcement is accepted ONLY when the embedded lease signature
//     verifies against -trust (the controller public key), the VIP matches
//     -vip, the node binding matches node_id and the lease is unexpired
//     (skew ±300s, same as the swarm control plane).
//   - health probing: an announced worker whose data-plane endpoint does
//     not accept TCP connections for -probe-dead consecutive probes is
//     removed from the active nexthop set (provider BFD-like behavior —
//     withdrawal does NOT depend on the Swarm controller, mandate §24).
//   - ECMP programming: `ip route replace VIP/32` with one weighted
//     nexthop per ACTIVE announced worker (fib per-flow hashing is set on
//     the router by the lab script; the agent only manages nexthops).
//   - GET /state — the evidence view: announcements, health, the exact
//     route command and its output.
//
// Build: go build -o fabric-agent tests/v15/fabric-agent.go  (via
// 'go build tests/v15' is NOT used — this file uses the ignore tag so the
// module build ignores it; the lab script builds it explicitly).
// ============================================================================
// HISTORICAL / NOT AN APPROVED SOLUTION PATH (V30/V31/V33, 2026-12-19)
// ----------------------------------------------------------------------------
// This fabric agent emulates a provider-side ECMP fabric for the historical
// V15/V9 labs. Provider fabric is OUT OF SCOPE for the production solution
// (network-entropy addendum 2026-12-18); the V33 master prompt removed the
// labs from the acceptance CI. Retained in-tree as historical lab machinery
// only — never a production component, never a relay, never PASS_REAL
// evidence for the network-island architecture.
// ============================================================================
package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

type announcement struct {
	NodeID   string                  `json:"node_id"`
	Endpoint string                  `json:"endpoint"`
	Lease    routeplan.RouteLease    `json:"lease"`
	Envelope routeplan.LeaseEnvelope `json:"envelope"`
	Announce bool                    `json:"announce"`
	VIP      string                  `json:"vip"`
}

type workerState struct {
	Lease    routeplan.RouteLease `json:"lease"`
	NodeIP   string               `json:"node_ip"`
	LastSeen int64                `json:"last_seen"`
	Fails    int                  `json:"consecutive_probe_fails"`
	LastOK   int64                `json:"last_probe_ok"`
}

type agent struct {
	mu        sync.Mutex
	trust     ed25519.PublicKey
	vip       string
	deadAfter int
	workers   map[string]*workerState
	lastCmd   string
	lastOut   string
	revis     int
	// routeRemoved tracks whether the VIP route is currently absent (the
	// idempotent-reprogram guard for the removed state).
	routeRemoved bool
	// V27 continuation: the DETERMINISTIC flow-assignment overlay (LB-grade
	// fabric). The acceptance's >=2-hosts-per-direction rule is only
	// satisfiable under a distribution-guaranteeing fabric — under pure
	// per-flow hashing it is probabilistic (documented red runs cf22887,
	// 5911bd8: all client flows landed on ONE worker). spreadState feeds
	// /state so the lab can ASSERT the overlay is active (fail-visible).
	spreadState string
	spreadLast  string
}

// flog is the timestamped fabric lifecycle log (stdout -> fabric.log in
// the artifact — run postmortems read it without the multi-GB download).
func flog(format string, args ...any) {
	fmt.Printf(time.Now().UTC().Format("2006-01-02T15:04:05.000Z ")+format+"\n", args...)
}

func main() {
	listen := flag.String("listen", "0.0.0.0:8090", "HTTP listen address")
	trustHex := flag.String("trust", "", "controller public key (64 hex) — lease verification anchor")
	vip := flag.String("vip", "198.51.100.100", "the shared serving VIP this fabric routes")
	probeEvery := flag.Duration("probe-every", 2*time.Second, "health probe cadence")
	// V27 continuation: under peak serving load a 2 s probe transiently times
	// out (fabric.log of run 50196881899: spurious withdrawals mid-session).
	probeTimeout := flag.Duration("probe-timeout", 5*time.Second, "per-probe HI->HELLO timeout")
	deadAfter := flag.Int("probe-dead", 3, "consecutive failed probes before nexthop removal (V27: 2 flapped under load)")
	sweepEvery := flag.Duration("sweep-every", 5*time.Second, "lease-expiry sweep cadence (V16-07)")
	flag.Parse()

	tb, err := hex.DecodeString(strings.TrimSpace(*trustHex))
	if err != nil || len(tb) != ed25519.PublicKeySize {
		fmt.Fprintf(os.Stderr, "fabric-agent: -trust must be 64 hex ed25519 public key\n")
		os.Exit(2)
	}
	a := &agent{trust: ed25519.PublicKey(tb), vip: *vip, deadAfter: *deadAfter, workers: map[string]*workerState{}}
	go a.probeLoop(*probeEvery, *probeTimeout)
	go a.expiryLoop(*sweepEvery)
	http.HandleFunc("/announce", a.handleAnnounce)
	http.HandleFunc("/state", a.handleState)
	flog("fabric-agent: listening on %s (vip %s, trust %s…)", *listen, *vip, (*trustHex)[:8])
	if err := http.ListenAndServe(*listen, nil); err != nil {
		fmt.Fprintf(os.Stderr, "fabric-agent: %v\n", err)
		os.Exit(1)
	}
}

func (a *agent) handleAnnounce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "read", http.StatusBadRequest)
		return
	}
	var ann announcement
	if err := json.Unmarshal(body, &ann); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if !ann.Announce {
		a.mu.Lock()
		delete(a.workers, ann.NodeID)
		a.revis++
		a.mu.Unlock()
		a.reprogram()
		w.WriteHeader(200)
		fmt.Fprintln(w, "withdrawn")
		return
	}
	// verify the signed lease like a provider that trusts the customer's
	// route authorization credential
	lease, err := routeplan.VerifyLease(a.trust, ann.Envelope)
	if err != nil {
		http.Error(w, "lease verification failed: "+err.Error(), http.StatusForbidden)
		return
	}
	if lease.NodeID != ann.NodeID {
		http.Error(w, "lease node binding mismatch", http.StatusForbidden)
		return
	}
	if lease.VIP != a.vip {
		http.Error(w, "lease VIP does not match this fabric", http.StatusForbidden)
		return
	}
	if lease.Expired(time.Now().Unix()) {
		http.Error(w, "lease expired", http.StatusForbidden)
		return
	}
	nodeIP, err := endpointHost(ann.Endpoint)
	if err != nil {
		http.Error(w, "endpoint: "+err.Error(), http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	a.workers[ann.NodeID] = &workerState{Lease: lease, NodeIP: nodeIP, LastSeen: time.Now().Unix()}
	a.revis++
	a.mu.Unlock()
	a.reprogram()
	w.WriteHeader(200)
	fmt.Fprintln(w, "announced")
}

func (a *agent) handleState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	st := map[string]any{
		"vip":           a.vip,
		"workers":       a.workers,
		"route_command": a.lastCmd,
		"route_output":  a.lastOut,
		// V27 continuation: the deterministic flow-assignment overlay
		// ("round-robin" when active; the honest error otherwise — the lab
		// ASSERTS this so a silently probabilistic fabric is fail-visible).
		"spread": a.spreadState,
	}
	a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(st)
}

// probeLoop is the provider-side health watch: a worker whose data plane
// stops SERVING the native protocol is dropped from the active nexthop
// set regardless of the Swarm controller's state (mandate §24: the
// controller must not be a mandatory data-plane dependency).
//
// V16-18: the probe is SERVICE-LEVEL (a NetGauge "HI" must be answered
// with "HELLO" on the worker's serving port) — a wedged daemon that still
// accepts TCP but no longer terminates the protocol is withdrawn, not
// just a closed port. (A worker that withdraws its local VIP while staying
// reachable on the underlay is covered by the withdrawal retry on the
// agent side + the expiry sweep below — the residual staleness window is
// bounded by the lease TTL, never infinite.)
func (a *agent) probeLoop(every, timeout time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for range t.C {
		a.mu.Lock()
		changed := false
		for id, w := range a.workers {
			if probeOK(w.NodeIP, timeout) {
				w.Fails = 0
				w.LastOK = time.Now().Unix()
			} else {
				w.Fails++
				if w.Fails >= a.deadAfter {
					flog("fabric-agent: %s WITHDRAWN by the service-level probe (consecutive fails=%d)", id, w.Fails)
					delete(a.workers, id)
					changed = true
				}
			}
		}
		a.mu.Unlock()
		if changed {
			a.reprogram()
		}
	}
}

// probeOK performs the service-level health probe: dial the worker's
// serving port, send the NetGauge HELLO handshake, expect a HELLO reply.
// The timeout is caller-provided (V27: a 2 s fixed timeout transiently
// failed under peak serving load and flapped the active set).
func probeOK(nodeIP string, timeout time.Duration) bool {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(nodeIP, "8080"), timeout)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(timeout))
	if _, err := c.Write([]byte("HI\n")); err != nil {
		return false
	}
	buf := make([]byte, 16)
	n, err := c.Read(buf)
	if err != nil || n < 5 {
		return false
	}
	return string(buf[:5]) == "HELLO"
}

// expiryLoop (V16-07): announcements whose lease expired (plus the
// control-plane skew margin) are swept even if the worker stays reachable
// and never re-announces — a lost withdrawal announcement can never leave
// a stale nexthop serving flows into a blackhole forever. The fabric TTL
// is aligned with the lease TTL + the node-side fail-closed skew.
func (a *agent) expiryLoop(every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for range t.C {
		now := time.Now().Unix()
		a.mu.Lock()
		changed := false
		for id, w := range a.workers {
			if !w.Lease.Expired(now) {
				continue
			}
			// V27 continuation (run 50192764145 lesson): the SERVICE-LEVEL
			// PROBE is the data-plane authority — a worker whose lease expired
			// while the probe still passes (the renewal directive is merely in
			// flight, e.g. around controller restarts) is KEPT: removing it
			// tore the active set down mid-session (a single-worker window +
			// spread-overlay rebuild = RST storms and a client abort). Lease
			// expiry alone only removes a worker that is ALSO probe-stale.
			if now-w.LastOK <= 10 { // probes run every 2s: 5 consecutive misses
				flog("fabric-agent: %s lease expired but the service probe still passes (last_ok %ds ago) — kept pending renewal", id, now-w.LastOK)
				continue
			}
			flog("fabric-agent: %s removed by the lease-expiry sweep (expired AND probe-stale, last_ok %ds ago)", id, now-w.LastOK)
			delete(a.workers, id)
			changed = true
		}
		a.mu.Unlock()
		if changed {
			a.reprogram()
		}
	}
}

// reprogram builds the ECMP route from the ACTIVE announced workers. When
// no worker is announced, the route is REMOVED (the fabric never guesses a
// default backend — honest fail-closed).
//
// FLOW STABILITY (Constitution §7.4: "do not rehash an established TCP
// flow mid-session"): the nexthop list is built in DETERMINISTIC order
// (sorted by node IP — map iteration order is random in Go) and the
// kernel command is executed ONLY when it actually changes. A shuffled
// or redundant `ip route replace` invalidates the FIB's per-flow cache
// and rehashes EVERY established connection mid-session (verified:
// RST storms under the V17 L2 impaired-distributed session — the exact
// established-flow failure class V16-11 flagged as NOT_RUN).
func (a *agent) reprogram() {
	a.mu.Lock()
	if len(a.workers) == 0 {
		cmd := "(no active announcements — VIP route absent)"
		if cmd == a.lastCmd && a.routeRemoved {
			a.mu.Unlock()
			return // idempotent: nothing changed, no FIB churn
		}
		a.lastCmd = cmd
		out, _ := exec.Command("ip", "route", "del", a.vip+"/32").CombinedOutput()
		a.lastOut = strings.TrimSpace(string(out))
		a.routeRemoved = true
		flog("fabric-agent: reprogram: no active announcements — VIP route removed")
		a.teardownSpreadLocked()
		a.mu.Unlock()
		return
	}
	// deterministic nexthop order (sorted by node IP)
	ids := make([]string, 0, len(a.workers))
	for id := range a.workers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	args := []string{"route", "replace", a.vip + "/32"}
	for _, id := range ids {
		w := a.workers[id]
		dev := routeDev(w.NodeIP)
		nh := w.NodeIP
		args = append(args, "nexthop", "via", nh, "dev", dev, "weight", fmt.Sprint(w.Lease.Weight))
	}
	cmd := "ip " + strings.Join(args, " ")
	if cmd == a.lastCmd && !a.routeRemoved {
		a.mu.Unlock()
		return // idempotent: identical route, no FIB churn, no rehash
	}
	// V27 continuation (run 50196881899 lesson): a WEIGHT-ONLY change (the
	// controller recomputes lease weights from measured capacity on every
	// renewal: 1->4->2->4 observed) must NOT reprogram the route: every
	// `ip route replace` invalidates the FIB per-flow cache and rehashes
	// ESTABLISHED connections mid-session (the verified V17 RST-storm class)
	// — one such rehash killed the client's UPLOAD_STATS stream at D1
	// (attribution 595.0%). Weights are a hint; with the deterministic
	// flow-assignment overlay active, NEW flows are assigned uniformly
	// regardless. The route is reprogrammed only when the NEXTHOP SET
	// changes; the desired weights stay recorded in /state for evidence.
	if a.sameNexthopSetLocked(ids) && !a.routeRemoved {
		a.lastCmd = cmd
		a.mu.Unlock()
		return // weight-only delta: no FIB churn, no rehash
	}
	a.lastCmd = cmd
	out, err := exec.Command("ip", args...).CombinedOutput()
	if err != nil {
		a.lastOut = "ERROR: " + err.Error() + ": " + strings.TrimSpace(string(out))
	} else {
		a.lastOut = strings.TrimSpace(string(out))
		a.routeRemoved = false
	}
	flog("fabric-agent: reprogram: %s -> %s (spread=%s)", cmd, a.lastOut, a.spreadState)
	a.applySpreadLocked(ids)
	a.mu.Unlock()
}

// applySpreadLocked maintains the DETERMINISTIC NEW-flow assignment overlay
// (V27 continuation; caller holds a.mu). Every NEW flow to the VIP gets a
// conntrack mark `numgen inc mod N offset 1` (round-robin over the ACTIVE
// nexthop set), and `ip rule fwmark` steers each marked flow to its worker's
// policy table. Established flows KEEP their mark (per-flow affinity —
// Constitution §7.4; no mid-session rehash). The plain weighted-ECMP route
// remains for everything unmarked (and as the safety fallback for a mark
// whose worker was withdrawn mid-flow). The >=2-hosts-per-direction
// acceptance becomes deterministic under this overlay: N >= 2 active
// nexthops and >= 2 flows per direction always spread. The hash-ECMP (A1)
// mode stays covered by tests/v9/ecmp-lab.sh.
func (a *agent) applySpreadLocked(ids []string) {
	n := len(ids)
	// A single active nexthop needs no overlay (the plain route IS the
	// assignment) — and `numgen mod 1` is needlessly exotic.
	if n <= 1 {
		a.teardownSpreadLocked()
		a.spreadState = "round-robin" // trivially: one path, every flow
		if n == 0 {
			a.spreadState = ""
		}
		return
	}
	want := fmt.Sprintf("rr:%d:%s", n, strings.Join(ids, ","))
	if want == a.spreadLast && a.spreadState == "round-robin" {
		return // idempotent
	}
	a.spreadLast = want
	if _, err := exec.LookPath("nft"); err != nil {
		a.spreadState = "off (nft unavailable on this host)"
		return
	}
	run := func(args ...string) error {
		out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
		if err != nil {
			a.spreadState = "off (error: " + strings.TrimSpace(string(out)) + ")"
			return err
		}
		return nil
	}
	// best-effort idempotent creation (existing table/chain is not an error)
	_ = run("nft", "add", "table", "ip", "sts_spread")
	_ = run("nft", "add", "chain", "ip", "sts_spread", "prerouting",
		"{", "type", "filter", "hook", "prerouting", "priority", "-150", ";", "}")
	// the rule depends on N: flush + re-add (NEW flows only; established
	// flows keep their conntrack marks)
	if err := run("nft", "flush", "chain", "ip", "sts_spread", "prerouting"); err != nil {
		return
	}
	// V27 (run 50210912285 forensics): the mark assignment needs the
	// `ct mark 0` initialization guard. `ct state new` matches EVERY
	// packet of a handshake that is still NEW — the SYN, the SYN-ACK
	// (the reply direction traverses this router's prerouting too) and
	// the completing ACK — so without the guard `numgen inc` fired 2-3
	// times per connection: with an even modulus (mod 2 — exactly the
	// two-survivor F1 topology) the counter advanced by an EVEN number
	// per flow and every flow hashed by the same CPU landed on the SAME
	// worker: the official client's whole initial upload batch went to
	// w3 (guard kill -> frozen {b} -> 523.8% attribution, F1 a2) and its
	// whole download batch to w1 (DL contributors [w1], F1 a3). With the
	// guard the counter advances exactly once per NEW flow, so within
	// each CPU consecutive flows alternate workers (numgen state is
	// per-CPU — the honest residual; on the lab's 2-vCPU runners the
	// alternation within a CPU is what guarantees >=2 hosts per
	// direction for the client's 4+ parallel sockets).
	if err := run("nft", "add", "rule", "ip", "sts_spread", "prerouting",
		"ip", "daddr", a.vip, "ct", "state", "new", "ct", "mark", "0",
		"ct", "mark", "set", "numgen", "inc", "mod", fmt.Sprint(n), "offset", "1"); err != nil {
		return
	}
	// V27 (run 50222525139): RESTORE the conntrack mark onto the PACKET.
	// `ct mark set` writes the CONNTRACK ENTRY — but `ip rule fwmark`
	// routes by the PACKET's mark (meta mark). Without this restore the
	// overlay NEVER influenced routing: every flow hashed by the plain
	// weighted ECMP route (weight 4 vs 1+1 → ~2/3 of flows to the heavy
	// worker) and the >=2-hosts guarantee was a ~20% dice roll per
	// attempt (all four DL sockets on one worker: runs 50210912285 F1
	// a2/a3, 50222525139 D1 a2/a3 — the connection traces show the
	// 7:1 / 6:2 weight-hash signature, never alternation). With the
	// restore, the SYN carries the mark the first rule just set and
	// routes by it; every later packet of the flow restores the same
	// conntrack mark (per-flow affinity, Constitution §7.4).
	if err := run("nft", "add", "rule", "ip", "sts_spread", "prerouting",
		"ip", "daddr", a.vip, "meta", "mark", "set", "ct", "mark"); err != nil {
		return
	}
	// one policy table + rule per active worker: mark i+1 -> worker i
	for i, id := range ids {
		w := a.workers[id]
		dev := routeDev(w.NodeIP)
		table := fmt.Sprint(90 + i)
		mark := fmt.Sprint(i + 1)
		_ = run("ip", "rule", "del", "pref", "9010", "fwmark", mark, "lookup", table)
		if err := run("ip", "rule", "add", "pref", "9010", "fwmark", mark, "lookup", table); err != nil {
			return
		}
		if err := run("ip", "route", "replace", "table", table, a.vip+"/32", "via", w.NodeIP, "dev", dev); err != nil {
			return
		}
	}
	a.spreadState = "round-robin"
	flog("fabric-agent: spread overlay (re)built: round-robin mod %d over %v", n, ids)
}

// sameNexthopSetLocked reports whether the CURRENT route's nexthop IPs
// equal the given sorted-by-id set's NodeIPs (weights ignored; caller
// holds a.mu).
func (a *agent) sameNexthopSetLocked(ids []string) bool {
	if a.routeRemoved || a.lastCmd == "" {
		return false
	}
	cur := map[string]bool{}
	for _, id := range ids {
		cur[a.workers[id].NodeIP] = true
	}
	fields := strings.Fields(a.lastCmd)
	nhs, total := 0, 0
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "via" {
			total++ // EVERY nexthop in the current route (stale ones too)
			if cur[fields[i+1]] {
				nhs++
				delete(cur, fields[i+1])
			}
		}
	}
	return total == len(ids) && nhs == len(ids) && len(cur) == 0
}

// teardownSpreadLocked removes the overlay (caller holds a.mu).
func (a *agent) teardownSpreadLocked() {
	a.spreadLast = ""
	if _, err := exec.LookPath("nft"); err != nil {
		a.spreadState = ""
		return
	}
	_, _ = exec.Command("nft", "delete", "table", "ip", "sts_spread").CombinedOutput()
	for i := 0; i < 16; i++ {
		_, _ = exec.Command("ip", "rule", "del", "pref", "9010", "fwmark", fmt.Sprint(i+1), "lookup", fmt.Sprint(90+i)).CombinedOutput()
		_, _ = exec.Command("ip", "route", "flush", "table", fmt.Sprint(90+i)).CombinedOutput()
	}
	a.spreadState = ""
}

// routeDev resolves the router-side egress device for a node IP.
func routeDev(nodeIP string) string {
	out, err := exec.Command("ip", "route", "get", nodeIP).CombinedOutput()
	if err != nil {
		return "vcr"
	}
	if f := strings.Fields(string(out)); len(f) > 0 {
		for i, w := range f {
			if w == "dev" && i+1 < len(f) {
				return f[i+1]
			}
		}
	}
	return "vcr"
}

func endpointHost(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	h := u.Hostname()
	if h == "" {
		return "", fmt.Errorf("no host in endpoint")
	}
	if net.ParseIP(h) == nil {
		return "", fmt.Errorf("endpoint host %q is not an IP literal", h)
	}
	return h, nil
}

var _ = bytes.MinRead
