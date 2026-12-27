# V53-A2 Web Engine — Evidence Inventory

Agent: 2 (Web Engine), Task V53-A2. RESEARCH ONLY (no repo modification, no commits, no full speedtest runs).
Probe window: server `Date` headers observed **Sun, 27 Dec 2026 21:03–21:10 GMT** (sandbox clock identical; mission designated this session "2026-12-28"). Probe UA: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36`.
Egress: Alibaba HK (observed egress IPs 47.57.242.119 / 47.57.232.232 / 8.212.10.159 — rotating).

Raw files under `raw/`. SHA256 listed below. **No token/secret VALUES are printed anywhere in this inventory** — presence only.

## 1. Main web bundle

| Item | Value |
|---|---|
| Homepage | `https://www.speedtest.net/` → HTTP/2 200, 205,516 B (raw/www-homepage.html, sha256 d4e4f451…) |
| Main bundle URL (today) | `https://r.cdnst.net/assets/index-CdAqUtCa.js` |
| Status | 200, `last-modified: Tue, 15 Dec 2026 17:31:39 GMT`, `cache-control: immutable` |
| Size | 4,389,702 B |
| SHA256 | `3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d` |
| **vs V52** | **IDENTICAL** (V52: same name, same size, same sha256 prefix 3d1f6c24…) |
| Engine embedded | speedtestJsEngine SDK **3.1.3**, commit `b6ba2b05ea0c405913ffdb8982221159e4ea3b59` (string present in bundle) |
| Aux assets | `en-BKDOquaK.js` (42,752 B, lm 2026-12-11), `index-CGcQ5iS2.css` (47,861 B, lm 2026-12-10) |

raw/: `index-CdAqUtCa.js` (bundle), `bundle-headers.txt`, `www-homepage.html`, `www-homepage.headers.html`, `client-config-www.json` (inline `window.__CLIENT_CONFIG__` extracted, sha256 d30ddbcd…), `client-config-www-engine.json` (9cefed5d…).

## 2. config-sdk API probes (all HTTP/2 200, Cloudflare front)

| File | URL | Size | Notes |
|---|---|---|---|
| config-sdk-default.json | `/api/js/config-sdk?engine=js&limit=10` | 4,205 B | 10 servers, clientAuth+guid present |
| config-sdk-https.json | `…&https=1` | 4,207 B | same server id set; urls still `http://` |
| config-sdk-ids.json | `…&server_ids=75239,16143` | 1,707 B | both operator servers returned |
| config-sdk-lumajang.json | `…&search=lumajang` | 2,657 B | 5 servers (one lacks https_functional) |
| config-sdk-kudus.json | `…&search=kudus` | 4,227 B | 10 servers |
| config-sdk-origin.json / -cookies.json | Origin/Referer + cookie retries | 4,207/4,205 B | x-cors-token STILL absent |

**x-cors-token response header: ABSENT in ALL config-sdk probes today (0/7).** clientAuth{token} (JWT aud=ookla-server, iss=ookla, exp−iat=180 s) + guid: PRESENT in ALL bodies.

## 3. Legacy servers API

`https://www.speedtest.net/api/js/servers?engine=js` → **HTTP/2 200 direct, no 301 today** (V52 saw 301→200), bare JSON array of 27 servers, 4,205→8,443 B (raw/legacy-servers-{direct,follow}.json, sha256 10fc3511…, bodies byte-identical direct vs followed).

## 4. single.speedtest.net

`https://single.speedtest.net/` → HTTP/2 200, 207,043 B (raw/single-homepage.html, sha256 9cea564c…). LIVE. References the same `index-CdAqUtCa.js`. Inline `window.OOKLA.globals.hostSubdomain = "single"` present (1 hit). Inline `__CLIENT_CONFIG__` extracted (client-config-single.json) — engine section byte-identical to www except `userSession` (egress IP).

## 5. Apps / desktop artifact channel

| File | URL | Status | Size |
|---|---|---|---|
| page-apps.html | `/apps` | 200 | 69,876 B |
| page-apps_clients.html | `/apps/clients` | **404** | 72,083 B (error page) |
| page-apps_oss-cli.html | `/apps/oss-cli` | **404** | 72,083 B |
| page-apps_cli.html | `/apps/cli` | 200 | 76,577 B |
| page-apps_windows.html | `/apps/windows` | 200 | 68,447 B |
| page-apps_mac.html | `/apps/mac` | 200 | 68,041 B |
| page-apps_ios.html | `/apps/ios` | 200 | 70,399 B |
| page-apps_android.html | `/apps/android` | 200 | 70,705 B |
| page-apps_chrome.html | `/apps/chrome` | 301→/apps | 69,876 B |
| page-apps_apple-tv.html | `/apps/apple-tv` | **404** | 72,083 B |

### Artifact HEAD probes (install.speedtest.net)

| URL | Status | Content-Length | Last-Modified |
|---|---|---|---|
| `https://install.speedtest.net/app/windows/latest/speedtestbyookla_x64.msi` | **200** | 56,212,480 | Mon, 27 Apr 2026 21:01:08 GMT |
| `https://install.speedtest.net/app/windows/latest/speedtestbyookla_x86.msi` | **200** | 51,969,024 | Mon, 27 Apr 2026 22:10:41 GMT |
| `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-win64.zip` | **200** | 1,158,798 | Wed, 09 Dec 2026 16:09:04 GMT |
| `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macosx-universal.tgz` | **200** | 882,760 | Wed, 09 Dec 2026 16:09:02 GMT |
| `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz` | **200** | 1,013,225 | Wed, 09 Dec 2026 16:09:01 GMT |
| `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-aarch64.tgz` | **200** | — | — |

CLI 1.3.0 artifacts listed on /apps/cli: freebsd13/14/15 (x86_64+arm64) .pkg, linux aarch64/armel/armhf/i386/x86_64 .tgz, macosx-universal .tgz, win64 .zip; plus packagecloud.io install scripts (`ookla/speedtest-cli` script.deb.sh / script.rpm.sh).

### Negative probes (403 = edge denies; no directory listing)

`https://install.speedtest.net/` → 403; `/app/cli/` → 403; `/app/windows/latest/` → 403; `/app/` and `/app/windows/` → 200 but EMPTY body (no listing). Guessed dmg patterns all 403: `/app/mac/latest/speedtestbyookla.dmg`, `/app/mac/speedtestbyookla.dmg`, `/app/desktop/latest/speedtestbyookla.dmg`, `/app/osx/latest/speedtestbyookla.dmg`, `/app/windows/speedtestbyookla_x64.msi` (i.e. **only `/app/windows/latest/…` works**).

### Store links found in page source
- Windows MS Store: `https://www.microsoft.com/store/apps/9nblggh4z1jc?cid=speedtest` (plus direct MSI above)
- macOS App Store: `https://apps.apple.com/app/apple-store/id1153157709?ct=speedtest_website_mac` (no direct .dmg channel)
- iOS App Store: `https://apps.apple.com/app/apple-store/id300704847?ct=speedtest_website_ios`
- Android Play: `https://play.google.com/store/apps/details?id=org.zwanoo.android.speedtest`

## Raw file SHA256s (all under raw/)

```
3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d  index-CdAqUtCa.js
d4e4f451f488719f2e2092bbe21adfe7aa191aeb72426228396ac6aca872a993  www-homepage.html
9cea564c9a9a9fcf70ae6ca382a5e937c4e1425aa3f0957cbf212d80d3680017  single-homepage.html
d30ddbcded9dad25a31ce1af98e87fa59d0a44595dc77852bb50c50ac234971b  client-config-www.json
ec2752e702ec5163ee6293a9c050dae2e702b3240fc9aa5d555d9da31db63b96  client-config-single.json
f3d6bc63522c543900e658941a3e42de068c17a544123f787e080be1169e9a4b  config-sdk-default.json
2e3e272b0a3ee394ff7839b9f0b820d043f520ae691cc46b936d200e3a44aceb  config-sdk-https.json
1dbb9d3cf17b3ee01371fc15dff4c25f18dd1d3d8797d8c6dd0fdc5e80c0234b  config-sdk-ids.json
960422c5a7ffcf472252862f95161c9c67a1e1ac1b87d3bc67ff82978e53e78c  config-sdk-lumajang.json
03bdb4e9f185825de8c8fb866b1dd0397cc643ec468ddff3856aaabd0e6088fa  config-sdk-kudus.json
50c1f34d6646f92d66b00deb6ce20a54c1e8cfdd32379d71f0d3962875c55ad9  config-sdk-cookies.json
d1e19631d3ccde9f3090e37c7fd52b4f5dbcd1dd6ca5c1b5a35e6397e1e78a69  config-sdk-origin.json
10fc3511f34b7beb085300bc04fe0be0de81dcdb2fba9e2081a91224f475d516  legacy-servers-direct.json (== -follow.json)
91d57d86efc7e8e8e4821ed2fd21f0b7dde4fef5b14eb3fd3e9c441f66cb6a01cd  page-apps.html (== page-apps_chrome.html)
c5ab821912e523c078016db8bbba3c39f203eea312f4862c2eaa966998e3603e  page-apps_cli.html
be507435c3be9dbade66e0293e135ebfaf8a299911f2e6fca7e4165e4c2036ed  page-apps_windows.html
d895d74b4e5f011495bd64aaa7b031b5a938e884af6f4fbccef27568ce08dd2b  page-apps_mac.html
8ca3014ce7c8d6e648a451749b1e72b8f09cdcd05e4d8b3a907531260a2d4704  page-apps_ios.html
b3fbded1da7cfd687d6167ccb113446e5f40b23a6ea59e943a25cec3bd0eb560  page-apps_android.html
76eed7225abfeeaa7fd1614716303f815e4172750ab9417e844ad72757dc2574  404 error page (clients/oss-cli/apple-tv, identical)
```
(remaining header files hashed in-session; see raw/ for the full set)
