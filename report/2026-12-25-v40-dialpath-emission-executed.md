# 2026-12-25 — V40: Pendalaman statis jalur dial X1 + closure emisi server→klien biner resmi + peta ketercapaian production-beta — laporan eksekusi

**Tanggal:** 25 Desember 2026 (WIB) · **Mandat:** arahan operator 2026-12-25 ("lanjutkan sampai selesai; pastikan semua batasan wajib ditaati — misal saat production beta: no proxy, no relay, all swarm member high entropy and unique, dll. — cek saja di docs, semua yang boleh/tidak dan target hingga dinyatakan production beta ready sudah tercantum; Anda wajib memastikan target masuk ke production beta bisa tercapai dengan cara apapun, dimulai dengan metode reverse engineering antara speedtest client official <> OoklaServer binary official") · **Mode:** riset berbasis bukti — nol peluncuran klien resmi (AUD-36/44 dipegang; ratifikasi prosedur masih menunggu keputusan operator), nol eksekusi biner klien yang diunduh (strings/objdump/readelf/analisis relokasi saja), biner acuan OoklaServer 2.11.5.2 dijalankan HANYA sebagai driver lab diferensial ter-establasi (ter-wire di CI; digest diverifikasi sebelum start; diberhentikan bersih), nol mutasi host/DNS/Cloudflare/registrasi/fleet/UAEG, tanpa perubahan evaluator/ambang/dokumen-terkunci/RC.
**Baseline:** `main` `1c7f1c7` (commit terakhir V39, 2026-12-24T16:07:50Z) — diverifikasi via daftar commit segar; nol PR terbuka; VERSION `1.6.0-beta.2`.
**Pin acuan (direproduksi segar + sha256):** CLI resmi `1.2.0.84` (`31f1124c…`) dan `1.3.0.102` (`84645c4e…`) dari kanal resmi; OoklaServer kanal stabil: tarball `ce180aa3…`, **biner di dalamnya `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`** (nilai lengkap pin proyek, terekam di bundle bukti).

---

## Ringkasan eksekutif (vonis)

> **Sesi ini menutup separuh server dari pertanyaan referral secara permanen dan mempertajam separuh klien sampai tingkat instruksi — TANPA membuka satu register tertutup mana pun dan TANPA peluncuran klien resmi.** Temuan kunci: (1) **closure emisi server→klien LENGKAP dua sisi**: katalog wire 51 kasus byte-exact melawan biner acuan ter-pin (semua emisi terklasifikasi: konstanta / waktu-server / turunan-klien / counter / payload; **pemindaian pembawa-alamat: NOL temuan**) + enumerasi statis sisi server (tidak ada kunci properti yang menyuntik konten ke kanal pengukuran; daftar CAPABILITIES = tabel 2 entri tetap) + closure konsumen sisi klien (klien 1.3.0 **tidak memiliki** string `SERVER_HOST_AUTH` sama sekali; klien 1.2.0 hanya membawanya dalam tabel pointer TIDAK-BEREFERENSI — tidak ada versi klien yang mem-parsing flag kapabilitas) → **RE-6 kini tertutup dengan bukti primer segar dari KEDUA sisi**; (2) **pin-first 1.3.0 adalah fakta struktural di lapisan resolver**: limit pertimbangan-alamat DEFAULT = 1 (0x9634e), daftar penuh tetap direkam DnsQueryRecorder tapi hanya alamat pertama yang masuk mesin dial — prior statis X3 naik kelas; (3) **semantik retry dial 1.3.0 terurai**: budget 6 per-koneksi dikonsumsi status 0x51 ("resolusi/percobaan pending" dari cache per-family `ctx+0x138[family]`), **ECONNREFUSED TIDAK di-retry di lapisan dial** (klasifikasi errno {9,32,40,52}), penolakan gagal-cepat lalu keputusan naik ke pemanggil; `SameServerConnectionStrategy::next()` melempar tanpa syarat ("may only be used to reconnect") — kelas pin scope-reconnect; (4) seluruh permukaan pembuka-ulang register TETAP TIDAK TERPENUHI (kanal CLI di-probe sampai **1.7.0** = 403 semua; kunci watch config live absen; kanal stabil masih mengirim 2.11.5.2 byte-identik); (5) **peta ketercapaian production-beta diserahkan** (docs/operations/production-beta-achievability-map.md): matriks batasan C1–C10 + definisi tiga-gerbang + graf dependensi P1–P9 — vonis jujur: **BETA_READY terjangkau jika dan hanya jika keputusan operator yang tertunda diambil**; P1 (ratifikasi AUD-44) adalah kunci segalanya; §0.7 per-sesi hanya punya SATU kandidat mekanisme hidup di koridor (X1) dan bila X1 terbantahkan, keputusan gerbang G3 milik operator — tidak ada ambang diturunkan, tidak ada gerbang diubah oleh sesi ini.

## 1. Apa yang dieksekusi sesi ini (semua berlabel kelas bukti)

1. **Verifikasi baseline** `main` `1c7f1c7` (daftar commit; nol PR terbuka).
2. **Uji kapabilitas lingkungan T1–T4**: listener TCP/UDP lokal BEKERJA (ALL_PASS — kelas V39; limitasi intersepsi V38 tidak berlaku) → lab katalog wire dieksekusi di sesi ini.
3. **Reproduksi pin segar** (kedua CLI + tarball kanal stabil + biner di dalamnya; nilai penuh pin OoklaServer terekam).
4. **Pendalaman statis jalur dial/koneksi klien 1.3.0.102** (objdump penuh 388.340 baris + pemulihan RTTI/vtable via pemindaian relokasi R_X86_64_RELATIVE + pelacakan xref RIP-relatif): arsitektur strategi koneksi, mesin status dial, produsen status 0x51, klasifikasi errno, dan resolver.
5. **Closure emisi server (statis)**: enumerasi lengkap kunci `OoklaServer.*`, tabel kapabilitas (2 entri, tanpa umpan config), jalur pembangun respons CAPABILITIES (jalur TCP 0x34a302 + jalur WS 0x3606e2).
6. **Katalog wire lab (51 kasus byte-exact)** melawan biner acuan ter-pin: daemon live (banner 2.11.5.2 terverifikasi), baterai protokol lengkap (HELLO/YOURIP/CAPABILITIES/SERVERID/UPTIME/PING/PLOSS/UPLOAD/DOWNLOAD/UDP/HTTP + gerbang-gerbang tepi), klasifikasi field per emisi, pemindaian pembawa-alamat, plus probe pengikatan UUID UDP (deviasi [D] mock terbukti ulang), lalu pemberhentian daemon bersih.
7. **Closure konsumen klien (kedua versi ter-pin)**: xref string CAPABILITIES/UPLOAD_STATS/SERVER_HOST_AUTH pada 1.3.0 (absen) dan 1.2.0 (tabel pointer 0x669340 tanpa referensi kode/relokasi).
8. **Probe pasif permukaan pembuka-ulang**: kanal CLI (1.3.0=200; 1.3.1–1.7.0=403), config live (kunci watch SEMUA absen; `saveTestResultUrl` hadir; engine defaults 4 thread/15 s/32 conn utuh; `suite.global.dynamic.download.isScalingEnabled=true` dicatat — mesin scaling dinamis aktif, kunci strategi multi-server tetap absen), kanal stabil (byte-identik pin).
9. **Peta ketercapaian production-beta** (docs/operations/): matriks batasan ter-verify dari dokumen + definisi target + graf keputusan P1–P9 + vonis jujur.
10. **Kepatuhan batasan sesi** (mandat: "pastikan semua batasan wajib ditaati"): C1–C10 diverifikasi ditaati — nol relay/proxy disentuh, nol modifikasi klien, nol tamper lingkungan, nol manipulasi hasil, entropy/keunikan node tidak tersentuh (read-only), disiplin bukti LAB vs REAL dipegang.

## 2. Temuan utama (dengan kelas bukti)

| # | Temuan | Kelas |
|---|---|---|
| V40-1 | Katalog emisi lengkap biner acuan: 51 kasus byte-exact; SETIAP emisi kanal pengukuran terklasifikasi; **nol field pembawa alamat** (satu-satunya teks merek "Ookla" ada di HTML statis root, bukan alamat) | LAB-WIRE |
| V40-2 | Sisi server statis: tak ada kunci properti yang menyuntik konten ke respons NetGauge; daftar CAPABILITIES tetap {SERVER_HOST_AUTH, UPLOAD_STATS} tanpa umpan config; HELLO = `netgaugeVersionString` (satu-satunya teks yang bisa diatur server; hanya untuk validasi handshake klien) | STATIC-OBSERVED |
| V40-3 | Klien 1.3.0.102: string `SERVER_HOST_AUTH` TIDAK ADA; CAPABILITIES/UPLOAD_STATS hanya jalur kirim. Klien 1.2.0.84: token kapabilitas hanya dalam tabel pointer tanpa referensi (0 xref kode, 0 relokasi). Tidak ada versi klien yang mem-parsing flag kapabilitas → **RE-6 tertutup dua sisi dengan bukti segar** | STATIC-OBSERVED |
| V40-4 | Resolver 1.3.0: limit pertimbangan-alamat DEFAULT = 1 (`movl $0x1` 0x9634e; override hanya via ctx+0x98 dengan flag ctx+0x9d); daftar penuh tetap direkam ("Resolved address %d: %s") — **pin-first struktural di 1.3.0** (prior X3 naik kelas; uji runtime tetap wajib) | STATIC-OBSERVED |
| V40-5 | Mesin dial 1.3.0: budget retry 6 dikonsumsi status 0x51 ("pending") dari cache percobaan per-family (`ctx+0x138[family]`, entri bertype-tag 0x208d80, status int +0x10); klasifikasi errno retryable = {9,32,40,52}; **ECONNREFUSED tidak di-retry di lapisan dial** — penolakan gagal-cepat, keputusan naik ke pemanggil (lapisan stage) | STATIC-OBSERVED |
| V40-6 | `SameServerConnectionStrategy::next()` (vtable+2, 0xa3bbe) melempar tanpa syarat "may only be used to reconnect"; setter vtable+3 menyalin rekaman server 0xF0-byte — kelas pin scope-reconnect; validasi config menolak same-server di luar scope 2; scope initial/scaled/reconnect terkonfirmasi level kode | STATIC-OBSERVED |
| V40-7 | Happy-Eyeballs 1.3.0 family-scoped (slot per-family ctx+0x108/0x120 dengan fallback +0x10/+0x20; kandidat tambahan hanya selama gerbang sisa-terpenuhi) — konsisten V39 F-4, kini dengan alamat lengkap | STATIC-OBSERVED |
| V40-8 | UDP acuan: datagram loaded-latency dengan UUID TIDAK-diumumkan di-drop senyap (RECV hanya untuk UUID ter-umumkan; PLOSS mengecualikannya) — deviasi [D] mock (auto-register) terbukti ulang terhadap daemon | LAB-WIRE |
| V40-9 | Permukaan pembuka-ulang: CLI 1.3.1–**1.7.0** semua 403 (1.3.0.102 tetap terbaru); kunci watch config live SEMUA absen (scaling dinamis ON, strategi multi-server absen); kanal stabil byte-identik pin 2.11.5.2 | RUNTIME-OBSERVED (pasif) |
| V40-10 | X1 tetap RUNTIME-DECISIVE dengan ruang jawab terpersempit: dua mekanisme mungkin (racun cache per-family → dial berikutnya maju ke A berikutnya = primitif steering per-dial tanpa-relay; ATAU tiap dial baru mencoba ulang alamat yang menolak, membakar budget 0x51, lalu naik ke lapisan stage = kelas abort) — observabel klien untuk run pasca-ratifikasi tercatat (`cf_setup_connect`, `retrying connect, %d. time`, `Resolved address %d: %s`, `Connect failed`) | STATIC-OBSERVED (prediksi ter-jangkar) |

## 3. Peta ketercapaian production-beta (jawaban langsung mandat)

Dokumen: [docs/operations/production-beta-achievability-map.md](../docs/operations/production-beta-achievability-map.md).

- **Batasan wajib (dari docs, ter-verify C1–C10):** klien resmi tak dimodifikasi saja; **no proxy/no relay/no transit** (V25/V36 — kunci distributor CONFIG_INVALID, residual fleet sudah dibersihkan); **entropy jaringan tinggi + node unik** (V30 — tiap node pulau jaringan independen; fabric provider di luar scope; keanggotaan otomatis satu NetworkID, satu rekaman per host); host dedicated; tanpa delay seleksi artifisial; tanpa tamper lingkungan uji; disiplin AUD-36/44; otoritas controller tunggal; disiplin bukti (LAB ≠ REAL, CI hijau per SHA, NO-GO adalah luaran sah).
- **Target (§0.4):** tiga gerbang — BETA_READY (implementasi+lab+RC+cluster dev "sejauh kemampuan jaringan mengizinkan"), BETA_DEPLOYED (operator deploy manual VPSxxx), PRODUCTION_FINAL — plus operationalisasi G1–G6 di `internal/sessioneval/gate.go` (floor: ≥2 host fisik per arah, ≥1 MB per host, empat kombinasi, koordinator 02 payload-nol, nonpublishing resmi, RC bertanda tangan, runbook + penerimaan operator).
- **Graf keputusan P1–P9:** P1 [operator] ratifikasi AUD-44 (kunci segalanya) → P2 [bukti] X-series runtime (harness siap, lingkungan terbukti) → P4/P5 [operator] dua keputusan definisi-gerbang (nonpublishing G1; disposisi G3 bila X1 terbantahkan) → P6–P9 [operator] item G2 (U-14/U-15/ratifikasi U-16+V35-obs-01, U-01 vendor), drill G4 nyata, upacara RC (G5), kelengkapan runbook + penerimaan (G6).
- **Vonis jujur:** dengan klien ter-pin saat ini dan tabel gerbang saat ini, **BETA_READY terjangkau jika dan hanya jika keputusan operator tersebut diambil**; sisi agent tidak memblok (harness tervalidasi, evaluator ketat hijau, lingkungan mampu, pin reproduktif, fleet sehat). §0.7 per-sesi hanya menyisakan X1 sebagai kandidat mekanisme di koridor; bila X1 terbantahkan, keputusan gerbang G3 (tunggu aktifasi D5/vendor, ATAU disposisi formal dengan rasional ter-tanggal berdasarkan klausul V30 "no BETA gate may rely on multi-worker contribution") adalah milik operator — peta menyajikan pilihan itu, sesi ini TIDAK mengambilnya dan TIDAK menurunkan satu ambang pun.

## 4. Dampak register dan acceptance

- **Register R1–R5 / AUD-03 / AUD-43 / HTTP302: TETAP TERTUTUP** — closure emisi memperkuat penutupan (bukan membuka): kondisi pembuka tetap soal config live/versi baru, dan hari ini semuanya TIDAK terpenuhi (di-probe sampai 1.7.0).
- **D-series:** Tier 1 (D1–D4) tidak berubah; D5/D6 menambah prior statis (scope initial/scaled/reconnect level kode; scaling dinamis aktif di config live; kosakata strategi tetap absen); D7 tetap tertutup statis (macOS tanpa MPTCP, V39).
- **X-series:** X1 mendapat jangkar statis baru (budget 6 = kelas 0x51; ECONNREFUSED gagal-cepat; cache per-family berstatus; resolver limit-1) — tetap RUNTIME-DECISIVE; X2 (single-A mid-session refusal) kini berbagi titik keputusan yang sama di lapisan stage; X3 prior naik kelas (pin-first struktural) tetap wajib diuji runtime; harness dan lingkungan siap — eksekusi menunggu P1.
- **Acceptance: TIDAK BERUBAH.** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI. Tidak ada klaim PASS_LAB/PASS_REAL baru atas perilaku klien resmi.

## 5. Keputusan operator yang menunggu (diperbarui buktinya, urutan kepentingan)

1. **P1 — Ratifikasi kelas prosedur AUD-44** (jalur uji klien resmi nonpublishing / instrumen namespace-hosts untuk skenario mock; usulan V38 §3): pemecah kunci seluruh X-series dan jalur bukti G1/G3; harness siap (V39 25/25 + 7/7), lingkungan terbukti mampu (V40 T1–T4).
2. **P4 — Keputusan nonpublishing gerbang G1** (gerbat meminta mekanisme nonpublishing "resmi"; tidak ada di 1.2.0.84/1.3.0.102; jalur V22 "genuine test hasil dipakai normal" sah per §0.1) — keputusan definisi-gerbang dengan rasional ter-tanggal (CONTRACT §0), BUKAN pelonggaran senyap.
3. **P5/D3 — multi-A pada hostname registrasi sendiri** (setelah X3/X1 membuktikan semantik 1.3.0) + keputusan gerbang G3 bila X1 terbantahkan.
4. **P6 — item G2** (rerun live-lane U-14 terikat RC berikutnya; U-15 Host Tester; ratifikasi U-16 + V35-obs-01 — analisis V37 §11.4; U-01 engine terenkripsi vendor).
5. **P7/P8/P9 — drill resiliensi nyata G4; upacara penandatanganan RC v1.6.0-beta.3 (keypair #6 di VPS-0); penerimaan runbook+operator G6.**

## 6. Manifest perubahan repositori (main; pola preseden V36–V39)

- BARU: `docs/research/official-client-dialpath-x1-and-emission-closure.md` (register riset V40)
- BARU: `docs/operations/production-beta-achievability-map.md` (peta ketercapaian)
- BARU: `report/2026-12-25-v40-dialpath-emission-executed.md` (laporan ini)
- BARU: `report/REQUIREMENT_TRACEABILITY_V40.md` (register mandiri V40-01..15)
- BARU: `report/evidence/v40-dialpath-emission/` (README, SHA256SUMS, static-x1, emission-closure, passive-probes, environment-capability, emission-catalog.json, live-config-2026-12-25.json, lab-daemon-log.txt, lab-tools/v40_emission_catalog.py + v40_envtest.py)
- DIPERBARUI: `docs/context/CURRENT_STATE.md` (checkpoint V40 di atas), `docs/context/START_HERE.md` (entri 3m)
- Nol perubahan: kode produk, evaluator, CI, dokumen terkunci, konfigurasi host mana pun.

CI pada SHA push diverifikasi pasca-push (disiplin CONTRACT §0.5; hasil dicatat pada register V40 dan pesan commit).

## 7. Batas kejujuran

- Katalog wire adalah kelas LAB-WIRE dari klien probe INTERNAL — bukan bukti perilaku klien resmi dan bukan substitusi run AUD-44; jalur hello-terenkripsi biner acuan tidak dieksekusi klien resmi di sesi ini.
- Temuan statis terikat tiga biner ter-verifikasi-digest; pendalaman level instruksi hanya Linux 1.3.0.102 (macOS/win64 mengacu V39 F-2/F-3); batas metode (fungsi async/heuristik batas-fungsi, pelacakan pemanggil lapisan stage belum tuntas) dicatat pada berkas bukti.
- Resolver-limit-1 adalah fakta struktural Linux 1.3.0.102 — generalisasi lintas platform menunggu pemeriksaan silang.
- X1 tetap PREDIKSI ter-jangkar; kedua luaran masih mungkin; tidak ada klaim §0.7 per-sesi dibuat.
- Peta ketercapaian tidak mengubah gerbang/ambang apa pun; P4/P5 disajikan SEBAGAI keputusan operator, tidak diambil sesi ini.
