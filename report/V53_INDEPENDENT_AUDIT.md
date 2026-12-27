# V53 — Independent Audit (audit independen atas paket V53; temuan + resolusi)

**Document ID:** SSC-V53-INDEPAUDIT · **Tanggal:** 2026-12-28 · **Mandat:** §14 Agent 8, §20 G5
**Metode auditor:** verifikasi silang SEMUA angka klaim dari berkas bukti mentah (rekomputasi lokal, bukan membaca ringkasan lead); pengecekan disiplin label; uji kepatuhan kendala beku; uji kejujuran gate; pemburitan overclaim; scan rahasia; konsistensi internal lintas 19 dokumen. Laporan penuh auditor: workspace `investigation/v53-audit/AUDIT_REPORT.md` (sesi lead); ringkasan + resolusi di bawah.

## 1. Vonis auditor

**PASS-WITH-FINDINGS** — "paket pada dasarnya bukti yang jujur: klaim utama (E-D round-robin, E-F atribusi, matriks kanal, audit keamanan) semuanya rekomputasi eksak dari berkas mentah; label disiplin; gate tidak di-inflasi" — dengan 4 temuan MAJOR yang menuntut koreksi sebelum push. **Semua temuan telah DIREKONKILIASI oleh lead sebelum push V53** (tabel di bawah).

## 2. Temuan + resolusi

| # | Tingkat | Temuan auditor | Resolusi lead (status) |
|---|---|---|---|
| 1 | MAJOR | Transposisi byte E-D: tabel web-RE menulis gslnetworks=202,4 MB / hkt=639,7 MB — mentah menunjukkan kebalikannya | **DIPERBAIKI** di V53_WEB_CLIENT_RE §3.1 + EXP_RESULTS (gslnetworks 639.659.268 B / hkt 202.434.965 B; koneksi 28/14 tetap benar) |
| 2 | MAJOR | Klaim E-A (24/24 + swap 25/25) melebihi bukti ter-arsip: log asli hanya menampung SATU run (24/24→.3) + probe; log ter-truncate saat restart; CDP run pertama tidak diarsipkan; "25" tak berdasar | **DIPERBAIKI DENGAN RE-RUN**: pasangan v2 ter-arsip penuh (log append-mode + penanda RUN + CDP JSON × 2): RUN 1 = 24/24→.2; RUN 2 (swap) = 24/24→.3; klaim seluruh laporan disinkronkan; catatan instrumen ditulis di EXP_RESULTS |
| 3 | MAJOR | Log mentah E-B/E-B2 tidak terkurasi; "gelombang 10–15" salah satu wave | **DIKURASI** (`lab-b-server.jsonl` 64 baris; `lab_b_dns_run_short/long.log`); angka diperbaiki: kueri ke-2 +63,090 s; beralih gelombang **9** (0–8→10.0.0.2=36 fetch; 9–15→10.0.0.3=28 fetch); MANIFEST di-rebuild |
| 4 | MAJOR | G5 mengutip dokumen yang belum ada (V53_INDEPENDENT_AUDIT.md) | **DITUTUP** dengan dokumen ini (audit dijalankan SEBELUM push; temuan dimasukkan; koreksi diterapkan — siklus audit-2-tahap tercatat) |
| 5 | MINOR | "38 koneksi TCP" → 36 TCP + 2 port UDP loss | Diperbaiki (EXP_RESULTS, SERVER_PROTOCOL_RE) |
| 6 | MINOR | "146 POST /upload" → 73 OPTIONS + 73 POST | Diperbaiki (Web-RE, EXP_RESULTS) |
| 7 | MINOR | Off-by-one gelombang E-B2 | Diperbaiki (lihat #3) |
| 8 | MINOR | E-E "hello+download 775.002.039 B" ambigu | Diperbaiki: hello 1.096 B + download 775.002.039 B |
| 9 | MINOR | CLI_RE "freebsd13 (.pkg + .tgz)" — .tgz tak ada | Diperbaiki (.pkg saja) |
| 10 | MINOR | Prefiks secret aktif (8 karakter) tercetak di dua laporan — melanggar disiplin sendiri | DIPERBAIKI: semua prefiks nilai dihapus dari laporan (key-id + nama file tetap untuk tindakan rotasi) |
| 11 | MINOR | Tools ter-commit memakai path placeholder — tak bisa dijalankan | DITULIS ULANG: argv + default relatif repo; scan ter-verify jalan di repo (NOL HIT selain fixture uji Redact()) |
| 12 | MINOR | GUID hasil E-D hanya ter-evident dari tangkapan 403 (bot-protect) | Catatan ditambahkan: publish terkonfirmasi dari URL final sesi browser (result/20072990416); halaman hasil bot-protected untuk curl — bukti URL final ada di record sesi lead; ditandai jujur |
| 13 | NIT | 24/93 E-D tanpa loadingFinished; "268" mencakup 29 hello; atribusi IP upload 141/146 (host-level 146/146 tetap) | Caveat ditambahkan di EXP_RESULTS + Web-RE |

## 3. Verifikasi angka auditor (rekomputasi independen)

| Klaim | Rekomputasi auditor | Hasil |
|---|---|---|
| E-D 268 req / 93 dl / 4 IP / 1,95 GB | 268 / 93 / 4 / 1.946.044.881 B | ✓ |
| E-D per-host bytes hkbn/fdcservers | 411.019.947 / 692.930.701 | ✓ |
| E-D per-host gslnetworks/hkt (pra-koreksi) | dibalik | ✗ → diperbaiki (lihat #1) |
| E-F klien/server byte, rasio 1,066×/1,013×, GUID match, 353 event, 25,9 s | eksak semua | ✓ |
| Matriks kanal 20×200 / 12 platform / 108×403 | 20/12/108 (URL ke-129 = probe tambahan yang dicatat auditor) | ✓ (dengan catatan 128+1) |
| Sanitasi 26 file; hash manifest | 26/26 cocok; scan auditor nol nilai rahasia | ✓ |
| Referensi sha `ce180aa3…` | re-hash tarball: cocok | ✓ |
| Bundle sha/ukuran, engine 3.1.3/b6ba2b05, numServers:4, D5-absent config.php/CLI, message-warning | semua | ✓ |

## 4. Konfirmasi kekuatan (auditor)

E-F "flawless" (semua angka rekomputasi); MANIFEST 113/113 hash terverifikasi; sanitasi eksak tanpa nilai tersisa; kejujuran gate (G3-A/B benar FAIL; daftar terlarang §20 dipatuhi; baris attempt eksplisit non-klaim); kepatuhan kendala PASS (nol relay, nol modifikasi klien, DNS hanya instrumen lab nonpublishing, VIP/ECMP diusulkan OFF sesuai V30 §2, VPS-0 satu-satunya Controller).

## 5. Pernyataan G5

Gate G5 (reproduksi & audit independen) untuk paket V53: **PROSES PASS** — audit dijalankan sebelum push, semua temuan direkonsiliasi, dan angka-angka kanonis kini ter-reproduksi dari bukti ter-arsip di repo. Sisa keterbatasan yang dinyatakan auditor tetap berlaku sebagai batas vonis (browser lain, mobile payload, desktop runtime — semua sudah berlabel NOT-TESTED/UNKNOWN di dokumen V53).
