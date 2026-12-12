//go:build ignore

// tests/v15/fabric-agent.go — V15/V17 LAB fabric agent.
//
// This program emulates the PROVIDER-SIDE anycast ECMP fabric for the V15
// zero-relay data-plane lab (the role an ISP's ECMP routers play under
// real anycast/BGP). It is LAB-ONLY infrastructure, explicitly NOT a Swarm
// node (mandate §34): it carries NO payload, terminates NO client
// connection and only programs kernel ECMP nexthops from VERIFIED signed
// route leases — exactly like a provider programmed from authorized
// announcements.
//
// Behavior (provider model):
//   - POST /announce  {node_id, endpoint, lease, envelope, announce} — the
//     announcement is accepted ONLY when the embedded lease signature
//     verifies against -trust (the controller public key), the VIP matches
//     -vip, the node binding matches node_id and the lease is unexpired
//     (skew ±300s, same as the swarm control plane). With -probe-src set,
//     the worker must ALSO prove it actually SERVES the VIP (V16-18): the
//     agent probes the VIP service through a dedicated policy-routing
//     table pinned to THAT worker's nexthop (the live ECMP route is never
//     touched — no route flap, established flows keep hashing).
//   - health probing: an announced worker whose data-plane endpoint does
//     not accept TCP connections for -probe-dead consecutive probes is
//     removed from the active nexthop set (provider BFD-like behavior —
//     withdrawal does NOT depend on the Swarm controller, mandate §24).
//   - expiry sweeping (V16-07): an announcement whose SIGNED lease is past
//     expiry+skew is withdrawn on the next probe sweep even if the worker
//     is alive on the underlay (a worker that dropped its local VIP while
//     its announcement lives on must not keep blackholing flows; the node
//     re-announces at TTL/2 while healthy).
//   - route self-healing: every probe sweep compares the kernel route's
//     nexthops with the set the fabric itself would program and repairs
//     any divergence (V16-10: the acceptance path must never depend on a
//     manually-edited route; the fabric re-converges on its own).
//   - POST /pin {"node_id"} / POST /unpin — the LAB-only provider-side
//     single-path control used by the A0 baseline and the mid-session
//     route-change check (G1c): pinning restricts the programmed route to
//     ONE announced worker; the fabric still builds the route itself from
//     its VERIFIED announcements (no manual `ip route` in the acceptance
//     path — V16-10).
//   - ECMP programming: `ip route replace VIP/32` with one weighted
//     nexthop per ACTIVE announced worker (fib per-flow hashing is set on
//     the router by the lab script; the agent only manages nexthops).
//   - GET /state — the evidence view: announcements, health, the pinned
//     worker, the exact route command and its output.
//
// Build: go build -o fabric-agent tests/v15/fabric-agent.go  (this file
// uses the ignore tag so the module build ignores it; the lab script
// builds it explicitly).
package main

import (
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
	// probeSrc, when non-empty, enables the announce-time VIP-service
	// verification (V16-18): probe traffic is forced through the
	// announcing worker via policy routing table probeTable.
	probeSrc string
	// pinned restricts the programmed route to ONE worker (LAB A0/G1c).
	pinned  string
	workers map[string]*workerState
	lastCmd string
	lastOut string
	revis   int
}

// probeTable is the policy-routing table used by the announce-time
// per-worker VIP probe (never the live ECMP route).
const probeTable = "100"

func main() {
	listen := flag.String("listen", "0.0.0.0:8090", "HTTP listen address")
	trustHex := flag.String("trust", "", "controller public key (64 hex) — lease verification anchor")
	vip := flag.String("vip", "198.51.100.100", "the shared serving VIP this fabric routes")
	probeEvery := flag.Duration("probe-every", 2*time.Second, "health probe cadence")
	deadAfter := flag.Int("probe-dead", 2, "consecutive failed probes before nexthop removal")
	probeSrc := flag.String("probe-src", "", "optional router source IP for the announce-time per-worker VIP-service probe (V16-18); empty disables the probe (underlay-only, the legacy behavior)")
	flag.Parse()

	tb, err := hex.DecodeString(strings.TrimSpace(*trustHex))
	if err != nil || len(tb) != ed25519.PublicKeySize {
		fmt.Fprintf(os.Stderr, "fabric-agent: -trust must be 64 hex ed25519 public key\n")
		os.Exit(2)
	}
	a := &agent{trust: ed25519.PublicKey(tb), vip: *vip, deadAfter: *deadAfter, probeSrc: strings.TrimSpace(*probeSrc), workers: map[string]*workerState{}}
	if a.probeSrc != "" {
		// idempotent: a duplicate rule add fails harmlessly
		_ = exec.Command("ip", "rule", "add", "from", a.probeSrc, "to", a.vip+"/32", "lookup", probeTable).Run()
		fmt.Printf("fabric-agent: VIP-service probe ENABLED (src %s, table %s)\n", a.probeSrc, probeTable)
	} else {
		fmt.Printf("fabric-agent: VIP-service probe DISABLED (-probe-src empty; underlay probe only)\n")
	}
	go a.probeLoop(*probeEvery)
	http.HandleFunc("/announce", a.handleAnnounce)
	http.HandleFunc("/pin", a.handlePin)
	http.HandleFunc("/unpin", a.handleUnpin)
	http.HandleFunc("/reweight", a.handleReweight)
	http.HandleFunc("/state", a.handleState)
	fmt.Printf("fabric-agent: listening on %s (vip %s, trust %s…)\n", *listen, *vip, (*trustHex)[:8])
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
	// V16-18: the announcement is accepted only if the worker ACTUALLY
	// serves the VIP — a worker that is alive on the underlay but no
	// longer holds the VIP locally would blackhole every client flow the
	// fabric hashes to it. The probe is deterministic per worker (policy
	// routing through THIS worker) and never flaps the live ECMP route.
	if !a.probeVIPViaNode(nodeIP) {
		a.mu.Lock()
		a.lastOut = "announce rejected: VIP service unreachable via " + nodeIP
		a.mu.Unlock()
		http.Error(w, "VIP service unreachable via announcing worker "+nodeIP+" (the lease is valid but the VIP is not served)", http.StatusForbidden)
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

// handlePin restricts the programmed route to ONE announced worker (the
// LAB single-path control for A0 and the mid-session route-change check;
// the route is still built by the fabric from verified announcements).
func (a *agent) handlePin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		NodeID string `json:"node_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	if _, ok := a.workers[req.NodeID]; !ok {
		a.mu.Unlock()
		http.Error(w, "not an announced worker", http.StatusNotFound)
		return
	}
	a.pinned = req.NodeID
	a.mu.Unlock()
	a.reprogram()
	w.WriteHeader(200)
	fmt.Fprintln(w, "pinned")
}

func (a *agent) handleUnpin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	a.pinned = ""
	a.mu.Unlock()
	a.reprogram()
	w.WriteHeader(200)
	fmt.Fprintln(w, "unpinned")
}

// handleReweight adjusts ONE worker's nexthop weight WITHOUT touching the
// signed lease (a LAB-only provider-side control used by the G1c
// mid-session route-change check: the production-realistic class of route
// change is a REWEIGHT with the same nexthop set — removing a path is the
// G1b degradation class, not a route "change").
func (a *agent) handleReweight(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		NodeID string `json:"node_id"`
		Weight int    `json:"weight"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if req.Weight < 1 || req.Weight > 256 {
		http.Error(w, "weight out of bounds [1..256]", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	ws, ok := a.workers[req.NodeID]
	if !ok {
		a.mu.Unlock()
		http.Error(w, "not an announced worker", http.StatusNotFound)
		return
	}
	ws.Lease.Weight = req.Weight
	a.revis++
	a.mu.Unlock()
	a.reprogram()
	w.WriteHeader(200)
	fmt.Fprintln(w, "reweighted")
}

func (a *agent) handleState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	st := map[string]any{
		"vip":           a.vip,
		"workers":       a.workers,
		"pinned":        a.pinned,
		"vip_probe_src": a.probeSrc,
		"route_command": a.lastCmd,
		"route_output":  a.lastOut,
	}
	a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(st)
}

// probeLoop is the provider-side health watch (BFD-like): a worker whose
// data plane stops accepting TCP connections is dropped from the active
// nexthop set regardless of the Swarm controller's state (mandate §24).
// V17 additions: the expiry sweeper (V16-07 — an announcement past
// lease-expiry+skew is withdrawn even if the underlay is alive) and the
// route self-healing check (V16-10 — the kernel route is compared with
// what the fabric itself would program and repaired on divergence).
func (a *agent) probeLoop(every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for range t.C {
		a.mu.Lock()
		changed := false
		now := time.Now().Unix()
		for id, w := range a.workers {
			// expiry sweep (V16-07)
			if w.Lease.ExpiresAt > 0 && now-w.Lease.ExpiresAt > routeplan.LeaseSkewSec {
				delete(a.workers, id)
				changed = true
				continue
			}
			if probeOK(w.NodeIP) {
				w.Fails = 0
				w.LastOK = now
			} else {
				w.Fails++
				if w.Fails >= a.deadAfter {
					delete(a.workers, id)
					changed = true
				}
			}
		}
		want := a.activeNexthopsLocked()
		a.mu.Unlock()
		if changed {
			a.reprogram()
			continue
		}
		// self-healing (V16-10): repair any divergence between the kernel
		// route and the fabric's own intended nexthop set
		if !sameSet(routeKernelNexthops(a.vip), want) {
			a.reprogram()
		}
	}
}

// activeNexthopsLocked returns the nexthop node IPs the fabric would
// program right now (pinned-aware). Caller holds a.mu.
func (a *agent) activeNexthopsLocked() map[string]bool {
	m := map[string]bool{}
	for id, w := range a.workers {
		if a.pinned != "" && id != a.pinned {
			continue
		}
		m[w.NodeIP] = true
	}
	return m
}

func probeOK(nodeIP string) bool {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(nodeIP, "8080"), 2*time.Second)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// probeVIPViaNode (V16-18): dials the VIP SERVICE through THIS worker's
// nexthop via the dedicated policy-routing table, with the probe traffic
// bound to probeSrc. The live ECMP route is never modified — established
// client flows keep hashing undisturbed. Returns true when disabled
// (legacy underlay-only mode).
func (a *agent) probeVIPViaNode(nodeIP string) bool {
	if a.probeSrc == "" {
		return true
	}
	dev := routeDev(nodeIP)
	_ = exec.Command("ip", "route", "replace", "table", probeTable, a.vip+"/32", "via", nodeIP, "dev", dev).Run()
	d := net.Dialer{Timeout: 3 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(a.probeSrc)}}
	c, err := d.Dial("tcp", net.JoinHostPort(a.vip, "8080"))
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// reprogram builds the ECMP route from the ACTIVE announced workers (the
// pinned worker only when pinned). When no eligible worker is announced,
// the route is REMOVED (the fabric never guesses a default backend —
// honest fail-closed).
func (a *agent) reprogram() {
	a.mu.Lock()
	if a.pinned != "" {
		w, ok := a.workers[a.pinned]
		if !ok {
			a.lastCmd = "(pinned worker absent — VIP route absent)"
			out, _ := exec.Command("ip", "route", "del", a.vip+"/32").CombinedOutput()
			a.lastOut = strings.TrimSpace(string(out))
			a.mu.Unlock()
			return
		}
		dev := routeDev(w.NodeIP)
		args := []string{"route", "replace", a.vip + "/32", "via", w.NodeIP, "dev", dev}
		a.lastCmd = "ip " + strings.Join(args, " ")
		out, err := exec.Command("ip", args...).CombinedOutput()
		if err != nil {
			a.lastOut = "ERROR: " + err.Error() + ": " + strings.TrimSpace(string(out))
		} else {
			a.lastOut = strings.TrimSpace(string(out))
		}
		a.mu.Unlock()
		return
	}
	if len(a.workers) == 0 {
		if a.lastCmd == "(no active announcements — VIP route absent)" {
			a.mu.Unlock()
			return // V17c: idempotent — nothing changed, nothing to flap
		}
		a.lastCmd = "(no active announcements — VIP route absent)"
		out, _ := exec.Command("ip", "route", "del", a.vip+"/32").CombinedOutput()
		a.lastOut = strings.TrimSpace(string(out))
		a.mu.Unlock()
		return
	}
	args := []string{"route", "replace", a.vip + "/32"}
	for _, w := range a.workers {
		dev := routeDev(w.NodeIP)
		args = append(args, "nexthop", "via", w.NodeIP, "dev", dev, "weight", fmt.Sprint(w.Lease.Weight))
	}
	cmd := "ip " + strings.Join(args, " ")
	if cmd == a.lastCmd {
		// V17c idempotence: the route (nexthops AND weights) is exactly what
		// the kernel already has — executing the replace anyway would churn
		// the live route for nothing (every replace rehashes flows).
		a.mu.Unlock()
		return
	}
	a.lastCmd = cmd
	out, err := exec.Command("ip", args...).CombinedOutput()
	if err != nil {
		a.lastOut = "ERROR: " + err.Error() + ": " + strings.TrimSpace(string(out))
	} else {
		a.lastOut = strings.TrimSpace(string(out))
	}
	a.mu.Unlock()
}

// routeKernelNexthops reads the "via <ip>" addresses of the kernel's
// current route for the VIP (route self-healing evidence, V16-10).
func routeKernelNexthops(vip string) map[string]bool {
	m := map[string]bool{}
	out, err := exec.Command("ip", "route", "show", vip+"/32").CombinedOutput()
	if err != nil {
		return m
	}
	f := strings.Fields(string(out))
	for i, w := range f {
		if w == "via" && i+1 < len(f) {
			m[f[i+1]] = true
		}
	}
	return m
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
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
