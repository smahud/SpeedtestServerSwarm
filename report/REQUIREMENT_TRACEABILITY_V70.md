# REQUIREMENT TRACEABILITY V70

Menelusuri kerja sesi V70 (baseline 20c101f → 6308a1d) ke dokumen LOCKED
`docs/context/OPERATOR_DECISION_ADDENDUM_2027-01-01_V70_WORK_PLAN_LOCK.md`.
Status memakai kanon: IMPLEMENTED / PASS_LAB / PASS_INFRA / PASS_REAL /
FAIL / NOT_RUN / BLOCKED.

## P0.1 — Preserve & reconcile measurement evidence

| Persyaratan locked | Status | Bukti |
|---|---|---|
| Klasifikasi C-3' DSR = reference research (bukan produksi) | DIPERTAHANKAN | V69_NATIVE_CLI_DISCOVERY §2; tak ada aktivasi |
| 952 Mbps stand-in = LAB, bukan acceptance official | DIPERTAHANKAN | idem §2 (rekonsiliasi laporan operator 02a2ee6) |
| V64 = cross-host observation, bukan multi-node PASS_REAL | DIPERTAHANKAN | idem |
| Web 307 evidence historis dipertahankan | YA | g3 evidence di main + repro baru (P0.3) |
| Negative results scoped (multi-A, pinned-IP UL) | DIPERTAHANKAN | idem §5 ledger |
| Tidak membuka ulang mekanisme gagal tanpa hipotesis material baru | DIPATUHI | sesi ini tidak mengulang; WS-UL dapat pengamatan baru (sockets ke node non-dispatcher di client.json repro) sebagai kandidat riset lanjutan |

## P0.2 — Native measurement breakthrough

| Persyaratan | Status | Bukti |
|---|---|---|
| Analisis lifecycle full | Dilanjutkan via jalur web (CLI = negative-by-binary tanpa hipotesis baru) | V70_EXECUTION §P0.1/P0.2 |
| Tidak membuat field protokol palsu | DIPATUHI | tidak ada perubahan protokol wire selain attest opsional wire-compatible |
| Prasyarat eksternal didokumentasikan spesifik | YA | CLI-native butuh dukungan platform (field alamat); K2–K5 operator |

## P0.3 — Web 307 product candidate

| Persyaratan | Status | Bukti |
|---|---|---|
| Reproduksi dari clean source | **PASS_LAB (2 engine)** | evidence/v70/web-307-clean-repro: clone SHA 6308a1d; chromium 153 + firefox 155; base FAILED benar; 01 & 012 PASS multi-node DL+UL; relay 0; atribusi ~100% |
| S1–S8 sesuai otorisasi | SEBAGIAN: reproduksi + akuntansi byte per-node (metrics jsonl) + nonpublishing (www.log save-requests) + negatif kontrol — S sisanya (signed delegation produksi, worker qualification wiring) = antrean (butuh K2–K5) |  |
| HTTP/2/ALPN V21 parity tidak diubah | DIPATUHI | tidak ada perubahan TLS/ALPN |
| Tidak menganggap UA emulation = engine asli | DIPATUHI | hanya chromium/firefox asli yang direpro; Edge/Safari/mobile = BLOCKED_TEST_VANTAGE | 

## P0.4 — Session registry & scheduler correction

| Persyaratan | Status | Bukti |
|---|---|---|
| Hitung concurrent payload DL/UL nyata | **IMPLEMENTED** | sessions.go ActiveDL/UL; test Directions |
| Completion/interruption/close, idle = safety | **IMPLEMENTED** | DoneGrace 15s; test CompletionGrace/InterruptedEndsLeg |
| PING/handshake dikecualikan | **IMPLEMENTED** | TouchControl; test ControlOnlyNeverCounts + TouchedByLanes (HI/PING tidak dihitung) |
| GC periodik, bounded, race-safe | **IMPLEMENTED** | sweeper 30s diikat lifecycle; MaxTrackedSessions; test BoundedEviction |
| Telemetry diverifikasi sebelum mutasi state | **IMPLEMENTED** | msess2 attest verify (forge = refused + counter, nilai lama dipertahankan); test AttestV2 |
| Kapasitas ≠ utilization | **IMPLEMENTED (V70-2, f6d95b6)** | peak-follower estimasi link (link_capacity_dl/ul, out-of-Binder wire-compat) + bobot lease = HEADROOM (inversi diperbaiki: NormalizeHeadroom) + kaki headroom workerqual PASS-dengan-nilai; test penuh |

## P0.5 — Extend entropy lab

| Persyaratan | Status | Bukti |
|---|---|---|
| Jangan buang V69 | DIPATUHI | tests/entropy-lab sama, diperluas |
| Run dir unik, SHA/digest, raw probe, IPv6 verdict, counter delta+ISP, teardown terjamin, fault throughput diukur | **SEMUA IMPLEMENTED** | lab.py + evidence/v70/entropy-lab (19 run, 256/256, COVERAGE.md) |
| L3/NAT bila vantage tersedia | BLOCKED_TEST_VANTAGE (sandbox tanpa nftables/ip_forward) — runner siap, dicatat jujur | README lab + V70_EXECUTION |
| Skala 3/10/20/50/100 + fault + shared-ISP + concurrency | **PASS_INFRA** (240+16 node-run) | COVERAGE.md |

## P0.6 — Native WG under entropy

| Persyaratan | Status | Bukti |
|---|---|---|
| Daemon nyata + consent/enrollment + signed membership pada profil heterogen bershape | **PASS_LAB skala 20** | daemon-s20-ctrl: 20/20 reachable, 20 enrolled (agent_state), 21 members di members.json; overlay wg_started per node |
| Verifikasi TCP 8080 eksternal + UDP bound | YA (verify per-run; UDP-bound in-ns) |  |
| Outage/restart resilience | **PASS_LAB (V70-2)** | wg-resilience.py (evidence entropy-lab/wg-resilience-s5-*): serving 5/5 saat controller mati; deteksi 50 dtk → pending; re-enroll 30 dtk; node-restart identitas durable tanpa duplikat |
| In-tunnel RPC / roaming / mixed-version / WGR3 | NOT_RUN (antrean lanjutan; infrastruktur siap) | — |
| Tidak ada bulk measurement via WG | DIPERTAHANKAN (desain koordinasi-saja; tidak ada jalur payload baru) | |

## P0.7 — Evidence & harness integrity

| Persyaratan | Status |
|---|---|
| Fail-closed, no masking | IMPLEMENTED (run_error + traceback terekam; teardown finally) |
| Stale binary reuse | tertutup (digest per-run + rebuild-if-newer) |
| Evidence mixing | tertutup (run dir unik) |
| Unsafe legacy launcher | run-netns.sh V69 = murni netns tanpa platform contact (sudah); tidak ada jalur lisensi aktif |
| Sensitive history | audit V69 dipertahankan; tidak ada penambahan kredensial sesi ini (cli-config tetap placeholder) |

## Gate G1–G6 (definisi kanonis, tak berubah)

G1 P · G2 P · **G3 FAIL** (PASS_LAB web dua-engine bukan PASS_REAL; K2–K5 + fleet fisik belum) · G4 P · G5 P (CI diverifikasi pada SHA akhir) · G6 NOT_VERIFIED · **BETA_READY NO**.


## Addendum V70-2 (f6d95b6) — status antrean V70-1

- ~~CapacityDL/UL terpisah dari utilization~~ — **SELESAI** (headroom).
- OH-5 (WS-UL non-dispatcher) — **DITUTUP dengan bukti**: WS ekstra ke
  server non-terpilih muncul juga pada kontrol negatif base dengan 0 byte
  → probe pemilihan server, bukan jalur payload (register V70 addendum).
- WG in-tunnel RPC / roaming / mixed-version / WGR3 matrix — antrean
  berikutnya (infrastruktur lab siap).

---

## Addendum V70-3 (Phase 3, 2027-01-01) — register F70-01..F70-25: verifikasi & closure

Setiap temuan diverifikasi terhadap SOURCE aktual di HEAD `96f4583`
(3 sub-auditur independen untuk kelompok web/httpapi, entropy-lab, WG/CLI;
verifikasi utama pada baris sumber). Status CLOSED hanya dengan bukti
kode + regression test; koreksi yang eksekusinya butuh vantage netns
dilabel IMPLEMENTED (verifikasi eksekusi tertunda — sandbox tanpa netns).

| ID | Verifikasi @96f4583 | Koreksi Phase 3 | Status |
|---|---|---|---|
| F70-01 completion timestamp-based | OPEN (sessions.go hanya timestamp) | exact in-flight connDL/connUL + completion = semua koneksi arah selesai (+grace anti-flicker terbatas) | **CLOSED** (kode+test) |
| F70-02 paralel tak exact | OPEN | PayloadBegin/End di lane TCP+WS+HTTP; ActiveConnections/SnapshotDetail | **CLOSED** (kode+test) |
| F70-03 activity pra-validasi | OPEN (httpapi.go:398-413; netgauge dispatch top) | touch post-validasi semua lane; Options.SessionPayload baru | **CLOSED** (kode+test) |
| F70-04 eviction full-scan | OPEN | admission-order list O(1) + overflow-GC rate-limited + refuse-when-all-active | **CLOSED** (kode+test) |
| F70-05 freshness arah tak terpisah | OPEN | kaki session_load workerqual arah-spesifik (ActiveSessionsDL/UL) | **CLOSED** (kode+test; interpretasi: qualification arah-spesifik — timestamps per arah telah ada) |
| F70-06 LinkCapacity tanpa attest | OPEN (direkam un-attested) | attest "lcap2" (sign+verify+bounds; legacy tak direkam; forge→counter) | **CLOSED** (kode+test) |
| F70-07 UNKNOWN arah → PASS | OPEN (kondisi `\|\|`) | headroom arah-spesifik; tak meminjam bukti arah lain | **CLOSED** (kode+test) |
| F70-08 headroom 0 eligible | OPEN | KNOWN-EXHAUSTED = FAIL (beda dari UNKNOWN) | **CLOSED** (kode+test) |
| F70-09 peak tanpa freshness/uncertainty | OPEN | corroboration per arah + link_observed_dl/ul + STALE→UNKNOWN + bahasa lower-bound | **CLOSED** (kode+test) |
| F70-10 weight compression | OPEN (MaxWeightBounded=4) | bound beku dipertahankan (§7.6); diferensiasi via admission evidence + WeightDL/UL signed true-value | **CLOSED** (sesuai §11.6 — admission sebelum normalisasi; bound tidak diubah) |
| F70-11 formula agregat lama | OPEN (bukti: 112,33 vs 8,0 Mbps = 14×) | aggregate_goodput = bytes×8/common-window; sum-of-rates bernama benar; per-client exit/elapsed; rundir | **IMPLEMENTED** (verifikasi eksekusi: vantage/CI) |
| F70-12 counter UNAVAILABLE | OPEN (sysfs tak netns-aware) | semua bacaan /proc/net/dev + nsenter; UNAVAILABLE tetap UNAVAILABLE | **IMPLEMENTED** (verifikasi eksekusi: vantage/CI) |
| F70-13 node ISP tanpa counter | OPEN | node isp-attach (r%d) + uplink dua sisi (ua/ub) + sisi parent tiap link | **IMPLEMENTED** (verifikasi eksekusi: vantage/CI) |
| F70-14 IPv6 tak konsisten | OPEN | predikat kanonis result_ok() di semua lapisan + v6_probed/ok terekam & teragregasi | **IMPLEMENTED** (verifikasi eksekusi: vantage/CI) |
| F70-15 runner masking | OPEN (pipe+`\|\| true`; lab.py exit 0) | set -euo pipefail + PIPESTATUS + FAIL-exit-1; lab.py run_error→sys.exit(1) | **IMPLEMENTED** (kode; bash -n OK) |
| F70-16 wan kosong → zero-relay | OPEN (PASS dengan wan `{}`) | wan_available/wan_relay_verification UNKNOWN; tabel UNKNOWN; summary historis diregenerasi (raw utuh) | **CLOSED** (smoke-test pada evidence committed) |
| F70-17 S1–S7 | OPEN (lab-only; unsigned; hardcode) | fondasi S1 wiring produk (SessionPayload + post-validasi); S2–S7 antrean K2–K5 | **OPEN (partial)** |
| F70-18 RPC WG under entropy | OPEN (NOT_RUN) | overlay survey per fase (handshake fresh + rtt_ewma_ms≥0 sampled; lazy OK) | **IMPLEMENTED** (verifikasi eksekusi: vantage netns) |
| F70-19 restart stale state | OPEN (bukti: took_s 0.0 pre-kill) | wait_enrolled(after_t) + re_enrolled_fresh_after_restart + freshness_rule | **IMPLEMENTED** (verifikasi eksekusi: vantage netns) |
| F70-20 legacy runner | run.sh OPEN / run-netns CLOSED | run.sh menolak default (exit 3) tanpa acknowledgment eksplisit real-egress | **CLOSED** (default-refuse; lane eksplisit utk operator) |
| F70-21 persisted missing = false | OPEN (kedua runner) | `"persisted" in res and res["persisted"] is False` (missing = REFUSED) | **CLOSED** (kode) |
| F70-22 routed/NAT coverage | OPEN | status BLOCKED_TEST_VANTAGE machine-visible di coverage.json | **OPEN** (butuh vantage otorisasi — P0.5) |
| F70-23 concurrent benefit | OPEN | — (butuh mekanisme compliant; bench kini formula-benar) | **OPEN** |
| F70-24 native CLI DL/UL | OPEN (negative-by-binary) | tidak dibuka ulang (locked §P0.2: tanpa hipotesis material baru); watch tetap jalur deteksi | **OPEN** (eksternal) |
| F70-25 real-fleet acceptance | OPEN | gated (K2–K5, VPSxxx, otorisasi operator) | **OPEN** (gated) |

Test regression Phase 3: `internal/native/sessions_v70p3_test.go`
(matriks Part 10.5), `internal/httpapi/session_activity_test.go`,
`internal/control/wgattest_test.go::TestHeartbeatLinkCapacityAttest`,
`workerqual_test.go` (rewrite headroom 6 kasus),
`cmd/speedtestserver/distribution_test.go` (corroboration per arah).
Suite lokal penuh HIJAU pada SHA kerja; CI GitHub Actions diverifikasi
pada SHA terdorong.
