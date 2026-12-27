# V53 — Implementation Plan (pekerjaan konkret, berurutan nilai, tanpa overengineering)

**Document ID:** SSC-V53-IMPLPLAN · **Tanggal:** 2026-12-28 · **Mandat:** §18, §19 deliverable 17

## P0 — KEAMANAN (SEGERA; prasyarat tanda tangan operator G6)

1. **ROTASI secret UAEG VPS-1** (nilai tidak direproduksi di dokumen; file terpapar: `report/evidence/v45-xseries-runtime/lab-tools/v45_live_run.py`; key-id `k-9906c5d6c249`; terpapar publik di 24 commit; terverifikasi MASIH VALID 2026-12-28 — dipakai lead untuk probe read-only hari ini):
   - Prosedur sah (operator/eksekutor via kanal MCP UAEG yang berlaku): buat key agent baru (permission "all" pengganti) → uji MCP session baru → matikan/hapus key `k-9906c5d6c249` ("debian") → catat rotasi di ops audit. **Git history TIDAK di-force-push** (di luar wewenang; sanitasi-forward sudah dilakukan; rotasi = solusi kriptografisnya).
   - Catatan: secret VPS-0 (key "speedtest") dan VPS-2 (key "SpeedtestServer") TIDAK pernah terpapar (verified pickaxe atas prefiks masing-masing: nol commit).
2. Adopsi **`tools/v53-secret-scan.py` + `tools/v53-sanitize.py`** (di-commit V53) sebagai gerbang WAJIB sebelum setiap push evidence; kategori: JWT (semua bentuk), bearer, license keys, private keys, auth headers, cookies, uaeg_/github_pat_/cfk_/cfut_ prefixes, firebase/api key.
3. Rotasi REKOMENDASI lain (low-risk, semi-public): tidak ada yang aktif; `app.licenseKey` = milik Ookla terdistribusi ke semua klien (tidak dapat dirotasi operator) — disanitasi dari evidence, dicatat sebagai kategori.

## P1 — Watch-cycle otomatis (instrumentasi; nilai tertinggi-biaya terkecil)

**Status: `tools/v53-watch.sh` SUDAH ADA (dibangun sesi paralel V53; 5 kanal + ALARM-on-move; sengaja tidak di-wire ke CI agar probe jaringan tidak memerahkan CI).** Item P1 di bawah adalah PERLUASAN di atasnya:
- Tambahkan kanal-kanal baru dari temuan RE sesi ini: `api/windows/config.php` (diff kunci strategi + daftar server), hash katalog APK Android (Aptoide "appupdater") + versi listing iOS, kontrak-oracle `sdk/v1/*` (perubahan kontrak/endpoint = ALARM), dan `grep upload.connectionStrategies` pada bundle.
- Jalankan `tools/v53-secret-scan.py` atas output watch setiap siklus (gerbang higiene §16).
- `tools/v53-watch.sh` (jadwalkan mingguan + manual hari-rilis; output `report/evidence/v53-watch/<date>/`; jalankan juga `tools/v53-secret-scan.py` atas output): (jadwalkan mingguan + manual hari-rilis; output `report/evidence/v53-watch/<date>/`; jalankan juga `tools/v53-secret-scan.py` atas output):
1. `https://www.speedtest.net/` → hash bundle; jika berubah: unduh + grep `speedtestJsEngine` version/commit, `upload.connectionStrategies`, `clientAuth`, `getResponseHeader`; ALARM jika commit ≠ `b6ba2b05` ATAU strategi upload muncul.
2. `cli.speedtest.net/api/cli/config` (UA klien) → ALARM jika: kunci D5-class muncul, `message.priority=fatal`.
3. `www.speedtest.net/api/windows/config.php` → diff kunci; ALARM jika connectionStrategies/numServers/host2 muncul.
4. Kanal CLI: HEAD `install.speedtest.net/app/cli/ookla-speedtest-<v>-<platform>` untuk v ∈ {1.3.0,1.3.1,1.4.0,2.0.0,3.6.0} × platform inti; ALARM jika versi baru 200.
5. Kanal desktop: sha `speedtestbyookla_x64.msi`; kanal mobile: hash katalog APK (Aptoide "appupdater") + versi listing iOS; ALARM jika berubah → jalankan prosedur §P1.6.
6. **Prosedur hari-rilis** (prasyarat sebelum vonis diperbarui): unduh artefak baru → strings-sweep kategori matriks V53 → differential hello/dial instrumen V47 → probe config plane terkait → laporan diff singkat ke report/ (tanpa klaim status naik tanpa runtime).
7. `install.speedtest.net/ooklaserver/stable/…` sha vs pin `ce180aa3…`; paritas node `/hello`+`/capabilities` (via MCP read-only).
8. `sdk-api-router` kontrak-oracle ulang (appName…deviceModel) — perubahan kontrak/endpoint = ALARM.

## P2 — Admission fail-fast saat jenuh (prototipe lab; DESAIN → build setelah persetujuan operator)

1. Implementasi minimal node-lokal: threshold EWMA+cap sesi → SYN-drop/RST baru dengan hysteresis; matikan saat drain (sesuai S4).
2. Uji lab dulu (instrument nonpublishing preseden V45 P1(a)): 2 daemon + klien resmi: (a) node jenuh → sesi BARU pindah kandidat (B11) dengan EXIT=0; (b) sesi BERJALAN di node jenuh tidak terputus (E8 isolation); (c) false-positive rate pada traffic normal.
3. Gate promote: persetujuan operator (perilaku produksi baru) + bukti (a)-(c) + dokumentasi runbook.

## P3 — Rekomendasi keputusan operator (antrean; format siap-jawab)

| ID | Keputusan | Dasar |
|---|---|---|
| Q-V53-1 | Ratifikasi rotasi UAEG VPS-1 + adopsi secret-scan sebagai SOP | §16; P0 |
| Q-V53-2 | Disposisi H52-10 (multi-registrasi satu-metro; jalur R1) | H52-10 + E-D |
| Q-V53-3 | Evaluasi komersial Speedtest Custom (jalur R2; khususnya pertanyaan pra-jual: kendali server-list licensee) | H53-09 |
| Q-V53-4 | Status routeplane VIP/ECMP (nonaktif-default + deprekasi terjadwal) | H53-11 |
| Q-V53-5 | Re-buka AUD-35 (latency steering) sebagai lever per-CLIENT eksplisit? | kapasitas audit §3 |
| Q-V53-6 | Disposisi formal G3 (klausul V30) dengan peta tiga rute R1/R2/R3 | vonis V53 |
| (lanjutan antrean lama P1/P4/P5/P8/P9 tetap; tidak diubah V53) | | |

## P4 — Yang TIDAK dikerjakan (disiplin)

Tidak ada implementasi delegasi/SAED/token-endpoint; tidak ada relay/distributor; tidak ada fitur dashboard; tidak ada perubahan evaluator/ambang/dokumen LOCKED; tidak ada modifikasi klien dalam bentuk apapun; tidak ada deploy eksperimen ke node produksi (semua eksperimen V53 = klien-side/namespace-lab atau read-only fleet).

## P5 — Kriteria penerimaan pekerjaan

- P0: rotasi tereksekusi + secret-scan hijau pada evidence V53 push (sudah; scan NOL HIT non-fixture).
- P1: skrip end-to-end dari repo, satu siklus manual dicatat sebagai contoh (evidence/2026-12-28 run lead = contoh pertama), output ber-diff.
- P2: laporan lab (a)-(c) + tanda persetujuan.
- Semua commit: pesan jelas + rujukan V53; evidence di `report/evidence/v53-mandate/` (CONTRACT §0.5).
