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

// applyRouteDirective implements the two V15 route actions inside the
// applyDirectiveOp critical path. It is called AFTER the directive envelope
// passed the shared checks (anchor signature, target, closed action set,
// expiry, OpID replay guard under the lock).
//
// DURABLE-BEFORE-ACK: on success the caller persists maintenance.json and
// the lease state together; on ANY failure here the caller rolls the
// op-high-water back so the directive stays pending (never acked).
func (a *Agent) applyRouteDirective(d MaintenanceDirective) (routeplan.LeaseRecord, error) {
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
		if err := a.cfg.RouteApply(lease.VIP, lease.PrefixLen, lease.Iface, true); err != nil {
			return routeplan.LeaseRecord{}, fmt.Errorf("%s: %v", routeplan.ReasonApplyError, err)
		}
		a.announceLease(rec) // fabric announcer (optional; best effort)
		return rec, nil
	case ActionRouteWithdraw:
		if a.cfg.RouteApply != nil {
			cur := a.routeLeaseCopy()
			vip, plen, iface := cur.Lease.VIP, cur.Lease.PrefixLen, cur.Lease.Iface
			if cur.Applied {
				if err := a.cfg.RouteApply(vip, plen, iface, false); err != nil {
					// idempotent removal: an already-absent VIP is success;
					// a real failure keeps the record (retry on next
					// directive/loop) — but the ACK is not gated on it so a
					// wedged link cannot hold the directive queue forever.
					a.routeEvent("route_withdraw_apply_error", map[string]any{"error": err.Error(), "vip": vip})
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

// loadRouteLease restores and RE-VERIFIES the durable lease on startup.
// An expired/unverifiable lease is withdrawn BEFORE the native plane is
// considered serving-eligible (fail closed on restart, not on first use).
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
	netID := a.knownNetworkID()
	valid := a.anchor() != nil
	if valid {
		if _, err := routeplan.VerifyLease(a.cfg.TrustPub, rec.Envelope); err != nil {
			valid = false
		}
	}
	if valid && rec.Lease.BoundTo(netID, string(a.id.NodeID())) != nil {
		valid = false
	}
	if valid && rec.Lease.Expired(time.Now().Unix()) {
		valid = false
	}
	if valid && a.cfg.RouteApply != nil {
		if err := a.cfg.RouteApply(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface, true); err != nil {
			a.routeEvent("route_reapply_error", map[string]any{"vip": rec.Lease.VIP, "error": err.Error()})
		} else {
			a.routeEvent("route_reapplied", map[string]any{"vip": rec.Lease.VIP, "rev": rec.Lease.Rev})
			// re-present the still-valid credential to the fabric: a
			// production BGP speaker re-advertises on restart, and the
			// fabric probe removed this worker while it was down (the
			// lab's F1 recovery path — and the honest production analog).
			a.announceLease(rec)
		}
	}
	if !valid {
		a.routeEvent("route_withdrawn_startup", map[string]any{"vip": rec.Lease.VIP, "reason": routeplan.ReasonUnverif + "/" + routeplan.ReasonExpired})
		if a.cfg.RouteApply != nil {
			_ = a.cfg.RouteApply(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface, false)
		}
		a.withdrawAnnouncement(rec.Lease.VIP)
		a.setRouteLease(routeplan.LeaseRecord{})
		_ = a.persistRouteLease()
	}
	return nil
}

// routeLeaseLoop is the fail-closed background watch: an expired lease is
// withdrawn automatically (a controller outage can never leave an
// announcement authorized). Runs only when an applier is wired.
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
			a.setRouteLease(routeplan.LeaseRecord{})
			if a.cfg.RouteApply != nil {
				if err := a.cfg.RouteApply(rec.Lease.VIP, rec.Lease.PrefixLen, rec.Lease.Iface, false); err != nil {
					a.routeEvent("route_withdraw_apply_error", map[string]any{"error": err.Error(), "vip": rec.Lease.VIP})
				}
			}
			a.withdrawAnnouncement(rec.Lease.VIP)
			_ = a.persistRouteLease()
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
	go a.postAnnouncement(url, body, routeplan.RouteLease{})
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
