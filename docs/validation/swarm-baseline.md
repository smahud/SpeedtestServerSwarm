> **RESEARCH / EVIDENCE SCOPE NOTICE — 2026-12-09:** This material remains useful for its original research question and test scope, but does not override the operator-approved current architecture in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any old assumptions about optional/manual membership, VPS-1 as an external reference, typed-only maintenance, or cache-only optional Guest are superseded. Preserve raw evidence; re-evaluate conclusions against the current mandatory requirements: automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioner, shared signed metadata bridge, and direct multi-node DL/UL payload in one official-client session.

---

# Swarm Baseline Audit — 29 November 2026 (re-verified against HEAD)

> **HISTORICAL POINT-IN-TIME AUDIT (2026-11-29).** The statuses below
> describe the Phase A baseline BEFORE the V4–V10 remediation program
> (durable registry + signed snapshots, replay-safe heartbeats, V7b
> locator/guest closure, V8 distribution, V10 trust bootstrap and
> fail-closed gossip). They are preserved as audit history and MUST NOT be
> read as current status. Current requirement status:
> report/REQUIREMENT_TRACEABILITY.md; current repository/operational
> state: docs/context/CURRENT_STATE.md.

**Auditor:** coding agent (master prompt Phase A) · **Method:** full source
read of the three pinned repositories, `go build`/`go vet`/`go test ./...`
executed on the snapshot below. Evidence is file:line against that HEAD.

## Repository HEADs (verified this session)

| Repo | HEAD | Note |
|---|---|---|
| `smahud/SpeedtestServerSwarm` (main) | `731003365bb1ba298a367743ba75d0290221ef89` (7310033 "docs(research): empirical SSL behavior…") | matches prompt baseline — no upstream drift |
| `smahud/SpeedtestServer` (ref, read-only) | `1a7629f5f3eab814510d0583b74f8dfd74479134` | matches prompt |
| `smahud/SpeedtestHost-Tester` (ref, read-only) | `eab16976a4dbf48f36b0d81da5413cf2860e3cfa` | matches prompt |

Timeline (main): `63e628a` direct edge → `5e3797d` control plane namespace →
`5d3a976`/`358b617` installer → `bf9de76` v1.0.0 → `7eb4ea1` host-tester
parity → `584e470` ALPN fix → `c09c9f9` SSL props parity → `7310033` SSL
research docs. Version file: `1.2.0`.

Build/test evidence on this snapshot (Go 1.27.4, linux/amd64):
`go build ./...` PASS · `go vet ./...` PASS · `go test ./...` PASS for
internal/{configfile,control,httpapi,native,swarm} and tests/e2e (after
restoring `/home/z/go/bin/go` which the e2e helper hardcodes — environment
issue, not repo).

## P0 findings re-verified against HEAD

### S01 — control plane wired with nil auth and no role separation — **VERIFIED STILL OPEN**

- `cmd/speedtestserver/main.go:210-211`:
  `ctrl := control.NewAPIServer(nil, nil, "tos-2026-11-27")` — trust and
  signer both nil; `ctrlMux := ctrl.Mux(nil)` — auth callback nil.
- `internal/control/api.go:75-85`: `Mux(auth)` — with `auth == nil` the
  wrapper passes every request through: routes are effectively anonymous.
- `internal/control/api.go:86-89`: all four routes (`POST enroll`,
  `GET members`, `GET manifest`, `GET challenge`) registered identically
  regardless of `-role`; `-role` flag (`main.go:41`) only feeds a log line
  (`main.go:297`). No route is gated to master; no read-only node surface.
- Impact: enroll/members endpoints on every node, unauthenticated, as
  deployed on VPS0/VPS1 today.

### S02 — challenge nonce not bound/verified/consumed; role caller-chosen — **VERIFIED STILL OPEN**

- `internal/control/api.go:63-71` `Challenge(nodeID)`: nonce stored
  `map[nodeID]expiry`, but `handleEnroll` never reads `a.challenges` —
  the map is write-only. See `handleEnroll` body `api.go:105-158`: no
  nonce lookup, no expiry check, no deletion.
- `api.go:122-124`: signature verified is over `[]byte(e.NodeID)` only —
  the issued challenge is NOT in the signed message, so the nonce is not
  an anti-replay binder at all; any signature over the nodeID string
  (which the prover can make once, forever) passes every future enroll.
- `api.go:127-135`: `role := e.Role` — the *requester* picks
  `master`/`node+guest`; nothing restricts role to operator grant.
  "Controller cannot be self-selected during node join" (prompt §4) is
  not enforced.
- `api.go:142-149`: member upsert keyed by `e.NodeID` — a duplicate ID
  with a different key overwrites the previous member (no key/ID
  mismatch rejection).
- `swarm.NodeID` provenance: `internal/swarm/gossip.go:27` —
  `n-%x` of first 8 public-key bytes, i.e. truncated fingerprint; not
  collision-resistant derivation as required by prompt §4.

### S03 — in-memory registry, unwired signer, plain manifest response — **VERIFIED STILL OPEN**

- `internal/control/api.go:41-50`: members/policy/manifest/trust live in
  struct fields; no persistence anywhere in package `control` (grep: no
  `os.`, `sql`, `bolt` — memory only). Restart = membership loss.
- `api.go:152-156`: `swarmSigned(a.signer, a.policy)` — signer is nil in
  the wired path (`main.go:210`), so even the policy envelope branch
  silently never attaches (nil key would panic on Sign if policy were
  set — wiring incomplete by construction).
- `api.go:180-189` `handleManifest`: returns the manifest object raw,
  not a signed envelope; no schema/version/epoch validation for
  consumers. `main.go` never sets `a.manifest` at all (grep: no
  assignment) — endpoint always 404 in production wiring.

### S04 — gossiper is an in-memory primitive — **VERIFIED STILL OPEN**

- `internal/swarm/gossip.go:54-78`: state maps in RAM; no transport,
  no scheduler loop, no persistence, no integration from `main.go`
  (grep `NewGossiper` outside tests: zero call sites).
- `gossip.go:132-156` `Apply`: dedup keyed on `SeenAt` (a wall-clock
  field supplied by the *sending* peer, `Snapshot()` line 159-165 uses
  `time.Now().Unix()`) — a replaying peer can present an older `SeenAt`
  after a newer one and the guard `gs.SeenAt > last` correctly rejects
  it, BUT `Apply` then upserts members when `m.LastSeen.After(cur.LastSeen)`
  where `m.LastSeen` is also peer-supplied: unauthenticated health and
  endpoint records are merged as-is (no per-owner signature check in
  `Apply`), so a malicious peer can refresh another member's `LastSeen`
  ("do not silently mark offline peers healthy from a cached record" is
  violated in the merge direction that matters).
- `gossip.go:145-153`: `LastSeen`-based `Upsert` means stale records can
  be written back over newer ones whenever the receiver's clock-skew
  interpretation flips the comparison; no issuer/epoch/sequence
  monotonicity as prompt §5.2 requires.

### S05 — Worker proxies prefix → SWARM_ORIGIN without allowlist — **VERIFIED STILL OPEN (with nuance)**

- `guest/src/worker.ts:33-51` (`/__guest/v1/*` handler): target built
  by string concat `env.SWARM_ORIGIN + path.replace('/__guest/v1','/swarm/v1')`
  — ANY subpath of `/swarm/v1/*` is proxied; no endpoint allowlist, no
  signed-cache, no stale-recovery: if origin is dead the Worker 5xx's
  (`catch` path). No SSRF beyond SWARM_ORIGIN itself (origin is
  operator-set), but the proxy surface is wider than the documented
  "health + discovery only" comment on line 37 — e.g. `POST /swarm/v1/enroll`
  is reachable through the Worker as deployed.
- Measurement lanes `__down`/`__up` (lines 8, 56+) are a separate lane
  from the discovery lane (README vs code mismatch of S05 confirmed).

### S06 — installer gaps — **VERIFIED STILL OPEN (partially addressed)**

- `install.sh:57`: `install -m 0755 -o "$USER" "$BIN_SRC" "$BIN_DST"` —
  executable owned by the *service user* (prompt requires root-owned;
  unprivileged daemon could replace its own binary).
- Unit template `install.sh:50-73`: no master role differentiation —
  the same unit runs for controller and nodes (`-role` never passed to
  ExecStart; daemon defaults to `node`), so a VPS-0 controller install
  silently boots as plain node.
- `install.sh:47-48`: template opens `5060,8080` tcp+udp (8080-only
  swarm profile is not the default template).
- `install.sh:29-36`: uninstall emits a *message* about LEAVE
  announcement ("to formally leave the swarm the node announces LEAVE to
  peers/master if reachable") — no code performs any announcement.
- `install.sh:44-53`: env file `speedtestserver.env` created via
  `install -m 0644 /dev/null` — blank file is written unconditionally
  on every run; not overwritten *with content*, but recreated if deleted
  (mild idempotency violation vs prompt "do not overwrite existing .env").
  Consent/ToS: no consent flag, no ToS version/digest recorded anywhere
  in the installer.

### S07 — auto-update.sh partially hardened — **PARTIAL**

- `auto-update.sh:6`: `set -euo pipefail` present (the "-u" half of the
  finding is fixed).
- `auto-update.sh:19`: `[ -n "$STS_GITHUB_TOKEN" ] && GH_CURL_ARGS=(…)`
  — under `set -u` a *set but empty* token is guarded by `-n`; an
  *unset* token would abort the script at this test line... verified OK:
  `: "${STS_GITHUB_TOKEN:=}"` defaulting exists? — **No**: line 19 uses
  `$STS_GITHUB_TOKEN` bare with `-n` test; if unset, `set -u` kills the
  script. Confirmed by reading: no `:=` default anywhere. So unset
  token = hard abort, not skip. Token scope to origin: token is sent as
  bearer to `MANIFEST_URL` GitHub API only (line 21) — acceptable, but
  scope enforcement is on the token issuer, not script.
- No lock file, no rollback/health-check gate, no concurrent-job
  exclusion in the current script (grep `lock|flock|rollback`: none).
  Remaining S07 items open: lock, rollback, health gate.

### S08 — docs/role/port inconsistencies — **VERIFIED STILL OPEN**

- `docs/architecture/architecture.md:48`: "bound 8443 with
  client-cert/bearer auth" — 8443 does not exist in code (no listener
  anywhere; control rides 8080 `/swarm/v1`), contradicts prompt §2.4.
- Controller role vs `-role node` default (`main.go:41`): runbook and
  vps0-gate describe master flows that the binary cannot express via
  install (S06 twin).
- `TERMS_OF_SERVICE.md:29-41`: maintenance already correctly limited to
  typed service operations — matches prompt §2A. ToS version string is
  hardcoded `"tos-2026-11-27"` (`main.go:210`) and not derived from
  TERMS_OF_SERVICE.md content/digest.

### S09 — learning module provenance — **VERIFIED OK (already compliant)**

- `docs/learning_module/SOURCES.md:1-20`: explicitly states upstream has
  no literal `docs/learning_module/`, maps curated docs to pinned
  upstream sources with sanitization notes. No fabricated claim. Status:
  VERIFIED; no action needed beyond keeping the map accurate.

## Summary table

| ID | Status at HEAD 7310033 | Action this phase |
|---|---|---|
| S01 | OPEN — nil auth, no role gate | fail-closed auth + role-specific mux (this phase) |
| S02 | OPEN — unbound/unconsumed nonce, caller role, dup-ID overwrite | bind nonce→nodeID+pubkey, consume on use, role from operator grant, reject dup ID/key mismatch |
| S03 | OPEN — memory-only registry, nil signer, unsigned manifest | durable registry (append-only JSONL snapshot), signer wiring, signed manifest envelope |
| S04 | OPEN — primitive only | signed member records + monotonic apply + (bounded) disk-backed state; transport/scheduler out of this phase's P0 scope |
| S05 | OPEN — prefix proxy without allowlist | explicit allowlist of GET health/manifest/members; deny enroll via Worker |
| S06 | OPEN — root-owned binary, role-aware unit, consent record, uninstall leave | fix all four in install.sh |
| S07 | PARTIAL — `set -u` done | add flock, health gate, rollback, token default guard |
| S08 | OPEN — 8443 doc drift, ToS version pin | doc corrections; derive ToS digest constant |
| S09 | OK | none |

## Negative-test obligations introduced by these fixes (Phase A)

1. Replay: same enrollment (same nonce) twice → second MUST fail.
2. Role forgery: `role=master` in Enrollment → MUST be rejected unless
   operator pre-authorized.
3. Duplicate ID with different pubkey → MUST be rejected (409), not
   overwrite.
4. Unauthenticated `GET /swarm/v1/members` with fail-closed auth → 401.
5. Worker allowlist: `POST /__guest/v1/enroll` → 403 (Go test of route
   table where testable; Worker TS typecheck for the rest).
