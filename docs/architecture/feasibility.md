# Feasibility and Acceptance Verdict

**Last reviewed:** 2026-12-10  
**Binding target:** CONTRACT §6.

## 1. Verdict matrix

| Capability | Current evidence | Target status |
|---|---|---|
| Native Go Ookla-compatible daemon | Unit/e2e/protocol tests and historical official-client campaigns | Implemented for tested protocol scope; revalidate release SHA |
| Durable node identity and signed Controller membership | Go tests for consent, proof-of-possession, replay, signed snapshots and gossip | Implemented baseline; automatic admission semantics need migration for new ToS |
| Automatic membership on install + accept | Ordinary node role auto-enrolls after consent; legacy installer has consent/standalone variants | Partial; installer/role migration required |
| VPS-0 Controller + native node by default | Current source still requires NodeActive=1 | Not met |
| VPS-1 native member + Guest provisioner | Existing official Ookla ID 75239; prior project qualification was read-only | Not yet proven as Swarm member/provisioner |
| Full root-equivalent Controller management | Current code has typed drain/resume/restart/repair plus diagnostic | Not implemented |
| Shared node-signed Guest metadata bridge | Current Worker caches Controller-signed discovery only | Not implemented |
| P2P and Guest recovery during Controller outage | Existing signed snapshot gossip and optional Guest discovery cache | Partial; full node metadata and queued registration flow missing |
| V8 single-session connection distribution | Official-client live evidence via ingress proxy | Implemented intermediate; all remote payload transits ingress |
| V9 C1 ECMP lab | CI/netns A1–A7 lab evidence | PASS_LAB only |
| Final physical direct multi-node DL+UL in one session | No independent physical multi-VPS acceptance evidence | OPEN / NOT PROVEN |
| CI on exact final branch SHA | Must inspect GitHub Actions for the final commit | Not asserted here |
| Technical read-only architecture lock | CODEOWNERS exists; no ruleset/branch protection active at audit | Not enforced |

## 2. What is feasible and what remains unproven

The Go daemon, signed control plane, identity, consent, P2P and native protocol work provide a foundation. The final distribution design is not yet established. A relay can split client connections but does not remove the ingress throughput ceiling. Direct multi-node contribution requires a network topology that lets each selected physical node exchange payload directly with the client.

C1 ECMP lab evidence supports continued investigation but cannot establish provider behavior. The real deployment must validate provider anti-spoofing, routing symmetry, TLS identity, session affinity, UDP loss channel and per-node counters.

## 3. Root management feasibility

Full root-equivalent Controller authority is technically implementable with a dedicated privileged management agent and authenticated outbound control channel. The current typed maintenance code is not a partial version of this authority; it is a deliberately restricted older design. A new protocol, ToS version, installer migration, root-capable local executor, job audit and revocation/recovery behavior are required.

## 4. Guest bridge feasibility

The existing Worker provides signed Controller discovery cache and KV persistence. The target adds node-signed announcements and bounded registration queues. This is a protocol extension, not just a wording change. It must preserve independent verification, NetworkID isolation, sequence monotonicity, expiry, rate limits and no secrets/payload.

## 5. Go / TypeScript responsibilities

Go remains the native server, Controller, Agent and node identity/runtime language. TypeScript remains limited to Cloudflare Worker implementation and tests. Do not move native measurement or Controller authority into a Worker.

## 6. Decision

Do not declare Production Beta or Production Final from CI/lab evidence alone. Production Beta begins with operator deployment of VPS-2 after the new ToS/management/installer baseline is ready. Production Final requires the physical acceptance criteria in CONTRACT §6 and all security/soak/rollback gates.
