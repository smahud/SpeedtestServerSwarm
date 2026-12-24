# Official-Client 1.3.0 Dial-Cursor Research (V43)

**Status:** RESEARCH REGISTER (session V43, 2026-12-25; operator mandate
2026-12-25: "VPS0 sudah bisa di akses. lanjutkan … jangan berhenti
validasi dan verifikasi reverse engineering sampai menemukan metode yang
bisa di validasi dan di eksploitasi agar bisa melakukan distribusi
payload speedtest client via server VPS dari anggota swarm. lakukan
dengan seluruh kemampuan terbaik … dan pastikan semua target dan batasan
di docs benar-benar di taati"). Additive di bawah register
[V40](official-client-dialpath-x1-and-emission-closure.md) dan
[V39](official-client-crossplatform-and-dialpath-research.md); tidak
membuka ulang satu pun vonis tertutup (kondisi pembuka V40 tetap UNMET —
probe kanal 1.7.0 dari V40 masih berlaku; sesi ini tidak meluncurkan
klien).
**Pins (diverifikasi segar sesi ini):** CLI `1.3.0.102`
(`84645c4e…`, tarball `e0ab79b6…`), CLI `1.2.0.84` (`31f1124c…`,
tarball `5690596c…`) — keduanya dari kanal resmi install.speedtest.net,
sha256 == baris SHA256SUMS V40.
**Disiplin dipegang:** nol eksekusi biner klien terunduh (curl-download
+ sha256 + strings/objdump saja), nol peluncuran klien resmi (AUD-36/44
— ratifikasi P1 masih tertunda), nol mutasi host/DNS/Cloudflare/
registrasi/fleet/UAEG, tidak ada evaluator/ambang/dokumen-terkunci/RC
yang diubah.
**Bukti:** [report/evidence/v43-dialpath-cursor/](../../report/evidence/v43-dialpath-cursor/)
(static-x1-cursor-deepening + ekserp disassembly dial-setup).
**Bukti fleet (sesi yang sama):**
[report/evidence/v43-fleet-recovery/](../../report/evidence/v43-fleet-recovery/).

## 1. Kontribusi utama (di atas V40 §1)

V40 berhenti pada "async callback registration pattern … prevented full
caller-side tracing". Sesi ini menutup celah tersebut dan menurunkan
pertanyaan X1 menjadi SATU pivot tertutup:

1. **Pola registrasi terurai** (§evidence 1): slot 0x208e80 = string tag
   "HAPPY-EYEBALLS"; `0xe935f` = registrasi node 0x28-byte `{tag, next,
   obj}`; `0xe93a2` = konstruktor rekaman percobaan 0x138-byte ditag
   "TCP" (slot 0x208c00); tabel .data 0x208e00+ = deskriptor mesin-keadaan
   ("SETUP"/"PROTOCONNECT"/"PROTOCONNECTING"/"DO") yang slot 0x208e18 →
   dial-setup 0x107dfe dan slot 0x208e98 → async-wait 0x10655e — keduanya
   handler keadaan pada SATU mesin (alasan V40 tak menemukan `call`
   langsung).
2. **Semantik walk cache DNS per-famili penuh** (§evidence 2): daftar
   `ctx+0x138+8*family`, node ditag "DNS", entry `{key, flags&3, status,
   result}`; entri yang gagal dikembalikan seketika (tidak dicari
   pengganti); `result==NULL && status==0` → 0x51 pending. Mesin async
   hanya melanjutkan pada 0x51; status gagal → mesin keluar (0x1065d5).
3. **Kursor alamat dua-famili ditemukan dan diterjemahkan** (§evidence 3 —
   temuan sesi ini): dua objek kursor `{req, key, mode, ordinal@0x14}`
   pada `attempt-ctx+0x20/+0x38`; **`0x1064f8` = ambil-hasil-lalu-`incl`
   (ordinal bertambah = advance ke alamat resolusi BERIKUTNYA)**;
   peek `0x10652d`; get/ensure `0x10469d` berlog "get %uth result for
   %s:%u, family=%d, dns=%d"; jalur pemilihan berlog "check for next
   AAAA address: %s"; dipicu oleh counter percobaan inconclusive/gagal;
   kelengkapannya: "happy eyeballs going, %u inconclusive" / "happy
   eyeballs timeout expired, start next attempt" / "HAPPY_EYEBALLS
   timeout due, re-evaluate" / "connect attempt #%d successful" /
   kehabisan-waktu → status 0x1c "Connection timeout after %ld ms".
4. **Loop retry dial-setup tuntas** (§evidence 4): hanya 0x51 diuji ulang
   (anggaran 6, log "retrying connect, %d. time"); kegagalan non-pending
   kembali langsung ke pemanggil — **anggaran 6 adalah tunda-penyelesaian,
   bukan ulang-penolakan**.
5. **Wrapper koneksi 0x95c1e pada level instruksi** (§evidence 5): errno
   {0, EINPROGRESS} → lanjut-async; selain itu (termasuk ECONNREFUSED) →
   objek error "Connect failed" ditulis → gagal-cepat (memperkuat V40).
6. **DELTA LINTAS-VERSI (fakta baru)** (§evidence 6): seluruh label mesin
   dial di atas (plus "HAPPY-EYEBALLS", "inconclusive", dsb.) NOL
   kemunculan pada pin 1.2.0.84 — **lapisan koneksi ditulis ulang pada
   1.3.0**; bukti wire S3/B5 (failover saat seleksi pada 1.2.0) berasal
   dari lapisan lama dan tidak otomatis membawa ke 1.3.0; pada 1.3.0,
   dengan limit resolver = 1 (V40) + cache DNS penuh per-ordinal,
   **jalur kursor ini adalah SATU-SATUNYA mekanisme multi-record**.

## 2. Vonis jujur untuk X1/X2/X3 (pembaruan prior, bukan vonis runtime)

- Mekanisme advance ke alamat berikutnya TERBUKTI ADA secara statis di
  dalam satu orkestrasi dial, tersalurkan oleh kegagalan/inconclusive —
  prior X1 MENGUAT tetapi tetap RUNTIME-DECISIVE.
- **Pivot tunggal tersisa:** pemetaan errno→status pada poll transport
  konkret (di balik `jmp *0x18(%rax)`): ECONNREFUSED → kelas status-8
  "inconclusive" (menyalakan kursor → dial A-record berikutnya dalam sesi
  yang sama — X1 terkonfirmasi) vs kelas gagal-cepat lain (mesin keluar →
  disposisi lapisan stage — X1 terbantahkan pada jalur ini).
- X2 tetap menunggu disposisi lapisan stage; X3 kini punya alasan
  tambahan wajib diuji runtime (delta §1.6: lapisan koneksi diganti).
- Observables tambahan untuk P2 tercatat pada evidence §7 (11 label).

## 3. Dampak acceptance

TIDAK BERUBAH: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE
NOT_RUN → BETA_READY NO / VPSxxx LOCKED. Tidak ada klaim per-sesi §0.7;
X1 tetap pertanyaan TERBUKA dengan prior yang lebih kuat — bukan primitif
steering yang terbukti. Register tertutup tetap tertutup.

## 4. Non-klaim

- Temuan ini STATIC-OBSERVED pada pin Linux 1.3.0.102; bukan bukti
  perilaku runtime klien resmi dan bukan substitusi run AUD-44.
- Dispatch virtual ke implementasi socket konkret (tabel errno→status)
  belum dilacak — batas metode yang dicatat apa adanya.
- Sesi ini tidak mengubah satu pun konfigurasi/taraf/gerbang, tidak
  menyentuh DNS (item operator V43-dns-01 diserahkan lewat antrean
  keputusan), dan tidak membangun komponen spekulatif apa pun.
