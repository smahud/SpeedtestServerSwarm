package consent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func mustLoad(t *testing.T, dir string) *Record {
	t.Helper()
	rec, err := NewStore(dir).Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return rec
}

func TestAcceptAndCheck(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	now := time.Now()
	if err := s.Accept(swarm.ToSVersion, "n-abcd", "net-test0001", now); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := s.Check("n-abcd", "net-test0001"); err != nil {
		t.Fatalf("check: %v", err)
	}
	// wrong node
	if err := s.Check("n-other", "net-test0001"); err == nil {
		t.Fatal("wrong node must fail")
	}
	// wrong network (fleet binding, P0-A)
	if err := s.Check("n-abcd", "net-other000"); err == nil {
		t.Fatal("wrong network must fail")
	}
	// record content
	rec := mustLoad(t, dir)
	if rec.Version != swarm.ToSVersion || rec.NodeID != "n-abcd" || rec.NetworkID != "net-test0001" {
		t.Fatalf("bad record: %+v", rec)
	}
	if rec.ApprovalSource != ApprovalSourceInstaller {
		t.Fatalf("source = %q, want installer", rec.ApprovalSource)
	}
	if !rec.DedicatedHost {
		t.Fatal("dedicated-host declaration must be recorded")
	}
	if rec.ApprovalEffectiveAt != 0 {
		t.Fatal("installer-source acceptance has no approval_effective_at")
	}
}

func TestStaleVersionFailsClosed(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := s.Accept("tos-2026-11-29", "n-abcd", "net-test0001", time.Now()); err != nil {
		t.Fatalf("accept old: %v", err)
	}
	if err := s.Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("old consent must NEVER authorize the current policy/executor")
	}
}

func TestNoNetworkBindingFails(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	// direct write of a network-less record (the P0-A schema requires it)
	rec := Record{Version: swarm.ToSVersion, NodeID: "n-abcd", AcceptedAt: time.Now().Unix(), DedicatedHost: true, ApprovalSource: "installer"}
	b, _ := json.Marshal(rec)
	os.WriteFile(filepath.Join(dir, "consent.json"), b, 0o600)
	if err := s.Check("n-abcd", ""); err != nil {
		t.Fatalf("node-only check (empty network arg) must pass on a bound record: %v", err)
	}
	// but a Check WITH a network must fail against the missing binding
	if err := s.Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("missing network binding must fail when a network is asserted")
	}
}

func TestDedicatedHostDeclarationRequired(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	rec := Record{Version: swarm.ToSVersion, NodeID: "n-abcd", NetworkID: "net-test0001", AcceptedAt: time.Now().Unix(), ApprovalSource: "installer"}
	b, _ := json.Marshal(rec)
	os.WriteFile(filepath.Join(dir, "consent.json"), b, 0o600)
	if err := s.Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("missing dedicated-host declaration must fail closed")
	}
}

func TestProvenanceRequired(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	rec := Record{Version: swarm.ToSVersion, NodeID: "n-abcd", NetworkID: "net-test0001", AcceptedAt: time.Now().Unix(), DedicatedHost: true}
	b, _ := json.Marshal(rec)
	os.WriteFile(filepath.Join(dir, "consent.json"), b, 0o600)
	if err := s.Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("missing approval_source provenance must fail closed")
	}
}

func TestCorruptRecordFailsClosed(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "consent.json"), []byte("{not json"), 0o600)
	if err := NewStore(dir).Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("corrupt record must fail closed")
	}
}

func TestReacceptOverwrites(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := s.Accept("tos-2026-11-29", "n-abcd", "net-test0001", time.Now()); err != nil {
		t.Fatalf("accept old: %v", err)
	}
	if err := s.Accept(swarm.ToSVersion, "n-abcd", "net-test0001", time.Now()); err != nil {
		t.Fatalf("reaccept: %v", err)
	}
	if err := s.Check("n-abcd", "net-test0001"); err != nil {
		t.Fatalf("check after reaccept: %v", err)
	}
}

// TestOperatorApprovedMigration covers the P0-A existing-host path: the
// operator's 2026-12-10 decision is persisted WITHOUT a prompt, with honest
// provenance (source + effective date separate from the record write time),
// and is idempotent — while re-targeting to a different identity or network
// is refused.
func TestOperatorApprovedMigration(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	eff := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-vps0aaa", "net-cab5e1b2", "SSC-DEC-2026-12-10", eff, now); err != nil {
		t.Fatalf("operator migration: %v", err)
	}
	rec := mustLoad(t, dir)
	if rec.ApprovalSource != "SSC-DEC-2026-12-10" {
		t.Fatalf("source = %q", rec.ApprovalSource)
	}
	if rec.ApprovalEffectiveAt != eff.Unix() {
		t.Fatalf("effective = %d want %d (the DECISION date, never fabricated)", rec.ApprovalEffectiveAt, eff.Unix())
	}
	if rec.AcceptedAt != now.Unix() {
		t.Fatalf("accepted_at = %d (the honest record write time)", rec.AcceptedAt)
	}
	if rec.DedicatedHost != true {
		t.Fatal("dedicated-host is part of the operator-approved terms")
	}
	// idempotent repeat
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-vps0aaa", "net-cab5e1b2", "SSC-DEC-2026-12-10", eff, now.Add(time.Hour)); err != nil {
		t.Fatalf("idempotent migration: %v", err)
	}
	if err := s.Check("n-vps0aaa", "net-cab5e1b2"); err != nil {
		t.Fatalf("check: %v", err)
	}
	// re-target to a different node refused
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-vps1bbb", "net-cab5e1b2", "SSC-DEC-2026-12-10", eff, now); err == nil {
		t.Fatal("re-targeting consent to a different identity must be refused")
	}
	// re-target to a different network refused
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-vps0aaa", "net-other000", "SSC-DEC-2026-12-10", eff, now); err == nil {
		t.Fatal("re-targeting consent to a different network must be refused")
	}
}

// TestOldVersionAloneNeverMigrates proves the migration path is NOT a silent
// reinterpretation of the old tos-2026-11-29 record: only the explicit
// operator-approved write creates a current-version record.
func TestOldVersionAloneNeverMigrates(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := s.Accept("tos-2026-11-29", "n-abcd", "net-test0001", time.Now()); err != nil {
		t.Fatalf("accept old: %v", err)
	}
	if err := s.Check("n-abcd", "net-test0001"); err == nil {
		t.Fatal("the old record alone must never authorize the current policy")
	}
}

// TestOperatorApprovedMigratesLegacyUnboundRecord reproduces the LIVE VPS-0
// pre-P0 state (a tos-2026-11-29 record with NO network binding — the
// 2026-12-12 rollout hit exactly this and was refused). The operator-
// approved migration is the designed upgrade for such legacy records: the
// NodeID binding is preserved while the record becomes fleet-bound. A
// record bound to a DIFFERENT non-empty network must still be refused.
func TestOperatorApprovedMigratesLegacyUnboundRecord(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	now := time.Unix(1797021301, 0)
	eff := time.Unix(1796860800, 0)
	// legacy pre-P0 record: old version, same node, EMPTY network binding
	if err := s.write(Record{
		Version:       "tos-2026-11-29",
		NodeID:        "n-vps0live000000",
		NetworkID:     "",
		AcceptedAt:    now.Add(-24 * time.Hour).Unix(),
		DedicatedHost: true,
	}); err != nil {
		t.Fatalf("write legacy record: %v", err)
	}
	// the old record alone never authorizes
	if err := s.Check("n-vps0live000000", "net-cab5e1b2"); err == nil {
		t.Fatal("legacy record alone must not authorize the current policy")
	}
	// operator-approved migration upgrades the unbound legacy record
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-vps0live000000", "net-cab5e1b2", "SSC-DEC-2026-12-10", eff, now); err != nil {
		t.Fatalf("legacy empty-network record must be migratable by the operator decision: %v", err)
	}
	if err := s.Check("n-vps0live000000", "net-cab5e1b2"); err != nil {
		t.Fatalf("check after migration: %v", err)
	}
	rec, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if rec.Version != swarm.ToSVersion || rec.NetworkID != "net-cab5e1b2" || rec.NodeID != "n-vps0live000000" {
		t.Fatalf("migrated record = %+v", rec)
	}
	if rec.ApprovalSource != "SSC-DEC-2026-12-10" {
		t.Fatalf("provenance = %q", rec.ApprovalSource)
	}
}

// TestOperatorApprovedStillRefusesForeignNetworkRecord: after the
// empty-network allowance, a record bound to a genuinely DIFFERENT network
// is still a refused re-target (the allowance only covers the unbound
// legacy form).
func TestOperatorApprovedStillRefusesForeignNetworkRecord(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	now := time.Now()
	if err := s.Accept(swarm.ToSVersion, "n-xy0000000000", "net-aaaaaaaa", now); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := s.AcceptOperatorApproved(swarm.ToSVersion, "n-xy0000000000", "net-bbbbbbbb", "SSC-DEC-2026-12-10", now, now); err == nil {
		t.Fatal("re-targeting a differently-bound network must still be refused")
	}
}
