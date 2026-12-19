package main

// distribution_test.go — F01 rejection-matrix tests: every legacy V8
// ingress-relay configuration key must be refused BEFORE bind (the relay
// was removed from the product by the 2026-12-16 master prompt), and the
// zero-relay fabric label (anycast-ecmp) remains accepted.

import "testing"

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
