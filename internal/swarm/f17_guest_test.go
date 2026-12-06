package swarm_test

// F17 integration tests (real HTTP):
//   G1 controller publish flow: StartGuestPublisher pushes the SIGNED
//      discovery document to the configured guest whenever the revision
//      changes (rate-bounded), and the document carries the guest locators
//      themselves (verified bootstrap metadata).
//   G2 agent guest-bootstrap recovery: a node with a DEAD seed, EMPTY peer
//      cache and NO configured master recovers the controller locator from
//      the guest's VERIFIED discovery document and enrolls (no fixed
//      controller-origin dependency).
//   G3 forged guest document: a guest serving a FOREIGN-signed document
//      never redirects enrollment (fail closed; no traffic to the evil
//      locator).
//   G4 noteMaster persistence: the guest-learned (or any) successful
//      enrollment target becomes the durable last-known-good locator.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/consent"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// mockGuest is an in-test Guest Discovery worker implementing the F17
// contract surface: POST /publish accepts a controller-SIGNED record; GET
// /discovery serves the last-known-good. It is deliberately dumb — the
// signature trust decision lives with the real worker / the agent.
type mockGuest struct {
	mu      sync.Mutex
	body    []byte
	publish atomic.Int64
}

func (g *mockGuest) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/publish":
			b, _ := io.ReadAll(io.LimitReader(r.Body, 256<<10))
			g.mu.Lock()
			g.body = b
			g.mu.Unlock()
			g.publish.Add(1)
			w.WriteHeader(200)
			fmt.Fprint(w, `{"published":true}`)
		case r.Method == http.MethodGet && r.URL.Path == "/discovery":
			g.mu.Lock()
			b := g.body
			g.mu.Unlock()
			if b == nil {
				w.WriteHeader(503)
				fmt.Fprint(w, `{"error":"no discovery document cached yet"}`)
				return
			}
			w.WriteHeader(200)
			w.Write(b)
		default:
			w.WriteHeader(404)
		}
	})
}

func TestF17ControllerPublishesSignedDiscoveryToGuest(t *testing.T) {
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	const tok = "f17-token"
	srv := httptest.NewServer(api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+tok
	}, "controller"))
	defer srv.Close()
	api.SetMasterAPI(srv.URL)

	guest := &mockGuest{}
	guestSrv := httptest.NewServer(guest.handler())
	defer guestSrv.Close()

	// the discovery document must itself carry the guest locator (verified
	// bootstrap metadata, CONTRACT §0.3)
	api.SetGuestLocators([]string{guestSrv.URL})

	done := make(chan struct{})
	api.StartGuestPublisher(v6DoneCtx{done: done}, 50*time.Millisecond, nil)
	defer close(done)

	// no membership change → nothing is pushed beyond the initial run
	// (rate-bounded; wait one interval)
	time.Sleep(250 * time.Millisecond)
	n1 := guest.publish.Load()

	// membership CHANGES (a member enrolls through the real route) → the
	// revision moves → the next tick pushes the fresh signed document
	anchor := signer.Public().(ed25519.PublicKey)
	dir := t.TempDir()
	agent := f17Agent(t, dir, srv.URL, srv.URL, anchor, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 4*time.Second, "enrollment", func() bool { return agent.State() == "enrolled" })

	waitFor(t, 5*time.Second, "guest publish after revision change", func() bool {
		return guest.publish.Load() > n1
	})

	// the pushed document is the controller-SIGNED discovery envelope and
	// carries the guest locator + master_api
	guest.mu.Lock()
	body := append([]byte(nil), guest.body...)
	guest.mu.Unlock()
	var env struct {
		Payload    json.RawMessage `json:"payload"`
		Signature  string          `json:"signature"`
		PayloadB64 string          `json:"payload_b64"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("pushed document is not the discovery envelope: %v (%s)", err, body)
	}
	payload, _ := base64.StdEncoding.DecodeString(env.PayloadB64)
	sig, _ := base64.StdEncoding.DecodeString(env.Signature)
	if !ed25519.Verify(anchor, payload, sig) {
		t.Fatal("pushed discovery document signature does not verify against the controller anchor")
	}
	var doc struct {
		MasterAPI string   `json:"master_api"`
		Guests    []string `json:"guest_locators"`
	}
	if err := json.Unmarshal(payload, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.MasterAPI != srv.URL {
		t.Fatalf("master_api=%q, want the controller URL", doc.MasterAPI)
	}
	if len(doc.Guests) != 1 || doc.Guests[0] != guestSrv.URL {
		t.Fatalf("guest locators not carried in the signed doc: %v", doc.Guests)
	}
}

// TestF17GuestBootstrapRecoversControllerLocator: TOTAL-LOSS recovery — the
// operator seed is DEAD, there is no peer cache, no configured master: the
// node asks the guest, VERIFIES the signed document against the pinned
// anchor, and enrolls through the locator it carries.
func TestF17GuestBootstrapRecoversControllerLocator(t *testing.T) {
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	const tok = "f17-token"
	srv := httptest.NewServer(api.Mux(func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+tok
	}, "controller"))
	defer srv.Close()
	api.SetMasterAPI(srv.URL)
	anchor := signer.Public().(ed25519.PublicKey)

	// a guest holding the controller's CURRENT signed discovery document
	pub, err := api.SignedDiscoveryEnvelope()
	if err != nil {
		t.Fatal(err)
	}
	guest := &mockGuest{}
	guest.mu.Lock()
	guest.body = pub
	guest.mu.Unlock()
	guestSrv := httptest.NewServer(guest.handler())
	defer guestSrv.Close()

	// the node: dead seed (closed port), NO master, ONLY the guest path
	dir := t.TempDir()
	deadSeed := "http://127.0.0.1:1"
	var lastHB atomic.Value
	agent := f17Agent(t, dir, deadSeed, "https://f17-recover.example:8080", anchor, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	agent.SetGuestBootstrap([]string{guestSrv.URL})

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	waitFor(t, 6*time.Second, "enrollment via guest-learned locator", func() bool { return agent.State() == "enrolled" })

	// durable recovery: master_locator.json holds the guest-learned target
	b, err := os.ReadFile(filepath.Join(dir, "master_locator.json"))
	if err != nil {
		t.Fatalf("master_locator.json: %v", err)
	}
	var loc struct {
		MasterAPI string `json:"master_api"`
	}
	if err := json.Unmarshal(b, &loc); err != nil || loc.MasterAPI != srv.URL {
		t.Fatalf("durable locator = %q (%s), want the controller URL", loc.MasterAPI, b)
	}
	cancel()

	// cold restart with a still-dead seed: the durable locator recovers
	agent2 := f17Agent(t, dir, deadSeed, "https://f17-recover.example:8080", anchor, func(hb swarm.HeartbeatRequest) {
		lastHB.Store(hb)
	})
	agent2.SetGuestBootstrap([]string{guestSrv.URL})
	ctx2, cancel2 := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel2()
	runAgent(t, agent2, ctx2, cancel2)
	waitFor(t, 6*time.Second, "cold-restart enrollment via durable guest-learned locator", func() bool {
		return agent2.State() == "enrolled"
	})
}

// TestF17ForgedGuestDocumentNeverAdopted: a guest serving a FOREIGN-signed
// document must never redirect enrollment — the agent verifies against the
// pinned controller anchor and refuses the record.
func TestF17ForgedGuestDocumentNeverAdopted(t *testing.T) {
	ctrlDir := t.TempDir()
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	_ = api
	anchor := signer.Public().(ed25519.PublicKey)

	// the attacker signs a discovery document with its OWN key
	_, evilPriv, _ := ed25519.GenerateKey(rand.Reader)
	payload, _ := json.Marshal(map[string]any{
		"network_id": "net-evil",
		"master_api": "http://127.0.0.1:9",
		"node_count": 1,
		"updated_at": time.Now().Unix(),
	})
	sig := ed25519.Sign(evilPriv, payload)
	env, _ := json.Marshal(map[string]any{
		"payload":     json.RawMessage(payload),
		"key_id":      "controller",
		"signature":   base64.StdEncoding.EncodeToString(sig),
		"payload_b64": base64.StdEncoding.EncodeToString(payload),
	})
	guest := &mockGuest{}
	guest.mu.Lock()
	guest.body = env
	guest.mu.Unlock()
	guestSrv := httptest.NewServer(guest.handler())
	defer guestSrv.Close()

	dir := t.TempDir()
	deadSeed := "http://127.0.0.1:1"
	agent := f17Agent(t, dir, deadSeed, "https://f17-forged.example:8080", anchor, nil)
	agent.SetGuestBootstrap([]string{guestSrv.URL})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	runAgent(t, agent, ctx, cancel)
	time.Sleep(2 * time.Second)
	if agent.State() == "enrolled" {
		t.Fatal("enrolled through a FORGED guest document (must never happen)")
	}
	// and nothing was persisted from the forged record
	if _, err := os.Stat(filepath.Join(dir, "master_locator.json")); err == nil {
		b, _ := os.ReadFile(filepath.Join(dir, "master_locator.json"))
		t.Fatalf("forged locator persisted: %s", b)
	}
	if agent.LastErr() == nil {
		t.Fatal("expected a fail-visible error from the refused guest record")
	}
}

// ---- helpers -----------------------------------------------------------------

type v6DoneCtx struct{ done chan struct{} }

func (c v6DoneCtx) Done() <-chan struct{} { return c.done }
func (c v6DoneCtx) Err() error            { return nil }
func (c v6DoneCtx) Deadline() (time.Time, bool) {
	return time.Time{}, false
}
func (c v6DoneCtx) Value(key any) any { return nil }

func f17Agent(t *testing.T, dir, master, endpoint string, anchor ed25519.PublicKey, onHB func(swarm.HeartbeatRequest)) *swarm.Agent {
	t.Helper()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      master,
		Role:           "node",
		Endpoint:       endpoint,
		Version:        "f17-test",
		StateDir:       dir,
		EnrollEvery:    200 * time.Millisecond,
		GossipEvery:    500 * time.Millisecond,
		HeartbeatEvery: 150 * time.Millisecond,
		TrustPub:       anchor,
		NodeName:       "f17-node",
		OnHeartbeat:    onHB,
		RequireConsent: func() error {
			id, err := swarm.LoadIdentity(dir)
			if err != nil {
				return err
			}
			return consent.NewStore(dir).Check(string(id.NodeID()))
		},
		RequireAdminConsent: func() error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := consent.NewStore(dir).Accept(swarm.ToSVersion, string(agent.NodeID()), true, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	return agent
}
