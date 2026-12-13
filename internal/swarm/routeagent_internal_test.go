package swarm

// V15 route-lease state machine — internal regression tests. These exercise
// applyDirectiveOp's two route actions, the fail-closed refusals, the
// durable route_lease.json persistence and the restart re-verification.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

type routeApplierRecorder struct {
	mu     chan struct{}
	calls  []string
	failOn bool
}

func (r *routeApplierRecorder) apply(vip string, plen int, iface string, on bool) error {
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

// TestRouteWithdrawFailsVisible (V16-05 regression): a withdrawal whose
// kernel removal keeps failing is NOT acked and does NOT clear the durable
// record — the controller re-delivers and the expiry loop retries. The old
// behavior swallowed the error, cleared the record and acked success,
// leaving an unauthorized VIP in the kernel forever.
func TestRouteWithdrawFailsVisible(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 80, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 600, "net-v15test"))))
	if !ag.RouteLeaseState().Announced {
		t.Fatal("precondition: lease not announced")
	}

	rec.failOn = true // kernel removal keeps failing
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 81, ActionRouteWithdraw, nil))
	if got := ag.appliedWatermark(); got != 80 {
		t.Fatalf("failed withdrawal was acked (watermark %d, want 80)", got)
	}
	if !ag.RouteLeaseState().Announced {
		t.Fatal("failed withdrawal cleared the durable record (no state left to retry from)")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "route_lease.json"))
	var rr routeplan.LeaseRecord
	_ = json.Unmarshal(b, &rr)
	if !rr.Applied {
		t.Fatal("durable record cleared on a failed withdrawal")
	}
	// the bounded retry ran (3 attempts, one applier call each)
	withdrawCalls := 0
	for _, c := range rec.calls {
		if c == "198.51.100.100|del" {
			withdrawCalls++
		}
	}
	if withdrawCalls != withdrawApplyAttempts {
		t.Fatalf("withdraw retry attempts = %d, want %d", withdrawCalls, withdrawApplyAttempts)
	}

	// recovery: the applier heals; the SAME directive re-delivery succeeds
	// and is acked
	rec.failOn = false
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 81, ActionRouteWithdraw, nil))
	if got := ag.appliedWatermark(); got != 81 {
		t.Fatalf("recovered withdrawal not acked: %d", got)
	}
	if ag.RouteLeaseState().Announced {
		t.Fatal("recovered withdrawal left the node announced")
	}
}

// TestRouteWithdrawAnnouncementRetries (V16-07 regression): a fabric
// withdrawal announcement that the fabric REJECTS is retried a bounded
// number of times (previously fire-and-forget — a lost withdrawal left a
// stale fabric nexthop).
func TestRouteWithdrawAnnouncementRetries(t *testing.T) {
	dir := t.TempDir()
	_, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()

	var mu sync.Mutex
	calls := 0
	fabric := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()
		if n < withdrawAnnounceRetries {
			w.WriteHeader(http.StatusInternalServerError) // transient fabric error
			return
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
	ag2.applyDirectiveOp(routeDirective(t, priv, ag2, 90, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag2, now, 600, "net-v15test"))))
	if !ag2.RouteLeaseState().Announced {
		t.Fatal("precondition: lease not announced")
	}
	ag2.applyDirectiveOp(routeDirective(t, priv, ag2, 91, ActionRouteWithdraw, nil))

	// the withdrawal POST must be retried until the fabric accepts it
	deadline := time.Now().Add(30 * time.Second)
	for {
		mu.Lock()
		c := calls
		mu.Unlock()
		if c >= withdrawAnnounceRetries {
			return // retried to success
		}
		if time.Now().After(deadline) {
			t.Fatalf("withdrawal announcement not retried: fabric saw %d calls", c)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestRouteLeaseLoadFailClosed(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	// V17 (V16-03): the SIGNED ENVELOPE is the single source of truth for
	// restart decisions, so the expired lease must be expired IN THE SIGNED
	// FORM (mutating only the local display fields would now be CORRECTED
	// to the verified object, not withdrawn — see
	// TestRouteLeaseLoadAdoptsVerifiedObject below).
	expired := routeLeaseFor(ag, now-1000, 0, "net-v15test")
	expired.ExpiresAt = now - routeplan.LeaseSkewSec - 5
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 60, ActionRouteAnnounce, ptrOf(expired)))
	if ag.RouteLeaseState().Announced {
		t.Fatal("expired lease was announced live (must be refused at application time)")
	}

	// Persist a durable record whose SIGNED envelope is expired: the restart
	// sweep must fail closed (verify → expired → withdraw → clear).
	live := routeLeaseFor(ag, now, 600, "net-v15test")
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 61, ActionRouteAnnounce, ptrOf(live)))
	p := filepath.Join(dir, "route_lease.json")
	b, _ := os.ReadFile(p)
	var rr routeplan.LeaseRecord
	_ = json.Unmarshal(b, &rr)
	// make the SIGNED envelope itself expired: re-sign with a past expiry
	rr.Lease.IssuedAt = now - 1000
	rr.Lease.ExpiresAt = now - routeplan.LeaseSkewSec - 5
	env, err := routeplan.SignLease(priv, rr.Lease)
	if err != nil {
		t.Fatal(err)
	}
	rr.Envelope = env
	b2, _ := json.Marshal(rr)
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

// TestRouteLeaseLoadAdoptsVerifiedObject (V16-03 regression): when the
// durable file's LOCAL lease fields drift from the SIGNED envelope, the
// restart sweep adopts the VERIFIED object (the signature-checked parse),
// persists the correction and re-applies the VERIFIED VIP — never the
// unverified local fields.
func TestRouteLeaseLoadAdoptsVerifiedObject(t *testing.T) {
	dir := t.TempDir()
	ag, priv, rec := routeTestAgent(t, dir, true)
	now := time.Now().Unix()
	// apply a valid lease for VIP A (198.51.100.100)
	ag.applyDirectiveOp(routeDirective(t, priv, ag, 62, ActionRouteAnnounce, ptrOf(routeLeaseFor(ag, now, 3600, "net-v15test"))))
	p := filepath.Join(dir, "route_lease.json")

	// tamper ONLY the local display fields: point them at a different VIP
	// (an attacker with stateDir write access trying to get an unverified
	// address applied)
	b, _ := os.ReadFile(p)
	var rr routeplan.LeaseRecord
	_ = json.Unmarshal(b, &rr)
	rr.Lease.VIP = "203.0.113.99" // local-field drift
	b2, _ := json.Marshal(rr)
	_ = os.WriteFile(p, b2, 0o600)

	rec.calls = nil // restart calls only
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
	// the VERIFIED VIP is what got re-applied, and the record was corrected
	if len(rec.calls) != 1 || rec.calls[0] != "198.51.100.100|add" {
		t.Fatalf("restart re-applied unverified local fields: applier calls = %v", rec.calls)
	}
	if ag2.RouteLeaseState().VIP != "198.51.100.100" {
		t.Fatalf("restart state carries the unverified VIP: %+v", ag2.RouteLeaseState())
	}
	// the correction was persisted durably
	b3, _ := os.ReadFile(p)
	var rr3 routeplan.LeaseRecord
	_ = json.Unmarshal(b3, &rr3)
	if rr3.Lease.VIP != "198.51.100.100" {
		t.Fatalf("corrected record not persisted: %+v", rr3.Lease)
	}
	if ag2.RouteLastEvent() != "route_lease_corrected_to_verified" && ag2.RouteLastEvent() != "route_reapplied" && ag2.RouteLastEvent() != "route_announced" {
		// order of the correction vs reapplied events is not fixed; but a
		// withdrawal-class event means the verified object was rejected
		t.Fatalf("restart produced an unexpected terminal event: %q", ag2.RouteLastEvent())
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
