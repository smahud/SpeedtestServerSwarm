package admintask

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testKeys(t *testing.T) (adminPriv ed25519.PrivateKey, nodePriv ed25519.PrivateKey) {
	t.Helper()
	_, ap, _ := ed25519.GenerateKey(rand.Reader)
	_, np, _ := ed25519.GenerateKey(rand.Reader)
	return ap, np
}

func nodeEncPubHex(t *testing.T, nodePriv ed25519.PrivateKey) string {
	t.Helper()
	x, err := X25519PrivFromSeed(nodePriv.Seed())
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(x.PublicKey().Bytes())
}

func buildSignedSealed(t *testing.T, adminPriv ed25519.PrivateKey, targetEncPub string, mutate func(*Task)) (*Sealed, *Task) {
	t.Helper()
	adminPub, _ := adminPriv.Public().(ed25519.PublicKey)
	task, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", []string{"/bin/true"}, "", 30, "test", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate(task)
	}
	inner, err := SignTask(adminPriv, task)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := Seal(inner, targetEncPub, task.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	return sealed, task
}

func openVerify(t *testing.T, sealed *Sealed, nodePriv ed25519.PrivateKey, adminPub ed25519.PublicKey) (*Task, error) {
	t.Helper()
	x, err := X25519PrivFromSeed(nodePriv.Seed())
	if err != nil {
		t.Fatal(err)
	}
	inner, err := Open(sealed, x)
	if err != nil {
		return nil, err
	}
	vt, err := VerifyInner(inner, adminPub)
	if err != nil {
		return nil, err
	}
	return vt.Task, nil
}

func TestSealOpenRoundTrip(t *testing.T) {
	adminPriv, nodePriv := testKeys(t)
	sealed, task := buildSignedSealed(t, adminPriv, nodeEncPubHex(t, nodePriv), nil)
	got, err := openVerify(t, sealed, nodePriv, adminPriv.Public().(ed25519.PublicKey))
	if err != nil {
		t.Fatalf("roundtrip: %v", err)
	}
	if got.TaskID != task.TaskID || got.Seq != task.Seq || got.NetworkID != task.NetworkID ||
		got.TargetNode != task.TargetNode || got.PayloadSHA != task.PayloadSHA {
		t.Fatalf("task mismatch after roundtrip: %+v vs %+v", got, task)
	}
	if len(got.Argv) != 1 || got.Argv[0] != "/bin/true" {
		t.Fatalf("argv mismatch: %v", got.Argv)
	}
}

func TestOpenWrongKeyFails(t *testing.T) {
	adminPriv, nodePriv := testKeys(t)
	_, otherNode, _ := ed25519.GenerateKey(rand.Reader)
	sealed, _ := buildSignedSealed(t, adminPriv, nodeEncPubHex(t, nodePriv), nil)
	if _, err := openVerify(t, sealed, otherNode, adminPriv.Public().(ed25519.PublicKey)); err == nil {
		t.Fatal("envelope sealed to ANOTHER node's key must not open")
	}
}

func TestPeerIssuedSignatureRejected(t *testing.T) {
	_, nodePriv := testKeys(t)
	// "peer": a different key than the pinned administration signer — the
	// P0-C analogue of an ordinary node or Guest trying to issue a root task
	_, peerPriv, _ := ed25519.GenerateKey(rand.Reader)
	_, pinnedAdminPriv, _ := ed25519.GenerateKey(rand.Reader)
	sealed, _ := buildSignedSealed(t, peerPriv, nodeEncPubHex(t, nodePriv), nil)
	x, err := X25519PrivFromSeed(nodePriv.Seed())
	if err != nil {
		t.Fatal(err)
	}
	inner, err := Open(sealed, x)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyInner(inner, pinnedAdminPriv.Public().(ed25519.PublicKey)); err == nil {
		t.Fatal("peer/admin-foreign signature must be rejected by the pinned anchor")
	}
}

func TestAnonymousEnvelopeRejected(t *testing.T) {
	_, adminPriv, _ := ed25519.GenerateKey(rand.Reader)
	adminPub := adminPriv.Public().(ed25519.PublicKey)
	task, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", []string{"/bin/true"}, "", 30, "", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// anonymous: valid JSON but garbage signature bytes
	innerJSON, _ := SignTask(adminPriv, task)
	var body innerBody
	json.Unmarshal(innerJSON, &body)
	body.Sig = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="
	raw, _ := json.Marshal(body)
	if _, err := VerifyInner(raw, adminPub); err == nil {
		t.Fatal("anonymous/unsigned envelope must be rejected")
	}
}

func TestValidateNegatives(t *testing.T) {
	adminPriv, _ := testKeys(t)
	adminPub, _ := adminPriv.Public().(ed25519.PublicKey)
	nodePubHex := strings.Repeat("ab", 32)
	_ = nodePubHex
	mk := func(seqHigh int64, mut func(*Task)) error {
		task, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", []string{"/bin/true"}, "", 30, "", "", 1, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if mut != nil {
			mut(task)
		}
		return Validate(task, ValidateParams{
			NetworkID:  "net-test00000001",
			TargetNode: "n-target0000000001",
			AdminPub:   adminPub,
			SeqHigh:    seqHigh,
			Now:        time.Now().Unix(),
		})
	}
	cases := []struct {
		name string
		mut  func(*Task)
		want string
	}{
		{"wrong network", func(t *Task) { t.NetworkID = "net-other0000000" }, "network binding"},
		{"wrong target", func(t *Task) { t.TargetNode = "n-notme00000000001" }, "this node"},
		{"foreign issuer", func(t *Task) { t.Issuer = "a-0000000000000000" }, "pinned administration signer"},
		{"expired", func(t *Task) { t.ExpiresAt = time.Now().Add(-time.Hour).Unix(); t.IssuedAt = t.ExpiresAt - 600 }, "expired"},
		{"not yet valid", func(t *Task) { t.IssuedAt = time.Now().Add(2 * time.Hour).Unix(); t.ExpiresAt = t.IssuedAt + 600 }, "not yet valid"},
		{"ttl over cap", func(t *Task) { t.IssuedAt = time.Now().Unix(); t.ExpiresAt = t.IssuedAt + 7200 }, "validity window out of bounds"},
		{"tampered payload digest", func(t *Task) { t.PayloadSHA = strings.Repeat("00", 32) }, "digest mismatch"},
		{"empty payload", func(t *Task) { t.Argv = nil; t.Script = ""; t.PayloadSHA = "" }, "empty payload"},
		{"argv+script both", func(t *Task) { t.Script = "true" }, "mutually exclusive"},
		{"timeout over cap", func(t *Task) { t.TimeoutSec = MaxTimeout + 1 }, "timeout out of bounds"},
		{"bad kind", func(t *Task) { t.Kind = "shell" }, "unknown kind"},
		{"missing idem", func(t *Task) { t.IdemKey = "" }, "idempotency key required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := mk(0, tc.mut); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
	// replay: seq 1 against a durable high-water of 1 (covered separately
	// with a real SeqHigh below)
	if err := mk(1, nil); err == nil || !strings.Contains(err.Error(), "replay") {
		t.Fatalf("replayed sequence must be rejected, got %v", err)
	}
}

func TestValidateSeqHighWater(t *testing.T) {
	adminPriv, _ := testKeys(t)
	adminPub, _ := adminPriv.Public().(ed25519.PublicKey)
	task, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", []string{"/bin/true"}, "", 30, "", "", 7, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p := ValidateParams{NetworkID: "net-test00000001", TargetNode: "n-target0000000001", AdminPub: adminPub, SeqHigh: 7, Now: time.Now().Unix()}
	if err := Validate(task, p); err == nil {
		t.Fatal("seq == high-water is a replay and must be rejected")
	}
	p.SeqHigh = 6
	if err := Validate(task, p); err != nil {
		t.Fatalf("strictly newer seq must pass: %v", err)
	}
}

func TestScriptTaskDigest(t *testing.T) {
	adminPriv, _ := testKeys(t)
	adminPub, _ := adminPriv.Public().(ed25519.PublicKey)
	task, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", nil, "echo hello", 30, "", "", 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if task.Script == "" || task.Argv != nil {
		t.Fatal("script task shape")
	}
	task.Script = "echo tampered"
	if err := Validate(task, ValidateParams{NetworkID: "net-test00000001", TargetNode: "n-target0000000001", AdminPub: adminPub, Now: time.Now().Unix()}); err == nil {
		t.Fatal("tampered script must fail the digest")
	}
}

func TestRedaction(t *testing.T) {
	in := "token=abc123def456ghi789jkl012mno345\nAuthorization: Bearer eyJhbGciOiJIUzI1NiJ9.x\n-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\nplain line stays\n"
	out := Redact(in)
	if strings.Contains(out, "abc123def456ghi789jkl012mno345") {
		t.Fatal("token value must be redacted")
	}
	if strings.Contains(out, "eyJhbGciOiJIUzI1NiJ9") {
		t.Fatal("bearer value must be redacted")
	}
	if strings.Contains(out, "BEGIN PRIVATE KEY") {
		t.Fatal("PEM blocks must be redacted")
	}
	if !strings.Contains(out, "plain line stays") {
		t.Fatal("non-secret content must survive")
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatal("redaction marker missing")
	}
}

// TestSealedWireBounds proves oversized payloads cannot ride the channel.
func TestSealedWireBounds(t *testing.T) {
	adminPriv, _ := testKeys(t)
	adminPub, _ := adminPriv.Public().(ed25519.PublicKey)
	big := make([]byte, MaxArgvLen+1)
	for i := range big {
		big[i] = 'a'
	}
	if _, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", []string{"/bin/sh", string(big)}, "", 30, "", "", 1, time.Now()); err == nil {
		t.Fatal("oversized argv element must be rejected at build time")
	}
	if _, err := BuildTask(adminPub, "net-test00000001", "n-target0000000001", nil, strings.Repeat("x", MaxScriptLen+1), 30, "", "", 1, time.Now()); err == nil {
		t.Fatal("oversized script must be rejected at build time")
	}
}
