> **HISTORICAL / SUPERSEDED — NOT CURRENT EXECUTION INSTRUCTIONS (2026-12-10).** This file is preserved as a dated milestone record. It is subordinate to [START_HERE](START_HERE.md), [Architecture Constitution v1.1](../architecture/ARCHITECTURE_CONSTITUTION.md), [CONTRACT](../../CONTRACT.md), [Operator Decision Baseline](OPERATOR_DECISION_BASELINE_2026-12-10.md) and [V11 P0 master prompt](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md). Any older ToS, installer, enrollment or host-administration instruction that conflicts with those current sources is superseded. Do not execute this historical prompt as a current task.

---

# MASTER PROMPT V6a — Documentation and CI Stabilization (executed)

Status: **executed and complete** (with the final-baseline note below),
6 December 2026 WIB. This document records the V6a stabilization milestone
so the next agent can continue without rediscovering the history. Read
together with [START_HERE.md](START_HERE.md), the binding
[CONTRACT.md](../../CONTRACT.md), [canonical roles and
authority](../architecture/roles-and-authority.md) and
[CURRENT_STATE.md](CURRENT_STATE.md).

## 0. Why V6a existed

After the canonical architecture correction work, it was clear that V7
implementation could not start safely on top of: (a) a documentation PR of
unreviewed scope, (b) a CI workflow whose push trigger only covered
`main`/`integration/**`/`v6/**` (T23 branch-filter hole), and (c) three
historically flaky tests whose root cause was undiagnosed (CI failures
`47612205577` on main and `47616058141` on the docs branch). V6a was the
mandatory stabilization gate before V7: **no new Swarm features, no
over-engineering, no breakage of working V6, no VPS-2 deployment, no
production changes**.

## 1. Execution record (what was actually done)

### Phase A — Documentation unification (PR #6)

- Reviewed the complete diff of `integration/docs-canonical-architecture`
  (`739b2f9ec473980f6bb873ea390a54b20289809f` vs main `18df36d6f1c70260d72ccde1c7800360d3402f8b`):
  **16 files, all Markdown documentation** (15 modified + 1 new
  `docs/architecture/roles-and-authority.md`). No source, installer,
  workflow, config or infrastructure changes.
- Verification performed before merge:
  - relative Markdown link check across all 16 changed files: **0 broken**;
  - terminology scan (`node+guest`, "guest node", "Cloudflare node",
    "separate Master Discovery", `tos-2026-12-06`, F32/T21-as-active,
    `root-equivalent`): every hit is a prohibition/withdrawn/historical
    context — no contradictory active architecture definition;
  - source/ToS agreement: `internal/swarm/swarm.go`
    `const ToSVersion = "tos-2026-11-29"` matches the restored
    TERMS_OF_SERVICE.md;
  - V6 tested work preserved as PASS_LAB evidence (F17/F22/F23/F28
    traceability rows intact); V7 targets F30/F31/T19/T20 honestly OPEN.
- CI at the exact head before merge: push run `47616330551` and
  pull-request run `47616326546` — both green (build-test, scale-lab).
- **Merged (squash)** as `74ed7185dd3e552003795d8bfcc4b720900db6a0`
  (PR #6); post-merge main CI run `47639722774` green.

### Phase B — CI branch coverage repair (PR #8)

- Changed `.github/workflows/ci.yml` push trigger from
  `branches: [main, "integration/**", "v6/**"]` to `branches: ["**"]`
  with a comment referencing T23. `pull_request` already had no branch
  filter. No job definitions, steps, pinned action SHAs, timeouts or race
  settings touched; YAML validated locally before push.
- CI at the exact head `a13b7441670a3115d9d1e666980701783c93201a`:
  push run `47641633475` and pull-request run `47641688933` both green.
- **Merged (squash)** as `00a3cc88b76af9497da58709bdddc45fea23d6df`
  (PR #8); post-merge main CI run `47647405106` (result recorded in
  CURRENT_STATE.md).
- Effect: every push to every branch now runs the full mandatory job set
  (build, vet, unit, e2e, race, cross-build, installer lab, guest worker
  tests, scale-lab). No more silent CI skips for non-`integration` branch
  families.

### Phase C — Unstable-test root cause (PR #7)

Both historical failures were the **same test-side lifecycle bug**, not a
product race and not random environment noise:

- `47612205577` (main @ `18df36d`, unit step):
  `TestControllerMigrationViaPeerGossip` — TempDir cleanup failure.
- `47616058141` (branch @ `23081002`, race step):
  `TestV6DirectivePendingUntilAckAcrossRestart` and
  `TestV6SelfHealthHonestNativeSignal` — same TempDir cleanup failure
  class. **No data race was reported** by the race detector in that run.

Root cause (diagnosed from CI logs + local reproduction with `-count=20`,
which produced 3 FAILs with leftover temp dirs containing
`master_locator.json` and `agent_state.json`): tests spawned
`go agent.Run(ctx)` and relied on `defer cancel()` only. `defer cancel()`
**signals** shutdown but never **waits**; `t.Cleanup` (TempDir
`RemoveAll`) runs immediately after the defers, while the agent's internal
loops were still persisting state files. Fix: new `runAgent` test helper
(`internal/swarm/testhelpers_test.go`) that cancels the context (idempotent)
and waits for `Run` to return in a `t.Cleanup` registered after `t.TempDir`,
so the join executes **before** the TempDir removal (t.Cleanup is LIFO).
All 28 `go agent(.N).Run(.ctx)` spawn sites in the `swarm_test` package
were replaced mechanically; no production code or assertions changed, no
tests skipped, no race detector disabled.

Verification (go1.23.4, local): the 3 affected tests `-count=20` PASS
(was 3 FAILs), `-race -count=10` PASS, full `./internal/... -count=1` and
`-race -count=1` PASS, `./tests/e2e` PASS, zero leftover temp dirs.
CI at the exact head `9d44ec69c70524044e91c259a050842ef5b5561d`:
push run `47640278339` and pull-request run `47641020036` both green.
**Merged (squash)** as `631c8e3096814f40144c6e111235c1c80e229adf`
(PR #7); post-merge main CI run `47641497110` green.

### Phase D — Repository-wide documentation audit

Re-ran the Phase A audit tooling against the post-merge tree: 0 broken
relative links; no contradictory architecture definitions; every
`node+guest`/`tos-2026-12-06`/F32/T21 mention remains in
prohibition/withdrawn/historical context only. Updated CURRENT_STATE.md,
README.md, REQUIREMENT_TRACEABILITY.md and START_HERE.md to the real
repository state (exact SHAs, PR numbers, CI run IDs, root-cause record).

### Phase E — This document

Created as the durable continuity record; START_HERE.md now references it
in the authority/read order.

## 2. Final repository state at V6a close

Authoritative, always-revalidated values live in
[CURRENT_STATE.md](CURRENT_STATE.md). At V6a completion:

- Each of PR #6, PR #7 and PR #8 merged by squash with green exact-SHA CI
  (push + pull_request runs) before merge, and green post-merge main runs
  (`47639722774`, `47641497110`, `47647405106` respectively).
- The V6a close-out docs PR (this file + CURRENT_STATE/README/START_HERE/
  traceability updates) is the last V6a change; the next agent must
  revalidate the final main HEAD and its exact-SHA CI from CURRENT_STATE.
- The three historically flaky tests are fixed at the root cause; the
  failure history (`47612205577`, `47616058141`) is preserved here and in
  CURRENT_STATE as diagnosed-and-closed evidence, not hidden and not
  "rerun until lucky".
- CI push coverage is all-branches (`["**"]`).

## 3. What V6a did NOT do (by design)

- No new Swarm features; no V7 implementation work (F30/T19, F31/T20
  remain OPEN).
- No VPS-2 deployment; no changes to VPS-0/VPS-1 production environments,
  UAEG, Cloudflare zones, DNS, secrets or NetworkID; no key rotation.
- No production Cloudflare Worker deployment; no ToS change
  (`tos-2026-11-29` retained, matching source).
- No test was skipped, disabled or had its assertions weakened; the race
  detector remains enabled in CI.
- T22 (real VPS-0/VPS-1 qualification) remains BLOCKED/NOT RUN — operator
  action required.

## 4. Next steps (for the next agent)

1. Re-verify the current main HEAD and its exact-SHA CI result (see
   CURRENT_STATE.md; never trust this document blindly — revalidate).
2. Proceed with V7 per
   [MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md](MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md)
   under the current CONTRACT and canonical architecture: F30/T19 and
   F31/T20 are the implementation gates; F32/T21 stays withdrawn.
3. T22 requires operator-supplied credentials; never put credentials in
   Git, reports, logs or artifacts. VPS-1 stays read-only by default.
4. T23 now expects every pushed commit on every branch to have a green CI
   run — the workflow enforces it; keep it that way (no branch-filter
   regressions, no `continue-on-error`).

## 5. Rules that remain binding

Everything in CONTRACT.md, the canonical roles glossary and START_HERE.md.
In particular: one Master Controller on VPS-0; Master Discovery is the
Controller's signed API; Guest Discovery Workers are external Cloudflare
services, never VPS nodes or authorities; F32/T21 withdrawn; official
Ookla clients only; evidence over claims.
