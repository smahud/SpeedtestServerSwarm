# VPS-1 — Current target deployment and historical record

**Target role:** Registered Ookla F-Node (Server ID 75239) + native Swarm node + initial Cloudflare Guest provisioner.  
**Membership rule:** install + explicit acceptance automatically joins the Swarm; no per-node approval.  
**Current truth:** The prior 2026-11-28 deployment record below does not prove that the Swarm Agent is installed/enrolled on VPS-1 or that Guest provisioning is active. Revalidate live before any operation.

## Current deployment gate

Before installing the project Agent on VPS-1:
- obtain explicit operator authorization and a maintenance window;
- inventory the existing official Ookla daemon, properties, TLS files, ports, firewall, UAEG and unrelated services;
- make and verify backups and rollback;
- ensure the new ToS version and root-equivalent management implementation are active and freshly accepted;
- ensure the installer preserves the registered Ookla service and identity;
- install VPS-1 as a native member and verify its Controller-signed membership record;
- provision the shared Cloudflare Guest Worker using the API token stored locally on VPS-1 only;
- verify persistent KV, trust pin, node-signed announcements, shared retrieval and Controller-outage behavior;
- verify official client operation and no UAEG regression.

Do not replace the existing Ookla daemon or alter Server ID 75239, properties, DNS or production ports without explicit authorization. VPS-1 project membership is NOT PROVEN by its directory registration alone.

---

> **BINDING OPERATOR CORRECTION — 2026-12-09:** Follow docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflicting historical procedure is superseded. Install + accept automatically makes the host a Swarm member without per-node approval; decline aborts. Controller has full root-equivalent administration authority over accepted members. VPS-0 is Controller + node; VPS-1 is official F-Node + node + initial Guest provisioner; VPS-2 and later installations auto-join. Guest is a shared signed metadata bridge, never a payload proxy or root administrator. Final data-plane acceptance is direct multi-physical-node DL and UL contribution to one official-client session using VPS-1's registered endpoint, with no single-node mandatory payload transit. This banner does not convert historical test evidence into a PASS; verify exact implementation and evidence separately.

---

> **Historical deployment record — 28 Nov 2026.** This records the older V1/V2 installation and port layout. It is not a current installation procedure or proof of current VPS-1 state. Do not infer that 5060 is mandatory for the Swarm or use the old `install.sh`/binary instructions. VPS-1 is protected existing official Ookla infrastructure; current qualification is read-only by default. See [CURRENT_STATE.md](../context/CURRENT_STATE.md), [CONTRACT.md](../../CONTRACT.md) and [runbook.md](runbook.md).

# Deployment note — VPS-1 (2026-11-28)

Reference deployment executed on the authorized production host (LumajangNetworks
VPS-1) after operator approval, via the authorized management channel only.

## What was deployed

- `speedtestserver` v0.1.0 (linux-amd64 static, CGO off) from release
  [v0.1.0](https://github.com/smahud/SpeedtestServerSwarm/releases/tag/v0.1.0),
  SHA-256 verified on the host before install.
- `/opt/speedtestserver/OoklaServer.properties` — the single port source
  (inherited from the host's own file: `tcpPorts = 5060,8080`).
- `/opt/speedtestserver/.env` — moved from the old project's env file per the
  operator's instruction (kept mode 0640, service-user owned).
- systemd unit `speedtestserver.service`: `User=speedtest-hybrid`
  (least-privilege reused user), `EnvironmentFile=.env`,
  `ExecStart=... -config OoklaServer.properties`, hardening flags
  (NoNewPrivileges, ProtectHome, ProtectSystem=strict, PrivateTmp), enabled
  + Restart=on-failure.

## Update — v0.2.0 deployed (2026-11-28)

- Binary upgraded in place (sha256 verified on the host): v0.2.0 — full
  HTTP-surface parity (validation chain, endpoint matrix, allowedDomains
  effective list, 307 Host-mismatch, bad-UA blocklist support) + mux
  rewritten to upstream onFirst semantics.
- Public battery (`scripts/battery_vps1.py` equivalent, 22 checks): 22/22
  PASS — NetGauge TCP on 5060+8080, UDP LOSS/PLOSS, DOWNLOAD 5 MB
  byte-exact, 8 HTTP lanes (/, /hi, /latency.txt, crossdomain.xml
  to-ports=5060,8080, random350x350.jpg HEAD, upload.php, 307 redirect,
  UA-filter-off), three-strikes close.
- `speedtestserver.v0.1.0.bak` kept beside the binary for rollback.

## Verified live (from an external network, 10/10 checks)

| Check | Result |
|---|---|
| TCP 5060 + 8080: HI / GETIP / CAPABILITIES / SERVERID | `HELLO 2.11 (2.11.5) ...`, `YOURIP`, `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS`, `SERVERID <uuid>` |
| UDP 8080 `LOSS 111 7 <uuid> 222` | `RECV 7 222 [1 7 0]` |
| HTTP 8080 `GET /hi` | `HTTP/1.1 200 OK` + `hello 2.11 ...` |
| DOWNLOAD 50 MB | 58.2 Mbps over the WAN path |

## Old project removal (operator-approved)

- Full backup (2.0 GB) at `/root/backup-speedtestserverswarm-20261128-011854`
  on the host: both env files + all `.env.bak.*`, unit files,
  `OoklaServer.properties`, `/opt/speedtest-hybrid`, `/root/speedtest-hybrid-work`,
  `/root/speedtest`, legacy `/opt/speedtestserver` contents, gateway backups.
- Old services stopped + disabled: `speedtest-bridge`, `speedtest-hybrid-gateway`,
  `ookla-capture`, `speedtest-autoupdate.timer`.
- Removed after backup: `/opt/speedtest-hybrid`, `/root/speedtest-hybrid-work`,
  `/root/{speedtest,lab-ookla,rea,speedtestserver-rollback,SpeedtestHost-Tester}`,
  `/etc/speedtest-hybrid`, legacy unit files, `/opt/SpeedtestServer-src`.
- Untouched: `uaeg` (management agent), `nperf-server`, `zerotier-one`,
  node runtime, the host's own OoklaServer DNS records.

## Rollback

Backup dir above contains everything; restoring = copy files back, stop
`speedtestserver.service`, re-enable the old units.
