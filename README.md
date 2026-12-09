> **BINDING OPERATOR CORRECTION — 2026-12-09:** Read [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) (relative path may differ from this file) before relying on this document. Where any text below conflicts with that amendment, the amendment controls. The binding decisions are: install + explicit acceptance automatically makes every project installation a Swarm member without per-node manual approval; declining means do not install; VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + designated Guest provisioner; VPS-2 and every later installation auto-join; Controller has full root-equivalent remote administrative authority over all accepted members as disclosed at install; Guest is a shared signed metadata/discovery bridge, not a root administrator or payload proxy; one official-client session to VPS-1 must receive real direct DL and UL payload from multiple physical nodes without a single-node mandatory transit relay. This document has not yet been fully line-by-line reconciled merely by this notice; see the reconciliation report for remaining work and evidence.

---

# SpeedtestServerSwarm

Native, cooperative speedtest server infrastructure in Go. One binary,
every role, 8080 as the only mandatory inbound port.

**Read first:** [CONTRACT.md](CONTRACT.md) is the binding product contract.
Every contributor/agent MUST read CONTRACT §0, this README,
[docs/architecture/roles-and-authority.md](docs/architecture/roles-and-authority.md),
[docs/architecture/controller-discovery.md](docs/architecture/controller-discovery.md),
and [docs/context/START_HERE.md](docs/context/START_HERE.md) before changing
code. These documents define the canonical terms and authority boundaries;
historical prompts never override them.

Source/release: **v1.4.0-beta.3** (published 6 Dec 2026 from the exact
green main commit `1c2020e`, CI run 47663317254). **VPS-2 is NOT deployed
— operator-only next step.** NOTE (V10, 2026-12-07): beta.3 predates the
V8 distribution engine, the V9 lab and the V10 trust bootstrap; the VPS-2
deployment release is a NEW signed release cut from a green main SHA with
signer keypair #5 (operator-gated; see CONTRACT §9). beta.3 remains the
verified BETA_READY artifact of record for the V7b gates. The V7b session implemented and lab-verified
F30/T19 and F31/T20
([docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md)),
and the 6 Dec continuation session
([report/2026-12-06-v7b-continuation-controller-live.md](report/2026-12-06-v7b-continuation-controller-live.md))
closed the remaining BETA_READY gates: signed beta.3 PUBLISHED; VPS-0
controller LIVE and verified (discovery 200 signed); VPS-1 read-only
qualification re-verified (official CLI campaign 9/9, EXIT=0,
non-publishing); Guest Worker TRUST_PUB pinned and verified; VPS-2
handoff kit LIVE. BETA_READY is established; the operator alone deploys
VPS-2 with the verified installer, then manual acceptance + 7-day soak.
**V8 (2026-12-07):** single-session multi-node distribution (CONTRACT
§0.6) is implemented, deployed live on the VPS-0 ingress and
official-client-proven (PASS_REAL) as an INTERMEDIATE ingress-relay
implementation; the FINAL V9 target (CONTRACT §0.7: actual DL/UL payload
on multiple physical nodes with no single-node payload-transit
bottleneck) is OPEN — see
[docs/architecture/single-session-distribution.md](docs/architecture/single-session-distribution.md),
[docs/architecture/distributed-data-plane-research.md](docs/architecture/distributed-data-plane-research.md)
and the V9 audit/execution reports in `report/`.

**What it is:** an OoklaServer-compatible native speedtest server plus a
cooperative swarm control plane: durable Ed25519 node identities, explicit
versioned ToS consent, a signed controller plane (members, policy,
manifest, discovery), heartbeats with health classification, and
self-healing P2P membership exchange through controller-SIGNED snapshots
— while every node remains a complete, standalone speedtest endpoint.

**What it is not:** not a fork of `smahud/SpeedtestServer` (read-only
reference). It never relays measurement payload through the controller,
peers, or the Cloudflare guest as an authority; measurement results are
never manipulated. Single-session multi-node distribution WITHIN one
pinned endpoint is implemented per the V8 owner decision (CONTRACT
§0.6), deployed live on the VPS-0 ingress and live-proven (PASS_REAL,
recorded 2026-12-07) as an INTERMEDIATE ingress-relay implementation —
the FINAL V9 target (CONTRACT §0.7: no single-node payload-transit
bottleneck) is open; see `docs/architecture/single-session-distribution.md`,
`docs/architecture/distributed-data-plane-research.md` and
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
  through controller/peer/Guest as authority, no unsupported cross-endpoint
  or DNS round-robin single-session schemes, no inflated results. The V8
  single-session multi-node distribution (CONTRACT §0.6) works within the
  one pinned endpoint and is live-proven (PASS_REAL, recorded 2026-12-07)
  as an INTERMEDIATE ingress-relay implementation; the V9
  no-transit-bottleneck target (CONTRACT §0.7) is the open acceptance
  gate. If official protocol prevents a desired property, record the
  limitation and seek operator decision, not a custom-client workaround.
- **Guest Discovery:** zero or more optional Cloudflare Workers run outside
  the VPS fleet and provide shared, discovery-only caches for controller-
  signed public records. Any authorized node's operator may provision or
  associate a Worker using that operator's own scoped Cloudflare access;
  the Worker is shared by all nodes, not a node role or second controller.
  Installer provisioning, authenticated registration, dynamic locator-list
  propagation and origin rollover are CLOSED at lab level (V7b,
  2026-12-06) and the live Worker has TRUST_PUB pinned and serves verified
  discovery; further live deployments are operator-optional. No-CF
  operation remains fully functional. See the
  [canonical roles and authority model](docs/architecture/roles-and-authority.md).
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

## Controller identity and discovery

The Master Controller runs on VPS-0. Its **Master Discovery API** is the
`/swarm/v1/discovery` endpoint served by that controller; it is not a
separate VPS or Cloudflare service. The initial bootstrap locator is
`speedtest.yapsidarussalam.or.id:8080`. This address is mutable and is
not the cryptographic trust anchor. The persistent controller signer and
NetworkID remain stable across ordinary domain/IP/TLS changes.

The target controller dashboard/API provides **Change / Force Re-announce
Controller Locator**. It must validate the new primary/fallback endpoint,
advance a durable signed `locator_revision` independently of membership
revision, publish to reachable nodes and approved Guest Workers, and rely
on bounded P2P gossip for transitive propagation. Every node must apply
and persist the locator through every ingress path and acknowledge the
revision. Offline members update when a trusted path returns; no system can
reach a node when all trusted paths are down.

A **Guest Discovery Worker** is a separate Cloudflare Worker, not a VPS
node, controller replica or daemon role. It serves a bounded, last-known-
good controller-signed discovery record and has no policy, signing,
enrollment, administrative or measurement authority. Any authorized
node's operator may provision/associate a Worker with permission; the
resulting approved URL is shared by the whole Swarm.

**Current state (V7b, 2026-12-06):** F30/T19 and F31/T20 are CLOSED at
lab level — the durable independent `locator_revision`, the operator
announce/status routes (`POST /swarm/v1/admin/discovery/announce` +
`GET .../status`), all-ingress Agent locator adoption, signed Guest-list
propagation, Worker origin rollover and optional installer provisioning
are implemented and lab-tested; the VPS-0 controller runs them LIVE
(locator_rev observed 2, Guest TRUST_PUB pinned and verified). Remaining
operator-optional items: any additional live Worker deployments; see
[controller discovery](docs/architecture/controller-discovery.md) and
[canonical roles](docs/architecture/roles-and-authority.md).

## Roles

| Runtime role | What runs | Selection |
|---|---|---|
| controller-only | Master Controller + Master Discovery control plane on 8080; no native measurement candidate | `STS_ROLE=controller`, NodeActive absent/0 |
| controller+node | Controller + native measurement service, one member record counted once | `STS_ROLE=controller` + operator-added `NodeActive=1` |
| node | Native Ookla-compatible service + Swarm Agent and P2P surface | `STS_ROLE=node` |

**Guest Discovery Worker is NOT a runtime role.** It runs on Cloudflare,
outside the VPS fleet, and may be shared by all Swarm Nodes. Do not
interpret legacy `node+guest` membership strings as a Cloudflare Worker.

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
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.4.0-beta.3/install-controller.sh | bash
```

Node (VPS-2 and beyond):

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.4.0-beta.3/install-node.sh | bash
```

v1.4.0-beta.3 is the VERIFIED release tag for the V7b BETA_READY gates
(see report/2026-12-06-v7b-continuation-controller-live.md). Do NOT deploy
beta.3 or older tags to VPS-2: the V10 decision requires a NEW signed
release from a green main SHA (beta.3 predates the V8/V9/V10 source —
CONTRACT §9, report/2026-12-07-v10-execution.md). The URLs above become
the VPS-2 entrypoints at the tag of that new release.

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
STS_MASTER_API=http://speedtest.yapsidarussalam.or.id:8080
STS_ADVERTISE_ENDPOINT=
```

`STS_TRUST_PUB` may be left unset: the installer AUTO-BOOTSTRAPS the
controller signer anchor from the controller's signed discovery document
(V10 §6.4 — Ed25519 signature verified against the served key, locator
binding, DER-SHA256 fingerprint printed for out-of-band verification;
CONFIG_INVALID fail-closed when the bootstrap cannot be verified). Set it
manually only to override. P2P gossip is therefore ON by default for
managed installs. CAVEAT (2026-12-07, CONTRACT §3): the LIVE VPS-0
controller still runs a pre-V10 binary that does not serve `signer_pub`;
until the operator updates VPS-0, a fresh install fails closed at the
bootstrap and must use the documented MANUAL PIN (VPS-0:
`sudo cat /var/lib/speedtestserver/controller_signer.json`, public half =
last 64 hex of `priv`).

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

### V8 single-session distribution (opt-in ingress)

One unmodified official client session can be served by multiple
physical nodes (CONTRACT §0.6): the ingress distributes DOWNLOAD/UPLOAD
connections across healthy weighted backends while control, loss and
UDP stay local. Absent keys = the classic single-node path (the default
everywhere). Requires the native plane (`STS_ROLE=node` or controller
with `NodeActive=1`); anything else is CONFIG_INVALID (exit 78). Live
official-client proof: RECORDED (2026-12-07, PASS_REAL — evidence in
`report/2026-12-07-v9-execution.md`; V8 is an INTERMEDIATE
ingress-relay implementation per CONTRACT §0.7; runbook in
[docs/architecture/single-session-distribution.md](docs/architecture/single-session-distribution.md)).

| Key | Role | Meaning |
|---|---|---|
| `STS_DISTRIBUTOR_BACKENDS` | node / controller+node | comma list `[name@]host:port[:weight]` (weight default 1; at most 8). Any Ookla-compatible server works, e.g. the untouched production F-Node on VPS-1 |
| `STS_DISTRIBUTOR_LOCAL_WEIGHT` | node / controller+node | local engine share (default 1; 0 = control/loss only — still the terminal fallback) |
| `STS_DISTRIBUTOR_FROM_SWARM` | node / controller+node | `1` = add healthy, controller-reachable members from the VERIFIED signed snapshot (capacity-weighted) |
| `STS_DISTRIBUTOR_PROBE_BYTES` | node / controller+node | per-backend capacity probe DOWNLOAD size (default 4194304; 0 = health-only) |

Nodes now also report REAL measured DL/UL throughput in their signed
heartbeats (`capacity_dl`/`capacity_ul`), which the controller persists
into member records and the distributor uses for swarm-derived backend
weights. Aggregate session throughput is bounded by the ingress node's
port capacity (relayed backend traffic transits the ingress) — a
documented topology property, not a hidden limitation.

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
| `STS_GUEST_URLS` | controller (bootstrap seed) | Initial comma-separated Guest URLs; the durable approved list lives in locator.json and is managed by the authenticated registration route `POST /swarm/v1/admin/guests` (persist + force re-announce) |
| `STS_GUEST_BOOTSTRAP` | node (last-resort seed) | Static comma-separated last-resort Guest URLs; the controller-ANNOUNCED signed Guest list is learned automatically from snapshots (durable, no .env edits) and takes precedence |
| `STS_EXTRA_ENDPOINT_PORTS` | controller | optional advertised ports admitted by the endpoint policy besides 8080 (comma-separated; default: 8080 only) |
| `STS_ALLOW_PRIVATE_ENDPOINTS` | controller (LAB ONLY) | `1` admits loopback/private node endpoints — loud, for the on-host loopback lab; never in production |

## Trust, consent, and how nodes join

1. Installer records durable, identity-bound ToS consent
   (`consent.json`, version `tos-2026-11-29`) — only via the explicit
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
   gossip without operator intervention. V7b (F30/T19): the locator now
   carries an INDEPENDENT durable `locator_revision` with bounded
   fallbacks; EVERY ingress path (enroll/heartbeat/sync/inbound+outbound
   gossip/direct push/Guest) applies it through the Agent's single
   verified apply; nodes ack the applied revision in signed heartbeats.
   The operator changes or force re-announces the controller locator
   through a preflighted, audited, bounded-push admin route:

```bash
# status: current locator revision, per-member truthful ack coverage
curl -fsS http://speedtest.yapsidarussalam.or.id:8080/swarm/v1/admin/discovery/status   -H "Authorization: Bearer $STS_CONTROL_TOKEN"
# change / force re-announce (preflight: DNS, public address, TLS, no
# redirects, /swarm/v1/discovery signed by the SAME signer + NetworkID)
curl -fsS -X POST http://speedtest.yapsidarussalam.or.id:8080/swarm/v1/admin/discovery/announce   -H "Authorization: Bearer $STS_CONTROL_TOKEN" -H "Content-Type: application/json"   -d '{"master_api":"http://speedtest.yapsidarussalam.or.id:8080","fallbacks":[]}'
```
5. Signed maintenance (F22, complete at lab level): the controller
   exposes a typed, audited admin-operations route
   (`POST /swarm/v1/admin/ops`, operator bearer) with the closed action
   set `drain|resume|restart|repair|diagnostic` ONLY; directives are
   controller-signed and expiry-bounded, delivered inside heartbeat
   responses, and verified node-side before applying (pinned anchor +
   node-target match + closed action set + OpID replay guard + expiry +
   explicit optional `--admin-authorized` consent for typed service
   administration. This is NOT general root-equivalent host access.
   F28 reliability: a directive stays pending until the node ACKS durable
   application in a SIGNED heartbeat (`applied_op`), so a lost HTTP
   response can no longer lose a command; the audit trail records queued
   → delivered → applied (or expired/superseded). `restart` performs a
   graceful self-restart through the system manager (refused if no
   supervisor is wired); `repair` runs bounded self-checks and writes
   `maintenance_report.json`. Real-host authorization evidence is
   operator-gated — MANAGED_READY is not claimed. General host-root
   administration, if needed, remains on a separate owner-provisioned
   channel outside the Swarm protocol.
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

7. Guest Discovery (F17 substrate + V7b F31/T20 closure; CONTRACT §0.3):
   the optional Cloudflare Worker provides `GET /discovery`,
   `POST /publish` and `GET /healthz`. `POST /publish` verifies the
   controller signature and applies freshness/monotonicity/rate limits;
   it does NOT authenticate the publishing caller's NodeID (content
   authenticity only, no privilege). Since V7b the origin refresh FAILS
   CLOSED without the pinned anchor (an unverified origin document is
   never cached or served), enforces NetworkID/freshness/expiry/locator-
   revision on BOTH refresh and publish, and follows the newest VERIFIED
   controller locator (origin rollover; `SWARM_ORIGIN` is
   bootstrap/fallback only). The approved Guest list travels inside the
   controller-SIGNED snapshot: every node learns and persists it without
   `.env` edits, and the Agent Guest consumer enforces the full policy
   before adopting `master_api`. The authenticated controller
   registration route `POST /swarm/v1/admin/guests` (operator bearer)
   approves/revoes Worker URLs, persists the list durably and force
   re-announces it to the whole NetworkID. Optional installer
   provisioning: `installer/guest-provision.sh` (run explicitly by the
   provisioning node's operator; Cloudflare credentials stay LOCAL,
   fail-closed validation, `--dry-run` support). Workerd runtime tests
   W1–W16 + real-daemon Go integration tests verify the matrix; the live
   Worker TRUST_PUB pin and any live deployment are operator actions.
   Remaining operator-gated items live under
   F31/T20. Deployment is optional; the capability and no-CF behavior are
   mandatory targets.

The controller signer public key (for a manual `STS_TRUST_PUB` override)
is at `/var/lib/speedtestserver/controller_signer.json` on VPS-0 (the
public half = last 64 hex of `priv`; the operator reads it and hands it
to node operators out-of-band). The installer's automatic bootstrap
(above) obtains the same key from the signed discovery document and
prints its fingerprint for exactly this out-of-band check.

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

- [CONTRACT.md](CONTRACT.md) — binding product contract
- [docs/architecture/roles-and-authority.md](docs/architecture/roles-and-authority.md) — canonical role, entity and authority glossary
- [docs/architecture/controller-discovery.md](docs/architecture/controller-discovery.md) — controller/Guest discovery and relocation
- [TERMS_OF_SERVICE.md](TERMS_OF_SERVICE.md) — versioned consent text (`tos-2026-11-29`)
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
  (current requirement/evidence matrix; see its update date and exact baseline)


## Current binding architecture correction (2026-12-09)

The binding operator-approved design is in [Architecture Constitution](docs/architecture/ARCHITECTURE_CONSTITUTION.md) and [Operator Architecture Amendment](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md). The short rule is: install + explicit acceptance automatically makes every project VPS/server a Swarm member; decline means do not install. There is no per-node manual approval or permanent standalone/external-backend mode. The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed at installation. VPS-0 is Controller + native node. VPS-1 is the registered official F-Node (Server ID 75239) + native node + initial Guest provisioner. VPS-2 and every later project installation automatically join. Cloudflare Guest is a shared signed metadata/discovery bridge, never a measurement payload proxy or root administrator.

The final data-plane objective is one unmodified official client session to VPS-1's registered endpoint, with actual direct DL and UL payload from multiple physical nodes and no mandatory single-node transit relay. Historical V8 ingress-relay results are intermediate only. Current implementation status and remaining documentation reconciliation are tracked in [DOCUMENTATION_RECONCILIATION_2026-12-09.md](docs/context/DOCUMENTATION_RECONCILIATION_2026-12-09.md); do not infer implementation completion from this design statement.
