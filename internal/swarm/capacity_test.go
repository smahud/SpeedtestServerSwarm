package swarm

import (
        "context"
        "encoding/json"
        "net/http"
        "net/http/httptest"
        "testing"
)

// TestHeartbeatPopulatesCapacity (V8 §7): the heartbeat carries REAL
// measured throughput from the NativeStats hook — the values are set
// BEFORE signing (they are covered by the Binder) and the controller
// persists them into the member record (audit finding: the capacity
// fields existed but were never populated).
func TestHeartbeatPopulatesCapacity(t *testing.T) {
        var got HeartbeatRequest
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path != "/swarm/v1/heartbeat" {
                        http.Error(w, "not found", http.StatusNotFound)
                        return
                }
                if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
                        http.Error(w, "bad json", http.StatusBadRequest)
                        return
                }
                _, _ = w.Write([]byte(`{"ok":true}`))
        }))
        defer srv.Close()

        agent, err := NewAgent(AgentConfig{
                MasterAPI:      srv.URL,
                Role:           "node",
                Endpoint:       "http://127.0.0.1:18080",
                StateDir:       t.TempDir(),
                RequireConsent: func() error { return nil },
                NativeStats:    func() (float64, float64) { return 423.5, 87.25 },
        })
        if err != nil {
                t.Fatal(err)
        }
        if err := agent.heartbeatOnce(context.Background(), srv.Client()); err != nil {
                t.Fatal(err)
        }
        if got.CapacityDL != 423.5 || got.CapacityUL != 87.25 {
                t.Fatalf("capacity not populated from NativeStats: dl=%v ul=%v", got.CapacityDL, got.CapacityUL)
        }
        if got.Seq == 0 {
                t.Fatal("heartbeat sequence must be durable-nonzero")
        }
}

// TestHeartbeatWithoutNativeStatsStaysEmpty: nil hook keeps the capacity
// fields empty (wire-compatible with older nodes).
func TestHeartbeatWithoutNativeStatsStaysEmpty(t *testing.T) {
        var got HeartbeatRequest
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path != "/swarm/v1/heartbeat" {
                        http.Error(w, "not found", http.StatusNotFound)
                        return
                }
                _ = json.NewDecoder(r.Body).Decode(&got)
                _, _ = w.Write([]byte(`{"ok":true}`))
        }))
        defer srv.Close()

        agent, err := NewAgent(AgentConfig{
                MasterAPI:      srv.URL,
                Role:           "node",
                Endpoint:       "http://127.0.0.1:18080",
                StateDir:       t.TempDir(),
                RequireConsent: func() error { return nil },
        })
        if err != nil {
                t.Fatal(err)
        }
        if err := agent.heartbeatOnce(context.Background(), srv.Client()); err != nil {
                t.Fatal(err)
        }
        if got.CapacityDL != 0 || got.CapacityUL != 0 {
                t.Fatalf("capacity must stay empty without NativeStats: %+v", got)
        }
}
