# 2026-12-25 — V45 — X-series runtime TEREKSEKUSI: X1 DIBANTAHKAN RUNTIME; koridor §0.7 terakhir tertutup bukti runtime resmi; jalur bukti G1 live ter-deliver

**Sesi:** V45 · **Mandat operator:** "lanjutkan sampai selesai. anda punya semua credential penting yg di perlukan untuk melakukan semua nya sampai benar-benar selesai dan memenuhi target project" (2026-12-25; addendum keputusan: [OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md)) · **Baseline awal:** `main` `3b28b2d` (V44 final; CI run #51682570406 SUCCESS diverifikasi segar sesi ini) · **P1 RATIFIKASI OPSI (a)** (addendum §1.1) membuka peluncuran klien resmi nonpublishing pertama pasca-disiplin 2026-12-19.

**Metode:** klien resmi ter-pin sha256 (1.3.0.102 `84645c4e…`, 1.2.0.84 `31f1124c…`) dari kanal resmi; instrumen namespace-hosts privat + result-host refused (preseden S-series 2026-12-19 + V38 §2); mock NetGauge v45 (konformasi 25/25) di 127.0.0.2/.3:8080; fleet live diverifikasi baca-saja pra-eksekusi (registry rev 410, 3/3 sehat, locator kanonik rev 7, lease segar s.d. 1 Jan, dua node enrolled acked). Bukti: [report/evidence/v45-xseries-runtime/](evidence/v45-xseries-runtime/).

## 1. Hasil X-series pada 1.3.0.102 (RUNTIME-OBSERVED, klien resmi, nonpublishing)

| Skenario | Hasil | Makna |
|---|---|---|
| **P** pilot | EXIT=0; DL 21,73 GB / UL 2,18 GB via mock; `persisted=false` di JSON klien sendiri; `server.ip=127.0.0.2` | Instrumen + paritas protokol mock: kaleng-kaki lengkap; resolver 1.3.0 MEMBACA /etc/hosts (multi-A instruksi berlaku) |
| **S1** multi-A urutan [A1,A2] | EXIT=0; seluruh 15 koneksi → A1; A2 hanya probe; `server.ip=127.0.0.2` | **B3/B4 re-terbukti pada 1.3.0**: pin-first ke A pertama, TIDAK rotasi |
| **S2** urutan dibalik | EXIT=0; seluruh koneksi → A2; `server.ip=127.0.0.3` | Kontrol urutan: membalik urutan membalik node ter-pin |
| **S3** A1 menolak pra-run (×3) | EXIT=0 3/3; koneksi pertama → A1 ditolak (RST), seluruh sesi berlangsung di A2; `server.ip=127.0.0.3` | **B5 re-terbukti pada 1.3.0**: failover waktu-KONEKSI saat SELEKSI tetap hidup di lapisan dial baru |
| **S4** A1 blackhole | EXIT=2 cepat (0,2 dtk) | Kelas abort blackhole (B6/S4) tidak berubah |
| **X1** gate A1 ditutup t+7 dtk (permanen) | **EXIT=2 `{"error":"Cannot open socket"}`**; NOL koneksi baru ke A2; DL 16,67 GB terlayani lalu sesi mati saat dial upload ditolak | **X1 DIBANTAHKAN: penolakan listener MID-SESI → abort, BUKAN failover** |
| **X1-rep2** (gate t+7; sesi selesai sebelum gate — UL burst t+4,7) | EXIT=0; 15 koneksi semuanya pra-gate | Varians waktu adaptif; bukti tambahan: koneksi TERBELIT tetap dilayani melalui listener tertutup (primitif non-disruptif) |
| **X1-rep3** (gate t+3 — selalu sebelum burst UL) | **EXIT=2 `Cannot open socket`**; nol koneksi A2 | Replikasi pembantahan pada jendela deterministik |
| **X1dl** throttle 40 MB/s (penolakan saat fase download) | **EXIT=2 `Cannot open socket`** | Pembantahan menutup varian fase-download |
| **X2** single-A, gate t+7 | **EXIT=2 `Cannot open socket`** | Kontrol single-A: kelas yang sama — retry ke server yang sama lalu abort (B7 re-terbukti) |

**Vonis X1 (pertanyaan tunggal penentu multi-A 1.3.0 sejak V43):** ECONNREFUSED
pada dial BARU di tengah sesi TIDAK menyalakan kursor alamat — kursor
hanya menyala pada dial SELEKSI (S3). Steering per-dial tanpa-relay
(**X1 koridor §0.7 terakhir**) **DIBANTAHKAN RUNTIME pada klien resmi
1.3.0.102** (dan kelas B7 1.2.0 tetap berdiri dari E3/E3b/E4). Konsekuensi:
distribusi C (payload satu sesi dari ≥2 node) **TECHNICAL NO-GO — kini
RUNTIME-CONFIRMED**, bukan lagi RUNTIME-PENDING. Failover waktu-koneksi
(S3/B5) tetap tersedia sebagai properti AVAILABILITAS pada hostname
registrasi (keputusan multi-A publik = operator, P5/D3; jalur
instrumented tidak memerlukan mutasi DNS publik).

## 2. Jalur live ter-deliver (G1 rows + revalidasi fleet)

- **live-r45-1** (1.3.0.102, genuine V22 lane): EXIT=0; 560,9 MB DL /
  179,3 MB UL pada endpoint terdaftar 75239 via DNS nyata; ping 65,3 ms;
  loss 0,65%; `persisted=false`; atribusi server-side (jendela
  metrics.jsonl VPS-1) — sesi `18DB5600-…` cocok dengan result_id klien
  (peristiwa payload 1.3.0 tanpa uuid di daemon — catatan jujur:
  bentuk hello JWT tidak mendaftarkan sesi; paritas daemon).
- **live-r45-2m120** (1.2.0.84, genuine): EXIT=0; 527,5 MB DL / 129,7 MB UL;
  ping 62,2 ms; loss 0,38%; `persisted=false`; **atribusi server-side
  UUID-LENGKAP**: sesi `D1886D3B-…` = result_id klien; dl_done 256 MB +
  ul_done 96 MB + 198 udp_loss pada jendela terbacakan; nol payload
  tak-teratribusi. Dua sesi pihak ketiga teramati di jendela (server
  publik hidup melayani trafik nyata; IP disanitasi ke /24).
- Temuan wire baru untuk register protokol: hello plaintext 1.3.0.102 =
  `HI <UUID> <JWT RS256 kid=ServerTokenDev-0>` (token autentikasi klien
  dari config API); 1.2.0.84 = `HI <UUID>` polos. Mock v45 menambah lengan
  JWT-shape (paritas `validJWTShape` daemon) — tanpa itu klien 1.3.0
  gagal di uji latency (temuan diagnostik pilot sesi ini).

## 3. Disiplin

Nol publikasi hasil (semua `persisted=false` dari JSON klien sendiri); nol
mutasi DNS/Cloudflare/registrasi/host publik; fleet hanya di-probe
baca-saja + jendela metrics baca-saja; biner klien terverifikasi sha256
pra-peluncuran; kredensial tak masuk bukti (IP pihak ketiga disanitasi);
acceptance TIDAK diturunkan; G3 tetap evaluator-bound (kombinasi 01/12/02/012
tidak tertutup — vonis formal mengikuti klausul V30, bukan manipulasi
evaluator). P1/P4/P6-U16/P7/P8 tercatat pada addendum bertanggal; U-15/U-01
tetap item eksternal jujur (§3 addendum).

## 4. Lanjutan sesi (pasca-laporan ini, sesuai mandat)

Upacara RC v1.6.0-beta.3 (P8; signer keypair #6 di VPS-0) → deploy fleet
→ G5; drill resiliensi G4 nyata (P7) pada ketiga node via kanal uaeg; rerun
U-14 live-lane pasca-RC (P6); evaluasi gerbang G1–G6 penuh oleh evaluator
ketat dengan bukti sesi ini; rekonsiliasi dokumen konteks; push, CI hijau,
closing commit.
