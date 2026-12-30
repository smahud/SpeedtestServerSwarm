# V60 — Mechanism-Discovery Research Register (2026-12-31)

**Mandate:** Master Prompt V60 Part 6/11 — materially NEW experiments beyond
V59 consolidation, with the anti-passive-research directive (Part 26).
**Vantage:** all live probes executed from VPS-0 (the controller host, public
egress; the z.ai sandbox CDN-block class does not apply).
**Evidence:** `report/evidence/v60-mechanism-discovery/` (sanitized:
licenseKey redacted per the V53 secret discipline).

The V59 register items this session attacked: unresolved #1 (mobile
live-config payload UNKNOWN) and the H-V49-08 artifact-channel
"vantage-block" (blind watch surface).

## C60 candidate register

| ID | Hypothesis (falsifiable) | Novelty vs V52–V59 | Evidence basis | Outcome | Disposition |
|---|---|---|---|---|---|
| C60-01 | The CLI artifact channel is verifiable (not vantage-blocked): the historical 403s were an URL-FORMAT defect (build-number suffix `1.3.0.102` instead of the published `1.3.0` family), and with the correct URL the channel answers 200 + digest | New instrument correction; H-V49-08 refutation | tools/v53-watch.sh probe 2 history + fresh VPS-0 probes (page-resolved URL) | **CONFIRMED**: `ookla-speedtest-1.3.0-linux-x86_64.tgz` → 200, tarball sha256 `e0ab79b6…a7d`, inner binary `84645c4e…42f` **byte-identical to the pinned 1.3.0.102**; 1.3.1/1.4.0/2.0.0/3.6.0 → 403 = S3 key absent = not published | H-V49-08 RETIRED (instrument defect, not vantage); channel state upgraded UNVERIFIED → **UNCHANGED_VERIFIED**; watch probe fixed (correct URL + digest pin) |
| C60-02 | A CLI newer than 1.3.0 exists in SOME official distribution channel (the platform deprecation message names 3.6.0) | No prior session enumerated packagecloud + the page-resolved URL family + Homebrew | fresh probes (VPS-0): install.speedtest.net page links, packagecloud apt repo (ookla/speedtest-cli), artifact family URLs | **REFUTED (all channels)**: official apps/cli page still links 1.3.0 only; packagecloud serves 1.2.0.84 + 1.3.0.102 only; no 3.6.0 key anywhere; the deprecation message (H52-03, observed since 2026-12-28, still `priority=warning` not `fatal`) names a version no channel publishes | No new client version → the reopening condition remains unmet; watch now VERIFIES the channel (C60-01) |
| C60-03 | The mobile live-config payload is publicly observable through the consumer app's non-SDK channels (android.php / androidextra / api/js/servers), revealing whether the platform ships multi-server strategies to mobile | V59 left this UNKNOWN/BLOCKED-from-sandbox; the consumer channels were never probed from a live vantage | fresh probes (VPS-0, okhttp-family UA) | **PARTIALLY REFUTED**: `/api/js/servers` is public (web-family list, 13-field shape, zero strategy fields); `android.php` answers `0`; `androidextra` 200-empty — none carry strategy config; the SUITE config channel is the SDK router (below) | Consumer channels: closed (no strategy delivery); the suite-plan source is C60-04 |
| C60-04 | The mobile suite plan (the richest strategy vocabulary: scope `speedtest`, per-server endpoint control — V53 ANDROID_RE §2/§6) is deliverable from `speedtest-sdk-api-router.speedtest.net/sdk/v1/config` and observable without a device | The router was error-oracle'd once from the z.ai sandbox (V53 lead, 5-field contract, 301-without-Location); never probed from a live vantage with the full contract iterated | fresh serde error-oracle (VPS-0): `time` (nonce), `config/<platform>` (nonce, deviceGuid, platform, networkMcc), `servers/cqoe/ookla` (appName, platform, appVersion, deviceGuid, deviceModel) | **BOUNDARY PROVEN**: `/sdk/v1/time` works publicly (RS256 JWT, ookla-sdk cert chain, rootKeyID `mrk-15d95…`); `config/{android,ios,windows,macos,web,cli}` exist but answer **401 "Unauthorized access. Check your API key."** with the complete field set; servers route = deterministic 301-without-Location | The mobile live-config payload requires the Ookla SDK API key (licensee surface): a GENUINE external authorization boundary, now precisely proven. Legitimate observation path: operator device/emulator capture (the app's own key). NOT bypassed (client-integrity rule) |
| C60-05 | The Android APK channel moved since V53 (7.1.6), carrying a changed SharedSuite engine (new client version = reopening condition) | APK channel never re-checked | Aptoide catalog (the only historically working mirror, Ookla-cert-verified artifact class) | **REFUTED**: newest = 7.1.6 (vercode 267030), catalog md5 `e3a755b1e9…` == the V53 artifact; updated 2026-12-25 | APK channel UNCHANGED; watch hash-pin discipline unchanged |
| C60-06 | The desktop Windows live config carries multi-server strategy keys (the desktop app speaks the SharedSuite family with `libooklasuite.dll`) | api/windows/config.php was listed for watch expansion in V53 but never fetched into evidence | fresh fetch (VPS-0, desktop UA): full XML schema mapped | **REFUTED (quiet)**: `<config enableServerUploadMeasurement pping>` + `<dynamic …enableDownloadConnScaling=true downloadConnScalingMaxPerAttempt=24 downloadMaxConnections=24…>` + ~90 servers + `<client …latestver='1.0.0.4'>`; ZERO hits for connectionStrategies/round/numServers/serverCount/multi/strategy/alternate/url2/host2 | Desktop channel: QUIET (same-address scaling only); now a watch-pinned surface |

## Boundary statement (V60, evidence-based)

No new official client generation, no platform activation of multi-server
strategy keys, and no publicly observable mobile suite plan exists on any
probed surface as of 2026-12-30 23:14–23:42 UTC (evidence digest:
`report/evidence/v60-mechanism-discovery/v60-watch-digest.txt`). The H55-06
upload-distribution boundary therefore stands unbroken: the three remaining
families are (i) platform activation, (ii) a new client version, (iii)
operator amendment of the fabric prohibition. The one materially narrowed
unknown: the mobile suite plan is API-key-gated — resolvable only via the
operator-capture class (a device/emulator running the official app), which
remains an operator prerequisite, now stated exactly.

## Watch surfaces added/upgraded

1. CLI artifact channel: URL-format fix + digest pin (STS_WATCH_CLI_SHA256)
   — UNCHANGED_VERIFIED per cycle from now on (C60-01).
2. Desktop config.php: schema + strategy-key grep added to the V60 digest
   (C60-06); candidate for tools/v53-watch.sh probe-set adoption.
3. Aptoide catalog hash (V53 plan item) — re-verified this cycle (C60-05).
