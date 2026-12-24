# REQUIREMENT_TRACEABILITY — V43 (2026-12-25)

**Sesi:** V43 — verifikasi pemulihan VPS-0 + akar kaus DNS kontrol-plane
+ pendalaman statis kursor dial 1.3.0.102 (lanjutan langsung V40 §1).
**Baseline:** `main` `6268149` (V42 final; diverifikasi segar; CI run
#51652777134 SUCCESS pada `7be6234` per commit penutup V42; nol commit
pasca-V42).
**Disiplin:** nol peluncuran klien resmi (AUD-36/44 — P1 belum
ter-ratifikasi), nol eksekusi biner klien terunduh (hanya
download+sha256+strings/objdump), nol mutasi host/DNS/Cloudflare/
registrasi/fleet/UAEG, nol perubahan evaluator/ambang/dokumen-terkunci/RC.

| ID | Item | Kelas | Hasil |
|---|---|---|---|
| V43-1 | Baseline `main` = `6268149` diverifikasi segar (fetch kanal resmi; FETCH_HEAD == HEAD; nol commit baru) | RUNTIME-OBSERVED | PASS (P0 tuntas) |
| V43-2 | OPERATOR-0 diverifikasi: host VPS-0 PULIH (boot 24 Des 16:26 WIB; controller aktif; discovery 200 lokal; biner == manifest v1.6.0-beta.2; firewall host terbuka) | RUNTIME-OBSERVED (read-only) | PASS (tahap host selesai) |
| V43-3 | **AKAR KAUS split-brain kontrol-plane TERVERIFIKASI 3-vantage:** IP publik berubah 36.90.174.87 → 125.163.142.97 (NAT ISP dinamis); record `controller.lumajangnetworks.my.id` masih ke IP lama (mati); node→IP-lama timeout semua port; node→IP-BARU: TCP 8080 OPEN + discovery 200 dari kedua jaringan (~0,1 dtk) → perbaikan = SATU record A | RUNTIME-OBSERVED (read-only) | TEMUAN — item operator BARU **V43-dns-01** (format jawaban siap-isikan) |
| V43-4 | Loop retry node terverifikasi HIDUP saat probe (challenge @ 03:20:43 / 03:15:13 WIB; seq 35873/51178 pada state dir aktif) → re-enroll otomatis pasca-perbaikan DNS, nol restart | RUNTIME-OBSERVED (read-only) | PASS (desain konforman) |
| V43-5 | Datum jendela outage dari registry: `last_seen` node 23 Des 10:03 WIB → jendela sebenarnya 23 Des 10:03 → 24 Des 16:26 (koreksi estimasi V42, tanpa mengubah klaim) | RUNTIME-OBSERVED (read-only) | DICATAT |
| V43-6 | Caveat struktural IP dinamis VPS-0 + tiga opsi operator (perbaikan satu-kali / otomasi DDNS operator-owned / IP statis-relokasi) | OPERATIONS-NOTE | DICATAT (keputusan milik operator) |
| V43-7 | Pins resmi diverifikasi segar (1.3.0.102 `84645c4e…`, 1.2.0.84 `31f1124c…`; tarball == SHA256SUMS V40) — nol eksekusi biner | RUNTIME-OBSERVED (download+sha256) | PASS |
| V43-8 | **Pendalaman statis mesin dial 1.3.0.102** (lanjutan V40 §1): pola registrasi terurai (tag HAPPY-EYEBALLS/TCP; tabel keadaan SETUP/PROTOCONNECT/…; dial-setup & async-wait = handler satu mesin); walk cache DNS per-famili penuh; loop retry tuntas (0x51-saja, anggaran 6 = tunda-penyelesaian); wrapper koneksi 0x95c1e gagal-cepat diperkuat | STATIC-OBSERVED | DELIVERED (evidence v43-dialpath-cursor) |
| V43-9 | **Kursor alamat dua-famili ditemukan**: `0x1064f8` ambil + `incl` ordinal (advance ke A-record berikutnya), peek `0x10652d`, get `0x10469d` ("get %uth result … dns=%d"), jalur dipicu counter inconclusive/gagal, log "check for next AAAA address: %s" dst. | STATIC-OBSERVED | DELIVERED — **prior X1 MENGUAT** (tetap RUNTIME-DECISIVE) |
| V43-10 | **Delta lintas-versi:** seluruh mesin dial di atas NOL kemunculan pada 1.2.0.84 → lapisan koneksi ditulis ulang pada 1.3.0; S3/B5 (bukti wire 1.2.0) tidak otomatis membawa; pada 1.3.0 jalur kursor = satu-satunya mekanisme multi-record | STATIC-OBSERVED | DELIVERED (X3 kini punya alasan wajib uji runtime tambahan) |
| V43-11 | Vonis statis jujur: X1 menyusut ke SATU pivot (pemetaan errno→status pada poll transport konkret di balik `jmp *0x18(%rax)` — ECONNREFUSED → kelas-8 "inconclusive" [kursor menyala] vs gagal-cepat [mesin keluar]); 11 observables baru dicatat untuk P2 | STATIC-OBSERVED | DELIVERED (ruang jawaban dipersempit; tidak ada klaim PASS) |
| V43-12 | Konteks diperbarui: START_HERE 3p + checkpoint CURRENT_STATE V43 + catatan V43 pada antrean keputusan operator (V43-dns-01) | AUDIT-DOK (aditif) | EXECUTED |

## Dampak acceptance

**TIDAK BERUBAH.** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL,
ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, **BETA_READY = NO, VPSxxx
LOCKED.** Register tertutup tetap tertutup (kondisi pembuka UNMET — sesi
ini tidak meluncurkan klien). Nol ambang diturunkan; nol gerbang
diubah; nol RC.

## Batas kejujuran

- Temuan statis = prediksi/prior (STATIC-OBSERVED), bukan bukti perilaku
  runtime klien resmi; tidak mensubstitusi run AUD-44.
- Temuan fleet = baca-saja; kausal "mengapa IP berubah" tidak diklaim.
- Dispatch virtual ke implementasi socket konkret (tabel errno→status)
  belum dilacak — batas metode; itu persis pivot V43-11.
- Sesi ini tidak mengambil satu pun keputusan operator (CONTRACT §0);
  matriks uji lokal tidak diulang (nol perubahan kode sumber — sesi
  murni dokumentasi + bukti; CI pada commit ini = verifikasi penerus).

Bukti: [evidence/v43-fleet-recovery/](evidence/v43-fleet-recovery/)
(fleet-recovery-verification) · [evidence/v43-dialpath-cursor/](evidence/v43-dialpath-cursor/)
(static-x1-cursor-deepening + ekserp disassembly).
Laporan utama: [2026-12-25-v43-fleet-recovery-and-dialpath-cursor-executed.md](2026-12-25-v43-fleet-recovery-and-dialpath-cursor-executed.md).
Register riset: [docs/research/official-client-1.3.0-dial-cursor-research.md](../docs/research/official-client-1.3.0-dial-cursor-research.md).

## Bukti CI pasca-push (commit penutup)

Run **#51662690298** (`ci`) pada SHA final sesi ini `2a01c0c` =
**completed / SUCCESS** (diverifikasi via API GitHub 2026-12-25, sesi ini).
Verifikasi penerus untuk SHA final V43 terekam — kelas celah V40-16
("CI final SHA tidak tercatat") tidak terulang.
