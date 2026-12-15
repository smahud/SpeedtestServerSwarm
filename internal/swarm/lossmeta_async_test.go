package swarm

// lossmeta_async_test.go — V23 §3.3 regression tests: the loss/upload-peer
// aggregate must NEVER perform a synchronous remote lookup on the
// measurement hot path, must single-flight refreshes per UUID under a
// global bound, must apply a failure backoff when the controller is
// unavailable, and must serve a bounded stale window while refreshing.
// These tests deliberately delay and disable the controller (the §3.3
// acceptance form) and would FAIL against the pre-V23 implementation,
// where a cache miss dialed the controller inline (blocking the calling
// PLOSS/UPLOAD_STATS handler for up to the query timeout).

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// lossAsyncAgent builds a same-package test agent whose master locator is
// the provided server. Intervals are long (no loop noise); only the loss
// refresh path is exercised.
func lossAsyncAgent(t *testing.T, masterURL string) *Agent {
	t.Helper()
	signer, _, _ := ed25519.GenerateKey(rand.Reader)
	ag, err := NewAgent(AgentConfig{
		MasterAPI:        masterURL,
		Role:             "node",
		Endpoint:         "https://loss-async-test.example:8080",
		Version:          "loss-async-test",
		StateDir:         t.TempDir(),
		EnrollEvery:      time.Hour,
		GossipEvery:      time.Hour,
		HeartbeatEvery:   time.Hour,
		TrustPub:         signer,
		NodeName:         "loss-async-test",
		NetworkIDConsent: "net-losstest",
		RequireConsent:   func() error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return ag
}

// lossTestServer counts /swarm/v1/loss POSTs (other swarm paths are ignored
// so any unrelated agent traffic can never skew the counts).
func lossTestServer(t *testing.T, hits *atomic.Int64, delay time.Duration, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swarm/v1/loss" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		hits.Add(1)
		if delay > 0 {
			time.Sleep(delay)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLossPeersNeverBlocksOnSlowController(t *testing.T) {
	var hits atomic.Int64
	// "Controller outage": accepts the request then hangs far beyond any
	// acceptable handler block, finally answering 503.
	srv := lossTestServer(t, &hits, 3*time.Second, http.StatusGatewayTimeout, `{"ok":false,"reason":"down"}`)
	ag := lossAsyncAgent(t, srv.URL)

	start := time.Now()
	_, _, _, ok := ag.LossPeers("uuid-outage")
	elapsed := time.Since(start)
	if ok {
		t.Fatal("first (uncached) poll must degrade to local-only")
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("LossPeers blocked %v on the measurement hot path — synchronous remote I/O is forbidden (V23 §3.3)", elapsed)
	}
	// The background refresh DID fire (bounded wait, off the hot path).
	deadline := time.Now().Add(8 * time.Second)
	for hits.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if hits.Load() == 0 {
		t.Fatal("the background refresh never fired")
	}
}

func TestLossPeersSingleFlight(t *testing.T) {
	var hits atomic.Int64
	srv := lossTestServer(t, &hits, 300*time.Millisecond, http.StatusOK,
		`{"ok":true,"uuid":"uuid-sf","count":5,"dupes":1,"max_seq":9,"upload_bytes":1234,"contributors":2}`)
	ag := lossAsyncAgent(t, srv.URL)

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, _ = ag.LossPeers("uuid-sf") // first polls: local-only
		}()
	}
	wg.Wait()

	// Exactly ONE refresh request for all 16 concurrent first polls, and the
	// next poll after it completes must serve the merged aggregate.
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, _, _, ok := ag.LossPeers("uuid-sf"); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("aggregated result never became servable (hits=%d)", hits.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("single-flight violated: %d refresh requests for one UUID (expected 1)", n)
	}
}

func TestLossPeersServesStaleWithinWindow(t *testing.T) {
	var hits atomic.Int64
	srv := lossTestServer(t, &hits, 0, http.StatusOK,
		`{"ok":true,"uuid":"uuid-stale","count":7,"dupes":2,"max_seq":11,"upload_bytes":42,"contributors":1}`)
	ag := lossAsyncAgent(t, srv.URL)

	// Prime the cache through the async path.
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, _, _, ok := ag.LossPeers("uuid-stale"); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("prime never succeeded (hits=%d)", hits.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}

	time.Sleep(1100 * time.Millisecond) // fresh TTL (1 s) expires; stale window (30 s) still open
	hitsBefore := hits.Load()
	count, dupes, maxSeq, ok := ag.LossPeers("uuid-stale")
	if !ok {
		t.Fatal("a result inside the 30 s stale window must still serve ok=true")
	}
	if count != 7 || dupes != 2 || maxSeq != 11 {
		t.Fatalf("stale values corrupted: count=%d dupes=%d maxSeq=%d", count, dupes, maxSeq)
	}
	// The stale serve must ALSO have kicked exactly one background refresh.
	deadline = time.Now().Add(8 * time.Second)
	for hits.Load() == hitsBefore && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := hits.Load() - hitsBefore; n != 1 {
		t.Fatalf("stale-serve refresh count = %d, expected 1", n)
	}
}

func TestLossPeersFailureBackoff(t *testing.T) {
	var hits atomic.Int64
	srv := lossTestServer(t, &hits, 0, http.StatusInternalServerError, `{"ok":false,"reason":"boom"}`)
	ag := lossAsyncAgent(t, srv.URL)

	if _, _, _, ok := ag.LossPeers("uuid-bo"); ok {
		t.Fatal("a failed aggregate must degrade to local-only")
	}
	// Wait for the (single) failed refresh to complete.
	deadline := time.Now().Add(8 * time.Second)
	for hits.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if hits.Load() == 0 {
		t.Fatal("the background refresh never fired")
	}
	hitsBefore := hits.Load()

	// Immediate subsequent polls inside the 15 s backoff: instant
	// local-only answers, no additional controller attempts.
	start := time.Now()
	for i := 0; i < 5; i++ {
		if _, _, _, ok := ag.LossPeers("uuid-bo"); ok {
			t.Fatal("ok=true served from a failed aggregate")
		}
	}
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Fatalf("backoff checks blocked %v — synchronous I/O leaked into the hot path", elapsed)
	}
	time.Sleep(200 * time.Millisecond) // give a wrongly-scheduled retry room to land
	if n := hits.Load() - hitsBefore; n != 0 {
		t.Fatalf("failure backoff violated: %d extra attempts within the window", n)
	}
}

func TestUploadBytesPeersRidesAsyncCache(t *testing.T) {
	var hits atomic.Int64
	srv := lossTestServer(t, &hits, 0, http.StatusOK,
		`{"ok":true,"uuid":"uuid-up","count":1,"dupes":0,"max_seq":3,"upload_bytes":98765,"contributors":2}`)
	ag := lossAsyncAgent(t, srv.URL)

	if _, ok := ag.UploadBytesPeers("uuid-up"); ok {
		t.Fatal("uncached poll must be local-only (bytes=0, ok=false)")
	}
	deadline := time.Now().Add(8 * time.Second)
	for {
		if b, ok := ag.UploadBytesPeers("uuid-up"); ok {
			if b != 98765 {
				t.Fatalf("merged upload bytes = %d, expected 98765", b)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("upload bytes never merged through the async cache (hits=%d)", hits.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
