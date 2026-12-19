package main

// distribution.go — F01 zero-relay guard + the capacity tracker.
//
// The V8 ingress-relay (single-session multi-node distribution) was REMOVED
// from the product by the 2026-12-16 master prompt (CONTRACT §0.7 final
// target: the zero-relay fabric is the only data plane). Every legacy relay
// configuration key is now REJECTED before bind — honoring any of them
// would re-open payload transit. What remains in this file is:
//
//   - validateNoRelayConfig: the fail-closed rejection matrix (CONFIG_INVALID
//     exit) for STS_DISTRIBUTOR_*, STS_DATAPLANE_MODE=ingress-relay and the
//     cross-endpoint SPEEDTESTSERVER_EDGE_URL handoff;
//   - capacityTracker: REAL measured throughput (EWMA over the native
//     plane's cumulative byte counters) for the heartbeat capacity fields.

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// validateNoRelayConfig rejects every legacy V8 ingress-relay configuration
// key BEFORE bind (F01, zero-relay mandate — CONTRACT §0.7 final target; the
// 2026-12-16 master prompt removes the V8 relay from the product): honoring
// any of these keys would re-open payload transit, so configuring them is
// CONFIG_INVALID, never a warning and never a silent fallback to local.
func validateNoRelayConfig() error {
	for _, k := range []string{
		"STS_DISTRIBUTOR_BACKENDS",
		"STS_DISTRIBUTOR_FROM_SWARM",
		"STS_DISTRIBUTOR_LOCAL_WEIGHT",
		"STS_DISTRIBUTOR_PROBE_BYTES",
	} {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			return fmt.Errorf("%s: the V8 ingress-relay is REMOVED from the product (zero-relay mandate, CONTRACT §0.7); this key is rejected — serve locally or deploy the zero-relay fabric (A1/A2)", k)
		}
	}
	switch m := strings.TrimSpace(os.Getenv("STS_DATAPLANE_MODE")); m {
	case "":
		// unset: classic single-host local service (the operator's
		// pre-fabric migration path; no relay machinery exists anymore)
	case "anycast-ecmp":
		// the zero-relay fabric label (routeplane); accepted
	case "ingress-relay":
		return fmt.Errorf("STS_DATAPLANE_MODE=ingress-relay: the V8 relay is REMOVED from the product (zero-relay mandate)")
	default:
		return fmt.Errorf("STS_DATAPLANE_MODE must be anycast-ecmp (got %q)", m)
	}
	if v := strings.TrimSpace(os.Getenv("SPEEDTESTSERVER_EDGE_URL")); v != "" {
		return fmt.Errorf("SPEEDTESTSERVER_EDGE_URL: the cross-endpoint edge handoff is REMOVED from the product (zero-relay mandate, F01); the daemon serves its own endpoint only")
	}
	return nil
}

// validateNoSelectionDelayConfig enforces AUD-35 (V34 §2, 2026-12-19):
// the V33 bounded PONG-delay steering was REMOVED from the product — an
// artificial delay that influences official-client server selection is
// ranking/latency manipulation, banned in production and in evidence runs
// alike. The former opt-in knob STS_PONG_STEER_CAPACITY_MBPS is therefore
// CONFIG_INVALID for ANY value (including legacy values that were valid in
// V33), so an old .env can never silently re-enable a selection-affecting
// delay. The legitimate capacity telemetry (capacityTracker EWMA feeding
// the heartbeat capacity fields) is NOT affected.
func validateNoSelectionDelayConfig() error {
	if v := strings.TrimSpace(os.Getenv("STS_PONG_STEER_CAPACITY_MBPS")); v != "" {
		return fmt.Errorf("STS_PONG_STEER_CAPACITY_MBPS: artificial PONG-delay steering is REMOVED from the product (AUD-35, V34 §2 — selection manipulation); this key is rejected for any value; remove it from the configuration")
	}
	return nil
}

// capacityTracker converts cumulative byte counters into an EWMA Mbps
// rate pair (REAL measured throughput for the heartbeat capacity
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
