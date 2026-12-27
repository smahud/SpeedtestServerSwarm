# V53 — Web Client Reverse Engineering (Agent 2 + Lead runtime experiments)

**Document ID:** SSC-V53-WEBRE · **Tanggal:** 2026-12-28 · **Mandat:** V53 §6 (B1–B4)
**Objek:** www.speedtest.net + single.speedtest.net (bundle TODAY) + lapisan browser + eksperimen runtime terkendali.
**Artifacts:** [evidence/v53-mandate/agent2-web/](evidence/v53-mandate/agent2-web/) + [evidence/v53-mandate/lead-experiments/](evidence/v53-mandate/lead-experiments/).

## 1. Bundle TODAY (VERIFIED-UNCHANGED)

`https://r.cdnst.net/assets/index-CdAqUtCa.js` — 4.389.702 B, sha256 `3d1f6c24…939d`, last-modified 2026-12-15. Engine SDK **3.1.3, commit `b6ba2b05…`** — byte-identik dengan baseline V52. Seluruh temuan V52 re-verified via grep segar: `sampling.connectionStrategies={default:"single-server"}`; `download={default:{type:"round-robin",numServers:4}}`; **section upload TANPA connectionStrategies** (mewarisi single-server); `this.server=this.servers[0]` (upload pin); maxConnections 32/24/6; `numInitialConnections:4`; `durationSeconds:15`; `getResponseHeader` hanya 1× (assetLoader, bukan engine); `remapServerObject` utuh; `clientAuth` sekali (passthrough, diabaikan engine).

## 2. Probe API segar (OBSERVED 2026-12-28)

- **config-sdk masih 13 field persis** (url, lat, lon, distance, name, country, cc, sponsor, id, preferred, isp_id, https_functional, host) — TANPA url2/url3/ipv6/alternate/endpoint/multi. `clientAuth{token JWT aud=ookla-server}` + `guid` masih hadir di SETIAP respons (≈180 s TTL) dan masih diabaikan engine 3.1.3. Header `x-cors-token` TIDAK hadir pada semua 7 probe anonim → `ct=` absen pada koneksi (konsisten baseline).
- Legacy `/api/js/servers?engine=js`: kini **200 langsung** (V52: 301→200), array 27 server, field sama, tanpa url2/url3.
- Node operator di API tidak berubah: **75239** LUMAJANG NETWORKS `speedtest.lumajangnetworks.my.id:8080` https_functional=1 (−8,1304/113,2240); **16143** AN . NET `kudus.an-group.my.id:8080` https_functional=1 (−6,8073/110,8414).
- `single.speedtest.net`: LIVE; mekanisme hostSubdomain="single" → `connectionMode="single"` → `setSingleConnectionTest(download|upload)` (VERIFIED-kode V52; runtime di §4).
- Inline `__CLIENT_CONFIG__` www: VERIFIED-UNCHANGED (loadedLatency.enabled=true, automaticStageProgression=false, requestWebLocation=true, latency.maxServers=10, mode "multi"/auto, stagesList, saveType speedtestnet-react).
- Quirk: `/apps/clients` + `/apps/oss-cli` kini 404; `/apps/windows` membuka kanal desktop (lihat laporan CLI).

## 3. Eksperimen runtime resmi (B4 terpenuhi — "static analysis is supporting evidence")

### 3.1 E-D — sesi www resmi mode auto (genuine, publish normal, tunggal)

Chromium headless stock (playwright-core, tanpa flag non-standar), vantage HK, 2026-12-28. Hasil publish `result/20072990416`. Bukti per-IP via CDP (`Network.responseReceived.remoteIPAddress` + `loadingFinished.encodedDataLength`):

| Endpoint (host:8080) | IP | hello | download conns | download bytes |
|---|---|---|---|---|
| speedtest21.hkbn.net.prod.hosts.ooklaserver.net | 203.185.10.2 | 11 | 21 | 411.019.947 B |
| speedtest.hkg.fdcservers.net | 50.7.251.4 | 6 | 30 | 692.930.701 B |
| hk1.speedtest.gslnetworks.com.prod.hosts.ooklaserver.net | 202.165.70.3 | 6 | 28 | 639.659.268 B |
| hkt.hkspeedtest.com.prod.hosts.ooklaserver.net | 203.210.2.92 | 6 | 14 | 202.434.965 B |
| **Upload (73 preflight OPTIONS + 73 POST /upload)** | **203.185.10.2 SAJA** | — | 146 | (POST body tidak terukur CDP) |

Total 268 request ukur (93 download + 146 upload + 29 hello); download 1,95 GB (1.946.044.881 B tercatat; 24 dari 93 koneksi download ditutup tanpa `loadingFinished` tercatat — abort awal engine — total dihitung dari koneksi tercatat) lintas 4 server dalam SATU sesi; upload SEMUANYA ke pemenang latensi (hkbn). **OBSERVED runtime — reproduksi segar H52-01 dengan atribusi byte per-endpoint + konfirmasi runtime upload-single-server (H52-02 kini OBSERVED runtime juga, bukan hanya kode).**

### 3.2 E-E — sesi single.speedtest.net (H52-06 naik kelas: OBSERVED-kode → RUNTIME VERIFIED)

Sesi penuh selesai, publish `single.speedtest.net/result/20072995990`. `hostSubdomain="single"` aktif; SELURUH sesi (hello 1.096 B + download 775.002.039 B + upload) ke **SATU server** (50.7.251.4 speedtest.hkg.fdcservers.net); 159 request ukur (vs 268 mode multi). Mode koneksi tunggal dikendalikan PLATFORM via host — control point Ookla, bukan server pengukuran.

## 4. Eksperimen lapisan browser (pertanyaan baru V53: apakah resolver browser menyebarkan koneksi lintas A record?)

Instrumen: Chromium 161 (playwright), namespace-hosts override (preseden V9/S-series) + lab netns terisolasi dengan DNS otoritatif sendiri (rotasi urutan per kueri, TTL=2 s) + dua server lab; klien tidak dimodifikasi (hanya lingkungan lab; nonpublishing; tanpa sentuhan produksi).

- **E-A (multi-A statis; pasangan v2 ter-arsip, 2026-12-28):** 24 fetch paralel ke hostname operator (2 A record lab) → **RUN 1 (urutan asli): 24/24 koneksi ke record PERTAMA** (127.0.0.2; nol ke record kedua — log server + CDP JSON identik); **RUN 2 (urutan di-swap): 24/24 ke record kedua** (127.0.0.3; nol ke record pertama). → Lapisan browser = **pin-first**, identik CLI (S1/S2). DISPROVEN (spreading).
- **E-B (TTL=2 s + rotasi):** 8 gelombang × 4 fetch (±30 s) → tetap SATU kueri DNS forward untuk seluruh run; semua 32 request ke IP pertama. Log DNS menunjukkan total 1 kueri forward.
- **E-B2 (window >60 s, 16 gelombang):** kueri DNS kedua muncul **+63,09 s** (Chromium clamp TTL minimum ≈60 s — TTL 2 s diabaikan; t 1798408441,93 → 1798408505,02); setelah expiry pin BERPINDAH menyeluruh ke IP kedua (gelombang 0–8 = 36 fetch ke 10.0.0.2; gelombang 9–15 = 28 fetch ke 10.0.0.3; tanpa campuran per koneksi). → Pin per-epoch resolusi; JENGA satu sesi speedtest (~40 s aktif) selalu hidup dalam SATU epoch → multi-A produksi TIDAK menyebarkan satu sesi; nilainya penempatan per-epoch + failover.

**Konsekuensi A4/§10 mandat:** asumsi "multi-A record mungkin menyelaskan klien web" kini DIBANTAH dengan bukti untuk Chromium; klaim "DNS multi-address solves it" ditolak di TIGA lapisan (CLI pin-first S1/S2; browser pin-first E-A; TTL-clamp E-B2). Multi-A pada hostname registrasi sendiri tetap apa yang sudah diputuskan register (P5/D3): failover waktu-koneksi + distribusi per-epoch; BUKAN distribusi per-sesi.

## 5. Implikasi G3 (web lane)

1. Download multi-endpoint per sesi: MEKANISME HIDUP (E-D), pool = kandidat resmi; supaya pesertanya node operator, lihat H52-10 (multi-registrasi satu-metro; keputusan operator) — satu-satunya jalur web tanpa platform.
2. Upload: tetap TIDAK BISA multi-node (kode + runtime). Reopen hanya jika bundle baru membawa `upload.connectionStrategies` di surface resmi (watch P0).
3. Tidak ada titik kendali server pengukuran atas endpoint/strategy/jumlah koneksi (VERIFIED ulang: XHR tidak membaca header respons; pool 100% dari API).
4. Mode koneksi (multi/single) = keputusan platform (single.speedtest.net runtime) — preseden kuat bahwa JIKA platform menginginkan mode distribusi berbeda, platform menyalakannya via host/config, bukan via server pengukuran.
