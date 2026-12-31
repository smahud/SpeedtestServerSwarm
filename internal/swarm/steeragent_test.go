package swarm

// steeragent_test.go — V64 Workstream C regressions: the C-3′ steering
// directive state machine (apply, persist, refuse, withdraw, replay,
// restart fail-closed) — the steer twin of routeagent_internal_test.go.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

type steerApplierRecorder struct {
	calls  []string
	failOn bool
}

func (r *steerApplierRecorder) apply(lease routeplan.SteeringLease, on bool, env *routeplan.LeaseEnvelope) error {
	r.calls = append(r.calls, lease.VIP+"|"+lease.TargetHostname+"|"+strings.ToLower(map[bool]string{true: "add", false: "del"}[on]))
	if r.failOn {
		return os.ErrPermission
	}
	return nil
}

func steerTestAgent(t *testing.T, dir string, withApplier bool) (*Agent, ed25519.PrivateKey, *steerApplierRecorder) {
	t.Helper()
	signer, priv, _ := ed25519.GenerateKey(rand.Reader)
	rec := &steerApplierRecorder{}
	cfg := AgentConfig{
		MasterAPI:        "http://127.0.0.1:1",
		Role:             "node",
		Endpoint:         "https://steer-test.example:8080",
		Version:          "steer-test",
		StateDir:         dir,
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         signer,
		NodeName:         "steer-test",
		NetworkIDConsent: "net-v64test",
		RequireConsent:   func() error { return nil },
	}
	if withApplier {
		cfg.SteerApply = rec.apply
	}
	ag, err := NewAgent(cfg)
	if err != nil {
		t.Fatal(err)
	}
	routeTestKeys[string(ag.NodeID())] = priv
	return ag, priv, rec
}

func steerLeaseFor(ag *Agent, now int64, ttl int64, network string) routeplan.SteeringLease {
	return routeplan.SteeringLease{
		Version:           routeplan.SteeringLeaseVersion,
		NetworkID:         network,
		NodeID:            string(ag.NodeID()),
		TargetHostname:    "speedtest.lumajangnetworks.my.id",
		TargetServerID:    "75239",
		TargetNodeID:      "n-target",
		VIP:               "45.126.249.250",
		TargetIdentityRev: 5,
		TargetIdentitySHA: strings.Repeat("ab", 32),
		TargetDnsTTL:      300,
		TargetDnsObserved: now,
		Transport:         routeplan.TransportFouIPIP,
		Iface:             "tunl0",
		LocalPort:         8080,
		Rev:               1,
		Weight:            2,
		IssuedAt:          now,
		ExpiresAt:         now + ttl,
		Nonce:             routeplan.NewNonce(),
	}
}

func steerDirective(t *testing.T, signer ed25519.PrivateKey, ag *Agent, opID int64, action string, lease *routeplan.SteeringLease) *Signed {
	t.Helper()
	d := MaintenanceDirective{
		OpID: opID, NodeID: string(ag.NodeID()), Action: action,
		IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Add(15 * time.Minute).Unix(),
		Note: "steer-test",
	}
	if lease != nil {
		env, err := routeplan.SignSteering(signer, *lease)
		if err != nil {
			t.Fatal(err)
		}
		d.Route = &env
	}
	b, _ := json.Marshal(d)
	return &Signed{Payload: b, KeyID: "controller", Signature: ed25519.Sign(signer, b)}
}

func TestSteerAnnounceAppliesAndPersists(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := steerTestAgent(t, dir, true)
	now := time.Now().Unix()
	env := steerDirective(t, priv, ag, 10, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test")))
	ag.applyDirectiveOp(env)

	if got := ag.appliedWatermark(); got != 10 {
		t.Fatalf("applied watermark = %d (steer announce not acked durably)", got)
	}
	if len(rec.calls) != 1 || rec.calls[0] != "45.126.249.250|speedtest.lumajangnetworks.my.id|add" {
		t.Fatalf("applier calls = %v", rec.calls)
	}
	if !ag.SteerServingEligible() {
		t.Fatal("steer serving eligibility must be true under a fresh lease")
	}
	st := ag.SteerLeaseState()
	if !st.Announced || st.VIP != "45.126.249.250" {
		t.Fatalf("lease state = %+v", st)
	}
	b, err := os.ReadFile(filepath.Join(dir, "steer_lease.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rr routeplan.SteeringLeaseRecord
	if err := json.Unmarshal(b, &rr); err != nil {
		t.Fatal(err)
	}
	if !rr.Applied || rr.Lease.TargetHostname != "speedtest.lumajangnetworks.my.id" {
		t.Fatalf("durable record = %+v", rr)
	}
}

func ptrSteer(l routeplan.SteeringLease) *routeplan.SteeringLease { return &l }

func TestSteerAnnounceRefusals(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name  string
		build func(ag *Agent, priv ed25519.PrivateKey) *Signed
	}{
		{"no applier wired", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			return steerDirective(t, priv, ag, 11, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test")))
		}},
		{"wrong network binding", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			return steerDirective(t, priv, ag, 12, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-other")))
		}},
		{"wrong worker binding", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			l := steerLeaseFor(ag, now, 600, "net-v64test")
			l.NodeID = "n-someone-else"
			return steerDirective(t, priv, ag, 13, ActionSteerAnnounce, ptrSteer(l))
		}},
		{"expired lease", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			l := steerLeaseFor(ag, now-5000, 900, "net-v64test") // issued+expired long ago
			return steerDirective(t, priv, ag, 14, ActionSteerAnnounce, ptrSteer(l))
		}},
		{"target-stale lease", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			l := steerLeaseFor(ag, now, 600, "net-v64test")
			l.TargetDnsObserved = now - 7200 // observation older than the DNS window
			return steerDirective(t, priv, ag, 15, ActionSteerAnnounce, ptrSteer(l))
		}},
		{"missing envelope", func(ag *Agent, priv ed25519.PrivateKey) *Signed {
			return steerDirective(t, priv, ag, 16, ActionSteerAnnounce, nil)
		}},
	}
	for _, tc := range cases {
		func() {
			dir := t.TempDir()
			ag, priv, _ := steerTestAgent(t, dir, tc.name != "no applier wired")
			env := tc.build(ag, priv)
			ag.applyDirectiveOp(env)
			if got := ag.appliedWatermark(); got != 0 {
				t.Fatalf("%s: refused directive must not advance the watermark (got %d)", tc.name, got)
			}
		}()
	}
}

func TestSteerWithdrawClears(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := steerTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 20, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test"))))
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 21, ActionSteerWithdraw, nil))
	if got := ag.appliedWatermark(); got != 21 {
		t.Fatalf("watermark = %d", got)
	}
	if ag.SteerServingEligible() {
		t.Fatal("withdrawal must clear serving eligibility")
	}
	if len(rec.calls) != 2 || rec.calls[1] != "45.126.249.250|speedtest.lumajangnetworks.my.id|del" {
		t.Fatalf("applier calls = %v", rec.calls)
	}
}

func TestSteerDirectiveReplayGuard(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := steerTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 30, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test"))))
	before := len(rec.calls)
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 30, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test"))))
	if len(rec.calls) != before {
		t.Fatal("replayed steer directive re-applied (replay guard broken)")
	}
}

func TestSteerApplyErrorKeepsDirectivePending(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := steerTestAgent(t, dir, true)
	rec.failOn = true
	now := time.Now().Unix()
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 40, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test"))))
	if got := ag.appliedWatermark(); got != 0 {
		t.Fatalf("failed apply must not advance the watermark (got %d)", got)
	}
}

func TestSteerLoadFailClosed(t *testing.T) {
	dir := t.TempDir()
	ag, priv, _ := steerTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(steerDirective(t, priv, ag, 50, ActionSteerAnnounce, ptrSteer(steerLeaseFor(ag, now, 600, "net-v64test"))))
	// tamper the durable record (a forged VIP for a DIFFERENT target)
	b, err := os.ReadFile(filepath.Join(dir, "steer_lease.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rr routeplan.SteeringLeaseRecord
	if err := json.Unmarshal(b, &rr); err != nil {
		t.Fatal(err)
	}
	rr.Lease.VIP = "203.0.113.66"
	rr.Lease.TargetHostname = "evil.example"
	forged, _ := json.Marshal(rr)
	if err := os.WriteFile(filepath.Join(dir, "steer_lease.json"), forged, 0o600); err != nil {
		t.Fatal(err)
	}
	// restart on the same dir: the record no longer verifies → withdrawn
	ag2, _, rec2 := steerTestAgent(t, dir, true)
	if ag2.SteerServingEligible() {
		t.Fatal("a durable steer record that fails re-verification must NOT stay eligible")
	}
	found := false
	for _, c := range rec2.calls {
		if strings.HasSuffix(c, "|del") {
			found = true
		}
	}
	if !found {
		t.Fatalf("restart must withdraw the unverified steering: calls=%v", rec2.calls)
	}
}
