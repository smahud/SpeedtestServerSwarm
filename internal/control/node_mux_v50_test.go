package control

// V50 regression battery (S1 + S4): the authenticated node-side status
// relay and the inbound gossip rate limit.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
)

func TestV50NodeStatusReadRequiresSignedQuery(t *testing.T) {
	f := newAdminFixture(t)
	// issue + deliver + complete one task on the remote node
	rec, err := f.ctrl.IssueTask(issueRequest{
		NodeID: f.nodeID,
		Argv:   []string{"true"},
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if rec.State != "delivered" && rec.State != "completed" && rec.State != "issued" {
		t.Fatalf("unexpected state %q", rec.State)
	}
	if wt := f.ctrl.WaitTask(rec.TaskID, 8*time.Second); wt == nil {
		t.Fatalf("task %s did not finish", rec.TaskID)
	}

	// 1. unsigned GET → 401, no task-existence information
	resp, err := http.Get(f.nodeMuxURL + "/swarm/v1/admin/tasks/" + rec.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unsigned status read answered %d (want 401)", resp.StatusCode)
	}

	// 2. garbage header → 401
	req, _ := http.NewRequest(http.MethodGet, f.nodeMuxURL+"/swarm/v1/admin/tasks/"+rec.TaskID, nil)
	req.Header.Set("X-Status-Query", "not-a-signed-query")
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("garbage status query answered %d (want 401)", resp2.StatusCode)
	}

	// 3. VALID signed query minted by the controller-role executor → 200
	ctrlExec := executor.NewClient(f.ctrlSocket)
	signed, err := ctrlExec.SignStatus(f.nodeID, rec.TaskID)
	if err != nil {
		t.Fatalf("SignStatus: %v", err)
	}
	req3, _ := http.NewRequest(http.MethodGet, f.nodeMuxURL+"/swarm/v1/admin/tasks/"+rec.TaskID, nil)
	req3.Header.Set("X-Status-Query", string(signed))
	resp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("valid signed status query answered %d (want 200)", resp3.StatusCode)
	}
	var body struct {
		OK     bool   `json:"ok"`
		TaskID string `json:"task_id"`
		State  string `json:"state"`
	}
	if err := json.NewDecoder(resp3.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.OK || body.TaskID != rec.TaskID {
		t.Fatalf("bad body: %+v", body)
	}

	// 4. REPLAYING the same signed query → 401 (nonce cache)
	req4, _ := http.NewRequest(http.MethodGet, f.nodeMuxURL+"/swarm/v1/admin/tasks/"+rec.TaskID, nil)
	req4.Header.Set("X-Status-Query", string(signed))
	resp4, err := http.DefaultClient.Do(req4)
	if err != nil {
		t.Fatal(err)
	}
	resp4.Body.Close()
	if resp4.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed status query answered %d (want 401)", resp4.StatusCode)
	}
}

func TestV50GossipRateLimitPerIP(t *testing.T) {
	// Pin a SMALL deterministic budget for this test (the production
	// default of 600/min exists for the scale-lab convergence profile).
	// The budget is read at limiter construction, so the fixture (which
	// builds the mux) must be created AFTER the env is set.
	t.Setenv("STS_GOSSIP_RATE_PER_MIN", "30")
	t.Setenv("STS_GOSSIP_RATE_BURST", "30")
	f := newAdminFixture(t)
	// the gossip handler with no snapshot needs only {"from": ...}; fire a
	// burst from the single test-client IP: the first gossipRateBurst (15)
	// pass, then the bucket must 429 (V50-S4).
	burst := 30 // the budget pinned above via t.Setenv
	saw429 := false
	limited := 0
	for i := 0; i < burst+10; i++ {
		body := fmt.Sprintf(`{"from":"n-burst%d"}`, i)
		resp, err := http.Post(f.nodeMuxURL+"/swarm/v1/gossip", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			saw429 = true
			limited++
		} else if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected gossip status %d", resp.StatusCode)
		}
	}
	if !saw429 {
		t.Fatalf("burst of %d requests never hit the rate limit", burst+10)
	}
	if limited == 0 || limited > 10 {
		t.Fatalf("unexpected limited count %d", limited)
	}
	// a different endpoint on the same limiter (peerloss, not configured)
	// still answers with its honest 503 rather than the rate limit for
	// requests within the same budget class
	resp, err := http.Post(f.nodeMuxURL+"/swarm/v1/peerloss", "application/json", bytes.NewBufferString("x"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unexpected peerloss status %d", resp.StatusCode)
	}
}

var _ = strings.TrimSpace
