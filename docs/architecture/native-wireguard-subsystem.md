# Native WireGuard Coordination Subsystem (V62, 2026-12-31)

Status: **IMPLEMENTED + PASS_LAB** (see `report/2026-12-31-v61-native-wireguard-integration.md`
for the V61 ledger and `report/2026-12-31-v62-execution.md` for the V62
intelligent-relay + security-hardening closure; fleet PASS_REAL is a
release-vehicle item).

Operator mandate: master prompt "NATIVE WIREGUARD SUBSYSTEM INTEGRATION"
(2026-12-31). Binding prior decisions honored: V55-04 (WireGuard-inspired
COORDINATION tunnels permitted; measurement-payload relay stays forbidden),
V55 single-port-8080 lock, ARCHITECTURE_CONSTITUTION authority model,
CONTRACT §2/§3/§4.

## 1. What it is (and is not)

Every SpeedtestServerSwarm daemon embeds the official
[`wireguard-go`](https://github.com/WireGuard/wireguard-go) engine as a
LIBRARY and runs an encrypted coordination overlay over UDP 8080:

- **It IS** the internal swarm networking subsystem: membership gossip,
  heartbeat, sync and peer coordination prefer the encrypted tunnel when a
  live session exists; the same handlers, the same request bodies, the same
  ed25519 signatures as the public HTTPS surface — only the carrier changes.
- **It is NOT** a VPN: no kernel TUN device, no interface, no routing-table
  entry, no default-route change, no extra listening port, no external
  `wg`/`wg-quick`/daemon. The "tunnel IP" is a virtual in-process address.
- **It is NOT a measurement path**: measurement payload never enters the
  overlay (V55-04 / the functional relay definition are unchanged).

The userspace-only design is deliberate: it is safe on every host in the
fleet (VPS-2's LXC cannot create kernel tunnel devices — V54 evidence), it
cannot disturb the host network (structurally, not just by convention), and
it needs zero installer changes (the daemon self-initializes under its
state dir, which the installer already provisions and preserves).

## 2. Subsystem layout (`internal/wgtunnel`)

| File | Responsibility |
|---|---|
| `keys.go` | WireGuard Curve25519 keypair: generate on first run, persist 0600 atomic (`wg_identity.json`), safe rotation; never logged/transmitted |
| `classify.go` | VALIDATED protocol classifiers: WireGuard datagram (type 1..4 + 3 zero reserved bytes + per-type length), STUN (magic cookie + type), relay frame (`"WGR1"` magic) |
| `demux.go` | Shared-socket demultiplexer: the native plane's UDP read loop hands it every datagram; claimed → overlay, else → Ookla lane untouched |
| `bind.go` | `conn.Bind` implementation over the shared socket; endpoint objects encode relay routes so relay mode is sticky and symmetric |
| `virtualtun.go` | In-process `tun.Device` (the "interface" lives inside the daemon) |
| `router.go` | In-tunnel IPv4+UDP packetization/parsing; destination validation |
| `rpc.go` | The coordination RPC: same method/path/body as the public surface, chunked to the in-tunnel MTU, served by the daemon's EXISTING http mux |
| `peers.go` | Peer reconciliation from controller-signed members, endpoint candidate rotation, relay engagement, adaptive keepalive, IpcGet-based stats |
| `stun.go` | In-band STUN client (multi-provider rotation, updatable via `wg_stun.json`; the SAME socket so the mapping it learns is the one WireGuard uses) |
| `relay.go` | AUTHENTICATED encrypted-datagram relay (V62: EVERY eligible member): verifies "WGR2" frames (HMAC + freshness + nonce) before ANY cache update or forward; bounded caches, per-source + global rate budgets, loop prevention |
| `relayselect.go` | V62 intelligent relay selection: per-destination Path RTT = RTT(A,R) + RTT(R,B) scoring from measured EWMA + relay-advertised views, saturation/health eligibility, hysteresis, failover |
| `allocator.go` | Controller tunnel-IP allocator (durable `wg_alloc.json`, stable per member) |
| `wgtunnel.go` | Subsystem assembly, lifecycle, health loop, transport preference, status |

Integration surfaces (deliberately small):

- `internal/native`: `Config.WGDemux` hook (classifier branch in
  `ServeUDP`; attach/detach follow bind/suspend/resume/close).
- `internal/swarm`: additive `Member` fields (`wg_pub`, `wg_ip`,
  `wg_endpoint`, `wg_relay`); `AgentConfig.TunnelTransport` +
  `OnTunnelSnapshot`; transport preference with public-path fallback.
- `internal/control`: optional request fields + validation, allocator +
  relay-observation wiring (`SetWireguard`), snapshot endpoint publication,
  `GET /swarm/v1/admin/wireguard`.
- `cmd/speedtestserver/wireguard.go`: the ONLY daemon-side wiring
  (start, reconcile from signed records, status route).

## 3. UDP 8080 sharing — why it is safe

Classification happens BEFORE the Ookla handler, by validated protocol
structure (never payload inspection):

- WireGuard: byte0 ∈ {1,2,3,4}, bytes1-3 == 0x00, per-type length
  (148/92/64/≥32). The Ookla UDP lane is printable ASCII ("LOSS …"): byte0
  is never 0x01-0x04 and bytes1-3 are never NUL — **disjoint by
  construction**.
- STUN binding responses: type 0x0101/0x0111 (byte1 ≠ 0 → never WireGuard)
  + magic cookie.
- Relay frames: `"WGR1"` ASCII magic (byte0 0x57 → none of the above).
- A collision is still safe: wireguard-go itself rejects unknown receiver
  indices / MAC failures; the Ookla handler never sees a claimed datagram,
  and the native hot path gains exactly one nil-check + one header test
  (zero added copies; regression suite green).
- Socket ownership stays with the native plane (bind/suspend/resume/close
  unchanged); the overlay only borrows the socket for sends. In-tunnel MTU
  1420 keeps every overlay datagram ≤ 1452 bytes — inside the native
  2048-byte read buffer.
- While the F02 serving gate is closed, overlay inbound pauses WITH the
  measurement lane (gate semantics untouched); coordination continues on
  the public path.

## 4. Identity, keys, authorization

- Node identity (Ed25519, NodeID) and the WireGuard key are independent —
  rotation never changes identity; restarts never change keys
  (0600, mode-checked, fail-closed on corruption).
- The controller is the ONLY path to overlay authorization: a peer is
  configured from a controller-SIGNED member record carrying both `wg_pub`
  and `wg_ip`. Revoked/vanished members are removed on the next applied
  snapshot. Duplicate pubkeys/IPs are rejected; the peer bound is 256.
- V62 WG-SEC-01 CLOSED: `wg_pub`/`wg_stun_endpoint` ride enroll/heartbeat
  with a VERSIONED identity-key attestation (`wg_attest` over the "wg1"
  binder; heartbeat nonce = the skew-verified At, enroll nonce = the
  controller-issued challenge). The controller VERIFIES it before the
  fields enter the signed member record — substitution is dropped and
  COUNTED (`wg_attest_rejected` on the admin surface), legitimate rotation
  by the same identity is a fresh valid signature, and versions below
  `1.6.0-beta.10` keep the legacy unsigned contract (rolling upgrade —
  the version floor is enforced with a prerelease-aware comparator).
  The V61 "unsigned ride" paragraph is SUPERSEDED by this design.

## 5. Transport preference and honest degradation

`postJSON`/`postTo` prefer the tunnel ONLY when `TunnelReady(endpoint)` is
true — an INSTANT decision (fresh-handshake check), never a wait:
convergence budgets are untouched. Any tunnel error falls back to the
public HTTPS path in the same call. Status surfaces report per-peer
`connected` from real handshake timestamps (never process status), and the
daemon journal carries bounded overlay events.

## 6. NAT traversal and INTELLIGENT relay (V62 Part 8)

Priority order: (1) direct P2P UDP — advertised endpoint, then
controller-relay-observed, then STUN-observed (candidates rotate every 20 s
without a handshake); (2) native WireGuard roaming updates endpoints from
any successful packet; (3) when every direct candidate fails, an
RTT-SCORED relay among ALL eligible members (never a fixed controller
default): `Path RTT = RTT(A,R) + RTT(R,B)` where RTT(A,R) is this node's
authenticated in-tunnel RPC EWMA and RTT(R,B) is the relay's advertised
per-peer view (fetched lazily over its status surface, TTL-bounded).
Eligibility: fresh handshake with the relay (reachability), frame budget
under the saturation threshold (capacity), never the destination itself.
A WORKING relay is never replaced for a small RTT delta (hysteresis,
`relaySwitchMargin`); a DEAD relay is replaced automatically (excluding the
failed candidate); relay-mode peers REPROBE the direct path with backoff
(75 s → ×2 → 10 min cap) and RETURN TO P2P when a direct handshake
completes (or when engine roaming shows a plain endpoint — both raise
`wg_peer_direct_restored`). Loop prevention: a relay never forwards into
another relay route (single hop only).

The relay sees only opaque encrypted datagrams inside AUTHENTICATED relay
frames (WG-SEC-02/03): the header's public keys are CLAIMS until the
sender's key material — signed into the member snapshot — verifies the
frame; freshness (±90 s window) and a per-source nonce replay ring bound
replays. The cache update — the WG-SEC-03 defect class — is therefore
authenticated BY CONSTRUCTION. The relay holds no WireGuard private key
and can never decrypt; it forwards only between controller-authorized
peers, with per-source (600/min) and global (4800/min) frame budgets and
bounded TTL caches. Idle peers emit zero datagrams; active paths keep 25 s
keepalives (NAT-warm).

**WGR3 — the V65 asymmetric relay identity (Workstream C).** The V62
`"WGR2" | srcPub | dstPub | ts | nonce | HMAC[32] | datagram` frame keyed
with the sender's controller-issued `wg_rkey` has one structural weakness:
every member HOLDS every other member's relay key (they ride the same
signed snapshot), so ANY member can forge frames in another member's
name. WGR3 replaces the shared-secret proof with a per-origin ED25519
signature:

`"WGR3" | srcPub | dstPub | ts | nonce | sig[64] | wg datagram`

The relay-sign keypair is generated LOCALLY per node
(`wg_relayid.json`, 0600, separate seed from the WireGuard identity);
the private half never leaves the node and signs every outbound frame;
the public half (`wg_rsig_pub`) is heartbeat-carried with its own
versioned "wg2" identity-key attestation and rides ONLY the
controller-SIGNED member record. Verification is ed25519 against that
record; freshness window and nonce replay ring REMAIN (a signature does
not stop replay). Rolling upgrade: BOTH formats are accepted on the wire
during the transition; the sender picks WGR3 only when the DESTINATION
peer's record publishes `wg_rsig_pub` (a node that publishes one
necessarily runs WGR3-capable code), else falls back to WGR2. `wg_rkey`
removal is a future version-floor decision. The verification snapshot on
each node is a LOCK-FREE copy-on-write map (never a peer-manager
callback from the engine's send path — a lock inversion there deadlocks
`Reconcile`/`refreshStats`; found live, fixed by design). A test-level
proof: `TestTunnelWGR3RelayFallback` runs the full two-engine relay
session over exclusively WGR3 frames.

## 7. Installer and lifecycle

No installer change is required (audited invariants: unknown state files
are preserved by install/upgrade/repair/rollback; the daemon state dir is
provisioned and mode-enforced already; `installer/install-core.sh` and the
T6p pin are untouched). The overlay initializes at daemon start:
`STS_WIREGUARD=0` is the single loud lab opt-out (used by the scale lab,
whose fixed budget measures the pre-V61 control-plane contract — a
documented measurement-scope decision; production and e2e run it ON).
Subsystem failure is non-fatal: the daemon keeps serving measurement and
public-path coordination, and the status honestly reports the overlay as
absent/degraded. Graceful shutdown stops loops and the engine; the native
socket keeps serving Ookla traffic exactly as before (regression-tested).

## 8. Observability

- `GET /swarm/v1/admin/wireguard` (controller, operator bearer) and
  `GET /swarm/v1/wireguard` (node, public like /health): running state,
  own public key, tunnel IP, per-peer rows (mode direct/relay, endpoint,
  connected, latest handshake, rx/tx, candidates), STUN observation,
  relay counters, transport counters. **No private key material ever.**
- `--status` prints `wireguard_pub` (+ `wireguard_ip` once assigned).
- Daemon journal: bounded `wireguard: <event> {fields}` lines.

## 9. What is NOT claimed

- Fleet PASS_REAL: the overlay is lab-proven (real handshakes, real relay,
  real socket sharing in-process); live-fleet deployment rides the next
  signed release vehicle (operator-gated), like every product change.
- The 100-daemon scale lab runs with the overlay off (measurement scope;
  see §7) — overlay convergence is covered by dedicated multi-subsystem
  tests.
- Binder-signed `wg_pub` (see §4) and control-plane mTLS remain open
  hardening items, honestly recorded.
