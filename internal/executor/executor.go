// Package executor implements the P0-C root-owned privileged executor and
// the daemon-side local IPC client for it.
//
// ISOLATION MODEL (CONTRACT §0.2.2, §3, §5, SECURITY.md):
//
//   - The network-facing daemon (measurement + control planes) stays
//     least-privilege. It NEVER gains root from being able to deliver
//     tasks: the executor is a SEPARATE root-owned systemd service whose
//     only ingress is a unix socket with restrictive permissions
//     (0660 root:<daemon-group>, or 0600 owner-only in single-user labs).
//   - The executor independently re-derives and verifies EVERYTHING from
//     the raw sealed envelope bytes: decryption with the node identity
//     (read directly from the daemon state dir as root), the
//     administration-signature check against its OWN root-owned pinned
//     anchor (never a daemon-writable copy), network/target binding,
//     validity window, durable per-issuer sequence high-water, payload
//     digest and the local disable/revocation markers. It never trusts
//     the daemon's parsing, counters or liveness claims.
//   - What a compromised unprivileged daemon CAN do is at most: relay
//     envelopes it cannot forge, replay envelopes it has seen (the durable
//     journal rejects), drop or delay tasks (DoS), or request a local
//     disable (which only removes authority — the marker is root-owned
//     and cannot be cleared through the socket).
//   - On the CONTROLLER host the executor additionally holds the
//     administration SIGNER (admin_signer.json, root 0600) and exposes the
//     "sign" op to the local daemon only when the pinned anchor declares
//     role=controller. This keeps full root authority usable for VPS-0
//     self-administration while the private key stays out of the
//     daemon-writable space. Node-role executors REFUSE to sign (a node can
//     never mint Controller authority).
//   - Local leave / controller-observed revocation write a root-owned
//     disable marker; acceptance of privileged tasks stops IMMEDIATELY,
//     offline included. Clearing the marker is an operator (root) action.
//
// DURABILITY: accepted tasks and the sequence high-water are persisted
// BEFORE acknowledgement; results are journaled; a crash mid-execution is
// reported honestly ("interrupted") after restart — never silently
// re-executed.
package executor

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/admintask"
	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// Request is the unix-socket wire protocol (one JSON object per line).
type Request struct {
	Op           string          `json:"op"`                        // ping | submit | status | list | sign | disable | revoke
	Sealed       json.RawMessage `json:"sealed,omitempty"`          // submit: raw Sealed envelope bytes
	TaskID       string          `json:"task_id,omitempty"`         // status: task id
	Reason       string          `json:"reason,omitempty"`          // disable/revoke
	Sign         *SignRequest    `json:"sign,omitempty"`            // sign: build+sign+seal a task
	Route        *RouteLink      `json:"route,omitempty"`           // routelink: V15 typed serving-VIP op
	StatusQuery  json.RawMessage `json:"status_query,omitempty"`    // status_signed: the SIGNED status-query body (V50-S1)
	StatusTarget *StatusTarget   `json:"status_target,omitempty"`   // sign_status: what to mint a query for (V50-S1)
	Lease        json.RawMessage `json:"lease,omitempty"`           // routelink/steerlink add: the controller-SIGNED lease envelope (V50-S3)
	Steer        *SteerLink      `json:"steer,omitempty"`           // steerlink: V64 typed C-3' DNAT-to-local op
	SteerRec     *SteerReconcile `json:"steer_reconcile,omitempty"` // steerreconcile: V66 P0-06 restart reconciliation
}

// StatusTarget names the {target_node, task_id} a minted status query is
// bound to (sign_status op).
type StatusTarget struct {
	TargetNode string `json:"target_node"`
	TaskID     string `json:"task_id"`
}

// SignRequest asks a CONTROLLER-role executor to build, sign and seal a
// task with the root-held administration signer. The executor uses its OWN
// clock and durable sequence counter; the daemon supplies only the target
// parameters (from its verified membership registry).
type SignRequest struct {
	TargetNode string   `json:"target_node"` // exact NodeID
	EncPub     string   `json:"enc_pub"`     // target Member.EncPub (64 hex)
	Argv       []string `json:"argv,omitempty"`
	Script     string   `json:"script,omitempty"`
	TimeoutSec int      `json:"timeout_sec"`
	Note       string   `json:"note,omitempty"`
	IdemKey    string   `json:"idem_key,omitempty"`
}

// SignResult carries the sealed envelope (for remote push) plus the local
// queue state (for self-target tasks).
type SignResult struct {
	Sealed json.RawMessage `json:"sealed"`
	TaskID string          `json:"task_id"`
	Queued bool            `json:"queued"` // true: target == self, locally queued
}

// Response is the uniform socket reply.
type Response struct {
	OK          bool          `json:"ok"`
	Error       string        `json:"error,omitempty"`
	Disabled    bool          `json:"disabled,omitempty"`   // ping
	Anchor      bool          `json:"anchor,omitempty"`     // ping: pinned admin anchor present
	Role        string        `json:"role,omitempty"`       // ping: controller|node
	NodeID      string        `json:"node_id,omitempty"`    // ping
	NetworkID   string        `json:"network_id,omitempty"` // ping
	AdminPub    string        `json:"admin_pub,omitempty"`  // ping: pinned administration signer public half (PUBLIC data)
	Version     string        `json:"version,omitempty"`    // ping
	TaskID      string        `json:"task_id,omitempty"`    // submit/sign/status
	State       string        `json:"state,omitempty"`      // queued|running|completed|failed|interrupted|rejected
	Reason      string        `json:"reason,omitempty"`     // rejection reason (redacted)
	ExitCode    *int          `json:"exit_code,omitempty"`  // status/completed
	Output      string        `json:"output,omitempty"`     // status: REDACTED bounded output
	SeqHigh     int64         `json:"seq_high,omitempty"`   // ping
	Sign        *SignResult   `json:"sign,omitempty"`
	SignedQuery string        `json:"signed_query,omitempty"` // sign_status: the signed status-query JSON (V50-S1)
	List        []TaskSummary `json:"list,omitempty"`
	Removed     int           `json:"removed,omitempty"` // steerreconcile: stale OUR rules deleted (V66 P0-06)
}

// TaskSummary is one entry of the bounded diagnostic list.
type TaskSummary struct {
	TaskID    string `json:"task_id"`
	State     string `json:"state"`
	ExitCode  *int   `json:"exit_code,omitempty"`
	StartedAt int64  `json:"started_at,omitempty"`
}

// TaskRecord is the durable per-task state (executorState/tasks.json).
type TaskRecord struct {
	TaskID     string `json:"task_id"`
	IdemKey    string `json:"idem_key"`
	Seq        int64  `json:"seq"`
	State      string `json:"state"` // queued|running|completed|failed|interrupted|rejected
	ExitCode   *int   `json:"exit_code,omitempty"`
	Output     string `json:"output,omitempty"` // REDACTED, bounded
	Note       string `json:"note,omitempty"`
	ArgvBrief  string `json:"argv_brief,omitempty"` // REDACTED summary
	PayloadSHA string `json:"payload_sha256"`
	IssuedAt   int64  `json:"issued_at"`
	StartedAt  int64  `json:"started_at,omitempty"`
	FinishedAt int64  `json:"finished_at,omitempty"`
	Reason     string `json:"reason,omitempty"` // rejection/interruption reason
}

// Anchor is the root-owned pinned administration trust (executorState/
// anchor.json, 0600, written by the verified installer path only).
type Anchor struct {
	NetworkID string `json:"network_id"`
	AdminPub  string `json:"admin_pub"` // 64 hex
	Role      string `json:"role"`      // controller | node
	PinnedAt  int64  `json:"pinned_at"`
	Source    string `json:"source"` // installer | manual
	// ControllerPub (V50-S3): the pinned CONTROLLER signer public half
	// (64 hex) the routelink op uses to independently verify route LEASE
	// envelopes. Empty on pre-V50 anchors: the "add" direction then FAILS
	// CLOSED until the operator re-runs the installer to pin it (route
	// leases are dormant in production — the fabric path is out of scope
	// per the V30 network-entropy decision — so no live flow regresses).
	ControllerPub string `json:"controller_pub,omitempty"`
}

// Config configures the executor service.
type Config struct {
	StateDir    string // root-owned executor state (anchor, signer, journals)
	NodeState   string // daemon state dir (identity.json read as root)
	SocketPath  string // unix socket path
	SocketGroup string // daemon group for 0660 access ("" = 0600 owner-only lab)
	Version     string // daemon version string for ping
	Now         func() time.Time
}

const (
	journalFile    = "journal.jsonl"
	tasksFile      = "tasks.json"
	anchorFile     = "anchor.json"
	signerFile     = "admin_signer.json"
	signSeqFile    = "sign_seq.json"
	disabledFile   = "disabled"
	journalMax     = 4 << 20 // rotate at 4 MiB, keep one .old generation
	tasksMax       = 256
	queueDepth     = 16
	listLimit      = 32
	journalExcerpt = 256
)

// Server is the privileged executor.
type Server struct {
	cfg       Config
	anchor    *Anchor
	adminPriv ed25519.PrivateKey // controller-role only
	nodeID    swarm.NodeID

	mu      sync.Mutex
	seqHigh int64 // durable per-issuer accept high-water
	signSeq int64 // durable sign counter (controller role only)
	// V50-S1: bounded replay cache for signed status queries (query id ->
	// expiry). A status read is a short-lived authorization; replay beyond
	// the cache window is bounded by the query TTL itself.
	statusNonces map[string]int64
	tasks        map[string]*TaskRecord
	order        []string                   // task_id insertion order for bounded pruning
	pending      map[string]*admintask.Task // accepted, unexecuted payloads (in-memory ONLY)
	queue        chan string

	connMu sync.Mutex
	conns  map[net.Conn]struct{} // live client connections; closed on shutdown
}

// New loads all durable executor state (fail closed) and prepares the
// service. The node identity must exist; on the controller host the
// administration signer is loaded ONLY when the anchor declares
// role=controller and must MATCH the pinned admin_pub. Interrupted tasks
// (queued/running at boot) are honestly marked "interrupted" — they are
// never silently re-executed.
func New(cfg Config) (*Server, error) {
	if cfg.StateDir == "" || cfg.NodeState == "" || cfg.SocketPath == "" {
		return nil, errors.New("executor: state dir, node state and socket path required")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, fmt.Errorf("executor: state dir: %w", err)
	}
	id, err := swarm.LoadIdentity(cfg.NodeState)
	if err != nil {
		return nil, fmt.Errorf("executor: node identity: %w", err)
	}
	s := &Server{
		cfg:          cfg,
		nodeID:       id.NodeID(),
		tasks:        map[string]*TaskRecord{},
		pending:      map[string]*admintask.Task{},
		queue:        make(chan string, queueDepth),
		conns:        map[net.Conn]struct{}{},
		statusNonces: map[string]int64{},
	}
	if b, err := os.ReadFile(filepath.Join(cfg.StateDir, anchorFile)); err == nil {
		var a Anchor
		if json.Unmarshal(b, &a) != nil {
			return nil, errors.New("executor: corrupt " + anchorFile)
		}
		if a.Role != "controller" && a.Role != "node" {
			return nil, fmt.Errorf("executor: anchor role %q invalid (controller|node)", a.Role)
		}
		raw, err := hex.DecodeString(a.AdminPub)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, errors.New("executor: anchor admin_pub must be 64 hex")
		}
		if a.NetworkID == "" {
			return nil, errors.New("executor: anchor network_id missing")
		}
		if a.ControllerPub != "" {
			craw, cerr := hex.DecodeString(a.ControllerPub)
			if cerr != nil || len(craw) != ed25519.PublicKeySize {
				return nil, errors.New("executor: anchor controller_pub must be 64 hex when present")
			}
		}
		s.anchor = &a
	}
	// administration signer: ONLY the controller-role executor holds it.
	if s.anchor != nil && s.anchor.Role == "controller" {
		priv, err := swarm.LoadOrCreateSigningKey(filepath.Join(cfg.StateDir, signerFile))
		if err != nil {
			return nil, fmt.Errorf("executor: admin signer: %w", err)
		}
		pub, _ := priv.Public().(ed25519.PublicKey)
		if hex.EncodeToString(pub) != s.anchor.AdminPub {
			return nil, errors.New("executor: anchor admin_pub does not match the held administration signer (anchor/signer mismatch)")
		}
		s.adminPriv = priv
	}
	if err := s.loadDurable(); err != nil {
		return nil, err
	}
	return s, nil
}

// loadDurable restores sign_seq.json / tasks.json; queued/running leftovers
// from an interrupted previous run are marked "interrupted" (honest state)
// and the accept high-water is restored from the records.
func (s *Server) loadDurable() error {
	if b, err := os.ReadFile(filepath.Join(s.cfg.StateDir, signSeqFile)); err == nil {
		var v struct {
			SeqHigh int64 `json:"seq_high"`
		}
		if json.Unmarshal(b, &v) == nil {
			s.signSeq = v.SeqHigh
		}
	}
	if b, err := os.ReadFile(filepath.Join(s.cfg.StateDir, tasksFile)); err == nil {
		var list []*TaskRecord
		if json.Unmarshal(b, &list) == nil {
			for _, rec := range list {
				if rec == nil || rec.TaskID == "" {
					continue
				}
				if rec.State == "queued" || rec.State == "running" {
					rec.State = "interrupted"
					rec.Reason = "executor restarted while the task was in flight (host reboot or unit restart)"
					rec.FinishedAt = s.cfg.Now().Unix()
				}
				if rec.Seq > s.seqHigh {
					s.seqHigh = rec.Seq
				}
				cp := *rec
				s.tasks[rec.TaskID] = &cp
				s.order = append(s.order, rec.TaskID)
			}
		}
	}
	return nil
}

func (s *Server) persistDurableLocked() error {
	list := make([]*TaskRecord, 0, len(s.tasks))
	for _, id := range s.order {
		if rec, ok := s.tasks[id]; ok {
			list = append(list, rec)
		}
	}
	if len(list) > tasksMax {
		list = list[len(list)-tasksMax:]
	}
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(s.cfg.StateDir, tasksFile), b, 0o600)
}

func (s *Server) persistSignSeqLocked() error {
	b, _ := json.Marshal(map[string]int64{"seq_high": s.signSeq})
	return atomicWrite(filepath.Join(s.cfg.StateDir, signSeqFile), b, 0o600)
}

// atomicWrite is the single durability choke point of the executor state
// (V50-S5): tmp + fsync(file) + rename + fsync(dir) — power-loss safe.
func atomicWrite(path string, b []byte, mode os.FileMode) error {
	return durable.WriteFileAtomic(path, b, mode)
}

// journal appends one bounded audit event (redacted excerpt only).
func (s *Server) journal(event string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["ts"] = s.cfg.Now().Unix()
	fields["event"] = event
	if out, ok := fields["output"].(string); ok {
		ex := admintask.Redact(out)
		if len(ex) > journalExcerpt {
			ex = ex[:journalExcerpt]
		}
		fields["output_excerpt"] = ex
		delete(fields, "output")
	}
	b, err := json.Marshal(fields)
	if err != nil {
		return
	}
	path := filepath.Join(s.cfg.StateDir, journalFile)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		// V13 §5.4: an audit write failure must never be silent. The durable
		// task/sequence state is fail-closed upstream (accept/finish refuse and
		// roll back on persist failure), but the journal sink itself must
		// report loss loudly (stderr is captured by the systemd unit) so a
		// failing audit disk stays observable instead of silently dropping
		// security events.
		log.Printf("executor: journal append failed: %v", err)
		return
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		log.Printf("executor: journal write failed: %v", err)
	}
	f.Close()
	if st, err := os.Stat(path); err == nil && st.Size() > journalMax {
		os.Rename(path, path+".old")
	}
}

// disabledReason returns ("", false) when acceptance is enabled.
func (s *Server) disabledReason() (string, bool) {
	b, err := os.ReadFile(filepath.Join(s.cfg.StateDir, disabledFile))
	if err != nil {
		return "", false
	}
	var m struct {
		Reason string `json:"reason"`
		At     int64  `json:"at"`
	}
	if json.Unmarshal(b, &m) == nil && m.Reason != "" {
		return m.Reason, true
	}
	return "disabled", true
}

func (s *Server) setDisabled(reason string) error {
	if reason == "" {
		reason = "local leave"
	}
	b, _ := json.Marshal(map[string]any{"reason": reason, "at": s.cfg.Now().Unix()})
	return atomicWrite(filepath.Join(s.cfg.StateDir, disabledFile), b, 0o600)
}

// Enable clears the disable marker (operator/root CLI action — NOT reachable
// through the socket: a daemon must never be able to re-enable acceptance
// it disabled or observed revoked).
func Enable(stateDir string) error {
	return os.Remove(filepath.Join(stateDir, disabledFile))
}

// ListenAndServe binds the unix socket and serves the request protocol
// until ctx is done. The socket is created with restrictive permissions:
// 0660 root:<SocketGroup> in production, 0600 (owner-only) when no group is
// configured (single-user lab). A stale socket file is replaced.
func (s *Server) ListenAndServe(ctx context.Context) error {
	_ = os.Remove(s.cfg.SocketPath)
	if err := os.MkdirAll(filepath.Dir(s.cfg.SocketPath), 0o755); err != nil {
		return fmt.Errorf("executor: socket dir: %w", err)
	}
	ln, err := net.Listen("unix", s.cfg.SocketPath)
	if err != nil {
		return fmt.Errorf("executor: listen: %w", err)
	}
	defer ln.Close()
	if s.cfg.SocketGroup != "" {
		if err := changeGroup(s.cfg.SocketPath, s.cfg.SocketGroup); err != nil {
			s.journal("socket_group_failed", map[string]any{"error": admintask.Redact(err.Error())})
			// fail closed: without the group grant the daemon cannot reach the socket
			return fmt.Errorf("executor: chgrp %s: %w", s.cfg.SocketGroup, err)
		}
	}
	mode := os.FileMode(0o600)
	if s.cfg.SocketGroup != "" {
		mode = 0o660
	}
	if err := os.Chmod(s.cfg.SocketPath, mode); err != nil {
		return fmt.Errorf("executor: socket mode: %w", err)
	}
	s.journal("started", map[string]any{
		"version": s.cfg.Version, "role": s.role(), "node_id": string(s.nodeID),
		"anchor":   s.anchor != nil,
		"disabled": func() bool { _, d := s.disabledReason(); return d }(),
	})
	// Graceful shutdown: the worker and every per-connection goroutine are
	// JOINED before ListenAndServe returns, so no journal/task write races a
	// caller that tears the state dir down right after cancel. Idle client
	// connections are closed so serveConn scanners cannot block shutdown.
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		s.worker(ctx)
	}()
	acceptDone := make(chan struct{})
	connCh := make(chan net.Conn, 8)
	go func() {
		defer close(acceptDone)
		for {
			c, err := ln.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
				default:
					s.journal("accept_failed", map[string]any{"error": admintask.Redact(err.Error())})
				}
				return
			}
			select {
			case connCh <- c:
			case <-ctx.Done():
				c.Close()
				return
			}
		}
	}()
	var conns sync.WaitGroup
	for {
		select {
		case <-ctx.Done():
			ln.Close() // wake the accept loop promptly
			<-acceptDone
			s.closeConns()
			conns.Wait()
			<-workerDone
			return ctx.Err()
		case c, ok := <-connCh:
			if !ok {
				conns.Wait()
				<-workerDone
				return nil
			}
			conns.Add(1)
			go func() {
				defer conns.Done()
				s.serveConn(ctx, c)
			}()
		}
	}
}

func (s *Server) role() string {
	if s.anchor != nil {
		return s.anchor.Role
	}
	return ""
}

func (s *Server) anchorNetwork() string {
	if s.anchor != nil {
		return s.anchor.NetworkID
	}
	return ""
}

// anchorAdminPub returns the pinned administration signer public half (hex).
func (s *Server) anchorAdminPub() string {
	if s.anchor != nil {
		return s.anchor.AdminPub
	}
	return ""
}

func (s *Server) serveConn(ctx context.Context, c net.Conn) {
	defer c.Close()
	s.trackConn(c)
	defer s.untrackConn(c)
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 64*1024), admintask.MaxWireBytes+4096)
	w := bufio.NewWriter(c)
	defer w.Flush()
	for sc.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
		}
		var req Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			writeLine(w, &Response{OK: false, Error: "bad request frame"})
			return
		}
		writeLine(w, s.handle(req))
	}
}

func writeLine(w *bufio.Writer, r *Response) {
	b, _ := json.Marshal(r)
	w.Write(append(b, '\n'))
	w.Flush()
}

// trackConn registers a live client connection so shutdown can unblock a
// serveConn scanner waiting on idle client input.
func (s *Server) trackConn(c net.Conn) {
	s.connMu.Lock()
	s.conns[c] = struct{}{}
	s.connMu.Unlock()
}

func (s *Server) untrackConn(c net.Conn) {
	s.connMu.Lock()
	delete(s.conns, c)
	s.connMu.Unlock()
}

// closeConns closes every live client connection (shutdown path only).
func (s *Server) closeConns() {
	s.connMu.Lock()
	for c := range s.conns {
		c.Close()
	}
	s.connMu.Unlock()
}

// handle dispatches one request. Every security-relevant op fails closed.
func (s *Server) handle(req Request) *Response {
	switch req.Op {
	case "ping":
		reason, dis := s.disabledReason()
		s.mu.Lock()
		high := s.seqHigh
		s.mu.Unlock()
		return &Response{
			OK: true, Disabled: dis, Anchor: s.anchor != nil,
			Role: s.role(), NodeID: string(s.nodeID),
			NetworkID: s.anchorNetwork(), Version: s.cfg.Version,
			AdminPub: s.anchorAdminPub(), SeqHigh: high, Reason: reason,
		}
	case "submit":
		return s.opSubmit(req)
	case "status":
		return s.opStatus(req.TaskID)
	case "status_signed":
		return s.opStatusSigned(req)
	case "sign_status":
		return s.opSignStatus(req)
	case "list":
		return s.opList()
	case "disable", "revoke":
		if req.Reason == "" {
			req.Reason = "local leave"
		}
		if err := s.setDisabled(req.Reason); err != nil {
			return &Response{OK: false, Error: "disable failed"}
		}
		s.journal(req.Op, map[string]any{"reason": req.Reason, "by": "daemon"})
		return &Response{OK: true}
	case "sign":
		return s.opSign(req.Sign)
	case "routelink":
		return s.opRouteLink(req.Route, req.Lease)
	case "steerlink":
		return s.opSteerLink(req.Steer, req.Lease)
	case "steerreconcile":
		return s.opSteerReconcile(req.SteerRec)
	default:
		return &Response{OK: false, Error: "unknown op"}
	}
}

// opSubmit is the privileged ingress: decrypt → verify administration
// signature → validate every bound against the ROOT-OWNED anchor and the
// durable replay state → persist accept → queue. Duplicates return the
// existing record (idempotent, never re-executed).
func (s *Server) opSubmit(req Request) *Response {
	if s.anchor == nil {
		return &Response{OK: false, Error: "executor anchor missing (fail closed; reinstall to pin the administration anchor)"}
	}
	if reason, dis := s.disabledReason(); dis {
		s.journal("rejected", map[string]any{"reason": "acceptance disabled: " + reason})
		return &Response{OK: false, Error: "privileged task acceptance disabled (" + reason + "); operator (root) action required to re-enable"}
	}
	if len(req.Sealed) == 0 || len(req.Sealed) > admintask.MaxWireBytes {
		return &Response{OK: false, Error: "empty or oversized envelope"}
	}
	var sealed admintask.Sealed
	if err := json.Unmarshal(req.Sealed, &sealed); err != nil {
		return &Response{OK: false, Error: "bad sealed envelope"}
	}
	id, err := swarm.LoadIdentity(s.cfg.NodeState)
	if err != nil {
		return &Response{OK: false, Error: "node identity unavailable"}
	}
	xpriv, err := id.X25519Priv()
	if err != nil {
		return &Response{OK: false, Error: "identity conversion failed"}
	}
	inner, err := admintask.Open(&sealed, xpriv)
	if err != nil {
		s.journal("rejected", map[string]any{"reason": "seal open failed", "task_id": sealed.TaskID})
		return &Response{OK: false, Error: err.Error()}
	}
	adminPubRaw, _ := hex.DecodeString(s.anchor.AdminPub)
	vt, err := admintask.VerifyInner(inner, ed25519.PublicKey(adminPubRaw))
	if err != nil {
		s.journal("rejected", map[string]any{"reason": err.Error(), "task_id": sealed.TaskID})
		return &Response{OK: false, Error: err.Error()}
	}
	t := vt.Task
	s.mu.Lock()
	if prev, known := s.tasks[t.TaskID]; known {
		prevCopy := *prev // copy under the lock (the worker mutates the record)
		s.mu.Unlock()
		s.journal("duplicate", map[string]any{"task_id": t.TaskID, "seq": t.Seq})
		return &Response{OK: true, TaskID: t.TaskID, State: prevCopy.State, ExitCode: prevCopy.ExitCode, Reason: "idempotent duplicate (never re-executed)"}
	}
	if err := admintask.Validate(t, admintask.ValidateParams{
		NetworkID:  s.anchor.NetworkID,
		TargetNode: string(s.nodeID),
		AdminPub:   ed25519.PublicKey(adminPubRaw),
		SeqHigh:    s.seqHigh,
		Now:        s.cfg.Now().Unix(),
	}); err != nil {
		s.mu.Unlock()
		s.journal("rejected", map[string]any{"task_id": t.TaskID, "seq": t.Seq, "reason": err.Error()})
		return &Response{OK: false, TaskID: t.TaskID, Error: err.Error()}
	}
	// durable accept BEFORE ack: seq high-water + queued record together
	s.seqHigh = t.Seq
	rec := &TaskRecord{
		TaskID: t.TaskID, IdemKey: t.IdemKey, Seq: t.Seq,
		State: "queued", Note: t.Note, PayloadSHA: t.PayloadSHA,
		IssuedAt:  t.IssuedAt,
		ArgvBrief: argvBrief(t),
	}
	s.tasks[t.TaskID] = rec
	s.order = append(s.order, t.TaskID)
	if err := s.persistDurableLocked(); err != nil {
		delete(s.tasks, t.TaskID)
		s.order = s.order[:len(s.order)-1]
		s.seqHigh = t.Seq - 1
		s.mu.Unlock()
		s.journal("rejected", map[string]any{"task_id": t.TaskID, "reason": "durable accept failed: " + admintask.Redact(err.Error())})
		return &Response{OK: false, TaskID: t.TaskID, Error: "durable accept failed; task refused"}
	}
	s.pending[t.TaskID] = t
	s.mu.Unlock()
	s.journal("accepted", map[string]any{"task_id": t.TaskID, "seq": t.Seq, "issuer": t.Issuer, "note": t.Note})
	select {
	case s.queue <- t.TaskID:
		return &Response{OK: true, TaskID: t.TaskID, State: "queued"}
	default:
		s.mu.Lock()
		rec.State = "rejected"
		rec.Reason = "executor queue full"
		rec.FinishedAt = s.cfg.Now().Unix()
		delete(s.pending, t.TaskID)
		s.persistDurableLocked()
		s.mu.Unlock()
		s.journal("rejected", map[string]any{"task_id": t.TaskID, "reason": "queue full"})
		return &Response{OK: false, TaskID: t.TaskID, Error: "executor queue full"}
	}
}

func argvBrief(t *admintask.Task) string {
	if len(t.Argv) > 0 {
		return admintask.Redact(fmt.Sprintf("argv[%d]: %s …", len(t.Argv), t.Argv[0]))
	}
	return "script"
}

// opSign lets the local CONTROLLER daemon use the root-held administration
// signer. Node-role executors refuse (a node can never mint authority).
// The executor's own durable counter supplies the sequence; self-target
// tasks are fed through the SAME submit path (identical validation and
// audit — no local privilege bypass for VPS-0 self-administration).
func (s *Server) opSign(req *SignRequest) *Response {
	if req == nil || req.TargetNode == "" {
		return &Response{OK: false, Error: "sign request missing target"}
	}
	if s.anchor == nil || s.anchor.Role != "controller" {
		return &Response{OK: false, Error: "signing refused: this executor is not the controller administration authority"}
	}
	if len(s.adminPriv) == 0 {
		return &Response{OK: false, Error: "administration signer unavailable"}
	}
	if reason, dis := s.disabledReason(); dis {
		return &Response{OK: false, Error: "administration disabled (" + reason + ")"}
	}
	if len(req.Argv) == 0 && req.Script == "" {
		return &Response{OK: false, Error: "sign request needs argv or script"}
	}
	encPub := req.EncPub
	if req.TargetNode == string(s.nodeID) {
		if id, err := swarm.LoadIdentity(s.cfg.NodeState); err == nil {
			if hx, err := id.X25519PubHex(); err == nil {
				encPub = hx
			}
		}
	}
	if req.TargetNode != string(s.nodeID) && len(encPub) != 64 {
		return &Response{OK: false, Error: "remote target needs Member.EncPub (64 hex)"}
	}
	s.mu.Lock()
	s.signSeq++
	seq := s.signSeq
	if err := s.persistSignSeqLocked(); err != nil {
		s.signSeq--
		s.mu.Unlock()
		return &Response{OK: false, Error: "durable sequence write failed; sign refused"}
	}
	s.mu.Unlock()
	adminPub, _ := s.adminPriv.Public().(ed25519.PublicKey)
	t, err := admintask.BuildTask(adminPub, s.anchor.NetworkID, req.TargetNode, req.Argv, req.Script, req.TimeoutSec, req.Note, req.IdemKey, seq, s.cfg.Now())
	if err != nil {
		return &Response{OK: false, Error: admintask.Redact(err.Error())}
	}
	inner, err := admintask.SignTask(s.adminPriv, t)
	if err != nil {
		return &Response{OK: false, Error: admintask.Redact(err.Error())}
	}
	sealed, err := admintask.Seal(inner, encPub, t.TaskID)
	if err != nil {
		return &Response{OK: false, Error: admintask.Redact(err.Error())}
	}
	raw, _ := json.Marshal(sealed)
	s.journal("signed", map[string]any{
		"task_id": t.TaskID, "seq": t.Seq, "target": t.TargetNode, "note": t.Note,
	})
	res := &SignResult{Sealed: raw, TaskID: t.TaskID, Queued: false}
	if t.TargetNode == string(s.nodeID) {
		resp := s.opSubmit(Request{Op: "submit", Sealed: raw})
		if !resp.OK {
			return &Response{OK: false, Error: "self-target delivery refused: " + resp.Error, TaskID: t.TaskID}
		}
		res.Queued = true
	}
	return &Response{OK: true, TaskID: t.TaskID, Sign: res}
}

func (s *Server) opStatus(taskID string) *Response {
	if taskID == "" {
		return &Response{OK: false, Error: "task_id required"}
	}
	s.mu.Lock()
	rec, ok := s.tasks[taskID]
	if !ok {
		s.mu.Unlock()
		return &Response{OK: false, Error: "unknown task"}
	}
	// copy under the lock: the worker mutates record fields concurrently
	// (same class as the duplicate-path fix — the status path must not read
	// shared record memory after unlocking).
	cp := *rec
	s.mu.Unlock()
	return &Response{OK: true, TaskID: cp.TaskID, State: cp.State, ExitCode: cp.ExitCode, Output: cp.Output, Reason: cp.Reason}
}

func (s *Server) opList() *Response {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]TaskSummary, 0, listLimit)
	n := 0
	for i := len(s.order) - 1; i >= 0 && n < listLimit; i-- {
		if rec, ok := s.tasks[s.order[i]]; ok {
			out = append(out, TaskSummary{TaskID: rec.TaskID, State: rec.State, ExitCode: rec.ExitCode, StartedAt: rec.StartedAt})
			n++
		}
	}
	return &Response{OK: true, List: out}
}

// worker executes queued tasks ONE AT A TIME as root: non-interactive,
// controlled environment, bounded output and timeout, deterministic temp
// cleanup, durable result + audit.
func (s *Server) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case taskID := <-s.queue:
			s.execute(ctx, taskID)
		}
	}
}

// execute runs one accepted task. The task payload is taken from the
// in-memory pending store (never persisted unencrypted).
func (s *Server) execute(ctx context.Context, taskID string) {
	s.mu.Lock()
	rec := s.tasks[taskID]
	t, ok := s.pending[taskID]
	if ok {
		delete(s.pending, taskID)
	}
	s.mu.Unlock()
	if rec == nil {
		return
	}
	if !ok || t == nil {
		s.finish(taskID, "failed", nil, "", "payload lost (executor restarted before execution)")
		return
	}
	start := s.cfg.Now().Unix()
	s.mu.Lock()
	rec.State = "running"
	rec.StartedAt = start
	s.mu.Unlock()
	s.journal("started", map[string]any{"task_id": taskID})

	cctx, cancel := context.WithTimeout(ctx, time.Duration(t.TimeoutSec)*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if len(t.Argv) > 0 {
		cmd = exec.CommandContext(cctx, t.Argv[0], t.Argv[1:]...)
	} else {
		tmp, err := os.CreateTemp("", "sts-task-*.sh")
		if err != nil {
			s.finish(taskID, "failed", nil, "", "temp file: "+admintask.Redact(err.Error()))
			return
		}
		_ = tmp.Chmod(0o700)
		if _, err := tmp.WriteString("#!/bin/sh\n" + t.Script); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			s.finish(taskID, "failed", nil, "", "temp write failed")
			return
		}
		tmp.Close()
		defer os.Remove(tmp.Name())
		cmd = exec.CommandContext(cctx, "/bin/sh", tmp.Name())
	}
	cmd.Dir = "/"
	cmd.Env = []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=/root", "LANG=C", "LC_ALL=C",
		"STS_TASK_ID=" + taskID,
		"STS_NODE_ID=" + string(s.nodeID),
	}
	out, err := cmd.CombinedOutput()
	exitCode := 0
	reason := ""
	switch {
	case cctx.Err() == context.DeadlineExceeded:
		exitCode = -1
		reason = "timeout"
	case err == nil:
	default:
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
			reason = "exit " + strconv.Itoa(exitCode)
		} else {
			exitCode = -1
			reason = admintask.Redact(err.Error())
		}
	}
	red := admintask.Redact(string(out))
	state := "completed"
	if exitCode != 0 {
		state = "failed"
	}
	s.finish(taskID, state, &exitCode, red, reason)
}

// finish persists the terminal record and journals it (durable before the
// status becomes visible).
func (s *Server) finish(taskID, state string, exitCode *int, output, reason string) {
	s.mu.Lock()
	rec, ok := s.tasks[taskID]
	if ok {
		rec.State = state
		rec.ExitCode = exitCode
		rec.Output = output
		rec.Reason = reason
		rec.FinishedAt = s.cfg.Now().Unix()
		if err := s.persistDurableLocked(); err != nil {
			s.mu.Unlock()
			s.journal("persist_failed", map[string]any{"task_id": taskID, "error": admintask.Redact(err.Error())})
			return
		}
	}
	s.mu.Unlock()
	s.journal(state, map[string]any{"task_id": taskID, "exit_code": exitCode, "reason": reason, "output": output})
}
