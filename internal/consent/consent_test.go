package consent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestAcceptAndCheck(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	// no consent yet -> fail closed
	if err := s.Check("n-test"); err == nil {
		t.Fatal("missing consent passed")
	}
	if err := s.Accept(swarm.ToSVersion, "n-test", true, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Check("n-test"); err != nil {
		t.Fatalf("valid consent rejected: %v", err)
	}
	// wrong node binding -> fail closed
	if err := s.Check("n-other"); err == nil {
		t.Fatal("consent bound to another node passed")
	}
	// record is 0600
	st, err := os.Stat(filepath.Join(dir, "consent.json"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("consent.json perms %v too open", st.Mode().Perm())
	}
}

func TestStaleVersionFailsClosed(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := s.Accept("tos-1999-01-01", "n-x", true, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Check("n-x"); err == nil {
		t.Fatal("stale consent version accepted")
	}
}

func TestDedicatedHostDeclarationRequired(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := s.Accept(swarm.ToSVersion, "n-y", false, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Check("n-y"); err == nil {
		t.Fatal("consent without dedicated-host declaration accepted")
	}
}

func TestCorruptRecordFailsClosed(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	if err := os.WriteFile(filepath.Join(dir, "consent.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Check(""); err == nil {
		t.Fatal("corrupt consent accepted")
	}
}

func TestReacceptOverwrites(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	_ = s.Accept("tos-old", "n-z", true, false, time.Now())
	if err := s.Accept(swarm.ToSVersion, "n-z", true, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Check("n-z"); err != nil {
		t.Fatalf("re-acceptance not honored: %v", err)
	}
}
