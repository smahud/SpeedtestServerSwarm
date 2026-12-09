> **HISTORICAL / SUPERSEDED — 2026-12-10:** V10 is retained as a dated Production Beta handoff and execution record. It is not an active prompt. Its statements that root-equivalent authority is withdrawn, VPS-1 remains an external/read-only reference, Guest is optional/cache-only, or NodeActive is an operator-only opt-in are superseded by the operator-approved Amendment 2026-12-09. The current execution prompt is [MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md](MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md). Do not execute V10 as written.

---

> **BINDING OPERATOR CORRECTION — 2026-12-09:** This document is subordinate to the operator-approved architecture amendment at docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any older description of VPS-1 as external/static/read-only, Controller typed-maintenance-only, per-node manual approval, optional Guest, or permanent standalone membership is superseded. Install + explicit acceptance automatically joins every project installation; Controller has full root-equivalent remote administration authority over accepted members; VPS-0 and VPS-1 are both native members; VPS-1 provisions shared Guest Discovery; VPS-2 and later installs auto-join. The data-plane acceptance target is one unmodified official client session to VPS-1's registered endpoint with direct actual DL and UL contribution from multiple physical nodes and no mandatory single-node transit relay. Do not confuse historical V8 ingress relay or namespace labs with final physical acceptance. See the amendment for complete binding semantics.

---

# MASTER PROMPT V10 — Production Beta VPS-2 execution (durable record)

Date: 2026-12-07 (WIB). Operator decision record for the V10 session;
the binding interpretation of every item below lives in
[CONTRACT.md](../../CONTRACT.md) (§0.4, §0.6, §0.7 and the V10 notes in
§3/§7). Credentials are NEVER recorded here (they travel only through
operator-controlled channels per the security rules).

## 1. Mandate

Bring the repository to **PRODUCTION BETA READY** for the **VPS-2**
deployment and real-world validation: continue from the actual repository
state (audit baseline main `7418125`, 2026-12-07), do not redo finished
work, no over-engineering, fastest correct path. The priority is the
critical path until VPS-2 is a real Swarm member and ONE unmodified
official client session is served by multiple physical nodes with real
DL/UL payload contribution — the CONTRACT §0.7 target (V9), with the V8
ingress-relay as the working INTERMEDIATE fallback that must never be
presented as final.

## 2. Operator instructions implemented in the V10 session

1. **Trust bootstrap (master prompt §6.4).** A managed Swarm Node must
   always obtain the controller signer trust anchor through a verifiable
   path; the anchor may not remain a commented-out template line; nodes
   fail closed when the bootstrap is invalid; the release-signing key and
   the controller identity key are never mixed; no unnecessary operator
   config burden. → IMPLEMENTED: `signer_pub` in the signed discovery
   envelope (internal/control/api.go) + installer
   `bootstrap_trust_anchor` (manual key > verified fetch with signature/
   locator/expiry checks + printed fingerprint > CONFIG_INVALID
   fail-closed). CONTRACT §3/§7 carry the dated notes. Lab L4 + B-series
   (installer lab) prove the pin and all fail-closed negatives.
2. **Controller endpoint reality (master prompt §6.6).** The live VPS-0
   control plane serves HTTP on 8080 (verified 2026-12-07; its own signed
   discovery advertises `master_api: http://…:8080`); templates must not
   ship an https:// URL the live endpoint cannot serve. → FIXED in
   templates/env.node, templates/env.controller, .env.example with a
   dated switch-to-https note.
3. **V9 data-plane investigation (master prompt §4.3 / CONTRACT §0.7).**
   Evaluate candidates experimentally, not theoretically; lab first,
   official unmodified client, per-node independent counters, honest
   labels. → The C-1 (anycast/ECMP VIP) candidate now has a reproducible
   netns lab with the official client in CI
   (`tests/v9/ecmp-lab.sh`, job `v9-lab`); C-3 (DSR family) remains
   unimplemented pending C-1 verdicts; see
   [distributed-data-plane-research.md](../architecture/distributed-data-plane-research.md).
4. **Real official-client testing against the live fleet.** The operator
   directed hosts-override testing of the official CLI against the live
   servers (server IDs → 45.126.249.250 / VPS-0). → Fresh PASS evidence
   recorded in [report/2026-12-07-v10-execution.md](../../report/2026-12-07-v10-execution.md):
   baseline VPS-1 session, and a distributed session with the sandbox
   ingress + live VPS-1 backend (per-node DL+UL attribution).
5. **Repository hygiene.** Accidental committed binaries are defects. →
   The 9.9 MB root `scalelab` binary removed from the index;
   `.gitignore` broadened (F37).

## 3. Binding constraints (unchanged)

- Official unmodified Ookla clients only (CONTRACT §0.1); no result
  manipulation; non-publishing procedures for candidate testing.
- One Master Controller (VPS-0), Swarm Nodes on VPS hosts, optional
  Cloudflare Guest Discovery Worker (shared, discovery-only).
- VPS-0/VPS-1 are protected: no destructive changes without explicit
  operator authorization; VPS-2 mutates only after operator
  authorization; UAEG untouched; credentials never in the repo/logs.
- ToS `tos-2026-11-29`; F32/T21 root-equivalent authority WITHDRAWN —
  never re-implement; `--admin-authorized` covers only the bounded typed
  set drain|resume|restart|repair|diagnostic.
- Every pushed commit green on its exact SHA (T23); no CI bypasses, no
  `continue-on-error`, no skipped checks; fix root causes.
- No release may be cut without the operator-held signer keypair #5
  (fingerprint in CONTRACT §9); never mint a new private key in an agent
  sandbox; offline rotation ceremony before production-final.
- 8080 is the only mandatory inbound Swarm port; installer UX stays
  config-first, two files, same command rerun.

## 4. Session state (V10 + V10b continuation, 2026-12-07 — what the next session inherits)

- Baseline at V10 session start: main `7418125` (V9 docs milestone), all
  11 PRs merged (squash), release `v1.4.0-beta.3` (does NOT contain V8
  source). The V10 session delivered F35 trust bootstrap, F36 endpoint
  templates, F37 binary hygiene, F38 documentation re-sync, the V9 C-1
  ECMP lab + CI job, fresh official-client evidence.
- Delivered by the V10b continuation (report/
  2026-12-07-v10b-production-beta-execution.md; every commit green on
  its exact SHA):
  - `927a349` v9-lab `set -u` crash fixed + public-annotation
    diagnosability (adopted the interrupted session's uncommitted work).
  - `253eefc` resolv.conf write-through-symlink DNS root cause fixed →
    **v9-lab GREEN end-to-end (run 47855170573): ALL CHECKS PASS —
    V9-A1..A7 PASS_LAB** (one official session: node1 38.6 GB DL +
    96.7 GB UL, node2 38.3 GB DL + 35.1 GB UL, client totals == node
    sums, per-node NIC bounded, EXIT=0, persisted=false, rollback OK).
  - `138c15a` peer-gossip fail-closed without a trust anchor (security
    correction; v10_failclosed_test.go; run 47856367687 GREEN).
  - `df58b9b` documentation zero-contradiction sweep (beta.3 is NOT the
    VPS-2 release — a NEW signed release is required; T22 COMPLETE;
    trust-bootstrap live-VPS-0 caveat; historical banners).
  - `9cab978` version-coherence guard (build-release.sh refuses
    VERSION != daemonVersion; CI step enforces it).
  - VPS-1 official-client campaign (operator mock server list ->
    45.126.249.250): 74964/61853/48532 all EXIT=0 non-publishing
    (PASS_REAL reference-path evidence; VPS-1 untouched).
- Still open (honest):
  - V9 §0.7: A1..A7 PASS_LAB but §0.7 overall stays OPEN/NO-GO until a
    REAL pilot (anycast/L4 VIP — operator paid-dependency decision; C-3
    DSR fallback) + V9-A8 (≥3 nodes). V8 stays the live INTERMEDIATE
    fallback on the VPS-0 ingress.
  - VPS-2 deployment: operator-only, from a NEW signed release cut with
    keypair #5 (beta.3 predates V8/V9/V10 source). The private half is
    NOT in the agent sandbox — the operator provides it or runs the
    signing step; never minted in-session.
  - Live VPS-0 controller does not yet serve `signer_pub` (pre-V10
    binary, verified live 2026-12-07): updating VPS-0 is operator-gated;
    manual STS_TRUST_PUB remains the documented path until then.
  - Real-host systemd reboot/crash soak, typed-maintenance real-host
    authorization evidence, offline signer rotation ceremony, SLSA
    provenance — all operator-gated (CONTRACT §9).

## 5. Next-session entry point

Read [START_HERE.md](START_HERE.md) → CONTRACT (§0.6/§0.7 + V10 notes)
→ [report/2026-12-07-v10-execution.md](../../report/2026-12-07-v10-execution.md)
→ CURRENT_STATE →
[distributed-data-plane-research.md](../architecture/distributed-data-plane-research.md).
Then: verify the `v9-lab` CI evidence on the latest main SHA; if green
and stable, prepare the C-1 real-pilot proposal (provider options +
costs) for the operator; otherwise fix the lab at the root cause. VPS-2
deployment proceeds only from the operator's signed release and explicit
authorization.
