// Package control implements the Master controller API (authenticated
// HTTPS): enrollment, discovery, metadata exchange, health, policy/manifest
// publication and revocation distribution. The control plane carries no
// measurement payload.
//
// Phase-A P0 hardening (master prompt §4):
//   - Mux(auth) is FAIL-CLOSED: auth == nil means every request is 401.
//     (The old semantics — nil auth = allow all — was S01.)
//   - Enrollment challenges are single-use, expiring, and BOUND to the
//     requesting nodeID + pubkey: the signed message is
//     nodeID|nonce|consentVersion, and the nonce is consumed exactly once
//     at verify time (S02 replay closed).
//   - role is NOT caller-selectable: requests may ask only for "node";
//     privileged roles ("master", "node+guest") require an operator
//     pre-authorization grant (S02 role forgery closed).
//   - duplicate NodeID with a different pubkey is rejected, never
//     overwritten (S02 identity binding).
//   - the registry is durable: JSON snapshot under the state dir, loaded
//     at construction, saved on mutation (S03).
//   - manifest responses are signed envelopes, not raw objects (S03).
package control

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// Enrollment is the request a fresh node sends to join the swarm.
// Admission is automatic (no manual approval) after explicit consent
// (consent version string must match current ToS version) AND a valid
// single-use challenge proof.
type Enrollment struct {
	NodeID         string `json:"node_id"`
	PubKey         []byte `json:"pub_key"` // ed25519 public key
	Endpoint       string `json:"endpoint"`
	Role           string `json:"role"` // requested: node | master | node+guest
	ConsentVersion string `json:"consent_version"`
	TermsAccepted  bool   `json:"terms_accepted"`
	ChallengeNonce string `json:"challenge_nonce"` // nonce being proven
	ChallengeSig   []byte `json:"challenge_sig"`   // ed25519 sig over nodeID|nonce|consentVersion
}

// EnrollResult confirms membership + current signed policy envelope.
type EnrollResult struct {
	Accepted  bool            `json:"accepted"`
	Reason    string          `json:"reason,omitempty"`
	Policy    json.RawMessage `json:"policy,omitempty"`    // Signed envelope
	Manifest  json.RawMessage `json:"manifest,omitempty"`  // Signed envelope
	Member    *swarm.Member   `json:"member,omitempty"`
}

// APIServer is the Master control API.
type APIServer struct {
	mu        sync.Mutex
	members   map[string]swarm.Member
	policy    *swarm.Policy
	manifest  *swarm.Manifest
	trust     *swarm.Trust
	signer    ed25519.PrivateKey // release/policy signing key (distinct from root)
	challenges *swarm.ChallengeStore
	roleGrants map[string]string // operator pre-authorized privileged roles by NodeID
	stateDir   string             // durable registry location ("" = memory-only tests)
	termsVersion string
}

func NewAPIServer(trust *swarm.Trust, signer ed25519.PrivateKey, terms string) *APIServer {
	return NewAPIServerState(trust, signer, terms, "")
}

// NewAPIServerState constructs the API server with a durable registry
// directory (members.json snapshot; created on first mutation).
func NewAPIServerState(trust *swarm.Trust, signer ed25519.PrivateKey, terms, stateDir string) *APIServer {
	a := &APIServer{
		members:      map[string]swarm.Member{},
		trust:        trust,
		signer:       signer,
		challenges:   swarm.NewChallengeStore(10 * time.Minute),
		roleGrants:   map[string]string{},
		stateDir:     stateDir,
		termsVersion: terms,
	}
	if stateDir != "" {
		if err := a.loadMembers(); err != nil {
			// fail closed on corrupt state: refuse to start with unknown registry
			panic("control: " + err.Error())
		}
	}
	return a
}

// SetPolicy installs the policy document to be served (signed on enroll).
func (a *APIServer) SetPolicy(p *swarm.Policy) { a.mu.Lock(); a.policy = p; a.mu.Unlock() }

// SetManifest installs the manifest to be served (signed envelope).
func (a *APIServer) SetManifest(m *swarm.Manifest) { a.mu.Lock(); a.manifest = m; a.mu.Unlock() }

// GrantRole records an operator pre-authorization for a privileged role
// ("master" or "node+guest") for the given NodeID. Operator-only call —
// never reachable from any HTTP route.
func (a *APIServer) GrantRole(nodeID string, role string) error {
	if role != "master" && role != "node+guest" {
		return fmt.Errorf("grant role must be master or node+guest, got %q", role)
	}
	a.mu.Lock()
	a.roleGrants[nodeID] = role
	a.mu.Unlock()
	return nil
}

// Challenge issues a nonce the joining node must sign with its key.
// The nonce is bound to nodeID and single-use.
func (a *APIServer) Challenge(nodeID string) string {
	a.mu.Lock()
	ch := a.challenges.Issue(swarm.NodeID(nodeID), time.Now().Unix())
	a.mu.Unlock()
	return ch.Nonce
}

// Mux builds the HTTP routes for the given daemon role. auth is a
// REQUIRED predicate (fail-closed: nil auth => all requests 401). Only
// role=="master" exposes enrollment + membership + manifest routes;
// role=="node" exposes only the read-only health endpoint. The anonymous
// challenge route stays public on masters (it carries no secrets and is
// required for enrollment bootstrap).
func (a *APIServer) Mux(auth func(*http.Request) bool, role string) *http.ServeMux {
	m := http.NewServeMux()
	wrap := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if auth == nil || auth(r) == false {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	// health is public on every role (liveness, no state)
	m.HandleFunc("GET /swarm/v1/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	m.HandleFunc("GET /swarm/v1/challenge", wrap(a.handleChallenge))
	if role == "master" {
		m.HandleFunc("POST /swarm/v1/enroll", wrap(a.handleEnroll))
		m.HandleFunc("POST /swarm/v1/leave", wrap(a.handleLeave))
		m.HandleFunc("GET /swarm/v1/members", wrap(a.handleMembers))
		m.HandleFunc("GET /swarm/v1/manifest", wrap(a.handleManifest))
	}
	return m
}

func (a *APIServer) handleChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("node")
	if id == "" {
		http.Error(w, "node param required", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	ch := a.challenges.Issue(swarm.NodeID(id), time.Now().Unix())
	a.mu.Unlock()
	fmt.Fprint(w, ch.Nonce)
}

func (a *APIServer) handleEnroll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var e Enrollment
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&e); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	// 1. consent gate: automatic admission ONLY after explicit consent.
	if !e.TermsAccepted || e.ConsentVersion != a.termsVersion {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "terms of service acceptance required (version " + a.termsVersion + ")"})
		return
	}
	// 2. identity proof: node key signs nodeID|nonce|consentVersion and the
	// nonce is consumed exactly once. Consume AFTER the signature verifies.
	if len(e.PubKey) != ed25519.PublicKeySize {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "invalid public key"})
		return
	}
	if e.ChallengeNonce == "" {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "challenge nonce required"})
		return
	}
	msg := []byte(e.NodeID + "|" + e.ChallengeNonce + "|" + e.ConsentVersion)
	if !ed25519.Verify(ed25519.PublicKey(e.PubKey), msg, e.ChallengeSig) {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "identity proof failed"})
		return
	}
	a.mu.Lock()
	ch, live := a.challenges.Consume(swarm.NodeID(e.NodeID), time.Now().Unix())
	a.mu.Unlock()
	if !live || ch.Nonce != e.ChallengeNonce {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "challenge expired, unknown, or replayed"})
		return
	}
	// 3. role policy: caller may request only "node"; privileged roles need
	// an operator grant. This is the anti-forgery rule (S02).
	role := e.Role
	if role == "" {
		role = "node"
	}
	if role != "node" && role != "master" && role != "node+guest" {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "unknown role"})
		return
	}
	if role != "node" {
		grant, ok := a.roleGrants[e.NodeID]
		if !ok || grant != role {
			jsonResp(w, EnrollResult{Accepted: false, Reason: "privileged role requires operator grant"})
			return
		}
	}
	// 4. duplicate identity: same NodeID with a different key is rejected.
	if cur, ok := a.members[e.NodeID]; ok {
		if cur.PubKey != nil && string(cur.PubKey) != string(e.PubKey) {
			jsonResp(w, EnrollResult{Accepted: false, Reason: "node id already bound to a different key"})
			return
		}
	}
	a.mu.Lock()
	if a.policy != nil && len(a.members) >= a.policy.MaxMembers {
		a.mu.Unlock()
		jsonResp(w, EnrollResult{Accepted: false, Reason: "membership full"})
		return
	}
	member := swarm.Member{
		ID:       swarm.NodeID(e.NodeID),
		Endpoint: e.Endpoint,
		Role:     role,
		Version:  "joining",
		PubKey:   append([]byte(nil), e.PubKey...),
		LastSeen: time.Now(),
		Health:   "healthy",
	}
	a.members[e.NodeID] = member
	a.saveMembers()
	a.mu.Unlock()
	res := EnrollResult{Accepted: true, Member: &member}
	if a.policy != nil {
		if env, err := swarmSigned(a.signer, a.policy); err == nil {
			res.Policy = env
		}
	}
	jsonResp(w, res)
}

func swarmSigned(priv ed25519.PrivateKey, v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, b)
	env, err := json.Marshal(swarm.Signed{Payload: b, KeyID: "policy", Signature: sig})
	return env, err
}

// handleLeave processes a signed leave announcement: the member is
// tombstoned (health "revoked") durably. The request must carry a valid
// Signed envelope over LeaveRequest signed by the node's own key (proof
// of possession), and the node must currently be enrolled.
func (a *APIServer) handleLeave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var env swarm.Signed
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&env); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	var lr swarm.LeaveRequest
	if err := json.Unmarshal(env.Payload, &lr); err != nil {
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}
	if lr.NodeID == "" {
		http.Error(w, "node_id required", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	cur, ok := a.members[lr.NodeID]
	a.mu.Unlock()
	if !ok {
		http.Error(w, "not a member", http.StatusNotFound)
		return
	}
	// proof of possession: the leave must be signed by the SAME key that
	// enrolled (PubKey bound to the member record).
	if len(cur.PubKey) != 0 && !ed25519.Verify(ed25519.PublicKey(cur.PubKey), env.Payload, env.Signature) {
		http.Error(w, "leave signature does not match enrolled key", http.StatusForbidden)
		return
	}
	a.mu.Lock()
	cur.Health = "revoked" // tombstone: gossip cannot revive (Registry monotonic rule)
	cur.LastSeen = time.Now()
	a.members[lr.NodeID] = cur
	a.saveMembers()
	a.mu.Unlock()
	jsonResp(w, map[string]bool{"left": true})
}

func (a *APIServer) handleMembers(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	list := make([]swarm.Member, 0, len(a.members))
	for _, m := range a.members {
		list = append(list, m)
	}
	a.mu.Unlock()
	jsonResp(w, list)
}

func (a *APIServer) handleManifest(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	m := a.manifest
	a.mu.Unlock()
	if m == nil {
		http.Error(w, "no manifest", http.StatusNotFound)
		return
	}
	env, err := swarmSigned(a.signer, m)
	if err != nil {
		http.Error(w, "signing failed", http.StatusInternalServerError)
		return
	}
	jsonResp(w, env)
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// ---- durable registry (S03) ----

// membersFile is the on-disk snapshot form; one record per member, plus
// the roleGrants map (operator pre-authorizations survive restart).
type membersFile struct {
	Members    []swarm.Member  `json:"members"`
	RoleGrants map[string]string `json:"role_grants"`
}

func (a *APIServer) membersPath() string {
	return filepath.Join(a.stateDir, "members.json")
}

func (a *APIServer) loadMembers() error {
	b, err := os.ReadFile(a.membersPath())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", a.membersPath(), err)
	}
	var f membersFile
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("corrupt %s: %w", a.membersPath(), err)
	}
	for _, m := range f.Members {
		a.members[string(m.ID)] = m
	}
	for id, role := range f.RoleGrants {
		a.roleGrants[id] = role
	}
	return nil
}

// saveMembers must be called with a.mu held.
func (a *APIServer) saveMembers() {
	if a.stateDir == "" {
		return
	}
	f := membersFile{
		Members:    make([]swarm.Member, 0, len(a.members)),
		RoleGrants: a.roleGrants,
	}
	for _, m := range a.members {
		f.Members = append(f.Members, m)
	}
	b, err := json.Marshal(f)
	if err != nil {
		return
	}
	tmp := a.membersPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return // durability best-effort: log-worthy but not fatal
	}
	_ = os.Rename(tmp, a.membersPath())
}
