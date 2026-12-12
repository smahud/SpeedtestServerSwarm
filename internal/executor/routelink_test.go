package executor

// routelink_test.go — V17 regressions for the typed route op.
//
// V16-06: a disabled (revoked/left) executor must still accept VIP
// REMOVAL ("del") — safety cleanup — while refusing every "add".

import (
	"strings"
	"testing"
)

func TestRouteLinkDisabledAllowsDelRefusesAdd(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	c := f.client()
	if err := c.DisableRequest("revocation test (V16-06)"); err != nil {
		t.Fatal(err)
	}
	// add is refused: a disabled node must never acquire or extend an
	// announcement
	resp, err := c.RouteApply(&RouteLink{Action: "add", VIP: "198.51.100.100", PrefixLen: 32, Iface: "lo"})
	if err == nil && resp.OK {
		t.Fatalf("route ADD must be refused while disabled: %+v", resp)
	}
	if resp != nil && !strings.Contains(resp.Error, "disabled") {
		t.Fatalf("add refusal reason must name the disabled state: %+v", resp)
	}
	// del is ALLOWED: the safety-cleanup path (the old blanket refusal left
	// a revoked node's VIP installed until reboot)
	resp2, err := c.RouteApply(&RouteLink{Action: "del", VIP: "198.51.100.100", PrefixLen: 32, Iface: "lo"})
	if err != nil {
		t.Fatalf("route DEL must be served while disabled: %v", err)
	}
	// the VIP was never installed on the test host: the removal is the
	// IDEMPOTENT success (already absent) — exactly the cleanup semantics
	if !resp2.OK {
		t.Fatalf("route DEL while disabled must succeed idempotently: %+v", resp2)
	}
}
