# V63 UL-workstream differential probes — 2026-12-31

**Scope:** V63 upload-research differential probes across the five official channels (web bundle, CLI config, CLI artifacts, config-sdk web, mobile sdk-router, OoklaServer stable). Differential target: any NEW upload multi-server / connection-strategy vocabulary vs the V52/V53 baselines.

**Method discipline (held throughout):** passive read-only HTTP GET/HEAD against official public endpoints only; zero client execution; zero host mutation; zero artifact binaries downloaded (the artifact channel was probed HEAD status-only, validated against the known-200 1.3.0 control); zero auth fabrication. Repo files read-only; scratch outputs only under `/tmp/ul-probe/`.

**Vantage:** egress `47.57.232.232` — Hong Kong, Alibaba (per live config-sdk/cli-config `ipAddress`/`ispName` fields). Same HK vantage class as the 02:12Z watch capture (`47.57.242.119`). Live probes executed 2026-12-31 ~06:43–06:45Z.

**Captured baseline under analysis:** `report/evidence/v53-watch/2026-12-31/` (watch cycle 2026-12-31T02:12:47Z, alarms=0, infra=0).

---

## Task 1 — Web app bundle differential (captured vs live)

**Captured artifact:** `report/evidence/v53-watch/2026-12-31/app-bundle.js` — 4,389,702 B, sha256 `3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d`, URL `https://r.cdnst.net/assets/index-CdAqUtCa.js` (extracted from the captured landing page `www-speedtest.html`).

**Live comparison:**
- Fresh GET `https://www.speedtest.net/` → HTTP 200 (landing page sha256 `a3ad4ffec52b67c6251e2a94e3b9ab1e1b26f22e0c04e18fae6f864dbecacdfc` — differs from the captured `0691034f…`; the landing page is dynamic/non-material; the verification target is the content-addressed bundle).
- The current landing page still references **`https://r.cdnst.net/assets/index-CdAqUtCa.js`** — same asset name.
- Live bundle streamed to sha256 (not saved): **`3d1f6c24…939d` — IDENTICAL to the captured bundle.** Byte-for-byte unchanged.

**Engine commit marker:** `b6ba2b05` PRESENT (1 hit) — web engine **3.1.3, UNCHANGED_VERIFIED**. Supporting markers: `speedtestJsEngine` present (3 lines), version string `"3.1.3"` present.

**Reopen key `upload.connectionStrategies`:** **ABSENT (0 hits)** — H52-02 reopen condition NOT met.

**Strategy vocabulary grep results (captured bundle):**
| Token | Hits | Assessment |
|---|---|---|
| `connectionStrategies` (all forms) | 16 occurrences (13× `this.connectionStrategies`, 2 bare, 1× `.connectionStrategies`) | KNOWN standing machinery since V52 — one context is **download-scoped**: `download:{bufferLengthMillis:3e3,reportConnectionStats:!0,connectionStrategies…}` (matches V52's `download.connectionStrategies = {default:{type:"round-robin", numServers:4}}`) |
| `getConnectionStrategy` / `getInitialConnectionStrategy` / `getScaledConnectionStrategy` | 4 / 1 / 1 | known V52 machinery |
| `authModeStrategy` family (`this.authModeStrategy` ×10, `AuthModeStrategyType` ×6, `multiAuthStrategy`, `defaultAuthStrategy`, …) | ~35 | part of this same sha256-identical file already analyzed by V52 — standing state, not new |
| `serverCount`, `firstServerIndex`, `reconnectionStrategy`, `serverHTTPFallback`, `addressLimit`, `dialCandidates`, `maxAddresses`, `candidateCount`, `http-download` | 0 each | CLI/SharedSuite vocabulary — absent from web 3.1.3 (as always) |
| `clientAuth` / `getResponseHeader` | 1 / 1 | grep-level presence in the same V52-analyzed file (engine ignores clientAuth per V52 dynamic evidence) — not an activation signal |

**Single-server upload pin pattern:** `this.server=this.servers[0]` present ×2 (minified form of the V52-recorded `this.server = this.servers[0]`, bundle line 116157 beautified); `.servers[0]` ×14. **Upload stage config blocks carry no strategy key** — first block is exactly `upload:{bufferLengthMillis:1e3…}` matching the V52 record "`upload.connectionStrategies` TIDAK ADA — `upload:{bufferLengthMillis:1000}` saja".

**NEW upload-related strategy vocabulary vs the V53 baseline:** **NONE.** The captured bundle is byte-identical (same sha256, same content-addressed filename) to the file analyzed in V52 (`report/V52_WEB_CLIENT_REVERSE_ENGINEERING.md`: `index-CdAqUtCa.js`, 4.389.702 B, sha256 `3d1f6c24…939d`) and re-verified in V60 — zero new vocabulary by definition. Web 3.1.3 upload remains single-server locked.

---

## Task 2 — CLI channel differential (fresh probe)

**Config API:** `GET https://cli.speedtest.net/api/cli/config?serverhost=speedtest.lumajangnetworks.my.id` with `User-Agent: speedtest-cli/1.3.0.102` → **HTTP 200**.

- **(a) Server 75239: STILL LISTED.** Response `servers[]` contains exactly: `{"id":"75239","host":"speedtest.lumajangnetworks.my.id:8080","name":"Lumajang","country":"Indonesia","sponsor":"LUMAJANG NETWORKS","sponsored":false,"host_functional":"1"}`. The `serverhost` lookup parameter WORKED from this vantage (unlike the V59 vantage where it was ignored).
- **(b) NEW config keys vs the watch baseline: NONE.** Plain control `GET /api/cli/config` (HTTP 200) diffed against the captured baseline: key schema identical — 39 common key paths, **zero keys added, zero removed**; `suite.global` and `suite.testStage` byte-equal; `app.license.version` hash identical (`aaa8331c…`); `message` identical (`"Upgrade required: the minimum version supported is 3.6.0"`, `priority:"warning"` — the known standing deprecation notice observed since 2026-12-28, per C60-02; still `warning`, NOT `fatal`).
- **D5/W4 watch keys in the fresh response: ALL ABSENT** — `connectionStrategies`, `connectionStrategy`, `serverCount`, `firstServerIndex`, `reconnectionStrategy`, `serverHTTPFallback`, `addressLimit`, `dialCandidates`, `maxAddresses`, `candidateCount`, `suite.testStage.download`, `http-download`: zero hits.
- Plain-config server list: 10 HK servers from the same vantage pool; per-request ordering/composition differs slightly (e.g. `60177` present in the fresh list) — normal geo-list behavior, NOT a schema change. Session-scoped values differ as expected (`licenseKey` middle segment).

**Artifact channel** (URL pattern from `ookla-url-database.json` — `https://install.speedtest.net/app/cli/ookla-speedtest-<version>-linux-x86_64.tgz`; note: `fileconn.net` is NOT recorded in the database — the database is the authoritative pattern source per the task):

HEAD status-only sweep (HEAD validated against the known-200 control; zero bytes downloaded):

| Version | HTTP status | Meaning |
|---|---|---|
| 1.3.0 (control) | **200** | baseline published (tarball pin `e0ab79b6…` / binary `84645c4e…` per database) |
| 1.3.1 | 403 | S3 key absent = NOT PUBLISHED |
| 1.3.2 | 403 | NOT PUBLISHED |
| 1.4.0 | 403 | NOT PUBLISHED |
| 1.4.1 | 403 | NOT PUBLISHED |
| 1.4.2 | 403 | NOT PUBLISHED |
| 1.5.0 | 403 | NOT PUBLISHED |
| 1.6.0 | 403 | NOT PUBLISHED |
| 1.7.0 | 403 | NOT PUBLISHED |
| 1.7.1 | 403 | NOT PUBLISHED |
| 1.8.0 | 403 | NOT PUBLISHED |
| 1.9.0 | 403 | NOT PUBLISHED |
| 2.0.0 | 403 | NOT PUBLISHED |
| 3.6.0 (version named by the deprecation message) | 403 | NOT PUBLISHED — the C60-02 refutation still holds |

→ **1.3.0.102 remains the newest published CLI.** All versions 1.3.1–2.0.0 (plus 3.6.0) remain 403/unpublished — matches the V48/V60 probe history; no release-day trigger.

---

## Task 3 — config-sdk differential (web server-list channel)

**Captured:** `report/evidence/v53-watch/2026-12-31/config-sdk.json` — 4,090 B.
**Live:** `GET https://www.speedtest.net/api/js/config-sdk?engine=js&limit=10` (UA `Mozilla/5.0 (v53-watch)`, the watch-script URL) → **HTTP 200**, 4,090 B.

- **Key-schema diff: NONE added, NONE removed.** Same top-level keys (`clientAuth`, `guid`, `ipAddress`, `ispId`, `ispName`, `location`, `servers`).
- **Same 10 server ids**, same order: `43356, 35791, 77335, 63143, 57571, 1536, 28912, 48446, 60177, 60178`.
- **Per-server field set = the 13-field pin holds:** `cc, country, distance, host, https_functional, id, isp_id, lat, lon, name, preferred, sponsor, url`.
- **Referral-bearing fields (`url2`, `url3`, `host2`, `ipv6`, `alternate`, `endpoint`): ABSENT.**
- **Upload strategy keys: ABSENT.** The only `upload` token in the payload is the standard `/speedtest/upload.php` URL path inside server entries (verified by context grep) — not a strategy key. Zero `strateg*` tokens.
- `clientAuth` + `guid`: still present — standing state since V52, ignored by engine 3.1.3.
- Differences vs capture: session-scoped only (`ipAddress` 47.57.242.119 → 47.57.232.232; fresh `clientAuth` token and `guid`).

**Verdict: config-sdk channel QUIET / UNCHANGED.**

---

## Task 4 — Mobile probe (speedtest-sdk-api-router, V53-mapped contract)

Exact paths per V53 `ANDROID_STATIC_RE.md` §endpoints + C60-04 field contract. All probes read-only GET:

| Probe | URL | HTTP | Response |
|---|---|---|---|
| Time sync (public) | `https://speedtest-sdk-api-router.speedtest.net/sdk/v1/time?nonce=<uuid>` | **200** | RS256 JWT (`{"jwt":…}`, timestamp/epochMs/nonce payload) — public endpoint works; zero strategy vocabulary |
| Config, no platform | `…/sdk/v1/config?nonce=<uuid>` | **404** | empty body (matches V53 lead error-oracle) |
| Config, android, full mapped field set | `…/sdk/v1/config/android?nonce=<uuid>&deviceGuid=<uuid>&platform=android&networkMcc=454` | **401** | `{"message":"Unauthorized access. Check your API key."}` |
| Server-candidate route, full 5-field contract | `…/sdk/v1/servers/cqoe/ookla?appName=com.ookla.speedtest&platform=android&appVersion=7.1.6&deviceGuid=<uuid>&deviceModel=sdk_gphone64_x86_64&nonce=<uuid>` | **301** | `{"message":"Moved Permanently"}` **WITHOUT a `Location` header** (response headers captured — deterministic, matches C60-04); not a config payload |

**Mobile live-config payload: BLOCKED.** The `config/android` route with the complete V53/C60-04-mapped field set answers 401 at a genuine Ookla SDK API-key (licensee) authorization boundary. Per the task instructions: recorded honestly as **BLOCKED**, probe stopped, **no auth fabricated or attempted**.

**Observable findings on what IS public:**
- No `speedtest`-scope config appears in any observable payload.
- No upload multi-server vocabulary (`strateg*`, `multiServer`, `connectionStrategies`) present in ANY fetched mobile-route or consumer-channel payload (grep over all captured bodies: zero hits).
- Public consumer channels re-probed (C60-03 class): `https://www.speedtest.net/api/js/servers?engine=js&limit=10` → 200, 13-field web-family server list, zero strategy fields; `https://www.speedtest.net/api/android.php` → 200, body `0`; `https://mobileapi.speedtest.net/androidextra` → 200, 0-byte empty body.

**Verdict: mobile channel unchanged; suite-plan payload remains UNKNOWN/BLOCKED behind the licensee API key — the legitimate observation path is still operator device/emulator capture.**

---

## Task 5 — OoklaServer stable channel (captured artifact vs pin)

- Captured `report/evidence/v53-watch/2026-12-31/ooklaserver.tgz` — 4,911,401 B, sha256 **`ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159`**.
- Pinned reference (verified via `docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md` + `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` + `ookla-url-database.json`): tarball sha256 `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` (4,911,401 B), binary `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`, OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d.
- → **IDENTICAL — byte-identical to the pin** (digest and size both match). Stable channel UNCHANGED_VERIFIED.

---

## Verdict summary

| # | Channel | Result | UL reopen condition |
|---|---|---|---|
| 1 | Web app bundle (engine 3.1.3) | UNCHANGED_VERIFIED — live sha256 == captured == V52 baseline; commit `b6ba2b05` present; `upload.connectionStrategies` ABSENT; single-server upload pin `this.server=this.servers[0]` still in place | NOT MET |
| 2 | CLI config API + artifact channel | QUIET — schema unchanged (0 new keys, 0 D5/W4 keys); server 75239 still listed; 1.3.0=200, all 1.3.1–2.0.0 (+3.6.0)=403 → 1.3.0.102 still newest | NOT MET |
| 3 | config-sdk (web) | QUIET — 13-field pin holds, same 10 server ids, zero referral/strategy fields | NOT MET |
| 4 | Mobile sdk-router | BLOCKED at the genuine licensee API-key boundary (401); public routes (time/js-servers/android.php/androidextra) carry zero strategy vocabulary | NOT MET (payload unobservable lawfully) |
| 5 | OoklaServer stable | UNCHANGED_VERIFIED — byte-identical to pin `ce180aa3…159` | NOT MET |

**Bottom line:** all five channels quiet; every UL-research reopening surface remains unmet. Web 3.1.3 upload stays single-server locked (bundle byte-identical to the V52-analyzed file), the CLI config schema is unchanged with zero multi-server keys, and the only unobservable surface (mobile suite config) remains blocked by a genuine external authorization boundary, honestly recorded.

**Honest markers:** mobile suite config = **BLOCKED** (401, licensee API key — no fabrication attempted); landing-page HTML hash differs (dynamic page, non-material); plain CLI config server list ordering/composition varies per request (normal geo behavior, explicitly not a schema change).

**Evidence files (all under `/tmp/ul-probe/`):** `landing-fresh.html`, `cli-config-fresh-serverhost.json`, `cli-config-fresh-plain.json`, `config-sdk-fresh.json`, `time.body`/`time.headers`, `config-noplatform.body`/`config-noplatform.headers`, `config-android.body`/`config-android.headers`, `servers-route.body`/`servers-route.headers`, `js-servers.body`/`js-servers.headers`, `androidphp.body`, `androidextra.body`. No repo files were modified.
