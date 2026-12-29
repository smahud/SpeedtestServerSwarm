# V57 — Taxonomy & inventory reconciliation audit (operator Part 3 §3.13–3.14, executed 2026-12-30): full-repository audit completed, three active-document contradictions corrected or dispositioned, the 3.14 checklist satisfied with evidence

**Session ID:** SSC-V57 · **Baseline:** `main` @ `020e88d` (V56 incident record; CI green
attempt 1 — verified in that session). **Mandate:** the operator's "PART 3 — CANONICAL
NODE TAXONOMY, ADMINISTRATIVE ROLES & VPS INVENTORY" (§3.7–3.14) + the live operational
directives (VPS-1 suspended-but-monitored; VPS-2 = temporary replacement official target).
**Binding record:**
[OPERATOR_DECISION_ADDENDUM_2026-12-30_TAXONOMY_RECONCILIATION.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-30_TAXONOMY_RECONCILIATION.md).
**Fresh evidence:** [report/evidence/v57-taxonomy-audit/](evidence/v57-taxonomy-audit/).
Read-only throughout; no code, gate, or locked-file change.

---

## 1. Fresh verification (2026-12-30, read-only — evidence file 01)

- **VPS-2 Server ID re-verified fresh: 16143, "AN . NET"** (platform config-API) — the
  §3.9 instruction "verify VPS-2's Server ID" is satisfied with auditable platform
  evidence; the repo records VPS-2 = **F-Node, Server ID 16143 (VERIFIED)**, not
  "pending verification".
- VPS-1 host still DOWN (V56 incident continues); its platform listing remains absent
  (returned 75239 through 2026-12-29 — recorded as an observed outage-period state, NOT a
  demotion, per §3.10's own rule).
- VPS-2 healthy (/hello 200) — **the temporary replacement official target** per the
  operator's directive, for any authorized target-side work while VPS-1 is out.
- Parent `docs/SWARM_NODE_MODEL.md` (205 lines) read as the canonical taxonomy source:
  four classes F/STC/H/E + administrative roles Controller/Agent/Guest — its VPS-2 row
  is the 2026-12-01 "STC Functional" snapshot, explicitly superseded by the operator's
  §3.9 mandatory correction.

## 2. Audit scope (every §3.13-mandated surface examined)

| Surface | Files examined | Method |
|---|---|---|
| Parent taxonomy source | `smahud/SpeedtestServer` `docs/SWARM_NODE_MODEL.md` | full read (205 lines) |
| Entry points | `README.md`, `CONTRACT.md`, `docs/context/START_HERE.md`, `docs/context/CURRENT_STATE.md` | targeted greps (F-Node/STC/H/E, VPS-0/1/2) + context reads |
| Operator decisions | all `docs/context/OPERATOR_DECISION_*` + `docs/context/MASTER_PROMPT_*` + `docs/policy/*` + `docs/v47/*` | greps; classified as operator history (not edited) |
| Architecture docs | `docs/architecture/*` (architecture, topology-and-deployment-state, roles-and-authority, network-entropy, ARCHITECTURE_CONSTITUTION, feasibility, single-session-distribution, zero-relay-*, c3-prime, distributed-data-plane, controller-discovery, protocol-parity, OOKLASERVER_BINARY_COMPAT, ADR-001) | greps + context reads |
| Research docs | `docs/research/*.md` | greps (classification references) |
| Node inventory / configuration | `templates/env.*`, `templates/OoklaServer.properties`, `.env.example`, deployed-config evidence | greps (F/STC/H/E, role model) |
| Installer & deployment manifests | `installer/*`, `install*.sh`, `auto-update.sh` | greps |
| Controller membership logic | `internal/swarm/`, `internal/control/` (source) | greps — classification terms ABSENT; runtime role model (controller+node/node) + health states only |
| Eligibility & scheduler | `internal/routeplan/`, `cmd/speedtestserver/routeplane.go` | greps — no classification logic (also fail-closed/dormant, V55 audit) |
| Evaluator / session evidence | `internal/sessioneval/`, `internal/native/` (metrics/attribution) | greps — no classification logic |
| Acceptance tests & fixtures | `tests/**` (installer lab, e2e, v9, v15, v53, config, differential, scale) | greps — classification terms ABSENT from all fixtures/labs |
| Reports & traceability | `report/*` (V-series, REQUIREMENT_TRACEABILITY_*) | greps — historical records, dated; not edited |

## 3. Findings and dispositions

### Contradiction 1 — `docs/architecture/ARCHITECTURE_CONSTITUTION.md` §2.2 (LOCKED)

Row: "`VPS-2` | Native Swarm Node (STC Functional classification)".
**Disposition: CONFLICT RECORDED, FILE NOT EDITED** (the V55 Part 2.3 rule: locked
documents are never edited by the agent; a conflicting older locked statement is recorded
with its effective disposition). The operator's §3.9 inventory (2026-12-30 addendum)
supersedes this row for every current purpose: **VPS-2 = official registered F-Node,
Server ID 16143 (verified)**. Note the Constitution's own substantive paragraph
immediately below the table ("The F-Node, STC-Node, H-Node and E-Node labels describe
operational classification... They do not determine Swarm membership and do not create
different security authorities") remains fully in force and consistent — the conflict is
confined to the snapshot classification label in the table row. Recorded in the
2026-12-30 addendum §2.4 and here.

### Contradiction 2 — `docs/architecture/architecture.md` §7 (ACTIVE) — CORRECTED

"VPS-2: STC Functional per operator; not deployed with this project." — two stale claims
(classification + deployment state). **Disposition: dated correction header added**
(2026-12-30) stating the canonical inventory: VPS-0 = H-Node holding the Controller role;
VPS-2 = official registered F-Node Server ID 16143 (verified), deployed + enrolled since
V36; plus the live VPS-1 outage note and the VPS-2 temporary-target directive. Original
historical lines preserved beneath the header (history is never deleted).

### Contradiction 3 — `README.md` fleet bullet (ACTIVE) — CORRECTED

"VPS-2 STC Functional, operator-only clean deployment using new script."
**Disposition: rewritten with the current inventory** (VPS-0 H-Node; VPS-1 F-Node 75239
with the temporary outage note; VPS-2 F-Node 16143 verified + temporary replacement
target; the milestone link retained, its wording explicitly labeled as the 2026-12-01
snapshot superseded by V55-06 + 2026-12-30).

### Verified-consistent (no change needed)

- `CONTRACT.md` §92/§96 — F/STC/H/E explicitly "inventory/capability distinctions, not new
  administrative roles"; VPS-1 = official F-Node; no VPS-2 classification claim (neutral).
- `roles-and-authority.md` — the V55c classification overlay matches the canonical
  taxonomy (definitions only, no VPS-2-as-STC claim).
- `topology-and-deployment-state.md` — the V55c dated header already records the current
  inventory (VPS-2 = F-Node 16143, deployed/enrolled).
- START_HERE/CURRENT_STATE — current checkpoints correct; older mentions are dated
  history.
- **Source code, installer, templates, tests, evaluator, membership logic: ZERO
  F/STC/H/E classification logic** — the product implements the runtime role model
  (controller+node / node) + health/eligibility states, exactly what §3.11 demands
  ("reuse the existing source-level state model... do not introduce unnecessary new
  enums, databases, services, or protocol fields"). No per-classification forks exist.
- No active document classifies VPS-0 as F-Node (no fabricated registration); no
  Controller-Node/Master-Node/Worker-Node pseudo-taxonomy anywhere; no E-Node payload
  role anywhere; E-Node appears only as the recorded historical classification.
- No invented Server IDs/hostnames/IPs anywhere (VPS-2's ID is platform-verified 16143;
  VPS-1's is 75239; VPS-0 has none and no doc claims one).

## 4. The §3.14 acceptance checklist (each item with its evidence)

| # | Criterion | Status | Evidence |
|---|---|---|---|
| 1 | Only one canonical definition of the four node types | ✅ | parent `SWARM_NODE_MODEL.md` (read-only source) + the operator's binding addenda (V55c + 2026-12-30) — no competing definition in any active doc (audit §2/§3) |
| 2 | Definitions consistent with `docs/SWARM_NODE_MODEL.md` | ✅ | full parent read; the only divergence (its VPS-2 "STC Functional" row) is the snapshot the operator's §3.9 explicitly supersedes — recorded, not redefined |
| 3 | Administrative role separated from node taxonomy | ✅ | addendum §3.8 (Controller/Agent/Guest as roles); CONTRACT §96; roles-and-authority.md; runtime role model in source unchanged |
| 4 | Operational state separated from node taxonomy | ✅ | addendum §3.11 states are attributes; source implements health/eligibility without classification enums (audit §2) |
| 5 | VPS-0 = H-Node + Controller + native node | ✅ | addendum §2.3; README + architecture.md corrections add the explicit H-Node label; no doc claims VPS-0 as F-Node |
| 6 | VPS-1 = F-Node + Server ID 75239 | ✅ | platform-verified through 2026-12-29 (V55/V55c evidence); outage recorded as operational state, classification NOT demoted |
| 7 | VPS-2 = F-Node; Server ID verified | ✅ | **16143 verified platform-sourced, re-verified fresh 2026-12-30** (evidence 01) — not "pending" |
| 8 | No active doc still states VPS-2 = STC-Node | ✅ | the two active-doc instances corrected (architecture.md, README.md); the locked-Constitution instance is a recorded conflict with an effective supersession disposition (the §3.13 rule set's own locked-file discipline); all other mentions are dated history |
| 9 | E-Node stays legacy, never a payload worker | ✅ | recorded as historical classification only; Guest/Workers are metadata-only everywhere (CONTRACT, roles-and-authority, V55c) |
| 10 | No change to the absolute no-relay/no-fallback bans | ✅ | untouched; §3.12 invariants re-affirmed verbatim in the addendum |
| 11 | No change to the multi-node single-session distribution target | ✅ | untouched; the frozen 01/12/02/012 matrix unchanged (VPS-2-as-temporary-target is an operational directive within the already-recorded F2 generalized scenario, not a matrix change) |
| 12 | Reconciliation report with evidence and full file list | ✅ | this report §2 (file list) + evidence file 01 + the addendum |

## 5. Operational directives recorded (per the operator's words)

1. **Every future session's FIRST fleet act: one-line VPS-1 re-probe** (record its
   state — the operator wants immediate awareness when it returns).
2. **VPS-2 is the temporary replacement official target** for authorized target-side
   work while VPS-1 is out (host down, V56; provider-console recovery is Q-V56-1).
3. VPS-1 deployment work suspended until it returns (Q-V56-1/Q-V56-2 remain with the
   operator).

## 6. Acceptance

UNCHANGED: G3 FAIL (honest), BETA_READY NO, VPSxxx LOCKED. This session changed no code,
no gate, no locked document; the three corrections are documentation-consistency fixes
ordered by the operator's own §3.13 audit requirement.

## 7. Honest limits

- The locked Constitution still physically carries the superseded row (by design —
  locked files are operator-relocked, never agent-edited); the conflict record in the
  addendum is the binding disposition for every current purpose.
- The platform-listing absence for 75239 during the VPS-1 outage remains unexplained from
  any agent vantage (Q-V56-2 stays with the operator).
- No candidate-fleet (~100 nodes) classification work was done — inventory discovery
  awaits operator-provided authorized access (per §3.10's own rule, no counts invented).

## 8. CI flake on this session's push — recorded, and closed by the parallel V58 session

The C012 degenerate-rr-split flake (disclosed in the V55b report §8) **recurred on this
session's docs-only commit `403245b`** (CI run 52592224257 attempt 1: role 1 DL-only
13.2 GB / ul=0 — the identical class, on a SHA that touches nothing in the lab path).
This session prepared a determinism fix for the lab (`attempt_until` retry with full
recording, locally unit-tested), but before pushing it, the parallel V58 session had
already delivered an equivalent-and-broader closure on `84f4776`:
[report/2026-12-30-v58-ci-hardening-executed.md](2026-12-30-v58-ci-hardening-executed.md)
— `attempt_floors()` bounded rr-alignment re-attempts under suffixed labels with EVERY
run recorded and floors never relaxed, last-matching-row evidence readers, AND the
second flake class (the `TestUDPPortsIndependentBinding` runner-starvation branch) fixed
in the Go test as well. To avoid shipping two competing retry mechanisms in the same
file, this session's local variant was NOT pushed (archived in the session workspace
only); the V58 implementation is the closure of record for both flake classes. No
duplication, no conflict, no floor change anywhere.
