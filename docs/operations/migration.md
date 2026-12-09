> **BINDING OPERATOR CORRECTION — 2026-12-09:** Follow docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflicting historical procedure is superseded. Install + accept automatically makes the host a Swarm member without per-node approval; decline aborts. Controller has full root-equivalent administration authority over accepted members. VPS-0 is Controller + node; VPS-1 is official F-Node + node + initial Guest provisioner; VPS-2 and later installations auto-join. Guest is a shared signed metadata bridge, never a payload proxy or root administrator. Final data-plane acceptance is direct multi-physical-node DL and UL contribution to one official-client session using VPS-1's registered endpoint, with no single-node mandatory payload transit. This banner does not convert historical test evidence into a PASS; verify exact implementation and evidence separately.

---

# Migration guide — from the old SpeedtestServer stack to SpeedtestServerSwarm

For existing operators of the legacy hybrid stack (speedtest-bridge,
hybrid gateway, worker pool). One page, current; the old repository stays
untouched and read-only.

## What changes

| Old | New |
|---|---|
| TypeScript daemon + bridge + gateway + CF worker pool | one Go static binary (`speedtestserver`) |
| ports from `OoklaServer.properties` | same file, same rule: single port source, default `5060,8080`, 8080 mandatory (fail-closed) |
| `.env` with CF credentials + HMAC shared secret | `.env.example` without any secret; policy arrives signed via control plane |
| daily git-pull self-update | signed-release convergence with health check + rollback |
| Hybrid "assist" mode | REMOVED — no Worker payload, no relay, native only |
| UAEG embedded in tooling | NOT part of the project; hosts keep their own management tools |

## Steps (per host, reversible)

1. Backup: old unit files + `.env` + `OoklaServer.properties` to a private
   location. Record current public DNS records.
2. Run the new installer alongside on the ports you choose; verify with a
   real client before switching DNS.
3. Cutover DNS to the new service only after the official-CLI battery
   passes on the new daemon (gate N01) — the Go port has not yet been
   re-verified against the official CLI in the authorized lab; do not
   skip this gate.
4. Keep the old stack stopped-but-installed for one rollback window, then
   uninstall it.

## Compatibility mapping (one-time)

- `SPEEDTEST_BRIDGE_ENABLED=false` (standalone daemon) → default node role.
- No legacy Hybrid flag exists; `hybrid/*` has no successor in this repo.
- `OoklaServer.properties` → same file at `/opt/speedtestserver/OoklaServer.properties` (installer creates default `5060,8080` if absent).
