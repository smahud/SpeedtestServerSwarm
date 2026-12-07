# Topology correction and documentation reconciliation — 7 December 2026

## Purpose

This addendum corrects a material misunderstanding in the preceding conversational audit and reconciles the repository's canonical documents. The earlier assistant incorrectly reasoned as though VPS-2 had been deployed or could be treated as an existing second node, and blurred the distinction between VPS-1 as a static V8 backend and an enrolled Swarm member. That interpretation is withdrawn.

## Binding infrastructure truth

1. **VPS-0 is the Master Controller AND first native Swarm Node.** It is already part of the Swarm. The same physical host runs the unique Controller authority and native measurement plane. Its recorded live configuration uses STS_ROLE=controller and NodeActive=1; it has one stable host identity/member record and is counted exactly once.
2. **VPS-1 is an external protected reference/backend.** It is an existing official Ookla F-Node and was used as a static V8 measurement backend in a recorded test. That use does not enroll it in the Swarm and does not prove it is a Swarm member. Do not count VPS-1 unless a current signed controller registry record proves membership.
3. **VPS-2 has not been deployed anywhere with this project.** It is not running the project daemon, has no project node identity, is not enrolled, not online, and not a current backend/member. It is the next intended new physical Swarm Node and will be deployed by the operator after the release/security gates.
4. Cloudflare Guest Workers are external discovery/cache services, not nodes or members.
5. VPS-0 plus VPS-2 are the planned initial physical-member pair for the next V9 acceptance campaign. That is a plan, not a claim that V9 physical acceptance has already happened.

## Evidence interpretation correction

- The V8 official-client proof used VPS-0 as the ingress and VPS-1 as an external static backend. It proves the V8 ingress-relay behavior and is INTERMEDIATE only. It does not prove two enrolled Swarm members, and all remote backend payload transits VPS-0.
- The C-1 V9 CI experiment uses two Linux network namespaces on one CI runner. It is a valid lab emulation of per-flow ECMP behavior, not two physical VPS hosts, not a deployed public Anycast/L4 service, and not VPS-2 deployment evidence.
- The V9 script's recorded loss values are None for baseline and distributed sessions; A4 therefore cannot claim measured packet-loss coherence from that run. A6's byte totals were reported as a manual cross-check, not a CI-enforced comparison assertion. A7 records NIC counters but not isolated per-node CPU. Traceability now labels A4/A6/A7 PARTIAL pending corrected tests and a rerun.
- V9 §0.7 remains OPEN/NO-GO until a real public-network data-plane pilot and one unmodified official-client session across at least two physical enrolled Swarm members proves independent DL and UL contribution, coherent loss semantics, no inflation, CPU/NIC accounting and no single-node payload-transit bottleneck.

## Documents reconciled in this branch

- CONTRACT.md: binding topology clarification, VPS-0 dual role, VPS-1 membership rule, VPS-2 undeployed status, and physical acceptance prerequisite.
- README.md: product overview, infrastructure inventory, runtime roles, VPS-2 install wording and NodeActive semantics.
- docs/architecture/roles-and-authority.md: canonical glossary, runtime roles, explicit membership proof and no backend-to-membership inference.
- docs/architecture/architecture.md: canonical topology, VPS-0 deployment shape, VPS-1/VPS-2 distinctions.
- docs/context/START_HERE.md: mandatory new-agent topology guardrail.
- docs/context/CURRENT_STATE.md: current checkpoint correction and evidence qualification.
- docs/context/MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md: durable V10 continuation interpretation.
- docs/operations/runbook.md: operator role map, protection boundary, enrollment and physical acceptance.
- report/REQUIREMENT_TRACEABILITY.md: topology baseline and correction of overclaimed V9 lab gates.
- docs/architecture/distributed-data-plane-research.md: namespace vs physical topology and A4/A6/A7 evidence limits.
- docs/architecture/feasibility.md: physical-membership interpretation.
- docs/architecture/single-session-distribution.md: historical V8 backend run explicitly not V9 member acceptance.
- docs/architecture/topology-and-deployment-state.md: new binding topology/evidence/deployment reference.

## What this documentation branch does NOT do

- It does not deploy VPS-2, enroll VPS-1, alter VPS-0, modify UAEG, touch DNS/firewall/Cloudflare, or run production changes.
- It does not change source behavior, NodeActive code semantics, ToS, cryptographic keys, release pins or data-plane architecture.
- It does not mark V9 physical acceptance complete or authorize a paid Anycast/L4 dependency.
- It does not publish a release or declare Production Beta.

## Remaining implementation/evidence work

1. Correct and rerun V9 A4/A6/A7 as described in traceability.
2. Audit trust bootstrap against the signed-discovery key-substitution/TOFU threat model; a signature verified by a key fetched from the same unauthenticated HTTP response is not an independent identity proof. Require an operator-verified out-of-band anchor or authenticated TLS endpoint before trust is established.
3. Restrict installer test-only pin bypasses such as STS_CORE_SHA256=skip to an unmistakable lab-only path; production must fail closed.
4. Reconcile any remaining stale historical wording with explicit archival/superseded banners rather than rewriting history.
5. Obtain a green exact-SHA CI run for this documentation branch and merge only after review.
6. After release/signing and operator VPS-2 deployment, collect real physical member, official-client and network data-plane evidence before changing any physical acceptance status.

## Decision

The corrected project model is **VPS-0 (Controller + first native member) + VPS-2 (next new native member, not yet deployed)**. VPS-1 is not a presumed member. This is now the mandatory interpretation for every future agent and operator.
