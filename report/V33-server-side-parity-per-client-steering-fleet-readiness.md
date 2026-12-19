# V33 — Server-side parity, per-client steering, fail-fast, and fleet beta readiness

**Tanggal:** 19 Desember 2026 (WIB) · **Sesi:** eksekusi MASTER PROMPT V33 dari HEAD aktual
**Baseline awal:** `main` = `d6c433c53b3f07afa51fb5a62aeb82c6aa980447` (diverifikasi live via API GitHub)
**Peran:** Agent Executor sekaligus Reviewer · **Mode:** evidence-first, controlled, tanpa mutasi host produksi
**Prinsip:** server-side only, zero-relay, satu produk Go, perubahan minimum, tanpa over-engineering.

---

## 0. V33 EXECUTION SUMMARY (format §14)

```text
REPOSITORY / BRANCH / EXACT HEAD SHA = smahud/SpeedtestServerSwarm / main / d6c433c (awal) -> <SHA-push-sesi-ini> (akhir, lihat §12)
WORKTREE / UNRELATED CHANGES          = bersih; hanya perubahan sesi ini (11 file source/test/docs + 1 workflow)
LATEST RELEASE / RELEASE SHA / ACTIVE FLEET VERSION = v1.6.0-beta.2 (2026-12-14) / tidak digeser / fleet live tetap beta.2 (tidak diverifikasi ulang sesi ini — akses VPS tidak tersedia)
LATEST CI RUN / EXACT SHA / JOB MATRIX = 50393120119 (run 840) pada d6c433c: build-test SUCCESS, scale-lab SUCCESS, v9-lab SUCCESS, v15-lab FAILURE
CI RED ROOT CAUSE / R10 VERDICT       = v15-lab F1: SATU conn_open pasca-withdrawal di w2 (sumber 10.99.3.2 = peer, 371 µs, 0 byte payload, +40 ms pasca-SIGTERM, sebelum jendela capture) -> defect lifecycle SOURCE (Close() tidak menutup listener); evaluator BENAR (fail-closed)

POLICY RECONCILIATION                 = START_HERE menyatakan SAED "INVESTIGATION" (usang -> diperbaiki); jalur acceptance CI masih memakai harness fabric terlarang V30/V31 (-> dihentikan dari CI, diganti hermetic tanpa penurunan sensitivitas)
OBJECTIVE A — OOKLASERVER PARITY      = tidak ada selisih perilaku baru yang bisa ditutup sesi ini (butuh reference binary + host); matriks tunggal OOKLASERVER_BINARY_COMPATIBILITY.md tetap acuan; paritas tidak berubah (tidak ada perubahan protokol yang menambah/mengurangi perilaku klien)
REFERENCE BINARY / VERSION / SHA256   = OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d (pin matriks; tidak dijalankan sesi ini)
OPEN DIFFERENTIALS / PASS_DIFF / BLOCKED = U-14 (web client resmi), U-15 (Host Tester), U-03, engine terenkripsi, ratifikasi deviasi -> BLOCKED (butuh host/VPS + otorisasi)

OBJECTIVE B — SINGLE-SESSION ZERO-RELAY = TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS (cetak ulang jujur; tidak diubah)
CURRENT VERDICT / TESTED CLIENT SCOPE  = CLI resmi 1.2.0.84 Linux/x86_64 sha256 31f1124c…; bukti B1–B14, RE-1..7, E0–E6i, S1–S4
NEW MATERIAL EVIDENCE (IF ANY)        = TIDAK ADA yang mengubah vonis: sesi ini hanya observasi pasif (ekstraksi pcap atas artefak CI lama) dan tidak menjalankan klien resmi. Bukti BARU yang material tetap hanya: versi klien baru, perubahan konfigurasi resmi, perubahan protokol, atau transport platform yang belum teruji (web/desktop/mobile) — semuanya menunggu otorisasi operator.
WHY R1–R5 WAS OR WAS NOT REOPENED     = TIDAK DIBUKA KEMBALI: tidak ada bukti baru yang material (syarat pembukaan ulang), mengulang tanpa hipotesis baru dilarang mandat

PER-CLIENT PONG STEERING              = IMPLEMENTED (opt-in, default OFF) — internal/native/pongsteer.go + diskriminator di dispatchCommand; wiring main.go (STS_PONG_STEER_CAPACITY_MBPS, kapasitor EWMA bersama, tick 1 s)
CANDIDATE NODES ACTUALLY AVAILABLE TO CLIENT = hanya server yang memang terdaftar di daftar resmi klien (kandidat = VPS-1 id 75239 saat ini); steering TIDAK menciptakan kandidat; tidak ada klaim steering tanpa kandidat
LOAD SIGNAL / BOUNDS / HYSTERESIS     = EWMA throughput NYATA (capacityTracker yang sama dengan heartbeat) >= 70% kapasitas terkonfigurasi selama 5 s -> delay 200 ms deterministik (magnitudo E5b terbukti membalik seleksi); keluar < 50% selama 5 s; kap 8 pong per koneksi; tanpa jitter/spoofing/reset
TEST RESULTS / SESSION-ISOLATION       = PASS_LAB 13 tes hermetic (ambang, batas, histeresis, dwell, pemulihan, fail-safe tanpa kapasitas, clamp negatif, konkurensi, probe-vs-sesi terverifikasi bukti capture, kap, node idle tak terpengaruh) + koneksi measurement/DL/UL/loss/stats TIDAK pernah ditunda (bukti urutan perintah: d1/c1/f1)

FAIL-FAST = IMPLEMENTED: Close() kini benar-benar menutup listener (regresi F1) + Suspend/Resume + StartSuspended (drain durable lintas restart)
HEALTH CONDITIONS / LISTENER STATE / RST EVIDENCE = syarat lokal: drain directive F22 (durable) / restart-ke-drain; unhealthy = port TERTUTUP (RST/refused cepat, bukan accept-then-idle); koneksi in-flight tetap dilayani sampai selesai
RECOVERY TEST = PASS_LAB: Resume mengikat ulang + layanan kembali; kegagalan bind = port tetap tertutup (fail-closed); UDP responder ikut ditutup/diikat ulang (teruji)

ZERO-RELAY / LEGACY FABRIC AUDIT      = matriks penolakan F01 tetap utuh (TestValidateNoRelayConfig PASS); tidak ada code path forwarding di produk; job CI fabric dihapus dari acceptance; harness ditandai HISTORICAL / NOT AN APPROVED SOLUTION PATH
LEGACY FLAGS REJECTED / PRODUCTION ROUTE STATUS = STS_DISTRIBUTOR_* / STS_DATAPLANE_MODE=ingress-relay / SPEEDTESTSERVER_EDGE_URL tetap CONFIG_INVALID; STS_SERVING_GATE hanya menolak penyajian (tidak pernah membuka transit)
PAYLOAD TRANSIT FINDINGS              = tidak ditemukan jalur transit payload pada source; metadata antar-node (loss/upload summaries, census) tetap terikat tanda tangan dan tidak membawa payload

FLEET INVENTORY                       = BLOCKED sesi ini (kredensial VPS tidak tersedia di lingkungan eksekusi); rujukan terakhir tervalidasi: audit read-only V31 2026-12-18 (3/3 sehat, hash 2e0ddb46… == manifest beta.2); wajib diverifikasi ulang sebelum tindakan fleet
VPS0 VERSION/HASH/HEALTH/MEMBERSHIP  = TIDAK DIVERIFIKASI ULANG (BLOCKED) — data 2026-12-18: controller+node, beta.2, sehat
VPS1 VERSION/HASH/HEALTH/MEMBERSHIP/SERVER ID 75239 = TIDAK DIVERIFIKASI ULANG (BLOCKED) — data 2026-12-18: beta.2, sehat, identitas/registrasi terjaga
VPS2 VERSION/HASH/HEALTH/MEMBERSHIP  = TIDAK DIVERIFIKASI ULANG (BLOCKED) — data 2026-12-18: beta.2, sehat, catatan cron nPerf/zt menunggu review operator
VPSxxx STATUS                          = tidak ada host baru; menunggu proyek siap + operator (kontrak: deploy manual operator)
OTHER PROJECT VPS                      = tidak ada yang tercatat lain
BACKUP / RESTORE / ROLLBACK            = tidak dilakukan mutasi sesi ini; prasyarat backup/restore/rollback tetap mengikat untuk mutasi berikutnya

INSTALLER / TOS / ROOT EXECUTOR / UPDATER = LAB LOKAL PASS (installer+updater seluruh suite, termasuk AUD-10/11/12 regressions); tidak ada perubahan installer sesi ini
SECURITY / OPEN CRITICAL-HIGH RISKS   = tidak ada risiko kritis-baru yang diperkenalkan; knob baru tidak menyimpan rahasia; dokumentasi knob ditambahkan
OFFICIAL CLIENT TEST / NON-PUBLISHING PREFLIGHT = TIDAK DIJALANKAN sesi ini (tanpa akses VPS/endpoint sah + wajib preflight non-publishing terverifikasi sebelum klien resmi diluncurkan — insiden 7 hasil ter-publish dijaga tidak terulang)
DEPLOYMENT AUTHORIZATION / MUTATIONS PERFORMED = tidak ada otorisasi deployment; MUTASI HOST = NOL; mutasi repo = source/test/CI/dokumentasi sesi ini saja

AUD-01..31 / B1..B14 STATUS            = register diperbarui (bagian V33 di REQUIREMENT_TRACEABILITY.md); tidak ada status ditutup tanpa bukti; B1–B14 tetap register perilaku terverifikasi
SOURCE CHANGES / TESTS / EXACT CI SHA  = 11 file (mux.go, server.go, netgauge.go, pongsteer.go+, agent.go, main.go, ci.yml, banner harness, .env.example, config-reference) + 3 file tes baru + r15 R10c; SHA final = <lihat commit>
RC / SIGNATURE / PUBLISH STATUS        = tidak dipotong (signing key di bawah operator; gate CI exact-SHA hijau diperlukan lebih dulu)
BETA_READY / BETA_DEPLOYED / PRODUCTION_FINAL = TIDAK / TIDAK / TIDAK — gate terikat kontrak belum terpenuhi; Objective B tidak diam-diam dijadikan opsional
PERMANENT EVIDENCE PATHS / SHA256      = report/evidence/v33/ (manifest.json berisi SHA-256 tiap artefak; artefak zip CI: 9e1befb3…)
BLOCKERS / MINIMUM OPERATOR ACTION     = (1) verifikasi ulang fleet read-only saat kredensial tersedia; (2) uji riil CLI resmi vs daemon Go di VPS-1 (preflight non-publishing wajib); (3) keputusan multi-A pada hostname registrasi (ya/tidak); (4) set nilai STS_PONG_STEER_CAPACITY_MBPS per node bila steering diinginkan aktif di fleet; (5) signing RC ketika gate hijau
NEXT EXECUTABLE ACTION                 = verifikasi CI hijau pada SHA push ini; bila hijau, kandidat perbaikan berikut: uji riil VPS-1 dan observasi steering live
```

---

## 1. Executive summary dan verdict

Sesi ini mengeksekusi mandat V33 dari kondisi HEAD nyata dan menutup pekerjaan
yang dapat diselesaikan tanpa akses host:

1. **Forensik F1 (CI merah satu-satunya) DITUTUP dengan akar masalah di
   level source** — bukan dengan menurunkan evaluator. Bukti forensik
   lengkap (artefak `17270145493`, hash-verified) menunjukkan evaluator R10
   berperilaku benar dan lifecycle daemon yang salah: `Close()` tidak pernah
   menutup listener TCP/UDP. Diperbaiki di source + regresi hermetic.
2. **Fail-fast (Phase 4) diimplementasikan** pada lifecycle/listener yang
   sudah ada: drain durable F22 kini diterjemahkan menjadi port tertutup
   (RST), koneksi in-flight tetap dilayani, pemulihan hanya lewat `Resume()`
   setelah preflight, dan restart-ke-drain tidak pernah membuka port.
3. **PONG steering per-klien (Phase 3) diimplementasikan minimal dan
   berbasis bukti** (B2/E5b): delay deterministik 200 ms hanya pada PING
   berbentuk-probe, diskriminator probe-vs-sesi dibangun dari bukti capture
   nyata, sinyal beban EWMA nyata, satu knob konfigurasi, default OFF.
4. **Jalur acceptance CI fabric dihentikan sesuai kebijakan** (V30/V31) dan
   digantikan gate hermetic yang mempertahankan seluruh invariant dengan
   sensitivitas yang sama; harness lama ditandai HISTORICAL; tidak ada ambang
   yang diturunkan, tidak ada `continue-on-error`, tidak ada tes wajib yang
   dihapus dari gate (yang dihapus adalah jalur yang kebijakannya sudah
   ditutup operator, bukan syaratnya).
5. **Tidak ada mutasi host produksi.** Semua pekerjaan fleet (inventori,
   validasi VPS-1, deployment) tetap BLOCKED pada kredensial/otorisasi dan
   dicatat sebagai langkah operator minimum.

**Verdict sesi:** source/test/CI/dokumentasi selesai; status produk tetap
belum BETA_READY (gate kontrak belum terpenuhi; Objective B tetap dicatat
TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS dan tidak diubah diam-diam).

## 2. Baseline exact SHA, release, CI, artefak

- Repo diverifikasi live: `main` HEAD `d6c433c`, branch lain
  `v23/zero-relay-closure` (tidak disentuh).
- Release terakhir `v1.6.0-beta.2` (2026-12-14, id 482327163) — tidak
  ditimpa, tidak ada tag baru sesi ini.
- CI run terbaru pada awal sesi: **`50393120119`** (run 840, exact SHA
  `d6c433c`): `build-test` SUCCESS · `scale-lab` SUCCESS · `v9-lab`
  SUCCESS · **`v15-lab` FAILURE**. Run 838 (`c23047c`) hijau penuh —
  pemicu kegagalan 839/840 diidentifikasi sampai akar masalah (§9).
- Artefak `17270145493` diunduh dan diverifikasi:
  sha256 `9e1befb3f102f82a4786132cccd4f474e06131b1e0ce45625034fd1a6dfab43e`
  (sama dengan yang dicetak job log). Ekstraksi tersanitasi + digest ada di
  [evidence/v33/](evidence/v33/) dengan manifest.

## 3. Rekonsiliasi kebijakan dan konflik dokumen

- `START_HERE.md` masih menyebut SAED sebagai "kandidat utama
  (INVESTIGATION, belum terbukti)" dan "uji ulang R1–R5 adalah gate teknis
  terbuka" — **usang** terhadap addendum 2026-12-19; diperbaiki (baca §5
  untuk alasan tidak-membuka-ulang). Tidak ada perubahan pada dokumen
  terkunci (ARCHITECTURE_CONSTITUTION.md tidak disentuh).
- Jalur acceptance CI masih menjalankan harness provider-fabric/ECMP yang
  oleh addendum network-entropy 2026-12-18 dinyatakan OUT OF SCOPE —
  **konflik kebijakanaktif di CI**; diselesaikan dengan penghapusan job
  v15-lab/v9-lab dan penggantian hermetic (§8), bukan dengan pelunakan gate.
- Pembingkaian jujur: PONG steering **bukan** Objective B dan tidak
  diklaim sebagai pencapaian Objective B; ia bentuk distribusi populasi
  antar-klien yang didukung bukti perilaku (B2/E5b).

## 4. Status Sasaran A (paritas OoklaServer)

Tidak ada selisih perilaku baru yang dapat ditutup sesi ini: menutup
differensial memerlukan binary acuan ter-pin (OoklaServer 2.11.5.2) dan
klien resmi pada host sah — keduanya tidak tersedia di lingkungan sesi.
Perilaku NetGauge tidak diubah oleh patch sesi ini (satu perubahan
perilaku yang disengaja: PING berbentuk-probe dapat ditunda bila policy
AKTIF — opt-in eksplisit, default OFF, jadi perilaku default tidak berubah).
Matriks tunggal tetap
[OOKLASERVER_BINARY_COMPATIBILITY.md](../docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md).
Item terbuka tetap: U-14, U-15, U-03, engine terenkripsi, ratifikasi deviasi
(BLOCKED host/otorisasi). Regresi installer AUD-10/11/12 tetap hijau.

## 5. Status Sasaran B, bukti NO-GO, dan alasan tidak membuka ulang R1–R5

Vonis bertahan: **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** untuk
kombinasi teruji (CLI resmi 1.2.0.84 Linux/x86_64, protokol 2.11.5.2),
berdasar register tertutup 2026-12-19 (B1–B14; RE-1..RE-7; E0–E6i;
F-series; S1–S4). Sesi ini tidak menghasilkan bukti material baru (tidak
ada klien resmi yang dijalankan; hanya observasi pasif atas artefak
capture lama untuk desain steering), sehingga syarat pembukaan ulang tidak
terpenuhi dan pengulangan eksperimen tanpa hipotesis baru dilarang mandat.
Permukaan bukti-baru yang sah tetap terbuka HANYA lewat: versi klien resmi
baru, perubahan konfigurasi resmi yang dapat diverifikasi, perubahan
protokol acuan, atau transport platform belum-teruji (web/desktop/mobile) —
masing-masing memerlukan otorisasi operator dan preflight non-publishing.
Target §0.7 tidak dihapus dan tidak diturunkan.

## 6. PONG steering: status, batas applicability, hasil tes

**Status: IMPLEMENTED + PASS_LAB (opt-in; default OFF).** Detail desain,
bukti diskriminator, dan batas ada di
[docs/operations/configuration-reference.md](../docs/operations/configuration-reference.md)
(knob `STS_PONG_STEER_CAPACITY_MBPS`) dan komentar kode
`internal/native/pongsteer.go` / `netgauge.go`.

Batas applicability (jujur):
- Steering bekerja HANYA di antara server yang memang tersedia dalam daftar
  pemilihan klien; saat ini kandidat resmi yang tercatat adalah VPS-1
  (id 75239). Steering tidak menciptakan kandidat dan tidak boleh
  diklaim sebagai load balancing bila kandidat tunggal.
- Nilai kapasitas harus diisi operator per node (tanpa referensi kapasitas,
  policy mati dengan aman — tidak pernah mengarang "sibuk").
- Ini distribusi **antar-klien**, bukan mekanisme satu-sesi-banyak-node dan
  bukan bukti zero-relay multi-node dalam satu sesi.

Hasil tes: 13 kasus hermetic PASS_LAB (ambang masuk/keluar, batas 69/71%,
histeresis 50–70%, dwell, pemulihan, fail-safe tanpa kapasitas, clamp
negatif, konsultasi konkuren, koneksi probe ditunda vs koneksi sesi tidak,
kap 8 pong, node idle normal), termasuk -race.

## 7. Fail-fast: status dan hasil tes

**Status: IMPLEMENTED + PASS_LAB.** `Close()` memutus seluruh listener
(perbaikan akar masalah F1); `Suspend(reason)`/`Resume()` mengawasi listener
(drain → port tertutup; resume → rebind setelah preflight; kegagalan bind →
port tetap tertutup); `StartSuspended` mencegah node restart-ke-drain membuka
port sama sekali; koneksi in-flight tidak dibunuh (drain semantik); UDP
responder ikut diikat ulang; transisi tercatat pada event `serving_gate`
dan log dengan alasan. Kesehatan lokal (listener, konfigurasi valid,
native siap) tetap prasyarat; Controller/Guest/peer bukan dependensi layanan
lokal. Hasil tes: 5 suite lifecycle PASS_LAB termasuk -race.

## 8. Audit zero-relay / jalur fabric lama

- Matriks penolakan F01 utuh dan teruji (`TestValidateNoRelayConfig`):
  `STS_DISTRIBUTOR_*`, `STS_DATAPLANE_MODE=ingress-relay`,
  `SPEEDTESTSERVER_EDGE_URL` tetap CONFIG_INVALID sebelum bind.
- Tidak ditemukan jalur forwarding payload pada source produksi; metadata
  antar-node (loss/upload summaries, guard census) tetap terikat tanda
  tangan dan tidak membawa payload.
- Job CI `v15-lab`/`v9-lab` dihapus dari acceptance CI (jalur kebijakan
  terlarang); harness tetap in-tree dengan banner
  **HISTORICAL / NOT AN APPROVED SOLUTION PATH**; hasil historisnya tetap
  PASS_LAB-label dan tidak diklaim PASS_REAL.
- Invariant mereka dipertahankan hermetik: R1–R11 evaluator (incl. R10c
  clock-skew BARU), lifecycle listener, matriks F01 — sensitivitas tidak
  diturunkan.

## 9. Forensik F1 dan perbaikan exact

Lihat [evidence/v33/f1-chronology.json](evidence/v33/f1-chronology.json)
(kronologi lengkap, klasifikasi, dan vonis) dan
[f1-attempt-1-judge-evidence.json](evidence/v33/f1-attempt-1-judge-evidence.json).
Ringkasan: satu `conn_open` pasca-withdrawal di worker-2, sumber peer
10.99.3.2, umur 371 µs, nol byte payload, +40 ms setelah SIGTERM dan 169 ms
sebelum jendela capture attempt dibuka. **Evaluator benar; lifecycle source
salah** (listener tetap terikat setelah cancel). Perbaikan exact:
`internal/native/mux.go` — `Close()` kini memutus semua listener/UDP;
`bindAllLocked()`/`unbindLocked()` men-satukan jalur bind; `Suspend`/`Resume`
ditambahkan. Regresi:
`internal/native/failfast_lifecycle_test.go` (5 tes) + R10c di
`tests/v15/r15_regression.sh` + subtes sessioneval (offset = otoritas
klasifikasi; timestamp mundur tidak menyembunyikan aliran baru; tidak ada
whitelist IP). Attempt yang gagal TIDAK dihapus dari sejarah (run 50393120119
dan artefaknya tetap).

## 10. Installer / updater / keamanan

Tidak ada perubahan installer/updater. Lab installer+updater lokal PASS
penuh (L1–L10, U0–U8, AUD-10/11/12 regressions). Knob baru tidak menyimpan
rahasia dan divalidasi (nilai tidak valid = CONFIG_INVALID). Tidak ada
kredensial apa pun yang dimasukkan ke repo/CI/log/laporan sesi ini.

## 11. Inventori fleet

**BLOCKED sesi ini** — kredensial VPS tidak tersedia pada lingkungan
eksekusi; tidak ada klaim kesehatan fleet yang dibuat. Rujukan tervalidasi
terakhir (audit read-only V31, 2026-12-18; wajib diverifikasi ulang sebelum
tindakan): VPS-0 controller+node, VPS-1 node resmi id 75239, VPS-2 node
development — 3/3 menjalankan v1.6.0-beta.2 dengan hash manifest
`2e0ddb46…`. Temuan lama yang masih menunggu tindakan operator: cron nPerf
/ zt-moon di VPS-1/2, cert controller statis (notAfter 2027-03-11).

## 12. Perubahan deployment / alasan tidak bermutasi

Tidak ada deployment: (a) otorisasi deployment live tidak ada, (b)
kredensial host tidak tersedia, (c) gate RC (signing key operator +
CI exact-SHA) belum dipenuhi. Mutasi sesi ini murni repo: source, tes,
workflow CI, dokumentasi operasional, laporan ini, dan paket bukti.
SHA final push sesi ini tercatat pada commit dan di-benarkan oleh CI pada
exact SHA tersebut (syarat setiap push hijau).

## 13. Release readiness dan blocker

RC tidak dipotong. Blocker berurutan: CI hijau pada SHA push ini →
verifikasi ulang fleet → uji riil CLI resmi vs daemon Go di VPS-1
(dengan preflight non-publishing terverifikasi SEBELUM klien diluncurkan) →
setelan steering per node (opsional, keputusan operator) → keputusan
multi-A → signing ceremony operator → rollout konservatif
VPS-2 → VPS-0 → VPS-1 sesuai otorisasi. BETA_READY tidak diklaim.

## 14. Keputusan operator minimum yang masih diperlukan

1. Verifikasi ulang fleet read-only (saat kredensial tersedia).
2. Persetujuan + jadwal uji riil VPS-1 (daemon Go menggantikan binary resmi
   di endpoint sah; preflight non-publishing wajib).
3. Keputusan multi-A pada hostname registrasi (ya/tidak) — menyentuh DNS
   registrasi milik sendiri; hanya operator.
4. Nilai `STS_PONG_STEER_CAPACITY_MBPS` per node bila steering diaktifkan.
5. Review cron pihak ketiga di VPS-1/2 (dedicated-host policy).
6. Signing RC ketika seluruh gate hijau.

## 15. Next actions spesifik

1. Verifikasi CI pada SHA push sesi ini; diagnosa bila merah.
2. Operasionalisasi validasi VPS-1 (runbook + preflight non-publishing).
3. Menambah kandidat server resmi (bila operator menyetujui pendaftaran
   node baru ke daftar resmi klien) agar steering memiliki kandidat nyata
   untuk disebar — tanpa itu steering hanya aktif sebagai kemampuan.
4. Tutup selisih Sasaran A yang memerlukan host (U-14 web client, U-15,
   U-03, engine terenkripsi) dengan bukti differential per platform.
5. Observasi steering live pada fleet beta setelah aktifkan knob (transisi
   BUSY ter-log; metrik `serving_gate`/log daemon).
