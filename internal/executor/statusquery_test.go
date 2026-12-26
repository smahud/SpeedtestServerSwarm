package executor

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
)

func osWriteFile(p string, b []byte, mode os.FileMode) error { return os.WriteFile(p, b, mode) }
func filepathJoin(d, n string) string                        { return filepath.Join(d, n) }

// V50-S1 executor-side regression battery: the status_signed / sign_status
// socket ops.

// submitTestTask queues a completed task on a controller fixture and
// returns its task id.
func submitTestTask(t *testing.T, f *execFixture, srv *Server) string {
	t.Helper()
	c := f.client()
	resp, err := c.Sign(&SignRequest{
		TargetNode: string(f.nodeID),
		Argv:       []string{"true"},
		TimeoutSec: 30,
	})
	if err != nil || !resp.OK {
		t.Fatalf("sign: %v %+v", err, resp)
	}
	// wait for terminal state
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st, err := c.Status(resp.Sign.TaskID)
		if err == nil && (st.State == "completed" || st.State == "failed") {
			return resp.Sign.TaskID
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("task did not finish")
	return ""
}

func TestV50StatusSignedHappyPath(t *testing.T) {
	f := newFixture(t, "controller")
	srv := f.serve(t)
	_ = srv
	c := f.client()
	taskID := submitTestTask(t, f, srv)

	signed, err := c.SignStatus(string(f.nodeID), taskID)
	if err != nil {
		t.Fatalf("SignStatus: %v", err)
	}
	resp, err := c.StatusSigned(taskID, signed)
	if err != nil || !resp.OK {
		t.Fatalf("StatusSigned: %v %+v", err, resp)
	}
	if resp.TaskID != taskID {
		t.Fatalf("wrong task id %q", resp.TaskID)
	}
	if resp.State != "completed" {
		t.Fatalf("unexpected state %q", resp.State)
	}
}

func TestV50StatusSignedRequiresQuery(t *testing.T) {
	f := newFixture(t, "controller")
	srv := f.serve(t)
	c := f.client()
	taskID := submitTestTask(t, f, srv)

	// the plain local status op still works (controller self path)
	if resp, err := c.Status(taskID); err != nil || !resp.OK {
		t.Fatalf("local status: %v %+v", err, resp)
	}
	// status_signed WITHOUT a query body is refused
	resp, err := c.call(Request{Op: "status_signed", TaskID: taskID}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK {
		t.Fatal("status_signed without a signed query accepted")
	}
}

func TestV50StatusSignedNonceReplayRejected(t *testing.T) {
	f := newFixture(t, "controller")
	srv := f.serve(t)
	c := f.client()
	taskID := submitTestTask(t, f, srv)

	signed, err := c.SignStatus(string(f.nodeID), taskID)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := c.StatusSigned(taskID, signed); err != nil || !resp.OK {
		t.Fatalf("first use rejected: %v %+v", err, resp)
	}
	// replaying the SAME signed query must be rejected
	if resp, err := c.StatusSigned(taskID, signed); err == nil && resp.OK {
		t.Fatal("status query REPLAY accepted")
	}
}

func TestV50StatusSignedWrongAnchorRejected(t *testing.T) {
	f := newFixture(t, "controller")
	srv := f.serve(t)
	c := f.client()
	taskID := submitTestTask(t, f, srv)

	// mint a query with a DIFFERENT administration key
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	q, err := admintask.BuildStatusQuery(otherPriv.Public().(ed25519.PublicKey), "net-test00000001", string(f.nodeID), taskID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	body, err := admintask.SignStatusQuery(otherPriv, q)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := c.StatusSigned(taskID, body); err == nil && resp.OK {
		t.Fatal("foreign-key status query accepted")
	}
}

func TestV50SignStatusRefusedOnNodeRole(t *testing.T) {
	f := newFixture(t, "node")
	srv := f.serve(t)
	_ = srv
	c := f.client()
	if _, err := c.SignStatus("n-x", "t-1"); err == nil {
		t.Fatal("node-role executor minted a status query (must refuse: nodes can never mint read authority)")
	}
}

// V50-S3 regression battery: the routelink lease gate.

func writeControllerAnchor(t *testing.T, f *execFixture, controllerPub ed25519.PublicKey) {
	t.Helper()
	a := Anchor{
		NetworkID:     "net-test00000001",
		AdminPub:      hex.EncodeToString(f.adminPriv.Public().(ed25519.PublicKey)),
		Role:          "node",
		PinnedAt:      time.Now().Unix(),
		Source:        "installer",
		ControllerPub: hex.EncodeToString(controllerPub),
	}
	b, _ := json.Marshal(a)
	if err := writeFileFix(f.execState, anchorFile, b); err != nil {
		t.Fatal(err)
	}
}

func TestV50RouteLinkAddWithoutLeaseRefused(t *testing.T) {
	f := newFixture(t, "node")
	_, controllerPriv, _ := ed25519.GenerateKey(rand.Reader)
	writeControllerAnchor(t, f, controllerPriv.Public().(ed25519.PublicKey))
	srv := f.serve(t)
	_ = srv
	c := f.client()

	// structurally valid add, NO lease envelope → refused (fail closed)
	resp, err := c.RouteApply(&RouteLink{Action: "add", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK {
		t.Fatal("unleased routelink add accepted")
	}
}

func TestV50RouteLinkAddWithoutControllerAnchorRefused(t *testing.T) {
	// pre-V50 anchor (no controller_pub): the add direction fails closed
	f := newFixture(t, "node")
	srv := f.serve(t)
	_ = srv
	c := f.client()
	resp, err := c.RouteApply(&RouteLink{Action: "add", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK {
		t.Fatal("routelink add accepted without a pinned controller signer")
	}
}

func TestV50RouteLinkAddWithValidLeaseAccepted(t *testing.T) {
	f := newFixture(t, "node")
	_, controllerPriv, _ := ed25519.GenerateKey(rand.Reader)
	writeControllerAnchor(t, f, controllerPriv.Public().(ed25519.PublicKey))
	srv := f.serve(t)
	_ = srv
	c := f.client()

	lease := testLeaseFor("net-test00000001", string(f.nodeID), "192.0.2.10", 32, "lo", time.Now().Unix()+600)
	env, err := signLeaseFix(controllerPriv, lease)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(env)
	resp, err := c.call(Request{Op: "routelink", Route: &RouteLink{Action: "add", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo"}, Lease: raw}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// NOTE: the actual `ip addr add` may or may not succeed in the test
	// environment; the SECURITY assertion is that the op got PAST the lease
	// gate (i.e. the error, if any, is an iproute2 error, NOT a lease
	// refusal). A lease refusal returns OK=false with "route lease" text.
	if !resp.OK && !contains(resp.Error, "idempotent") && contains(resp.Error, "lease") {
		t.Fatalf("valid lease refused: %+v", resp)
	}
	if !resp.OK && !contains(resp.Error, "ip addr") && !contains(resp.Error, "idempotent") {
		t.Fatalf("unexpected rejection class: %+v", resp)
	}
}

func TestV50RouteLinkAddLeaseMismatchRefused(t *testing.T) {
	f := newFixture(t, "node")
	_, controllerPriv, _ := ed25519.GenerateKey(rand.Reader)
	writeControllerAnchor(t, f, controllerPriv.Public().(ed25519.PublicKey))
	srv := f.serve(t)
	_ = srv
	c := f.client()

	// lease authorizes 192.0.2.10/32 on lo, but the request asks for a
	// DIFFERENT VIP → the typed request must not diverge from the lease
	lease := testLeaseFor("net-test00000001", string(f.nodeID), "192.0.2.10", 32, "lo", time.Now().Unix()+600)
	env, err := signLeaseFix(controllerPriv, lease)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(env)
	resp, err := c.call(Request{Op: "routelink", Route: &RouteLink{Action: "add", VIP: "192.0.2.99", PrefixLen: 32, Iface: "lo"}, Lease: raw}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK {
		t.Fatal("lease/request VIP mismatch accepted")
	}

	// lease bound to a DIFFERENT node → refused
	lease2 := testLeaseFor("net-test00000001", "n-someothernode00000", "192.0.2.10", 32, "lo", time.Now().Unix()+600)
	env2, err := signLeaseFix(controllerPriv, lease2)
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := json.Marshal(env2)
	resp2, err := c.call(Request{Op: "routelink", Route: &RouteLink{Action: "add", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo"}, Lease: raw2}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if resp2.OK {
		t.Fatal("lease bound to a foreign node accepted")
	}

	// EXPIRED lease → refused (valid window, but past the skew tolerance)
	lease3 := testLeaseFor("net-test00000001", string(f.nodeID), "192.0.2.10", 32, "lo", time.Now().Unix()-(routeplan.LeaseSkewSec+60))
	lease3.IssuedAt = time.Now().Unix() - 3600
	env3, err := signLeaseFix(controllerPriv, lease3)
	if err != nil {
		t.Fatal(err)
	}
	raw3, _ := json.Marshal(env3)
	resp3, err := c.call(Request{Op: "routelink", Route: &RouteLink{Action: "add", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo"}, Lease: raw3}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if resp3.OK {
		t.Fatal("expired lease accepted")
	}
}

func TestV50RouteLinkBadIfaceRejected(t *testing.T) {
	f := newFixture(t, "node")
	srv := f.serve(t)
	_ = srv
	c := f.client()
	// shell-metacharacter interface name — structurally invalid (V50-S3)
	resp, err := c.RouteApply(&RouteLink{Action: "del", VIP: "192.0.2.10", PrefixLen: 32, Iface: "lo;rm -rf /"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK {
		t.Fatal("invalid interface name accepted")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

// ---- helpers ----

func writeFileFix(dir, name string, b []byte) error {
	return osWriteFile(filepathJoin(dir, name), b, 0o600)
}

func testLeaseFor(networkID, nodeID, vip string, plen int, iface string, expires int64) routeplan.RouteLease {
	return routeplan.RouteLease{
		Version:   routeplan.LeaseVersion,
		NetworkID: networkID,
		NodeID:    nodeID,
		VIP:       vip,
		PrefixLen: plen,
		Iface:     iface,
		Rev:       1,
		Weight:    128,
		IssuedAt:  time.Now().Unix() - 5,
		ExpiresAt: expires,
		Nonce:     "0123456789abcdef",
	}
}

func signLeaseFix(priv ed25519.PrivateKey, l routeplan.RouteLease) (routeplan.LeaseEnvelope, error) {
	return routeplan.SignLease(priv, l)
}
