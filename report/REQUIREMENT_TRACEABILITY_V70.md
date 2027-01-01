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
