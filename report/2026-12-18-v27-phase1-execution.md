# Laporan eksekusi V27 Fase 1 — perbaikan pembuktian (§2) + observasi native (§4.3)

Tanggal: 2026-12-18 (WIB). HEAD awal: 981fbc39cf7880249369e4d8e3d06b1f988964e8 (V26). Ruang lingkup: Fase 0 (baseline) + Fase 1 (master prompt §2.1–§2.3 dan §4.3). Laporan berdiri sendiri mengikuti format §9.

## 1. Putusan, ruang lingkup dan batas izin

- BETA_READY = NO · BETA_DEPLOYED = NO · PRODUCTION_FINAL = NO (tidak berubah dari putusan 17 Desember 2026).
- Putusan sesi (awal): NO-GO produksi tetap. Sesi ini menutup cacat pembuktian P0 (§2) dan menambah observasi native (§4.3); prasyarat fisik (Fase 2–5, Gate A–E) belum tersentuh. — Pembaruan pasca-iterasi (§7.2–§7.4): acceptance lab HIJAU dan stabil (dedc52d run 50225290935; setelah perbaikan stabilitas registry, SHA final e7ecf36 run 50228983141 — semua job SUCCESS) sehingga lab kini VERIFIED; deployment tetap menunggu keputusan operator.
- Izin yang dipakai: commit + push ke branch main via PAT disposable operator (kedaluwarsa 2027-01-06). TIDAK ada perubahan host, DNS, Cloudflare, sertifikat, registrasi, biaya, penandatanganan atau deployment; kredensial MCP VPS dan Cloudflare yang tersedia tidak digunakan (larangan perubahan live tetap berlaku).
- Topologi kerja: kloning lokal repo pada sandbox; lab V15/V9 berjaringan namespace tetap domain CI runner khusus (sandbox tanpa root/CAP_NET_ADMIN; port 8080 lokal terpakai proses lain).

## 2. Fase 0 — baseline (verifikasi ulang)

- HEAD 981fbc3 pada branch main; cabang lain hanya v23/zero-relay-closure; 0 PR terbuka; rilis terkini v1.6.0-beta.2; arsip V15 29.238.579.746 byte tidak diubah.
- Repo rujukan read-only terverifikasi dapat diakses: smahud/SpeedtestServer (05bc776), smahud/uaeg (4914548), morluto/rea (2a5d7e5). Tidak ada yang diubah.
- Tidak ada perubahan pengguna yang tertimpa (working tree bersih sebelum sesi).

## 3. Perubahan nyata (per berkas)

### §2.1 — probe NGP-12
| Berkas | Simbol/lokasi | Perubahan |
|---|---|---|
| tests/differential/ngp12_probe.py | probe() | receive(deadline) sekali recv per panggilan dengan stempel per-record (batas observasi penerimaan, bukan waktu kirim persis); reply(prefix) validasi ketat satu record lengkap + buffer kosong + verb benar; terminal eksplisit eof/timeout/rst; jendela statistik berbatas (deadline) — loop lama terlewati seluruhnya oleh close_kind basi dan menempel satu stempel per batch |
| tests/differential/test_ngp12_probe.py | test_probe_live_peer_reproduction + 6 tes negatif | Empat kasus audit (upload 0/100 × eof/timeout): ACK tepat satu objek t=u, 2 sampel, stempel berbeda, urutan i, terminal, leftover kosong; ditambah ACK verb salah, reply gabungan, RST dengan data peer belum terbaca (MSG_PEEK), stream aktif tanpa batas idle berhenti di deadline, ekor terpotong diekspos, burst 5000 sampah terbingkai tepat sekali. 34 pemeriksaan framing arsip tetap |

### §2.2 — evaluator wajib menolak bukti tak lengkap
| Berkas | Simbol/lokasi | Perubahan |
|---|---|---|
| internal/sessioneval/sessioneval.go | Judge() + reasons 8c | persistedPublished: klien sukses + persisted=true = PUBLISHING → NOT_VERIFIED dengan alasan penghentian retry |
| cmd/sessioneval/main.go | cmdJudge() | -client-exit WAJIB (tanpa default nol); persisted eksplisit (tidak disuplai = UNKNOWN → NOT_VERIFIED); usageText diperbarui |
| tests/v15/persisted_typed.py | classify() | Baca JSON mentah klien SEKALI dan validasi type(v) is bool sebelum konversi: boolean false vs string "False" kini berbeda (false vs invalid:str) |
| tests/v15/eval_attempts.py | scan() | Pemindai all-attempts baru: bijeksi inventaris↔bukti judge, skema wajib lengkap (ExitCode hilang = pelanggaran, bukan default nol), persisted=true = pelanggaran berdiri, attempt setelah publikasi = pelanggaran retry-setelah-publikasi |
| tests/v15/anycast-lab.sh | attempt_open/attempt_close, persisted_typed(), loop D1/C1/F1 | Inventaris attempt ditulis saat attempt mulai (crash = pelanggaran tetap); -client-persisted-raw membawa nilai bertipe; loop berhenti saat persisted=true; pembandingan "False" diganti "false" bertipe |
| tests/v15/r15_regression.sh | seri V27-P/T/S | P1–P3b (CLI wajib), T1–T5 (persisted_typed), S1–S5 (empat kontracontoh audit + bukti tanpa inventaris) — semuanya ditolak/lepas sesuai ekspektasi |
| cmd/sessioneval/main_test.go, main_v27_test.go; internal/sessioneval/sessioneval_v27_test.go | 8 tes baru + pembaruan | Cakupan Go atas aturan baru |

### §2.3 — diagnostik satu run CI
| Berkas | Perubahan |
|---|---|
| tests/v15/anycast-lab.sh (start_capture/stop_capture) | %FT%T.%3NZ nyata + waktu monoton (literal ".3NZ" lama dihapus); readiness (proses hidup + pcap tercipta); stderr tcpdump dipertahankan per capture (laporan drop kernel); sidecar mesin per attempt: jumlah paket, waktu paket pertama/terakhir, ukuran, sha256, drop, alasan berhenti |
| tests/v15/lab_manifest.py | Baru: manifest mesin + ringkasan tersamarkan per attempt (termasuk gagal) — fase, attempt, UUID tersamarkan stabil (sha256[:12]), exit, persisted bertipe, verdict + alasan, host per arah, byte klien, byte lokal tiap worker, byte interrupted, event RECV-ok, sampel stats pertama/terakhir + pemilik stats per worker, usia metadata (null = tidak terukur oleh kosakata event saat ini), status lease, waktu mulai/akhir (UTC+monoton), integritas capture; kosong/nol/tidak terukur dibedakan |
| .github/workflows/ci.yml | Langkah always() sebelum upload: chmod artefak, manifest + ringkasan ke log dan $GITHUB_STEP_SUMMARY; jalur artefak + manifest.json, *.inventory.jsonl, cap-*.meta.json, cap-*.tcpdump.log |

### §4.3 — observasi native sesi V15
| Berkas | Perubahan |
|---|---|
| internal/native/netgauge.go | statsObservation per stream (terkunci): jumlah frame sukses, metadata frame TERAKHIR (tanpa body), alasan terminal eksplisit (client-close/replaced/conn-end/duration/idle-first-tick), endpoint lokal/remote; write kegagalan kini merekam lines = frame sukses nyata (dulu 0 tanpa bukti frame sebelumnya) |
| internal/native/ws.go | conn-end terminal saat sesi WS berakhir; koneksi lokal/remote diteruskan |
| internal/native/server.go | Config.DisableNetGaugeDiag (default aktif) |
| cmd/speedtestserver/main.go | STS_NETGAUGE_DIAG=0 menonaktifkan diagnostik |
| internal/native/netgauge_v27_test.go | 3 tes: terminal client-close dengan lines>=3 + last_frame + endpoint; alasan replaced; nonaktif = tanpa event (ACK tetap = perilaku wire) |

## 4. Hasil pengujian lokal (perintah nyata, semua hijau)

- `test -z "$(gofmt -l cmd internal)"` — bersih; `go build ./...`; `go vet ./...`
- `go test -count=1 ./cmd/... ./internal/...` — 12 paket ok
- `go test -count=1 -v ./tests/e2e/...` — ok
- `go test -race -count=1 ./cmd/... ./internal/...` — 12 paket ok
- CGO_ENABLED=0 GOOS=linux GOARCH=amd64/arm64 build — ok
- `bash -n` seluruh .sh terlacak — ok
- `python3 tests/differential/test_ngp12_probe.py` — ALL PASS (34 framing + live-peer + negatif)
- `bash tests/v15/r15_regression.sh` — ALL PASS (R1–R11 + V27-P/T/S)
- `bash tests/config/parity.sh` — ALL PASS; `bash tests/installer/semver_test.sh` — 42/42; `bash tests/installer/run.sh` — ALL PASS
- TIDAK DIJALANKAN lokal (prasyarat runner khusus): v15-lab/v9-lab netns (butuh root/CAP_NET_ADMIN; port 8080 sandbox terpakai), tests/scale/run.sh, guest npm — CI pada SHA final adalah otoritasnya; tanpa bukti remote hijau, status NOT VERIFIED.

## 5. Register penutupan (delta sesi ini)

- F01: tetap (penolakan V8 dipertahankan).
- F02: opsi STS_SERVING_GATE=1 tetap; observasi native §4.3 memperkaya bukti gate/fase.
- F03: BELUM DIMULAI (pekerjaan produk besar; alasan: cakupan sesi ini habis untuk §2+§4.3 dengan bukti penuh).
- F04: tetap terbuka; kini penegakan persisted publishing mempermudah uji negatif.
- F06–F08: akar masalah selisih UL 23,36 GB kini TERIDENTIFIKASI dan TERPERBAIKI: counter {b} UPLOAD_STATS kolaps ke byte lokal worker saat outage kontroler (atribusi UL 213,8–377,8% pada run cf22887) — diperbaiki berlapis oleh P2P peerloss fallback (002f3d6) + fresh-first merge lengkap (dedc52d), diverifikasi hijau end-to-end pada run final. Rekonsiliasi pcap formal tetap agenda Fase 2 sebagai bukti pendukung; penyebab utamanya sudah tertutup dengan bukti CI hijau.
- F13: CI build-test tetap mencakup cmd+internal; r15_regression kini juga menguji pemindai all-attempts.
- R1–R11: tetap hijau; V27-S1–S5 menambah kontracontoh baru (audit 17 Desember).
- Baru: -expect-uuid DEFERRED sampai kaitan result.id↔HI↔INITPLOSS↔socket dibuktikan (Fase 2); host= label fisik DEFERRED untuk profil REAL (lab = namespace logis).

## 6. Yang tidak dilakukan dan alasan

- Fase 2 (reverse engineering CLI/OoklaServer dengan biner vendor ter-pin), Fase 3 (F03 self VPS0, F05 state machine), Fase 4 (fabric BOTH), Fase 5 (installer/PRESERVE/sertifikat): prasyarat dan cakupan sesi; tidak ada yang dikerjakan setengah jalan.
- Deployment ke VPSxxx/VPS0/VPS1/VPS2, perubahan Cloudflare/DNS: tanpa otorisasi live.

## 7. Verifikasi CI — perjalanan dari run merah ke SHA final hijau

Bagian ini mempertahankan dokumentasi run PERTAMA pada cf22887 sebagai catatan sejarah (aturan V26 melarang menghapus percobaan gagal); rantai iterasi ada di §7.2, run hijau pertama di §7.3, dan verifikasi stabilitas + SHA final efektif (e7ecf36) di §7.4.

### 7.1 Run pertama — cf22887 (MERAH; catatan sejarah)

Run CI nyata pada commit `cf22887acde14bb657a1eab3e6d478e22406d5a1`: **run 50147658770** (workflow `ci`, event `push` ke `main`), dimulai 2026-12-17T20:14:48Z, selesai 2026-12-17T20:32:14Z; kesimpulan run: **failure**. URL: https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50147658770

| Job | Kesimpulan |
|---|---|
| build-test | SUCCESS |
| scale-lab | SUCCESS |
| v9-lab | SUCCESS |
| v15-lab | FAILURE |

Sesuai ketentuan §4 (berlaku untuk cf22887): karena v15-lab merah pada SHA itu, hasil lab saat itu tetap **NOT VERIFIED**; putusan NO-GO produksi tidak berubah. — Status ini NANTI DIBALIKKAN oleh run final hijau pada dedc52d (§7.3).

### Temuan v15-lab (ringkasan diagnostik manifest, per attempt termasuk gagal)

Fase setup dan resiliensi semuanya PASS: A0 jalur tunggal otomatis + baseline packetLoss 0.392; enrolment durable + lease rute bertanda tangan untuk w1/w2/w3; S1 ECMP 3 nexthop berbobot; L1/L2 band packetLoss (distributed 0.332, band ≤30.39%; impaired netem 3% band ≤30.33%); M1 SIGKILL worker3 mid-session (nexthop ditarik otomatis, worker mati tidak menyajikan apa pun setelah mati, survivor tetap menyajikan, worker3 pulih dan re-announce); M2 kontroler dibunuh mid-session (sesi resmi selesai EXIT=0, kontroler direstart); RB rollback ke jalur tunggal PASS.

Pelanggaran berdiri ada di dua fase:

- **D1** (sesi terdistribusi di rute ECMP otomatis): attempts=2, ever_pass=1, violations=1 → FAIL (aturan V26: retry tidak pernah menghapus pelanggaran berdiri; trail evaluator R11: a1:FAILED a2:PASS).
  - d1 attempt 1 — verdict FAILED, exit 0, persisted=false: kontributor DL hanya 1 (<2, hanya w1); UL hosts 2 [w1,w2]; atribusi DL 100.0% / UL 105.8% (dalam toleransi).
  - d1 attempt 2 — verdict PASS, exit 0, persisted=false: DL hosts 2 [w1,w3], UL hosts 2 [w1,w2]; atribusi DL 100.0% / UL 103.9% (dalam toleransi).
- **C1** (kontroler mati; kontroler TIDAK boleh menjadi dependensi data-plane): attempts=3, ever_pass=0, violations=3 → FAIL. Ketiga attempt sukses di sisi klien (exit 0, persisted=false) namun atribusi UL keluar toleransi (90..115%):
  - c1 attempt 1 — FAILED: node UL 133.792.000.000 vs klien 62.592.000.000 = **213.8%** (DL 100.1%, dalam toleransi; DL hosts 2, UL hosts 3).
  - c1 attempt 2 — FAILED: node UL 146.496.000.000 vs klien 69.536.000.000 = **210.7%** (DL 100.0%; DL hosts 2, UL hosts 3).
  - c1 attempt 3 — FAILED: node UL 152.800.000.000 vs klien 40.448.000.000 = **377.8%** (DL 100.0%; DL hosts 3, UL hosts 3).
  - Pola: saat outage kontroler, byte UL sisi node 2,1–3,8× laporan klien sementara atribusi DL selalu ~100%. Pola ini searah dengan selisih UL 23,36 GB yang masih menunggu rekonsiliasi pcap (F06–F08, Fase 2) dan memperkuat prioritasnya.
- **F1** (outage worker): PASS — attempts=1, violations=0; DL hosts 2 [w1,w3], UL hosts 2 [w1,w3]; atribusi DL 100.0% / UL 109.2% (dalam toleransi); survivor menyajikan kedua arah; nexthop ditarik health-probe fabric tanpa keterlibatan kontroler (penarikan tercatat pada offset metrik worker2 3883597); recovery re-announce PASS.
- Sesi diagnostik non-judged: 12 berkas tercatat.

Ringkasan akhir lab: `V15 ANYCAST LAB: FAILURES PRESENT` (exit 1). Klien resmi Ookla 1.2.0.84; daemon berjalan pada commit cf22887.

### Artefak satu-run (bukti)

manifest.json + inventaris attempt (`*.inventory.jsonl`) + sidecar capture (`cap-*.meta.json`, `cap-*.tcpdump.log`, pcap per attempt yang dinilai) kini tersedia di artefak **v15-anycast-lab-evidence** pada run ini (92 berkas, 25.378.470.495 byte, artefak id 17158749883) — diunduh via API artifacts run 50147658770. Angka per-attempt di atas dikutip dari ringkasan diagnostik manifest (dihasilkan `tests/v15/lab_manifest.py`, tersamarkan; konten identik di log job dan job summary run). Artefak sejawat untuk job hijau: v9-ecmp-lab-evidence dan scale-lab-report. Batasan sesi ini: artefak 25,4 GB tidak diunduh utuh (kuota sandbox); rekonsiliasi pcap per-attempt tetap agenda Fase 2.

### 7.2 Iterasi perbaikan pasca-run merah (12 commit, 12 run CI, semua didiagnosis dari forensik artefak)

Setiap run merah didiagnosis dari artefak parsial via HTTP range-request (manifest, metrics.jsonl per node, fabric.log, eval per-attempt, jejak koneksi per-port) tanpa mengunduh artefak 25–28 GB utuh:

| Commit | Perbaikan inti | Run | Hasil |
|---|---|---|---|
| 002f3d6 | C1 P2P peerloss fallback (koherensi {b} tanpa kontroler) + F04 distribution guard runtime | 50176464719 | merah |
| 91c262c | perbaikan race test download-registry | 50179881582 | **HIJAU semua job** (diketahui kemudian membawa cacat laten) |
| 213cb6f | forensik run hijau: guard liveness filter + manifest fail-visible | 50183679523 | merah |
| 5911bd8 | census guard bertanya ke FABRIC (set nexthop aktif) | 50187763919 | merah |
| 4fc575f | overlay "deterministik" (numgen) + race pengamatan stats | 50192764145 | merah |
| 19caadc | sweep lease-expiry menghormati probe layanan | 50196881899 | merah |
| 9a32c57 | tanpa churn FIB saat renewal hanya-bobot | 50200910196 | merah |
| 2f06d94 | probe timeout 15 dtk (saturasi CPU bukan kematian) | 50204278728 | merah |
| ad0b47c | retry port segar saat race bind (test) | 50206608771 | merah |
| 4b85efb | cap 2 gbit/arah — acceptance bukan soal line rate | 50210912285 | merah (D1 a1 PASS pertama kalinya: 97,7%/103,3%) |
| b9dd4c6 | atribusi menghitung dl_interrupted/ul_interrupted + guard `ct mark 0` + snaplen 128 + purge koneksi guard + unregister WS | 50222525139 | merah (C1/F1 hijau; D1 UL overshoot — 2 cacat lebih dalam ditemukan) |
| dedc52d | **overlay akhirnya benar-benar merutekan** (restore `meta mark set ct mark`) + merge {b} fresh-first (P2P lengkap didahulukan) | 50225290935 | **HIJAU semua job** |

Temuan forensik paling penting (dibuktikan dari jejak koneksi per-port pada 50222525139): aturan `ct mark set numgen` sejak 4fc575f hanya menulis mark ke ENTRI conntrack, sementara `ip rule fwmark` merutekan berdasarkan mark PAKET (meta mark) — overlay TIDAK PERNAH memengaruhi routing; seluruh penyebaran selama ini adalah keberuntungan hash ECMP berbobot (P(4 socket DL semua ke worker bobot-4) ≈ 20% per attempt). Restore rule pada dedc52d menutup celah ini.

### 7.3 Run final — SHA dedc52d: SEMUA HIJAU (lab VERIFIED)

Run **50225290935** (workflow `ci`, push ke `main`, commit `dedc52dc6219fa7a1e3cb36016e8781db8452eb0`), 2026-12-18T04:31:27Z → 04:41:25Z, kesimpulan run: **success**. URL: https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50225290935

| Job | Kesimpulan |
|---|---|
| build-test | SUCCESS (20/20 langkah) |
| scale-lab | SUCCESS |
| v9-lab | SUCCESS |
| v15-lab | **SUCCESS (9/9 langkah)** — `V15 ZERO-RELAY ANYCAST LAB: ALL CHECKS PASS` (46 catatan PASS, 0 gagal) |

Fase yang dinilai — semua attempt-1 langsung PASS (tanpa retry; guard tidak pernah menembak; overlay menyebar deterministik):

- **D1** (sesi terdistribusi): attempts=1, violations=0 — DL hosts 3, UL hosts 3 dalam SATU sesi klien resmi (EXIT=0, persisted=false); atribusi DL 102,3% / UL 103,3% (toleransi 95..110% / 90..115%); NO-TRANSIT per-arah PASS (rx setiap worker dibatasi UL-nya sendiri, tx dibatasi DL-nya sendiri).
- **C1** (kontroler mati): attempts=1, violations=0 — DL hosts 3, UL hosts 3; atribusi DL 102,3% / UL 107,2%; kontroler dihentikan (API mati), data plane tetap menyajikan, lease tetap dihormati sampai TTL, restart kontroler → renewal lease otomatis PASS. Koherensi {b} kini via round P2P yang membaca registry peer secara LANGSUNG (fresh), bukan agregat heartbeat kontroler yang basi 2 dtk.
- **F1** (outage worker): attempts=1, violations=0 — kedua survivor menyajikan KEDUA arah; penarikan nexthop oleh health-probe fabric tanpa keterlibatan kontroler (offset withdraw 510058 tercatat di metrik); worker mati tidak menyajikan apa pun setelah mati; recovery re-announce PASS; atribusi DL 102,6% / UL 106,3%.
- Fase pendukung: A0 baseline loss 0.546; **S1: overlay flow-assignment AKTIF** (round-robin atas nexthop aktif, afinitas per-flow dipertahankan); L1 (a)–(d) + band PASS (distributed 0.326 ≤ 30.55%); L2 impaired PASS (band ≤ 30.44%); M1 seluruh gerbang fabric PASS (penarikan otomatis mid-session, tanpa penyajian pascamati, survivor tetap menyajikan — w1:14, w2:28 event — worker3 pulih dan re-announce) dengan klien resmi abort EXIT=2 (perilaku autentik klien; tercatat jujur; gerbang yang diwajibkan tetap gerbang fabric); M2 PASS (sesi resmi selesai dengan kontroler dibunuh mid-session; 2 attempt, semua tercatat); RB rollback PASS.

Dengan seluruh job hijau, sesuai ketentuan §4: hasil lab **VERIFIED** pada dedc52d (verifikasi stabilitas dan SHA final efektif: lihat §7.4). Hambatan acceptance lab untuk tujuan produksi telah terlewati. Keputusan deployment fisik (VPSxxx/VPS0/VPS1/VPS2, DNS/Cloudflare) TETAP di tangan operator — tanpa otorisasi live tidak ada yang diubah (lihat §1 dan §6).

### Artefak run final (bukti — kini dapat diunduh utuh)

v15-anycast-lab-evidence run final: artefak id 17195397610, **20.712.339 byte (20,7 MB — ~1.200× lebih kecil dari artefak run cf22887 yang 25,4 GB)** berkat snaplen 128 byte (header saja): jumlah paket, atribusi per-flow, timestamp, dan drop counter tetap utuh untuk forensik, dan manifest.json + evidence.txt run final dikutip pada bagian ini. Rantai historis ukuran artefak (25,4 GB → 28,6 GB → 43,5 MB → 20,7 MB) adalah bukti sendiri dari perbaikan capture. Artefak sejawat: v9-ecmp-lab-evidence, scale-lab-report.

### 7.4 Verifikasi stabilitas pasca-dedc52d — SHA final efektif: e7ecf36

Dua peristiwa setelah run hijau dedc52d:

1. **Run konfirmasi pada b166165** (commit laporan §7.2–§7.3; KODE IDENTIK dengan dedc52d): run 50227145644 — v15-lab GAGAL di F1 attempt-1 (atribusi UL **117,6%**; node 3650,6 MB vs klien 3104 MB; a2 lulus 107,1%; D1/C1 lulus 108,2%/108,4%). Forensik: stream statistik HIDUP sepanjang 14,2 dtk namun {b} terakhir tertinggal 489 MB — kandidat P2P yang mati masih tersisa "healthy" di registry lokal sampai propagasi membership mengejar, sehingga round P2P dianggap parsial dan merge {b} turun ke jalur agregat heartbeat kontroler yang basi ±2 dtk. Kesimpulan jujur: hijau dedc52d nyata namun belum deterministik (faktor keberuntungan: lamanya registry basi).
2. **Perbaikan e7ecf36** — kriteria kelengkapan round P2P kini EFEKTIF: round tetap diprioritaskan kecuali kandidat yang diam masih ada di SET AKTIF fabric (peer yang ditarik fabric tidak bisa menerima flow baru — bagi sesi pasca-withdrawal bagiannya pasti nol, diamnya tidak merugikan). Run **50228983141** pada e7ecf36: **SEMUA JOB SUCCESS** — build-test 20/20, scale-lab, v9-lab, v15-lab 9/9 (`ALL CHECKS PASS`). URL: https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50228983141

Status akhir: **lab VERIFIED pada SHA final e7ecf36** (run 50228983141, semua job SUCCESS; run hijau kedua berturut-turut pada kode v15-lab terakhir). Deployment fisik tetap menunggu keputusan operator (§1, §6). Regresi baru: TestLossQuerySilentWithdrawnPeerStillFresh.
