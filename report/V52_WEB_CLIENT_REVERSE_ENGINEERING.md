# V52 — Web Client Reverse Engineering (Agent 2)

Tanggal: 2026-12-27 (fresh bundle + API probes). Mandat: re-verifikasi temuan 2026-11-26 pada bundle
TODAY, jawab pertanyaan terbuka V52 (upload multi-server?; apakah ada field respons SERVER yang membawa
endpoint/URL/host; perilaku yang digerakkan respons server). Label klaim: OBSERVED / VERIFIED /
INFERRED / HYPOTHESIS / UNKNOWN / NOT-TESTED / BLOCKED.

Artifacts Agent 2: `/home/z/my-project/work/v52/artifacts/agent2-web/`
- `index-CdAqUtCa.js` (bundle asli, 4.389.702 B, sha256 3d1f6c24…939d), `index-CdAqUtCa.beauty.js`
  (beautified 238.032 baris), `en-BKDOquaK.js`, `homepage.html`, `single_homepage.html`
- `static_mining_code_fragments.md` (semua fragmen kode penting + nomor baris beautified)
- `INVENTORY_and_API_probes.md` (inventaris + hasil probe API + sha256)
- `api_configsdk_limit10.json`, `api_configsdk_surabaya.json`, `api_configsdk_lumajang.json`,
  `api_configsdk_kudus.json`, `api_configsdk_serverids_operator.json`, `api_servers_legacy.json`

Baseline pembanding: `docs/WEB_CLIENT_REVERSE_ENGINEERING_2026-11-26.md` + evidence-nya.

## 1. Metode

1. **Statis** — VERIFIED: `curl https://www.speedtest.net/` (UA browser normal) → bundle utama
   `https://r.cdnst.net/assets/index-CdAqUtCa.js` (nama file BARU vs `index-CUbMX1WR.js` 2026-11-26),
   diunduh, sha256 dicatat, dibeautify (`npx js-beautify`), ditambang per keyword
   (`connectionStrategies`, `remapServerObject`, `corsToken`, `SERVER_HOST_AUTH`, `guid`,
   `selectionMethod`, `mode`, `redirect/Location`, dll) dengan rg + baca konteks.
2. **Probe API** — OBSERVED: `config-sdk` (limit=10, search=Surabaya/lumajang/Kudus, server_ids
   operator), legacy `/api/js/servers`, via curl; response disimpan verbatim.
3. **Dinamis** — NOT-TESTED: versi engine TIDAK berubah (lihat §2) dan pertanyaan upload terjawab
   decisively oleh kode statis (§6), jadi run browser penuh (~1 GB) tidak diperlukan sesuai mandat.

## 2. Engine versi TODAY

- **VERIFIED**: bundle TODAY membawa `speedtestJsEngine` SDK **3.1.3**, commit
  **`b6ba2b05ea0c405913ffdb8982221159e4ea3b59`** — persis sama dengan baseline 2026-11-26
  (`{app:{sdk:{commit:"b6ba2b05…",version:"3.1.3"}}}`). Nama file bundle berubah
  (Cu…→CdAqUtCa) karena rebuild app wrapper (React/webpack), bukan karena engine berubah.
- Implikasi: seluruh temuan engine 2026-11-26 tetap berlaku; mining ulang di bawah mengonfirmasi
  angka-angka default identik (VERIFIED, fragmen §1 static_mining_code_fragments.md).

## 3. Default engine TODAY (VERIFIED, baris beautified 84856–84993)

| Bagian | Nilai | Status |
|---|---|---|
| `latency.maxServers` | 10 | VERIFIED |
| `sampling.connectionStrategies` | `{default:"single-server"}` | VERIFIED |
| `download.connectionStrategies` | `{default:{type:"round-robin", numServers:4}}` | VERIFIED |
| `upload.connectionStrategies` | **TIDAK ADA** — `upload:{bufferLengthMillis:1000}` saja; strategi upload diwarisi dari bagian `sampling` ⇒ `{default:"single-server"}` | VERIFIED (struktur config §6) |
| `throughput.*` | xhr, 15 s, numInitialConnections 4, maxConnections 32/32, messageLengthMillis 1000, start/min/max 100k/50k/1M | VERIFIED |
| `loadedLatency.*` | SDK default `enabled:false`; runtime www meng-override `enabled:true` via `__CLIENT_CONFIG__.engine` | VERIFIED |
| `connectionProtocols.xhr` | responseType arraybuffer; download 24 conn/25 MB/5 s; upload withRemoteStats 25 MB/5 s | VERIFIED |
| `browsers` | firefox→download xhr; edge→upload {numInitialConnections:1, ws} | VERIFIED |

## 4. remapServerObject — field server yang dikonsumsi (VERIFIED)

```js
remapServerObject = ne => (ne.hostname && ne.port) || ([ne.hostname, ne.port] = parseServerHost(ne)),
  remapValuesByKey({ id: parseInt10 }, remapKeys({ https_functional: "httpsFunctional" }, ne))
```
- Field API TODAY (OBSERVED, api_configsdk_limit10.json): `url, lat, lon, distance, name, country,
  cc, sponsor, id, preferred, isp_id, https_functional, host` — **13 field, identik dengan baseline**.
- `url2` / `url3` / `host2` / `ipv6` / alternate: **TIDAK ADA** di response API hari ini dan **0
  kemunculan** di seluruh bundle (`rg -c 'url2|url3'` → NONE) — VERIFIED.
- Semua field selain 3 remap di atas diteruskan apa adanya (pass-through); field `url` (legacy
  upload.php) dibawa di objek tapi **tidak pernah dipakai untuk koneksi** — semua koneksi dibangun
  dari `host` → `hostname`+`port` (default 8080).

## 5. corsToken (VERIFIED)

- `x-cors-token` HANYA dibaca dari **response API speedtest.net** `GET /api/js/config-sdk`
  (`getTestConfig`, baris 95465: `corsToken: le.headers?.["x-cors-token"]`), lalu disimpan
  `_findServers` (`We && (this.corsToken = We)`).
- Pemakaian: WS `…/ws?ct=<token>` (104997) dan setiap XHR `…&ct=<token>` (115223).
- **Koneksi XHR ke measurement server TIDAK membaca response header sama sekali** — class koneksi
  XHR (115203–115299) hanya memasang listener `readystatechange, progress, abort, error, timeout,
  load`; tidak ada `getResponseHeader` di seluruh jalur engine (VERIFIED). ⇒ server pengukuran
  TIDAK bisa menyuntikkan corsToken (atau header lain) ke client.
- Run anonim hari ini: response config-sdk **tanpa** header `x-cors-token` (OBSERVED,
  api_configsdk_headers.txt) ⇒ tidak ada `ct=` pada koneksi (konsisten baseline).
- BARU vs baseline: response config-sdk kini punya top-level `clientAuth{token: JWT aud="ookla-server"}`
  dan `guid` (OBSERVED). Engine 3.1.3 membacanya di getTestConfig tapi **mengabaikannya**
  (destructure `_findServers` hanya mengambil corsToken/serverList/geoIpLocation/ispName) — VERIFIED.

## 6. Verdict UPLOAD multi-server — **TIDAK MUNGKIN (di engine 3.1.3, tanpa modifikasi)**

Rantai bukti kode (semua VERIFIED, fragmen §4–§5 static_mining_code_fragments.md):

1. Struktur config: section upload (`upload:{bufferLengthMillis:1e3}`) **tidak punya
   `connectionStrategies`** ⇒ upload stage mewarisi `sampling.connectionStrategies =
   {default:"single-server"}` (urutan merge `applyConfigSectionsTo`: sampling→throughput→upload;
   download punya override round-robin, upload tidak).
2. Class single-server strategy = kelas round-robin yang sama dengan `numServers` dipaksa 1
   (`{numServers:1}`, baris 115394–115398) ⇒ iterator hanya atas `servers.slice(0,1)`.
3. Upload stage secara eksplisit men-pin server:
   ```js
   start(...de) { super.start(...de), this.server = this.servers[0]; … }   // baris 116157
   ```
4. Koneksi UPLOAD_STATS (WSS / XHR `/upload-stats`) juga dibuat untuk server yang sama itu:
   ```js
   getMinReadyConnections() { … new Map([[new Spec({
     protocol:"ws", serverId:this.server.id, host:this.server.hostname,
     port:this.server.port, handlerType:"upload-stats", …}), 1]]) }        // baris 116202–116213
   ```
5. Server upload = elemen PERTAMA daftar server stage (`this.servers` = sortedServers hasil
   seleksi, urutan latency menaik; atau satu-satunya server saat manual). Ditambah penanda
   `selectionMethod !== "auto"` memaksa `{default:"single-server"}` untuk SEMUA stage (baris 89417).

⇒ **Semua byte upload + stream UPLOAD_STATS hanya pergi ke SATU server (pemenang latency)** pada
klien resmi www.speedtest.net mode auto maupun manual. Tidak ada jalur kode multi-server untuk
upload di 3.1.3. Konfigurasi `upload.connectionStrategies` pun (bila di-override) tetap hanya
menggeser strategi di atas daftar yang sama — dan override itu bukan bagian surface resmi (§9).

## 7. Spesifikasi mekanisme download multi-server (VERIFIED)

- **Berapa server**: 4 (`download.connectionStrategies.default.numServers = 4`).
- **Server yang mana**: 4 pertama dari daftar `servers` yang diteruskan engine ke stage download —
  yaitu `sortedServers` (kandidat `latency.maxServers=10` terdekat hasil `sortServers`, urut
  latency menaik, server error ditaruh belakang). Jika app memulai auto dengan `preferredServer`
  id, server itu DIPINDAH KE DEPAN daftar (wrapper `startTest`, baris 116754–116756) sehingga
  ikut terpilih di 4 besar.
- **Urutan pembagian koneksi**: round-robin murni — iterator melingkar atas 4 server
  (`serversIterator.next()`), satu koneksi baru per server secara bergantian; koneksi awal
  `numInitialConnections: 4` (1 per server), scaling mengikuti bandwidth
  (`speed/750000`, maks efektif XHR **24 total / 6 per server** — `connectionProtocols.xhr.download.maxConnections:24`
  menimpa `xhr.throughput.{maxConnections:6, maxConnectionsPerServer:6}`; 4 server × 6 = 24).
- **Fallback per server**: `connectionKey` menurunkan protocol per-server `xhr→ws` bila versi
  server < 2.5 (baris 105247).
- **Attribution**: setiap sample progress membawa `serverId: connection.serverId` +
  `socketId`; hasil stage: `servers: calculator.getServerStats(this.servers)` dan
  `connections: pool.getConnectionStats(...)` (per koneksi: bytes, openedAt, readyAt, closedAt,
  closedReason) → payload save `connections.download[]` — VERIFIED (kode 115622/115742/105780–105792).
- **GUID**: SATU session GUID (uuid4, dari `EngineApi.startTest(list, guid)`, atau dibuat sendiri)
  dipakai untuk SEMUA koneksi ke SEMUA server: `HI <guid>` (WS) dan `params.guid` + `nocache`
  pada tiap XHR (`/hello`, `/download`, `/upload`), plus `serverSelectionGuid` terpisah
  (uuid4 per percobaan sortServers) yang masuk payload — VERIFIED (baris 100285, 100147, 92818, 92760).
- Mode **manual** (`selectionMethod:"manual"`): stage base memaksa
  `connectionStrategies={default:"single-server"}` (baris 89417) ⇒ download juga 1 server
  (konsisten dengan 2 run manual baseline).

## 8. Tabel "server-response control points di web client"

Apa pun yang berasal dari RESPONS SERVER PENGUKURAN dan efeknya ke client (semua VERIFIED):

| Pesan/field dari server | Perilaku client yang dipicu | Bukti (baris beautified) |
|---|---|---|
| `HELLO <ver> (<ver2>) <build>` (WS) / body `/hello` (XHR, regex case-insensitive `/^HELLO …$/i`) | `setServerVersion(host, ver, build)` → disimpan di objek server; efek hanya: (a) fallback protocol xhr→ws server itu bila <2.5; (b) izin UPLOAD_STATS bila ws & >2.7.0 | 89667, 92787, 89496, 89419, 116159 |
| `YOURIP <ip>` / body `/getip` | `setClientAddress(ip)` → masuk result (clientip) | 89667, 92792 |
| `CAPABILITIES <list>` / body `/capabilities` | `setServerCapabilities(host, split(" "))` → objek; satu-satunya capability yang pernah dicek: `"UPLOAD_STATS"` (mengaktifkan pengukuran upload remote + koneksi upload-stats) | 89667, 92795, 89504–89512, 116159 |
| `PONG <epoch>` | sampel latency (RTT); jika HELLO belum terlihat, versi diasumsikan "2.3" | 89667 |
| stream `UPLOAD_STATS` JSON `{"b","e","i","t"}` (WS frame / XHR /upload-stats NDJSON) | delta byte `b`, elapsed `e`, index `i`; `t` harus `"u"`; selain itu diabaikan | 115813–115827 |
| body respons upload (`size=N\n`) | **TIDAK diparse** — byte upload dihitung dari upload progress event + ukuran request | 115724–115737 |
| `PING` terus-menerus (loaded latency) | sampel bufferbloat via koneksi WSS latency | 89634, 105620–105627 |
| Header respons XHR server mana pun | **TIDAK ADA yang dibaca** (tidak ada getResponseHeader di engine) | 115287–115299 |

**Tidak ada pesan/field respons server yang membawa endpoint/host/URL/port.** Pencarian
`Location`, `redirect`, `endpoint`, `url`/`host` di jalur respons engine: nihil (yang ada hanya
library AWS-Cognito/axios yang tak berhubungan) — VERIFIED. Fallback `fallbacks.push({protocol:"ws",
host: server.hostname, port: server.port})` pun bersumber dari **objek server (API)**, bukan dari
respons server (105641–105644).

## 9. window.ENV / surface konfigurasi (tanpa modifikasi client)

Surface yang SAH ada di engine/app (VERIFIED, fragmen §13):
- **SDK settings `override()`** (`EngineApi.configure/addConfigOverrides/setConnectionConfigs`) —
  lodash-merge tanpa filter; daftar kunci terdokumentasi (modul 114759): `apiKey,
  automaticStageProgression, saveResults, sdkBaseUrl, shortTests, stagesList, sampling.*, latency.*,
  throughput.*, download.*, upload.*, serverSelection.maxAttempts`. Catat: `connectionStrategies`
  TIDAK masuk daftar terdokumentasi (teknisnya bisa masuk via merge, tapi itu bukan surface resmi).
- **`window.ENV`**: hanya `"test"` → host `ws://localhost:8080` (dev). Di www: unset.
- **`?engine=js|mock`** URL param (configure, baris 114464–114467).
- **Lisensi custom install**: `settings.apiKey` + `sdkBaseUrl` (default
  `http://customer-subdomain.speedtestcustom.com`, suffix wajib `.speedtestcustom.com`) →
  `getUrl()` memindahkan SEMUA call API (`/api/js/config-sdk`, `validate-api-key`, savePath) ke
  `sdkBaseUrl` dengan `?api_key=`. Inilah jalur resmi "custom server list" milik Ookla (embed/
  custom install), BUKAN sesuatu yang bisa dipakai di www.speedtest.net tanpa credentials.
- **App `window.__CLIENT_CONFIG__`** (inline di HTML): bagian `engine` di-merge penuh ke engine
  (loadedLatency.enabled=true, automaticStageProgression=false, requestWebLocation=true,
  latency.maxServers=10, connections{mode,selectionMethod}, preferredServer, stagesList,
  jsEngine.saveType "speedtestnet-react") — OBSERVED hari ini di www.
- **BARU (temuan vs baseline): mode koneksi "single"** — `HOST_SUBDOMAIN_SINGLE = "single"`:
  host **`single.speedtest.net`** (LIVE hari ini, HTTP 200, bundle sama) memaksa
  `connectionMode="single"` ⇒ `setSingleConnectionTest(download|upload)` →
  `numInitialConnections=1, maxConnections=1, connectionStrategies={default:"single-server"}`
  (baris 116645–116651, 116823, 114442–114445, 235048–235055). Sumber mode: config
  `connections.mode` atau subdomain host (`window.OOKLA.globals.hostSubdomain` atau label
  subdomain pertama). Di www: `mode:"multi"` (default round-robin). Efek runtime di host
  `single.speedtest.net` = INFERRED dari jalur kode ini (host LIVE terverifikasi; tidak diuji
  dengan run penuh).
- Yang TIDAK ada surface-nya: mengubah jumlah server download (numServers) untuk pengunjung www
  resmi; mengarahkan client ke host di luar daftar API; upload multi-server. Semua itu butuh
  patch bundle atau kontrol daftar server di sisi Ookla — VERIFIED (negative finding).

## 10. Node operator di API (OBSERVED)

| id | sponsor | host API | https_functional | isp_id | lat/lon |
|---|---|---|---|---|---|
| **75239** | LUMAJANG NETWORKS | `speedtest.lumajangnetworks.my.id:8080` | 1 | 317967 | -8.1304, 113.2240 |
| **16143** | AN . NET | `kudus.an-group.my.id:8080` | 1 | 316445 | -6.8073, 110.8414 |

- Keduanya muncul di `config-sdk?search=lumajang` (4 hasil) dan `search=Kudus` (11 hasil), serta
  bisa diambil langsung `server_ids=75239,16143`. Keduanya host sponsor sendiri (bukan
  `.prod.hosts.ooklaserver.net`) dan `https_functional=1`.
- Legacy `/api/js/servers` (https + UA browser): masih aktif, array polos, field sama,
  **tanpa url2/url3** (OBSERVED; http polos kini 301/403 Cloudflare bila UA minimal — quirk probe).

## 11. Apa yang TIDAK dapat dipengaruhi server (untuk desain swarm)

1. Pilihan host/port koneksi berikutnya — 100% dari daftar API (`host` field), bukan dari respons
   server pengukuran (VERIFIED §8).
2. GUID session / serverSelectionGuid — dibuat client (uuid), tidak di-set server.
3. corsToken — hanya dari API Ookla, bukan dari server pengukuran.
4. Jumlah & distribusi server download (4 round-robin) — setting client; respons server tidak
   mengubahnya (versi <2.5 hanya menggeser protocol koneksi ke server itu, bukan host).
5. Upload tetap 1 server (pemenang latency) — tidak ada pesan server yang memindahkannya.
6. Capability `UPLOAD_STATS` hanya mengubah CARA mengukur upload (remote stats), bukan TUJUAN.
7. `SERVER_HOST_AUTH` — string TIDAK ADA di bundle; capability di simpan tapi tidak pernah
   dicek engine web ⇒ tidak berefek apa pun ke web client (VERIFIED, 0 kemunculan).
8. Attribution byte per server & payload save — dibangun client dari sample ber-`serverId`;
   server tidak bisa "menyerahkan" byte-nya ke server lain.

## 12. Implikasi untuk G3 (swarm melayani client resmi tanpa modifikasi) — INFERRED

- Download ≥2 VPS: MUNGKIN secara natural — client auto sendiri menyebarkan download round-robin
  ke 4 server terdekat (syarat: node-node swarm muncul di `config-sdk` sebagai kandidat
  `latency.maxServers=10` terdekat klien, https_functional=1, CORS benar, HELLO/capabilities benar).
  4 slot diisi 4 entri latency-terkecil; dua node operator yang terdaftar hari ini (75239, 16143)
  bisa menempati 2 slot bila geoIP klien dekat keduanya.
- Upload: TIDAK bisa multi-server di client resmi 3.1.3 (§6). Payload upload hanya akan datang ke
  satu node (latency-winner). Menjangkau ≥2 VPS untuk upload menuntut klien yang mengizinkan
  multi-server upload (bukan www resmi 3.1.3) atau perubahan mandatori (di luar G3).
- Tidak ada mekanisme redirect/endpoint-injection dari sisi server (§8) — server tidak bisa
  "membantu" memindahkan klien ke host lain; satu-satunya kendali ada di daftar server API.

## 13. Yang BENAR-BENAR BARU vs baseline 2026-11-26

1. **`single.speedtest.net` mode koneksi tunggal** (HOST_SUBDOMAIN_SINGLE + SyncHostConnectionMode
   + setSingleConnectionTest) — tidak terdokumentasi di baseline. (VERIFIED)
2. **Field top-level `clientAuth{token}` + `guid` pada response config-sdk** — baseline tidak
   mencatatnya; engine 3.1.3 mengabaikan keduanya. (OBSERVED)
3. Wrapper kini men-set `connections.mode` ("multi"/"single") dan membaca `__CLIENT_CONFIG__` —
   baseline tidak menyebut mode ini. (VERIFIED + OBSERVED)
4. Detail upload yang kini terbukti eksplisit di kode: `this.server = this.servers[0]` pinning
   dan spesifikasi koneksi upload-stats (banding: baseline hanya "teramati 1 server"). (VERIFIED)
5. Quirk: legacy API `http://` kini 301/403 untuk UA minimal (baseline tidak). (OBSERVED)

## 14. Status item mandat

| Item | Status |
|---|---|
| 1 Fresh bundle + versi/commit | DONE — VERIFIED 3.1.3 / b6ba2b05 (unchanged) |
| 2a Default engine | DONE — VERIFIED |
| 2b remapServerObject | DONE — VERIFIED (13 field, tanpa url2/url3) |
| 2c corsToken | DONE — VERIFIED (hanya API Ookla; header XHR server tak dibaca) |
| 2d SERVER_HOST_AUTH | DONE — VERIFIED inert (0 kemunculan) |
| 2e Pemilihan server upload | DONE — VERIFIED single winner + UPLOAD_STATS ke server sama |
| 2f GUID | DONE — VERIFIED 1 guid lintas server/stage + serverSelectionGuid terpisah |
| 2g Endpoint dari respons server | DONE — VERIFIED TIDAK ADA |
| 2h window.ENV/surface config | DONE — VERIFIED (lihat §9) |
| 3 Probe API + node operator | DONE — OBSERVED (ID 75239 & 16143; tanpa url2/url3) |
| 4 Run dinamis | NOT-TESTED — versi engine tak berubah; statis decisive; hemat ~1 GB sesuai mandat |
