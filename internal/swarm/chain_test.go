package swarm_test

// T04 (V3 §4 mandatory scenario, real-HTTP form):
//
//   node81 has been offline long enough to retain only node98;
//   node98 knows node76; node76 knows node54; node54 knows node198;
//   node198 still knows the active swarm/controller.
//
// 100 logical identities with these labels, TRUE SPARSE seed state (each
// offline node's durable peer cache holds exactly ONE neighbor record —
// no full registry injection anywhere), and real HTTP gossip exchanges
// through the actual control.NodeMux surface. Asserts:
//
//   - bidirectional discovery along the chain (the controller-signed
//     snapshot propagates hop by hop in BOTH directions of each exchange)
//   - every reachable node converges to the SAME controller-signed
//     membership (identical revision), including node198's endpoint and
//     the controller location (MasterAPI inside the signed snapshot)
//   - node81 (the far tail) re-enrolls through its recovered path and
//     appears EXACTLY ONCE in the controller registry — no duplicate ID,
//     no second identity
//
// Topology: 100 identities = node198 + node81/98/76/54 (prompt labels)
// + 95 extra nodes in short chains (≤4 hops) plugging into
// {node54, node76, node98, node198} so the whole graph reaches node198.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	mrand "math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/consent"
	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

type chainNode struct {
	label string
	end   string // its gossip endpoint (real httptest server)
	gos   *swarm.Gossiper
	reg   *swarm.Registry
	dir   string
}

func newChainNode(t *testing.T, label string, seed *swarm.Member) *chainNode {
	t.Helper()
	dir := t.TempDir()
	reg := swarm.NewRegistry()
	if seed != nil {
		reg.Upsert(*seed) // durable-peer-cache seeding: exactly ONE record
	}
	gos := swarm.NewGossiper(swarm.NodeID(label), reg)
	srv := httptest.NewServer(control.NodeMux(gos, swarm.SingleAnchor{Pub: chainAnchor}))
	t.Cleanup(srv.Close)
	cn := &chainNode{label: label, end: srv.URL, gos: gos, reg: reg, dir: dir}
	allChainNodes = append(allChainNodes, cn)
	return cn
}

var chainAnchor ed25519.PublicKey

func TestSparseChainConvergence100(t *testing.T) {
	// V50-S4: 100 single-source (127.0.0.1) convergence bursts exceed any
	// sane per-IP gossip budget — the lab disables the limiter explicitly
	// (production peers arrive from distinct addresses).
	t.Setenv("STS_GOSSIP_RATE_PER_MIN", "0")
	if testing.Short() {
		t.Skip("chain topology test is long-form")
	}
	// ---- controller ----
	ctrlDir := t.TempDir()
	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	ctrlSrv := httptest.NewServer(api.Mux(nil, "controller"))
	defer ctrlSrv.Close()
	api.SetMasterAPI(ctrlSrv.URL)
	chainAnchor = signer.Public().(ed25519.PublicKey)
	anchor := swarm.SingleAnchor{Pub: chainAnchor}

	// ---- node198: enrolled + synced (the only live member initially) ----
	// The gossip endpoint must serve the AGENT's gossiper (its registry is
	// the one the agent syncs), so the agent is constructed first and its
	// advertised endpoint is bound after the server exists.
	n198 := &chainNode{label: "node198", dir: t.TempDir()}
	agent198, stop198 := chainAgent(t, n198, ctrlSrv.URL, "http://placeholder:8080")
	id198 := string(agent198.NodeID()) // real member identity (key fingerprint)
	srv198 := httptest.NewServer(control.NodeMux(agent198.Gossiper(), anchor))
	t.Cleanup(srv198.Close)
	n198.end = srv198.URL
	n198.reg = agent198.Registry() // the agent's registry IS node198's view
	n198.gos = agent198.Gossiper()
	agent198.SetEndpoint(n198.end)
	waitForState(t, agent198, "enrolled", 5*time.Second)

	// ---- the 4 prompt-labeled chain nodes, one-record seeds each ----
	n54 := newChainNode(t, "node54", &swarm.Member{ID: swarm.NodeID(id198), Endpoint: n198.end, Health: "healthy", LastSeen: time.Now(), Epoch: 1})
	n76 := newChainNode(t, "node76", &swarm.Member{ID: "node54", Endpoint: n54.end, Health: "healthy", LastSeen: time.Now(), Epoch: 1})
	n98 := newChainNode(t, "node98", &swarm.Member{ID: "node76", Endpoint: n76.end, Health: "healthy", LastSeen: time.Now(), Epoch: 1})
	n81 := newChainNode(t, "node81", &swarm.Member{ID: "node98", Endpoint: n98.end, Health: "healthy", LastSeen: time.Now(), Epoch: 1})

	// ---- 95 extra identities in short chains plugging into the spine ----
	// (chains of 2..3 hops so every node is <=6 hops from node198)
	allChainNodes = append(allChainNodes, n198) // registered AFTER the spine below
	spine := []*chainNode{n54, n76, n98, n198}
	built := 0
	ci := 0
	for built < 95 {
		length := []int{3, 2, 2, 3}[ci%4]
		if 95-built < length {
			length = 95 - built
		}
		ci++
		plug := spine[built%len(spine)]
		var prev *chainNode = plug
		for k := 0; k < length; k++ {
			label := "node" + strconv.Itoa(500+built+k) // non-contiguous labels
			seed := &swarm.Member{ID: swarm.NodeID(prev.label), Endpoint: prev.end, Health: "healthy", LastSeen: time.Now(), Epoch: 1}
			prev = newChainNode(t, label, seed)
			built++
		}
	}
	total := 100 // node198 + node81/98/76/54 + 95 extras
	if len(allChainNodes) != total {
		t.Fatalf("topology has %d identities, want %d", len(allChainNodes), total)
	}

	// ---- gossip rounds: each node initiates ONE exchange per round with a
	// known healthy neighbor (real HTTP POST /swarm/v1/gossip) ----
	rounds := 8 // warm-up (revision still churns; the frozen sweep decides)
	for r := 0; r < rounds; r++ {
		order := mrand.Perm(len(allChainNodes))
		for _, idx := range order {
			cn := allChainNodes[idx]
			for _, m := range cn.reg.Healthy() {
				if string(m.ID) == string(cn.gos.Snapshot().From) || m.Endpoint == "" {
					continue
				}
				gossipExchange(t, cn, m.Endpoint, anchor)
				break // one exchange per round (bounded neighbor set)
			}
		}
	}

	// ---- assertions: full convergence ----
	// freeze revision churn (stop node198's heartbeats), settle, sweep once
	// more so every node's LAST exchange reflects the frozen revision
	stop198()
	time.Sleep(300 * time.Millisecond)
	for r := 0; r < 30; r++ { // frozen revision must reach every hop depth
		order := mrand.Perm(len(allChainNodes))
		for _, idx := range order {
			cn := allChainNodes[idx]
			for _, m := range cn.reg.Healthy() {
				if string(m.ID) == string(cn.gos.Snapshot().From) || m.Endpoint == "" {
					continue
				}
				gossipExchange(t, cn, m.Endpoint, anchor)
				break
			}
		}
	}
	// the frozen controller snapshot is what node198 holds after sync
	env198 := agent198.Gossiper().Envelope()
	if env198 == nil {
		t.Fatal("node198 holds no controller snapshot")
	}
	var wantDoc swarm.SnapshotDoc
	if err := json.Unmarshal(env198.Payload, &wantDoc); err != nil {
		t.Fatal(err)
	}

	notConverged := 0
	for _, cn := range allChainNodes {
		env := cn.gos.Envelope()
		if env == nil {
			notConverged++
			continue
		}
		var doc swarm.SnapshotDoc
		if err := json.Unmarshal(env.Payload, &doc); err != nil {
			t.Fatalf("%s: bad envelope: %v", cn.label, err)
		}
		if doc.Revision != wantDoc.Revision {
			notConverged++
			continue
		}
		// membership + addresses learned: node198's real record known
		m198, ok := cn.reg.Get(swarm.NodeID(id198))
		if !ok || m198.Endpoint == "" {
			notConverged++
			continue
		}
		// controller location learned (signed MasterAPI)
		if doc.MasterAPI != ctrlSrv.URL {
			notConverged++
		}
	}
	if notConverged != 0 {
		var labels []string
		for _, cn := range allChainNodes {
			if cn.gos.Envelope() == nil {
				labels = append(labels, cn.label+":no-env")
				continue
			}
			var doc swarm.SnapshotDoc
			json.Unmarshal(cn.gos.Envelope().Payload, &doc)
			if doc.Revision != wantDoc.Revision {
				labels = append(labels, fmt.Sprintf("%s:rev-%d", cn.label, doc.Revision))
				continue
			}
			if _, ok := cn.reg.Get(swarm.NodeID(id198)); !ok {
				labels = append(labels, cn.label+":no-198")
				continue
			}
			if doc.MasterAPI != ctrlSrv.URL {
				labels = append(labels, cn.label+":bad-api")
			}
		}
		t.Fatalf("%d of %d nodes did not converge in %d rounds: %v", notConverged, len(allChainNodes), rounds, labels[:min(len(labels), 12)])
	}

	// node81 (the far tail) re-enrolls through its recovered path: it
	// appears EXACTLY ONCE in the controller's durable registry.
	agent81, stop81 := chainAgent(t, n81, ctrlSrv.URL, n81.end)
	defer stop81()
	waitForState(t, agent81, "enrolled", 8*time.Second)
	b, err := os.ReadFile(filepath.Join(ctrlDir, "members.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mf struct {
		Members []swarm.Member `json:"members"`
	}
	if err := json.Unmarshal(b, &mf); err != nil {
		t.Fatal(err)
	}
	count81 := 0
	id81 := string(agent81.NodeID())
	for _, m := range mf.Members {
		if string(m.ID) == id81 {
			count81++
			if len(m.PubKey) != ed25519.PublicKeySize {
				t.Fatal("node81 member has no key bound")
			}
		}
	}
	if count81 != 1 {
		t.Fatalf("node81 appears %d times in controller registry (want exactly 1)", count81)
	}
	// node81's identity file is its own — exactly one identity on disk
	entries, _ := os.ReadDir(n81.dir)
	seenID := 0
	for _, e := range entries {
		if e.Name() == "identity.json" {
			seenID++
		}
	}
	if seenID != 1 {
		t.Fatalf("node81 identity files: %d (want 1)", seenID)
	}
}

var allChainNodes []*chainNode

// gossipExchange performs one REAL exchange: POST our GossipState to the
// peer's gossip endpoint, apply the peer's returned signed snapshot.
func gossipExchange(t *testing.T, from *chainNode, peerEndpoint string, anchor swarm.Anchor) {
	t.Helper()
	out := from.gos.Snapshot()
	body, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(peerEndpoint+"/swarm/v1/gossip", "application/json", bytes.NewReader(body))
	if err != nil {
		return // peer down: tolerated by anti-entropy
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return // unverified/invalid: fail-closed no-op
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var in swarm.GossipState
	if err := json.Unmarshal(b, &in); err != nil {
		return
	}
	_, _ = from.gos.ApplyEnvelope(in.Snapshot, anchor)
}

// chainAgent builds a full consent-gated agent over a chain node's dir.
func chainAgent(t *testing.T, cn *chainNode, ctrlURL, endpoint string) (*swarm.Agent, context.CancelFunc) {
	t.Helper()
	agent, err := swarm.NewAgent(swarm.AgentConfig{
		MasterAPI:      ctrlURL,
		Role:           "node",
		Endpoint:       endpoint,
		Version:        "chain-test",
		StateDir:       cn.dir,
		EnrollEvery:    100 * time.Millisecond,
		GossipEvery:    200 * time.Millisecond,
		HeartbeatEvery: 200 * time.Millisecond,
		TrustPub:       chainAnchor,
		NodeName:       cn.label,
		RequireConsent: func() error {
			id, err := swarm.LoadIdentity(cn.dir)
			if err != nil {
				return err
			}
			return consent.NewStore(cn.dir).Check(string(id.NodeID()), "")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := consent.NewStore(cn.dir).Accept(swarm.ToSVersion, string(agent.NodeID()), testNetID, time.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	runAgent(t, agent, ctx, cancel)
	return agent, cancel
}

var _ = fmt.Sprintf

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
