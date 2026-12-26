package control

// P0-C integration: the Controller-side administration channel end to end —
// issuance through the root-held administration signer, sealed delivery to
// a remote node's relay route, independent executor validation, status
// retrieval, revocation-on-leave, and the operator-bearer fail-closed
// surface. The full negative matrix lives in internal/admintask and
// internal/executor.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// adminFixture: a controller with a REAL root executor (controller role) and
// one remote node with its own REAL executor (node role) reachable through
// a NodeMuxApplier HTTP surface.
type adminFixture struct {
	ctrl        *APIServer
	ctrlMux     *http.ServeMux
	nodeMuxURL  string
	nodeSocket  string
	nodeExec    *executor.Client
	ctrlExecDir string
	nodeExecDir string
	// V50: exposed for the signed-status-query relay tests
	ctrlSocket string
	nodeID     string
}

func newAdminFixture(t *testing.T) *adminFixture {
	t.Helper()
	f := &adminFixture{}
	// ---- controller ----
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	f.ctrl = api
	f.ctrlMux = api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer test-op-token"
	}, "controller")
	f.ctrlExecDir = t.TempDir()
	ctrlNodeState := t.TempDir()
	ctrlID, err := swarm.LoadIdentity(ctrlNodeState)
	if err != nil {
		t.Fatal(err)
	}
	ctrlExecState := t.TempDir()
	// administration signer + controller-role anchor in the root-owned space
	_, adminPriv, _ := ed25519.GenerateKey(rand.Reader)
	b, _ := json.Marshal(map[string]string{"priv": hex.EncodeToString(adminPriv)})
	if err := os.WriteFile(filepath.Join(ctrlExecState, "admin_signer.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	anchor := executor.Anchor{NetworkID: api.NetworkID(), AdminPub: hex.EncodeToString(adminPriv.Public().(ed25519.PublicKey)), Role: "controller", PinnedAt: time.Now().Unix(), Source: "installer"}
	ab, _ := json.Marshal(anchor)
	if err := os.WriteFile(filepath.Join(ctrlExecState, "anchor.json"), ab, 0o600); err != nil {
		t.Fatal(err)
	}
	ctrlSocket := filepath.Join(t.TempDir(), "ctrl.sock")
	srv, err := executor.New(executor.Config{StateDir: ctrlExecState, NodeState: ctrlNodeState, SocketPath: ctrlSocket, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	// Join the executor shutdown before TempDir cleanup (the PR #7 class; the
	// CI-red TempDir race of run 48798520748 on 22a5ae9): ListenAndServe
	// returns only after the worker and every serveConn goroutine exited, so
	// no final journal or durable task write may race the RemoveAll.
	ctrlDone := make(chan struct{})
	go func() {
		defer close(ctrlDone)
		_ = srv.ListenAndServe(ctx)
	}()
	waitExecUp(t, ctrlSocket)
	f.ctrlSocket = ctrlSocket
	api.SetAdminChannel(executor.NewClient(ctrlSocket), string(ctrlID.NodeID()))
	// expose the admin pub in discovery/snapshots (like main.go does)
	if resp, err := executor.NewClient(ctrlSocket).Ping(); err == nil && resp.OK {
		api.SetAdminPub(resp.AdminPub)
	}
	// ---- remote node ----
	nodeState := t.TempDir()
	nodeID, err := swarm.LoadIdentity(nodeState)
	if err != nil {
		t.Fatal(err)
	}
	encPub, err := nodeID.X25519PubHex()
	if err != nil {
		t.Fatal(err)
	}
	f.nodeExecDir = t.TempDir()
	// every node executor pins the SAME controller administration pub
	nodeAdminPub := adminPriv.Public().(ed25519.PublicKey)
	na := executor.Anchor{NetworkID: api.NetworkID(), AdminPub: hex.EncodeToString(nodeAdminPub), Role: "node", PinnedAt: time.Now().Unix(), Source: "installer"}
	nab, _ := json.Marshal(na)
	if err := os.WriteFile(filepath.Join(f.nodeExecDir, "anchor.json"), nab, 0o600); err != nil {
		t.Fatal(err)
	}
	f.nodeSocket = filepath.Join(t.TempDir(), "node.sock")
	nSrv, err := executor.New(executor.Config{StateDir: f.nodeExecDir, NodeState: nodeState, SocketPath: f.nodeSocket, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	nodeDone := make(chan struct{})
	go func() {
		defer close(nodeDone)
		_ = nSrv.ListenAndServe(ctx)
	}()
	waitExecUp(t, f.nodeSocket)
	f.nodeExec = executor.NewClient(f.nodeSocket)
	f.nodeID = string(nodeID.NodeID())
	nodeMux := NodeMuxApplier(swarm.NewGossiper(nodeID.NodeID(), swarm.NewRegistry()), nil, nil, f.nodeExec, nil)
	nodeSrv := httptest.NewServer(nodeMux)
	t.Cleanup(nodeSrv.Close)
	f.nodeMuxURL = nodeSrv.URL

	nodeStateCache[f] = nodeState
	// enroll the remote node into the controller registry (with EncPub)
	nonce := api.Challenge(string(nodeID.NodeID()))
	e := Enrollment{
		NodeID: string(nodeID.NodeID()), PubKey: nodeID.Pub, Endpoint: nodeSrv.URL,
		Role: "node", EncPub: encPub, ConsentVersion: swarm.ToSVersion, TermsAccepted: true,
		ChallengeNonce: nonce,
	}
	e.ChallengeSig = ed25519.Sign(nodeID.Priv, []byte(e.Binder()))
	w := httptest.NewRecorder()
	f.ctrlMux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/swarm/v1/enroll", mustJSONReader(t, e)))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"accepted":true`) {
		t.Fatalf("enroll: %d %s", w.Code, w.Body.String())
	}
	// LIFO cleanup: cancel the executors and WAIT for both shutdowns to
	// finish BEFORE the TempDirs disappear — no journal or durable task
	// write may race the TempDir RemoveAll (run 48798520748).
	t.Cleanup(func() {
		cancel()
		for _, done := range []chan struct{}{ctrlDone, nodeDone} {
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Logf("executor shutdown did not complete within 10s")
			}
		}
	})
	return f
}

func mustJSONReader(t *testing.T, v any) *strings.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReader(string(b))
}

func waitExecUp(t *testing.T, socket string) {
	t.Helper()
	c := executor.NewClient(socket)
	deadline := time.Now().Add(3 * time.Second)
	for {
		if r, err := c.Ping(); err == nil && r.OK {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("executor %s not up", socket)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func issueTask(t *testing.T, f *adminFixture, nodeID string, argv []string) *AdminTaskRecord {
	t.Helper()
	rec, err := f.ctrl.IssueTask(issueRequest{NodeID: nodeID, Argv: argv, Note: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

// TestIssueTaskRemoteDeliveryAndStatus proves the full VPS-0 → VPS-1 path:
// the operator asks; the controller's ROOT executor signs+seals; the
// envelope crosses the node's relay route on HTTP; the NODE's root executor
// independently validates and executes; the controller polls the status and
// journals the terminal state.
func TestIssueTaskRemoteDeliveryAndStatus(t *testing.T) {
	f := newAdminFixture(t)
	nodeID := f.enrolledNodeID(t)
	rec := issueTask(t, f, nodeID, []string{"/bin/sh", "-c", "echo remote-admin-ok"})
	if rec.State != "delivered" {
		t.Fatalf("record state=%s reason=%s (want delivered)", rec.State, rec.Reason)
	}
	final := f.ctrl.WaitTask(rec.TaskID, 15*time.Second)
	if final == nil {
		t.Fatal("task record vanished")
	}
	if final.State != "completed" {
		t.Fatalf("final state=%s reason=%s output=%q", final.State, final.Reason, final.Output)
	}
	if !strings.Contains(final.Output, "remote-admin-ok") {
		t.Fatalf("output=%q", final.Output)
	}
	// durable journal on the controller side
	b, err := os.ReadFile(filepath.Join(f.ctrl.stateDirIfAny(), "admin_tasks.json"))
	if err != nil {
		t.Fatal("controller admin_tasks.json missing")
	}
	if !strings.Contains(string(b), rec.TaskID) || !strings.Contains(string(b), `"state":"completed"`) {
		t.Fatalf("journal incomplete: %s", b)
	}
	// the node executor's own journal proves independent validation/audit
	nb, err := os.ReadFile(filepath.Join(f.nodeExecDir, "journal.jsonl"))
	if err != nil {
		t.Fatal("node journal missing")
	}
	if !strings.Contains(string(nb), `"event":"accepted"`) || !strings.Contains(string(nb), `"event":"completed"`) {
		t.Fatalf("node journal incomplete: %s", nb)
	}
}

// TestIssueTaskUnknownAndRevokedNodes proves issuance is bounded by the
// verified membership registry.
func TestIssueTaskUnknownAndRevokedNodes(t *testing.T) {
	f := newAdminFixture(t)
	if _, err := f.ctrl.IssueTask(issueRequest{NodeID: "n-unknown0000000001", Argv: []string{"/bin/true"}}); err == nil {
		t.Fatal("unknown node must be refused")
	}
	nodeID := f.enrolledNodeID(t)
	// revoke via signed LEAVE
	id, _ := swarm.LoadIdentity(nodeStateOf(t, f))
	env, _ := id.Sign(swarm.LeaveRequest{NodeID: nodeID, At: time.Now().Unix()})
	b, _ := json.Marshal(env)
	w := httptest.NewRecorder()
	f.ctrlMux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/swarm/v1/leave", strings.NewReader(string(b))))
	if w.Code != 200 {
		t.Fatalf("leave: %d %s", w.Code, w.Body.String())
	}
	if _, err := f.ctrl.IssueTask(issueRequest{NodeID: nodeID, Argv: []string{"/bin/true"}}); err == nil {
		t.Fatal("revoked node must be refused")
	}
}

// TestRevokeOnLeaveMarksIssuedTasks proves the P0-D revocation rule: when a
// node leaves, issued-but-unfinished controller records are revoked so
// delivery stops (node-side expiry bounds disconnected revocation latency).
func TestRevokeOnLeaveMarksIssuedTasks(t *testing.T) {
	f := newAdminFixture(t)
	nodeID := f.enrolledNodeID(t)
	rec := issueTask(t, f, nodeID, []string{"/bin/sleep", "60"})
	if rec.State != "delivered" {
		t.Fatalf("state=%s reason=%s", rec.State, rec.Reason)
	}
	// LEAVE while the task runs
	id, _ := swarm.LoadIdentity(nodeStateOf(t, f))
	env, _ := id.Sign(swarm.LeaveRequest{NodeID: nodeID, At: time.Now().Unix()})
	b, _ := json.Marshal(env)
	w := httptest.NewRecorder()
	f.ctrlMux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/swarm/v1/leave", strings.NewReader(string(b))))
	if w.Code != 200 {
		t.Fatalf("leave: %d", w.Code)
	}
	final := f.ctrl.WaitTask(rec.TaskID, 5*time.Second)
	if final == nil || final.State != "revoked" {
		t.Fatalf("issued task must be revoked on leave, got %+v", final)
	}
}

// TestAdminTaskRoutesRequireOperatorBearer proves the fail-closed surface.
func TestAdminTaskRoutesRequireOperatorBearer(t *testing.T) {
	f := newAdminFixture(t)
	nodeID := f.enrolledNodeID(t)
	w := httptest.NewRecorder()
	f.ctrlMux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/swarm/v1/admin/tasks", strings.NewReader(
		`{"node_id":"`+nodeID+`","argv":["/bin/true"]}`)))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("no bearer: %d", w.Code)
	}
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swarm/v1/admin/tasks", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	f.ctrlMux.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong bearer: %d", w.Code)
	}
}

// TestUpdateWrapperDiagnostic proves the P0-D convenience wrapper rides the
// SAME signed channel (controller-signed, sealed, executor-validated) and
// returns the completed task plus a health verdict.
func TestUpdateWrapperDiagnostic(t *testing.T) {
	f := newAdminFixture(t)
	nodeID := f.enrolledNodeID(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/swarm/v1/admin/updates", strings.NewReader(
		`{"node_id":"`+nodeID+`","action":"diagnostic"}`))
	req.Header.Set("Authorization", "Bearer test-op-token")
	f.ctrlMux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("update wrapper: %d %s", w.Code, w.Body.String())
	}
	var body struct {
		OK     bool             `json:"ok"`
		Task   *AdminTaskRecord `json:"task"`
		Health string           `json:"health"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v (%s)", err, w.Body.String())
	}
	if !body.OK || body.Task == nil {
		t.Fatalf("wrapper not ok: %s", w.Body.String())
	}
	if body.Task.State != "completed" {
		t.Fatalf("wrapper task state=%s reason=%s", body.Task.State, body.Task.Reason)
	}
	if body.Task.Kind != "exec" || !strings.Contains(body.Task.Note, "preset:diagnostic") {
		t.Fatalf("wrapper did not ride the signed exec channel: %+v", body.Task)
	}
}

// ---- fixture helpers ----

func (f *adminFixture) enrolledNodeID(t *testing.T) string {
	t.Helper()
	for _, m := range f.ctrl.MembersList() {
		if m.Role == "node" {
			return string(m.ID)
		}
	}
	t.Fatal("no enrolled node")
	return ""
}

var nodeStateCache = map[*adminFixture]string{}

func nodeStateOf(t *testing.T, f *adminFixture) string {
	t.Helper()
	// the fixture's node identity lives in a TempDir we must remember
	if p, ok := nodeStateCache[f]; ok {
		return p
	}
	t.Fatal("node state dir not registered")
	return ""
}

func (a *APIServer) stateDirIfAny() string { return a.stateDir }
