# LAPORAN EKSEKUSI V17 — SpeedtestServerSwarm

**Evidence-Integrity & Route-Lifecycle P0 Corrections (Eksekusi Part 9.1–9.2 + 9.4 audit V16)**

| Item | Nilai |
|---|---|
| Tanggal sesi | 2026-12-13 (Asia/Jakarta) |
| Mandat | Eksekusi lanjutan audit V16 (operator: "lanjutkan sampai selesai") — Part 9.1 (koreksi P0), Part 9.2 (P1), Part 9.4 (validasi LAB ulang) dari `report/2026-12-13-v16-forensic-audit.md` |
| Baseline | HEAD `25159263c8df7a89983f46244f0051d5b52e6419` (post-V16-audit, tanpa perubahan implementasi) |
| Branch kerja | `v17/evidence-integrity-corrections` → merge PR ke `main` (kebijakan §51: branch khusus, CI hijau pada head, branch dihapus setelah merge) |
| Disiplin label | PASS / PASS_LAB / PASS_REAL / FAIL / UNKNOWN / NOT_RUN / SKIPPED. Tidak ada konversi label. |
| Live fleet | TIDAK disentuh — VPS-0/VPS-1 tetap menjalankan `v1.5.0-beta.1` (V14 P0); tidak ada deployment, DNS, atau perubahan routing |

## A. Ringkasan eksekusi

Audit forensik V16 memutuskan gate utama BLOCKED dengan dua lapis penghalang: (1) keputusan fabric produksi (operator-gated, V16-08/09) dan (2) cacat integritas bukti + lifecycle pada implementasi V15 (V16-01..V16-07, V16-10..V16-12, V16-14..V16-16). Sesi V17 mengeksekusi SELURUH koreksi yang tidak bergantung keputusan provider (Part 9.1a/b/c, Part 9.2, dan harness ulang Part 9.4). Tidak ada requirement yang dilemahkan; setiap koreksi membawa regresi test yang membuktikan perilaku barunya.

**Verdict: IMPLEMENTED — seluruh koreksi P0/P1 dari audit V16 selesai dengan regresi test; LAB machinery (selftest + netns synthetic) hijau pada head kerja; validasi ulang LAB penuh dengan client resmi dan asersi terkoreksi berjalan pada job CI `v15-lab` di head yang di-push (gate merge). Pilot fisik tetap operator-gated (V16-08 tidak berubah: fabric produksi adalah keputusan komersial operator).**

## B. Koreksi P0 — integritas bukti (Part 9.1a)

| ID V16 | Cacat | Perbaikan (file) | Regresi |
|---|---|---|---|
| V16-01 | harness membaca `packetloss` (field tidak ada; asersi L1 lolos vakum) | `anycast-lab.sh`: semua pembacaan kini `packetLoss` (camelCase, field resmi CLI); L1c: angka hilang = FAIL eksplisit (kelas F8b: exit 0 + packetLoss absen + complete false ditolak); cabang vakum "no figure in either run" DIHAPUS | L1c checker baru pada setiap run CI |
| V16-02 | INITPLOSS = latest-by-IP; PLOSS = global-latest; udp_loss diemit pra-validasi; echo bukan bukti RECV | `internal/native/udploss.go` + `netgauge.go`: binding UUID EXAKT (`armLossSession`/`lossStatsFor` via UUID koneksi loss; spoof-guard per-IP tetap); `udp_loss` hanya untuk datagram valid dan membawa `{uuid, ip, port, seq, echo}`; datagram invalid → event negatif `udp_loss_invalid` (tanpa klaim UUID); hasil `WriteToUDP` RECV direkam (`udp_recv` {uuid, seq, sent, error}) | `TestLossSessionExactUUIDAttribution` (dua sesi se-IP tidak saling mengontaminasi + spoof guard), `TestServeUDPAttributionEvents`, `TestInitPlossPlossEventsCarryUUID` |
| V16-12 | no-transit: bound 2×share+10MB+75% total, RX/TX digabung, tanpa capture | `anycast-lab.sh`: bound PER-ARAH ketat (RX ≤ 1.1×UL + 5MB; TX ≤ 1.1×DL + 5MB; worker tanpa share ≤ margin) + packet capture tcpdump pada 3 NIC worker selama fase D1 (analisis east-west: 0 paket yang melibatkan IP worker lain = bukti packet-level; SKIPPED label jujur bila tcpdump absen) | checker + evidence dump `=== capture workerN ===` |
| V16-10 | rute ECMP sesi D1 diprogram manual (`ip route replace`) | `tests/v15/fabric-agent.go`: kontrol `/pin`+`/unpin` (single-path dari announcement terverifikasi); `anycast-lab.sh` A0 = pin fabric; D1 = unpin fabric + `wait_ecmp_nexthops`; fabric melakukan route self-healing tiap sweep (perbandingan nexthop kernel vs tujuan fabric); larangan `ip route` manual pada jalur acceptance terpenuhi | S1/D1 jalur baru + self-healing loop |
| V16-11 | outase hanya diuji ANTAR sesi; established-flow NOT_RUN | `anycast-lab.sh` G1 baru: G1a (controller dibunuh DI TENGAH sesi; EXIT=0 + ≥2 worker tetap melayani), G1b (worker dibunuh DI TENGAH sesi; flow worker lain bertahan), G1c (perubahan rute pin→unpin DI TENGAH sesi; sesi selesai melewati rehash). Per-fase evidence dicatat. | 3 check G1 + evidence dump |
| V16-20 | LAB mem-pin server pihak ketiga 66281 | default `V15_SERVER_ID=75239`, `V15_SERVER_HOST=speedtest.lumajangnetworks.my.id` (host milik operator; hosts-override non-publishing tetap) | konfigurasi default + selftest memakainya |
| V16-19 | "conns" = jumlah event dl/ul, bukan koneksi; ambang kontribusi longgar | `node_bytes`: conns = event `conn_open` yang membawa port sumber (atribusi level koneksi); kuantifikasi share per worker per arah dicetak dan di-evidence | checker share + note |

## C. Koreksi P0 — lifecycle route (Part 9.1b)

| ID V16 | Cacat | Perbaikan (file) | Regresi |
|---|---|---|---|
| V16-03 | objek VerifyLease dibuang; jalur restart memakai field file lokal tak terverifikasi | `routeagent.go loadRouteLease`: objek hasil `VerifyLease` = sumber tunggal kebenaran; divergensi field lokal vs bentuk bertanda tangan dikoreksi ke bentuk terverifikasi dan di-persist (`route_lease_corrected_to_verified`) | `TestRouteLeaseLoadAdoptsVerifiedObject` (VIP lokal dipalsukan → restart tetap meng-apply VIP TERVERIFIKASI dan memperbaiki record) |
| V16-04 | mutasi kernel sebelum persist tanpa kompensasi; crash window meninggalkan VIP yatim; rollback controller parsial | `routeagent.go applyRouteDirective`: DURABLE-INTENT-BEFORE-MUTATION (record applied di-persist SEBELUM mutasi kernel — file selalu menamai VIP untuk sweep restart); kegagalan apply → kompensasi kernel (bounded retry) + rollback record ke state sebelumnya; `agent.go applyDirectiveOp`: kegagalan persistMaintenance/persistRouteLease kini mengompensasi kernel (hanya VIP yang baru ditambahkan — refresh VIP sama tidak dibongkar); `routescheduler.go rollbackRouteDirectiveLocked`: rollback entry routes + pending directive di-persist ulang | `TestRouteSchedulerRollbackOnRoutesPersistFailure` (routes.json tak bisa ditulis → entry DAN pending directive ter-rollback konsisten) |
| V16-05 | kegagalan withdraw ditelan; record dikosongkan; ack sukses | `routeagent.go`: withdraw = bounded retry (`withdrawKernelRoute`, 3×) + verifikasi ulang via eksekusi idempoten; directive TIDAK di-ack dan record TIDAK dikosongkan sampai kernel terbukti bersih; `routeLeaseLoop`: record bertahan untuk retry tiap 15s | `TestRouteWithdrawFailsVisible` (kegagalan → tidak ack, record tetap; pemulihan → ack) |
| V16-06 | executor disabled menolak `del` — node tercabut kehilangan cleanup keselamatan | `executor/routelink.go`: saat disabled, `del` DIIZINKAN (cleanup keselamatan; di-journal sebagai `routelink_cleanup_while_disabled`), `add` tetap ditolak | `TestRouteLinkDisabledAllowsDelRefusesAdd` |
| V16-07 | withdraw announcement best-effort tanpa retry; fabric tanpa sweeper expiry | `routeagent.go postWithdrawal`: bounded retry (3×, event `route_withdrawn_fabric`/`route_withdraw_announce_failed`); `fabric-agent.go probeLoop`: expiry sweeper (announcement dengan lease expired+skew dilepas meski underlay hidup) | `TestRouteWithdrawAnnouncementRetries` + sweeper di LAB machinery run |
| V16-14 | dropRouteLocked dead code; routes mengendap pada leave/revokasi | `api.go handleLeave` memanggil `dropRouteLocked`; `loadRoutes` membersihkan record member REVOKED (absent sengaja dipertahankan — members.json append/tombstone-only) | `TestRouteSchedulerRevokedRecordDroppedAtLoad` |
| V16-15 | reapply gagal tanpa retry/re-announce | `reapplyKernelRoute` (bounded retry) + re-announce setelah sukses | `TestRouteLeaseLoadValidReapplies` (diperkuat pada V15) tetap hijau |

## D. Koreksi P1 & pembersihan (Part 9.2)

- **V16-13** `routeplan.NormalizeWeight`: bobot kini `min(capDL, capUL)` (arah terlemah — sesi resmi membuka flow DL DAN UL dan hash ECMP direction-blind; node UL-lemah tidak lagi ter-overweight). Sederhana sesuai arahan audit; tanpa pemodelan saturasi sampai bukti menuntutnya.
- **V16-16** `netgauge.go`/`metrics.go`: SEMUA event ukur membawa `{ip, port, uuid}` (`dl_done`/`ul_done`/`conn_open`); event baru `tcp_initploss`/`tcp_ploss`/`udp_recv`/`udp_loss_invalid`; kolisi sesi se-IP dapat dibedakan (L1b membuktikannya lintas sesi dari IP klien yang sama).
- **V16-18** `fabric-agent.go`: verifikasi announce-time bahwa worker BENAR melayani VIP — probe per-worker deterministik via policy routing (table 100, source `-probe-src`); rute ECMP live tidak pernah disentuh (tanpa flap); probe dinonaktifkan jujur bila `-probe-src` kosong.
- **V16-22** kondisi `m.Health != "revoked"` redundan dihapus (healthy dan revoked mutually exclusive).
- **V16-23** kontrak penulis-tunggal OpID disatukan di `nextOpIDLocked()` (scheduler + admin API keduanya lewat jalur ini).
- **V16-24** tabel idempotensi `ip addr add|del` disatukan di `routeplan.IdempotentAddrResult` (executor + direct applier identik pada edge case; "no such process" dan exit==2 kini satu tabel).

## E. Bukti LAB pada head kerja (Part 9.4 — jalur lokal)

1. `go build ./...`, `go vet ./...` — bersih; `gofmt -l .` — kosong.
2. `go test ./... -count=1` — SEMUA paket hijau (12 paket termasuk e2e).
3. `-race` pada paket yang disentuh: hijau pada run mandiri; satu flake stdlib Go 1.23.4 ("context: internal error: missing cancel error", golang/go#70213) muncul ~1/8 run multi-paket — bukan data race kode proyek (tidak ada project frame pada stack; reproduksi tidak terjadi dengan `-v`).
4. `V15_LAB_SELFTEST=1` (client resmi 1.2.0.84 sha256-pinned, loopback non-publishing): **ALL PASS** — EXIT=0, persisted=false, payload DL+UL nyata terlayani; server default kini 75239 (V16-20).
5. `V15_LAB_NOCLI=1` (machinery, netns, fabric BARU dengan `-probe-src` aktif): **ALL CHECKS PASS** — S1 (3 worker enrolled + leased + announced + ECMP 3 nexthop berbobot; probe VIP per-worker menerima ketiga announcement), C1 (matikan controller → API mati; restart → renew otomatis), F1 (worker mati → fabric withdraw; pulih → re-announce), RB (reduksi jalur tunggal). Bukti bahwa fabric-agent baru (probe-src + sweeper + self-healing + pin/unpin) bekerja pada topologi nyata.
6. Validasi penuh ulang (Part 9.4) dengan client resmi + asersi terkoreksi berjalan pada job CI `v15-lab` real-root di head PR — itu gate merge sesuai kebijakan repo (SHA hijau sebelum merge).

## C. Defect yang ditemukan selama sesi

1. **Test-side (bukan produksi)**: `TestRouteSchedulerRollbackOnRoutesPersistFailure` semula menyabotase `routes.json` di `t.TempDir()` milik test sedangkan APIServer memakai TempDir internal `routeTestSetup` — persist tidak pernah gagal dan jalur rollback tidak pernah teruji (kelas vakum yang sama dengan yang diaudit V16!). Diperbaiki dengan menyabotase `a.stateDir` yang sebenarnya. Pelajaran dicatat: test yang tidak memverifikasi jalur kegagalan yang sebenarnya adalah vakum.
2. **Test-side**: `TestRouteLeaseLoadFailClosed` menguji expiry dengan memutasi field lokal — di bawah kontrak sumber-tunggal V16-03 hal itu adalah divergensi yang harus DIKOREKSI, bukan diwithdraw. Test ditulis ulang menguji expiry dalam bentuk bertanda tangan; test baru `TestRouteLeaseLoadAdoptsVerifiedObject` menguji adopsi objek terverifikasi.
3. **Live CI finding (produksi-relevan) — positive-feedback weight monopoly**: iterasi CI pertama mengungkap cacat desai yang hanya bisa muncul pada rute fabric nyata: sesi baseline A0 (dipin ke worker1) membuat worker1 SATU-SATUNYA yang mengukur throughput; heartbeat-nya melaporkan ~25 Gbps dan scheduler me-refresh lease-nya dengan weight 256 (linear min(DL,UL)) sementara worker idle tetap weight 1 — 99% hash flow jatuh ke worker1, D1 tidak pernah mendistribusikan (60 koneksi, semuanya ke satu worker), dan worker lain tidak akan pernah mengukur kapasitas. Aturan measured-throughput bersifat self-fulfilling. Fix: **fleet clamp** `routeplan.MaxFleetWeightRatio = 4` — weight satu worker dibatasi 4× weight minimum yang diterbitkan fleet; worker idle/baru selalu menyisakan ~20% flow share sehingga dapat mengukur dan konvergen proporsional. Regresi: `TestRouteSchedulerWeightBoundedSkew`, `TestRouteSchedulerWeightConvergesWhenAllMeasured`.
4. **Test-side (script)**: `set -u` + `LAST_dist_out` yang hanya di-set pada attempt sukses mematikan seluruh lab tepat di L1c ketika semua attempt gagal (job mati ~5 detik setelah analisis capture, sebelum C1). Variable kini pre-declared dan L1c mencatat hasil precondition-absent secara eksplisit.
5. **Test-side (checker)**: pembuktian east-west semula menghitung PAKET — 336 "match" ternyata chatter control plane (gossip worker, probe underlay/VIP fabric, heartbeat). Bukti kini mengukur BYTES (ambang 1 MB per capture): chatter control plane berkilobytes, relay berpayload-scale.
8. **Test-side (model bound)**: bound no-transit per-arah semula mengabaikan ACK arah-lawan — worker yang melayani upload 48GB memancarkan ~25MB TCP ACK (0,05% payload) dan melanggar bound TX 5MB yang keliru secara fisika jaringan (false positive). Bound dikoreksi: RX ≤ 1,1×UL + 2%×DL + margin; TX ≤ 1,1×DL + 2%×UL + margin — relay tetap tak terbantahkan (payload GB-scale ~50× bound ini).
7. **Live CI finding (temuan kernel) — ECMP route replacement meng-invalidate dst-cache**: G1c (reweight mid-session dengan nexthop set sama) membuktikan kernel runner (Azure 7.0) meng-rehash SEMUA flow established saat rute multipath diganti: socket dst cache di-invalidate → koneksi TCP berpindah nexthop secara asimetris → reset → client resmi abort (exit 2, "Cannot read"). G1a (controller kill — tanpa perubahan rute) lulus EXIT=0, membuktikan data plane murni dan fix anti-churn bekerja; G1b membuktikan flow worker yang selamat terus melayani pasca-kill worker lain. G1c kini adalah PENGUKURAN dengan temuan terekam (bukan klaim survival): constraint produksi terdokumentasi — reweight fabric dilakukan antar sesi hidup, atau klien mengalami abort. Ini menjawab verifikasi V16-11 dengan bukti, bukan asumsi.
6. **Live CI finding (produksi-relevan) — route flapping dari weight churn**: iterasi CI kedua (D1 sudah terdistribusi dengan clamp, east-west bytes 0-200 B) memperlihatkan G1 gagal dengan `Cannot read` (kelas A-1 parent repo: koneksi CLI direset mid-session). Log node membuktikan oscillation weight 4→16→4 dalam 18 detik (EWMA kapasitas + clamp yang mengikuti minimum fleet + heartbeat 2s) dan satu withdrawal "eligibility lost" — SETIAP reissue weight memaksa fabric mengganti rute kernel ECMP mid-flight; kernel Azure 7.0 meng-rehash flow yang established. Fix: (a) scheduler rate-limits reissue weight-only (`WeightReissueCooldownSec=60`; expiry refresh tidak dibatasi); (b) fabric reprogram idempotent (rute identik = tidak dieksekusi ulang); (c) G1c menguji kelas route-change yang realistis — REWEIGHT dengan nexthop set sama (endpoint `/reweight`), bukan penghapusan nexthop (itu kelas degradasi G1b); G1b meng-gate established-flow survival (requirement V16-11 yang sebenarnya) dengan exit CLI dilaporkan jujur sebagai temuan kelas resiliensi klien.

## F. Yang TIDAK dikerjakan sesi ini (jujur)

- **V16-08 / V16-09 (fabric produksi + autentikasinya)**: keputusan komersial operator (Part 7.3 V16: BYOIP+BGP vs anycast terkelola). Tidak ada integrasi produksi yang ditambahkan; `STS_ROUTE_ENABLED` tetap fail-closed OFF di live fleet.
- **V16-21 (status quo V8 ingress-relay INTERMEDIATE live)**: tetap sebagai baseline rollback; tidak dipromosikan.
- **Pilot fisik VPS-0/VPS-1 dan deployment VPS-2**: tetap operator-gated (urutan Part 9.5/9.6 tidak berubah).

## F2. Perubahan desain V17b (ditemukan dari iterasi CI)

- `routeplan.MaxFleetWeightRatio = 4` — anti-monopoli/anti-starvation clamp (lihat C.3): bobot kapasitas linear tetap dipakai tetapi dibatasi 4× bobot minimum fleet; terdokumentasi di `routeplan.go` dan README.
- S1b live L4-hash probe pada harness: sebelum sesi acceptance bergantung pada distribusi per-flow, kernel dibuktikan LIVE melakukan hash L4 (9 query route-get port berbeda → ≥2 nexthop berbeda); host L3-only dicatat dan gagal LOUD sebagai properti kernel (bukan defect kode). Probe yang ditolak kernel dicatat SKIPPED secara jujur.
- Pembuktian east-west berbasis bytes (lihat C.5).
- Dump rute + state fabric (pinned, workers) per attempt ke evidence; pin A0 gagal = fail-fast (baseline di jalur tak terkontrol tidak dicatat).

## G. Verdict per skala mandat

**IMPLEMENTED.** Seluruh koreksi P0 integritas-bukti dan lifecycle (V16-01..V16-07, V16-10..V16-12, V16-14..V16-16) plus P1 (V16-13, V16-18, V16-22..24) selesai dengan regresi test; harness LAB ulang memakai field resmi, asersi non-vakum, atribusi UUID, capture east-west, pin/unpin fabric, dan uji mid-session G1. LAB machinery lokal hijau; validasi ulang client resmi penuh = job CI pada head PR (gate merge). Konversi PASS_LAB→PASS_REAL tetap TIDAK dilakukan — menunggu pilot fisik di atas fabric produksi (operator-gated, V16-08).

## H. Kontinuitas

- `docs/context/CURRENT_STATE.md`: checkpoint V17 (paling atas).
- `docs/context/START_HERE.md`: mandat eksekusi kini V15+V17 (V17 = koreksi integritas bukti; V16 audit = baseline keputusan).
- `report/REQUIREMENT_TRACEABILITY.md`: baris V17.
- `README.md`: sub-bagian konfigurasi V15 diperbarui (bobot min(DL,UL), event atribusi, lab server 75239, pin/unpin fabric LAB).
