package e2e

// F02 fail-closed serving gate — process-level proof. With STS_SERVING_GATE=1
// and NO swarm agent (no STS_MASTER_API), the daemon's measurement plane
// must refuse every TCP entry on the native port: the connection is
// accepted then closed with ZERO bytes, before any client input is read. The
// default (env unset) is unchanged: a standalone dev daemon answers GETIP.

import (
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// gateProbe classifies one TCP probe of a native port (NO client bytes
// are written — the F02 refusal must close with zero bytes read):
//
//	"unreachable"  dial failed (daemon not up yet)
//	"closed"        connected, then closed with ZERO bytes (F02 refusal)
//	"other:<e>"     no verdict (e.g. idle read deadline on a serving
//	                lane that waits for the client's first command)
func gateProbe(addr string) string {
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return "unreachable"
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	n, rerr := c.Read(buf)
	if n > 0 {
		return "answered:" + strings.TrimSpace(string(buf[:n]))
	}
	if rerr == io.EOF {
		return "closed"
	}
	return "other:" + rerr.Error()
}

// getipProbe performs one real GETIP roundtrip and returns the answer
// line ("" on any failure/timeout).
func getipProbe(addr string) string {
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Write([]byte("GETIP\n")); err != nil {
		return ""
	}
	buf := make([]byte, 64)
	n, rerr := c.Read(buf)
	if rerr != nil || n == 0 {
		return ""
	}
	return string(buf[:n])
}

func TestDaemonServingGateEnv(t *testing.T) {
	if _, err := net.LookupIP("127.0.0.2"); err != nil {
		t.Skipf("127.0.0.2 loopback alias unavailable: %v", err)
	}
	if _, err := net.LookupIP("127.0.0.3"); err != nil {
		t.Skipf("127.0.0.3 loopback alias unavailable: %v", err)
	}

	// 1) gated instance: STS_SERVING_GATE=1 and NO STS_MASTER_API — no
	// agent, hence no active fabric lease: the gate must stay CLOSED.
	gatedDir := t.TempDir()
	startSwarmDaemon(t, map[string]string{
		"STS_BIND_HOST":    "127.0.0.2",
		"STS_ROLE":         "node",
		"STS_SERVING_GATE": "1",
		"ADDR":             "127.0.0.2:8080",
	}, gatedDir, "-config", writeProps(t, gatedDir, "8080"), "-state", gatedDir)

	up := false
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if gateProbe("127.0.0.2:8080") == "closed" {
			up = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !up {
		t.Fatalf("gated daemon never refused a measurement connection with a zero-byte close; logs:\n%s", dLogs(t))
	}
	// EVERY subsequent connection is refused the same way
	for i := 0; i < 3; i++ {
		if got := gateProbe("127.0.0.2:8080"); got != "closed" {
			t.Fatalf("gated daemon probe %d = %q (want closed)", i, got)
		}
	}
	gatedLogs := dLogs(t)
	if !strings.Contains(gatedLogs, "serving gate: ENABLED") {
		t.Fatalf("the serving-gate ENABLED startup line is missing; logs:\n%s", gatedLogs)
	}
	if !strings.Contains(gatedLogs, "no STS_MASTER_API") {
		t.Fatalf("fixture drift: expected the standalone (no agent) log; logs:\n%s", gatedLogs)
	}

	// 2) default instance (STS_SERVING_GATE unset): behavior is UNCHANGED —
	// a standalone dev daemon serves GETIP locally.
	plainDir := t.TempDir()
	startSwarmDaemon(t, map[string]string{
		"STS_BIND_HOST": "127.0.0.3",
		"STS_ROLE":      "node",
		"ADDR":          "127.0.0.3:8080",
	}, plainDir, "-config", writeProps(t, plainDir, "8080"), "-state", plainDir)

	answered := false
	deadline = time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if got := getipProbe("127.0.0.3:8080"); strings.HasPrefix(got, "YOURIP ") {
			answered = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !answered {
		t.Fatalf("default (no STS_SERVING_GATE) daemon did not serve; logs:\n%s", dLogs(t))
	}
	c, err := net.DialTimeout("tcp", "127.0.0.3:8080", time.Second)
	if err != nil {
		t.Fatalf("dial default daemon: %v", err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte("GETIP\n")); err != nil {
		t.Fatalf("GETIP write: %v", err)
	}
	buf := make([]byte, 64)
	n, rerr := c.Read(buf)
	// the answer's IP is the kernel-chosen source of this loopback route
	// (127.0.0.1); the PROOF is that a full GETIP answer arrives at all.
	if rerr != nil || !strings.HasPrefix(string(buf[:n]), "YOURIP ") {
		t.Fatalf("GETIP on the default daemon -> %q err=%v", string(buf[:n]), rerr)
	}
}
