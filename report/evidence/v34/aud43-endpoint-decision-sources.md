# V34 §4 — Sumber keputusan endpoint UL/DL: verifikasi primer 2026-12-19

**Objek:** official Ookla Speedtest CLI `1.2.0.84` (build `ea6b6773cf`, Linux/x86_64, musl statis)
sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` — **provenance terverifikasi ulang sesi ini**: arsip CDN resmi `https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-x86_64.tgz` (sha256 `5690596c…`, byte-identik dengan salinan repo induk `speedtest-cli_official/`) berisi biner yang sama. Analisis statis murni (strings/RTTI/ELF); TIDAK ada sesi pengukuran yang dijalankan (preflight nonpublishing tercatat BLOCKED, lihat AUD-44).

## 1. Kesimpulan penentu (jawaban pertanyaan §4)

**Tidak ada tindakan sah perangkat lunak server yang dapat menyebabkan client resmi bawaan mengirim payload UL ke alamat fisik kedua sambil tetap mengirim UL ke alamat pertama dalam satu sesi 75239.** Berlaku sama untuk DL. Vonis: **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** (mengkonfirmasi register tertutup 2026-12-19 dengan bukti primer segar).

### Dari mana tujuan UL dan DL berasal (rantai keputusan penuh, tiap mata rantai berbukti)

| # | Tahap keputusan | Siapa yang memutuskan | Bukti |
|---|---|---|---|
| 1 | Daftar kandidat server (`id`,`host:port`) | Ookla (config LIVE dari `cli.speedtest.net/api/cli/config`; diambil client, BUKAN server) | tangkapan live config sesi ini (§3); verbose_engine_config.log repo induk |
| 2 | Seleksi (auto) = probe SEMUA kandidat (HI + 3–5 PING, 2 koneksi/kandidat), pilih latensi PONG terendah; seleksi eksplisit `-s/-o` tanpa fallback | client | B2/E0/E1/E2/E5/E5g |
| 3 | Resolusi hostname terpilih: **sekali**, pin **A record pertama** sepanjang sesi | client (ResolverCache/ResolvedAddresses) | B3/S1/S2 + kelas RTTI sesi ini |
| 4 | Semua koneksi DL, UL, loss, stats → alamat ter-pin itu | client | B3/B4/S1; E0 (16 koneksi satu host) |
| 5 | Reconnect/retry mid-sesi → server yang SAMA | client | B7/E3/E3b/E4 (budget retry ~10 lalu abort) |
| 6 | Failover antar-alamat HANYA saat connect-time RST (record A berikutnya), memindahkan SELURUH sesi | client | B5/S3 |
| 7 | UL selalu 100% primer — bahkan saat mesin multi-server native dipaksa aktif | client | B12/E6h/E6i |

**Kendali server atas rantai itu:** hanya latensi PONG *alami* (node sibuk nyata lebih lambat — rekayasa delay kini DILARANG V34 §2, AUD-35) dan sehat/tidaknya port (fail-fast B6). Tidak ada mata rantai yang menerima alamat dari server.

## 2. Verifikasi RE statis segar (biner ter-pin)

- `strings`/RTTI: kelas `Ookla::ConnectionStrategy`, `RoundRobinConnectionStrategy`, `SameServerConnectionStrategy`, `SingleServerConnectionStrategy`, `Ookla::Config::LookupConnectionStrategy`, `Ookla::ResolverCache`, `Ookla::ResolvedAddresses`, `Ookla::ConnectionResolver`, `Ookla::ServerSelection` — semua hadir (konsisten RE-1..RE-4, B3, B12).
- String semantik: `connectionStrategies`, `connectionStrategies: invalid scope '`, `Connection strategy 'same-server' is only valid for the reconnect scope`, `numServers`, `single-server`, `round-robin`, `same-server` — mesin multi-server ADA dan client-side.
- Protokol: hanya respons berbentuk tetap (`UPLOAD_STATS %1% %2% %3%`, `YOURIP`, `PLOSS `, `CAPABILITIES`, `INITPLOSS`, `GETIP`) — **tidak ada field alamat/host/port** (B9/RE-6 re-verified).
- `getaddrinfo() thread failed to start` (musl) — jalur resolusi single-shot; nol string MPTCP.

## 3. Observasi pasif config LIVE (2026-12-19, tanpa menjalankan pengukuran)

- `suite.testStage` hanya berisi `latency.pingCount=5`, `upload.isServerUploadEnabled=true`, `upload.isClientPrimaryMeasureMethod=false` — **TIDAK ada `connectionStrategies`** (default tetap OFF) dan tidak ada field baru vs tangkapan November. `saveTestResultUrl` tetap ada (hasil dipublikasikan secara default — relevan AUD-44).
- Daftar server (egress HK sandbox) berubah seiring waktu (77335 Isvoro baru; 28912 fdcservers hilang) — bukti daftar adalah milik Ookla dan dinamis; BUKAN permukaan kendali swarm.

## 4. H3 — client resmi terbaru 1.3.0.102 (bcc05cbb15)

Ditemukan di CDN resmi (`ookla-speedtest-1.3.0-linux-x86_64.tgz`, sha256 arsip `e0ab79b6…`, biner `84645c4e…`); 1.4.0/1.3.1 tidak ada. VPS2 sendiri menjalankan 1.3.0.102 sebagai cron pengukurannya (bukti inventaris fleet). Analisis diferensial statis vs 1.2.0.84:

- Changelog 1.3.0 (2026-11-11): HANYA perbaikan platform/transport (macOS Apple networking, binding IPv4/IPv6, DNS AAAA, CACERT/TLS, deps: mbed TLS 4.1.0, libcurl 8.22.0, Boost 1.90.0, zlib). **Tidak ada perubahan strategi koneksi, seleksi endpoint, atau permukaan referral.**
- RTTI strategi koneksi identik; set perintah protokol identik (berbentuk tetap); `serverHTTPFallback` ada di KEDUA versi (field daftar server milik Ookla; tidak hadir di config live).
- Halaman opsi CLI identik — **tidak ada mode nonpublishing baru** (AUD-44 berlaku untuk 1.3.0.102 juga).
- Kesimpulan H3: tidak ada perilaku tambahan bawaan yang mengubah permukaan keputusan endpoint. Versi baru TIDAK membuka kembali register R1–R5.

## 5. Vonis per hipotesis (§4.2)

| Hipotesis | Vonis | Dasar |
|---|---|---|
| H1 (pool endpoint yang diketahui dipakai ulang untuk UL tambahan) | **TERBANTAH untuk kombinasi teruji** | Pool = A record hostname terpilih, dipin ke record pertama (B3/B4/S1/S2); penambahan/reconnect UL selalu ke alamat sama (B7/E3/E4); connect-time fallback memindahkan seluruh sesi, tidak pernah memecah (B5/S3) |
| H2 (kemampuan protokol resmi menerima endpoint tambahan) | **TERBANTAH untuk kombinasi teruji** | Tidak ada field alamat di protokol (RE-6 + verifikasi segar §2); mesin multi-server hanya via config client (RE-1..4) dan UL tetap primer meski dipaksa (E6h/E6i); config live hari ini tanpa perubahan material (§3) |
| H3 (versi/platform/transport lain berperilaku tambahan bawaan) | **DITELITI, TIDAK ADA perubahan material** | 1.3.0.102 dianalisis (§4); changelog hanya perbaikan platform; mesin strategi/protokol identik |

## 6. Observasi baru apa yang dapat mengubah putusan

1. Rilis client resmi berikutnya yang mengubah mesin connectionStrategies menjadi default-aktif ATAU menambahkan semantik referral endpoint di protokol (dapat dideteksi statis dari changelog + strings + config live).
2. Perubahan config live resmi yang mengaktifkan `connectionStrategies` atau field tujuan baru (pantau pasif `cli.speedtest.net/api/cli/config`).
3. Perubahan protokol server acuan (versi > 2.11.5.2) yang menambah field alamat pada respons.
4. Platform belum teruji (web/desktop/mobile) yang menunjukkan pemilihan endpoint yang dapat digerakkan server — masing-masing menunggu otorisasi operator dan preflight nonpublishing.

Pengulangan eksperimen tanpa salah satu di atas dilarang mandat (register R1–R5 tertutup; syarat pembukaan tidak terpenuhi).
