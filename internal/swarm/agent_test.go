package swarm_test

// G3-partial (local multi-process form): a REAL master control API
// (control.APIServer behind an httptest server) and a REAL node agent
// (Agent.Run) exchange enrollment over live HTTP. Asserts:
//
//   T-A1 node enrolls via challenge→sign→enroll over the network
//   T-A2 master registry contains the node with the durable key bound
//   T-A3 restart of the AGENT (same state dir) keeps the SAME NodeID
//        and re-enrolls successfully (no new identity minted)
//   T-A4 master restart (same state dir) still knows the member
//        (durable registry — S03/S07 evidence at runtime level)
//   T-A5 when master is unreachable the agent reports pending and
//        NEVER minted a second identity; native-plane independence is
//        out of scope here (daemon-level e2e covers it).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func newMaster(t *testing.T, stateDir string) *httptest.Server {
	t.Helper()
	tr := &swarm.Trust{} // dev trust: none for enrollment (auth allow-all at HTTP layer for the test)
	api := control.NewAPIServerState(tr, nil, swarm.ToSVersion, stateDir)
	mux := api.Mux(func(r *http.Request) bool { return true }, "master")
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestAgentEnrollsOverNetwork(t *testing.T) {
	masterDir := t.TempDir()
	master := newMaster(t, masterDir)

	nodeDir := t.TempDir()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:    master.URL,
		ControlToken: "",
		Role:         "node",
		Endpoint:     "https://node-a.example:8080",
		Version:      "test",
		StateDir:     nodeDir,
		EnrollEvery:  200 * time.Millisecond,
		GossipEvery:  1 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go agent.Run(ctx)

	// T-A1/T-A2: enrolled within a few retry ticks
	deadline := time.Now().Add(4 * time.Second)
	for agent.State() != "enrolled" {
		if time.Now().After(deadline) {
			t.Fatalf("agent never enrolled, state=%q (lastErr withheld)", agent.State())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatal("context expired before enrollment")
	}

	// master side: member present with the agent's durable key
	var members []swarm.Member
	if err := getJSON(master.URL+"/swarm/v1/members", &members); err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || string(members[0].ID) != string(agent.NodeID()) {
		t.Fatalf("members=%+v want node %s", members, agent.NodeID())
	}

	// T-A3: restart agent with same state dir — same NodeID, re-enroll OK
	firstID := agent.NodeID()
	agent2, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:    master.URL,
		Role:         "node",
		Endpoint:     "https://node-a.example:8080",
		Version:      "test",
		StateDir:     nodeDir, // SAME dir
		EnrollEvery:  200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if agent2.NodeID() != firstID {
		t.Fatal("restart minted a NEW NodeID — identity not durable")
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	go agent2.Run(ctx2)
	deadline = time.Now().Add(4 * time.Second)
	for agent2.State() != "enrolled" {
		if time.Now().After(deadline) {
			t.Fatalf("restarted agent state=%q", agent2.State())
		}
		time.Sleep(50 * time.Millisecond)
	}

	// identity file actually exists with safe perms
	st, err := os.Stat(filepath.Join(nodeDir, "identity.json"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("identity.json perms %v too open", st.Mode().Perm())
	}
}

func TestAgentPendingWhenMasterUnreachable(t *testing.T) {
	nodeDir := t.TempDir()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:    "http://127.0.0.1:1/", // unroutable port → refused
		Role:         "node",
		Endpoint:     "https://node-b.example:8080",
		StateDir:     nodeDir,
		EnrollEvery:  100 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	go agent.Run(ctx)
	time.Sleep(400 * time.Millisecond)
	if agent.State() != "pending" && agent.State() != "standalone" {
		t.Fatalf("unreachable master should keep agent pending/standalone, got %q", agent.State())
	}
	// T-A5: no second identity minted — exactly one identity.json
	entries, _ := os.ReadDir(nodeDir)
	if len(entries) != 1 || entries[0].Name() != "identity.json" {
		t.Fatalf("unexpected state dir contents: %v", entries)
	}
}

func getJSON(url string, out any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func TestMasterRegistrySurvivesRestart(t *testing.T) {
	// T-A4: enrollment lands in masterDir; a NEW master instance over the
	// same state dir still serves the member list.
	masterDir := t.TempDir()
	master1 := newMaster(t, masterDir)

	nodeDir := t.TempDir()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:    master1.URL,
		Role:         "node",
		Endpoint:     "https://node-c.example:8080",
		StateDir:     nodeDir,
		EnrollEvery:  100 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	go agent.Run(ctx)
	deadline := time.Now().Add(3 * time.Second)
	for agent.State() != "enrolled" {
		if time.Now().After(deadline) {
			t.Fatalf("agent state=%q", agent.State())
		}
		time.Sleep(50 * time.Millisecond)
	}
	master1.Close()

	// restart master from disk
	master2 := newMaster(t, masterDir)
	var members []swarm.Member
	if err := getJSON(master2.URL+"/swarm/v1/members", &members); err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || string(members[0].ID) != string(agent.NodeID()) {
		t.Fatalf("membership lost across master restart: %+v", members)
	}
}
