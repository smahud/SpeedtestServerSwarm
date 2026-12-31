package wgtunnel

// relayview_test.go — V63 coverage for the relay-view fetch path (the V62
// audit found ZERO coverage of the network fetch: tests only applied views
// directly). The fetch now rides the authenticated in-tunnel RPC (V62-audit
// finding 2 fixed): these tests prove the real fetch through a live tunnel,
// the server-issued freshness window, and the rolling-upgrade
// zero-issued_at acceptance.
//
// Topology of the fetch test: A (fetcher) -- B (relay, serves its WG status
// in-tunnel) -- C (destination). A needs RTT(B,C) to score B as its relay
// toward C; that leg comes from B's advertised view, which A now fetches
// through the tunnel (never plain HTTP).

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestDecodeRelayViewAcceptsFreshAndZeroIssuedAt(t *testing.T) {
	now := time.Now()
	fresh := `{"issued_at":` + itoa(now.Unix()) + `,"peers":[{"node_id":"n-x","rtt_ewma_ms":12.5}],"relay":{"load_fraction":0.1}}`
	d, ok := decodeRelayView([]byte(fresh), now)
	if !ok || d == nil {
		t.Fatalf("fresh view refused: ok=%v", ok)
	}
	if len(d.Peers) != 1 || d.Peers[0].RTTEwma != 12.5 {
		t.Fatalf("peers not parsed: %+v", d.Peers)
	}
	if d.Relay == nil || d.Relay.Load != 0.1 {
		t.Fatalf("relay load not parsed: %+v", d.Relay)
	}
	// zero issued_at = older peer binary: accepted (rolling upgrade), the
	// client-side apply-time freshness bound remains the guard.
	old := `{"peers":[{"node_id":"n-x","rtt_ewma_ms":1}]}`
	if _, ok := decodeRelayView([]byte(old), now); !ok {
		t.Fatal("zero issued_at must be accepted for rolling upgrade")
	}
	if _, ok := decodeRelayView([]byte("not json"), now); ok {
		t.Fatal("garbage must be refused")
	}
}

func TestDecodeRelayViewRefusesStale(t *testing.T) {
	now := time.Now()
	stale := `{"issued_at":` + itoa(now.Add(-relayViewTTL-time.Minute).Unix()) + `,"peers":[]}`
	if d, ok := decodeRelayView([]byte(stale), now); ok || d != nil {
		t.Fatal("stale server view must be refused")
	}
}

// TestRelayViewFetchedThroughTunnel proves the relay view travels over the
// AUTHENTICATED IN-TUNNEL RPC (never the public HTTP surface): A refreshes
// its view of relay B and receives B's measured RTT toward C.
func TestRelayViewFetchedThroughTunnel(t *testing.T) {
	a := startTestNode(t, "n-a", false, false, 0) // healthEvery 0 -> 10s default; the refresh is driven manually
	b := startTestNode(t, "n-b", true, false, 0)
	c := startTestNode(t, "n-c", false, false, 0)
	// B serves its own WG status on the tunnel surface, exactly like the
	// production wgStatusRoute (public data only, now with issued_at).
	b.sub.cfg.Handler.(*http.ServeMux).HandleFunc("GET /swarm/v1/wireguard", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(b.sub.Status())
	})

	aSpec := a.selfSpec("100.100.0.1")
	bSpec := b.selfSpec("100.100.0.2")
	cSpec := c.selfSpec("100.100.0.3")
	a.sub.SetSelfIP(aSpec.TunnelIP)
	b.sub.SetSelfIP(bSpec.TunnelIP)
	c.sub.SetSelfIP(cSpec.TunnelIP)

	withEp := func(spec PeerSpec, addr string, host string, relayCap bool) PeerSpec {
		spec.Candidates = []string{addr}
		spec.HTTPPEndpoint = host
		spec.RelayCap = relayCap // relay eligibility rides the SPEC (PeerRelayCapByNode)
		return spec
	}
	// A knows B (the relay candidate) and C (so the fetched view's names
	// resolve to pub keys through A's own peer table).
	a.sub.Reconcile([]PeerSpec{
		withEp(bSpec, b.addr.String(), "https://b.example:8080", true),
		withEp(cSpec, c.addr.String(), "https://c.example:8080", false),
	})
	// B knows A and C.
	b.sub.Reconcile([]PeerSpec{
		withEp(aSpec, a.addr.String(), "https://a.example:8080", false),
		withEp(cSpec, c.addr.String(), "https://c.example:8080", false),
	})
	// C knows B (enough for the B->C tunnel).
	c.sub.Reconcile([]PeerSpec{
		withEp(bSpec, b.addr.String(), "https://b.example:8080", true),
	})

	// Establish the tunnels with real coordination calls: A->B (the fetch
	// path) and B->C (this is what puts a measured RTT(B,C) into B's view).
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := a.sub.TunnelCall(ctx, "https://b.example:8080", "/swarm/v1/echo", []byte(`{}`)); err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, err := b.sub.TunnelCall(ctx, "https://c.example:8080", "/swarm/v1/echo", []byte(`{}`)); err != nil {
		t.Fatalf("b->c tunnel RPC failed: %v", err)
	}

	// The fetch under test: A pulls B's advertised view IN-TUNNEL.
	a.sub.refreshRelayViews(ctx)
	waitFor(t, 8*time.Second, "relay view applied", func() bool {
		a.sub.pm.mu.Lock()
		defer a.sub.pm.mu.Unlock()
		for _, v := range a.sub.pm.relayViews {
			if len(v.peers) > 0 {
				return true
			}
		}
		return false
	})
	// The applied view must be keyed by B and carry B's RTT toward C.
	a.sub.pm.mu.Lock()
	bPub := [KeyLen]byte{}
	n := 0
	for pub := range a.sub.pm.relayViews {
		bPub, n = pub, n+1
	}
	view := a.sub.pm.relayViews[bPub]
	a.sub.pm.mu.Unlock()
	if n != 1 {
		t.Fatalf("want exactly one relay view (B), got %d", n)
	}
	if time.Since(view.at) > relayViewTTL {
		t.Fatalf("view not fresh: %v", view.at)
	}
	if view.peers[cSpec.Pub] <= 0 {
		t.Fatalf("B's RTT toward C missing from the fetched view: %+v", view.peers)
	}
}

func itoa(i int64) string {
	b, _ := json.Marshal(i)
	return string(b)
}
