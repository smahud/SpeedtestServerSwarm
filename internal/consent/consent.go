// Package consent implements durable, explicit ToS acceptance (V3 §3, F01).
//
// Acceptance is NEVER implicit: the daemon and the agent only treat a node
// as consenting when a consent record exists in the durable state dir,
// written by an explicit operator action (installer consent step or
// `speedtestserver --accept-terms`). Merely running the daemon, sudo, or
// default env fields do NOT constitute consent. The record binds:
//   - the exact ToS version accepted
//   - the canonical NodeID whose operator accepted
//   - the acceptance time
//
// Reinstalls preserve genuine consent; a material policy change ships a
// new version string, which makes old records stale until re-accepted.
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

// Record is the durable consent form (stateDir/consent.json, 0600).
type Record struct {
        Version        string `json:"version"`          // ToS version accepted (exact match required)
        NodeID         string `json:"node_id"`         // canonical NodeID of the accepting node
        AcceptedAt     int64  `json:"accepted_at"`     // unix seconds
        DedicatedHost  bool   `json:"dedicated_host"`   // operator declared the host dedicated (no mixed workloads)
        AdminAuthorized bool `json:"admin_authorized"`  // operator authorized controller-side typed administration
}

// Store loads and persists consent records under one state dir.
type Store struct {
        dir string
        mu  sync.Mutex
}

func NewStore(stateDir string) *Store { return &Store{dir: stateDir} }

func (s *Store) path() string { return filepath.Join(s.dir, "consent.json") }

// Accept writes an explicit acceptance record. version must be non-empty;
// nodeID must be the canonical "n-…" identity. Existing records are never
// silently downgraded: a different existing version is overwritten ONLY by
// this explicit operator action (that is the whole point of re-accept).
// Fails (returns error, changes nothing) when the state dir is unusable.
func (s *Store) Accept(version, nodeID string, dedicatedHost, adminAuthorized bool, now time.Time) error {
        if version == "" {
                return fmt.Errorf("consent: version required")
        }
        if nodeID == "" {
                return fmt.Errorf("consent: node id required")
        }
        if err := os.MkdirAll(s.dir, 0o700); err != nil {
                return fmt.Errorf("consent: state dir: %w", err)
        }
        rec := Record{
                Version:        version,
                NodeID:         nodeID,
                AcceptedAt:     now.Unix(),
                DedicatedHost:  dedicatedHost,
                AdminAuthorized: adminAuthorized,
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
// given canonical node identity. nil record, version mismatch, or node-id
// mismatch all fail closed with a descriptive error.
func (s *Store) Check(nodeID string) error {
        rec, err := s.Load()
        if err != nil {
                return err
        }
        if rec == nil {
                return fmt.Errorf("consent: no explicit ToS acceptance on record (run the installer consent step or `--accept-terms`)")
        }
        if rec.Version != swarm.ToSVersion {
                return fmt.Errorf("consent: stale version %q (current ToS %q) — re-acceptance required", rec.Version, swarm.ToSVersion)
        }
        if nodeID != "" && rec.NodeID != nodeID {
                return fmt.Errorf("consent: record bound to %s, this node is %s", rec.NodeID, nodeID)
        }
        if !rec.DedicatedHost {
                return fmt.Errorf("consent: dedicated-host declaration missing")
        }
        return nil
}
