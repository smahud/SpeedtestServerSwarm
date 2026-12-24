# 2026-12-24 — V39: Riset lintas-platform klien resmi + jalur dial 1.3.0 + watch config + penyerahan harness X-series — laporan eksekusi

**Tanggal:** 24 Desember 2026 (WIB) · **Mandat:** kelanjutan arahan operator 2026-12-24 (mandat yang sama yang dibuka sesi V38: "lanjutkan reverse engineering pada client speedtest official; cari cara yang memungkinkan dilakukan oleh project SpeedtestServerSwarm agar bisa menangani distribusi payload secara cerdas oleh semua member swarm-nya; jangan terpaku pada 1 metode — cari sedalam dan sedetail mungkin, yang penting masih di batas koridor yang diizinkan oleh batasan proyek ini") · **Mode:** riset berbasis bukti — nol peluncuran klien resmi (AUD-36/44 dipegang; permintaan ratifikasi V38 §3 masih menunggu keputusan operator), nol eksekusi biner (strings/RTTI/readelf/objdump saja), nol mutasi host/DNS/Cloudflare/registrasi/fleet; endpoint MCP uaeg tidak disentuh.
**Baseline:** `main` `e868b1c` (commit terakhir V38, "docs(v38): sanitized live-config captures…", 2026-12-24T13:32:53Z) — diverifikasi via daftar commit segar.
**Pin acuan (direproduksi segar + sha256, semuanya == pin proyek):** CLI resmi `1.2.0.84` (`31f1124c…`) dan `1.3.0.102` (`84645c4e…`) dari kanal resmi `install.speedtest.net`; OoklaServer `2.11.5.2` (`f19e5ed2…`). **Platform BARU terverifikasi:** CLI win64 1.3.0 (`speedtest.exe` `dda7a5f1…`), CLI macosx-universal 1.3.0 (tgz `e2ee51b7…`; slice x86_64 `2710465f…` / arm64 `7208ddfe…`), lima paket FreeBSD 1.3.0 (digest segar) — URL semuanya diselesaikan dari halaman resmi www.speedtest.net/apps/cli (tidak ada URL yang ditebak).

---

## Ringkasan eksekutif (vonis)

> **Sesi ini memperluas bukti register D-series ke SEMUA platform resmi (STATIC-OBSERVED) dan membedah lapisan dial 1.3.0 yang menjadi dasar perilaku B3–B7 yang masih hutang diuji ulang — TANPA membuka satu register tertutup mana pun dan TANPA peluncuran klien resmi.** Temuan kunci: (1) mesin multi-server + kosakata config 1.3.0 yang diperluas hadir IDENTIK di win64 dan macOS (kedua slice) — jika Ookla mengaktifkannya di config live, seluruh platform mendapatkannya sekaligus; man-page resmi 1.2.0 menyebut fitur ini "experimental support for multi-server testing" (pengakuan pihak pertama); (2) **macOS 1.3.0 TIDAK memakai MPTCP** — stack-nya Network.framework (`nw_connection`) + libresolv + URLSession, NOL simbol multipath apa pun → D7 tertutup secara statis, X6 turun jadi konfirmasi opsional; (3) lapisan dial 1.3.0 adalah mesin status **tunnel/proxy-aware Happy-Eyeballs** dengan seleksi alamat **per-family dua slot** (bukan iterasi multi-A) dan **budget retry per-koneksi = 6** (identik linux+win64) → prior statis: pin-first LIKELY terpelihara di 1.3.0 (X3 tetap menentukan), dan X1 tetap PERTANYAAN TERBUKA PALING PENTING dengan jangkar kode konkret; (4) seluruh kondisi pembuka-ulang register TETAP TIDAK TERPENUHI (config live hari ini tanpa satu pun kunci watch; 1.3.1–1.6.0 = 403; 1.3.0.102 masih terbaru; seluruh hostname fleet masih single-A); (5) **celah penyerahan V39 ditemukan dan ditutup**: tiga program harness yang diklaim V38 TIDAK ada di repo, checkpoint V39 di CURRENT_STATE dan entri 3k START_HERE juga tidak pernah ter-push — sesi ini menyerahkan harness yang BENAR-BENAR ADA dan tervalidasi (konformansi protokol **25/25**, mesin skenario **7/7**; kelas HARNESS-SELFTEST, klien internal, bukan bukti perilaku klien resmi) serta backfill kedua dokumen konteks yang hilang.

## 1. Apa yang dieksekusi sesi ini (semua berlabel kelas bukti)

1. **Verifikasi baseline** `main` `e868b1c` (daftar commit; tidak ada perubahan sejak V38).
2. **Reproduksi pin 5/5 + platform baru 8 artefak** (kedua CLI Linux, win64 zip+exe, macosx tgz+universal, 2 slice, 5 pkg FreeBSD) — digest di `evidence/SHA256SUMS`; URL win64/macosx/freebsd diselesaikan dari halaman resmi Ookla (pola `install.speedtest.net/app/cli/ookla-speedtest-1.3.0-<platform>`).
3. **RE statis lintas-platform lima biner** (strings -n 4/-n 6 + RTTI Itanium/MSVC + load-command Mach-O) — matriks di `evidence/static-findings-2026-12-24.md` F-1/F-2/F-3.
4. **Deep-dive disassembly jalur dial 1.3.0** (objdump penuh linux 388.325 instruksi + win64 504.773; pemindai xref V38): arsitektur tunnel/eyeballs, slot alamat per-family, budget retry 6, DNS dual-stack berjendela — F-4 (alamat-alamat disertakan).
5. **Pemetaan klaster kosakata config `suite.*`** (498 string rodata 0x1a0000–0x1a3000): tipe stage array (`primer`/`httpDownload`/`traceroute`/`metadata`/`packetloss`/`cpumetrics`/`loadedlatencyTcp`/`loadedlatencyUdp`), `usePrimaryServerOnly` (loaded-latency — konfirmasi sisi-config atas bentuk kanal loss B10), `suite.global.dns.attempts`, `enableKmod` + `/dev/speedtest` (akselerator kernel), `usePlatformSockets` (saklar stack Apple), internals lane http-download (`http://%s%s%s`, tanpa penanganan `Location:` — konsisten vonis 2026-12-23), divergensi platform di lane HTTP legacy — F-5.
6. **Watch pasif**: tangkapan config live (disanitasi; kunci watch SEMUA absen; `saveTestResultUrl` hadir — basis AUD-44 lintas platform), probe negatif 1.3.1–1.6.0 (403 semua), bentuk API web `engine=js`, DNS pasif 4 hostname fleet (semuanya single-A; dua hostname membawa artefak AAAA `::ffff:` kembali — dicatat untuk operator).
7. **Uji kapabilitas lingkungan**: TCP/UDP loopback BEKERJA di sandbox sesi ini (T1–T4 lolos; berbeda dari sandbox V38 yang terintersepsi) → pemblokir fisik lab X-series hilang di kelas lingkungan ini; hanya ratifikasi prosedur AUD-44 yang tersisa.
8. **Penyerahan + validasi harness X-series** (menutup celah manifest V38): `netgauge_mock.py` (kontrak rev 4 + UDP loss + gate listener + mute + jalur fallback hello-terenkripsi), `ngtest_client.py` (klien uji INTERNAL — bukan pengganti klien resmi), `swarm_dns_lab.py` (runner P/S1–S4/X1/X2; mode `--official` gagal-tutup tanpa `--ratify-aud44`), `mock_conformance_check.py` (baterai 25 cek). Hasil: **25/25 + 7/7 PASS** (kelas HARNESS-SELFTEST; bukan klaim perilaku klien resmi).

## 2. Temuan utama (dengan kelas bukti)

| # | Temuan | Kelas |
|---|---|---|
| V39-1 | Mesin multi-server + kosakata config 1.3.0 yang diperluas (`reconnectionStrategy`/`firstServerIndex`/`serverCount`/`connectionStrategy`) + `http-download` + `serverHTTPFallback` + `DnsQueryRecorder` hadir pada SEMUA platform resmi (win64 ABI MSVC `.?AV`; macOS kedua slice) | STATIC-OBSERVED |
| V39-2 | macOS 1.3.0: Network.framework (`nw_connection`) + libresolv + URLSession; **TANPA libcurl**; **TANPA MPTCP** (nol `mptcp`/`multipath`/`nw_parameters_create_multipath`/`SO_MULTIPATH`/`MP_CAPABLE`/`MP_JOIN`/`MP_PRIO`) | STATIC-OBSERVED |
| V39-3 | Man-page resmi 1.2.0: "Added experimental support for multi-server testing" — pengakuan pihak pertama atas mesin D5 (eksperimental sejak 1.2.0); tidak ada mode nonpublishing di kedua versi (basis AUD-44); tidak ada opsi server-list kustom | STATIC-OBSERVED (artefak resmi) |
| V39-4 | Lapisan dial 1.3.0 = mesin status tunnel/proxy-aware Happy-Eyeballs; seleksi alamat per-attempt DUA SLOT per-family (+0x10/+0x20) — **tidak ada iterasi multi-A pada lapisan dial**; resolver mencatat semua alamat (`Resolved address %d: %s`) | STATIC-OBSERVED |
| V39-5 | **Budget retry per-koneksi = 6** (`retrying connect, %d. time`; counter +0x9; `cmp $0x5`) — identik linux (`0x1089a3`) dan win64 (`0x140125dae`) | STATIC-OBSERVED |
| V39-6 | DNS 1.3.0: dual-stack berjendela → fallback IPv4-only (`didn't complete dual-stack in %d ms, using IPv4-only`); `suite.global.dns.attempts` config-sisi; HAPPY_EYEBALLS hanya linux+win (macOS didelegasikan ke OS) | STATIC-OBSERVED |
| V39-7 | Lane http-download: klien HTTP minimal buatan sendiri; URL dibangun `http://%s%s%s` dari `serverHTTPFallback`; **tanpa `Location:`** di lane mana pun — vonis 2026-12-23 §4(a) diperkuat; kelas HTTP legacy (`HTTPTest/HTTPLatency/HTTPUpload`, `random*.jpg`, `upload.php`) HANYA di build Linux (divergensi platform; X5 per-platform bila stage pernah aktif) | STATIC-OBSERVED |
| V39-8 | Watch hari ini: kunci watch config live SEMUA absen; 1.3.1–1.6.0 = 403; 1.3.0.102 masih terbaru; hostname fleet semua single-A; artefak AAAA `::ffff:` kembali pada 2 hostname (kelas pelanggaran RFC 4291 yang pernah V22 hapus — dicatat untuk operator) | RUNTIME-OBSERVED (pasif) |
| V39-9 | Sandbox sesi ini MAMPU menyelenggarakan listener TCP/UDP lokal (T1–T4) — pemblokir V38-09 tidak berlaku di kelas lingkungan ini; lab X-series tinggal menunggu ratifikasi AUD-44 | ENVIRONMENT (instrumen internal) |
| V39-10 | **Celah manifest V38**: `netgauge_mock.py`/`swarm_dns_lab.py`/`official_live_run.py` TIDAK ada di repo (search_code = 0 hit; lab-tools hanya README+xref_scan); checkpoint V38 di CURRENT_STATE dan entri 3k START_HERE tidak pernah ter-push → ditutup sesi ini (harness diserahkan + tervalidasi; backfill V38 + checkpoint V39 pada kedua dokumen konteks) | AUDIT (verifikasi repo) |

## 3. Dampak register dan acceptance

- **Register R1–R5 / AUD-03 / AUD-43 / HTTP302: tetap TERTUTUP.** Cakupan statisnya kini meliputi seluruh platform resmi (dulu hanya Linux/x86_64) — perluasan BUKTI, bukan pembukaan: kondisi pembuka tetap soal config live/versi baru, dan semuanya TIDAK terpenuhi hari ini.
- **D-series:** D5 dan D6 diperkaya bukti (lintas-platform + internals lane + kosakata watch diperluas); **D7 DITUTUP secara statis untuk macOS 1.3.0** (tidak ada MPTCP; X6 opsional); D1–D4 Tier 1 tidak berubah (D3 tetap keputusan multi-A operator yang menunggu, diperkuat observasi DNS pasif hari ini).
- **X-series:** X1 tetap pertanyaan terbuka paling menentukan (jangkar kode baru: budget retry 6, slot per-family; per-dial failover TIDAK dapat dipastikan secara statis); X3 mendapat prior statis "pin-first likely terpelihara" tetap WAJIB diuji runtime; harness kini ADA dan tervalidasi mesinnya — eksekusi tinggal menunggu ratifikasi prosedur AUD-44.
- **Acceptance: TIDAK BERUBAH.** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI. Tidak ada ambang yang diturunkan; tidak ada klaim PASS_LAB/PASS_REAL baru atas perilaku klien resmi.

## 4. Keputusan operator yang menunggu (belum berubah, diperbarui buktinya)

1. **Ratifikasi kelas prosedur AUD-44** (jalur uji klien resmi nonpublishing / instrument namespace-hosts untuk skenario mock) — pemecah kunci seluruh X-series; harness siap dan lingkungan kini terbukti mampu.
2. **Keputusan multi-A pada hostname registrasi sendiri (D3)** — properti availabilitas waktu-koneksi (B5/S3); seluruh hostname masih single-A hari ini.
3. **X6 (probe perangkat macOS)** — kini opsional (prior statis: tanpa MPTCP).
4. **Pembersihan artefak AAAA `::ffff:`** pada `kudus.an-group.my.id` dan `speedtest.yapsidarussalam.or.id` (kelas pelanggaran yang pernah dihapus V22; dicatat pasif, tanpa mutasi sesi ini).

## 5. Manifest perubahan repositori (main; dokumentasi-saja; sesuai pola preseden V36–V38)

- BARU: `docs/research/official-client-crossplatform-and-dialpath-research.md` (register riset V39)
- BARU: `report/2026-12-24-v39-crossplatform-dialpath-executed.md` (laporan ini)
- BARU: `report/REQUIREMENT_TRACEABILITY_V39.md` (register mandiri V39-01..18)
- BARU: `report/evidence/v39-platform-dialpath/` (README, static-findings, config-watch, environment-capability, harness-selftest, SHA256SUMS, live-config-sanitized.json, selftest-artifacts/, lab-tools/ berisi 4 program harness + README; dua dump mentah tidak di-commit — hanya digest, disiplin ukuran V23)
- DIPERBARUI: `docs/context/CURRENT_STATE.md` (checkpoint V39 di atas + **backfill checkpoint V38** yang hilang)
- DIPERBARUI: `docs/context/START_HERE.md` (entri **3k backfill V38** + entri 3l V39)
- DIPERBARUI: `ookla-url-database.json` (platform baru terverifikasi untuk CLI 1.3.0: win64, macosx-universal, freebsd13/14/15 — sesuai aturan tertanam basis data; riwayat tak dihapus)
- Nol perubahan: kode produk, evaluator, CI, dokumen terkunci, konfigurasi host mana pun.

CI pada SHA push diverifikasi pasca-push (disiplin CONTRACT §0.5; hasil dicatat pada register V39 dan pesan commit).

## 6. Batas kejujuran

- Semua temuan statis terikat lima biner ter-verifikasi-digest; **macOS dianalisis level strings/load-command saja** (tidak ada disassembler Mach-O di lingkungan ini) — klaim level-kode F-4 hanya untuk linux+win64.
- Ketidakhadiran string bukan bukti absolut (pembatas metode dicatat pada berkas bukti); setiap vonis penting juga ditambat pada replikasi lintas-platform atau bukti wayar arsip.
- Hasil HARNESS-SELFTEST (25/25 + 7/7) memvalidasi MESIN harness saja; klien uji internal kebijakan dialing-nya bisa diatur pengembang — **bukan bukti perilaku klien resmi**; jalur hello-terenkripsi mock belum pernah diuji klien resmi (akan tervalidasi pada run pilot pasca-ratifikasi).
- Tidak ada klaim per-sesi §0.7; tidak ada register tertutup yang dibuka; prior statis X3 adalah PREDIKSI yang tetap wajib dibuktikan runtime.
