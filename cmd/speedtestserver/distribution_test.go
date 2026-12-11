package main

// distribution_test.go — V8 wiring unit tests: backend list parsing
// (including IPv6 and weight forms), swarm-derived backend eligibility,
// endpoint dial-address conversion, capacity weighting and the EWMA
// capacity tracker.

import (
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestParseBackendList(t *testing.T) {
	got, err := parseBackendList("45.126.249.250:8080, vps0@speedtest.yapsidarussalam.or.id:8080:3, [2001:db8::1]:8080, [2001:db8::2]:8080:2")
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name   string
		addr   string
		weight int
	}{
		{"", "45.126.249.250:8080", 1},
		{"vps0", "speedtest.yapsidarussalam.or.id:8080", 3},
		{"", "[2001:db8::1]:8080", 1},
		{"", "[2001:db8::2]:8080", 2},
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Addr != w.addr || got[i].Weight != w.weight {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], w)
		}
	}
	for _, bad := range []string{
		"no-port",
		"host:port:zero:0", // weight 0 refused
		"1.2.3.4:notaport",
		"@named:8080", // empty name
		",,",
	} {
		if _, err := parseBackendList(bad); err == nil {
			t.Errorf("parseBackendList(%q) must fail", bad)
		}
	}
}

func TestEndpointDialAddr(t *testing.T) {
	cases := map[string]string{
		"http://45.126.249.250:8080":   "45.126.249.250:8080",
		"https://vps.example.com:8080": "vps.example.com:8080",
		"http://vps.example.com":       "vps.example.com:8080", // default port
	}
	for in, want := range cases {
		got, err := endpointDialAddr(in)
		if err != nil || got != want {
			t.Errorf("endpointDialAddr(%q) = %q,%v want %q", in, got, err, want)
		}
	}
	if _, err := endpointDialAddr("::::"); err == nil {
		t.Error("garbage endpoint must fail")
	}
}

func TestCapacityWeight(t *testing.T) {
	cases := map[float64]int{0: 1, -5: 1, 50: 1, 100: 1, 250: 2, 500: 5, 5000: 20}
	for in, want := range cases {
		if got := capacityWeight(in); got != want {
			t.Errorf("capacityWeight(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestSwarmBackendSpecs(t *testing.T) {
	self := "n-self000000000000"
	members := []swarm.Member{
		{ID: "n-self000000000000", Endpoint: "http://127.0.0.1:8080", Role: "node", Health: "healthy", Reachable: true},                 // self: excluded
		{ID: "n-ctrl000000000000", Endpoint: "http://127.0.0.2:8080", Role: "controller", Health: "healthy", Reachable: true},           // controller-only: excluded
		{ID: "n-drain00000000000", Endpoint: "http://127.0.0.3:8080", Role: "node", Health: "draining", Reachable: true},                // draining: excluded
		{ID: "n-unreach0000000000", Endpoint: "http://127.0.0.4:8080", Role: "node", Health: "healthy", Reachable: false},               // unreachable: excluded
		{ID: "n-ok00000000000000", Endpoint: "http://10.0.0.1:8080", Role: "node", Health: "healthy", Reachable: true, CapacityDL: 250}, // eligible: weight 2
		{ID: "n-ok20000000000000", Endpoint: "http://10.0.0.2:8080", Role: "controller+node", Health: "healthy", Reachable: true},       // eligible: weight 1
		{ID: "n-noep0000000000000", Role: "node", Health: "healthy", Reachable: true},                                                   // no endpoint: excluded
	}
	specs := swarmBackendSpecs(members, self)
	if len(specs) != 2 {
		t.Fatalf("derived %d specs, want 2: %+v", len(specs), specs)
	}
	byAddr := map[string]int{}
	for _, s := range specs {
		byAddr[s.Addr] = s.Weight
	}
	if byAddr["10.0.0.1:8080"] != 2 || byAddr["10.0.0.2:8080"] != 1 {
		t.Fatalf("weights: %+v", byAddr)
	}
}

func TestCapacityTrackerEWMA(t *testing.T) {
	var dl, ul int64
	tr := newCapacityTracker(func() (int64, int64) { return dl, ul })
	// first call anchors the baseline
	if d, u := tr.rates(); d != 0 || u != 0 {
		t.Fatalf("first call must report zero, got %v/%v", d, u)
	}
	dl, ul = 100*125000, 50*125000 // 100 Mbps / 50 Mbps over one second
	time.Sleep(1100 * time.Millisecond)
	d, u := tr.rates()
	if d < 20 || u < 10 { // EWMA alpha=0.3 pulls toward the instantaneous rate
		t.Fatalf("EWMA too cold: dl=%v ul=%v (want >=20/>=10)", d, u)
	}
	if d > 110 || u > 60 {
		t.Fatalf("EWMA overshoot: dl=%v ul=%v", d, u)
	}
	// negative deltas (counter reset) must never produce negative rates
	dl, ul = 0, 0
	time.Sleep(600 * time.Millisecond)
	if d, u := tr.rates(); d < 0 || u < 0 {
		t.Fatalf("negative EWMA after reset: %v/%v", d, u)
	}
}
