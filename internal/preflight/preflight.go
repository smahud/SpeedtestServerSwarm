// Package preflight implements the V35 §3 offline launch preflight —
// the mandatory OFFLINE gate that must pass before any official client
// launch attempt (mandate 2026-12-20, continuing AUD-44).
//
// Rules encoded here (V35 §3, AUD-44):
//
//   - without verification of (a) project ownership of the target, (b)
//     operator permission, (c) the authentic original client profile,
//     (d) provenance, and (e) an OFFICIAL nonpublishing mechanism that
//     actually applies to the exact client version and mode, the launch
//     is REFUSED;
//   - a persisted=false value observed AFTER a run is only an additional
//     post-run confirmation — it is NOT sufficient as a preflight and
//     can never be supplied as one;
//   - CI/public environments must never run real client launches (the
//     launcher is a seam: production callers wire the real client; the
//     tests wire a counting mock that proves zero invocations on every
//     refused case);
//   - currently NO official CLI nonpublishing mode exists (1.2.0.84 and
//     1.3.0.102): Check therefore refuses those profiles — that is the
//     correct fail-closed outcome, not a defect to work around.
//
// The package is deliberately dependency-free (standard library only).
package preflight

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrRefused is returned by GuardedLaunch when the preflight failed; the
// launcher was NOT invoked.
var ErrRefused = errors.New("preflight: launch refused (client not launched)")

// Target is a measurement endpoint.
type Target struct {
	ServerID int64  // official server id (75239)
	Host     string // registered hostname of the endpoint
}

// Permission is the operator authorization record for the attempt.
type Permission struct {
	Ref       string    // operator record reference (id/URL)
	GrantedAt time.Time // zero = not granted
	ExpiresAt time.Time // zero = no expiry recorded -> NOT accepted
}

// NonpublishingSupport classifies the nonpublishing mechanism.
type NonpublishingSupport string

const (
	// NonpublishingOfficial: an OFFICIAL mechanism proven applicable for
	// the exact client version+mode (e.g. an official flag the vendor
	// documents for this version). Currently no official CLI has one.
	NonpublishingOfficial NonpublishingSupport = "official"
	// NonpublishingNone: no official mechanism (AUD-44 status quo).
	NonpublishingNone NonpublishingSupport = "none"
)

// ClientProfile documents the client binary to be launched.
type ClientProfile struct {
	Version        string
	Platform       string // e.g. linux/x86_64
	SHA256         string // pinned expected digest (hex)
	ObservedSHA256 string // digest measured from the binary to launch
	Unmodified     bool   // stock binary: no patch/hook/injection/trust-store change
	Nonpublishing  NonpublishingSupport
	// NonpublishingEvidence describes the official mechanism and why it
	// applies to this exact version+mode (required when Nonpublishing is
	// "official").
	NonpublishingEvidence string
}

// Request is one launch preflight.
type Request struct {
	AttemptID string
	// ProjectTargets lists the targets the project owns; the launch
	// target must be one of them.
	ProjectTargets []Target
	Target         Target
	Permission     Permission
	Profile        ClientProfile
	// ProvenanceVerified: the client binary provenance chain (official
	// CDN/archive, hash-verified) has been checked and recorded.
	ProvenanceVerified bool
	// PostRunPersistedFalse mimics the known anti-pattern: supplying a
	// persisted=false value captured from a PREVIOUS run as if it were
	// preflight evidence. It is explicitly rejected.
	PostRunPersistedFalse bool
}

// CheckResult is one named check.
type CheckResult struct {
	Name   string
	Pass   bool
	Reason string // empty when passing
}

// Decision is the aggregate outcome.
type Decision struct {
	Allow  bool
	Checks []CheckResult
}

// Reason returns the first failing check's reason ("" when allowed).
func (d Decision) Reason() string {
	for _, c := range d.Checks {
		if !c.Pass {
			return c.Reason
		}
	}
	return ""
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range strings.ToLower(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Check runs the offline preflight. It performs NO network access and
// launches nothing.
func Check(req Request, now time.Time) Decision {
	d := Decision{}
	add := func(name string, pass bool, reason string) {
		d.Checks = append(d.Checks, CheckResult{name, pass, reason})
		if !pass {
			d.Allow = false
		}
	}
	d.Allow = true

	// (a) project ownership of the target.
	owned := false
	for _, t := range req.ProjectTargets {
		if t.ServerID == req.Target.ServerID && strings.EqualFold(t.Host, req.Target.Host) {
			owned = true
		}
	}
	add("target_project_owned", owned,
		fmt.Sprintf("target %d/%q is not in the project-owned target set", req.Target.ServerID, req.Target.Host))

	// (b) operator permission: present, granted, bounded, not expired.
	permOK := req.Permission.Ref != "" &&
		!req.Permission.GrantedAt.IsZero() &&
		!req.Permission.ExpiresAt.IsZero() &&
		!req.Permission.GrantedAt.After(now) &&
		req.Permission.ExpiresAt.After(now)
	add("operator_permission_valid", permOK,
		"permission record missing, unbounded, not yet granted or expired")

	// (c) authentic original client profile.
	p := req.Profile
	shaOK := isHex64(p.SHA256) && strings.EqualFold(p.SHA256, p.ObservedSHA256)
	profileOK := p.Version != "" && p.Platform != "" && shaOK && p.Unmodified
	add("client_profile_authentic", profileOK,
		fmt.Sprintf("client profile incomplete or not the authentic original binary (version=%q platform=%q sha_match=%v unmodified=%v)",
			p.Version, p.Platform, shaOK, p.Unmodified))

	// (d) provenance.
	add("provenance_verified", req.ProvenanceVerified,
		"client binary provenance not verified (official source + hash chain)")

	// (e) official nonpublishing mechanism applicable to THIS version+mode.
	npOK := p.Nonpublishing == NonpublishingOfficial && p.NonpublishingEvidence != ""
	add("nonpublishing_official_applicable", npOK,
		fmt.Sprintf("no official nonpublishing mechanism applicable to client %s/%s (AUD-44: stock CLI publishes by default)",
			p.Version, p.Platform))

	// The post-run anti-pattern: persisted=false AFTER a run is never a
	// preflight input.
	add("no_postrun_persisted_as_preflight", !req.PostRunPersistedFalse,
		"a post-run persisted=false value was supplied as preflight evidence (insufficient by mandate §3)")

	d.Allow = d.Allow && owned && permOK && profileOK && req.ProvenanceVerified && npOK && !req.PostRunPersistedFalse
	return d
}

// Launcher is the launch seam: production wires the official client; the
// tests wire a counting mock.
type Launcher interface {
	Launch(attemptID string) error
}

// GuardedLaunch runs the preflight and calls the launcher ONLY when all
// checks pass. A refused preflight returns the Decision and ErrRefused
// with the launcher uninvoked (zero calls).
func GuardedLaunch(req Request, now time.Time, l Launcher) (Decision, error) {
	d := Check(req, now)
	if !d.Allow {
		return d, fmt.Errorf("%w: %s", ErrRefused, d.Reason())
	}
	if l == nil {
		return d, errors.New("preflight: launcher is nil")
	}
	if err := l.Launch(req.AttemptID); err != nil {
		return d, fmt.Errorf("preflight: launcher error: %w", err)
	}
	return d, nil
}

// HexSHA256 hashes a buffer to its hex sha256 (test helper for observed
// digests).
func HexSHA256(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
