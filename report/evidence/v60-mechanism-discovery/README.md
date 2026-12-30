# V60 mechanism-discovery — evidence bundle

Fresh platform/watch probes executed from the **VPS-0 vantage** (public
egress; the z.ai sandbox CDN-block class does not apply), 2026-12-30
23:14–23:42 UTC (= 2026-12-31 06:14–06:42 WIB). Sanitization: the live
`licenseKey` in cli-config is REDACTED per the V53 secret discipline; no
other credential material is present.

## Files

- `v60-watch-digest.txt` — one-paragraph digest of the fresh watch cycle:
  cli-config pins (D5/D6 absent, deprecation message still `warning`),
  CLI artifact channel (correct URL family: 1.3.0 = 200 + digest, others
  403 = not published), web bundle engine `b6ba2b05` UNCHANGED_VERIFIED,
  `upload.connectionStrategies` absent, config-sdk 13-field pin, OoklaServer
  stable byte-identical, desktop config.php schema (quiet), consumer
  mobile channels (android.php / androidextra / api/js/servers).
- `v60-sdk-router-evidence.txt` — the sdk-api-router probe record (C60-04):
  full serde error-oracle contract, `/sdk/v1/time` public JWT + ookla-sdk
  certificate chain, `config/{android,ios,windows,macos,web,cli}` 401
  API-key gated, servers route deterministic 301-without-Location.
- `cli-config-2026-12-30.sanitized.json` — fresh live cli-config (license
  redacted; `message` = the H52-03 deprecation signal, unchanged
  `priority=warning`).
- `desktop-config.xml` — the full public desktop live config (schema
  mapped; zero multi-server keys).
- `aptoide-cat.json` — the Aptoide catalog record: newest APK = 7.1.6
  (vercode 267030), md5sum `e3a755b1e9…` == the V53 artifact (C60-05).
- `pc-Packages.txt` / `pc-Packages-bookworm.txt` — the official packagecloud
  apt index (ookla/speedtest-cli): only 1.2.0.84 + 1.3.0.102 (C60-02).
- `config-sdk.json` — the web config-sdk response (13-field pin;
  `clientAuth` JWT + `guid` REDACTED per the V53 sanitization class — the
  V52/V53 registers already record that 3.1.3 ignores them).

## Provenance

Commands were executed read-only over HTTPS from VPS-0 through the
authenticated UAEG MCP channel (the operator-approved management plane).
No fleet mutation, no official-client launch, no platform interaction
beyond passive GET requests identical in class to the standing watch
probes.
