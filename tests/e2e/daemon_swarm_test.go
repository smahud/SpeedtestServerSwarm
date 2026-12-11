package e2e

// Daemon-level e2e (V3): REAL independent processes on real 8080 sockets.
//
// The lab host cannot give two daemons the same wildcard :8080 in one
// network namespace, so each daemon binds a distinct loopback alias
// (STS_BIND_HOST: controller 127.0.0.1:8080, node 127.0.0.2:8080). This is
// the documented loopback-alias lab form of "independent 8080 sockets"
// (netns isolation without root veth is unavailable in this environment);
// each daemon is a full separate OS process running the real binary.
//
//   T-D1  controller-only mode: /swarm/v1 up, NO native measurement plane
//   T-D2  node daemon: consent step → enrollment → member in the durable
//         controller registry with the key bound (read from members.json)
//   T-D3  heartbeat: LastSeen advances in the controller registry
//   T-D4  native NetGauge plane answers HI on the node's own 8080 while the
//         control/gossip plane rides the same port (single-port contract)
//   T-D5  NodeActive matrix: absent → controller-only (no member record);
//         1 → controller+node (single member record, native plane live);
//         malformed → CONFIG_INVALID exit 78, nothing started
//   T-D6  admin routes fail closed without the operator bearer

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"time"
)

func ed25519Priv(raw []byte) ed25519.PrivateKey { return ed25519.PrivateKey(raw) }

type daemon struct {
	cmd  *exec.Cmd
	addr string
	dir  string
	logs strings.Builder
}

func (d *daemon) stop(t *testing.T) {
	t.Helper()
	if d.cmd.Process != nil {
		d.cmd.Process.Kill()
		d.cmd.Wait()
	}
}

var lastSwarmDaemon *daemon

func startSwarmDaemon(t *testing.T, env map[string]string, dir string, args ...string) *daemon {
	t.Helper()
	bin := daemonBin(t)
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	e := append([]string{}, os.Environ()...)
	for k, v := range env {
		e = append(e, k+"="+v)
	}
	cmd.Env = e
	d := &daemon{cmd: cmd, dir: dir, addr: env["ADDR"]}
	cmd.Stdout = &d.logs
	cmd.Stderr = &d.logs
	if err := cmd.Start(); err != nil {
		t.Fatalf("start daemon: %v", err)
	}
	lastSwarmDaemon = d
	t.Cleanup(func() { d.stop(t) })
	return d
}

func httpTry(url string, timeout time.Duration, headers map[string]string) (string, string, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return "", "", err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			return strconv.Itoa(resp.StatusCode), string(b), nil
		}
		lastErr = err
		time.Sleep(100 * time.Millisecond)
	}
	return "", "", lastErr
}

func pathOf(url string) string {
	u := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	if i := strings.Index(u, "/"); i >= 0 {
		return u[i:]
	}
	return "/"
}

func writeProps(t *testing.T, dir string, ports string) string {
	t.Helper()
	p := filepath.Join(dir, "OoklaServer.properties")
	os.WriteFile(p, []byte("OoklaServer.tcpPorts = "+ports+"\nOoklaServer.udpPorts = "+ports+"\nOoklaServer.httpPorts = "+ports+"\nOoklaServer.ssl.useLetsEncrypt = false\n"), 0o600)
	return p
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
}

// T-D1..T-D4: controller + node as REAL separate daemons on 8080 each.
func TestDaemonControllerNodeE2E(t *testing.T) {
	if _, err := net.LookupIP("127.0.0.2"); err != nil {
		t.Skipf("127.0.0.2 loopback alias unavailable: %v", err)
	}
	ctrlDir := t.TempDir()
	nodeDir := t.TempDir()
	token := "lab-operator-token"

	// controller: 127.0.0.1:8080. Production controllers are always
	// controller+node (P0-INSTALL-04); this test exercises the isolated
	// controller-only TEST FIXTURE through the loud lab hatch.
	cEnv := map[string]string{
		"STS_BIND_HOST":               "127.0.0.1",
		"STS_ROLE":                    "controller",
		"STS_ALLOW_PRIVATE_ENDPOINTS": "1", // lab: loopback endpoints (F29 policy)
		"STS_ALLOW_CONTROLLER_ONLY":   "1", // P0: controller-only exists ONLY in test harnesses
		"STS_CONTROL_TOKEN":           token,
		"ADDR":                        "127.0.0.1:8080",
	}
	startSwarmDaemon(t, cEnv, ctrlDir, "-config", writeProps(t, ctrlDir, "8080"), "-state", ctrlDir)

	// T-D1: control plane up on 8080; native plane NOT (controller-only)
	if code, _, err := httpTry("http://127.0.0.1:8080/swarm/v1/health", 10*time.Second, nil); err != nil || code != "200" {
		t.Fatalf("controller control health: %v code=%s", err, code)
	}
	// raw "HI" must NOT get a NetGauge HELLO (no native measurement service)
	if hi := rawNetGauge(t, "127.0.0.1:8080"); strings.HasPrefix(hi, "HELLO ") {
		t.Fatalf("controller-only mode answered native HI: %q", hi)
	}

	// T-D6: admin route fails closed without bearer
	if code, _, err := httpTry("http://127.0.0.1:8080/swarm/v1/members", 2*time.Second, nil); err != nil || code != "401" {
		t.Fatalf("unauth members -> %v %v (want 401)", code, err)
	}

	// node: consent step FIRST (real binary invocation), then daemon
	nodeEnv := map[string]string{
		"STS_BIND_HOST":          "127.0.0.2",
		"STS_ROLE":               "node",
		"STS_MASTER_API":         "http://127.0.0.1:8080",
		"STS_ADVERTISE_ENDPOINT": "http://127.0.0.2:8080",
		"NodeName":               "lumajang-node-1",
		"NodeCity":               "Lumajang",
		"NodeProvince":           "Jawa Timur",
		"NodeCountry":            "Indonesia",
		"ADDR":                   "127.0.0.2:8080",
		"STS_HEARTBEAT_INTERVAL": "1",
		"STS_GOSSIP_INTERVAL":    "1",
	}
	// P0-A: consent is fleet-bound — the node binds the canonical NetworkID
	// learned from the controller's SIGNED discovery document.
	netID := discoveryNetworkID(t, "http://127.0.0.1:8080")
	consentOut, err := runBin(t, nodeEnv, nodeDir, "-state", nodeDir, "--accept-terms", "--network-id", netID)
	if err != nil {
		t.Fatalf("consent step failed: %v\n%s", err, consentOut)
	}
	// controller signer as the node's pinned trust anchor
	signerHex := readSignerHex(t, ctrlDir)
	nodeEnv["STS_TRUST_PUB"] = signerHex
	startSwarmDaemon(t, nodeEnv, nodeDir, "-config", writeProps(t, nodeDir, "8080"), "-state", nodeDir)

	// T-D2: enrollment lands in the durable registry with the key bound
	deadline := time.Now().Add(20 * time.Second)
	nodeID := ""
	for time.Now().Before(deadline) {
		var mf struct {
			Members []struct {
				ID     string `json:"id"`
				PubKey []byte `json:"pub_key"`
				Name   string `json:"name"`
				City   string `json:"city"`
			} `json:"members"`
		}
		if _, err := os.Stat(filepath.Join(ctrlDir, "members.json")); err == nil {
			readJSON(t, filepath.Join(ctrlDir, "members.json"), &mf)
			if len(mf.Members) == 1 {
				nodeID = mf.Members[0].ID
				if len(mf.Members[0].PubKey) != 32 {
					t.Fatalf("member key not bound: %+v", mf.Members[0])
				}
				if mf.Members[0].Name != "lumajang-node-1" || mf.Members[0].City != "Lumajang" {
					t.Fatalf("geo fields not in member record: %+v", mf.Members[0])
				}
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if nodeID == "" {
		t.Fatalf("node never enrolled into the controller registry; node daemon logs:\n%s", dLogs(t))
	}
	if !strings.HasPrefix(nodeID, "n-") || len(nodeID) != 34 {
		t.Fatalf("node id %q is not a canonical fingerprint id", nodeID)
	}

	// T-D3: heartbeat advances LastSeen (durable registry refresh)
	var before struct {
		Members []struct {
			LastSeen string `json:"last_seen"`
		} `json:"members"`
	}
	readJSON(t, filepath.Join(ctrlDir, "members.json"), &before)
	time.Sleep(1200 * time.Millisecond)
	var after struct {
		Members []struct {
			LastSeen string `json:"last_seen"`
		} `json:"members"`
	}
	readJSON(t, filepath.Join(ctrlDir, "members.json"), &after)
	if before.Members[0].LastSeen == after.Members[0].LastSeen {
		t.Fatalf("heartbeat did not advance LastSeen: %s == %s", before.Members[0].LastSeen, after.Members[0].LastSeen)
	}

	// T-D4: the NODE's native NetGauge plane answers on ITS 8080 (single
	// port carrying native + control/gossip traffic)
	if hi := rawNetGauge(t, "127.0.0.2:8080"); !strings.HasPrefix(hi, "HELLO ") {
		t.Fatalf("node native plane down: %q", hi)
	}
	// and the node's gossip endpoint rides the same port
	if code, _, err := httpTry("http://127.0.0.2:8080/swarm/v1/health", 10*time.Second, nil); err != nil || code != "200" {
		t.Fatalf("node gossip health -> %v %v", code, err)
	}
}

// T-D5 (P0-INSTALL-04): production controllers are ALWAYS controller+node.
// NodeActive absent/0 is CONFIG_INVALID in production; the controller-only
// process survives only as an isolated test fixture (STS_ALLOW_CONTROLLER_ONLY=1).
func TestDaemonNodeActiveMatrix(t *testing.T) {
	// absent NodeActive, PRODUCTION mode → CONFIG_INVALID exit 78, nothing started
	dir := t.TempDir()
	env := map[string]string{
		"STS_BIND_HOST":               "127.0.0.1",
		"STS_ROLE":                    "controller",
		"STS_ALLOW_PRIVATE_ENDPOINTS": "1", // lab: loopback endpoints (F29 policy)
		"STS_CONTROL_TOKEN":           "tok",
		"ADDR":                        "127.0.0.1:8080",
	}
	bin := daemonBin(t)
	cmd := exec.Command(bin, "-config", writeProps(t, dir, "8080"), "-state", dir)
	cmd.Env = append([]string{}, os.Environ()...)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("production controller-only started anyway (P0 forbids it): %s", out)
	}
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 78 {
		t.Fatalf("controller-only exit code: %v (want 78 CONFIG_INVALID)", err)
	}
	if !strings.Contains(string(out), "controller+node") {
		t.Fatalf("CONFIG_INVALID guidance missing: %s", out)
	}

	// the loud lab hatch keeps the ISOLATED TEST FIXTURE usable
	env["STS_ALLOW_CONTROLLER_ONLY"] = "1"
	startSwarmDaemon(t, env, dir, "-config", writeProps(t, dir, "8080"), "-state", dir)
	if code, _, err := httpTry("http://127.0.0.1:8080/swarm/v1/health", 10*time.Second, nil); err != nil || code != "200" {
		t.Fatalf("controller-only lab fixture health: %v code=%s", err, code)
	}
	if _, err := os.Stat(filepath.Join(dir, "members.json")); err == nil {
		t.Fatal("controller-only fixture registered itself as a member")
	}
	// native HI must not answer in the controller-only fixture
	if hi := rawNetGauge(t, "127.0.0.1:8080"); strings.HasPrefix(hi, "HELLO ") {
		t.Fatalf("controller-only fixture answered native HI: %q", hi)
	}

	// release 8080 before the next phase rebinds it
	{
		d := lastSwarmDaemon
		d.stop(t)
	}
	// NodeActive=1 → controller+node after consent: single self member
	dir2 := t.TempDir()
	env2 := map[string]string{
		"STS_BIND_HOST":               "127.0.0.1",
		"STS_ROLE":                    "controller",
		"STS_ALLOW_PRIVATE_ENDPOINTS": "1", // lab: loopback endpoints (F29 policy)
		"STS_CONTROL_TOKEN":           "tok",
		"NodeActive":                  "1",
		"STS_ADVERTISE_ENDPOINT":      "http://127.0.0.1:8080",
		"ADDR":                        "127.0.0.1:8080",
		"STS_EXEC_STATE":              dir2 + "/exec-state", // P0-C: root-owned executor state is lab-relocated in tests
	}
	if out, err := runBin(t, env2, dir2, "-state", dir2, "--accept-terms"); err != nil {
		t.Fatalf("consent: %v\n%s", err, out)
	}
	startSwarmDaemon(t, env2, dir2, "-config", writeProps(t, dir2, "8080"), "-state", dir2)
	deadline := time.Now().Add(10 * time.Second)
	enrolled := false
	for time.Now().Before(deadline) && !enrolled {
		var mf struct {
			Members []struct {
				ID   string `json:"id"`
				Role string `json:"role"`
			} `json:"members"`
		}
		if _, err := os.Stat(filepath.Join(dir2, "members.json")); err == nil {
			readJSON(t, filepath.Join(dir2, "members.json"), &mf)
			if len(mf.Members) == 1 && mf.Members[0].Role == "controller+node" {
				enrolled = true
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !enrolled {
		t.Fatal("NodeActive=1 did not register the controller+node member")
	}
	// dual mode: native plane IS live on the same port
	if hi := rawNetGauge(t, "127.0.0.1:8080"); !strings.HasPrefix(hi, "HELLO ") {
		t.Fatalf("NodeActive=1 native plane down: %q", hi)
	}

	{
		d := lastSwarmDaemon
		d.stop(t)
	}
	// malformed NodeActive → CONFIG_INVALID exit 78, nothing started
	dir3 := t.TempDir()
	env3 := map[string]string{
		"STS_BIND_HOST":               "127.0.0.1",
		"STS_ROLE":                    "controller",
		"STS_ALLOW_PRIVATE_ENDPOINTS": "1", // lab: loopback endpoints (F29 policy)
		"STS_CONTROL_TOKEN":           "tok",
		"NodeActive":                  "maybe",
		"ADDR":                        "127.0.0.1:8080",
	}
	bin3 := daemonBin(t)
	cmd3 := exec.Command(bin3, "-config", writeProps(t, dir3, "8080"), "-state", dir3)
	cmd3.Env = append([]string{}, os.Environ()...)
	for k, v := range env3 {
		cmd3.Env = append(cmd3.Env, k+"="+v)
	}
	out3, err := cmd3.CombinedOutput()
	if err == nil {
		t.Fatalf("malformed NodeActive started anyway: %s", out3)
	}
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 78 {
		t.Fatalf("malformed NodeActive exit code: %v (want 78)", err)
	}
	if !strings.Contains(string(out), "CONFIG_INVALID") {
		t.Fatalf("malformed NodeActive message: %s", out3)
	}
}

func dLogs(t *testing.T) string {
	t.Helper()
	if lastSwarmDaemon == nil {
		return "(none)"
	}
	return lastSwarmDaemon.logs.String()
}

func runBin(t *testing.T, env map[string]string, dir string, args ...string) (string, error) {
	t.Helper()
	bin := daemonBin(t)
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append([]string{}, os.Environ()...)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// discoveryNetworkID fetches the controller's SIGNED discovery document and
// returns its canonical network_id (P0-A fleet-bound consent source).
func discoveryNetworkID(t *testing.T, baseURL string) string {
	t.Helper()
	code, body, err := httpTry(baseURL+"/swarm/v1/discovery", 10*time.Second, nil)
	if err != nil || code != "200" {
		t.Fatalf("discovery fetch: %v code=%s", err, code)
	}
	var env struct {
		Payload struct {
			NetworkID string `json:"network_id"`
		} `json:"payload"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil || env.Payload.NetworkID == "" {
		t.Fatalf("discovery parse: %v (%s)", err, body)
	}
	return env.Payload.NetworkID
}

func readSignerHex(t *testing.T, ctrlDir string) string {
	t.Helper()
	var f struct {
		Priv string `json:"priv"`
	}
	readJSON(t, filepath.Join(ctrlDir, "controller_signer.json"), &f)
	raw, err := hex.DecodeString(strings.TrimSpace(f.Priv))
	if err != nil || len(raw) != 64 {
		t.Fatalf("bad controller signer key: %v", err)
	}
	priv := ed25519Priv(raw)
	return hex.EncodeToString(priv[32:])
}

// rawNetGauge dials and sends HI, returning the first reply line.
func rawNetGauge(t *testing.T, addr string) string {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("HI\n")); err != nil {
		return ""
	}
	buf := make([]byte, 128)
	n, err := c.Read(buf)
	if err != nil || n == 0 {
		return ""
	}
	return strings.TrimSpace(string(buf[:n]))
}

// T03: THREE real daemons — controller + two nodes — each an independent
// OS process on its own 8080 socket; the two nodes exchange the
// controller-signed snapshot PEER-TO-PEER (NodeB learns NodeA's record,
// NodeA's registry contains NodeB).
func TestDaemonTwoNodePeerExchange(t *testing.T) {
	if _, err := net.LookupIP("127.0.0.2"); err != nil {
		t.Skipf("127.0.0.2 loopback alias unavailable: %v", err)
	}
	if _, err := net.LookupIP("127.0.0.3"); err != nil {
		t.Skipf("127.0.0.3 loopback alias unavailable: %v", err)
	}
	ctrlDir := t.TempDir()
	n1Dir := t.TempDir()
	n2Dir := t.TempDir()
	cEnv := map[string]string{
		"STS_BIND_HOST":               "127.0.0.1",
		"STS_ROLE":                    "controller",
		"STS_ALLOW_PRIVATE_ENDPOINTS": "1", // lab: loopback endpoints (F29 policy)
		"STS_ALLOW_CONTROLLER_ONLY":   "1", // P0: controller-only is a TEST FIXTURE
		"STS_CONTROL_TOKEN":           "tok3",
		"STS_ADVERTISE_ENDPOINT":      "http://127.0.0.1:8080",
		"ADDR":                        "127.0.0.1:8080",
	}
	startSwarmDaemon(t, cEnv, ctrlDir, "-config", writeProps(t, ctrlDir, "8080"), "-state", ctrlDir)
	if code, _, err := httpTry("http://127.0.0.1:8080/swarm/v1/health", 10*time.Second, nil); err != nil || code != "200" {
		t.Fatalf("controller health: %v %s", err, code)
	}
	signerHex := readSignerHex(t, ctrlDir)

	newNode := func(dir, host string) {
		t.Helper()
		env := map[string]string{
			"STS_BIND_HOST":          host,
			"STS_ROLE":               "node",
			"STS_MASTER_API":         "http://127.0.0.1:8080",
			"STS_ADVERTISE_ENDPOINT": "http://" + host + ":8080",
			"NodeName":               "peer-" + host,
			"NodeCity":               "Lumajang",
			"NodeProvince":           "Jawa Timur",
			"NodeCountry":            "Indonesia",
			"STS_TRUST_PUB":          signerHex,
			"STS_HEARTBEAT_INTERVAL": "1",
			"STS_GOSSIP_INTERVAL":    "1",
			"STS_ENROLL_INTERVAL":    "1",
			"ADDR":                   host + ":8080",
		}
		if out, err := runBin(t, env, dir, "-state", dir, "--accept-terms", "--network-id", discoveryNetworkID(t, "http://127.0.0.1:8080")); err != nil {
			t.Fatalf("consent: %v\n%s", err, out)
		}
		startSwarmDaemon(t, env, dir, "-config", writeProps(t, dir, "8080"), "-state", dir)
	}
	newNode(n1Dir, "127.0.0.2")
	newNode(n2Dir, "127.0.0.3")

	// both enrolled on the controller
	deadline := time.Now().Add(25 * time.Second)
	ids := map[string]bool{}
	for time.Now().Before(deadline) && len(ids) < 2 {
		var mf struct {
			Members []struct {
				ID string `json:"id"`
			} `json:"members"`
		}
		if _, err := os.Stat(filepath.Join(ctrlDir, "members.json")); err == nil {
			readJSON(t, filepath.Join(ctrlDir, "members.json"), &mf)
			for _, m := range mf.Members {
				ids[m.ID] = true
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 enrolled nodes, got %d", len(ids))
	}

	// peer-to-peer: each node's durable registry (peer cache) learns the
	// OTHER node (via master sync and/or direct gossip between the two).
	bothKnow := func() bool {
		for _, dir := range []string{n1Dir, n2Dir} {
			if _, err := os.Stat(filepath.Join(dir, "registry.json")); err != nil {
				return false
			}
			b, err := os.ReadFile(filepath.Join(dir, "registry.json"))
			if err != nil {
				return false
			}
			var members []swarm.Member
			if json.Unmarshal(b, &members) != nil {
				return false
			}
			if len(members) < 2 {
				return false
			}
		}
		return true
	}
	deadline = time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) && !bothKnow() {
		time.Sleep(500 * time.Millisecond)
	}
	if !bothKnow() {
		t.Fatal("nodes did not exchange peer knowledge (registry < 2 members)")
	}

	// the two NODE PROCESSES directly exchange signed snapshots: node1's
	// gossip endpoint answers node2's push with the verified envelope.
	body, _ := json.Marshal(&swarm.GossipState{From: "manual-probe", SeenAt: time.Now().Unix()})
	resp, err := http.Post("http://127.0.0.2:8080/swarm/v1/gossip", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("peer gossip endpoint: %v %v", err, resp)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var gs swarm.GossipState
	if json.Unmarshal(b, &gs) != nil || gs.Snapshot == nil {
		t.Fatalf("no signed snapshot offered by node: %.200s", b)
	}
	var doc swarm.SnapshotDoc
	if json.Unmarshal(gs.Snapshot.Payload, &doc) != nil || len(doc.Members) < 2 {
		t.Fatalf("snapshot members=%d", len(doc.Members))
	}
	if doc.MasterAPI == "" {
		t.Fatal("snapshot does not carry the controller location")
	}
}
