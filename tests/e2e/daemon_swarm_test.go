package e2e

// Phase-B daemon-level e2e: ONE REAL master daemon (the built binary)
// plus a REAL in-process node Agent enrolling over live loopback HTTP
// against the binary's /swarm/v1 control plane. Two full daemons on one
// lab host are structurally impossible under the repo's mandatory-8080
// rule (any port clash is fatal by design, fail-closed); the in-process
// agent still exercises the REAL production wiring: the daemon's control
// mux, challenge/enroll route handling, durable registry writes, and the
// agent's network loop — everything except a second process boundary.
//
//   T-D1 /swarm/v1/* actually served by the daemon (wired via
//        httpapi.Options.ControlMux through the native mux on port 8080)
//   T-D4 members without bearer → 401; with bearer → 200 (fail-closed)
//   T-D2 in-process agent enrolls through the BINARY's HTTP surface and
//        the master's durable registry (members.json) gains the member
//        with the key bound
//   T-D5 the native speedtest plane (GET /hi) keeps answering while the
//        control plane is exercised — independence preserved

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

const binPath = "../../speedtestserver"

func canBind(port int) error {
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return err
	}
	ln.Close()
	return nil
}

func startSwarmDaemon(t *testing.T, env []string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start %v: %v", args, err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	return cmd
}

func errTimeout(url string) error {
	return &timeoutError{url}
}

type timeoutError struct{ url string }

func (e *timeoutError) Error() string { return "timeout waiting for " + e.url }

func waitHTTP(t *testing.T, url string, timeout time.Duration) error {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errTimeout(url)
}

func getWithToken(t *testing.T, url, token string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, string(b)
}

func TestDaemonSwarmEnrollE2E(t *testing.T) {
	if err := canBind(8080); err != nil {
		t.Fatalf("lab port 8080 unavailable: %v", err)
	}
	masterDir := t.TempDir()
	nodeDir := t.TempDir()

	token := "lab-token-e2e"
	masterProps := filepath.Join(masterDir, "OoklaServer.properties")
	os.WriteFile(masterProps, []byte("OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\n"), 0o600)

	envM := append(os.Environ(), "SPEEDTESTSERVER_CONTROL_TOKEN="+token)
	_ = startSwarmDaemon(t, envM,
		"-config", masterProps,
		"-role", "master",
		"-state", masterDir,
	)

	// T-D1: control namespace up on the REAL daemon
	if err := waitHTTP(t, "http://127.0.0.1:8080/swarm/v1/health", 10*time.Second); err != nil {
		t.Fatalf("master control health not up: %v", err)
	}

	// T-D4: fail-closed auth on the real daemon
	if code, _ := getWithToken(t, "http://127.0.0.1:8080/swarm/v1/members", ""); code != 401 {
		t.Fatalf("unauth members -> %d, want 401", code)
	}
	if code, body := getWithToken(t, "http://127.0.0.1:8080/swarm/v1/members", token); code != 200 {
		t.Fatalf("auth members -> %d, want 200 (body %s)", code, body)
	}

	// T-D2: real in-process agent against the real binary control plane
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:    "http://127.0.0.1:8080",
		ControlToken: token,
		Role:         "node",
		Endpoint:     "https://node-e2e.example:8080",
		Version:      "test",
		StateDir:     nodeDir,
		EnrollEvery:  200 * time.Millisecond,
		GossipEvery:  1 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	go agent.Run(ctx)
	deadline := time.Now().Add(10 * time.Second)
	for agent.State() != "enrolled" {
		if time.Now().After(deadline) {
			t.Fatalf("agent never enrolled via real daemon, state=%q", agent.State())
		}
		time.Sleep(100 * time.Millisecond)
	}

	code, body := getWithToken(t, "http://127.0.0.1:8080/swarm/v1/members", token)
	if code != 200 || !strings.Contains(body, string(agent.NodeID())) {
		t.Fatalf("member missing on real daemon registry: %d %s", code, body)
	}
	// durable registry on disk of the real daemon
	if _, err := os.Stat(filepath.Join(masterDir, "members.json")); err != nil {
		t.Fatalf("members.json not written by daemon: %v", err)
	}

	// T-D5: native NetGauge plane still healthy (independence): a raw TCP
	// HI must answer HELLO on the same port that carries the control plane.
	nc, err := net.DialTimeout("tcp", "127.0.0.1:8080", 3*time.Second)
	if err != nil {
		t.Fatalf("native plane down: %v", err)
	}
	defer nc.Close()
	nc.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := nc.Write([]byte("HI\n")); err != nil {
		t.Fatalf("HI write: %v", err)
	}
	buf := make([]byte, 64)
	n, err := nc.Read(buf)
	if err != nil || n < 6 || !strings.HasPrefix(string(buf[:n]), "HELLO ") {
		t.Fatalf("native HELLO missing: n=%d err=%v data=%q", n, err, string(buf[:n]))
	}
}
