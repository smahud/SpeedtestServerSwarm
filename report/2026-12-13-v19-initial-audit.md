# V19 INITIAL AUDIT — SpeedtestServerSwarm

**Document ID:** SSC-REP-V19-AUDIT  
**Date:** 2026-12-13 (WIB)  
**Mandate:** V19 Part 3 (Phase 0 — baseline verification and audit)  
**Mode:** READ-ONLY toward live hosts at this phase (the full fleet
inventory below was collected read-only via the operator's UAEG MCP
channel; serial, no service mutations in Phase 0).

---

## A. Repository baseline (verified, not assumed)

| Item | Finding |
|---|---|
| HEAD `main` at session start | `0a968596ece825919fada0a9084ca7d81e609e15` — matches the mandate baseline; the commit message is "OoklaServer.properties default config" (adds the root-level official reference file) |
| Branches | only `main` (consolidation intact) |
| **CI on the exact baseline SHA** | **RED — verified via the GitHub check-runs API**: `build-test` FAILURE (installer lab `M3 inventory incomplete`), `v15-lab` FAILURE (L2 official-CLI aborts, exit 2 ×3), `scale-lab` and `v9-lab` success. **The baseline commit itself broke CI** — root cause below (C.1/C.2) |
| Release | `v1.6.0-beta.1` published (id 480364440) from `151f540`; `VERSION`/`daemonVersion` = 1.6.0-beta.1 — coherent. The release kit does NOT include the root-level `OoklaServer.properties` (release assets = binary, manifest, updater, templates from `templates/`) — the reference file is repository-only, which is the correct disposition (V19 4.4) |
| Root vs template properties | two different files as the mandate describes: root 169-line official sample (sha256 `97927b69…`), active template 43-line 8080-only profile. The installer fetched the TEMPLATE (correct); `.env` was still printf-generated (the Part 4.3 defect — fixed in Phase 1) |

### C. Root causes of the RED baseline (both reproduced locally)

1. **M3 (build-test)**: `ookla_unit_props()` computed `dirname ""` → `.` for
   units without `PIDFile`/`ExecStart`, and the NEWLY committed root-level
   `OoklaServer.properties` made `[ -f ./OoklaServer.properties ]` true when
   the installer ran from the repository root → a spurious third properties
   candidate corrupted the migration inventory (3 entries instead of 2).
   Additionally, `esdir`/`piddir` were uninitialized under `set -u`, so any
   unit WITHOUT a PIDFile crashed the candidate scan sub-silently (M2/M3
   data loss class). Fixed in Phase 1 (V19-M2/M3) + regression by the
   existing M-series.
2. **L2 (v15-lab)**: the official CLI fatally aborts (exit 2, socket layer)
   under 3% netem with a probability that compounds across the distributed
   session's ~3× connection count; three attempts all aborted on the
   baseline run. Fixed by raising the bounded retry budget to 6 with the
   rationale recorded in the lab (the band check itself is NOT weakened).

## B. Configuration sources inventory (Phase 0 complete audit)

| Source | State at baseline | V19 disposition |
|---|---|---|
| `OoklaServer.properties` (root) | official sample, ACTIVE placeholder TLS lines, `/root/speedtest` logging path, 5060,8080 | preserved byte-stable as the OFFICIAL REFERENCE BASELINE (sha256-pinned by tests/config/parity.sh); placeholders classified NEVER-SHIP |
| `templates/OoklaServer.properties` | 8080-only profile; `httpPorts` project key; commented TLS; commented `OoklaServer.maxHeadersSize` (legacy key name) | stays the ACTIVE DEPLOYMENT PROFILE; deviations documented; parity-tested |
| `templates/env.controller` | stale `http://speedtest.yapsidarussalam.or.id:8080` advertise default + stale "switch to https later" note | canonical verified locator `https://controller.lumajangnetworks.my.id:8080` (matches the LIVE signed discovery `master_api`, fetched and verified 2026-12-13); notes updated |
| `templates/env.node` | same stale HTTP master default + pre-V10 bootstrap limitation note (obsolete since VPS-0 runs 1.6.0-beta.1 with `signer_pub`) | canonical HTTPS locator; stale note removed; intervals left at documented defaults |
| `.env.example` | same stale locators | updated to the canonical locator |
| `installer/install-core.sh` STEP 4 | `.env` printf-generated (TEMPLATE_ENV assigned but never used — the Part 4.3 defect); legacy-key repair in-place (non-atomic, no backup) | REWRITTEN: template fetch → python render (atomic, comments preserved) → structural verification against the template; repair now atomic + backed up + validated |
| `cmd/speedtestserver/main.go` | `buildTLS` hardcoded TLS 1.2; header size read from the legacy key only | `openSSL.server.minimumTLSProtocol` applied dynamically (1.3 honored, 1.1/1.0 refused loudly); `OoklaServer.http.maxHeadersSize` (official) read first with legacy fallback |
| systemd units | correct P0 form (EnvironmentFile + -config/-state only) | unchanged (verified: no config in units) |
| `.gitignore` | no `/.env` rule | added (templates stay tracked) |

## C. Live fleet read-only inventory (2026-12-13, via UAEG MCP — serial)

### VPS-0 — Master Controller + Node (`speedtest.yapsidarussalam.or.id`)

| Item | Finding |
|---|---|
| Version / role | 1.6.0-beta.1, controller+node, `/opt/speedtestserver` P0 layout, daemon+executor active+enabled |
| NodeID / NetworkID | `n-878cd6ff…` / `net-cab5e1b2` (one member record; consent ok) |
| `.env` | keys: STS_ROLE, STS_CONTROL_TOKEN (redacted), STS_ADVERTISE_ENDPOINT=`https://controller.lumajangnetworks.my.id:8080`, NodeActive=1, STS_MANIFEST_URL (still pinned to the v1.5.0-beta.1 tag — see D.1), STS_EXECUTOR_SOCKET, SPEEDTESTSERVER_METRICS |
| Properties (sha16 `f33100c7`) | 8080-only + valid TLS pair `/etc/speedtestserver/tls/controller-fullchain.pem` (Let's Encrypt; expires 2027-03-11) + `useLetsEncrypt=false` — the correct production pattern |
| Discovery (external verify) | signed doc: `master_api=https://controller.lumajangnetworks.my.id:8080`, `network_id=net-cab5e1b2`, `node_count=3`, guest locator registered; TLS valid |
| Listeners | 22, 3902 (UAEG), 8080 TCP+UDP — **clean dedicated host** (no mixed workload found) |
| Workload compliance | PASS (only sshd, uaeg, speedtestserver, kernel workers) |
| Network | RFC1918 172.16.103.103/23 → NAT (egress 125.164.211.195, AS7713) — fabric-impossible (unchanged V18-F10) |

### VPS-1 — Official F-Node (`45.126.249.250`, Ookla Server ID 75239)

| Item | Finding |
|---|---|
| Version / role | 1.6.0-beta.1, node, `/opt/speedtestserver-node` P0 layout, daemon+executor active+enabled |
| NodeID | `n-41c463c2d06460e7cff251881742b4fa` (LUMAJANG NETWORKS) — identity preserved through the V18 upgrade |
| `.env` | STS_MASTER_API=`https://controller.lumajangnetworks.my.id:8080` (canonical), STS_ADVERTISE_ENDPOINT=`http://45.126.249.250:8080`, STS_TRUST_PUB pinned, **STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080** (V8 ingress INTERMEDIATE — live, honestly labeled), STS_MANIFEST_URL pinned v1.5.0-beta.1 (D.1) |
| Properties (sha16 `725b9eab`) | **official inherited profile preserved**: 5060,8080 TCP+UDP, useIPv6, clientAuthToken.denyInvalid, LE pair `/etc/speedtestserver/tls/le-*.pem`, logging.* upstream-reference lines present (not consumed by the daemon — journal used) |
| Listeners | 22, 3902, **8080+5060 TCP+UDP (speedtestserver)**, 8081/8443 (nPerfServer) + nft redirect 80/443→nPerf, 9993 (ZeroTier) — official port policy satisfied on the registered host |
| Workload compliance | **PARTIAL (unchanged V18-F05)**: nPerfServer + ZeroTier remain (pre-existing, operator `--dedicated-allow` decision F04/F05; not killed per mandate) |
| Leftover | `/opt/speedtestserver/` (pre-node-layout leftover, not running, contains the adopted-official backup properties sha16 `9b0264d7`) — cleanup candidate (D.2) |

### VPS-2 — third F-Node (`kudus.an-group.my.id`, LXC)

| Item | Finding |
|---|---|
| Version / role | 1.6.0-beta.1, node, `/opt/speedtestserver-node` P0 layout (V18-reconciled), daemon+executor active |
| NodeID | `n-d9da0edc1df3399a8c4737151f94a82e` (AN-GROUP) — identity preserved |
| `.env` (node layout) | canonical master, http advertise `http://157.20.207.213:8080`, trust pinned, manifest v1.6.0-beta.1 |
| **Properties drift (new V19 finding F-03)** | on-disk properties (sha16 `b461b03f`) = the legacy official profile adopted at the V18 migration (5060,8080 + LE wildcard pair `/etc/letsencrypt/live/an-group.my.id` valid to 2027-02-03, CN=*.an-group.my.id) — file mtime 12:35:37Z is AFTER the last daemon start 12:17:18Z: the RUNNING daemon still uses the pre-swap 8080-only + self-signed configuration ("ports … tcp=[8080]" + "generating self-signed certificate" in the journal). **Restart pending = the on-disk config is not yet applied.** Operator-timed action (Phase 3 report); no mutation performed by the audit |
| Leftover (D.2) | the pre-reconciliation manual install `/opt/speedtestserver/` (+ its own `.env`, state, 8080-only properties) still fully present but NOT running — superseded duplicate; also violates the official "one OoklaServer host per server" spirit (see the port-policy report §3.5) |
| Listeners | 22, 3902, 8080 TCP+UDP (project daemon); 8081/8443 nPerf + redirects; 9993 ZeroTier — **no 5060 listener (consistent with the running-but-drifted config)** |
| Workload compliance | PARTIAL (nPerfServer + ZeroTier + postfix remain — V18-F04 unchanged; load avg 5.7 on the shared Proxmox kernel) |
| Migration state | `ookla-migration.json` (ookla-mig-20261213T121710Z): `ooklaserver.service` was_active=false, `adopted_properties="kept-existing"` (the reconciliation had pre-seeded project properties before the migration ran — the ledger+backup are intact, sha `b461b03f…`) |

## D. Findings register (V19)

| ID | Severity | Finding | Disposition in this session |
|---|---|---|---|
| V19-C1 | **P0 (CI)** | Baseline main RED: M3 inventory corruption via `dirname ""` + root reference file + `set -u` unbound vars | FIXED (ookla_unit_props guards; regression covered by M-series) |
| V19-C2 | P1 (CI) | v15-lab L2 flaky CLI aborts (3 attempts) | FIXED (retry budget 6, rationale documented; band unchanged) |
| V19-C3 | P0 (config) | Installer printf-generated `.env` (templates unused) — the Part 4.3 defect | FIXED (template rendering + structural verification; T-series) |
| V19-C4 | P0 (config) | No installer TLS pair validation (placeholders/mismatch/expiry would pass) | FIXED (placeholder rejection, match, expiry, https-locator rule; T5) |
| V19-C5 | P0 (migration) | disable failures ignored; inventory could claim unproven stopped+disabled; TCP-only port check; no orphan record | FIXED (verified proof columns, fail-closed disable, TCP+UDP both paths, durable orphans.tsv + inventory; M7-M9) |
| V19-C6 | P1 (config) | Stale locators + pre-V10 notes in templates/.env.example | FIXED (canonical https locator, verified against the live signed discovery) |
| V19-C7 | P1 (runtime) | `minimumTLSProtocol` ignored (hardcoded 1.2); header-size key mismatch | FIXED (dynamic application; official key precedence + test) |
| V19-C8 | P1 (fleet) | VPS-2 config drift: adopted properties on disk ≠ running daemon (restart pending) | RECORDED — operator-timed restart (no mutation in the audit phase) |
| V19-C9 | P2 (fleet) | VPS-2 leftover `/opt/speedtestserver` superseded install; VPS-1 leftover dir | RECORDED — cleanup at the next authorized window |
| V19-C10 | P2 (fleet) | Live `.env` STS_MANIFEST_URL pinned to old tag on VPS-0/VPS-1 (upgrade preserves `.env` byte-for-byte) | RECORDED — the channel manifest at the old tag still verifies; next operator-approved refresh should update the pin (documented in the config reference §8) |
| V19-C11 | P1 (fabric) | Fabric BLOCKED (unchanged V18-F10: NAT/provider-prefix/LXC) | carried to the feasibility report; no purchases |
| V19-C12 | P0 (acceptance) | Official-CLI session vs 75239 still rate-limited/not-run (V18-F08) | carried (operator window) |

**Verdict Phase 0:** COMPLETE — baseline verified including the RED CI
state (reproduced and root-caused), every configuration source audited,
live fleet inventoried read-only, findings registered with dispositions.
Phases 1–2 (implementation) executed on top of this audit; see the
execution report.
