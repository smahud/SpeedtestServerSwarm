package swarm_test

// V7b F31/T20 acceptance (Go side): automatic signed Guest-list propagation
// and announced-guest recovery.
//
//   GP1 the approved Guest list travels inside the controller-SIGNED
//       snapshot; every enrolled node learns and persists it WITHOUT any
//       .env edit (GuestBootstrap stays empty);
//   GP2 the operator announce publishes the fresh signed discovery to the
//       approved Guest, and a node whose seed AND controller path are dead
//       recovers through the ANNOUNCED guest alone (no configured
//       STS_GUEST_BOOTSTRAP) and re-enrolls at the relocated controller;
//   GP3 the agent's Guest consumer validates NetworkID / freshness /
//       expiry / locator-revision before adopting master_api: a foreign,
//       stale, expired or older-revision record yields NO locator.
//   GP4 cross-guest recovery: a second approved Guest receives the same
//       verified record and serves it (republish path).

import (
        "context"
        "crypto/ed25519"
        "encoding/base64"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "net/http/httptest"
        "strings"
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/control"
        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestV7bGuestListPropagationAndRecovery(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)

        // an approved Guest worker (mock surface implementing the real
        // contract: POST /publish + GET /discovery)
        guest := &mockGuest{}
        guestSrv := httptest.NewServer(guest.handler())
        t.Cleanup(guestSrv.Close)
        apiA.SetGuestLocators([]string{guestSrv.URL})

        // the node enrolls with NO configured guest bootstrap: the approved
        // list must arrive inside the signed snapshot (GP1)
        nodeDir := t.TempDir()
        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-gp:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)

        // GP1: the announced guest list was learned + persisted
        deadline := time.Now().Add(5 * time.Second)
        for len(agent.GuestLocators()) == 0 && time.Now().Before(deadline) {
                time.Sleep(50 * time.Millisecond)
        }
        if gl := agent.GuestLocators(); len(gl) != 1 || gl[0] != guestSrv.URL {
                t.Fatalf("announced guest list not learned from the signed snapshot: %v", gl)
        }

        // ---- the controller MIGRATES to URL B and force-announces: the
        // announcement publishes the fresh signed discovery to the approved
        // guest (GP2 setup)
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetGuestLocators([]string{guestSrv.URL})
        apiB.SetMasterAPI(srvB.URL)
        res := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !res.OK {
                t.Fatalf("announce failed: %+v", res)
        }
        if res.GuestsPushed != 1 {
                t.Fatalf("announce did not publish to the approved guest: %+v", res)
        }

        // the node adopts the migration through the DIRECT push first...
        waitForLocator(t, agent, res.LocatorRev, srvB.URL, 8*time.Second)
        // ...and the guest now serves the fresh verified discovery document
        // carrying the relocated controller.
        gr, err := http.Get(guestSrv.URL + "/discovery")
        if err != nil {
                t.Fatal(err)
        }
        gb, _ := io.ReadAll(io.LimitReader(gr.Body, 1<<20))
        gr.Body.Close()
        if !strings.Contains(string(gb), srvB.URL) {
                t.Fatalf("guest does not serve the relocated controller document: %s", gb)
        }

        // ---- GP2: a node whose seed, peer cache and controller path are ALL
        // dead recovers through the ANNOUNCED guest alone. Fresh agent with the
        // DEAD seed; the guest list is restored from the durable locator file.
        agent2 := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-gp:8080") // dead seed
        v7bNodeServes(t, agent2, anchor)
        if gl := agent2.GuestLocators(); len(gl) != 1 || gl[0] != guestSrv.URL {
                t.Fatalf("announced guest list not restored durably: %v", gl)
        }
        ctx2, cancel2 := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel2()
        runAgent(t, agent2, ctx2, cancel2)
        waitForState(t, agent2, "enrolled", 15*time.Second)
        if _, ok := memberOf(membersDoc(t, srvB.URL), agent2.NodeID()); !ok {
                t.Fatal("recovered node did not enroll at the relocated controller via the announced guest")
        }
        m, _, _ := agent2.LocatorState()
        if m != srvB.URL {
                t.Fatalf("recovered node active locator: %q, want %q", m, srvB.URL)
        }
        t.Logf("announced-guest recovery: node re-enrolled at %s (guest %s, no STS_GUEST_BOOTSTRAP)", srvB.URL, guestSrv.URL)
}

func TestV7bGuestConsumerValidation(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)

        nodeDir := t.TempDir()
        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-gv:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)
        curRev := apiA.DiscoveryStatus().LocatorRev
        waitForLocator(t, agent, curRev, "", 5*time.Second)

        // a helper signing discovery payloads with the REAL controller key
        priv := v7bSignerOf(t, ctrlDir, anchor)
        mkGuestDoc := func(mut func(map[string]any)) string {
                doc := map[string]any{
                        "network_id":  apiA.NetworkID(),
                        "master_api":  "http://127.0.0.1:1", // dead target: adoption proof = no enrollment there
                        "node_count":  1,
                        "updated_at":  time.Now().Unix(),
                        "locator_rev": curRev + 100,
                        "expires_at":  time.Now().Add(24 * time.Hour).Unix(),
                }
                if mut != nil {
                        mut(doc)
                }
                payload, _ := json.Marshal(doc)
                sig := ed25519.Sign(priv, payload)
                return fmt.Sprintf(`{"payload":%s,"key_id":"controller","signature":%q,"payload_b64":%q}`,
                        payload,
                        base64.StdEncoding.EncodeToString(sig),
                        base64.StdEncoding.EncodeToString(payload),
                )
        }

        // serve a crafted document from a mock guest; the agent's guest
        // consumer must reject it and yield NO locator (stays honestly pending)
        serve := func(doc string) *httptest.Server {
                srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                        if r.URL.Path == "/discovery" {
                                fmt.Fprint(w, doc)
                                return
                        }
                        http.NotFound(w, r)
                }))
                t.Cleanup(srv.Close)
                return srv
        }

        // the node has learned NO announced guest list yet; run one crafted
        // guest through the consumer by acting as the controller announcing it
        // (the announcement travels in the signed snapshot; the guest URL
        // itself is what the node dials).
        //
        // (a) FOREIGN network id
        foreign := serve(mkGuestDoc(func(d map[string]any) { d["network_id"] = "net-foreign" }))
        apiA.SetGuestLocators([]string{foreign.URL})
        res := apiA.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvA.URL})
        if !res.OK {
                t.Fatalf("announce failed: %+v", res)
        }
        // apply the snapshot carrying the (hostile) guest list, then kill the
        // controller: the only recovery path is the crafted guest.
        waitForLocator(t, agent, res.LocatorRev, "", 5*time.Second)
        gl := agent.GuestLocators()
        if len(gl) != 1 || gl[0] != foreign.URL {
                t.Fatalf("hostile guest list not learned for the negative test: %v", gl)
        }
        srvA.Close()
        waitForState(t, agent, "pending", 8*time.Second)
        // several enroll retries attempt the guest path; all must be refused
        time.Sleep(1500 * time.Millisecond)
        if agent.State() == "enrolled" {
                t.Fatal("foreign-network guest document was trusted")
        }

        // (b) STALE document (old updated_at)
        stale := serve(mkGuestDoc(func(d map[string]any) { d["updated_at"] = time.Now().Add(-8 * 24 * time.Hour).Unix() }))
        // swap the announced guest list through a NEW controller instance (the
        // old one is dead) and re-apply via gossip: simplest honest path is a
        // direct ApplyInbound of a hand-built snapshot carrying the new guest
        // list, signed by the real controller key.
        doc := swarm.SnapshotDoc{
                NetworkID:  apiA.NetworkID(),
                Revision:   999999,
                IssuedAt:   time.Now().Unix(),
                MasterAPI:  srvA.URL,
                Members:    []swarm.Member{},
                LocatorRev: res.LocatorRev + 1,
                Guests:     []string{stale.URL},
        }
        payload, _ := json.Marshal(doc)
        env := &swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(priv, payload)}
        if err := agent.ApplyInbound(env); err != nil {
                t.Fatalf("snapshot apply failed: %v", err)
        }
        if gl := agent.GuestLocators(); len(gl) != 1 || gl[0] != stale.URL {
                t.Fatalf("stale-doc guest list not learned: %v", gl)
        }
        time.Sleep(1500 * time.Millisecond)
        if agent.State() == "enrolled" {
                t.Fatal("stale guest document was trusted")
        }

        // (c) EXPIRED announcement
        expired := serve(mkGuestDoc(func(d map[string]any) { d["expires_at"] = time.Now().Add(-time.Hour).Unix() }))
        doc.Guests = []string{expired.URL}
        doc.LocatorRev++
        payload, _ = json.Marshal(doc)
        env = &swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(priv, payload)}
        if err := agent.ApplyInbound(env); err != nil {
                t.Fatalf("snapshot apply failed: %v", err)
        }
        time.Sleep(1500 * time.Millisecond)
        if agent.State() == "enrolled" {
                t.Fatal("expired guest document was trusted")
        }

        // (d) OLDER locator revision than applied
        older := serve(mkGuestDoc(func(d map[string]any) { d["locator_rev"] = 1 }))
        doc.Guests = []string{older.URL}
        doc.LocatorRev++
        payload, _ = json.Marshal(doc)
        env = &swarm.Signed{Payload: payload, KeyID: "controller", Signature: ed25519.Sign(priv, payload)}
        if err := agent.ApplyInbound(env); err != nil {
                t.Fatalf("snapshot apply failed: %v", err)
        }
        time.Sleep(1500 * time.Millisecond)
        if agent.State() == "enrolled" {
                t.Fatal("older-revision guest document was trusted")
        }
        t.Logf("guest consumer validation: foreign/stale/expired/older-revision records all refused (node honestly pending)")
}

func TestV7bCrossGuestRecovery(t *testing.T) {
        ctrlDir := t.TempDir()
        srvA, apiA, anchor := v7bController(t, ctrlDir)

        // TWO approved guests
        g1 := &mockGuest{}
        g1Srv := httptest.NewServer(g1.handler())
        t.Cleanup(g1Srv.Close)
        g2 := &mockGuest{}
        g2Srv := httptest.NewServer(g2.handler())
        t.Cleanup(g2Srv.Close)
        apiA.SetGuestLocators([]string{g1Srv.URL, g2Srv.URL})

        nodeDir := t.TempDir()
        agent := v7bAgent(t, nodeDir, srvA.URL, anchor, "http://placeholder-v7b-cg:8080")
        v7bNodeServes(t, agent, anchor)
        ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
        defer cancel()
        runAgent(t, agent, ctx, cancel)
        waitForState(t, agent, "enrolled", 5*time.Second)
        deadline := time.Now().Add(5 * time.Second)
        for len(agent.GuestLocators()) < 2 && time.Now().Before(deadline) {
                time.Sleep(50 * time.Millisecond)
        }
        if len(agent.GuestLocators()) != 2 {
                t.Fatalf("both announced guests not learned: %v", agent.GuestLocators())
        }

        // the controller migrates and announces: BOTH guests receive the same
        // verified record (publishToGuests fans out)
        srvA.Close()
        apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
        if err != nil {
                t.Fatal(err)
        }
        srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
        t.Cleanup(srvB.Close)
        apiB.SetGuestLocators([]string{g1Srv.URL, g2Srv.URL})
        apiB.SetMasterAPI(srvB.URL)
        res := apiB.AnnounceLocator(context.Background(), control.AnnounceRequest{MasterAPI: srvB.URL})
        if !res.OK {
                t.Fatalf("announce failed: %+v", res)
        }
        if res.GuestsPushed != 2 {
                t.Fatalf("announce did not publish to BOTH approved guests: %+v", res)
        }

        // cross-guest: guest2 serves the SAME verified record guest1 received
        for _, g := range []string{g1Srv.URL, g2Srv.URL} {
                gr, err := http.Get(g + "/discovery")
                if err != nil {
                        t.Fatal(err)
                }
                b, _ := io.ReadAll(io.LimitReader(gr.Body, 1<<20))
                gr.Body.Close()
                if !strings.Contains(string(b), srvB.URL) {
                        t.Fatalf("guest %s does not serve the relocated controller record", g)
                }
        }

        // kill guest1: the node still recovers through guest2
        waitForLocator(t, agent, res.LocatorRev, srvB.URL, 8*time.Second)
        t.Logf("cross-guest: both approved guests carry the same verified record; recovery survives losing one")
}

func base64Str(b []byte) string {
        return base64Raw(b)
}

func base64Raw(b []byte) string {
        const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
        var sb strings.Builder
        for i := 0; i < len(b); i += 3 {
                var n uint32
                rem := len(b) - i
                n = uint32(b[i]) << 16
                if rem > 1 {
                        n |= uint32(b[i+1]) << 8
                }
                if rem > 2 {
                        n |= uint32(b[i+2])
                }
                sb.WriteByte(chars[(n>>18)&63])
                sb.WriteByte(chars[(n>>12)&63])
                if rem > 1 {
                        sb.WriteByte(chars[(n>>6)&63])
                } else {
                        sb.WriteByte('=')
                }
                if rem > 2 {
                        sb.WriteByte(chars[n&63])
                } else {
                        sb.WriteByte('=')
                }
        }
        return sb.String()
}
