package control

// P0-C: Controller-side privileged administration task channel.
//
// AUTHORITY: only the Master Controller originates privileged tasks. The
// HTTP surface below is OPERATOR-BEARER authenticated (the same wrap() as
// every admin route — fail closed with no token) and every issuance goes
// through the controller's ROOT-OWNED executor, which holds the
// administration signer. The unprivileged controller daemon supplies only
// the target parameters (from its verified membership registry) and relays
// the sealed envelope; it never holds the administration private key.
//
// DELIVERY: a task targeted at the controller's own node (VPS-0
// self-administration) is queued through the SAME executor submit path —
// identical signature, target, replay, expiry and audit validation, no local
// privilege bypass. A task for a remote node is pushed over HTTP(S) to the
// node's POST /swarm/v1/admin/tasks route riding the approved 8080 surface;
// the envelope itself is end-to-end sealed to the node's identity key, so
// the channel stays confidential and authentic even over plain HTTP
// (a demonstrably equivalent authenticated+encrypted channel that preserves
// the approved port boundary without touching the Ookla protocol).
//
// REVOCATION: when a node leaves or is revoked, its issued-but-unfinished
// records are marked revoked; the controller stops delivering, and node-
// side expiry bounds disconnected revocation latency.
//
// CONVENIENCE WRAPPERS (P0-D): typed presets (diagnostic, project_update,
// os_update, restart_service) are wrappers over the SAME signed task
// channel — they are not the authority ceiling; arbitrary root
// commands/scripts remain the authority (ToS §3).

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
	"github.com/smahud/SpeedtestServerSwarm/internal/executor"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// AdminTaskRecord is the controller's durable issuance journal entry
// (stateDir/admin_tasks.json, bounded).
type AdminTaskRecord struct {
	TaskID      string `json:"task_id"`
	IdemKey     string `json:"idem_key"`
	NodeID      string `json:"node_id"` // target
	Note        string `json:"note,omitempty"`
	Kind        string `json:"kind"` // exec | preset:<action>
	ArgvBrief   string `json:"argv_brief,omitempty"`
	Seq         int64  `json:"seq"`
	State       string `json:"state"` // issued | delivered | completed | failed | interrupted | rejected | undelivered | revoked
	Reason      string `json:"reason,omitempty"`
	ExitCode    *int   `json:"exit_code,omitempty"`
	Output      string `json:"output,omitempty"` // REDACTED bounded excerpt of the last poll
	IssuedAt    int64  `json:"issued_at"`
	DeliveredAt int64  `json:"delivered_at,omitempty"`
	FinishedAt  int64  `json:"finished_at,omitempty"`
}

const (
	adminTasksFile     = "admin_tasks.json"
	adminTasksMax      = 256
	adminTaskOutputMax = 2048
	waitPollEvery      = 2 * time.Second
)

// SetAdminChannel wires the controller's administration channel: the local
// root-executor client (sign + self-submit + self-status) and the
// controller's own node id. Without wiring, the admin task routes answer
// 503 fail-closed.
func (a *APIServer) SetAdminChannel(exec *executor.Client, selfNodeID string) {
	a.mu.Lock()
	a.adminExec = exec
	a.selfNodeID = selfNodeID
	a.mu.Unlock()
}

// loadAdminTasks restores the durable issuance journal (fail closed on
// corruption — the controller refuses to start with unknown task state).
func (a *APIServer) loadAdminTasks() error {
	b, err := os.ReadFile(filepath.Join(a.stateDir, adminTasksFile))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var list []*AdminTaskRecord
	if err := json.Unmarshal(b, &list); err != nil {
		return fmt.Errorf("control: corrupt %s: %w", adminTasksFile, err)
	}
	for _, rec := range list {
		if rec == nil || rec.TaskID == "" {
			continue
		}
		cp := *rec
		a.adminTasks[rec.TaskID] = &cp
		a.adminTaskOrder = append(a.adminTaskOrder, rec.TaskID)
	}
	return nil
}

func (a *APIServer) persistAdminTasksLocked() error {
	list := make([]*AdminTaskRecord, 0, len(a.adminTasks))
	for _, id := range a.adminTaskOrder {
		if rec, ok := a.adminTasks[id]; ok {
			list = append(list, rec)
		}
	}
	if len(list) > adminTasksMax {
		list = list[len(list)-adminTasksMax:]
	}
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	// V50-S5: durable (fsync) write — the issuance journal is transactional.
	return durable.WriteFileAtomic(filepath.Join(a.stateDir, adminTasksFile), b, 0o600)
}

// issueRequest is the operator request shape for POST /swarm/v1/admin/tasks.
type issueRequest struct {
	NodeID     string   `json:"node_id"`
	Argv       []string `json:"argv,omitempty"`
	Script     string   `json:"script,omitempty"`
	TimeoutSec int      `json:"timeout_sec,omitempty"`
	Note       string   `json:"note,omitempty"`
	IdemKey    string   `json:"idem_key,omitempty"`
}

// IssueTask validates the operator request against the verified membership
// registry, asks the root executor to SIGN+SEAL the task with the
// administration signer, delivers it and records the durable lifecycle.
func (a *APIServer) IssueTask(req issueRequest) (*AdminTaskRecord, error) {
	if req.NodeID == "" {
		return nil, fmt.Errorf("node_id required")
	}
	if len(req.Argv) == 0 && strings.TrimSpace(req.Script) == "" {
		return nil, fmt.Errorf("argv or script required (full root authority; the convenience presets are wrappers, not the boundary)")
	}
	a.mu.Lock()
	exec := a.adminExec
	self := a.selfNodeID
	member, ok := a.members[req.NodeID]
	a.mu.Unlock()
	if exec == nil {
		return nil, fmt.Errorf("administration channel not configured (root executor unavailable)")
	}
	if !ok {
		return nil, fmt.Errorf("unknown node %s (only enrolled members may be administered)", req.NodeID)
	}
	if member.Health == "revoked" {
		return nil, fmt.Errorf("node %s is revoked; no new privileged tasks", req.NodeID)
	}
	targetEncPub := ""
	if req.NodeID != self {
		if len(member.EncPub) != 64 {
			return nil, fmt.Errorf("node %s has no task encryption key on record (node predates the P0 admin channel; upgrade it)", req.NodeID)
		}
		targetEncPub = member.EncPub
	}
	resp, err := exec.Sign(&executor.SignRequest{
		TargetNode: req.NodeID,
		EncPub:     targetEncPub,
		Argv:       req.Argv,
		Script:     req.Script,
		TimeoutSec: req.TimeoutSec,
		Note:       req.Note,
		IdemKey:    req.IdemKey,
	})
	if err != nil {
		return nil, fmt.Errorf("administration signer unreachable: %w", err)
	}
	if !resp.OK || resp.Sign == nil {
		return nil, fmt.Errorf("signing refused: %s", resp.Error)
	}
	rec := &AdminTaskRecord{
		TaskID: resp.Sign.TaskID, NodeID: req.NodeID,
		Note: req.Note, Kind: "exec",
		ArgvBrief: admintask.Redact(presetBrief(req.Argv, req.Script)),
		IssuedAt:  time.Now().Unix(),
		State:     "issued",
	}
	a.mu.Lock()
	a.adminTasks[rec.TaskID] = rec
	a.adminTaskOrder = append(a.adminTaskOrder, rec.TaskID)
	if err := a.persistAdminTasksLocked(); err != nil {
		delete(a.adminTasks, rec.TaskID)
		a.adminTaskOrder = a.adminTaskOrder[:len(a.adminTaskOrder)-1]
		a.mu.Unlock()
		return nil, fmt.Errorf("durable task journal write failed: %w", err)
	}
	a.mu.Unlock()

	// delivery
	if resp.Sign.Queued {
		// self-target: the executor already accepted it through the identical
		// submit/validation path.
		rec.State = "delivered"
		rec.DeliveredAt = time.Now().Unix()
	} else {
		delivered, reason := a.deliverTo(member.Endpoint, resp.Sign.Sealed)
		if delivered {
			rec.State = "delivered"
			rec.DeliveredAt = time.Now().Unix()
		} else {
			rec.State = "undelivered"
			rec.Reason = reason
			rec.FinishedAt = time.Now().Unix()
		}
	}
	a.mu.Lock()
	a.persistAdminTasksLocked() // best-effort status update; the issue write above already failed visibly
	a.mu.Unlock()
	return rec, nil
}

func presetBrief(argv []string, script string) string {
	if len(argv) > 0 {
		return fmt.Sprintf("argv[%d]: %s …", len(argv), argv[0])
	}
	return "script"
}

// deliverTo pushes the sealed envelope to the node's admin route on the
// approved 8080 surface. The envelope is end-to-end sealed; this transport
// hop never exposes task content.
func (a *APIServer) deliverTo(endpoint string, sealed []byte) (bool, string) {
	target := strings.TrimSuffix(endpoint, "/") + "/swarm/v1/admin/tasks"
	req, err := http.NewRequest(http.MethodPost, target, strings.NewReader(string(sealed)))
	if err != nil {
		return false, err.Error()
	}
	req.Header.Set("Content-Type", "application/json")
	// V49-C1: guarded dial (SSRF) — was a plain http.Client.
	client := a.guardedHTTPClient(20 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return false, admintask.Redact(err.Error())
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return false, fmt.Sprintf("node answered %d", resp.StatusCode)
	}
	return true, ""
}

// refreshTaskState polls the live executor state for a record (socket for
// self-target; the node's status route for remote) and updates the durable
// journal. Terminal states are frozen.
func (a *APIServer) refreshTaskState(rec *AdminTaskRecord) {
	switch rec.State {
	case "completed", "failed", "interrupted", "rejected", "revoked", "undelivered":
		return
	}
	a.mu.Lock()
	exec := a.adminExec
	self := a.selfNodeID
	a.mu.Unlock()
	if exec == nil {
		return
	}
	var (
		state  string
		reason string
		code   *int
		output string
	)
	if rec.NodeID == self {
		resp, err := exec.Status(rec.TaskID)
		if err != nil || !resp.OK {
			return
		}
		state, reason, code, output = resp.State, resp.Reason, resp.ExitCode, resp.Output
	} else {
		a.mu.Lock()
		member, ok := a.members[rec.NodeID]
		a.mu.Unlock()
		if !ok || member.Endpoint == "" {
			return
		}
		target := strings.TrimSuffix(member.Endpoint, "/") + "/swarm/v1/admin/tasks/" + rec.TaskID
		// V50-S1: status reads are AUTHENTICATED — mint a short-lived
		// controller-SIGNED status query with the root-held administration
		// signer and present it in the X-Status-Query header. The
		// node-side executor verifies signature, binding, window and
		// nonce before answering.
		signedQ, err := exec.SignStatus(rec.NodeID, rec.TaskID)
		if err != nil {
			return
		}
		reqQ, err := http.NewRequest(http.MethodGet, target, nil)
		if err != nil {
			return
		}
		reqQ.Header.Set("X-Status-Query", string(signedQ))
		// V49-C1: guarded dial (SSRF) — was a plain http.Client.
		client := a.guardedHTTPClient(15 * time.Second)
		resp, err := client.Do(reqQ)
		if err != nil || resp.StatusCode != 200 {
			return
		}
		var body executor.Response
		if json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&body) != nil || !body.OK {
			return
		}
		state, reason, code, output = body.State, body.Reason, body.ExitCode, body.Output
	}
	switch state {
	case "queued", "running":
		// in flight: keep waiting
	case "completed", "failed", "interrupted", "rejected":
		rec.State = state
		rec.Reason = reason
		rec.ExitCode = code
		rec.Output = clipOutput(output)
		rec.FinishedAt = time.Now().Unix()
		a.mu.Lock()
		a.persistAdminTasksLocked()
		a.mu.Unlock()
	}
}

func clipOutput(s string) string {
	s = admintask.Redact(s)
	if len(s) > adminTaskOutputMax {
		return s[:adminTaskOutputMax] + "\n[clipped]"
	}
	return s
}

// WaitTask polls a task until a terminal state or the deadline. The
// controller daemon may restart mid-wait (e.g. a restart_service task on
// itself); the durable journal and the executor's own records keep the
// result retrievable afterwards.
func (a *APIServer) WaitTask(taskID string, deadline time.Duration) *AdminTaskRecord {
	deadlineAt := time.Now().Add(deadline)
	for {
		a.mu.Lock()
		rec, ok := a.adminTasks[taskID]
		var cp *AdminTaskRecord
		if ok {
			c := *rec
			cp = &c
		}
		a.mu.Unlock()
		if !ok {
			return nil
		}
		switch cp.State {
		case "completed", "failed", "interrupted", "rejected", "revoked", "undelivered":
			return cp
		}
		if time.Now().After(deadlineAt) {
			return cp
		}
		// refresh the LIVE state (not the frozen copy). refreshTaskState takes
		// its own locks, so it must NOT be called holding a.mu.
		a.mu.Lock()
		live, ok2 := a.adminTasks[taskID]
		a.mu.Unlock()
		if ok2 {
			a.refreshTaskState(live)
			a.mu.Lock()
			c := *live
			a.mu.Unlock()
			if terminal(c.State) {
				return &c
			}
		}
		time.Sleep(waitPollEvery)
	}
}

func terminal(state string) bool {
	switch state {
	case "completed", "failed", "interrupted", "rejected", "revoked", "undelivered":
		return true
	}
	return false
}

// revokeAdminTasksLocked marks every unfinished task for a revoked/left
// node. The controller stops delivering; node-side expiry bounds the
// disconnected revocation latency (ToS §8).
func (a *APIServer) revokeAdminTasksLocked(nodeID string) {
	dirty := false
	for _, rec := range a.adminTasks {
		if rec.NodeID == nodeID && !terminal(rec.State) {
			rec.State = "revoked"
			rec.Reason = "node left/revoked; delivery stopped, node-side expiry applies"
			rec.FinishedAt = time.Now().Unix()
			dirty = true
		}
	}
	if dirty {
		a.persistAdminTasksLocked()
	}
}

// ---- HTTP handlers (operator bearer via wrap()) ----

func (a *APIServer) handleAdminTaskIssue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req issueRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&req); err != nil {
		jsonResp(w, map[string]any{"ok": false, "error": "bad json"})
		return
	}
	rec, err := a.IssueTask(req)
	if err != nil {
		jsonResp(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	jsonResp(w, map[string]any{"ok": true, "task": rec})
}

func (a *APIServer) handleAdminTaskList(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	out := make([]*AdminTaskRecord, 0, len(a.adminTasks))
	n := 0
	for i := len(a.adminTaskOrder) - 1; i >= 0 && n < 64; i-- {
		if rec, ok := a.adminTasks[a.adminTaskOrder[i]]; ok {
			c := *rec
			out = append(out, &c)
			n++
		}
	}
	a.mu.Unlock()
	jsonResp(w, map[string]any{"ok": true, "tasks": out})
}

func (a *APIServer) handleAdminTaskGet(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/swarm/v1/admin/tasks/")
	if id == "" || strings.Contains(id, "/") {
		jsonResp(w, map[string]any{"ok": false, "error": "task id required"})
		return
	}
	a.mu.Lock()
	rec, ok := a.adminTasks[id]
	var cp *AdminTaskRecord
	if ok {
		c := *rec
		cp = &c
	}
	a.mu.Unlock()
	if !ok {
		jsonResp(w, map[string]any{"ok": false, "error": "unknown task"})
		return
	}
	a.refreshTaskState(cp)
	jsonResp(w, map[string]any{"ok": true, "task": cp})
}

// updateRequest is the operator request for the convenience lifecycle
// wrappers (P0-D): typed presets over the SAME signed task channel.
type updateRequest struct {
	NodeID     string `json:"node_id"`
	Action     string `json:"action"` // diagnostic | project_update | os_update | restart_service
	TimeoutSec int    `json:"timeout_sec,omitempty"`
	Note       string `json:"note,omitempty"`
}

func (a *APIServer) handleAdminUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req updateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		jsonResp(w, map[string]any{"ok": false, "error": "bad json"})
		return
	}
	a.mu.Lock()
	self := a.selfNodeID
	member, ok := a.members[req.NodeID]
	a.mu.Unlock()
	if !ok {
		jsonResp(w, map[string]any{"ok": false, "error": "unknown node " + req.NodeID})
		return
	}
	// wrapper argv: role-aware paths for the node layout
	workdir := "/opt/speedtestserver-node"
	unit := "speedtestserver-node.service"
	if req.NodeID == self {
		workdir = "/opt/speedtestserver"
		unit = "speedtestserver.service"
	}
	if ok && member.Role == "controller+node" {
		workdir = "/opt/speedtestserver"
		unit = "speedtestserver.service"
	}
	var argv []string
	switch req.Action {
	case "diagnostic":
		argv = []string{"/bin/sh", "-c",
			"uname -a; uptime; free -m; df -h /; ss -s; systemctl --failed --no-pager; systemctl status " + unit + " --no-pager -l | head -n 40"}
	case "project_update":
		argv = []string{"/bin/sh", "-c",
			"set -a; [ -r " + workdir + "/.env ] && . " + workdir + "/.env; set +a; exec bash " + workdir + "/auto-update.sh"}
	case "os_update":
		argv = []string{"/bin/sh", "-c",
			"export DEBIAN_FRONTEND=noninteractive; apt-get update -q && apt-get upgrade -y -q"}
	case "restart_service":
		argv = []string{"systemctl", "restart", unit}
	default:
		jsonResp(w, map[string]any{"ok": false, "error": "unknown action " + req.Action + " (diagnostic|project_update|os_update|restart_service)"})
		return
	}
	timeout := req.TimeoutSec
	if timeout <= 0 {
		switch req.Action {
		case "os_update":
			timeout = 1800
		case "project_update":
			timeout = 600
		default:
			timeout = 300
		}
		if timeout > admintask.MaxTimeout {
			timeout = admintask.MaxTimeout
		}
	}
	note := req.Note
	if note == "" {
		note = "preset:" + req.Action
	} else {
		note = "preset:" + req.Action + " " + note
	}
	rec, err := a.IssueTask(issueRequest{
		NodeID: req.NodeID, Argv: argv, TimeoutSec: timeout, Note: note,
	})
	if err != nil {
		jsonResp(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	// bounded wait: staged rollout needs the result + a health check before
	// the operator proceeds to the next host.
	wait := time.Duration(timeout+120) * time.Second
	if wait > 50*time.Minute {
		wait = 50 * time.Minute
	}
	final := a.WaitTask(rec.TaskID, wait)
	if final == nil {
		final = rec
	}
	// health check after any mutating preset
	health := ""
	if req.Action != "diagnostic" {
		a.mu.Lock()
		m, ok := a.members[req.NodeID]
		a.mu.Unlock()
		if ok && m.Endpoint != "" {
			health = a.probeHTTPHealthGuarded(m.Endpoint)
		}
	}
	jsonResp(w, map[string]any{"ok": true, "task": final, "health": health})
}

// probeHTTPHealthGuarded does a direct bounded GET {endpoint}/swarm/v1/health
// through the V49-C1 SSRF-guarded transport.
func (a *APIServer) probeHTTPHealthGuarded(endpoint string) string {
	// V49-C1: guarded dial (SSRF) — was a plain http.Client.
	client := a.guardedHTTPClient(8 * time.Second)
	resp, err := client.Get(strings.TrimSuffix(endpoint, "/") + "/swarm/v1/health")
	if err != nil {
		return "unreachable: " + admintask.Redact(err.Error())
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
	if resp.StatusCode == 200 {
		return "ok"
	}
	return fmt.Sprintf("status %d", resp.StatusCode)
}

var _ = hex.EncodeToString
var _ = swarm.Member{}
