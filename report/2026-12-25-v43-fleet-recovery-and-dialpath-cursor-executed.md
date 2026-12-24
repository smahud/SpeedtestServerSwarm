# 2026-12-25 — V43 — Pemulihan VPS-0 terverifikasi + akar kaus DNS kontrol-plane + pendalaman statis kursor dial 1.3.0.102

**Sesi:** V43 · **Mandat operator:** "VPS0 sudah bisa di akses. lanjutkan
dan cek ulang master prompt terlampir sebelum nya. jangan berhenti
validasi dan verifikasi reverse engineering sampai menemukan metode yang
bisa di validasi dan di eksploitasi agar bisa melakukan distribusi
payload speedtest client via server VPS dari anggota swarm. lakukan
dengan seluruh kemampuan terbaik anda dan pastikan semua target dan
batasan di docs benar-benar di taati."
**Baseline:** `main` `6268149` (V42 final; diverifikasi segar via fetch
PAT: FETCH_HEAD == HEAD, NOL commit pasca-V42; CI run #51652777134
SUCCESS pada `7be6234` tercatat pada commit penutup V42).
**Kelas sesi:** audit + dokumentasi + probe fleet baca-saja + statis RE
(pins resmi, nol eksekusi). Nol peluncuran klien resmi (AUD-44 belum
ter-ratifikasi — P1); nol mutasi host/DNS/Cloudflare/registrasi/fleet/
UAEG; nol perubahan evaluator/ambang/dokumen-terkunci/RC.

## 1. P0 — rekonsiliasi baseline

- `main` = `6268149` diverifikasi segar; dua commit pasca-V41 milik V42
  (`7be6234` sesi investigasi; `6268149` penutupan + bukti CI
  post-push). Peta status V42 berdiri tanpa perubahan.

## 2. OPERATOR-0 dieksekusi: verifikasi pemulihan VPS-0 (baca-saja)

- **Host VPS-0 PULIH** (boot 24 Des 16:26 WIB; controller aktif melayani
  discovery 200 lokal; biner == manifest; firewall host terbuka penuh).
- **Akar kaus split-brain kontrol-plane ditemukan dan terverifikasi dari
  tiga vantage:** IP publik VPS-0 berubah `36.90.174.87` →
  `125.163.142.97` (NAT ISP, dinamis); record `speedtest.yapsidarussalam.
  or.id` sudah mengikuti IP baru (kanal MCP/3902 hidup), tetapi record
  **`controller.lumajangnetworks.my.id` masih menunjuk IP lama yang mati**
  — hostname yang dipakai kedua node (`master_locator.json` +
  `STS_MASTER_API`). Node → IP lama: timeout semua port; node → IP BARU:
  **TCP 8080 OPEN + discovery HTTP 200 dari kedua jaringan (Lumajang dan
  Kudus, ~0,1 dtk)** → perbaikan = SATU record A.
- Node loop retry hidup sampai menit probe (challenge @ 03:20/03:15 WIB);
  registry controller `last_seen` node = 23 Des 10:03 WIB (jendela outage
  kontrol-plane dikoreksi dari data registry; estimasi "±22 Des" V42
  adalah estimasi, kini ada datum).
- **V43-dns-01 (item operator baru):** perbarui record A `controller`
  (zone Cloudflare lumajangnetworks.my.id) 36.90.174.87 → 125.163.142.97.
  Format jawaban tersedia pada evidence §E + antrean keputusan. Sesudah
  itu re-enroll otomatis (loop hidup; nol restart diperlukan). Caveat
  struktural IP dinamis dicatat (opsi operator a/b/c).
- Bukti: [evidence/v43-fleet-recovery/](evidence/v43-fleet-recovery/).

## 3. Reverse engineering dilanjutkan (dalam koridor pra-P1): pendalaman statis mesin dial 1.3.0.102

Melanjutkan tepat dari titik berhenti V40 ("caller-side tracing
terhalang pola registrasi async"):

1. Pola registrasi terurai: tag "HAPPY-EYEBALLS" (slot 0x208e80),
   node-registrasi 0xe935f `{tag,next,obj}`, rekaman percobaan 0x138-byte
   tag "TCP" (0xe93a2, slot 0x208c00), tabel deskriptor keadaan .data
   0x208e00+ ("SETUP/PROTOCONNECT/PROTOCONNECTING/DO") — dial-setup
   0x107dfe dan async-wait 0x10655e adalah handler keadaan pada mesin
   yang sama (mengapa tidak ada `call` langsung).
2. **Kursor alamat dua-famili ditemukan**: `attempt-ctx+0x20/+0x38`,
   `0x1064f8` ambil-hasil + **`incl` ordinal = advance ke A-record
   berikutnya**; peek `0x10652d`; get `0x10469d` berlog "get %uth result
   for %s:%u, family=%d, dns=%d"; log pemilihan **"check for next AAAA
   address: %s"**; dipicu counter inconclusive/gagal; kelengkapannya
   "happy eyeballs going, %u inconclusive" / "happy eyeballs timeout
   expired, start next attempt" / "HAPPY_EYEBALLS timeout due,
   re-evaluate" / "connect attempt #%d successful" / status 0x1c
   "Connection timeout after %ld ms".
3. Walk cache DNS per-famili penuh terbaca; loop retry dial-setup tuntas
   (hanya 0x51; "retrying connect, %d. time"); wrapper koneksi 0x95c1e
   diperkuat pada level instruksi (ECONNREFUSED → objek "Connect failed"
   → gagal-cepat).
4. **Delta lintas-versi (fakta baru): seluruh mesin ini TIDAK ADA pada
   1.2.0.84** — lapisan koneksi ditulis ulang pada 1.3.0; bukti wire
   S3/B5 (failover seleksi pada 1.2.0) tidak otomatis membawa; pada
   1.3.0 (resolver limit=1 + cache penuh per-ordinal) **jalur kursor
   adalah satu-satunya mekanisme multi-record** → X1 menjadi penentu
   tunggal perilaku multi-A pada 1.3.0.
5. **Vonis statis jujur:** X1 tetap RUNTIME-DECISIVE dengan prior MENGUAT;
   pertanyaan menyusut menjadi SATU pivot: pemetaan errno→status pada
   poll transport konkret (di balik `jmp *0x18(%rax)`) — apakah
   ECONNREFUSED masuk kelas status-8 "inconclusive" (→ kursor menyala →
   dial ke A-record berikutnya dalam sesi yang sama) atau kelas
   gagal-cepat (→ keluar mesin → disposisi lapisan stage). Observables
   baru untuk P2: 11 label log tercatat pada evidence §7.
- Bukti: [evidence/v43-dialpath-cursor/](evidence/v43-dialpath-cursor/)
  (termasuk ekserp disassembly dial-setup + digest listing penuh);
  register riset: [docs/research/official-client-1.3.0-dial-cursor-research.md](../docs/research/official-client-1.3.0-dial-cursor-research.md).

## 4. Keputusan yang tetap menunggu operator (antrean P1–P9 tidak berubah)

- **P1 (ratifikasi AUD-44) tetap KUNCI SEGALANYA** — run X1/X2/X3 (P2)
  memakai harness yang sudah tervalidasi 4 lingkungan; sesi ini menambah
  11 observables + pivot tunggal yang membuat run X1 jauh lebih presisi
  (kondisi menang/kalah eksplisit sebelum eksekusi).
- **BARU V43-dns-01** (prasyarat praktis lane bukti G-gate + drill P7 +
  upacara RC signer #6): perbarui record A controller → 125.163.142.97.
  Tindakan DNS = murni operator (addendum 2026-12-19 §4.3) — agent tidak
  menyentuhnya.
- P4/P5/P6/P7/P8/P9 tidak berubah (lihat antrean 2026-12-25).

## 5. Batas kejujuran

- Temuan statis = STATIC-OBSERVED; bukan bukti runtime klien resmi; tidak
  ada register tertutup yang dibuka (kondisi pembuka V40 UNMET).
- Temuan fleet = RUNTIME-OBSERVED read-only; kausal "mengapa IP berubah"
  tidak diklaim.
- Sesi ini tidak mengambil satu pun keputusan operator (CONTRACT §0);
  tidak ada ambang diturunkan; tidak ada gerbang diubah; tidak ada RC.
- Matriks uji lokal tidak diulang sesi ini (nol perubahan kode sumber —
  sesi murni dokumentasi + bukti; CI akan berjalan pada commit ini
  sebagai verifikasi penerus).

## 6. Dampak acceptance

**TIDAK BERUBAH:** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL,
ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, **BETA_READY = NO, VPSxxx
LOCKED.** Yang berubah hanya PETA JALAN: OPERATOR-0 selesai-tahap-host;
sisa = satu record DNS sebelum seluruh lane bukti hidup kembali.

Bukti: [evidence/v43-fleet-recovery/](evidence/v43-fleet-recovery/) ·
[evidence/v43-dialpath-cursor/](evidence/v43-dialpath-cursor/).
Register mandiri: [REQUIREMENT_TRACEABILITY_V43.md](REQUIREMENT_TRACEABILITY_V43.md).

## 7. Bukti CI pasca-push

Run **#51662690298** (`ci`) pada SHA final sesi `2a01c0c` = **SUCCESS**
(diverifikasi via API GitHub oleh sesi ini) — pohon kode tidak berubah
(komit sesi murni dokumentasi/bukti; `git status` bersih sebelum komit;
pohon sumber identik dengan baseline V42 yang hijau).
