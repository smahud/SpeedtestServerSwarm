package main

// distribution.go — V8 single-session multi-node distribution wiring
// (opt-in). Absent configuration keeps the classic single-node path
// byte-identical.
//
// Environment keys (documented in .env.example; NEVER in the default
// installer templates — the same opt-in discipline as NodeActive):
//
//	STS_DISTRIBUTOR_BACKENDS      comma list, each entry
//	                              [name@]host:port[:weight]
//	                              (weight default 1; at most 8 entries)
//	STS_DISTRIBUTOR_LOCAL_WEIGHT  local engine share (default 1; 0 = local
//	                              serves control/loss only — still the
//	                              terminal fallback when all remotes fail)
//	STS_DISTRIBUTOR_FROM_SWARM    1 = derive ADDITIONAL backends from the
//	                              VERIFIED controller-signed membership
//	                              snapshot (healthy + reachable native
//	                              members), capacity-weighted when they
//	                              report measured DL capacity
//	STS_DISTRIBUTOR_PROBE_BYTES   per-backend capacity probe DOWNLOAD size
//	                              (default 4194304; 0 = health-only)
//
// The distributor rides the NATIVE plane, so it requires role=node or a
// controller with NodeActive=1. Configuring distribution on a
// controller-only daemon is CONFIG_INVALID (fail closed, exit 78).

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// validPort reports whether p is a numeric TCP/UDP port in 1..65535.
func validPort(p string) bool {
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535
}

// STS_DATAPLANE_MODE selects and LOUDLY LABELS the data-plane architecture
// (V15 §29.2: the V8 ingress distributor and the V15 anycast-ecmp final
// mode are DISTINCT operating modes; they may never be silently combined):
//
//	""                (unset)          classic single-node path
//	ingress-relay     V8 INTERMEDIATE  the ingress terminates and relays
//	                                  remote payload (honest labeling;
//	                                  rollback/compatibility baseline)
//	anycast-ecmp      V15 FINAL        per-flow fabric distribution; every
//	                                  worker serves its own connections
//	                                  DIRECTLY (no relay by construction)
//
// Fail-closed rule: configuring the V8 distributor under the final mode is
// CONFIG_INVALID (exit 78) — a relay can never masquerade as the final
// architecture, and the final mode refuses to start with relay backends.
func dataPlaneMode() string {
	switch strings.TrimSpace(os.Getenv("STS_DATAPLANE_MODE")) {
	case "":
		return ""
	case "ingress-relay":
		return "ingress-relay"
	case "anycast-ecmp":
		return "anycast-ecmp"
	default:
		return "invalid"
	}
}

// buildDistribution resolves the distributor configuration. (nil, nil)
// when no distribution key is set (classic path).
func buildDistribution(role string, nodeActive bool, nodeAgent *swarm.Agent, ctrl *control.APIServer) (*native.DistributorConfig, error) {
	raw := strings.TrimSpace(os.Getenv("STS_DISTRIBUTOR_BACKENDS"))
	fromSwarm := strings.TrimSpace(os.Getenv("STS_DISTRIBUTOR_FROM_SWARM")) == "1"
	mode := dataPlaneMode()
	if mode == "invalid" {
		return nil, fmt.Errorf("STS_DATAPLANE_MODE must be ingress-relay or anycast-ecmp (got %q)", strings.TrimSpace(os.Getenv("STS_DATAPLANE_MODE")))
	}
	if mode == "anycast-ecmp" && (raw != "" || fromSwarm) {
		return nil, fmt.Errorf("STS_DATAPLANE_MODE=anycast-ecmp (V15 FINAL, zero-relay) refuses V8 ingress-relay configuration (STS_DISTRIBUTOR_BACKENDS/FROM_SWARM): the relay is prohibited in the final mode")
	}
	if raw == "" && !fromSwarm {
		return nil, nil
	}
	// honest labeling: an explicitly configured distributor IS the V8
	// INTERMEDIATE (ingress-relay) data plane — never the §0.7 final.
	if mode == "ingress-relay" || mode == "" {
		log.Printf("DATAPLANE: V8 ingress-relay INTERMEDIATE mode (STS_DATAPLANE_MODE=%q): remote payload TRANSITS this ingress — this is the CONTRACT §0.6 intermediate, NOT the §0.7 final", mode)
	}
	if role == "controller" && !nodeActive {
		return nil, fmt.Errorf("distribution requires the native plane: use STS_ROLE=node or set NodeActive=1 (controller+node)")
	}
	cfg := &native.DistributorConfig{}
	if raw != "" {
		var err error
		if cfg.Backends, err = parseBackendList(raw); err != nil {
			return nil, err
		}
	}
	if v := strings.TrimSpace(os.Getenv("STS_DISTRIBUTOR_LOCAL_WEIGHT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("STS_DISTRIBUTOR_LOCAL_WEIGHT must be a non-negative integer (got %q)", v)
		}
		cfg.LocalWeight = n
	} else {
		cfg.LocalWeight = 1
	}
	if v := strings.TrimSpace(os.Getenv("STS_DISTRIBUTOR_PROBE_BYTES")); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("STS_DISTRIBUTOR_PROBE_BYTES must be a non-negative integer (got %q)", v)
		}
		cfg.ProbeBytes = n
	} else {
		cfg.ProbeBytes = 4 << 20 // 4 MiB default capacity probe
	}
	if fromSwarm {
		switch {
		case role == "node" && nodeAgent != nil:
			self := nodeAgent.NodeID()
			reg := nodeAgent.Registry()
			cfg.SwarmProvider = func() []native.BackendSpec {
				return swarmBackendSpecs(reg.All(), string(self))
			}
		case ctrl != nil && nodeActive:
			self := ctrl.SelfID()
			cfg.SwarmProvider = func() []native.BackendSpec {
				return swarmBackendSpecs(ctrl.MembersList(), self)
			}
		default:
			return nil, fmt.Errorf("STS_DISTRIBUTOR_FROM_SWARM=1 requires an enrolled node agent (STS_MASTER_API) or a controller+node ingress")
		}
	}
	return cfg, nil
}

// parseBackendList parses "[name@]host:port[:weight]" comma entries. The
// weight (when present) is split off the LAST colon so IPv6 literals
// ("[2001:db8::1]:8080:2") parse correctly; a plain host:port that already
// validates is never treated as carrying a weight.
func parseBackendList(raw string) ([]native.BackendSpec, error) {
	var out []native.BackendSpec
	for _, ent := range strings.Split(raw, ",") {
		ent = strings.TrimSpace(ent)
		if ent == "" {
			continue
		}
		name := ""
		if i := strings.IndexByte(ent, '@'); i >= 0 {
			name = strings.TrimSpace(ent[:i])
			ent = strings.TrimSpace(ent[i+1:])
			if name == "" || len(name) > 64 {
				return nil, fmt.Errorf("distribution backend %q: invalid name", name)
			}
		}
		weight := 1
		if _, _, err := net.SplitHostPort(ent); err != nil {
			// not a plain host:port: try host:port:weight (weight = last colon segment)
			last := strings.LastIndexByte(ent, ':')
			if last < 0 {
				return nil, fmt.Errorf("distribution backend %q: want [name@]host:port[:weight]", ent)
			}
			w, werr := strconv.Atoi(ent[last+1:])
			if werr != nil || w < 1 {
				return nil, fmt.Errorf("distribution backend %q: want [name@]host:port[:weight] (weight >= 1)", ent)
			}
			weight = w
			ent = ent[:last]
			if _, _, err := net.SplitHostPort(ent); err != nil {
				return nil, fmt.Errorf("distribution backend %q: bad host:port (%v)", ent, err)
			}
		}
		if _, port, err := net.SplitHostPort(ent); err != nil || !validPort(port) {
			return nil, fmt.Errorf("distribution backend %q: port must be 1..65535", ent)
		}
		if len(out) >= 8 {
			return nil, fmt.Errorf("distribution: at most 8 static backends")
		}
		out = append(out, native.BackendSpec{Name: name, Addr: ent, Weight: weight})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("STS_DISTRIBUTOR_BACKENDS: no valid entries")
	}
	return out, nil
}

// swarmBackendSpecs derives distribution backends from VERIFIED
// controller-signed member records: healthy, controller-reachable native
// members (node / controller+node), excluding this daemon itself.
// Weights come from each member's REPORTED measured DL capacity when
// present (100 Mbps == +1 share, bounded 1..20), otherwise 1.
func swarmBackendSpecs(members []swarm.Member, self string) []native.BackendSpec {
	var out []native.BackendSpec
	for _, m := range members {
		if string(m.ID) == self || m.Endpoint == "" {
			continue
		}
		if m.Role == "controller" { // controller-only members run no native plane
			continue
		}
		if m.Health != "healthy" && m.Health != "" { // draining/suspect/offline/revoked excluded
			continue
		}
		if !m.Reachable {
			continue
		}
		addr, err := endpointDialAddr(m.Endpoint)
		if err != nil {
			continue
		}
		out = append(out, native.BackendSpec{Name: string(m.ID), Addr: addr, Weight: capacityWeight(m.CapacityDL)})
	}
	return out
}

// endpointDialAddr converts a member's advertised swarm endpoint
// (http(s)://host:port) into the native-plane dial address. The swarm
// surface and the native plane share the same multiplexed port, so the
// endpoint address IS the backend address.
func endpointDialAddr(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" {
		return "", fmt.Errorf("bad endpoint %q", endpoint)
	}
	port := u.Port()
	if port == "" {
		port = "8080"
	}
	return net.JoinHostPort(u.Hostname(), port), nil
}

// capacityWeight maps reported DL capacity (Mbps) to a connection share.
func capacityWeight(capDL float64) int {
	if capDL <= 0 {
		return 1
	}
	w := int(capDL / 100)
	if w < 1 {
		w = 1
	}
	if w > 20 {
		w = 20
	}
	return w
}

// capacityTracker converts cumulative byte counters into an EWMA Mbps
// rate pair (V8 §7: REAL measured throughput for the heartbeat capacity
// fields — never a fabricated number).
type capacityTracker struct {
	mu     sync.Mutex
	sample func() (dl, ul int64)
	lastDL int64
	lastUL int64
	lastT  time.Time
	dl     float64
	ul     float64
}

func newCapacityTracker(sample func() (int64, int64)) *capacityTracker {
	return &capacityTracker{sample: sample}
}

// rates folds the latest counter delta into the EWMA and returns (dl, ul)
// in Mbps. Designed for periodic callers (heartbeat cadence); the first
// call only anchors the baseline and reports zero.
func (t *capacityTracker) rates() (dlMbps, ulMbps float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	curDL, curUL := t.sample()
	now := time.Now()
	if t.lastT.IsZero() {
		t.lastDL, t.lastUL, t.lastT = curDL, curUL, now
		return 0, 0
	}
	dt := now.Sub(t.lastT).Seconds()
	if dt >= 0.5 {
		instDL := float64((curDL-t.lastDL)*8) / dt / 1e6
		instUL := float64((curUL-t.lastUL)*8) / dt / 1e6
		if instDL < 0 {
			instDL = 0 // counters are process-global; a restart resets them
		}
		if instUL < 0 {
			instUL = 0
		}
		const alpha = 0.3
		t.dl += alpha * (instDL - t.dl)
		t.ul += alpha * (instUL - t.ul)
		t.lastDL, t.lastUL, t.lastT = curDL, curUL, now
	}
	// V17 §4.4 honesty floor: sub-noise rates (control-plane bytes drifting
	// through the serving counters — heartbeats, probes, announcements)
	// collapse to exactly 0 instead of decaying forever as microscopic
	// residues like 3e-13 Mbps. A real serving session is orders of
	// magnitude above this floor; an idle node reports 0, never noise.
	const noiseFloor = 0.05 // Mbps
	if t.dl < noiseFloor {
		t.dl = 0
	}
	if t.ul < noiseFloor {
		t.ul = 0
	}
	return t.dl, t.ul
}
