> **HISTORICAL / SUPERSEDED — NOT CURRENT EXECUTION INSTRUCTIONS (2026-12-10).** This file is preserved as a dated milestone record. It is subordinate to [START_HERE](START_HERE.md), [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md), [CONTRACT](../../CONTRACT.md), [Operator Decision Baseline](OPERATOR_DECISION_BASELINE_2026-12-10.md) and [V11 P0 master prompt](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md). Any older ToS, installer, enrollment or host-administration instruction that conflicts with those current sources is superseded. Do not execute this historical prompt as a current task.

---

# MASTER PROMPT V7 — Controller Anchor, Force Rediscovery & Real VPS Qualification
## Continue V6; deliver a verified VPS-2 production-beta handoff

> **SUPERSEDED (6 Dec 2026, V7b session) — this prompt is HISTORICAL.** The
> active execution prompt/record is
> [MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md).
> Section 1 below is the ORIGINAL 6 Dec 2026 audit snapshot: it records
> main HEAD `18df36d`, a failing main CI run and pre-V6a CI branch filters —
> all superseded by the V6a stabilization milestone (final merge chain
> PR #6 → #7 → #8 → #9; final main HEAD `c96de331c371dd161c8643f38e1d63533e9b17eb`
> with green CI run `47648923946`; push trigger covers ALL branches). For
> the live baseline always read [CURRENT_STATE.md](CURRENT_STATE.md). The
> binding requirements of this prompt (F30/T19, F31/T20, T22, T23;
> F32/T21 withdrawn) were carried into and closed by the V7B session where
> stated there.

Repository: https://github.com/smahud/SpeedtestServerSwarm
Operator decision/clarification: 6 December 2026.
This is a focused continuation, NOT a redesign. Keep working V6 source and
close newly identified real gaps. Do not deploy VPS-2; the operator does.

## 0. Authority and non-negotiable documents

Read the latest main version of these documents completely before work:

1. `CONTRACT.md` — binding product, role, trust, host-administration and
   acceptance contract.
2. `README.md` — user-facing implementation state and VPS-2 hold.
3. `docs/architecture/roles-and-authority.md` — canonical entity glossary.
4. `docs/architecture/controller-discovery.md` — controller locator and
   Guest lifecycle.
5. `docs/context/START_HERE.md` — mandatory continuity and safety rules.
6. `docs/context/CURRENT_STATE.md` — current exact SHA, CI, blockers and
   last recorded infrastructure observations.
7. `report/REQUIREMENT_TRACEABILITY.md` — evidence matrix.
8. `TERMS_OF_SERVICE.md` — current source-matched version
   `tos-2026-11-29`.
9. `SECURITY.md`, relevant installer/runbooks and V6 evidence report
   `report/2026-12-05-v6-beta-completion.md`.
10. `docs/context/MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md` — preserve
    its tested work and all non-conflicting requirements as history.

Read-only companion references:
- `smahud/SpeedtestServer`: CONTRACT, README, START_HERE,
  SWARM_NODE_MODEL, official CLI testing guide, protocol parity, Host Tester
  and relevant research.
- `smahud/uaeg`: only to understand and preserve existing authorized
  development/administration paths. Do not modify companion repositories
  unless explicitly authorized.

**Authority order:** CONTRACT and the canonical roles document are binding.
This prompt is an execution plan, not a competing architecture. If any
prompt, source comment, report or old document conflicts with CONTRACT or
the canonical role glossary, stop and correct the discrepancy before
implementing it. Do not infer a new role, authority or feature from a
historical label.

## 1. Current verified baseline — recheck before acting

At the 6 Dec 2026 repository audit:

- Main HEAD: `18df36d6f1c70260d72ccde1c7800360d3402f8b`.
- Latest main CI run `47612205577`: **FAILURE** in `build-test`,
  unit test `TestControllerMigrationViaPeerGossip` with TempDir cleanup
  error ("directory not empty"). Separate scale-lab check passed. Fix the
  deterministic failure; do not rerun until lucky.
- Previous main commit `ffb071e98e6d331c68d845a868c27111b9a63f59`
  had CI run `47611926714` green.
- Published `v1.4.0-beta.2` tag
  `5962783ce4b493ee86883f528e94691f0e5b8971`, CI
  `47576592798` green. The tag predates later main changes and is NOT
  cleared for VPS-2.
- Current CI push filters cover only `main`, `integration/**` and
  `v6/**`. T23 requires every development branch and every pushed commit
  to trigger all mandatory jobs; fix the workflow branch coverage.
- V6 F26–F29, F22 typed operations, F17 Worker source/runtime substrate
  and F23 lab scale work are valuable and must be preserved.
- V6 did not deploy this project's Controller on VPS-0. The recorded
  Cloudflare Worker had KV but no `TRUST_PUB` and returned 503 for
  discovery/publish. VPS-2 was not deployed.
- F30/T19 and F31/T20 remain OPEN; T22 is BLOCKED/NOT RUN; T23 is FAIL
  at the latest main HEAD. F32/T21 root-equivalent host authority is
  WITHDRAWN and must NOT be implemented.

Re-fetch main, all branches, PRs, tags, releases, CI and source diffs
before acting. The documentation correction branch
`integration/docs-canonical-architecture` must be reviewed and merged
with green exact-SHA CI before continuing V7 source work. Preserve unique
user work; no force-push, blind branch deletion or duplicate subsystems.
Do not assume this checkpoint remains current.

## 2. Product invariants

### 2.1 Official Ookla clients only
The server adapts to original, unmodified official Ookla clients.
Authentic official Speedtest CLI is mandatory end-to-end acceptance.
Preserve official web/mobile/desktop compatibility. NO custom client,
modified client, unofficial replacement, custom measurement protocol,
plugin, synthetic result, result manipulation or client impersonation.
Unit tests, protocol fixtures and probes are diagnostics, not acceptance.
Record client provenance/version and genuine test observations. Use only
authorized, non-disruptive tests. Do not bypass CAPTCHA/portal or publish
misattributed results.

### 2.2 Cooperative native swarm and canonical entity model

Centralized administration, decentralized verified discovery, independent
native measurement endpoints. The topology is exactly:

- One **Master Controller** on VPS-0: the single Swarm policy and
  administrative authority.
- **Master Discovery**: the signed `/swarm/v1/discovery` API served by
  that Controller; not a separate VPS, Worker or controller replica.
- Zero or more **Swarm Nodes** on VPS hosts: native Ookla-compatible
  measurement service plus the per-node Swarm Agent.
- Zero or more **Guest Discovery Workers** on Cloudflare: optional external
  shared cache/courier for controller-signed public discovery only.

A Guest Worker is NOT a VPS, Swarm Node, daemon runtime role, membership
principal, controller replica, administrator or measurement endpoint. A
Worker provisioned by any authorized node's operator is shared by the
entire NetworkID, not owned exclusively by the provisioning node. Do not
use "guest node", "node+guest server" or "Cloudflare node" to describe it.
Legacy/internal `node+guest` membership strings do not redefine this
architecture and must be audited separately from documentation changes.

Every authorized node learns, retains, exchanges and reconciles current
verified NetworkID/controller locator, peer identities/endpoints,
roles/capabilities, approved Guest locators, membership, freshness and
revocations. Bounded transitive P2P gossip; no full mesh. Controller
outage must not stop existing native service or authorized peer discovery.
No node promotes itself to Controller. The “1000 nodes” scenario is up
to 1000 members of the SAME NetworkID; unrelated NetworkIDs are not
federated implicitly.

Eligible native endpoints cooperate to serve genuine independent official
client sessions. No payload relay through Controller/peer/Guest and no
unsupported single-session multi-VPS aggregation. Prove distribution via
actual official client behavior; if impossible under official protocol,
record evidence and ask the operator, never build a custom client.

### 2.3 Stable controller identity vs mutable address — core V7 task
- The current bootstrap seed is
  `speedtest.yapsidarussalam.or.id:8080`. It is an initial locator, NOT
  the trust anchor and NOT permanently hard-coded.
- Stable authority is the persistent controller signer identity / NetworkID.
  Keep the same controller key, NetworkID and node identities across domain,
  public IP, TLS endpoint and route changes.
- Key rotation/compromise recovery is a separate root-authorized ceremony;
  never regenerate the controller signer just because the address changes.
- Add a durable monotonic `locator_revision` independent of membership
  `SnapshotDoc.Revision`. A locator-only change and a manual force
  re-announce must increment it even when membership is unchanged.
- Signed locator state contains NetworkID/controller identity, locator
  revision, canonical primary API URL, bounded fallback URLs, optional
  previous locator/grace metadata, issued/expiry/lease, and approved Guest
  locator list. Persist atomically BEFORE publish/ack.
- Consumers reject bad signature, foreign NetworkID, stale/rollback,
  equal-revision conflict, expired lease, unsafe endpoint, redirect and
  SSRF/DNS-rebinding. Persist last-known-good before acknowledging.
- The original `STS_MASTER_API` is a seed fallback only; a newer verified
  signed locator wins.

### 2.4 Manual controller dashboard/API operation
The operator must be able to open the controller dashboard and choose
**Change / Force Re-announce Controller Locator**. Support:
- changing canonical primary endpoint and optional fallback URLs;
- force re-announcing the current endpoint without changing it;
- preflight of URL/scheme/port/DNS/public IP/TLS/health and signed discovery
  with the SAME NetworkID and signer;
- durable locator revision increment and signed announcement;
- durable audit event and bounded retries;
- direct bounded push to reachable known nodes, publication to configured
  Guest workers, then P2P transitive dissemination;
- acknowledgement tracking, last-observed controller health, Guest status,
  current/fallback URLs, revision, last publish time, online/suspect/offline/
  unknown counts and members still pending.

The repository currently has NO dashboard UI and NO manual announce route.
Implement the smallest secure controller-only dashboard/API necessary; do
not build a large SPA. Suggested API surface:
- `GET /swarm/v1/admin/discovery/status`
- `POST /swarm/v1/admin/discovery/announce`
Exact route design may be improved, but controller operator auth is
mandatory. No token in HTML source, URL, localStorage or logs; use secure
operator auth and CSRF protection for browser sessions.

If old domain is already unreachable, operator must access controller via
known new IP/domain or trusted local/SSH tunnel. No system can broadcast from
an unreachable dashboard. Keep old locator reachable during migration grace
when possible; do not rely on redirects.

### 2.5 Critical P2P ingress correctness
Audit found a concrete gap: `NodeMux` currently applies inbound snapshots
directly to Gossiper but does not call `Agent.adoptLocator()`. The Agent
active master URL / `master_locator.json` may remain stale even though the
Gossiper envelope advanced. `gossipRound` can then skip the same revision.
Fix by sharing one verified apply path/callback so EVERY ingress route
(enroll, heartbeat, sync, inbound gossip, outbound gossip, Guest) updates
both Gossiper state AND Agent active locator, then atomically persists and
acknowledges locator revision. Do not just adjust comments.

The existing `TestControllerMigrationViaPeerGossip` uses a fake rescuer
peer and a sentinel enrollment to bump membership revision. Replace/add
real daemon tests with NodeMux and real gossip chain; cover no membership
change, inbound gossip, cold restart, offline rejoin and forged locator.

### 2.6 Guest Discovery Worker — external Cloudflare cache, not a node

Any authorized node's operator may optionally provision/associate a
Cloudflare Worker using that operator's own permitted, appropriately
scoped Cloudflare credentials. The Worker runs on Cloudflare, not on the
VPS. It is shared by the whole NetworkID; the provisioning node does not
own it exclusively and gains no Swarm authority.

The Master Controller's approved signed Guest locator list determines
which Worker URLs nodes may trust as discovery paths. New Worker
registration must be authenticated and auditable through the Controller.
A Worker has no policy, admin, root, signing, enrollment, membership,
revocation or measurement authority. It cannot promote a node, issue
commands or relay measurement payload.

The target Worker/installer workflow must:
- be optional at install time but available as an automated installer path
  when the operator enables it and provides local Cloudflare permission;
- create/configure the Worker and Workers KV, deploy project Worker code,
  pin the Controller PUBLIC key, set initial origin, health-check and
  submit the Worker URL for Controller approval;
- persist and serve the last-known-good controller-signed public discovery
  record from KV; memory-only operation is degraded, not durable;
- accept already-signed records only after checking controller signature,
  NetworkID, freshness, expiry and monotonicity; never replace good data
  with forged/stale/conflicting data;
- propagate the approved signed Guest locator list automatically to every
  node and approved Worker through signed discovery/P2P; no per-node
  manual `.env` edits;
- follow the newest verified controller locator for origin refresh;
  `SWARM_ORIGIN` is bootstrap/fallback only;
- distinguish cached/stale discovery from live Controller health;
- keep Cloudflare credentials local to provisioning; never put them in
  Worker, registry, gossip, another VPS, reports or repository;
- preserve a fully working no-Cloudflare path and never relay measurement.

**Current code gaps:** installer does not provision Worker/KV or register
the returned URL; `STS_GUEST_URLS` and `STS_GUEST_BOOTSTRAP` remain
static; `DiscoveryDoc` has Guest locators but `SnapshotDoc` does not;
automatic Agent/P2P Guest-list adoption is not proven; Worker
`SWARM_ORIGIN` is static and does not roll over automatically. Current
`POST /publish` verifies the controller-signed record, not the caller's
NodeID. Origin refresh can cache/serve a record marked unverified when
`TRUST_PUB` is absent; with an anchor it verifies signature but not full
NetworkID/freshness/monotonicity/revocation. The Agent Guest consumer
verifies signature but does not yet enforce NetworkID/freshness/expiry/
revision before adopting `master_api`. Worker source/workerd tests are
useful substrate, not proof of complete provisioning, registration,
strict consumer validation or propagation. Close F31/T20.

### 2.7 Owner consent and host-administration boundary

Every managed node must be a dedicated host and require explicit,
durable, versioned and revocable owner consent. The current ToS/source
version is `tos-2026-11-29`.

The Controller is the sole Swarm policy and maintenance authority, but
this does NOT grant unrestricted operating-system root access. The current
product supports a bounded controller-signed typed maintenance set:
`drain|resume|restart|repair|diagnostic`. The separate
`--admin-authorized` flag is optional consent for this typed
project-service administration only.

General host-root administration, if needed, remains on a separate
legitimate owner-provisioned authenticated channel outside the public
Swarm protocol. Preserve existing UAEG; it is not a runtime dependency
for a new node. No generic remote shell, arbitrary command execution,
shared root password, hidden persistence or peer/Guest command authority.

The cryptographic “root of trust” is not an operating-system root account.
Do not add mandatory root-equivalent Controller access, an arbitrary
privileged executor or a ToS version migration. **F32/T21 are withdrawn
and must not be implemented** without a new explicit, dated operator
decision.

## 3. New requirements to close

- **F30 / T19 P0:** stable Controller identity, separate durable
  `locator_revision`, operator-only Change/Force Re-announce, signed
  locator state, bounded direct push, Guest publication, transitive real
  daemon P2P, all-ingress Agent adoption, durable apply/ack, honest
  health/coverage and cold-restart/offline-rejoin tests. OPEN.
- **F31 / T20 P1:** optional installer-driven Cloudflare Worker/KV
  provisioning from any authorized node, authenticated/auditable Guest
  registration, automatic signed Guest-list propagation to every node
  and Worker, origin rollover from latest verified locator, cross-Guest
  recovery, live TRUST_PUB/Worker verification and no-CF path. OPEN.
- **T21 / F32:** WITHDRAWN by operator correction. Do not implement
  root-equivalent controller authority or migrate ToS for this.
- **T22:** use operator-supplied credentials to qualify VPS-0 and VPS-1
  before VPS-2. Credentials never enter Git, reports, logs or artifacts;
  VPS-1 defaults read-only.
- **T23:** every pushed commit has a GitHub Actions run and reaches GREEN
  on that exact SHA before the next milestone. No skipped CI, disabled
  jobs, branch-filter holes, `continue-on-error` or fabricated green state.

Preserve and revalidate ALL prior T01–T20 and F01–F31. V6 closed-lab
work is not to be repeated without a failing reproduction. Preserve F23
scale results, but re-run after relevant code changes. Update traceability
to T01–T20, T22–T23 and F01–F31; explicitly mark T21/F32 WITHDRAWN, not
OPEN.

## 4. VPS-0 and VPS-1 qualification using operator credentials

The operator will append SSH/access credentials separately below this
prompt. Use them only in the authorized execution environment. Never echo,
log, commit, upload, place in screenshots, write to reports or store in
GitHub any password, private key, token, cookie or secret. Redact command
output; delete temporary credential copies. If an access method cannot be
used, state the exact limitation without exposing credentials.

### VPS-0 — intended Master Controller
1. Read-only preflight FIRST: OS, current services/processes, listeners,
   :8080 ownership, DNS A/AAAA, TLS certificate/SAN/chain, firewall,
   existing UAEG and any OoklaServer/other workloads. Backup relevant
   project config/state before any authorized change.
2. Do not kill/replace an existing service or take over port 8080 without
   identifying it and proving it is safe. Preserve UAEG and unrelated
   services/ports/firewall/DNS. If a conflict exists, stop and report.
3. Once the final signed candidate is ready and controller deployment is
   authorized, install/update ONLY this project's controller with the
   verified config-first signed installer. Default NodeActive absent/0
   means controller-only; do not add NodeActive=1 unless operator expressly
   authorized it. Preserve the persistent controller signer and NetworkID.
4. Verify from local and external paths: health/readiness, signed
   `/swarm/v1/discovery`, correct canonical locator
   `speedtest.yapsidarussalam.or.id:8080`, signer fingerprint, NetworkID,
   locator revision, Guest list, TLS and 8080 behavior. A plain /health
   200 alone is insufficient; previous /discovery 404 must be resolved.
5. Export ONLY the controller PUBLIC trust key to approved node/Guest
   configuration. Never copy the private signer key off VPS-0 or into Git.
6. Configure the already deployed Guest with the verified controller
   public key and current origin; verify live signed discovery/publish/KV
   behavior. Keep credentials in Cloudflare secret storage only.
7. Exercise force re-announce on VPS-0 using the same current endpoint
   first. Do NOT change production DNS or the real canonical endpoint
   during tests without explicit operator approval. Use a disposable lab
   or safe secondary endpoint to test domain/IP migration and rollback.
8. Test controller reboot/restart and ensure signer, NetworkID,
   locator_revision and current endpoint persist.

### VPS-1 — existing official Ookla F-Node (reported ID 75239)
1. Default to READ-ONLY validation. Do not alter the registered Ookla
   service, OoklaServer.properties, DNS, certificates, firewall, ports,
   systemd, UAEG, or release binaries without separate explicit approval.
2. Verify actual service ownership, official server identity/ID 75239,
   native ports/TLS, official binary version, health and existing UAEG
   continuity. Determine whether VPS-1 is currently a Swarm member; do not
   assume it is. If membership requires installation/migration, present
   a safe plan and wait for authorization; never overwrite the official
   production server with the Swarm installer.
3. Use authentic unmodified official Ookla CLI only, from an authorized
   official source. Use a documented non-publishing test path if needed;
   record hosts override/mock details honestly. Do not publish misleading
   results or use custom clients. Verify the genuine official server ID
   where the client legitimately discovers it.
4. Test network reachability between VPS-0 and VPS-1 on the allowed
   existing paths without opening new ports or disrupting production.
5. Record exact observations, time, commands and redacted evidence.

### VPS-2
NEVER SSH into, install, update, modify, or deploy VPS-2. It remains the
operator's final beta deployment/acceptance environment. Prepare exact
verified commands, config paths, consent, expected statuses, rollback and
diagnostic checklist for the operator.

## 5. CI and commit discipline — mandatory

- Fix the current `TestControllerMigrationViaPeerGossip` TempDir cleanup
  race deterministically; do not merely re-run until lucky.
- Fix CI push branch coverage so every V7 development branch and every
  pushed commit triggers all mandatory jobs.
- Before each commit: run relevant focused tests and full local checks.
- Push each logical commit promptly; wait for the exact SHA's GitHub
  Actions to complete GREEN before starting the next logical milestone.
- No CI skip, disabled check, `continue-on-error`, workflow condition
  bypass, manual green claim or merge with red checks. If CI fails, stop,
  diagnose, fix and prove green before continuing.
- Merge tested work to main; preserve unique branch work; no force push.
- At final handoff, latest main HEAD AND the exact release tag must have
  green CI. Run full build, vet, unit, e2e, race, cross-build, installer,
  Worker runtime, scale, security and new migration tests.

## 6. Release and acceptance

Do not deploy beta.2 to VPS-2. After F30/F31, T19/T20, T22/T23 and all old gates
close, cut the next unused coherent SemVer prerelease (likely
`1.4.0-beta.3`; check tag availability), built from the exact green main
SHA. Verify signer, manifests, SBOM/provenance, binary architecture/digest,
all live release asset URLs, installer core pins, updater URL, clean
config-first pause/resume, signed updater and rollback. Run genuine
official CLI tests on candidate and VPS-1 through the authorized
non-publishing procedure. Do not use custom clients.

**BETA_READY:** feature-complete signed release, all mandatory
pre-deployment lab/security/client gates passed, VPS-0 controller
deployed/verified, VPS-1 read-only validation complete, live Guest
functional if deployed, exact installer URLs tested, zero unresolved
critical/high blocker, latest main/release CI green. VPS-2 remains
undeployed.

**BETA_DEPLOYED / production beta starts:** the operator installs VPS-2
with the NEW verified script. All authorized nodes, controller and
configured Guests automatically discover, share and reconcile current
controller/peer/Guest information; locator changes and force re-announce
propagate transitively; controller online/offline and member acknowledgments
are accurate; the native swarm cooperatively serves real original official
Ookla clients. Prove restart, outage, IP/domain change, offline rejoin,
Guest failover, typed maintenance/authorization and rollback without manual
per-node registry edits.

**PRODUCTION_FINAL:** same functional beta passes operator manual
acceptance and required real stability/compatibility gates (including
specified soak). If defects arise, fix and issue another beta. External
Ookla hosting acceptance remains a separate operator/third-party gate.

## 7. Documentation and final handoff

Update README, CONTRACT, ToS, controller discovery architecture, security,
installer/runbooks, START_HERE, CURRENT_STATE, traceability and evidence
reports as each verified milestone completes. Do not claim an unimplemented dashboard, automatic Guest provisioning,
controller-wide host-root access, live Guest functionality or VPS integration. Preserve historical
V6 evidence with accurate LAB vs REAL labels.

Final response must include:
- exact final main/release SHA, PRs/branch disposition and CI run IDs;
- F01–F31 and T01–T20/T22–T23 evidence matrix with LAB/REAL/BLOCKED/NOT_RUN;
  mark F32/T21 WITHDRAWN, not OPEN;
- controller identity fingerprint/NetworkID and locator revision (public
  info only), manual reannounce behavior and propagation/ack coverage;
- Guest URLs/status without secrets, current origin and trust verification;
- VPS-0 validation evidence and exact deployment state;
- VPS-1 read-only validation evidence and confirmation no service changed;
- official Ookla CLI provenance/version and non-publishing/live test details;
- typed-maintenance consent/authorization proof and real-host scope; no
  mandatory root-equivalent authority;
- exact next-beta release URLs, checksums/manifests and config-first commands;
- VPS-2 operator checklist, expected status, rollback and diagnostics;
- every remaining blocker, explicit BETA_READY GO/NO-GO.

Never claim VPS-2 deployed. Never include supplied credentials or private
key material in output or GitHub.

START NOW: merge the canonical documentation correction only after exact-SHA
CI is green; then fix CI red/branch coverage, close F30/F31 and T19/T20,
complete T22/T23, qualify VPS-0/VPS-1 with operator-authorized credentials, and
deliver a genuinely verified next beta for the operator to deploy on VPS-2.
