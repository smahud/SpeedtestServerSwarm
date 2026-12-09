> **HISTORICAL SNAPSHOT — preserved 2026-12-10.** This file is the prior CURRENT_STATE.md body captured before the 2026-12-10 reconciliation rewrite. It contains older policy statements and statuses. It is evidence only; it is not current architecture authority. Follow docs/context/CURRENT_STATE.md, CONTRACT.md and docs/architecture/../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md.

---

# CURRENT OPERATOR-APPROVED ARCHITECTURE — 2026-12-09

> Read the complete [Operator Architecture Amendment](../architecture/../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) and [Documentation Reconciliation Report](DOCUMENTATION_RECONCILIATION_2026-12-09.md). This section is the current operator decision. Historical state below is retained as dated evidence and must not be mistaken for current design authority.

## Current binding target (not a claim of implementation)

- Install + explicit acceptance automatically makes every project VPS/server a Swarm member; no per-node manual approval. Decline aborts installation.
- Master Controller VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted at installation. Existing typed-only/optional admin statements below are superseded as policy, but the implementation is not yet proven.
- VPS-0 is Controller + native Swarm node, counted once.
- VPS-1 is official Ookla F-Node (Server ID 75239) + native Swarm node + initial Cloudflare Guest provisioner. It is not an external/static/read-only member exception.
- VPS-2 has not been deployed with this project. Installation + acceptance automatically enrolls it and begins Production Beta.
- All subsequent project installations automatically join the same NetworkID.
- Cloudflare Guest is a shared signed metadata/discovery bridge for all nodes, not a root administrator, Controller replica or measurement proxy.
- Final data-plane acceptance requires one unmodified official-client session to VPS-1's registered endpoint, with actual DL and UL payload directly served by multiple physical nodes and no mandatory single-node payload transit.
- Current source, installer, ToS consent version, VPS deployment and test evidence must be separately audited against these requirements. Architecture approval is not implementation PASS.

## Reconciliation branch status

The documentation reconciliation branch is in progress. Some active files have precedence notices and historical prompts/reports have been labelled. The old document bodies still require full line-by-line rewrite; see the reconciliation report. Do not claim zero contradictions or full alignment yet.

---

> **BINDING OPERATOR CORRECTION — 2026-12-09:** This document is subordinate to [../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md). All earlier statements below that describe manual per-node approval, optional/standalone membership, VPS-1 as external/read-only/static backend, typed-maintenance-only Controller access, optional Guest-only cache, or lack of root-equivalent Controller authority are superseded and must not guide implementation. Current binding rule: install + explicit ToS acceptance automatically joins every project VPS/server to the Swarm; decline aborts. Controller has full root-equivalent remote administration authority over all accepted members. VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + Guest provisioner; VPS-2 and later installs auto-join. Guest is a shared signed metadata/discovery bridge. One official-client session to VPS-1 must eventually receive direct DL and UL payload from multiple physical nodes without a mandatory single-node payload relay. See amendment for complete semantics. This notice establishes precedence; it does not falsely claim that all detailed text below has already been rewritten.

---

# Current state — V10b continuation: v9-lab GREEN end-to-end (V9-A1..A7 PASS_LAB), peer-gossip fail-closed, docs at zero contradictions; release + VPS-2 operator-gated

Updated: 2026-12-07 WIB (V10b continuation session — v9-lab CI repair to
GREEN, security fix, documentation zero-contradiction sweep, VPS-1
official-client campaign, release-prep readiness). Execution records:
[report/2026-12-07-v10b-production-beta-execution.md](../../report/2026-12-07-v10b-production-beta-execution.md)
(this session), preceded by
[report/2026-12-07-v10-execution.md](../../report/2026-12-07-v10-execution.md)
(V10 session),
[MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md](MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md)
(the durable V10 record), preceded by the V9 records
([audit](../../report/2026-12-07-v9-documentation-audit.md) +
[execution](../../report/2026-12-07-v9-execution.md)). This is the current
handoff checkpoint. Read [START_HERE.md](START_HERE.md), the binding
[CONTRACT.md](../../CONTRACT.md) (§0.6 status + §0.7 target + the V10
notes in §3/§7) first.

## VERDICT: V8 = INTERMEDIATE and live-proven; V9 §0.7 = OPEN (NO-GO) with the C-1 lab GREEN in CI — V9-A1..A7 PASS_LAB (2026-12-07, run 47855170573)

- **Main at V10 session start:** `7418125` (V9 docs milestone; matched the
  operator's audited baseline; all 11 PRs squash-merged — no stranded
  work; release `v1.4.0-beta.3` predates the V8 source).
- **V10 delivered:** F35 trust bootstrap (discovery-envelope `signer_pub`
  + installer verified anchor pin, fail-closed; 107-check installer lab),
  F36 endpoint templates corrected to the live HTTP controller, F37
  accidental 9.9 MB committed binary removed, F38 documentation re-sync
  (incl. the never-applied architecture.md §6 rewrite that the V9
  milestone had claimed), and the **V9 C-1 (anycast/ECMP VIP) netns lab
  with the official client wired into CI** (`tests/v9/ecmp-lab.sh`, job
  `v9-lab`; sandbox selftest ALL PASS; first full netns CI evidence on
  this session's push — revalidate from the Actions history).
- **Fresh REAL evidence (2026-12-07, official CLI 1.2.0.84,
  non-publishing):** baseline session vs live VPS-1 (66281 → EXIT=0,
  456.8/162.3 Mbps) and a distributed session through a sandbox ingress
  with the live VPS-1 daemon as remote backend — ONE session, 14
  connections, 6 control local + 4 measure local + 4 measure remote;
  VPS-1 contributed 113.1 MB DL + 78.8 MB UL payload, the local node
  58.5 GB DL + 63.9 GB UL (loopback speed); per-connection attribution
  recorded. Connection-level mechanics of V9-A1/A2/A3 re-proven; the
  transit-bounded V8 path remains INTERMEDIATE.
- **V8 (CONTRACT §0.6):** unchanged — LIVE on the VPS-0 ingress,
  PASS_REAL, INTERMEDIATE (all remote payload transits the ingress;
  live-measured DL 486 → 151 Mbps, UL 156 → 226 Mbps).
- **V9 (CONTRACT §0.7):** true distributed payload — OPEN; status
  INVESTIGATION with the C-1 lab OPERATIONAL (first CI verdicts on this
  session's push; sustained evidence + ≥3-node scale + the real
  anycast/L4 pilot still required). NO-GO for §0.7 until real tests
  prove >= 2 physical nodes contributing actual DL payload AND actual UL
  payload with no single node forwarding all remote payload.
- **BETA_READY (V7b scope) stands as earned evidence;** VPS-2 deployment
  remains operator-only; PRODUCTION_FINAL claims additionally require the
  §0.7 target (V9 owner decision, 2026-12-07).
- VPS-1 remains protected/read-only; VPS-2 NOT deployed; UAEG untouched;
  Guest Worker TRUST_PUB pinned (discovery-only).

## Canonical architecture correction — binding

**One Master Controller on VPS-0, zero or more native Swarm Nodes on VPS
hosts, and zero or more Guest Discovery Workers running on Cloudflare.**

- Master Controller: sole Swarm policy/administrative authority.
- Master Discovery: signed `/swarm/v1/discovery` endpoint served BY the
  Controller; not a second VPS or Cloudflare Worker.
- Swarm Node: VPS running native Ookla-compatible measurement service and
  Swarm Agent.
- Guest Discovery Worker: external Cloudflare Worker, not a VPS, node,
  member role, controller replica, administrator or measurement proxy.
- A Guest Worker is shared by the whole NetworkID. The VPS/operator that
  provisions it does not own it exclusively.
- Guest deployment is optional; installer-driven provisioning, approval,
  dynamic signed locator propagation, origin rollover and recovery are
  required capabilities CLOSED at lab level by V7b (CONTRACT §0.3);
  live Worker deployment remains operator-optional.
- Measurement distribution: single-session multi-node distribution
  WITHIN one pinned endpoint is implemented and live-proven (V8,
  INTERMEDIATE). The Controller, peers and Guest Workers never relay
  measurement payload AS AUTHORITY. The FINAL §0.7 target (no
  single-node payload-transit bottleneck) is OPEN. Cross-endpoint and
  DNS-trick single-session schemes remain unsupported.

See [roles-and-authority.md](../architecture/roles-and-authority.md) and
[controller-discovery.md](../architecture/controller-discovery.md).
Do not use legacy `node+guest` membership strings to describe a Cloudflare
Worker.

## Host administration and consent — corrected policy

The current source constant `internal/swarm.ToSVersion` is
`tos-2026-11-29`; [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) is the
source-matched policy. Dedicated-host declaration and explicit, durable,
versioned, revocable owner consent remain required. Optional
`--admin-authorized` consent covers the bounded typed project maintenance
actions only (`drain|resume|restart|repair|diagnostic`). It does NOT grant
general OS-root access. General host administration, if needed, remains on
a separate legitimate owner-provisioned authenticated channel outside the
public Swarm protocol. Preserve UAEG; it is not a new node runtime
dependency.

**F32/T21 root-equivalent controller authority is withdrawn.** Do not
implement it, do not migrate ToS to `tos-2026-12-06`, and do not alter
`ToSVersion` unless the operator makes a new explicit, dated decision.
(`tos-2026-12-06` names the WITHDRAWN V7-draft ToS revision that
accompanied root-equivalent authority; the ACTIVE source-matched version
remains `tos-2026-11-29`.)

## Latest repository and CI baseline — V10 session (2026-12-07)

- V10 session start: main `7418125` (V9 docs milestone; green CI).
  The V9 session's repair chain stands: `2dc9d05` (partial push, CI #167
  red) → `b5c8a22` (repair) → `52865f2`/`7418125` (docs). All 11 PRs
  merged; latest release `v1.4.0-beta.3` (from `1c2020e`); VERSION =
  1.4.0-beta.3; the post-release version policy keeps source at beta.3
  until the operator's release-prep commit.
- CI: THREE mandatory jobs as of the V10 push — `build-test`, `scale-lab`
  and the new `v9-lab` (V9 C-1 ECMP netns lab with the official client;
  `V9_LAB_REQUIRE=1`, evidence artifact uploaded). Push trigger on ALL
  branches + pull_request, pinned action SHAs, no `continue-on-error`.
- The V10 documentation re-audit found the V9 milestone's architecture.md
  §6 rewrite was never actually applied (recorded as F38) plus four other
  stale spots — all fixed in the V10 session; the V10b continuation swept
  the REMAINING contradictions to zero (beta.3-not-for-VPS-2 framing in
  CONTRACT §9/README/runbook/START_HERE, T22 line, trust-bootstrap
  caveat, historical banners; see
  report/2026-12-07-v10b-production-beta-execution.md §4).
- V10b continuation chain (every commit green on its exact SHA before
  the next push): `927a349` (v9-lab set -u fix + public diagnosability),
  `253eefc` (resolv.conf symlink root cause — **v9-lab GREEN run
  47855170573: ALL CHECKS PASS, V9-A1..A7 PASS_LAB**), `138c15a`
  (peer-gossip fail-closed without an anchor; run 47856367687 GREEN),
  `df58b9b` (docs sweep), `9cab978` (version-coherence guard) + this
  report's push. A NEW CI step enforces VERSION == daemonVersion.
- MASTER_PROMPT_V8 was never committed (historical); the V9/V10/V10b
  records carry the durable prompt chain.

## Active requirements and gates (V10 view)

| ID | Requirement | Current status |
|---|---|---|
| F30 / T19 | Locator revision/announce/adoption/ack | **PASS_LAB (V7b)**; live on VPS-0 (locator_rev observed 2) |
| F31 / T20 | Guest lifecycle (provisioning, propagation, rollover) | **PASS_LAB (V7b)**; live TRUST_PUB pinned; further Worker deployment operator-optional |
| F33 (V8) | Single-session multi-node distribution within one pinned endpoint | **PASS_REAL (2026-12-07)** — LIVE on the VPS-0 ingress; **INTERMEDIATE** per CONTRACT §0.7; re-proven fresh from the V10 sandbox with the live VPS-1 backend |
| F34 (V8) | Real measured capacity reporting (capacity_dl/ul in signed heartbeats; swarm-derived weights) | **PASS_LAB**; live population observed on VPS-0 (metrics JSONL) |
| F35 (V10) | Trust bootstrap (signer_pub + verified installer pin, fail-closed) | **CLOSED-LAB (V10)** — 107-check installer lab; live VPS-0 serves it after the operator updates the controller |
| T22 | Real VPS-0/VPS-1 qualification before VPS-2 | **COMPLETE (V7b + 6 Dec continuation; PASS_REAL)** — VPS-0 controller + V8 ingress LIVE; VPS-1 read-only |
| T23 | Every pushed commit green on its exact SHA | Restored since `b5c8a22`; V10 session pushes verified from the Actions history (see the v10 execution record §6) |
| V9-A1..A7 | CONTRACT §0.7 acceptance criteria (true distributed payload, no single-node transit) | **PASS_LAB (C-1 ECMP lab, 2026-12-07, CI run 47855170573 @ 253eefc)** — one session, two nodes, node1 38.6GB DL + 96.7GB UL / node2 38.3GB DL + 35.1GB UL, client totals == node sums (no inflation), per-node NIC bounded (no transit), EXIT=0 persisted=false; evidence artifact per run |
| V9-A8 | ≥3 nodes | **NOT_RUN** (2-node lab) — real anycast/L4 pilot = operator paid-dependency decision |
| VPS-2 | Operator-only beta deployment | NOT deployed; requires a NEW signed release (beta.3 predates V8/V9/V10 source) |

## Last recorded infrastructure observations — revalidate before acting

Dated observations (7 December 2026), not claims of current live status:

- **VPS-0 (speedtest.yapsidarussalam.or.id / 125.164.211.195):**
  controller LIVE (V7b) and V8 ingress LIVE — `.env` carries
  `NodeActive=1`, `STS_DISTRIBUTOR_BACKENDS=45.126.249.250:8080`,
  `SPEEDTESTSERVER_METRICS=/var/lib/speedtestserver/metrics.jsonl`; the
  V8 binary was built from merged main (sha256
  `8617cca8be6dfc6f33c80a9697cdfc12406b9e44d961a6b5fce3eb202093e0cd`),
  transferred via UAEG MCP in 40 x 100 KB base64 chunks and verified
  byte-exact; backups: `.env.bak-v8-*` + `bin/speedtestserver.bak-beta3`
  (rollback = restore both + restart). Journal showed
  `NodeActive=1: controller+node registered once` and
  `distribution: enabled (local_weight=1, static_backends=1,
  swarm_derived=false)`. UAEG on 3902 healthy.
- **VPS-1 (45.126.249.250):** parent-repo production daemon untouched
  (read-only; serves as the V8 STATIC BACKEND — it only receives ordinary
  NetGauge connections from the ingress egress IP; zero modifications).
- **V8 live evidence (2026-12-07; recorded from commit `2dc9d05` +
  transcribed in report/2026-12-07-v9-execution.md):** 5 distributed
  official-CLI sessions (official Ookla CLI 1.2.0.84, non-publishing,
  hosts-override) EXIT=0, persisted=false, loss 0.33%; VPS-0 metrics:
  39 measure connections routed remote (DL 15-23 MB/conn, UL ~117
  MB/conn), 38 measure local, 128 control local; VPS-1 independent `ss`
  capture: 7+ concurrent ESTABLISHED connections from the ingress egress
  IP while the client connected ONLY to VPS-0; comparative throughput:
  UL 156 -> 226 Mbps (+45%), DL 486 -> 151 Mbps (ingress-egress bound —
  VPS-0's egress to the client is the smaller pipe; documented, not
  hidden).
- **Cloudflare Guest Worker:** TRUST_PUB pinned to the controller signer
  public key; /discovery serves the signature-verified discovery document;
  discovery-only, no payload.
- **VPS-2:** STC Functional per operator; NOT deployed with this project;
  operator-only deployment.

## Next safe sequence

1. DONE — V10 session: fresh audit, F35 trust bootstrap, F36/F37/F38
   fixes, the C-1 ECMP lab wired into CI, fresh official-client evidence
   (report/2026-12-07-v10-execution.md).
2. DONE (V10b) — `v9-lab` verified GREEN on `253eefc` (run 47855170573,
   ALL CHECKS PASS; two root-cause repairs: the `set -u` crash and the
   resolv.conf write-through-symlink DNS failure). NEXT — sustained green
   on subsequent pushes; prepare the C-1 REAL-pilot proposal (anycast IP
   / provider L4 VIP options + costs — operator decision; C-3 DSR
   remains the documented fallback candidate).
3. Operator gates: cut the new signed release (keypair #5) from a green
   main SHA for VPS-2; update the live VPS-0 controller so it serves
   `signer_pub` (until then the manual STS_TRUST_PUB pin is the
   documented path for node installs).
4. Real-VPS pilots of a validated candidate = operator-authorized
   (UAEG), REAL labels, per-node counters, rollback documented.
5. VPS-2 beta deployment remains the operator's decision (CONTRACT §0.4);
   PRODUCTION_FINAL claims additionally require the §0.7 target.

## Historical V6 record — archival only

Everything below this note is a dated V6 release/session record. Preserve it
as historical evidence, not as the current decision or active implementation
instruction. Any old statement below that treats F32/T21 as a mandatory
root-equivalent Controller authority, uses ToS `tos-2026-12-06`, or calls
VPS-2 BETA_READY is superseded by the canonical correction above. F32/T21
are withdrawn; the current ToS remains `tos-2026-11-29`. Use the current
CONTRACT, START_HERE, corrected V7 prompt and traceability for present work.

## V6 session summary (what was implemented, tested and evidenced)

Executed MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md on branch
`v6/beta-completion`, merged via PR #5 (CI 47575813029 green) + follow-up
main commits (CI green on each):

- **F26** signed install chain (launcher core pins, embedded anchor,
  updater pin, signed-manifest binary verification, root-owned trusted
  manifest, fail-closed everywhere) — lab K1–K9.
- **F27** strict SemVer 2.0.0 updater comparator — 42-case table.
- **F28** pending-until-signed-ack maintenance directives (expiry,
  supersede, idempotent retry across response loss AND restarts,
  durable-application-before-ack with rollback).
- **F29** endpoint admission policy (strict daemon default; loopback lab
  allowance), SSRF-safe probes (no redirects, HTTP 200, dial-time
  resolved-IP guard, bounded concurrency), serialized fail-visible
  durable sequences, honest native-readiness selfHealth.
- **F22 remainder**: restart (graceful, supervisor-gated) + repair
  (bounded checks + report) typed ops; full audit lifecycle
  queued|delivered|applied|expired|superseded.
- **F17**: Guest KV persistence (cold-isolate restore),
  signature-verified publish from ANY authorized node, controller push
  (rate-bounded), node bootstrap consumer (verified last-resort recovery)
  — runtime-tested on real workerd (W1–W10) + Go integration (G1–G3).
- **F23**: 100 REAL daemons — convergence 6.1s (≤120s), recovery 1.5–4.5s
  (≤300s), server CPU-per-byte overhead 0.4% (worst 4.1%, ≤5%), RSS
  13.7MB/daemon; 1000-identity production-path stress p95 3.7ms; measured
  rev-skip optimization. Evidence report/2026-12-05-scale-lab-f23.json.
- Bonus verified defects fixed: CI push trigger (plain YAML string since
  the first CI commit — only PR triggers ever fired), controller+node
  self-record sweeper decay, updater equal-version tamper detection,
  updater release-asset URL (caught by live-URL verification).
- Release signer ROTATED to keypair #4 (templates/release.pub DER SHA-256
  d7f1d31b…01c55); private half off-repo, delivered to the operator with
  the release kit (offline ceremony before production-final remains
  documented and required).
- Version coherence 1.4.0-beta.2 across VERSION/daemon/installers.

Full matrix: report/REQUIREMENT_TRACEABILITY.md; session evidence:
report/2026-12-05-v6-beta-completion.md. All suites green (unit+e2e+race,
94 installer-lab checks, scale lab ALL TARGETS MET twice, workerd runtime
tests, CI green on the exact release commit).

## RELEASE RECORD — v1.4.0-beta.2 (the BETA_READY evidence)

- Tag: `v1.4.0-beta.2` on main **5962783ce4b493ee86883f528e94691f0e5b8971**
  (CI run 47576592798 SUCCESS: build/vet/unit/e2e/race + installer
  K-series/semver lab + guest workerd runtime tests + 100-daemon scale
  lab, all on GitHub runners).
- Assets (13): linux/amd64 + linux/arm64 binaries (CGO_ENABLED=0
  -trimpath, each arch DOUBLE-BUILT byte-identical), .sha256 sidecars,
  per-arch Ed25519-SIGNED manifests, SHA256SUMS, SBOM.spdx,
  BUILD_PROVENANCE.md, release.pub, auto-update.sh, both installers.
- Kit verifications (tools/build-release.sh, all required to pass):
  manifest round-trip (signature + digest) per arch, tamper-negative
  REFUSED, launcher CORE_SHA256 pins == installer/install-core.sh at the
  commit, anchor == templates/release.pub at the commit.
- LIVE-URL byte verification (fetched exactly as an operator, all
  byte-identical to the kit): install-controller.sh, install-node.sh,
  installer/install-core.sh (raw.githubusercontent @ tag),
  speedtestserver-linux-amd64, manifest-linux-amd64.json,
  auto-update.sh (release download URLs).
- LIVE-URL CLEAN INSTALL (real URLs, no lab asset dir): first run
  STATUS=CONFIG_REQUIRED exit 10 (config-first; nothing installed);
  after operator edits + `--accept-terms`: binary verified against the
  Ed25519-SIGNED manifest, updater installed with the sha256 pin
  verified from the release asset URL, trust anchor installed from the
  embedded (pinned) value, health OK, native HI→HELLO OK,
  STATUS=NATIVE_READY_PENDING_ENROLLMENT exit 0; idempotent rerun: no
  restart, signed-manifest revalidation, exit 0. Signed updater against
  the LIVE manifest: "already at 1.4.0-beta.2" exit 0 (equal-version
  no-op with digest verification).
- OFFICIAL UNMODIFIED OOKLA CLI evidence (client 1.2.0.84,
  sha256-verified, non-publishing runs per the parent runbook —
  results.speedtest.net mocked to loopback; persisted=false verified):
  - LIVE VPS-1 (registered network ID 75239; server IDs mocked to
    45.126.249.250 per the operator's runbook): 66281 → EXIT=0,
    454.3/166.8 Mbps, ping 64.3ms, loss 0.39%; 48532 → EXIT=0,
    475.5/166.7 Mbps, ping 64.4ms.
  - LOCAL CANDIDATE (THIS repo's v1.4.0-beta.2 binary on 127.0.0.1:8080,
    server ID 66281 mocked to loopback): EXIT=0 twice — 102.9/46.3 Gbps
    and 97.0/45.8 Gbps (loopback), loss 0.33–0.42%. Direct proof the
    candidate's native plane serves genuine official clients.
- INCIDENT (honest, resolved): the first cut of the tag (created and
  deleted within minutes, ZERO downloads/consumers) fetched the updater
  from a wrong URL (templates/ path); the live-URL installation
  verification caught it; fixed (release asset URL), release re-cut from
  5962783 and fully re-verified. tools/release-pin.sh was also made
  idempotent (the placeholder-based version silently no-op'd on re-runs).

## Infrastructure state (read-only observations, 2026-12-06)

- VPS-1 (45.126.249.250): live and serving; :8080 answers the native
  surface (parent implementation, registered ID 75239). Official-CLI
  sessions above prove it end-to-end. NOT modified.
- VPS-0 (speedtest.yapsidarussalam.or.id): :8080 answers 404 on
  /swarm/v1/discovery (Go default mux) — a service listens but THIS
  project's controller is NOT deployed there yet. OPERATOR PREREQUISITE
  for BETA_DEPLOYED: install the controller on VPS-0 with the verified
  command below (the planned seed), then export the signer public key
  for the node operators (README documents the path).
- Cloudflare guest: **DEPLOYED LIVE (2026-12-06, additive only)** at
  https://speedtestserver-guest.lumajangnetworks.workers.dev (workers.dev
  route; ZERO zone/DNS changes — the registered
  speedtest.lumajangnetworks.my.id record untouched, DNS-only). KV
  namespace `speedtestserver-guest` (id 4f124602…) bound as SWARM_KV;
  SWARM_ORIGIN pre-set to the planned VPS-0 controller
  (http://speedtest.yapsidarussalam.or.id:8080). Live verification:
  /healthz reports guest v3, kv_bound=true, origin_configured=true;
  /discovery answers the honest 503 (no controller deployed yet);
  /publish is REFUSED fail-closed (no anchor pinned). Remaining operator
  step once VPS-0's controller is deployed: set the TRUST_PUB var to the
  controller signer hex (from /var/lib/speedtestserver/
  controller_signer.json — the public half of the "priv" field, last 64
  hex chars) with one API call or `wrangler secret put`-equivalent; the
  guest then auto-serves the verified signed discovery documents
  (TTL-bounded origin refresh). The worker was deployed with the
  operator-provided scoped credential; no tokens live in the repo.

## Historical beta.2 install examples — HOLD / DO NOT EXECUTE (superseded by V7)

The commands below are placeholders until V7 closes F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn),
VPS-0/VPS-1 validation completes, a new release is signed, and its URLs
are verified. Do not substitute beta.2.

Controller (VPS-0):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-controller.sh | bash
# edit /opt/speedtestserver/.env (STS_CONTROL_TOKEN, STS_ADVERTISE_ENDPOINT)
# rerun the SAME command with --accept-terms
```
Node (VPS-2):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-node.sh | bash
# edit /opt/speedtestserver-node/.env (NodeName/NodeAddress/NodeCity/
#   NodeProvince/NodeCountry, STS_MASTER_API=https://speedtest.yapsidarussalam.or.id:8080,
#   STS_ADVERTISE_ENDPOINT=http(s)://<vps2-host>:8080, STS_TRUST_PUB=<from VPS-0 operator>)
# rerun the SAME command with --accept-terms (ToS tos-2026-11-29)
```
Prerequisites: inbound TCP+UDP 8080 only; outbound DNS/HTTPS; consent via
--accept-terms; rollback = rerun the previous release's command
(anti-rollback override STS_ALLOW_ROLLBACK=1 only for explicit recovery).

Acceptance checklist (operator manual acceptance, CONTRACT §0.4): network
auto-learning (controller/node/Guest exchange without manual registry
editing), same identity across restart, native official-CLI/Host-Tester
results, controller inventory/health, P2P/outage/IP-change recovery,
typed maintenance drain/resume/restart/repair + audit, no unexpected open
ports, crash-restart vs intentional stop, UAEG non-interference, 7-day
soak. PRODUCTION_FINAL only after these pass on the SAME functional
release; defects → fix + new beta.

## Post-release follow-up on main (2026-12-06, after the beta.2 tag)

- CI push trigger repair immediately exposed a latent test race in
  TestHeartbeatSeqDurableAcrossRestart (the cancelled agent's in-flight
  allocation fires its hook after cancel()); de-flaked deterministically
  (quiescence wait; test-only change, no product impact).
- F23 follow-up: the rev-skip optimization was COMPLETED on the SYNC loop
  (heartbeat+gossip already skipped identical revisions; sync did not —
  visible as CPU/byte overhead on faster hosts like the GitHub runner),
  and the A/B verdict metric moved to phase-aggregated scheduler-tick
  accounting (per-round schedstat sums are non-monotonic under thread
  churn). Local scale lab with both: server CPU/byte 0.109 vs 0.106
  ms/MB (overhead -3.5%, target ≤5%) — ALL TARGETS MET; CI on main
  HEAD 064caa0 GREEN (both jobs).
- These are POST-RELEASE improvements on main: the v1.4.0-beta.2 release
  tag stands at 5962783 with its own green CI (47576592798); the
  improvements ship in the next beta or via the signed update channel
  after operator acceptance (CONTRACT §0.4: promote the SAME functional
  implementation the operator accepted; a version/signing-metadata-only
  refresh after acceptance is the documented path).

## Remaining gates (all operator-only; none silently waived)

1. VPS-0 controller deployment (prerequisite above) + authorized
   validation.
2. VPS-2 deployment + manual acceptance (the production beta window,
   incl. the 7-day soak).
3. Real-host authorization evidence for typed maintenance
   (MANAGED_READY not claimed).
4. Official-client acceptance runs from the deployed nodes (hosts-override
   runbook; the sandbox evidence above is real but lab-originated).
5. Offline root-of-trust ceremony for the release signer before
   production-final promotion.
6. Set the deployed guest's TRUST_PUB anchor after the VPS-0 controller
   exists (one var update; see the infrastructure section above).
7. SLSA provenance attestation + full reproducible-build program
   (deterministic builds + SBOM + provenance ARE shipped).

## Latest operator decision and verified checkpoint — 6 December 2026

Root [CONTRACT §0](../../CONTRACT.md) (cd3912a) and [README](../../README.md)
(c7f5da5) lock original architecture, official unmodified Ookla client
only, automatic transitive sharing, any-authorized-node Guest Discovery,
cooperative native serving, and deployment-defined production beta.
[MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md)
(494719e) is the latest execution contract; V5 technical findings and
all non-conflicting gates remain mandatory. The V6 session closed its original lab implementation scope and published
beta.2. The 6 Dec operator clarification adds F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn); current
VPS-2 verdict is NO-GO until those gaps, live VPS-0/VPS-1 validation and
green CI are complete. BETA_DEPLOYED starts only when the operator deploys
VPS-2 with the new verified release.

## Post-PR#4 independent audit / V5 handoff (30 November 2026 WIB)

**Latest execution contract (V5):** [MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) — read in full before work. Includes the post-PR#4 audit and F26–F29; preserves V4 acceptance criteria. Publication alone is NOT completion. (All V5 blockers were closed by the V6 session — see the record above.)

Source audit baseline f009728ab72a8f1716f16e97e9855f275a0000eb; main CI run 46349739312 green, PR #3/#4 merged. Latest public release still v1.3.0 at audit; v1.4.0-beta.1 kit reported built from 7502568 but not published or independently verified. F17/F20/F22/F23 remain incomplete; new F26 (unsigned first install/bootstrap), F27 (SemVer beta-to-final comparator), F28 (maintenance ack/retry), F29 (endpoint security/native health/durable concurrency) require closure. (CLOSED by V6.) The older statement below that publication is the sole operator-gated step concerns the old kit only, not the complete product gate. V5 instructions committed at 89b0b7bace82711ee5d6caee6540752273ef5ff9.

## Latest operator decision (unchanged, binding)

VPS-2 must receive a feature-complete production beta, not an incomplete
implementation. Manual acceptance on the same beta plus remaining
real-world gates determines production-final promotion. Read
[PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md).
VPS-2 is NOT deployed; operator-only after the beta gate. (The beta gate
is now MET — v1.4.0-beta.2.)

## Baseline and refs (V6 session)

- main = 5962783ce4b493ee86883f528e94691f0e5b8971 (tag v1.4.0-beta.2)
- PR #5 (v6/beta-completion) merged at fe6c70f; follow-ups: e9a3989
  (build-release tool), 2564248 (lab-output cleanup), b96d1db (updater
  release-asset URL fix + repin), 5962783 (idempotent release-pin +
  repin). CI green on each; final CI 47576592798.
- Release: https://github.com/smahud/SpeedtestServerSwarm/releases/tag/v1.4.0-beta.2
- Scale-lab evidence: report/2026-12-05-scale-lab-f23.json
- Session evidence: report/2026-12-05-v6-beta-completion.md
- Release-signing kit (keypair #4 private half + instructions): handed to
  the operator via the agent's sandbox deliverables; keep OFFLINE and
  OFF-repo; rotate via offline ceremony before production final.

## Required checkpoint schema fields (V6 end)

- Timestamp: 2026-12-06 WIB.
- Main/working SHA: main = 5962783 (tag v1.4.0-beta.2), CI 47576592798.
- Requirements changed: none (no operator authority changes; CONTRACT §0
  untouched as target, implementation sections synced).
- Completed work: F26, F27, F28, F29, F22-remainder, F17, F23 + CI repair
  + sweeper fix + release v1.4.0-beta.2 (built, signed, published,
  live-URL verified, clean-installed, updater-verified, official-CLI
  evidenced).
- Open F/T IDs: none open in lab scope; T13 (real multi-VPS + soak),
  T15-admin-path, T17-real-host, T18-diagnostic remain operator-gated;
  F20 ceremony remainder (offline root, SLSA, reproducible program)
  operator-gated.
- Tests/environment: sandbox go1.23.12/amd64 (2 CPU, 4 GiB) + GitHub
  runners (ubuntu-latest); full suite, race, 94-check installer lab,
  workerd runtime tests, scale lab (twice ALL TARGETS MET).
- Limitations: LAB evidence except the official-CLI runs (real client,
  real VPS-1 network + real local candidate process); no real systemd
  host evidence yet (VPS-2 deployment provides it).
- Operator-only tasks: VPS-0 controller install, VPS-2 install + manual
  acceptance + soak, real-host typed-maintenance authorization evidence,
  official-client acceptance from deployed nodes, offline root ceremony,
  optional live guest deployment.
- Deployment/rollback: none by the agent (no VPS touched; no UAEG
  access; CF zone untouched).
- README/CONTRACT changes: synced (signed install chain, full typed ops,
  guest, config table, verified beta URLs).
- GO/NO-GO: **BETA_READY — GO for operator VPS-2 deployment.**
  BETA_DEPLOYED and PRODUCTION_FINAL follow the operator's acceptance
  per CONTRACT §0.4.

---

# Historical checkpoints below (pre-V6; superseded where they conflict)

## Release kit status (2026-11-30, post-merge of PR #4 at `7502568`) — SUPERSEDED by v1.4.0-beta.2

The v1.4.0-beta.1 kit (from 7502568) was NEVER published and is
superseded by v1.4.0-beta.2. Do not publish or use it.
