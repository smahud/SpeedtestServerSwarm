package executor

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/user"
	"syscall"
	"time"
)

// changeGroup chowns path to root:<group> (production: the daemon group so
// the least-privilege daemon may CONNECT but never own the socket).
func changeGroup(path, group string) error {
	g, err := user.LookupGroup(group)
	if err != nil {
		return fmt.Errorf("unknown group %q: %w", group, err)
	}
	return os.Chown(path, 0, mustAtoi(g.Gid))
}

func mustAtoi(s string) int {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// Client is the daemon-side (unprivileged) IPC client for the root-owned
// executor. It holds no secrets; every op is validated independently by
// the executor. A missing socket is an honest, visible error.
type Client struct {
	socket string
}

// NewClient returns a client bound to the executor unix socket path.
func NewClient(socketPath string) *Client { return &Client{socket: socketPath} }

// SocketPath reports the configured socket path (diagnostics).
func (c *Client) SocketPath() string { return c.socket }

func (c *Client) call(req Request, deadline time.Duration) (*Response, error) {
	if c == nil || c.socket == "" {
		return nil, errors.New("executor: no socket configured")
	}
	conn, err := net.DialTimeout("unix", c.socket, 3*time.Second)
	if err != nil {
		return nil, fmt.Errorf("executor unreachable (%s): %w", c.socket, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(deadline))
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(append(b, '\n')); err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64*1024), 256*1024)
	if !sc.Scan() {
		return nil, errors.New("executor: no reply")
	}
	var resp Response
	if err := json.Unmarshal(sc.Bytes(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Ping reports executor liveness and honest state.
func (c *Client) Ping() (*Response, error) { return c.call(Request{Op: "ping"}, 10*time.Second) }

// Submit relays a raw sealed envelope (the daemon never parses or trusts
// its contents; the executor verifies everything from the raw bytes).
func (c *Client) Submit(sealedJSON []byte) (*Response, error) {
	return c.call(Request{Op: "submit", Sealed: json.RawMessage(sealedJSON)}, 30*time.Second)
}

// Status fetches the durable task record (redacted output). LOCAL IPC
// only (the controller daemon's self-target refresh path); the PUBLIC
// relay surface must use StatusSigned (V50-S1).
func (c *Client) Status(taskID string) (*Response, error) {
	return c.call(Request{Op: "status", TaskID: taskID}, 15*time.Second)
}

// StatusSigned relays a SIGNED status query for one task; the executor
// verifies the administration signature, network/target/task binding,
// window and nonce replay before answering (V50-S1). This is the only
// status path the public node mux may use.
func (c *Client) StatusSigned(taskID string, signedQuery []byte) (*Response, error) {
	return c.call(Request{Op: "status_signed", TaskID: taskID, StatusQuery: signedQuery}, 15*time.Second)
}

// SignStatus asks a CONTROLLER-role executor to mint a signed status
// query for {targetNode, taskID} using the root-held administration
// signer (V50-S1). Returns the signed query wire JSON.
func (c *Client) SignStatus(targetNode, taskID string) ([]byte, error) {
	resp, err := c.call(Request{Op: "sign_status", StatusTarget: &StatusTarget{TargetNode: targetNode, TaskID: taskID}}, 15*time.Second)
	if err != nil {
		return nil, err
	}
	if !resp.OK || resp.SignedQuery == "" {
		return nil, errors.New("executor: sign_status refused: " + resp.Error)
	}
	return []byte(resp.SignedQuery), nil
}

// List fetches the bounded recent-task list.
func (c *Client) List() (*Response, error) { return c.call(Request{Op: "list"}, 15*time.Second) }

// DisableRequest asks the executor to stop accepting privileged tasks
// immediately (local leave, or revocation learned from a verified
// controller-signed snapshot). This only REMOVES authority; it can never
// grant anything, and the marker is root-owned (only the operator may
// clear it — never the daemon).
func (c *Client) DisableRequest(reason string) error {
	resp, err := c.call(Request{Op: "disable", Reason: reason}, 10*time.Second)
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New("executor: disable failed")
	}
	return nil
}

// RouteApply adds or removes the lease-authorized serving VIP through the
// root-owned typed routelink op (V15). The daemon holds a VERIFIED
// controller-signed route lease before calling this; the executor
// independently re-validates every field (closed typed surface).
//
// V50-S3: the "add" direction additionally carries the raw signed lease
// envelope; the executor re-verifies it against its own pinned controller
// signer (RouteApply remains for callers without an envelope — the
// executor REFUSES unleased adds).
func (c *Client) RouteApply(r *RouteLink) (*Response, error) {
	return c.call(Request{Op: "routelink", Route: r}, 20*time.Second)
}

// RouteApplyLease is the V50-S3 route op: the typed request plus the raw
// controller-SIGNED lease envelope bytes for the "add" direction.
func (c *Client) RouteApplyLease(r *RouteLink, rawLease []byte) (*Response, error) {
	return c.call(Request{Op: "routelink", Route: r, Lease: rawLease}, 20*time.Second)
}

// SteerApplyLease is the V64 C-3′ op: the typed DNAT-to-local request
// plus the raw controller-SIGNED steering-lease envelope for the "add"
// direction (the executor re-verifies it against its own pinned
// controller signer — V50-S3 discipline).
func (c *Client) SteerApplyLease(r *SteerLink, rawLease []byte) (*Response, error) {
	return c.call(Request{Op: "steerlink", Steer: r, Lease: rawLease}, 25*time.Second)
}

// SteerReconcile is the V66 P0-06 op: restart reconciliation — every
// MARKED C-3′ rule not in the live keep-set is deleted (stale rule
// removal with rule ownership: foreign unmarked rules are never
// touched). Delete-only: it grants no privilege.
func (c *Client) SteerReconcile(r *SteerReconcile) (*Response, error) {
	return c.call(Request{Op: "steerreconcile", SteerRec: r}, 30*time.Second)
}

// Sign asks a CONTROLLER-role executor to build, sign and seal a task with
// the root-held administration signer (the daemon supplies only the target
// parameters from its verified membership registry).
func (c *Client) Sign(req *SignRequest) (*Response, error) {
	return c.call(Request{Op: "sign", Sign: req}, 30*time.Second)
}

var _ = syscall.Getuid
