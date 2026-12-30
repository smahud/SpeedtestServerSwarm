# REQUIREMENT TRACEABILITY — V61 (2026-12-31)

Session: V61 — C-3′ baseline-lock pilot (Workstream A executed to the provider-edge boundary).
Baseline `95b1277` (V60 final). Evidence: [report/evidence/v61-c3pilot-fou-vxlan/](evidence/v61-c3pilot-fou-vxlan/).
Report: [2026-12-31-v61-execution.md](2026-12-31-v61-execution.md).

## Mandate-mapped rows (V61)

| # | Requirement (mandate section) | Implementation/verification | Evidence | Status |
|---|---|---|---|---|
| V61-1 | §5.1 Verify VPS-0 host/network recovery | host UP since 2026-12-27 11:26; public IP moved to `125.163.136.19` (mandate block stale); MCP/daemon/8080 healthy | session log + probes | VERIFIED |
| V61-2 | §5.2 All nodes reachable + expected signed release | 3/3 MCP reachable (hostnames); VPS-1/VPS-2 beta.9 digest==kit; **VPS-0 still beta.8** (interrupted deployment) | session log | VERIFIED (VPS-0 = NOT_VERIFIED for beta.9; Q-V61-3) |
| V61-3 | §5.3 Identities, roles, registration, service health, TCP/UDP 8080 | 3/3 daemons+executors active, TCP+UDP *:8080; membership healthy; 75239 listed functional; **16143 ABSENT** (host healthy) | session log | PARTIAL (16143 → Q-V61-2) |
| V61-4 | §5.4 Provider routing, public IP behavior, rp_filter, source validation, firewall | NAT forwarding matrix mapped per node (home: UDP 8080+3902 static; Proxmox: UDP 8080 only; edge SNAT-all-inbound; per-flow port remapping); uRPF-class behavior of the VPS-1 edge isolated and evidenced | evidence README + captures | VERIFIED |
| V61-5 | §5.5 Documented, reversible pilot topology | fou-IPIP (VPS-0) + vxlan-DR (VPS-2) designs documented with every required fix (inner-addr-on-tunl0, no-VIP-on-lo, nolearning, header-scoped nft) | evidence README §pilot | PASS_INFRA |
| V61-6 | §5.6 Reproduce C-3′ with the unmodified official CLI | full TCP sessions steered to the production daemon on VPS-2 (handshake + data + DSR replies with VIP source); **the provider edge kills every remotely-served session ~60 ms after data** (TTL forensics, 2 client vantages, ports 8081+8080, wrr correlation) → no complete client session possible | evidence: vps2-ttl/anyv/tcp, vps1-edge2 | **BLOCKED-EXTERNAL** |
| V61-7 | §5.7 Measure each node independently | daemon metrics on VPS-2 recorded the steered connections (`conn_open` from the edge-SNAT'd client) | session log | VERIFIED (to the RST boundary) |
| V61-8 | §5.8 Verify direct download egress from each serving worker | SYN-ACK/data egress observed with source = VIP from VPS-2 (V54-STRONG re-confirmed live); VPS-0 egress source preservation BLOCKED (home-router conntrack rewrite) | vps0-any3, vps2-anyv | VPS-2 PASS / VPS-0 BLOCKED |
| V61-9 | §5.9 Client-byte reconciliation with per-node counters | not reachable — no client session survives the edge long enough to carry measurement payload | — | NOT_VERIFIED (blocked upstream of this step) |
| V61-10 | §5.10 Loss coherence, session completion, rollback | rollback EXECUTED + VERIFIED (4/4 HELLO on the normal path, /hello ×3, listing intact, zero leftovers, `ip_forward` restored); loss coherence n/a (no complete session) | session log | rollback PASS / session n/a |
| V61-11 | §6 Workstream B (upload without transit) | the edge finding REFRAMES the upload problem (worker replies are killed for BOTH directions — every upload hypothesis must now answer the edge first); options recorded: Q-V61-1 provider, Q-V61-4 same-metro discriminator, Q-V61-5 overlay vantage | report PART 5 | REGISTERED |

## Standing gates (unchanged semantics; honest recomputation)

G1 PASS · G2 PASS · G3 FAIL (blocked externally at the provider edge; worker-side infrastructure now PASS_INFRA — major advance over V54) · G4 PASS (deterministic rollback verified) · G5 n/a (research session; no release candidate) · G6 NOT_VERIFIED. **BETA_READY NO; VPSxxx LOCKED.**

## Operator queue after V61

- **Q-V61-1 (P0)**: VPS-1 provider edge behavior (evidence package ready) — the binding prerequisite for ANY distributed session on endpoint 75239.
- **Q-V61-2**: 16143 absent from the platform listing (host healthy).
- **Q-V61-3**: complete the beta.9 deployment on VPS-0 (still beta.8) + live classification evidence on the production controller.
- **Q-V61-4**: netem discriminator (edge ACK-deadline vs pool anti-spoof) — decides whether a same-metro worker (Q-V54-2 successor) suffices.
- **Q-V61-5**: controlled-overlay client vantage (ZeroTier) for research-grade experiments.
