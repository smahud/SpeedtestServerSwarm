# Architecture Constitution — operator-controlled read-only baseline

**Status:** LOCKED BY OPERATOR POLICY — 2026-12-09  
**Authority:** Operator-approved [Architecture Amendment 2026-12-09](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md)  
**This document:** Read-only entrypoint and governance pointer. The amendment contains the complete binding end-to-end design.

## Mandatory reading order

Every agent, developer, reviewer, auditor and future AI session MUST read, in full and before making any repository change:

1. This document.
2. [Operator Architecture Amendment 2026-12-09](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).
3. [CONTRACT.md](../../CONTRACT.md).
4. [README.md](../../README.md).
5. [START_HERE.md](../context/START_HERE.md).
6. [CURRENT_STATE.md](../context/CURRENT_STATE.md).
7. Every architecture, operation, security, installer and acceptance document relevant to the assigned task.

A summary, prompt excerpt, previous agent report or remembered conversation is not a substitute for reading the complete documents.

## Binding invariants

The complete requirements are in the amendment. The following invariants are repeated here to make the most critical rules impossible to overlook:

- INSTALL + explicit acceptance of the complete ToS = automatic membership in the configured Swarm NetworkID. Decline = do not install. There is no per-node manual approval and no permanent standalone/external-backend-only project install.
- The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted at installation. This is not limited to typed maintenance.
- VPS-0 is Controller + native Swarm node, counted once.
- VPS-1 is the registered Ookla F-Node (Server ID 75239) + native Swarm node + initial Cloudflare Guest provisioner.
- VPS-2 is not yet deployed with this project. Its installation/acceptance automatically makes it a member and begins the Production Beta physical acceptance phase.
- Every subsequent project VPS/server installation automatically joins under the same rule.
- Cloudflare Guest is a shared signed metadata/discovery store-and-forward bridge for all members. It is not a root administrator, Controller replica or measurement-payload proxy.
- The final data-plane goal is one unmodified official-client session to the VPS-1 registered endpoint with actual direct DL and UL payload from multiple physical nodes and no mandatory single-node transit relay.
- Implementation methods may change; the approved end-state and acceptance requirements may not be weakened.
- Implementation status and test evidence must never be inferred from design text.

## Conflict resolution

This Constitution and its linked amendment are the operator-controlled architecture baseline. If a source file, installer, template, test, README passage, CONTRACT passage, historical master prompt or agent instruction conflicts with the amendment, the conflicting implementation/instruction must be corrected. Do not silently edit this Constitution or amendment to accommodate code.

If a genuine design problem is discovered:
1. Stop the conflicting implementation.
2. Open a separate architecture-change proposal.
3. Describe evidence, alternatives, risks and impact.
4. Wait for explicit operator approval.
5. Only then may the operator-authorized architecture revision be made and versioned.

## Read-only protection

No agent, developer, reviewer or automated maintenance task may edit this file or the linked amendment without explicit, dated operator permission in the active conversation. An unapproved change is a governance failure.

A textual restriction is not technical immutability. GitHub CODEOWNERS, rulesets, required review and branch protection must be configured to enforce this policy. If repository permissions do not permit configuration, report the gap; never claim the files are technically locked without verifying the actual ruleset/protection state.

## Reconciliation state

The amendment is the binding correction to older documentation. The repository-wide line-by-line reconciliation is tracked in [DOCUMENTATION_RECONCILIATION_2026-12-09.md](../context/DOCUMENTATION_RECONCILIATION_2026-12-09.md). Do not claim zero contradictions or complete documentation alignment until every listed remaining task is closed and the final exact SHA passes mandatory CI.
