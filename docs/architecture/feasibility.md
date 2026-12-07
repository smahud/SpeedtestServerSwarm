# Network feasibility verdict (P0) — data plane

**Physical topology note:** VPS-0 is Controller + first native Swarm Node; VPS-1 is an external reference/backend unless signed membership proves enrollment; VPS-2 is not deployed/enrolled and is the next intended member. The V9 C-1 two-namespace CI lab is not physical multi-node acceptance. See [topology-and-deployment-state.md](topology-and-deployment-state.md).

Full analysis with evidence table: `docs/research/p0-feasibility.md` (in-repo; the original private execution
workspace). Summary for the repository.

| Claim | Verdict | One-line reason |
|---|---|---|
| Single-session DL aggregation (official CLI, multiple VPS) | PASS_REAL within one pinned endpoint (V8, INTERMEDIATE — ingress-relay bound); UNSUPPORTED across endpoints/DNS | The client pins ONE endpoint and never re-resolves — but its independent per-connection handshakes let an ingress distribute measurement connections across backends (diversion-lab 3/3; live official-client proof 2026-12-07) |
| Single-session UL aggregation | PASS_REAL within one pinned endpoint (V8, INTERMEDIATE) | same mechanism on the upload direction (live: UL 156→226 Mbps) |
| Cross-endpoint / DNS round-robin single-session split | UNSUPPORTED | CLI resolves once, pins one endpoint, no redirect surface (0 HTTP requests during NetGauge runs) |
| Multi-user aggregate capacity | PARTIAL (design-supported) | DNS round-robin / L4 distribution splits USERS across nodes; requires per-node TLS identity + provider policy; not single-session |
| Control-plane cooperation (discovery, gossip, policy) | VERIFIED (design) | standard HTTPS + DNS; no Ookla cooperation needed |
| Native daemon ↔ official CLI | VERIFIED upstream (TS reference, 3/3 lab runs); Go port verified by the V6/V7 official-CLI campaigns | byte-parity locked by tests; official CLI EXIT=0 against the Go daemon (VPS-1 campaign 9/9) |

Provider prerequisites for the multi-user capability: all nodes in an
endpoint group hold the endpoint TLS identity; provider permits multiple
A/AAAA records and equal service quality; no shaping (Ookla acceptance
policy, fetched 2026-11-27).

**V8 reconciliation (owner decision 2026-12-07):** the original
"UNSUPPORTED" verdict for single-session aggregation was scoped to
cross-endpoint and DNS schemes, which remain unsupported. The V8
single-session multi-node capability works WITHIN the pinned endpoint
(per-connection distribution by an ingress), is implemented and
live-proven (PASS_REAL, recorded 2026-12-07 — see
[single-session-distribution.md](single-session-distribution.md)).
The honest bound: aggregate session throughput is capped by the ingress
node's port capacity, because relayed backend traffic transits the
ingress.

**V9 reconciliation (owner decision 2026-12-07, CONTRACT §0.7):** the
ingress-relay bound above makes V8 an INTERMEDIATE milestone, not the
final verdict. The FINAL target — actual DL/UL payload distributed across
physical nodes with NO single-node payload-transit bottleneck — is now a
binding acceptance target under active INVESTIGATION
([distributed-data-plane-research.md](distributed-data-plane-research.md));
C-1 has namespace-emulation LAB evidence only (A1-A3/A5); A4/A6/A7 remain PARTIAL, and no public-network/physical-node candidate is validated. This
file's earlier "UNSUPPORTED" scopes remain accurate for cross-endpoint and
DNS round-robin schemes only. The full evidence table lives at
`docs/research/p0-feasibility.md` (in-repo; the "evidence/" workspace
path referenced below is the original private execution workspace).

## What this project does NOT do

- No client patches, wrappers, interception, IP spoofing, DNS manipulation
  of official endpoints, or submission of experimental results to public
  Ookla systems.
- No relay/tunnel presented as "aggregation" beyond the ingress-egress
  bound — measured in the upstream audit to lock every lane at the
  relaying VPS's egress (429–473 Mbps); the V8 distributor documents the
  same bound instead of hiding it.
- No synthetic capacity, inflated results, or measurement manipulation of
  any kind.
