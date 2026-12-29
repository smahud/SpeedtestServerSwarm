# Antrean Keputusan Operator menuju Production Beta (V41, 2026-12-25)

**Pembaruan V47 (2026-12-25):** sesi V47 (master prompt V47) menutup pertanyaan identitas-sesi terakhir dan MENGEMBALIKAN rantai bukti G3 ke validitas protokol penuh: hello 3-token klien resmi TERBUKTI membawa UUID sesi (== result id, UPPERCASE), reference daemon TERBUKTI mendaftarkan sesi dari bentuk itu (validasi RS256 asinkron + `denyInvalid` + parse-boundary terdekripsi; registry case-sensitive; artefak instrumen mock lama dikoreksi), dan parity fix native kini menghasilkan **nol byte payload TCP tak-teratribusi** untuk kedua generasi klien di jalur lab (E7/E8; [bukti](../../report/evidence/v47-re-hello-differential/)). **Tidak ada mekanisme distribusi baru — NO-GO Distribusi C dikonfirmasi ulang dengan model protokol lengkap**; G3 tetap FAIL; BETA_READY tetap NO. Keputusan operator BARU menunggu: V47-Q1 (upacara rilis beta.6 + deployment ter-tanda tangan untuk fix atribusi/paritas), V47-Q2 (satu attempt fleet nonpublishing 1.3.0.102 sebagai baris bukti ter-atribusi penuh PERTAMA — bukan klaim G3), V47-Q3 (deviasi denyInvalid — rekomendasi: dipertahankan), V47-Q4 (catatan integritas instrumen) — rincian di [docs/v47/V47_OPERATOR_DECISION_QUEUE.md](../v47/V47_OPERATOR_DECISION_QUEUE.md).

**Pembaruan V45 (2026-12-25):** mandat operator "lanjutkan sampai selesai… memenuhi target project" tercatat pada [addendum V45](../context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md) dan me-resolusi P1 (opsi a), P4 (opsi a), P6-U16 (opsi A), P7, P8; P5/D3 terisi hasil X-series: **X1 DIBANTAHKAN RUNTIME** ([laporan V45 §1](../../report/2026-12-25-v45-xseries-runtime-executed.md)) — disposisi G3 mengikuti klausul V30; item eksternal tetap §3 addendum (U-15, U-01, multi-A publik, VPSxxx).

**Status:** dokumen operasional aditif di bawah CONTRACT.md; TIDAK mengubah gerbang, ambang, atau invarian arsitektur apa pun. Disusun sesi V41 sebagai bentuk nyata mandat "pastikan target masuk production beta bisa tercapai dengan cara apapun": seluruh pekerjaan sisi-agent yang tersisa telah selesai/tervalidasi, dan jalur menuju `BETA_READY` kini murni rangkaian keputusan operator. Dokumen ini menyajikan pilihan; ia TIDAK mengambil satu pun keputusan (CONTRACT §0: perubahan gerbang/invarian memerlukan persetujuan operator bertanggal).

**Sumber kebenaran:** [peta ketercapaian production-beta](production-beta-achievability-map.md) (V40 — graf P1–P9), [CONTRACT.md](../../CONTRACT.md) §0.4/§9, [addendum operator 2026-12-18 (network entropy)](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md), [addendum operator 2026-12-19 (client behavior foundation)](../context/OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md), register V35–V40.

**Cara pakai:** balas (di chat proyek) dengan nomor keputusan dan kalimat dari bagian "Format jawaban". Keputusan hanya sah bila berasal dari operator dengan tanggal eksplisit; dicatat oleh agen ke dokumen bertanggal + register (pola addendum 2026-12-18/19).

## Fakta kesiapan yang sudah berdiri (tidak menunggu apa pun)

- Harness X-series: konformasi protokol **25/25** + selftest skenario **7/7** — tervalidasi V39 DAN **direproduksi di lingkungan segar ketiga** oleh V41 ([bukti](../../report/evidence/v41-baseline-decisionqueue/harness-reproducibility-2026-12-25.md)); gerbang `--official` terbukti **gagal-tertutup** tanpa ratifikasi.
- Lingkungan eksekusi: T1–T4 ALL PASS (V40 + reproduksi V41).
- Evaluator G1–G6 ketat, hijau, teruji-negatif (V35/V37); vonis V40: tidak ada blok sisi source/CI/installer.
- Baseline: `main` `2db7ed4` CI hijau (run #877, diverifikasi segar oleh V41); pin acuan stabil; seluruh kondisi pembuka-ulang register TIDAK terpenuhi (probe pasif V40 hari yang sama, kanal CLI s.d. 1.7.0).
- Fleet terakhir diverifikasi baca-saja 2026-12-22 (3/3 sehat `v1.6.0-beta.2`, relay-clean) — verifikasi ulang tersedia atas instruksi operator (jalur baca-saja V36/V37).

## P1 — Ratifikasi kelas prosedur AUD-44 [OPERATOR] — KUNCI SEGALANYA

- **Apa yang diputuskan:** apakah kelas prosedur "pengujian klien resmi terhadap endpoint terdaftar dengan result-save ditolak melalui instrumen namespace-hosts privat" diratifikasi sebagai jalur bukti tetap (opsi a), ATAU wajib bentuk V22 murni — uji genuine, hasil dipakai normal, tanpa instrumen (opsi b). Proposal sumber: [V38 §3](../../report/2026-12-24-v38-client-1.3.0-delta-and-methods.md), termasuk kualifikasi jujurnya (dua run V38 dieksekusi sebelum teks V34 §2 dibaca; insiden 7-hasil ter-publish tidak terulang; persisted=false terverifikasi dari warning klien sendiri).
- **Membuka apa:** seluruh eksperimen runtime X-series (X1/X2/X3) + jalur bukti G1/G3 + (setelah bukti X1/X3) keputusan D3/P5. Tanpa P1: tidak ada peluncuran klien resmi baru (disiplin AUD-36/44) dan koridor §0.7 berhenti di temuan statis X1.
- **Format jawaban:** "P1: SAYA RATIFIKASI [opsi (a) instrumen namespace-hosts / opsi (b) bentuk V22 murni tanpa instrumen] kelas prosedur AUD-44 usulan V38 §3, berlaku mulai <tanggal>, untuk klien ter-pin 1.2.0.84/1.3.0.102."

## P2 — Eksekusi X-series runtime [EVD — AGEN, otomatis setelah P1]

- Setelah P1, sesi berwenang menjalankan **X1** (penolakan listener mid-sesi di bawah multi-A — kandidat koridor §0.7 terakhir), **X2** (batas retry single-A) dan **X3** (S1–S4 di 1.3.0) memakai harness ter-deliver; hasil tercatat ke report/ dengan label LAB/REAL yang jujur. Tidak ada teks keputusan tambahan — P1 adalah gerbangnya. Bila X1 terbukti: primitif steering per-dial tanpa-relay menjadi kandidat pertama yang lolos; bila terbantahkan: lihat P5.

## P4 — Definisi gerbang G1 "nonpublishing resmi" [OPERATOR]

- **Apa yang diputuskan:** gerbang G1 meminta "mekanisme nonpublishing RESMI"; klien ter-pin (1.2.0.84/1.3.0.102) tidak menyediakan flag resmi semacam itu. Pilihan: (a) menerima jalur nonpublishing hasil ratifikasi P1 sebagai mekanisme yang memenuhi G1 — keputusan definisi-gerbang bertanggal dengan rasional (CONTRACT §0; BUKAN pelonggaran senyap; jalur V22 "genuine test, hasil dipakai normal" tetap sah per §0.1); (b) mempertahankan makna harfiah → G1 menunggu sampai Ookla menerbitkan mekanisme nonpublishing resmi (item watch D-series).
- **Format jawaban:** "P4: G1 nonpublishing = [opsi (a) jalur P1-ratifikasi / opsi (b) menunggu mekanisme resmi Ookla], rasional: <…>, tanggal: <…>."

## P5/D3 — multi-A pada hostname registrasi sendiri + disposisi G3 (kondisional) [OPERATOR]

- **Apa yang diputuskan:** (i) setelah X3/X1 membuktikan semantik 1.3.0: apakah hostname registrasi milik sendiri (VPS-1, Server ID 75239) ditambah beberapa A record node untuk failover waktu-koneksi (D3/B5/S3 — sifatnya ketersediaan, BUKAN distribusi per-sesi; menyentuh DNS record milik registrasi sendiri → murni keputusan operator, addendum 2026-12-19 §4.3); (ii) bila X1 terbantahkan: disposisi formal gerbang G3 — tunggu kemampuan pihak Ookla (watch D5/D6) ATAU disposisi bertanggal berdasarkan klausul V30 "no BETA gate may rely on multi-worker contribution" (CONTRACT §0).
- **Format jawaban:** "P5/D3: multi-A = [ya, setelah bukti X1/X3 / tidak]; disposisi G3 bila X1 gagal = [tunggu D5/D6 / disposisi formal V30], tanggal: <…>."

## P6 — Item G2 yang terbuka [OPERATOR]

1. **U-14** — rerun live-lane web-client resmi: terikat RC berikutnya + rekonsiliasi fleet (jalur sudah ditutup di kode oleh V24). Format: "P6-U14: jadwalkan rerun pada RC v1.6.0-beta.3."
2. **U-15** — Host Tester: butuh keterlibatan operator + portal Ookla (prosedur: [HOST_TESTER_RUNBOOK (repo induk)](https://github.com/smahud/SpeedtestServer/blob/main/docs/HOST_TESTER_RUNBOOK.md)). Format: "P6-U15: [jadwalkan / disposisi formal], tanggal: <…>."
3. **Ratifikasi U-16 + V35-obs-01** — dua deviasi terdaftar terhadap acuan (swallow first-burst ±64 KiB per UUID; close ref-RST vs Go-FIN). Analisis + rekomendasi opsi A: V37 §11.4. Format: "P6-deviasi: SAYA [ratifikasi opsi A / tolak dengan arahan], tanggal: <…>."
4. **U-01** — engine terenkripsi: vendor-gated; dapat di-disposisikan formal. Format: "P6-U01: [disposisi formal menunggu vendor / tetap terbuka]."

## P7 — Drill resiliensi nyata G4 [OPERATOR]

- **Apa yang diputuskan:** otorisasi + penjadwalan drill kelas AUD-18/20 (reboot/crash soak systemd nyata) pada cluster development tiga node, dieksekusi melalui kanal berwenang (preseden V36). Satu-satunya jalan menutup FAIL G4.
- **Format jawaban:** "P7: SAYA OTORISASI drill resiliensi G4 pada <tanggal/jendela>, lingkup <VPS-0/1/2>."

## P8 — Upacara RC v1.6.0-beta.3 [OPERATOR]

- **Apa yang diputuskan:** cut + tanda tangan RC dari `main` hijau (signer keypair #6 di VPS-0, CONTRACT §9) + publikasi kit + verifikasi URL. Membuka: G5, pengikatan tag runbook VPSxxx (lihat catatan V41 di runbook), dan rerun U-14.
- **Format jawaban:** "P8: SAYA JADWALKAN upacara RC v1.6.0-beta.3 pada <tanggal>; SHA kandidat: <…>."

## P9 — Penerimaan G6 [OPERATOR, setelah P1–P8]

- Cek kelengkapan runbook VPSxxx (pemeriksaan V41 ter-deliver; temuan tag-basi/fabric-V30 sudah direkonsiliasi oleh catatan V41) + reviu bukti primer + sign-off penerimaan operator. Format: "P9: penerimaan G6 [diberikan dengan bukti run # / ditunda karena <…>]."

## Urutan yang disarankan

P1 → P2 (otomatis oleh agen) → P4 + P5 → P8 → P6 (U-14 terikat RC) + P7 → P9 → **BETA_READY** → operator deploy manual di VPSxxx (**BETA_DEPLOYED** dimulai, CONTRACT §0.4).

---

*Disusun sesi V41; tidak ada ambang diturunkan; tidak ada gerbang diubah; seluruh keputusan di atas milik operator semata.*

## Catatan sesi V43 (2026-12-25) — item operator BARU V43-dns-01 — **SUPERSEDED — INCORRECT CONTROLLER IDENTITY ASSUMPTION** (dicabut keputusan operator V44 2026-12-25)

> **STATUS V44 (2026-12-25):** item V43-dns-01 di bawah ini telah DICABUT
> sebagai keputusan operasional — ditandai **SUPERSEDED — INCORRECT
> CONTROLLER IDENTITY ASSUMPTION**. Lihat addendum operator
> [OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md) §5.
> Operator TIDAK diminta memperbarui record A `controller.lumajangnetworks.my.id`.
> Temuan konfigurasi-basi V43 tetap valid sebagai bukti; diagnosis
> arsitektur dan rekomendasi perbaikannya salah (domain VPS-1 tidak boleh
> menjadi endpoint Controller). Koreksi yang berlaku: Controller locator
> kembali ke domain kanonik VPS-0 (`speedtest.yapsidarussalam.or.id:8080`,
> CONTRACT §0.2.1) lewat operator announce; node bermigrasi otomatis via
> discovery terpercaya; tidak ada prasyarat DNS pada zone
> lumajangnetworks.my.id. Teks asli item dipertahankan berikut sebagai
> rekam sejarah (tidak dihapus).

Sesi V43 (verifikasi read-only pasca-pernyataan operator "VPS0 sudah bisa
di akses") menemukan bahwa pemulihan host VPS-0 sudah nyata (controller
aktif melayani discovery 200 lokal; firewall host terbuka) **tetapi
kontrol-plane masih split-brain oleh SATU record DNS basi**: IP publik
VPS-0 berubah `36.90.174.87` → `125.163.142.97` (NAT ISP dinamis);
record `speedtest.yapsidarussalam.or.id` sudah mengikuti IP baru, tetapi
record **`controller.lumajangnetworks.my.id` masih menunjuk IP lama yang
sudah mati** — hostname yang dipakai kedua node (`master_locator.json` +
`STS_MASTER_API`). Terbukti dari kedua jaringan node: IP lama timeout
semua port; **IP baru TCP 8080 OPEN + discovery HTTP 200 (~0,1 dtk)**.
Loop retry node masih hidup (challenge 03:20/03:15 WIB 25 Des) — begitu
record diperbarui, re-enroll + heartbeat berlanjut otomatis tanpa
restart. Bukti lengkap:
[report/evidence/v43-fleet-recovery/fleet-recovery-verification-2026-12-25.md](../../report/evidence/v43-fleet-recovery/fleet-recovery-verification-2026-12-25.md).

- **Apa yang diputuskan (V43-dns-01 — DICABUT oleh V44):** memperbarui record A `controller`
  pada zone Cloudflare `lumajangnetworks.my.id` dari `36.90.174.87`
  menjadi `125.163.142.97`. Menyentuh DNS = murni keputusan operator
  (addendum 2026-12-19 §4.3); agent tidak akan pernah menyentuhnya.
- **Membuka apa (usulan asli — DICABUT):** seluruh lane bukti G-gate, drill P7, dan upacara RC P8
  (signer #6 di VPS-0) pada kontrol-plane utuh — melengkapi tahap host
  OPERATOR-0 yang kini sudah pulih. (Jalur ini kini dibuka lewat koreksi
  V44 — bukan lewat record A VPS-1.)
- **Format jawaban (JANGAN lagi dijawab — item dicabut):** "V43-dns: SAYA PERBARUI record A
  `controller.lumajangnetworks.my.id` (zone Cloudflare
  lumajangnetworks.my.id) dari 36.90.174.87 menjadi 125.163.142.97,
  tanggal <…>."
- **Caveat struktural tercatat (opsi operator, bukan keputusan sesi):**
  IP publik VPS-0 dinamis — record akan basi lagi saat IP berubah
  berikutnya. Opsi: (a) perbaikan satu-kali; (b) otomasi pembaruan record
  (DDNS operator-owned); (c) IP statis / relokasi host controller.

*Catatan sesi V43 juga menajamkan konteks P1/P2: pendalaman statis
menemukan kursor alamat dua-famili pada dial 1.3.0.102 ("check for next
AAAA address") yang menjadikan X1 pertanyaan tunggal penentu perilaku
multi-A pada 1.3.0 — run X1 pasca-ratifikasi akan jauh lebih presisi
(11 observables + pivot eksplisit); lihat
[report/evidence/v43-dialpath-cursor/static-x1-cursor-deepening-2026-12-25.md](../../report/evidence/v43-dialpath-cursor/static-x1-cursor-deepening-2026-12-25.md).
Tidak ada ambang diturunkan; tidak ada gerbang diubah.*

---

## Antrean V55 (final architecture lock, 2026-12-29) — Q-V55-1..4

**Pembaruan V55 (2026-12-29):** mandat rekonsiliasi final tereksekusi; addendum mengikat
[OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md)
(V55-01..09; lihat laporan eksekusi [report/2026-12-29-v55-final-architecture-lock-executed.md](../../report/2026-12-29-v55-final-architecture-lock-executed.md)).
Item baru yang menunggu keputusan/tindakan operator:

- **Q-V55-1 (P0, akses): ambil/minta-ulang secret UAEG VPS-1.** Kredensial VPS-1 yang
  diberikan pada sesi V55 terverifikasi MATI (HTTP 401, 2026-12-29 — itu secret pra-rotasi
  V54). Secret hidup (`k-6d9078dddd1a`) hanya tersimpan di `/root/v54-rotation.txt` (600) di
  VPS-1. Jalur: SSH/console VPS-1 → `sudo cat /root/v54-rotation.txt` (lalu hapus file), atau
  `sudo uaeg keys rotate k-6d9078dddd1a`, lalu berikan secret baru pada sesi berikutnya.
  Tanpa ini, tidak ada pekerjaan agen sah di VPS-1.
- **Q-V55-2 (higienis konfigurasi): koreksi `.env` VPS-2 — DIEKSEKUSI 2026-12-29 (V55b).**
  Bootstrap locator basi `controller.lumajangnetworks.my.id` telah dikoreksi ke domain kanonik
  `speedtest.yapsidarussalam.or.id:8080` melalui kanal UAEG ter-autorisasi dengan backup
  byte-exact (`.env.bak-v55b-20261229`, sha256 `acdf3f74…`) + restart bersih terverifikasi
  (enrolled, locator kanonik rev 7, probe controller 200, /hello 200; rollback = restore
  `.bak` + restart). Bukti:
  [report/evidence/v55-architecture-lock/07-q-v55-2-vps2-locator-fix.txt](../../report/evidence/v55-architecture-lock/07-q-v55-2-vps2-locator-fix.txt).
  Item ini SELESAI; disarankan mengecek `.env` VPS-1 pada waktu pengambilan secret (Q-V55-1).
- **Q-V55-3 (kebijakan port host terdaftar):** dokumentasi hosting resmi Ookla (diverifikasi
  2026-12-29: Network Acceptance Policy + "How can I host a server on Speedtest.net")
  mensyaratkan host speedtest.net publik merespons di 8080 DAN 5060; kedua registrasi
  proyek tercatat `host:8080` di API platform. Produk tetap 8080-only (default kode kini
  8080-only; template deployment 8080-only). Keputusan operator: apakah menambah port 5060
  eksplisit pada host terdaftar tertentu (kepatuhan eksternal, konfigurasi eksplisit per-host)
  atau mempertahankan status quo (terdaftar di :8080, berfungsi normal). Layanan terdaftar
  dipertahankan apa adanya sampai keputusan.
- **Q-V55-4 (terbawa, tidak berubah):** rute kondisional V53/V54 — H52-10 multi-registrasi
  satu-metro, evaluasi Speedtest Custom, aktivasi platform D5/mobile (watch), spesifikasi
  procurement worker ber-IP-publik untuk pilot C-3' (Q-V54-2), disposisi formal G3 (klausul
  V30), sign-off G6 — semuanya tetap menunggu operator.

---

## Antrean V56 (insiden operasional, 2026-12-30 WIB) — Q-V56-1..2 (P1)

**Pembaruan V56 (2026-12-30):** mandat model node kanonik (3.7–3.12) telah tuntas di
sesi V55c (`ad6314b`, CI hijau — diverifikasi segar). Sesi V56 mendeteksi insiden
operasional (laporan:
[report/2026-12-30-v56-vps1-outage-detected.md](../../report/2026-12-30-v56-vps1-outage-detected.md);
bukti: [report/evidence/v56-vps1-outage/](../../report/evidence/v56-vps1-outage/)):

- **Q-V56-1 (P1, host): PULIHKAN HOST VPS-1 (45.126.249.250).** Host mati sejak
  ±22:12 WIB 2026-12-29 (terverifikasi 3 vantage independen; gateway provider tetap
  hidup → murni host-level; controller mencatat `health: offline`, last_seen 22:12:03
  WIB). Semua kanal akses (UAEG 3902, SSH 22, daemon 8080) mati bersama host —
  pemulihan HANYA lewat provider console/power (operator). Setelah pulih, verifikasi:
  3902 MCP hidup, `systemctl status speedtestserver-node`, `/hello` 200, dan
  membership controller kembali `healthy` untuk n-41c463c2.
- **Q-V56-2 (P1, registrasi): CEK PORTAL HOST OOKLA UNTUK 75239** setelah host pulih.
  Listing 75239 absen dari API config platform pada observasi 00:41 WIB 30-12
  (serverhost= → kosong; kemarin masih ada; kontrol VPS-2 = 16143 tetap ada). Jika
  listing tidak kembali sendiri setelah host pulih, mungkin perlu tindakan di portal
  host Ookla (login operator). Klasifikasi F-Node VPS-1 TIDAK didemote selama ini
  (aturan §3.10), tapi klien resmi tidak bisa memilih 75239 selama listing hilang.
- **Dibawa, tetap BLOCKED oleh outage:** pembersihan `/root/v54-rotation.txt` di VPS-1
  (file secret rotasi yang kini redundan karena kunci segar; opsional: revoke
  k-6d9078dddd1a yang tak terpakai) — baru bisa dieksekusi setelah Q-V56-1.
- **Tidak berubah:** Q-V55-3 (5060 host terdaftar), Q-V54-2 (worker IP-publik),
  rute kondisional (H52-10 / Speedtest Custom / D5-watch), VPSxxx LOCKED.

---

## Antrean V57 (rekonsiliasi taxonomy, 2026-12-30) — arahan operasional baru

**Pembaruan V57:** audit rekonsiliasi taxonomy operator (§3.13–3.14) TUNTAS — laporan
[report/2026-12-30-v57-taxonomy-reconciliation-audit.md](../../report/2026-12-30-v57-taxonomy-reconciliation-audit.md);
checklist 12/12 terpenuhi. Arahan operasional yang kini mengikat setiap sesi:

- **SETIAP SESI, AKSI FLEET PERTAMA: probe satu-baris VPS-1** (`/hello` di
  `speedtest.lumajangnetworks.my.id:8080`) dan catat statusnya — operator ingin
  kesadaran seketika saat host kembali aktif. Jika aktif kembali: jalankan verifikasi
  pemulihan penuh (3902 MCP, service, /hello, membership controller healthy) + barui
  Q-V56-1, lalu Q-V56-2 (portal host Ookla untuk 75239 bila listing belum kembali) dan
  pembersihan `/root/v54-rotation.txt`.
- **VPS-2 = target resmi PENGGANTI SEMENTARA** (Server ID 16143 terverifikasi) untuk
  pekerjaan sisi-target ter-autorisasi selama VPS-1 mati — direktif operasional dalam
  skenario F2; matriks terkunci 01/12/02/012 TIDAK berubah.
- Tidak berubah: Q-V55-3 (5060), Q-V54-2 (worker IP-publik), rute kondisional
  (H52-10 / Speedtest Custom / D5-watch), VPSxxx LOCKED.

---

## Antrean V58 (CI-flake hardening, 2026-12-30) — tanpa item operator baru

**Pembaruan V58:** dua kelas flake CI yang di-disclose V55b mendapat solusi kandidat yang terekam
([laporan](../../../report/2026-12-30-v58-ci-hardening-executed.md)): kelas re-attempt rr-alignment
di lab DSR V53 (disclosed, berbatas, tiap run terekam, lantai tidak berubah) dan retry port-segar
pada starvation tanpa error di test binding UDP. Tidak ada keputusan operator baru.

- Tetap mengikat: probe /hello VPS-1 pertama tiap sesi (V58: dieksekusi dari vantage baru —
  UNREACHABLE identik dengan kontrol sehat VPS-2 => vantage-blocked, bukan status host).
- Tetap di operator: Q-V56-1 (pemulihan host VPS-1 via provider console), Q-V56-2 (portal host
  Ookla untuk 75239 setelah host pulih), Q-V55-3 (5060), Q-V54-2 (worker IP-publik), rute
  kondisional (H52-10 / Speedtest Custom / D5-watch), VPSxxx LOCKED.
- Opsional operator: `V53_LAB_MAX_RR_RETRIES` (default 2; 0 = matikan kelas re-attempt) jika
  ingin mengubah budget kelas re-attempt di CI — keputusan engineering, bukan threshold.
