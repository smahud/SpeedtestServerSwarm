package control

// selfcapacity.go — V8 §7 controller-side capacity surface: the
// controller-authoritative member snapshot accessor (backend derivation
// for a distribution ingress), the controller's own member identity, and
// REAL measured capacity refresh for the controller+node record (the
// ingress has no agent heartbeat loop for its own member record).

import (
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// MembersList returns a copy of the current member records (V8: the
// controller ingress derives distribution backends from the same
// controller-authoritative state it already serves; read-only snapshot).
func (a *APIServer) MembersList() []swarm.Member {
        a.mu.Lock()
        defer a.mu.Unlock()
        out := make([]swarm.Member, 0, len(a.members))
        for _, m := range a.members {
                out = append(out, m)
        }
        return out
}

// SelfID returns the controller's own member NodeID (NodeActive=1); empty
// when controller-only.
func (a *APIServer) SelfID() string {
        a.mu.Lock()
        defer a.mu.Unlock()
        return a.selfID
}

// UpdateSelfCapacity refreshes the controller's own member capacity fields
// with REAL measured throughput from its native plane (V8 §7: the
// controller+node ingress has no agent heartbeat loop for its own record).
// Capacity is advisory telemetry: no epoch/revision bump — snapshots are
// rebuilt per request, so fresh values travel with the next served
// envelope, and the controller stays authoritative over its own liveness.
func (a *APIServer) UpdateSelfCapacity(dl, ul float64) {
        a.mu.Lock()
        defer a.mu.Unlock()
        if a.selfID == "" {
                return
        }
        cur, ok := a.members[a.selfID]
        if !ok || cur.Health == "revoked" {
                return
        }
        cur.CapacityDL, cur.CapacityUL = dl, ul
        cur.LastSeen = time.Now()
        a.members[a.selfID] = cur
        _ = a.saveMembers() // best-effort: telemetry, not membership truth
}
