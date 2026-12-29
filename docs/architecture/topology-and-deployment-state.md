> **Addendum (V14 operator mandate, 2026-12-12):** the operator has authorized
> the full production rollout of this session ([MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md](../context/MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md)):
> **VPS-1 is now an ACTIVE Swarm member target** (enrolled native node + payload
> worker + discovery representative), no longer merely an external reference.
> Deployment of VPS-0 and VPS-1 from the v1.5.0-beta.1 signed release is
> authorized; VPS-2 remains operator-only. The §3 membership-proof table
> continues to apply unchanged.

# Canonical topology, membership and deployment truth

> **Addendum (V55c node model addition, 2026-12-29):** the canonical node CLASSIFICATION
> matrices are now binding verbatim —
> [OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md)
> (F/STC/H/E classification, assistance targets, inventory + registration-verification
> discipline, state/eligibility; administrative authority never derives from
> classification; no per-classification product forks). Fresh read-only evidence for the
> current inventory (2026-12-29): both F-Node registrations re-verified platform-sourced
> (VPS-1 = 75239, VPS-2 = 16143); controller-signed membership 3/3 healthy + reachable
> (`net-cab5e1b2`, locator rev 7) with Swarm NodeIDs; VPS-1 daemon observed live binding
> TCP+UDP 5060+8080 per its deployed properties (the explicit operator
> external-compliance extra of V55 §6 — Q-V55-3 unchanged; VPS-0/VPS-2 remain 8080-only).
> Evidence: [report/evidence/v55c-node-model-addition/](../../report/evidence/v55c-node-model-addition/).

> **Addendum (V55 final architecture lock, 2026-12-29 — supersedes the stale
> per-host sentences below):** the current deployment truth is: **VPS-0** =
> sole Master Controller + native measurement node (canonical Controller
> domain `speedtest.yapsidarussalam.or.id`); **VPS-1** = official Ookla
> F-Node, Server ID **75239** (`speedtest.lumajangnetworks.my.id:8080`),
> enrolled Swarm member and the initial official measurement target;
> **VPS-2** = official Ookla F-Node, Server ID **16143**
> (`kudus.an-group.my.id:8080`), deployed + enrolled native member (verified
> 3/3-healthy fleet, V36–V54; live 8080-only listeners re-observed read-only
> 2026-12-29) — its historical "not deployed / not enrolled / STC" wording
> below and elsewhere in this file is retained as history only. **Future
> members:** ~100 heterogeneous candidate nodes are prepared to join
> (operator premise V55-01: guaranteed public TCP/UDP 8080; NAT-fronted
> allowed; no hardcoded backend lists), plus further official F-Nodes
> (V55-07) and STC/H nodes whose serving eligibility follows actual
> capability and authorization. Guest Discovery remains signed-metadata
> infrastructure only. Binding source:
> [OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md).

Status: binding clarification, 7 December 2026. This document explains the topology already required by CONTRACT §0 and resolves the VPS-0/VPS-1/VPS-2 naming ambiguity. It does not change cryptographic authority, ToS, ports, or the V9 data-plane acceptance target.

## 1. The topology — do not misread the VPS labels

**VPS-0 is the first Swarm member and the Master Controller.** It is not an external controller sitting outside the Swarm. The same host participates in the Swarm control/membership system and runs the native measurement plane. Its controller authority is unique; its node participation does not create a second identity or second authority.

- **VPS-0 — Controller + first Swarm Node.** It owns the one persistent controller signer and NetworkID, authoritative registry/policy, signed discovery and operator API. It also runs its native Ookla-compatible measurement service and participates as the first native Swarm member. It is counted exactly once in membership/capacity. The current recorded live configuration uses `STS_ROLE=controller` and `NodeActive=1`; do not describe the actual project topology as controller-only or say VPS-0 is outside the Swarm.
- **VPS-1 — external reference/backend, not an assumed Swarm member.** It is a protected existing Ookla F-Node/reference host. It may be used as an external V8 static measurement backend in an explicitly authorized test. That traffic and a successful official-client session do NOT prove VPS-1 enrolled in this Swarm. Do not count it as a Swarm member unless a separate, current, signed membership record proves enrollment. Default access is read-only; do not modify production Ookla/UAEG.
- **VPS-2 — next intended native Swarm Node.** It has not been deployed with this project, has no project daemon/identity, and is not enrolled, online, a backend, or a test participant. It is the target of the next clean deployment and acceptance campaign. It must not be described as already deployed or as a current second node.
- **Later VPS hosts — additional native Swarm Nodes.** They join through the same verified node installer and explicit owner consent.
- **Cloudflare Guest Discovery Worker(s) — optional external discovery/cache services.** They are not VPS hosts, nodes, members, measurement servers or controller replicas. They are shared by the NetworkID.

VPS labels identify infrastructure inventory and deployment order. They do not prove a host's membership. Membership is established only by the controller's durable, signed registry and current health/heartbeat evidence.

## 2. One host, two functions, one member record

The VPS-0 process has two distinct functional responsibilities on the same host:
1. **Controller authority:** sole policy, signer, NetworkID, enrollment/revocation, signed snapshots, locator announcements and operator administration.
2. **Native Swarm participation:** its own native Ookla-compatible measurement endpoint, node identity/member record, health/capacity and participation in eligible data-plane distribution.

These functions must not be confused. Controller authority is not replicated to peers. The native endpoint is not a controller authority. The combined VPS-0 host is counted once, never as two nodes.

The current binary exposes `STS_ROLE=controller` plus the optional `NodeActive=1` switch. For this project deployment, VPS-0 is expected to run with `NodeActive=1`; that setting enables the native measurement plane and the controller's self member record. A controller-only mode remains a supported software mode for other deployments/labs, but it is NOT the target operating topology for this project. If live VPS-0 is ever observed with NodeActive absent/0, record that as a deviation and blocker; do not reinterpret the project target to fit it.

A code/documentation distinction is mandatory: current source self-registers the controller's own member record when NodeActive=1. The target requires VPS-0 to be the first member. If any build/configuration path permits the controller to operate while missing that member record, treat it as a correctness defect to fix and test, not as a reason to classify VPS-0 as outside the Swarm.

## 3. What counts as proof

| Claim | Sufficient evidence | Not sufficient |
|---|---|---|
| VPS-0 is Controller | live health + valid signed discovery + persistent signer/NetworkID | DNS resolves or port 8080 opens |
| VPS-0 is first Swarm member | controller's own durable member record, same stable NodeID/identity, current healthy native endpoint and capacity/heartbeat semantics | merely running the controller API |
| VPS-1 is a Swarm member | current controller-signed membership record for VPS-1 and verified health | official Ookla registration, static backend traffic, `ss` connections or F-Node status |
| VPS-2 is deployed | operator-confirmed install on VPS-2, exact release digest, systemd/service evidence | installer exists, release published, VPS provider says host is provisioned |
| VPS-2 is enrolled | durable controller registry record + signed identity/endpoint + consent + successful heartbeat/health | daemon starts or installer prints local success |
| Multi-physical-node session | one unmodified official-client session with independently measured real DL and UL contributions on at least two physical Swarm members, coherent loss semantics and no single-node transit bottleneck | netns namespaces, two daemons in one CI host, a sandbox backend, multi-user parallel runs or V8 ingress relay |

The controller's `node_count`/registry and the evidence report must define whether counts include controller+node. The required rule is: VPS-0 is included once; Guest Workers and un-enrolled reference backends are excluded.

## 4. Data-plane target remains unchanged

The final target remains CONTRACT §0.7: one unmodified official Ookla client session, with actual DL and UL payload served by at least two physical Swarm members, independent per-node byte/counter evidence, loss-channel coherence, no result inflation, and no single node acting as the mandatory transit for all remote measurement payload.

V8 ingress-relay is an intermediate fallback only. VPS-0 may act as an ingress in that intermediate mode, but this does not satisfy the final target because remote payload traverses VPS-0. Guest Discovery and P2P membership/gossip never carry measurement payload.

C-1 ECMP namespace tests are LAB emulation only. They do not mean VPS-2 exists, that two physical Swarm nodes have been deployed, that VPS-1 is enrolled, or that anycast/L4 has been validated on the public network.

## 5. Deployment sequence and gate semantics

1. Correct and reconcile canonical docs; verify exact main SHA and CI.
2. Close V9 lab assertion/evidence defects and security/trust bootstrap blockers.
3. Produce a new signed release from exact green SHA; verify actual release URLs and clean-install lifecycle.
4. Operator-authorized VPS-0 update only if required, with backup/rollback; verify VPS-0 remains Controller + first native member.
5. Operator deploys VPS-2 from the new release. VPS-2 is the first NEW Swarm Node in this deployment phase; verify enrollment, peer discovery, health, capacity and restart/reboot persistence.
6. Validate the selected real network data-plane on VPS-0 and VPS-2 (and any other genuinely enrolled physical members) with one unmodified official client session, independent DL/UL and NIC counters, CPU, loss, no-transit proof, rollback and failure/recovery tests.
7. Keep V9 §0.7 open until physical acceptance passes. BETA_READY, BETA_DEPLOYED and PRODUCTION_FINAL are separate states under CONTRACT §0.4. A lab result, CI green, release tag or VPS-2 install alone cannot be called final acceptance.

## 6. Agent guardrails

- Never say “VPS-2 is already deployed”, “VPS-2 is a current backend/member”, or “VPS-1 is a Swarm node” without current evidence.
- Never describe VPS-0 as a controller outside the Swarm. It is Controller + first native Swarm member, counted once.
- Never infer membership from a static distributor backend list.
- Never confuse the host inventory label with the runtime role, membership role, official Ookla registration, or data-plane path.
- Never downgrade the §0.7 final target to V8 relay, multi-user distribution, multiple sessions, DNS round-robin, or a synthetic/lab-only demonstration.
- If source behavior and this target disagree, record an implementation gap and fix source/tests; do not weaken the architecture wording.
