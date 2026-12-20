// Command preflight is the offline CLI front for internal/preflight
// (V35 §3): read an attempt request JSON, run the OFFLINE checks, print
// the decision JSON. Exit codes: 0 allow (all checks pass), 1 refused,
// 3 usage/IO error. It never launches anything and performs no network
// access — the launcher seam stays with the operator tooling.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/preflight"
)

type requestFile struct {
	AttemptID             string             `json:"attempt_id"`
	ProjectTargets        []preflight.Target `json:"project_targets"`
	Target                preflight.Target   `json:"target"`
	Permission            filePermission     `json:"permission"`
	Profile               fileProfile        `json:"profile"`
	ProvenanceVerified    bool               `json:"provenance_verified"`
	PostRunPersistedFalse bool               `json:"post_run_persisted_false"`
}

type filePermission struct {
	Ref       string `json:"ref"`
	GrantedAt string `json:"granted_at"` // RFC3339
	ExpiresAt string `json:"expires_at"` // RFC3339
}

type fileProfile struct {
	Version               string `json:"version"`
	Platform              string `json:"platform"`
	SHA256                string `json:"sha256"`
	ObservedSHA256        string `json:"observed_sha256"`
	Unmodified            bool   `json:"unmodified"`
	Nonpublishing         string `json:"nonpublishing"` // "official"|"none"|...
	NonpublishingEvidence string `json:"nonpublishing_evidence"`
}

const usage = `preflight - V35 §3 offline launch preflight (no network, no launch)

usage:
  preflight -file request.json [-now RFC3339]

request.json fields (see internal/preflight for semantics):
  attempt_id, project_targets[], target{server_id,host},
  permission{ref,granted_at,expires_at}, profile{version,platform,sha256,
  observed_sha256,unmodified,nonpublishing,nonpublishing_evidence},
  provenance_verified

exit codes: 0 allow | 1 refused | 3 usage/IO
`

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("preflight", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "attempt request JSON")
	nowStr := fs.String("now", "", "evaluation clock (RFC3339, default: now)")
	if err := fs.Parse(args); err != nil {
		return 3
	}
	if *file == "" {
		fmt.Fprint(stderr, usage)
		return 3
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintf(stderr, "read %s: %v\n", *file, err)
		return 3
	}
	var rf requestFile
	if err := json.Unmarshal(raw, &rf); err != nil {
		fmt.Fprintf(stderr, "parse %s: %v\n", *file, err)
		return 3
	}
	now := time.Now().UTC()
	if *nowStr != "" {
		if t, err := time.Parse(time.RFC3339, *nowStr); err == nil {
			now = t
		} else {
			fmt.Fprintf(stderr, "bad -now: %v\n", err)
			return 3
		}
	}
	req := preflight.Request{
		AttemptID:      rf.AttemptID,
		ProjectTargets: rf.ProjectTargets,
		Target:         rf.Target,
		Permission:     preflight.Permission{Ref: rf.Permission.Ref},
		Profile: preflight.ClientProfile{
			Version: rf.Profile.Version, Platform: rf.Profile.Platform,
			SHA256: rf.Profile.SHA256, ObservedSHA256: rf.Profile.ObservedSHA256,
			Unmodified:            rf.Profile.Unmodified,
			Nonpublishing:         preflight.NonpublishingSupport(rf.Profile.Nonpublishing),
			NonpublishingEvidence: rf.Profile.NonpublishingEvidence,
		},
		ProvenanceVerified:    rf.ProvenanceVerified,
		PostRunPersistedFalse: rf.PostRunPersistedFalse,
	}
	if t, err := time.Parse(time.RFC3339, rf.Permission.GrantedAt); err == nil {
		req.Permission.GrantedAt = t
	}
	if t, err := time.Parse(time.RFC3339, rf.Permission.ExpiresAt); err == nil {
		req.Permission.ExpiresAt = t
	}

	d := preflight.Check(req, now)
	out, _ := json.MarshalIndent(d, "", "  ")
	fmt.Fprintln(stdout, string(out))
	if !d.Allow {
		fmt.Fprintf(stderr, "PREFLIGHT REFUSED: %s\n", d.Reason())
		return 1
	}
	fmt.Fprintln(stdout, "PREFLIGHT ALLOW (no launch performed by this CLI)")
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
