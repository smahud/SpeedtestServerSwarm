# SpeedtestServerSwarm

Native, cooperative speedtest server infrastructure in Go. One binary,
every role, 8080 as the only mandatory inbound port.

**Read first:** [CONTRACT.md](CONTRACT.md) is the current binding product
contract (roles, trust, installer flow, what is and is NOT implemented).
All contributors and agents MUST read CONTRACT §0, this README, and
[docs/context/START_HERE.md](docs/context/START_HERE.md) before changing
code. Preserve the binding architectural target; update both documents
with verified behavior, never weaken requirements without operator
approval. Source/release candidate: **v1.4.0-beta.2** (published 5 Dec 2026;
post-release main contains follow-up changes). Latest release tag:
**v1.4.0-beta.2**. This is NOT cleared for VPS-2 after the 6 Dec
controller-rediscovery/root-authority clarifications. Main HEAD at the
latest audit has a failing CI run; see CURRENT_STATE.md. VPS-2 NOT deployed.
Do not use beta.2 for VPS-2 until F30–F32/T19–T21, VPS-0/VPS-1
validation and a new exact-SHA green signed release are complete.

**What it is:** an OoklaServer-compatible native speedtest server plus a
cooperative swarm control plane: durable Ed25519 node identities, explicit
versioned ToS consent, a signed controller plane (members, policy,
manifest, discovery), heartbeats with health classification, and
self-healing P2P membership exchange through controller-SIGNED snapshots
— while every node remains a complete, standalone speedtest endpoint.

**What it is not:** not a fork of `smahud/SpeedtestServer` (read-only
reference). It never relays measurement payload through the controller,
peers, or the Cloudflare guest; no per-session cross-VPS aggregation is
claimed; measurement results are never manipulated. See
`docs/architecture/feasibility.md`.

## Binding product target (CONTRACT §0)

- **Official Ookla clients only:** authentic unmodified Speedtest CLI
  is the mandatory end-to-end measurement standard; preserve official
  web, mobile and desktop compatibility. No custom/modified client,
  substitute measurement protocol, synthetic results or manipulation.
  Internal probes/tests are diagnostics, never official-client acceptance.
- **One cooperative swarm:** centralized administrative authority,
  decentralized verified discovery, independent native measurement.
  Every authorized member automatically learns, persists and exchanges
  topology, peer and controller locators, roles/capabilities, freshness
  and membership/revocation information; transitive P2P recovery after
  outages, IP changes, long offline periods and restart whenever a
  trusted reachable path exists. No manual full-registry injection.
- **Together serving real clients:** eligible nodes serve authentic
  independent official-client sessions as one cooperating infrastructure;
  verify selection/distribution against real client behavior. No relay
  through controller/peer/Guest, no unsupported per-session multi-VPS
  pooling, no inflated results. If official protocol prevents a desired
  property, record the limitation and seek operator decision, not a
  custom-client workaround.
- **Guest Discovery from ANY authorized node:** Cloudflare Free optional,
  persistent verified discovery records/approved public bootstrap locators
  and automatic Guest sharing/consumption, no fixed controller origin
  dependency, no shared API tokens, no administrative authority, no
  private registry or payload relay. No-CF operation remains mandatory.
  This is a required target, not completed F17 implementation.
- **VPS-0** persistent controller (seed speedtest.yapsidarussalam.or.id);
  **VPS-1** existing reference, reported registered Ookla ID 75239;
  **VPS-2** STC Functional, operator-only clean deployment using new script.
  Read the [cross-repo milestone](docs/context/OPERATOR_MILESTONE_2026-12-01.md).
  F/STC/H/E classes are distinct from controller/node/Guest authority.
  UAEG is protected existing infrastructure, not a new-node dependency.
- **Keep it simple:** Go, one binary, systemd, existing state, two role
  entrypoints/common core, one signed updater, bounded gossip, one
  controller authority. Enterprise quality through evidence, not
  extra frameworks. Hybrid payload migration stays frozen.
- **Release gates:** BETA_READY = all mandatory pre-deployment gates
  closed and verified signed installer available. BETA_DEPLOYED =
  operator installs VPS-2 with the new script and the network
  automatically learns/shares and cooperatively serves real official
  clients. PRODUCTION_FINAL = same functional beta passes manual and
  required real-world acceptance; defects require fix/retest. Official
  hosting acceptance is separate. Neither green CI nor publication
  alone is production beta. See CONTRACT §0.4.

## Controller identity and force rediscovery (CONTRACT §0.2.1)

The initial bootstrap seed is `speedtest.yapsidarussalam.or.id:8080`.
It is a mutable network locator, NOT the cryptographic anchor. The stable
anchor is the persistent controller signer / NetworkID. A domain/IP/TLS
migration must preserve that identity and every node identity.

The target controller dashboard provides **Change / Force Re-announce
Controller Locator**. It validates the new primary/fallback endpoint,
increments a durable signed `locator_revision` independent of membership
revision, publishes to reachable nodes and Guest workers, and relies on
bounded P2P gossip for transitive propagation. Every node must apply and
persist the locator through direct controller, inbound/outbound gossip and
Guest paths, then acknowledge the revision. Dashboard reports actual
health, revision, Guest state and member acknowledgement coverage. Offline
members update when a trusted path returns; no system can reach a node when
all paths are down.

Guest is the deputy courier/cache, not a second controller: it serves the
last-known-good controller-signed record, follows the newest verified
controller locator, and has no policy, admin or root authority. Any
authorized node may provision/associate a Guest; the controller's signed
Guest list determines which Guest URLs are trusted. See
[controller discovery architecture](docs/architecture/controller-discovery.md).

**Implementation status at 6 Dec 2026:** V6 contains passive signed-snapshot
locator adoption and Guest KV/publish groundwork. Manual dashboard/API
re-announcement, independent locator revision, complete inbound-gossip
Agent adoption, and automatic Guest-list propagation are not yet proven.
The repository currently has no dashboard UI. These are open F30/F31,
T19/T20 acceptance requirements; do not mark them complete from the
existing F16/F17 lab tests alone.

## Roles

| Role | What runs | Selection |
|---|---|---|
| controller-only | control plane on 8080 (no native measurement service, no candidate) | `STS_ROLE=controller`, NodeActive absent/0 |
| controller+node | control plane + native node, one member record, counted once | `STS_ROLE=controller` + `NodeActive=1` (added by hand) |
| node | native daemon + swarm agent (heartbeat, sync, peer gossip) | `STS_ROLE=node` |

## Install (Linux, amd64/arm64)

Separate one-command installers with the SAME config-first flow: first run
prepares the two config files in a deterministic workspace and stops with
`STATUS=CONFIG_REQUIRED` (exit 10); you edit the files, record consent, and
rerun the SAME command to install, enable, start and verify. Every
root-executed byte is signature-verified (F26): the launcher pins the
installer core's sha256, the core embeds the release trust anchor + the
updater pin, and the binary must match an Ed25519-signed per-arch
manifest (version/arch/digest bound). A tampered binary with a matching
checksum sidecar is refused.

Controller (VPS-0):

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-controller.sh | bash
```

Node (VPS-2 and beyond):

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-node.sh | bash
```

HOLD: replace `<NEXT-VERIFIED-BETA-TAG>` only after the next release has
closed F30–F32/T19–T21, VPS-0/VPS-1 runtime validation, and exact-SHA CI.
Do NOT deploy beta.2 to VPS-2.

Workspaces (deterministic):

| Role | Workspace | State | Unit |
|---|---|---|---|
| controller | `/opt/speedtestserver` | `/var/lib/speedtestserver` | `speedtestserver.service` |
| node | `/opt/speedtestserver-node` | `/var/lib/speedtestserver-node` | `speedtestserver-node.service` |

### First-run output and the two files

First run prints, then exits 10 (`STATUS=CONFIG_REQUIRED`):

```
prepared: /opt/speedtestserver-node/.env
prepared: /opt/speedtestserver-node/OoklaServer.properties
== CONFIG_REQUIRED ==
  1. /opt/speedtestserver-node/.env
  2. /opt/speedtestserver-node/OoklaServer.properties
<role-specific edit checklist>
```

Edit both files. For a node, the mandatory `.env` fields (exact names):

```dotenv
NodeName=""
NodeAddress=""      # exact physical location — controller-side protected inventory
NodeCity=""
NodeProvince=""
NodeCountry=""
STS_ROLE=node
STS_MASTER_API=https://speedtest.yapsidarussalam.or.id:8080
STS_ADVERTISE_ENDPOINT=
```

`OoklaServer.properties` is the only port authority (keep 8080; extra ports
optional). Record consent, then rerun the same command:

```bash
# from the same console (the installer prints the exact resume command):
curl -fsSL .../install-node.sh | bash -- --accept-terms
# or after editing, run again with: --accept-terms [--admin-authorized]
```

### Status output

The installer prints one machine-readable line + exit code:
`CONFIG_REQUIRED` (10), `CONFIG_INVALID` (11), `INSTALL_FAILED` (12),
`CONSENT_REQUIRED` (10), `CONTROLLER_READY` / `CONTROLLER_PLUS_NODE` (0),
`NATIVE_READY_PENDING_ENROLLMENT` (0), `ENROLLED` (0). Health surface:
`http://127.0.0.1:8080/swarm/v1/health` → `ok`. Runtime status:

```bash
/opt/speedtestserver-node/bin/speedtestserver -state /var/lib/speedtestserver-node -status
```

Uninstall (state/identity/consent preserved by default):

```bash
curl -fsSL .../install-node.sh | bash -- --uninstall   # add --purge to remove state
```

## NodeActive (controller opt-in, absent by default)

`NodeActive` is a case-sensitive, OPTIONAL controller setting. It is NOT in
any template (not even commented) — the operator adds `NodeActive=1` by
hand to `.env` on the controller to run it as controller+native-node on
the same 8080. Absent/0 = controller-only. Malformed values exit 78
(CONFIG_INVALID) and never silently activate the node role. See CONTRACT §1.

## Configuration reference

Active templates: `templates/env.controller`, `templates/env.node`,
`templates/OoklaServer.properties`. `.env.example` carries the legacy-key
mapping table (STS_DISCOVERY→STS_MASTER_API, etc.) and both roles'
reference sections. Never commit `.env`; parse as data; mode 600.

| Key | Role | Meaning |
|---|---|---|
| `STS_ROLE` | both | node / controller |
| `STS_MASTER_API` | node | controller discovery seed |
| `STS_ADVERTISE_ENDPOINT` | both | advertised endpoint (moves under node key via signed heartbeat) |
| `STS_TRUST_PUB` | node | controller signer pubkey (64 hex) — pins trust, enables P2P gossip and signed locator updates |
| `STS_CONTROL_TOKEN` | controller | operator admin bearer (members/inventory routes) |
| `STS_HEARTBEAT_INTERVAL` / `STS_GOSSIP_INTERVAL` / `STS_ENROLL_INTERVAL` | node | seconds |
| `STS_BIND_HOST` | both | bind one address (multi-homed hosts; lab aliases) |
| `NodeName`/`NodeAddress`/`NodeCity`/`NodeProvince`/`NodeCountry` | node | inventory (T16); exact address is protected |
| `NodeActive` | controller only | opt-in dual role (see above) |
| `STS_MANIFEST_URL` | both (opt-in) | per-arch SIGNED update manifest URL — the ONLY trigger for `auto-update.sh`; absent = updater stays idle |
| `STS_ALLOW_ROLLBACK` | both (recovery) | `1` = explicit operator-approved recovery downgrade (anti-rollback is otherwise monotonic) |
| `STS_GUEST_URLS` | controller (opt-in) | comma-separated Guest Discovery worker URLs: served inside the SIGNED discovery document and pushed the signed document on membership changes (rate-bounded 60s) |
| `STS_GUEST_BOOTSTRAP` | node (opt-in) | comma-separated Guest Discovery URLs used as the LAST-RESORT verified recovery path when every configured/learned controller locator is dead |
| `STS_EXTRA_ENDPOINT_PORTS` | controller | optional advertised ports admitted by the endpoint policy besides 8080 (comma-separated; default: 8080 only) |
| `STS_ALLOW_PRIVATE_ENDPOINTS` | controller (LAB ONLY) | `1` admits loopback/private node endpoints — loud, for the on-host loopback lab; never in production |

## Trust, consent, and how nodes join

1. Installer records durable, identity-bound ToS consent
   (`consent.json`, version `tos-2026-12-06`) — only via the explicit
   `--accept-terms` operator step.
2. Node enrolls: challenge → full-metadata signed proof → member record
   with the key bound; the controller answers with the SIGNED membership
   snapshot.
3. Nodes heartbeat (signed, skew-bounded, replay-safe: the controller
   keeps a durable per-member sequence high-water and a restarting node
   continues above it) and exchange controller-signed snapshots with
   bounded peers; endpoint/IP changes move under the node's own key.
   Long-offline nodes keep their durable peer cache and rejoin through
   any known peer chain — never re-minting identity.
4. Peer gossip runs on its own independent schedule in EVERY agent state
   (including during a controller outage, so P2P knowledge flow never
   freezes), and the controller locator is learned dynamically from
   verified snapshots (durable last-known-good `master_locator.json`):
   a controller that moves (old URL dead) is re-learned through peer
   gossip without operator intervention.
5. Signed maintenance (F22, complete at lab level): the controller
   exposes a typed, audited admin-operations route
   (`POST /swarm/v1/admin/ops`, operator bearer) with the closed action
   set `drain|resume|restart|repair|diagnostic` ONLY; directives are
   controller-signed and expiry-bounded, delivered inside heartbeat
   responses, and verified node-side before applying (pinned anchor +
   node-target match + closed action set + OpID replay guard + expiry +
   mandatory controller root-authority consent (F32 remains open in code)). F28 reliability: a directive stays
   pending until the node ACKS durable application in a SIGNED heartbeat
   (`applied_op`), so a lost HTTP response can no longer lose a command;
   the audit trail records queued → delivered → applied (or expired/
   superseded). `restart` performs a graceful self-restart through the
   system manager (refused if no supervisor is wired); `repair` runs the
   bounded self-checks and writes `maintenance_report.json`. Real-host
   authorization evidence is operator-gated — MANAGED_READY is not
   claimed.
6. Signed update channel (F19/F20/F26/F27, opt-in): the installer
   places the sha256-pinned `auto-update.sh` plus the release trust
   anchor (embedded in the pinned installer core →
   `$WORKDIR/trust/release.pub`) in the workspace. Setting
   `STS_MANIFEST_URL` in the role `.env` enables the role-aware updater:
   it verifies the openssl-ed25519 signed manifest
   `{version, arch, sha256, url, signature}` against that anchor, binds
   arch, enforces STRICT SemVer 2.0.0 precedence (prerelease ordering
   per spec — `1.4.0-beta.1 < 1.4.0-beta.2 < 1.4.0`; malformed versions
   are rejected fail-closed; the equal-version no-op re-verifies the
   installed binary against the signed digest), enforces monotonic
   anti-rollback (explicit recovery override `STS_ALLOW_ROLLBACK=1`),
   swaps transactionally with crash recovery, probes the new binary per
   role before committing, and restores last-known-good on failure. No
   `STS_MANIFEST_URL` = the updater does nothing.

7. Guest Discovery (F17, CONTRACT §0.3 — implementation complete,
   deployment operator-optional): the Cloudflare Worker persists the
   controller-SIGNED discovery document in Workers KV (cold-isolate
   restore) and accepts republication of ALREADY-SIGNED records
   (`POST /publish`, Ed25519-verified against the pinned controller
   anchor, freshness + monotonicity guards, rate-limited) — any
   authorized node can refresh any guest because the record itself
   carries the controller's signature; no tokens, no authority, no
   private data. The controller pushes the signed document to the
   configured guests (`STS_GUEST_URLS`) on membership revision changes
   (rate-bounded, never per heartbeat) and the document carries the
   verified guest locators. Nodes treat `STS_GUEST_BOOTSTRAP` guests as
   the last-resort VERIFIED recovery path: a node with a dead seed and
   an empty peer cache learns the controller locator from the guest's
   signed document and enrolls (a forged document is never adopted).
   No-CF operation is unaffected — the node/controller path never
   depends on the guest.

The controller signer public key (for STS_TRUST_PUB) is at
`/var/lib/speedtestserver/controller_signer.json` on VPS-0 (operator
reads it and hands it to node operators out-of-band).

## Building and testing

```bash
go build ./... && go vet ./...
go test ./... -count=1            # full unit + e2e (harness builds the daemon)
go test ./... -race -count=1
tests/installer/run.sh            # installer + updater lab (L1-L10 + K1-K9 + semver + U0-U8)
bash tests/scale/run.sh           # F23 scale lab: 100 real daemons + 1000-identity stress
cd guest && npm ci && npx tsc --noEmit && npx vitest run   # CF guest typecheck + RUNTIME tests (workerd)
```

## Documents

- [CONTRACT.md](CONTRACT.md) — binding product contract (current truth)
- [TERMS_OF_SERVICE.md](TERMS_OF_SERVICE.md) — versioned consent text
- [SECURITY.md](SECURITY.md), [NOTICE](NOTICE)
- [docs/architecture/](docs/architecture/) — architecture, feasibility,
  protocol parity, ADR-001
- [docs/operations/](docs/operations/) — runbook, deployment notes,
  migration (frozen), VPS-0 gate
- [docs/context/](docs/context/) — historical prompts/audit (superseded)
- [report/](report/) — phase reports,
  [FINAL_SWARM_READINESS.md](report/FINAL_SWARM_READINESS.md) (V3 gate
  matrix) and
  [REQUIREMENT_TRACEABILITY.md](report/REQUIREMENT_TRACEABILITY.md)
  (current V4 requirement/evidence matrix)
