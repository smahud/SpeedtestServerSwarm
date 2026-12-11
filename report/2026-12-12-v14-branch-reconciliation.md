# V14 — Branch reconciliation and cleanup (2026-12-12)

Session mandate: [MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md](../docs/context/MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md) — final implementation & deployment; repository cleanup mandatory (§7: merge valid work, document rejected changes, never silently discard unique work, only `main` remains).

## Audit method

Audited all 16 non-main remote branches at main `e8a6c32` (CI run 48819245197 green): per-branch unmerged-commit analysis (`git log origin/main..origin/<branch>`), squash-merge content verification (`git diff --stat` vs the landing squash commit; byte-identical tree checks for v7b/v8), and unique-file inventory. The repo uses a squash-merge workflow, so SHA ancestry alone is not the merge test.

## Decisions

| Branch | Unique commits | Disposition |
|---|---|---|
| docs/p0-approved-host-authority-2026-12-10 | 0 (tip `998e6de` is a main commit) | DELETE — merged |
| integration/v3-consolidation | 0 | DELETE — merged |
| phase-a/p0-trust-auth | 0 | DELETE — merged |
| phase-a/v4-p0-runtime | 0 | DELETE — merged |
| phase-b/beta-release-prep | 0 | DELETE — merged |
| phase-b/v4-beta-runtime | 0 | DELETE — merged |
| v6/beta-completion | 0 | DELETE — merged |
| integration/ci-all-branch-coverage | 1 — content on main verbatim via squash `00a3cc8` (PR #8) | DELETE — merged (content) |
| integration/test-lifecycle-tempdir-fix | 1 — main carries the harder fix from the v7b squash (PR #10) | DELETE — superseded |
| integration/v6a-continuity-docs | 1 — content on main via squash `c96de33` (PR #9) | DELETE — merged (content) |
| integration/docs-canonical-architecture | 35 — Guest-trust campaign docs; superseded by the PR #6 lineage plus the V13/P0 canonical docs | DELETE — superseded (unique operator decisions preserved in the files they landed in) |
| docs/canonical-topology-vps0-vps2-correction | 27 — superseded EXCEPT `topology-and-deployment-state.md`, PORTED to main by this commit with the dated V14 addendum | DELETE after port |
| v7b/production-beta-closure | 6 — tree-identical to main squash `6c64eaf` (PR #10) | DELETE — merged (content) |
| v8/single-session-distribution | 8 — tree-identical to main squash `40aeebe` (PR #11) | DELETE — merged (content) |
| p0/consent-and-membership-2026-12-10 | 216 | REJECTED for merge; unique value preserved (docs/policy/* ported by this commit); design recorded below |
| docs/operator-architecture-reconciliation-2026-12-09 | 171 (159 shared with the p0 branch; 12 unique) | DELETE — unique records preserved via the same docs/policy port |

## The rejected P0 branch — what it contained and why it was not merged

main implemented P0 through squash `42b4640` (operator-approved baseline; CI green; the V13 Phase-1 recheck recorded P0-A..P0-E IMPLEMENTED + PASS_LAB at `22a5ae9`+). The branch `p0/consent-and-membership-2026-12-10` carried a DIVERGENT, stricter consent design that never reached main:

- digest-bound ToS acceptance (`ToSDigest` / `DocumentSHA256`; consent bound to the exact document digest rather than the version string),
- root-owned out-of-state installer acceptance receipts (`PendingRecord`),
- Controller self-membership enforcement and standalone-node rejection in the installer,
- a frozen-ToS release-kit flow,
- a CI doc-contract guard (`.github/scripts/check_docs_contract.py`).

Decision (V14, per operator mandate §7): the divergent implementation is NOT merged — main's P0 is the operator-approved, CI-green, audited implementation, and merging a second consent architecture would be an uncontrolled rewrite with no measured necessity. The digest-binding and receipt ideas are recorded here as candidate future hardening. The operator's ToS approval sign-off evidence (docs/policy/) is preserved on main verbatim, so no unique work is discarded.

## PR disposition

- PR #12 ("docs: correct canonical VPS topology") — superseded; the unique file is ported by this commit; closed.
- PR #13 ("docs: reconcile Swarm architecture and freeze approved ToS P0 baseline") — superseded; the policy records are ported by this commit; closed.

## Final state

Only `main` remains as an active development branch (operator mandate: no branch other than main/master). Tags and release history are preserved. Remote branch deletions are executed by this session's Phase F after the deployment evidence is recorded.
