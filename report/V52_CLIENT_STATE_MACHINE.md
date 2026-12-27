# V52 — Client State Machine (rekonstruksi berbasis bukti, CLI + Web)

**Document ID:** SSC-V52-STATEMACHINE · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §3.3, §17 PHASE 1–2
**Basis bukti:** trace runtime segar sesi ini (`artifacts/agent5-exp/cli_75239_verbose.log`, 373 baris, run resmi CLI 1.3.0.102 `-s 75239` vs node operator VPS-1, EXIT=0) · analisis statis segar kedua biner CLI (`artifacts/agent1-cli/`) · bundle web TODAY `index-CdAqUtCa.js` engine 3.1.3 (`artifacts/agent2-web/`) · capture runtime web 2026-11-26 (baseline 3 sesi penuh + 1 popup, `SpeedtestServer/docs/web-client-analysis/evidence/`) · katalog respons server dinamis 551-record (`artifacts/agent3-server/`) · V47_PROTOCOL_STATE_MACHINE.md · V47_SESSION_IDENTITY_ANALYSIS.md.
**Label klaim:** OBSERVED / VERIFIED / INFERRED / HYPOTHESIS / UNKNOWN / NOT-TESTED / BLOCKED.

---

## 1. Mesin state CLI resmi (1.2.0.84 / 1.3.0.102, Linux x86_64)

Dianker trace segar `-vvv` sesi 2026-12-27 19:49:47Z terhadap server ID 75239 (`speedtest.lumajangnetworks.my.id:8080`, satu record A `45.126.249.250`).

### S0 — Boot & config programming

| Aspek | Nilai/Perilaku | Label |
|---|---|---|
| Input | start CLI, argumen `-s/-o/-f/-v…` (1.3.0 tambah `listen`, `cpu-metrics`, `tcp-info`, `--selection-details`) | OBSERVED (options page) |
| Proses | GET `https://cli.speedtest.net/api/cli/config` via libcurl; host ter-resolve 2 alamat A (`104.17.147.22`, `104.17.148.22` — keduanya direkam `Resolved address 1/2`) | OBSERVED (trace L1–L2) |
| Output | objek config lengkap: `suite.global.engine{clientAuthToken, isUploadFirst:false, testDurationSeconds:15, threadCount:4, packetSizeBytes:32000000}`, `suite.global.dynamic{stableStop.isEnabled:true, download:{isScalingEnabled:true, maxConnections:32}}`, `suite.global.loadedLatency{enableUdp:true, enableTcp:true}`, `suite.testStage.latency.pingCount:5`, `suite.testStage.upload{isServerUploadEnabled:true, isClientPrimaryMeasureMethod:false}`, `app.{ispName,traceLevel:2,licenseKey,license.*,saveTestResultUrl:"https://results.speedtest.net/reports",resultFormat:"json"}`, `servers[]` | OBSERVED (trace L6, config API probe live 2026-12-27) |
| `-s <id>` | CLI mengambil ulang config dengan daftar difilter (`servers[]` berisi TEPAT 1 objek: id 75239) — terbukti dari trace (log `Server count: 1`) dan dari suksesnya `-s 75239` dari vantage HK meski node di Indonesia (kandidat 10 terdekat HK tidak memuat 75239) | OBSERVED |
| Identitas sesi lahir | **UUID sesi diterbitkan DI config API**: `engine.clientAuthToken` = JWT RS256 (kid `ServerTokenDev-0`, iss `ookla`, aud `ookla-server`, `data.guid="F6166C36-…"` = UUID sesi UPPERCASE, `exp=iat+180s`, claims app/version/deviceId/model/ip/ua) | OBSERVED (trace L6; VERIFIED identik model V47 §1) |
| Pesan platform | jika UA memuat token produk+versi, config menambah `message:{text:"Upgrade required: the minimum version supported is 3.6.0", priority:"warning"}`; biner mem-parse `message.text`/`message.priority` (kosakata `warning`,`fatal`) | OBSERVED live+strings; semantik `fatal` NOT-TESTED |
| Pengaruh server ukur | **NOL** — penerbit config = infrastruktur Ookla, bukan server ukur | VERIFIED (anatomi jalur) |

### S1 — Selection (5 sampel latency ke kandidat)

| Aspek | Nilai/Perilaku | Label |
|---|---|---|
| Kandidat | auto: `servers[]` 10 terdekat geoIP; manual `-s/-o`: 1 server hasil refetch; `-o` harus cocok FQDN daftar (error `Cannot find host in configuration`) | OBSERVED (strings + trace + probe) |
| Dial | 1 koneksi per kandidat ke `host:port` (8080), pin ke **alamat A pertama** yang di-resolve (1.3.0: loop resolver limit default `1` @ `0x9634e`; 1.2.0: fungsi tanpa bound — runtime tetap pin-first, bukti S1/S2 historis 3/3) | VERIFIED (disasm) + VERIFIED-prior (runtime) |
| Pesan | `HI` → `HELLO 2.11 (2.11.5) <build>\n`; `PING <ms>` ×5 → `PONG <epoch-ms>`; trace: `Ping 1..5: 65.95..66.30 ms`, `Final Ping: 65.77 ms` | OBSERVED (trace L89–L125) |
| Keluaran | server terpilih (`server selected: 75239`), latency median; `Resolved address 1: 45.126.249.250` → `Opening socket to '45.126.249.250'` (satu alamat; host node operator 1 record A) | OBSERVED (trace L83–L89) |
| Gagal seleksi | kandidat error dijatuhkan ke belakang; failover ANTAR-server hanya sebelum sesi (S3/B5 prior); penolakan mid-sesi TIDAK memindahkan server (B7/X1 prior) | VERIFIED-prior (runtime V45/V46) |

### S2 — Stage 1: latency (idle)

`Starting stage 1 of type latency` (OBSERVED). 5 sampel ping (pingCount=5) ke server terpilih; loaded-latency channel UDP (`enableUdp`) + TCP (`enableTcp`) dipersiapkan; sesi diumumkan: hello 3-token 1.3.0 (`HI <uuid> <JWT>`) / 2-token 1.2.0; `INITPLOSS` session-gated (tanpa `HI` → `ERROR`, bukti dinamis lab V52 §3.1 dan V47). Instance UUID dilihat via `SERVERID` (bukan identitas sesi). VERIFIED (V47 E1/E5 + lab V52).

### S3 — Stage 2: download

| Aspek | Nilai/Perilaku | Label |
|---|---|---|
| Alokasi worker | client-side: `threadCount=4` awal, scaling aktif sampai `maxConnections=32`; `testDurationSeconds=15`, `stableStop` aktif; `packetSizeBytes=32000000` | OBSERVED (config live + trace `total download stage duration: 13409.19 ms`) |
| Endpoint | SELURUH koneksi ke SATU IP yang di-pin (trace: satu `Opening socket to '45.126.249.250'`; result `server.ip=45.126.249.250`; nol alamat lain) | OBSERVED (trace + result JSON) |
| Protokol | NetGauge native TCP (komentar `DOWNLOAD <n>`; respons byte acak `Content-Length`-exact pada jalur HTTP); CLI: NOL permintaan HTTP pengukuran (302-research 2026-12-23) | VERIFIED-prior + VERIFIED lab |
| Byte | `total download bytes: 726117749` (≈434 Mbps efektif ke Lumajang dari HK) | OBSERVED (trace L311) |
| Pengaruh server ukur | admission (terima/tolak/putus), ukuran payload per perintah, kecepatan penyajian; TIDAK ADA pesan yang mengubah endpoint koneksi berikutnya | VERIFIED (RE-6 dinamis 551 record) |

### S4 — Stage 3: upload

Alokasi client-side (4 thread awal, scaling ≤32) ke IP yang SAMA. `isServerUploadEnabled:true, isClientPrimaryMeasureMethod:false` → metode ukur utama sisi server (perintah `UPLOAD_STATS %1% %2% %3%` ada di biner; katalog respons server memvalidasi lane `OK <n> <ms>`). Trace: `total upload bytes: 131123885`, `stage duration: 10309.24 ms`. OBSERVED (trace L323–L329). Catatan lane: `No libz support available, not compressing data.` (OBSERVED L—) dan kejadian tunggal `Loaded latency: cannot read response.: [0] Cannot read from uninitialized socket.` (OBSERVED; quirk loaded-latency, tidak abort).

### S5 — Result & save

`final result - serverid: 75239 ping: 66 download: 490879 upload: 106567`; `latency 66ms jitter: 0.18ms packet loss 5.17%`; `HTTP request (effective url: https://results.speedtest.net/reports) completed with response code 200`. `result.id = f6166c36-2208-4c4e-80f8-5b2cf84e137f` (lowercase) **== `data.guid` JWT** (UPPERCASE) — model identitas V47 ter-reproduksi segar. OBSERVED (trace + result JSON).

### Diagram transisi (CLI)

```
S0 config(10 kandidat|server_ids)
   └─JWT+guid lahir (Ookla API) ─→ S1 ping kandidat (pin A pertama per host)
        └─→ S2 latency stage (hello 3-token; INITPLOSS)
              └─→ S3 download (≤32 koneksi, 1 IP, 15 s)
                    └─→ S4 upload (sama IP; UPLOAD_STATS remote)
                          └─→ S5 save → results.speedtest.net (publish by default)
Gagal mid-sesi → retry server SAMA (B7) → budget habis → EXIT=2 (prior VERIFIED)
```

## 2. Mesin state Web client resmi (speedtestJsEngine 3.1.3, commit b6ba2b05 — VERIFIED unchanged TODAY)

```
W0 GET /api/js/config-sdk?engine=js&limit=10&https_functional=true  (Ookla API)
    └─ serverList 10 kandidat (13 field; TANPA url2/url3 — VERIFIED)
        └─→ W1 SELEKSI: 10 WSS paralel (wss://host:8080/ws)
             HI [guid] / GETIP / CAPABILITIES / PING ×5 → sort median latency
             (CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS — SERVER_HOST_AUTH inert di web: 0 kemunculan)
        └─→ W2 LATENCY stage: WSS ke winner, 10 sampel; PING berlanjut selama DL+UL (loaded latency)
        └─→ W3 DOWNLOAD: pool XHR round-robin atas 4 server pertama daftar sorted
             (download.connectionStrategies {type:"round-robin", numServers:4});
             per koneksi baru: GET /hello?guid=&nocache= lalu GET /download?size=N (adaptif 25 MB→);
             cap efektif 24 XHR total / 6 per-server; fallback per-server xhr→ws jika versi <2.5;
             SATU guid sesi untuk SEMUA server (guid= & nocache= di setiap XHR; HI <guid> di WS)
        └─→ W4 UPLOAD: SEMUA POST /upload + koneksi UPLOAD_STATS (WSS /ws) HANYA ke servers[0]
             (this.server = this.servers[0]; single-server strategy ter-inherit dari sampling — VERIFIED kode)
        └─→ W5 SAVE: POST /api/results.php — payload memuat connections.download[] per-serverId,
             servers.download[] + servers.upload[] byte attribution, guid, serverSelectionGuid
```
Sumber label: VERIFIED (kode bundle TODAY + capture 2026-11-26 3 sesi runtime: 1 auto = 4 server download 158 POST upload hanya ke 1 winner, GUID `260ca42b…` lintas 3+ host; 2 manual = single-server semua stage). `single.speedtest.net` memaksa mode koneksi tunggal (HOST_SUBDOMAIN_SINGLE) — OBSERVED; run penuhnya NOT-TESTED.

## 3. Matriks pengaruh per state (siapa mengendalikan apa)

| State | Keputusan client | Yang bisa dipengaruhi server ukur (operator) | Yang dikendalikan Ookla-platform |
|---|---|---|---|
| S0/W0 | fetch config | — | seluruh config, JWT/guid, servers[], message.text/priority |
| S1/W1 | kandidat, ping, sort | menerima/menolak koneksi (fail-fast, admission gate), latensi nyata PONG | daftar kandidat, limit=10, https_functional |
| S2/W2 | hello sesi, jumlah sampel | jawab HELLO/PONG; admission; (web) version → fallback protokol per-server | pingCount/numSamples |
| S3/W3 | jumlah koneksi, ukuran pesan, (web) 4 server round-robin | kecepatan penyajian, ukuran chunk, putus koneksi | threadCount/maxConnections/strategi D5 (absent), maxServers |
| S4/W4 | jumlah koneksi, ukuran blob | menerima upload, stream UPLOAD_STATS, `size=N` (TIDAK diparse web), admission | isServerUploadEnabled (CLI), capabilitas UPLOAD_STATS |
| S5/W5 | publish hasil | — | saveTestResultUrl, results.php, resultid |

**Tidak ada satu pun state di mana server ukur dapat mengubah TUJUAN koneksi client berikutnya.** VERIFIED (RE-6 dinamis 551 record + absennya parser endpoint di kedua biner CLI + nol `getResponseHeader`/`Location` di engine web).

## 4. Unknown yang tersisa (jujur)

1. Semantik `message.priority=fatal` (apakah CLI abort) — NOT-TESTED (mensimulasikan config API = manipulasi lingkungan uji).
2. Runtime multi-A klien 1.2.0 dari vantage ini — tertutup oleh S1/S2 historis (3/3 pin-first); perbedaan statis 1.2.0 (fungsi resolver tanpa bound) tercatat sebagai REFINED, bukan pembuka.
3. Jalur terenkripsi penuh (TLS NetGauge) pada sesi produksi nyata — byte-level ter-VERIFIED identik di lab (plain==TLS), live capture terpasang key NOT-TESTED (butuh terminasi TLS di node milik operator; instrumen sudah ada di fleet).
4. Klien mobile/desktop resmi — BLOCKED (tidak ada kanal artefak yang sah dari sandbox).
5. Engine web >3.1.3 (konsumsi `clientAuth{token}` yang kini muncul di config-sdk tapi diabaikan 3.1.3) — WATCH.
