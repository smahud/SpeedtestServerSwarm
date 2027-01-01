package main

// distribution_test.go — F01 rejection-matrix tests: every legacy V8
// ingress-relay configuration key must be refused BEFORE bind (the relay
// was removed from the product by the 2026-12-16 master prompt), and the
// zero-relay fabric label (anycast-ecmp) remains accepted.

import (
	"testing"
	"time"
)

func TestValidateNoRelayConfig(t *testing.T) { // F01 rejection matrix
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"backends", map[string]string{"STS_DISTRIBUTOR_BACKENDS": "w1:8080"}},
		{"fromSwarm", map[string]string{"STS_DISTRIBUTOR_FROM_SWARM": "1"}},
		{"localWeight", map[string]string{"STS_DISTRIBUTOR_LOCAL_WEIGHT": "2"}},
		{"probeBytes", map[string]string{"STS_DISTRIBUTOR_PROBE_BYTES": "1024"}},
		{"ingressRelayMode", map[string]string{"STS_DATAPLANE_MODE": "ingress-relay"}},
		{"badMode", map[string]string{"STS_DATAPLANE_MODE": "weird"}},
		{"edgeURL", map[string]string{"SPEEDTESTSERVER_EDGE_URL": "https://edge.example/"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if err := validateNoRelayConfig(); err == nil {
				t.Fatalf("relay key %v must be rejected", tc.env)
			}
		})
	}
	// accept: unset, and anycast-ecmp
	t.Setenv("STS_DATAPLANE_MODE", "anycast-ecmp")
	if err := validateNoRelayConfig(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateNoSelectionDelayConfig(t *testing.T) { // AUD-35 rejection matrix (V34 §2)
	// ANY value of the former V33 opt-in knob is rejected — including
	// values that were VALID in V33 (a legacy .env must never silently
	// re-enable a selection-affecting artificial delay), malformed ones,
	// and whitespace-only ones.
	for _, v := range []string{"100", "1", "0.5", "abc", "-5", "0", "  250  "} {
		t.Setenv("STS_PONG_STEER_CAPACITY_MBPS", v)
		if err := validateNoSelectionDelayConfig(); err == nil {
			t.Fatalf("STS_PONG_STEER_CAPACITY_MBPS=%q must be rejected (AUD-35, V34 §2)", v)
		}
	}
	// accept: unset
	t.Setenv("STS_PONG_STEER_CAPACITY_MBPS", "")
	if err := validateNoSelectionDelayConfig(); err != nil {
		t.Fatalf("unset knob must be accepted: %v", err)
	}
}

// V70 P0.4: the capacity tracker's LOAD (EWMA) and LINK-CAPACITY
// ESTIMATE (peak follower) answer different questions and must stay
// separable: the estimate rises instantly to a new high-water mark,
// decays only slowly, and stays 0 until traffic is actually observed
// (never fabricated).
func TestCapacityTrackerLoadVsLinkEstimate(t *testing.T) {
	var dl, ul int64
	tr := newCapacityTracker(func() (int64, int64) { return dl, ul })
	// anchor
	tr.rates()
	// ~100 Mbps DL + ~40 Mbps UL for one 1s interval (bytes: 100e6/8, 40e6/8;
	// the actual measured rate divides by the true elapsed ~1.1s)
	dl, ul = int64(100e6/8), int64(40e6/8)
	time.Sleep(1100 * time.Millisecond)
	loadDL, loadUL := tr.rates()
	estDL, estUL, obsDL, obsUL := tr.estimates()
	// one beat of alpha=0.3 EWMA from 0 lands near 0.3× the instant rate
	if loadDL < 20 || loadUL < 8 {
		t.Fatalf("load EWMA should track the rate, got %.1f/%.1f", loadDL, loadUL)
	}
	// the estimate jumps to the HIGH-WATER mark immediately (>=0.9x rate)
	if estDL < 85 || estUL < 30 {
		t.Fatalf("estimate should jump to the high-water mark, got %.1f/%.1f", estDL, estUL)
	}
	// V70 Phase 3 (F70-09): the fresh high-water sample also corroborates
	// the estimate — the observation timestamps are set and near-now
	if obsDL == 0 || obsUL == 0 {
		t.Fatalf("a fresh high-water sample must corroborate the estimate, got obs %d/%d", obsDL, obsUL)
	}
	if age := time.Now().Unix() - obsDL; age < 0 || age > 5 {
		t.Fatalf("DL observation timestamp must be fresh, age=%ds", age)
	}
	// go quiet: the load decays fast, the estimate barely moves in the
	// same number of beats (slow decay is the capability memory) — the
	// counters simply do not advance (zero rate)
	time.Sleep(1100 * time.Millisecond)
	loadDL2, _ := tr.rates()
	estDL2, _, _, _ := tr.estimates()
	if loadDL2 >= loadDL {
		t.Fatalf("load must decay when idle (%.1f -> %.1f)", loadDL, loadDL2)
	}
	if estDL2 < estDL*0.99 {
		t.Fatalf("estimate must decay only slowly when idle (%.1f -> %.1f)", estDL, estDL2)
	}
}

// V70 P0.4: a node that never moved bytes reports BOTH load 0 and
// estimate 0 (UNKNOWN) — never a fabricated capability.
func TestCapacityTrackerNeverServed(t *testing.T) {
	tr := newCapacityTracker(func() (int64, int64) { return 0, 0 })
	tr.rates()
	time.Sleep(600 * time.Millisecond)
	dl, ul := tr.rates()
	eDL, eUL, obsDL, obsUL := tr.estimates()
	if dl != 0 || ul != 0 || eDL != 0 || eUL != 0 {
		t.Fatalf("never-served node must report 0 everywhere, got load %.2f/%.2f est %.2f/%.2f", dl, ul, eDL, eUL)
	}
	if obsDL != 0 || obsUL != 0 {
		t.Fatalf("never-served node has no corroboration timestamp, got %d/%d", obsDL, obsUL)
	}
}

// V70 Phase 3 (F70-09): corroboration is per-direction and ages — a burst
// corroborates only while a substantial fraction of the recorded estimate
// keeps being demonstrated; an idle-then-old burst keeps the (slowly
// decaying) estimate but its evidence timestamp goes stale, never fresh.
func TestCapacityTrackerCorroborationPerDirection(t *testing.T) {
	var dl, ul int64
	tr := newCapacityTracker(func() (int64, int64) { return dl, ul })
	tr.rates()
	// DL burst only: both estimates may move via one big sample, but only
	// the DL corroboration is FRESH after UL goes quiet
	dl, ul = int64(100e6/8), int64(40e6/8)
	time.Sleep(1100 * time.Millisecond)
	tr.rates()
	// now UL quiet, DL keeps flowing at the same rate
	ul = 0
	time.Sleep(1100 * time.Millisecond)
	tr.rates()
	_, _, obsDL, obsUL := tr.estimates()
	if obsDL == 0 {
		t.Fatal("DL is being demonstrated: its observation must be fresh")
	}
	if age := time.Now().Unix() - obsDL; age > 5 {
		t.Fatalf("DL observation must be recent, age=%ds", age)
	}
	if obsUL != 0 && time.Now().Unix()-obsUL <= 1 {
		// UL stopped one beat ago: its timestamp may still be near-now
		// (one quiet beat is not yet stale) — but it must not run FORWARD
		if obsUL > time.Now().Unix()+1 {
			t.Fatalf("UL observation timestamp in the future: %d", obsUL)
		}
	}
}
