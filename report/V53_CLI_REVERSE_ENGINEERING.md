# V53 — CLI Reverse Engineering: matriks lintas-platform + kanal desktop resmi (Agent 1 + Lead)

**Document ID:** SSC-V53-CLIRE · **Tanggal:** 2026-12-28 · **Mandat:** V53 §5 (A1–A5) · **Task:** 1
**Objek:** Speedtest CLI resmi Ookla 1.2.0.84 & 1.3.0.102 pada SEMUA platform yang dipublikasikan (20 biner, 12 platform) + aplikasi desktop Windows resmi (kanal BARU yang terbuka).
**Metode:** read-only — unduh kanal resmi (129 URL diprobe), sha256, `strings -t x -n 4` penuh per biner, pencarian terprogramatik per kategori, verifikasi tarball terhadap pin V52. NOL eksekusi biner di luar `--version`/`--help`; nol sesi ukur dari agent ini.
**Artifacts:** [evidence/v53-mandate/agent1-cli/](evidence/v53-mandate/agent1-cli/) (inventaris, tabel kanal, 20 berkas jawaban sweep, findings).

## 1. Kanal artefak (probe segar 2026-12-27/28; 129 URL)

- **200 (20 artefak, 12 platform):** linux x86_64/aarch64/armel/armhf/i386 (.tgz), **win64.zip**, **macosx-universal.tgz** (Mach-O universal dua-slice — BUKAN .pkg), freebsd13-x86_64 (.pkg), freebsd14/15 x86_64+arm64 (.pkg). VPS52: "macOS .pkg" tidak ada — nama kanal benar adalah `macosx-universal.tgz`.
- **403 S3 AccessDenied (108):** semua nama platform lain + SEMUA versi baru (1.3.1/1.4.0/2.0.0/3.6.0) di semua platform → **1.3.0.102 tetap versi terakhir yang dipublikasikan** (CONFIRMED ulang; kanal versi tidak berubah).
- win64.zip 1.3.0 di-rebuild 2026-12-08 (tanggal objek S3 berubah; konten versi sama 1.3.0.102).
- SHA256 linux x86_64 == pin V52 persis (`31f1124c…`/`84645c4e…`) — provenance terjaga.

## 2. Temuan utama per biner (VERIFIED-strings, offset di artifacts)

| Pertanyaan | Hasil (20 biner) | Bukti |
|---|---|---|
| Mesin multi-server (`connectionStrategies`, RTTI `Ookla::Config::{RoundRobin,SingleServer,SameServer,Lookup}ConnectionStrategy`, `numServers`) | **HADIR di SEMUA platform, kedua versi** | offsets per biner di `STATIC-SWEEP-FINDINGS.md` |
| `firstServerIndex`/`reconnectionStrategy`/`failed-exceeds-scaled` | Hanya 1.3.0 (semua 12 platform) — 1.2.0 tidak | idem |
| `url2/url3/host2/host3/alternate/addressLimit/dialCandidates/maxAddresses/candidateCount/endpoints/getResponseHeader` | **NOL hit di 20 biner** | grep programatik |
| `SERVER_HOST_AUTH` | **version-bound, bukan platform-bound**: hadir 1× di SEMUA delapan biner 1.2.0 (tabel pointer tak-teregolasi — V40-3 berdiri), ABSEN di semua dua belas biner 1.3.0 | idem |
| DoH / HAPPY-EYEBALLS | DoH sejak 1.2.0 semua platform; string HAPPY-EYEBALLS hanya 1.3.0 (curl 8.22) | idem |
| `clientAuthToken` | hanya 1.3.0, semua platform | idem |
| macOS transport | **TANPA libcurl** — NSURLSession + `Ookla::Cocoa` + Network.framework `nw_*`, mesin & kunci engine IDENTIK dengan linux | idem |
| Set string protokol | identik lintas platform (HI/HELLO/PING/DOWNLOAD/UPLOAD/GETIP/YOURIP/CAPABILITIES/UPLOAD_STATS/INITPLOSS/PLOSS/RECV/ME/LOSS/TRACEROUTE/CONFIG; PONG/QUIT/BYE/extcredentials/jwt absen) | idem |

**Konsekuensi A1:** generalisasi klaim V52 kini berdiri CLI-wide secara statis — batas vonis V52 "cross-platform untested" DITUTUP untuk strings-level; batas disasm tetap (resolver limiter hanya dianalisis instruksi-level pada linux x86_64; platform lain strings-level — dicatat jujur).

## 3. Kanal BARU: aplikasi desktop Windows resmi (Lead, dipromosikan dari temuan Agent 2)

- **Kanal terbuka:** `https://install.speedtest.net/app/windows/latest/speedtestbyookla_x64.msi` — HEAD/GET 200, 56.212.480 B, sha256 `281b9a15…`, MSI (Advanced Installer), rebuild 2026-04-27 (x86 MSI juga live). V52 menyatakan desktop BLOCKED — kini TIDAK.
- **Arsitektur aplikasi:** Unity (UnityEngine.CoreModule.dll, AssemblyCSharp.dll, mono2.0bdwgc.dll) + **engine native `libooklasuite.dll` (4.057.088 B, build 2026-04-17)** — keluarga "OoklaSuite/SharedSuite" (SWIG binding C#), BUKAN keluarga CLI-libcurl dan BUKAN wrapper web.
- **Kosakata engine desktop (strings `libooklasuite.dll`):** `connectionStrategies` (4×), `RoundRobinConnectionStrategy` (30× termasuk RTTI decorated), `numServers`, `round-robin`, `single-server`, `same-server` + pesan "only valid for the reconnect scope", `serverFallback`/`serverHTTPFallback`, `IServerSelectionListener` (serverStart/Cancel/Complete/Fail/**Fallback**/complete), binding `RoundRobinConnectionStrategyConfig_numServers/skip_get/set`, `ConnectionStrategyMap`, `ServerSelection`, per-server `resolveEndpoint*` (ConnectTimeout/MaxConnectCount — binding SWIG `CSharp_SpeedtestfSharedSuitefGenerated_Server_resolveEndpoint*`), `Ookla::ResolvedAddresses` + `getaddrinfo` (TANPA DoH). TIDAK ADA `firstServerIndex`/`reconnectionStrategy` (kosakata pra-1.3.0) — engine desktop lebih tua secara vocabulary meski build 2026-04.
- **Protokol:** `SERVER_HOST_AUTH`, `UPLOAD_STATS`, `INITPLOSS` hadir → keluarga NetGauge lengkap.
- **Kanal alamat alternatif:** NOL (url2/host2/addressLimit/dialCandidates absen) — konsisten CLI.
- **Config resmi aplikasi desktop:** `https://www.speedtest.net/api/windows/config.php` (string UTF-16 di AssemblyCSharp.dll; `getConfigUrl`, `CONFIG_REFRESH_INTERVAL_HOURS`, `loadConfig`). **Probe live 2026-12-28: HTTP 200, XML** (`<config enableServerUploadMeasurement="true" pping="true">`, `<dynamic … enableDownloadConnScaling="true" downloadMaxConnections="24" …/>`, `<packetLoss delayMS="50"/>`, daftar `<servers>` 100 entri geo-lokal SATU host per server, format legacy `url` upload.php + `host:8080`). **TIDAK ADA connectionStrategies dalam respons live** → engine desktop default single-server. Default ter-embed (`win_default_server_config` dalam resources.assets): proId=101, scaling off, max 22 koneksi + daftar server Seattle-era (fallback statis).
- **Kesimpulan desktop:** keluarga klien ketiga dengan mesin multi-server ADA dan kanal config resmi ADA (config.php), pola D5 identik (mesin hadir, platform tidak mengirim kunci). OBSERVED-strings + OBSERVED-live-endpoint; runtime NOT-TESTED (biner Windows).

## 4. Config live (probe lead segar 2026-12-28, UA klien)

`https://cli.speedtest.net/api/cli/config` — 200; kunci D5-class SEMUA ABSENT (flat-JSON check); `suite.global.dynamic.download={isScalingEnabled:true,maxConnections:32}`; kanal pesan tetap `{"text":"Upgrade required: the minimum version supported is 3.6.0","priority":"warning"}` (belum `fatal`). Konsisten byte-per-byte dengan probe V52/agent1. (Respons disimpan TER-SANITASI — licenseKey/JWT di-REDACT.)

## 5. Penutupan jalur (jawaban A2–A5 untuk CLI + desktop)

1. `connectionStrategies` berasal DARI config platform (`cli.speedtest.net/api/cli/config` untuk CLI; `api/windows/config.php` untuk desktop; `sdk/v1/config` untuk mobile) — ketiganya penerbit Ookla; tidak ada satu pun field yang berasal dari respons server pengukuran (RE-6 berdiri; wire-catalog V52 + tiga control plane V53).
2. Rantai lengkap: `SOURCE (platform config) → PARSING (boost::property_tree CLI / parseConnectionStrategies plan JSON mobile+desktop) → STATE (config object; override limit-1 hanya via objek config internal, 0x9634e linux) → STRATEGY (RoundRobin/SingleServer/SameServer) → SOCKET` — tanpa jalur server→klien di titik mana pun.
3. Endpoint eligibility: universe = `servers[]` config (SATU `host:port` per server ID, 13-field config-sdk web, legacy XML satu-host desktop) — multi-endpoint per satu identitas server TIDAK ADA permukaannya di API manapun yang diprobe.
4. Perbedaan platform: TIDAK ADA platform yang mengekspos mekanisme yang tidak dimiliki linux x86_64; perbedaan hanya transport (macOS/Network.framework) dan vocabulary generasi (1.2.0 vs 1.3.0; desktop pra-1.3.0).
5. Download vs upload: analisis V52 tetap (mesin dipaksa pun upload tetap primer — E6h/E6i); matriks V53 tidak menemukan string upload-multi-endpoint baru pada platform manapun.
