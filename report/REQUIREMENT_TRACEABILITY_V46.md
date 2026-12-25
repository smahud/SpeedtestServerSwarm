# REQUIREMENT_TRACEABILITY_V46 — X-series jalur nyata tuntas (timeout & delay-race DIBANTAHKAN fleet; failover seleksi kelas-timeout TERBUKTI); updater V46 §10.1; RC v1.6.0-beta.5 + deployment

**Sesi:** V46 · **Tanggal:** 2026-12-25 (WIB) · **Mandat:** master prompt
V46 (prioritas CRITICAL; mode audit → reverse engineering → validasi
hipotesis → implementasi → deployment → evaluasi) · **Baseline SHA:**
`00f32ae39d564e8fd92ef56af370ace4804d03bc` (V45 final; CI run
#51705882681 SUCCESS diverifikasi segar sesi ini; FETCH_HEAD == HEAD) ·
**Laporan:**
[2026-12-25-v46-xseries-realfleet-and-updater-executed.md](2026-12-25-v46-xseries-realfleet-and-updater-executed.md)
· **Bukti:**
[evidence/v46-xseries-runtime/](evidence/v46-xseries-runtime/) +
[evidence/v46-rc-beta5/](evidence/v46-rc-beta5/)

Label kelas bukti: STATIC-OBSERVED · SOURCE-VERIFIED · TEST-PASS ·
LAB-OBSERVED · RUNTIME-OBSERVED · NOT-VERIFIED · BLOCKED · SUPERSEDED.

## V46-01 — Prasyarat eksekusi (fleet + lingkungan + instrumen)

| Item | Hasil | Kelas |
|---|---|---|
| Baseline `main` `00f32ae` == origin/main; nol commit pasca-V45 | terverifikasi | SOURCE-VERIFIED |
| CI pada SHA baseline (#51705882681) SUCCESS | diverifikasi segar | RUNTIME-OBSERVED |
| Fleet pra-eksekusi: registry rev 421, 3/3 sehat `1.6.0-beta.4`, heartbeat segar | terverifikasi baca-saja | RUNTIME-OBSERVED |
| Klien resmi ter-pin: 1.3.0.102 sha256 `84645c4e…` == pin (verifikasi pra-peluncuran setiap run) | terverifikasi | SOURCE-VERIFIED |
| Alamat TEST-NET (203.0.113.1, 198.51.100.1, 192.0.2.1, 240.0.0.1) blackhole SYN dari vantage sandbox (kontrol loopback menolak) | terukur (6 dtk timeout; nol ICMP-unreachable cepat) | LAB-OBSERVED |
| Jangkar statis X4: string "happy eyeballs timeout expired, start next attempt" @0x1ac0f6 dirujuk 0x1068c2 di handler yang langsung memanggil advance kursor 0x1064f8 pada kedua objek kursor (+0x20/+0x38) | terverifikasi disassembly | STATIC-OBSERVED |
| Paritas lintas-platform: biner Windows 1.3.0.102 memuat mesin dial/eyeballs yang sama ("check for next A/AAAA address", "retrying connect", "Shuffling") | terverifikasi strings | STATIC-OBSERVED |

## V46-02 — X4a: kelas timeout PADA SELEKSI (mock lane)

| Item | Hasil | Kelas |
|---|---|---|
| X4a [TEST-NET, mock]: EXIT=0; seluruh sesi di record ke-2; DL 17,568 GB / UL 1,152 GB; `persisted=false`; `server.ip=127.0.0.2` | failover seleksi kelas-timeout TERBUKTI (temuan baru 1.3.0 — kelas B6 tidak berlaku pada seleksi) | RUNTIME-OBSERVED |
| X4a-ctrl [mock, TEST-NET]: EXIT=0; pin-first; record kedua nol payload | kontrol urutan PASS | RUNTIME-OBSERVED |
| X4a-2 [TEST-NET, TEST-NET2]: EXIT=2 pada 6,3 dtk | kontrol abort dua-record PASS | RUNTIME-OBSERVED |

## V46-03 — X4b: kelas timeout mid-sesi (fleet lane, kanal uaeg berwenang + audit)

| Item | Hasil | Kelas |
|---|---|---|
| v6 cold-gate (admission VPS-1:8080 ditutup pra-peluncuran): EXIT=0; `server_ip=VPS-2`; VPS-1 nol payload jendela 04:19; VPS-2 edge DL 1,248 GB + UL 384 MB | **failover seleksi kelas-timeout TERBUKTI di fleet fisik** | RUNTIME-OBSERVED |
| v8 gate t+5,65 (drop SYN + drain kontinu pool half-open): EXIT=2 `{"error":"Cannot open socket"}`; DL 352 MB pada koneksi established lalu abort; VPS-2: 31 koneksi edge, nol payload | **mid-sesi kelas-timeout → ABORT (keluaran kelas X1) — DIBANTAHKAN** | RUNTIME-OBSERVED |
| Instrumen v7 (aturan bare-ACK): mati-pengaruh — juga mencocokkan PSH+ACK payload established (sesi digantung) → DIPENSIUNKAN; tercatat jujur sebagai defek instrumen | temuan instrumen | LAB-OBSERVED |
| Iterasi v2-v5: gate inline rusak (rc=0 dari echo trailing menutup kegagalan) + pool edge mengalahkan drop --syn murni | temuan instrumen + lingkungan | LAB-OBSERVED |

## V46-04 — X5: delay-race per-koneksi (fleet lane, netem)

| Item | Hasil | Kelas |
|---|---|---|
| d250: EXIT=0; seluruh payload VPS-1 (jendela 04:27) | nol pembelahan | RUNTIME-OBSERVED |
| d600: EXIT=0; seluruh payload VPS-1 (04:28) | nol pembelahan | RUNTIME-OBSERVED |
| d1200: EXIT=0; seluruh payload VPS-1 (04:29; kontaminasi cron loopback 200 GB/96 GB dipisahkan kelas-peer) | nol pembelahan | RUNTIME-OBSERVED |
| d2000: EXIT=0; seluruh payload VPS-1 (04:31-32) | nol pembelahan | RUNTIME-OBSERVED |
| Kesimpulan: mesin engine tidak melakukan race per-koneksi; sesi mem-pin seluruh koneksi pengukuran pada record terpilih; delay hanya menurunkan throughput | **delay-race DIBANTAHKAN (4/4)** | RUNTIME-OBSERVED |

## V46-05 — Vonis koridor §0.7 gabungan V45+V46

Ketiga keluarga steering admission sisi-node tertutup runtime:
refusal mid-sesi → abort (X1, V45); timeout mid-sesi → abort (X4b-v8);
delay-race per-koneksi tidak ada (X5 ×4). Failover seleksi (refusal S3 +
timeout X4a/v6) = sifat availabilitas yang mem-pin satu sesi ke satu
host. **Distribusi C = TECHNICAL NO-GO — REAL-FLEET CONFIRMED** (vonis
terikat klien ter-pin 1.2.0.84/1.3.0.102; D5/D6 watch aktif). Tidak ada
fitur spekulatif dibangun; tidak ada gerbang/ambang diubah (peta jalan
V42 §3.3 ditaati). Kelas: RUNTIME-OBSERVED (kelompok).

## V46-06 — Temuan lingkungan struktural (register operasional)

| Temuan | Bukti | Kelas |
|---|---|---|
| Kedua provider memasang L4 edge dengan pool backend half-open pra-buka pada 8080 (mengalahkan drop --syn; instrumen benar = drop + `ss -K state syn-recv`) | backend upload VPS-2 terbangun 11-15 dtk dalam jendela drop; koneksi segar tunggal TERBLOKIR (dua kali per node) | RUNTIME-OBSERVED |
| VPS-2 menjalankan nPerfServer provider (NAT :80/:443 → 8081/8443; beban kerja tidak terkait pada host swarm — keprihatinan C5) | proses + tabel NAT | RUNTIME-OBSERVED |
| Cron operator speedtest loopback tiap 5 menit di VPS-2 (burst 200 GB/96 GB teramati; ip=127.0.0.1) — kontaminasi atribusi kelas-peer wajib | crontab + jendela metrics | RUNTIME-OBSERVED |
| VPS-2 daemon TANPA SPEEDTESTSERVER_METRICS (drift; DIPERBAIKI sesi ini via kanal berwenang + restart + rejoin, registry 421→422, audit) | env + journal + registry | RUNTIME-OBSERVED |
| VPS-2 `.env` masih memuat domain master V44-superseded (tanpa efek saat locator segar; drift tercatat) | env (nilai disanitasi) | RUNTIME-OBSERVED |
| Daemon di belakang kedua edge hanya melihat IP proxy — atribusi per-klien mustahil di 8080 (jendela + kelas-peer satu-satunya) | metrics (ip=edge-proxy saja) | RUNTIME-OBSERVED |

## V46-07 — Perbaikan produk: updater V46 §10.1 (commit `c5f5837`)

| Item | Hasil | Kelas |
|---|---|---|
| Sidecar LKG (`.ver`/`.sha256`) pada setiap simpan LKG; commit atomik + sidecar digest state-commit (`installed_version.sha256`) | implementasi | TEST-PASS |
| Deteksi swap manual (biner == LKG digest; ≠ digest state-commit; guard anti-false-positive re-release re-tag) → penyelarasan atomik → re-konvergensi kanal ter-tanda tangan pada run yang sama | lab U12 | TEST-PASS |
| Subcommand `--rollback` kelas pertama (validasi digest LKG; gagal-tutup ternoda/sidecar hilang; probe + commit atomik) | lab U13 | TEST-PASS |
| LKG ternoda → ditolak; biner tak cocok apapun terpercaya → ditolak (guard tamper utuh + carve-out re-release) | lab U14/U14b | TEST-PASS |
| Lab penuh installer+updater: ALL PASS (227; termasuk U12/U13/U14 baru) | hijau | TEST-PASS |
| go test penuh + vet + gofmt (scope gate cmd+internal) hijau | hijau | TEST-PASS |

## V46-08 — Upacara RC v1.6.0-beta.5 + deployment fleet (precedent V45 §5.1)

| Item | Hasil | Kelas |
|---|---|---|
| release-prep: VERSION + daemonVersion + RELEASE_TAG ×3 + release-pin re-run (UPDATER `13bab5d7…`, CORE `2988e6a5…`, anchor `b1c483c6…` self-verified) + T6p/M6 live-tag → beta.5; tag dibuat pada SHA eksak pra-push | commit `b2f63f2` | SOURCE-VERIFIED |
| CI pada SHA eksak `b2f63f2` | run **#51731663271** SUCCESS (check-run `build-test` + `scale-lab` hijau; tag eksak di SHA terverifikasi `git ls-remote`) | RUNTIME-OBSERVED |
| Kit dua-arsitektur dibangun + manifest Ed25519 bertanda tangan DI VPS-0 (signer keypair #6; precedent V45) | 13 file di `/root/rc-v1.6.0-beta.5`; provenance menamai sumber `b2f63f2…`; double-build deterministik per arsitektur; digest amd64 `e7a4c3e7…` / arm64 `4ae24f7e…` / UPDATER `13bab5d7…` / anchor `b1c483c6…`; transfer uaeg base64 ter-chunk — 13/13 diverifikasi per file terhadap inventaris node DAN SHA256SUMS kit | RUNTIME-OBSERVED |
| Rilis GitHub + verifikasi URL byte-identik | release **496985302** (prerelease, 13 aset); setiap URL hidup diunduh ulang dari vantage publik → sha256 unduhan == kit lokal **13/13** | RUNTIME-OBSERVED |
| Deployment ketiga node via jalur update TER-TANDA TANGAN (backup pra-update; committed + hello:200; registry 3/3; locator terpelihara) | urutan VPS-1 → VPS-2 → VPS-0 (12:52 WIB): backup biner+`.env`+updater+`installed_version`+anchor per node; updater on-node disegarkan dari URL rilis hidup ter-pin digest `13bab5d7…`; ketiganya `committed 1.6.0-beta.5 (probe passed, last-known-good kept)`; unit aktif; biner on-disk `e7a4c3e7…` == manifest; sidecar LKG §10.1 tertulis pada ketiga node; registry 3/3 `1.6.0-beta.5` healthy+reachable heartbeat segar; locator rev 7 terpelihara + guest hidup (discovery ter-tanda tangan: locator_rev 7, node_count 3, lease segar s/d 2026-12-31); hello:200 eksternal vantage nyata ×3 | RUNTIME-OBSERVED |

Bukti: [evidence/v46-rc-beta5/](evidence/v46-rc-beta5/).

## V46-09 — Evaluator ketat (keadaan aktual; jalur yang dapat dieksekusi agen)

Dieksekusi sebagai mesin: `sessioneval gate` (dibangun dari SHA kandidat
eksak `b2f63f2` di VPS-0) pada
[evidence/v46-rc-beta5/gate-bundle.json](evidence/v46-rc-beta5/gate-bundle.json)
→ keluaran [gate-result.json](evidence/v46-rc-beta5/gate-result.json):
G1 PASS · G2 PASS · G3 FAIL (kombinasi tidak tertutup; pembantahan
real-fleet kini menutup ketiga keluarga steering — disposisi formal tetap
klausul V30 milik operator) · G4 PASS · G5 PASS · G6 NOT_VERIFIED
(sign-off operator) → **overall NOT_VERIFIED (exit 2), jujur**. Baris
attempt tunggal (`x5-d250-cli-lane`) jujur: bukti klien lengkap +
rekonsiliasi byte node-side utuh, namun judge NOT_VERIFIED karena jalur
TCP 1.3.0.102 tidak dapat diatribusi-UUID-kan menurut perilaku protokol
resmi (hello 3-arg JWT dijawab HELLO tanpa sesi; UUID hanya pada jalur
udp_loss). Kelas: RUNTIME-OBSERVED (kelompok; bukti evaluator pada
laporan sesi §4 + artefak mesin pada evidence/v46-rc-beta5/).

## V46-10 — Item eksternal yang tetap milik operator/Ookla (jujur, tidak dipalsukan)

U-15 Host Tester (portal Ookla) · U-01 engine terenkripsi (vendor) ·
multi-A publik permanen pada hostname registrasi (DNS zona operator;
runbook tersedia) · VPSxxx host beta + deploy manual · sign-off G6 ·
disposisi formal G3 (klausul V30) · pembersihan nPerfServer/cron VPS-2
(keputusan host operator; temuan tercatat) · pembaruan domain master
VPS-2 `.env` (opsional; locator kanonik tetap sumber kebenaran runtime).

## V46-11 — CI remote + hygiene (pasca-push)

| Item | Hasil | Kelas |
|---|---|---|
| CI run # + status pada SHA eksak commit sesi (`e8a5825` — bukti upacara + evaluator + dokumen konteks + register ini) | run **#51737240180** (`ci`) = **SUCCESS** (diverifikasi via API GitHub pasca-push) | RUNTIME-OBSERVED |
| CI pada SHA eksak release-prep `b2f63f2` (tag `v1.6.0-beta.5`) | run **#51731663271** (`ci`) = **SUCCESS** (check-run `build-test` + `scale-lab` hijau) | RUNTIME-OBSERVED |
| State repo pasca-sesi: `main` = commit sesi; nol file tak-terlacak; kredensial tak masuk repo/bukti/log | terverifikasi | SOURCE-VERIFIED |
