# REQUIREMENT_TRACEABILITY — V54 session (C-3' real-fleet feasibility + P0 rotation closure)

**Session:** SSC-V54 · 2026-12-28 · Baseline `main` @ `b3c53c962b9f01dd1f6ce5d5ac77c8cee60b40f4` (post-V53).
**Mandate:** operator-supplied standing charter (labeled V48) + full fleet credentials + "commit/merge/push, main only". Executed as V54 (next free number; repository is post-V53).
**Evidence:** [report/evidence/v54-c3pilot-feasibility/](evidence/v54-c3pilot-feasibility/) · Session report: [report/2026-12-28-v54-c3pilot-feasibility-executed.md](2026-12-28-v54-c3pilot-feasibility-executed.md).

## V54 items

| ID | Requirement / question | Result | Evidence | Label |
|---|---|---|---|---|
| V54-01 | Fleet reachable over authorized UAEG MCP from the execution environment; read-only health snapshot | 3/3 nodes authenticated (root); services active; v1.6.0-beta.8 uniform; controller discovery signed (locator_rev 7, node_count 3); external `/hello` 200 ×3 | 01, 02 | OBSERVED |
| V54-02 | Member topology for C-3' roles (directly-attached public IP vs NAT) | Exactly ONE member (VPS-1, the ingress) has a directly-attached public IPv4; VPS-0 NAT-fronted (172.16.103.103/23, dynamic ISP); VPS-2 Proxmox LXC (192.168.50.253/24, shared kernel, no module access) | 01 | OBSERVED |
| V54-03 | Ingress (VPS-1) C-3' readiness | ipvsadm v1.31 installed; ip_vs/ip_vs_rr/ipip load cleanly; ip_forward already 1; IPVS table never populated; production endpoint 75239 healthy throughout; all changes reverted at session end | 01, 05 | VERIFIED |
| V54-04 | DSR egress leg: can a NAT-fronted worker emit VIP-source packets that traverse its NAT + internet? | YES for both workers (payload-verified markers captured at VPS-1's segment). VPS-2: id-intact = zero conntrack processing (VERIFIED-STRONG). VPS-0: traversal proven, id remapped, source masked by edge (VERIFIED-WEAK). Assumption "NAT makes DSR impossible" DISPROVEN for source-subnet-matched masquerade NATs | 03, _vps1-captures | VERIFIED-STRONG / VERIFIED-WEAK |
| V54-05 | IPIP inbound steering leg: ingress→worker kernel tunnel delivery | BLOCKED for every current worker. VPS-2: `ip tunnel add` fails ("No such device") + port-based NAT (new inbound ICMP to LXC not delivered — only RELATED ICMP passes). VPS-0: encapped proto-4 packets emitted by VPS-1 (tcpdump) but never arrive (raw proto-4 listener zero; inner ping 0/6) | 04, _vps1-captures, _vps0-captures | BLOCKED / OBSERVED |
| V54-06 | C-3' PASS_REAL pilot executability on the current fleet | NOT executable — blocked at the inbound leg (fleet composition), NOT at the mechanism: egress proven, lab CI-green, ingress ready. Unlock = one additional member with directly-attached public IP + ip_vs/ipip access | 03 + 04 + V53 lab CI #918 | BLOCKED (Condition C — infrastructure) |
| V54-07 | Userspace-UDP steering alternative | REJECTED without build — would put payload through coordinator userspace, violating the row-02 coordinator-payload-free semantics | 04 (rationale) | REJECTED |
| V54-08 | Watch cycle (5 channels; register reopening conditions) | ALL QUIET: no D5/D6/W4 keys; CLI artifacts 403 (H-V49-08 unchanged); config-sdk 13-field pin holds; OoklaServer stable byte-identical to pin `ce180aa3…159` (downloadable from this vantage) | 06 + cli-config.json + config-sdk.json | OBSERVED |
| V54-09 | P0 security: rotate the repo-exposed VPS-1 agent secret | EXECUTED `k-9906c5d6c249 → k-6d9078dddd1a`; OLD secret verified DEAD (HTTP 401 "invalid or revoked"); daemon unaffected; new secret preserved only in /root/v54-rotation.txt (600) for operator; VPS-0/VPS-2 keys untouched; git history not rewritten | 07 | VERIFIED |
| V54-10 | Fleet hygiene findings | VPS-2 "load 8.3" = shared Proxmox host kernel load (container processes idle) — capacity caveat for worker roles on shared LXC; VPS-2 daemon sees only the NAT gateway IP (192.168.50.1) for public clients (known edge behavior, re-observed); official CLI 1.2.0.84 pinned digest present on VPS-1 | 01, 02 | OBSERVED |
| V54-11 | Official-client launch discipline | ZERO official-client launches this session (no executable mechanism to test; instrument ready on VPS-0 for the future pilot). No published results, persisted=false discipline moot this session | report §7 | HELD (AUD-36/44) |
| V54-12 | Frozen constraints | No evaluator/gate/threshold/locked-doc change; no DNS/Cloudflare/Ookla-registration mutation; no relay introduced (kernel steering only, fully reverted); no secret values in evidence (secret-scan zero hits) | all | HELD |

## Register updates (per the V53 hypothesis register)

* **H53-13 (C-3' node-controlled steering):** PASS_LAB stands; real-fleet feasibility now SPLIT — egress leg VERIFIED live (V54-04), inbound leg BLOCKED on current fleet (V54-05/V54-06). Reopening condition: operator procures one public-IP worker (Q-V54-2).
* **H53-10 (admission fail-fast):** unchanged.
* **H52-10 / R1 multi-registration, R2 Speedtest Custom, R3 platform activation:** unchanged (operator decisions, carried).
* **New H54-1:** "any NAT fronting a worker kills DSR" — DISPROVEN (V54-04) for source-subnet-matched masquerade NATs (Proxmox confirmed id-intact; home-router case partial).
* **New H54-2:** "IPIP can traverse NAT-fronted workers" — DISPROVEN on both current workers (V54-05); proto-4 dies at port-based NAT hops.

## Acceptance after V54

G1 preserved · G2 preserved · **G3 FAIL (honest — no executable mechanism on current fleet)** · G3-D preserved (zero-relay held; all steering reverted) · G4 unchanged · G5 PASS (process; this register + evidence) · **G6: audit prerequisite (rotation) EXECUTED — operator sign-off pending Q-V54-1 collection** → **BETA_READY NO / VPSxxx LOCKED unchanged.**
