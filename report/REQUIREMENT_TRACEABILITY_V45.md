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

## V45-08 — Upacara RC v1.6.0-beta.3 (P8) + deployment fleet ter-tanda tangan (bagian 2)

| Item | Hasil | Kelas |
|---|---|---|
| release-prep channel lengkap + tag pada SHA eksak + CI hijau (6a2c979, run #51694233024) | selesai | TEST-PASS |
| Kit dibangun+ditandatangani di VPS-0 (keypair #6; double-build; manifest Ed25519; digest amd64 c8a3df2e… / arm64 aec9d780…) | selesai + terverifikasi | RUNTIME-OBSERVED |
| Rilis GitHub + verifikasi URL hidup byte-identik (release 496770474) | terverifikasi | RUNTIME-OBSERVED |
| Deployment ketiga node via jalur update TER-TANDA TANGAN (manifest signature + sha256 + anti-rollback; backup pra-update; committed; hello:200; registry 3/3) | tereksekusi | RUNTIME-OBSERVED |
| Lease-keeper V44 hidup pada controller live (kode beta.3) | terpasang (jurnal tenang-while-healthy sesuai desain) | RUNTIME-OBSERVED |

## V45-09 — Drill resiliensi G4 nyata (P7)

| Item | Hasil | Kelas |
|---|---|---|
| Restart ×3 via jalur ter-tanda tangan + rejoin/heartbeat otomatis (registry 413; 3/3 sehat) | tereksekusi | RUNTIME-OBSERVED |
| Controller-outage 93 dtk: kedua node tetap melayani (hello 200 eksternal berkala); pemulihan penuh pasca-restart (registry 416; 3/3 sehat) | tereksekusi | RUNTIME-OBSERVED |
| Rollback nyata VPS-2 (beta.2 dipulihkan; melayani 200) + guard tamper fail-closed terverifikasi + pemulihan via penyelarasan state → upgrade ter-tanda tangan kembali beta.3 | tereksekusi + temuan jujur (rollback manual meninggalkan installed_version basi; pemulihan = penyelarasan, bukan self-healing) | RUNTIME-OBSERVED |

## V45-10 — U-14 rerun live-lane (P6): defect live ditemukan → diperbaiki → ditutup dengan bukti

| Item | Hasil | Kelas |
|---|---|---|
| Run-1 (fleet beta.3): seleksi/latency/download PASS (62 ms / 318,51 Mbps); upload GAGAL (UL=0.00; 4 POST engine tanpa data; 11 stream WS idle-close lines:0) | teramati | RUNTIME-OBSERVED |
| Akar kaus diisolasi (eksperimen mikro terkontrol): atribusi byte POST completion-only vs tangkapan produksi b=8192 pra-komplet (atribusi inkremental) | terverifikasi | SOURCE-VERIFIED |
| Perbaikan attrReader (inkremental) + regresi TestV45IncrementalUploadAttribution (kontrol-negatif GAGAL pra-fix) | terimplementasi | TEST-PASS |
| Upacara RC v1.6.0-beta.4 (SHA f1dcec3; CI run #51702262472 SUCCESS; kit bertanda tangan; release 496814200; verifikasi URL) + deployment fleet ter-tanda tangan | tereksekusi | RUNTIME-OBSERVED |
| Run-2 (fleet beta.4): sesi PENUH PASS — 66 ms / 293,56 Mbps / 83,43 Mbps; hasil terpublikasi 20064489911; bukti sisi-server: stream stats 301 baris hingga duration | tereksekusi | RUNTIME-OBSERVED |
| Item U-14 live-lane rerun (terikat RC+rekonsiliasi fleet, antrean V41) | TERTUTUP | — |

## V45-11 — Disiplin bagian 2

| Item | Status |
|---|---|
| Mutasi fleet hanya via kanal berwenang bertanda tangan + backup + audit | TERPEGANG |
| Nol mutasi DNS/Cloudflare/registrasi | TERPEGANG |
| Hasil klien terpublikasi hanya bentuk genuine §0.1 (run-2 U-14; run-1 gagal upload — tidak ada hasil menyesatkan yang terpublikasi) | TERPEGANG |
| Kredensial tidak masuk repo/bukti/log | TERPEGANG |
| Evaluator/ambang tidak diubah | TERPEGANG |
