# Laporan eksekusi V26 — Fase 0 (baseline) + Fase 1 (perbaikan pembuktian)

**Tanggal:** 2026-12-17 · **Baseline dieksekusi:** `main @ b63f8ed` (audit 17 Desember 2026) · **HEAD akhir sesi:** `458378b` (via `09a888b`) · **Mandat:** master prompt 17 Desember 2026 (Fase 0–7, laporan Bahasa Indonesia)

## 1. Putusan: **NO-GO produksi (tetap)**

- **Target A (kesetaraan daemon):** kerangka pembuktian diperkuat penuh di sisi evaluator — tri-state persisted, UUID kanonik, identitas host fisik, gerbang all-attempts, jendela capture per attempt, dan probe diferensial framing-benar dengan regresi kasus-E 101-vs-100. Tidak ada sesi diferensial baru terhadap biner acuan (artefak acuan tidak tersedia di lingkungan sesi ini; manifest V20 berlaku). Lab v15 diperkirakan tetap MERAH jujur pada C1 (gerbang kini LEBIH KETAT, bukan dilonggarkan).
- **Target B (distribusi tanpa relay):** tetap NO-GO — F03 (self VPS0) dan F04 (penegakan runtime ≥2 host per arah per sesi) tetap terbuka; F05 tetap BLOCKED pada keputusan fabric operator (A1/A2). Tidak ada tindakan live apa pun di sesi ini.
- **Digest acuan (tidak berubah):** OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d x86-64 `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`; CLI 1.2.0.84 (ea6b6773cf) binary `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` (manifest `docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md`; status V20: artefak TIDAK hadir di lingkungan agen — pengadaan ulang milik operator).
- **Topologi uji lokal:** sandbox satu host, non-root, tanpa netns — lab v9/v15 tidak dapat dijalankan lokal (butuh root/CAP_NET_ADMIN); bukti lab hanya dari runner CI. Lab scale lokal gagal target throughput (lingkungan thread-budget, delta statistik nol — konsisten temuan V25); konvergensi 6,1 s (≤120 s) dan pemulihan 4,5 s (≤300 s) LULUS.
- **Batas izin yang dipakai:** perubahan kode + tes + dokumen non-terkunci + commit ke `main` dan push GitHub memakai PAT disposable operator (otorisasi briefing; hanya `main`, tanpa branch lain). Tidak ada rilis, penandatanganan, publikasi, deployment, biaya, akses host/DNS/Cloudflare/registrasi.

## 2. Fase 0 — Baseline terverifikasi ulang

| Pemeriksaan | Hasil |
|---|---|
| HEAD `main` = `b63f8ed1b5ad24128fb4c50a45f540f24dd06fb9` (00.10.15 WIB 17 Des) | COCOK |
| Delta `48041ea..b63f8ed` = `0bb590b` + `b63f8ed`, 57 berkas, +7.344/−2.428 | COCOK (git diff --shortstat) |
| PR terbuka | TIDAK ADA (18 PR closed; hanya 2 cabang: `main`, `v23/zero-relay-closure`) |
| Rilis terakhir | v1.6.0-beta.2 (2026-12-14, prerelease) |
| Checksum bukti V25 (`report/evidence/v25-differential-pinned-ref/`) | 16/16 OK (`sha256sum -c`) |
| CI run 49855582187 (b63f8ed) | 4 job; v15-lab GAGAL (C1, exit 1); build-test/scale-lab/v9-lab lulus (halaman run publik diverifikasi) |
| Klaim §1–§7 (path+baris) | Seluruh rujukan diverifikasi pada kode: tcpdump hanya attempt-1 D1 (§2.1), regex UUID menerima 36 tanda hubung (§2.2), retry memilih keberhasilan + F1 tanpa syarat persisted (§2.3), F01 penolakan V8 (`distribution.go:30–56`), F02 gate opt-in (`main.go:591–598`, `routeagent.go:499–501`), F03 agen hanya node (`main.go:482–497,652–654`), lossmeta cache 1 s/30 s (`lossmeta.go:57–65`), netgauge ticker 100 ms + b lokal+remote (`netgauge.go:204–246`), U-16 ganda (`UNKNOWN_BEHAVIOR.md:24,44`), manifest digest, matriks 142 ID/8 kelompok |
| Eksperimen §3 (framing NGP-12) | TERREPRODUKSI PERSIS: A=81, B=0, C=91, D=81, E=101 sampai "720 OK"; kasus E: kolom ack memuat dua JSON termasuk `b=130976,i=0`; A/C/D baris pertama t=0,0 s; B EOF dini |
| Suite lokal pada b63f8ed | gofmt, build, vet, unit (12 paket), race, e2e, cross-build amd64/arm64, bash -n (20 skrip), r15 (ALL PASS), parity (ALL PASS), semver (42/42), installer (ALL PASS), guest (tsc + 16/16) — SEMUA HIJAU; scale: throughput MISS 40,1% (lingkungan) |

## 3. Fase 1 — Perubahan (delta `b63f8ed..458378b`: 8 berkas, +765/−51)

| ID | Status akhir sesi | Tindakan, tes, dan bukti |
|---|---|---|
| §2.2 UUID | **CLOSED AT SOURCE** (PASS_UNIT) | `internal/sessioneval/sessioneval.go`: `uuidShapeRE` kini kanonik 8-4-4-4-12 (string 36-tanda-hubung DITOLAK sebagai invalid R9); `canonUUID` menormalkan ke huruf kecil sehingga UUID beda kapital dari dua worker menyatu menjadi SATU sesi dan `-expect-uuid` cocok case-insensitive. Tes: `TestV26MalformedUUIDShapesRejected` (7 bentuk salah), `TestV26CanonicalCaseInsensitiveUUID`. |
| §2.2 host fisik | **CLOSED AT SOURCE** (PASS_UNIT) | `WorkerInput.Host` (label `host=` opsional; default = ID): dua proses pada satu mesin = SATU host untuk `MinHostsPerDirection` (§9 "satu host dengan banyak proses tetap dihitung satu"). `DLHosts/ULHosts` mengumpulkan label host fisik. Tes: `TestV26TwoProcessesOnePhysicalHostIsOneHost` (+ kontrol tanpa label = perilaku pra-V26 tetap PASS). |
| §2.2 dua klien NAT | **COVERED** (PASS_UNIT) | `TestV26TwoNATClientsEachSessionJudged`: dua sesi bersamaan (dua UUID di balik NAT sama) masing-masing dinilai; sesi dominan bersih tetapi sesi kedua UL=0 kontributor → attempt klien-sukses GAGAL; pin `-expect-uuid` menegakkan hanya sesi terpin (R6). |
| §2.3 persisted tri-state | **CLOSED AT SOURCE** (PASS_UNIT) | `ClientInput.PersistedMissing/PersistedInvalid`: nilai hilang atau salah tipe pada attempt klien-sukses memblokir putusan di NOT_VERIFIED (bukan false diam-diam); attempt fail-closed (exit≠0) tetap dinilai perilakunya saja. CLI: flag `-client-persisted-raw true\|false\|missing\|<salah-tipe>`. Tes: `TestV26PersistedMissingBlocksClientSuccess`, `TestV26PersistedWrongTypeBlocksClientSuccess`, `TestV26PersistedMissingDoesNotBlockFailClosedAttempt`. |
| §2.3 retry & gerbang all-attempts | **CLOSED AT SOURCE** (wrapper; PASS_LAB menyusul CI) | `tests/v15/anycast-lab.sh`: `eval_all_attempts()` memindai SEMUA JSON attempt per fase — dua keluaran terpisah (`ever_pass` + pelanggaran): attempt klien-sukses dengan putusan ≠ PASS adalah pelanggaran menetap yang MENGHALANGI acceptance meski retry berikutnya lulus. D1/C1/F1 memakai gerbang ini; F1 kini juga mensyaratkan `persisted=false` pada kondisi break dan akhir (bug §2.3 "F1 tidak mensyaratkan persisted=false"). Parsing persisted memakai `persisted_raw()` (true/false/missing/invalid:X). |
| §2.1 jendela capture | **CLOSED AT SOURCE** (wrapper; PASS_LAB menyusul CI) | `start_capture/stop_capture`: setiap attempt D1/C1/F1 mendapat jendela tcpdump sendiri per worker (`cap-<fase>-attempt-<n>.pcap`, terbatas 45 s/100k paket, filter host klien), dengan batas UTC jendela + jumlah paket direkam ke evidence.txt. Pra-V26 hanya attempt-1 D1 yang terekam (pcap C1 tidak pernah ada — temuan §2.1). Artefak CI: glob diperluas `cap-*.pcap`. |
| §3 parser NGP-12 | **CLOSED AT SOURCE** (PASS_UNIT, self-test CI) | `tests/differential/ngp12_probe.py`: satu pembaca per socket, framing berbasis delimiter dengan buffer sisa (leftover diekspos — record terpotong tidak pernah hilang diam-diam), ack = record pertama saja, timestamp per-record, klasifikasi close (eof/rst/timeout/open). `naive_ack_read()` mempertahankan simulasi pembacaan lama sebagai kontras regresi. Tes `test_ngp12_probe.py`: 34 pemeriksaan — pengiriman ter-chunk (1,2,7,31,64,4096,penuh), record terpotong, dekomposisi ACK gabung (kasus E), replay bukti arsip (101-vs-100 standing regression). Masuk CI (step baru build-test). |
| §3 U-16 ganda | **CLOSED** (dokumen) | `docs/research/rea/UNKNOWN_BEHAVIOR.md`: penomoran bagian ganda dirapikan (dua "## 2" → §2–§5 berurutan); baris lama (zero-relay) diberi label `U-16 (legacy, superseded)` — histori dipertahankan, ambiguasi ID hilang. |
| F08 | **SEBAGIAN (sisi evaluator diperkuat)** | Tri-state persisted + UUID kanonik + host fisik + all-attempts kini menutup celah wrapper §2; sisi akuntansi byte per PID/socket pada event daemon belum diperluas. Selisih UL 12.288.000.000 byte (§1) belum dianalisis ulang — menunggu pcap per-attempt dari CI run berikut. |
| F13 | **CI diperluas** | Step baru "V26 differential-probe framing self-test" (build-test job). |
| F01–F07, F09–F12, F14–F15 | Tidak berubah dari V25 | F01 dipertahankan (verifikasi ulang `distribution.go:30–56` menolak 7 kunci lama + anycast-ecmp sah + EDGE_URL ditolak); F02 opt-in tetap; F03/F04/F05 tetap terbuka/blocked; F06 race hijau; F07 merge hijau (300 iterasi). |

## 4. Rekap verifikasi (suite lokal pada state final `458378b`)

| Butir | Hasil |
|---|---|
| gofmt -l cmd internal | KOSONG (hijau) |
| go build ./... | OK |
| go vet ./... | OK |
| go test ./cmd/... ./internal/... (-count=1) | 12 paket ok (termasuk sessioneval 8 tes V26 baru) |
| go test -race ./cmd/... ./internal/... | 12 paket ok |
| go test ./tests/e2e/... | ok |
| cross-build amd64+arm64 | OK |
| bash -n (semua *.sh) | OK |
| tests/v15/r15_regression.sh | ALL PASS (R1–R11 tetap ditolak benar lewat jalur pemanggil nyata) |
| tests/config/parity.sh | ALL PASS |
| tests/installer/semver_test.sh | 42/42 |
| tests/installer/run.sh | ALL PASS |
| guest (tsc + vitest) | 16/16 |
| tests/differential/test_ngp12_probe.py | ALL PASS (34 pemeriksaan) |
| tests/scale/run.sh (lokal) | konvergensi 6,1 s LULUS; pemulihan 4,5 s LULUS; throughput 40,1% MELESET (lingkungan sandbox thread-budget; runner CI adalah acuan) |
| tests/v9, tests/v15 lab | NOT_RUN lokal (butuh root/netns) — bukti dari runner CI |

## 5. Hipotesis C1 (§5) — mekanisme terkonfirmasi di kode, pengujian terkontrol TIDAK RUN

Mekanisme §5 terverifikasi ada di kode pada HEAD: `UploadBytesPeers` (`lossmeta.go:250–263`) hanya membaca cache agregat controller (dingin untuk UUID baru saat controller mati → `(0, false)`); `netgauge.go:204–210` menambahkan remote hanya bila tersedia → nilai `b` UPLOAD_STATS mencerminkan registry lokal saja. **Belum terbukti CLI resmi memakai nilai b satu socket** — sesuai mandat, TIDAK ada perubahan desain berdasarkan dugaan. Pengujian terkontrol §5 (acuan satu mesin, dua worker controller hidup/mati, heartbeat 2 s vs 30 s) membutuhkan biner acuan + CLI yang tidak hadir di lingkungan ini. Jendela pcap per-attempt yang baru (cap-c1-attempt-*.pcap dari CI run berikutnya) adalah prasyarat terkecil untuk rekonsiliasi level paket C1.

## 6. Rollback, blocker, tindakan eksternal

- **Rollback:** dua commit di `main` di atas b63f8ed (`09a888b` + `458378b`, total 8 berkas +765/−51); `git revert 458378b 09a888b` memulihkan keadaan penuh. Tidak ada sistem live yang tersentuh.
- **CI pada 458378b (TERVERIFIKASI pasca-push, run #805):** build-test **SUCCESS** (termasuk step diferensial baru "V26 differential-probe framing self-test"); scale-lab **SUCCESS**; v9-lab **SUCCESS**; v15-lab **FAILURE** pada C1 — **merah jujur sesuai prediksi**: `attempts=3 ever_pass=0 violations=3` (semua attempt klien-sukses exit=0 persisted=False namun evaluator rc=1; attempt-1 2/2 DL/UL, attempt-2 2/3, attempt-3 1/2 host); D1 **PASS** attempt-1 (3 DL/3 UL, attr 100,0%/111,4%, all-attempts compliant); F1 **PASS** (non-publishing verified, all-attempts compliant, withdraw offset 5510010). Jendela capture per-attempt V26 aktif di runner: `cap-d1-attempt-1.pcap`, `cap-c1-attempt-{1,2,3}.pcap`, `cap-f1-attempt-1.pcap` — pertama kalinya C1 memiliki bukti pcap untuk rekonsiliasi akar masalah. Run #804 (09a888b) dan #806 (2f7f30c) mengikuti pola identik (v15-lab C1 satu-satunya merah).
- **Blocker tersisa (urutan P0):** C1 akar masalah (rekonsiliasi pcap per-attempt); F03 kesetaraan self VPS0 (implementasi agen loopback + E2E lab fabric); F04 penegakan runtime per sesi (tergantung F05); F05 keputusan fabric A1/A2 (operator); migrasi judge lab v9 ke evaluator produksi; pengujian terkontrol §5 (butuh biner acuan + CLI dari operator).
- **Tindakan eksternal yang dibutuhkan:** (1) CI run pada 458378b berjalan dan artefak v15-lab (eval/*.json + cap-*.pcap) diunduh untuk analisis C1; (2) keputusan fabric A1 vs A2 beserta aset/izin (F05); (3) penyediaan artefak acuan (OoklaServer 2.11.5.2 f19e5ed2 + CLI 1.2.0.84 31f1124c) di lingkungan analisis sah untuk pengujian terkontrol §5 dan pembanding pascapatch HEP-18; (4) putusan re-pin acuan (2.11.5.2 tetap vs ≥2.11.7) sebelum Gate A.
- **Catatan kejujuran:** semua status berlaku untuk kombinasi SHA `458378b`, digest acuan terpin, konfigurasi lab, dan topologi satu-host sandbox; PASS di sini bukan ACCEPTED fisik. Skrip diferensial arsip (report/evidence/) TIDAK diubah — bukti beku dipertahankan; probe baru hidup di tests/differential/.

### Koreksi V27 (2026-12-18, setelah perubahan nyata)

Bagian §6 pada laporan ini yang mendeskripsikan cacat pembuktian telah dieksekusi pada V27 (rincian: report/2026-12-18-v27-phase1-execution.md). Perubahan nyata pada SHA commit V27:

- Probe NGP-12 kehilangan seluruh sampel saat koneksi tetap terbuka (close_kind basi dari fase HELLO/UPLOAD melewati loop statistik; satu stempel waktu untuk seluruh batch) — diperbaiki dengan pembacaan berbingkai receive()/reply() dan direproduksi dalam suite CI (tests/differential/test_ngp12_probe.py: 34 pemeriksaan framing tetap + empat kasus live-peer + kasus negatif ACK salah, reply gabungan, RST, stream aktif tanpa batas, ekor terpotong, burst 5000 sampel).
- Evaluator menerima persisted salah tipe (string "False" == boolean false) dan field wajib bernilai nol (exit tidak disuplai = sukses klien) — kini -client-exit wajib, persisted eksplisit, persisted=true ditolak sebagai PUBLISHING (NOT_VERIFIED + alasan penghentian retry), dan pemindai all-attempts bersifat bijektif terhadap inventaris attempt (tests/v15/persisted_typed.py, tests/v15/eval_attempts.py; empat kontracontoh audit kini ditolak permanen di tests/v15/r15_regression.sh seri V27).
- Format tanggal literal ".3NZ" pada jendela capture dan absennya diagnostik satu-run — diganti %FT%T.%3NZ + waktu monoton + pemeriksaan readiness + stderr tcpdump dipertahankan + sidecar mesin per attempt (paket, waktu paket pertama/terakhir, sha256, alasan berhenti) + manifest mesin dan ringkasan tersamarkan per attempt ke job summary (tests/v15/lab_manifest.py + langkah always() di .github/workflows/ci.yml).
- Belum ditutup oleh perubahan ini (tetap terbuka): pengikatan putusan ke -expect-uuid (menunggu bukti kaitan result.id ↔ HI ↔ INITPLOSS ↔ socket, Fase 2) dan label host= fisik untuk profil REAL (menunggu pemetaan host fisik; lab memakai namespace worker logis).

## 7. Status istilah

Dokumen ini memakai status sesuai mandat: IMPLEMENTED/TESTED (lokal, bukti suite §4), IMPLEMENTED — NOT ACCEPTANCE VERIFIED (gerbang wrapper menunggu PASS_LAB dari CI runner), NOT_RUN (lab v9/v15 lokal; pengujian terkontrol §5), BLOCKED — EXPLICIT REASON (F03/F04/F05, artefak acuan), PHYSICAL ACCEPTANCE REQUIRED (Gate A–E).
