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
