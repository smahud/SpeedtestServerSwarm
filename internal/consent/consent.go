// Package consent implements durable, identity-bound ToS acceptance (P0-A).
//
// Acceptance is NEVER implicit: the daemon and the agent only treat a node
// as consenting when a consent record exists in the durable state dir,
// written by an explicit operator action (the installer's same-invocation
// consent step, `--accept-terms --network-id <net-...>`, or the existing-host
// migration `--migrate-consent` for the operator-approved tos-2026-12-10
// baseline). Merely running the daemon, sudo, or default env fields do NOT
// constitute consent.
//
// The P0 record binds:
//   - the exact ToS version accepted (tos-2026-12-10);
//   - the canonical NodeID whose operator accepted;
//   - the single canonical NetworkID (consent is fleet-bound: there is no
//     installed non-member or second-NetworkID state in this project);
//   - the dedicated-host declaration (mandatory);
//   - the acceptance provenance: the approval SOURCE (operator decision id
//     or "installer") and, for operator-decided acceptance, the approval's
//     EFFECTIVE date — recorded separately from AcceptedAt, which is always
//     the honest time this record was actually written. The source approval
//     for VPS-0/VPS-1 is SSC-DEC-2026-12-10 (effective 2026-12-10); a
//     migration record written later never fabricates a historical timestamp.
//
// The legacy optional AdminAuthorized field is REMOVED: there is no separate
// `--admin-authorized` permission or consent step under the P0 baseline. The
// old tos-2026-11-29 record alone can never authorize the privileged
// executor (fail closed on version mismatch).
package consent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// ApprovalSourceInstaller marks consent written by the installer's explicit
// same-invocation acceptance (VPS-2 and every future install).
const ApprovalSourceInstaller = "installer"

// Record is the durable consent form (stateDir/consent.json, 0600).
type Record struct {
	Version        string `json:"version"`         // ToS version accepted (exact match required)
	NodeID         string `json:"node_id"`         // canonical NodeID of the accepting node
	NetworkID      string `json:"network_id"`      // the single canonical NetworkID (fleet-bound)
	AcceptedAt     int64  `json:"accepted_at"`     // unix seconds — when THIS record was written
	DedicatedHost  bool   `json:"dedicated_host"`  // operator declared the host dedicated (no mixed workloads)
	ApprovalSource string `json:"approval_source"` // "SSC-DEC-2026-12-10" (operator decision) or "installer"
	// ApprovalEffectiveAt is the EFFECTIVE date of the source approval for
	// operator-decided acceptance (2026-12-10 for VPS-0/VPS-1). It is NOT the
	// record write time and is never fabricated: AcceptedAt carries the
	// honest record-creation time. 0 for installer-source acceptance.
	ApprovalEffectiveAt int64 `json:"approval_effective_at,omitempty"`
}

// Store loads and persists consent records under one state dir.
type Store struct {
	dir string
	mu  sync.Mutex
}

func NewStore(stateDir string) *Store { return &Store{dir: stateDir} }

func (s *Store) path() string { return filepath.Join(s.dir, "consent.json") }

func (s *Store) write(rec Record) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("consent: state dir: %w", err)
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("consent: write: %w", err)
	}
	if err := os.Rename(tmp, s.path()); err != nil {
		return fmt.Errorf("consent: rename: %w", err)
	}
	return nil
}

// Accept writes an explicit installer-source acceptance record for the
// current ToS version. version must be non-empty; nodeID must be the
// canonical "n-…" identity; networkID must be the canonical "net-…" id.
// Existing records are never silently downgraded: overwriting a different
// existing version happens only through this explicit operator action (that
// is the whole point of re-accept).
func (s *Store) Accept(version, nodeID, networkID string, now time.Time) error {
	if version == "" {
		return fmt.Errorf("consent: version required")
	}
	if nodeID == "" {
		return fmt.Errorf("consent: node id required")
	}
	if networkID == "" {
		return fmt.Errorf("consent: network id required (consent is fleet-bound; run with --network-id)")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(Record{
		Version:             version,
		NodeID:              nodeID,
		NetworkID:           networkID,
		AcceptedAt:          now.Unix(),
		DedicatedHost:       true,
		ApprovalSource:      ApprovalSourceInstaller,
		ApprovalEffectiveAt: 0,
	})
}

// AcceptOperatorApproved persists the OPERATOR-DECIDED tos-2026-12-10
// acceptance for an EXISTING project host (VPS-0/VPS-1) against its
// existing durable NodeID and the single canonical NetworkID, WITHOUT any
// interactive prompt. The provenance is recorded honestly:
//   - source: the operator decision id (e.g. "SSC-DEC-2026-12-10");
//   - effectiveAt: the approval's effective date (2026-12-10) — the decision
//     date, NOT the write time;
//   - now: when this migration record was actually written (AcceptedAt).
//
// Idempotent: re-running with the same identity/network/version is a no-op
// (returns nil). A mismatched existing record (different NodeID/NetworkID or
// different version) is REJECTED — the operator must never silently
// re-target consent.
func (s *Store) AcceptOperatorApproved(version, nodeID, networkID, source string, effectiveAt, now time.Time) error {
	if version == "" || nodeID == "" || networkID == "" || source == "" {
		return fmt.Errorf("consent: version, node id, network id and approval source required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, err := s.Load(); err != nil {
		return err
	} else if cur != nil && cur.Version == version && cur.NodeID == nodeID && cur.NetworkID == networkID {
		return nil // idempotent migration
	} else if cur != nil && cur.NodeID != nodeID {
		return fmt.Errorf("consent: existing record is bound to %s; refusing to re-target to %s", cur.NodeID, nodeID)
	} else if cur != nil && cur.NetworkID != networkID && cur.NetworkID != "" {
		// A legacy pre-P0 record (tos-2026-11-29 era) carries NO network
		// binding; the operator-approved migration is exactly the designed
		// way to upgrade such a record to the fleet-bound form while the
		// NodeID binding (checked above) is preserved. Only a record bound
		// to a DIFFERENT non-empty network is a re-target and is refused.
		return fmt.Errorf("consent: existing record is bound to network %s; refusing to re-target to %s", cur.NetworkID, networkID)
	}
	return s.write(Record{
		Version:             version,
		NodeID:              nodeID,
		NetworkID:           networkID,
		AcceptedAt:          now.Unix(),
		DedicatedHost:       true,
		ApprovalSource:      source,
		ApprovalEffectiveAt: effectiveAt.Unix(),
	})
}

// Load returns the durable record, or (nil, nil) when no consent exists.
// A corrupt or unreadable record is a hard error (fail closed — enrollment
// refuses rather than guessing).
func (s *Store) Load() (*Record, error) {
	b, err := os.ReadFile(s.path())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("consent: read: %w", err)
	}
	var rec Record
	if err := json.Unmarshal(b, &rec); err != nil {
		return nil, fmt.Errorf("consent: corrupt %s: %w", s.path(), err)
	}
	return &rec, nil
}

// Check verifies the durable record against the CURRENT ToS version and the
// given canonical node identity. The controller passes the networkID it is
// authoritative over; nodes pass the network learned from the verified
// signed discovery/consent bootstrap. nil record, version mismatch,
// node-id mismatch, network-id mismatch or a missing dedicated-host
// declaration all fail closed with a descriptive error. An empty networkID
// argument is accepted ONLY for the pure control-plane test fixtures that
// predate fleet-bound consent; production wiring always passes the real id.
func (s *Store) Check(nodeID, networkID string) error {
	rec, err := s.Load()
	if err != nil {
		return err
	}
	if rec == nil {
		return fmt.Errorf("consent: no explicit ToS acceptance on record (run the installer consent step or `--accept-terms --network-id <net-...>`)")
	}
	if rec.Version != swarm.ToSVersion {
		return fmt.Errorf("consent: stale version %q (current ToS %q) — explicit re-acceptance required (the old record alone never authorizes the privileged executor)", rec.Version, swarm.ToSVersion)
	}
	if nodeID != "" && rec.NodeID != nodeID {
		return fmt.Errorf("consent: record bound to %s, this node is %s", rec.NodeID, nodeID)
	}
	if networkID != "" && rec.NetworkID != networkID {
		return fmt.Errorf("consent: record bound to network %s, this network is %s", rec.NetworkID, networkID)
	}
	if !rec.DedicatedHost {
		return fmt.Errorf("consent: dedicated-host declaration missing")
	}
	if rec.ApprovalSource == "" {
		return fmt.Errorf("consent: acceptance provenance missing (approval_source)")
	}
	return nil
}
