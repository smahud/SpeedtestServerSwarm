> **BINDING OPERATOR CORRECTION — 2026-12-09:** This document is subordinate to [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md). All earlier statements below that describe manual per-node approval, optional/standalone membership, VPS-1 as external/read-only/static backend, typed-maintenance-only Controller access, optional Guest-only cache, or lack of root-equivalent Controller authority are superseded and must not guide implementation. Current binding rule: install + explicit ToS acceptance automatically joins every project VPS/server to the Swarm; decline aborts. Controller has full root-equivalent remote administration authority over all accepted members. VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + Guest provisioner; VPS-2 and later installs auto-join. Guest is a shared signed metadata/discovery bridge. One official-client session to VPS-1 must eventually receive direct DL and UL payload from multiple physical nodes without a mandatory single-node payload relay. See amendment for complete semantics. This notice establishes precedence; it does not falsely claim that all detailed text below has already been rewritten.

---

# Start here — SpeedtestServerSwarm agent continuity

This is the mandatory entry point for every new coding-agent session,
regardless of model, vendor or toolchain. No ChatGPT memory or prior chat
history is required. The repository documents are the durable project
context.

## 1. Authority order — read before doing anything

1. [`CONTRACT.md`](../../CONTRACT.md) — the binding product, security,
   role, trust, acceptance and evidence contract.
2. [`README.md`](../../README.md) — user-facing behavior, installation,
   current hold and implementation summary.
3. [Canonical roles and authority](../architecture/roles-and-authority.md)
   — exact meanings of Master Controller, Master Discovery, Swarm Node,
   Swarm Agent and Cloudflare Guest Discovery Worker.
4. [Controller identity and discovery](../architecture/controller-discovery.md)
   — mutable controller locator, signed re-announcement, Guest recovery
   and current implementation gaps.
5. [`CURRENT_STATE.md`](CURRENT_STATE.md) — latest exact repository SHA,
   CI status, evidence, live-infrastructure observations and blockers.
6. [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md) —
   requirement IDs and LAB/REAL/BLOCKED/NOT_RUN evidence.
7. [V6a execution record](MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md)
   — what the V6a stabilization milestone (docs unification, CI all-branch
   coverage, flaky-test root cause) actually did, with exact SHAs and CI
   run IDs; the pre-V7 stabilization baseline.
8. [V9 execution prompt/record](MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md)
   — historical: contract-first audit, the documentation correction
   milestone, and the true-distributed-payload target (CONTRACT §0.7)
   with its acceptance criteria.
9. [V10 execution record](MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md)
   — the ACTIVE execution record: production-beta mandate, the trust
   bootstrap (§6.4), the live-endpoint template correction (§6.6), the
   V9 C-1 ECMP lab in CI, and the operator-gated remainder.
10. [V8 architecture](../architecture/single-session-distribution.md)
    and [V9 data-plane research](../architecture/distributed-data-plane-research.md)
    — the INTERMEDIATE V8 distribution implementation (live-proven
    PASS_REAL, ingress-relay bound) and the open V9 investigation
    (C-1 lab operational in CI).
11. [V9 documentation audit](../../report/2026-12-07-v9-documentation-audit.md)
    — the contradiction matrix, document hierarchy and status-label
    definitions that keep every canonical document consistent.
12. [V7B execution record](MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md)
    — COMPLETED (F30/T19 + F31/T20 closure, BETA_READY, VPS-0 LIVE);
    historical record of the pre-V8 baseline.
13. [V7 execution prompt](MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md)
    — SUPERSEDED by V7B; execution instructions, interpreted only under
    the current CONTRACT and canonical architecture documents.
14. [`TERMS_OF_SERVICE.md`](../../TERMS_OF_SERVICE.md) and
    [`SECURITY.md`](../../SECURITY.md) — owner consent, administration
    boundary and security rules.

If any prompt, code comment, report or historical document conflicts with
CONTRACT or the canonical role glossary, stop and resolve the conflict
before implementation. Do not silently choose the newest-sounding wording.

## 2. Canonical architecture — non-negotiable

**One Master Controller on VPS-0, zero or more native Swarm Nodes on VPS
hosts, and zero or more Guest Discovery Workers running on Cloudflare.**

- Master Controller = the single Swarm policy/administrative authority.
- Master Discovery = the signed discovery API served BY the Controller;
  it is not a separate VPS or second controller.
- Swarm Node = VPS running native Ookla-compatible measurement service
  and Swarm Agent.
- Guest Discovery Worker = external Cloudflare Worker, not a VPS, node,
  daemon role, controller replica, administrator or measurement proxy.
- One Guest Worker may be shared by all nodes. The VPS/operator that
  provisions it does not own it exclusively.
- Guest deployment is optional, but installer-driven provisioning,
  approval, automatic signed Guest-list propagation, origin rollover and
  recovery are required product capabilities. They are CLOSED at lab
  level by V7b (CONTRACT §0.3; workerd W1–W16 + real-daemon suites);
  live Worker deployment remains operator-optional.
- Cloudflare deployment credentials are provisioning-only and never
  shared through gossip or stored in the Worker.
- Guest has no signing key, admin authority, policy authority, enrollment
  authority, host/root credentials or measurement payload.
- Native measurement is performed by VPS nodes; the Controller, peers
  and Guest Workers never relay measurement payload AS AUTHORITY.
  Single-session multi-node distribution WITHIN one pinned endpoint IS in
  the product target (CONTRACT §0.6): implemented, live-proven
  PASS_REAL, INTERMEDIATE. The FINAL target (CONTRACT §0.7: actual
  DL/UL payload on multiple physical nodes, no single-node
  payload-transit bottleneck) is OPEN. Cross-endpoint and DNS-trick
  single-session schemes remain unsupported.

Do not call a Guest Worker a “guest node”, “node+guest server” or a
Controller. Historical/internal `node+guest` membership strings do not
describe a Cloudflare Worker and are not deployment instructions.

## 3. Host administration and ToS — do not regress policy

The current source constant `internal/swarm.ToSVersion` is
`tos-2026-11-29`. The current ToS must match it.

Dedicated-host declaration and explicit, durable, versioned, revocable
owner consent are required. The separate `--admin-authorized` flag is
optional consent for the implemented bounded typed project-maintenance
actions only (`drain|resume|restart|repair|diagnostic`). It does NOT grant
general OS-root access.

General host administration, if needed, remains on a separate legitimate
owner-provisioned authenticated channel outside the public Swarm protocol.
Preserve UAEG and existing host services; UAEG is not a runtime dependency
for new nodes. No generic remote shell, arbitrary command execution,
shared root password or peer/Guest administrative authority.

**F32/T21 root-equivalent controller authority is withdrawn. Do not
implement it, do not change ToS to `tos-2026-12-06`, and do not change
`ToSVersion` unless the operator makes a new explicit, dated decision.**

## 4. Current delivery gates

- V9 target (CONTRACT §0.7, 2026-12-07): true distributed payload —
  OPEN acceptance gate, status INVESTIGATION
  (docs/architecture/distributed-data-plane-research.md; nothing
  validated). V8's ingress-relay is the INTERMEDIATE milestone and may
  never be presented as final. NO-GO for §0.7 until real multi-node
  DL/UL evidence without single-node payload transit is recorded.
- F33 (V8, 2026-12-07): single-session multi-node distribution —
  implemented, deployed LIVE on the VPS-0 ingress (NodeActive=1,
  static backend VPS-1:8080, metrics JSONL), official-client proof
  PASS_REAL recorded in report/2026-12-07-v9-execution.md. Aggregate
  throughput is bounded by the ingress egress pipe (documented,
  not hidden).
- CI note (2026-12-07): main `2dc9d05` was pushed with a broken build
  (CI run #167 red — a partial push left server.go and the tests on the
  old distributor API); repaired by the V9 session commit `b5c8a22`.
  Revalidate CI from the Actions history, never from a commit message
  alone.
- F30/T19: CLOSED at lab level by V7b (durable independent
  `locator_revision`, operator Change/Force Re-announce with mandatory
  preflight, all-ingress locator adoption, bounded direct push, signed
  ack, truthful coverage; 12 real-daemon migration tests + a 100-daemon
  scale-lab migration phase, all green).
- F31/T20: CLOSED at lab level by V7b (signed Guest-list propagation,
  Worker origin rollover + full consumer validation + fail-closed without
  anchor on real workerd W1-W16, authenticated Guest registration route,
  optional installer provisioning with local-only credentials).
- BETA_READY gates are CLOSED (6 Dec continuation session): signed
  v1.4.0-beta.3 published from green main `1c2020e`; VPS-0 controller
  LIVE and verified; VPS-1 read-only qualification complete; Guest
  TRUST_PUB pinned/verified; VPS-2 handoff kit live. VPS-2 deployment
  remains operator-only, after which manual acceptance + 7-day soak
  apply.
- T22: qualify VPS-0 and VPS-1 with operator-authorized credentials before
  VPS-2; protect VPS-1 and UAEG, default VPS-1 to read-only. VPS-1
  read-only qualification is COMPLETE (real official Ookla CLI,
  non-publishing, EXIT=0). VPS-0 deployment is COMPLETE (controller LIVE
  since 6 Dec; V8 distribution ingress LIVE since 7 Dec — PASS_REAL,
  INTERMEDIATE label; see CURRENT_STATE).
- T23: every pushed commit must trigger CI and reach GREEN on that exact
  SHA before the next milestone (V6a repaired the push filter to all
  branches `["**"]`; every V7b commit has a green run). Do not
  reintroduce branch filters, `continue-on-error` or any CI bypass.
- VPS-2 is operator-deployed only, after BETA_READY. It has NOT been
  deployed with this project.
- Published `v1.4.0-beta.3` is NOT the VPS-2 deployment release either
  (V10: it predates the V8/V9/V10 source; a NEW signed release from a
  green main SHA is required — CONTRACT §9). Current main HEAD
  and CI verdict are in CURRENT_STATE; do not infer readiness from the
  published tag or prior V6 lab results.

F32/T21 are withdrawn and excluded from active implementation gates.
Retain T01–T20 and T22–T23, F01–F31 and all non-conflicting V2–V6
requirements/evidence.

## 5. Historical context and execution records

- [V6 completion prompt](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md):
  preserve its tested source and lab evidence; it is historical execution
  context, not authority to override the current contract.
- [V5 prompt](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) and
  [V4 target](ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md): retain all
  non-conflicting acceptance, least-privilege, installer, security and
  enterprise-readiness requirements.
- [VPS-2 beta execution target](PRODUCTION_BETA_VPS2_EXECUTION.md):
  operator-only deployment and acceptance requirements.
- [Operator milestone](OPERATOR_MILESTONE_2026-12-01.md): VPS-1 reported
  official Ookla F-Node ID 75239; VPS-2 STC Functional, not deployed.
- [V6 evidence report](../../report/2026-12-05-v6-beta-completion.md) and
  [scale evidence](../../report/2026-12-05-scale-lab-f23.json): preserve
  the measured LAB results with their exact environment and limits.
- V2–V6 prompts and old audit handoffs are historical records. Do not
  rewrite them to make history appear different; apply current corrections
  here, in CONTRACT, README, architecture, V7 and traceability.

## 6. Session discipline

- Re-fetch actual main HEAD, branches, tags, PRs, releases and CI. Never
  trust a stale checkpoint or previous agent's success claim.
- Inspect existing implementation/tests before coding; preserve unique
  merged work. No force-push, blind branch deletion or duplicate subsystem.
- Keep Go, one binary, systemd, existing file-backed state, two installer
  entrypoints/common core, one signed updater, bounded gossip and one
  Controller authority. No over-engineering or unrelated architecture.
- Distinguish TARGET, IMPLEMENTED, PASS_LAB, PASS_REAL, PARTIAL, FAIL,
  BLOCKED and NOT_RUN. A Worker unit test is not live Cloudflare proof;
  a lab daemon is not a real VPS; CI green is not production acceptance.
- Fix the exact failing test/CI cause; never rerun until lucky. Every
  pushed commit requires a green run on its exact SHA before the next
  logical milestone.
- Do not change source/config/deploy VPS-0, VPS-1, VPS-2, Cloudflare zones,
  DNS, firewall or unrelated services without explicit authorization.
  VPS-1 defaults read-only; VPS-2 deployment belongs to the operator.
- Never put passwords, private keys, tokens, cookies, raw environment
  files, exact private physical addresses or sensitive logs in GitHub,
  prompts, reports, screenshots or final output.
- Update CONTRACT, README, relevant architecture, CURRENT_STATE and
  traceability with verified changes. Keep this file as the first entry
  point so a new agent can continue without external chat history.
