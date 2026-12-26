# V49 Phase 6 — Real Fleet Validation

**Document ID:** SSC-V49-PHASE6 · **Date:** 2026-12-27 · **Authorization:** operator-provided MCP agent keys (VPS-0/1/2, all-permission class); every action below is read-only EXCEPT the explicitly-marked nonpublishing client session (P1 option (a), ratified 2026-12-25) and the artifact download attempt in /tmp.

## A. Authenticated fleet reconciliation (the V36/V37-class lane V48 could not run)

Executed via the UAEG MCP endpoints (UAEG 1.1.3 observed live on all three nodes):

| Node | Hostname | Service state | Installed binary (digest) | Version | Notes |
|---|---|---|---|---|---|
| VPS-0 (Controller+node) | `speedtest` | `speedtestserver` ACTIVE | `/opt/speedtestserver/bin/speedtestserver` = `e344ad7a6a37ac6d…` | `1.6.0-beta.6` | digest == beta.6 kit amd64 ✓ |
| VPS-1 (official F-Node) | `debian` | `speedtestserver-node` ACTIVE | `/opt/speedtestserver-node/bin/speedtestserver` = `e344ad7a…` | `1.6.0-beta.6` | parity banner `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` ✓; agent status: enrolled, `registry_members:3`, identity/consent/executor OK ✓ |
| VPS-2 (node) | `SpeedtestServer` | `speedtestserver-node` ACTIVE | node-path = `e344ad7a…` | node `1.6.0-beta.6` | parity banner ✓; see hygiene findings below |

**Signed discovery (fetched from VPS-0's public 8080):** `network_id: net-cab5e1b2` · `master_api: https://speedtest.yapsidarussalam.or.id:8080` (canonical VPS-0 domain — V44 correction intact) · `node_count: 3` · `locator_rev: 7` · `admin_pub` present · Ed25519 signature + signer_pub present · `updated_at` = 2026-12-25T13:11Z (the beta.6 deployment) · guest locator `speedtestserver-guest.lumajangnetworks.workers.dev` advertised.

## B. The V49 official-client nonpublishing fleet session (second fully-attributed production row)

**Discipline (P1 option (a), unchanged):** official client binary verified digest-pinned BEFORE use; `results.speedtest.net` refused at loopback inside a mount namespace; `persisted=false` verified from the client's own result JSON; zero published results; single attempt.

| Field | Value |
|---|---|
| Client | Official Ookla Speedtest CLI **1.2.0.84** (`ea6b6773cf`), sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` == pin (the binary preserved at VPS-0 `/root/v17lab-out/speedtest`; the artifact channel is currently opaque to all probes — see Phase 2) |
| Command | `speedtest --accept-license --accept-gdpr -s 75239 -f json` (explicit server selection = the registered F-Node) |
| Vantage | VPS-0 (egress `45.126.249.249`) → VPS-1 (`45.126.249.250`, public hostname `speedtest.lumajangnetworks.my.id`) — external physical-host session |
| Exit | **EXIT=0** (23 s) |
| Result | id `a622a3d3-6c31-4f62-ae00-f998c955df75`, **persisted=false** ✓ |
| Server-side session UUID | `A622A3D3-6C31-4F62-AE00-F998C955DF75` (== UPPERCASE(result id) — V47 E1 semantics re-confirmed in production) |
| Download attribution | 13 lanes (3 × 32 MiB complete + 10 client-aborted partials — the official client's normal ramp/consolidation pattern): **181,983,286 B** server-attributed vs 168,821,558 B client-reported → **107.8%** (V47-Q2 class tolerance 106.4%) |
| Upload attribution | 4 lanes (client-aborted at measurement end): **39,744,772 B** vs 39,238,867 B → **101.3%** (V47-Q2: 101.1%) |
| **Unattributed TCP payload** | **0 bytes** (every payload event in the window carried the session UUID; no other UUIDs present) |
| Loss channel | 256 loaded datagrams, RECV echo service, `ploss` exact-local-only merges — reference-parity behavior |
| Distribution | **Single-host (VPS-1)** — honest: this is an attribution-chain validation row, NOT a G3 claim |

Raw event rows preserved in the evidence bundle (`fleet-session/`): event-kind census for the session UUID (initploss ×1, udp_loss ×256, ploss ×17, dl_done ×3, dl_interrupted ×10, ul_interrupted ×4, upload_stats_done ×1) and the per-lane payload table.

## C. Hygiene findings (revalidated / new — operator-owned, no action taken)

1. **VPS-2 dormant legacy binary** (NEW finding): `/opt/speedtestserver/bin/speedtestserver` (digest `e4b62432…`, recorded version `1.6.0-beta.1`) beside the ACTIVE node-path beta.6 binary; `/var/lib/speedtestserver/installed_version` = beta.1. Inert (the running service uses the node path) but a drift/confusion hazard. Recommendation: operator-authorized cleanup with the backup procedure.
2. **VPS-2 provider workloads** (revalidated PRESENT): `nPerfServer` observed at **1336% CPU** (the C5 dedicated-host compliance concern — now with a measured impact: load average 6.6–7.6 on the measurement node); operator-managed loopback speedtest crons (hourly + 5-minute) still installed; zerotier + zt-moon-updater present.
3. **VPS-1 `.env` master-domain drift** (same class as the tracked VPS-2 item): `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080` — currently resolves to VPS-0's IP (harmless alias; the signed locator remains authoritative and the agent is enrolled/healthy). Cosmetic drift worth normalizing to the canonical domain at the next maintenance window.

## D. Scope discipline

- No fleet mutation of any kind (services untouched, no config edits, no restarts).
- No DNS, registration, or provider-infrastructure change.
- The client session is the ONLY fleet-affecting action: a genuine, nonpublishing, official-client measurement against the production F-Node — the same evidence class the operator ratified for V47-Q2.
- VPSxxx: untouched (LOCKED — BETA_READY remains NO).
