# V13 Phase 5 — VPS-0 / VPS-1 Production Verification (read-only, 2026-12-11)

**Method:** read-only inspection only, per the V13 §10 mandate. Access via the
operator-provided uaeg MCP endpoints (Bearer-authenticated; the audit used a
single `shell_exec` tool with strictly read-only commands: `ls`, `cat` of
non-secret state files, `systemctl list/status`, `journalctl` grep, local
`curl`, `ss`). **No file, service, configuration or process was modified on
either host.** No credential, private key, identity seed or token value is
reproduced in this report.

**Repository state at verification:** `main` @ `08890a4` (V13 Phase-2 push),
CI run **48817641750 (#673)** green on all three jobs at that exact SHA.

## VPS-0 — Master Controller (speedtest.yapsidarussalam.or.id)

| Check | Observed (2026-12-11, WIB) |
|---|---|
| OS / uptime | Debian GNU/Linux 13 (trixie), kernel 6.12.118; up 1 week 4 days |
| Services | `speedtestserver.service` ("SpeedtestServerSwarm controller") active; `uaeg.service` active |
| Listening | :8080 (speedtestserver), :3902 (uaeg) — no unexpected ports found in the inspected set |
| Installed version | `1.4.0-beta.3` (/var/lib/speedtestserver/installed_version) — matches the documented V7b/V8-era deployment (2026-12-07) |
| Consent record | `tos-2026-11-29`, `admin_authorized:false` — the pre-P0 record, exactly as documented; **the P0 `tos-2026-12-10` migration has NOT been applied** (pending the signed release + operator authorization) |
| Controller identity | controller_signer.json present (0600; content NOT read), identity.json present |
| Release signer | /var/lib/speedtestserver/release_signer.json present (0600; content NOT read) — the operator-held release anchor for v1.5.0-beta.1 (commit 884dad4) |
| Discovery (local probe) | signed doc, `network_id net-cab5e1b2`, node_count 1, locator_rev 2, `master_api http://speedtest.yapsidarussalam.or.id:8080` — **locator is plain HTTP** (the §5.3 live-transport gap is confirmed on the production host) |
| Members registry | exactly one member: n-878cd6ff… role controller+node, version 1.4.0-beta.3, health healthy, `reachable:false`, capacity ~0 — the self-reachability/self-capacity probe anomaly should be investigated during the P0 rollout |
| Privileged executor | `speedtestserver-executor` inactive (not installed) — expected for the pre-P0 binary |
| V8 distributor | .env keys confirm `STS_DISTRIBUTOR_BACKENDS` + `STS_DISTRIBUTOR_PROBE_BYTES` configured (values not read) |
| Live activity | metrics.jsonl and members.json updated at observation time — the controller is alive and self-heartbeating |
| Security hygiene observation (NEW) | `/opt/speedtestserver/..env.swp` — a vim swap file of the secret-bearing `.env`, root-owned but **world-readable (0644)**, dated 2026-12-11 17:07. It may contain fragments of `STS_CONTROL_TOKEN`. Recommended operator action: delete the swap file (and `chmod 600` any future swaps). NOT touched by this audit (read-only discipline). |
| Verdict | Matches the documented pre-P0 baseline exactly. No drift, no unauthorized changes. Ready for the operator-gated P0 rollout sequence. |

## VPS-1 — Official Ookla F-Node (45.126.249.250 / speedtest.lumajangnetworks.my.id)

| Check | Observed (2026-12-11, WIB) |
|---|---|
| OS / uptime | Debian 13 (trixie); up 1 day 13 hours (recent reboot) |
| Services | `speedtestserver.service` ("SpeedtestServerSwarm native daemon") active; `uaeg.service` active |
| Listening | :8080 (speedtestserver), :3902 (uaeg) |
| Deployed binary | /opt/speedtestserver/speedtestserver (Nov 29 03:25; backups v0.3.1, v1.0.0, pre-alpnfix); `VERSION` file says `1.1.0` — the deployed daemon is the late-November v1.1.x-era build (the deployed binary predates the F26 signed chain and the P0 work; minor drift: the VERSION file lags the post-ALPN-fix binary) |
| Swarm status | agent log: `status=standalone … consent=false`, node id n-6e25d1cba2f9e223 (stable across restarts since 2026-12-01), master https://speedtest.yapsidarussalam.or.id:8080; state.json `enrolled:false` — **NOT enrolled**, as documented for the pre-P0 deployment |
| Official identity | preserved: registered Ookla **ID 75239** "LUMAJANG NETWORKS" (verified in the public server listing); certs/fullchain.pem + privkey.pem renewed 2026-12-10 (https_functional=1) |
| Official service health | metrics.jsonl growing at observation time (production traffic); :8080 answers HTTPS (307 on the native surface, consistent with official parity) |
| Privileged executor | inactive (not installed) — expected pre-P0 |
| Legacy stack present | /opt/node-v24 (legacy OoklaServer Node stack), /var/lib/speedtestserver/http_legacy_fallback.zip + legacy/ (pre-migration backup) — to be handled by the approved migration.md flow during the P0 rollout, not before |
| Verdict | Matches the documented pre-P0 baseline. The official Ookla identity, TLS and native service are healthy. |

## Official-client acceptance run (operator-selected method, this session)

Per the operator decision of 2026-12-11, the acceptance evidence uses the
project's OWN registered server **ID 75239** with **real DNS** — no
third-party hosts overrides. The only hosts override applied (inside a
user-namespace, not the system hosts file) points Ookla's result-upload
endpoint `results.speedtest.net` at loopback to keep the run non-publishing,
the same integrity mechanism the v9 lab uses.

- Client: unmodified official Ookla CLI 1.2.0.84, sha256-pinned
  (`31f1124c…53c051`, verified) — `--accept-license --accept-gdpr -s 75239 -f json`
- Result: **EXIT=0**; server id 75239 / LUMAJANG NETWORKS /
  speedtest.lumajangnetworks.my.id:8080 (45.126.249.250, real DNS);
  ping 65.62 ms (jitter 0.59), download **438.7 Mbps**, upload **97.9 Mbps**,
  loss 0.38%; **`persisted:false`** (non-publishing verified)
- Classification: PASS_REAL for official-client compatibility of the deployed
  VPS-1 native plane (real unmodified client, real registered server, real
  network), with the honest caveat that the client originated from the audit
  sandbox (Alibaba egress). It is NOT the V9 physical multi-node acceptance
  (that gate needs ≥2 physical nodes serving the swarm data plane and remains
  operator-gated per V9-A8).

## Phase-5 conclusions

1. Both production hosts match the documented pre-P0 state; nothing
   unexpected was found beyond the two hygiene observations recorded above
   (env swap file permissions on VPS-0; stale VERSION file on VPS-1).
2. The §5.3 live-transport gap is confirmed: the VPS-0 controller locator is
   served over plain HTTP and must move to verified TLS during the P0 rollout
   before production administration use.
3. The P0 rollout sequence for VPS-0/VPS-1 (consent migration to
   `tos-2026-12-10`, executor installation, HTTPS locator, enrollment of
   VPS-1) requires the new signed release and remains **blocked until the
   operator cuts and signs v1.5.0-beta.1 on VPS-0** (release signer exists
   only there, by design) and explicitly authorizes the rollout.
4. No destructive or write action was performed on either host at any point
   during this verification.
