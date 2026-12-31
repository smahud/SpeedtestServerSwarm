package swarm

// steeragent.go — V64 Workstream C: the node-side C-3′ steering-lease
// state machine (the steer twin of routeagent.go).
//
// The node applies the DNAT-to-local steering ONLY while it holds a
// controller-signed, unexpired, network+worker-bound steering lease whose
// TARGET identity is fresh. The lease rides the same signed maintenance-
// directive channel (steer_announce / steer_withdraw); this file is the
// durable fail-closed state machine:
//
//   steer_announce: verify (signature, worker binding, expiry, target
//                   freshness) → persist steer_lease.json durably → apply
//                   via the privileged applier (executor typed "steerlink"
//                   op in production). Durable BEFORE the directive ack.
//
//   steer_withdraw: remove the DNAT, clear the record. Idempotent.
//
// Fail-closed invariants (the routeagent discipline, verbatim):
//   - an expired lease is withdrawn by the background loop;
//   - a lease bound to another network/worker never applies;
//   - a lease that fails local application NEVER acks (stays pending);
//   - on restart the durable lease is re-verified and re-applied only if
//     still valid — otherwise removed BEFORE the data plane serves.
//
// Target-identity freshness (V64 Workstream A): the lease carries the
// target's DNS observation + identity revision. A lease older than the
// target identity's own freshness window is treated as EXPIRED — a target
// address that DNS may have moved is never served.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// steerLeaseFile is the durable steering-lease state next to
// maintenance.json / route_lease.json.
const steerLeaseFile = "steer_lease.json"

// steerCheckEvery is the fail-closed expiry check cadence (same as the
// route loop).
const steerCheckEvery = 15 * time.Second

// steerWithdrawAttempts / steerWithdrawDelay bound the fail-visible
// removal retry (the V16-05 discipline: a DNAT that cannot be PROVEN
// removed keeps the directive PENDING, never silently acked).
const (
	steerWithdrawAttempts = 3
	steerWithdrawDelay    = 150 * time.Millisecond
)

// TargetFresh reports whether the lease's target-identity observation is
// still inside its DNS freshness window — the EXACT targetid semantics
// (V66 P0-01: worker and controller now share one freshness definition).
//
// V66 corrections to the V64/V65 worker-side gate (the audit finding):
//   - the AUTHORITATIVE TTL is honored EXACTLY when shorter — the old
//     60-second floor let a 1-second-TTL zone stay "fresh" for a minute
//     (padded by the additional skew allowance up to ~360 s: an address
//     DNS may already have moved was still being served);
//   - the DNS freshness window is NOT extended by the lease clock-skew
//     allowance: LeaseSkewSec exists for lease EXPIRY comparison drift,
//     never to stretch a DNS observation beyond its own TTL — a signed
//     lease or record must not resurrect an expired address;
//   - a future-dated observation (clock badly ahead) is rejected, not
//     granted a full window.
func TargetFresh(l routeplan.SteeringLease, now int64) bool {
	if l.TargetDnsObserved <= 0 {
		return false // no observation at all is never fresh
	}
	age := now - l.TargetDnsObserved
	if age < 0 {
		return false // future-dated observation: rejected (fail closed)
	}
	ttl := int64(l.TargetDnsTTL)
	if ttl <= 0 {
		ttl = 300 // unusable TTL: the conservative default window (targetid.DefaultTTLWindow)
	}
	if ttl > 3600 {
		ttl = 3600
	}
	return age <= ttl
}

// applySteerDirective implements the two C-3′ steer actions inside the
// applyDirectiveOp critical path (called AFTER the shared envelope checks).
func (a *Agent) applySteerDirective(d MaintenanceDirective) (routeplan.SteeringLeaseRecord, error) {
	switch d.Action {
	case ActionSteerAnnounce:
		if d.Route == nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("steer announce without a lease payload")
		}
		if a.anchor() == nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("steer lease refused: no trust anchor")
		}
		lease, err := routeplan.VerifySteering(a.cfg.TrustPub, *d.Route)
		if err != nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonUnverif, err)
		}
		netID := a.knownNetworkID()
		if err := lease.BoundTo(netID, string(a.id.NodeID())); err != nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonNotBound, err)
		}
		now := time.Now().Unix()
		if lease.Expired(now) {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: expires_at %d", routeplan.ReasonExpired, lease.ExpiresAt)
		}
		if !TargetFresh(lease, now) {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: target identity observation stale (dns observed_at %d)", routeplan.ReasonExpired, lease.TargetDnsObserved)
		}
		if a.cfg.SteerApply == nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("steer lease refused: no steering applier wired (executor path not configured)")
		}
		if err := a.cfg.SteerApply(lease, true, d.Route); err != nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonApplyError, err)
		}
		return routeplan.SteeringLeaseRecord{
			Applied: true, Lease: lease, Envelope: *d.Route, AppliedAt: now,
		}, nil
	case ActionSteerWithdraw:
		cur := a.steerLeaseCopy()
		if !cur.Applied {
			// nothing locally applied: idempotent no-op success
			return routeplan.SteeringLeaseRecord{}, nil
		}
		if a.cfg.SteerApply == nil {
			return routeplan.SteeringLeaseRecord{}, fmt.Errorf("steer withdraw refused: no steering applier wired")
		}
		var lastErr error
		for attempt := 1; attempt <= steerWithdrawAttempts; attempt++ {
			if err := a.cfg.SteerApply(cur.Lease, false, nil); err != nil {
				lastErr = err
				a.steerEvent("steer_withdraw_apply_error", map[string]any{
					"error": err.Error(), "vip": cur.Lease.VIP, "attempt": attempt,
				})
				time.Sleep(steerWithdrawDelay)
				continue
			}
			return routeplan.SteeringLeaseRecord{}, nil
		}
		return routeplan.SteeringLeaseRecord{}, fmt.Errorf("%s: %s still present after %d attempts: %v",
			routeplan.ReasonWithdrawError, cur.Lease.VIP, steerWithdrawAttempts, lastErr)
	default:
		return routeplan.SteeringLeaseRecord{}, fmt.Errorf("not a steer action")
	}
}

// setSteerLease / steerLeaseCopy / persistSteerLease — the routeMu-guarded
// record accessors (same discipline as the route record: the directive
// critical path holds a.mu around them).
func (a *Agent) setSteerLease(rec routeplan.SteeringLeaseRecord) {
	a.routeMu.Lock()
	a.steerLease = rec
	a.routeMu.Unlock()
}

func (a *Agent) steerLeaseCopy() routeplan.SteeringLeaseRecord {
	a.routeMu.Lock()
	defer a.routeMu.Unlock()
	return a.steerLease
}

func (a *Agent) persistSteerLease() error {
	if a.cfg.StateDir == "" {
		return nil
	}
	b, err := json.Marshal(a.steerLeaseCopy())
	if err != nil {
		return err
	}
	if err := durable.WriteFileAtomic(filepath.Join(a.cfg.StateDir, steerLeaseFile), b, 0o600); err != nil {
		return fmt.Errorf("write steer_lease.json: %w", err)
	}
	return nil
}

// loadSteerLease restores and RE-VERIFIES the durable steering lease on
// startup (fail closed before the data plane serves).
func (a *Agent) loadSteerLease() error {
	b, err := os.ReadFile(filepath.Join(a.cfg.StateDir, steerLeaseFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("agent: steer_lease.json: %w", err)
	}
	var rec routeplan.SteeringLeaseRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		_ = os.Rename(filepath.Join(a.cfg.StateDir, steerLeaseFile), filepath.Join(a.cfg.StateDir, steerLeaseFile+".corrupt"))
		a.setSteerLease(routeplan.SteeringLeaseRecord{})
		a.steerEvent("steer_corrupt_state", map[string]any{"phase": "startup"})
		a.steerStartupReconcile(nil) // V66 P0-06: nothing backs any marked rule
		return fmt.Errorf("agent: corrupt steer_lease.json (moved to .corrupt; steering withdrawn)")
	}
	a.setSteerLease(rec)
	if !rec.Applied {
		// the durable record says never-applied: any MARKED rule still in
		// the kernel is a crash-window leftover by definition (V66 P0-06).
		a.steerStartupReconcile(nil)
		return nil
	}
	// re-verify: signature, binding, expiry, target freshness — the
	// VERIFIED object is the only truth (V16-03 discipline).
	now := time.Now().Unix()
	valid := a.anchor() != nil
	lease := rec.Lease
	if valid {
		if v, err := routeplan.VerifySteering(a.cfg.TrustPub, rec.Envelope); err != nil {
			valid = false
		} else {
			lease = v
		}
	}
	if valid && lease.BoundTo(a.knownNetworkID(), string(a.id.NodeID())) != nil {
		valid = false
	}
	if valid && lease.Expired(now) {
		valid = false
	}
	if valid && !TargetFresh(lease, now) {
		valid = false
	}
	if valid {
		if a.cfg.SteerApply != nil {
			if err := a.cfg.SteerApply(lease, true, &rec.Envelope); err != nil {
				a.steerEvent("steer_reapply_error", map[string]any{"vip": lease.VIP, "error": err.Error()})
				return nil // fail-visible; the self-heal loop retries
			}
			a.steerEvent("steer_reapplied", map[string]any{"vip": lease.VIP, "rev": lease.Rev})
		}
		// V66 P0-06 restart reconciliation: everything MARKED except the
		// live (re-verified, re-applied) lease is a stale leftover.
		a.steerStartupReconcile([]routeplan.SteeringLease{lease})
		return nil
	}
	// invalid on restart: remove before serving (fail closed)
	a.steerEvent("steer_withdrawn_startup", map[string]any{"vip": rec.Lease.VIP, "reason": routeplan.ReasonUnverif + "/" + routeplan.ReasonExpired})
	if a.cfg.SteerApply != nil {
		if err := a.cfg.SteerApply(rec.Lease, false, nil); err != nil {
			a.steerEvent("steer_withdraw_apply_error", map[string]any{"vip": rec.Lease.VIP, "error": err.Error(), "phase": "startup"})
		}
	}
	// V66 P0-06: the withdrawal's exact-spec delete is supplemented by a
	// marker sweep — nothing of ours survives an invalid restart.
	a.steerStartupReconcile(nil)
	a.setSteerLease(routeplan.SteeringLeaseRecord{})
	_ = a.persistSteerLease()
	return nil
}

// steerStartupReconcile runs the executor's restart reconciliation with
// the live keep-set (V66 P0-06): every MARKED C-3′ rule that backs nothing
// in the keep-set is deleted, FOREIGN unmarked rules are never touched.
// No privileged path wired = nothing to reconcile (research posture).
func (a *Agent) steerStartupReconcile(live []routeplan.SteeringLease) {
	if a.cfg.SteerReconcile == nil {
		return
	}
	if err := a.cfg.SteerReconcile(live); err != nil {
		a.steerEvent("steer_reconcile_error", map[string]any{"error": err.Error(), "live": len(live)})
		return
	}
	a.steerEvent("steer_reconciled", map[string]any{"live": len(live), "phase": "startup"})
}

func (a *Agent) loadSteerLeaseSafe() {
	if err := a.loadSteerLease(); err != nil {
		a.setState(a.State(), err)
	}
}

// steerLeaseLoop is the fail-closed background watch (routeLeaseLoop's
// steer twin): an expired or target-stale lease is withdrawn automatically
// — a controller outage never leaves un-authorized target serving behind.
func (a *Agent) steerLeaseLoop(ctx context.Context) {
	t := time.NewTicker(steerCheckEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		rec := a.steerLeaseCopy()
		if !rec.Applied {
			continue
		}
		now := time.Now().Unix()
		if !rec.Lease.Expired(now) && TargetFresh(rec.Lease, now) {
			continue
		}
		reason := routeplan.ReasonExpired
		if !rec.Lease.Expired(now) {
			reason = "target identity stale"
		}
		clean := false
		for attempt := 1; attempt <= steerWithdrawAttempts; attempt++ {
			if err := a.cfg.SteerApply(rec.Lease, false, nil); err != nil {
				a.steerEvent("steer_withdraw_apply_error", map[string]any{"vip": rec.Lease.VIP, "error": err.Error(), "attempt": attempt, "phase": "expiry"})
				time.Sleep(steerWithdrawDelay)
				continue
			}
			clean = true
			break
		}
		if clean {
			a.setSteerLease(routeplan.SteeringLeaseRecord{})
			_ = a.persistSteerLease()
			a.steerEvent("steer_withdrawn_expired", map[string]any{"vip": rec.Lease.VIP, "rev": rec.Lease.Rev, "reason": reason})
			a.setState(a.State(), fmt.Errorf("steer lease expired: C-3' steering for %s withdrawn (fail closed)", rec.Lease.TargetHostname))
		} else {
			a.steerEvent("steer_expiry_withdraw_stuck", map[string]any{"vip": rec.Lease.VIP, "rev": rec.Lease.Rev})
			a.setState(a.State(), fmt.Errorf("steer lease expired but DNAT for %s could not be removed (retrying)", rec.Lease.VIP))
		}
	}
}

// steerEvent emits a steering lifecycle event (metrics sink + diagnostics).
func (a *Agent) steerEvent(kind string, fields map[string]any) {
	if a.cfg.OnSteerEvent != nil {
		a.cfg.OnSteerEvent(kind, fields)
	}
	a.routeMu.Lock()
	a.lastSteerEvent = kind
	a.routeMu.Unlock()
}

// SteerLeaseState returns the diagnostic snapshot (never a secret).
func (a *Agent) SteerLeaseState() routeplan.LeaseStateSnapshot {
	return a.steerLeaseCopy().Snapshot()
}

// SteerLastEvent reports the last steering lifecycle event (diagnostics).
func (a *Agent) SteerLastEvent() string {
	a.routeMu.Lock()
	defer a.routeMu.Unlock()
	return a.lastSteerEvent
}

// SteerServingEligible reports whether this node currently holds an
// ACTIVE C-3′ steering lease (applied + unexpired + target-fresh). The
// C-3' worker-sense of the F02 serving gate: false when no lease is
// applied — the caller must fail closed, never serve a target on its own.
func (a *Agent) SteerServingEligible() bool {
	rec := a.steerLeaseCopy()
	now := time.Now().Unix()
	return rec.Applied && !rec.Lease.Expired(now) && TargetFresh(rec.Lease, now)
}
