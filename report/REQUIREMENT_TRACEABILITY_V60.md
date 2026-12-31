# REQUIREMENT_TRACEABILITY — V60 (2026-12-31)

Scope: the V60 master prompt's mandatory targets → implementation / test /
primary evidence / status / remaining blocker. Evidence classes follow the
V59 register. Full narrative: [2026-12-31-v60-execution.md](2026-12-31-v60-execution.md).

## A. Actual-state recovery (Part 2)

| # | Mandatory question | Answer | Evidence | Class |
|---|---|---|---|---|
| 1 | Actual `main` HEAD at session start | `3f8a544` == audited V59 baseline; nol perubahan agen lain setelahnya | git fetch + log | RUNTIME_OBSERVED |
| 2 | All three hosts verified again | YA — VPS-0 controller rev 484 (3 member sehat v1.6.0-beta.8, locator rev 8), VPS-1 pulih pasca-reboot 30-Des (swarm auto-recovery), VPS-2 sehat; TCP+UDP 8080 + TLS valid di ketiganya; 3 domain publik HTTP 200 | probe UAEG 3 node | RUNTIME_OBSERVED |

## B. Workstream A — mechanism discovery (Part 6/11/26)

| # | Question | Answer | Evidence | Class |
|---|---|---|---|---|
| 3 | New hypothesis tested this session (V59 kegagalan kritis #1.1) | YA — 6 kandidat C60-01..06 | docs/research/v60-mechanism-discovery-register.md | EXECUTED |
| 4 | Watch instrumentation defect (H-V49-08) | DITEMUKAN & DIPERBAIKI — URL kanal artefak salah format selama ini; kanal kini UNCHANGED_VERIFIED (biner byte-identical dengan pin) | tools/v53-watch.sh + v60-watch-digest.txt | RUNTIME_OBSERVED (200+digest) |
| 5 | Mobile live-config payload (unresolved #1 V59) | DIPETAKAN & DIBATASI — kontrak router lengkap (serde oracle); `config/*` HIDUP tetapi 401 API-key → payload TIDAK dapat diobservasi publik; jalur sah = capture perangkat operator | v60-sdk-router-evidence.txt | BOUNDARY-PROVEN |
| 6 | Desktop live config | QUIET — full schema dipetakan; nol kunci multi-server | desktop-config.xml | RUNTIME_OBSERVED |
| 7 | Client generasi baru di kanal mana pun | TIDAK — 1.3.0 masih terbaru di semua kanal (page/install/packagecloud); 3.6.0 tidak diterbitkan | register C60-02 | REFUTED |
| 8 | G3 boundary | H55-06 tetap: (i) aktivasi platform, (ii) versi klien baru, (iii) amandemen fabric — tak bergerak | register + watch segar | NOT_MOVED (honest) |

## C. Workstream B — NI-01..NI-10 (Part 14)

| # | Temuan audit | Disposisi V60 | Bukti | Class |
|---|---|---|---|---|
| 9 | NI-01 heartbeat endpoint-change re-verify | FIXED — onEndpointChangeLocked dari jalur heartbeat DAN re-enroll; tanpa kueri hot-path | TestNodeClassNI01HeartbeatEndpointChangeReverifies | PASS_LAB |
| 10 | NI-02 stale generation binding | FIXED — intelJob generasi; hasil basi dibuang; tidak memulihkan record terhapus | NI02StaleResultDiscardedOnEndpointChange + NI02LeaveDuringLookupNoRestore | PASS_LAB |
| 11 | NI-03 ownership binding | FIXED — grant verified menuntut TLS CA-valid mencakup hostname; OtherName=conflict; antarmuka TLSProber + TLSDialProber produksi | NI03HostnameMatchAloneNeverGrantsVerified + live test TLS assertions | PASS_LAB |
| 12 | NI-04 as-of semantics | FIXED — catatan "facts as of" pada srcfail | applyVerification + suite lama | PASS_LAB |
| 13 | NI-05 IP-literal erasure | FIXED — klasifikasi terverifikasi DIPERTAHANKAN (historical), state pending jujur | NI05IPLiteralTransitionRetainsVerifiedClass | PASS_LAB |
| 14 | NI-06 durability/visibility | FIXED — intelErr diekspos (GET /swarm/v1/admin/intel-status); rollback transaksional verifyOne; yatim disurfaced & tidak menandai konflik | NI06IntelErrSurfacedAndRollback + NI06OrphanRecordsSurfacedNotConflicting | PASS_LAB |
| 15 | NI-07 validasi respons eksternal | FIXED — redirect ditolak; ID malformed = inkonklusif; port listing vs enroll; string dibatasi | NI07MalformedServerIDIsInconclusive + NI07ListedPortMismatchConflict | PASS_LAB |
| 16 | NI-08 skala/biaya | FIXED — anggaran pass 15m; O(N²) dihapus; statistik pass (durasi/job/probe) di intel-status | NI08PassStatsAndBudget | PASS_LAB |
| 17 | NI-09 STC/H proof | SUDAH TERPENUHI V59 — direproduksi, nol perubahan | suite lama (UnlistedUndeclaredStaysPending…) | PASS_LAB (carried) |
| 18 | NI-10 deployment aktual | SELESAI — rilis v1.6.0-beta.9 (signed) + deployment VPS1→VPS2 (30-Des) + VPS0 (close-out pasca-pemulihan 31-Des ~00:00Z; insiden uplink tercatat jujur di laporan); mesin klasifikasi hidup di controller produksi (journal: engine started, interval 30m) | bagian rilis di bawah + evidence v60-release | PASS_REAL (lihat §E) |

## D. Workstream C — EI-01..EI-06 (Part 15)

| # | Defek | Disposisi | Bukti | Class |
|---|---|---|---|---|
| 19 | EI-01 accepted-attempt mismatch | FIXED — ACCEPTED_LABEL binding di semua blok bukti | harness S1/S6 (blok TERKIRIM) | PASS_LAB |
| 20 | EI-02 rekonsiliasi kuantitatif | FIXED — byte klien vs node per arah (band atribusi evaluator) + akuntansi duplikat uuid | harness S1/S2/S3 | PASS_LAB |
| 21 | EI-03 PASS atas data absen | FIXED — field `packetLoss` + NOT_VERIFIED disiplin | harness S4/S5 | PASS_LAB |
| 22 | EI-04 cakupan C12 | FIXED — loop C01 C12 C02 C012 | grep dsr-lab.sh | PASS_LAB |
| 23 | EI-05 kekuatan bukti zero-transit | FIXED — bound derivatif 3MB+1%, klaim diringkas, residual dicetak | dsr-lab.sh DLT block | PASS_LAB |
| 24 | EI-06 retry/reliabilitas | FIXED — laporan per-kombinasi penuh; retry hanya exit-0 | harness S7/S8 | PASS_LAB |

## E. Rilis, deployment, CI (Part 22/23/27)

| # | Item | Status | Bukti |
|---|---|---|---|
| 25 | Matriks lokal penuh (build/gofmt/vet/unit/e2e/race) | HIJAU di VPS-0 (netns terisolasi untuk e2e) | /root/v60-*.log (ringkas di laporan) |
| 26 | CI GitHub Actions pada SHA kandidat eksak | **SUCCESS 3/3** (run 52802076772 pada `1419c20` == tag; siklus kegagalan antara gofmt/writer-argv/EI-02/release-prep tercatat jujur di laporan eksekusi) | actions run |
| 27 | Build deterministik + manifest Ed25519 + SBOM | beta.9 kit di VPS-0 | rc-kit + BUILD_PROVENANCE |
| 28 | GitHub release + aset | beta.9 | halaman rilis |
| 29 | Deployment VPS1→VPS2→VPS0 (signed update, backup, probe) | EKSEKUSI — VPS1+VPS2 30-Des; **VPS0 selesai 31-Des ~00:00Z** (backup baru 20261231T000026Z; render manifest; committed beta.9; bin == kit 0b0789bb…) | evidence v60-release 02 |
| 30 | Post-deploy: membership + versi + klasifikasi runtime | EKSEKUSI — fleet 3/3 beta.9 rev 491 semua healthy+reachable; rute admin/nodes + intel-status menjawab; hasil pass klasifikasi pertama + defek kosmetik enabled:false di artefak 05/06 | evidence v60-release 03-06 |

## F. Gates (Part 28)

G1 PASS · G2 PASS · **G3 FAIL** · G4 PASS · G5: RC beta.9 SIGNED (process) ·
G6 NOT_VERIFIED → **BETA_READY NO**; VPSxxx LOCKED (operator);
PRODUCTION_FINAL tidak dinyatakan atas nama operator.
