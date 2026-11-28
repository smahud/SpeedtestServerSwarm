package swarm

import (
        "crypto/ed25519"
        "crypto/rand"
        "crypto/sha256"
        "encoding/hex"
        "encoding/json"
        "fmt"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "time"
)

// Identity is this node's cryptographic identity (ed25519). The NodeID is
// the full collision-resistant public-key fingerprint
// (sha256(pub)[:16], hex, "n-" prefix) — NOT the legacy truncated
// 8-byte prefix. Legacy IDs ("n-XXXXXXXXXXXXXXXX" from 8 bytes) remain
// parseable: IDFromKey maps any public key to its canonical modern ID,
// and enrollment rejects duplicate IDs with different keys.
type Identity struct {
        Priv   ed25519.PrivateKey
        Pub    ed25519.PublicKey
        nodeID NodeID
}

// IDFromKey derives the canonical NodeID from an ed25519 public key:
// "n-" + hex(sha256(pub)[:16]). Collision-resistant (128-bit fingerprint
// over the full key material).
func IDFromKey(pub ed25519.PublicKey) NodeID {
        h := sha256.Sum256(pub)
        return NodeID("n-" + hex.EncodeToString(h[:16]))
}

// NewIdentity generates a fresh ed25519 identity for a fresh install.
func NewIdentity() (*Identity, error) {
        pub, priv, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                return nil, err
        }
        return &Identity{Priv: priv, Pub: pub, nodeID: IDFromKey(pub)}, nil
}

func (i *Identity) NodeID() NodeID { return i.nodeID }

// Sign produces a Signed envelope over canonical JSON of v.
func (i *Identity) Sign(v any) (*Signed, error) {
        b, err := json.Marshal(v)
        if err != nil {
                return nil, err
        }
        sig := ed25519.Sign(i.Priv, b)
        return &Signed{Payload: b, KeyID: string(i.nodeID), Signature: sig}, nil
}

// identityFile is the durable on-disk form (JSON, 0600, service-user
// readable only). Persisted by the daemon at <state>/identity.json.
type identityFile struct {
        PrivHex string `json:"priv"` // hex ed25519 private seed+pub (128 hex chars)
}

// LoadIdentity restores the durable identity from stateDir/identity.json,
// or generates + persists a fresh one when absent. File must be 0600;
// a wrong mode or an unparsable key is a hard error (fail closed — never
// silently mint a second identity for an existing node).
func LoadIdentity(stateDir string) (*Identity, error) {
        path := filepath.Join(stateDir, "identity.json")
        if b, err := os.ReadFile(path); err == nil {
                var f identityFile
                if err := json.Unmarshal(b, &f); err != nil {
                        return nil, fmt.Errorf("identity: corrupt %s: %w", path, err)
                }
                raw, err := hex.DecodeString(strings.TrimSpace(f.PrivHex))
                if err != nil || len(raw) != ed25519.PrivateKeySize {
                        return nil, fmt.Errorf("identity: bad key material in %s", path)
                }
                priv := ed25519.PrivateKey(raw)
                if st, err := os.Stat(path); err == nil && st.Mode().Perm()&0o077 != 0 {
                        return nil, fmt.Errorf("identity: %s must be 0600 (got %v)", path, st.Mode().Perm())
                }
                return &Identity{Priv: priv, Pub: priv.Public().(ed25519.PublicKey), nodeID: IDFromKey(priv.Public().(ed25519.PublicKey))}, nil
        } else if !os.IsNotExist(err) {
                return nil, fmt.Errorf("identity: read %s: %w", path, err)
        }
        id, err := NewIdentity()
        if err != nil {
                return nil, err
        }
        if err := os.MkdirAll(stateDir, 0o700); err != nil {
                return nil, err
        }
        f := identityFile{PrivHex: hex.EncodeToString(id.Priv)}
        b, err := json.Marshal(f)
        if err != nil {
                return nil, err
        }
        tmp := path + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return nil, err
        }
        if err := os.Rename(tmp, path); err != nil { // atomic
                return nil, err
        }
        return id, nil
}

// signingKeyFile is the durable on-disk form of a controller-side signing
// key (controller signer / release signer). 0600, atomic write, generated
// once on first boot and reused forever after (F02: no nil signer in an
// active authority).
type signingKeyFile struct {
        PrivHex string `json:"priv"` // hex ed25519 private key (128 hex chars)
}

// LoadOrCreateSigningKey returns the persistent signing key at path,
// generating + persisting a fresh one when absent. This is how the online
// controller signer and the release signer come into existence: generated
// locally, never transmitted, mode-checked on every load (fail closed on
// a wrong mode or corrupt file — never silently mint a replacement).
func LoadOrCreateSigningKey(path string) (ed25519.PrivateKey, error) {
        if b, err := os.ReadFile(path); err == nil {
                var f signingKeyFile
                if err := json.Unmarshal(b, &f); err != nil {
                        return nil, fmt.Errorf("signing key: corrupt %s: %w", path, err)
                }
                raw, err := hex.DecodeString(strings.TrimSpace(f.PrivHex))
                if err != nil || len(raw) != ed25519.PrivateKeySize {
                        return nil, fmt.Errorf("signing key: bad key material in %s", path)
                }
                if st, err := os.Stat(path); err == nil && st.Mode().Perm()&0o077 != 0 {
                        return nil, fmt.Errorf("signing key: %s must be 0600 (got %v)", path, st.Mode().Perm())
                }
                return ed25519.PrivateKey(raw), nil
        } else if !os.IsNotExist(err) {
                return nil, fmt.Errorf("signing key: read %s: %w", path, err)
        }
        _, priv, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                return nil, err
        }
        if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
                return nil, fmt.Errorf("signing key: state dir: %w", err)
        }
        f := signingKeyFile{PrivHex: hex.EncodeToString(priv)}
        b, err := json.Marshal(f)
        if err != nil {
                return nil, err
        }
        tmp := path + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return nil, fmt.Errorf("signing key: write: %w", err)
        }
        if err := os.Rename(tmp, path); err != nil {
                return nil, fmt.Errorf("signing key: rename: %w", err)
        }
        return priv, nil
}

// ShortFingerprintHex returns the first 8 hex chars of the fingerprint of
// a public key — for operator-facing display (identities, network ids).
func ShortFingerprintHex(pub ed25519.PublicKey) string {
        s := string(IDFromKey(pub))
        if len(s) > 10 {
                return s[2:10]
        }
        return s
}

// Challenge is a one-time enrollment nonce bound to the requesting node.
// It is issued by the controller, must be signed together with the
// enrollment request fields, and is consumed exactly once.
type Challenge struct {
        Nonce    string
        NodeID   NodeID
        IssuedAt int64 // unix seconds
        ExpiresAt int64
}

// ChallengeStore issues and consumes challenges. A challenge is single-use
// (consumed atomically at enrollment), expiring (default window), and
// bound to the nodeID it was issued for.
type ChallengeStore struct {
        mu    sync.Map // nodeID string -> Challenge
        ttl   time.Duration
}

func NewChallengeStore(ttl time.Duration) *ChallengeStore {
        return &ChallengeStore{ttl: ttl}
}

// Issue creates a fresh challenge for nodeID.
func (c *ChallengeStore) Issue(nodeID NodeID, now int64) Challenge {
        b := make([]byte, 18)
        rand.Read(b)
        ch := Challenge{
                Nonce:     hex.EncodeToString(b),
                NodeID:    nodeID,
                IssuedAt:  now,
                ExpiresAt: now + int64(c.ttl.Seconds()),
        }
        c.mu.Store(string(nodeID), ch)
        return ch
}

// Consume removes and returns the live challenge for nodeID; a missing,
// expired, or already-consumed challenge returns ok=false. Consume is
// the ONLY way a challenge leaves the store — verify-then-consume in one
// step, no TOCTOU.
func (c *ChallengeStore) Consume(nodeID NodeID, now int64) (Challenge, bool) {
        v, ok := c.mu.LoadAndDelete(string(nodeID))
        if !ok {
                return Challenge{}, false
        }
        ch, ok := v.(Challenge)
        if !ok {
                return Challenge{}, false
        }
        if now > ch.ExpiresAt {
                return Challenge{}, false
        }
        return ch, true
}

var _ = time.Now
var _ = json.Marshal

// LeaveRequest is the signed leave announcement a node sends to the
// controller on unenrollment (best-effort; local stop always wins).
type LeaveRequest struct {
        NodeID string `json:"node_id"`
        At     int64  `json:"at"`
}
