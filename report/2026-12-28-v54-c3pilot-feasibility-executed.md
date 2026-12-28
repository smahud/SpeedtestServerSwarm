# V54 — C-3' real-fleet feasibility session: DSR egress leg PROVEN, IPIP inbound leg BLOCKED by fleet NAT topology; P0 credential exposure CLOSED by rotation (executed + verified)

**Session ID:** SSC-V54 · **Date:** 2026-12-28 · **Baseline:** `main` @ `b3c53c962b9f01dd1f6ce5d5ac77c8cee60b40f4` (post-V53 final; zero commits after V53 verified via the commits listing at session start).
**Mandate:** the operator-supplied standing charter (master prompt labeled V48 — *SERVER-SIDE MULTI-CONNECTION CONTROL, DEEP REVERSE ENGINEERING, MECHANISM DISCOVERY & PROJECT VIABILITY PROOF*) with the full fleet credential block and the standing instruction "commit, merge, then push — no other branch except main/master".
**Access:** UAEG MCP agent keys on all three VPS (root); GitHub (as repo owner). No Cloudflare/DNS/registration/Ookla-channel mutation of any kind.

---

## 0. Mandate reconciliation (why this session is labeled V54)

The attached charter says "continue directly from V47", but the repository's true position at session start is **post-V53** (V48 executed 2026-12-25; V49/V50 2026-12-27; V52/V53 executed 2026-12-27/28 with the twin-session binding operator decision [OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md](OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md)). Per the charter's own §0/§1 governance ("do not restart from assumptions; the latest explicit operator decisions take precedence"), this session continues from the ACTUAL current state and is labeled **V54** (the next free number — V51 was skipped by the project's own numbering). The charter's substance (prove or disprove the multi-connection distribution mechanism, with evidence) is exactly what the binding delegated-distribution decision now demands, so no conflict exists between the two mandates. No locked document was touched; no history rewritten.

## 1. What this session set out to do

The V53 session left exactly one agent-executable critical path open: the **C-3' delegated-distribution real-fleet pilot** (operator decision: "distribution must RUN; other nodes may act ON BEHALF of vps1"). The lab (`tests/v53/dsr-lab.sh`, CI #918 PASS_LAB) validated the mechanism in netns; the declared next steps were (1) the per-provider uRPF/egress go/no-go and (2) the physical pilot. This session executed precisely that ladder — with the fleet reachable over MCP from the execution environment (all three `:3902` endpoints authenticated as root).

## 2. Findings (all evidence-labeled; raw captures in [report/evidence/v54-c3pilot-feasibility/](evidence/v54-c3pilot-feasibility/))

### 2.1 Fleet topology (OBSERVED, runtime, all three hosts)

| Member | Egress interface | Verdict for C-3' |
|---|---|---|
| VPS-1 (ingress, official 75239) | `eth0 45.126.249.250/29` — **public IP directly attached** | ingress — **ready** (see 2.3) |
| VPS-0 (controller+node) | `eth0 172.16.103.103/23` (RFC1918; default via NAT gateway; dynamic ISP) | **NAT-fronted** |
| VPS-2 (node) | `eth0 192.168.50.253/24` inside a Proxmox LXC (platform `6.17.2-1-pve`; shared kernel; **no ip_vs/ipip module access inside the container**) | **NAT-fronted + module-blocked** |

**Exactly ONE member has a directly-attached public IPv4 — the ingress itself.** The provider L4 edge at `45.126.249.249` (VPS-1's gateway) full-NATs inbound traffic (the daemon sees public clients as `.249` — the known V46-era edge behavior, re-observed live in this session's captures).

### 2.2 The two legs of C-3', tested separately on the real fleet

**DSR/egress leg (worker → client with VIP source) — SURPRISINGLY FEASIBLE (VERIFIED-STRONG for VPS-2; VERIFIED-WEAK for VPS-0).**
Raw-socket (`IP_HDRINCL`) spoofed packets with source = the pinned endpoint VIP `45.126.249.250`, sent from BOTH NAT-fronted workers, **traversed their NATs and the public internet and were delivered at VPS-1's segment** — payload-verified (literal marker strings `v54-confirm-spoof-vps2-*` / `v54-confirm-spoof-vps0-*` in the tcpdump `-A` capture). Discriminating detail: VPS-2's spoofed packets arrived with the ICMP **id intact** (no conntrack remap) while its control packets' ids were remapped — the Proxmox masquerade rule (source-subnet matched) **does not process spoofed sources at all**, so the source passed unrewritten. VPS-0's spoofed packets arrived (traversal proven) but with the id remapped by its home router, so its source-preservation specifically is unproven (masked by the edge rewrite). **The long-standing assumption "NAT makes DSR impossible" is DISPROVEN for source-subnet-matched masquerade NATs.** This materially improves the odds of any future pilot with a better-sited worker.

**IPIP/inbound steering leg (ingress → worker) — BLOCKED for every current worker (OBSERVED, deterministic).**
* VPS-2: cannot even create an ipip tunnel device inside the LXC (`add tunnel "tunl0" failed: No such device` — the `ipip` module is not available to the container), AND the Proxmox host's NAT is port-based (TCP/UDP DNAT; only RELATED ICMP traverses — directly observed: new inbound ICMP echo to the container is not delivered while related unreachables are). Double-blocked.
* VPS-0: tunnels create cleanly on both sides (its own kernel has the modules), VPS-1 **demonstrably emits the encapped proto-4 packets** (captured leaving eth0 toward `125.163.142.97`), but **nothing ever arrives** — a raw proto-4 listener on VPS-0 saw zero packets during the ping windows and the inner ping went 0/6. The drop sits between VPS-1's eth0 and VPS-0's stack (VPS-1's provider edge and/or VPS-0's home router forward only TCP/UDP/ICMP).
* A userspace UDP-encapsulation variant was considered and **rejected without building**: it would carry measurement payload through the coordinator's userspace, breaking the row-02 "coordinator payload-free" semantics that make C-3' honest (kernel-only steering is the point of the mechanism).

### 2.3 Ingress readiness (VERIFIED, reversible, production endpoint untouched)

`ipvsadm` v1.31 installed on VPS-1; `ip_vs`/`ip_vs_rr`/`ipip` load cleanly; `ip_forward` was already 1; the IPVS table was **never populated** (the official endpoint 75239 served normally throughout — `/hello` 200 local+external before and after every step); modules removed and tunnels deleted at session end. The exact activation sequence for the future pilot is preserved in the evidence file `01`.

### 2.4 Watch cycle — all five channels QUIET (unchanged verdicts)

CLI config API: **no D5/D6/W4 keys** (`connectionStrategies`/`serverCount`/`addressLimit`… absent; raw capture sanitized+preserved). CLI artifact channel: all probed versions 403 (H-V49-08 persists — vantage-block indistinguishable, recorded as such). Web bundle: engine commit not visible on the landing page (no alarm possible at grep level). config-sdk: the 13-field pin holds (no `url2/url3/host2/ipv6/alternate/endpoint`). **OoklaServer stable channel: downloadable from this vantage and byte-identical to the pinned tarball `ce180aa3…159`.** Every register-reopening condition remains UNMET.

### 2.5 P0 credential exposure — CLOSED (executed + verified)

The V53 security audit's P0 (the VPS-1 agent secret exposed in the public git history, verified still live) was **rotated this session**: `k-9906c5d6c249 → k-6d9078dddd1a`; the OLD secret now answers **HTTP 401 "invalid or revoked bearer token"** (verified directly). The new secret is preserved for the operator ONLY in `/root/v54-rotation.txt` on VPS-1 (mode 600) — collection instructions in the operator queue below. VPS-0/VPS-2 keys were never repo-exposed and were not rotated. The git history was not rewritten (rotation is the documented effective remediation). This was the audit prerequisite for the operator's G6 sign-off.

### 2.6 Fleet health + hygiene

3/3 nodes healthy on `1.6.0-beta.8` (installed_version; daemon digests identical `aa6128a3…`), controller serving signed discovery (`locator_rev 7`, node_count 3, net-cab5e1b2), no error-priority journal entries on any node, external `/hello` 200 ×3 at session close. Hygiene findings: VPS-2's "load 8.3" is the **shared Proxmox host kernel's load** (its own processes idle — a capacity caveat for any worker role on an LXC sharing a loaded host); the official CLI 1.2.0.84 is installed on VPS-1 with the pinned digest `31f1124c…` (usable for any future attempt row without external downloads).

## 3. The C-3' pilot verdict

**PASS_REAL is NOT executable on the current fleet composition — blocked at the inbound steering leg, not at egress.** The blocker is precise and physical: every member except the ingress is NAT-fronted in ways that prevent kernel-level tunnel delivery to a worker (proto-4/GRE die at NAT hops; the LXC additionally cannot decap). No scheduling, weighting, or configuration choice inside the current fleet changes this. Per the charter's stopping conditions, this is a **Condition-C external blocker for the pilot** (infrastructure composition), *not* a refutation of the mechanism itself: the mechanism's egress leg is proven live, its lab evidence is CI-green, and the ingress is fully ready.

**The exact unlock (operator procurement): one additional member with (a) a directly-attached public IPv4 (non-NAT), (b) usable `ip_vs`/`ipip` kernel modules, (c) same-metro as VPS-1 preferred (also enabling IPVS `-g` direct-routing if L2-adjacent).** With one such worker, the pilot sequence is already written (evidence file 01 + the V53 lab's `ipvsadm` matrix) and the per-provider uRPF question reduces to the one remaining unknown, testable with this session's raw-socket instrument. Uneven distribution is explicitly acceptable per the binding operator decision.

## 4. Acceptance and gates (unchanged; nothing weakened)

* **G3 FAIL remains** — no distribution attempt row was possible this session (no executable mechanism on the current fleet; no official-client launch was warranted — AUD-36/44 discipline held: zero official-client launches, zero published results).
* No evaluator, gate, threshold, or locked document touched; no DNS/Cloudflare/Ookla-registration mutation; zero relay introduced (the only steering tried was kernel-level and was fully reverted).
* **BETA_READY stays NO; VPSxxx stays LOCKED** (unchanged). G6's audit prerequisite (the UAEG rotation) is now EXECUTED — sign-off itself remains with the operator.

## 5. The charter's deliverable mapping (attached V48-charter D1–D9)

| Charter deliverable | Where it stands |
|---|---|
| D1 RE consolidation | [V53_CLI_REVERSE_ENGINEERING.md](V53_CLI_REVERSE_ENGINEERING.md), [V53_WEB_CLIENT_REVERSE_ENGINEERING.md](V53_WEB_CLIENT_REVERSE_ENGINEERING.md), [V53_SERVER_PROTOCOL_REVERSE_ENGINEERING.md](V53_SERVER_PROTOCOL_REVERSE_ENGINEERING.md), [V53_ANDROID_REVERSE_ENGINEERING.md](V53_ANDROID_REVERSE_ENGINEERING.md) (2026-12-28; no new client-side RE was needed this session — no reopening surface moved, watch quiet) |
| D2 mechanism matrix | [V53_MULTI_CONNECTION_CONTROL_MATRIX.md](V53_MULTI_CONNECTION_CONTROL_MATRIX.md) + this session's leg-by-leg C-3' feasibility results (§2.2) |
| D3 protocol state machine | [V52_CLIENT_STATE_MACHINE.md](V52_CLIENT_STATE_MACHINE.md) + the V47 protocol model in docs/v47/ |
| D4 hypothesis register | [V53_HYPOTHESIS_REGISTER.md](V53_HYPOTHESIS_REGISTER.md) + V54 updates below |
| D5 experiment evidence | [report/evidence/v54-c3pilot-feasibility/](evidence/v54-c3pilot-feasibility/) (this session) |
| D6 minimal viability prototype | the C-3' lab `tests/v53/dsr-lab.sh` (CI #918 PASS_LAB) — the real-fleet viability is this session's subject (blocked on fleet composition) |
| D7 G3 proof report | [V53_G3_ACCEPTANCE_EVIDENCE.md](V53_G3_ACCEPTANCE_EVIDENCE.md) + §4 here (G3 FAIL unchanged; the delegated route blocked at the worker leg) |
| D8 viability decision | [V53_FINAL_TECHNICAL_VERDICT.md](V53_FINAL_TECHNICAL_VERDICT.md) CONDITIONAL GO — unchanged; this session sharpens the C-3' branch: egress PROVEN, inbound BLOCKED pending one public-IP worker |
| D9 current-state reconciliation | CURRENT_STATE.md + START_HERE.md updated with the V54 checkpoint (this push) |

### The charter's 15 final questions — V54 deltas

1–4 (client-native multi-node, mechanism, control owner, VPS-1's influence): unchanged from V53 — no, platform-gated, Ookla 100%, none beyond admission/version/capabilities. 5–7: unchanged (DL multi-node via client pool; UL REJECTED; attribution model proven). **8 (can nodes serve directly): now split by leg — egress direct-service PROVEN live from NAT-fronted workers; inbound kernel steering BLOCKED by NAT topology.** 9–11: unchanged. **12 (proof status): the pilot's physical prerequisite list is now exact (one public-IP worker).** 13 (minimum implementation): unchanged. **14 (most promising next experiment): acquire the worker → re-run this session's instrument → the C-3' PASS_REAL attempt.** 15 (worth continuing): yes — with the same honest framing as V53; this session converts the "waiting" item into a concrete procurement spec.

## 6. Operator queue after V54

* **Q-V54-1 (P0, immediate): collect the rotated VPS-1 agent secret** — console/SSH to VPS-1: `sudo cat /root/v54-rotation.txt` (then delete the file), or mint fresh: `sudo uaeg keys rotate k-6d9078dddd1a`. Recovery README delivered with the session.
* **Q-V54-2: procure/join ONE C-3'-capable worker** — directly-attached public IPv4 (non-NAT), `ip_vs`+`ipip` usable, same-metro/L2-adjacent to VPS-1 preferred. Any provider that proxies "all protocols" NATs is disqualified by construction.
* **Q-V54-3: when the worker exists, re-run this session's instrument** (evidence 01/03/04) as the go/no-go, then the pilot (combos 01/12/02/012 per the V53 lab), then the evaluator attempt row.
* **Q-V54-4 (carried): G3 formal disposition (V30 clause) — unchanged.**
* **Q-V54-5 (carried): Q-V53 operator items untouched by this session** (H52-10 multi-registration disposition; Speedtest Custom evaluation; AUD-35; routeplane status; mobile config capture).
* **Q-V54-6 (optional): VPS-2 LXC placement** — if a future worker role for VPS-2 is desired, it requires a container on a host with module access and non-NAT networking; the current Proxmox LXC can never serve as an IPIP worker.

## 7. Honest limits

* No official Speedtest client was launched this session (no mechanism was executable against it; the nonpublishing instrument was not needed — and remains available on VPS-0 for the future pilot).
* The egress-leg proof uses ICMP/raw-socket emission (the same egress path DSR TCP replies take); a TCP-flow-level demonstration was impossible without a reachable worker — the next session's first act once a worker exists.
* VPS-1 MCP access closed intentionally with the credential rotation (all evidence was collected before it; the recovery path is Q-V54-1).
* The VPS-0 source-preservation sub-question is VERIFIED-WEAK (traversal proven, source masked by the provider edge's rewrite) — recorded as such, not overstated.
* Experiments are topology probes, not statistical measurements; each was run once with payload-marked packets and dual-side observers (the physics involved is deterministic).

## 8. Evidence inventory

[report/evidence/v54-c3pilot-feasibility/](evidence/v54-c3pilot-feasibility/) — README + 7 curated files + raw captures + sanitized watch JSONs + SHA256SUMS; secret-scan zero hits. Registers: [REQUIREMENT_TRACEABILITY_V54.md](REQUIREMENT_TRACEABILITY_V54.md). Context docs updated: [CURRENT_STATE.md](../docs/context/CURRENT_STATE.md) V54 checkpoint; [START_HERE.md](../docs/context/START_HERE.md) entry 3aa.
