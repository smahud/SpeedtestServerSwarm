package control

// V8 §7 tests: the controller's own member record (NodeActive=1) carries
// REAL measured capacity via UpdateSelfCapacity; MembersList serves the
// controller-authoritative snapshot used to derive distribution backends;
// a controller-only instance (no RegisterSelf) treats self-capacity
// updates as a safe no-op.

import (
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestControllerSelfCapacityAndMembersList(t *testing.T) {
	a, _, _ := newAPI(t)
	if a.SelfID() != "" {
		t.Fatal("controller-only instance must have no self member")
	}
	// no self registered: UpdateSelfCapacity is a safe no-op
	a.UpdateSelfCapacity(100, 50)
	if ms := a.MembersList(); len(ms) != 0 {
		t.Fatalf("controller-only member list must be empty: %+v", ms)
	}

	geo := map[string]string{"NodeName": "ctrl+node", "NodeCity": "Lumajang"}
	if err := a.RegisterSelf("n-abcdef0123456789", "http://127.0.0.1:8080", "test", testEncPub, "", geo); err != nil {
		t.Fatal(err)
	}
	if a.SelfID() != "n-abcdef0123456789" {
		t.Fatalf("SelfID = %q", a.SelfID())
	}
	a.UpdateSelfCapacity(512.5, 128.25)

	ms := a.MembersList()
	if len(ms) != 1 {
		t.Fatalf("MembersList len = %d, want 1", len(ms))
	}
	if ms[0].CapacityDL != 512.5 || ms[0].CapacityUL != 128.25 {
		t.Fatalf("self capacity = %v/%v, want 512.5/128.25", ms[0].CapacityDL, ms[0].CapacityUL)
	}
	if ms[0].Role != "controller+node" || ms[0].Health != "healthy" {
		t.Fatalf("self record = %+v", ms[0])
	}
	_ = swarm.ToSVersion // keep the swarm import aligned with the file's purpose
}
