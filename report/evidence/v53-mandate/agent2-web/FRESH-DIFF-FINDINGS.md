# V53-A2 Web Engine — Fresh Differential Findings vs V52 Baseline

Probe date: server `Date` = **Sun, 27 Dec 2026 21:03–21:10 GMT** (session designated 2026-12-28). All checks RESEARCH-ONLY. Egress: Alibaba HK.

Legend: **[VERIFIED-UNCHANGED]** = matches V52 baseline. **[CHANGED]** = differs from V52. **[NEW]** = not in V52 baseline.

---

## 1. Main bundle + embedded engine

**[VERIFIED-UNCHANGED]** Main bundle is **byte-identical** to V52:
- URL: `https://r.cdnst.net/assets/index-CdAqUtCa.js` (only `index-*.js` referenced by www AND single homepages today)
- Size 4,389,702 B; **SHA256 `3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d`** (V52: same, prefix 3d1f6c24…)
- CDN `last-modified: Tue, 15 Dec 2026 17:31:39 GMT` — no redeploy since before V52 baseline.
- Embedded speedtestJsEngine SDK **version 3.1.3**, **commit `b6ba2b05ea0c405913ffdb8982221159e4ea3b59`** — both strings confirmed present in today's download.

Because the artifact is byte-identical, ALL V52 in-bundle findings carry over; the following were re-grepped on today's raw file as confirmation (bundle is minified/1-line, so evidence = raw-bundle context strings + occurrence counts; no re-beautify needed):

| V52 finding | Today's grep evidence | Label |
|---|---|---|
| `latency.maxServers=10` | `maxServers:10` present (only such literal) | VERIFIED-UNCHANGED |
| sampling `connectionStrategies={default:"single-server"}` | `connectionStrategies:{default:"single-server"}` present | VERIFIED-UNCHANGED |
| download `connectionStrategies={default:{type:"round-robin",numServers:4}}` | `download:{bufferLengthMillis:3e3,reportConnectionStats:!0,connectionStrategies:{default:{type:"round-robin",numServers:4…` | VERIFIED-UNCHANGED |
| upload has NO connectionStrategies | all 5 `upload:{…}` blocks (bufferLengthMillis:1e3 / maxMessageSizeBytes:1e7 withRemoteStats / numInitialConnections:1,connectionProtocol:"ws" / durationSeconds:3 / maxMessageSizeBytes:13e4) contain **no `connectionStrategies`** | VERIFIED-UNCHANGED |
| download xhr `maxConnections:24`, global 32, per-server 6 | literals `maxConnections:24`, `maxConnections:32`, `maxConnections:6` all present; `numInitialConnections:4` present; `durationSeconds:15` present | VERIFIED-UNCHANGED |
| upload pins `this.server=this.servers[0]` | `this.server=this.servers[0]` present | VERIFIED-UNCHANGED |
| XHR connection class never calls getResponseHeader | `getResponseHeader` occurs **exactly once**, inside assetLoader content-type sniffing (`he.getResponseHeader("content-type")`), NOT in connection/throughput classes | VERIFIED-UNCHANGED |
| corsToken only from `x-cors-token` response header; engine appends `ct` query param | `corsToken:(ae=le.headers)?…["x-cors-token"]`; `this.corsToken&&(de.ct=this.corsToken)` (ws) and `this.corsToken&&(ae.ct=this.corsToken)` (xhr) | VERIFIED-UNCHANGED (code path) |
| clientAuth consumed only as `clientAuthToken` passthrough, ignored by engine 3.1.3 | `clientAuthToken:le.data.clientAuth.token,guid:le.data.guid` is the **single** occurrence of `clientAuthToken` in the bundle (assignment only, never read) | VERIFIED-UNCHANGED |
| manual selection forces single-server all stages | `connectionStrategies[ze]` fallback + `selectionMethod` logic present (unchanged artifact) | VERIFIED-UNCHANGED |
| `remapServerObject` used on config-sdk server list | 4 occurrences; context `(0,Y.remapServerObject)(ue)` in getTestConfig | VERIFIED-UNCHANGED |
| single-connection mode path `HOST_SUBDOMAIN_SINGLE="single"` | `HOST_SUBDOMAIN_SINGLE="single"`; `getHostSubdomain()` = `window.OOKLA?.globals?.hostSubdomain` || hostname-first-label check; `SyncHostConnectionMode()` dispatches `setConnectionMode({mode:"single",selectionMethod:"auto"})` + `speedtestEngineWrapper.setConnectionMode("single","auto")` | VERIFIED-UNCHANGED |

## 2. config-sdk API — field matrix & auth

**[VERIFIED-UNCHANGED]** Per-server field set is **exactly the same 13 fields** in every probe (default limit=10, https=1, server_ids, search=lumajang, search=kudus):
`url, lat, lon, distance, name, country, cc, sponsor, id, preferred, isp_id, https_functional, host`.

**[NEW — negative]** **NO new fields anywhere**: no `url2`, `url3`, `host2`, `ipv6`, `alternate`, `endpoint`, or `multi` in any config-sdk or legacy response (checked via field-union extraction).

**[VERIFIED-UNCHANGED]** Top-level: `clientAuth{token}`, `guid`, `ipAddress`, `ispId`, `ispName`, `location`, `servers`. clientAuth JWT: aud=`ookla-server`, iss=`ookla`, claims {aud,data,exp,iat,iss}, ~180 s exp−iat. **clientAuth and guid remain PRESENT in all 7 config-sdk responses and remain IGNORED by engine 3.1.3** (bundle unchanged; single passthrough occurrence).

**[CHANGED — behavioral]** **`x-cors-token` response header is ABSENT from ALL config-sdk responses today** (0/7 probes, incl. retries with `Origin: https://www.speedtest.net`, `Referer`, and session cookie `geoRC`). V52 described corsToken as sourced from this header; today the API does not emit it for our client, so `corsToken` would be `undefined` → no `ct` query param on ws/xhr connections. Code path unchanged; server-side emission changed/not-observed. (Note: with Origin we do receive `access-control-allow-origin: https://www.speedtest.net` + `access-control-allow-credentials`.)

**[VERIFIED-UNCHANGED]** Operator servers, exact per-server fields today (server_ids=75239,16143):
- **75239**: sponsor `LUMAJANG NETWORKS`, host `speedtest.lumajangnetworks.my.id:8080`, https_functional=1, lat=-8.1304, lon=113.2240, url `http://speedtest.lumajangnetworks.my.id:8080/speedtest/upload.php`, isp_id 317967, name Lumajang, cc ID, preferred 0, distance 2105 (from HK egress).
- **16143**: sponsor `AN . NET`, host `kudus.an-group.my.id:8080`, https_functional=1, lat=-6.8073, lon=110.8414, url `http://kudus.an-group.my.id:8080/speedtest/upload.php`, isp_id 316445, name Kudus, cc ID, preferred 0, distance 2025.

**[NEW — minor]** `https=1` parameter does NOT switch `url` to `https://` today (both variants return `http://` urls; the only body diff is the clientAuth token length, 829 vs 830 chars).
**[NEW — minor]** Field can be **absent per server**: search=lumajang returns id 57263 (JSN Jaringanku, `speedtest.jsn-net.id:8080`) with **no `https_functional` key** at all. Field union still 13; per-entry absence observed.
**[NEW]** search=lumajang returns 5 servers (incl. ours 75239 + Gonet Home 54664, JSN 57263, SpeedForce 51745, NETVORA 77000); search=kudus returns 10 (incl. ours 16143). Default HK list = 10 ids {1536, 28912, 35791, 43356, 48446, 57571, 60177, 60178, 63143, 77335}.

## 3. Legacy servers API

**[VERIFIED-UNCHANGED — alive]** `https://www.speedtest.net/api/js/servers?engine=js` → **HTTP/2 200, bare JSON array, 27 servers, same 13 fields, no url2/url3/host2**. **[CHANGED — minor]** No **301 redirect today** (V52 saw 301→200; direct 200 now). Responses byte-identical with and without `-L`.

## 4. single.speedtest.net

**[VERIFIED-UNCHANGED — LIVE]** HTTP 200 (207,043 B), same `index-CdAqUtCa.js` bundle.

**[NEW — mechanism confirmed]** Inline HTML sets **`window.OOKLA.globals.hostSubdomain = "single"`**; bundle `getHostSubdomain()` prefers this over the hostname check; `SyncHostConnectionMode()` then forces mode "single" at runtime.
**[NEW]** Inline `__CLIENT_CONFIG__` on single is **identical to www except `userSession`** (egress-IP block). In particular `connections.mode` in the INLINE config is still **"multi"** on single.speedtest.net — the "single" behavior is a pure post-hydration runtime override, NOT an inline-config difference. (V52's code-path analysis thereby confirmed exactly.)

## 5. www inline `__CLIENT_CONFIG__` (engine section)

**[VERIFIED-UNCHANGED]** Every V52-recorded value identical today:
`engine:"js"`, `remoteDebugging:false`, `maxDisplayServers:20`, `requestWebLocation:true`, `automaticStageProgression:false`, `eventSkipInterval:2`, `shortTests:false`, `preferredServer:0`, `latency.maxServers:10`, `loadedLatency.enabled:true`, `jsEngine.saveType:"speedtestnet-react"` (+`saveContentType:"application/json"`), `connections:{selectionMethod:"auto",mode:"multi"}`, `stagesList:["latency","download","upload","save"]`, legacy `swf:{engine:"/engine.swf",express:"/expressInstall.swf"}` remnant. Full engine JSON saved (www and single byte-identical, sha256 9cefed5d…).

## 6. Desktop-app artifact channel — **[CHANGED: now OPEN]**

V52 status: BLOCKED. Today from this sandbox:

- `/apps/windows` page exposes **direct MSI downloads**: `https://install.speedtest.net/app/windows/latest/speedtestbyookla_x64.msi` → **HEAD 200, 56,212,480 B** (lm 2026-04-27) and `…_x86.msi` → **200, 51,969,024 B**. Windows also via MS Store 9nblggh4z1jc.
- `/apps/cli` exposes **CLI 1.3.0 artifacts** on `install.speedtest.net/app/cli/` (win64.zip **200** 1,158,798 B; macosx-universal.tgz **200** 882,760 B; linux-x86_64.tgz **200** 1,013,225 B; linux-aarch64.tgz **200**; freebsd13/14/15 pkg) + packagecloud repo scripts.
- macOS desktop app: **App Store only** (`apps.apple.com` id1153157709) — no direct .dmg channel; guessed `/app/mac|desktop|osx/…dmg` and `/app/windows/…msi` (without `/latest/`) all **403**. No directory listings (`/`, `/app/cli/`, `/app/windows/latest/` → 403; `/app/`, `/app/windows/` → 200 empty).
- **[NEW]** `/apps/clients` and `/apps/oss-cli` → **404** today; `/apps/chrome` → 301→`/apps`; `/apps/apple-tv` → 404.

## 7. Takeaways for the swarm

1. Web engine surface is **frozen**: same bundle, same SDK 3.1.3/commit b6ba2b0, same config surface, same 13 server fields, both operator servers registered and unchanged. Any behavioral drift vs V52 must come from server-side/CDN, not the web app.
2. `x-cors-token` not emitted today → engine runs with corsToken undefined; `ct` param absent from connections — matches operator-side observation that header/query injection is the only lever, and it's unused.
3. Desktop artifact channel is now **open from this sandbox** (MSI HEAD 200) — Agent investigating native/desktop engine (CLI 1.3.0, Windows app MSI last-modified 2026-04-27) can pull artifacts directly.
4. single.speedtest.net runtime override mechanism confirmed exactly (OOKLA.globals.hostSubdomain inline + SyncHostConnectionMode), inline config unchanged ("multi").
