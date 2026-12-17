# Laporan eksekusi V27 Fase 1 — perbaikan pembuktian (§2) + observasi native (§4.3)

Tanggal: 2026-12-18 (WIB). HEAD awal: 981fbc39cf7880249369e4d8e3d06b1f988964e8 (V26). Ruang lingkup: Fase 0 (baseline) + Fase 1 (master prompt §2.1–§2.3 dan §4.3). Laporan berdiri sendiri mengikuti format §9.

## 1. Putusan, ruang lingkup dan batas izin

- BETA_READY = NO · BETA_DEPLOYED = NO · PRODUCTION_FINAL = NO (tidak berubah dari putusan 17 Desember 2026).
- Putusan sesi: NO-GO produksi tetap. Sesi ini menutup cacat pembuktian P0 (§2) dan menambah observasi native (§4.3); prasyarat fisik (Fase 2–5, Gate A–E) belum tersentuh.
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
- F06–F08: tidak berubah; selisih UL 23,36 GB masih menunggu rekonsiliasi pcap (Fase 2).
- F13: CI build-test tetap mencakup cmd+internal; r15_regression kini juga menguji pemindai all-attempts.
- R1–R11: tetap hijau; V27-S1–S5 menambah kontracontoh baru (audit 17 Desember).
- Baru: -expect-uuid DEFERRED sampai kaitan result.id↔HI↔INITPLOSS↔socket dibuktikan (Fase 2); host= label fisik DEFERRED untuk profil REAL (lab = namespace logis).

## 6. Yang tidak dilakukan dan alasan

- Fase 2 (reverse engineering CLI/OoklaServer dengan biner vendor ter-pin), Fase 3 (F03 self VPS0, F05 state machine), Fase 4 (fabric BOTH), Fase 5 (installer/PRESERVE/sertifikat): prasyarat dan cakupan sesi; tidak ada yang dikerjakan setengah jalan.
- Deployment ke VPSxxx/VPS0/VPS1/VPS2, perubahan Cloudflare/DNS: tanpa otorisasi live.

## 7. Verifikasi CI pada SHA final

Run CI nyata pada commit final `cf22887acde14bb657a1eab3e6d478e22406d5a1`: **run 50147658770** (workflow `ci`, event `push` ke `main`), dimulai 2026-12-17T20:14:48Z, selesai 2026-12-17T20:32:14Z; kesimpulan run: **failure**. URL: https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50147658770

| Job | Kesimpulan |
|---|---|
| build-test | SUCCESS |
| scale-lab | SUCCESS |
| v9-lab | SUCCESS |
| v15-lab | FAILURE |

Sesuai ketentuan §4: karena v15-lab merah pada SHA final, hasil lab tetap **NOT VERIFIED**; putusan NO-GO produksi tidak berubah.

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
