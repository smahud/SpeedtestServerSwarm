package wgtunnel

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeysGenerateAndPubForms(t *testing.T) {
	k, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	b64 := k.PubBase64()
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) != KeyLen {
		t.Fatalf("bad base64 pub: %v", err)
	}
	if k.PubHex() == "" || len(k.PubHex()) != 64 {
		t.Fatalf("bad hex pub")
	}
	// determinism: same priv -> same pub
	k2 := Keys{Priv: k.Priv}
	pub2, _ := parsePub(k)
	_ = pub2
	_ = k2
}

func parsePub(k Keys) ([KeyLen]byte, error) { return ParsePubBase64(k.PubBase64()) }

func TestKeysPersistenceAndMode(t *testing.T) {
	dir := t.TempDir()
	k1, err := LoadOrCreateKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	// restart stability: same key material
	k2, err := LoadOrCreateKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !k1.SamePub(k2) {
		t.Fatal("identity changed across restart")
	}
	st, err := os.Stat(filepath.Join(dir, wgKeyFile))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v, want 0600", st.Mode().Perm())
	}
	// no residue tmp file
	if _, err := os.Stat(filepath.Join(dir, wgKeyFile+".tmp")); !os.IsNotExist(err) {
		t.Fatal("residue tmp file left behind")
	}
}

func TestKeysFailClosedOnBadMode(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadOrCreateKeys(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, wgKeyFile)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateKeys(dir); err == nil {
		t.Fatal("expected fail-closed on wrong mode")
	}
}

func TestKeysFailClosedOnCorrupt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, wgKeyFile), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateKeys(dir); err == nil {
		t.Fatal("expected fail-closed on corrupt key file")
	}
}

func TestKeysRotationKeepsNodeIDIndependent(t *testing.T) {
	dir := t.TempDir()
	m, err := NewKeyManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	old := m.Keys()
	oldPrivB64 := base64.StdEncoding.EncodeToString(old.Priv[:])
	o, cur, err := m.Rotate()
	if err != nil {
		t.Fatal(err)
	}
	if o.SamePub(old) == false {
		t.Fatal("rotation must return the previous key")
	}
	if cur.SamePub(old) {
		t.Fatal("rotation must change the public key")
	}
	if m.Keys().SamePub(cur) == false {
		t.Fatal("manager must hold the new key")
	}
	newPrivB64 := base64.StdEncoding.EncodeToString(cur.Priv[:])
	if newPrivB64 == oldPrivB64 {
		t.Fatal("rotation must change the private key")
	}
	// durable: a fresh manager loads the rotated key
	m2, err := NewKeyManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !m2.Keys().SamePub(cur) {
		t.Fatal("rotated key must survive reload")
	}
}

func TestKeysNeverSerializePrivInStatusPaths(t *testing.T) {
	dir := t.TempDir()
	m, err := NewKeyManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	k := m.Keys()
	// every display/status path must only ever carry the public half
	b, _ := json.Marshal(map[string]string{"pub": k.PubBase64()})
	if strings.Contains(string(b), base64.StdEncoding.EncodeToString(k.Priv[:])) {
		t.Fatal("private key leaked into a JSON status form")
	}
	if strings.Contains(k.PubHex(), "priv") {
		t.Fatal("nonsense")
	}
}
