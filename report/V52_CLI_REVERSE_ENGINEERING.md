# V52 — CLI Reverse Engineering (Agent 1): verifikasi ulang independen closure links + perburuan control point sisi-server

**Tanggal:** 2026-12-27 · **Mandat:** V52 · **Task ID:** 1
**Objek:** Speedtest CLI resmi Ookla 1.2.0.84 & 1.3.0.102 (Linux x86_64) + biner referensi OoklaServer 2.11.5.2.
**Metode riset:** read-only — strings/objdump/readelf pada biner ter-pin, probe HTTP pasif terhadap endpoint publik Ookla. **NOL** full speedtest run dijalankan (hasil publish by default — hard constraint dipegang), nol modifikasi di luar `work/v52/`, nol kredensial di berkas.
**Semantik label:** OBSERVED (teramati langsung) · VERIFIED (dibuktikan ulang primer) · INFERRED (simpulan dari bukti) · HYPOTHESIS · UNKNOWN · NOT-TESTED · BLOCKED.

---

## 1. Metode

1. **Inventarisasi & verifikasi pin:** tarball CLI 1.2.0 dari workspace diekstrak; sha256 dihitung untuk tarball+biner; download segar CLI 1.3.0 dari `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz` + tebakan versi baru (1.3.1/1.4.0/1.5.0/2.0.0); semua respons HTTP dicatat.
2. **Sweep statik:** `strings -t x -n 4` penuh kedua biner (20.421 / 16.384 baris) + `objdump -d` penuh (496.961 / 388.340 baris) + verifikasi `nm` (keduanya stripped, nol simbol). Pencarian terprogramatik per kategori (multi-server engine, address handling, protokol, config URL, resolver, env var). Binernya stripped, tetapi RTTI C++ (`N5Ookla...`) selamat di .rodata dan menjadi penanda kelas utama.
3. **Probe live pasif:** `curl` ke `https://cli.speedtest.net/api/cli/config` (7 varian UA), legacy `www.speedtest.net/api/js/servers?engine=js` (+`engine=ookla`), `www.speedtest.net/api/v2/servers` (404). Respons disimpan utuh.
4. **Rekonsiliasi:** klaim V40 (dialpath/emission) & KESIMPULAN-FINAL dipetakan terhadap temuan sendiri; tabel CONFIRMED/PARTIAL/COULD-NOT-VERIFY.
5. Semua artefak di `work/v52/artifacts/agent1-cli/` (EVIDENCE-INVENTORY.md, STATIC-SWEEP-FINDINGS.md, RECONCILIATION-PRIOR-CLAIMS.md, strings-*.txt, disasm-*.txt, live-probe/*.json, downloads/, extract/).

## 2. Inventaris biner + hash

| Item | sha256 | Pin proyek | Status |
|---|---|---|---|
| Tarball 1.2.0 x86_64 | `5690596c54ff…d5cfeeb7` | `5690596c…` | **VERIFIED** |
| Biner `speedtest` 1.2.0.84 | `31f1124c5ab8…75453c051` | `31f1124c…` | **VERIFIED** |
| Biner `speedtest` 1.3.0.102 (fresh dl) | `84645c4e3daa…f1b63442f` | `84645c4e…` | **VERIFIED** |
| Tarball 1.3.0 (fresh dl, e0ab…) | `e0ab79b6…ca055a7d` | — | OBSERVED |
| OoklaServer-linux-x86_64 | `f19e5ed240dc…8d92f027a` | `f19e5ed2…` | **VERIFIED** |

`--version`: 1.2.0.84 (`ea6b6773cf`) dan 1.3.0.102 (`bcc05cbb15`) — OBSERVED.
Tipe biner: 1.2.0 = ELF64 static **non-PIE** stripped (vaddr = file-offset + 0x400000); 1.3.0 = ELF64 **static-PIE** stripped; OoklaServer = static-PIE stripped. OBSERVED.

**Probe kanal download:** 1.3.0 = **HTTP 200** (tarball valid; dari vantage ini TIDAK 403 — sesi sebelumnya melihat 403 dari vantage mereka; perbedaan vantage adalah temuan tersendiri). 1.3.1 / 1.4.0 / 1.5.0 / 2.0.0 = **HTTP 403** dengan body XML S3 `AccessDenied` (artinya objek tidak dipublikasikan, bukan geoblok halaman HTML). Kesimpulan: **1.3.0.102 tetap versi terbaru yang dipublikasikan** — CONFIRMED (V40-9 diulang, subset versi). Tidak ada CLI versi baru yang bisa dianalisis; "NEW VERSION" tidak ada.

## 3. Temuan per tugas

### 3.1 Multi-server engine (kunci D5) — OBSERVED di biner, ABSENT di config live
- Parser `connectionStrategies` lengkap ada di **kedua** biner: kunci `connectionStrategies` (1.2.0 file-0x1d5bf6; 1.3.0 0x1a04a8), validasi scope (`initial`/`scaled`; 1.3.0 tambah kosakata reconnect + `failed-exceeds-scaled`), tipe `single-server`/`round-robin`/`skip`/`same-server`, parameter `numServers`, dan (khusus 1.3.0) `firstServerIndex` + `reconnectionStrategy`. RTTI kelas: `Ookla::Config::{ConnectionStrategy, LookupConnectionStrategy, SingleServerConnectionStrategy, RoundRobinConnectionStrategy, SameServerConnectionStrategy}`. String pengunci: "Connection strategy 'same-server' is only valid for the reconnect scope", "SameServerConnectionStrategy may only be used to reconnect". OBSERVED.
- Changelog resmi 1.2.0 (2022-07-27): "Added experimental support for multi-server testing" → mesin multi-server ADA sejak 1.2.0. OBSERVED.
- **Config live 2026-12-27 TIDAK mengirim kunci tersebut sama sekali** (connectionStrategies/connectionStrategy/serverCount/firstServerIndex/reconnectionStrategy/serverHTTPFallback = absent; `flat JSON` dicek programatik). Engine berjalan default `single-server`. OBSERVED.
- Makna `serverCount`/`maxConcurrency`/`latencyMethod` berada di konteks parser **LoadedLatency** (setelah string "LoadedLatency config json parsing failed.") — bukan jumlah server transfer. INFERRED.

### 3.2 Address/endpoint handling — tidak ada kanal endpoint alternatif
- `url2/url3/host2/host3/alternate/candidates/addressLimit/dialCandidates/maxAddresses/candidateCount/endpoints`: **ABSENT di kedua biner** (grep programatik, nol hit). OBSERVED-absent.
- Resolver klien: 1.2.0 `getaddrinfo()` thread; 1.3.0 penuh: DoH (`Could not DoH-resolve`, `DoH A:`, `DoH AAAA:`, `[DoH] error creating addrinfo`), cache negatif per-family, re-queue AF_UNSPEC, HAPPY-EYEBALLS (hanya 1.3.0). OBSERVED.
- **Verifikasi ulang klaim resolver-limit 1.3.0 (V40-4):** instruksi `movl $0x1,-0x388(%rbp)` tepat di **0x9634e** — VERIFIED. Override: `cmpb $0x0,0x9d(%rbx)` (0x9635d) → `mov 0x98(%rbx),%eax` (0x96366) → limit bisa dinaikkan oleh objek config (u32@+0x98, gated bool@+0x9d) — VERIFIED. Kepala loop 0x96382–0x96388 membandingkan counter vs limit, `jle 0x96fa8` keluar → hanya `limit` (default 1) alamat yang diproses — VERIFIED struktur; semantik "hanya 1 alamat masuk mesin dial" INFERRED-kuat. RTTI `Ookla::DnsQueryRecorder` ada (0x18fd60) — PARTIAL: jalur "daftar penuh tetap direkam" tidak terlihat dari fungsi ini (log `Resolved address %d: %s` justru berada di dalam loop ter-limit).
- **Perbedaan versi BARU:** fungsi padanan 1.2.0 (0x492420, counter `movl $0x1` @0x49243e hanya indeks log `incl` @0x4925ce) TIDAK memiliki bound limit dan hanya menerima 1 argumen (tanpa objek config) → **1.2.0 mengumumkan seluruh addrinfo list**. Limit-1 adalah fitur 1.3.0, bukan properti generik CLI. VERIFIED. Implikasi G3: bahkan multi-A pada hostname registrasi sendiri hanya relevan untuk 1.3.0; di 1.2.0 semantik multi-alamat harus dibuktikan dinamis (NOT-TESTED).

### 3.3 Protokol — OBSERVED
Kedua biner: `HI` (raw string di rodata), `Protocol error: Did not receive HELLO; input:%s result:%s key:%s`, `PING `, `DOWNLOAD `, `UPLOAD `, `GETIP`/`YOURIP` (+`Failed parse ip response: %s [%s]`), `CAPABILITIES` (jalur kirim), `UPLOAD_STATS %1% %2% %3%`, `PLOSS`/`INITPLOSS` + UDP `ME/LOSS/RECV`, `TRACEROUTE `+` CONFIG `, `Loaded latency: Hello handshake failed with the server`. `QUIT`/`BYE`/`extcredentials`/`jwt`: ABSENT. `clientAuthToken`: hanya 1.3.0 (0x1a17c1). AES terenkripsi-hello: RTTI `Ookla::AESEncryptor`/`CommandEncryptor` ada di 1.2.0 (konsisten perilaku belajar-terenkripsi yang teramati kampanye sebelumnya).
- `SERVER_HOST_AUTH`: **ABSENT di 1.3.0** (VERIFIED); di 1.2.0 hadir 1× string dengan **tepat satu pointer** di data (file 0x269340 → vaddr 0x669340) dan **nol referensi kode** (grep disasm 0x669 = 0) → tabel pointer tak-teregolasi. **Klaim V40-3 CONFIRMED**: tidak ada versi klien yang mem-parse flag kapabilitas server. Tabel emisi OoklaServer = `CAPABILITIES ` + `{SERVER_HOST_AUTH, UPLOAD_STATS}` (string 0xc056d9/0xc056ea) — OBSERVED.

### 3.4 Config/endpoint URLs & opsi — OBSERVED
- Endpoint hanya: `https://cli.speedtest.net/api/cli/config` (1.2.0 0x1c66df; 1.3.0 0x19b85d), `http://www.speedtest.net/api/embed/api.php` (fallback save legacy), `www.speedtest.net`. `install.speedtest.net` tidak ada di biner (hanya kanal download).
- Kunci `app.*` yang diparse: traceLevel, customerName, ispName, licenseKey, saveTestResultUrl, resultFormat, gdpr.message/acceptTimeout, license.message/version, identifier/version/build/platform; plus `message.text`/`message.priority` (nilai `warning`, **`fatal`**) — kedua versi.
- Objek server diparse via boost::property_tree; field: `id, port, url, host, name, sponsor, country, rank, lat, lon, sponsored, sponsorAdjustment`; log "Added server: ". Regex URL: `^([a-zA-Z]+):\/\/([^\/:]+)[:]?(\d*)((?:[^\/]*\/)+)(.*)$`.
- Opsi `-s/--server-id`, `-o/--host` = "Specify a server from the server list using its id/hostname" + error `Cannot find host in configuration` → **hanya memilih dari daftar Ookla**. OBSERVED. 1.3.0 tambah: `listen` (local server mode), `cpu-metrics`, `tcp-info`, `--selection-details`.
- Env var spesifik (`SPEEDTEST_*`, `OOKLA_*`, `getenv` literal): ABSENT di kedua biner → tidak ada feature-flag env yang bisa diinjeksi tanpa memodifikasi klien. OBSERVED-absent.

### 3.5 Probe live config (disimpan: live-probe/)
- Top-level keys: `suite`, `app`, `servers` (+ `message` bila UA klien). `servers[]` = 10 objek, field **hanya** `{id, host, name, country, sponsor, sponsored, host_functional}` — satu `host:port` per server; TIDAK ada url2/url3/host2/lat/lon. OBSERVED.
- `suite.global.engine` = {isUploadFirst:false, testDurationSeconds:15, threadCount:4, packetSizeBytes:32000000}; `suite.global.dynamic.stableStop.isEnabled=true`; `suite.global.dynamic.download={isScalingEnabled:true, maxConnections:32}`; `suite.testStage.latency.pingCount=5`; `suite.testStage.upload={isServerUploadEnabled:true, isClientPrimaryMeasureMethod:false}`. `app.saveTestResultUrl=https://results.speedtest.net/reports`, resultFormat=json, traceLevel=2. OBSERVED (konsisten byte-per-byte dengan klaim L2 KESIMPULAN & V40-9 — CONFIRMED).
- D5/D6/W4 keys: SEMUA ABSENT dari respons. OBSERVED.
- **Temuan baru #1:** dengan UA yang mengandung token produk/versi (mis. `speedtest-cli/1.3.0.102`, `Ookla/1.3.0.102`), API menambahkan `message: {"text":"Upgrade required: the minimum version supported is 3.6.0","priority":"warning"}` — dan binari CLI **mem-parse `message.text`/`message.priority` dengan nilai `fatal`** di kosakatanya → infrastruktur Ookla memiliki kanal push-pesan (dan potensi kill-switch `fatal`) ke CLI lama. OBSERVED (live+strings); perilaku `fatal` = NOT-TESTED.
- **Temuan baru #2:** legacy `www.speedtest.net/api/js/servers?engine=js` MASIH HIDUP (HTTP 301→200): field per-server `{url, lat, lon, distance, name, country, cc, sponsor, id, preferred, isp_id, https_functional, host}` — **url2/url3/host2/host3 SUDAH TIDAK ADA lagi hari ini**. `host` berformat `1010.hkspeedtest.com.prod.hosts.ooklaserver.net:8080` (infra naming Ookla). `api/v2/servers` = 404. OBSERVED.
- Header config API: `allow: OPTIONS, GET`; `x-ookla-version: 1.1.1`; `server: cloudflare`; cf-ray HKG. OBSERVED.

## 4. Kandidat control point sisi-server pada CLI (server-influencable behaviors)

Ditemukan/terverifikasi ulang, diurut dari yang paling nyata:

1. **Programming engine via config Ookla (bukan server Anda):** threadCount, maxConnections, isScalingEnabled, stableStop, pingCount, isServerUploadEnabled, isClientPrimaryMeasureMethod — CLI terbukti mematuhi config server; tetapi penerbitnya `cli.speedtest.net` milik Ookla. OBSERVED. (Bagi host resmi, TIDAK ada jalur bagi VPS Anda untuk mengubah satu knob pun ini.)
2. **`message.text`/`message.priority` dari config API** — kanal pesan per-UA; nilai `fatal` tersirat sebagai abort. Ini control point **Ookla**, bukan swarm; relevan sebagai risiko deprecasi versi ter-pin (lihat §6). OBSERVED strings; INFERRED semantics fatal; NOT-TESTED.
3. **Hello terenkripsi → fallback plaintext per koneksi:** CLI membawa handshake terenkripsi ke koneksi pengukuran berikutnya setelah belajar dari probe koneksi sebelumnya; server yang menjawab `ERROR`/salah menyebabkan fallback plaintext per-koneksi (diketahui dari kampanye e-m/diversion-lab; RTTI AESEncryptor ada). Ini perilaku yang BISA dipengaruhi server Anda (menerima plaintext), status HYPOTHESIS-dari-sesi-lalu, NOT-TESTED ulang sesi ini (read-only).
4. **Admission/pinning (L5 KESIMPULAN):** server dapat menerima/menolak/memutus koneksi; `SameServerConnectionStrategy` melempar tanpa syarat untuk reconnect — CLI tidak akan mencoba server lain pada scope reconnect; penolakan gagal-cepat naik ke lapisan stage (V40-5). Bagian yang saya verifikasi: string pengunci + RTTI — OBSERVED.
5. **CAPABILITIES/UPLOAD_STATS:** hanya jalur kirim di klien (server->klien tidak dikonsumsi) — server TIDAK dapat mengubah perilaku dial klien lewat respons kapabilitas. VERIFIED (string-level, dua versi).
6. **TIDAK ADA control point endpoint:** respons netgauge per-koneksi tidak membawa alamat/URL/port yang diparse klien; universe endpoint = `servers[]` dari config Ookla (satu host per objek) + pilihan `-s`/`-o` dari daftar itu. VERIFIED-string/INFERRED-kuat.

## 5. Jalur yang tertutup (verifikasi ulang)

1. **Multi-server via config D5:** biner punya mesinnya (round-robin/numServers/firstServerIndex), tapi penerbit config (Ookla) tidak mengirim kuncinya → default single-server. CONFIRMED ulang via live probe 2026-12-27.
2. **url2/url3/host2 multi-host legacy:** sudah tidak ada di API legacy hari ini DAN tidak ada parser-nya di biner (grep nol hit). CONFIRMED.
3. **Client mem-parse endpoint dari respons server per-koneksi:** tidak ada string/parser indikatif; SERVER_HOST_AUTH tidak dikonsumsi; YOURIP hanya IP klien sendiri. CONFIRMED (statis).
4. **Endpoint di luar daftar Ookla:** `-o`/`-s` memilih dari daftar config; error "Cannot find host in configuration". CONFIRMED.
5. **CLI versi baru:** kanal download mentok di 1.3.0.102 (403 utk 1.3.1+). CONFIRMED (subset probe).
6. **Resolver multi-alamat utk 1.3.0:** limit default 1 di 0x9634e dengan override hanya via objek config internal — tidak ada jalur server → multi-A hanya 1 alamat aktif di 1.3.0. VERIFIED instruksi.

## 6. Jalur yang TIDAK dapat diverifikasi dari sandbox (dan alasannya)

1. **Perilaku runtime klien** (dial path X1/X2/X3: racun cache per-family vs abort; happy-eyeballs multi-address 1.3.0; pemakaian multi-A di 1.2.0) — memerlukan peluncuran CLI terhadap server lab; DILARANG sesi ini (no full speedtest runs; publish-by-default). NOT-TESTED/BLOCKED.
2. **Semantik `message.priority=fatal`** (apakah CLI abort?) — mengharuskan mensimulasikan config API dengan pesan fatal → intersepsi config = manipulasi lingkungan uji, di luar mandat read-only. NOT-TESTED.
3. **Wire-catalog 51 emisi server (V40-1) dan jalur terenkripsi penuh** — bukan objek Agent 1 (sisi server); berkas bukti V40 tidak tersedia di workspace ini. COULD-NOT-VERIFY (diulang hanya sisi konsumen-klien).
4. **Lintas platform (macOS/Windows/arm):** hanya Linux x86_64 yang dianalisis sesi ini; generalisasi klaim resolver-limit ke platform lain menunggu pemeriksaan silang. BLOCKED (biner lain tidak di-pin mandate).
5. **D5 aktif di masa depan:** hanya bisa dipantau (config live + kanal versi); mekanisme aktivasinya keputusan komersial Ookla. UNKNOWN.

## 7. Rekonsiliasi klaim lama (ringkas; tabel lengkap di RECONCILIATION-PRIOR-CLAIMS.md)

- **V40-4 (0x9634e limit=1):** CONFIRMED (dengan koreksi nuansa: log resolusi berada dalam loop ter-limit; klaim "daftar penuh direkam" PARTIAL).
- **V40-3 (SERVER_HOST_AUTH dua sisi):** CONFIRMED untuk sisi klien (1.3.0 absen; 1.2.0 tabel pointer tak-teregolsi di vaddr 0x669340 — pointer tunggal saya temukan ulang di file-offset 0x269340).
- **V40-9 (kanal 403 / kunci config absen):** CONFIRMED (subset versi; live keys konsisten byte-per-byte).
- **V40-6 (SameServerConnectionStrategy reconnect-only):** CONFIRMED pada level string+RTTI.
- **KESIMPULAN L2 (engine diprogram config):** CONFIRMED (nilai live identik: 4 thread / 32 conn / scaling on / 15 s).
- **KESIMPULAN §1.2-1.3 (netgauge + daftar tertutup):** CONFIRMED.
- **RE-6:** PARTIAL (sisi klien saya tutup ulang; sisi wire-catalog tidak diulang).
- **Baru/koreksi:** limit-1 resolver TIDAK berlaku untuk 1.2.0 (fungsi padanan tanpa bound) — REFINED; perhatikan ini saat menimbang X3/D3 pada klien 1.2.0.

## 8. Kesimpulan Agent 1

Verifikasi ulang independen **menguatkan** rantai closure V40–V50 pada semua link yang disentuh: (a) universe endpoint CLI = config Ookla (satu host per server, tanpa url2/url3), (b) tidak ada parsing endpoint dari respons server per-koneksi, (c) mesin multi-server ada tapi tidak diaktifkan Ookla, (d) 1.3.0.102 tetap versi terakhir, (e) resolver 1.3.0 pin-first (limit 1). Dua fakta baru yang menambah permukaan riset: **message-priority `fatal`/`warning`** sebagai kanal pesan/kill-switch Ookla yang sudah diparse CLI, dan **perbedaan resolver 1.2.0 vs 1.3.0** (1.2.0 mengumumkan semua alamat) yang mempersempit generalisasi klaim X3. Tidak ditemukan satu pun control point sisi-server baru yang membuka jalur G3 tanpa melanggar batasan (no client modification, no DNS/network manipulation).
