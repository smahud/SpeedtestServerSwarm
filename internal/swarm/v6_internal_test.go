package swarm

// V6 INTERNAL regression tests (F28/F29) — these exercise private members
// directly: applyDirectiveOp's durable-application rollback, nextSeq's
// fail-visible serialization, and the expiry/wrong-node refusals. The
// end-to-end directive flows live in p0_v6_test.go (real heartbeats).

import (
        "crypto/ed25519"
        "crypto/rand"
        "encoding/json"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "testing"
        "time"
)

// v6TestAgent builds an agent wired for directive/sequence tests (no live
// controller needed — applyDirectiveOp is invoked directly).
func v6TestAgent(t *testing.T, dir string, extras *AgentConfig) *Agent {
        t.Helper()
        // generate the controller-side keypair whose public half is the anchor
        _, signer, _ := ed25519.GenerateKey(rand.Reader)
        cfg := AgentConfig{
                MasterAPI:      "http://127.0.0.1:1",
                Role:           "node",
                Endpoint:       "https://v6-internal.example:8080",
                Version:        "v6-internal",
                StateDir:       dir,
                EnrollEvery:    time.Hour,
                GossipEvery:    time.Hour,
                HeartbeatEvery: time.Hour,
                TrustPub:       signer.Public().(ed25519.PublicKey),
                NodeName:       "v6-internal",
                RequireConsent: func() error { return nil },
        }
        if extras != nil {
                if extras.NativeHealthy != nil {
                        cfg.NativeHealthy = extras.NativeHealthy
                }
                if extras.SelfRestart != nil {
                        cfg.SelfRestart = extras.SelfRestart
                }
                if extras.OnDirective != nil {
                        cfg.OnDirective = extras.OnDirective
                }
        }
        ag, err := NewAgent(cfg)
        if err != nil {
                t.Fatal(err)
        }
        v6Keys[string(ag.NodeID())] = signer
        return ag
}

type v6err struct{ s string }

func (e *v6err) Error() string { return e.s }

func v6SignDirective(t *testing.T, signer ed25519.PrivateKey, d MaintenanceDirective) *Signed {
        t.Helper()
        b, err := json.Marshal(d)
        if err != nil {
                t.Fatal(err)
        }
        return &Signed{Payload: b, KeyID: "controller", Signature: ed25519.Sign(signer, b)}
}

// TestV6DirectiveDurableApplicationRollback (F28): when maintenance.json
// cannot be persisted, the directive is NOT applied, NOT acked, and the
// in-memory state rolls back (the controller keeps it pending and
// re-delivers — the retry is the mechanism, verified e2e in p0_v6_test).
func TestV6DirectiveDurableApplicationRollback(t *testing.T) {
        dir := t.TempDir()
        ag := v6TestAgent(t, dir, nil)
        priv := v6AnchorKey(t, ag)

        if err := os.Chmod(dir, 0o500); err != nil {
                t.Skipf("cannot make state dir read-only: %v", err)
        }
        defer os.Chmod(dir, 0o700)
        if probe := filepath.Join(dir, "writable-probe"); os.WriteFile(probe, []byte("x"), 0o600) == nil {
                os.Remove(probe)
                t.Skip("state dir still writable after chmod (running as root?); disk-failure simulation unavailable")
        }
        d := MaintenanceDirective{
                OpID:      7,
                NodeID:    string(ag.NodeID()),
                Action:    ActionDrain,
                IssuedAt:  time.Now().Unix(),
                ExpiresAt: time.Now().Add(10 * time.Minute).Unix(),
        }
        ag.applyDirectiveOp(v6SignDirective(t, priv, d))

        if ag.State() == "draining" {
                t.Fatal("directive applied despite persistence failure (in-memory state must roll back)")
        }
        ag.mu.Lock()
        applied, opHigh, draining := ag.appliedOp, ag.opHigh, ag.draining
        ag.mu.Unlock()
        if applied != 0 || opHigh != 0 || draining {
                t.Fatalf("state advanced despite persistence failure: applied=%d opHigh=%d draining=%v", applied, opHigh, draining)
        }
        if ag.lastErr == nil || !strings.Contains(ag.lastErr.Error(), "durable application failed") {
                t.Fatalf("expected fail-visible durable-application error, got %v", ag.lastErr)
        }
}

// v6AnchorKey returns the controller-side private key whose public half is
// the agent's pinned anchor (registered by v6TestAgent).
var v6Keys = map[string]ed25519.PrivateKey{}

func v6AnchorKey(t *testing.T, ag *Agent) ed25519.PrivateKey {
        t.Helper()
        k, ok := v6Keys[string(ag.id.NodeID())]
        if !ok {
                t.Fatal("no test key for agent (v6TestAgent must register one)")
        }
        return k
}

// TestV6ExpiredDirectiveRefused: a directive past its expiry bound is
// never applied (the controller drops it with an audit event; the node
// protects against late delivery of stale ops).
func TestV6ExpiredDirectiveRefused(t *testing.T) {
        dir := t.TempDir()
        ag := v6TestAgent(t, dir, nil)
        priv := v6AnchorKey(t, ag)
        d := MaintenanceDirective{
                OpID:      11,
                NodeID:    string(ag.NodeID()),
                Action:    ActionDrain,
                IssuedAt:  time.Now().Add(-time.Hour).Unix(),
                ExpiresAt: time.Now().Add(-10 * time.Minute).Unix(),
        }
        ag.applyDirectiveOp(v6SignDirective(t, priv, d))
        ag.mu.Lock()
        applied := ag.appliedOp
        ag.mu.Unlock()
        if applied != 0 {
                t.Fatalf("expired directive applied (appliedOp=%d)", applied)
        }
        if ag.lastErr == nil || !strings.Contains(ag.lastErr.Error(), "expired") {
                t.Fatalf("expected expiry refusal, got %v", ag.lastErr)
        }
}

// TestV6WrongNodeDirectiveRefused: a directive targeted at another node is
// refused even with a valid signature from the controller key.
func TestV6WrongNodeDirectiveRefused(t *testing.T) {
        dir := t.TempDir()
        ag := v6TestAgent(t, dir, nil)
        priv := v6AnchorKey(t, ag)
        d := MaintenanceDirective{
                OpID:      12,
                NodeID:    "n-ffffffffffffffffffffffffffffffff",
                Action:    ActionDrain,
                IssuedAt:  time.Now().Unix(),
                ExpiresAt: time.Now().Add(10 * time.Minute).Unix(),
        }
        ag.applyDirectiveOp(v6SignDirective(t, priv, d))
        ag.mu.Lock()
        applied := ag.appliedOp
        ag.mu.Unlock()
        if applied != 0 {
                t.Fatalf("wrong-node directive applied (appliedOp=%d)", applied)
        }
}

// TestV6NextSeqFailVisible (F29): a failed durable write must FAIL the
// allocation and roll the counter back — the supposedly-durable request is
// never sent. On the pre-V6 source this test fails (error ignored, counter
// advanced).
func TestV6NextSeqFailVisible(t *testing.T) {
        dir := t.TempDir()
        ag := v6TestAgent(t, dir, nil)
        if _, err := ag.nextSeq(); err != nil {
                t.Fatalf("healthy nextSeq must succeed: %v", err)
        }
        if os.Geteuid() == 0 {
                // root bypasses directory permissions: the injection would not
                // fail as designed (root lab, e.g. the operator's VPS-0 lab).
                t.Skip("durable-write failure injection requires a non-root user (chmod 0500 does not block root)")
        }
        if err := os.Chmod(dir, 0o500); err != nil {
                t.Skipf("cannot make state dir read-only (root?): %v", err)
        }
        _, err := ag.nextSeq()
        os.Chmod(dir, 0o700)
        if err == nil {
                t.Fatal("nextSeq must FAIL when the durable write fails (fail visible, request NOT sent)")
        }
        n, err := ag.nextSeq()
        if err != nil {
                t.Fatal(err)
        }
        if n != 2 {
                t.Fatalf("sequence advanced past a failed allocation: got %d, want 2 (rollback)", n)
        }
}

// TestV6NextSeqConcurrentSerialized (F29): the heartbeat and sync loops
// allocate concurrently — every allocation is unique, the durable file
// ends at the maximum, and no tmp-path race corrupts it.
func TestV6NextSeqConcurrentSerialized(t *testing.T) {
        dir := t.TempDir()
        ag := v6TestAgent(t, dir, nil)
        const n = 64
        var mu sync.Mutex
        seen := map[int64]bool{}
        var wg sync.WaitGroup
        for i := 0; i < n; i++ {
                wg.Add(1)
                go func() {
                        defer wg.Done()
                        v, err := ag.nextSeq()
                        if err != nil {
                                t.Error(err)
                                return
                        }
                        mu.Lock()
                        if seen[v] {
                                t.Errorf("duplicate sequence %d allocated", v)
                        }
                        seen[v] = true
                        mu.Unlock()
                }()
        }
        wg.Wait()
        if len(seen) != n {
                t.Fatalf("allocated %d unique sequences, want %d", len(seen), n)
        }
        b, err := os.ReadFile(filepath.Join(dir, "agent_seq.json"))
        if err != nil {
                t.Fatal(err)
        }
        var f struct {
                Seq int64 `json:"seq"`
        }
        if err := json.Unmarshal(b, &f); err != nil {
                t.Fatalf("agent_seq.json corrupt after concurrent writes: %v (%s)", err, b)
        }
        if f.Seq != int64(n) {
                t.Fatalf("durable sequence = %d, want %d", f.Seq, n)
        }
}

// TestV6SelfHealthNativeReadiness (F29): healthy requires enrolled AND
// native-healthy; a dead native plane degrades an enrolled agent.
func TestV6SelfHealthNativeReadiness(t *testing.T) {
        dir := t.TempDir()
        native := true
        ag := v6TestAgent(t, dir, &AgentConfig{NativeHealthy: func() bool { return native }})
        ag.setState("enrolled", nil)
        if got := ag.selfHealth(); got != "healthy" {
                t.Fatalf("selfHealth=%q, want healthy (enrolled + native up)", got)
        }
        native = false
        if got := ag.selfHealth(); got != "degraded" {
                t.Fatalf("selfHealth=%q, want degraded (native down; enrollment alone must not claim healthy)", got)
        }
        ag.mu.Lock()
        ag.draining = true
        ag.mu.Unlock()
        if got := ag.selfHealth(); got != "draining" {
                t.Fatalf("selfHealth=%q, want draining", got)
        }
}
