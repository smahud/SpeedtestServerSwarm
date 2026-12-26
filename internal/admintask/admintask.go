// Package admintask implements the P0-C privileged administration task
// envelope: the cryptographically signed, target-bound, expiry-bounded,
// replay-protected and SEALED unit of Controller→node root authority.
//
// Threat model and invariants (CONTRACT §0.2.2/§3/§5, SECURITY.md):
//
//   - Only the Master Controller administration signer (an Ed25519 key held
//     in ROOT-OWNED space on the controller host, never in the
//     daemon-writable state dir, never on nodes, never equal to the release
//     signer or a Cloudflare credential) may create a Task.
//   - A Task is bound to the single canonical NetworkID and to exactly ONE
//     target NodeID; a wrong-target task is rejected even with a valid
//     signature (fail closed).
//   - Validity is bounded (issued_at/expires_at, ±300s skew) and each task
//     carries a per-issuer MONOTONIC sequence plus a random nonce; the
//     executor keeps a durable sequence high-water and rejects replay,
//     regression and duplicates without re-execution.
//   - Confidentiality: the signed task is sealed to the target node's
//     X25519 public key (derived from its durable identity) using an
//     ephemeral X25519 ECDH + HKDF-SHA256 + AES-256-GCM construction. Even
//     over the plain-HTTP 8080 surface the task channel itself is
//     authenticated AND encrypted end to end — a demonstrably equivalent
//     authenticated encrypted channel that preserves the approved port
//     boundary without breaking the official Ookla protocol.
//   - The payload is either an explicit argv (no shell) or a script; a
//     payload digest is bound into the signed task (tamper = reject).
//
// The network daemon relays sealed envelopes to the root-owned executor;
// the executor independently re-derives and re-verifies EVERYTHING from the
// raw sealed bytes (it never trusts the daemon's parsing).
package admintask

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// SealedVersion identifies the envelope wire format.
const SealedVersion = "stsv1"

// KindExec is the only task kind (arbitrary root command/script authority).
const KindExec = "exec"

// Bounded defaults and hard caps.
const (
	DefaultTTL   = 15 * time.Minute // envelope validity window
	MaxTTL       = 60 * time.Minute // hard cap on expires_at - issued_at
	MaxTimeout   = 3600             // per-task execution timeout cap (seconds)
	MaxArgv      = 64               // argv elements
	MaxArgvLen   = 4096             // per argv element
	MaxScriptLen = 64 * 1024        // script payload
	MaxTaskBytes = 96 * 1024        // inner task JSON cap
	MaxWireBytes = 160 * 1024       // sealed envelope HTTP body cap
	Skew         = 300              // seconds of clock-skew tolerance
)

// Task is the signed administration task payload.
type Task struct {
	TaskID     string   `json:"task_id"`     // "t-" + 32 hex, random
	IdemKey    string   `json:"idem_key"`    // idempotency key (defaults to TaskID)
	NetworkID  string   `json:"network_id"`  // the single canonical NetworkID
	TargetNode string   `json:"target_node"` // exact NodeID of the executing host
	Issuer     string   `json:"issuer"`      // administration signer fingerprint ("a-" + 16 hex)
	IssuedAt   int64    `json:"issued_at"`   // unix seconds
	ExpiresAt  int64    `json:"expires_at"`  // unix seconds
	Seq        int64    `json:"seq"`         // per-issuer monotonic sequence
	Nonce      string   `json:"nonce"`       // 32 hex random
	Kind       string   `json:"kind"`        // "exec"
	Argv       []string `json:"argv,omitempty"`
	Script     string   `json:"script,omitempty"`
	PayloadSHA string   `json:"payload_sha256"` // sha256 hex over the payload (argv joined NUL or script bytes)
	TimeoutSec int      `json:"timeout_sec"`    // execution timeout (1..MaxTimeout)
	Note       string   `json:"note,omitempty"` // bounded operator-visible reason
}

// innerBody is what is signed then sealed: the EXACT canonical task bytes
// (base64) plus the signature over those exact bytes, so verification is
// byte-exact with no re-serialization ambiguity.
type innerBody struct {
	TaskB64 string `json:"task_b64"`
	Sig     string `json:"sig"` // base64 std of ed25519.Sign(adminPriv, taskBytes)
}

// Sealed is the wire form pushed to the node's POST /swarm/v1/admin/tasks.
// C encrypts the JSON of innerBody. TaskID rides in the clear as a routing
// and idempotency hint only (it is a random identifier, never a secret).
type Sealed struct {
	V      string `json:"v"`                 // SealedVersion
	E      string `json:"e"`                 // ephemeral X25519 public key, 64 hex
	N      string `json:"n"`                 // AES-GCM nonce, 24 hex
	C      string `json:"c"`                 // ciphertext (innerBody JSON), base64
	TaskID string `json:"task_id,omitempty"` // routing/idempotency hint
}

// randomHex returns n random bytes hex-encoded.
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("admintask: entropy source failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// NewID returns a fresh task id and nonce.
func NewID() (taskID, nonce string) {
	return "t-" + randomHex(16), randomHex(16)
}

// IssuerFingerprint returns the canonical administration signer fingerprint
// ("a-" + sha256(pub)[:16] hex), the identity carried in Task.Issuer.
func IssuerFingerprint(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return "a-" + hex.EncodeToString(h[:16])
}

// PayloadDigest computes the bound payload digest for argv or script.
func (t *Task) PayloadDigest() (string, error) {
	switch {
	case len(t.Argv) > 0:
		h := sha256.Sum256([]byte(strings.Join(t.Argv, "\x00")))
		return hex.EncodeToString(h[:]), nil
	case t.Script != "":
		h := sha256.Sum256([]byte(t.Script))
		return hex.EncodeToString(h[:]), nil
	}
	return "", errors.New("admintask: empty payload")
}

// MarshalTask returns the exact canonical bytes that are signed and carried
// in TaskB64.
func MarshalTask(t *Task) ([]byte, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxTaskBytes {
		return nil, fmt.Errorf("admintask: task too large (%d > %d)", len(b), MaxTaskBytes)
	}
	return b, nil
}

// SignTask signs the exact canonical task bytes with the administration
// signer and returns the innerBody JSON (still unsealed).
func SignTask(adminPriv ed25519.PrivateKey, t *Task) ([]byte, error) {
	taskBytes, err := MarshalTask(t)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(adminPriv, taskBytes)
	body, err := json.Marshal(innerBody{
		TaskB64: base64.StdEncoding.EncodeToString(taskBytes),
		Sig:     base64.StdEncoding.EncodeToString(sig),
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}

// hkdfSHA256 implements HKDF (RFC 5869) with SHA-256 (extract + expand).
func hkdfSHA256(ikm, salt, info []byte, n int) ([]byte, error) {
	ex := hmac.New(sha256.New, ikm)
	ex.Write(salt)
	prk := ex.Sum(nil)
	out := make([]byte, 0, n+32)
	prev := []byte{}
	for i := byte(1); len(out) < n; i++ {
		exp := hmac.New(sha256.New, prk)
		exp.Write(prev)
		exp.Write(info)
		exp.Write([]byte{i})
		prev = exp.Sum(nil)
		out = append(out, prev...)
	}
	return out[:n], nil
}

var sealInfoPrefix = []byte("speedtestserver-admin-task-v1")

// Seal encrypts the signed inner body to the target node's X25519 public
// key (64 hex, Member.EncPub) using an ephemeral X25519 ECDH +
// HKDF-SHA256(salt=ephemeral_pub||target_pub, info="speedtestserver-admin-task-v1")
// + AES-256-GCM (AAD = the clear task id). Returns the Sealed wire form.
func Seal(inner []byte, targetEncPubHex, taskID string) (*Sealed, error) {
	if len(inner) > MaxTaskBytes {
		return nil, errors.New("admintask: inner body too large")
	}
	rawPub, err := hex.DecodeString(strings.TrimSpace(targetEncPubHex))
	if err != nil || len(rawPub) != 32 {
		return nil, errors.New("admintask: bad target X25519 public key (64 hex required, Member.EncPub)")
	}
	targetPub, err := ecdh.X25519().NewPublicKey(rawPub)
	if err != nil {
		return nil, err
	}
	ephPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	shared, err := ephPriv.ECDH(targetPub)
	if err != nil {
		return nil, err
	}
	ephPub := ephPriv.PublicKey().Bytes()
	key, err := hkdfSHA256(shared, append(append([]byte(nil), ephPub...), rawPub...), sealInfoPrefix, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceB := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonceB); err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonceB, inner, []byte(taskID))
	s := &Sealed{
		V:      SealedVersion,
		E:      hex.EncodeToString(ephPub),
		N:      hex.EncodeToString(nonceB),
		C:      base64.StdEncoding.EncodeToString(ct),
		TaskID: taskID,
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxWireBytes {
		return nil, fmt.Errorf("admintask: sealed envelope too large (%d > %d)", len(b), MaxWireBytes)
	}
	return s, nil
}

// Open decrypts a Sealed envelope with the node identity's X25519 private
// key and returns the raw signed inner body. It performs NO signature or
// policy verification — the executor does that separately so validation
// cannot be bypassed by a decryption shortcut.
func Open(sealed *Sealed, nodePriv *ecdh.PrivateKey) ([]byte, error) {
	if sealed == nil || sealed.V != SealedVersion {
		return nil, fmt.Errorf("admintask: unsupported envelope version %q", orEmpty(sealed))
	}
	ephRaw, err := hex.DecodeString(sealed.E)
	if err != nil || len(ephRaw) != 32 {
		return nil, errors.New("admintask: bad ephemeral key")
	}
	ephPub, err := ecdh.X25519().NewPublicKey(ephRaw)
	if err != nil {
		return nil, err
	}
	shared, err := nodePriv.ECDH(ephPub)
	if err != nil {
		return nil, err
	}
	nonceB, err := hex.DecodeString(sealed.N)
	if err != nil {
		return nil, errors.New("admintask: bad nonce")
	}
	ct, err := base64.StdEncoding.DecodeString(sealed.C)
	if err != nil {
		return nil, errors.New("admintask: bad ciphertext")
	}
	salt := append(append([]byte(nil), ephRaw...), nodePriv.PublicKey().Bytes()...)
	key, err := hkdfSHA256(shared, salt, sealInfoPrefix, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonceB) != gcm.NonceSize() {
		return nil, errors.New("admintask: bad nonce size")
	}
	inner, err := gcm.Open(nil, nonceB, ct, []byte(sealed.TaskID))
	if err != nil {
		return nil, errors.New("admintask: seal open failed (wrong key or tampered envelope)")
	}
	if len(inner) > MaxTaskBytes {
		return nil, errors.New("admintask: inner body too large")
	}
	return inner, nil
}

func orEmpty(s *Sealed) string {
	if s == nil {
		return "<nil>"
	}
	return s.V
}

// VerifiedTask is a fully verified task plus its exact signed bytes.
type VerifiedTask struct {
	Task      *Task
	TaskBytes []byte // exact bytes covered by the signature
}

// VerifyInner parses a decrypted inner body and verifies the administration
// signature against the pinned admin public key. It returns the task and
// the exact bytes the signature covers. It performs NO policy validation
// (Validate does that) so callers cannot confuse "authentic" with
// "authorized".
func VerifyInner(inner []byte, adminPub ed25519.PublicKey) (*VerifiedTask, error) {
	if len(adminPub) != ed25519.PublicKeySize {
		return nil, errors.New("admintask: no administration anchor")
	}
	var body innerBody
	if err := json.Unmarshal(inner, &body); err != nil {
		return nil, fmt.Errorf("admintask: inner body parse: %w", err)
	}
	taskBytes, err := base64.StdEncoding.DecodeString(body.TaskB64)
	if err != nil || len(taskBytes) == 0 || len(taskBytes) > MaxTaskBytes {
		return nil, errors.New("admintask: bad task bytes")
	}
	sig, err := base64.StdEncoding.DecodeString(body.Sig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, errors.New("admintask: bad signature encoding")
	}
	if !ed25519.Verify(adminPub, taskBytes, sig) {
		return nil, errors.New("admintask: administration signature INVALID")
	}
	var t Task
	if err := json.Unmarshal(taskBytes, &t); err != nil {
		return nil, fmt.Errorf("admintask: task parse: %w", err)
	}
	return &VerifiedTask{Task: &t, TaskBytes: taskBytes}, nil
}

// ValidateParams carries the durable local state the executor checks
// against (all fail-closed).
type ValidateParams struct {
	NetworkID  string            // the local canonical NetworkID (pinned)
	TargetNode string            // THIS host's NodeID
	AdminPub   ed25519.PublicKey // the pinned administration signer
	SeqHigh    int64             // durable per-issuer sequence high-water
	Now        int64             // unix seconds (executor clock)
}

// Validate enforces every authorization bound of a SIGNED task against the
// executor's local pinned state: issuer fingerprint == pinned admin key,
// network binding, target binding, validity window (±Skew), TTL cap,
// sequence monotonicity, payload digest, bounds. A task that fails ANY
// check is rejected before any execution consideration (fail closed).
func Validate(t *Task, p ValidateParams) error {
	if t == nil {
		return errors.New("admintask: no task")
	}
	if t.Kind != KindExec {
		return fmt.Errorf("admintask: unknown kind %q", t.Kind)
	}
	if len(p.AdminPub) != ed25519.PublicKeySize {
		return errors.New("admintask: administration anchor missing (fail closed)")
	}
	if want := IssuerFingerprint(p.AdminPub); t.Issuer != want {
		return fmt.Errorf("admintask: issuer %q is not the pinned administration signer", t.Issuer)
	}
	if p.NetworkID == "" || t.NetworkID != p.NetworkID {
		return fmt.Errorf("admintask: network binding failed (task=%q local=%q)", t.NetworkID, p.NetworkID)
	}
	if p.TargetNode == "" || t.TargetNode != p.TargetNode {
		return fmt.Errorf("admintask: targeted at %q, this node is %q", t.TargetNode, p.TargetNode)
	}
	if t.TaskID == "" || t.IdemKey == "" {
		return errors.New("admintask: task id / idempotency key required")
	}
	if len(t.TaskID) > 40 || len(t.IdemKey) > 128 || len(t.Note) > 512 {
		return errors.New("admintask: field length bound exceeded")
	}
	// validity window (executor clock, ±Skew tolerance)
	if t.ExpiresAt <= 0 || t.IssuedAt-p.Now > Skew {
		return fmt.Errorf("admintask: not yet valid (issued_at %d vs now %d)", t.IssuedAt, p.Now)
	}
	if p.Now-t.ExpiresAt > Skew {
		return fmt.Errorf("admintask: expired (expires_at %d vs now %d)", t.ExpiresAt, p.Now)
	}
	if t.ExpiresAt < t.IssuedAt || t.ExpiresAt-t.IssuedAt > int64(MaxTTL.Seconds()) {
		return fmt.Errorf("admintask: validity window out of bounds (%d..%d)", t.IssuedAt, t.ExpiresAt)
	}
	// replay / ordering: strictly monotonic per-issuer sequence
	if t.Seq <= 0 {
		return errors.New("admintask: sequence must be positive")
	}
	if t.Seq <= p.SeqHigh {
		return fmt.Errorf("admintask: sequence %d is not newer than the durable high-water %d (replay rejected)", t.Seq, p.SeqHigh)
	}
	if n, err := hex.DecodeString(t.Nonce); err != nil || len(n) < 16 {
		return errors.New("admintask: bad nonce")
	}
	// payload bounds + digest
	if t.TimeoutSec <= 0 || t.TimeoutSec > MaxTimeout {
		return fmt.Errorf("admintask: timeout out of bounds (%d)", t.TimeoutSec)
	}
	switch {
	case len(t.Argv) > 0:
		if t.Script != "" {
			return errors.New("admintask: argv and script are mutually exclusive")
		}
		if len(t.Argv) > MaxArgv {
			return fmt.Errorf("admintask: argv too long (%d > %d)", len(t.Argv), MaxArgv)
		}
		for _, a := range t.Argv {
			if len(a) == 0 || len(a) > MaxArgvLen {
				return errors.New("admintask: argv element empty or oversized")
			}
			if strings.Contains(a, "\x00") {
				return errors.New("admintask: NUL in argv element")
			}
		}
	case t.Script != "":
		if len(t.Script) > MaxScriptLen {
			return fmt.Errorf("admintask: script too long (%d > %d)", len(t.Script), MaxScriptLen)
		}
	default:
		return errors.New("admintask: empty payload (argv or script required)")
	}
	digest, err := t.PayloadDigest()
	if err != nil || digest != t.PayloadSHA {
		return errors.New("admintask: payload digest mismatch (tampered payload)")
	}
	return nil
}

// BuildTask constructs a Task with fresh id/nonce, the given fields, the
// issuer fingerprint of adminPub and the default TTL. The caller supplies
// the monotonic sequence (from its durable counter).
func BuildTask(adminPub ed25519.PublicKey, networkID, targetNode string, argv []string, script string, timeout int, note, idemKey string, seq int64, now time.Time) (*Task, error) {
	if seq <= 0 {
		return nil, errors.New("admintask: sequence must be positive")
	}
	if networkID == "" || targetNode == "" {
		return nil, errors.New("admintask: network and target required")
	}
	taskID, nonce := NewID()
	if idemKey == "" {
		idemKey = taskID
	}
	t := &Task{
		TaskID:     taskID,
		IdemKey:    idemKey,
		NetworkID:  networkID,
		TargetNode: targetNode,
		Issuer:     IssuerFingerprint(adminPub),
		IssuedAt:   now.Unix(),
		ExpiresAt:  now.Add(DefaultTTL).Unix(),
		Seq:        seq,
		Nonce:      nonce,
		Kind:       KindExec,
		Argv:       argv,
		Script:     script,
		TimeoutSec: timeout,
		Note:       note,
	}
	if t.TimeoutSec <= 0 {
		t.TimeoutSec = 120
	}
	if t.TimeoutSec > MaxTimeout {
		t.TimeoutSec = MaxTimeout
	}
	d, err := t.PayloadDigest()
	if err != nil {
		return nil, err
	}
	t.PayloadSHA = d
	// self-check everything except the sequence (the caller's counter owns it)
	if err := Validate(t, ValidateParams{NetworkID: networkID, TargetNode: targetNode, AdminPub: adminPub, SeqHigh: 0, Now: now.Unix()}); err != nil {
		return nil, fmt.Errorf("admintask: built task failed self-check: %w", err)
	}
	return t, nil
}

// X25519PrivFromSeed derives the X25519 private key corresponding to an
// ed25519 seed (standard libsodium-style conversion) for callers that hold
// raw identity material (the executor reads identity.json directly).
func X25519PrivFromSeed(seed []byte) (*ecdh.PrivateKey, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("admintask: bad ed25519 seed size %d", len(seed))
	}
	h := sha512.Sum512(seed)
	scalar := append([]byte(nil), h[:32]...)
	scalar[0] &= 248
	scalar[31] &= 127
	scalar[31] |= 64
	return ecdh.X25519().NewPrivateKey(scalar)
}

var (
	secretAssignmentRe = regexp.MustCompile(`(?i)^([^:=]*\b(token|secret|password|passwd|bearer|authorization|api[_-]?key|private[_-]?key|credential)[^:=]*[:=]\s*).+$`)
	blobRe             = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)
	pemLineRe          = regexp.MustCompile(`-----(BEGIN|END)[^-]*-----`)
)

// Redact removes secret-shaped substrings from task output before it is
// persisted or returned: PEM blocks, key/token/secret/password
// assignments and long hex/base64 blobs. Redaction applies to executor
// output and audit records; raw output is never persisted anywhere.
func Redact(s string) string {
	lines := strings.SplitN(s, "\n", 200+1)
	for i, ln := range lines {
		if pemLineRe.MatchString(ln) {
			lines[i] = "[REDACTED: pem block]"
			continue
		}
		if m := secretAssignmentRe.FindStringSubmatch(ln); m != nil {
			lines[i] = m[1] + "[REDACTED]"
			continue
		}
		lines[i] = blobRe.ReplaceAllString(lines[i], "[REDACTED]")
	}
	out := strings.Join(lines, "\n")
	if len(out) > 64*1024 {
		out = out[:64*1024] + "\n[REDACTED: output truncated]"
	}
	return out
}

// ---------------------------------------------------------------------------
// V50-S1: SIGNED STATUS QUERIES (V49-Q2 item 1).
//
// The node's public GET /swarm/v1/admin/tasks/{id} relay previously served
// task state, redacted root-command output, exit codes and failure reasons
// to ANY unauthenticated caller on the mandatory-open 8080 surface (and the
// 404-vs-200 distinction was a task-id enumeration oracle). Status reads
// now require a controller-signed StatusQuery: the executor verifies the
// administration signature against its ROOT-OWNED pinned anchor, the
// network/target/task binding, a short validity window and a nonce replay
// cache before answering. The CONTROLLER-role executor mints these queries
// with the same root-held administration signer used for tasks; node-role
// executors can only VERIFY them (a node can never mint read authority).
// ---------------------------------------------------------------------------

// KindStatus is the status-query kind marker.
const KindStatus = "status"

// Status-query validity bounds: a read is a bounded, short-lived
// authorization — tighter than the task TTL on purpose.
const (
	DefaultStatusTTL = 90 * time.Second // minted validity window
	MaxStatusTTL     = 5 * time.Minute  // hard cap on expires_at - issued_at
	MaxStatusBytes   = 8 * 1024         // signed query JSON cap
)

// StatusQuery is the signed read authorization for ONE task's status on
// ONE node. It binds NetworkID + TargetNode + TaskID into the signed body
// so a captured query for one task/node cannot be replayed against
// another (the executor additionally binds the request's task id).
type StatusQuery struct {
	QueryID    string `json:"query_id"`    // "q-" + 32 hex, random
	NetworkID  string `json:"network_id"`  // the single canonical NetworkID
	TargetNode string `json:"target_node"` // exact NodeID of the answering host
	TaskID     string `json:"task_id"`     // the task being asked about
	Issuer     string `json:"issuer"`      // administration signer fingerprint
	IssuedAt   int64  `json:"issued_at"`   // unix seconds
	ExpiresAt  int64  `json:"expires_at"`  // unix seconds
	Nonce      string `json:"nonce"`       // 32 hex random (replay cache key)
	Kind       string `json:"kind"`        // "status"
}

// statusBody is the wire form of a signed query (same shape discipline as
// innerBody: exact bytes + signature, no re-serialization ambiguity).
type statusBody struct {
	QueryB64 string `json:"query_b64"`
	Sig      string `json:"sig"` // base64 std of ed25519.Sign(adminPriv, queryBytes)
}

// NewStatusQueryID returns a fresh query id and nonce.
func NewStatusQueryID() (queryID, nonce string) {
	return "q-" + randomHex(16), randomHex(16)
}

// BuildStatusQuery constructs a StatusQuery with fresh id/nonce and the
// default TTL. The caller signs it with the administration signer.
func BuildStatusQuery(adminPub ed25519.PublicKey, networkID, targetNode, taskID string, now time.Time) (*StatusQuery, error) {
	if networkID == "" || targetNode == "" || taskID == "" {
		return nil, errors.New("admintask: status query requires network, target and task id")
	}
	qid, nonce := NewStatusQueryID()
	return &StatusQuery{
		QueryID:    qid,
		NetworkID:  networkID,
		TargetNode: targetNode,
		TaskID:     taskID,
		Issuer:     IssuerFingerprint(adminPub),
		IssuedAt:   now.Unix(),
		ExpiresAt:  now.Add(DefaultStatusTTL).Unix(),
		Nonce:      nonce,
		Kind:       KindStatus,
	}, nil
}

// SignStatusQuery signs the exact canonical query bytes and returns the
// statusBody wire JSON.
func SignStatusQuery(adminPriv ed25519.PrivateKey, q *StatusQuery) ([]byte, error) {
	if q == nil || q.Kind != KindStatus {
		return nil, errors.New("admintask: not a status query")
	}
	qBytes, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	if len(qBytes) > MaxStatusBytes {
		return nil, fmt.Errorf("admintask: status query too large (%d > %d)", len(qBytes), MaxStatusBytes)
	}
	sig := ed25519.Sign(adminPriv, qBytes)
	return json.Marshal(statusBody{
		QueryB64: base64.StdEncoding.EncodeToString(qBytes),
		Sig:      base64.StdEncoding.EncodeToString(sig),
	})
}

// VerifiedStatusQuery is a signature-verified query plus its exact bytes.
type VerifiedStatusQuery struct {
	Query      *StatusQuery
	QueryBytes []byte
}

// ParseStatusQuery verifies a statusBody against the pinned administration
// key and returns the query. It performs NO policy validation (binding and
// window checks live in ValidateStatusQuery).
func ParseStatusQuery(body []byte, adminPub ed25519.PublicKey) (*VerifiedStatusQuery, error) {
	if len(body) == 0 || len(body) > MaxStatusBytes {
		return nil, errors.New("admintask: status query body empty or oversized")
	}
	if len(adminPub) != ed25519.PublicKeySize {
		return nil, errors.New("admintask: no administration anchor")
	}
	var sb statusBody
	if err := json.Unmarshal(body, &sb); err != nil {
		return nil, fmt.Errorf("admintask: status body parse: %w", err)
	}
	qBytes, err := base64.StdEncoding.DecodeString(sb.QueryB64)
	if err != nil || len(qBytes) == 0 || len(qBytes) > MaxStatusBytes {
		return nil, errors.New("admintask: bad query bytes")
	}
	sig, err := base64.StdEncoding.DecodeString(sb.Sig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, errors.New("admintask: bad signature encoding")
	}
	if !ed25519.Verify(adminPub, qBytes, sig) {
		return nil, errors.New("admintask: status query signature INVALID")
	}
	var q StatusQuery
	if err := json.Unmarshal(qBytes, &q); err != nil {
		return nil, fmt.Errorf("admintask: status query parse: %w", err)
	}
	return &VerifiedStatusQuery{Query: &q, QueryBytes: qBytes}, nil
}

// StatusQueryValidateParams is the pinned state the executor checks a
// status query against (all fail-closed).
type StatusQueryValidateParams struct {
	NetworkID  string // local canonical NetworkID
	TargetNode string // THIS host's NodeID
	TaskID     string // the task id the caller asked about
	AdminPub   ed25519.PublicKey
	Now        int64 // unix seconds
}

// ValidateStatusQuery enforces every authorization bound of a SIGNED
// status query: kind, issuer == pinned admin signer, network/target/task
// binding and the short validity window. Nonce replay is enforced by the
// executor's cache (dedupe on first acceptance).
func ValidateStatusQuery(q *StatusQuery, p StatusQueryValidateParams) error {
	if q == nil {
		return errors.New("admintask: no status query")
	}
	if q.Kind != KindStatus {
		return fmt.Errorf("admintask: unknown query kind %q", q.Kind)
	}
	if len(p.AdminPub) != ed25519.PublicKeySize {
		return errors.New("admintask: administration anchor missing (fail closed)")
	}
	if want := IssuerFingerprint(p.AdminPub); q.Issuer != want {
		return fmt.Errorf("admintask: query issuer %q is not the pinned administration signer", q.Issuer)
	}
	if p.NetworkID == "" || q.NetworkID != p.NetworkID {
		return fmt.Errorf("admintask: status query network binding failed (query=%q local=%q)", q.NetworkID, p.NetworkID)
	}
	if p.TargetNode == "" || q.TargetNode != p.TargetNode {
		return fmt.Errorf("admintask: status query targeted at %q, this node is %q", q.TargetNode, p.TargetNode)
	}
	if p.TaskID != "" && q.TaskID != p.TaskID {
		return fmt.Errorf("admintask: status query asks about %q but the request names %q", q.TaskID, p.TaskID)
	}
	if q.QueryID == "" || len(q.QueryID) > 40 {
		return errors.New("admintask: bad query id")
	}
	if q.ExpiresAt <= 0 || q.IssuedAt-p.Now > Skew {
		return fmt.Errorf("admintask: status query not yet valid (issued_at %d vs now %d)", q.IssuedAt, p.Now)
	}
	if p.Now-q.ExpiresAt > Skew {
		return fmt.Errorf("admintask: status query expired (expires_at %d vs now %d)", q.ExpiresAt, p.Now)
	}
	if q.ExpiresAt < q.IssuedAt || q.ExpiresAt-q.IssuedAt > int64(MaxStatusTTL.Seconds()) {
		return fmt.Errorf("admintask: status query window out of bounds (%d..%d)", q.IssuedAt, q.ExpiresAt)
	}
	if n, err := hex.DecodeString(q.Nonce); err != nil || len(n) < 16 {
		return errors.New("admintask: bad status query nonce")
	}
	return nil
}
