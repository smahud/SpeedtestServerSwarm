> **HISTORICAL / SUPERSEDED — NOT CURRENT EXECUTION INSTRUCTIONS (2026-12-10).** This file is preserved as a dated milestone record. It is subordinate to [START_HERE](START_HERE.md), [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md), [CONTRACT](../../CONTRACT.md), [Operator Decision Baseline](OPERATOR_DECISION_BASELINE_2026-12-10.md) and [V11 P0 master prompt](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md). Any older ToS, installer, enrollment or host-administration instruction that conflicts with those current sources is superseded. Do not execute this historical prompt as a current task.

---

# MASTER PROMPT V9 — True Distributed Payload (EXECUTION RECORD)

Status: **ACTIVE execution prompt/record** (delivered by the operator
2026-12-07). This document supersedes
[MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md)
as the active execution prompt (V7B remains history with a completion
record), and it records the V9 owner decision that CONTRACT §0.6.1/§0.7
now binds. Read together with [START_HERE.md](START_HERE.md), the binding
[CONTRACT.md](../../CONTRACT.md) (§0.6.1 and §0.7 in particular), the
[contradiction-matrix audit](../../report/2026-12-07-v9-documentation-audit.md)
and [CURRENT_STATE.md](CURRENT_STATE.md).

The operator delivered this prompt together with session-scoped
infrastructure credentials (GitHub PAT, UAEG agent keys, Cloudflare
API access, and a mock server-ID map for official-CLI hosts-override
testing). **Credentials are NEVER committed to this repository, reports
or logs** (CONTRACT §0.5 discipline); each session receives its own
operator-supplied set. Only non-secret operational facts (hostnames,
IPs, zone identifiers already public in the repo history, the mock
server-ID list used for hosts-override testing) may be referenced.

Below is the operator's prompt, preserved (credential block removed),
followed by the binding interpretation recorded at execution time.

---

## Master Prompt V9 — CONTRACT-FIRST ARCHITECTURE CORRECTION & TRUE DISTRIBUTED PAYLOAD

Repository: `smahud/SpeedtestServerSwarm`. Branch utama: `main`.
Current audited HEAD: `2dc9d054d29c505a68349bc12e79965fc9722c9d`.

### 1. ABSOLUTE PRIORITY

This project is CONTRACT-FIRST. `CONTRACT.md` is the highest binding
product and architecture authority. No implementation preference,
existing code, historical prompt, AI assumption, convenient workaround,
CI result, or previous agent decision may override the contract. The
first task is NOT coding. The first task is a complete repository
documentation and architecture audit: read CONTRACT.md, README.md,
docs/context/START_HERE.md, docs/context/CURRENT_STATE.md,
docs/architecture/*, docs/operations/*, docs/research/*,
docs/validation/*, docs/learning_module/*, relevant docs/context/*
execution history, report/REQUIREMENT_TRACEABILITY.md, all V2–V8
execution records, current implementation and tests — complete files,
not excerpts. Inspect actual GitHub main HEAD, branches, PRs, commits,
releases and CI. Do not trust historical status claims without
verifying their exact commit and evidence.

### 2. NON-NEGOTIABLE PRODUCT OBJECTIVE

Build a TRUE cooperative Ookla Speedtest Server Swarm. The official
Ookla clients must remain unmodified. The final objective: ONE genuine
official client measurement session must be served by MULTIPLE physical
Swarm nodes, with actual Download and Upload payload work distributed
across those nodes. The objective is NOT merely: distributing connection
setup; distributing control requests; distributing metadata;
distributing monitoring; running multiple independent clients;
forwarding all measurement payload through one overloaded ingress; or
presenting a relay architecture as distributed capacity. A single node
must not become the mandatory transit bottleneck for all large
measurement payload. The architecture must distribute actual payload
handling and usable network capacity. This is a mandatory acceptance
target, not an optional optimization.

### 3. V8 MUST BE AUDITED HONESTLY

V8 currently demonstrates: protocol-aware official-client handshake
handling; single-session multi-backend connection distribution; actual
remote backend payload processing; live per-backend byte attribution;
official CLI PASS_REAL evidence. However, V8's ingress-relay topology
still transports remote backend payload through the ingress node. Its
aggregate throughput remains limited by the ingress network capacity.
Therefore V8 is an intermediate implementation, NOT proof that the final
distributed-capacity objective has been achieved. Do not remove its
useful protocol research or tests. Do not call it final.

### 4. REQUIRED DOCUMENTATION CORRECTION — FIRST MILESTONE

Before modifying production code: (1) produce a contradiction matrix
covering every canonical and historical document; (2) correct stale
statements, especially START_HERE's obsolete prohibition of
single-session distribution; (3) reconcile CONTRACT §0, §0.2.2, §0.6
and the V8 architecture documents; (4) establish one unambiguous
hierarchy: CONTRACT = binding invariants and acceptance; README =
accurate user-facing product description; START_HERE = mandatory
new-agent entry point; CURRENT_STATE = actual current repository and
operational state; architecture documents = implementation-neutral
technical contracts; historical prompts/reports = evidence and history,
never conflicting authority; (5) preserve historical records; do not
rewrite history to make old decisions appear different; (6) add explicit
target-versus-implementation status labels; (7) update requirement
traceability; (8) add a durable V9 execution handoff. No agent may need
chat history to understand the project; every future session must be
able to recover complete context from Git. Commit and push the
documentation milestone first.

### 5. DISTRIBUTED DATA-PLANE INVESTIGATION

Investigate technically viable ways to distribute one pinned
official-client session across physical nodes without a single node
carrying all backend payload transit. Evaluate alternative
architectures objectively. Possible research directions include: L4
packet steering; direct-server-return approaches; kernel-level routing
and eBPF; native endpoint distribution; connection-specific backend
selection; return-path symmetry and routing constraints; TCP connection
and source-address preservation; UDP loss-channel coherence; TLS and
official client protocol behavior; DL and UL asymmetry; network
interface capacity and CPU limits. Do not assume any technology works
until tested. Do not introduce custom client modifications. Do not
manipulate Ookla results. Do not introduce a new mandatory paid external
service. Do not silently change the single-controller authority model.
If a proposed design still sends all payload through one node, reject
it as final architecture.

### 6. SWARM COOPERATION

Preserve and complete: one Master Controller on VPS-0; stable NetworkID
and controller trust identity; signed discovery and mutable locator;
automatic membership and endpoint propagation; bounded transitive P2P
gossip; node health and real capacity awareness; automatic node
enrollment; long-offline recovery; partition recovery; Guest Discovery
as optional shared Cloudflare discovery/cache only; controller-only
policy authority; typed, consent-based maintenance; no arbitrary remote
shell; no payload relay through Cloudflare Guest. All nodes must learn
and share verified swarm information. The system must continue native
serving and authorized peer discovery during controller outage whenever
a trusted path remains available.

### 7. ACCEPTANCE TESTS

Do not accept architecture based on diagrams or simulated claims.
Require real tests with unmodified official Ookla clients. For one
session, prove: at least two physical nodes contribute actual DL
payload; at least two physical nodes contribute actual UL payload;
per-node bytes are measured independently; client completes
successfully; measurement semantics and packet-loss coherence remain
correct; no single node is forwarding all remote payload; no artificial
result inflation; no hidden throughput bottleneck; CPU and network
interface utilization are recorded; aggregate throughput and per-node
contributions are reported. Scale tests must increase the number of
actual physical nodes where possible. Lab results and real VPS results
must be separately labeled. If the target is not met, report NO-GO.

### 8. VPS AND OPERATIONAL CONSTRAINTS

VPS-0 remains the Master Controller. VPS-1 is protected production
infrastructure; default read-only. VPS-2 deployment is operator-only.
Do not modify UAEG, firewall, DNS, production services or VPS-2 without
authorization. Swarm's mandatory inbound port remains 8080.
Installation must remain simple, configuration-first, repeatable and
safe. No manual editing of the entire node registry. NodeActive=1 must
not appear in default templates. Preserve existing identity, trust and
consent. Never expose credentials or private keys in Git.

### 9. IMPLEMENTATION DISCIPLINE

Keep the architecture simple. Prefer existing Go code, standard library,
existing systemd deployment, and current state storage. No unnecessary
microservices, Kubernetes, message brokers, database migration, or
unrelated dashboard redesign. Preserve working V8 functionality until a
tested replacement exists. Use small, reviewable commits. Every pushed
commit must trigger GitHub Actions and reach GREEN on its exact SHA. No
CI bypass, no force-push, no hidden failing jobs. Fix actual failures
instead of retrying until green.

### 10. RELEASE AND HANDOFF

Do not publish a production-final claim based on CI alone. Update
CONTRACT.md, README.md, docs/context/START_HERE.md,
docs/context/CURRENT_STATE.md, architecture documents,
report/REQUIREMENT_TRACEABILITY.md, and a new dated V9 execution report.
Every report must identify: exact commit SHA; tests and environment;
physical nodes used; real measured payload bytes; throughput per node;
ingress/egress utilization; known limitations; outstanding operator
actions; rollback procedure; next session entry point. Never claim
completion without evidence.

### 11. FINAL DELIVERY

Return a comprehensive report: (1) documentation contradiction audit;
(2) corrected binding contract; (3) architecture feasibility and
alternatives; (4) V8 shortcomings; (5) implementation changes; (6)
exact test results; (7) exact GitHub CI results; (8) remaining
blockers; (9) VPS readiness; (10) next executable milestone. The
ultimate criterion is actual distributed DL/UL payload serving by
multiple physical nodes for an unmodified official Ookla client, without
a single-node payload transit bottleneck. Do not redefine this objective
to make the project appear complete.

---

## Binding interpretation (recorded at V9 execution, 2026-12-07)

1. The V9 owner decision is recorded in CONTRACT §0.7: the FINAL
   acceptance target is a single official-client session served by
   multiple physical nodes with real DL/UL payload on at least two of
   them, with NO single node as the mandatory transit for all remote
   measurement payload. V8 (ingress-relay) is labeled INTERMEDIATE and
   its PASS_REAL evidence stands only for what it proves (connection-
   level distribution, remote payload processing, per-node attribution,
   official-client completion) — not for the §0.7 target.
2. The documentation correction milestone (master prompt §4) was
   executed first: contradiction matrix
   (report/2026-12-07-v9-documentation-audit.md), CONTRACT/README/
   START_HERE/CURRENT_STATE/architecture/operations corrections,
   traceability V8/V9 rows, and this durable handoff.
3. The distributed data-plane investigation (§5) is framed — with
   candidate directions and honest NOT-VALIDATED labels — in
   docs/architecture/distributed-data-plane-research.md. No candidate
   is claimed to work until tested.
4. The V8 prompt itself was never committed to this repository (the
   V8 execution record references a docs/context upload that does not
   exist — contradiction matrix finding F-V8-06). This V9 record
   restores the durable chain: every future prompt/decision must be
   committed as a dated docs/context record.

## Next-agent entry point

Read START_HERE → CONTRACT §0.6.1 + §0.7 → the contradiction matrix →
CURRENT_STATE → the V8 architecture/runbook docs and the distributed
data-plane research doc. The V8 ingress is LIVE on VPS-0 (static
backend = VPS-1:8080, metrics JSONL active, live PASS_REAL proof
recorded at commit 2dc9d05 and now transcribed into the V9 execution
report). The next milestone after the documentation correction is the
distributed data-plane investigation execution: prototype and test the
most promising steering candidates from
docs/architecture/distributed-data-plane-research.md under the §7
acceptance protocol, with lab and real VPS evidence separately labeled.
