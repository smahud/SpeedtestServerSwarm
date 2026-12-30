package control

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// TestNodeClassLiveFleetReconciliation — V59 Part 5.10 mandatory
// classification acceptance, LIVE evidence form.
//
// Mirrors the CURRENT development fleet (members as recorded by the live
// controller membership snapshot 2026-12-30 rev 484: NodeIDs, endpoints,
// roles, health) plus the operator's V59 Part 2 declarations
// (VPS0=H-Node+Controller, VPS1=F-Node 75239, VPS2=F-Node 16143), then
// runs ONE engine tick against the REAL official platform config API
// (read-only passive GET, the ratified V55c/V56 evidence form) and asserts
// the product's own recognition equals the operator's node model:
//
//	VPS0 → hnode / operator_confirmed (no registration — correct)
//	VPS1 → fnode 75239 "LUMAJANG NETWORKS" listed/verified
//	VPS2 → fnode 16143 "AN . NET" listed/verified
//
// Env-guarded (STS_NODE_INTEL_LIVE=1): NEVER part of CI — the platform
// API is an external service; CI runs the deterministic fake-platform
// suite instead. Failure here is recorded honestly, never retried away.
func TestNodeClassLiveFleetReconciliation(t *testing.T) {
	if os.Getenv("STS_NODE_INTEL_LIVE") != "1" {
		t.Skip("live fleet reconciliation: set STS_NODE_INTEL_LIVE=1 (evidence runs only; never CI)")
	}
	api, _, _ := mustAPI(t, t.TempDir())

	// Fleet mirror (live controller membership rev 484, 2026-12-30).
	fleet := []struct {
		id, name, endpoint, role string
		reachable                bool
	}{
		{"n-878cd6ff2a32e6a8b76c0e269f057335", "", "https://speedtest.yapsidarussalam.or.id:8080", "controller+node", true},
		{"n-41c463c2d06460e7cff251881742b4fa", "LUMAJANG NETWORKS", "https://speedtest.lumajangnetworks.my.id:8080", "node", true},
		{"n-d9da0edc1df3399a8c4737151f94a82e", "AN-GROUP", "https://kudus.an-group.my.id:8080", "node", true},
	}
	api.mu.Lock()
	for _, f := range fleet {
		api.members[f.id] = swarm.Member{
			ID: swarm.NodeID(f.id), Name: f.name, Endpoint: f.endpoint,
			Role: f.role, Health: "healthy", Reachable: f.reachable,
			Version: "1.6.0-beta.8", LastSeen: time.Now(),
		}
	}
	api.mu.Unlock()

	// Operator declarations per the V59 Part 2 fleet table.
	for _, d := range []struct{ id, class, sid string }{
		{fleet[0].id, ClassHNode, ""},
		{fleet[1].id, ClassFNode, "75239"},
		{fleet[2].id, ClassFNode, "16143"},
	} {
		if err := api.DeclareClassification(d.id, d.class, d.sid); err != nil {
			t.Fatalf("declare %s: %v", d.id, err)
		}
	}

	// ONE bounded tick against the real official platform API + the
	// production TLS identity prober (NI-03: the ownership binding is part
	// of the live evidence form).
	api.nodeIntelTickAt(context.Background(), NewPlatformHTTP(), NewTLSDialProber(false, 5*time.Second), time.Now())

	// Assert the product's recognition equals the operator's model.
	got := map[string]NodeIntelView{}
	for _, v := range api.NodeIntelViews() {
		got[v.NodeID] = v
	}
	v0, ok := got[fleet[0].id]
	if !ok || v0.Class != ClassHNode || v0.State != ClsStateOperator {
		t.Fatalf("VPS0 must be hnode/operator_confirmed: %+v", v0)
	}
	if v0.ServerID != "" || v0.Listed {
		t.Fatalf("H-Node must carry no registration evidence: %+v", v0)
	}
	if v0.Role != "controller+node" {
		t.Fatalf("administrative role axis must stay separate: %+v", v0)
	}
	v1, ok := got[fleet[1].id]
	if !ok || v1.Class != ClassFNode || v1.ServerID != "75239" || !v1.Listed {
		t.Fatalf("VPS1 must be fnode 75239 listed: %+v", v1)
	}
	if v1.Sponsor != "LUMAJANG NETWORKS" {
		t.Fatalf("VPS1 sponsor evidence: %q", v1.Sponsor)
	}
	v2, ok := got[fleet[2].id]
	if !ok || v2.Class != ClassFNode || v2.ServerID != "16143" || !v2.Listed {
		t.Fatalf("VPS2 must be fnode 16143 listed: %+v", v2)
	}
	if v2.Sponsor != "AN . NET" {
		t.Fatalf("VPS2 sponsor evidence: %q", v2.Sponsor)
	}
	if v1.State == ClsStateConflict || v2.State == ClsStateConflict {
		t.Fatal("duplicate Server ID claims must not occur on the real fleet")
	}
	// NI-03 live evidence: both registered F-Node endpoints must present a
	// CA-valid TLS identity covering their platform-listed hostnames (the
	// ownership binding of the V60 hardening).
	if !v1.TLSVerified || !v2.TLSVerified {
		t.Fatalf("F-Node endpoints must carry verified TLS identity evidence (NI-03): v1=%v v2=%v", v1.TLSVerified, v2.TLSVerified)
	}

	// Evidence artifact: the full runtime node-intelligence inventory.
	enc, _ := json.MarshalIndent(api.NodeIntelViews(), "", " ")
	t.Logf("LIVE-FLEET-NODE-INTEL: %s", enc)
}
