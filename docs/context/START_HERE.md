# Start here — SpeedtestServerSwarm agent continuity
This is the mandatory entry point for every new coding-agent session, regardless of model, vendor, or toolchain. No ChatGPT memory is required.

## Read order
**LATEST OPERATOR CLARIFICATION — 6 Dec 2026:** read [controller discovery architecture](../architecture/controller-discovery.md), CONTRACT §0.2.1–§0.2.2, and the new [V7 execution prompt](MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md). V6 beta.2 is NOT cleared for VPS-2. New mandatory work: stable controller identity vs mutable locator, manual dashboard/API force re-announce, automatic Guest-list/origin propagation, root-equivalent controller authority on dedicated nodes, real VPS-0/VPS-1 validation, and green CI on every pushed commit. Credentials are supplied separately by the operator and must never enter Git, reports or logs.
**MANDATORY FIRST:** root [CONTRACT.md §0](../../CONTRACT.md) and [README.md](../../README.md), updated 6 Dec 2026. Official unmodified Ookla client only; cooperative self-healing swarm; Guest Discovery from any authorized node; VPS-2 operator deployment starts production beta. These are binding targets, not implemented claims. Do not weaken them.

**Previous execution contract (V6; completed lab work remains valid):** [MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md). Execute remaining V5 work under the binding §0 contract. BETA_READY before handoff; BETA_DEPLOYED when operator installs VPS-2 and verifies cooperative serving. Read V5 below for detailed technical closure.
**Previous execution contract (V5; technical closure retained):** [MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) — read in full before work. Includes the post-PR#4 audit and F26–F29; preserves V4 acceptance criteria. Publication alone is NOT completion.

**Prior delivery target (read with CONTRACT §0 clarification):** [PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md). Read before executing any phase. [V4 master prompt archive](MASTER_PROMPT_SPEEDTESTSERVERSWARM_V4_ENTERPRISE_READINESS.md) supplies the full historical execution context.

**Cross-repo operator milestone (1 Dec 2026):** [OPERATOR_MILESTONE_2026-12-01.md](OPERATOR_MILESTONE_2026-12-01.md) — target server VPS1 is now a registered Ookla server (Server ID 75239, VERIFIED-AUTO); VPS-2 classified STC Functional, NOT deployed; the planned swarm pilot tests ID 75239 from VPS0/VPS-2.

1. [CURRENT_STATE.md](CURRENT_STATE.md) — latest checkpoint, actual work/evidence, blockers and next action.
2. [ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md](ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md) — current target, invariant contract, independent audit F15–F24 and enterprise qualification.
3. [REQUIREMENT TRACEABILITY](../../report/REQUIREMENT_TRACEABILITY.md) — current requirement/evidence matrix for T01–T18 and F01–F29 (refresh after every milestone).
4. [V3 execution prompt](MASTER_PROMPT_SPEEDTESTSERVERSWARM_V3_UNIFIED_COMPLETION.md) — full preceding execution requirements.
5. [V2 historical prompt](MASTER_PROMPT_SPEEDTESTSERVERSWARM_P2P_SELF_HEALING_V2.md) — original P2P/installer/ToS requirements, T01–T18.
6. [Post-V2 audit handoff](SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md) — F01–F14 and baseline decisions.
7. [CONTRACT](../../CONTRACT.md), [README](../../README.md), [ToS](../../TERMS_OF_SERVICE.md), [SECURITY](../../SECURITY.md).
8. [V3 execution evidence](../../report/FINAL_SWARM_READINESS.md), then all newer reports, architecture, operations, research and learning_module sources relevant to the work.

Read complete documents, not only filenames or summaries; split into chunks if context is limited. Verify actual HEAD/ref history and actual source before acting. The current operator's latest explicit instruction supersedes historical choices; target criteria remain binding unless explicitly changed by operator. CONTRACT must reflect actual implemented behavior and must not quietly redefine the target. Historical docs are immutable context, not competing current contracts.

## Session discipline
- Fetch current main and all visible branches/worktrees; identify unmerged unique work and consolidate safely. Never force-push or blindly delete refs. Never regress native parity.
- Create or refresh a requirement/evidence matrix for T01–T18 and F01–F29 plus new verified findings; retain every historical requirement and record superseded decisions with rationale.
- Execute, test and fix real code; distinguish LAB, REAL, PARTIAL, FAIL, BLOCKED, NOT_RUN. No fabricated evidence. No release claim if a mandatory gate is open.
- At each milestone write a concise report/ record with commit, commands, environment, evidence and residual risks; update CURRENT_STATE.md; commit and push safe tested changes and the checkpoint. README and CONTRACT must stay synchronized with verified implementation. A new agent must be able to continue without reading any external chat.
- If operator-only action, credentials, deployment, long-duration soak or external service approval is needed, record exact next step and gate; continue unrelated feasible tasks. Never invent permission, credentials, successful tests or elapsed time.
- Credential hygiene: public docs/reports never contain private keys, tokens, passwords, raw env, private physical addresses or sensitive logs. UAEG existing services are protected. VPS-2 is operator-deployed only unless later explicitly authorized.
- Before finishing, ensure the next agent can open this file and CURRENT_STATE.md on main or the documented integration ref. Provide precise commit and remaining work. Production acceptance is evidence-based; no agent may silently reduce the scope to make a report green.
