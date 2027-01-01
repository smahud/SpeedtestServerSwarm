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
// fields — never a fabricated number), plus a slowly-decaying high-water
// mark per direction (V70 P0.4): the LINK CAPACITY ESTIMATE, kept strictly
// separate from the EWMA "current load". The two answer different
// questions — "how fast is this node moving bytes RIGHT NOW" (the EWMA)
// and "how fast has this node ever demonstrably moved bytes" (the peak
// follower, which decays only slowly so a capability observed earlier is
// remembered for hours, not lost the moment the node goes idle).
type capacityTracker struct {
	mu     sync.Mutex
	sample func() (dl, ul int64)
	lastDL int64
	lastUL int64
	lastT  time.Time
	dl     float64 // EWMA: CURRENT LOAD (Mbps)
	ul     float64
	peakDL float64 // V70 P0.4: link-capacity ESTIMATE (Mbps), high-water mark
	peakUL float64
	// V70 Phase 3 (F70-09): per-direction evidence freshness — when the
	// recorded estimate was last MATERIALLY CORROBORATED (a sample that
	// rose the high-water mark, or demonstrated at least half of it: the
	// node was recently observed moving a substantial fraction of its
	// recorded capability). Zero = never corroborated (freshness UNKNOWN).
	corroboratedDL time.Time
	corroboratedUL time.Time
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
		// V70 P0.4 link-capacity estimate: rise instantly to a new
		// high-water mark, decay only slowly toward the current rate
		// (decay alpha 0.002 at the 30 s heartbeat cadence ≈ a ~4 h
		// half-life-ish memory; a capability once observed outlives the
		// transfer that proved it). NEVER fabricated: it stays 0 until
		// the node has actually moved bytes.
		const peakDecay = 0.002
		if instDL > t.peakDL {
			t.peakDL = instDL
		} else {
			t.peakDL += peakDecay * (instDL - t.peakDL)
		}
		if instUL > t.peakUL {
			t.peakUL = instUL
		} else {
			t.peakUL += peakDecay * (instUL - t.peakUL)
		}
		// V70 Phase 3 (F70-09): freshness — a sample that rises the
		// high-water mark OR demonstrates at least half of it materially
		// corroborates the recorded estimate (a node currently serving
		// near its recorded capability has fresh evidence; an estimate
		// from an old burst that nothing recent approaches ages out).
		if instDL > t.peakDL*0.5 {
			t.corroboratedDL = now
		}
		if instUL > t.peakUL*0.5 {
			t.corroboratedUL = now
		}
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
	// the peak follower keeps its own honest floor: a capability once
	// observed stays above zero well past the load's decay; it reaches 0
	// only by long decay or never having served.
	if t.peakDL < noiseFloor {
		t.peakDL = 0
	}
	if t.peakUL < noiseFloor {
		t.peakUL = 0
	}
	return t.dl, t.ul
}

// estimates returns the per-direction LINK CAPACITY ESTIMATE (Mbps) with
// the per-direction evidence timestamps (unix seconds of the last material
// corroboration; 0 = never corroborated = freshness UNKNOWN) — the
// slowly-decaying high-water mark of observed throughput (V70 P0.4:
// capability, NOT the current load; 0 = never observed = UNKNOWN, and it
// is never fabricated). V70 Phase 3 (F70-09): the estimate is a
// LOWER-BOUND observation ("this fast has this node demonstrably moved
// bytes"), not a verified maximum; the freshness timestamp lets the
// qualification distinguish fresh evidence from a stale memory.
func (t *capacityTracker) estimates() (linkDL, linkUL float64, observedDL, observedUL int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.corroboratedDL.IsZero() {
		observedDL = t.corroboratedDL.Unix()
	}
	if !t.corroboratedUL.IsZero() {
		observedUL = t.corroboratedUL.Unix()
	}
	return t.peakDL, t.peakUL, observedDL, observedUL
}
