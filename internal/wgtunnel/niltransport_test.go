package wgtunnel

import (
	"context"
	"testing"
)

// TestSubsystemNilReceiverTotal is the PERMANENT regression for the typed-nil
// interface class (V61 CI iteration 1: the scale lab's STS_WIREGUARD=0 path
// passed a nil *Subsystem inside a non-nil TunnelTransport interface; the
// agent's `cfg.TunnelTransport != nil` check passed and enrollOnce panicked
// on the nil receiver — 0/100 converged in CI before the diagnosis).
//
// A disabled or failed subsystem MUST behave as "no overlay" through EVERY
// method, because the daemon hands the pointer to the agent as an interface
// value unconditionally (Go: a non-nil interface holding a nil pointer).
func TestSubsystemNilReceiverTotal(t *testing.T) {
	var s *Subsystem // typed nil — exactly what a disabled daemon holds

	if got := s.SelfPubB64(); got != "" {
		t.Fatalf("SelfPubB64 on nil = %q, want empty", got)
	}
	if got := s.STUNObserved(); got != "" {
		t.Fatalf("STUNObserved on nil = %q, want empty", got)
	}
	if s.Ready("https://peer.example:8080") {
		t.Fatal("Ready on nil must be false")
	}
	if s.TunnelReady("https://peer.example:8080") {
		t.Fatal("TunnelReady on nil must be false")
	}
	if _, err := s.Call(context.Background(), "https://peer.example:8080", "/swarm/v1/gossip", nil); err == nil {
		t.Fatal("Call on nil must error (public-path fallback signal), never panic")
	}
	if _, err := s.TunnelCall(context.Background(), "https://peer.example:8080", "/swarm/v1/gossip", nil); err == nil {
		t.Fatal("TunnelCall on nil must error, never panic")
	}
	// lifecycle entry points: all no-ops on nil
	s.Reconcile([]PeerSpec{{NodeID: "n-x"}})
	s.SetSelfIP(nil)
	s.SetHandler(nil)
	s.Close()
	s.Close() // idempotence holds through the nil path
	// accessors: all "absent", never panics
	if st := s.Status(); st.Running || st.NodeID != "" {
		t.Fatalf("Status on nil = %+v, want zero", st)
	}
	if s.Demux() != nil {
		t.Fatal("Demux on nil must be nil (never wire a hook into the native plane)")
	}
	if s.Allocator() != nil {
		t.Fatal("Allocator on nil must be nil")
	}
	if s.Keys() != nil {
		t.Fatal("Keys on nil must be nil")
	}
	if got := s.RelayObserved(""); got != "" {
		t.Fatalf("RelayObserved on nil = %q", got)
	}
	if got := s.SelfIP(); got != nil {
		t.Fatalf("SelfIP on nil = %v", got)
	}
}
