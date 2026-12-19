package swarm

// resume_ack_lifecycle_test.go — AUD-32 regressions (V34 §6.1): the
// listener transition is part of the DURABLE directive application.
// A Resume whose rebind fails (e.g. one of the TCP/UDP ports is busy)
// must be REFUSED as a whole: no ack advance, durable drain state kept,
// controller-visible pending op (retryable). A later retry after the
// port frees must succeed cleanly. These tests exercise the private
// applyDirectiveOp path with an OnDirective hook that simulates the
// native server's Suspend/Resume (the real server path is covered by
// internal/native/failfast_lifecycle_test.go + bind_all_test.go).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// resumeHookAgent builds a v6-style agent whose OnDirective hook
// simulates the daemon's listener supervision: Suspend always works;
// Resume fails while `busy` is true (a foreign process holds a port).
type resumeHookState struct {
	busy     atomic.Bool
	serving  atomic.Bool
	draining atomic.Bool
	resumes  atomic.Int32
	failures atomic.Int32
}

func resumeHookAgent(t *testing.T, dir string, st *resumeHookState) *Agent {
	t.Helper()
	hook := func(d MaintenanceDirective) error {
		switch d.Action {
		case ActionDrain:
			st.serving.Store(false)
			st.draining.Store(true)
			return nil
		case ActionResume:
			st.resumes.Add(1)
			if st.busy.Load() {
				st.failures.Add(1)
				return errSimulatedBusyPort
			}
			st.serving.Store(true)
			st.draining.Store(false)
			return nil
		}
		return nil
	}
	ag := v6TestAgent(t, dir, &AgentConfig{OnDirective: hook})
	return ag
}

var errSimulatedBusyPort = &simBusyError{}

type simBusyError struct{}

func (*simBusyError) Error() string {
	return "simulated: udp bind 127.0.0.1:8080: address already in use"
}

func deliverOp(t *testing.T, ag *Agent, op int64, action string) {
	t.Helper()
	d := MaintenanceDirective{
		OpID:      op,
		NodeID:    string(ag.NodeID()),
		Action:    action,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(10 * time.Minute).Unix(),
	}
	ag.applyDirectiveOp(v6SignDirective(t, v6AnchorKey(t, ag), d))
}

func snapshotAck(t *testing.T, ag *Agent) (applied, opHigh int64, draining bool, lastErr string) {
	t.Helper()
	ag.mu.Lock()
	applied, opHigh, draining = ag.appliedOp, ag.opHigh, ag.draining
	le := ag.lastErr
	ag.mu.Unlock()
	if le != nil {
		lastErr = le.Error()
	}
	return
}

// TestResumeRefusedWhenListenerRebindFails: drain (ok) then resume while
// the port is busy — the whole resume directive is refused: the ack
// high-water does NOT advance, the durable drain state stays, and the
// state error is fail-visible (the controller re-delivers the same op).
func TestResumeRefusedWhenListenerRebindFails(t *testing.T) {
	dir := t.TempDir()
	st := &resumeHookState{}
	st.busy.Store(true) // a foreign process holds the measurement port
	ag := resumeHookAgent(t, dir, st)

	deliverOp(t, ag, 1, ActionDrain)
	if !ag.Draining() {
		t.Fatal("drain directive must apply")
	}
	applied, _, _, _ := snapshotAck(t, ag)
	if applied != 1 {
		t.Fatalf("drain not acked: applied=%d", applied)
	}

	deliverOp(t, ag, 2, ActionResume) // rebind fails (busy)
	applied, opHigh, draining, lastErr := snapshotAck(t, ag)
	if applied != 1 || opHigh != 1 {
		t.Fatalf("refused resume advanced the ack watermark: applied=%d opHigh=%d", applied, opHigh)
	}
	if !draining {
		t.Fatal("refused resume cleared the durable drain state (must be kept)")
	}
	if !strings.Contains(lastErr, "listener transition failed") {
		t.Fatalf("expected fail-visible listener-transition error, got %q", lastErr)
	}
	if !st.draining.Load() {
		t.Fatal("listener must stay suspended after the refused resume")
	}
	// the durable file still says draining=true, applied_op=1
	mf := readMaintenanceFile(t, dir)
	if !mf.Draining || mf.AppliedOp != 1 || mf.OpHigh != 1 {
		t.Fatalf("durable maintenance state diverged: %+v", mf)
	}
}

// TestResumeRetrySucceedsAfterPortFrees: the controller re-delivers the
// SAME OpID after the busy port frees — the retry applies, acks and
// clears drain consistently (recoverable by design).
func TestResumeRetrySucceedsAfterPortFrees(t *testing.T) {
	dir := t.TempDir()
	st := &resumeHookState{}
	st.busy.Store(true)
	ag := resumeHookAgent(t, dir, st)

	deliverOp(t, ag, 1, ActionDrain)
	deliverOp(t, ag, 2, ActionResume) // refused (busy)
	if ag.Draining() != true {
		t.Fatal("precondition: still draining after refused resume")
	}

	st.busy.Store(false)              // the foreign process released the port
	deliverOp(t, ag, 2, ActionResume) // controller retry, SAME OpID
	applied, opHigh, draining, lastErr := snapshotAck(t, ag)
	if applied != 2 || opHigh != 2 {
		t.Fatalf("retry did not advance the ack: applied=%d opHigh=%d (lastErr=%q)", applied, opHigh, lastErr)
	}
	if draining || ag.Draining() {
		t.Fatal("retry resume must clear the drain state")
	}
	if !st.serving.Load() {
		t.Fatal("listener must be serving after the successful retry")
	}
	mf := readMaintenanceFile(t, dir)
	if mf.Draining || mf.AppliedOp != 2 {
		t.Fatalf("durable state inconsistent after retry: %+v", mf)
	}
}

// TestDrainDirectiveStillAcksWithNoListener: with no OnDirective wired
// (control-plane-only agents), drain/resume still apply durably — the
// AUD-32 hook is optional, not a new hard dependency.
func TestDrainDirectiveStillAcksWithNoListener(t *testing.T) {
	dir := t.TempDir()
	ag := v6TestAgent(t, dir, nil)
	deliverOp(t, ag, 5, ActionDrain)
	if !ag.Draining() {
		t.Fatal("drain must apply without a listener hook")
	}
	deliverOp(t, ag, 6, ActionResume)
	if ag.Draining() {
		t.Fatal("resume must apply without a listener hook")
	}
}

func readMaintenanceFile(t *testing.T, dir string) maintenanceFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "maintenance.json"))
	if err != nil {
		t.Fatalf("maintenance.json: %v", err)
	}
	var mf maintenanceFile
	if err := json.Unmarshal(b, &mf); err != nil {
		t.Fatalf("maintenance.json parse: %v", err)
	}
	return mf
}
