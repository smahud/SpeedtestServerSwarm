// Package wgtunnel implements the native WireGuard coordination overlay for
// SpeedtestServerSwarm (operator master prompt V61, 2026-12-31).
//
// ARCHITECTURE (binding constraints honored):
//
//   - wireguard-go is embedded as a LIBRARY engine (device.NewDevice) with a
//     fully in-process tun.Device — no kernel TUN device, no wg-quick, no
//     external daemon, no routing-table or default-route mutation, no extra
//     listening port. The overlay is a pure userspace coordination network:
//     the ONLY kernel interaction is sending/receiving WireGuard datagrams on
//     the ALREADY-BOUND native UDP 8080 socket (shared-socket demultiplexer
//     in internal/native), which keeps the V55 single-port-8080 product
//     contract and the dedicated-host/zero-extra-port operator terms intact.
//
//   - Port sharing is by VALIDATED protocol classification, never guessing:
//     a WireGuard datagram is identified by its exact 4-byte header
//     (type 1..4 + three zero reserved bytes, RFC-locked wire format) plus
//     per-type length bounds. The native OoklaServer UDP lane is an ASCII
//     line protocol ("LOSS <timer> <seq> <uuid>[ <clientTimer>]") whose first
//     byte can never be 0x01..0x04 — the two protocols are provably
//     disjoint. Anything that still slips past the pattern is dropped by the
//     WireGuard engine itself (unknown receiver index / MAC failure), and
//     anything the classifier does NOT claim falls through to the native
//     handler byte-for-byte unchanged (one branch, zero copies added).
//
//   - Identity: every node gets a persistent Curve25519 WireGuard keypair
//     generated on first run, stored 0600 in the daemon state dir, never
//     logged, never transmitted (only the public half travels, inside the
//     controller-SIGNED membership snapshot — the existing authorization
//     channel). NodeID (ed25519 identity fingerprint) is independent of the
//     WireGuard key, so key rotation never changes node identity.
//
//   - Peers are authorized ONLY through the controller-signed snapshot
//     (additive Member fields wg_pub/wg_ip/...); an unverified source can
//     never introduce a peer. Revoked or vanished members are removed.
//
//   - Coordination traffic (gossip / heartbeat / sync — the same handlers,
//     the same request and signature formats as the public HTTPS surface)
//     is mirrored over the tunnel as soon as a tunnel session exists, with
//     honest fallback to the public path and a visible degraded status when
//     the tunnel is down. Measurement payload NEVER enters the overlay
//     (V55-04: coordination tunnels only; the functional relay definition
//     for measurement payload stays untouched).
//
//   - NAT traversal: direct P2P UDP first (advertised + controller-observed
//
//   - STUN-observed endpoint candidates, native WireGuard roaming), an
//     in-band STUN client for the node's own mapped endpoint, and an
//     encrypted-datagram relay fallback through any relay-capable member
//     (the controller by default). The relay forwards opaque WireGuard
//     datagrams inside a "WGR1" frame — it can never decrypt them.
package wgtunnel

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/smahud/SpeedtestServerSwarm/internal/durable"

	"golang.org/x/crypto/curve25519"
)

// wgKeyFile is the durable WireGuard identity (0600, atomic write), stored
// next to identity.json in the daemon state dir. The private key NEVER
// travels to the controller or any peer and is never logged.
const wgKeyFile = "wg_identity.json"

// KeyLen is the WireGuard Curve25519 key length (32 bytes).
const KeyLen = 32

// Keys is a WireGuard keypair (Curve25519, the exact key type WireGuard
// requires — deliberately NOT the node's ed25519/X25519 identity key: keys
// must never be reused across protocols).
type Keys struct {
	Priv [KeyLen]byte
	Pub  [KeyLen]byte
}

// PubBase64 returns the public half in the canonical WireGuard base64 form
// (safe to display, sign into snapshots, and log).
func (k Keys) PubBase64() string { return base64.StdEncoding.EncodeToString(k.Pub[:]) }

// PubHex returns the public half as lowercase hex (compact display/forms).
func (k Keys) PubHex() string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, 0, KeyLen*2)
	for _, b := range k.Pub {
		out = append(out, hexdigits[b>>4], hexdigits[b&0x0f])
	}
	return string(out)
}

// SamePub reports whether two key sets carry the same public key.
func (k Keys) SamePub(o Keys) bool { return subtle.ConstantTimeCompare(k.Pub[:], o.Pub[:]) == 1 }

// GenerateKeys creates a fresh Curve25519 keypair from crypto/rand.
func GenerateKeys() (Keys, error) {
	var k Keys
	if _, err := rand.Read(k.Priv[:]); err != nil {
		return Keys{}, fmt.Errorf("wgtunnel: key randomness: %w", err)
	}
	// WireGuard clamps the Curve25519 scalar itself (wireguard-go does this
	// internally too); leave the stored bytes pristine so the same file works
	// for any future engine version.
	pub, err := curve25519.X25519(k.Priv[:], curve25519.Basepoint)
	if err != nil {
		return Keys{}, fmt.Errorf("wgtunnel: key derive: %w", err)
	}
	copy(k.Pub[:], pub)
	return k, nil
}

// ParsePubBase64 decodes a canonical WireGuard public key (base64, 32 bytes).
func ParsePubBase64(s string) ([KeyLen]byte, error) {
	var out [KeyLen]byte
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(raw) != KeyLen {
		return out, fmt.Errorf("wgtunnel: bad wireguard public key (want 32-byte base64)")
	}
	copy(out[:], raw)
	return out, nil
}

// ---------------------------------------------------------------------------
// WGR3 relay-sign identity (V65 Workstream C): a per-node ED25519 keypair
// whose private half signs relay frames (replacing the WGR2 shared
// controller-issued HMAC keys — any member could forge another member's
// frames because every member held every key). Separate file, separate
// seed, same durable discipline as the WireGuard identity: generated
// locally on first run, 0600, atomic write, private half never logged or
// transmitted; the public half rides ONLY the controller-SIGNED member
// record. Key rotation never changes the NodeID.

// relaySignKeyFile is the durable WGR3 relay-sign identity.
const relaySignKeyFile = "wg_relayid.json"

// RelaySignKeys is the node's ed25519 relay-sign keypair.
type RelaySignKeys struct {
	Priv ed25519.PrivateKey
	Pub  ed25519.PublicKey
}

// relaySignKeyFileForm is the on-disk JSON form (0600, atomic).
type relaySignKeyFileForm struct {
	PrivB64 string `json:"priv"`
	PubB64  string `json:"pub"`
	Version int    `json:"v"`
}

// LoadOrCreateRelaySignKeys restores the durable relay-sign keypair from
// stateDir/wg_relayid.json or generates + persists a fresh one on first
// run. Fail-closed on a wrong file mode, corrupt JSON, or bad key material
// — a node NEVER silently mints a second identity over an existing one.
func LoadOrCreateRelaySignKeys(stateDir string) (RelaySignKeys, error) {
	path := filepath.Join(stateDir, relaySignKeyFile)
	if b, err := os.ReadFile(path); err == nil {
		var f relaySignKeyFileForm
		if err := json.Unmarshal(b, &f); err != nil {
			return RelaySignKeys{}, fmt.Errorf("wgtunnel: corrupt %s: %w", path, err)
		}
		priv, err := base64.StdEncoding.DecodeString(strings.TrimSpace(f.PrivB64))
		if err != nil || len(priv) != ed25519.PrivateKeySize {
			return RelaySignKeys{}, fmt.Errorf("wgtunnel: bad key material in %s", path)
		}
		if st, serr := os.Stat(path); serr == nil && st.Mode().Perm()&0o077 != 0 {
			return RelaySignKeys{}, fmt.Errorf("wgtunnel: %s must be 0600 (got %v)", path, st.Mode().Perm())
		}
		k := RelaySignKeys{Priv: ed25519.PrivateKey(priv)}
		// Re-derive the public half (never trust a stored copy for identity).
		k.Pub = k.Priv.Public().(ed25519.PublicKey)
		return k, nil
	} else if !os.IsNotExist(err) {
		return RelaySignKeys{}, fmt.Errorf("wgtunnel: read %s: %w", path, err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return RelaySignKeys{}, err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return RelaySignKeys{}, fmt.Errorf("wgtunnel: state dir: %w", err)
	}
	form := relaySignKeyFileForm{PrivB64: base64.StdEncoding.EncodeToString(priv), PubB64: base64.StdEncoding.EncodeToString(pub), Version: 1}
	b, err := json.Marshal(form)
	if err != nil {
		return RelaySignKeys{}, err
	}
	if err := durable.WriteFileAtomic(path, b, 0o600); err != nil {
		return RelaySignKeys{}, fmt.Errorf("wgtunnel: persist relay-sign key: %w", err)
	}
	return RelaySignKeys{Priv: priv, Pub: pub}, nil
}

// RelaySignPubBase64 returns the relay-sign public half (safe to publish
// into the controller-SIGNED member record and to log).
func (k RelaySignKeys) RelaySignPubBase64() string { return base64.StdEncoding.EncodeToString(k.Pub) }

// ParseRelaySignPubBase64 decodes a member's relay-sign public key
// (base64, 32 bytes).
func ParseRelaySignPubBase64(s string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("wgtunnel: bad relay-sign public key (want 32-byte base64)")
	}
	return ed25519.PublicKey(raw), nil
}

// wgKeyFileForm is the on-disk JSON form (private key base64 — 0600 file,
// service user only, atomic durable write).
type wgKeyFileForm struct {
	PrivB64 string `json:"priv"`
	PubB64  string `json:"pub"`
	Version int    `json:"v"`
}

// LoadOrCreateKeys restores the durable WireGuard keypair from
// stateDir/wg_identity.json or generates + persists a fresh one on first
// run. Fail-closed on a wrong file mode, corrupt JSON, or bad key material —
// a node NEVER silently mints a second WireGuard identity over an existing
// one (same discipline as swarm.LoadIdentity).
func LoadOrCreateKeys(stateDir string) (Keys, error) {
	path := filepath.Join(stateDir, wgKeyFile)
	if b, err := os.ReadFile(path); err == nil {
		var f wgKeyFileForm
		if err := json.Unmarshal(b, &f); err != nil {
			return Keys{}, fmt.Errorf("wgtunnel: corrupt %s: %w", path, err)
		}
		priv, err := base64.StdEncoding.DecodeString(strings.TrimSpace(f.PrivB64))
		if err != nil || len(priv) != KeyLen {
			return Keys{}, fmt.Errorf("wgtunnel: bad key material in %s", path)
		}
		if st, serr := os.Stat(path); serr == nil && st.Mode().Perm()&0o077 != 0 {
			return Keys{}, fmt.Errorf("wgtunnel: %s must be 0600 (got %v)", path, st.Mode().Perm())
		}
		var k Keys
		copy(k.Priv[:], priv)
		// Re-derive the public half (never trust a stored copy for identity).
		pub, err := curve25519.X25519(k.Priv[:], curve25519.Basepoint)
		if err != nil {
			return Keys{}, fmt.Errorf("wgtunnel: stored key unusable: %w", err)
		}
		copy(k.Pub[:], pub)
		return k, nil
	} else if !os.IsNotExist(err) {
		return Keys{}, fmt.Errorf("wgtunnel: read %s: %w", path, err)
	}
	k, err := GenerateKeys()
	if err != nil {
		return Keys{}, err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return Keys{}, fmt.Errorf("wgtunnel: state dir: %w", err)
	}
	form := wgKeyFileForm{PrivB64: base64.StdEncoding.EncodeToString(k.Priv[:]), PubB64: k.PubBase64(), Version: 1}
	b, err := json.Marshal(form)
	if err != nil {
		return Keys{}, err
	}
	if err := durable.WriteFileAtomic(path, b, 0o600); err != nil {
		return Keys{}, fmt.Errorf("wgtunnel: persist key: %w", err)
	}
	return k, nil
}

// KeyManager owns the durable WireGuard keypair and safe rotation.
type KeyManager struct {
	mu  sync.Mutex
	dir string
	k   Keys
}

// NewKeyManager loads (or creates) the durable keypair in dir.
func NewKeyManager(dir string) (*KeyManager, error) {
	k, err := LoadOrCreateKeys(dir)
	if err != nil {
		return nil, err
	}
	return &KeyManager{dir: dir, k: k}, nil
}

// Keys returns the current keypair.
func (m *KeyManager) Keys() Keys {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.k
}

// PubBase64 returns the current public key (display/snapshot-safe).
func (m *KeyManager) PubBase64() string { return m.Keys().PubBase64() }

// Rotate generates a NEW keypair, persists it durably, and returns old+new.
// The private key is overwritten only after the new file is durably on disk
// (atomic rename). NodeID is untouched — a rotated node keeps its identity;
// the controller adopts the new public key from the next signed enrollment
// binder / heartbeat and re-signs the snapshot for every peer.
func (m *KeyManager) Rotate() (old Keys, cur Keys, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old = m.k
	cur, err = GenerateKeys()
	if err != nil {
		return old, m.k, err
	}
	form := wgKeyFileForm{PrivB64: base64.StdEncoding.EncodeToString(cur.Priv[:]), PubB64: cur.PubBase64(), Version: 1}
	b, err := json.Marshal(form)
	if err != nil {
		return old, m.k, err
	}
	if err := durable.WriteFileAtomic(filepath.Join(m.dir, wgKeyFile), b, 0o600); err != nil {
		return old, m.k, fmt.Errorf("wgtunnel: rotate persist: %w", err)
	}
	m.k = cur
	return old, cur, nil
}
