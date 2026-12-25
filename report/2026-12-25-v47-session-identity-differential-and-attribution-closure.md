# 2026-12-25 — V47 — Identitas sesi protokol terpecahkan penuh di jalur diferensial: hello 3-token klien resmi TERBUKTI membawa UUID sesi dan reference daemon MENDAFTARKAN sesi (validasi RS256 asinkron + denyInvalid terdekripsi); parity fix native menutup celah atribusi TCP V46-09 (nol byte payload tak teratribusi, dua generasi klien, lab); perbaikan produk WS-lane; NO-GO distribusi dikonfirmasi ulang dengan model protokol lengkap

**Sesi:** V47 · **Baseline awal:** `main` `3567968` (V46 final; CI run #51737240180 SUCCESS pada SHA eksak; status kerja bersih, nol commit pasca-V46) · **Prioritas operator:** CRITICAL · **Mandat:** MASTER PROMPT V47 (reverse-engineering-driven architecture breakthrough) · **Disiplin P1 opsi (a)** dipegang pada SEMUA peluncuran klien resmi sesi ini (`persisted=false` dari JSON klien sendiri pada seluruh run; nol publikasi hasil).

## 0. Ringkasan satu paragraf

V47 menjawab pertanyaan identitas-sesi terakhir yang diwarisi dari V46
(hello 3-token `HI <uuid> <RS256 JWT>` milik klien 1.3.0.102) dengan
program diferensial laboratorium terisolasi melawan biner acuan
OoklaServer 2.11.5.2 ter-pin plus instrumen tangkap-hello penuh: **argumen
uuid hello TERBUKTI adalah UUID sesi klien** (bentuk UPPERCASE dari
result id; klaim `data.guid` JWT mengulang UUID yang sama), **reference
daemon MENDAFTARKAN sesi dari bentuk hello itu** (INITPLOSS menjawab OK
seketika; gerbang F3 terbukti ulang lewat kontrol tanpa-HI), **validasi
RS256 berjalan ASINKRON dan menarik kembali sesi bila gagal** (dengan
`clientAuthToken.denyInvalid=true` koneksi di-disallow — baris log
terekam), **gerbang token adalah parse struktural** (header/claims harus
JSON base64url; segmen tanda tangan bebas), dan **registry loss
case-sensitive dengan klien mengirim UPPERCASE di kedua jalur TCP+UDP**
(penyebab tampilan "lowercase udp uuid" pada bukti lama terbukti artefak
instrumen mock yang men-lowercase — dikoreksi). Implikasi jujur: lengan
native pra-V47 (HELLO tanpa pendaftaran sesi) adalah **defek parity
jalur-accept**, dan memperbaikinya **menutup celah atribusi TCP V46-09
secara end-to-end**: sesi 1.3.0.102 DAN 1.2.0.84 melawan daemon native
ter-patch kini menghasilkan event payload ter-atribusi-sesi dengan NOL
byte tak teratribusi, dengan perilaku jalur-tolak identik-byte terhadap
acuan. **Tidak ada mekanisme distribusi baru ditemukan — Distribusi C
tetap TECHNICAL NO-GO** (dikonfirmasi ulang dengan model protokol
lengkap); yang berubah adalah rantai bukti G3 masa-depan kini valid
secara protokol.

## 1. Temuan diferensial inti (bukti: [report/evidence/v47-re-hello-differential/](evidence/v47-re-hello-differential/))

| Eksperimen | Temuan |
|---|---|
| **E1** tangkap-hello penuh (mock instrumen V47; 9 replikasi) | `HI <UUID-UPPER> <JWT RS256>`; UUID == result id (upper); JWT: aud `ookla-server`, iss `ookla`, kid `ServerTokenDev-0`, `data.guid` == UUID yang sama, exp=iat+180 dtk, klaim deviceId/model/ip/ua/app/version |
| **E1i** kasus wire RAW uuid UDP | SEMUA UPPERCASE (loaded + unloaded); mock v45/v46 men-lowercase `parts[3]` — artefak instrumen, dikoreksi (`uuid_raw`) |
| **E2b/E5** sesi-vs-gerbang pada acuan | `INITPLOSS` tanpa HI → ERROR (kontrol C0); `HI <uuid> <JWT asli>` → HELLO + **INITPLOSS OK pada t=0** (sesi terdaftar); deret waktu M1: t=+5 dtk dst INITPLOSS → ERROR (sesi ditarik validasi asinkron) sementara PING tetap PONG |
| **E2c/E4** denyInvalid=true + anomali cold-start | acuan mencatat `Connection disallowed due to invalid client token` (juga untuk token ASLI segar — lab tak bisa mengambil kunci verifikasi Ookla, kelas 403 yang sama) dan `Disconnect Exception: JWT parsing failed: Not a valid JWT: garbage`; reply pertama daemon dingin bisa tertunda belasan detik — bahaya instrumen didokumentasikan |
| **E6c** matriks batas parse token (S1–S8) | header/claims wajib JSON base64url; segmen tanda tangan bebas (boleh kosong); `a.b.c`/`aaa.bbb.ccc`/claims-non-JSON → close; tanda-tangan-mutasi/tr token → HELLO |
| **E6** sensitivitas-kasus registry loss | announce UPPERCASE + datagram lowercase → DROPPED acuan; kasus-sama → RECV + PLOSS terhitung; klien resmi UPPERCASE di semua jalur sehingga tak pernah tergigit |
| **E7** acuan vs native ter-patch (probe sama) | jalur-accept: sesi terdaftar, INITPLOSS OK di SEMUA t (deviasi terdokumentasi: tanpa retraksi asinkron); matriks batas S1–S8 IDENTIK-byte |
| **E8/E8b** end-to-end klien resmi → native ter-patch | 1.3.0.102: EXIT=0, `persisted=false`, **payload TCP tak-teratribusi = 0 byte**, UUID sesi pada event TCP+UDP, rekonsiliasi byte server-klien utuh; kontrol 1.2.0.84: identik |
| **Watch** | konfigurasi hidup (tangkapan pihak-pertama 2026-12-25): TIDAK ada kunci D5/D6; kanal CLI: 1.3.1/1.4.0 → 403, 1.3.0.102 tetap terbaru |

## 2. Perubahan produk (minimal, bukti mendahului kode)

1. **`internal/native/netgauge.go`** — lengan HI 3-token kini
   memvalidasi argumen uuid, **mendaftarkan sesi**
   (`cs.uuid`/`registerSession`/`GuardRegisterConn`) dan menjawab HELLO
   (jalur-accept acuan); gerbang bentuk-karakter digantikan parse
   struktural acuan (`parsesAsClientJWT`); argumen uuid cacat → ERROR
   (bukan strike). Deviasi terdokumentasi: tanpa validasi RS256 asinkron
   (daemon offline tanpa material kepercayaan Ookla — postur yang sama
   sejak awal, kini eksplisit).
2. **`internal/native/ws.go`** — DOWNLOAD jalur WS kini mengisi registry
   `downloadSessions` per sesi (temuan audit: sensus guard F04 dan
   `DownloadSummaries` sebelumnya buta terhadap byte WS; regresi
   `v47_wsdownload_test.go`).
3. **Paket dokumentasi V47** — 12 dokumen di `docs/v47/` (baseline,
   rencana RE, mesin-status protokol, analisis identitas sesi, register
   hipotesis, matriks eksperimen, register penolakan, kandidat
   arsitektur, desain atribusi G3, laporan eksekusi, traceability,
   antrean keputusan operator) + bukti lengkap + alat lab.

Pengujian: unit V47 baru (4 tes + 7 sub-kasus + regresi WS), suite unit
penuh, race, e2e battery, R15 evaluator-integrity (seluruh penolakan
berlaku), AUD-38, E3 replay, ngp12 self-test, parity config, gofmt, vet,
shell — **hijau lokal semua**; evaluator TIDAK diturunkan.

## 3. Vonis

- **R1–R5 PASS** (R5 = NO-GO terdokumentasikan dengan bukti), **R6 G3
  TIDAK TERPENUHI secara jujur** (atribusi ≠ distribusi; kombinasi
  01/12/02/012 tetap tak tertutup), **R7 PASS**, **R8 operator-only**.
  G1/G2/G4/G5 tak berubah dari V46; G3 FAIL; G6 NOT_VERIFIED →
  **BETA_READY tetap NO**.
- **Distribusi C tetap TECHNICAL NO-GO — kini dengan model protokol
  LENGKAP**: tidak ada transisi protokol yang dapat memperkenalkan
  server fisik kedua (respons fixed-form; alamat ter-pin di klien;
  validasi token hanya menggerbangi serving, bukan pemilihan endpoint).
- Item operator baru: V47-Q1/Q2 (upacara rilis beta.6 + deployment
  ter-tanda tangan + SATU attempt fleet nonpublishing 1.3.0.102 sebagai
  baris bukti ter-atribusi penuh pertama — bukan klaim G3),
  V47-Q3 (deviasi denyInvalid — rekomendasi dipertahankan),
  V47-Q4 (catatan integritas instrumen). Rincian:
  [docs/v47/V47_OPERATOR_DECISION_QUEUE.md](../docs/v47/V47_OPERATOR_DECISION_QUEUE.md).

## 4. Disiplin

Nol publikasi hasil (semua `persisted=false`); nol modifikasi klien; nol
relay (perubahan internal server: pembukuan sesi); nol mutasi
DNS/Cloudflare/registrasi/fleet; kredensial tak masuk bukti (JWT pada
berkas bukti semuanya kedaluwarsa ≤180 dtk dan khusus vantage lab);
acceptance TIDAK diturunkan; gerbang dievaluasi jujur.
