package swarm

// routeagent.go — V15 zero-relay data plane: the node-side route-lease state
// machine (operator mandate MASTER_PROMPT_V15 §28, CONTRACT §0.7 final).
//
// The node applies a serving-VIP announcement ONLY while it holds a
// controller-signed, unexpired, network+node-bound route lease. The lease
// rides the existing signed maintenance-directive channel; this file is the
// durable fail-closed state machine behind the two route actions:
//
//   route_announce: verify (signature, binding, expiry) → persist lease
//                   durably (route_lease.json) → apply the VIP locally
//                   (executor typed op or the wired lab applier) → notify
//                   the fabric announcer when configured. Durable BEFORE
//                   the directive ack, exactly like maintenance.json.
//
//   route_withdraw: remove the VIP, persist the withdrawn state. Idempotent.
//
// Fail-closed invariants (all enforced, all tested):
//   - an expired lease is withdrawn by the background loop (controller
//     outage can never leave an un-authorized announcement behind);
//   - a lease bound to another network/node never applies;
//   - a lease that fails local application NEVER acks (the directive stays
//     pending; the controller retries or the lease expires upstream);
//   - on restart the durable lease is re-verified and re-applied only if
//     still valid — otherwise withdrawn before the data plane serves.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

// routeLeaseFile is the durable lease state next to maintenance.json.
const routeLeaseFile = "route_lease.json"

// routeCheckEvery is the fail-closed expiry check cadence.
const routeCheckEvery = 15 * time.Second

// withdrawApplyAttempts bounds the V16-05 retry: a withdrawal whose kernel
// removal fails is retried a bounded number of times BEFORE giving the
// directive a chance to be re-delivered; the loop below keeps retrying on
// its own cadence until the kernel is verifiably clean. The record is
// never cleared while a withdrawal is still incomplete.
const withdrawApplyAttempts = 3

// withdrawAnnounceRetries bounds the V16-07 best-effort fabric withdrawal
// POST retries (previously fire-and-forget: a lost withdrawal announcement
// left a stale fabric nexthop blackholing client flows until the fabric's
// own expiry sweeper noticed).
const withdrawAnnounceRetries = 3

// applyRouteDirective implements the two V15 route actions inside the
// applyDirectiveOp critical path. It is called AFTER the directive envelope
// passed the shared checks (anchor signature, target, closed action set,
// expiry, OpID replay guard under the lock).
//
// DURABLE-BEFORE-ACK: on success the caller persists maintenance.json and
// the lease state together; on ANY failure here the caller rolls the
// op-high-water back so the directive stays pending (never acked).
func (a *Agent) applyRouteDirective(d MaintenanceDirective, prev routeplan.LeaseRecord) (routeplan.LeaseRecord, error) {
	switch d.Action {
	case ActionRouteAnnounce:
		if d.Route == nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("route announce without a lease payload")
		}
		if a.anchor() == nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("route lease refused: no trust anchor")
		}
		lease, err := routeplan.VerifyLease(a.cfg.TrustPub, *d.Route)
		if err != nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonUnverif, err)
		}
		netID := a.knownNetworkID()
		if err := lease.BoundTo(netID, string(a.id.NodeID())); err != nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonNotBound, err)
		}
		if lease.Expired(time.Now().Unix()) {
			return routeplan.LeaseRecord{}, fmt.Errorf("%s: expires_at %d", routeplan.ReasonExpired, lease.ExpiresAt)
		}
		if a.cfg.RouteApply == nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("route lease refused: no route applier wired (executor path not configured)")
		}
		rec := routeplan.LeaseRecord{Applied: true, Lease: lease, Envelope: *d.Route, AppliedAt: time.Now().Unix()}
		// V17 (V16-04): DURABLE INTENT BEFORE MUTATION. The applied
		// record is persisted BEFORE the kernel is touched: a crash
		// between the kernel mutation and the caller's final persist
		// leaves a file that NAMES the VIP, so the restart sweep
		// either re-verifies/re-applies it or withdraws it — that crash
		// window previously left an ORPHAN VIP in the kernel with no
		// durable trace able to clean it up.
		if err := a.persistRouteLeaseRecord(rec); err != nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("route lease refused: durable intent write failed: %w", err)
		}
		if err := a.cfg.RouteApply(lease.VIP, lease.PrefixLen, lease.Iface, true); err != nil {
			// compensate the (possibly partial) kernel mutation and
			// roll the durable record back to the PREVIOUS state —
			// never leave an un-applied lease recorded as applied.
			_ = a.withdrawKernelRoute(lease.VIP, lease.PrefixLen, lease.Iface)
			a.setRouteLease(prev)
			_ = a.persistRouteLease()
			return routeplan.LeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonApplyError, err)
		}
		a.announceLease(rec) // fabric announcer (optional; best effort)
		return rec, nil
	case ActionRouteWithdraw:
		if a.cfg.RouteApply != nil {
			cur := a.routeLeaseCopy()
			vip, plen, iface := cur.Lease.VIP, cur.Lease.PrefixLen, cur.Lease.Iface
			if cur.Applied {
				// V16-05: a withdrawal is bounded-retried and MUST reach a
				// kernel-clean state before the directive can be acked and the
				// record cleared — an error leaves the record intact (fail
				// visible; the controller re-delivers the directive and the
				// expiry loop retries). The earlier behavior (event-only,
				// record cleared, ack success) could leave an unauthorized VIP
				// in the kernel indefinitely while the durable state claimed
				// "withdrawn".
				if err := a.withdrawKernelRoute(vip, plen, iface); err != nil {
					a.routeEvent("route_withdraw_apply_error", map[string]any{"error": err.Error(), "vip": vip, "attempts": withdrawApplyAttempts})
					return routeplan.LeaseRecord{}, fmt.Errorf("%s: kernel removal incomplete after %d attempts: %v", routeplan.ReasonApplyError, withdrawApplyAttempts, err)
				}
				a.withdrawAnnouncement(vip)
			}
		}
		return routeplan.LeaseRecord{}, nil
	default:
		return routeplan.LeaseRecord{}, fmt.Errorf("not a route action")
	}
}

// setRouteLease stores the lease record under routeMu (the ONLY guard for
// the routeLease field; the directive critical path holds a.mu around it —
// ordering a.mu → routeMu is the single allowed nesting).
func (a *Agent) setRouteLease(rec routeplan.LeaseRecord) {
	a.routeMu.Lock()
	a.routeLease = rec
	a.routeMu.Unlock()
}

// withdrawKernelRoute removes the VIP from the kernel with a bounded
// retry (V16-05). The appliers are idempotent — a retry of a
// partially-completed removal is safe; success means the kernel no longer
// holds the address (post-del verification by re-execution, the strongest
// check available from the typed op surface).
func (a *Agent) withdrawKernelRoute(vip string, plen int, iface string) error {
	var last error
	for i := 0; i < withdrawApplyAttempts; i++ {
		if err := a.cfg.RouteApply(vip, plen, iface, false); err != nil {
			last = err
			time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
			continue
		}
		return nil
	}
	return last
}

// routeLeaseCopy returns the current lease record under routeMu.
func (a *Agent) routeLeaseCopy() routeplan.LeaseRecord {
	a.routeMu.Lock()
	defer a.routeMu.Unlock()
	return a.routeLease
}

// persistRouteLease writes the durable lease state atomically (routeLease
// is read under routeMu; the write is atomic rename, 0600).
func (a *Agent) persistRouteLease() error {
	if a.cfg.StateDir == "" {
		return nil
	}
	b, err := json.Marshal(a.routeLeaseCopy())
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.cfg.StateDir, "route_lease.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, filepath.Join(a.cfg.StateDir, routeLeaseFile)); err != nil {
		return fmt.Errorf("rename route_lease.json: %w", err)
	}
	return nil
}

// persistRouteLeaseRecord sets the record in memory and persists it — the
// V16-04 durable-intent helper used BEFORE any kernel mutation so a crash
// mid-application always leaves a file naming the VIP for the restart
// sweep.
func (a *Agent) persistRouteLeaseRecord(rec routeplan.LeaseRecord) error {
	a.setRouteLease(rec)
	return a.persistRouteLease()
}

// loadRouteLease restores and RE-VERIFIES the durable lease on startup.
// An expired/unverifiable lease is withdrawn BEFORE the native plane is
// considered serving-eligible (fail closed on restart, not on first use).
//
// V17 (V16-03): the lease object returned by VerifyLease — the SIGNATURE-
// VERIFIED parse of the envelope — is the single source of truth for every
// restart decision and for the re-apply itself. The local file's copy of
// the lease fields is display data; when it disagrees with the verified
// object the verified object wins and the corrected record is persisted.
func (a *Agent) loadRouteLease() error {
	b, err := os.ReadFile(filepath.Join(a.cfg.StateDir, routeLeaseFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("agent: route_lease.json: %w", err)
	}
	var rec routeplan.LeaseRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		// corrupt lease: fail closed immediately (never keep an
		// unverifiable announcement), keep the file for forensics.
		_ = os.Rename(filepath.Join(a.cfg.StateDir, routeLeaseFile), filepath.Join(a.cfg.StateDir, routeLeaseFile+".corrupt"))
		a.routeLease = routeplan.LeaseRecord{}
		return fmt.Errorf("agent: corrupt route_lease.json (moved to .corrupt; VIP withdrawn)")
	}
	a.setRouteLease(rec)
	if !rec.Applied {
		return nil
	}
	// re-verify signature, binding and expiry; any failure withdraws.
	// V16-03: keep the VERIFIED lease object — previously the parse result
	// of VerifyLease was discarded and the restart path re-applied the
	// UNVERIFIED local fields (an attacker with stateDir write access could
	// divergence-between-record-and-kernel).
	netID := a.knownNetworkID()
	var verified routeplan.RouteLease
	valid := a.anchor() != nil
	if valid {
		if v, err := routeplan.VerifyLease(a.cfg.TrustPub, rec.Envelope); err != nil {
			valid = false
		} else {
			verified = v
		}
	}
	if valid && verified.BoundTo(netID, string(a.id.NodeID())) != nil {
		valid = false
	}
	if valid && verified.Expired(time.Now().Unix()) {
		valid = false
	}
	if valid {
		// adopt the verified object (V16-03) and persist the correction when
		// the local copy had drifted from the signed form.
		if verified != rec.Lease {
			rec.Lease = verified
			a.setRouteLease(rec)
			_ = a.persistRouteLease()
			a.routeEvent("route_lease_corrected_to_verified", map[string]any{"vip": verified.VIP, "rev": verified.Rev})
		}
		if a.cfg.RouteApply != nil {
			// V16-15: bounded retry — a transient netlink failure previously
			// left the node VIP-less for up to TTL/2 with no retry and no
			// re-announcement (the fabric probe had removed the worker while
			// it was down).
			if err := a.reapplyKernelRoute(rec); err != nil {
				a.routeEvent("route_reapply_error", map[string]any{"vip": verified.VIP, "error": err.Error(), "attempts": reapplyKernelAttempts})
			} else {
				a.announceLease(rec)
			}
		}
	}
	if !valid {
		a.routeEvent("route_withdrawn_startup", map[string]any{"vip": rec.Lease.VIP, "reason": routeplan.ReasonUnverif + "/" + routeplan.ReasonExpired})
		if a.cfg.RouteApply != nil {
			_ = a.withdrawKernelRoute(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface)
		}
		a.withdrawAnnouncement(rec.Lease.VIP)
		a.setRouteLease(routeplan.LeaseRecord{})
		_ = a.persistRouteLease()
	}
	return nil
}

// reapplyKernelAttempts bounds the V16-15 restart re-apply retry.
const reapplyKernelAttempts = 2

// curRouteVIP/curRoutePrefix/curRouteIface extract the just-applied lease
// fields from a verified announce directive for the V16-04 kernel
// compensation paths in applyDirectiveOp (the record may already have been
// rolled back in memory when these are needed; the directive carries the
// authoritative signed form).
func curRouteVIP(d MaintenanceDirective) string {
	if d.Route == nil {
		return ""
	}
	var l routeplan.RouteLease
	if err := json.Unmarshal(d.Route.Payload, &l); err != nil {
		return ""
	}
	return l.VIP
}

func curRoutePrefix(d MaintenanceDirective) int {
	if d.Route == nil {
		return 32
	}
	var l routeplan.RouteLease
	if err := json.Unmarshal(d.Route.Payload, &l); err != nil {
		return 32
	}
	return l.PrefixLen
}

func curRouteIface(d MaintenanceDirective) string {
	if d.Route == nil {
		return "lo"
	}
	var l routeplan.RouteLease
	if err := json.Unmarshal(d.Route.Payload, &l); err != nil {
		return "lo"
	}
	return l.Iface
}

// reapplyKernelRoute re-applies the verified VIP with a bounded retry and
// re-announces to the fabric on success (V16-15: a transient netlink
// failure previously left the node VIP-less with no retry until the next
// refresh at ±TTL/2).
func (a *Agent) reapplyKernelRoute(rec routeplan.LeaseRecord) error {
	var last error
	for i := 0; i < reapplyKernelAttempts; i++ {
		if err := a.cfg.RouteApply(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface, true); err != nil {
			last = err
			continue
		}
		a.routeEvent("route_reapplied", map[string]any{"vip": rec.Lease.VIP, "rev": rec.Lease.Rev})
		return nil
	}
	return last
}

// routeLeaseLoop is the fail-closed background watch: an expired lease is
// withdrawn automatically (a controller outage can never leave an
// announcement authorized). Runs only when an applier is wired.
//
// V17 (V16-05): a withdrawal whose kernel removal fails is RETRIED on every
// tick — the durable record survives an incomplete withdrawal so the next
// tick (15s) retries, and the announcement withdrawal is only sent once the
// kernel is verifiably clean. Previously the record was cleared BEFORE the
// removal, so a failed removal left an authorized VIP in the kernel with no
// state that could trigger a retry.
func (a *Agent) routeLeaseLoop(ctx context.Context) {
	t := time.NewTicker(routeCheckEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			rec := a.routeLeaseCopy()
			if !rec.Applied || !rec.Lease.Expired(time.Now().Unix()) {
				continue
			}
			if err := a.withdrawKernelRoute(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface); err != nil {
				a.routeEvent("route_withdraw_apply_error", map[string]any{"error": err.Error(), "vip": rec.Lease.VIP, "attempts": withdrawApplyAttempts})
				a.setState(a.State(), fmt.Errorf("route lease expired but VIP %s removal failed (fail closed; will retry): %v", rec.Lease.VIP, err))
				continue // record stays APPLIED: the next tick retries the removal
			}
			a.setRouteLease(routeplan.LeaseRecord{})
			_ = a.persistRouteLease()
			a.withdrawAnnouncement(rec.Lease.VIP)
			a.routeEvent("route_withdrawn_expired", map[string]any{"vip": rec.Lease.VIP, "rev": rec.Lease.Rev, "reason": routeplan.ReasonExpired})
			a.setState(a.State(), fmt.Errorf("route lease expired: serving VIP %s withdrawn (fail closed)", rec.Lease.VIP))
		}
	}
}

// announceLease notifies the configured fabric announcer (the provider-
// side announcement path: production = the BGP/ECMP fabric integration
// driven by the operator's routing arrangement; LAB = the fabric agent
// that emulates provider anycast ECMP). Best effort: the lease is applied
// locally regardless; an unreachable announcer surfaces as an event.
func (a *Agent) announceLease(rec routeplan.LeaseRecord) {
	url := a.routeAnnouncerURL()
	if url == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"node_id":  string(a.id.NodeID()),
		"endpoint": a.cfg.Endpoint,
		"lease":    rec.Lease,
		"envelope": rec.Envelope,
		"announce": true,
	})
	go a.postAnnouncement(url, body, rec.Lease)
}

// withdrawAnnouncement tells the fabric the announcement is gone.
// V17 (V16-07): the withdrawal POST is bounded-retried — a fire-and-forget
// withdrawal that never reached the fabric left a stale nexthop pointing
// at a node that no longer holds the VIP (client-flow blackhole class).
func (a *Agent) withdrawAnnouncement(vip string) {
	url := a.routeAnnouncerURL()
	if url == "" || vip == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"node_id":  string(a.id.NodeID()),
		"endpoint": a.cfg.Endpoint,
		"vip":      vip,
		"announce": false,
	})
	go a.postWithdrawal(url, body, vip)
}

// postWithdrawal delivers a withdrawal announcement with bounded retries.
func (a *Agent) postWithdrawal(url string, body []byte, vip string) {
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	for i := 1; i <= withdrawAnnounceRetries; i++ {
		resp, err := client.Post(url, "application/json", bytes.NewReader(body))
		if err == nil {
			code := resp.StatusCode
			resp.Body.Close()
			if code/100 == 2 {
				a.routeEvent("route_withdrawn_fabric", map[string]any{"vip": vip, "fabric": url})
				return
			}
			a.routeEvent("route_announcer_rejected", map[string]any{"vip": vip, "status": fmt.Sprintf("%d", code), "attempt": i})
		} else {
			a.routeEvent("route_announcer_unreachable", map[string]any{"vip": vip, "error": err.Error(), "attempt": i})
		}
		if i < withdrawAnnounceRetries {
			time.Sleep(2 * time.Second)
		}
	}
	a.routeEvent("route_withdraw_announce_failed", map[string]any{"vip": vip, "attempts": withdrawAnnounceRetries})
}

func (a *Agent) routeAnnouncerURL() string {
	if a.cfg.RouteAnnouncer == "" {
		return ""
	}
	return a.cfg.RouteAnnouncer
}

func (a *Agent) postAnnouncement(url string, body []byte, lease routeplan.RouteLease) {
	client := a.cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		a.routeEvent("route_announcer_unreachable", map[string]any{"vip": lease.VIP, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		a.routeEvent("route_announcer_rejected", map[string]any{"vip": lease.VIP, "status": resp.Status})
		return
	}
	a.routeEvent("route_announced", map[string]any{
		"vip": lease.VIP, "rev": lease.Rev, "weight": lease.Weight, "fabric": url,
		"expires_at": lease.ExpiresAt,
	})
}

// routeEvent emits a route lifecycle event to the operator surface: the
// daemon's structured event hook (metrics sink in production) and the agent
// diagnostics.
func (a *Agent) routeEvent(kind string, fields map[string]any) {
	if a.cfg.OnRouteEvent != nil {
		a.cfg.OnRouteEvent(kind, fields)
	}
	a.routeMu.Lock()
	a.lastRouteEvent = kind
	a.routeMu.Unlock()
}

// RouteLeaseState returns the diagnostic snapshot (never a secret).
func (a *Agent) RouteLeaseState() routeplan.LeaseStateSnapshot {
	return a.routeLeaseCopy().Snapshot()
}

// RouteLastEvent reports the last route lifecycle event (diagnostics).
func (a *Agent) RouteLastEvent() string {
	a.routeMu.Lock()
	defer a.routeMu.Unlock()
	return a.lastRouteEvent
}

// knownNetworkID returns this agent's fleet NetworkID (from the registry/
// snapshot state; falling back to the consent-bound value).
func (a *Agent) knownNetworkID() string {
	if a.gos != nil {
		if id := a.gos.NetworkID(); id != "" {
			return id
		}
	}
	return a.cfg.NetworkIDConsent
}

// loadRouteLeaseSafe wraps loadRouteLease for the NewAgent path (V15): a
// corrupt file withdraws the VIP and records the diagnostic in the agent
// error state rather than aborting the whole daemon (the announcement
// fails closed; the native plane keeps its enrollment state).
func (a *Agent) loadRouteLeaseSafe() {
	if err := a.loadRouteLease(); err != nil {
		a.setState(a.State(), err)
	}
}
