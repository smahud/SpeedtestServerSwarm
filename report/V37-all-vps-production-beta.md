# V37 — Distribusi langsung oleh seluruh VPS dan penerimaan Production Beta: verifikasi baseline + integrasi V36 terkonfirmasi + penyempurnaan evaluator G3/ALL_VPS + regresi replay arsip E3 + kampanye diferensial ulang + verifikasi fleet baca-saja (22 Desember 2026)

**Tanggal:** 22 Desember 2026 (WIB) · **Sesi:** eksekusi Master Prompt V37
dari HEAD aktual
**Baseline awal:** `main` = `69a2fc9681df7290b7310a0bc338865747e8f283`
(V36 follow-up, 2026-12-21T21:43:30Z). Klaim mandat "main di 5e6cebf +
V36 di branch" TERKOREKSI OLEH FAKTA: integrasi V36 **sudah selesai**
oleh sesi V36 sendiri (PR #19, merge `b87f33b`) — verifikasi ulang
menjadi pekerjaan §1, bukan integrasi ulang (detail §2; tanpa duplikasi
kerja).
**Peran:** Agent Executor sekaligus Reviewer · **Mode:** evidence-first;
mutasi host HANYA baca-saja (§7); tanpa peluncuran client resmi
(AUD-36/44 tetap mengikat).
**Prinsip:** target tidak diubah, ambang tidak diturunkan, register
tunggal dipertahankan tanpa menimpa artefak historis, arsip V34–V36
utuh.

---

## 0. V37 EXECUTION SUMMARY

```text
HEAD AWAL = 69a2fc9 (main; verifikasi live 2026-12-22 ~01:10Z via API)
INTEGRASI V36 = SUDAH SELESAI sebelum sesi ini: 605dc23 ancestor main (git merge-base); PR #19 merge commit b87f33b DUA parent (bukan squash); git diff 605dc23..main atas 5 berkas patch = KOSONG (isi patch utuh); branch v23/v35 juga ancestor; tanpa PR terbuka; rilis tetap v1.6.0-beta.2 (nomor mandat != nomor rilis)
CI PADA SHA INTEGRASI = TERVERIFIKASI PENUH termasuk yang GAGAL: run 50878411235 (#852, push main @ b87f33b) build-test SUCCESS + scale-lab FAILURE (CPU/byte overhead 7,38% > 5%; regresi throughput diagnostik 20,45%; runner ip-10-0-132-155 berjalan BERSAMAAN dengan run PR 50878169785 pada runner bersama) — kode identik hijau pada run branch 50816590893, run PR 50878169785, dan LIMA run main berikutnya (50879163172 / 50880281454 / 50881681242 / 50882302320 / 50906252246 pada 69a2fc9) → transient kelas variansi runner terdokumentasi (V34 AUD-42 / V35 §5); CELAH LAPORAN V36 §9.1 (run gagal tidak tercatat) DITUTUP bukti ini; kandidat saat ini hijau penuh
SASARAN B / MATRIKS 01-12-02-012 = TIDAK ADA sesi client resmi baru (AUD-36/44: nonpublishing resmi tetap tidak ada; preflight V35 tetap MENOLAK; insiden publikasi tidak terulang) → G3 tetap NOT_VERIFIED; Sasaran B tetap TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS
PERMUKAAN BUKTI BARU (§3) = CLI resmi diverifikasi ulang dari kanal resmi: 1.2.0.84 digest 31f1124c... == pin; 1.3.0.102 digest 84645c4e... == bukti V34; probe kanal resmi: 1.3.1/1.3.2/1.4.0/1.4.1/1.2.1 = TIDAK DIPUBLIKASIKAN → 1.3.0.102 tetap terbaru per 2026-12-22 → TIDAK ADA bahan bukti material baru → eksperimen negatif lama tidak diulang (mandat §3.3); Q1/Q2/Q3 dijawab terikat kombinasi teruji (lihat §3)
ALAT UKUR (§4) = regresi BARU tests/differential/test_e3_replay.py: replay 151 sampel acuan E3 pada 15 ukuran potongan (1 byte ... seluruh rekaman) — 15/15 OK (152 record; indeks 0..150; leftover 0; tanpa duplikasi sampel awal; ekor terpotong = leftover, bukan hilang); di-wire ke CI; self-test AUD38 (regresi V36) + NGP-12 hijau ulang; KAMPANYE DIFERENSIAL AUD38 DIULANG pada kandidat hasil integrasi dengan acuan ter-pin terverifikasi driver (f19e5ed2...): 10/10 skenario x2 engine OK, MEREPRODUKSI baseline arsip V35 (MATCH pada seluruh perilaku inti; deviasi terdaftar U-16 + V35-obs-01 tetap; TANPA divergensi baru) — data mentah per skenario tersimpan evidence/v37/aud38-campaign/
EVALUATOR (§6) = logika kombinasi gate DISEMPURNAKAN sesuai pseudocode V37: (a) required ⊆ dl AND required ⊆ ul per kombinasi — baris 012 dengan DL={0,1} dan UL={1,2} (dua-dari-tiga, memenuhi minimum lama + union) KINI DITOLAK; (b) baris 02: koordinator (peran fleet 1) WAJIB dideklarasikan dan payload-nol (DL/UL/Intr/IntrDL/IntrUL/UDPBytes = 0; sub-ambang pun ditolak; tak dideklarasikan = fail-closed); (c) validasi peran host sisi UL kini tidak lagi dilewati senyap; 5 TES NEGATIF BARU (cakupan-per-arah 012; koordinator ber-payload; koordinator tak dideklarasikan; satu byte di bawah ambang; tukar host pasca-snapshot) + jalur-bahagia tetap lulus pada logika ketat; seluruh 26 tes gate hijau
OPERASI (§7) = fleet 3/3 TERVERIFIKASI READ-ONLY 2026-12-22 08:25 WIB via MCP uaeg (UAEG v1.1.6): layanan aktif, digest 2e0ddb46... == manifest pada ketiga host, port sesuai (VPS-1 8080+5060; VPS-2 8080-only — koreksi V36 terkonfirmasi ss live; VPS-0 8080), STS_DISTRIBUTOR_BACKENDS = 0 baris di seluruh .env, 0 baris journal relay sejak penghapusan V36 (BERTAHAN melintasi reboot VPS-1 2026-12-22 03:25 WIB), cert controller LE s.d. 2027-03-11, cron VPS-2 + pendamping + duplikat tercatat (keputusan tetap operator); nol mutasi host
MATRIKS LOKAL = gofmt/build/vet/unit/e2e/race/crossbuild amd64+arm64/config-parity/r15 ALL GREEN pada pohon kandidat; CI pada SHA final push = gerbang otoritatif (verifikasi pasca-push dicatat)
BETA_READY / VPSxxx_LOCKED / BETA_DEPLOYED / PRODUCTION_FINAL = TIDAK (NO-GO) / TERKUNCI / TIDAK / TIDAK — kelulusan tidak memberi izin deploy otomatis
BUKTI PRIMER = report/evidence/v37/ (fleet-inventory, baseline-ci-verification, cli-offline-verification, local-matrix, aud38-campaign raw + 10 skenario) + manifest SHA-256; register V37-01..10 ditambahkan (satu register utama, arsip V34-V36 tak tersentuh)
```

---

## 1. Mandat dan prinsip eksekusi

Mandat V37 (21 Des 2026) memerintahkan: mulai dari integrasi V36 dan
analisis tujuan upload; kerjakan kode/pengujian/evaluasi sampai target
terbukti atau jalur sah habis; jangan menurunkan ambang; satu register;
VPSxxx terkunci sampai semua gerbang lulus. Eksekusi sesi ini
mengikuti urutan itu dengan penyesuaian faktual satu-satunya: integrasi
V36 ternyata SUDAH selesai di main (oleh sesi V36, sesuai alur kerja
operator commit→merge→push), sehingga pekerjaan §1 menjadi verifikasi
ulang menyeluruh — termasuk forensik run CI yang gagal pada SHA merge —
dan sumber daya sesi difokuskan ke pekerjaan V37 yang benar-benar baru:
analisis offline §3, regresi replay §4, kampanye diferensial ulang,
penyempurnaan evaluator §6, dan verifikasi fleet baca-saja §7.

## 2. Baseline dan integrasi V36 (§1 mandat) — TERVERIFIKASI

Semua butir dapat direproduksi dari
[evidence/v37/baseline-ci-verification-2026-12-22.md](evidence/v37/baseline-ci-verification-2026-12-22.md):

1. `main` HEAD `69a2fc9`; commit operator `605dc23` **ancestor main**
   (PR #19 → merge commit `b87f33b` dengan dua parent — merge sejati,
   bukan squash).
2. Isi patch utuh: `git diff 605dc23..69a2fc9` atas kelima berkas
   perubahan (ci.yml, gate.go, gate_test.go, aud38_campaign_v35.py,
   test_aud38.py) = kosong.
3. CI pada SHA hasil integrasi: run push main `50878411235` @ `b87f33b`
   = build-test SUCCESS + **scale-lab FAILURE** (overhead CPU/byte
   7,38% > 5%; diagnostik regresi throughput 20,45%; runner
   `ip-10-0-132-155` menanggung dua workflow serentak pada 19:16Z).
   Kode identik hijau pada 6 run lain hari itu (branch 50816590893, PR
   50878169785, main 50879163172/50880281454/50881681242/50882302320/
   50906252246). Vonis: transient kelas variansi runner yang
   terdokumentasi (V34 AUD-42, V35 §5: overhead CPU/byte CI
   runner-dependent; tree b87f33b→51e1f6d tanpa perubahan kode Go).
   **Catatan integritas:** laporan V36 mengutip dua run hijau tetapi
   tidak mencatat run push yang gagal ini — celah bukti ditutup sesi
   ini; tidak ada ambang yang diubah untuk "memperbaiki" kegagalan
   tersebut.
4. Branch `v23/zero-relay-closure` dan `v35/web-engine-parity` juga
   ancestor main; tidak ada PR terbuka; tag/rilis terakhir
   `v1.6.0-beta.2` (tidak ada RC baru — G1/G3/G5/G6 belum lulus).
5. Izin host: endpoint MCP uaeg ketiga host terjangkau + terautentikasi
   dari lingkungan eksekusi ini (lanjutan §7).

## 3. Eksperimen penentu — status jujur (§3 mandat)

**Yang DILAKUKAN sesi ini (offline, sah, berizin):**

- Verifikasi ulang pasangan acuan dari kanal resmi + probe versi
  terbaru (lihat
  [evidence/v37/cli-offline-verification-2026-12-22.md](evidence/v37/cli-offline-verification-2026-12-22.md)):
  1.2.0.84 `31f1124c…` == pin; 1.3.0.102 `84645c4e…` == bukti V34;
  **tidak ada versi CLI linux-x86_64 yang lebih baru** per 2026-12-22
  (1.3.1/1.3.2/1.4.0/1.4.1/1.2.1 tidak dipublikasikan kanal resmi).
- Preflight nonpublishing V35 dipegang: tanpa mekanisme nonpublishing
  resmi untuk 1.2.0.84/1.3.0.102, alat preflight MENOLAK peluncuran
  (fail-closed) — **tidak ada client resmi yang diluncurkan sesi ini**;
  insiden tujuh-hasil tidak terulang.

**Jawaban tiga pertanyaan penentu (terikat kombinasi teruji — CLI
1.2.0.84 + 1.3.0.102 Linux x86_64, protokol 2.11.5.2):**

- **Q1** (UL langsung ke worker kedua dalam satu hasil 75239):
  **TIDAK** — UL terikat 100% pada endpoint ter-pin (B3/S1–S2/E6h-i;
  rantai keputusan aud43; register R1–R5/SAED tertutup 2026-12-19).
- **Q2** (swarm menentukan worker via kemampuan resmi client):
  **TIDAK ADA jalur terbukti** — tanpa field referral (B9/RE-6), multi-A
  tidak round-robin (B4), multi-server engine dikendalikan konfigurasi
  client (B12).
- **Q3** (jumlah tujuan & volume per arah cukup untuk semua worker):
  dengan satu tujuan aktif per sesi, **TIDAK cukup** untuk N worker
  wajib.

**Yang TIDAK dijalankan dan alasannya (bukan penyimpangan):** eksperimen
kontrol→varian→pembalikan (§3.5) hanya sah BILA ada mekanisme tindakan
server yang dipahami client — prasyarat itu justru yang tidak ada
(Q1/Q2), dan mandat §3.3 melarang mengulang eksperimen negatif lama
tanpa perubahan material; probe kanal resmi sesi ini membuktikan tidak
ada perubahan material. **Vonis untuk versi+profil yang diuji tetap
NO-GO**; yang dapat mengubah keputusan: (a) versi CLI resmi baru dengan
kemampuan multi-endpoint/protokol referral, (b) perubahan konfigurasi
resmi Ookla yang memberi server kendali tujuan, (c) protokol acuan >
2.11.5.2 dengan permukaan baru — masing-masing butuh otorisasi
pengujian operator + preflight nonpublishing. Draft pertanyaan vendor
(V35 §8) TETAP TIDAK DIKIRIM tanpa mandat; daftar pertanyaan yang belum
terjawab diperbarui implisit oleh probe versi (kini mencakup: "apakah
ada roadmap mode nonpublishing CLI / dukungan multi-host UL per sesi?").

## 4. Validasi ulang alat ukur dan daemon (§4 mandat)

1. **Regresi replay arsip E3 (mandat §4.2) — DITERAPKAN & HIJAU.** Berkas
   baru `tests/differential/test_e3_replay.py`: replay 151 sampel acuan
   E3 (`evidence/v35/aud38-campaign/scenarios/E3.json`) melalui
   FramedReader produksi pada **15 ukuran potongan** — 1 byte per
   potongan hingga seluruh rekaman sekaligus. Hasil per ukuran
   (sumber/jumlah/indeks/hasil dicetak oleh alat dan tersimpan di
   [evidence/v37/local-matrix-2026-12-22.md](evidence/v37/local-matrix-2026-12-22.md)):
   15/15 OK — 152 record (ack + 151 sampel), indeks 0..150 berurutan,
   leftover 0, tanpa duplikasi sampel awal (40 posisi potong melintasi
   batas ack/sampel diuji), ekor terpotong muncul sebagai leftover
   (bukan kehilangan). Di-wire ke CI (langkah baru di build-test).
   Batas metode (dinyatakan jujur): replay memverifikasi ARSIP, tidak
   dapat memulihkan sampel yang tidak pernah direkam.
2. **Regresi framing/timing V36 diulang** (mandat §4.1: ACK bersama
   sampel, fragmentasi, beberapa baris sekaligus, waktu antar fase):
   `test_aud38.py` 4/4 OK; `test_ngp12_probe.py` ALL PASS (termasuk
   EOF/timeout/RST/urutan — kasus yang diminta tetap tercakup).
3. **Kampanye diferensial S1/E1–E6/D1–D3 DIULANG pada kandidat hasil
   integrasi** (mandat §4.3) dengan acuan ter-pin terverifikasi driver
   (f19e5ed2…): 10/10 skenario ×2 engine, data mentah tersimpan
   ([evidence/v37/aud38-campaign/](evidence/v37/aud38-campaign/)).
   Hasil: MEREPRODUKSI baseline arsip V35 penuh — MATCH pada seluruh
   perilaku inti; deviasi terdaftar tetap sama (U-16 first-burst
   swallow tidak direplikasi buatan; V35-obs-01 E5 acuan-RST vs
   Go-eof); **tidak ada divergensi baru** pada pohon hasil integrasi.
   Perbandingan E2 vs E3 tetap satu-variabel-per-uji (dur 2000 vs 8000 +
   interval 200 vs 50→clamp); E5 diuji dengan perintah selama stream;
   E6 dengan byte paralel — jam monotonic sama (stempel receive
   per-record oleh driver).
4. **Yang tetap butuh host/lab nyata:** U-14/U-15/U-03, engine
   terenkripsi, ratifikasi U-16/V35-obs-01 — tidak berubah (BLOCKED
   otorisasi/akses), tercatat di register. **[KOREKSI LANJUTAN 2026-12-22: U-03 ternyata sudah RESOLVED oleh V24 (2026-12-15) — lab expired-pair wire-identical + regresi TestSSLExpiredPairKeepsServing (hijau, diverifikasi ulang pada pohon eksekusi sesi ini); lihat §11.3.]**

## 5. Distribusi adaptif (§5 mandat) — tidak diaktifkan, sesuai gerbang

Aktivasi distribusi produksi hanya boleh terjadi BILA §3 membuktikan
tindakan server yang dipahami client (mandat §5 pembuka). §3 tidak
membuktikannya (Q1/Q2 = TIDAK) → **tidak ada scheduler produksi yang
ditulis/diaktifkan sesi ini**. Observabilitas & fondasi yang memang
sudah ada tetap dipertahankan dan terdokumentasi (capacityTracker EWMA
per-node pada heartbeat; frozen manifest host fisik per attempt pada
gate; pengecualian & alasan pada pemetaan attempt). Pemodelan offline
§5.5 (adaptif vs merata) **NOT_RUN** — prasyaratnya (mekanisme kendali
§3) belum ada; menjalankannya pada simulator sintetis hanya akan
menghasilkan klaim yang tidak bisa ditransfer ke produksi. Kapan pun
mekanisme sah muncul (versi client baru), kelayakan-first (§5.3:
N × ambang byte per arah + sisa waktu) dan snapshot anggota beku (§5.1)
sudah tersedia struktur datanya pada gate bundle (Hosts per-attempt +
peran fleet) — evaluasi §6 sesi ini justru memperketat keanggotaan
wajib kedua arah.

## 6. Pembuktian fisik (§6 mandat) — evaluator diperketat, bukan dilonggarkan

Analisis celah terhadap pseudocode V37:

- Logika kombinasi V35 memeriksa **union** (DL ∪ UL) terhadap peran
  kombinasi. Baris 012 dengan DL={VPS0,VPS1} dan UL={VPS1,VPS2}
  memenuhi union DAN minimum dua-host-per-arah lama — persis kelas
  "dua dari tiga memenuhi minimum lama tetapi gagal permintaan
  terbaru" yang dilarang V37 §2.
- Baris 02 tidak memeriksa `coordinator_payload_bytes == 0`.

Perbaikan pada `internal/sessioneval/gate.go` (semua pemeriksaan V35
tetap aktif, tidak ada yang dilonggarkan):

1. `required ⊆ dl AND required ⊆ ul` — setiap peran wajib kombinasi
   harus jadi host langsung-terkualifikasi pada KEDUA arah (punuk
   pseudocode V37 `coverage = required.issubset(dl) and
   required.issubset(ul)`).
2. Baris 02: koordinator (peran fleet `1` = VPS1, identitas resmi
   endpoint 75239) **wajib dideklarasikan** pada pemetaan host attempt
   dan **payload-nol** — DL/UL/Intr/IntrDL/IntrUL/UDPBytes > 0
   (termasuk sub-ambang) = GAGAL; tak dideklarasikan = **fail-closed**
   (nol yang tak terbukti ≠ nol yang terbukti).
3. Validasi peran host pada sisi UL kini juga dijalankan (sebelumnya
   host UL-saja dengan peran cacat dilewati senyap — ketat-seragam).

Lima tes negatif baru (gate_test.go) membuktikan penolakan yang
dimandatkan: (a) 012 DL 0+1 / UL 1+2 → GAGAL dengan alasan per-arah
(judge-nya sendiri SAH 2-per-arah — pembuktian bahwa gap ada di gate,
bukan di judge); (b) 02 koordinator ber-payload sub-ambang 500.000 B →
GAGAL; (c) 02 koordinator tak dideklarasikan → GAGAL fail-closed; (d)
satu host satu byte di bawah ambang (999.999) → GAGAL; (e) tukar host
pasca-snapshot (host penyumbang tidak terdeklarasi) → GAGAL. Jalur
bahagia evaluator-nyata tetap LULUS pada logika ketat → bukti
kompabilitas-maju. Matriks tes: 26 tes gate hijau; seluruh 20+ kasus
negatif V35 tetap menolak.

Kontrol positif offline untuk logika evaluator kini lengkap: fixture
sintetis tetap tidak dapat meluluskan rilis (baris sintetis tidak pernah
memenuhi kombinasi; label PASS telanjang ditolak dengan re-derivasi).

## 7. Operasi (§7 mandat)

1. **Fleet 3/3 baca-saja** (2026-12-22 08:25 WIB; detail
   [evidence/v37/fleet-inventory-2026-12-22.md](evidence/v37/fleet-inventory-2026-12-22.md)):
   layanan aktif pada ketiga host; digest biner aktif
   `2e0ddb46…` == manifest v1.6.0-beta.2 seragam; port efektif VPS-0
   8080 (controller), VPS-1 5060+8080, VPS-2 8080-only (koreksi V36
   dikonfirmasi `ss` live); **kebersihan relay bertahan** —
   `STS_DISTRIBUTOR_BACKENDS` 0 baris pada semua `.env`, 0 baris
   journal relay/distribusi sejak penghapusan V36, termasuk melintasi
   reboot VPS-1 (startup bersih 2026-12-22 03:25:43 WIB); sertifikat
   controller LE valid s.d. 2027-03-11; cron pengukuran VPS-2 + nPerf/
   ZeroTier + instalasi duplikat VPS-2 tercatat utuh (keputusan tetap
   milik operator; tidak dimutasi).
2. **Matriks lokal penuh hijau** pada pohon kandidat (gofmt, build, vet,
   unit, e2e, race, cross-build amd64+arm64, config-parity, r15) +
   replay E3 + self-test AUD38/NGP-12 + kampanye diferensial ulang —
   [evidence/v37/local-matrix-2026-12-22.md](evidence/v37/local-matrix-2026-12-22.md).
   Scale-lab lokal tidak direproduksi (sandbox 2 vCPU — kelas
   lingkungan sama dengan V27); **gerbang otoritatif = CI pada SHA
   final** (run #852 dianalisis §2). **[TINDAK LANJUT PASCA-PUSH
   2026-12-22 ~01:50Z: run `50946345616` pada SHA eksekusi `8f42c79` =
   SUCCESS penuh — build-test 01:37:39Z→01:48:16Z, scale-lab
   01:37:40Z→01:39:34Z; SHA final dokumentasi ini adalah komit
   finalisasi di atasnya.]**
3. **Tidak ada RC baru**: signing key operator; G1/G3/G5/G6 belum lulus.
   Migrasi beta.2/beta.3 dan pemulihan tanpa relay tetap menunggu RC.
4. Nol kredensial dalam artefak; nol perubahan DNS/registrasi/
   Cloudflare; nol peluncuran client resmi; mutasi host NOL (baca-saja).

## 8. Keputusan gerbang (nilai aktual, kandidat = pohon kerja sesi ini; CI final pada SHA push)

| Syarat | Bukti lulus |
|---|---|
| G1 | **NOT_VERIFIED** — nol sesi client resmi baru (AUD-36/44: nonpublishing resmi tidak ada; preflight menolak); insiden publikasi tidak terulang; CLI acuan terverifikasi ulang (digest == pin) |
| G2 | **FAIL** — item acceptance Sasaran A terbuka (U-03/U-14/U-15, engine terenkripsi, ratifikasi U-16 & V35-obs-01); kampanye diferensial ulang 10/10 MATCH tanpa divergensi baru (bukti tambahan, bukan penutup item). **[KOREKSI LANJUTAN 2026-12-22: U-03 dikeluarkan dari daftar pemblokir (RESOLVED V24, register V37-13); vonis FAIL tetap]** |
| G3 | **NOT_VERIFIED** — empat kombinasi fisik tidak tertutup (butuh sesi client sah; BLOCKED AUD-36/44); evaluator kini memaksa tiga-dari-tiga kedua arah + koordinator 02 payload-nol (§6) |
| ALL_VPS | **NOT_VERIFIED** — tidak ada attempt fisik; evaluator menolak dua-dari-tiga per-arah pada 012 (tes negatif bukti) |
| ADAPTIVE | **NOT_RUN (digerbang §3)** — tidak ada kendali server yang dipahami client yang terbukti (Q1/Q2 = TIDAK); tidak ada klaim alokasi byte |
| G4 | **FAIL** — resilience PASS_LAB (bukan PASS penuh); tanpa blocker kode baru; tes negatif V37 lulus (5 kasus baru) |
| G5 | **NOT_VERIFIED** — RC belum dipotong (signing operator); CI pada SHA integrasi terverifikasi termasuk run gagal #852 (transient, terdokumentasi); CI pada SHA eksekusi 8f42c79 = SUCCESS penuh (run 50946345616: build-test + scale-lab, diverifikasi 2026-12-22T01:50Z) |
| G6 | **NOT_VERIFIED** — reviewer memeriksa bukti primer sesi ini (laporan + bukti tautan); runbook VPSxxx & penerimaan operator belum selesai; register konsisten |

**ALL_TARGETS_PASSED = NO · BETA_READY = NO → NO-GO. VPSxxx tetap
TERKUNCI.** Kelulusan tidak memberi izin deploy otomatis. BETA_READY ≠
BETA_DEPLOYED ≠ PRODUCTION_FINAL.

## 9. Hambatan eksternal, prasyarat minimum, dan eksperimen pembeda berikut

1. **Jalur pengujian client resmi** (prasyarat G1/G3/ALL_VPS): mekanisme
   nonpublishing resmi, ATAU jalur sah baru yang disetujui operator,
   ATAU mandat pengiriman draft pertanyaan Ookla (V35 §8; diperbarui
   pertanyaan roadmap multi-host UL + nonpublishing). Yang dapat
   memenuhi: Ookla (vendor) atau operator (menerima BLOCKED permanen
   untuk CLI 1.3.0.102 ke bawah).
2. **Bukti material baru** untuk Sasaran B: versi CLI > 1.3.0.102,
   perubahan konfigurasi resmi, atau protokol acuan > 2.11.5.2. Probe
   kanal resmi sesi ini membuktikan belum ada perubahan; eksperimen
   pembeda berikut = probe periodik pasif (murah, tanpa peluncuran) +
   analisis penuh bila versi baru muncul.
3. **RC v1.6.0-beta.3**: signing ceremony operator SETELAH G1/G3/G5/G6
   hijau; urutan VPS2→VPS0→VPS1 hanya bila otorisasi + backup
   terenkripsi + restore teruji + kompatibilitas campuran tersedia
   (runbook tidak berubah; prasyarat relay VPS-1 telah bersih).
4. **Keputusan operator tertunda** (bawaan V36 §8, dibuktikan masih
   hidup sesi ini): cron pengukuran VPS-2, nPerf/ZeroTier, instalasi
   duplikat VPS-2, pemantauan renewal cert controller (≈79 hari), V35-
   obs-01 (analisis/ratifikasi).

## 10. Artefak sesi (semua pada main; arsip historis tak tersentuh)

- Laporan ini: `report/V37-all-vps-production-beta.md`.
- Bukti: `report/evidence/v37/` — `fleet-inventory-2026-12-22.md`,
  `baseline-ci-verification-2026-12-22.md`,
  `cli-offline-verification-2026-12-22.md`,
  `local-matrix-2026-12-22.md`, `aud38-campaign/` (raw.json + 10
  skenario), `manifest.sha256`.
- Kode + tes: `internal/sessioneval/gate.go` (penyempurnaan §6),
  `internal/sessioneval/gate_test.go` (5 tes negatif V37 + fixture 02
  dengan koordinator zero-payload), `tests/differential/test_e3_replay.py`
  (regresi replay §4), `.github/workflows/ci.yml` (langkah replay E3).
- Register: `report/REQUIREMENT_TRACEABILITY.md` §V37 (V37-01..V37-10).
- Dokumen status: `docs/context/START_HERE.md` (butir 3g),
  `docs/context/CURRENT_STATE.md` (checkpoint V37 di atas, V36
  dipertahankan), README (blok status V37).

## 11. Lanjutan sesi 22 Desember (continuation — pasca-laporan)

Sesi lanjutan atas instruksi operator ("lanjutkan sampai benar-benar selesai… tanpa menyalahi aturan baku"). Disiplin tidak berubah: nol peluncuran client resmi (AUD-36/44), nol mutasi host (fleet baca-saja), nol perubahan ambang, tanpa RC. Bukti primer baru + koreksi:

1. **Probe pasif SELURUH permukaan pembuka ulang register — TIGA-TIGA TIDAK TERPENUHI** (evidence/v37/cont/cli-channel-probe-2026-12-22.txt, cli-config-2026-12-22.json, ooklaserver-stable-probe-2026-12-22.txt): (a) CLI 1.3.0.102 tetap terbaru (1.2.1–1.5.0 tidak dipublikasikan; digest 31f1124c…/84645c4e… == pin); (b) config live tidak berubah material (saveTestResultUrl HADIR; connectionStrategies TIDAK ADA; suite/app/servers; identik tangkapan 2026-12-19); (c) kanal stabil OoklaServer masih mengirim biner == pin 2.11.5.2 (sha256 tarball ce180aa3…; banner lab verifikasi "2.11.5.2 build 2026-06-04.1737.7d0993d"). Eksperimen negatif tertutup tidak diulang (§3.3); NO-GO kombinasi teruji tetap.
2. **Fleet baca-saja diverifikasi ulang 3/3 sehat** (cont/fleet-readonly-2026-12-22.md + transkrip per-host): digest seragam 2e0ddb46… == v1.6.0-beta.2, relay-clean seluruh host, VPS-2 8080-only terkonfirmasi, UAEG 1.1.6; load VPS-2 ~6.4 dicatat (item operator V36 §8).
3. **Koreksi register (sel basi)**: U-03 RESOLVED oleh V24 (2026-12-15) — lab expired-pair wire-identical + regresi; sel "U-03 terbuka" pada pemetaan §1–16 V35 dan §4.4 laporan ini BASI, dikoreksi; regresi diverifikasi ulang HIJAU pada pohon eksekusi (cont/u03-regression.txt). U-14 ditutup V24 TINGKAT KODE (4 divergensi web-client + 2 sesi web resmi PASS_REAL jalur lokal; sisa = rerun LIVE yang terikat rilis berikutnya + rekonsiliasi fleet). Vonis G2 TIDAK berubah (masih FAIL) — hanya daftar pemblokirnya terkoreksi (U-14 live-lane, U-15, engine terenkripsi, ratifikasi U-16/V35-obs-01).
4. **V35-obs-01 ANALYZED — mekanisme TERBUKTI dengan bukti primer baru** (v35-obs-01-analysis-2026-12-22.md + cont/e5-mechanism.json): acuan TIDAK membaca socket selama stream UPLOAD_STATS (buang pasif) → byte tak terbaca saat close → kernel RST (RFC 1122 §4.2.2.13); Go membaca-dan-membuang → FIN. Pembeda C2 (satu byte non-perintah → RST); C5 (QUIT diabaikan penuh mid-stream); kontrol C1 eof; C3/C4 mereproduksi arsip; jalur resmi tidak tersentuh (B8/E0; E1/E2 kedua engine eof). Ratifikasi tetap keputusan operator (opsi A deviasi terdaftar — disarankan; opsi B paritas linger-0).
5. **Matriks lokal penuh 14/14 PASS** pada pohon eksekusi (cont/local-matrix.txt): gofmt/build/vet/unit/e2e/race/cross-build amd64+arm64/config-parity/r15/NGP-12/AUD38/E3-replay/koherensi versi. CI pada SHA final push = gerbang otoritatif (diverifikasi pasca-push).
6. **Tabel gerbang pasca-lanjutan**: G1 NOT_VERIFIED / G2 FAIL (daftar pemblokir terkoreksi) / G3 NOT_VERIFIED / ALL_VPS NOT_VERIFIED / ADAPTIVE NOT_RUN / G4 FAIL / G5 NOT_VERIFIED / G6 NOT_VERIFIED → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI. Bukti baru: evidence/v37/cont/ + dua dokumen analisis + register V37-11..V37-16.

— Agent Executor, 2026-12-22.

## 12. Lanjutan kedua (tugas operator URL database + reproduksi pin segar + fleet baca-saja ulang)

Sesi lanjutan kedua atas unggahan operator `ookla-url-database.json`
(commit `6413b65b`, "Add files via upload", 2026-12-22T04:23:06Z —
satu-satunya perubahan pada main sejak sesi lanjutan pertama; CI pada SHA
itu hijau: build-test + scale-lab SUCCESS via check-runs API, diverifikasi
ulang oleh sesi ini). Disiplin tidak berubah: nol peluncuran client resmi
(AUD-36/44 mengikat), **nol eksekusi biner yang diunduh** (verifikasi
murni pasif: unduhan + sha256 + `strings` statis — lebih ketat daripada
probe sesi sebelumnya yang menjalankan `--version` metadata-only), nol
mutasi host, nol perubahan ambang, tanpa RC. Bukti primer baru:

1. **Tugas operator `ookla-url-database.json` DIEKSEKUSI penuh sesuai
   aturan tertanamnya**
   ([evidence/v37/url-database-verification-2026-12-22.md](evidence/v37/url-database-verification-2026-12-22.md)):
   kanal CLI resmi di-probe ulang (1.2.0/1.3.0 = HTTP 200; 1.2.1–1.5.0 =
   403 → **1.3.0/1.3.0.102 tetap terbaru**); kelima arsitektur linux 1.3.0
   diunduh dan diverifikasi digest-nya (data baru: i386 `817f7e81…`, armel
   `53bca0b1…`, armhf `aa388599…`, aarch64 biner `99ff9b62…`); installer
   resmi OoklaServer **dibaca sebagai teks, tanpa dieksekusi** —
   `BASE_DOWNLOAD_PATH` kanal stabil + pemetaan 4 platform terekstrak dari
   `detect_platform()`; tiga tarball kanal stabil diverifikasi (biner x86_64
   == PIN `f19e5ed2…`; tarball `ce180aa3…` == probe sebelumnya → kanal
   byte-identik; aarch64 `f7fd93c3…` dan macosx `04a1e383…` dicatat
   sebagai data segar; `OoklaServer.properties.default` identik tiga
   platform `ec9227d8…`); **freebsd13_64 = AccessDenied** (263 byte XML —
   dicatat jujur pada database, tanpa menebak URL alternatif); database
   diperbarui sesuai aturannya: histori dipertahankan, entri acuan 1.2.0
   ditambah, JSON valid, tanggal pemeriksaan dicatat hanya setelah
   pemeriksaan berhasil.
2. **Reproduksi pin dari lingkungan eksekusi baru**: `31f1124c…` (CLI
   1.2.0.84), `84645c4e…` (CLI 1.3.0.102) dan `f19e5ed2…` (OoklaServer
   2.11.5.2) — ketiganya direproduksi segar dari kanal resmi oleh sesi ini
   → integritas acuan lintas-sesi TERKONFIRMASI dari lingkungan berbeda.
3. **Config live resmi di-probe ulang** (`cli.speedtest.net/api/cli/config`,
   HTTP 200, 12:5x UTC): kunci material identik arsip — `saveTestResultUrl`
   HADIR; `connectionStrategies`/`single-server`/`round-robin`/`numServers`
   TIADA; 10 server (ID sama, urutan dua entri berbeda — non-material);
   arsip segar `cont/cli-config-2026-12-22b.json`.
4. **Fleet baca-saja diverifikasi ulang 3/3 sehat** (12:46 UTC;
   [evidence/v37/cont/fleet-readonly2-2026-12-22.md](evidence/v37/cont/fleet-readonly2-2026-12-22.md)
   + transkrip `fleet2-VPS{0,1,2}.txt`): layanan aktif 3/3 pada
   v1.6.0-beta.2, digest `2e0ddb46…` seragam == manifest; relay bersih
   (0 baris journal di seluruh host, bertahan pasca-reboot VPS-1); VPS-2
   8080-only; duplikat lama VPS-2 tidak berjalan (sesuai catatan); cert
   controller diverifikasi ulang `notAfter 2027-03-11 20:36 GMT` (path
   `/etc/speedtestserver/tls/controller-fullchain.pem`, dari
   `OoklaServer.properties`); load VPS-2 ~4.8–5.7 dicatat (item keputusan
   operator tetap); nol mutasi host.
5. **Permukaan pembuka ulang register — TIGA-TIGANYA tetap TIDAK
   TERPENUHI** (versi CLI baru / perubahan config material / biner baru
   pada kanal stabil) → eksperimen negatif tertutup TIDAK diulang (mandat
   §3.3, tanpa perubahan material); vonis NO-GO untuk kombinasi teruji
   TIDAK berubah.

Tabel gerbang TIDAK berubah: G1 NOT_VERIFIED / G2 FAIL / G3 NOT_VERIFIED /
ALL_VPS NOT_VERIFIED / ADAPTIVE NOT_RUN (digerbang §3) / G4 FAIL / G5
NOT_VERIFIED / G6 NOT_VERIFIED → **ALL_TARGETS_PASSED = NO, BETA_READY =
NO, VPSxxx TERKUNCI.** Register ditambah V37-17..V37-20. Artefak sesi:
`ookla-url-database.json` (diperbarui sesuai aturan tertanam),
`evidence/v37/url-database-verification-2026-12-22.md`,
`evidence/v37/cont/{fleet-readonly2-2026-12-22.md, fleet2-VPS0.txt,
fleet2-VPS1.txt, fleet2-VPS2.txt, cli-config-2026-12-22b.json}` +
manifest diperbarui.

— Agent Executor (V37 continuation-2), 2026-12-22.

**[TINDAK LANJUT PASCA-PUSH 2026-12-22 13:2xZ: CI pada SHA eksekusi
`ea3dda7381025d9fc04df71529f5e3a20652ac80` = SUCCESS penuh — workflow
run `51062245144`: build-test SUCCESS (12:52:35Z → 13:02:55Z, 39 langkah,
tanpa langkah gagal) + scale-lab SUCCESS (12:52:34Z → 12:54:19Z, 11 langkah),
diverifikasi via API jobs (`actions/runs/51062245144/jobs`). Catatan jujur
metode: endpoint check-runs sempat menampilkan status basi `in_progress`
hingga ≥13:16Z walau job build-test sudah selesai 13:02:55Z — status
endpoint jobs di atas yang otoritatif. Komit finalisasi ini murni
dokumentasi di atas SHA eksekusi tersebut; CI pada SHA finalisasi
diverifikasi pasca-push dengan metode yang sama.]**
