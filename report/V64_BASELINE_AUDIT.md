# V64 Baseline Audit (Phase 0 — forensic baseline)

**Session:** V64 (2026-12-31), continuation of V63.
**Baseline SHA at session start:** `3352bf9` (V63 final; working tree clean).
**CI on that exact SHA:** run `52921890139` SUCCESS (the V63-close push).
**Zero commits after V63 at session start** — the prompt baseline is current.

## 1. Live fleet verification (executed 2026-12-31 ~15:30 WIB, UAEG MCP, read-only)

All three nodes reachable via their UAEG MCP endpoints with the fresh V64
credentials; both services ACTIVE on every node; fleet uniform on
`v1.6.0-beta.10`.

| Node | Host | Uptime | Egress IP (live `ifconfig.me`) | Daemon | Membership |
|---|---|---|---|---|---|
| VPS-0 | speedtest (controller) | 4 d 4 h | **125.163.136.19** | controller+node healthy | rev 496, healthy, reachable |
| VPS-1 | debian (F-Node 75239) | 1 d 6 h | **45.126.249.131** (pool; host addr .250/29) | node healthy | healthy, reachable, capacity_dl 0.21 |
| VPS-2 | SpeedtestServer (F-Node 16143) | 22 d | 157.20.207.213 (direct Proxmox NAT) | node healthy | healthy, reachable, capacity_dl 6.98 |

- **VPS-0's live public IP is `125.163.136.19`** — the V64 task attachment's
  `125.163.142.97` is STALE (it was the V43-era address). The canonical
  domain follows the live IP within minutes (see §2). Baseline correction
  recorded: never trust attachment IPs — this is exactly the dynamic-IP
  problem Workstream A exists to solve.
- VPS-1's egress is the provider NAT pool `.131` while the host address is
  `45.126.249.250/29` (operator's V64 attachment labels these local/public
  — consistent with the V54/V61 edge-NAT model).
- VPS-2's load average ~6 reflects the Proxmox HOST kernel (shared with
  other tenants); no hot process inside the LXC — not a project issue
  (recorded as observation, no action).

## 2. DNS + registration (fresh, multi-source)

| Domain | A (Cloudflare 1.1.1.1) | TTL | Zone control | Platform listing (config API, UA `speedtest-cli/1.3.0.102`) |
|---|---|---|---|---|
| speedtest.yapsidarussalam.or.id | 125.163.136.19 | 300 | external DDNS (not CF) | n/a (controller locator) |
| speedtest.lumajangnetworks.my.id | 45.126.249.250 | 300 | Cloudflare DNS-only | **75239 LUMAJANG NETWORKS host_functional=1** ✓ |
| kudus.an-group.my.id | 157.20.207.213 | 1 | Cloudflare DNS-only | **16143 AN . NET host_functional=1** ✓ |

- Authoritative Cloudflare records pulled read-only with the operator's
  zone credentials (both zones consistent with public resolution; both
  F-Node records `proxied=false` — no Cloudflare proxy in the measurement
  path).
- Both F-Node listings are LIVE (the V56/V61 listing-absence episodes are
  resolved — Q-V61-2 stays closed).
- Stale records observed (no action, operator items): `controller.lumajangnetworks.my.id`
  still → dead `36.90.174.87` (harmless — superseded by the V44 canonical
  locator, nothing consumes it); `AAAA ::ffff:` IPv4-mapped artifacts on
  both F-Node zones (documented class since V39).
- TLS identities (external, full verification): VPS-1 `CN=*.lumajangnetworks.my.id`
  (to 2027-03-10), VPS-2 `CN=*.an-group.my.id` (to 2027-02-03), both
  Let's Encrypt, correct SANs.

## 3. Live `.env` audit (sanitized; no secrets read into evidence)

All three nodes are coherent on the canonical V44 topology: workers point
`STS_MASTER_API` at `speedtest.yapsidarussalam.or.id:8080`; every node's
`STS_ADVERTISE_ENDPOINT` is its OWN official domain; all three run the
beta.10 manifest URL. **No `STS_ROUTE_VIP` or C-3′ keys are set anywhere**
(the V15 VIP scheduler stays dormant in production, as designed).

## 4. WireGuard overlay (V62-s2 deployment) — still healthy

`GET /swarm/v1/admin/wireguard` (controller, bearer): overlay RUNNING,
2/2 peers DIRECT + connected, fresh handshakes within the minute
(15:31 WIB), transport counters live (rpc_served 2639, zero
rpc_dropped / in_tunnel_dropped), relay idle (`forwarded: 0`), one
recorded `stun_err` (Twilio STUN XOR-MAPPED-ADDRESS absence — the V63
known cosmetic item, one of the beta.11 candidates). Coordination-only
discipline unchanged (no measurement payload in the tunnel).

## 5. Repository reconciliation since V63

- `git log` shows V63 final `3352bf9` as HEAD; tree clean; no drift.
- The V63 deliverables (DL reference lock addendum, /download attribution
  fix, S0 cherry-pick, relay-view in-tunnel fix) are all in-tree and
  their tests were re-run green this session as part of the full local
  matrix (see V64_C3_REAL_FLEET_EXECUTION.md §tests).
- No new documentation contradictions found at HEAD: START_HERE 3ak
  (V63) is the latest checkpoint; CURRENT_STATE's V63 entry matches.

## 6. Baseline verdict

The fleet is 3/3 healthy on beta.10, both F-Node registrations live, DNS
current (with the operator-attachment IP staleness recorded), WireGuard
coordination overlay healthy, CI green on the exact baseline SHA, and the
repository clean at V63 close. **Baseline ACCEPTED as the V64 starting
point.**

Open operator items carried into V64 unchanged: Q-V61-1 (VPS-1 provider
edge RST-kill, P0 external), the VPSxxx-class egress-permissive host
(the DL/UL PASS_REAL prerequisite), WGR3 (asymmetric relay signing keys —
designed V63, implementation still queued).
