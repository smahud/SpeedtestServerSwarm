package swarm_test

// Test lifecycle helper for starting swarm agents in tests.
//
// WHY THIS EXISTS: the historical CI failures (main run 47612205577 and
// branch race-job run 47616058141) both failed with
//
//      testing.go: TempDir RemoveAll cleanup: unlinkat .../NNN: directory not empty
//
// in TestControllerMigrationViaPeerGossip, TestV6DirectivePendingUntilAckAcrossRestart
// and TestV6SelfHealthHonestNativeSignal. Root cause (reproduced locally with
// -count=20; leftover dirs contained master_locator.json / agent_state.json):
// the tests spawned `go agent.Run(ctx)` and relied on `defer cancel()` only.
// defer cancel() SIGNALS shutdown but never WAITS for it, while t.Cleanup
// (TempDir RemoveAll) runs immediately after the defers — so the agent's
// internal loops were still persisting state files while the temp dir was
// being removed.
//
// runAgent starts agent.Run in a goroutine and registers a t.Cleanup that
// cancels the context (idempotent with the existing defer cancel() and any
// mid-test explicit cancel()) and then waits for Run to actually return,
// bounded by a generous timeout so a genuine Run hang still surfaces as a
// visible warning instead of silently blocking the suite. Because t.TempDir
// registers its cleanup EARLY (it runs LAST), runAgent's cleanup —
// registered later — runs BEFORE the TempDir removal, closing the race.
// Agent.Run itself joins its four internal loops with a WaitGroup and all
// agent HTTP requests are created with NewRequestWithContext, so Run returns
// promptly after ctx cancellation.

import (
        "context"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// runAgent starts agent.Run(ctx) in a background goroutine and guarantees the
// goroutine has fully exited before t.TempDir()/t.Cleanup state-directory
// removal runs. Call exactly once per started agent; keep the existing
// `defer cancel()` (idempotent) and any explicit mid-test cancel() calls.
//
// V7b hardening (audit follow-up on PR #7): the previous version only WARNED
// (t.Logf) when Run did not exit within 15s and then returned, allowing
// TempDir RemoveAll to proceed while Run could still be writing state — the
// exact lifecycle race V6a intended to eliminate could therefore still
// occur. Now the deadline expiry is a REAL test failure (t.Errorf), and the
// cleanup KEEPS WAITING for the goroutine to exit afterwards no matter what:
// TempDir removal never runs while agent.Run can still write state files.
// A genuinely stuck Run is bounded only by the finite overall
// `go test -timeout` (10m default; CI keeps it finite), which fails the run
// loudly instead of silently bypassing the join.
func runAgent(t *testing.T, agent *swarm.Agent, ctx context.Context, cancel context.CancelFunc) {
        t.Helper()
        done := make(chan struct{})
        go func() {
                defer close(done)
                agent.Run(ctx)
        }()
        t.Cleanup(func() {
                cancel() // idempotent with defer cancel() and any mid-test explicit cancel()
                select {
                case <-done:
                        return // clean join: safe to let TempDir cleanup proceed
                case <-time.After(15 * time.Second):
                        // Deadline expired: this is a REAL failure, not a warning. The
                        // agent lifecycle contract is broken (Run must return promptly
                        // after ctx cancellation — Run joins its four internal loops
                        // with a WaitGroup and all HTTP requests carry the ctx).
                        t.Errorf("agent.Run did not exit within 15s after ctx cancel: leaked live Run goroutine would race TempDir state cleanup")
                }
                // Keep waiting for the ACTUAL goroutine exit regardless of the
                // deadline: TempDir removal must never run while agent.Run can
                // still write state. A truly hung Run blocks here until the finite
                // overall `go test -timeout` fails the run visibly.
                <-done
        })
}
