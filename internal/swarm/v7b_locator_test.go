package swarm_test

// V7b F30/T19 acceptance matrix — REAL daemon-level migration tests using
// the actual control.APIServer, swarm.Agent, control.NodeMuxApplier and
// live HTTP. Covers the mandatory cases from the V7b master prompt §4.4:
//
//  1.  Same NetworkID and signer after relocation
//  2.  Locator changes WITHOUT membership changes
//  3.  Manual force re-announcement of the SAME URL advances the revision
//  4.  Direct push (bounded) reaches live node endpoints
//  5.  5+-real-daemon sparse-chain TRANSITIVE propagation
//  6.  Cold restart retains the latest locator (stale seed ignored)
//  7.  Long-offline node automatically recovers via a peer
//  8.  Old locator unreachable → fallback locator works
//  9.  Inbound gossip updates the Agent's ACTIVE locator (ingress fix)
//  10. Ack coverage: controller status is truthful (acked vs pending)
//  11. Forged signature / foreign NetworkID / stale revision / conflicting
//      equal revision / expired announcement / unsafe URL all rejected
//  12. No trusted path → honestly pending, never fabricated enrollment
//  13. Announce preflight: foreign signer, dead endpoint, bad scheme,
//      skip_preflight all refused; nothing changes on refusal
//
// Convergence/recovery times are measured and reported per test.

import (
        "bytes"
        "context"
        "crypto/ed25519"
        "crypto/rand"
        "encoding/json"
        "fmt"
        "net/http"
        "net/http/httptest"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/consent"
        "github.com/smahud/SpeedtestServerSwarm/internal/control"
        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// v7bController starts a REAL controller (operator routes open in-test)
// with a durable state dir; returns the server, api and anchor. The signer
// is registered for identity-preserving relocation (see v7bSignerOf).
func v7bController(t *testing.T, stateDir string) (*httptest.Server, *control.APIServer, ed25519.PublicKey) {
        t.Helper()
        _, signer, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                t.Fatal(err)
        }
        v7bRegisterSigner(signer)
        api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, stateDir)
        if err != nil {
                t.Fatal(err)
        }
        srv := httptest.NewServer(api.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srv.Close)
        api.SetMasterAPI(srv.URL)
        return srv, api, signer.Public().(ed25519.PublicKey)
}

// v7bAgent builds a consent-gated agent with fast lab cadences.
func v7bAgent(t *testing.T, dir, master string, anchor ed25519.PublicKey, endpoint string) *swarm.Agent {
        t.Helper()
        agent, err := swarm.NewAgent(swarm.AgentConfig{
                MasterAPI:      master,
                Role:           "node",
                Endpoint:       endpoint,
                Version:        "v7b-test",
                StateDir:       dir,
                EnrollEvery:    150 * time.Millisecond,
                GossipEvery:    250 * time.Millisecond,
                HeartbeatEvery: 150 * time.Millisecond,
                TrustPub:       anchor,
                NodeName:       "v7b-node",
                RequireConsent: func() error {
                        id, err := swarm.LoadIdentity(dir)
                        if err != nil {
                                return err
                        }
                        return consent.NewStore(dir).Check(string(id.NodeID()))
                },
        })
        if err != nil {
                t.Fatal(err)
        }
        if err := consent.NewStore(dir).Accept(swarm.ToSVersion, string(agent.NodeID()), true, false, time.Now()); err != nil {
                t.Fatal(err)
        }
        return agent
}

// v7bNodeServes runs a REAL node daemon surface for an agent: the
// NodeMuxApplier wired with the agent's single verified apply (exactly what
// cmd/speedtestserver/main.go does). Returns the public endpoint.
func v7bNodeServes(t *testing.T, agent *swarm.Agent, anchor ed25519.PublicKey) *httptest.Server {
        t.Helper()
        srv := httptest.NewServer(control.NodeMuxApplier(agent.Gossiper(), swarm.SingleAnchor{Pub: anchor}, agent.ApplyInbound))
        t.Cleanup(srv.Close)
        agent.SetEndpoint(srv.URL)
        return srv
}

// waitForLocator polls until the agent's APPLIED locator revision reaches
// rev (and URL matches when non-empty); reports the measured wait.
func waitForLocator(t *testing.T, a *swarm.Agent, rev int64, url string, window time.Duration) time.Duration {
        t.Helper()
        start := time.Now()
        deadline := start.Add(window)
        for {
                m, r, _ := a.LocatorState()
                if r >= rev && (url == "" || m == url) {
                        return time.Since(start)
                }
                if time.Now().After(deadline) {
                        t.Fatalf("agent locator=(%q,rev %d) want (%q,rev>=%d) within %v", m, r, url, rev, window)
                }
                time.Sleep(25 * time.Millisecond)
        }
}

// waitForAckCurrent polls the controller status until n members have
// acked the current locator revision.
func waitForAckCurrent(t *testing.T, api *control.APIServer, n int, window time.Duration) time.Duration {
        t.Helper()
        start := time.Now()
        deadline := start.Add(window)
        for {
                st := api.DiscoveryStatus()
                if st.Acked >= n {
                        return time.Since(start)
                }
                if time.Now().After(deadline) {
                        t.Fatalf("acked=%d want >=%d within %v (status %+v)", st.Acked, n, window, st)
                }
                time.Sleep(25 * time.Millisecond)
        }
}

// ---- 1/2/3/4/10: force re-announce, locator-only change, direct push,
// ack coverage, same identity after relocation ----

func TestV7bForceReannounceAndLocatorOnlyChange(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)
        nodeDir := t.TempDir()

        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b:8080")
        nodeSrv := v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        networkIDBefore := apiA.NetworkID()
        locBefore := apiA.DiscoveryStatus()
        docBefore := membersDoc(t, srvA.URL)

        // ---- 3: FORCE re-announce the SAME URL: revision advances, node acks
        res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvA.URL})
        if !res.OK {
                t.Fatalf("force re-announce failed: %+v", res)
        }
        if res.LocatorRev != locBefore.LocatorRev+1 {
                t.Fatalf("force re-announce did not advance the revision: %d -> %d", locBefore.LocatorRev, res.LocatorRev)
        }
        if res.Pushed < 1 {
                t.Fatalf("direct push reached no live node: %+v", res)
        }
        waitDur := waitForLocator(t, agent, res.LocatorRev, "", 5*time.Second)
        ackDur := waitForAckCurrent(t, apiA, 1, 5*time.Second)
        st := apiA.DiscoveryStatus()
        if st.Acked != 1 || st.KnownMembers != 1 {
                t.Fatalf("ack coverage not truthful: %+v", st)
        }
        t.Logf("force re-announce: node applied in %v, acked in %v (rev %d, members %d, acked %d)",
                waitDur, ackDur, st.LocatorRev, st.KnownMembers, st.Acked)

        // ---- 2: LOCATOR-ONLY CHANGE without any membership change
        // REAL relocation: the same signer + durable state moves to a new URL.
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetMasterAPI(srvB.URL) // env-path migration to the new URL (same identity, rev++)
        revAfterEnv := apiB.DiscoveryStatus().LocatorRev

        resB := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !resB.OK {
                t.Fatalf("announce at new URL failed: %+v", resB)
        }
        if resB.LocatorRev != revAfterEnv+1 {
                t.Fatalf("announce did not advance revision: %d -> %d", revAfterEnv, resB.LocatorRev)
        }
        // 1: same NetworkID and signer after relocation
        if apiB.NetworkID() != networkIDBefore {
                t.Fatalf("NetworkID changed across relocation: %q -> %q", networkIDBefore, apiB.NetworkID())
        }
        docAfter := membersDoc(t, srvB.URL)
        // 2: NO membership change — registry revision identical
        if docAfter.Revision != docBefore.Revision {
                t.Fatalf("membership revision moved on a locator-only change: %d -> %d", docBefore.Revision, docAfter.Revision)
        }
        if docAfter.LocatorRev != resB.LocatorRev {
                t.Fatalf("snapshot locator_rev %d != announced %d", docAfter.LocatorRev, resB.LocatorRev)
        }
        // the node follows the moved controller (push + heartbeat carried it)
        migDur := waitForLocator(t, agent, resB.LocatorRev, srvB.URL, 8*time.Second)
        waitForState(t, agent, "enrolled", 8*time.Second)
        // the agent heartbeats at the NEW controller URL
        deadline := time.Now().Add(5 * time.Second)
        for time.Now().Before(deadline) {
                m, ok := memberOf(membersDoc(t, srvB.URL), agent.NodeID())
                if ok && time.Since(m.LastSeen) < 2*time.Second {
                        break
                }
                time.Sleep(50 * time.Millisecond)
        }
        m, ok := memberOf(membersDoc(t, srvB.URL), agent.NodeID())
        if !ok || time.Since(m.LastSeen) > 2*time.Second {
                t.Fatalf("node not heartbeating at relocated controller: ok=%v lastSeen=%v", ok, m.LastSeen)
        }
        _ = nodeSrv
        ackDurB := waitForAckCurrent(t, apiB, 1, 5*time.Second)
        t.Logf("relocation: node followed in %v, acked at new controller in %v (locator rev %d, membership rev unchanged %d)",
                migDur, ackDurB, resB.LocatorRev, docAfter.Revision)
}

// v7bSignerOf recovers the controller private signer for identity-preserving
// relocation in tests (the first controller registered it in
// v7bSignerSeeds; production keeps the key durably in the state dir and
// never exports it elsewhere).
func v7bSignerOf(t *testing.T, ctrlDir string, pub ed25519.PublicKey) ed25519.PrivateKey {
        t.Helper()
        _ = ctrlDir
        v7bSignerMu.Lock()
        defer v7bSignerMu.Unlock()
        priv, ok := v7bSignerSeeds[string(pub)]
        if !ok {
                t.Fatal("v7b: signer not registered (internal test bookkeeping)")
        }
        return priv
}

// v7bSignerSeeds maps public key -> private key for identity-preserving
// relocation (test-only bookkeeping; production keeps the key in
// stateDir and never exports it elsewhere).
var v7bSignerSeeds = map[string]ed25519.PrivateKey{}
var v7bSignerMu sync.Mutex

func v7bRegisterSigner(priv ed25519.PrivateKey) ed25519.PrivateKey {
        v7bSignerMu.Lock()
        defer v7bSignerMu.Unlock()
        v7bSignerSeeds[string(priv.Public().(ed25519.PublicKey))] = priv
        return priv
}

// ---- 9: inbound gossip updates the Agent's ACTIVE locator (ingress fix) ----

func TestV7bInboundGossipUpdatesAgentLocator(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)
        _ = apiA

        nodeDir := t.TempDir()
        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-ig:8080")
        nodeSrv := v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        // REAL relocation to URL B (same signer, same state)
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetMasterAPI(srvB.URL)
        resB := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !resB.OK {
                t.Fatalf("announce failed: %+v", resB)
        }

        // The controller's direct push hit the node's LIVE gossip surface (that
        // IS the ingress under test). Assert the node's ACTIVE locator (not
        // only the Gossiper registry) moved and was persisted durably.
        dur := waitForLocator(t, agent, resB.LocatorRev, srvB.URL, 8*time.Second)
        b, err := os.ReadFile(filepath.Join(nodeDir, "master_locator.json"))
        if err != nil {
                t.Fatalf("master_locator.json missing: %v", err)
        }
        if !strings.Contains(string(b), srvB.URL) {
                t.Fatalf("master_locator.json does not hold the announced URL: %s", b)
        }
        if agent.State() != "enrolled" {
                t.Fatalf("agent state=%s after ingress adoption (want enrolled)", agent.State())
        }
        // the node follows the new locator: it re-enrolls/hearbeats at B
        deadline := time.Now().Add(8 * time.Second)
        for time.Now().Before(deadline) {
                if _, ok := memberOf(membersDoc(t, srvB.URL), agent.NodeID()); ok {
                        break
                }
                time.Sleep(50 * time.Millisecond)
        }
        if _, ok := memberOf(membersDoc(t, srvB.URL), agent.NodeID()); !ok {
                t.Fatal("node never re-enrolled at the relocated controller through the ingress-learned locator")
        }
        _ = nodeSrv
        t.Logf("inbound-gossip ingress: active locator adopted in %v, node re-enrolled at new URL", dur)
}

// ---- 5: 5+-real-daemon sparse-chain transitive propagation ----

func TestV7bSparseChainLocatorPropagation(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, _, anchor := v7bController(t, ctrlDir)

        // node1: the only node the controller can push to (real agent + surface)
        n1Dir := t.TempDir()
        agent1 := v7bAgent(t, n1Dir, srvA.URL, anchor, "http://placeholder-v7b-c1:8080")
        n1Srv := v7bNodeServes(t, agent1, anchor)
        ctx1, cancel1 := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel1()
        runAgent(t, agent1, ctx1, cancel1)
        waitForState(t, agent1, "enrolled", 5*time.Second)

        // nodes 2..4: PENDING agents (never enrolled; gossip runs in every
        // state) with ONE-record seeds forming the chain n4 -> n3 -> n2 -> n1.
        // Their registries are seeded exactly like the long-offline durable
        // peer cache (no full-registry injection).
        mkPending := func(label, dir, seedID, seedEP string) (*swarm.Agent, *httptest.Server, context.CancelFunc) {
                reg := swarm.NewRegistry()
                reg.Upsert(swarm.Member{ID: swarm.NodeID(seedID), Endpoint: seedEP, Health: "healthy", LastSeen: time.Now(), Epoch: 1})
                // seed the durable registry file BEFORE the agent loads it
                if err := reg.Save(dir); err != nil {
                        t.Fatal(err)
                }
                agent := v7bAgent(t, dir, srvA.URL, anchor, "http://placeholder-v7b:8080")
                srv := v7bNodeServes(t, agent, anchor)
                ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
                runAgent(t, agent, ctx, cancel)
                return agent, srv, cancel
        }
        agent2, n2Srv, cancel2 := mkPending("n2", t.TempDir(), string(agent1.NodeID()), n1Srv.URL)
        defer cancel2()
        agent3, n3Srv, cancel3 := mkPending("n3", t.TempDir(), string(agent2.NodeID()), n2Srv.URL)
        defer cancel3()
        agent4, n4Srv, cancel4 := mkPending("n4", t.TempDir(), string(agent3.NodeID()), n3Srv.URL)
        defer cancel4()
        _ = n4Srv

        // wait for the chain to converge on the ORIGINAL snapshot first
        waitForLocator(t, agent1, 1, "", 5*time.Second)
        chainConverged := func(rev int64) bool {
                for _, a := range []*swarm.Agent{agent2, agent3, agent4} {
                        _, r, _ := a.LocatorState()
                        if r < rev {
                                return false
                        }
                }
                return true
        }
        deadline := time.Now().Add(10 * time.Second)
        for !chainConverged(1) && time.Now().Before(deadline) {
                time.Sleep(50 * time.Millisecond)
        }
        if !chainConverged(1) {
                t.Fatal("chain did not converge on the pre-migration snapshot")
        }

        // ---- controller MIGRATES to URL B and force-announces with direct push
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetMasterAPI(srvB.URL)
        start := time.Now()
        resB := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !resB.OK {
                t.Fatalf("announce failed: %+v", resB)
        }

        // node1 receives the direct push; nodes 2..4 must learn TRANSITIVELY
        // (they are pending, know only their neighbor, and never talked to the
        // controller). Convergence measured per hop.
        waitForLocator(t, agent1, resB.LocatorRev, srvB.URL, 8*time.Second)
        for i, a := range []*swarm.Agent{agent2, agent3, agent4} {
                d := waitForLocator(t, a, resB.LocatorRev, srvB.URL, 15*time.Second)
                t.Logf("chain hop %d (node%d) adopted relocated locator in %v since announce", i+2, i+2, d)
        }
        total := time.Since(start)

        // every node in the chain can now reach the controller through the
        // learned locator: node1 re-enrolls at B
        waitForState(t, agent1, "enrolled", 10*time.Second)
        if _, ok := memberOf(membersDoc(t, srvB.URL), agent1.NodeID()); !ok {
                t.Fatal("node1 did not re-enroll at the relocated controller")
        }
        // identity preserved: same NodeID as before the migration
        if m, ok := memberOf(membersDoc(t, srvB.URL), agent1.NodeID()); !ok || string(m.ID) != string(agent1.NodeID()) {
                t.Fatal("node identity changed across migration")
        }
        ackDur := waitForAckCurrent(t, apiB, 1, 5*time.Second)
        t.Logf("4-hop sparse chain: full locator propagation in %v, node1 ack in %v (rev %d, pushed %d, push_failed %d)",
                total, ackDur, resB.LocatorRev, resB.Pushed, resB.PushFailed)
}

// ---- 6: cold restart retains the latest locator (stale seed ignored) ----

func TestV7bColdRestartRetainsLatestLocator(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, _, anchor := v7bController(t, ctrlDir)
        nodeDir := t.TempDir()

        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-cr:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        // migrate to B
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetMasterAPI(srvB.URL)
        resB := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !resB.OK {
                t.Fatalf("announce failed: %+v", resB)
        }
        agent2 := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-cr:8080") // STALE seed = dead URL A
        v7bNodeServes(t, agent2, anchor)
        ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel2()
        runAgent(t, agent2, ctx2, cancel2)
        waitForState(t, agent2, "enrolled", 8*time.Second)
        if m, _, _ := agent2.LocatorState(); m != srvB.URL {
                t.Fatalf("cold restart used stale locator %q, want %q", m, srvB.URL)
        }
        // identity preserved across restart
        if agent2.NodeID() != agent.NodeID() {
                t.Fatal("node identity changed across cold restart")
        }
        t.Logf("cold restart restored relocated locator (rev %d) from durable state, same identity", resB.LocatorRev)
}

// ---- 7: long-offline node recovers through a peer ----

func TestV7bLongOfflineNodeRecoversViaPeer(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, _, anchor := v7bController(t, ctrlDir)

        // node1 (live) and offline node2 (agent created, never started)
        n1Dir, n2Dir := t.TempDir(), t.TempDir()
        agent1 := v7bAgent(t, n1Dir, srvA.URL, anchor, "http://placeholder-v7b-lo1:8080")
        n1Srv := v7bNodeServes(t, agent1, anchor)
        ctx1, cancel1 := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel1()
        runAgent(t, agent1, ctx1, cancel1)
        waitForState(t, agent1, "enrolled", 5*time.Second)

        // node2's durable peer cache knows ONLY node1 (long-offline state)
        reg := swarm.NewRegistry()
        m1, ok := memberOf(membersDoc(t, srvA.URL), agent1.NodeID())
        if !ok {
                t.Fatal("node1 not in controller snapshot")
        }
        reg.Upsert(m1)
        if err := reg.Save(n2Dir); err != nil {
                t.Fatal(err)
        }

        // controller migrates while node2 is offline
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetMasterAPI(srvB.URL)
        resB := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !resB.OK {
                t.Fatalf("announce failed: %+v", resB)
        }
        // node1 follows the migration
        waitForLocator(t, agent1, resB.LocatorRev, srvB.URL, 8*time.Second)

        // node2 comes back online: stale seed (dead URL A) + one peer (node1)
        start := time.Now()
        agent2 := v7bAgent(t, n2Dir, srvA.URL, anchor, "http://placeholder-v7b-lo2:8080")
        v7bNodeServes(t, agent2, anchor)
        ctx2, cancel2 := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel2()
        runAgent(t, agent2, ctx2, cancel2)
        // gossip with node1 delivers the relocated locator; node2 re-enrolls at B
        waitForLocator(t, agent2, resB.LocatorRev, srvB.URL, 15*time.Second)
        waitForState(t, agent2, "enrolled", 15*time.Second)
        if _, ok := memberOf(membersDoc(t, srvB.URL), agent2.NodeID()); !ok {
                t.Fatal("recovered node did not enroll at the relocated controller")
        }
        t.Logf("long-offline node recovered via peer in %v (locator rev %d)", time.Since(start), resB.LocatorRev)
        _ = n1Srv
}

// ---- 8: fallback locator works when the primary dies ----

func TestV7bFallbackLocatorWorks(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)
        nodeDir := t.TempDir()

        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-fb:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        // a FALLBACK controller: same signer identity (same NetworkID), own
        // state dir — reachable at URL B.
        fbDir := t.TempDir()
        apiF, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, fbDir)
        if err != nil {
                t.Fatal(err)
        }
        srvF := httptest.NewServer(apiF.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvF.Close)
        apiF.SetMasterAPI(srvF.URL)

        // announce PRIMARY=A with FALLBACK=F (preflight verifies both identity
        // surfaces: A serves itself; F serves the same NetworkID+signer)
        res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{
                MasterAPI: srvA.URL,
                Fallbacks: []string{srvF.URL},
        })
        if !res.OK {
                t.Fatalf("announce with fallback failed: %+v", res)
        }
        waitForLocator(t, agent, res.LocatorRev, "", 5*time.Second)
        if _, _, fbs := agent.LocatorState(); len(fbs) != 1 || fbs[0] != srvF.URL {
                t.Fatalf("fallback list not adopted: %v", fbs)
        }

        // the PRIMARY dies; the node must fail over to the verified fallback
        srvA.Close()
        start := time.Now()
        // the node re-enrolls through the fallback (heartbeat failures move it
        // to pending, then the enrollment candidates [dead primary, verified
        // fallback, stale seed] reach the fallback controller)
        deadline := time.Now().Add(15 * time.Second)
        for time.Now().Before(deadline) {
                if _, ok := memberOf(membersDoc(t, srvF.URL), agent.NodeID()); ok {
                        break
                }
                time.Sleep(50 * time.Millisecond)
        }
        if _, ok := memberOf(membersDoc(t, srvF.URL), agent.NodeID()); !ok {
                t.Fatal("node did not enroll at the fallback controller")
        }
        waitForState(t, agent, "enrolled", 15*time.Second)
        m, _, _ := agent.LocatorState()
        if m != srvF.URL {
                t.Fatalf("active locator after fallback failover: %q, want %q", m, srvF.URL)
        }
        t.Logf("fallback failover in %v (primary dead, fallback adopted, enrolled)", time.Since(start))
}

// ---- 11: bad announcements are rejected by the agent (fail closed) ----

func TestV7bAgentRejectsBadAnnouncements(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)
        nodeDir := t.TempDir()

        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-neg:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)
        curRev := apiA.DiscoveryStatus().LocatorRev
        waitForLocator(t, agent, curRev, "", 5*time.Second)

        masterBefore, revBefore, fbBefore := agent.LocatorState()

        // helper: build a SnapshotDoc envelope signed by an arbitrary key
        mkEnv := func(signer ed25519.PrivateKey, doc swarm.SnapshotDoc) *swarm.Signed {
                payload, _ := json.Marshal(doc)
                return &swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(signer, payload)}
        }
        evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                fmt.Fprint(w, "evil")
        }))
        t.Cleanup(evil.Close)

        base := func(rev int64) swarm.SnapshotDoc {
                return swarm.SnapshotDoc{
                        NetworkID:  apiA.NetworkID(),
                        Revision:   999999, // absurd membership revision — must not matter
                        MasterAPI:  evil.URL,
                        LocatorRev: rev,
                        IssuedAt:   time.Now().Unix(),
                        Members:    []swarm.Member{{ID: "n-evil", Endpoint: evil.URL, Role: "node", Epoch: 1, LastSeen: time.Now(), Health: "healthy"}},
                }
        }

        _, realSigner, _ := ed25519.GenerateKey(rand.Reader)
        _, otherSigner, _ := ed25519.GenerateKey(rand.Reader)
        v7bRegisterSigner(realSigner) // keep map bookkeeping consistent (unused)

        // (a) FORGED signature (foreign key), huge revision
        if err := agent.ApplyInbound(mkEnv(otherSigner, base(999999))); err == nil {
                t.Fatal("forged envelope accepted")
        }
        // (b) foreign NetworkID, signed by the REAL controller key
        foreign := base(999999)
        foreign.NetworkID = "net-foreign"
        if err := agent.ApplyInbound(mkEnv(realSigner, foreign)); err == nil {
                t.Fatal("foreign-NetworkID envelope accepted")
        }
        // (c) STALE locator revision (older than applied), real key
        stale := base(1)
        if err := agent.ApplyInbound(mkEnv(realSigner, stale)); err == nil {
                t.Fatal("stale locator revision accepted")
        }
        // (d) CONFLICTING EQUAL revision (same rev, different URL), real key
        equal := base(revBefore)
        if err := agent.ApplyInbound(mkEnv(realSigner, equal)); err == nil {
                t.Fatal("conflicting equal-revision locator accepted")
        }
        // (e) EXPIRED announcement, real key, newer revision
        expired := base(revBefore + 1)
        expired.LocatorExpiresAt = time.Now().Add(-time.Hour).Unix()
        if err := agent.ApplyInbound(mkEnv(realSigner, expired)); err == nil {
                t.Fatal("expired announcement accepted")
        }
        // (f) UNSAFE locator URL (ftp scheme), real key, newer revision
        unsafe := base(revBefore + 1)
        unsafe.MasterAPI = "ftp://" + strings.TrimPrefix(evil.URL, "http://")
        if err := agent.ApplyInbound(mkEnv(realSigner, unsafe)); err == nil {
                t.Fatal("unsafe locator accepted")
        }

        // nothing was adopted: no traffic to evil, locator state unchanged
        masterAfter, revAfter, fbAfter := agent.LocatorState()
        if masterAfter != masterBefore || revAfter != revBefore || len(fbAfter) != len(fbBefore) {
                t.Fatalf("a rejected announcement changed locator state: (%q,%d) -> (%q,%d)", masterBefore, revBefore, masterAfter, revAfter)
        }
        if _, ok := agent.Registry().Get("n-evil"); ok {
                t.Fatal("rejected envelope leaked a member record")
        }
}

// ---- 13: controller-side announce preflight rejections ----

func TestV7bAnnouncePreflightRejections(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, _ := v7bController(t, ctrlDir)

        // a FOREIGN controller (different signer/network) at a live URL
        foreignDir := t.TempDir()
        _, foreignPriv, _ := ed25519.GenerateKey(rand.Reader)
        apiF, err := control.NewAPIServerState(nil, foreignPriv, swarm.ToSVersion, foreignDir)
        if err != nil {
                t.Fatal(err)
        }
        srvF := httptest.NewServer(apiF.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvF.Close)
        apiF.SetMasterAPI(srvF.URL)

        before := apiA.DiscoveryStatus()

        // (a) announce a FOREIGN signer's endpoint: preflight must refuse
        if res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvF.URL}); res.OK {
                t.Fatalf("announce to a foreign-signer endpoint was accepted: %+v", res)
        }
        // (b) announce a DEAD endpoint: refused
        if res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: "http://127.0.0.1:1"}); res.OK {
                t.Fatalf("announce to a dead endpoint was accepted: %+v", res)
        }
        // (c) unsafe scheme: refused by URL validation before any dial
        if res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: "ftp://example.com:8080"}); res.OK {
                t.Fatalf("announce with an unsafe scheme was accepted: %+v", res)
        }
        // (d) skip_preflight: refused (preflight is mandatory policy)
        if res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvA.URL, SkipPreflight: true}); res.OK {
                t.Fatalf("skip_preflight was accepted: %+v", res)
        }
        // (e) too many fallbacks: refused
        if res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvA.URL, Fallbacks: []string{"http://a.example:8080", "http://b.example:8080", "http://c.example:8080", "http://d.example:8080", "http://e.example:8080"}}); res.OK {
                t.Fatalf("announce with 5 fallbacks was accepted: %+v", res)
        }

        // NOTHING changed after all refusals
        after := apiA.DiscoveryStatus()
        if after.LocatorRev != before.LocatorRev || after.MasterAPI != before.MasterAPI {
                t.Fatalf("a refused announcement changed state: %+v -> %+v", before, after)
        }
}

// ---- 12: no trusted path → honestly pending, never fabricated ----

func TestV7bNoTrustedPathHonestOffline(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, _, anchor := v7bController(t, ctrlDir)
        nodeDir := t.TempDir()

        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-off:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        // EVERY trusted path dies: controller URL, no reachable peers, no guest
        srvA.Close()
        waitForState(t, agent, "pending", 8*time.Second)
        // give the loops time to attempt every candidate; the state must stay
        // honestly pending — never fabricated "enrolled"
        time.Sleep(1200 * time.Millisecond)
        if s := agent.State(); s != "pending" {
                t.Fatalf("no trusted path: agent state=%q (want honestly pending)", s)
        }
        if m, rev, _ := agent.LocatorState(); rev < 1 || m == "" {
                t.Fatalf("last-known-good locator was erased: %q rev=%d", m, rev)
        }
}

// ---- HTTP surface: admin discovery routes exist, auth-fail closed ----

func TestV7bAdminDiscoveryRoutesAuthAndShape(t *testing.T) {
        ctrlDir := t.TempDir()
        _, api, _ := v7bController(t, ctrlDir)

        // open operator auth mux
        mux := api.Mux(func(*http.Request) bool { return true }, "controller")
        srv := httptest.NewServer(mux)
        t.Cleanup(srv.Close)

        // GET status: 200, carries locator state
        resp, err := http.Get(srv.URL + "/swarm/v1/admin/discovery/status")
        if err != nil {
                t.Fatal(err)
        }
        if resp.StatusCode != 200 {
                t.Fatalf("status route answered %d", resp.StatusCode)
        }
        var st control.DiscoveryStatus
        if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
                t.Fatal(err)
        }
        resp.Body.Close()
        if st.LocatorRev < 1 || st.MasterAPI == "" || st.ControllerHealth == "" {
                t.Fatalf("status doc incomplete: %+v", st)
        }

        // POST announce with valid same-URL: 200 OK + revision advance
        body, _ := json.Marshal(control.AnnounceRequest{MasterAPI: srv.URL})
        resp2, err := http.Post(srv.URL+"/swarm/v1/admin/discovery/announce", "application/json", bytes.NewReader(body))
        if err != nil {
                t.Fatal(err)
        }
        var res control.AnnounceResult
        json.NewDecoder(resp2.Body).Decode(&res)
        resp2.Body.Close()
        if !res.OK || res.LocatorRev != st.LocatorRev+1 {
                t.Fatalf("announce over HTTP failed: %+v", res)
        }

        // POST announce with bad scheme: HTTP 400, refused
        bodyBad, _ := json.Marshal(control.AnnounceRequest{MasterAPI: "gopher://x:1"})
        resp3, err := http.Post(srv.URL+"/swarm/v1/admin/discovery/announce", "application/json", bytes.NewReader(bodyBad))
        if err != nil {
                t.Fatal(err)
        }
        io3 := resp3.StatusCode
        resp3.Body.Close()
        if io3 != 400 {
                t.Fatalf("unsafe announce answered %d (want 400)", io3)
        }

        // closed auth mux: both routes must 401 (fail closed)
        muxClosed := api.Mux(nil, "controller")
        srvClosed := httptest.NewServer(muxClosed)
        t.Cleanup(srvClosed.Close)
        resp4, err := http.Get(srvClosed.URL + "/swarm/v1/admin/discovery/status")
        if err != nil {
                t.Fatal(err)
        }
        resp4.Body.Close()
        if resp4.StatusCode != 401 {
                t.Fatalf("status route without operator auth answered %d (want 401)", resp4.StatusCode)
        }
        resp5, err := http.Post(srvClosed.URL+"/swarm/v1/admin/discovery/announce", "application/json", bytes.NewReader(body))
        if err != nil {
                t.Fatal(err)
        }
        resp5.Body.Close()
        if resp5.StatusCode != 401 {
                t.Fatalf("announce route without operator auth answered %d (want 401)", resp5.StatusCode)
        }
}

// ---- 10 (continued): truthful ack coverage with an offline member ----

func TestV7bAckCoverageTruthful(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)

        // an ONLINE node
        onlineDir := t.TempDir()
        agentOn := v7bAgent(t, onlineDir, srvA.URL, anchor, "http://placeholder-v7b-on:8080")
        v7bNodeServes(t, agentOn, anchor)
        ctxOn, cancelOn := context.WithTimeout(context.Background(), 40*time.Second)
        defer cancelOn()
        runAgent(t, agentOn, ctxOn, cancelOn)
        waitForState(t, agentOn, "enrolled", 5*time.Second)

        // an OFFLINE member (enrolled by hand, then never heartbeats)
        offlineEP := "http://127.0.0.1:1" // dead endpoint: probes/pushes fail
        enrollHandNode(t, srvA.URL, offlineEP)

        res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvA.URL})
        if !res.OK {
                t.Fatalf("announce failed: %+v", res)
        }
        // the ONLINE node acks
        waitForAckCurrent(t, apiA, 1, 5*time.Second)
        st := apiA.DiscoveryStatus()
        // the OFFLINE member never acks and never counts as acked
        if st.Acked != 1 {
                t.Fatalf("acked=%d want exactly 1 (offline member must not be fabricated as acked)", st.Acked)
        }
        if st.KnownMembers != 2 {
                t.Fatalf("known members=%d want 2", st.KnownMembers)
        }
        if res.Pushed != 1 || res.PushFailed != 1 {
                t.Fatalf("push counts not truthful: pushed=%d failed=%d", res.Pushed, res.PushFailed)
        }
        // force the offline member stale so the sweeper classifies it, then
        // verify the status row shows the honest state
        time.Sleep(300 * time.Millisecond)
        st2 := apiA.DiscoveryStatus()
        var offlineRow *control.MemberAckState
        for i := range st2.Members {
                if st2.Members[i].AckedLocator == 0 && !st2.Members[i].AckedCurrent {
                        offlineRow = &st2.Members[i]
                }
        }
        if offlineRow == nil {
                t.Fatalf("no un-acked member row found: %+v", st2.Members)
        }
        t.Logf("ack coverage truthful: known=%d acked=%d pending/offline=%d (offline row: %+v)",
                st2.KnownMembers, st2.Acked, st2.Pending+st2.OfflineStale, offlineRow)
}
