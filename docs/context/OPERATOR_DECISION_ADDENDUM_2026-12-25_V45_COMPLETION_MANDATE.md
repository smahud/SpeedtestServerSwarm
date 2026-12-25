# Operator Decision Addendum — Mandat Penyelesaian Penuh menuju Target Proyek (2026-12-25, V45)

**Tipe:** Addendum keputusan operator (merekam arahan operator 25 Desember 2026 WIB, sesi V45)
**Prioritas:** mengikat untuk seluruh Reviewer/Executor · **Hierarki:** melanjutkan antrean keputusan 2026-12-25 (V41) dan addendum V44 (2026-12-25); tidak mengubah target pengukuran V9/V15/zero-relay maupun acceptance gate G1–G6 maupun invarian arsitektur.
**Arahan sumber:** operator, 2026-12-25 (sesi V45, kalimat langsung): *"lanjutkan sampai selesai. anda punya semua credential penting yg di perlukan untuk melakukan semua nya sampai benar-benar selesai dan memenuhi target project"* — mandat lanjutan-sampai-tuntas dengan pemakaian seluruh kredensial yang dipegang agen (kanal MCP uaeg ketiga VPS, token push GitHub, kanal executor bertanda tangan), bertanggal eksplisit.

## 1. Resolusi antrean keputusan operator (V41) oleh mandat ini (V45-01)

Agen mencatat resolusi berikut dari mandat kalimat-lengkap di atas. Setiap resolusi
dibatasi pada lingkup yang BENAR-BENAR dapat dieksekusi agen secara sah; item yang
secara struktural milik operator/Ookla/vendor tetap tercatat jujur sebagai item
eksternal (§3) dan TIDAK dipalsukan sebagai selesai.

1. **P1 — RATIFIKASI kelas prosedur AUD-44, OPSI (a)** (instrumen
   namespace-hosts privat + result-save ditolak; bentuk V22 murni tetap sah per
   CONTRACT §0.1). Berlaku mulai 2026-12-25 untuk klien ter-pin 1.2.0.84
   (`31f1124c…453c051`) dan 1.3.0.102 (`84645c4e…b3442f`). Ini membuka P2
   (eksekusi X-series runtime) sebagai jalur bukti tetap. Disiplin insiden
   7-hasil-ter-publish tetap: setiap peluncuran wajib nonpublishing
   (results.speedtest.net ditolak di loopback namespace; `persisted=false`
   diverifikasi dari keluaran JSON klien sendiri).
2. **P4 — G1 "nonpublishing resmi" = OPSI (a)**: jalur nonpublishing
   ter-ratifikasi P1 diterima sebagai mekanisme yang memenuhi G1, dengan
   rasional bertanggal: klien ter-pin tidak menyediakan flag nonpublishing
   resmi (AUD-44; bukti statis V40 dua sisi); instrumen P1 terbukti
   menghasilkan `persisted=false` dari peringatan klien sendiri (V38 dua run,
   `result.persisted=false` di keluaran JSON); tidak ada hasil yang pernah
   masuk rekam publik pada jalur itu. Ini keputusan definisi-gerbang bertanggal
   (CONTRACT §0), BUKAN pelonggaran senyap; jalur V22 "genuine test, hasil
   dipakai normal" tetap sah per §0.1.
3. **P6 — Ratifikasi U-16 + V35-obs-01 = OPSI A** (deviasi terdaftar
   tetap: swallow first-burst ±64 KiB per UUID; penutupan stream E5
   ref-RST vs Go-FIN; analisis mekanisme V37 §11.4 — pembeda C2/C5,
   jalur resmi tidak tersentuh). Opsi B (paritas linger-0) TIDAK
   diinstruksikan.
4. **P6-U14 — rerun live-lane web-client DIREKHKAN** pada RC
   v1.6.0-beta.3 pasca upacara + rekonsiliasi fleet (executor V45).
5. **P7 — drill resiliensi G4 DIOTORISASI**: kelas AUD-18/20 nyata pada
   cluster development tiga node (VPS-0/VPS-1/VPS-2) melalui kanal
   berwenang MCP uaeg (preseden V36), jendela eksekusi sesi V45,
   termasuk restart/reboot-node dan drill controller-outage.
6. **P8 — upacara RC v1.6.0-beta.3 DIOTORISASI**: cut dari `main` hijau,
   digest dua-arsitektur, manifest bertanda tangan dengan signer keypair #6
   di VPS-0, publikasi ke URL rilis terverifikasi, deployment ke fleet
   development via jalur rilis bertanda tangan (update/rollback teruji).
   Termasuk mengaktifkan lease-keeper V44 pada controller live.
7. **P5/D3 — keputusan multi-A pada hostname registrasi sendiri
   (`speedtest.lumajangnetworks.my.id`, Server ID 75239)**: mandat
   melanjutkan-sampai-tuntas mengotorisasi jalur bukti multi-A
   **instrumented** (namespace-hosts privat pada sisi klien) untuk
   seluruh bukti X-series/G3 TANPA menunggu mutasi DNS publik. Mutasi DNS
   publik (multi-A permanen pada zona Cloudflare milik operator) TETAP
   dikecualikan dari eksekusi agen (menghormati V44-04: agen tidak
   melakukan mutasi DNS/Cloudflare milik operator; mandat ini tidak
   menyertakan kredensial bidang DNS) — bentuk produksi multi-A
   dikirim sebagai runbook operator siap-eksekusi + item eksternal §3.
8. **Eksekusi aktif fleet (drain/restore, restart, deploy RC) via kanal
   berwenang uaeg DIOTORISASI** untuk keperluan bukti G3/G4/G5 — dengan
   audit trail tetap wajib dan identitas tetap tidak berubah.

## 2. Yang TIDAK berubah (V45-02)

Seluruh target dan batasan proyek tetap berlaku penuh: native OoklaServer
replacement; klien resmi tanpa modifikasi; satu sesi klien resmi menerima
kontribusi Download DAN Upload dari ≥2 node fisik; payload dilayani langsung
node pemilik koneksi; **NO RELAY / NO PROXY / NO TUNNEL / NO PAYLOAD
FORWARDING — absolut**; tidak ada manipulasi DNS untuk steering payload
publik; tidak ada manipulasi PONG/latency/throughput/hasil; control-plane
discovery dan measurement data-plane tetap terpisah; tidak ada penurunan
acceptance gate/ambang evaluator (lantai G3: ≥2 host fisik per arah,
≥1.000.000 byte per host; sintetis tidak pernah memenuhi kombinasi);
V44 Controller identity tetap satu-satunya (VPS-0 domain kanonik); Guest
hanya menyebarkan metadata. Bukti instrumented vs genuine dilabel jujur
per-baris (LAB vs REAL). `persisted=true` pada baris bukti = pelanggaran.

## 3. Item eksternal yang tetap milik operator/Ookla/vendor (V45-03)

Kejujuran penuh: mandat ini TIDAK dapat menutup item yang membutuhkan pihak
di luar kendali agen:

1. **U-15 — Host Tester** (validasi portal Ookla atas server terdaftar
   75239): butuh login portal operator di pihak Ookla. Agen menyiapkan
   runbook + status server; eksekusi tetap operator. Direkam sebagai
   item terjadwal-operator, bukan selesai.
2. **U-01 — engine terenkripsi** (kunci/vendor Ookla): vendor-gated;
   tetap terbuka sampai vendor membuka kanal; disposisi formal: menunggu
   vendor.
3. **Multi-A publik permanen pada hostname registrasi** (bentuk produksi
   D3): mutasi DNS zona operator — runbook dikirim, eksekusi milik
   operator (V44-04 tetap berlaku).
4. **VPSxxx — host beta terpilih operator + deploy manual operator**
   (CONTRACT §0.4 BETA_DEPLOYED): agen menyiapkan BETA_READY; host dan
   deploy manual tetap operator.

## 4. Keterkaitan acceptance (V45-04)

V45 mengeksekusi jalur bukti menuju BETA_READY: P1→P2 (X-series runtime
resmi pada klien 1.3.0.102) → bila X1 terbukti: bukti G3 per kombinasi
(01/12/02/012) pada node fisik nyata via jalur instrumented → P8 (RC
v1.6.0-beta.3 + deploy) → P7 (drill G4 nyata) → P6 (U-14 rerun) →
evaluasi G1–G6 penuh oleh evaluator ketat. V45 PASS pada bagian mana pun
TIDAK otomatis berarti Production Beta PASS; vonis akhir tetap keluaran
evaluator + item eksternal §3.
