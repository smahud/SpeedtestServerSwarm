package preflight

// preflight_test.go — V35 §3: the mock launcher counts invocations;
// every failing case must result in ZERO calls. The happy path launches
// exactly once. The current-reality case (no official nonpublishing
// mechanism, AUD-44) must refuse — a correct fail-closed outcome.

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type countingLauncher struct{ calls []string }

func (c *countingLauncher) Launch(attemptID string) error {
	c.calls = append(c.calls, attemptID)
	return nil
}

func baseRequest() Request {
	return Request{
		AttemptID:      "attempt-1",
		ProjectTargets: []Target{{ServerID: 75239, Host: "speedtest.lumajangnetworks.my.id"}},
		Target:         Target{ServerID: 75239, Host: "speedtest.lumajangnetworks.my.id"},
		Permission: Permission{
			Ref:       "op-record-2026-12-20#1",
			GrantedAt: time.Now().Add(-time.Hour),
			ExpiresAt: time.Now().Add(24 * time.Hour),
		},
		Profile: ClientProfile{
			Version:               "1.2.0.84",
			Platform:              "linux/x86_64",
			SHA256:                strings.Repeat("1", 64),
			Unmodified:            true,
			Nonpublishing:         NonpublishingOfficial,
			NonpublishingEvidence: "vendor-documented no-publish flag for this exact version (hypothetical happy case)",
		},
		ProvenanceVerified: true,
	}
}

// The observed digest must match the pinned one; fill it in.
func withObserved(req Request) Request {
	req.Profile.ObservedSHA256 = req.Profile.SHA256
	return req
}

func TestGuardedLaunchHappyPathLaunchesOnce(t *testing.T) {
	l := &countingLauncher{}
	d, err := GuardedLaunch(withObserved(baseRequest()), time.Now(), l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !d.Allow {
		t.Fatalf("decision refused: %s", d.Reason())
	}
	if len(l.calls) != 1 {
		t.Fatalf("launcher calls = %d, want 1", len(l.calls))
	}
}

// refuseCase asserts zero launcher calls for a mutated request.
func refuseCase(t *testing.T, name string, mutate func(*Request)) {
	t.Helper()
	req := withObserved(baseRequest())
	mutate(&req)
	l := &countingLauncher{}
	d, err := GuardedLaunch(req, time.Now(), l)
	if err == nil || !errors.Is(err, ErrRefused) {
		t.Fatalf("%s: expected ErrRefused, got %v", name, err)
	}
	if d.Allow {
		t.Fatalf("%s: decision must refuse", name)
	}
	if len(l.calls) != 0 {
		t.Fatalf("%s: launcher invoked %d times, want ZERO", name, len(l.calls))
	}
}

func TestRefuseWhenTargetNotProjectOwned(t *testing.T) {
	refuseCase(t, "foreign target", func(r *Request) {
		r.Target = Target{ServerID: 43356, Host: "other.example.net"}
	})
}

func TestRefuseWhenPermissionExpired(t *testing.T) {
	refuseCase(t, "expired permission", func(r *Request) {
		r.Permission.ExpiresAt = time.Now().Add(-time.Minute)
	})
}

func TestRefuseWhenPermissionMissing(t *testing.T) {
	refuseCase(t, "permission record empty", func(r *Request) {
		r.Permission.Ref = ""
	})
}

func TestRefuseWhenPermissionUnbounded(t *testing.T) {
	refuseCase(t, "permission without expiry", func(r *Request) {
		r.Permission.ExpiresAt = time.Time{}
	})
}

func TestRefuseWhenPermissionNotYetGranted(t *testing.T) {
	refuseCase(t, "permission future grant", func(r *Request) {
		r.Permission.GrantedAt = time.Now().Add(time.Hour)
	})
}

func TestRefuseWhenClientDigestMismatch(t *testing.T) {
	refuseCase(t, "digest mismatch", func(r *Request) {
		r.Profile.ObservedSHA256 = strings.Repeat("2", 64)
	})
}

func TestRefuseWhenClientModified(t *testing.T) {
	refuseCase(t, "modified client", func(r *Request) {
		r.Profile.Unmodified = false
	})
}

func TestRefuseWhenProvenanceUnverified(t *testing.T) {
	refuseCase(t, "provenance unverified", func(r *Request) {
		r.ProvenanceVerified = false
	})
}

// The AUD-44 reality: no official nonpublishing mechanism exists for the
// stock CLI — the preflight must refuse (fail-closed), zero calls.
func TestRefuseWhenNoOfficialNonpublishingMechanism(t *testing.T) {
	refuseCase(t, "no nonpublishing mechanism", func(r *Request) {
		r.Profile.Nonpublishing = NonpublishingNone
	})
}

func TestRefuseWhenNonpublishingEvidenceMissing(t *testing.T) {
	refuseCase(t, "nonpublishing without evidence", func(r *Request) {
		r.Profile.NonpublishingEvidence = ""
	})
}

// A persisted=false value from a PREVIOUS run cannot substitute preflight.
func TestRefusePostrunPersistedFalseAsPreflight(t *testing.T) {
	refuseCase(t, "post-run persisted=false as preflight", func(r *Request) {
		r.PostRunPersistedFalse = true
	})
}

func TestRefuseWhenProfileIncomplete(t *testing.T) {
	refuseCase(t, "missing version", func(r *Request) {
		r.Profile.Version = ""
	})
	refuseCase(t, "missing platform", func(r *Request) {
		r.Profile.Platform = ""
	})
}
