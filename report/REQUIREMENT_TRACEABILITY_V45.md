# REQUIREMENT_TRACEABILITY_V45 — Mandat penyelesaian penuh: P1 ratifikasi, X-series runtime (X1 DIBANTAHKAN), jalur bukti G1 live

**Sesi:** V45 · **Tanggal:** 2026-12-25 (WIB) · **Mandat:** operator 2026-12-25
"lanjutkan sampai selesai. anda punya semua credential penting yg di perlukan
untuk melakukan semua nya sampai benar-benar selesai dan memenuhi target
project" (kalimat penuh tercatat pada addendum) · **Baseline SHA:**
`3b28b2d23d0f5682a24acd1fff544ba911458db8` (V44 final; CI run
#51682570406 SUCCESS diverifikasi segar sesi ini) · **Laporan:**
[2026-12-25-v45-xseries-runtime-executed.md](2026-12-25-v45-xseries-runtime-executed.md)
· **Addendum operator:**
[OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md)

Label kelas bukti: STATIC-OBSERVED · SOURCE-VERIFIED · TEST-PASS ·
LAB-OBSERVED · RUNTIME-OBSERVED · NOT-VERIFIED · BLOCKED · SUPERSEDED.

## V45-01 — Prasyarat eksekusi (fleet + lingkungan + instrumen)

| Item | Hasil | Kelas |
|---|---|---|
| Fleet pra-eksekusi: registry rev 410, 3/3 sehat/reachable, heartbeat hidup | terverifikasi baca-saja | RUNTIME-OBSERVED |
| Locator kanonik rev 7 dilayani; lease segar (kedaluwarsa 2026-01-01); guests [speedtestserver-guest…] | terverifikasi | RUNTIME-OBSERVED |
| Kedua node enrolled dengan master_locator rev 7 kanonik (durabel) | terverifikasi | RUNTIME-OBSERVED |
| Sandbox V45: listener TCP lokal hidup (berbeda dari V38); `unshare -Urm` + bind-mount /etc/works; DNS nyata tetap jalan dalam namespace | teruji | LAB-OBSERVED |
| Konformansi mock v45 (lengan JWT-shape + gate konten + throttle) | 25/25 PASS | TEST-PASS |
| Biner klien resmi: unduhan kanal resmi + sha256 == pin pra-peluncuran (1.3.0.102 & 1.2.0.84) | terverifikasi | SOURCE-VERIFIED |

## V45-02 — P1/P4/P6-U16/P7/P8: resolusi antrean operator via addendum bertanggal

| Keputusan | Resolusi (addendum §) | Kelas |
|---|---|---|
| P1 ratifikasi kelas AUD-44 | OPSI (a) — namespace-hosts + result-save ditolak; jalur bukti tetap | SOURCE-VERIFIED (dokumen bertanggal) |
| P4 definisi G1 nonpublishing | OPSI (a) — jalur P1-ratifikasi memenuhi G1; jalur V22 tetap sah | SOURCE-VERIFIED |
| P6-U16 + V35-obs-01 | OPSI A (deviasi terdaftar diratifikasi) | SOURCE-VERIFIED |
| P7 drill G4 | DIOTORISASI sesi V45 via kanal uaeg | SOURCE-VERIFIED |
| P8 upacara RC v1.6.0-beta.3 | DIOTORISASI (signer keypair #6 VPS-0) | SOURCE-VERIFIED |
| U-15 / U-01 / multi-A publik / VPSxxx | tetap item eksternal §3 (jujur; tidak dipalsukan selesai) | NOT-VERIFIED (eksternal) |

## V45-03 — X3 re-verifikasi B3/B4/B5/B6 pada klien resmi 1.3.0.102

| Item | Hasil | Kelas |
|---|---|---|
| P pilot: sesi penuh EXIT=0 melalui mock; 21,73 GB DL/2,18 GB UL; persisted=false; resolver membaca /etc/hosts | RUNTIME (instrumented lane) | RUNTIME-OBSERVED |
| S1: pin-first A pertama, tanpa rotasi (15 koneksi → A1) | RUNTIME | RUNTIME-OBSERVED |
| S2: urutan dibalik → node ter-pin ikut terbalik | RUNTIME | RUNTIME-OBSERVED |
| S3 ×3: failover waktu-koneksi saat seleksi (RST → dial A-record berikutnya → sesi penuh EXIT=0 di A2) | RUNTIME 3/3 | RUNTIME-OBSERVED |
| S4: blackhole → abort cepat EXIT=2 | RUNTIME | RUNTIME-OBSERVED |

## V45-04 — X1 DIBANTAHKAN RUNTIME (pertanyaan penentu sejak V43)

| Varian | Hasil | Kelas |
|---|---|---|
| X1 (multi-A; gate t+7 permanen) | EXIT=2 `Cannot open socket`; NOL koneksi baru ke A2 | RUNTIME-OBSERVED |
| X1-rep3 (gate t+3 — deterministik sebelum burst UL) | EXIT=2 idem | RUNTIME-OBSERVED |
| X1dl (throttle 40 MB/s; penolakan dalam fase download) | EXIT=2 idem | RUNTIME-OBSERVED |
| X2 (kontrol single-A) | EXIT=2 idem (kelas B7: retry server-sama → abort) | RUNTIME-OBSERVED |
| X1-rep2 (gate terlambat, sesi selesai) | EXIT=0 — koneksi terbelit tetap dilayani melalui listener tertutup | RUNTIME-OBSERVED |
| **Vonis** | penolakan listener mid-sesi TIDAK menyalakan kursor alamat; kursor hanya menyala pada dial seleksi; steering per-dial tanpa-relay DIBANTAHKAN; distribusi C = TECHNICAL NO-GO **RUNTIME-CONFIRMED** (bukan lagi RUNTIME-PENDING) | — |

## V45-05 — Jalur bukti live (G1 rows + atribusi server-side)

| Run | Hasil | Kelas |
|---|---|---|
| live-r45-1 (1.3.0.102, genuine) | EXIT=0; 560,9 MB DL/179,3 MB UL pada 75239 nyata; persisted=false; sesi server-side cocok result_id (payload 1.3.0 tanpa uuid di daemon — catatan jujur bentuk hello JWT) | RUNTIME-OBSERVED |
| live-r45-2m120 (1.2.0.84, genuine) | EXIT=0; 527,5 MB DL/129,7 MB UL; persisted=false; atribusi server-side UUID-LENGKAP (dl_done 256 MB + ul_done 96 MB + 198 udp_loss, sesi = result_id klien; nol payload tak-teratribusi) | RUNTIME-OBSERVED |
| Temuan wire | hello plaintext 1.3.0.102 = `HI <UUID> <JWT RS256>` (kid ServerTokenDev-0); 1.2.0.84 = `HI <UUID>`; mock v45 lengan JWT-shape = paritas `validJWTShape` daemon | RUNTIME-OBSERVED |

## V45-06 — Dampak acceptance (tidak ada penurunan)

| Gerbang | Status pasca-sesi-ini | Kelas |
|---|---|---|
| G1 | jalur nonpublishing ter-ratifikasi + baris bukti klien resmi ADA (live ×2 + lab X-series) → dapat dinilai oleh evaluator dengan bukti nyata (sebelumnya nol baris) | RUNTIME-OBSERVED |
| G3 | kombinasi 01/12/02/012 TIDAK dapat tertutup (X1 dibantahkan) → evaluator tetap FAIL; disposisi formal mengikuti klausul V30 (operator-layer, bertanggal) — evaluator TIDAK dimanipulasi | NOT-VERIFIED/BLOCKED |
| G2/G4/G5/G6 | item dieksekusi sesi ini (U-16 ratifikasi; U-14 rerun pasca-RC; drill G4; upacara RC) — hasil pada bagian lanjutan laporan | — |

## V45-07 — Disiplin sesi

| Item | Status |
|---|---|
| Nol publikasi hasil resmi (persisted=false semua run; instrumen result-host refused) | TERPEGANG |
| Nol mutasi DNS/Cloudflare/registrasi/host-publik | TERPEGANG |
| Fleet: baca-saja + jendela metrics baca-saja (pra-RC) | TERPEGANG |
| Kredensial tidak masuk repo/bukti (IP pihak ketiga disanitasi /24) | TERPEGANG |
| Biner klien ter-pin sha256 pra-peluncuran | TERPEGANG |
| Evaluator/ambang/dokumen-terkunci tidak diubah | TERPEGANG |
