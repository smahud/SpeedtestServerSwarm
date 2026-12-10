> **HISTORICAL EXECUTION EVIDENCE — NOT CURRENT POLICY OR EXECUTION INSTRUCTIONS (2026-12-10).** This report records source, tests, infrastructure and policy at its original date. Preserve its claims as historical evidence only. Current binding policy is Architecture Constitution v1.2, `CONTRACT.md`, `TERMS_OF_SERVICE.md` (`tos-2026-12-10`), `OPERATOR_DECISION_BASELINE_2026-12-10.md` and `START_HERE.md`. Any older ToS/consent, Controller authority, enrollment or installer statements are superseded. Do not execute commands copied from this report without revalidation and explicit deployment authorization.

---

# V9 documentation audit — contradiction matrix and hierarchy correction

Date: 2026-12-07 (WIB). Session: MASTER PROMPT V9 (first milestone:
documentation correction, BEFORE any production code change).
Audited main HEAD: `2dc9d054d29c505a68349bc12e79965fc9722c9d` (matches
the operator's stated audited HEAD). Repo state verified live: 11 merged
PRs (latest #11, v8 single-session distribution, squash `40aeebe`),
13 branches, latest release `v1.4.0-beta.3` (published from `1c2020e`,
6 Dec), VERSION = 1.4.0-beta.3, CI = 2 jobs (build-test, scale-lab) on
push of ALL branches + pull_request.

## 1. Audit method

Complete reads: CONTRACT.md, README.md, START_HERE.md, CURRENT_STATE.md,
all docs/architecture/* (7), all docs/operations/* (4), all
docs/research/* (4 + ssl-props dir), docs/validation/swarm-baseline.md,
docs/learning_module/SOURCES.md, report/REQUIREMENT_TRACEABILITY.md,
report/FINAL_SWARM_READINESS.md, report/phase-a.md, report/phase-b.md,
report/2026-11-29-v4-phase-a.md, report/2026-11-29-v4-phase-b.md,
report/2026-12-05-v6-beta-completion.md,
report/2026-12-06-v7b-execution.md,
report/2026-12-06-v7b-continuation-controller-live.md,
report/2026-12-07-v8-single-session-distribution.md, the V5/V6/V6A/V7/
V7B context prompts, the 2026-11-29 audit handoff and session handoff,
the operator milestone and VPS-2 execution target, plus the current
implementation (internal/native/distributor.go in full;
cmd/speedtestserver/distribution.go; ws.go/ws_test.go existence;
.github/workflows/ci.yml; .env.example; templates/).

The V2/V3/V4 prompt archives were not re-read line-by-line this
session; their role is historical and their binding decisions are
cross-verified through the audit handoff (which records the V2-era
pooling prohibition) and the later prompts that quote them. This scope
note is recorded honestly rather than glossed.

## 2. Document hierarchy (binding, resolves all conflicts)

1. **CONTRACT.md** — binding invariants, targets, acceptance. Wins over
   everything below. Target-vs-implementation labels live here (§0).
2. **README.md** — accurate user-facing product description; must agree
   with CONTRACT.
3. **docs/context/START_HERE.md** — mandatory new-agent entry point;
   authority read order.
4. **docs/context/CURRENT_STATE.md** — actual current repository and
   operational state (dated; must be revalidated live).
5. **docs/architecture/*, docs/operations/*, docs/research/*,
   docs/validation/** — implementation-neutral technical contracts,
   runbooks and dated evidence. Must carry implementation-status
   qualifiers, never unqualified readiness claims.
6. **docs/context/MASTER_PROMPT_*.md and report/*.md historical
   records** — evidence and history only. Never conflicting authority.
   Older statements are read as dated records, not current claims.
7. **Git commit messages** — evidence trail; not a documentation
   substitute (see finding F-A1: evidence recorded only in a commit
   message is NOT recorded).

Status labels (used across all docs): TARGET (binding intent, not
asserted as implemented), IMPLEMENTED, PASS_LAB, PASS_REAL (real
infrastructure, real official client, evidence recorded in-repo),
INTERMEDIATE (working step toward a target, explicitly not final),
INVESTIGATION (proposed, unvalidated), NOT_RUN, BLOCKED, WITHDRAWN.

## 3. Root finding F-A1 — the V8 live proof was executed but never documented

The HEAD commit `2dc9d05` ("fix(distributor): protocol-aware HELLO
gate — live official-client proof PASS_REAL", 2026-12-07) contains the
executed live evidence — 5 distributed official-CLI sessions EXIT=0,
persisted=false, loss 0.33%; VPS-0 metrics 39 measure conns → remote
(DL 15–23 MB/conn, UL ~117 MB/conn) + 38 measure → local + 128 control
→ local; VPS-1 independent `ss` capture: 7+ concurrent ESTABLISHED
conns from the ingress egress IP while the client connected only to
VPS-0; baseline vs distributed UL 156→226 Mbps (+45%), DL 486→151 Mbps
(ingress-egress bound) — ONLY in the commit message. It changed exactly
one file (internal/native/distributor.go; +656/−543). Every canonical
doc still says the live run is "pending"/"IMPLEMENTED_NOT_VALIDATED".
This violates the project's own runbook §5 ("Record. Append the
evidence ... to report/ and flip the status labels"). Resolution: the
evidence is transcribed and attributed to commit `2dc9d05` in the V9
execution record; all labels flip to PASS_REAL with the honest caveat
that raw run artifacts live with the session deliverables, not in Git.

## 4. Contradiction matrix

| # | Document | Stale/conflicting statement | Conflicts with | Resolution (V9 milestone) |
|---|---|---|---|---|
| F-01 | START_HERE §2 | "no Controller/peer/Guest payload relay and no unsupported per-session multi-VPS aggregation" — obsolete pre-V8 prohibition presented as current architecture | CONTRACT §0.6/§0.8; README V8 section | Rewritten: within-pinned-endpoint distribution is implemented (V8, INTERMEDIATE); the Controller/peer/Guest never relay payload AS AUTHORITY; V9 target added |
| F-02 | START_HERE §1 | V7B listed as the ACTIVE execution prompt; no V8/V9 records; V8 architecture doc missing from the read order; two items numbered "9" | Actual repo state (V8 merged, V9 delivered) | Read order rebuilt: V9 record ACTIVE; V8 record + single-session-distribution.md + data-plane research doc added; numbering fixed |
| F-03 | START_HERE §2/§4 | "installer-driven provisioning, approval, ... origin rollover ... are NOT yet complete" / delivery gates without any V8 row | CONTRACT §0.3 (V7b closure, F31/T20 closed at lab) and the V8 merge | Corrected to V7b-closed-at-lab status; V8 gates + V9 acceptance gates added |
| F-04 | CURRENT_STATE (whole top) | Updated 2026-12-07 (V7B close) — contains NOTHING about V8: no PR #11, no live V8 ingress deployment on VPS-0, no live proof; "Active execution record is MASTER_PROMPT_V7B" | Actual main HEAD 2dc9d05 and the V8 execution record | Top rewritten to the actual state (V8 merged + LIVE on VPS-0, PASS_REAL recorded, V8 = INTERMEDIATE, V9 milestone active) |
| F-05 | CONTRACT §0.6 | "The LIVE official-client multi-VPS proof is IMPLEMENTED_NOT_VALIDATED until the authorized run ... is executed and recorded" | Commit 2dc9d05 evidence (run executed) | §0.6 status updated: live proof executed and recorded (V9 execution report); label PASS_REAL for what it proves; §0.6.1/§0.7 added |
| F-06 | CONTRACT §0.2 | Retains the pre-V8 anti-pooling sentence ("do not invent an unsupported cross-endpoint mechanism ... via DNS tricks") with no forward pointer; supersession stated only inside §0.6 | §0.6/§0.7 (in-target within-pinned-endpoint distribution) | Dated cross-reference added in §0.2; DNS-trick cross-endpoint prohibition itself remains in force |
| F-07 | CONTRACT §8 | "live official-client proof pending" | Commit 2dc9d05 evidence | Updated to PASS_REAL (recorded); V9 target framing added |
| F-08 | CONTRACT §9 | Honest open list omits the V8 live deployment, the ingress-egress bound as a NON-final limitation, and the V9 open target | §0.6/§0.7 | §9 updated with V8 intermediate status + V9 open acceptance target |
| F-09 | README ("What it is not", "Binding product target", "Configuration reference") | "PASS_LAB, live official-client proof pending" (three places) | Commit 2dc9d05 evidence | Labels updated to PASS_REAL (recorded at 2dc9d05; V8 explicitly INTERMEDIATE per CONTRACT §0.7) |
| F-10 | README ("Controller identity and discovery" → "Current gaps") | "no controller dashboard/manual re-announce route, independent durable locator revision, complete inbound-gossip Agent locator adoption, automatic Guest-list propagation, installer-driven Cloudflare provisioning/registration or automatic Guest origin rollover have been proven" — pre-V7b text | CONTRACT §0.2.1/§0.3, V7b closure evidence, live VPS-0 locator_rev 2 | Gaps paragraph corrected to the V7b-closed-at-lab status + remaining live-operator items |
| F-11 | docs/architecture/architecture.md §6 | "Single-session multi-VPS aggregation is unsupported for the official CLI ... The real cooperative capability is aggregate capacity across independent genuine sessions" — pre-V8 verdict as current architecture | CONTRACT §0.6/§8; single-session-distribution.md | §6 rewritten to the V8 (implemented, within pinned endpoint, INTERMEDIATE) + V9 (target) framing; §5's pre-V7b Guest-gap paragraph updated with the V7b closure note |
| F-12 | docs/architecture/roles-and-authority.md §6 | "No per-session multi-VPS aggregation is claimed." | CONTRACT §0.6/§8 | §6 reconciled (V8 within-pinned-endpoint = implemented & live-proven; V9 target open); §4/§5 pre-V7b Worker-trust text updated with V7b closure status |
| F-13 | docs/architecture/controller-discovery.md §6 "Current implementation gaps" + §8 audit list | F30/T19 and F31/T20 presented as OPEN with pre-V7b gap details; "VPS-0 /swarm/v1/discovery was observed returning 404" | V7b closure (12 daemon tests + W1–W16 + scale-lab); live VPS-0 controller | Dated supersession banners added over the gap sections (V7b closed at lab level; live controller deployed 6 Dec); audit list marked historical |
| F-14 | docs/architecture/single-session-distribution.md | "the live official-client multi-VPS run is IMPLEMENTED_NOT_VALIDATED until the authorized execution in the runbook below has been performed and recorded" | Commit 2dc9d05 (executed) | Status header updated: runbook Phases executed 2026-12-07, PASS_REAL recorded (evidence transcription in the V9 execution report); V8 labeled INTERMEDIATE with the §0.7 target and the ingress-relay limitation stated as non-final |
| F-15 | docs/architecture/feasibility.md | No V9 reconciliation; references "evidence/p0-feasibility.md (execution workspace)" (non-repo path) while the in-repo analysis is docs/research/p0-feasibility.md | §0.7 target | V9 paragraph added; link clarified |
| F-16 | docs/operations/runbook.md §2/§3/§4 | "Current main has a red exact-SHA CI check and F30/F31/T19/T20/T22/T23 are not closed" (§2); "manual Change/Force Re-announce ... still open F30/T19 work" (§3); "installer-driven Worker/KV provisioning or registration ... F31/T20 OPEN" (§4) | V7b closure; green CI chain; live VPS-0 | All three paragraphs corrected to the current status; runbook §2 release pointer updated |
| F-17 | docs/architecture/protocol-parity.md "Known gaps" | "WS/WSS NetGauge on /ws NOT yet ported" (ws.go/ws_test.go exist); "Official-CLI live re-verification ... NOT RUN" (campaigns 2026-11-28, V6 beta.2, V7b 9/9, V8 live); "TLS-wrapped NetGauge has no integration test with a real certificate yet" (tls_test.go / TestNetGaugeInTLS); "see evidence/tests.md" (dead path) | Code; test-evidence.md; V6–V8 records | Gap list updated with dated closures and the correct link; deviations table note for WS retained as history |
| F-18 | report/REQUIREMENT_TRACEABILITY.md | Updated 2026-12-06: no V8 rows at all (F33/F34 never added, though the V8 record promised them "with the Phase C/D evidence update"); baseline section = V6a close; infrastructure observations pre-V7b (VPS-0 404 / Guest 503); verdict section pre-V8 | V8 merge + live deployment + PASS_REAL | V8 section added (F33/F34 with earned labels), V9 acceptance gates added, baseline/verdict updated to the actual state |
| F-19 | report/2026-12-07-v8-single-session-distribution.md | "LIVE official-client multi-VPS run: IMPLEMENTED_NOT_VALIDATED — runbook Phase C/D not yet executed ... the next session executes Phase C/D unchanged" | Commit 2dc9d05 (same day, executed) | Dated addendum: Phase C/D executed (protocol-aware HELLO gate fix first — live flaw found and fixed); evidence pointer; labels flipped where earned |
| F-20 | docs/context (repository) | The V8 record claims "MASTER PROMPT V8 (docs/context/ upload 2026-12-07)" but NO V8 prompt file exists anywhere in the repo (verified by search) — the durable prompt chain is broken for V8 | The project's own continuity rule (START_HERE §6: no agent may need chat history) | Recorded as finding; the V9 prompt record is committed in full (sanitized); V8's decision content is preserved via CONTRACT §0.6 + the execution record's paraphrase |
| F-21 | docs/research/p0-feasibility.md | "single-session aggregation is implemented NOWHERE and claimed NOWHERE" — 2026-11-27 research verdict with no supersession banner (feasibility.md got one; this file did not) | CONTRACT §0.6/§0.7 | Dated historical banner added (verdict preserved as history; V8 §0.6 and V9 §0.7 supersede the scope) |
| F-22 | docs/operations/migration.md | "default 5060,8080" as the installer-created default | CONTRACT §2 / templates (8080-only mandatory; installer templates default 8080) | Left as historical migration text (legacy-stack context); noted in this matrix so no future agent reads 5060 as current default |
| F-23 | docs/context historical prompts (V2–V7) | Pooling prohibitions ("never promise per-session cross-VPS pooling", "no unsupported per-session multi-VPS aggregation") | CONTRACT §0.6/§0.7 | NOT edited (history preserved); they are archived prompts whose scope CONTRACT §0.6 explicitly supersedes; V7 carries its supersession banner already |
| F-24 | START_HERE §1/§4 + CURRENT_STATE | "BETA_READY gates are CLOSED ... VPS-2 operator-only next step" framing without the V8/V9 dimension | V9 owner decision (§0.7 acceptance target) | VPS-2 deployment remains operator-only; PRODUCTION_FINAL now additionally requires the §0.7 target (per the V9 owner decision); BETA_READY (V7b scope) stands as earned evidence, not invalidated |

## 4a. Post-push verification addendum (same session)

Verifying the pushed milestone revealed three further stale §9 items in
CONTRACT.md itself (F-25): the pre-V7b Guest-gap sentence ("installer
does not provision Worker/KV...F31/T20 OPEN"), the release-signer
custody line still describing the beta.2 keypair #4 instead of the
current beta.3 keypair #5, and "Current version: 1.4.0-beta.2" against
the actual VERSION 1.4.0-beta.3. All three were corrected in the
follow-up commit together with this addendum. Lesson: the audit of a
long contract must sweep its own honest-list section too.

## 5. What was NOT found (positive audit results)

- The V8 implementation matches its architecture document
  (internal/native/distributor.go verified in full: classification, the
  protocol-aware HELLO gate with swallow mechanics, weighted
  round-robin with LOCAL terminal fallback, live per-backend byte
  attribution, half-close propagation, health+capacity probing,
  swarm-derived refresh, DistStats; cmd/speedtestserver/distribution.go
  wiring with fail-closed role validation).
- NodeActive is absent from every default template (verified).
- CI workflow covers all branches with two mandatory jobs; pinned
  action SHAs; no continue-on-error.
- No credentials/secrets were found in any audited document.
- Live VPS-0 ingress-relay topology confirmed in code: remote backend
  payload transits the ingress (proxyMeasure) — exactly the V9 §2
  limitation, to be addressed by the data-plane investigation.

## 6. Corrections applied by this milestone

This audit drives the corrections committed with the V9 documentation
milestone: CONTRACT (§0.6 status, §0.6.1 hierarchy note, §0.7 V9 owner
decision, §8, §9), README, START_HERE, CURRENT_STATE, architecture.md,
roles-and-authority.md, controller-discovery.md, feasibility.md,
single-session-distribution.md, runbook.md, protocol-parity.md,
p0-feasibility.md banner, the V8 record addendum, the traceability
update, and the new files: this matrix, the V9 prompt record
(docs/context/MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md), the
distributed data-plane research doc, and the V9 execution report.
No historical document was rewritten to make an old decision appear
different; banners and dated addenda mark the corrections.
