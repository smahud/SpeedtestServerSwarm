package native

// pongsteer.go — V33 Phase 3: bounded, load-based PONG steering for
// per-CLIENT selection distribution (B2/E5b; operator addendum
// 2026-12-19 §4.2). NOT a per-session mechanism and NOT Objective B:
// a session's payload is still served by the one node the client
// pinned (B3); steering only spreads the client POPULATION across the
// servers the client itself lists, by answering selection probes
// slower when this node is genuinely busy.
//
// Evidence base (all official, stock client):
//   - B2/E5/E5b: server selection ranks candidates by PONG latency
//     only (HELLO delay does not matter); +200 ms on the natural
//     winner made the client choose another listed node.
//   - E0/B2: selection probes are separate short connections
//     (HI + 3-5 PING) that never issue GETIP or any measurement
//     command.
//   - Session latency connections ALWAYS send GETIP before their
//     PINGs (official-client captures d1/c1/f1 x3: `GETIP|PING x5`,
//     `HI|GETIP|PING x5`), so the probe-vs-session discriminator in
//     dispatchCommand keeps steering away from chosen sessions.
//
// Policy (deterministic, bounded, no jitter — V33 Phase 3 rules):
//   - DISABLED unless the operator configures a real capacity
//     reference (main.go: STS_PONG_STEER_CAPACITY_MBPS). Without a
//     valid reference there is no honest "busy" verdict and the
//     policy never invents one (fail-safe no-op).
//   - BUSY when the EWMA of REAL measured serving throughput
//     (main.go capacityTracker over ThroughputTotals) stays at/above
//     70% of the configured capacity for the dwell (5 s).
//   - NOT BUSY again when it stays below 50% for the dwell. The gap
//     between entry and exit is hysteresis: a node hovering around
//     one boundary cannot oscillate delay on/off at probe cadence,
//     and load shed by steering cannot immediately re-admit clients.
//   - While busy, every probe-shaped PING is answered after exactly
//     the E5b-proven 200 ms delay; the PONG payload itself is the
//     true write-time timestamp (no spoofed values, no random
//     jitter, no ranking fabrication, no connection resets).
//   - Steering NEVER touches: established measurement connections
//     (the discriminator), DOWNLOAD/UPLOAD/loss/stat traffic, the
//     UDP LOSS/RECV channel, or the PONG payload.
//
// The caller feeds real rates via Observe (main.go ticks the shared
// capacityTracker every second); Delay() is the per-PING consult.

import (
	"sync"
	"time"
)

const (
	// steerEnterFrac / steerExitFrac bound the hysteresis band around
	// the configured capacity: entry 0.70 (approaching saturation),
	// exit 0.50 (clearly unloaded). Constants, not knobs: they are
	// documented policy, revisable only with load evidence.
	steerEnterFrac = 0.70
	steerExitFrac  = 0.50
	// steerDelay is the bounded response delay for probe-shaped
	// PINGs while busy: the exact magnitude proven to flip official
	// client selection (E5b: +200 ms on the natural winner).
	steerDelay = 200 * time.Millisecond
	// steerDwell is how long the load condition must hold before the
	// busy state flips (1-second Observe cadence => 5 ticks).
	steerDwell = 5 * time.Second
	// steerMaxPongs bounds how many answered PONGs on ONE connection can
	// ever be steered. Official selection probes send 3-5 PINGs (B2/E0);
	// the cap is defense-in-depth so a hypothetical client variant whose
	// measurement lane opened with bare PINGs would still only see a
	// bounded delay on its first pongs.
	steerMaxPongs = 8
)

// PongSteer is the bounded busy-policy consulted on probe-shaped
// PINGs. Construct with NewPongSteer; nil or capacity<=0 disables
// steering entirely (Delay() always 0).
type PongSteer struct {
	mu           sync.Mutex
	capacityMbps float64
	dwell        time.Duration // how long a condition must hold before busy flips (tests shrink it; production steerDwell)
	dl, ul       float64       // latest observed EWMA rates (Mbps)
	busy         bool          // current steering state
	candidate    bool          // the load condition currently holds
	since        time.Time     // when the candidate condition began
}

// NewPongSteer builds the policy around one REAL capacity reference
// (Mbps). capacityMbps <= 0 returns nil-equivalent semantics: a nil
// *PongSteer (main.go never wires one), and a non-nil zero-capacity
// instance also never steers — both are honest fail-safes.
func NewPongSteer(capacityMbps float64) *PongSteer {
	return &PongSteer{capacityMbps: capacityMbps, dwell: steerDwell}
}

// Enabled reports whether a capacity reference exists.
func (p *PongSteer) Enabled() bool {
	return p != nil && p.capacityMbps > 0
}

// Observe folds the latest REAL measured throughput (EWMA Mbps from
// the shared capacityTracker) into the busy policy. Callers must feed
// it periodically (main.go: 1 s); dwell semantics assume that cadence.
func (p *PongSteer) Observe(dlMbps, ulMbps float64) {
	if p == nil || p.capacityMbps <= 0 {
		return
	}
	if dlMbps < 0 {
		dlMbps = 0
	}
	if ulMbps < 0 {
		ulMbps = 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dl, p.ul = dlMbps, ulMbps
	total := dlMbps + ulMbps
	cond := total >= steerEnterFrac*p.capacityMbps
	if !p.busy {
		// entering busy needs the entry threshold held for the dwell
		if cond {
			if !p.candidate {
				p.candidate, p.since = true, time.Now()
			}
			if time.Since(p.since) >= p.dwell {
				p.busy = true
				p.candidate = false
			}
		} else {
			p.candidate = false
		}
		return
	}
	// leaving busy needs the exit threshold (well below entry) held
	// for the dwell: hysteresis prevents oscillation around 70%
	exit := total < steerExitFrac*p.capacityMbps
	if exit {
		if !p.candidate {
			p.candidate, p.since = true, time.Now()
		}
		if time.Since(p.since) >= p.dwell {
			p.busy = false
			p.candidate = false
		}
	} else {
		p.candidate = false
	}
}

// Delay returns the bounded steering delay for one probe-shaped PING
// (0 when not busy, disabled, or nil). The caller sleeps BEFORE
// writing the honest PONG timestamp; the value never varies per
// client (deterministic policy, no jitter).
func (p *PongSteer) Delay() time.Duration {
	if p == nil || p.capacityMbps <= 0 {
		return 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.busy {
		return steerDelay
	}
	return 0
}

// Busy reports the current steering state (observability).
func (p *PongSteer) Busy() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busy
}

// Snapshot returns the current policy state for logging (load
// snapshot + threshold basis — V33 Phase 3 rule 8: record the
// steering reason minimally, no client data).
func (p *PongSteer) Snapshot() (busy bool, dlMbps, ulMbps, capacityMbps float64) {
	if p == nil {
		return false, 0, 0, 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busy, p.dl, p.ul, p.capacityMbps
}
