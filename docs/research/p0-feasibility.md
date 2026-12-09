> **RESEARCH / EVIDENCE SCOPE NOTICE — 2026-12-09:** This material remains useful for its original research question and test scope, but does not override the operator-approved current architecture in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any old assumptions about optional/manual membership, VPS-1 as an external reference, typed-only maintenance, or cache-only optional Guest are superseded. Preserve raw evidence; re-evaluate conclusions against the current mandatory requirements: automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioner, shared signed metadata bridge, and direct multi-node DL/UL payload in one official-client session.

---

> **Historical research record (2026-11-27), partially superseded by
> dated owner decisions:** the N04/N05 "UNSUPPORTED" verdicts were scoped
> to cross-endpoint/DNS single-session schemes and remain accurate for
> that scope. WITHIN one pinned endpoint, per-session multi-node
> distribution was later implemented and live-proven (CONTRACT §0.6,
> V8, PASS_REAL 2026-12-07), and the final no-transit-bottleneck target
> is CONTRACT §0.7 (V9, INVESTIGATION — see
> docs/architecture/distributed-data-plane-research.md). Preserved as the
> original evidence base; do not read it as the current capability verdict.

# P0 — Native data-plane feasibility verdict (2026-11-27)

Question (master prompt §5): *can an unmodified official Ookla CLI legitimately
measure an authorized service endpoint using independent capacity from multiple
VPS, in both DL and UL, without a common bottleneck?*

## Method

Evidence base: upstream pinned snapshot v1.7.0 @ `1a7629f5f3eab814510d0583b74f8dfd74479134`
(private-ref workspace: `validation/`, `docs/`, `speedtest-cli_analysis/`,
`reverse-engineered/typescript/src/server/`), plus official Ookla policy pages
fetched 2026-11-27 (`evidence/web-research.md`). No new live two-node
experiment was run: VPS-1 is a production Ookla-registered host requiring an
explicitly authorized maintenance window, and the sandbox cannot originate
authorized client traffic from the involved networks. The verdict is therefore
derived from reproduced, pinned upstream observations (which included real
official-CLI runs), not new measurements — limitation stated, not hidden.

## Verdict matrix

| Capability | Verdict | Evidence |
|---|---|---|
| N04 Single-session DL aggregation (multi-VPS, one CLI test) | **UNSUPPORTED (for the official CLI)** | CLI opens many connections but they all carry the same endpoint `host:port` resolved once; it has no redirect surface (0 HTTP requests during NetGauge runs; encrypted-binary hello then plaintext; documented in `validation/OFFICIAL_CLI_RESULTS.md` + `docs/DIRECT_EDGE_LANE_2026-11-27.md` §2). All payload flows to ONE endpoint address; adding a second VPS behind one hostname = L4/L7 distribution at best (split across *sessions*, not within one session). |
| N05 Single-session UL aggregation | **UNSUPPORTED (for the official CLI)** | Same mechanism; UL is `UPLOAD <n> <ms> <c>` frames on the same pinned connections. DSR-style tricks do not apply: client validates one TCP identity, one destination. |
| N06 Multi-user aggregate capacity (independent sessions) | **PARTIAL — design-supported, provider-dependent** | DNS round-robin / L4 distribution across healthy nodes gives different *users* different nodes; aggregate capacity across users grows. Requires: all nodes eligible for the endpoint's TLS identity, consistent service quality, and (for official hosting) Ookla acceptance per node + provider permission. Not single-session. |
| N03 Network feasibility (control plane) | **VERIFIED as design** | Discovery/membership/gossip need no Ookla cooperation; standard HTTPS + DNS. No provider obstacle identified for control plane on 443-outbound. |
| Official-CLI compatibility of native daemon | **VERIFIED (upstream evidence, to be re-verified against the new Go daemon)** | Upstream TS daemon passed 3/3 official CLI runs (exit 0, DL/UL/loss complete) in lab; parity semantics extracted to protocol spec; new Go port must re-run the same authorized lab battery. |

## Why single-session aggregation is unsupported (mechanism, not policy)

The official CLI: (a) resolves the endpoint once per run and pins it;
(b) opens 8–32 parallel connections to that single address;
(c) has no HTTP redirect surface on the NetGauge path;
(d) validates a single TLS/connection identity per connection.
A "swarm" of N VPS behind one hostname is invisible to the client: each
session lands on ONE node. Splitting a single session's TCP connections
across nodes requires a shared L4 VIP (provider anycast/cluster IP) — the
upstream audit already measured that a central relay/tunnel bottleneck
cancels any gain (all relay lanes locked at VPS egress 429–473 Mbps).
Provider-native VIP/DSR could change this in theory, but:
- no such support exists for these two providers (independent VPS, no L4 VIP product),
- DSR does not prove upload aggregation,
- and it would require topology the client was never designed to validate.

Per the master prompt's honesty rules, the Swarm ships **multi-user aggregate
capacity as its real cooperative capability**; single-session aggregation is
implemented NOWHERE and claimed NOWHERE.

## What IS cooperatively real in the Swarm

1. **Multi-user aggregate capacity** via DNS round-robin across independently
   capable nodes (each node serves full sessions alone).
2. **Shared network intelligence** (capacity, health, latency, loss per node)
   so the swarm ranks and evicts; nodes self-publish measured available
   capacity, corroborated by peers.
3. **Independent native nodes**: every healthy node is a complete standalone
   OoklaServer-compatible endpoint.

## Provider prerequisites for multi-user aggregation

- Every member node of an endpoint group must hold the endpoint's TLS cert
  (or share DNS-01 issuance), serve identical policy, and be individually
  able to carry full user sessions.
- Official speedtest.net hosting additionally requires Ookla acceptance per
  host (8080+5060, ≥1 Gbps, no shaping) — NOT requested or claimed here;
  this project's public framing is "independent deployment", not
  "registered Ookla host".

## Blocking gates for stronger claims

| Gate | Status |
|---|---|
| Two-node authorized live experiment (VPS-0 + VPS-1) | NOT RUN — requires operator-approved window on VPS-1; plan in `docs/operations/` for when granted |
| Provider L4 VIP / shared ingress support | NOT AVAILABLE for these providers |
| Official-CLI lab re-verification against the NEW Go daemon | BLOCKED in sandbox — no authorized CLI environment from this network; differential tests vs pinned upstream semantics are the interim gate (see tests/) |
