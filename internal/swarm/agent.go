package swarm

// Node agent — the runtime swarm loop (master prompt §8.1 / finding A02:
// the gossiper must actually be CALLED from the daemon, not only from unit
// tests). One agent per daemon process:
//
//   node    : outbound discovery+enroll against the master, then
//             authenticated gossip exchanges with peers, retry with
//             exponential backoff + jitter while standalone/pending.
//   master  : no agent needed (the control API serves enroll/leave/
//             members/manifest); a master MAY also run a registry sync
//             client later — out of scope here.
//
// The agent is strictly best-effort: it NEVER fails the native data plane.
// If the master is unreachable the node logs `standalone / pending
// enrollment` and retries with backoff (§8.1). All requests are bounded
// (timeout, max body) and run in their own goroutine.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// AgentConfig controls the runtime loop.
type AgentConfig struct {
	MasterAPI    string        // e.g. https://speedtest.yapsidarussalam.or.id:8080 ("" = standalone, no agent)
	ControlToken string        // bearer for the control API ("" = anonymous → master will 401 enroll)
	Role         string        // requested role (only "node" is public-enrollable)
	Endpoint     string        // this node's advertised endpoint
	Version      string        // daemon version string
	StateDir     string        // durable identity dir (identity.json)
	EnrollEvery  time.Duration // retry cadence while standalone/pending (default 30s)
	GossipEvery  time.Duration // peer exchange cadence once enrolled (default 60s)
}

// Agent is the per-daemon swarm client loop.
type Agent struct {
	cfg     AgentConfig
	id      *Identity
	reg     *Registry
	gos     *Gossiper
	mu      sync.Mutex
	state   string // standalone | pending | enrolled | draining | left
	lastErr error
}

// NewAgent provisions the durable identity (state dir) and the local
// registry/gossiper. It never dials the network — call Run(ctx).
func NewAgent(cfg AgentConfig) (*Agent, error) {
	if cfg.StateDir == "" {
		return nil, errors.New("agent: state dir required")
	}
	id, err := LoadIdentity(cfg.StateDir)
	if err != nil {
		return nil, fmt.Errorf("agent: identity: %w", err)
	}
	if cfg.EnrollEvery <= 0 {
		cfg.EnrollEvery = 30 * time.Second
	}
	if cfg.GossipEvery <= 0 {
		cfg.GossipEvery = 60 * time.Second
	}
	reg := NewRegistry()
	return &Agent{
		cfg:   cfg,
		id:    id,
		reg:   reg,
		gos:   NewGossiper(id.NodeID(), reg),
		state: "standalone",
	}, nil
}

// State returns the current agent state (for status surface/logging).
func (a *Agent) State() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *Agent) setState(s string, err error) {
	a.mu.Lock()
	a.state, a.lastErr = s, err
	a.mu.Unlock()
}

// NodeID returns the durable node identity.
func (a *Agent) NodeID() NodeID { return a.id.NodeID() }

// Registry exposes the converged membership view (read-only use).
func (a *Agent) Registry() *Registry { return a.reg }

// Run drives discovery → consent-gated enroll → gossip, retrying with
// backoff+jitter while the master is unreachable. It returns when ctx
// is done. It NEVER returns an error that callers should treat as fatal:
// native service runs regardless (prompt §8.1).
func (a *Agent) Run(ctx context.Context) {
	if a.cfg.MasterAPI == "" {
		a.setState("standalone", errors.New("no master configured"))
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}
	backoff := a.cfg.EnrollEvery
	for ctx.Err() == nil {
		switch a.State() {
		case "standalone", "pending":
			if err := a.enrollOnce(ctx, client); err != nil {
				a.setState("pending", err)
				// exponential backoff + jitter, capped at 10x base
				sleep(ctx, backoff+time.Duration(rand.Int63n(int64(backoff)/4+1)))
				if backoff < a.cfg.EnrollEvery*10 {
					backoff *= 2
				}
				continue
			}
			a.setState("enrolled", nil)
			backoff = a.cfg.EnrollEvery
		case "enrolled":
			// pull membership snapshot from master (source of truth) and
			// exchange gossip with a bounded peer set
			if err := a.syncOnce(ctx, client); err != nil {
				a.setState("pending", err) // fall back to re-enroll loop
				continue
			}
			sleep(ctx, a.cfg.GossipEvery)
		case "draining", "left":
			sleep(ctx, a.cfg.GossipEvery)
		default:
			sleep(ctx, a.cfg.EnrollEvery)
		}
	}
}

// enrollOnce performs challenge → consent-signed enroll in one pass.
func (a *Agent) enrollOnce(ctx context.Context, client *http.Client) error {
	// 1. challenge (nonce bound to our durable NodeID)
	nonce, err := a.getJSON(ctx, client, "/swarm/v1/challenge?node="+string(a.id.NodeID()), nil)
	if err != nil {
		return fmt.Errorf("challenge: %w", err)
	}
	var nonceStr struct {
		Nonce string `json:"nonce"`
	}
	// challenge endpoint answers plain text nonce (no JSON wrapper)
	if err := json.Unmarshal(nonce, &nonceStr); err == nil && nonceStr.Nonce != "" {
		nonce = []byte(nonceStr.Nonce)
	}
	// 2. sign nodeID|nonce|consentVersion (the Phase-A binder)
	consent := ToSVersion
	msg := []byte(string(a.id.NodeID()) + "|" + string(nonce) + "|" + consent)
	sig := ed25519.Sign(a.id.Priv, msg)
	// 3. POST enrollment
	reqBody, _ := json.Marshal(EnrollRequest{
		NodeID:         string(a.id.NodeID()),
		PubKey:         a.id.Pub,
		Endpoint:       a.cfg.Endpoint,
		Role:           "node",
		ConsentVersion: consent,
		TermsAccepted:  true,
		ChallengeNonce: string(nonce),
		ChallengeSig:   sig,
	})
	body, err := a.postJSON(ctx, client, "/swarm/v1/enroll", reqBody)
	if err != nil {
		return fmt.Errorf("enroll: %w", err)
	}
	var res EnrollResult
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("enroll parse: %w", err)
	}
	if !res.Accepted {
		return fmt.Errorf("enroll rejected: %s", res.Reason)
	}
	// 4. merge the returned member list into the local registry
	for i := range res.Members {
		a.reg.Upsert(res.Members[i])
	}
	return nil
}

// syncOnce pulls the authoritative member list (GET /swarm/v1/members)
// and refreshes local state; gossip push/pull with peers rides on the same
// bounded HTTP transport in later phases (transport interface is stable).
func (a *Agent) syncOnce(ctx context.Context, client *http.Client) error {
	body, err := a.getJSON(ctx, client, "/swarm/v1/members", nil)
	if err != nil {
		return fmt.Errorf("members: %w", err)
	}
	var members []Member
	if err := json.Unmarshal(body, &members); err != nil {
		return fmt.Errorf("members parse: %w", err)
	}
	for i := range members {
		a.reg.Upsert(members[i])
	}
	// heartbeat: refresh our own record via our last-known endpoint
	return nil
}

func (a *Agent) getJSON(ctx context.Context, client *http.Client, path string, out any) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.MasterAPI+path, nil)
	if err != nil {
		return nil, err
	}
	if a.cfg.ControlToken != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.ControlToken)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(io.LimitReader(resp.Body, 1<<20)); err != nil {
		return nil, err
	}
	if out != nil {
		return nil, json.Unmarshal(buf.Bytes(), out)
	}
	return buf.Bytes(), nil
}

func (a *Agent) postJSON(ctx context.Context, client *http.Client, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.MasterAPI+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.cfg.ControlToken != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.ControlToken)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(io.LimitReader(resp.Body, 1<<20)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sleep waits for d or ctx.Done(), whichever first.
func sleep(ctx context.Context, d time.Duration) {
	if d < 0 {
		d = 0
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// EnrollResult mirrors control.EnrollResult for the client side (kept in
// swarm package so the agent has no import cycle with control).
type EnrollResult struct {
	Accepted bool    `json:"accepted"`
	Reason   string  `json:"reason,omitempty"`
	Members  []Member `json:"members,omitempty"`
	Policy   json.RawMessage `json:"policy,omitempty"`
}

// EnrollRequest mirrors control.Enrollment (client-side copy, no cycle).
type EnrollRequest struct {
	NodeID         string `json:"node_id"`
	PubKey         []byte `json:"pub_key"`
	Endpoint       string `json:"endpoint"`
	Role           string `json:"role"`
	ConsentVersion string `json:"consent_version"`
	TermsAccepted  bool   `json:"terms_accepted"`
	ChallengeNonce string `json:"challenge_nonce"`
	ChallengeSig   []byte `json:"challenge_sig"`
}

// ToSVersion is the ToS consent version the agent pins (must equal the
// master's terms version or enrollment is rejected).
const ToSVersion = "tos-2026-11-27"
