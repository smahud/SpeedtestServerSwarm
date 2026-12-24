# V40 passive reopening-surface probes (2026-12-25) — ALL REOPEN CONDITIONS UNMET

Class: RUNTIME-OBSERVED (passive GET/HEAD only; zero client launches, zero binary
executions, zero host/DNS/Cloudflare/registration/fleet mutation; AUD-36/44 held).
Continues the V37/V38/V39 watch discipline (mandate: cheap periodic probes; full
analysis only on material change).

## 1. Official CLI channel (install.speedtest.net)

| Probe | Result |
|---|---|
| `ookla-speedtest-1.3.0-linux-x86_64.tgz` | HTTP 200 (still published) |
| 1.3.1 / 1.3.2 / 1.4.0 / 1.4.1 / 1.4.2 / 1.5.0 / 1.6.0 / **1.7.0 (new probe row)** | HTTP 403 — NOT published |

**1.3.0.102 remains the newest published official CLI** (probe now extended through
1.7.0). No new client version → the closed negative-experiment registers stay closed
(no material change; V37 §3.3 discipline — negative experiments not re-run).

## 2. Live config (cli.speedtest.net/api/cli/config, passive GET)

- `saveTestResultUrl`: PRESENT (unchanged — the AUD-44 nonpublishing basis).
- **Watch keys ALL ABSENT**: `connectionStrategies`, `connectionStrategy`,
  `serverCount`, `numServers`, `firstServerIndex`, `reconnectionStrategy`,
  `round-robin`, `single-server`, `same-server`, `http-download` stage,
  `serverHTTPFallback`. The D5/D6 reopen conditions are UNMET.
- Engine defaults unchanged and now explicitly visible in the `suite.*` schema:
  `threadCount=4`, `testDurationSeconds=15`, `packetSizeBytes=32000000`,
  `suite.global.dynamic.download.isScalingEnabled=true`,
  `maxConnections=32`, `latency.pingCount=5`,
  `upload.isServerUploadEnabled=true`, `upload.isClientPrimaryMeasureMethod=false`.
  Note: the DYNAMIC SCALING machinery (the "scaled" scope of the connection-strategy
  model — connections added mid-download) is ACTIVE in live config; only the
  multi-server strategy keys are absent. Capture archived: `live-config-2026-12-25.json`
  (sha256 prefix 8f98caa0…, 2605 bytes).

## 3. OoklaServer stable channel

Verified at session start (fresh download + digest): tarball
`ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159`, inner binary
`f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` == the pinned
2.11.5.2 reference — the stable channel still ships the reference build. No new
server protocol version → the R-series reopen condition is UNMET.

## 4. Consequence for the session

Every reopening surface of the closed registers (R1–R5 / AUD-03 / AUD-43 / HTTP302 /
D-series Tier-2) remains UNMET on 2026-12-25. No negative experiment was re-run; no
closed verdict changed; acceptance is UNCHANGED (BETA_READY NO / VPSxxx LOCKED).
