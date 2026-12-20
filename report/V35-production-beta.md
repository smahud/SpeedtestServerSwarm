# V35 — Production Beta: buktikan tujuan unggah dan tutup hambatan (mandat 20 Desember 2026)

**Tanggal:** 20 Desember 2026 (WIB) · **Sesi:** eksekusi MASTER PROMPT V35 dari HEAD aktual
**Baseline awal:** `main` = `73aa70eca4469272e687480847b536290b71a310` ("Create Master-Requirements", 2026-12-19T19:51Z); diverifikasi live: dua run CI pada SHA yang sama — [50532171536](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50532171536) dan [50575381759](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50575381759) — keduanya SUCCESS (build-test + scale-lab); diff `main` sejak `73aa70e` = **nol commit** (73aa70e adalah HEAD saat sesi dimulai; klaim prompt "main dan v35/web-engine-parity sama-sama di 73aa70e" TERVERIFIKASI). Release terakhir `v1.6.0-beta.2`; PR terakhir #18 (merged 2026-12-15); tidak ada PR terbuka.
**Peran:** Agent Executor sekaligus Reviewer · **Mode:** evidence-first; nol mutasi host (akses fleet dari lingkungan eksekusi ini terbukti terblokir — lihat §6); tanpa peluncuran client resmi (AUD-44 berlaku).
**Prinsip:** target tidak diubah, ambang tidak diturunkan, VPSxxx terkunci, arsip V34 dipertahankan utuh.

---

## 0. V35 EXECUTION SUMMARY (format §5 mandat)

```text
HEAD / RC SHA / DIGEST / URL CI = 73aa70e (awal) -> 053a8fa (komit eksekusi V35) + komit finalisasi dokumentasi ini; CI run 50619917697 pada exact SHA 053a8fa = SUCCESS (build-test + scale-lab, https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50619917697); RC TIDAK dipotong (signing key operator + gate G1/G3/G5/G6 tidak lulus); digest per arsitektur belum ada karena RC belum ada. CI pada SHA awal: 50532171536 + 50575381759 = SUCCESS (keduanya pada 73aa70e)
BUKTI CLIENT DAN PROFIL DEFAULT / ID 75239 = TIDAK ADA sesi client resmi baru (AUD-44 tetap berlaku: CLI 1.2.0.84 dan 1.3.0.102 tanpa mode nonpublishing resmi; peluncuran DIBLOKIR; insiden 7-hasil-ter-publish tidak terulang). Profil default terverifikasi ulang secara PASIF di bukti primer aud43 (V34) — masih berlaku; V35 menambah alat preflight offline yang menolak peluncuran pada kondisi saat ini (evidence/v35/preflight-demo-current-reality.txt)
SUMBER TUJUAN SOCKET UL DAN DL = rantai keputusan 7 mata rantai berbukti (evidence/v34/aud43-endpoint-decision-sources.md; register tertutup R1–R5, AUD-03 CLOSED): daftar kandidat = config LIVE milik Ookla (bukan server), seleksi = PONG terendah, resolusi SEKALI + pin A record PERTAMA, seluruh koneksi DL/UL/loss/stats ke alamat ter-pin, reconnect ke server sama, failover antar-alamat hanya saat RST connect-time (memindahkan seluruh sesi), UL 100% primer. SERVER TIDAK PUNYA KENDALI atas pilihan tujuan — ditegaskan dengan bukti diferensial segar V35 terhadap biner acuan ter-pin (§4)
TINDAKAN SAH SERVER / HASIL KONTROL–VARIAN–PEMBALIKAN = TIDAK ADA tindakan server sah baru yang ditemukan (protokol 2.11.5.2 tetap tanpa field alamat — diverifikasi segar §4); eksperimen client dilarang ulang (register tertutup). Kampanye diferensial ACUAN-VS-DAEMON dijalankan sah (§4): 10 skenario, data mentah per skenario tersimpan — menutup celah "E/D hanya diringkas" (mandat §4.1). NGP-12 diuji: tanpa byte (E1), byte terlambat t=10 s (E4), batas 15 s (E2/E3 + regresi baru late+paralel), koneksi paralel (E6), perintah selama stream (E5), U-16 (D1/D3)
BUKTI YANG MEMBANTAH HIPOTESIS / BATAS KESIMPULAN = H1/H2 TERBANTAH untuk kombinasi teruji (B3/B4/S1/S2 pin-first; B7 retry alamat sama; B9/RE-6 tanpa field alamat; mesin multi-server client-side default OFF; UL tetap primer E6h/E6i). H3: 1.3.0.102 telah dianalisis V34 — hanya perbaikan platform; V35 menambah alat pemantau (attempttimeline) untuk permukaan baru. Batas kesimpulan: terikat kombinasi teruji (CLI 1.2.0.84 + 1.3.0.102 Linux x86_64, protokol 2.11.5.2)
UUID / HOST FISIK / BYTE PER ARAH / LOSS / TRANSIT = TIDAK ADA sesi resmi baru; TRANSIT: residual relay VPS1 (temuan V34) TIDAK dapat diverifikasi ulang dari lingkungan eksekusi ini — endpoint VPS tidak terjangkau dari sandbox ini (§6); inventaris 2026-12-19 tetap bukti terakhir; penghapusan STS_DISTRIBUTOR_BACKENDS oleh operator belum terkonfirmasi. U-16 diukur segar: acuan menelan 65502 byte pada burst 200000 (b1=134498) dan 112 byte pada skenario chunk-kecil (D3); daemon Go tidak menelan (deviasi terdaftar, tidak direplikasi buatan)
MATRIKS 01 / 12 / 02 / 012 = TIDAK DIUJI (butuh sesi client resmi = BLOCKED AUD-36/44) — seluruh baris §7 menahan kelulusan; evaluator gerbang menolak matrikos tidak lengkap secara otomatis (tes negatif bukti)
SASARAN A / SASARAN B = A: kampanye diferensial segar LULUS pada seluruh 10 skenario kecuali deviasi U-16 terdaftar dan SATU observasi terminal baru (V35-obs-01: pada E5 acuan menutup stream dengan RST, Go dengan FIN — terdaftar, tidak diubah tanpa bukti); item terbuka tetap U-03/U-14/U-15/engine terenkripsi. B: TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS (tidak berubah; tidak digantikan distribusi populasi)
AUD-01–44 / V33-01–12 / RISIKO TERSISA = AUD-01–44 dipertahankan penuh (register §V34; V35 menambah register V35-01..V35-10 §register ini); V33-01–12 dipertahankan dengan supersesi tercatat; risiko tersisa: VPS1 residual relay (operator — belum terverifikasi terhapus), cron pengukuran VPS2 (operator), layanan pendamping nPerf/ZeroTier (operator), cert controller statis (operator), U-16 swallow + V35-obs-01 (deviasi terdaftar), PASS_REAL lifecycle (butuh host)
G1 / G2 / G3 / G4 / G5 / G6 = evaluator agregat G1–G6 BARU (sessioneval gate) dijalankan pada paket status aktual: G1 NOT_VERIFIED / G2 FAIL / G3 NOT_VERIFIED / G4 FAIL / G5 NOT_VERIFIED / G6 NOT_VERIFIED -> GATE NOT_VERIFIED, exit 2 (evidence/v35/gate-current.json) — konsisten dengan laporan V34 dan BETA_READY=NO
BETA_READY / VPSxxx_LOCKED / BETA_DEPLOYED / PRODUCTION_FINAL = TIDAK (NO-GO) / TERKUNCI / TIDAK / TIDAK
BUKTI PRIMER / PEKERJAAN TERSISA / TINDAKAN OPERATOR YANG BENAR-BENAR DIPERLUKAN = evidence/v35/ (manifest SHA-256 + README reproduksi); lihat §12–13
```

---

## 1. Executive summary

Sesi ini mengeksekusi mandat V35 dari HEAD nyata tanpa menurunkan satu pun acceptance criteria:

1. **Baseline aktual direkam dan diverifikasi ulang** (§2): HEAD `73aa70e`, diff nol, dua run CI pada SHA sama SUKSES — termasuk dua run scale-lab yang dirujuk mandat §4.3 (angka 21,94% dan 13,25% terverifikasi dari log job).
2. **Tiga alat baru dibangun, diuji, dan berjalan** (§3): (a) **evaluator agregat G1–G6** (`sessioneval gate`) dengan keluaran JSON per-syarat, alasan per kegagalan, exit nonzero untuk semua kondisi selain PASS penuh, pengikatan SHA/digest/host/run/izin/manifest/hasil-evaluator-aktual, dan 15+ tes negatif wajib mandat §4.5; (b) **preflight offline nonpublishing** (`internal/preflight` + `cmd/preflight`) dengan peluncur tiruan penghitung panggilan — setiap kasus gagal = nol panggilan; pada realita AUD-44 ia menolak peluncuran client resmi (fail-closed yang benar); (c) **alat pembaca log tersanitasi per-percobaan** (`cmd/attempttimeline`) yang menyusun urutan kandidat → pilihan eksplisit → kontak pertama → koneksi tambahan → fase unggah → finalisasi, membedakan endpoint yang sudah dikenal sebelum kontak pertama dari alamat yang baru digunakan setelah respons server (urutan waktu saja tidak membuktikan sebab), pencocokan dua sisi, dan nilai tak-diketahui eksplisit.
3. **Kampanye diferensial segar terhadap biner acuan ter-pin dijalankan** (§4): OoklaServer 2.11.5.2 (sha256 `f19e5ed2…` diverifikasi driver sebelum start, diambil dari repo induk) vs engine native Go — 10 skenario (S1, E1–E6, D1–D3), data MENTAH per skenario kini tersimpan (`evidence/v35/aud38-campaign/scenarios/*.json`) — menutup celah mandat §4.1 ("data E1–E6/D1–D4 yang sebelumnya hanya diringkas"). Semua skenario inti MATCH kecuali deviasi U-16 terdaftar dan satu observasi terminal baru (V35-obs-01). Satu regresi Go baru ditambahkan (atribusi terlambat + koneksi paralel di bawah cap 15 s).
4. **Scale-lab berpasangan urutan DIBALIK dijalankan** (§5): harness mendapat saklar `-ab-reverse` (fase swarm diukur lebih dulu, settle simetris); dua run berpasangan di sandbox (30 node) + seluruh run pada sumber yang sama dilaporkan bersama (6 run: CI×2, lokal V34×2, lokal V35×2) dengan median, rentang, CPU per MB, dan kondisi runner.
5. **Fleet re-check BLOCKED dari lingkungan eksekusi ini** (§6): seluruh endpoint VPS (3902/443/8080 pada tiga host) tidak dapat dijangkau dari sandbox (egress terbatas; github.com/go.dev terjangkau, VPS tidak). Inventaris 2026-12-19 tetap bukti terakhir; verifikasi aksi operator #1 (residual relay VPS1) tetap di tangan operator. Dinyatakan jujur sebagai keterbatasan akses, bukan kesimpulan mustahil.
6. **Pertanyaan tertulis kepada Ookla disiapkan** (§8, DRAFT — tidak dikirim tanpa mandat).
7. **Matriks lokal penuh HIJAU** (§10) dan **RC tetap tidak dipotong** (signing operator; gate gagal) — BETA_READY = NO-GO, VPSxxx terkunci.

## 2. Baseline (§1 mandat: HEAD, remote, branch, diff, PR, CI, release, izin)

- HEAD `main` = `73aa70e`; branch `v35/web-engine-parity` = `73aa70e` (klaim prompt terverifikasi); branch lain `v23/zero-relay-closure` (efd9014) tidak disentuh.
- Diff `main` sejak `73aa70e` = kosong saat mulai; seluruh pekerjaan sesi ini adalah commit baru di atasnya (aditif; arsip V34 tidak ditimpa).
- CI pada `73aa70e`: run `50532171536` (2026-12-19T19:51Z) dan `50575381759` (2026-12-20T03:24Z), keduanya `ci` SUCCESS (build-test + scale-lab).
- Release: `v1.6.0-beta.2` (2026-12-14) tidak diubah; tag tidak ditambah sesi ini; nomor berikutnya per prosedur `v1.6.0-beta.3`.
- PR: #18 terakhir (merged); tidak ada PR terbuka; tidak ada PR dibuat sesi ini (komit langsung ke main sesuai instruksi operator: "commit, merge, then push — no other branch except main/master").
- Izin aktual: akses repo repo-induk `smahud/SpeedtestServer` (baca — biner acuan terunduh, sha256 terverifikasi `f19e5ed2…`); akses VPS via MCP uaeg TERBLOKIR dari lingkungan ini (§6); kredensial Cloudflare TIDAK digunakan (tidak ada mandat perubahan DNS — dilarang §2 mandat).

## 3. Tiga alat wajib V35 (§2, §3, §4.4–4.5) — dibangun, diuji, dijalankan

### 3.1 Evaluator agregat G1–G6 — `sessioneval gate` (mandat §4.4)

`internal/sessioneval/gate.go` + subcommand `cmd/sessioneval gate -bundle <paket-keputusan.json> [-json out] [-max-age-hours 336] [-target-server-id 75239]`. Desain sesuai mandat: **keluaran JSON dengan alasan per syarat; exit nonzero untuk semua kondisi selain PASS penuh** (0 hanya PASS penuh; 1 NO_GO; 2 NOT_VERIFIED; 3 usage/IO). Setiap baris bukti diikat ke: SHA kandidat, digest per arsitektur (amd64+arm64, bentuk sha256 divalidasi), host fisik (label fisik eksplisit; dua proses satu mesin = SATU host), run, izin operator, manifest terverifikasi, dan **hasil evaluator aktual di disk** (Result JSON `sessioneval judge` — label "PASS" tanpa sesi/hosts di turunkan ulang oleh gerbang: `{"Verdict":"PASS"}` telanjang DITOLAK). UUID eksplisit per attempt: konsisten di dalam satu attempt, sesi berbeda tidak boleh digabung/dipakai ulang (reuse lintas baris dan kontaminasi jendela = pelanggaran). Ambang evaluator wajib DIDEKLARASIKAN dan tidak boleh di bawah lantai kontrak (≥2 host fisik per arah; ≥1.000.000 byte per host). Empat kombinasi §7 (01/12/02/012) wajib tertutup attempt sah non-sintetis dengan set host fisik yang cocok dengan label kombinasi. Bukti kedaluwarsa (evidence_time + max-age) ditolak. Sintetis tidak pernah memenuhi kombinasi. `persisted=true` (terpublikasi) = pelanggaran; nilai hilang/salah-tipe = NOT_VERIFIED. **Tes negatif wajib §4.5 semua terimplementasi** (`gate_test.go`): data kosong, hash berubah, bukti kedaluwarsa/salah-SHA, dua proses satu mesin, pasangan salah, hanya tiga kombinasi, satu arah, probe, failover, transit satu arah (via verdict FAILED + PostWithdrawNewFlows), bukti sintetis, hasil terpublikasi, UUID bercampur (reuse lintas baris + sesi campuran dalam satu jendela), label PASS tanpa bukti (berkas hilang dan berkas "PASS" telanjang), ambang diturunkan/tidak dideklarasikan — ditambah kasus bundle-level (G1/G2/G4/G5/G6). Jalur-bahagia memakai **Result evaluator NYATA** (dipanggil via `sessioneval.Judge`). Semua tes masuk CI (`go test ./internal/... ./cmd/...`).

Eksekusi pada paket status aktual (§11): `GATE NOT_VERIFIED` exit 2 — evidence `v35/gate-current.json`.

### 3.2 Preflight offline nonpublishing — `internal/preflight` (mandat §3)

Pemeriksaan offline SEBELUM peluncuran: (a) target milik proyek, (b) izin operator (record, granted, terbatas, belum kedaluwarsa), (c) profil client asli (versi/platform, digest ter-pin == terukur, unmodified), (d) provenance terverifikasi, (e) **mekanisme nonpublishing RESMI yang berlaku untuk versi+mode persis itu** — bila tidak ada, TOLAK. Nilai `persisted=false` SETELAH run tidak diterima sebagai preflight (anti-pola eksplisit). `GuardedLaunch(req, launcher)` hanya memanggil launcher bila semua lulus. **Peluncur tiruan penghitung panggilan membuktikan nol panggilan pada setiap kasus gagal** (13 kasus uji) dan tepat satu panggilan pada jalur bahagia. Pada realita AUD-44 (client 1.3.0.102, `nonpublishing: none`) preflight MENOLAK — benar secara fail-closed (evidence `v35/preflight-demo-current-reality.txt`). CLI `cmd/preflight` tersedia (exit 0 izinkan / 1 tolak / 3 usage) tanpa melakukan peluncuran apa pun.

### 3.3 Pembaca log tersanitasi per-percobaan — `cmd/attempttimeline` (mandat §2)

`internal/attempttimeline` + CLI + fixture sintetis berlabel (`tests/fixtures/attempttimeline-synthetic-a1.json`). Setiap peristiwa keluaran membawa seluruh bidang wajib mandat: attempt, sumber bukti + posisi rekaman, versi, mode pemilihan, waktu + ketidakpastian jam (unc_ms), tahap, ID server, UUID (null eksplisit bila tak diketahui + alasan), ID hasil, koneksi, host fisik, tujuan, jenis aktivitas, byte unik UL/DL, dan tingkat kepastian (high/medium/low). Urutan yang disusun: kandidat awal → pilihan eksplisit → kontak pertama → koneksi tambahan → fase unggah → finalisasi (download/upload fase terpisah; probe/kontrol/failover/retry terpisah). **Endpoint yang sudah dikenal sebelum kontak pertama dibedakan dari alamat yang baru digunakan setelah respons server**; untuk yang terakhir: urutan waktu saja tidak membuktikan sebab (catatan kausalitas `temporal_order_only`), dan respons yang datang SETELAH koneksi terbentuk tidak mungkin menjadi pemicunya (`response_not_trigger`). Pencocokan dua sisi menggabungkan observasi client+server koneksi yang sama (kedua posisi sumber dipertahankan); satu sisi = penurunan kepastian. Byte per-host unik: sisi server otoritatif, sisi client cross-check, mismatch dilaporkan TIDAK direkonsiliasi. Data mentah arsip sesi lama tidak direkonstruksi sebagai observasi: alat dijalankan pada fixture sintetis berlabel SYNTHETIC dan keluarannya berbanner SYNTHETIC (evidence `v35/attempttimeline-demo-synthetic.json`); celah arsip mentah per-percobaan lintas-host ditandai (§4.6).

## 4. Kampanye diferensial segar — data per skenario E1–E6 & D-series (mandat §4.1)

**Provenance:** biner acuan diunduh dari repo induk `smahud/SpeedtestServer` (`OoklaServer-linux-x86_64`), sha256 **f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a** == pin V34 (2.11.5.2 build 2026-06-04.1737.7d0993d), diverifikasi driver sebelum start; engine kandidat = `internal/native` (data-plane produksi yang di-wire `cmd/speedtestserver`) via harness `tests/differential/cand_native`. Lab loopback; **tidak ada client resmi diluncurkan** (AUD-44). Catatan metodologi jujur: run pertama kampanye menemukan tabrakan UUID antar-skenario pada generator label (E2/D3 sama-sama berjumlah 119 → atribusi bocor antar sesi) — diperbaiki dengan tabel UUID unik per skenario dan run ulang penuh; data run pertama dibuang, bukan diralat.

Hasil (RAW lengkap: `evidence/v35/aud38-campaign/raw.json` + per-skenario `scenarios/*.json`; pemetaan label ke D-series V34: D3-V35 ≈ D4-V34):

| Skenario | Acuan (ter-pin) | Go native | Vonis |
|---|---|---|---|
| S1 handshake | HELLO/GETIP/CAPABILITIES byte-identik (`HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d`; `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS`); SERVERID/UPTIME/PONG dinamis wajar | sama | MATCH |
| E1 idle tanpa byte | tutup 1000,252 ms, eof, 0 sampel | 1001,044 ms, eof | MATCH (dur/4) |
| E2 cap, dur 2000 | tutup 15.012,746 ms, 151 sampel | 15.000,257 ms, 151 sampel | MATCH (~15 s) |
| E3 cap, dur 8000, interval 50→100 | 15.013,423 ms, 151 sampel (b=84498) | 15.000,288 ms, 151 sampel (b=150000) | MATCH (cap; interval di-clamp; b beda = U-16) |
| E4 byte terlambat t=10 s (koneksi paralel) | b tumbuh 34498→134484 (koneksi kedua TIDAK ditelan); cap tetap ~15 s | 100000→200000; cap 15 s | MATCH perilaku; U-16 (beda absolut b) |
| E5 perintah selama stream (PING/UPLOAD_STATS/GETIP) | dibuang senyap; stream lanjut; tutup 15,0 s — **terminal RST** | dibuang senyap; tutup 15,0 s — terminal **eof/FIN** | MATCH semantik; **V35-obs-01** (beda jenis penutupan) |
| E6 koneksi paralel (2 upload) | b kumulatif per-UUID lintas koneksi (134484); koneksi kedua penuh | 200000 | MATCH perilaku; U-16 |
| D1 first-burst + koneksi kedua | burst 200000 → b 134498 (ditelan 65502); koneksi kedua +100000 penuh (234484) | 200000/300000 (tanpa swallow) | U-16 terdaftar (deviasi sengaja tidak direplikasi buatan) |
| D2 UPLOAD kedua koneksi sama | ERROR | ERROR | MATCH |
| D3 chunk kecil pertama (100 B + jeda 500 ms) | b=988 dari 1100 (ditelan 112 ≈ chunk pertama + ~12 lanjutan) | b=1100 | U-16 terdaftar |

- **U-16 diukur segar pada acuan**: swallow first-burst 65502 byte pada burst 200000; 112 byte pada pola chunk-kecil — konsisten dengan karakterisasi V34 (65502–65549; chunk-dependent). Go tetap TIDAK menelan (deviasi terdaftar; replikasi byte-exact lintas chunking mustahil — keputusan V34 dipertahankan).
- **V35-obs-01 (baru, terdaftar)**: pada E5 (perintah dalam-stream hadir) acuan menutup stream pengukuran dengan **RST** sementara Go menutup **bersih (FIN/eof)**; pada E2/E3/E6 keduanya eof. Observasi ini terdaftar sebagai deviasi kecil terbuka untuk analisis lanjutan — tidak diubah tanpa bukti (mengubah semantik penutupan tanpa bukti differential penuh justru menciptakan divergensi baru; §2 mandat: jangan membuat pesan protokol spekulatif).
- **Regresi Go baru**: `TestUploadStatsCapWithLateAndParallelAttribution` (atribusi terlambat t≈5 s dan t≈7 s pada koneksi paralel; stream tetap mengalir, b kumulatif 50000→200000, tutup ~15 s dari mulai stream) — LULUS; mempin jalur produksi atas temuan kampanye (mandat §4.1 "byte terlambat + koneksi paralel di bawah batas 15 detik").
- **Terpisah sesuai mandat**: byte diterima (b kumulatif sesi) vs hasil resmi (tidak ada sesi client — jangan dikampurkan) vs byte statistik — alat attempttimeline menyediakan klasifikasi per jenis aktivitas untuk analisis semacam itu.
- **Celah arsip**: data mentah per-percobaan lintas-host untuk sesi-sesi lama (v15-lab, capture klien) tidak berada dalam repo — ditandai; fixture sintetis dipisah dan berlabel (mandat §2: jangan rekonstruksi data seolah observasi nyata).

## 5. AUD-42 lanjutan — scale-lab berpasangan urutan dibalik (mandat §4.3)

- **Verifikasi log Actions** (dari log job scale-lab, SHA sama 73aa70e): run `50532171536` = baseline 52.613,3 vs swarm 41.070,6 Mbps → **regresi 21,9388%**, CPU 0,24250/0,24079 ms/MB (overhead −0,70%); run `50575381759` = 85.094,0 vs 73.819,8 Mbps → **regresi 13,2492%**, CPU 0,14887/0,15033 (overhead +0,98%). Keduanya `regression_ok_le_5pct: true` (metrik verdict F23 = CPU/byte ≤5%).
- **Saklar baru** `scalelab -ab-reverse`: urutan fase dalam setiap ronde interleaved dibalik (fase SWARM diukur lebih dulu, kemudian baseline; settle 4 s simetris sebelum pengukuran pertama tiap pasangan) — instrumen urutan-saja, tidak mengubah ambang apa pun.
- **Dua run berpasangan di sandbox ini (30 node, beban setara)**: run-1 (normal) = **0,00%** (CPU 0,11492/0,11136, overhead −3,10%); run-2 (dibalik) = **2,247%** (CPU 0,11292/0,11407, overhead +1,02%). Kedua run `SCALE LAB: ALL TARGETS MET`.
- **Seluruh run dilaporkan bersama** (evidence `v35/scale-lab-paired-reversed-2026-12-20.json`; 6 run pada garis sumber yang sama): regresi throughput 0,00–21,94%, **median 6,27%**, rentang penuh dilaporkan; CPU/byte overhead (metrik beban-independen) −3,10%..+2,40%, **median +1,00%**, seluruhnya ≤5% target.
- **Kesimpulan (apa adanya, tanpa ambang baru)**: run urutan-dibalik (2,25%) berada DI DALAM sebaran pasangan lokal normal (0,00–6,49%) → urutan pengukuran BUKAN penjelas sebaran; selisih 21,94% vs 13,25% pada CI 100-node bersifat runner/beban-dependent (penjadwalan runner), konsisten dengan kesimpulan V34. Tidak ada ambang kontrak yang diubah; keputusan ambang tetap milik operator.

## 6. Fleet read-only — BLOCKED dari lingkungan eksekusi ini

Probe read-only via MCP uaeg (VPS0 `speedtest.yapsidarussalam.or.id:3902`, VPS1 `speedtest.lumajangnetworks.my.id:3902`, VPS2 `kudus.an-group.my.id:3902`; DNS resolve benar, mis. VPS1 → 45.126.249.250) GAGAL pada tingkat TCP: seluruh kombinasi host/port (3902, 443, 8080) tertutup dari sandbox ini, sementara egress umum berfungsi (github.com, api.github.com, go.dev terjangkau). Dengan demikian:

- **Verifikasi ulang residual relay VPS1 (aksi operator #1) TIDAK dapat dilakukan dari lingkungan ini** — status penghapusan `STS_DISTRIBUTOR_BACKENDS` tetap TIDAK DIKETAHUI.
- Inventaris read-only 2026-12-19 (V34) tetap bukti historis terakhir (3/3 node sehat beta.2; temuan relay VPS1; cron VPS2; nPerf/ZeroTier; cert controller statis).
- Ini **keterbatasan akses lingkungan eksekusi**, bukan bukti perubahan fleet: laporan mencatat apa adanya; verifikasi berikutnya harus dilakukan operator atau lingkungan berwenang (mandat §3: "Periksa ulang secara baca-saja bila berwenang" — kredensial tersedia tetapi jaringan eksekusi tidak menjangkau).

## 7. Sasaran A — status

Kampanye diferensial V35 menambah bukti primer segar: seluruh 10 skenario MATCH kecuali deviasi terdaftar U-16 dan observasi baru V35-obs-01 (jenis penutupan stream E5: acuan RST vs Go FIN — terbuka, terdaftar, tidak diakali). Matriks tunggal tetap `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md`. Item terbuka TIDAK berubah (BLOCKED host/otorisasi): U-14 (web client resmi), U-15 (Host Tester), U-03, engine terenkripsi, ratifikasi U-16. AUD-10–12 tetap hijau (installer+updater lab ALL PASS sesi ini, termasuk M7–M9 migrasi/backup/penolakan-konfigurasi-lama — `STS_DISTRIBUTOR_BACKENDS` ditolak `CONFIG_INVALID` oleh build baru, teruji `TestValidateNoRelayConfig`).

## 8. Preflight nonpublishing & pertanyaan Ookla (mandat §3)

Preflight offline (§3.2) TIDAK melolakkan realita AUD-44: tanpa mekanisme nonpublishing resmi, peluncuran ditolak — nol panggilan peluncur teruji. **Pertanyaan tertulis kepada Ookla disiapkan** ([evidence/v35/ookla-questions-draft.md](evidence/v35/ookla-questions-draft.md)): nonpublishing sebelum peluncuran; dukungan CLI eksplisit untuk UL/DL multihost dalam satu sesi; kontrol endpoint oleh server termasuk koordinator tanpa payload; kelayakan daemon drop-in independen; rencana perubahan protokol >2.11.5.2. **TIDAK DIKIRIM — menunggu mandat operator.** Dukungan vendor tetap harus dibuktikan fisik (bukan pengganti bukti).

## 9. Keamanan, kepatuhan mandat, deviasi sesi

- **Nol mutasi host/fleet** (akses terblokir pula); nol perubahan DNS/registrasi/kredensial/workload; kredensial Cloudflare TIDAK digunakan sama sekali.
- **Nol kredensial/rahasia di repo/laporan/CI** — bukti tersanitasi; bukti fleet sesi ini hanya berisi data lingkungan eksekusi.
- Eksperimen client resmi TIDAK dijalankan (AUD-36/44); insiden publikasi tidak terulang; kampanye diferensial adalah lab loopback atas sistem sendiri + biner acuan ter-pin (provenance diverifikasi).
- Tidak ada gate CI yang dihapus/dilonggarkan; tidak ada `continue-on-error`; regresi BARU ditambahkan (gate/preflight/timeline/cap-late-paralel); ambang tidak diubah; saklar `-ab-reverse` adalah instrumen urutan pengukuran saja.
- Deviasi tercatat jujur: U-16 tetap (diukur segar); V35-obs-01 baru (terdaftar); kolisi UUID generator kampanye ditemukan dan diperbaiki dengan run ulang penuh (run pertama dibuang); fleet re-check BLOCKED dilaporkan sebagai keterbatasan akses.

## 10. Verifikasi lokal penuh (pohon pra-push)

gofmt bersih; `go build ./...`; `go vet ./...`; unit `./internal/... ./cmd/...` ×1 **PASS** (termasuk paket baru: sessioneval+gate, preflight, attempttimeline, cap-v35); race ×1 **PASS**; e2e daemon suite **PASS**; config parity **ALL PASS**; r15 evaluator-integrity **ALL REJECTIONS HOLD**; NGP-12 probe self-test **ALL PASS**; cross-build amd64+arm64 **OK**; installer+updater lab **ALL PASS** (M1–M9); guest typecheck + vitest **16/16 PASS**; kampanye diferensial 10/10 skenario ×2 engine; scale-lab berpasangan ×2 (normal + reversed) — ALL TARGETS MET; evaluator gerbang dijalankan pada paket aktual (exit 2, jujur).

## 11. Gerbang G1–G6 pada status aktual (mesin yang dapat diperiksa)

Eksekusi `sessioneval gate -bundle evidence/v35/gate-bundle-current.json -json evidence/v35/gate-current.json`:
**G1 NOT_VERIFIED** (insiden publikasi belum terputus kebijakannya; nol baris client bukti — tidak ada sesi resmi) · **G2 FAIL** (item acceptance Sasaran A terbuka: U-03/U-14/U-15/engine-terenkripsi/ratifikasi U-16/V35-obs-01) · **G3 NOT_VERIFIED** (nol attempt; empat kombinasi tidak tertutup) · **G4 FAIL** (resilience = PASS_LAB, bukan PASS penuh; tanpa blocker kode terbuka) · **G5 NOT_VERIFIED** (RC tidak dipotong: digest per-arsitektur & manifest bertanda tangan tidak ada; CI pada exact SHA SUKSES) · **G6 NOT_VERIFIED** (reviewer primary evidence & runbook VPSxxx & penerimaan operator belum). **Overall: NOT_VERIFIED, exit 2** — konsisten dengan V34 dan BETA_READY=NO. Keluaran gerbang tidak memberikan izin deployment otomatis (mandat §8 V34).

## 12. Release engineering

- Nomor rilis berikutnya per prosedur: **v1.6.0-beta.3**; VERSION/daemonVersion sengaja tidak digeser sesi ini (konvensi repo: digeser saat rilis-prep bersama signing ceremony).
- RC **tidak dipotong**: (a) kunci penandatanganan dipegang operator; (b) gate G1/G3/G5/G6 tidak lulus; (c) akses fleet dari lingkungan ini terblokir.
- Runbook upgrade tidak berubah dari V34: **VPS1 wajib menghapus `STS_DISTRIBUTOR_BACKENDS` sebelum upgrade** (build baru menolaknya fail-closed — build baru TIDAK dipasang sesi ini).

## 13. Keputusan operator minimum yang masih diperlukan

1. **(KRITIKAL, belum terverifikasi) Hapus `STS_DISTRIBUTOR_BACKENDS` dari `/opt/speedtestserver-node/.env` VPS1** dan konfirmasikan — verifikasi read-only dari lingkungan berwenang (lingkungan eksekusi ini tidak menjangkau VPS).
2. Keputusan jalur pengujian client resmi (nonpublishing tidak tersedia: terima BLOCKED, tetapkan jalur sah baru, atau setujui pengiriman draft pertanyaan Ookla §8).
3. Review cron pengukuran VPS2, layanan pendamping (nPerf/ZeroTier), instalasi duplikat VPS2, renewal cert controller (lanjutan V34).
4. Keputusan V35-obs-01 (analisis atau ratifikasi deviasi penutupan stream E5).
5. Signing ceremony v1.6.0-beta.3 KETIKA seluruh gate G hijau (saat ini G1/G3/G5/G6 gagal/belum).

## 14. Pekerjaan tersisa spesifik

1. VERIFIED: CI run 50619917697 pada exact SHA 053a8fa = SUCCESS (build-test + scale-lab) — setiap push sesi ini hijau (disiplin CONTRACT §0.5); komit finalisasi dokumentasi ini juga wajib hijau (verifikasi ulang pasca-push-final).
2. Bila akses VPS tersedia (lingkungan berwenang): inventaris read-only ulang + verifikasi aksi #1.
3. Item Sasaran A yang butuh host (U-14/U-15/U-03) menunggu otorisasi.
4. Pantau pasif permukaan bukti baru (config live / versi client / protokol acuan > 2.11.5.2 / platform belum teruji) — tanpa membuka ulang register tanpa bukti material; alat attempttimeline siap dipakai pada log tersanitasi berikutnya.

---

## Lampiran A — pemetaan bidang keluaran attempttimeline ke mandat §2

| Bidang wajib mandat | Bidang keluaran alat |
|---|---|
| attempt | `attempt` (header; tiap event mewarisi konteks) |
| sumber bukti & posisi rekaman | `sources[] = "source@pos"` (dua sisi: kedua posisi) |
| versi & mode pemilihan | `client.version`, `client.selection_mode` |
| waktu & ketidakpastian jam | `t`, `unc_ms` |
| tahap | `phase` (candidates/selection/first_contact/in_session/download_phase/upload_phase/failover_retry/finalization) |
| ID server | `client.server_id` (75239) |
| UUID | `uuid` (null eksplisit + daftar `unknowns` bila absen) |
| ID hasil | `client.result_id` |
| koneksi | `conn` |
| host fisik | `host` |
| tujuan | `dst` |
| jenis aktivitas | `activity` (probe/control/response/measurement_dl/measurement_ul/stats/failover/retry/discovery/finalization) |
| byte unik UL/DL | `dl_bytes`/`ul_bytes` per event; `per_host_bytes` unik (server otoritatif, mismatch dilaporkan) |
| tingkat kepastian | `confidence` (high/medium/low) |
| endpoint dikenal pra-kontak vs pasca-respons | `known_before_contact`, `causality_note`, `endpoint_chain.addresses[]` |
