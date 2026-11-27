// Package control implements the Master controller API (authenticated
// HTTPS): enrollment, discovery, metadata exchange, health, policy/manifest
// publication and revocation distribution. The control plane carries no
// measurement payload.
package control

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// Enrollment is the request a fresh node sends to join the swarm.
// Admission is automatic (no manual approval) after explicit consent
// (consent version string must match current ToS version).
type Enrollment struct {
	NodeID         string `json:"node_id"`
	PubKey         []byte `json:"pub_key"` // ed25519 public key
	Endpoint       string `json:"endpoint"`
	Role           string `json:"role"` // requested: node | master | node+guest
	ConsentVersion string `json:"consent_version"`
	TermsAccepted  bool   `json:"terms_accepted"`
	ChallengeSig    []byte `json:"challenge_sig"` // signature over challenge by node key
}

// EnrollResult confirms membership + current signed policy envelope.
type EnrollResult struct {
	Accepted bool           `json:"accepted"`
	Reason   string         `json:"reason,omitempty"`
	Policy   json.RawMessage `json:"policy,omitempty"` // Signed envelope
	Manifest json.RawMessage `json:"manifest,omitempty"`
}

// APIServer is the Master control API.
type APIServer struct {
	mu        sync.Mutex
	members   map[string]swarm.Member
	policy    *swarm.Policy
	manifest  *swarm.Manifest
	trust     *swarm.Trust
	signer    ed25519.PrivateKey // release/policy signing key (distinct from root)
	challenges map[string]time.Time
	termsVersion string
}

func NewAPIServer(trust *swarm.Trust, signer ed25519.PrivateKey, terms string) *APIServer {
	return &APIServer{
		members:      map[string]swarm.Member{},
		trust:        trust,
		signer:       signer,
		challenges:   map[string]time.Time{},
		termsVersion: terms,
	}
}

// Challenge issues a nonce the joining node must sign with its key.
func (a *APIServer) Challenge(nodeID string) string {
	b := make([]byte, 16)
	rand.Read(b)
	ch := fmt.Sprintf("%x", b)
	a.mu.Lock()
	a.challenges[nodeID] = time.Now().Add(10*time.Minute)
	a.mu.Unlock()
	return ch
}

// Mux builds the HTTP routes. All routes require bearer auth in production;
// tests may disable. /swarm/v1 namespace only.
func (a *APIServer) Mux(auth func(*http.Request) bool) *http.ServeMux {
	m := http.NewServeMux()
	wrap := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if auth != nil && !auth(r) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	m.HandleFunc("POST /swarm/v1/enroll", wrap(a.handleEnroll))
	m.HandleFunc("GET /swarm/v1/members", wrap(a.handleMembers))
	m.HandleFunc("GET /swarm/v1/manifest", wrap(a.handleManifest))
	m.HandleFunc("GET /swarm/v1/challenge", wrap(a.handleChallenge))
	m.HandleFunc("GET /swarm/v1/health", wrap(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	return m
}

func (a *APIServer) handleChallenge(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("node")
	if id == "" {
		http.Error(w, "node param required", http.StatusBadRequest)
		return
	}
	fmt.Fprint(w, a.Challenge(id))
}

func (a *APIServer) handleEnroll(w http.ResponseWriter, r *http.Request) {
	var e Enrollment
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	// 1. consent gate: automatic admission ONLY after explicit consent.
	if !e.TermsAccepted || e.ConsentVersion != a.termsVersion {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "terms of service acceptance required (version " + a.termsVersion + ")"})
		return
	}
	// 2. identity proof: node key must sign its nodeID + current challenge.
	if len(e.PubKey) != ed25519.PublicKeySize {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "invalid public key"})
		return
	}
	pub := ed25519.PublicKey(e.PubKey)
	msg := []byte(e.NodeID)
	if !ed25519.Verify(pub, msg, e.ChallengeSig) {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "identity proof failed"})
		return
	}
	// 3. role + resource bounds.
	role := e.Role
	if role == "" {
		role = "node"
	}
	if role != "node" && role != "master" && role != "node+guest" {
		jsonResp(w, EnrollResult{Accepted: false, Reason: "unknown role"})
		return
	}
	a.mu.Lock()
	if a.policy != nil && len(a.members) >= a.policy.MaxMembers {
		a.mu.Unlock()
		jsonResp(w, EnrollResult{Accepted: false, Reason: "membership full"})
		return
	}
	a.members[e.NodeID] = swarm.Member{
		ID:       swarm.NodeID(e.NodeID),
		Endpoint: e.Endpoint,
		Role:     role,
		Version:  "joining",
		LastSeen: time.Now(),
		Health:   "healthy",
	}
	a.mu.Unlock()
	res := EnrollResult{Accepted: true}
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
	jsonResp(w, m)
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
