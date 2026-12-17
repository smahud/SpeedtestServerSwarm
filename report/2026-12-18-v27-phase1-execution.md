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

Diisi setelah push: run CI pada commit ini (build-test, scale-lab, v9-lab, v15-lab) — sampai seluruh job hijau pada SHA final, hasil lab tetap NOT VERIFIED; pembaruan status akan dikomit terpisah sesuai konvensi (commit laporan pasca-CI).
