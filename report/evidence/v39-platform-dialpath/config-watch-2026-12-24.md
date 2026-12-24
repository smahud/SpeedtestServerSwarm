# Live-config watch + channel probes + fleet DNS — V39 (2026-12-24, all passive)

Class: passive GET/HEAD of public endpoints only (V37-cont2 / V38-10
discipline). No client launch, no result publishing, no state mutation.
Watch timestamp: 2026-12-24T13:55:47Z (vantage: this session's sandbox).

## 1. Live CLI config capture (`cli.speedtest.net/api/cli/config`)

Raw capture 2605 bytes, sha256 `7762d07902de720adb4c7f1b2e67da992b0fe333a0c36bf516adb80229a7f8b4`
(`live-config-sanitized.json` in this directory is the redacted copy —
`app.license*` values stripped per the V38 sanitize discipline; the
server-list array is summarized in the sanitized copy, shape preserved in
the raw digest recorded here and in SHA256SUMS).

Top-level keys: `app`, `servers`, `suite`.

- `suite.global.engine`: `isUploadFirst=false`, `testDurationSeconds=15`,
  `threadCount=4`, `packetSizeBytes=32000000` — the B1 defaults, unchanged.
- `suite.global.dynamic`: `stableStop.isEnabled=true`;
  `download.isScalingEnabled=true`, `download.maxConnections=32` — the
  B1 scaling bound, unchanged.
- `suite.testStage`: `latency.pingCount=5`; `upload.isServerUploadEnabled=
  true`, `upload.isClientPrimaryMeasureMethod=false`. (No `download`
  stage key present at this vantage/time — engine defaults apply.)
- `app`: `saveTestResultUrl=https://results.speedtest.net/reports` —
  present; the AUD-44 basis (no nonpublishing mode) is unchanged.
- **Watch keys: ALL ABSENT** — `connectionStrategies`,
  `reconnectionStrategy`, `firstServerIndex`, `serverCount`,
  `connectionStrategy`, `http-download`/`httpDownload`,
  `serverHTTPFallback`, `usePrimaryServerOnly`, `latencyMethod`,
  `usePlatformSockets`, `enableKmod`, `isSuperSpeedEnabled`,
  `suite.global.dns`/`attempts`, `disableIPv6`/`isIPv6Enabled`,
  `traceroute`, `primer`, `loadedlatencyTcp`, `cpumetrics`, `metadata`,
  `clientAuthToken`.

**Every closed-register reopening condition remains UNMET.** The D5/D6
watch continues with the vocabulary now extended by the V39 config-cluster
findings (F-5).

## 2. CLI channel negative probes (HEAD status only)

| Version | linux-x86_64 URL status |
|---|---|
| 1.3.1 | 403 |
| 1.3.2 | 403 |
| 1.4.0 | 403 |
| 1.4.1 | 403 |
| 1.4.2 | 403 |
| 1.5.0 | 403 |
| 1.6.0 | 403 |
| **1.3.0 (baseline)** | **200** |

**CLI 1.3.0.102 remains the newest published version** (consistent with
`ookla-url-database.json` last_checked 2026-12-22). No new-version
reopen surface.

## 3. Web `engine=js` server-list API shape (passive capture)

`www.speedtest.net/api/js/servers?engine=js&limit=3` (909 bytes) — the
legacy web-client surface, unchanged shape: per-entry
`url` (→ `…/speedtest/upload.php`), `lat/lon/distance/name/country/cc/
sponsor/id/isp_id/https_functional`, and `host` in the
`<name>.<domain>.prod.hosts.ooklaserver.net:8080` form. The daemon serves
this lane in parity (U-14 closed at code level); no new surface.

## 4. Fleet DNS (passive `dig`, 2026-12-24)

| Hostname | A | AAAA |
|---|---|---|
| `speedtest.lumajangnetworks.my.id` (VPS-1, endpoint 75239) | 45.126.249.250 | none |
| `controller.lumajangnetworks.my.id` (VPS-0) | 36.90.174.87 | none |
| `kudus.an-group.my.id` (VPS-2) | 157.20.207.213 | `::ffff:157.20.207.213` (IPv4-mapped artifact — the same RFC 4291 violation class V22 deleted once; it is back or was re-created, recorded for the operator) |
| `speedtest.yapsidarussalam.or.id` (VPS-0 bootstrap locator) | 36.90.174.87 | `::ffff:36.90.174.87` (same artifact class) |

All four registered/bootstrap hostnames are currently single-A — the B3
pinning precondition holds fleet-wide; D3 (operator multi-A decision)
remains pending and unimplemented.
