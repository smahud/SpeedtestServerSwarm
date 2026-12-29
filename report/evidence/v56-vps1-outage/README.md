# V56 evidence — VPS-1 host outage + platform-listing absence detected (2026-12-29/30)

**Session:** SSC-V56 (operator's re-supplied credential context; mandate already executed
as V55c — this evidence records a NEW operational finding). **All probes READ-ONLY.**
Observation window: 2026-12-29T17:35–17:45Z (2026-12-30 00:35–00:45 WIB).

## Inventory

| File | What it is |
|---|---|
| `01-outage-probes.txt` | The outage evidence: three independent vantages (sandbox, VPS-0 via MCP, VPS-2 via MCP), subnet/gateway/egress-pool controls, and the controller's membership state showing VPS-1 `health: offline` with `last_seen 2026-12-29T22:12:03 WIB` |
| `02-platform-listing.txt` | The platform-listing observation: `serverhost=speedtest.lumajangnetworks.my.id` returns ZERO servers now (2026-12-29T17:41Z) while the same query returned ID 75239 on 2026-12-29 (V55c evidence 02) and the control query for VPS-2 still returns ID 16143 |

## Summary (evidence-labeled OBSERVED)

1. **VPS-1 (45.126.249.250, hostname speedtest.lumajangnetworks.my.id) is DOWN as a host.**
   ICMP, TCP :8080, TCP :443 and TCP :3902 all fail from (a) this sandbox, (b) VPS-0, and
   (c) VPS-2. The provider gateway (45.126.249.249) answers ping; the egress-pool address
   (45.126.249.131) answers ping (it is NAT infrastructure, connection-refused on :8080 —
   expected). DNS still resolves the hostname to .250. Only the host itself is unreachable.
2. **The controller correctly reflects the outage:** members.json rev 483 — VPS-1
   `n-41c463c2…` (LUMAJANG NETWORKS) `health: offline`, `last_seen
   2026-12-29T22:12:03+07:00`; VPS-0 and VPS-2 `healthy`, `last_seen 2026-12-30T00:40+07:00`.
   The fail-fast/membership model behaved as designed (VPS-0 and VPS-2 unaffected;
   controller discovery still serving, locator rev 7).
3. **The Ookla platform config API no longer returns Server 75239 for the VPS-1
   hostname** (`servers: []`), while the identical query for VPS-2 still returns 16143
   and returned 75239 as recently as 2026-12-29 (V55c evidence). Per node-model §3.10 this
   does NOT demote the operator-confirmed F-Node classification — the absence is recorded
   as an observed platform state with unknown duration/cause (health-based delisting is
   the plausible mechanism while the host is down; only Ookla/operator can confirm).

## Operational consequence (for the operator — P1)

* Clients cannot use 75239 while it is absent from the platform list (auto-select never
  sees it; explicit `-s 75239` fails with "server not found").
* VPS-1's daemon, UAEG (3902), SSH (22) are all unreachable — recovery requires the
  provider console/power control, which only the operator holds. No agent-side recovery
  path exists.
* The planned `/root/v54-rotation.txt` hygiene cleanup (Q-V55-1 follow-up) is BLOCKED
  until the host is back.
* No project action can change any of this from the outside; the Swarm (VPS-0
  controller + VPS-2) remains healthy and keeps serving its own endpoints.
