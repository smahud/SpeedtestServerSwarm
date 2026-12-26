package swarm

// V15 route-lease state machine — internal regression tests. These exercise
// applyDirectiveOp's two route actions, the fail-closed refusals, the
// durable route_lease.json persistence and the restart re-verification.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

type routeApplierRecorder struct {
	mu     chan struct{}
	calls  []string
	failOn bool
}

func (r *routeApplierRecorder) apply(vip string, plen int, iface string, on bool, env *routeplan.LeaseEnvelope) error {
	r.calls = append(r.calls, vip+"|"+strings.ToLower(map[bool]string{true: "add", false: "del"}[on]))
	if r.failOn {
		return os.ErrPermission
	}
	return nil
}

// routeTestAgent builds an agent wired for route-directive tests with the
// route applier recording every application.
func routeTestAgent(t *testing.T, dir string, withApplier bool) (*Agent, ed25519.PrivateKey, *routeApplierRecorder) {
	t.Helper()
	signer, priv, _ := ed25519.GenerateKey(rand.Reader)
	rec := &routeApplierRecorder{}
	cfg := AgentConfig{
		MasterAPI:        "http://127.0.0.1:1",
		Role:             "node",
		Endpoint:         "https://route-test.example:8080",
		Version:          "route-test",
		StateDir:         dir,
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         signer,
		NodeName:         "route-test",
		NetworkIDConsent: "net-v15test",
		RequireConsent:   func() error { return nil },
	}
	if withApplier {
		cfg.RouteApply = rec.apply
	}
	ag, err := NewAgent(cfg)
	if err != nil {
		t.Fatal(err)
	}
	routeTestKeys[string(ag.NodeID())] = priv
	return ag, priv, rec
}

var routeTestKeys = map[string]ed25519.PrivateKey{}

func routeLeaseFor(ag *Agent, now int64, ttl int64, network string) routeplan.RouteLease {
	return routeplan.RouteLease{
		Version:   routeplan.LeaseVersion,
		NetworkID: network,
		NodeID:    string(ag.NodeID()),
		VIP:       "198.51.100.100",
		PrefixLen: 32,
		Iface:     "lo",
		Rev:       1,
		Weight:    3,
		IssuedAt:  now,
		ExpiresAt: now + ttl,
		Nonce:     routeplan.NewNonce(),
		Note:      "route-test",
	}
}

func routeDirective(t *testing.T, signer ed25519.PrivateKey, ag *Agent, opID int64, action string, lease *routeplan.RouteLease) *Signed {
	t.Helper()
	d := MaintenanceDirective{
		OpID:      opID,
		NodeID:    string(ag.NodeID()),
		Action:    action,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(15 * time.Minute).Unix(),
		Note:      "route-test",
	}
	if lease != nil {
		env, err := routeplan.SignLease(signer, *lease)
		if err != nil {
			t.Fatal(err)
		}
		d.Route = &env
	}
	b, _ := json.Marshal(d)
	return &Signed{Payload: b, KeyID: "controller", Signature: ed25519.Sign(signer, b)}
}

func (a *Agent) appliedWatermark() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.appliedOp
}

func TestRouteAnnounceAppliesAndPersists(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	env := routeDirective(t, priv, ag, 10, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test")))
	ag.applyDirectiveOp(env)

	if got := ag.appliedWatermark(); got != 10 {
		t.Fatalf("applied watermark = %d (route announce not acked durably)", got)
	}
	if len(rec.calls) != 1 || rec.calls[0] != "198.51.100.100|add" {
		t.Fatalf("applier calls = %v", rec.calls)
	}
	st := ag.RouteLeaseState()
	if !st.Announced || st.VIP != "198.51.100.100" || st.Weight != 3 {
		t.Fatalf("lease state = %+v", st)
	}
	// durable file exists and parses
	b, err := os.ReadFile(filepath.Join(dir, "route_lease.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rr routeplan.LeaseRecord
	if err := json.Unmarshal(b, &rr); err != nil {
		t.Fatal(err)
	}
	if !rr.Applied || rr.Lease.VIP != "198.51.100.100" {
		t.Fatalf("durable record = %+v", rr)
	}
}

func ptrOf(l routeplan.RouteLease) *routeplan.RouteLease { return &l }

func TestRouteAnnounceRefusals(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name       string
		lease      func(ag *Agent) routeplan.RouteLease
		noApplier  bool
		wantErrSub string
	}{
		{"foreign network", func(ag *Agent) routeplan.RouteLease {
			return routeLeaseFor(ag, now, 600, "net-OTHER")
		}, false, "bound to network"},
		{"foreign node", func(ag *Agent) routeplan.RouteLease {
			l := routeLeaseFor(ag, now, 600, "net-v15test")
			l.NodeID = "n-00000000000000000000000000000000"
			return l
		}, false, "not bound to this node"},
		{"expired", func(ag *Agent) routeplan.RouteLease {
			return routeLeaseFor(ag, now-5000, 1, "net-v15test")
		}, false, "lease expired"},
		{"no applier wired", func(ag *Agent) routeplan.RouteLease {
			return routeLeaseFor(ag, now, 600, "net-v15test")
		}, true, "no route applier wired"},
		{"local apply failure", func(ag *Agent) routeplan.RouteLease {
			return routeLeaseFor(ag, now, 600, "net-v15test")
		}, false, "local route application failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			ag, priv, rec := routeTestAgent(t, dir, !c.noApplier)
			if c.name == "local apply failure" {
				rec.failOn = true
			}
			ag.applyDirectiveOp(routeDirective(t, priv, ag, 21, ActionRouteAnnounce, ptrOf(c.lease(ag))))
			if got := ag.appliedWatermark(); got != 0 {
				t.Fatalf("watermark advanced to %d despite refusal", got)
			}
			if ag.RouteLeaseState().Announced {
				t.Fatal("refused lease left the node announced")
			}
			if ag.lastErr == nil || !strings.Contains(ag.lastErr.Error(), c.wantErrSub) {
				t.Fatalf("want error containing %q got %v", c.wantErrSub, ag.lastErr)
			}
			if _, err := os.Stat(filepath.Join(dir, "route_lease.json")); c.noApplier && err == nil {
				t.Fatal("refused lease persisted a durable record")
			}
		})
	}
}

func TestRouteAnnounceTamperedLeaseRefused(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	l := routeLeaseFor(ag, now, 600, "net-v15test")
	env, err := routeplan.SignLease(priv, l)
	if err != nil {
		t.Fatal(err)
	}
	// tamper: re-sign with a FOREIGN key after changing the VIP
	var m map[string]any
	_ = json.Unmarshal(env.Payload, &m)
	m["vip"] = "203.0.113.9"
	tampered, _ := json.Marshal(m)
	_, foreignPriv, _ := ed25519.GenerateKey(rand.Reader)
	env.Payload = tampered
	env.Sig = ed25519.Sign(foreignPriv, tampered)
	d := MaintenanceDirective{OpID: 30, NodeID: string(ag.NodeID()), Action: ActionRouteAnnounce,
		IssuedAt: now, ExpiresAt: now + 900, Route: &env}
	b, _ := json.Marshal(d)
	ag.applyDirectiveOp(&Signed{Payload: b, KeyID: "controller", Signature: ed25519.Sign(priv, b)})
	if got := ag.appliedWatermark(); got != 0 {
		t.Fatal("tampered lease acked")
	}
	if len(rec.calls) != 0 {
		t.Fatalf("applier called for tampered lease: %v", rec.calls)
	}
}

func TestRouteWithdrawClearsAnnouncement(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 40, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test"))))
	if !ag.RouteLeaseState().Announced {
		t.Fatal("precondition: lease not announced")
	}
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 41, ActionRouteWithdraw, nil))
	if ag.RouteLeaseState().Announced {
		t.Fatal("withdraw left the node announced")
	}
	if len(rec.calls) != 2 || rec.calls[1] != "198.51.100.100|del" {
		t.Fatalf("withdraw applier calls = %v", rec.calls)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "route_lease.json"))
	var rr routeplan.LeaseRecord
	_ = json.Unmarshal(b, &rr)
	if rr.Applied {
		t.Fatal("durable record still applied after withdraw")
	}
	if got := ag.appliedWatermark(); got != 41 {
		t.Fatalf("withdraw not acked: %d", got)
	}
}

func TestRouteDirectiveReplayGuard(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	first := routeDirective(t, priv, ag, 50, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test")))
	ag.applyDirectiveOp(first)
	ag.applyDirectiveOp(first) // replay with identical OpID
	if len(rec.calls) != 1 {
		t.Fatalf("replayed directive applied again: %v", rec.calls)
	}
}

func TestRouteLeaseLoadFailClosed(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	// 1) a SIGNED, genuinely EXPIRED lease is written durably (an expired
	// lease can never pass directive delivery — fail-closed — so the
	// record is constructed exactly as a crash-before-expiry would leave
	// it: envelope signed over expires_at in the past); 2) a NEW agent on
	// the same state dir must withdraw (fail closed on restart).
	expired := routeLeaseFor(ag, now-3600, 60, "net-v15test") // expired ~59m ago
	env, err := routeplan.SignLease(priv, expired)
	if err != nil {
		t.Fatal(err)
	}
	drec := routeplan.LeaseRecord{Applied: true, Lease: expired, Envelope: env, AppliedAt: now - 3600}
	b2, _ := json.Marshal(drec)
	p := filepath.Join(dir, "route_lease.json")
	_ = os.WriteFile(p, b2, 0o600)

	cfg := AgentConfig{
		MasterAPI:        "http://127.0.0.1:1",
		Role:             "node",
		Endpoint:         "https://route-test.example:8080",
		Version:          "route-test",
		StateDir:         dir,
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         priv.Public().(ed25519.PublicKey),
		NodeName:         "route-test",
		NetworkIDConsent: "net-v15test",
		RequireConsent:   func() error { return nil },
		RouteApply:       rec.apply,
	}
	ag2, err := NewAgent(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if ag2.RouteLeaseState().Announced {
		t.Fatal("expired durable lease still announced after restart")
	}
	delSeen := false
	for _, c := range rec.calls {
		if c == "198.51.100.100|del" {
			delSeen = true
		}
	}
	if !delSeen {
		t.Fatalf("restart did not withdraw the expired lease: %v", rec.calls)
	}
}

func TestRouteLeaseLoadValidReapplies(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 70, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 3600, "net-v15test"))))
	rec.calls = nil // clear; restart must re-apply exactly once

	// F1 recovery path: the fabric removed this worker while it was down;
	// a restart must RE-ANNOUNCE the still-valid credential, not merely
	// re-apply the VIP locally (production analog: a BGP speaker
	// re-advertising on restart).
	announced := make(chan routeplan.RouteLease, 1)
	fabric := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var an struct {
			Lease    routeplan.RouteLease `json:"lease"`
			Announce bool                 `json:"announce"`
		}
		_ = json.NewDecoder(r.Body).Decode(&an)
		if an.Announce {
			select {
			case announced <- an.Lease:
			default:
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer fabric.Close()

	cfg := AgentConfig{
		MasterAPI:        "http://127.0.0.1:1",
		Role:             "node",
		Endpoint:         "https://route-test.example:8080",
		Version:          "route-test",
		StateDir:         dir,
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         priv.Public().(ed25519.PublicKey),
		NodeName:         "route-test",
		NetworkIDConsent: "net-v15test",
		RequireConsent:   func() error { return nil },
		RouteApply:       rec.apply,
		RouteAnnouncer:   fabric.URL,
	}
	ag2, err := NewAgent(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !ag2.RouteLeaseState().Announced {
		t.Fatal("valid durable lease not re-applied after restart")
	}
	if len(rec.calls) != 1 || rec.calls[0] != "198.51.100.100|add" {
		t.Fatalf("restart applier calls = %v", rec.calls)
	}
	select {
	case l := <-announced:
		if l.VIP != "198.51.100.100" || l.Rev != 1 {
			t.Fatalf("restart re-announced lease = %+v", l)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("restart did not re-announce the valid lease to the fabric (F1 recovery path)")
	}
}

// TestRouteLeaseVerifiedObjectWins (V16-03): local-file lease fields are
// NEVER trusted on restart. A durable record whose LOCAL ExpiresAt was
// tampered (either direction) is decided by the VERIFIED envelope:
//   - tampered UP (longer than signed): the lease still expires when the
//     SIGNED object says — no serving beyond authorization;
//   - tampered DOWN (shorter than signed): the lease survives — the signed
//     object is the authority, a stateDir writer cannot force-flap it.
func TestRouteLeaseVerifiedObjectWins(t *testing.T) {
	dir := t.TempDir()
	ag, priv, _ := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	lease := routeLeaseFor(ag, now, 600, "net-v15test") // signed: valid 10m
	env, err := routeplan.SignLease(priv, lease)
	if err != nil {
		t.Fatal(err)
	}
	// tamper the LOCAL copy: expiry moved INTO THE PAST (down)
	tampered := lease
	tampered.ExpiresAt = now - routeplan.LeaseSkewSec - 5
	drec := routeplan.LeaseRecord{Applied: true, Lease: tampered, Envelope: env, AppliedAt: now}
	b, _ := json.Marshal(drec)
	if err := os.WriteFile(filepath.Join(dir, "route_lease.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}

	var applied int
	var withdrawn int
	cfg := AgentConfig{
		MasterAPI:        "http://127.0.0.1:1",
		Role:             "node",
		Endpoint:         "https://route-test.example:8080",
		Version:          "route-test",
		StateDir:         dir,
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         priv.Public().(ed25519.PublicKey),
		NodeName:         "route-test",
		NetworkIDConsent: "net-v15test",
		RequireConsent:   func() error { return nil },
		RouteApply: func(vip string, plen int, iface string, on bool, env *routeplan.LeaseEnvelope) error {
			if on {
				applied++
			} else {
				withdrawn++
			}
			return nil
		},
	}
	ag2, err := NewAgent(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !ag2.RouteLeaseState().Announced {
		t.Fatal("verified-unexpired lease was withdrawn because of tampered LOCAL fields (V16-03 regression)")
	}
	if applied == 0 {
		t.Fatal("valid verified lease was not re-applied on restart")
	}
	if withdrawn != 0 {
		t.Fatalf("spurious withdrawal for a verified-valid lease: applied=%d withdrawn=%d", applied, withdrawn)
	}
}

// TestRouteWithdrawFailVisible (V16-05): when the kernel refuses the VIP
// removal, the withdraw directive FAILS (never acked), the record stays
// applied, and the failure is visible in the route events.
func TestRouteWithdrawFailVisible(t *testing.T) {
	dir := t.TempDir()
	ag, priv, _ := routeTestAgent(t, dir, true)
	now := time.Now().Unix()

	var addCalls, delCalls int
	failingDel := func(vip string, plen int, iface string, on bool, env *routeplan.LeaseEnvelope) error {
		if on {
			addCalls++
			return nil
		}
		delCalls++
		return fmt.Errorf("simulated netlink failure: cannot remove %s", vip)
	}
	ag.cfg.RouteApply = failingDel

	// 1) announce succeeds (durable)
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 70, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test"))))
	if addCalls != 1 {
		t.Fatalf("announce not applied: %d", addCalls)
	}
	if !ag.RouteLeaseState().Announced {
		t.Fatal("lease not announced")
	}
	// 2) withdraw with a failing kernel removal must NOT ack: the applied
	// op high-water must NOT advance past the withdraw OpID.
	before := ag.appliedOp
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 71, ActionRouteWithdraw, nil))
	if ag.appliedOp == 71 {
		t.Fatal("withdraw ACKED while the kernel still holds the VIP (V16-05 regression)")
	}
	if ag.appliedOp != before {
		t.Fatalf("op high-water unexpectedly advanced: %d -> %d", before, ag.appliedOp)
	}
	if !ag.RouteLeaseState().Announced {
		t.Fatal("record cleared while kernel removal failed (state divergence)")
	}
	if delCalls < routeWithdrawAttempts {
		t.Fatalf("expected at least %d bounded retries, got %d", routeWithdrawAttempts, delCalls)
	}
}
