package executor

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// execFixture provisions a full local topology: a node identity (daemon
// state dir), an executor state dir with a controller- or node-role anchor,
// and (for controller role) the administration signer pre-created so the
// anchor can pin it.
type execFixture struct {
	nodeState string
	execState string
	socket    string
	adminPriv ed25519.PrivateKey
	nodeID    swarm.NodeID
}

func newFixture(t *testing.T, role string) *execFixture {
	t.Helper()
	f := &execFixture{
		nodeState: t.TempDir(),
		execState: t.TempDir(),
		socket:    filepath.Join(t.TempDir(), "executor.sock"),
	}
	id, err := swarm.LoadIdentity(f.nodeState)
	if err != nil {
		t.Fatal(err)
	}
	f.nodeID = id.NodeID()
	// administration signer lives ONLY in the root-owned executor state
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	f.adminPriv = priv // test-side knowledge of the signing key (node fixtures pin its pub)
	if role == "controller" {
		if err := os.MkdirAll(f.execState, 0o700); err != nil {
			t.Fatal(err)
		}
		f.adminPriv = priv
		b, _ := json.Marshal(map[string]string{"priv": hex.EncodeToString(priv)})
		if err := os.WriteFile(filepath.Join(f.execState, signerFile), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	anchor := Anchor{
		NetworkID: "net-test00000001",
		AdminPub:  hex.EncodeToString(priv.Public().(ed25519.PublicKey)),
		Role:      role,
		PinnedAt:  time.Now().Unix(),
		Source:    "installer",
	}
	ab, _ := json.Marshal(anchor)
	if err := os.WriteFile(filepath.Join(f.execState, anchorFile), ab, 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *execFixture) serve(t *testing.T) *Server {
	t.Helper()
	srv, err := New(Config{
		StateDir:   f.execState,
		NodeState:  f.nodeState,
		SocketPath: f.socket,
		Version:    "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	// Join the executor shutdown before TempDir cleanup: ListenAndServe
	// returns only after the worker and every serveConn goroutine exited, so
	// no journal/task write races the TempDir RemoveAll (the PR #7 class).
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.ListenAndServe(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Logf("executor shutdown did not complete within 10s")
		}
	})
	deadline := time.Now().Add(3 * time.Second)
	client := NewClient(f.socket)
	for {
		if resp, err := client.Ping(); err == nil && resp.OK {
			return srv
		}
		if time.Now().After(deadline) {
			t.Fatal("executor did not come up")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (f *execFixture) client() *Client { return NewClient(f.socket) }

// TestControllerSignsSelfTargetTaskQueuesAndExecutes proves the VPS-0
// self-administration path END TO END: the unprivileged daemon asks the
// root executor to sign a task targeted at the controller's own node; the
// executor signs AND feeds it through the SAME submit validation; the task
// executes; the result is retrievable with redacted output.
func TestControllerSignsSelfTargetTaskQueuesAndExecutes(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	c := f.client()
	resp, err := c.Sign(&SignRequest{
		TargetNode: string(f.nodeID),
		Argv:       []string{"/bin/sh", "-c", "echo self-admin-ok"},
		Note:       "self-test",
	})
	if err != nil || !resp.OK {
		t.Fatalf("sign: err=%v resp=%+v", err, resp)
	}
	if !resp.Sign.Queued {
		t.Fatal("self-target task must be queued locally")
	}
	taskID := resp.Sign.TaskID
	deadline := time.Now().Add(10 * time.Second)
	for {
		st, err := c.Status(taskID)
		if err != nil {
			t.Fatal(err)
		}
		if st.State == "completed" {
			if st.ExitCode == nil || *st.ExitCode != 0 {
				t.Fatalf("exit=%v", st.ExitCode)
			}
			if !strings.Contains(st.Output, "self-admin-ok") {
				t.Fatalf("output=%q", st.Output)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("task never completed (state=%s)", st.State)
		}
		time.Sleep(50 * time.Millisecond)
	}
	// audit journal exists and records the lifecycle
	jb, err := os.ReadFile(filepath.Join(f.execState, journalFile))
	if err != nil {
		t.Fatal("journal.jsonl must exist")
	}
	for _, want := range []string{`"event":"signed"`, `"event":"accepted"`, `"event":"started"`, `"event":"completed"`} {
		if !strings.Contains(string(jb), want) {
			t.Fatalf("journal missing %s: %s", want, jb)
		}
	}
}

// TestSignAndSealForRemoteNode produces a sealed envelope for a REMOTE
// target that only the REMOTE identity can open (the controller→node push
// path exercised end to end in the control tests).
func TestSignAndSealForRemoteNode(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	remoteDir := t.TempDir()
	remoteID, err := swarm.LoadIdentity(remoteDir)
	if err != nil {
		t.Fatal(err)
	}
	encPub, err := remoteID.X25519PubHex()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := f.client().Sign(&SignRequest{
		TargetNode: string(remoteID.NodeID()),
		EncPub:     encPub,
		Argv:       []string{"/bin/true"},
	})
	if err != nil || !resp.OK || resp.Sign.Queued {
		t.Fatalf("sign remote: err=%v resp=%+v", err, resp)
	}
	// the remote identity CAN open and verify the envelope...
	xr, err := remoteID.X25519Priv()
	if err != nil {
		t.Fatal(err)
	}
	inner, err := admintask.Open(jsonToSealed(t, resp.Sign.Sealed), xr)
	if err != nil {
		t.Fatalf("remote open: %v", err)
	}
	vt, err := admintask.VerifyInner(inner, pinnedAdminPub(t, f))
	if err != nil {
		t.Fatalf("remote verify: %v", err)
	}
	if vt.Task.TargetNode != string(remoteID.NodeID()) {
		t.Fatalf("target=%q", vt.Task.TargetNode)
	}
	// ...a DIFFERENT node cannot open it (confidentiality of the sealed body)
	otherDir := t.TempDir()
	otherID, _ := swarm.LoadIdentity(otherDir)
	xo, _ := otherID.X25519Priv()
	if _, err := admintask.Open(jsonToSealed(t, resp.Sign.Sealed), xo); err == nil {
		t.Fatal("envelope must be openable only by the target identity")
	}
}

func jsonToSealed(t *testing.T, raw []byte) *admintask.Sealed {
	t.Helper()
	var s admintask.Sealed
	if json.Unmarshal(raw, &s) != nil {
		t.Fatal("sealed parse")
	}
	return &s
}

// TestIdempotentDuplicateNotReExecuted proves duplicate submission returns
// the existing result without re-execution (P0-C §8.4 duplicate tasks).
func TestIdempotentDuplicateNotReExecuted(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	c := f.client()
	// run once: counter file marker proves single execution
	counter := filepath.Join(t.TempDir(), "counter")
	resp, err := c.Sign(&SignRequest{
		TargetNode: string(f.nodeID),
		Argv:       []string{"/bin/sh", "-c", fmt.Sprintf("echo x >> %s", counter)},
		Note:       "dup-test",
	})
	if err != nil || !resp.OK {
		t.Fatalf("sign: %v %+v", err, resp)
	}
	taskID := resp.Sign.TaskID
	waitState(t, c, taskID, 10*time.Second, "completed")
	// replay the SAME sealed envelope through the submit op (the exact bytes
	// the Sign op returned)
	r2, err := c.Submit(resp.Sign.Sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !r2.OK {
		t.Fatalf("idempotent duplicate must be OK: %+v", r2)
	}
	if !strings.Contains(r2.Reason, "duplicate") {
		t.Fatalf("duplicate reason missing: %+v", r2)
	}
	if r2.State != "completed" {
		t.Fatalf("duplicate state=%s", r2.State)
	}
	b, _ := os.ReadFile(counter)
	if strings.Count(strings.TrimSpace(string(b)), "x") != 1 {
		t.Fatalf("task re-executed on duplicate: %q", b)
	}
}

// TestReplayRejectedByDurableSequence proves a NEW task with an old
// sequence (the durable high-water) is rejected (P0-C replay defense).
func TestReplayRejectedByDurableSequence(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	c := f.client()
	resp, err := c.Sign(&SignRequest{TargetNode: string(f.nodeID), Argv: []string{"/bin/true"}, Note: "first"})
	if err != nil || !resp.OK {
		t.Fatalf("first sign: %v %+v", err, resp)
	}
	waitState(t, c, resp.Sign.TaskID, 10*time.Second, "completed")
	// craft a task with the SAME seq but a fresh id: the executor's durable
	// high-water must reject it even though it is freshly signed.
	adminPub := f.adminPriv.Public().(ed25519.PublicKey)
	task, err := admintask.BuildTask(adminPub, "net-test00000001", string(f.nodeID), []string{"/bin/true"}, "", 30, "replay-attack", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	inner, err := admintask.SignTask(f.adminPriv, task)
	if err != nil {
		t.Fatal(err)
	}
	sealedObj, err := admintask.Seal(inner, f.encPubOf(t), task.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	rawSealed, _ := json.Marshal(sealedObj)
	r, err := c.Submit(rawSealed)
	if err != nil {
		t.Fatal(err)
	}
	if r.OK || !strings.Contains(r.Error, "replay") {
		t.Fatalf("sequence replay must be rejected: %+v", r)
	}
}

// TestDisabledMarkerBlocksAcceptance proves local leave/revocation
// semantics: acceptance stops IMMEDIATELY and only the operator can clear.
func TestDisabledMarkerBlocksAcceptance(t *testing.T) {
	f := newFixture(t, "controller")
	f.serve(t)
	c := f.client()
	if err := c.DisableRequest("local leave test"); err != nil {
		t.Fatal(err)
	}
	ping, _ := c.Ping()
	if !ping.Disabled {
		t.Fatal("ping must report disabled")
	}
	resp, err := c.Sign(&SignRequest{TargetNode: string(f.nodeID), Argv: []string{"/bin/true"}})
	if err == nil && resp.OK {
		t.Fatal("signing must be refused while disabled")
	}
	// the marker is root-owned: Enable is the operator CLI path
	if err := Enable(f.execState); err != nil {
		t.Fatal(err)
	}
	ping2, _ := c.Ping()
	if ping2.Disabled {
		t.Fatal("operator enable must clear the marker")
	}
}

// TestNodeRoleRefusesToSign proves a NODE host can never mint Controller
// administration authority (P0-C/§15 boundary).
func TestNodeRoleRefusesToSign(t *testing.T) {
	f := newFixture(t, "node")
	f.serve(t)
	resp, err := f.client().Sign(&SignRequest{TargetNode: string(f.nodeID), Argv: []string{"/bin/true"}})
	if err == nil && resp.OK {
		t.Fatal("node-role executor must refuse to sign")
	}
	if !strings.Contains(resp.Error, "not the controller") {
		t.Fatalf("refusal reason: %+v", resp)
	}
}

// TestForeignSignatureRejectedOnSubmit proves the daemon-compromise
// boundary: arbitrary bytes or a foreign-signed envelope passed through
// the socket are rejected by the pinned anchor.
func TestForeignSignatureRejectedOnSubmit(t *testing.T) {
	f := newFixture(t, "node")
	f.serve(t)
	c := f.client()
	// garbage bytes
	if r, err := c.Submit([]byte(`{"v":"stsv1"}`)); err == nil && r.OK {
		t.Fatal("garbage envelope accepted")
	}
	// correctly sealed to the node, but signed by a FOREIGN key
	_, foreignPriv, _ := ed25519.GenerateKey(rand.Reader)
	id, _ := swarm.LoadIdentity(f.nodeState)
	encPub := f.encPubOfNode(t, id)
	task, err := admintask.BuildTask(foreignPriv.Public().(ed25519.PublicKey), "net-test00000001", string(f.nodeID), []string{"/bin/true"}, "", 30, "foreign", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	inner, err := admintask.SignTask(foreignPriv, task)
	if err != nil {
		t.Fatal(err)
	}
	sealedObj, err := admintask.Seal(inner, encPub, task.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	rawSealed, _ := json.Marshal(sealedObj)
	r, err := c.Submit(rawSealed)
	if err == nil && r.OK {
		t.Fatal("foreign-signed envelope must be rejected by the pinned administration anchor")
	}
	// wrong target: signed by the REAL admin key but aimed at another node
	// (we need the real admin key = the fixture's pinned pub — regenerate
	// with the same seed is impossible, so craft with a fresh pair and pin
	// that instead: use a second fixture anchor.)
	f2 := newFixture(t, "node")
	srv2, err := New(Config{StateDir: f2.execState, NodeState: f2.nodeState, SocketPath: f2.socket + "2", Version: "t"})
	if err != nil {
		t.Fatal(err)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	// Join this executor's shutdown too (same PR #7 class): its worker and
	// journal writes must finish before the fixture TempDirs disappear.
	done2 := make(chan struct{})
	go func() { defer close(done2); _ = srv2.ListenAndServe(ctx2) }()
	t.Cleanup(func() {
		cancel2()
		select {
		case <-done2:
		case <-time.After(10 * time.Second):
			t.Logf("secondary executor shutdown did not complete within 10s")
		}
	})
	c2 := NewClient(f2.socket + "2")
	waitUp(t, c2)
	f2Priv := f2.adminPriv
	f2Pub := f2Priv.Public().(ed25519.PublicKey)
	task2, err := admintask.BuildTask(f2Pub, "net-test00000001", "n-somebodyelse0001", []string{"/bin/true"}, "", 30, "wrong-target", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	inner2, err := admintask.SignTask(f2Priv, task2)
	if err != nil {
		t.Fatal(err)
	}
	sealed2obj, err := admintask.Seal(inner2, f2.encPubOfNode(t, mustIdentity(t, f2.nodeState)), task2.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	rawSealed2, _ := json.Marshal(sealed2obj)
	r2, err := c2.Submit(rawSealed2)
	if err == nil && r2.OK {
		t.Fatal("wrong-target task must be rejected")
	}
}

// TestExecutorRestartMarksInterruptedHonest proves durability honesty: a
// task left mid-flight by an executor restart reports "interrupted", never
// silently re-executes, and the sequence high-water survives.
func TestExecutorRestartMarksInterruptedHonest(t *testing.T) {
	f := newFixture(t, "controller")
	srv := f.serve(t)
	c := f.client()
	// a long-running task (sleep 30) that we interrupt
	resp, err := c.Sign(&SignRequest{TargetNode: string(f.nodeID), Argv: []string{"/bin/sleep", "30"}, TimeoutSec: 30})
	if err != nil || !resp.OK {
		t.Fatalf("sign: %v %+v", err, resp)
	}
	waitState(t, c, resp.Sign.TaskID, 5*time.Second, "running")
	// hard restart: simulate crash by building a fresh Server over the same dirs
	_ = srv
	srv2, err := New(Config{StateDir: f.execState, NodeState: f.nodeState, SocketPath: f.socket + "-new", Version: "t"})
	if err != nil {
		t.Fatal(err)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	// Join this executor's shutdown too (same PR #7 class): its worker and
	// journal writes must finish before the fixture TempDirs disappear.
	done2 := make(chan struct{})
	go func() { defer close(done2); _ = srv2.ListenAndServe(ctx2) }()
	t.Cleanup(func() {
		cancel2()
		select {
		case <-done2:
		case <-time.After(10 * time.Second):
			t.Logf("secondary executor shutdown did not complete within 10s")
		}
	})
	c2 := NewClient(f.socket + "-new")
	waitUp(t, c2)
	st, err := c2.Status(resp.Sign.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "interrupted" {
		t.Fatalf("interrupted task must be reported honestly, got %q", st.State)
	}
	// sequence high-water survives: replay of seq 1 impossible
	ping, _ := c2.Ping()
	if ping.SeqHigh < 1 {
		t.Fatalf("durable seq high-water lost: %d", ping.SeqHigh)
	}
}

func (f *execFixture) encPubOf(t *testing.T) string {
	t.Helper()
	id, err := swarm.LoadIdentity(f.nodeState)
	if err != nil {
		t.Fatal(err)
	}
	return f.encPubOfNode(t, id)
}

func (f *execFixture) encPubOfNode(t *testing.T, id *swarm.Identity) string {
	t.Helper()
	hx, err := id.X25519PubHex()
	if err != nil {
		t.Fatal(err)
	}
	return hx
}

func mustIdentity(t *testing.T, dir string) *swarm.Identity {
	t.Helper()
	id, err := swarm.LoadIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func pinnedAdminPub(t *testing.T, f *execFixture) ed25519.PublicKey {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.execState, anchorFile))
	if err != nil {
		t.Fatal(err)
	}
	var a Anchor
	if json.Unmarshal(b, &a) != nil {
		t.Fatal("anchor parse")
	}
	raw, _ := hex.DecodeString(a.AdminPub)
	return ed25519.PublicKey(raw)
}

func adminPrivOf(t *testing.T, f *execFixture) ed25519.PrivateKey {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.execState, signerFile))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if json.Unmarshal(b, &m) != nil {
		t.Fatal("signer parse")
	}
	raw, _ := hex.DecodeString(m["priv"])
	return ed25519.PrivateKey(raw)
}

func waitUp(t *testing.T, c *Client) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if r, err := c.Ping(); err == nil && r.OK {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("executor not up")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func waitState(t *testing.T, c *Client, taskID string, d time.Duration, want string) {
	t.Helper()
	deadline := time.Now().Add(d)
	for {
		st, err := c.Status(taskID)
		if err == nil && st.State == want {
			return
		}
		if time.Now().After(deadline) {
			if err == nil {
				t.Fatalf("timeout: task state=%s want=%s", st.State, want)
			}
			t.Fatalf("timeout waiting: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
