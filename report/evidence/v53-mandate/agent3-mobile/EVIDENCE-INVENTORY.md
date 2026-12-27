# V53-A3 EVIDENCE INVENTORY — Mobile (Android/iOS) official-client RE
Task ID: V53-A3 · RESEARCH ONLY (no client modification, no jailbreak, no patched binaries, no repo changes, no commits)
Work dir: `/home/z/my-project/investigation/v53-agent3-mobile/`
Investigator: Agent 3 (Mobile), SpeedtestServerSwarm V53

---

## 1. ANDROID ARTIFACT — OBTAINED (SUCCESSFUL CHANNEL: Aptoide)

| Field | Value |
|---|---|
| App | Speedtest by Ookla (app label: "Speedtest") |
| Package | `org.zwanoo.android.speedtest` (actual Play package; task-assumed `com.ookla.speedtest` does **not** exist on Android — that is the **iOS** bundle id) |
| versionName | **7.1.6** |
| versionCode | **267030** |
| Built | 2026-12-05 (zip entry timestamps of AndroidManifest.xml / META-INF) |
| minSdk / targetSdk | 28 / 36 (compileSdk 36) |
| Main activity | `com.ookla.mobile4.screens.main.MainActivity` |
| Source URL (catalog API) | `https://ws75.aptoide.com/api/7/app/get?package_name=org.zwanoo.android.speedtest` (store: `appupdater`, dev entry "Ookla", android@speedtest.net, crawl modified 2026-12-11) |
| Artifact URL | `https://pool.apk.aptoide.com/appupdater/org-zwanoo-android-speedtest-267030-77841636-e3a755b1e9de7d277c21ac686320506a.apk` |
| Local file | `artifacts/speedtest_7.1.6_aptoide.apk` |
| Size | 59,306,855 bytes (matches catalog `filesize` exactly) |
| MD5 | `e3a755b1e9de7d277c21ac686320506a` — **matches catalog-published md5sum** (integrity anchor #1) |
| SHA256 | `8ef7ab13a60770716794712d0e2f3a311e4e5e0283d96817452e19921266c3b2` |
| Signing | v1+v2+v3 signatures intact; certificate owner `CN=Ookla, O=Ookla, L=Seattle, ST=WA, C=US`; cert SHA1 `5f840b6985796679c8de6a7646fedab57632ef52` (**matches catalog-published signature SHA1** — integrity anchor #2); cert SHA256 `2033a8e5fd016f338d4a6e4f48c77e40545311298a073472 17e0e8e72dd0edcb` (spaced: `20 33 a8 e5 fd 01 6f 33 8d 4a 6e 4f 48 c7 7e 40 54 53 11 29 8a 07 34 72 17 e0 e8 e7 2d d0 ed cb`) |
| APK structure | 2,189 files; 6 × classes.dex; native libs **only for x86_64** (`lib/x86_64/`: libandroidsharedsuite.so, libc++_shared.so, libcomScore.so, libmapbox-common.so, libmapbox-maps.so, libsqliteJni.so, libandroidx.graphics.path.so, libdatastore_shared_counter.so); assets contain Lottie JSONs + Room DB schemas + ads configs — **no server-list JSON template in assets** |

Second-mirror cross-check: NOT ACHIEVED (all other channels blocked — see §2). Integrity therefore rests on
(a) catalog-MD5 match, (b) APK-internal signing certificate = Ookla's own key (v2/v3 cannot be forged without the
private key), (c) versionName/versionCode/size agreement between catalog and manifest. These anchors are strong;
a byte-identical second-mirror hash comparison remains open (see Next Actions).

## 2. ANDROID MIRROR CHANNELS ATTEMPTED (documented failure modes)

All attempts with a normal desktop Chrome UA; date of attempts: 2026-12-27 (sandbox clock).

| Channel | URL attempted | Result / failure mode |
|---|---|---|
| APKPure | `https://apkpure.com/speedtest/com.ookla.speedtest`, `apkpure.net` variant, `d.apkpure.com/b/APK/...`, `d.apkpure.net/...` | HTTP 403, Cloudflare "Just a moment…" JS challenge; headless Chromium (agent-browser) click of Turnstile "Verify you are human" did NOT pass → BLOCKED |
| APKCombo | `https://apkcombo.com/speedtest/com.ookla.speedtest/download/apk` | HTTP 403, same Cloudflare challenge → BLOCKED |
| APKFab (Combo sibling) | `https://apkfab.com/speedtest/com.ookla.speedtest` | HTTP 403 Cloudflare → BLOCKED |
| APKMirror | `https://www.apkmirror.com/apk/ookla/speedtest/` | HTTP 403 "Attention Required! \| Cloudflare" (hard firewall, not a solvable challenge, also in headless browser) → BLOCKED |
| Uptodown | `https://speedtest.en.uptodown.com/android` (+`/download`) | Reachable (HTTP 200) but hosts a DIFFERENT app "Internet Speed Test" v1.0.9 (SNS-apps), **not** Ookla; site search endpoint returns HTTP 410 → Ookla app NOT AVAILABLE on this channel |
| Google Play (reference) | `https://play.google.com/store/apps/details?id=com.ookla.speedtest` and `...?id=org.zwanoo.android.speedtest` | HTTP 404 "Not Found" (bot/geo gating of this sandbox IP, curl and headless Chromium) → reference metadata blocked |
| Evozi APK Downloader (Play-refetcher) | `https://apps.evozi.com/apk-downloader/` | Page reachable, but Generate flow redirects to `apkcube.com/apk-downloader?url=...` which presents a Cloudflare Turnstile that fails headless → BLOCKED |
| apkcube.com | `https://apkcube.com/apk-downloader?url=org.zwanoo.android.speedtest` | Page reachable via curl (200) but POST rejected 405; in-browser flow hits Turnstile → Cloudflare block page → BLOCKED |
| apk.support | `https://apk.support/app/com.ookla.speedtest` | Connection refused (HTTP 000) — site unreachable from this network |
| apk-dl.com | `https://apk-dl.com/apk/com.ookla.speedtest` | Connection refused (HTTP 000) |
| apksum.com | search + guessed app path | HTTP 404 (app not in catalog at guessed path; search 404) |
| apktada.com | `https://apktada.com/app/org.zwanoo.android.speedtest` | HTTP 404 |
| androidfreeware.net / androidapksfree.com | guessed detail pages | HTTP 404 |
| Aptoide (ws75 API + pool.apk.aptoide.com) | see §1 | **SUCCESS** (only working channel) |

## 3. iOS ARTIFACT — ACQUISITION BLOCKED (route documented), METADATA OBTAINED

| Field | Value |
|---|---|
| App | Speedtest by Ookla |
| Current App Store ID | **id300704847** (⚠ task brief's `id300459362` is the LEGACY "Speedtest.net Mobile" listing — `itunes.apple.com/lookup?id=300459362` returns `resultCount: 0`, i.e. removed from sale; current app page 404s under the old id) |
| Bundle id | `com.ookla.speedtest` |
| Current version | **7.1.4** (released 2026-12-08) |
| Source (API) | `https://itunes.apple.com/lookup?id=300704847&country=us` (HTTP 200, JSON saved: `html/itunes_lookup2.json`) |
| Source (page) | `https://apps.apple.com/us/app/speedtest/id300704847` (HTTP 200 → final URL `.../speedtest-by-ookla/id300704847`, saved: `html/appstore_current.html`) |
| Official marketing page | `https://www.speedtest.net/apps/ios` (HTTP 200, saved: `html/speedtestnet_ios.html`) |
| File size / min OS | 167,698,432 bytes / iOS 15.0 |
| IPA analysis status | **BLOCKED** — legitimate acquisition requires an Apple-ID-authenticated download (App Store / Apple Configurator 2 / iTunes purchase record on macOS owned by the operator); no credentials were attempted and no circumvention was used (see IOS_STATUS.md §Route) |

## 4. RAW ANALYSIS OUTPUTS (all under `strings_output/`)

- `apk_listing.txt` — full `unzip -l` of the APK (2,189 entries)
- `libandroidsharedsuite.so.strings.txt` — `strings -t x -n 4` of the Ookla suite engine (18,159 lines, hex offsets)
- `libandroidsharedsuite.so.strings-n2.txt` — `strings -t x -n 2` pass (short protocol literals e.g. `HI`, `PING`)
- `libandroidx.graphics.path.so.strings.txt`, `libc++_shared.so.strings.txt`, `libcomScore.so.strings.txt`, `libdatastore_shared_counter.so.strings.txt`, `libmapbox-common.so.strings.txt`, `libmapbox-maps.so.strings.txt`, `libsqliteJni.so.strings.txt`
- `classes.dex … classes6.dex .strings.txt` — `strings -t x -n 4` of all six dex files
- `sweeps/mission_vocab_full.txt` — consolidated mission-vocabulary sweep with offsets
- `sweeps/endpoints_dex.txt` — endpoint/auth sweeps over dex

## 5. TOOLING NOTE

`androguard` 4.1.4 (pip) used for manifest/cert parsing only (strings/structure level); no bytecode decompilation was
performed — Java/Kotlin analysis limited to dex string-pool extraction (`strings`), consistent with mission scope.
