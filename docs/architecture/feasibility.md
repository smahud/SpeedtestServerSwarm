# Network feasibility verdict (P0) — data plane

Full analysis with evidence table: `evidence/p0-feasibility.md` (execution
workspace). Summary for the repository:

| Claim | Verdict | One-line reason |
|---|---|---|
| Single-session DL aggregation (official CLI, multiple VPS) | UNSUPPORTED | CLI resolves once, pins one endpoint, no redirect surface (0 HTTP requests during NetGauge runs) |
| Single-session UL aggregation | UNSUPPORTED | same mechanism on the upload direction |
| Multi-user aggregate capacity | PARTIAL (design-supported) | DNS round-robin / L4 distribution splits USERS across nodes; requires per-node TLS identity + provider policy; not single-session |
| Control-plane cooperation (discovery, gossip, policy) | VERIFIED (design) | standard HTTPS + DNS; no Ookla cooperation needed |
| Native daemon ↔ official CLI | VERIFIED upstream (TS reference, 3/3 lab runs); Go port pending re-verification | byte-parity locked by tests; CLI battery not yet run against Go daemon |

Provider prerequisites for the multi-user capability: all nodes in an
endpoint group hold the endpoint TLS identity; provider permits multiple
A/AAAA records and equal service quality; no shaping (Ookla acceptance
policy, fetched 2026-11-27).

## What this project does NOT do

- No client patches, wrappers, interception, IP spoofing, DNS manipulation
  of official endpoints, or submission of experimental results to public
  Ookla systems.
- No relay/tunnel presented as "aggregation" — measured in the upstream
  audit to lock every lane at the relaying VPS's egress (429–473 Mbps).
- No single-session aggregation code path exists to enable.
