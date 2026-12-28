# V54 evidence — C-3' real-fleet feasibility session (2026-12-28)

Session: `report/2026-12-28-v54-c3pilot-feasibility-executed.md` · Register: `report/REQUIREMENT_TRACEABILITY_V54.md`
Baseline: `main` @ `b3c53c962b9f01dd1f6ce5d5ac77c8cee60b40f4` (post-V53). Access: operator-supplied UAEG MCP
agent keys (VPS-0/VPS-1/VPS-2) — no secrets in any file of this bundle (checked with `tools/v53-secret-scan.py`).

## Inventory

| File | What it proves |
|---|---|
| `01-fleet-recon.txt` | Runtime topology of all 3 members (read-only recon): exactly ONE member has a directly-attached public IP (VPS-1, the ingress); VPS-0 is NAT-fronted (eth0 172.16.103.103/23, dynamic ISP); VPS-2 is a Proxmox LXC (eth0 192.168.50.253/24, shared kernel, no ip_vs/ipip module access). VPS-1 ingress readiness (ipvsadm v1.31 installed, modules load cleanly; IPVS table never populated — production endpoint untouched). |
| `02-health-and-identity.txt` | Fleet healthy 3/3 on v1.6.0-beta.8; controller serving signed discovery (locator_rev 7, node_count 3); pinned official CLI 1.2.0.84 present on VPS-1 with digest `31f1124c…` == pin; VPS-2 "load 8.3" = shared host-kernel load (its own processes idle) — capacity caveat. |
| `03-dsr-egress-spoof-tests.txt` | **POSITIVE finding**: payload-verified spoofed VIP-source packets from BOTH NAT-fronted workers traverse their NATs + the internet and are delivered at VPS-1's edge (VPS-2's copy with ICMP id INTACT = zero conntrack rewriting of the spoofed source; VPS-0's copy traversal-proven, id remapped). The "NAT makes DSR impossible" assumption is DISPROVEN for source-subnet-matched masquerade NATs. Includes the invalid first instrument (loopback artifact) honestly recorded. |
| `04-ipip-inbound-tests.txt` | **BLOCKER finding**: the C-3' inbound steering leg (IPIP, proto-4) is blocked for both workers — VPS-2 cannot even create an ipip device (`No such device`) AND its NAT is port-based; VPS-1 demonstrably emits encapped packets (tcpdump-verified) but nothing ever arrives at VPS-0 (raw proto-4 listener saw zero; inner ping 0/6). Userspace-UDP steering rejected (row-02 coordinator-payload-free semantics). |
| `05-cleanup-and-post-test-health.txt` | Every change reverted and verified (tunnels deleted, modules removed, no VIP leftovers, IPVS table empty, all services active, `/hello` 200 on all three nodes locally AND externally). |
| `06-watch-cycle-status.txt` | Five-channel watch quiet: no D5/D6/W4 config keys (raw `cli-config.json` preserved), CLI artifact channel 403 (H-V49-08 unchanged), config-sdk 13-field pin holds (raw preserved), OoklaServer stable channel byte-identical to pin `ce180aa3…159`. |
| `07-rotation-verification.txt` | **P0 closed**: exposed VPS-1 agent secret ROTATED (k-9906c5d6c249 → k-6d9078dddd1a), OLD secret verified DEAD (HTTP 401), daemon unaffected, operator recovery path documented. |
| `_vps1-captures.txt` | Raw tcpdump captures from VPS-1 (the observer runs; payload-visible confirmation run; proto-4 emission captures). |
| `_vps0-captures.txt` / `_vps2-captures.txt` | Raw observer/listener outputs from VPS-0 and VPS-2. |
| `context-docs-pending-2026-12-28.md` | Prepared byte-exact checkpoint texts + mechanical insertion instructions for CURRENT_STATE.md / START_HERE.md (V41-class deferral of the full-file rewrite through the file-contents channel). |

Evidence labels used: VERIFIED / OBSERVED / VERIFIED-STRONG / VERIFIED-WEAK / BLOCKED / DISPROVEN — per the project's taxonomy.

## Sanitization note

No credential values appear in this bundle. The rotation evidence (`07`) deliberately records
only the key ID, the secret prefix, and the 401 verification. Scanned pre-push with
`tools/v53-secret-scan.py`: **zero hits** after applying the V53 SOP to the two raw watch
captures (original hashes recorded here per the SOP manifest pattern):

* `cli-config.json` — original sha256 `b653b9f286f4be37c464326dbc851a688cd1628031bf0fabd77f6c957873d9d4`; `app.licenseKey` redacted to `[REDACTED:license_key]` (Ookla platform license key, semi-public-by-design — same category and treatment as the V53 audit).
* `config-sdk.json` — original sha256 `224b935193a703c9d9d802beea8cd6e569debe674b2cce19547e34446e75d8ca`; `clientAuth`/token values redacted to `[REDACTED:jwt]` / `[REDACTED:ookla_token]` (ephemeral platform tokens — same category and treatment as the V53 audit).

The watch verdicts (key-presence checks) do not depend on the redacted values.
