package control

// probe_test.go — V18-F01/V18-F02 regressions for the functional member
// reachability probe.
//
// V18-F01 (live evidence 2026-12-13, host VPS-2): a member whose agent
// transiently misses heartbeats under load re-enrolls on the three-failure
// path and bumps its member epoch roughly once a minute. The old probe guard
// (cur.Epoch == m.Epoch) discarded every probe result for such a member, so
// a healthy, directly reachable member stayed mislabeled unreachable forever
// — and the route scheduler excluded it from serving eligibility. The probe
// result is bound to the ENDPOINT it measured, not the epoch.
//
// V18-F02: the controller+node self member never received ANY probe (the
// probe only ever ran on inbound member heartbeats), so its reachable flag
// was false by construction. UpdateSelfCapacity now probes the self member.

import (
        "net/http"
        "net/http/httptest"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func probeOkSrv(t *testing.T) string {
        t.Helper()
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/swarm/v1/health" {
                        w.Write([]byte("ok"))
                        return
                }
                w.WriteHeader(http.StatusInternalServerError)
        }))
        t.Cleanup(srv.Close)
        return srv.URL
}

// TestProbeAppliesAcrossEpochChurn is the V18-F01 regression: a probe started
// with a stale member copy (older epoch) must still apply its result to the
// CURRENT record while the endpoint is unchanged.
func TestProbeAppliesAcrossEpochChurn(t *testing.T) {
        dir := t.TempDir()
        api, _, _ := mustAPI(t, dir)
        ep := probeOkSrv(t)

        api.mu.Lock()
        api.members["n-churn"] = swarm.Member{
                ID: "n-churn", Endpoint: ep, Role: "node", Health: "healthy", Epoch: 1,
        }
        api.mu.Unlock()

        // capture the probe's member copy (epoch 1), exactly as handleHeartbeat
        // would pass it
        api.mu.Lock()
        stale := api.members["n-churn"]
        api.mu.Unlock()

        // simulate the churn observed live: re-join bumps the epoch, the sweeper
        // flips health, ENDPOINT UNCHANGED
        api.mu.Lock()
        cur := api.members["n-churn"]
        cur.Epoch = 47
        cur.Health = "suspect"
        api.members["n-churn"] = cur
        api.mu.Unlock()

        api.probeReachable(stale) // synchronous; old code discarded this result

        api.mu.Lock()
        got := api.members["n-churn"].Reachable
        api.mu.Unlock()
        if !got {
                t.Fatal("V18-F01 regression: probe result discarded on epoch churn — healthy reachable member mislabeled unreachable")
        }
}

// TestProbeDiscardedOnEndpointChange guards the fix from the other side: a
// probe for an OLD endpoint must never paint the CURRENT record (the next
// heartbeat re-probes the new endpoint).
func TestProbeDiscardedOnEndpointChange(t *testing.T) {
        dir := t.TempDir()
        api, _, _ := mustAPI(t, dir)

        api.mu.Lock()
        api.members["n-move"] = swarm.Member{
                ID: "n-move", Endpoint: "http://old.invalid:8080", Role: "node", Health: "healthy", Epoch: 1,
        }
        api.mu.Unlock()
        api.mu.Lock()
        stale := api.members["n-move"]
        api.mu.Unlock()

        // the member moved to a NEW endpoint mid-probe
        api.mu.Lock()
        cur := api.members["n-move"]
        cur.Endpoint = "http://new.example:8080"
        cur.Epoch = 2
        api.members["n-move"] = cur
        api.mu.Unlock()

        api.probeReachable(stale)

        api.mu.Lock()
        got := api.members["n-move"]
        api.mu.Unlock()
        if got.Endpoint != "http://new.example:8080" || got.Epoch != 2 {
                t.Fatalf("endpoint-change path must not rewrite membership fields: %+v", got)
        }
        if got.Reachable {
                t.Fatal("probe for the OLD endpoint must not mark the NEW endpoint reachable")
        }
}

// TestUpdateSelfCapacityProbesSelf is the V18-F02 regression: the
// controller+node self member must receive the functional probe through the
// capacity ticker path.
func TestUpdateSelfCapacityProbesSelf(t *testing.T) {
        dir := t.TempDir()
        api, _, _ := mustAPI(t, dir)
        ep := probeOkSrv(t)

        selfID := swarm.NodeID("n-self")
        api.mu.Lock()
        api.selfID = string(selfID)
        api.members[string(selfID)] = swarm.Member{
                ID: string(selfID), Endpoint: ep, Role: "controller+node", Health: "healthy", Epoch: 1,
        }
        api.mu.Unlock()

        api.UpdateSelfCapacity(1.5, 2.5)

        deadline := time.Now().Add(4 * time.Second)
        for {
                api.mu.Lock()
                reach := api.members[string(selfID)].Reachable
                api.mu.Unlock()
                if reach {
                        return
                }
                if time.Now().After(deadline) {
                        t.Fatal("V18-F02 regression: self member never became reachable via UpdateSelfCapacity probe")
                }
                time.Sleep(50 * time.Millisecond)
        }
}
