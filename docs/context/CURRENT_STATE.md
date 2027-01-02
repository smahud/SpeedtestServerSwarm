# Current state — V70 fase-3-E (Native Measurement / Binary-Only / High-Entropy): **S3 SECURITY CLOSURE + S4 DYNAMIC ASSIGNMENT di branch** (webdeleg v2 least-privilege: Directions/Transport/network-pin + revokasi ter-tanda-tangan; lab S4: qualify→reserve→mint→serve→release→revoke per arah; lab-LOOPBACK 012/01/02 PASS evaluator kanonis + kontrol negatif kap-DL=0 terukur per-arah; CLI kontrol FAILED jujur) + **installer rollback FAIL-CLOSED di main** (defect §11.2 ditutup + K10; lab installer ALL PASS; addendum binary-only PROPOSED) + **VPS1 RCA: outage CONFIRMED root-cause UNKNOWN (butuh konsol provider)** ⇒ gate TAK BERUBAH: G3 FAIL (K2–K5 operator; lane delegasi tetap default-OFF di branch isolat; CLI-native no-go 3-level); G6 NOT_VERIFIED; BETA_READY NO. Riwayat fase-3-D dan sebelumnya di bawah.

## 2027-01-02 (sesi V70-3E) — S3 least-privilege + S4 dynamic assignment + binary-only hardening + VPS1 RCA

**V70-3E (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) §Sesi V70-3E + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) addendum V70-3E + [S3/S4 recovery manifest](../report/S3_S4_RECOVERY_MANIFEST_V70-3E.md) (branch) + [VPS1 RCA](../report/V70_3E_VPS1_RCA.md) + [addendum binary-only PROPOSED](OPERATOR_DECISION_ADDENDUM_2027-01-02_BINARY_ONLY_PROPOSED.md)):**

- **REKONSILIASI:** ls-remote HEAD = `2d5dfb6` (persis baseline prompt; CI implementasi V70-3D 6f0b5af/6400081 sudah VERIFIED GREEN tercatat di 2d5dfb6); branch `g3/web-handoff-307-v70d` + evidence UTUH (bundle lama hilang bersama sandbox — artifact BARU diregenerasi: bundle v70e SHA256 3f96adca… + evidence tar.gz 9bb25de5… + manifest).
- **S3 SECURITY CLOSURE (branch, webdeleg v2):** gap §6.3 nyata pada v1 (delegasi all-rights tanpa medan arah/transport, tanpa pin network/transport, tanpa revokasi) DITUTUP: `Directions` (DL|UL|DL+UL) + `Transport` (https) + pin network/transport di store + **revokasi ter-tanda-tangan dengan tombstone** (re-grant diam-diam ditolak sampai expiry; idempotent; salah-kunci/worker/network/future ditolak); version 2 (v1 ditolak). 17 test HIJAU. httpapi: hook opsional `DelegatedDirection` (arah dari path payload; DL-only grant tak pernah memantulkan di jalur UL; nil = perilaku lama) + 7 regresi.
- **S4 DYNAMIC ASSIGNMENT (branch, lab):** dispatcher QUALIFY (/qual: kapasitas per-arah + beban hidup dari registry MeasurementSessions NYATA) → RESERVE (ledger internal/control per arah; available = kapasitas mentah) → MINT delegasi ter-scope-arah worker-bound → 307 dari assignment per-sesi per-arah (targets statis = POOL KANDIDAT @meta) → RELEASE (akhir sesi) + REVOKE mid-session (peer senyap 2 siklus: grant + reservasi direkonsiliasi). Evidence S4 ke sink JSONL TERPISAH (-s4metrics) — evaluator kanonis fail-closed pada event tak dikenal (ditemukan jujur saat run pertama) dan TIDAK disentuh.
- **BUKTI (LAB-LOOPBACK, evaluator kanonis):** chromium 012/01/02 **PASS** (012: 3 kontributor DL 2640/2524/2472 MB + UL 2095/1940/1938; klien 4186/3097 Mbps; atribusi 100.5; exit 0; 6 reservasi). Kontrol negatif `VPS0_CAP_DL=0`: s4_assign mengecualikan node0 dari DL saja — VPS-0 terukur **DL 0 byte / UL 1,28 GB**, reservasi 5≠6, klien exit 0, PASS pada 2-kontributor DL. Kontrol CLI: FAILED jujur (payload di dispatcher tunggal — no-go CLI 3-level konsisten).
- **BINARY-ONLY (main):** audit jalur produksi BERSIH (launcher ber-pin → core terverifikasi → biner ter-tanda-tangan; nol build di jalur produksi). Defect §11.2 DITUTUP: installer kini menolak upgrade tanpa salinan rollback (fail-closed; biner lama utuh). Regresi K10 dua-arah; **lab installer+updater penuh ALL PASS**. Addendum keputusan binary-only PROPOSED (belum LOCKED — Part 22.10).
- **VPS1 RCA (read-only):** outage CONFIRMED sejak 01-01 14:35:40 UTC (heartbeat + 3-vantage unreachable; edge .131 hidup, host .250 mati); root cause **UNKNOWN** — bukti konsol provider tidak terjangkau; dugaan "build hang" TIDAK TERKONFIRMASI (nol build di VPS1 dari sesi agent). VPS0/VPS2 healthy 1.6.0-beta.10. F-Node VPS1 dipertahankan sesuai taksonomi.
- **Verifikasi:** branch build/vet/gofmt + `go test ./internal/...` penuh HIJAU; main lab installer ALL PASS; **push main `5288213` BERHASIL (PAT pengganti operator; PAT lama terbuksi mati 401) + CI post-push run `53257965017` VERIFIED GREEN via API — semua job SUCCESS percobaan pertama; docs-commit `8ba9895` juga VERIFIED GREEN (run `53259421618`, semua job SUCCESS)**. Gate TAK BERUBAH: **G3 FAIL, G6 NOT_VERIFIED, BETA_READY NO.** Nol PASS_REAL; nol mutasi fleet (probe read-only); evaluator/threshold/dokumen LOCKED tak tersentuh.
- **Antrean:** K2–K5 (operator); reproduksi netns kanonis S4; S7/S8; low-resource cgroup (Part 12 — belum dijalankan); concurrent-client (Part 16); konsol provider VPS1; LOCK addendum binary-only.

## 2027-01-01 (sesi V70-3D, mandat end-to-end corrective + native breakthrough + production beta readiness) — defect D1/D2 + integrasi reservation + G3-S3

**V70-3D (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) §Sesi V70-3D + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) addendum V70-3D):**

- **REKONSILIASI BASELINE:** HEAD `f44f138` = baseline prompt (CI 53141578946 SUCCESS pada SHA persis itu; run 53139994312 VERIFIED GREEN pada b5161e6 sebelumnya); tree bersih; nol commit setelah baseline; branch audit: 5/6 remote branch fully-merged ke main; `g3/web-handoff-307` = PARTIALLY_SUPERSEDED (seluruh artefak engineering sudah direkonstruksi ke main via 3ebb687 + S1 7e8d7b5; tersisa 3 dokumen historis branch-only).
- **DEFECT D1 FIXED_AND_VERIFIED (§5.1):** `PayloadConn` kini membawa IDENTITAS GENERASI entry (`entry *sessionEntry`): `End()` hanya melepas bila entry yang sekarang memegang UUID adalah pointer-identik dengan generasi handle — handle lama (entry ter-CO/koleksi lewat jalur lost-release yang jujur, lalu UUID sama masuk kembali sebagai entry baru) TIDAK PERNAH mengurangi counter entry baru dan tidak memfabrikasi aktivitas di atasnya; `Admitted()` melaporkan sukses admission (handle yang ditolak registry-penuh/UUID-invalid/nil = INERT, tak decrement apa pun); duplicate close idempotent; legacy `PayloadEnd` menjadi LOOKUP-ONLY (tak pernah membuat/membangkitkan entry, tak memfabrikasi aktivitas). Bridge HTTP: `Options.SessionPayload` menjadi API bracket-closer identity-safe (begin mengembalikan `PayloadBegin(...).End` — wiring produksi satu baris di main.go); 5 test native baru + wiring-closure test.
- **DEFECT D2 FIXED_AND_VERIFIED (§5.2):** SETIAP op baca/tulis transfer payload HTTP kini ber-bound inactivity per-op (`Options.HTTPPayloadSeconds`, 0→3600 mencerminkan kelas MaxConnectionSeconds lane native; default tanpa env baru — disamakan dengan default native): write download (deadlineWrite + clear setelah transfer), drain body upload (deadlineBody; foreground + slow-background), BUKAN arbitrary absolute-lifetime — progress mer-rearm bound (transfer panjang/lambat tak terpotong selama bergerak); peer yang berhenti dibunuh oleh deadline-nya sendiri dan bracket end menyala dari jalur handler (write/read error) — lost-release 24 jam kini PEMBUKTIAN (tak ada op bisa hidup selewat bound tanpa aktivitas), bukan asumsi; transfer yang bergerak me-refresh aktivitas arah sesi (progress throttled ~1/s) sehingga tak pernah menua keluar; **race pre-existing ditutup**: jalur slow-upload early-answer dulu menjalankan DUA io.Copy konkuren pada satu body bufio-backed (bufio.Reader tidak goroutine-safe) — kini SATU goroutine drain yang memegang body. 7 test httpapi baru (semua terhadap registry NYATA melalui wiring produksi): aktif-melintasi-GC, interrupted-mid-stream, stalled-download (write deadline), stalled-upload (read deadline), normal completion, moving-transfer refresh, UUID reuse.
- **WORKSTREAM C INTEGRATED:** weight scheduler steer (dan route) + WeightDL/UL basis ter-tanda-tangan kini dihitung dari headroom SETELAH reservasi (`Reserved(nodeID,dir)` dikurangkan — konsisten dengan kaki headroom workerqual yang sudah mengurangi sejak V70-3C): reservasi terbukti memengaruhi assignment produksi (test: reservasi 905/910 → lease re-issue weight 4→1 + basis WeightDL 9100→50; release → pulih; kaki headroom EXHAUSTED saat reservasi = spare; atomic 2-caller). Steer lease sendiri = authority grant per-node (satu lease per node, self-limited load leg), BUKAN janji kapasitas granular-sesi — tidak menahan reservasi buatan sendiri (anti dummy-assignment §6.3); produsen Reserve→Commit→Release per-sesi = jalur delegated-session (G3-S3/S4, tergating K2–K5) — diimplementasikan di branch.
- **WORKSTREAM E (native breakthrough, jujur):** closure CLI-UL diverifikasi ulang tiga level (biner: katalog 51-kas nol field alamat; runtime: pin-first + refusal/timeout abort; lab: payload UL dialamatkan ke IP ter-pin = transit bila diteruskan = relay terlarang; pipa inbound target = ceiling 92 Mbps @ 1/6 node) — TIDAK dibuka ulang tanpa hipotesis material baru sesuai locked P0.2; pemicu perubahan verdict tercatat (upload.connectionStrategies / mobile payload capture / bundle hash delta). DL baseline DSR dipertahankan (lab 952 Mbps + CI v53-dsr-lab hijau di SHA baseline); real-fleet DL PASS_REAL tetap blocked-external (VPS-1 edge RST-kill non-/29, VPS-0 conntrack rewrite, VPS-2 tanpa pasangan) — prasyarat VPSxxx-class egress-permissive (operator procurement, Q-V54-2). Repo `morluto/rea` teridentifikasi = toolkit RE (bukan sumber protokol baru); tersedia bila analisis biner hipotesis baru muncul.
- **WORKSTREAM D (G3-S3 di branch `g3/web-handoff-307-v70d`, LOKAL sesi ini — tidak di-push per instruksi PAT operator "no other branch except main/master"; bundle diserahkan):** main di-merge ke branch dulu (semua konflik diselesaikan ke sisi main — audit membuktikan main superset teknik); `internal/webdeleg` BARU: record delegasi ter-tanda-tangan (canonical JSON + envelope ed25519 anchor-controller, TTL ≤300s, skew ≤60s, worker-binding di-Add, replay idempotent + rollback-refused, expired refused di-Add DAN di-baca, set bounded 4096 + GC) + 8 test; LAB web-handoff (canonical run.sh + loopback run-loopback.sh) kini menaikkan delegasi ter-TANDA-TANGAN: dispatcher MINT per worker-bound + POST envelope; handler node memvalidasi (unsigned → 403; tanpa anchor → fail-closed). **BUKTI LAB-LOOPBACK (Chromium 153 headless, sandbox sesi ini): 012/01/02 SEMUA PASS** multi-node DL+UL nyata (012: 1867+1877+1856 MB DL / 1240+1244+1241 MB UL; atribusi 100.7/100.5; koordinator 02 payload-free) — kelas jujur LAB-LOOPBACK (bukan PASS_LAB netns kanonis, bukan PASS_REAL). Netgauge-replay CLI di 012 jujur FAILED (satu node; CLI tak mengikuti 307 — konsisten register no-go CLI). S4–S8 tetap antrean; produk default-OFF; K2–K5 belum diputuskan operator.
- **Verifikasi:** build+vet+gofmt bersih; suite penuh HIJAU; `-race` HIJAU native/httpapi (3× stabil); control suite HIJAU. **CI pada SHA sesi ini = lihat laporan (verifikasi post-push).** Nol perubahan fleet (probe read-only lihat laporan); nol PASS_REAL diklaim; evaluator/threshold/gate/dokumen LOCKED tak tersentuh; G3 FAIL, G6 NOT_VERIFIED, BETA_READY NO — dinyatakan terpisah dari progres engineering.


## 2027-01-01 (sesi V70-3-C, Phase 3 Corrective) — defect A/B/C + reservation + P0.7 provenance

**V70-3-C (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) §Sesi V70-3-C + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) addendum V70-3-C):**

- **REKONSILIASI BASELINE:** HEAD `1ea7adc` = verifikasi-dok V70-3; implementasi V70-3 = `9359a30` (CI 53106367792 SUCCESS); SHA `319c548`/`20c101f`/`96f4583`/`6308a1d` = commit leluhur (V69-verif, freeze-V70, verif-V70-2, fix-P0.4/P0.7-f1) — satu ancestry, tidak saling bertentangan; working tree bersih.
- **DEFECT A FIXED_AND_VERIFIED:** urutan produksi emit(done)→PayloadEnd membalik invariant (lastDL > doneDL → leg selesai tetap dihitung aktif sampai idle-window 90 dtk). Koreksi semua lane: bracket-end SEBELUM done/interrupted (netgauge TCP DL+UL; WS DL + raw-UL + path error-write kini emit dl_interrupted; httpapi upload payload(false) sebelum onBody). Test produksi lintas lane membuktikan lastDL/lastUL ≤ doneDL/ul + penuaan by done-grace.
- **DEFECT B FIXED_AND_VERIFIED:** gcLocked kini skip connDL/connUL > 0 (session aktif tak pernah dijatuhkan GC/admission); lost-release reconcile pada lostReleaseAge 24 jam (di luar MaxConnectionSeconds mana pun — koneksi hidup mustahil) → counter reset + aturan umur normal; tak ada entry abadi, tak ada arbitrary cutoff transfer panjang.
- **DEFECT C FIXED_AND_VERIFIED:** handle PayloadConn per-koneksi (End exactly-once); duplicate close koneksi A tak pernah mengambil slot koneksi B; lane native+WS migrasi ke handle; bracket httpapi exactly-once per-request (closure guard); legacy PayloadEnd hanya utk bridge httpapi.
- **P0.4 RESERVATION IMPLEMENTED_AND_VERIFIED (§6):** repo-wide search → nol mekanisme. `internal/control/reservations.go` (tanpa DB/scheduler/framework baru; bound scheduler beku tak diubah): Reserve atomik terhadap headroom ter-attest; UNKNOWN → ErrNoCapacity (fail-closed, tak eligible); concurrent tak over-allocate (ErrExhausted); lifecycle create/validate/commit/release/expire/revoke/reconcile; duplicate release idempotent; restart (evidence UNKNOWN) → revoke sampai re-attest; member-leave → revoke; kaki headroom workerqual mengurangi reserved (700→200 dengan reservasi 500; FAIL saat exhausted; arah satunya tak terpengaruh). Assignment path (konsumen produksi) tiba dengan wiring P0.3 — jujur tanpa konsumen hari ini.
- **P0.7 FIXED (§9):** report.py — false-zero WAN ditutup (zero-observed hanya bila dump final "drops" + postdate bukti client + ≥1 counter client↔node; mid-run/stale/parsial = UNKNOWN; traffic-observed tetap valid dari bukti positif; probe 6 skenario sintetis lulus). lab.py+run-scales.sh — provenance ter-ikat: dirty-tree REJECT; sidecar `.prov` (clean-HEAD ↔ binary-SHA256); lab.py verifikasi sebelum run (fail-closed); reuse hanya bila pasangan cocok (mtime deprecated).
- **Verifikasi (§14):** targeted regression dulu — V70PC: native 10 (order produksi DL/UL/WS, interrupted, GC-keep, lost-release, beyond-90s, duplicate-close, error-path, race), control 12 (atomic 2/40-concurrent, arah independen, expiry, disconnect, restart, stale, duplicate-release, UNKNOWN, exhaustion, lifecycle, integrasi headroom), httpapi 4 (ordering DL/UL/interrupted, duplicate-end) — `-race` HIJAU native/control/httpapi; `go test ./... -count=1` SEKALI penuh HIJAU (21 paket); `go vet` + gofmt bersih; build OK.
- **P0.3 S1 DIWIRE (bonus sesi, setelah korektif):** WebEvent terhubung di main.go — event http lane (dl_done/ul_done/interrupted) kini mengisi registry bersama + sink JSONL yang sama dengan lane native (semantik emit 1:1; sessioneval dapat mengkredit lane HTTP). DelegatedSession/S4–S8 tetap antrean.
- **TIDAK dikerjakan (jujur, anti-trap §12):** P0.2 eksperimen native baru (nol bukti material baru — blocker teknis terverifikasi dipertahankan, tidak diturunkan), P0.5/P0.6 tidak diulang (sudah PASS_LAB), nol deploy/VPS/DNS/live-mutation. Gate TAK BERUBANG: G3 FAIL, G6 NOT_VERIFIED, BETA_READY NO.


## 2027-01-01 (sesi V70-3, Phase 3 mandat "NATIVE MEASUREMENT BREAKTHROUGH, FORENSIC CORRECTION, HIGH-ENTROPY VALIDATION") — register F70 direkonsiliasi + koreksi D/E/F

**V70-3 (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) §Sesi V70-3 + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) addendum V70-3 + tabel closure F70-01..25 di sana):**

- **REKONSILIASI FORENSIK:** seluruh F70-01..25 diverifikasi terhadap source HEAD 96f4583 (3 sub-auditur independen + verifikasi utama; F70-11 terbukti 14× overstatement di evidence committed; F70-19 terbukti dari file pre-restart; F70-20 run-netns ternyata sudah CLOSED sejak V69). Tidak ada temuan yang ditutup berdasar klaim laporan.
- **WORKSTREAM D (F70-01..05) CLOSED:** sessions.go — in-flight payload connections EXACT per UUID+arah (PayloadBegin/End; NetGauge TCP + WS + HTTP lane), completion = seluruh koneksi arah selesai (+grace anti-flicker 15 dtk terbatas), evolusi admission-order O(1) tanpa full-scan + refuse-when-all-active, touch HANYA post-validasi (httpapi hook pra-validasi dipindah; netgauge touch pra-validasi dihapus), kaki session_load workerqual arah-spesifik. Matriks test Part 10.5 (14 bukti) + test httpapi ordering — suite HIJAU.
- **WORKSTREAM E (F70-06..10) CLOSED:** attest "lcap2" (Heartbeat.LinkAttest atas LinkCapacityBinderV2; controller merekap LinkCapacity HANYA dari attest valid — daemon legacy un-attested TIDAK direkam; forge/absurd/future-ts refused+counter); corroboration per arah (link_observed_dl/ul; stale>6jam→UNKNOWN; PASS menyatakan lower-bound); headroom arah-spesifik LIMA keadaan (KNOWN-AVAILABLE/KNOWN-EXHAUSTED=FAIL/UNKNOWN/STALE/INVALID — kondisi `||` lama dihapus); F70-10: bound beku dipertahankan, diferensiasi via admission evidence + WeightDL/UL signed true-value.
- **WORKSTREAM F (F70-11..16, 19..21) IMPLEMENTED (verifikasi eksekusi = vantage netns/CI — sandbox sesi ini tanpa netns):** formula agregat kanonis (bytes×8/common-window; sum-of-rates dinamai benar); counter /proc/net/dev+nsenter (akar masalah: sysfs tak netns-aware) termasuk node ISP-attach + uplink dua sisi; SATU predikat verdict result_ok() (IPv6 masuk verdict semua lapisan); runner fail-closed (PIPESTATUS, exit-1 aggregator; lab.py run_error→sys.exit(1)); wan.json kosong → wan_relay_verification UNKNOWN (bukan zero-relay; summary repro historis diregenerasi dari raw utuh + catatan; evaluator kanonis tak tersentuh); wg-resilience restart-freshness (agent_state.at > restart_t; bukti fresh-after-restart) + overlay survey per fase (handshake fresh + rtt_ewma_ms≥0 = RPC ter-otentik in-tunnel, sampled); run.sh legacy MENOLAK default (ack eksplisit OFFICIAL_CLI_LEGACY_EGRESS; run-netns tetap jalur default); persisted MISSING = UNKNOWN = REFUSED di kedua runner; routed_nat_coverage BLOCKED_TEST_VANTAGE machine-visible.
- **F70-17 PARTIAL:** fondasi S1 wiring produk (SessionPayload + post-validasi); S2–S7 tetap antrean K2–K5. F70-22 OPEN (vantage otorisasi), F70-23 OPEN (butuh mekanisme compliant), F70-24 OPEN-eksternal (negative-by-binary tanpa hipotesis material baru — tidak dibuka ulang sesuai locked §P0.2), F70-25 OPEN (gated).
- **Verifikasi:** lokal build+gofmt+vet+full suite (18 paket)+race(5 paket termodifikasi)+parity HIJAU; **CI run 53106367792 pada SHA 9359a302 VERIFIED GREEN** (build-test + scale-lab + v53-dsr-lab semua SUCCESS — v53-dsr-lab loss-coherence C01 gagal sekali oleh burst loss runner-variance, re-run jujur SHA sama → SUCCESS, preseden V47-cont/V62; scale-lab hijau pada percobaan pertama = validasi daemon 3–100 node + overlay WG dengan seluruh perubahan session/capacity).
- **NOL perubahan fleet; nol PASS_REAL; nol mekanisme produksi baru diaktifkan; evaluator/threshold/gate/dokumen LOCKED tak tersentuh.**

# (histori V70 fase-1/2) V70 fase-1: SESSION REGISTRY DIREKSI-AWARE + COMPLETION (msess2 attest terpisah, wire-compat) + ENTROPY EVIDENCE INTEGRITY PENUH (19 run unik, 256/256, fault-throughput terukur, WG 20-node enrolled 21 members) + WEB 307 CLEAN-CHECKOUT REPRO DUA ENGINE (chromium 153 + firefox 155: base FAILED benar, 01/012 PASS multi-node DL+UL, relay 0) + harness fix stub-orphan · V70-2: kapasitas/headroom SELESAI + WG-resilience PASS_LAB + OH-5 WS-UL ditutup bukti ⇒ gate TAK BERUBANG: G3 FAIL (K2-K5 operator; CLI-native negative-by-binary); BETA_READY NO





## 2027-01-01 (sesi V70-2, lanjutan sampai selesai) — P0.4 kapasitas penuh + P0.6 resilience WG + penutupan OH-5

**V70-2 (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) §Sesi V70-2 + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) addendum + evidence entropy-lab/wg-resilience-s5-*):**

- **P0.4 KAPASITAS SELESAI (f6d95b6):** capacityTracker + peak-follower per arah (estimasi link; decay alpha 0.002 ≈ ingatan ber-jam; 0 = UNKNOWN tak difabrikasi) → heartbeat `link_capacity_dl/ul` (di luar base Binder, wire-compat) → Member.LinkCapacityDL/UL. **INVERSI BOBOT DIPERBAIKI**: routescheduler+steerscheduler menimbang HEADROOM (NormalizeHeadroom = estimasi−load, clamp 0, arah lemah membatasi) — bukan load mentah (dulu: makin sibuk makin berat, idle-mampu di lantai); daemon pra-V70 jujur MinWeight; WeightDL/UL ter-tanda-tangan = headroom. workerqual kaki headroom PASS-dengan-nilai / UNKNOWN tanpa estimasi. Test: tracker, normalizer, qualification, route-scheduler (update semantik) — suite HIJAU.
- **P0.6 RESILIENCE WG (wg-resilience.py, PASS_LAB):** controller-outage: native plane tetap melayani 5/5 selama controller MATI (independensi); deteksi agent 50 dtk → pending; controller-restart (identitas sama): 5/5 re-enroll 30 dtk, member ID identik; node-restart (identitas durable): refused saat mati, re-enroll member SAMA tanpa duplikat (6→6), final 5/5.
- **OH-5 WS-UL DITUTUP dengan bukti:** WS kedua ke server non-terpilih (kudus) muncul pada SEMUA kombinasi repro termasuk BASE (kontrol negatif) — dan pada base kudus 0 byte → WS ekstra = probe pemilihan server (kontrol, tanpa payload), BUKAN jalur distribusi UL. Register riset diperbarui + reopening condition (engine baru dgn WS endpoint negotiation).
- **Re-run entropy pada biner baru:** infra 1–100 semua PASS ulang; bench C=5 agregat 587,02 Mbps window bersama 33,5 dtk (spread 1,9–241,9 = fisika per-node). Evidence run-dir 20270101T13* + wg-resilience.
- **Verifikasi CI V70-2:** f6d95b6 & f51afd5 gagal gate vet (self-assignment sisa di test tracker) → diperbaiki **cc85a54 = CI 53096564396 VERIFIED GREEN (build-test + scale-lab + v53-dsr-lab semua SUCCESS)**.
- **NOL perubahan fleet; nol PASS_REAL; evaluator/gate/dokumen LOCKED tak tersentuh.**

## 2027-01-01 (sesi V70) — V70 fase-1 checkpoint (P0.4 + P0.7 + P0.3 + P0.5/P0.6; baseline 20c101f → kerja di 6308a1d)

**V70 (bukti: [V70_EXECUTION](../report/V70_EXECUTION.md) + [REQUIREMENT_TRACEABILITY_V70](../report/REQUIREMENT_TRACEABILITY_V70.md) + [evidence web-307-clean-repro](../report/evidence/v70/web-307-clean-repro/) + [evidence entropy-lab](../report/evidence/v70/entropy-lab/)):**

- **P0.4 sessions.go ditulis ulang semantiknya:** control-only (HI/PING/GETIP/loss-probe/upload-stats) TIDAK dihitung sebagai active payload; arah-spesifik (TouchDownload/Upload + ActiveDL/UL; httpapi hook (guid, kind)); completion dikenali (dl_done/ul_done/interrupted → lega selesai setelah DoneGrace 15 dtk, bukan idle 90 dtk); GC periodik 30 dtk diikat ListenAndServe/Close; bounded 100k + evict oldest-idle. Heartbeat MeasurementSessionsDL/UL + attest msess2 TERPISAH (V68 msess tak tersentuh; mixed-version aman); controller → Member.ActiveSessionsDL/UL (terverifikasi end-to-end di lab s20: kolom muncul di members.json). 8 test baru + AttestV2; suite native/control/httpapi/swarm HIJAU.
- **P0.7 entropy evidence integrity:** run-dir unik per-run; source_sha + daemon_sha256 per run; teardown try/finally dijamin; kegagalan direkam bukan dimasking; IPv6 masuk verdict; shaping readback (netem attached dicatat; >=5G = unbounded jujur); counter before/after delta + ISP uplink; fault rate_collapse/loss_burst DIUKUR (7,92/4,56 Mbps vs cap ~100); verify() menulis hasil ter-enrich ke disk. Matriks re-run: 19 run, 256/256 node, COVERAGE.md konsisten; WG s20-ctrl: 20/20 enrolled + 21 members pada path bershape heterogen.
- **Harness web-lab fix (defect nyata):** stub jalan dalam wrapper unshare -rm → kill $! bunuh wrapper saja → node yatim pegang 8443 → stub combo berikutnya EADDRINUSE → www.log salah → 'client exit 1' PALSU. Fix: pkill by argv unik. (Menjelaskan kegagalan repro pertama pada SHA 20c101f — diagnosa lengkap di evidence README.)
- **P0.3 WEB 307 CLEAN-CHECKOUT REPRO (PASS_LAB, dua engine):** clone SHA 6308a1d; playwright 1.63 (chromium 153.0.8010.12 + firefox 155.0 — LEBIH BARU dari era V67); evaluator kanonis: base FAILED benar (dispatcher sendirian), 01 PASS (2 node DL+UL penuh ~3,8/3,4 GB), 012 PASS (3 node ~2,5-4,2 GB); relay 0; atribusi ~100%; nonpublishing via www.log save-request. Bukti per-run penuh (client.json requests/sockets/console/screens + vpsN.jsonl + www.log) di evidence. PENGAMATAN BARU: engine membuka WS juga ke node non-dispatcher (wss://kudus…/ws di sockets) — kandidat riset WS-UL lanjutan.
- **Rekonsiliasi:** P0.1 klasifikasi dipertahankan; P0.2 CLI tetap negative-by-binary (tanpa hipotesis material baru — sesuai locked doc tidak dibuka ulang); CapacityDL/UL utilization-vs-capacity didokumentasikan sebagai defect desain (antrean, tidak dikebut).
- **Verifikasi CI:** 6308a1d & 7d97bfa gagal gate gofmt (3+2 file terlewat) → diperbaiki (7de877a, ef26e46); **CI 53087504821 pada ef26e46 VERIFIED GREEN (build-test + scale-lab + v53-dsr-lab semua SUCCESS)**.
- **NOL perubahan fleet; nol PASS_REAL; evaluator/threshold/gate tak tersentuh; dokumen LOCKED tak diubah.**
- **Antrean:** K2–K5 (operator); WG entropy lanjutan (in-tunnel RPC/relay/roaming/outage/mixed-version — infra siap); S1–S8 sisa; CapacityDL/UL field terpisah; L3/NAT vantage; mobile/desktop resmi.

## 2027-01-01 (sesi kedelapan belas... sesi V69) — V69 fase-1 checkpoint (karantina lisensi + entropy lab + baseline forensik)

**V69-f1 (bukti: [V69_EXECUTION](../report/V69_EXECUTION.md) + [V69_NATIVE_CLI_DISCOVERY](../report/V69_NATIVE_CLI_DISCOVERY.md) + [V69_HIGH_ENTROPY_LAB](../report/V69_HIGH_ENTROPY_LAB.md) + [evidence entropy-lab](../report/evidence/v69/entropy-lab/) + [tests/entropy-lab/](../tests/entropy-lab/)):**

- **§4.2 dijalankan penuh:** relay-fetch.py dikarantina (README dasar otorisasi); LAB_RELAY dihapus dari run-netns.sh (hasil negatif jujur LICENSE_ERROR tanpa kontak platform); configserver serve-only; clientAuthToken JWT + licenseKey sesi disanitasi dari cli-config.json; audit data sensitif repo (deviceId/sid/hid = NOL file; IP egress transien + JWT ServerTokenDev di evidence historis = dipertahankan tanpa perluasan). Banner supersession di dua laporan V68 + koreksi satuan (bandwidth CLI = byte/s → angka V68 17,9 Gbps sebenarnya 143 Gbit/s).
- **Baseline:** 8ac3a73 terverifikasi == HEAD awal; pull operator membawa tepat 1 commit (02a2ee6: laporan RE CLI 1.2.0 — tidak ada field alamat/referral di jalur ukur CLI; DSR server-side LAB-scalable 952 Mbps; UL CLI = technical no-go routing; rekomendasi egress-probe + perbaikan CapacityDL/UL).
- **Workstream D SELESAI-IMPLEMENTED-DIEXECUSI:** tests/entropy-lab (profiles.py seeded 100+20, lab.py, listener, probe, run-scales.sh, README): skala 1–100 SEMUA PASS (100 node 16,5 dtk; 240/240 total); 6 fault types deterministik (target mati signature benar, lainnya 4/4, recovery bersih); control-plane join nyata 6/6 (consent→challenge→enrolled, STS_TRUST_PUB anchor, STS_ALLOW_PRIVATE_ENDPOINTS=1 posture lab); bench dua arah dgn UUID-guid (fisika loss→~2 Mbps = bound Mathis ✓); concurrent C=5 agregat 112,33 Mbps dgn spread per-klien 1,6–65,8 Mbps. Blocked jujur: NAT (tanpa nftables), routing-L3 (ip_forward tak writable → backbone bridge L2), cgroup, rate≥5G.
- **Tidak ada perubahan kode Go sesi ini** (harness lab Python/bash + karantina + docs + evidence). go build bersih.
- **NOL perubahan fleet; nol PASS_REAL; evaluator/threshold tak tersentuh; BETA_READY NO; G3 tetap FAIL.**
- **Antrean V69:** egress-permissiveness self-probe + qualification DL worker (rec 02a2ee6); perbaikan CapacityDL/UL (terpisah dari utilization-EWMA); WG entropy penuh (roaming/outage/mixed-version — infra sudah ada); web-307 clean-checkout repro + S1–S8; mobile/desktop BLOCKED_TEST_VANTAGE; verifikasi CI SHA terdorong.

## 2027-01-01 (sesi kedelapan) — V68 fase-1 checkpoint (isolasi CLI resmi + RE lisensi + sessions-lifecycle + g3 evidence)

**V68-f1 (bukti: [V68_OFFICIAL_CLIENT_RESEARCH](../report/V68_OFFICIAL_CLIENT_RESEARCH.md) + [V68_LICENSE_RE](../report/V68_LICENSE_RE.md)):**

- **Item 1.3/1.4 SELESAI-DAN-TERBUKTI:** `tests/official-cli/run-netns.sh` — netns nyata (`unshare -rmn`, lo-saja, default-deny by construction), CA+cert sekali-pakai per-run, hosts pin platform→config-service-lab & lab-speedtest.local→daemon, identitas lab project-owned (999001), verifikasi pasca-run (server id/host/persisted) → verdict. **CLI resmi 1.3.0.102 (sha-pinned, unmodified) menjalankan sesi ukur PENUH dua kali → ACCEPTED** (DL 17.9/18.9 Gbps, UL 8.6/8.7 Gbps; `persisted:false`; counter daemon independen: 6633×32MB dl_done + 3105×32MB ul_done cocok dengan byte klien — Bagian 6).
- **RE lisensi (V68_LICENSE_RE):** kunci = `A E - B1..Bn - C` dengan `A=md5(E||"jiO4sXA")[:4B]`, `Bi='C'+md5("%c0mm4nd$"||V||"qX^1WA!HP(")[:4B]`, `C=md5(str1||"8zjAUM")[:8B]`, `E`=expiry unix hex (6b402700=2027-01-08); MD5 textbook; seed di 0x19f4cf/0x19f53a/0x19f5be/0x19f5c9. **Segmen B terikat SESI (guid per-run + User-Agent)** — matriks fetch terkontrol membuktikan setiap parameter + UA mengubah B; reuse kunci lintas-run GAGAL (kontrol negatif); oracle 4086-kandidat tidak mengenai → V bukan kombinasi param sederhana. Konsekuensi: **relay bootstrap** (tests/official-cli/lab/relay-fetch.py + configserver RELAY mode) meneruskan GET config klien sendiri verbatim (query+UA) satu kali per run; servers array di-splice entri lab; publikasi 503. Egress klien di dalam netns tetap default-deny untuk pengukuran.
- **Item 1.1/1.2 (ActiveSessions lifecycle):** `internal/native/sessions.go` (registry per-UUID window 90s, di-Touch oleh lane TCP/WS/UDP-loss/HTTP); heartbeat membawa `measurement_sessions` + attest ed25519 DI LUAR Binder base (msess) — controller hanya mempercayai yang terattestasi; digest-drop awal loss-meta. Test: sessions_test (4) + wgattest (armed-loss tak menaikkan ActiveSessions). SUITE HIJAU (native/control/httpapi/swarm).
- **Defect #7 V67 DITUTUP:** 388 file evidence g3 kini benar-benar di main (`report/evidence/g3-web-handoff-2026-12-31/`) — diungkap jujur di laporan; link CURRENT_STATE V67→V67_REQUIREMENT_TRACEABILITY diperbaiki (defect #8).
- **Verifikasi:** suite native/control/httpapi/swarm HIJAU lokal; commit pertama c7de41e gagal gate gofmt CI (build-test), diperbaiki 735997c (gofmt cmd/speedtestserver + internal/native/server) — **CI 53047693456 pada 735997c VERIFIED GREEN (build-test + scale-lab + v53-dsr-lab semua SUCCESS)**.
- **Verifikasi CI:** commit karantina 1f00fd9 = SUCCESS (53055188118); commit entropy lab **7edb476 = CI 53061928620 VERIFIED GREEN** (build-test + scale-lab + v53-dsr-lab semua SUCCESS).
- **NOL perubahan fleet; nol PASS_REAL; evaluator/threshold tak tersentuh; BETA_READY NO.**
- **Antrean:** verifikasi CI pada SHA terdorong; lab CLI multi-node (cert node0..2 sudah disiapkan); entropy lab 100-node (netns+veth+netem terbukti tersedia di sandbox ini); RE V (formula eksak) = optimasi, bukan blocker.

## 2027-01-01 (sesi ketujuh) — V67 checkpoint (rekonstruksi g3 + terobosan lab web dua arah + eksperimen CLI + koreksi forensik)

**V67 (bukti: [V67_EXECUTION](../report/V67_EXECUTION.md) + [V67_PROTOCOL_DISCOVERY](../report/V67_PROTOCOL_DISCOVERY.md) + [V67_DL_BREAKTHROUGH](../report/V67_DL_BREAKTHROUGH.md) + [V67_UL_BREAKTHROUGH](../report/V67_UL_BREAKTHROUGH.md) + [V67_WORKER_QUALIFICATION](../report/V67_WORKER_QUALIFICATION.md) + [V67_WGR3_SECURITY_CORRECTION](../report/V67_WGR3_SECURITY_CORRECTION.md) + [V67_OFFICIAL_CLIENT_TESTING](../report/V67_OFFICIAL_CLIENT_TESTING.md) + [REQUIREMENT_TRACEABILITY_V67](../report/V67_REQUIREMENT_TRACEABILITY.md) + [register v67](../research/v67-protocol-research-register.md) + [evidence web-handoff-loopback](../report/evidence/v67/web-handoff-loopback/) + [evidence official-cli](../report/evidence/v67/official-cli/)):**

- **Mekanisme 307 web-handoff DIREKONSTRUKSI KE MAIN dari branch g3 (bukan blind merge):** hook inert (WebEvent/DelegatedSession/TLSNextProto) + lab lengkap + evidence historis g3 dipindah; konflik respond.go/httpapi.go diselesaikan mempertahankan atribusi guid V63 + nilai balik (sent,size) g3; `go build` + suite httpapi/native hijau di main. Hook TETAP nil di cmd/speedtestserver (pemasangan = K2-K5 operator).
- **TERBUKTI DI LAB (kelas LAB-LOOPBACK, satu mesin, dari baseline main, evaluator sesi sendiri tak diubah):** halaman+engine resmi 3.1.3 (arsip sha256-checked) di Chromium stok — SATU sesi, SATU identitas F-Node 75239, dispatcher 307-saja: kombinasi 01/02/012 JUDGE PASS dgn 2-3 node melayani multi-GB DL DAN UL langsung (payload antar-node 0,00 MB; kontrol negatif `base` GAGAL benar = satu node). Edge: DL terbagi, UL tetap WebSocket satu-node (FAIL benar — engine rule, konsisten g3). Mobile: DL terbagi, tanpa tahap UL. Jalur native (replay NetGauge) tak tersentuh.
- **CLI 1.3.0.102 multi-A DITUTUP EMPIRIS (via entrypoint aman §8):** dua alamat hidup → PIN alamat pertama (ip klien = alamat-1; nol penyebaran); alamat pertama mati → failover connect-time ke alamat kedua (sesi valid); node pelayan dibunuh mid-session → `{"error":"Cannot write"}` GAGAL TOTAL (tanpa re-dial/re-resolusi). Keluarga mekanisme DNS = availability-saja.
- **Koreksi forensik 7.1:** workerqual tri-state PASS/FAIL/UNKNOWN per leg + kelas assignment (c3-research = jalur lab terbukti, native-direct = gagal-tutup jujur hari ini); session_load = jumlah sesi MEASUREMENT ARMED nyata (field Member baru ActiveSessions/ActiveSessionsAt dari heartbeat); CapacityDL/UL direkam sebagai LOAD (EWMA) bukan kapabilitas; headroom & direct-client-reachability = UNKNOWN jujur.
- **Koreksi forensik 7.2:** retirement WGR2 hanya bila WGR3-READY (versi floor + sign-pub valid terattestasi di record — versi saja BUKAN bukti); deferral dihitung (wgr2_retire_deferred, surface admin); kompatibilitas mixed-version terjaga; pensiun terjadi pada heartbeat yang sama dengan attest valid pertama.
- **§8 entrypoint CLI resmi:** tests/official-cli/run.sh — isolasi mount-ns + pin hosts + sinkhole results + -s pin + hash-pin binary + verifikasi pasca-run (server.id/ip/persisted) + evidence lengkap; jalur penolakan teruji. Kelas insiden publikasi tak-sengaja V64/V66 kini struktural mustahil pada jalur ini.
- **7.3 C12:** readback buffer efektif = 425.984 byte di kernel ini (clamp net.core.rmem_max=212992 — efek V66 sebenarnya 208K→416K + qdisc; 4 MiB penuh butuh sysctl operator; catatan fleet). Pemisahan qdisc/TX NOT_RUN di sini (tanpa CAP_NET_ADMIN; CI dsr-lab tetap otoritatif).
- **Rekonsiliasi branch (§9):** 6 branch riset dibandingkan; hanya g3 yang punya commit unik (8); ws-fragment sudah di main sejak V63; 5 lain ter-merge penuh.
- **Verifikasi lokal:** gofmt/build bersih; suite penuh + race pada paket terkait HIJAU pra-dorong; CI pada SHA terdorong = tugas pertama agent berikut.
- **NOL perubahan fleet; nol PASS_REAL; evaluator/threshold tak tersentuh; BETA_READY NO.**

# Current state — V65 fase-1: PENUTUPAN KEAMANAN P0 V64 DIKODEKAN (target identity hardening penuh: validasi respons DNS raw-wire + quorum resolver + TTL authoritative jujur + re-verifikasi record persist + binding endpoint eksak + ServerID wajib; steerplane TANPA default transport — fou-ipip default DIHAPUS; executor steerlink transaksional + verifikasi state aktual; eligibilitas worker DINAMIS dari registry) + WGR3 IMPLEMENTED (identitas relay asimetris per-node ed25519, attest wg2, rolling-compat WGR2, snapshot lock-free — ditemukan & diperbaiki deadlock lock-inversion nyata) + register riset protokol dikonsolidasi (semua mekanisme referral native CLI REFUTED bukti primer; CLI masih 1.3.0) ⇒ gate TAK BERUBAH: G1 P · G2 P · G3 FAIL (DL blocked-external / UL mechanism-absent) · G4 P · G5 RC beta.10 (akumulasi kandidat beta.11: V64 + S0 + relay-view + atribusi + WGR3 + penutupan P0 V65) · G6 NOT_VERIFIED; BETA_READY NO; VPSxxx LOCKED — riwayat V64/V63/V62 di bawah

## 2026-12-31 (sesi keenam) — V65 fase-1 checkpoint (audit forensik + safety closure + WGR3 + konsolidasi riset; NOL perubahan fleet)

**V65-f1 (bukti: [laporan eksekusi](../report/2026-12-31-v65-execution.md) + [register riset protokol](../research/v65-protocol-research-register.md)):**

- **Baseline audit:** HEAD start `46ac534` terverifikasi == origin/main (nol drift); tree bersih; audit forensik Part 4 dieksekusi penuh terhadap sumber (targetid/steerscheduler/steerplane/steerlink/wgtunnel dibaca ulang langsung — semua temuan prompt dikonfirmasi di kode, bukan hanya laporan).
- **Workstream B (penutupan P0) DIKODEKAN:** (1) `STS_C3_TRANSPORT`/`STS_C3_IFACE` kini WAJIB eksplisit — default senyap fou-ipip DIHAPUS + peringatan keras jalur riset-saja; (2) `STS_C3_SERVER_ID` wajib (numeric; gate ServingEligible juga menolak kosong/junk); (3) binding NodeID target via parse URL + kesetaraan hostname EKSAK (kelas pencuri-suffix `strings.Contains` dihapus + regresi); (4) validasi respons DNS raw-wire PENUH (TXID, QR/opcode/RCODE, QDCOUNT, kecocokan section pertanyaan byte-exact, owner-name/tipe/kelas/rdlength) + rantai CNAME di-ikuti (dalam-pesan & lintas-pesan, min-TTL rantai, batas 5 hop); (5) QUORUM resolver ≥2 vantage setuju termasuk ≥1 resolver publik independen — di bawah quorum gagal-tutup (field `DnsQuorum` ter-tanda-tangan); (6) TTL authoritative dihormati EKSAK (MinTTLWindow 60→1 s; umur record == jendela TTL-nya sendiri, tanpa margin sintetis 300 s); (7) record persist di-RE-VERIFIKASI saat config terpasang (signature penanda-tangan sendiri, binding jaringan/target, gerbang serving — gagal = dibuang + audit); (8) eligibilitas worker DINAMIS dari registry ter-tanda-tangan (sehat+reachable+mampu+non-target; `STS_C3_WORKERS` kini override pembatas opsional, anggota non-registry tak pernah eligible); (9) keeper adaptif (TTL/3, lantai 1 s — TTL 1 s dihormati atau gagal-tutup); (10) bobot lease steering mengikuti kapasitas DL terukur (NormalizeWeightDL — arah-terpisah); (11) executor steerlink: add transaksional all-or-nothing + rollback ter-journal (iptables & nft), delete DIVERIFIKASI dengan probe kehadiran — kelas `exit==2`-dianggap-benign DIHAPUS.
- **Workstream C (WGR3) IMPLEMENTED:** pasangan kunci ed25519 relay-sign per-node (`wg_relayid.json`, 0600, atomic, seed terpisah; privat tak pernah keluar node), pubkey menunggangi record member ter-tanda-tangan (`wg_rsig_pub`) dengan attestasi "wg2" tersendiri (mengikuti wg1 yang TAK diubah — controller lama tetap memverifikasi; substitusi = dibuang + dihitung, rotasi identitas sama = valid), format wire `"WGR3" | src | dst | ts | nonce | sig[64]`, jendela kesegaran + ring nonce replay TETAP (tanda-tangan ≠ anti-replay), KEDUA format diterima selama transisi (pengirim memilih WGR3 hanya ke peer yang mem-publish `wg_rsig_pub`). **Temuan live penting:** callback ke peerManager dari jalur kirim engine = lock inversion yang MENDEADLOCK (refreshStats pegang pm.mu → IpcSet → Send → callback → pm.mu) — ditemukan oleh suite penuh (TestTunnelRelayFallback hang, dump goroutine autentik), DIPERBAIKI SECARA DESAIN: snapshot map copy-on-write lock-free di demux. Bukti: 7 test unit/pipeline + **test dua-engine NYATA seluruh frame WGR3** (`TestTunnelWGR3RelayFallback` 21 s) + test jalur heartbeat controller penuh (attest valid masuk record; attest substitusi dibuang, wg_pub tetap).
- **Verifikasi lokal:** `go build ./...` + `go vet ./...` bersih; **suite penuh `go test ./... -count=1` HIJAU 18/18 paket** (wgtunnel 96 s, native 69 s, swarm 33 s, control 7 s); race suite pada paket yang diubah dijalankan sesi ini (hasil di-checkpoint bawah). CI GitHub pada SHA eksak terdorong = tugas verifikasi agent berikutnya (§0.5).
- **Workstream D:** register riset dikonsolidasi (`docs/research/v65-protocol-research-register.md`) — R1–R5 REFUTED bukti primer (katalog emisi 51-kasus, MPTCP, DNS multi-A, redirect HTTP di lane CLI, metadata delegasi), D5/D6 platform-gated, 307 web PROVEN-LAB (K2–K5), C-3′ DL blocked-external / UL banned-relay; **watch 2026-12-31: speedtest.net/apps/cli masih 1.3.0 — QUIET**; kesimpulan jujur: TIDAK ADA mekanisme native CLI yang tersedia hari ini — properti client, bukan celah konfigurasi server.
- **NOL perubahan fleet:** tak ada VPS disentuh, tak ada sesi pengukuran dijalankan, tak ada publikasi; C-3′ tetap OFF di semua .env fleet; gate G3 tetap FAIL; evaluator tak tersentuh; BETA_READY NO.
- **Commit discipline:** instruksi operator (header tugas 2026-12-31): "commit, merge, then push; no other branch except main/master" — mengesampingkan instruksi branch `v65/...` pada master prompt; semua kerja di-commit di main dan didorong ke main saja; branch riset lama tak tersentuh.
- **Antrean operator (tak berubah + tambahan):** VPSxxx-kelas (P0 prasyarat DL_PASS_REAL) · ratifikasi C-3′ produksi · K2–K5 web-handoff · kendaraan beta.11 (kini membawa: mesin V64 + S0 + relay-view + atribusi /download + WGR3 + penutupan P0 V65) · floor penghapusan wg_rkey pasca-WGR3 · catatan: zone TTL 1 s (kudus) kini dihormati jujur → keeper 1 detik (flapping lease = perilaku gagal-tutup yang benar; naikkan TTL zona bila ingin stabil).

# Current state — V64: MESIN PRODUKSI C-3′ + TARGET IDENTITY DNS-BOUND IMPLEMENTED (targetid + SteeringLease + steerlink + steer agent + steer scheduler; semua unit/integration/race hijau) + V64-D1/D2 PASS_REAL (official CLI menerima serving lintas-host dgn cert worker: identitas target 75239, serving VPS-2, atribusi UUID penuh, nonpublishing) + matriks kepatuhan V30/V55 + kualifikasi fleet (0 pasangan viable — prasyarat VPSxxx tak berubah) + UL TECHNICAL NO-GO direstat + watch QUIET ⇒ gate: G1 P · G2 P · G3 FAIL (DL blocked-external / UL mechanism-absent) · G4 P · G5 RC beta.10 (perubahan V64 = kandidat beta.11) · G6 NOT_VERIFIED; BETA_READY NO; VPSxxx LOCKED — riwayat V63/V62-s2/V61 di bawah

## 2026-12-31 (sesi kelima) — V64 checkpoint (target identity + mesin C-3′ + TLS lintas-host PASS_REAL + kepatuhan DSR + upload verdict)

**V64 (bukti: [V64_BASELINE_AUDIT.md](../report/V64_BASELINE_AUDIT.md) + [V64_TARGET_IDENTITY_AUDIT.md](../report/V64_TARGET_IDENTITY_AUDIT.md) + [V64_DSR_COMPLIANCE_AND_QUALIFICATION.md](../report/V64_DSR_COMPLIANCE_AND_QUALIFICATION.md) + [V64_C3_REAL_FLEET_EXECUTION.md](../report/V64_C3_REAL_FLEET_EXECUTION.md) + [V64_UPLOAD_BREAKTHROUGH.md](../report/V64_UPLOAD_BREAKTHROUGH.md) + [V64_OFFICIAL_CLI_ACCEPTANCE.md](../report/V64_OFFICIAL_CLI_ACCEPTANCE.md) + [V64_PRODUCTION_BETA_VERDICT.md](../report/V64_PRODUCTION_BETA_VERDICT.md) + [REQUIREMENT_TRACEABILITY_V64.md](../report/REQUIREMENT_TRACEABILITY_V64.md) + [evidence v64-c3-tls](../report/evidence/v64-c3-tls/README.md) + [evidence v64-upload-watch](../report/evidence/v64-upload-watch/watch-2026-12-31.log)):**

- **Baseline:** fleet 3/3 sehat beta.10 (rev 496), WG overlay 2/2 direct segar, listing 75239+16143 hidup, DNS multi-vantage konsisten; **IP lampiran V64 utk VPS-0 (125.163.142.97) STALE — egress live 125.163.136.19** (motivasi hidup Workstream A); CERT terbitan V63 tetap.
- **Workstream A IMPLEMENTED:** paket `internal/targetid` — record identitas ter-tanda-tangan (hostname+ServerID+NodeID+IPv4+TLS sha256/SAN/notAfter+TTL+resolusi multi-vantage+reachability+rev+nonce+expiry), DNS raw-wire utk TTL, probe TLS full-verification, split-horizon fail-closed; keeper controller (rotasi otomatis rebind; stale → withdraw); config HOSTNAME-saja (literal IP ditolak). Semua 7 temuan audit Part 7 terkonfirmasi & ditutup (V64_C3 §1).
- **Workstream C IMPLEMENTED:** `routeplan.SteeringLease` v2 (terikat target: hostname/ServerID/NodeID/VIP+digest rev identitas; namespace-disjoint dgn lease V15 — diuji), op executor `steerlink` (DNAT-to-local iptables/nft, gate lease V50-S3 + gate alamat-lokal; BUKAN VIP-on-lo), agen swarm `steer_announce/steer_withdraw` (durable-before-ack, kompensasi kernel, loop expiry/stale fail-closed), scheduler controller (allow-list per-worker WAJIB; target selalu dikecualikan; kapasitas-tertimbang; rebind rotasi; withdraw stale). Default OFF; runbook aktivasi tercatat. CI hijau penuh + race hijau.
- **Workstream D PASS_REAL (V64-D1/D2):** official CLI 1.3.0.102 (pin terverifikasi fresh) menyelesaikan sesi PENUH nonpublishing dgn identitas target 75239 yang DILAYANI PENUH oleh daemon VPS-2 (cert `*.an-group.my.id` diterima — lane pengukuran TIDAK menegakkan pencocokan hostname cert; worker tak butuh cert hostname-target; nol pembagian kunci; nol perubahan properties). Atribusi server-side penuh UUID 28CC5639 (dl 65 MB / ul 115,5 MB / 300 udp_loss). **Defek instrumen diungkap jujur:** 2 run pertama tanpa blokir results.speedtest.net → 2 result ter-publish (ID tercatat) sebelum re-run nonpublishing yang mereproduksi veredik yang sama.
- **Workstream B (kepatuhan):** matriks V30/V53/V55 + 8 pertanyaan Part 6 dijawab dgn bukti; interpretasi source-address C-3′ = bukan konstruksi terlarang secara mekanis TAPI butuh ratifikasi operator eksplisit utk produksi (diminta, tidak dianggap); matriks kualifikasi fleet dari bukti terbukti: **0 pasangan viable** (edge VPS-1 RST + uRPF; conntrack VPS-0; VPS-2 tanpa pasangan) — prasyarat VPSxxx tak berubah, mesin otorisasi kini siap kode-lengkap.
- **Workstream E (upload):** dekomposisi koneksi real-fleet (~4 DL + ~4 UL, semua ke satu endpoint — pinned set); semua kandidat multi-node UL tetap tertutup bukti; UL-transit C-3′ tetap INTERMEDIATE riset-saja (V55 S-2); **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS direstat**; pemicu perubahan veredik tercatat presisi.
- **Watch 5-kanal QUIET** (bundle engine commit UNCHANGED_VERIFIED; config-sdk 13-field utuh; OoklaServer sha pin `ce180aa3…`).
- **CI closure:** e5f5b07 run 52937897119 3/3 SUKSES; 7f5a9f7 (fix race keeper) run 52938190541 gagal 2 kelas flake runner-termuat TERDOKUMENTASI (aseseri mid-transition v7b — diperbaiki test-side ber-deadline; outlier loss-coherence C01 — semua floor/rollback/kombinasi lab LULUS di run itu); **final 19100a6 run 52939675687 3/3 SUKSES.**
- **Gate:** G1 P · G2 P · G3 FAIL jujur (DL BLOCKED_EXTERNAL — mesin siap, prasyarat host VPSxxx-kelas; UL mechanism-absent) · G4 P · G5 RC beta.10 (kandidat beta.11 kini: mesin V64 + S0 + relay-view + atribusi /download + WGR3) · G6 NOT_VERIFIED; **BETA_READY NO; VPSxxx LOCKED.** Antrean operator: VPSxxx-kelas (P0) · ratifikasi interpretasi C-3′ produksi (BARU) · observasi mobile UL · WGR3 · kendaraan beta.11.

# Current state — V63: DL REFERENCE LOCKED (C-3' = arsitektur rujukan, baseline ACCEPTED) + reproduksi DL-01 same-day (CI hijau HEAD eksak) + Reference A web-RR reproduced 2 mode (auto 4-endpoint 3,41 GB / pinned single-server) + GAP ATRIBUSI /download web ditemukan & FIXED in-code + UL 5-kanal QUIET + S0 WS-fragment FIXED (cherry-pick adfe6b2, 307 tetap OFF) + relay-view in-tunnel FIXED + VPS0 hnode/operator_confirmed (rekonsiliasi live) + WGR2 exposure verified (desain WGR3 delivered; implementasi = slice berikutnya) ⇒ gate: G1 P · G2 P · G3 FAIL (DL blocked-external / UL mechanism-absent) · G4 P · G5 RC beta.10 (perubahan sesi menunggu beta.11) · G6 NOT_VERIFIED; BETA_READY NO; VPSxxx LOCKED — riwayat V62-s2/V61 di bawah

## 2026-12-31 (sesi keempat) — V63 checkpoint (DL reference lock + reproduce same-day + web-RR dua mode + fix atribusi/S0/relay-view + UL diferensial + VPS0 rekonsiliasi)

**V63 (bukti: [V63_BASELINE_AUDIT.md](../report/V63_BASELINE_AUDIT.md) + [ADDENDUM DL REFERENCE LOCK](OPERATOR_DECISION_ADDENDUM_V63_DL_REFERENCE_LOCK.md) + [V63_DL_REFERENCE_AUDIT.md](../report/V63_DL_REFERENCE_AUDIT.md) + [V63_DL_REAL_FLEET_EXECUTION.md](../report/V63_DL_REAL_FLEET_EXECUTION.md) + [evidence v63-dl](../report/evidence/v63-dl/README.md) + [V63_UL_RESEARCH.md](../report/V63_UL_RESEARCH.md) + [evidence v63-ul](../report/evidence/v63-ul/UL_DIFFERENTIAL_2026-12-31.md) + [V63_UL_HYPOTHESIS_REGISTER.md](../report/V63_UL_HYPOTHESIS_REGISTER.md) + [V63_ALL_CLIENT_COMPATIBILITY.md](../report/V63_ALL_CLIENT_COMPATIBILITY.md) + [V63_SECURITY_AND_RESILIENCE.md](../report/V63_SECURITY_AND_RESILIENCE.md) + [V63_PRODUCTION_BETA_VERDICT.md](../report/V63_PRODUCTION_BETA_VERDICT.md) + [REQUIREMENT_TRACEABILITY_V63.md](../report/REQUIREMENT_TRACEABILITY_V63.md)):**

- **DL reference LOCKED:** `DL_REFERENCE_ARCHITECTURE=C3_PRIME_NODE_CONTROLLED_DSR` (addendum immutable); Reference A (web native RR) tercatat PASS_REAL-mekanisme-platform DENGAN batas terkunci (pool 100% platform, multi-identitas, pin manual = single-server, ko-okurensi node operator NOT_RECORDED, UL single-server). **DL-01 reproduce: CI dsr-lab hijau same-day pada HEAD eksak 944d3a2 (run 52887321500).**
- **Eksperimen real same-day (2 sesi web official, publish normal):** PINNED 20084867851 → 60/60 request ke VPS-1 (single-server total; konfirmasi runtime "mode manual memaksa single"); AUTO 20084909854 → DL 103 GET 4 endpoint HK 3,41 GB (native RR, nol ke node operator — jarak metro), UL 78/78 POST satu host (pemenang PONG). Server-side diverifikasi: GUID auto-session = 0 event di KEDUA F-Node.
- **TEMUNAN+FIX PRODUK: lane `/download` web buta atribusi** — engine menyertakan `?guid=<uuid>` pada SETIAP XHR download (bukti live) tetapi httpapi mengabaikannya (upload tidak — V45). Fix additive: `Options.DownloadSessions` (DownloadAttributer → registry yang sama dgn lane NetGauge/WS; preseden V47); atribusi = byte benar-benar tertulis (interrupted pun tercatat); guid wajib UUID-shape; respons byte-identik. Regresi 2 test (incl. negative). Standar bukti Part 13 untuk sesi web kini mungkin pasca-rilis.
- **S0 FIXED (Part 10 penuh):** audit terisolasi `adfe6b2` (parent byte-identik main; NOL kode 307) — defek FIN-dibuang/per-frame-counting (~5× overcount klien Edge; 9 baris diferensial referensi); cherry-picked + 2 regresi V63 baru (control-frame semantik referensi OK-50010; negative pesan terpisah). **307/handoff TETAP OFF; branch G3 tetap tertahan gerbang operator.**
- **Part 7 WG audit ulang:** Temuan-1 (wg_rkey member-wide via signed snapshot) **MASIH BERLAKU** — desain perbaikan WGR3 (asymmetric signing, rolling-upgrade-safe) delivered; implementasi = slice kode berikutnya. Temuan-2 (relay-view plain-HTTP) **MASIH BERLAKU + bug fungsional baru** (URL `http://https://…` ⇒ fetch tak pernah berhasil di produksi) → **FIXED in-code**: fetch pindah ke in-tunnel RPC + `Status.issued_at` freshness (stale ditolak; zero = peer lama diterima) + tanpa fallback HTTP + 3 test baru (2 unit + 1 integrasi 3-node nyata).
- **VPS0 rekonsiliasi (Part 8.1) live:** deklarasi hnode via route admin (backup lebih dulu) → `class:hnode, state:operator_confirmed` sesuai V57; VPS1/VPS2 fnode/verified tak tersentuh; VPS0 bukan F-Node.
- **UL (Part 5, independen):** reproduce ×2 same-day; **diferensial 5-kanal fresh SEMUA QUIET** (bundle byte-identik `3d1f6c24…`, `upload.connectionStrategies` ABSENT; CLI nol kunci D5/W4; artefak 1.3.1–2.0.0+3.6.0 = 403; config-sdk 13-field utuh; mobile `config/android` **401 batas API-key licensee** — dihentikan jujur, tak difabrikasi; OoklaServer byte-identik pin). Register hipotesis R-UL-1..6: R-UL-1 (Android scope `speedtest`) = UNKNOWN/BLOCKED (jalur sah = perangkat/emulator operator); lifecycle P02/P03 menegaskan tak ada titik multi-endpoint UL setelah seleksi pada client ter-pin.
- **Gate:** G1 P · G2 P · **G3 FAIL jujur (DL_PASS_REAL BLOCKED_EXTERNAL — prasyarat host VPSxxx-kelas; UL_PASS_REAL NOT_VERIFIED — mekanisme absen)** · G4 P (matriks lokal penuh rc=0; race hijau pada 3 paket yang diubah) · G5 RC beta.10 (perubahan sesi = kandidat beta.11: S0 + relay-view + atribusi /download + enabled:false + stun_err) · G6 NOT_VERIFIED; **BETA_READY NO; VPSxxx LOCKED.** Antrean operator: VPSxxx-kelas (P0) · observasi mobile operator (UL) · kendaraan beta.11 · persetujuan WGR3 · G6.

## 2026-12-31 (sesi ketiga) — V62 checkpoint sesi-2 (M11 asli + rilis beta.10 + deployment + penerimaan WG real-fleet + validasi eksternal + matriks edge lengkap)

**V62-s2 (bukti: [laporan eksekusi](../report/2026-12-31-v62-session2-release-deploy-validation.md) + [evidence v62-release-beta10](../report/evidence/v62-release-beta10/README.md)):**

- **Koreksi M11**: `exit $rc` tak-bersyarat di `tests/scale/run.sh` menjadikan matriks WG DEAD CODE — semua run CI sesi-1 hanya baseline WG-off; klaim M11 PASS keliru. Fix `56f4ac9`; **CI 52879585117 pada 56f4ac9: WG 3/10/50/100 SEMUA TARGET MET (100-node overlay 13,8 s frac 0,98) — M11 kini PASS ASLI** (bukti JSON CI-otoritatif di-commit; artifact scale-lab-report memuat baris-baris WG).
- **Rilis beta.10**: kit dari tag `d82cdcd` dibangun di VPS-0 (deterministik + Ed25519 round-trip + tamper-negative + pin launcher lulus); GitHub release 504779434, 13 aset, **13/13 byte-identical terverifikasi dari vantage eksternal**; pohon produk tag == main.
- **Deployment 3/3** (rolling VPS-1→VPS-2→VPS-0, updater ter-tanda-tangan, LKG beta.9, backup per node): bin == kit `6ba17f33…`, hello parity 2.11, semua layanan aktif.
- **WG real-fleet PASS (Part 19)**: 3/3 engine hidup (tunnel IP 100.100.0.1/.2/.3); pasangan controller↔node direct+connected+handshake segar; **pasangan VPS-1↔VPS-2 dibuktikan empiris** (capture UDP 8080 dua arah: keepalive 32 B + frame data 1452/976/944 B); rpc_served 124 dan bertumbuh; relay authorized=3/forwarded=0; attestasi tanpa penolakan. Wart jujur: `stun_err` boot-race transien; `enabled:false` NI (V60) tetap tercatat.
- **Validasi eksternal (Part 15/16)**: official CLI 1.3.0.102 dari sandbox eksternal — 75239 PASS (693 MB DL/172,5 MB UL) dan 16143 PASS (942,9 MB DL/114,7 MB UL), result ID tercatat; kedua sesi SOLO (basis resmi terbukti; distribusi tidak aktif di produksi).
- **Temuan baru — egress VPS-1 uRPF**: SYN spoofed-source (157.20.207.213) terkonfirmasi KELUAR eth0 VPS-1 tetapi NOL tiba di observer VPS-0 ⇒ edge VPS-1 membuang paket egress bersumber asing. Dikombinasikan dgn Q-V61-1 (RST-kill inbound), V54/V61 (conntrack rewrite VPS-0), egress Proxmox VPS-2 yang kuat: **tidak ada pasangan target/worker DSR viable pada fleet 3-node ⇒ DL_PASS_REAL/UL_PASS_REAL BLOCKED_EXTERNAL**; prasyarat = satu host kelas egress-permisif (kelas VPSxxx) sebagai worker untuk target 16143 / target baru untuk worker VPS-2. Resep steering V61 siap dipakai ulang.
- **Branch g3/web-handoff-307 (BARU terdeteksi, sesi paralel operator)**: 8 commit pra-V62 — hook web-lane 307 dormant + LAB-saja + gerbang operator eksplisit (enable fleet DILARANG); TIDAK di-merge; perbaikan WS-fragment Edge (`adfe6b2`) = kandidat cherry-pick rilis berikutnya.
- **Gate**: G1 PASS · G2 PASS · G3 FAIL (eksternal; matriks lengkap) · G4 PASS (flake test locator V7b diperbaiki test-side `cae2636`; run 52881612265 = flake kode-identik) · G5 RC beta.10 SIGNED+PUBLISHED+DEPLOYED 3/3 · G6 NOT_VERIFIED; **BETA_READY NO**; VPSxxx LOCKED. Watch QUIET. Antrean operator: VPSxxx-kelas worker (prasyarat DL/UL_PASS_REAL) · tinjauan WG-SEC-06 · kandidat rilis berikutnya (`enabled:false`, `stun_err`, cherry-pick `adfe6b2`).

## 2026-12-31 (akhir hari) — V61 checkpoint (pilot C-3′ fleet-nyata: infrastruktur steering TERBUKTI; pemblokir edge penyedia presis; rollback terverifikasi)

**V61 (bukti: [laporan eksekusi](../report/2026-12-31-v61-execution.md) + [evidence v61-c3pilot-fou-vxlan](../report/evidence/v61-c3pilot-fou-vxlan/) + [REQUIREMENT_TRACEABILITY_V61.md](../report/REQUIREMENT_TRACEABILITY_V61.md)):**

- **State (langkah 1–4 mandat, baca-saja):** VPS-0 pulih (UP sejak 27-Des; IP publik BARU `125.163.136.19` — info `125.163.142.97` di mandat BASI; forward router selamat); VPS-1+VPS-2 `1.6.0-beta.9` (digest == kit); **VPS-0 kini `1.6.0-beta.9`** (close-out V60 31-Des ~00:00Z pasca-pemulihan host: backup baru → render manifest → signed update committed, bin == kit `0b0789bb…`, LKG beta.8, fleet 3/3 beta.9 rev 491 — Q-V61-3 terselesaikan; koreksi forensik: penyebaran yang terputus tak pernah mencapai backup/render, `.env` masih menunjuk beta.2 saat pulih); 75239 terdaftar (`host_functional=1`); **16143 ABSEN** dari listing (host VPS-2 sehat 3-minggu — Q-V61-2, kelas V56, tidak menurunkan klasifikasi); modul: LXC VPS-2 tanpa ip_vs/ipip/fou TAPI vxlan+bridge bekerja; NAT: router rumah VPS-0 meneruskan **UDP 8080+3902 statis**, Proxmox VPS-2 **hanya UDP 8080**.
- **Infrastruktur steering TERBUKTI LIVE (PASS_INFRA):** (a) fou-IPIP ke VPS-0 — ingress `t-vps0` (encap fou dport 3902) → forward statis → `ip fou` VPS-0 → dekap tunl0 (syarat baru yang ditemukan: alamat dalam `10.99.11.2/32` WAJIB lokal di tunl0; VIP-on-lo DILARANG di worker fleet-nyata — membajak tabel `local` trafik worker→VPS-1 — diganti DNAT-ke-lokal + restorasi conntrack) → SYN-ACK keluar dgn **sumber VIP** (DSR); (b) vxlan-DR ke VPS-2 — `vx61` id 61 port 4789 + `nolearning` (perangkap FDB-learning NAT-remap ditemukan & diperbaiki) + OUTPUT-DNAT ingress→:8080 + nft redirect header-VXLAN di LXC + DNAT steering → ping 4/4, **koneksi TCP penuh ter-steer ke daemon PRODUKSI VPS-2** (metrik `conn_open` dari klien-edge), handshake + data + balasan DSR sumber-VIP di eth0 VPS-2. **Pemblokir V54 (IPIP inbound) SELESAI.**
- **Pemblokir baru yang presis: EDGE penyedia VPS-1** (`45.126.249.249`) mematikan SETIAP sesi yang balasannya datang dari jalur non-/29: RST ~60 ms pasca-data (TTL 51 vs klien 47 = middlebox edge; direplikasi dari 2 vantage klien + port 8081 + **8080 produksi**; matriks wrr 1:1: tepat 4 probe yang ter-steer ke VPS-2 RST, 2 localnode HELLO 2.11 — korelasi sempurna). Mekanisme terbaik: jalur un-NAT pool edge tidak meneruskan paket sisi-WAN bersumber /29 (anti-spoof) — konsisten dgn V54 (paket VIP-sumber yang DITUJUKAN ke VPS-1 lolos; yang ditujukan ke alamat pool tidak). Pembeda terbuka (netem localnode) sengaja tak dijalankan di host produksi → menentukan apakah worker se-metro bisa lolos (Q-V61-4).
- **Rollback deterministik TERVERIFIKASI:** seluruh elemen pilot dihapus (IPVS/fou/vxlan/nft/iptables/unit; `ip_forward` VPS-0 = 0; aturan nPerfServer tak tersentuh); 4/4 HI → `HELLO 2.11`; `/hello` 200 ×3; listing 75239 utuh; tanpa sisa.
- **Implikasi Workstream B:** edge memblokir balasan worker jauh untuk KEDUA arah → setiap hipotesis upload-tanpa-transit kini WAJIB menjawab edge (jalur: Q-V61-1 penyedia / Q-V61-5 vantage overlay / Q-V61-4 pembeda se-metro).
- **Gate: G1 PASS · G2 PASS · G3 FAIL (jujur; edge = blokir eksternal; infrastruktur worker kini terbukti — kemajuan besar dari V54) · G4 PASS (rollback) · G5 n/a (sesi riset) · G6 NOT_VERIFIED → BETA_READY NO; VPSxxx LOCKED.** Antrean operator: Q-V61-1 (P0: edge penyedia) .. Q-V61-5.


## 2026-12-31 — V61 checkpoint (native WireGuard coordination overlay; branch feature/native-wireguard-v61)

**V61** (bukti: [laporan eksekusi](../report/2026-12-31-v61-native-wireguard-integration.md) + [dokumen arsitektur](../architecture/native-wireguard-subsystem.md) + test suite `internal/wgtunnel`):
overlay koordinasi WireGuard native diimplementasikan sebagai library engine
in-process (TUN userspace penuh; classifier tervalidasi berbagi socket UDP
8080 milik daemon; koordinasi prefer tunnel + fallback publik instan;
otorisasi peer hanya dari member record controller-signed; alokator IP
durable; STUN in-band multi-provider; relay encrypted-datagram via
controller; observability admin/wireguard + /swarm/v1/wireguard + --status).
Matriks lokal hijau penuh (build/gofmt/vet/unit 15/race/parity/diferensial/
e2e termasuk battery UDP byte-exact dengan classifier hidup). Status jujur:
IMPLEMENTED + VERIFIED (lab); PASS_REAL fleet menunggu kendaraan rilis
signed (gerbang operator) — TIDAK diklaim. Audit menemukan IPIP produksi
tidak pernah aktif (lab C-3' + leaseplane dormant) → WireGuard kini
fondasi tunnel internal tunggal tanpa konflik routing. Acceptance TIDAK
berubah: G3 FAIL honest, BETA_READY NO, VPSxxx LOCKED.
## 2026-12-31 (akhir hari, sesi kedua) — V62 checkpoint (WireGuard intelligent relay + WG-SEC-01..04 + lifecycle independen + WG scale matrix; merge branch → main)

**V62 (bukti: [laporan eksekusi](../report/2026-12-31-v62-wireguard-intelligent-relay-execution.md)):**

- **Rekonsiliasi branch**: `feature/native-wireguard-v61` @ `36da1ea` (2 commit unik; CI hijau 52832844928) di-audit; TEMUAN: commit 1ac8bee MENGHAPUS bukti V61 (laporan+traceability+16 file evidence) — melanggar mandat Part 12/23 → DIRESTORASI penuh dari main `155db3b` di merge ini. Branch v23/v35/v36/v53: 0 commit unik (terverifikasi).
- **Relay cerdas (Part 8)**: seleksi per-destinasi RTT(A,R)+RTT(R,B) (EWMA RPC in-tunnel + view relay; eligibilitas reachability/saturasi; histeresis 1,25×; penggantian otomatis; deteksi relay-mati via `failSince` [detik, bukan 3 menit — bug produk ditemukan]; reprobe langsung 75 s→10 menit + KEMBALI ke P2P; loop prevention). Controller bukan lagi relay default — SETIAP anggota eligible.
- **WG-SEC-01..04**: atestasi identitas versi "wg1" (substitusi ditolak+dihitung; rotasi sah diterima; floor `1.6.0-beta.10` prerelease-aware — rolling upgrade); frame WGR2 (HMAC kunci relay per-anggota + ts ±90 s + ring nonce + anggaran 600/4800 per menit); cache endpoint hanya dari frame TERVERIFIKASI; resource budget + observability bersih.
- **Lifecycle (Part 10)**: Intercept SEBELUM serving gate di ServeUDP; Suspend hanya menutup TCP (socket UDP tetap untuk overlay; test pin B6 lulus); start-suspended pun tetap mengikat UDP overlay.
- **Scale (Part 11)**: driver `-wg-overlay` + verifikasi konvergensi overlay (target TAMBAHAN 120 s); matriks 3/10/50/100 di run.sh+CI. Lokal: 3 (4 s)/10 (4 s)/50 (13,5 s, frac 0,96) SEMUA TARGET MET; 100-node BLOCKED_TEST_VANTAGE (sandbox 2-CPU gagal thread ke-6 saat 100 engine — kelas lingkungan; CI 4-core otoritatif).
- **Perbaikan bug produk terkait**: alokasi wg_ip pada fixture controller-only (SetWireguard kini terpasang di jalur itu), WgRelay kini diiklankan benar di enroll/heartbeat (dulu hanya RegisterSelf), relayEndpoint.DstToString bentuk rute penuh (salah-klasifikasi roaming).
- **Validasi**: build+gofmt+vet+`go test ./...` 17 paket hijau; race wgtunnel/control/native hijau (wgtunnel marginal 1/3 run di sandbox penuh-beban — kelas timing, diisolasi selalu lulus, jendela wait dilebarkan).
- **Gate**: G1 PASS · G2 PASS · G3 FAIL (edge penyedia V61, Q-V61-1) · G4 PASS · G5 n/a · G6 NOT_VERIFIED; BETA_READY NO. Merge-gate M01..M13/M15 lab-PASS; M11 PASS di CI (matriks WG 3/10/50/100 hijau); M16 PASS (branch f33ff5a run 52861451648 3/3 SUCCESS — dua run merah antara diperbaiki di akar: AUD-34 urutan bind, probe liveness relay terautentikasi, deadlok simultaneous-open dari ping blocking tanpa jitter); M17 PASS (merge main 5cf7905; CI main SHA eksak; tag v1.6.0-beta.10). Release-prep beta.10 di main (VERSION/daemonVersion/launcher/core tag pin koheren + ekspektasi lab installer). Rilis beta.10 + deployment menunggu gerbang itu + antrean operator (tinjauan WG-SEC-06, kendaraan rilis).

## 2026-12-31 — V60 checkpoint (mekanisme-discovery + NI hardening + EI corrections + rilis beta.9)

**V60 (bukti: [laporan eksekusi](../report/2026-12-31-v60-execution.md) + [register riset C60](../docs/research/v60-mechanism-discovery-register.md) + [REQUIREMENT_TRACEABILITY_V60.md](../report/REQUIREMENT_TRACEABILITY_V60.md) + [evidence v60-mechanism-discovery](../report/evidence/v60-mechanism-discovery/) + [evidence v60-ei-corrections](../report/evidence/v60-ei-corrections/) + [evidence v60-release](../report/evidence/v60-release/) ):**

- **Baseline diverifikasi**: origin/main `3f8a544` == audit V59; fleet 3-node sehat (rev 484; VPS-1 pulih otomatis pasca-reboot 30-Des); watch segar SEMUA TENANG.
- **Jalur kritis (Part 26 anti-pasif)**: 6 eksperimen BARU dieksekusi dari vantage VPS-0. Dua narrowing material: (1) H-V49-08 dipensiunkan — defek instrumen (URL build-number); kanal CLI kini UNCHANGED_VERIFIED dgn digest; 3.6.0 TIDAK ADA di kanal mana pun; (2) kanal live-config mobile dibuktikan API-key gated (401, kontrak serde lengkap terpetakan; `sdk/v1/time` publik dgn JWT+rantai ookla-sdk) — prasyarat operator-capture dinyatakan eksak. Desktop QUIET; APK unchanged. G3 tetap FAIL (H55-06 utuh).
- **NI-01..NI-10 TUNTAS**: perbaikan sumber di nodeclass.go/api.go/main.go; suite klasifikasi 30 test; matriks lokal HIJAU (unit 15/15, e2e di netns terisolasi, race). NI-10: **rilis v1.6.0-beta.9** (tag==SHA `1419c20`, CI 52802076772 hijau 3/3, manifest Ed25519 round-trip + tamper-negative, SBOM, 13/13 aset byte-identical) + **deployment VPS-1 ✅ + VPS-2 ✅** (committed beta.9, LKG beta.8); **VPS-0 ✅ pasca-pemulihan** (close-out 31-Des ~00:00Z: signed update committed beta.9; fleet 3/3 beta.9 rev 491; engine NI terbukti hidup di controller produksi dengan kueri platform NYATA — hasil klasifikasi live + satu defek kosmetik `enabled:false` tercatat; report/evidence/v60-release/).
- **EI-01..EI-06 TUNTAS** di tests/v53/dsr-lab.sh + harness mock S1–S8 (blok terkirim) ALL PASS; lantai/evaluator tak diubah.
- **Gate**: G1 PASS · G2 PASS · G3 FAIL · G4 PASS · G5 RC beta.9 SIGNED (process) · G6 NOT_VERIFIED → BETA_READY NO; VPSxxx LOCKED.

## 2026-12-30 — V59 checkpoint (verified node intelligence + pemulihan VPS-1 + konsolidasi lifecycle; nol perubahan gate)

**V59 (bukti: [addendum operator 2026-12-30](OPERATOR_DECISION_ADDENDUM_2026-12-30_V59.md) + [laporan eksekusi](../report/2026-12-30-v59-node-intelligence-executed.md) + [REQUIREMENT_TRACEABILITY_V59.md](../report/REQUIREMENT_TRACEABILITY_V59.md) + [evidence v59-node-intelligence](../report/evidence/v59-node-intelligence/)):**
1. **Baseline:** `main` = `a24f81f` (V58 final) — diverifikasi segar di awal sesi (nol commit pasca-V58 yang perna direkonsiliasi; tree bersih).
2. **Pemulihan VPS-1 (aksi fleet pertama V59, baca-saja):** HOST_ONLINE (boot ±08:45 WIB), DAEMON+EXECUTOR aktif, MEMBERSHIP_HEALTHY rev 484 (healthy+reachable+heartbeat segar, epoch 66), **NodeID terjaga** `n-41c463c2…` (invarian identitas model-node TERBUKTI live lintas outage→rejoin), PUBLIC_REACHABLE (TCP 8080 /hello 200 eksternal, TLS LE valid→2027-03-10), listener TCP+UDP 8080+5060 sesuai properti ter-deploy, dan **listing platform 75239 KEMBALI** ("LUMAJANG NETWORKS", host_functional=1) bersama host — konsisten delisting berbasis-health; OBSERVED. VPS-2 sehat 8080-only + listing 16143 terverifikasi; VPS-0 controller menyajikan discovery ter-tanda-tangan (net-cab5e1b2, locator_rev 8, node_count 3); digest fleet seragam `aa6128a3…` = v1.6.0-beta.8.
3. **Node intelligence terverifikasi (implementasi inti Part 5):** mesin klasifikasi+verifikasi (lihat headline) — 18 test regresi PASS (auto-discovery, pending≠H-Node default, no-demotion saat sumber gagal/listing absen, stale saat listing hilang, konflik duplikat/mismatch, bukti promosi STC, nol otoritas dari klasifikasi, durability restart, nol kueri per-heartbeat, hook enrollment, backoff terbatas, IP-literal jujur, auth rute admin, pembersihan leave, E/pending tak-pernah-eligible, parser bentuk-resmi, error HTTP terbatas). **Bukti live 5.10:** engine + mirror fleet live + kueri platform NYATA mengenali persis tabel operator (VPS0 hnode/operator_confirmed controller+node; VPS1 fnode 75239 "LUMAJANG NETWORKS" listed; VPS2 fnode 16143 "AN . NET" listed) — PASS, artefak [01-live-fleet-node-intel.json](../report/evidence/v59-node-intelligence/01-live-fleet-node-intel.json). Kendaraan rilis ke fleet = keputusan operator (Q-V59-1; preseden V49-Q1).
4. **Lifecycle P01–P25 terkonsolidasi** ([register](../research/official-client-connection-lifecycle-v59.md)): tanpa spekulasi baru — titik keputusan multi-worker sah terawal = P02/P03 (seleksi milik-klien, ter-feed-platform); P04+ pin SATU endpoint; dua bentuk multi-endpoint hidup (multi-registrasi level-seleksi R1; web download round-robin) terkatalog dengan skopenya; register belum-terselesaikan jujur (payload config mobile UNKNOWN/BLOCKED, D5/D6 activation watch, sisi-UL reopening). **Watch segar SEMUA TENANG** (D5/D6 absen; engine web b6ba2b05 UNCHANGED_VERIFIED; config-sdk pin 13-field; OoklaServer stabil byte-identical pin `ce180aa3…159`; kanal artefak CLI vantage-blocked H-V49-08). Nol eksperimen tertutup diulang (disiplin §6.7).
5. **Matriks lokal penuh HIJAU pada tree final:** build + gofmt + vet + `go test ./...` (15 paket) + `-race` control/swarm/native/cmd/sessioneval. **CI exact-SHA tervalidasi:** state akhir `a8f1c47` (paket implementasi `1c376c9` + fix Part 5.5 verifikasi-ulang saat endpoint berubah `a8f1c47`) — GitHub Actions run 52719178296 (1c376c9) dan run 52722183282 (a8f1c47) KEDUANYA build-test/scale-lab/v53-dsr-lab 3/3 SUCCESS tanpa retry. **Acceptance: G1 PASS · G2 PASS · G3 FAIL jujur · G4 PASS · G5 PASS (proses) · G6 NOT_VERIFIED → BETA_READY NO; VPSxxx LOCKED.** Batas teknis presisinya tidak berubah (tak ada mekanisme per-sesi dua-arah multi-node tanpa transit bagi klien ter-pin; jalur sah = watch hari-rilis + rute kondisional operator R1/Custom/aktivasi D5-D6). Antrean: **Q-V59-1** (kendaraan rilis node-intelligence) + yang terbawa (Q-V55-3, Q-V54-2, rute kondisional, sign-off G6, disposisi formal G3).

## 2026-12-30 — V58 checkpoint (CI-flake hardening — kandidat terekam V55b dieksekusi; nol perubahan gate)

**V58 (bukti: [laporan eksekusi](../report/2026-12-30-v58-ci-hardening-executed.md) + [REQUIREMENT_TRACEABILITY_V58.md](../report/REQUIREMENT_TRACEABILITY_V58.md) + [evidence](../report/evidence/v58-ci-hardening/README.md)):**
1. **Kelas re-attempt rr-alignment di lab DSR V53 (kandidat persis yang terekam di V55b §8):** helper `attempt_floors` — bila sesi resmi EXIT=0 tapi peran WAJIB di bawah lantai evaluator, kombinasi yang SAMA dijalankan ulang maksimal 2 kali (env `V53_LAB_MAX_RR_RETRIES`, 0 = matikan) dengan label bersuffix (C012-r2/r3); SETIAP run (gagal & sukses) tetap terekam di v53-attempts.jsonl; penggunaan dicetak di summary + anotasi publik (disclosed per Part 18); setelah budget habis, miss dilaporkan persis seperti sebelumnya. Lantai/threshold TIDAK PERNAH diubah. Pembaca loss-coherence & no-inflation dipindah ke semantik baris-terakhir-yang-cocok (regex base atau -rN).
2. **Starvation tanpa error di TestUDPPortsIndependentBinding:** jalur default (timeout 30 s TANPA error dari ListenAndServe — kelas lingkungan V55b run 52410736374) kini retry dengan port segar (budget 3 percobaan total, t.Logf tiap retry) sebelum gagal dengan alasan jujur; jalur bind-error tetap gagal cepat dengan alasan aslinya (perbaikan V27 tidak berubah).
3. **Validasi lokal jujur:** blok helper diekstrak VERBATIM ke harness mock — S1 (pass langsung), S2 (split degenerat pulih di -r2), S3 (miss permanen: tepat 3 attempt, 2 re-attempt ter-disclose), S4 (budget 0 = langsung bad), S5 (LAST_* kosong aman di set -u) — SEMUA PASS. Sandbox sesi ini tidak punya toolchain Go/netns → CI tiga-job adalah matriks otoritatif (aturan repo sendiri).
4. **Watch & probe fleet dari vantage BARU (baca-saja):** CLI config API TENANG (nol kunci D5/D6); config-sdk TENANG (nol field referral); lookup serverhost/server= DIABAIKAN API dari vantage ini dan index search tak reliable → kehadiran 75239/16143 UNVERIFIED di sini (vantage-blocked, H-V49-08); probe /hello VPS-1 (direktif pertama V57 dieksekusi) DAN kontrol VPS-2 sama-sama UNREACHABLE (proxy egress memblokir 8080 eksternal) → VANTAGE-BLOCKED, bukan status host.
5. **Acceptance tidak berubah: G3 FAIL jujur, BETA_READY NO, VPSxxx LOCKED.** Nol peluncuran klien resmi; nol mutasi fleet/DNS/registrasi; Q-V56-1/Q-V56-2 tetap di operator; direktif V57 (probe VPS-1 tiap sesi — dieksekusi & vantage-blocked; VPS-2 target pengganti sementara) berlaku.

> Headline sesi sebelumnya (V57, 2026-12-30): V57 REKONSILIASI TAXONOMY TUNTAS: audit menyeluruh §3.13 dieksekusi (seluruh definisi F/STC/H/E + semua referensi VPS-0/1/2 diperiksa di dokumen aktif, arsitektur, kontrak, riset, master prompt, inventory, installer, membership/scheduler/evaluator/source, tests) — 3 kontradiksi aktif ditemukan & didisposisi (Constitution TERKUNCI §2.2 'VPS-2 STC Functional' = konflik REKAM tanpa edit sesuai aturan locked-file + superseded oleh inventaris §3.9; architecture.md §7 + README fleet bullet = dikoreksi berlabel tanggal); VPS-2 = F-Node Server ID 16143 TERVERIFIKASI SEGAR (bukan pending); VPS-0 eksplisit H-Node + Controller; checklist 3.14 12/12 TERPENUHI dengan bukti; kode/installer/tests BERSIH dari logika klasifikasi (model peran runtime + health = sesuai §3.11); arahan operasional: VPS-1 diabaikan sementara tapi SETIAP SESI di-probe pertama kali, VPS-2 = target resmi PENGGANTI SEMENTARA; gate: G1/G2/G4/G5 PASS, G3 FAIL jujur, G6 NOT_VERIFIED → BETA_READY NO; VPSxxx LOCKED


## 2026-12-30 — V57 checkpoint (rekonsiliasi taxonomy & inventaris operator §3.7–3.14 — audit tuntas)

**V57 (bukti: [addendum mengikat 2026-12-30](OPERATOR_DECISION_ADDENDUM_2026-12-30_TAXONOMY_RECONCILIATION.md) + [laporan audit](../report/2026-12-30-v57-taxonomy-reconciliation-audit.md) + [bukti segar](../report/evidence/v57-taxonomy-audit/)):**
1. **Arahan operasional operator:** VPS-1 diabaikan sementara (host down, V56) tapi **setiap sesi di masa depan WAJIB me-probe VPS-1 lebih dulu** (kesadaran saat kembali aktif); **VPS-2 = target resmi pengganti sementara** untuk pekerjaan sisi-target ter-autorisasi selama VPS-1 mati (direktif operasional dalam skenario F2 yang sudah terekam — matriks terkunci 01/12/02/012 TIDAK berubah).
2. **Audit §3.13 tuntas** (semua permukaan wajib diperiksa — lihat tabel lengkap di laporan): definisi kanonis tunggal = parent `SWARM_NODE_MODEL.md` (dibaca penuh) + addenda operator; **kode/installer/templates/tests/evaluator/membership BERSIH dari logika klasifikasi** (model peran runtime + health state = persis tuntutan §3.11; nol fork per-klasifikasi).
3. **Tiga kontradiksi & disposisi:** (a) Constitution TERKUNCI §2.2 baris "VPS-2 (STC Functional classification)" = KONFLIK DIREKAM tanpa edit (aturan locked-file V55 §2.3) — superseded untuk semua keperluan kini oleh inventaris §3.9 (VPS-2 = F-Node 16143); paragraf substantif Constitution di bawahnya tetap berlaku penuh; (b) `docs/architecture/architecture.md` §7 — koreksi berlabel tanggal (VPS-2 = F-Node 16143 terverifikasi + deployed; VPS-0 eksplisit H-Node + Controller; catat outage VPS-1 + target-pengganti); (c) bullet fleet `README.md` — ditulis ulang ke inventaris kini. Sejarah TIDAK dihapus (baris lama dipertahankan di bawah header koreksi).
4. **Server ID VPS-2 terverifikasi segar 2026-12-30: 16143 "AN . NET"** (platform-sourced) — instruksi §3.9 "verifikasi ID VPS-2" TERPUHI dengan bukti auditable; repo mencatat VERIFIED (bukan pending). VPS-1 = 75239 berdiri (absen listing platform selama outage = keadaan teramati, BUKAN demosi — aturan §3.10 sendiri).
5. **Checklist 3.14: 12/12 TERPENUHI** dengan bukti per-butir (tabel di laporan audit §4). Nol perubahan kode/gate/dokumen-terkunci; tiga koreksi = konsistensi dokumentasi yang diwajibkan audit operator sendiri. **Acceptance tidak berubah: G3 FAIL jujur, BETA_READY NO, VPSxxx LOCKED.** Antrean: Q-V56-1/Q-V56-2 (pemulihan host + portal Ookla 75239) + probe-VPS-1-pertama-tiap-sesi + Q-V55-3 + Q-V54-2 + rute kondisional.

## 2026-12-30 — V56 checkpoint (insiden operasional terdeteksi: host VPS-1 down + listing platform 75239 absen — dua item P1 operator)

**V56 (bukti: [laporan insiden](../report/2026-12-30-v56-vps1-outage-detected.md) + [evidence v56-vps1-outage](../report/evidence/v56-vps1-outage/)):**
1. **Host VPS-1 (45.126.249.250, F-Node 75239) DOWN sejak ±22:12 WIB 2026-12-29** (controller last_seen 22:12:03 WIB; V55c masih melihatnya sehat 11:19 WIB). Terverifikasi dari 3 vantage independen (ICMP/TCP 8080/443/3902 semua gagal); gateway .249 + pool egress .131 tetap ping-OK (subnet hidup, murni host-level); DNS tetap benar. Semua kanal akses agen (UAEG 3902, SSH 22, daemon 8080) mati bersama host → **pemulihan hanya via provider console = Q-V56-1 (P1, operator)**. Swarm tetap berfungsi sesuai desain: controller + VPS-2 sehat (membership rev 483, VPS-1 `health: offline` benar), discovery jalan.
2. **Listing platform 75239 absen** (serverhost=speedtest.lumajangnetworks.my.id → servers: [] pada 00:41 WIB 30-12; kemarin V55c masih 75239; kontrol VPS-2 → 16143 tetap ada) → klien resmi tidak dapat memilih 75239 selama listing hilang (auto-select tak melihat; -s eksplisit gagal). Penyebab/durasi TIDAK DIKETAHUI dari vantage manapun (delisting berbasis health saat host down = mekanisme plausibel, dilabel demikian, tidak diassert). Sesuai aturan §3.10 model node sendiri ("jangan demote F-Node terkonfirmasi operator hanya karena layanan verifikasi eksternal tak tersedia"), **klasifikasi F-Node VPS-1 TIDAK didemote** — status listing direkam jujur tanpa penyebab karangan. **Q-V56-2 (P1, operator): cek portal host Ookla untuk 75239 setelah host pulih.**
3. **Mandat turn ini (model node kanonik 3.7–3.12) telah TUNTAS sebagai V55c** — diverifikasi segar sesi ini: `ad6314b` == origin/main, CI run 52440076904 SUCCESS attempt-1; addendum VERBATIM + bukti + rekonsiliasi dokumen semuanya berdiri. Sesi V56 bersifat baca-saja penuh (nol mutasi fleet — host target mati; nol peluncuran klien).

## 2026-12-29 — V55c checkpoint (penambahan model node kanonis operator — matriks klasifikasi 3.7–3.12 + kredensial fleet segar; verifikasi baca-saja; nol mutasi)

**V55c (bukti: [addendum operator VERBATIM](OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md) + [laporan eksekusi](../../report/2026-12-29-v55c-node-model-addition-executed.md) + [evidence](../../report/evidence/v55c-node-model-addition/)):**
1. **Penambahan operator "CANONICAL NODE MODEL ADDITION" (§3.7–3.12) tercatat mengikat VERBATIM** — matriks: klasifikasi node (F/STC/H/E) · klasifikasi vs peran administratif · bantuan & target pengukuran · inventaris node kini/masa-depan (+ disiplin verifikasi registrasi resmi per-field) · state & eligibilitas · promosi/generalisasi/acceptance. Aturan struktural: klasifikasi TIDAK memberi otoritas administratif; satu produk/NetworkID/Master Controller/enrollment generik (larangan overengineering §3.12-E: tanpa fork implementasi/protokol/installer/Swarm per-klasifikasi); H-Node & STC-Node BOLEH menyumbang payload pengukuran asli saat eligibel sah, E-Node TIDAK PERNAH; relay payload pengukuran DILARANG bagi semua; ONLINE/REACHABLE/heartbeat/sukses-tunnel TIDAK otomatis = SERVING_ELIGIBLE (eligibilitas per-arah, berbasis bukti); promosi STC→F butuh persetujuan eksternal Ookla NYATA (tanpa bypass CAPTCHA, tanpa Server ID fabrikasi). Matriks kombinasi terkunci 01/12/02/012 TIDAK berubah; skenario generalisasi F2-A/F2-B/F-N/H-A/STC-A/CONCURRENT-F/SCALE-100 = validasi ADDITIVE masa-depan, BUKAN klaim kapabilitas hari ini.
2. **Kredensial UAEG segar terverifikasi LIVE (baca-saja): ketiga node** — VPS-0 `k-d9834a02579c`, VPS-1 `k-989de2e67eb8`, VPS-2 `k-5f18f8cfac20` (UAEG v1.1.8). **Q-V55-1 SELESAI**: operator mencetak kunci VPS-1 baru (bukan mengambil /root/v54-rotation.txt); secret pra-rotasi tetap mati. Nol material kredensial disimpan di repo.
3. **Registrasi F-Node diverifikasi ulang platform-sourced (GET pasif `serverhost=`):** VPS-1 = **75239** ("LUMAJANG NETWORKS"), VPS-2 = **16143** ("AN . NET"), keduanya `host:8080` + `host_functional=1` — instruksi inventaris 3.10 "verify exact Server ID" (VPS-2) tertutup bukti terverifikasi, konsisten V55-06.
4. **Observasi live VPS-1 pertama sejak V54** (V55 buta karena kredensial mati): instalasi native sehat di bawah `speedtestserver-node.service` (+ executor, aktif sejak 2026-12-27), `/hello` 200, `.env` di locator kanonik V44. **Fakta baru (OBSERVED): daemon VPS-1 bind TCP+UDP `5060+8080`** sesuai properti ter-deploy (`tcpPorts/udpPorts = 5060,8080`) = ekstra kepatuhan-eksternal operator eksplisit per V55 §6 (kebijakan host publik Ookla: 8080 DAN 5060) — 5060 BUKAN fallback proyek; disposisi per-host tetap Q-V55-3. VPS-0 & VPS-2 tetap 8080-only.
5. **Snapshot membership controller-signed:** `net-cab5e1b2` rev 481, locator rev 7, `master_api` kanonik; 3/3 anggota `healthy`+`reachable` di `v1.6.0-beta.8` dengan Swarm NodeID (VPS-0 `controller+node` `n-878cd6ff…`; VPS-1 "LUMAJANG NETWORKS" `n-41c463c2…`; VPS-2 "AN-GROUP" `n-d9da0edc…`) — basis bukti live untuk field verifikasi-registrasi 3.10. DNS: ketiga domain kanonik resolve ke IP live.
6. **Tidak dieksekusi sesi ini (disiplin):** nol perubahan kode (3.11 eksplisit: pakai ulang model state level-sumber — tanpa enum/layanan baru demi matriks); nol kontak armada kandidat ~100 node (premis operator; inventaris menunggu akses resmi operator; tidak ada klaim jumlah klasifikasi dalam armada kandidat); nol peluncuran klien resmi; nol mutasi host/DNS/Cloudflare/registrasi; VPSxxx tetap LOCKED. **Acceptance tidak berubah: G3 FAIL jujur · BETA_READY NO · VPSxxx LOCKED.** Antrean operator: Q-V55-3 (5060) · Q-V54-2 (worker IP-publik) · rute kondisional H52-10/Custom/D5-watch.

## 2026-12-29 — V55 checkpoint (mandat: FINAL ARCHITECTURE LOCK — rekonsiliasi menyeluruh)

**V55 (bukti: [addendum operator 2026-12-29](OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md) + [laporan eksekusi](../../report/2026-12-29-v55-final-architecture-lock-executed.md) + [REQUIREMENT_TRACEABILITY_V55.md](../../report/REQUIREMENT_TRACEABILITY_V55.md) + [register riset V55](../../report/V55_RESEARCH_REGISTER.md) + [evidence](../../report/evidence/v55-architecture-lock/)):**
1. **Addendum operator V55-01..09 tercatat mengikat** — 100+ node kandidat heterogen (premis deployment nyata, bukan hipotesis); jaminan TCP/UDP 8080 publik per anggota (NAT fronting TIDAK otomatis mendiskualifikasi); single-port 8080 (5060 BUKAN fallback proyek); konsep WireGuard + terowongan KOORDINASI diizinkan (definisi fungsional relay V55-05: transit payload pengukuran antar-anggota tetap DILARANG mutlak); VPS-2 = F-Node resmi **Server ID 16143** ("AN . NET", diverifikasi read-only API platform 2026-12-29) berdampingan VPS-1 **75239**; F-Node masa-depan generik (tanpa hardcode 75239); distribusi tak-rata diterima; lantai G3 TIDAK berubah (≥2 host per arah, ≥1.000.000 byte/host).
2. **Audit port live (baca-saja MCP, OBSERVED):** daemon VPS-0 & VPS-2 = TCP+UDP `*:8080` SAJA (nol listener 5060; uaeg 3902/3903 = infrastruktur manajemen operator, bukan dependensi runtime Swarm); template deployment sudah 8080-only; **default port kode (file properties hilang/kunci kosong) diubah 8080-only** (V55-03 "no silent 5060 fallback"; test diperbarui; gofmt/vet/test/build hijau); root `OoklaServer.properties` tetap baseline referensi resmi byte-stable (sha ter-pin `tests/config/parity.sh`, tidak diedit). Konflik eksternal terdokumentasi: dokumentasi hosting resmi Ookla mensyaratkan 8080 DAN 5060 pada host speedtest.net publik (Network Acceptance Policy; sumber diverifikasi 2026-12-29) → disposisi operator Q-V55-3; layanan terdaftar DIPERTAHANKAN apa adanya.
3. **Watch segar (vantage baru, 2026-12-29): SEMUA KANAL TENANG** — config CLI nol kunci D5/D6 (connectionStrategies/serverCount/…); CLI-artefak semua probe 403 = **UNREACHABLE** (H-V49-08; klasifikasi watch tool DIPERBAIKI — 403 tidak lagi dicetak "unchanged"; hanya 200+digest = VERIFIED); web-bundle commit tak terlihat di landing = UNVERIFIED; config-sdk pin 13-field bertahan; **OoklaServer stabil byte-identik pin `ce180aa3…159`** (diunduh + sha256 dicocokkan).
4. **Temuan infrastruktur:** kredensial VPS-1 yang diberikan sesi ini **terverifikasi MATI** (HTTP 401 "invalid or revoked bearer token" — secret pra-rotasi V54; kunci hidup `k-6d9078dddd1a` menunggu pengambilan operator /root/v54-rotation.txt = Q-V55-1); `.env` VPS-2 masih memakai bootstrap locator basi `controller.lumajangnetworks.my.id` (record → 36.90.174.87; node tetap sehat via mekanisme discovery V44 — Guest/P2P; koreksi diantrekan Q-V55-2, tidak dimutasi sesi ini).
5. **Reklasifikasi bukti V54 (Part 6.2):** "DSR egress PROVEN" → **PARTIAL** — pelintasan ICMP bertanda-payload + id ICMP utuh = observasi kelayakan jaringan, BUKAN bukti pengukuran DSR TCP ujung-ke-ujung dan BUKAN bukti konklusif preservasi alamat sumber (capture di belakang edge penulis-ulang alamat tak bisa menetapkan sumber asal secara independen). Laporan V54 dipertahankan sebagai sejarah; koreksi tercatat di addendum S-5 + register riset V55.
6. **Batas teknis tetap jujur:** untuk klien resmi ter-pin, mekanisme per-sesi multi-node DUA arah tanpa transit TIDAK tersedia hari ini (mesin multi-server ada di 20 biner namun platform-gated D5; UL multi-node REJECTED pada semua klien teruji; fabric alamat-bersama terlarang V30 §2). Watch hari-rilis = satu-satunya jalur deteksi sah; jalur operator-side (H52-10 multi-registrasi, Speedtest Custom) tetap terbuka di antrean. Acceptance tak berubah: **G3 FAIL, BETA_READY NO, VPSxxx LOCKED.**

## 2026-12-29 — V55b checkpoint (mandat lanjutan "sampai selesai" — X7 dual-stack runtime + Q-V55-2 + perbaikan updater + watch)

**V55b (bukti: [report/2026-12-29-v55b-continuation-executed.md](../report/2026-12-29-v55b-continuation-executed.md) + [evidence v55b-x7-dualstack](../report/evidence/v55b-x7-dualstack/) + [evidence 07-locator-fix](../report/evidence/v55-architecture-lock/07-q-v55-2-vps2-locator-fix.txt) + [register riset diperbarui](../report/V55_RESEARCH_REGISTER.md)):**
1. **X7 DUAL-STACK DITUTUP RUNTIME (varian terakhir koridor multi-record yang belum teruji — tercatat "owed" sejak V39 §3):** dengan hostname terdaftar membawa record A (mock v4) DAN AAAA (mock v6), KEDUA klien resmi ter-pin (1.3.0.102 `84645c4e…` + 1.2.0.84 `31f1124c…`, keduanya sha-terverifikasi pra-peluncuran) **menjalankan SELURUH sesi pada SATU family saja** — IPv6 pada semua run dual (3×, termasuk kontrol urutan terbalik), **endpoint family kedua menerima NOL koneksi dan NOL payload**; tidak ada pembelahan lintas family. **Fakta runtime baru: sesi resmi PENUH (DL 16,1 GB / UL 2,5 GB + 791 event loss UDP) berjalan di atas IPv6 murni** pada kedua klien. Jalur instrument: kelas ter-ratifikasi P1(a) (namespace-hosts privat pada hostname registrasi sendiri; results.speedtest.net ditolak loopback; persisted=false 7/7). Implikasi penempatan (bukan distribusi): AAAA pada hostname terdaftar = endpoint TER-PIN untuk klien dual-stack (sama keluarga dengan multi-A B5/S3).
2. **Q-V55-2 DIEKSEKUSI DI FLEET:** `.env` VPS-2 dikoreksi ke locator kanonik `speedtest.yapsidarussalam.or.id` (backup byte-exact `.env.bak-v55b-20261229`; restart bersih 3,3 dtk; terverifikasi: enrolled, master_locator rev 7 kanonik, probe controller 200, /hello 200, listener 8080-only).
3. **Defect updater (Part 14.1) DIPERBAIKI + 4 tes regresi baru (U18–U21):** pemulihan fase jurnal `rolledback` (sebelumnya dibuang diam-diam, service bisa tertinggal berhenti); **validasi digest LKG pada jalur rollback OTOMATIS** (sebelumnya hanya jalur eksplisit); probe pasca-rollback kini jujur dilaporkan; commit state `--rollback` dicek (gagal = exit 1 jujur, jurnal dipertahankan); jurnal pra-swap untuk rollback eksplisit; `lkg_save` gagal-cepat (kegagalan save membatalkan update SEBELUM swap); `fsync_dir` untuk durabilitas rename. Lab installer penuh hijau lokal pada state final.
4. **Watch kanal-web DIPERBAIKI (menutup celah "commit tak terlihat"):** engine web ter-inline di bundle aplikasi content-addressed `r.cdnst.net/assets/index-<hash>.js`; watch kini mengunduh + memverifikasi commit engine `b6ba2b05` DI DALAM bundle (hari ini UNCHANGED_VERIFIED; sha bundle `3d1f6c24…`), alarm hanya pada kunci reopen presisi `upload.connectionStrategies` (0 hit; mesin `connectionStrategies` = 3 hit = kondisi berdiri V52, bukan alarm palsu). Siklus penuh: TENANG.
5. Antrean operator: Q-V55-1 (P0, secret VPS-1 — tetap pemblokir) · Q-V55-3 (5060 host terdaftar) · Q-V54-2 (worker IP-publik untuk pilot DL C-3') · rute kondisional H52-10/Custom/D5-watch. **Acceptance tidak berubah: G3 FAIL jujur (koridor multi-record kini tertutup bukti di SEMUA varian tercatat: pin-first, failover seleksi, abort mid-sesi, no-delay-race, no-family-split) · BETA_READY NO · VPSxxx LOCKED.**

## 2026-12-28 — V54 checkpoint (mandat: charter operator terlampir [berlabel V48, dieksekusi sebagai V54 — repo pasca-V53] + kredensial fleet penuh; fokus: kelayakan real-fleet jalur C-3' delegated-distribution + penutupan P0 rotasi)

**V54 (bukti: [report/2026-12-28-v54-c3pilot-feasibility-executed.md](../report/2026-12-28-v54-c3pilot-feasibility-executed.md) + [REQUIREMENT_TRACEABILITY_V54.md](../report/REQUIREMENT_TRACEABILITY_V54.md) + [report/evidence/v54-c3pilot-feasibility/](../report/evidence/v54-c3pilot-feasibility/)):**
1. **Kelayakan real-fleet C-3' terjawab per-kaki dengan eksperimen:** kaki DSR/egress (worker→klien dengan sumber VIP 45.126.249.250) **TERBUKTI HIDUP dari KEDUA worker yang di-NAT** — paket raw-socket bertanda payload dari VPS-2 (Proxmox LXC) dan VPS-0 (router rumah) melintasi NAT+internet dan TERSAMPAI di segmen VPS-1; salinan VPS-2 dengan **id ICMP utuh = nol pemrosesan conntrack** (masquerade per-subnet tidak menyentuh sumber palsu) — asumsi lama "NAT membunuh DSR" DIBANTAH untuk NAT masquerade yang match-per-subnet. Kaki inbound IPIP **TERBLOKIR untuk semua worker saat ini**: VPS-2 bahkan tak bisa membuat device ipip ("No such device", modul tak tersedia di LXC) + NAT-nya per-port; VPS-1 terbukti memancarkan paket proto-4 terenkapsulasi (tcpdump) namun TAK ADA yang tiba di VPS-0 (listener proto-4 = nol; inner ping 0/6) — proto-4 mati di hop NAT. **Pilot PASS_REAL C-3' TIDAK dieksekusi pada komposisi fleet saat ini; unlock = SATU member baru ber-IP publik langsung (non-NAT) + ip_vs/ipip** (spesifikasi pengadaan di antrean operator Q-V54-2; antrean V53 pilot `tests/v53/dsr-lab.sh` tetap hijau CI).
2. **Ingress VPS-1 TERBUKTI siap:** ipvsadm v1.31 terpasang (tabel IPVS tidak pernah diisi — endpoint resmi 75239 melayani normal sepanjang sesi, /hello 200 lokal+eksternal tiap langkah), modul dimuat-dihapus bersih, semua perubahan direversi penuh.
3. **Watch cycle segar — SEMUA kanal TENANG:** kunci D5/D6/W4 absen pada config live; kanal artefak CLI 403 (H-V49-08 menetap); config-sdk 13-field pin bertahan; **kanal stabil OoklaServer byte-identik dengan pin `ce180aa3…159`** (dapat diunduh dari vantage ini). Semua kondisi pembuka-ulang register UNMET.
4. **P0 keamanan DITUTUP:** secret UAEG VPS-1 yang terpapar di riwayat publik **di-ROTASI dan diverifikasi MATI** (k-9906c5d6c249 → k-6d9078dddd1a; HTTP 401 "invalid or revoked" pada secret lama); secret baru hanya tersimpan di /root/v54-rotation.txt (600) di VPS-1 menunggu pengambilan operator (Q-V54-1); daemon tak terpengaruh; riwayat git tidak ditulis-ulang. Prasyarat audit G6 tereksekusi — sign-off tetap milik operator.
5. Fleet sehat 3/3 pada v1.6.0-beta.8 (digest identik `aa6128a3…`); temuan higienis: "load 8.3" VPS-2 = beban kernel host Proxmox bersama (proses kontainer sendiri idle — caveat kapasitas); klien resmi CLI 1.2.0.84 pin `31f1124c…` tersedia di VPS-1. Nol peluncuran klien resmi sesi ini (tak ada mekanisme yang bisa diuji terhadapnya; AUD-36/44 dipegang). **Acceptance tidak berubah: G3 FAIL jujur · BETA_READY NO · VPSxxx LOCKED.** Antrean operator: Q-V54-1..6 (ambil secret baru; procurkan satu worker ber-IP-publik; jalankan ulang instrumen sesi ini → pilot; disposisi G3 formal; item Q-V53 terbawa; penempatan ulang LXC VPS-2 bila ingin worker-role).


## 2026-12-28 — V53 checkpoint (mandat V53: deep multi-connection control RE — vonis CONDITIONAL GO; backfill V52 + V53)

**Backfill singkat V52 (2026-12-27/28, belum ter-checkpoint saat itu):** mandat RE client-control tuntas dengan 16 laporan `report/V52_*.md` — RE-6 naik kelas VERIFIED-dinamis; upload web multi-server REJECTED level kode; download round-robin web = satu-satunya mekanisme multi-endpoint hidup (client-side); dua permukaan platform baru (kanal pesan config `message.priority=warning|fatal`; `clientAuth+guid` di config-sdk); G3 tetap FAIL. Register + traceability + evidence `report/evidence/v52-mandate/`.

**V53 (2026-12-28, bukti: [report/2026-12-28-v53-mandate-execution.md](../report/2026-12-28-v53-mandate-execution.md) + 20 laporan `report/V53_*.md` + [REQUIREMENT_TRACEABILITY_V53.md](../report/REQUIREMENT_TRACEABILITY_V53.md) + [report/evidence/v53-mandate/](../report/evidence/v53-mandate/) 120 file + manifest):**
1. Mesin multi-server UNIVERSAL: 20 biner CLI (12 platform) + aplikasi desktop Windows resmi (kanal MSI TERBUKA; `libooklasuite.dll` + config resmi live `api/windows/config.php` — kunci strategi ABSENT) + APK Android resmi ter-tanda-tangan Ookla (engine "Ookla SharedSuite/1.0"; vocabulary strategi terkaya termasuk scope `speedtest`; kanal config remote `sdk/v1/*` kontrak terpetakan, payload live UNKNOWN/BLOCKED). Nol kanal alamat alternatif di semua biner.
2. Multi-A browser DIBANTAH runtime (E-A RUN1/2 ter-arsip: pin-first 24/24 dua urutan; E-B2: clamp TTL Chromium >=60 s, kueri ke-2 +63,09 s) → multi-A = placement per-epoch + failover saja (konsisten P5/D3).
3. Runtime segar: web-auto 1,95 GB download lintas 4 endpoint SATU GUID + upload 146/146 satu server (publish `result/20072990416`); single.speedtest.net runtime VERIFIED; CLI resmi ke 75239 dengan atribusi end-to-end server-side (GUID == UUID registry; rekonsiliasi dl 1,066x / ul 1,013x; 353 event; 38 koneksi).
4. Audit kapasitas: tanpa model headroom/reservasi/admission fleet; routeplane VIP/ECMP non-fungsional di bawah V30 §2 (usul nonaktif-default); PONG-steering sudah dihapus (AUD-35) — distribusi konkuren saat ini murni seleksi natural klien.
5. §16: SATU kredensial aktif operator terpapar (secret UAEG VPS-1 di evidence V45, 24 commit, terverifikasi masih valid) → **ROTASI WAJIB P0**; 26 file bukti disanitasi (manifest sha256); scanner/sanitizer kategorilengkap di-commit `tools/v53-secret-scan.py`; history tidak di-rewrite.
6. **Sesi kembar V53 (merged `379e3a8`):** sesi paralel merekam addendum operator MENGIGAT [V53 DELEGATED DISTRIBUTION](OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md) (distribusi harus JALAN; node boleh bertindak atas nama vps1) + lab C-3' node-controlled steering (IPVS+IPIP+DSR; CLI resmi nonpublishing; kombinasi G3 01/12/02/012; koordinator payload-free; DL no-transit; CI run #918 PASS_LAB; TANPA klaim gate PASS; §0.7 final tetap OPEN) + `tools/v53-watch.sh`. RE client-side sesi ini = fondasi keputusan tersebut.
7. **Vonis CONDITIONAL GO:** G3 dua-arah + delegasi identitas tetap TERTUTUP untuk klien ter-pin; tiga rute kondisional operator: R1 multi-registrasi satu-metro (H52-10; download multi-node per sesi web), R2 Speedtest Custom Premium (produk resmi "testing against your own private servers"), R3 aktivasi platform (watch P0). Gate: G1/G2 preserved · G3 FAIL · G3-D PASS · G4 FAIL-terkendali · G5 PASS proses (audit independen pra-push direkonsiliasi) · G6 audit PASS, sign-off menunggu ROTASI. BETA_READY NO / VPSxxx LOCKED tidak berubah; antrean operator diperluas Q-V53-1..6 (rotasi UAEG; disposisi H52-10; evaluasi Speedtest Custom; status routeplane; AUD-35; disposisi formal G3).


# Current state — V50 TUNTAS: antrean operator V49-Q1/Q2/Q3 DIEKSEKUSI PENUH — rilis v1.6.0-beta.7 (perbaikan remote-crash N1 CRITICAL) + v1.6.0-beta.8 (penutupan backlog keamanan 5 item, masing-masing dengan tes regresi) keduanya ter-upacara penuh dan TER-DEPLOY di seluruh fleet 3/3 via jalur ter-tanda tangan; higienis fleet sesuai ketentuan terkunci host-dedicated §0.2.2 (tree warisan beta.1 dihapus + backup, crons pengukuran dihapus, nPerfServer stop/disable 2 node pekerja, .env VPS-1 kanonik); verifikasi LIVE perbaikan S1 (status read tanpa tanda tangan = 401 di produksi); watch segar SEMUA UNMET (kanal CLI + kanal stabil OoklaServer kini keduanya AccessDenied dari vantage ini — H-V49-08 diperluas); gate ketat aktual: G1/G2/G4/G5 PASS, G3 FAIL jujur (distribusi tetap absen), G6 NOT_VERIFIED (operator) → BETA_READY tetap NO; sisa operator: sign-off G6 + disposisi formal G3 (klausul V30) *(headline historis — digantikan headline V55 di atas, 2026-12-29)*

## 2026-12-27 — V50 checkpoint (mandat penyelesaian penuh: "lanjutkan sampai benar-benar selesai dan memenuhi target dan semua batasan dan ketentuan yang sudah di kunci dan disepakati")

Mandat operator 2026-12-27 (kelas penyelesaian penuh, preseden V45 §1:
antrean keputusan operator ter-resolve persis rekomendasi agen). Baseline
awal `main` `bd3f3fc` (V49 final; CI tag beta.7 #51999359909 SUCCESS
diverifikasi segar; nol commit pasca-V49). Commit sesi: `39116b7`
(penutupan backlog keamanan + RC v1.6.0-beta.8) → penutupan docs.

**Hasil (dapat direproduksi — bukti:
[report/evidence/v50-security-closure/](../report/evidence/v50-security-closure/)
+ [report/2026-12-27-v50-security-closure-executed.md](../report/2026-12-27-v50-security-closure-executed.md)
+ [REQUIREMENT_TRACEABILITY_V50.md](REQUIREMENT_TRACEABILITY_V50.md)):**

1. **V49-Q1 DIEKSEKUSI (opsi (a), rekomendasi agen):** upacara rilis
   v1.6.0-beta.7 lengkap — kit dibangun+ditandatangani di VPS-0 (signer
   #6; determinisme double-build; manifest round-trip + tamper-negative +
   pin launcher semua lolos); transfer ter-chunk 13/13 terverifikasi
   ganda; **rilis GitHub 498829674** (13/13 URL live byte-identik);
   deployment fleet ter-tanda tangan VPS-1 → VPS-2 → VPS-0 (backup per
   node; updater digest-pinned cdd9eb7a…): 3/3 `committed 1.6.0-beta.7`,
   registry 456 sehat, discovery ter-tanda tangan hidup, hello eksternal
   200 ×3. **Perbaikan remote-crash N1 CRITICAL kini LIVE di seluruh
   fleet.**
2. **V49-Q2 DIEKSEKUSI PENUH (backlog keamanan IMPLEMENTED, bukan
   di-waive; RC v1.6.0-beta.8):** S1 (HIGH) pembacaan status tugas sisi
   node kini TER-AUTENTIKASI (admintask.StatusQuery ter-tanda tangan
   controller, terikat {NetworkID,TargetNode,TaskID}, TTL 90 dtk, cache
   nonce executor; op status_signed/sign_status; relay GET memerlukan
   X-Status-Query; 401 seragam tanpa informasi keberadaan tugas —
   **TERBUKTI LIVE di produksi: 401 pada pembacaan tanpa tanda tangan**);
   S2 TOFU http-polos GAGAL-TERTUTUP (tanpa STS_TRUST_PUB out-of-band
   atau override eksplisit STS_ALLOW_HTTP_TOFU=1; baris lab U17/U17b);
   S3 op routelink kini me-verifikasi SENDIRI lease ter-tanda tangan
   controller (anchor + controller_pub; add menuntut
   signature/binding/expiry/kecocokan field; Iface tervalidasi; del tetap
   jalur pembersihan); S4 rate limiting per-IP pada gossip/peerloss
   (default 600/mnt=10/dtk per IP, burst 300, tabel terikat 8192,
   env-tunable; **CI scale-lab 100-daemon HIJAU dengan limiter hidup**);
   S5 tulisan tahan-kematian-daya (fsync) di seluruh rantai transaksi
   (internal/durable.WriteFileAtomic di semua titik persistensi
   control-plane; auto-update.sh fsync + installed_version/.sha256/
   update.txn di-chown root). Residual jujur: direktori state tetap
   daemon-writable (registry/locator/identity — arsitektural, tercatat);
   mTLS control-plane tetap gap CONTRACT §3 yang terdokumentasi.
3. **V49-Q3 DIEKSEKUSI (ketentuan terkunci §0.2.2 host-dedicated):**
   VPS-2 tree warisan beta.1 dorman DIHAPUS (backup byte-exact), crons
   pengukuran operator DIHAPUS (backup crontab), nPerfServer (1336% CPU
   per pengukuran V49) STOP+DISABLE di KEDUA node pekerja (reversibel,
   rollback satu perintah terdokumentasi); VPS-1 .env dinormalisasi ke
   domain kanonik V44 (backup; agent re-seed kanonik; heartbeat pulih);
   ZeroTier dipertahankan (infrastruktur akses manajemen). Pasca-higienis
   konsumen CPU tertinggi VPS-2: 0,5%.
4. **v1.6.0-beta.8 TER-UPACARA + TER-DEPLOY:** CI HIJAU pada SHA eksak
   39116b7 == tag (run #52012796383 attempt-2; attempt-1 gagal HANYA pada
   2 baris T6p tag-dependent pra-tag — preseden beta.6/beta.7); kit
   dibangun+ditandatangani di VPS-0 (insiden build-konkuren terdeteksi
   via SHA256SUMS 0-byte dan dibangun ulang bersih); transfer 25-chunk
   tahan-flap; **rilis GitHub 498923720** (13/13 URL live byte-identik);
   fleet 3/3 `committed 1.6.0-beta.8` (registry 468, LKG=beta.7, hello
   parity ×3). Catatan jujur sesi: uplink VPS-0 (ISP dinamis kelas V42)
   flap berulang sepanjang upacara — sehat di setiap langkah deployment,
   tidak terjangkau dari semua vantage saat penutupan sesi (node pekerja
   tetap melayani sesuai desain; jika menetap = item operator kelas
   V43-dns-01 yang dikenal).
5. **Watch segar — SEMUA kondisi pembuka-ulang UNMET:** kanal artefak CLI
   403 semua (H-V49-08 menetap); **catatan baru yang jujur: kanal stabil
   OoklaServer kini AccessDenied juga dari vantage ini (H-V49-08
   diperluas ke kedua kanal resmi)**; config live segar: kunci D5/D6/W4
   semuanya absen, saveTestResultUrl tetap ada, dynamic scaling ON.
6. **Gate ketat aktual (evaluator dibangun dari tag eksak; logika
   evaluator TIDAK diubah):** **G1 PASS · G2 PASS · G3 FAIL (jujur —
   kombinasi 01/12/02/012 tetap tak tertutup; mekanisme distribusi tetap
   absen) · G4 PASS · G5 PASS (basis beta.8 ter-deploy) · G6 NOT_VERIFIED
   (sign-off operator)** → **overall NOT_VERIFIED, exit 2. BETA_READY
   tetap NO; VPSxxx tetap TERKUNCI.** Distribusi C tetap TECHNICAL NO-GO
   pada set klien ter-pin (SEMUA kondisi watch UNMET).

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6). Antrean operator
setelah V50: sign-off G6 dan disposisi formal G3 (klausul V30) tetap
keputusan operator — V49-Q1/Q2/Q3 kini DIEKSEKUSI. Seluruh batasan
dipegang: nol publikasi (nol peluncuran klien resmi sesi ini); nol
modifikasi klien; nol relay; evaluator/ambang tak diubah; dokumen beku tak
disentuh; kredensial tak masuk repo/bukti/log; semua aksi fleet
reversibel dengan rollback terdokumentasi.

---

# Current state — V49 hardening + verifikasi: 14 perbaikan produk berbasis audit (termasuk perbaikan remote-crash N1 + downgrade-pencegah U1) pada RC v1.6.0-beta.7 (kode lengkap, baterai lokal hijau, menunggu keputusan kendaraan rilis); siklus watch segar SEMUA UNMET; rekonsiliasi armada ter-autentikasi 3/3 beta.6 sehat; BARIS PRODUKSI TER-ATRIBUSI KEDUA (klien resmi 1.2.0.84 nonpublishing, EXIT=0, persisted=false, UNATTRIBUTED=0, rekonsiliasi DL 107,8%/UL 101,3% — BUKAN klaim G3); gate ketat aktual: G1/G2/G4/G5 PASS, G3 FAIL jujur, G6 NOT_VERIFIED → BETA_READY tetap NO; Distribusi C tetap TECHNICAL NO-GO (audit ulang 8 tautan: SEMUA BERDIRI); fase sebelumnya dipertahankan di bawah

## 2026-12-27 — V49 checkpoint (audit implementasi tiga-sub-agen + hardening Workstream A + watch + fleet + gate)

Mandat operator 2026-12-27: master prompt V49 ("Evidence first. Reverse
engineering first. Architecture compliance always."). Baseline awal `main`
`df4aa41` (V47-cont/V48 final; CI hijau; nol commit pasca-V48).

**Hasil (dapat direproduksi — bukti:
[report/evidence/v49-hardening-cycle/](../report/evidence/v49-hardening-cycle/)
+ seri laporan
[report/V49_PHASE0_PROJECT_AND_AUTHORITY_AUDIT.md](../report/V49_PHASE0_PROJECT_AND_AUTHORITY_AUDIT.md)
…
[report/V49_PHASE8_DOCUMENTATION_CLOSURE.md](../report/V49_PHASE8_DOCUMENTATION_CLOSURE.md)):**

1. **Audit implementasi** (tiga sub-agen independen + verifikasi utama
   per-temuan di baris sumber eksak): 14 defect ditemukan dan DIPERBAIKI
   (N1 remote-crash WS 64-bit length — CRITICAL; N2 kebocoran guard jalur
   TCP; N3 deadline byte-pertama/TLS/WS/HTTP-idle anti-slowloris; N4
   kebocoran lintas-sesi fallback PLOSS; N5 drift banner versi; N6 cap
   stream WS UPLOAD_STATS; N7 admisi per-IP ganda WS; N8 knob
   PerIPSessionCap mati; U1 comparator SemVer ketat pengganti `sort -V`
   pencegah downgrade final→prerelease; U2 hardening updater: timeout
   unduh + cek svc stop + kegagalan jurnal/komit fail-closed; U3 backup
   binary jalur-upgrade installer; C1 transport SSRF-guarded untuk semua
   HTTP controller→node; C2 bearer constant-time; C3 SECURITY.md
   dikoreksi). Setiap perbaikan punya tes regresi; dead-code menyesatkan
   dihapus; 3 keluarga tes negatif baru (U15/U15b/U16).
2. **RC v1.6.0-beta.7** disiapkan penuh (VERSION/daemonVersion/RELEASE_TAG,
   F26 re-pin CORE_SHA256+UPDATER_SHA256; preseden beta.6 diikuti persis).
   Baterai lokal: SEMUA hijau; lab installer 235 baris PASS — dua baris
   T6p tag-dependent (hijau di CI pasca-tag, preseden beta.6). Rilis ke
   armada = keputusan operator V49-Q1.
3. **Watch segar — SEMUA kondisi pembuka-ulang UNMET**: kunci D5/D6/W4
   absen; kanal server byte-identik dengan pin 2.11.5.2 (`ce180aa3…`);
   halaman resmi apps masih 1.3.0. Catatan jujur: kanal artefak CLI kini
   403 dari SEMUA vantage yang dicoba (termasuk artefak yang berhasil
   diunduh V48 pada 12-25) — S3 AccessDenied tak membedakan blokir
   vantage vs penghapusan; tercatat sebagai kunci watch H-V49-08.
4. **Rekonsiliasi armada TER-AUTENTIKASI** (jalur V36/V37-class yang tak
   dijalankan V48; via UAEG MCP): 3/3 node AKTIF pada beta.6, digest
   `e344ad7a…` == kit, agent enrolled (registry 3), discovery ter-tanda
   tangan segar (locator_rev 7, net-cab5e1b2, master_api kanonik).
   Temuan higienis (operator-owned, tanpa tindakan): binary warisan
   beta.1 dorman di VPS-2; nPerfServer 1336% CPU (C5); drift domain
   master di .env VPS-1 (alias kini benar).
5. **Baris produksi ter-atribusi KEDUA**: klien resmi 1.2.0.84 ter-pin
   (`31f1124c…`) dari vantage eksternal VPS-0 → F-Node 75239 via
   hostname registrasi (seleksi eksplisit `-s 75239`), nonpublishing
   (results.speedtest.net ditolak di loopback; `persisted=false`
   terverifikasi): EXIT=0; UUID sesi `A622A3D3-…` == UPPERCASE(result
   id); atribusi server-side DL 181.983.286 B (107,8%) / UL 39.744.772 B
   (101,3%); **UNATTRIBUTED=0**; VPS-2 nol payload. Baris pertama dari
   generasi 1.2.0.84 — rantai atribusi terbukti stabil-replikasi lintas
   generasi klien dan lintas vantage. BUKAN klaim G3 (distribusi
   1-host; judge jujur FAIL floor).
6. **Gate ketat aktual** (`sessioneval gate`, evaluator TIDAK diubah):
   **overall NOT_VERIFIED: G1 PASS · G2 PASS · G3 FAIL (01/12/02/012
   tak tertutup) · G4 PASS · G5 PASS (basis beta.6 ter-deploy) · G6
   NOT_VERIFIED (operator)**. BETA_READY tetap NO.
7. **Vonis arsitektur**: TIDAK berubah — Distribusi C tetap TECHNICAL
   NO-GO pada set klien ter-pin; audit ulang independen V49 atas 8
   tautan penutupan: SEMUA BERDIRI (watch D5/D6/W4 semuanya UNMET).
   Backlog keamanan yang memerlukan keputusan operator terdokumentasi
   di PHASE1 §D + antrean PHASE8 §C (status-read admin tanpa
   autentikasi; TOFU http; verifikasi lease routelink; rate-limit
   gossip; state daemon-writable; fsync) — tidak ada yang di-waive
   diam-diam.

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6). Seluruh batasan
dipegang: nol publikasi (satu-satunya peluncuran klien resmi
nonpublishing, persisted=false); nol modifikasi klien; nol relay; nol
mutasi DNS/registrasi/fleet (semua aksi fleet read-only kecuali sesi
klien yang diratifikasi); evaluator/ambang tak diubah; kredensial tak
masuk repo; file terkunci tak disentuh; hasil historis V48 tak
ditulis-ulang.

---

# Current state — V47-continuation TUNTAS + verifikasi-independen V48 terintegrasi: RC v1.6.0-beta.6 ter-upacara penuh + deployment ter-tanda tangan 3/3 node; BARIS PRODUKSI PERTAMA TER-ATRIBUSI PENUH (865.602.402 byte payload node 100% ter-atribusi UUID sesi, UNATTRIBUTED=0, rekonsiliasi DL 106,4%/UL 101,1% — celah V46-09 TERTUTUP di jalur nyata; BUKAN klaim G3); gate ketat aktual: G1/G2/G4/G5 PASS, G3 FAIL jujur, G6 NOT_VERIFIED → BETA_READY tetap NO; siklus V48 (replikasi rantai V47 di lingkungan segar, watch ALL UNMET, audit independen NO-GO) terintegrasi; fase sebelumnya dipertahankan di bawah

## 2026-12-25 — V47-continuation checkpoint (RC beta.6 + deployment ter-tanda tangan + baris produksi pertama ter-atribusi penuh)

Mandat operator 2026-12-25: `lanjutkan sampai selesai` (kelas mandat
penyelesaian penuh, preseden addendum V45 §1). Baseline awal `main`
`44d42f8` (V47 final; CI #51753032238 SUCCESS pada `e0fa1bc` terekam
traceability; nol commit pasca-V47). Kredensial kanal berwenang yang
sudah ada dipakai: token push GitHub + uaeg ketiga VPS + signer
keypair #6 (off-repo di VPS-0).

**Hasil (dapat direproduksi — bukti:
[report/evidence/v47-cont-20261225/](../report/evidence/v47-cont-20261225/)
+ laporan seri
[report/2026-12-25-v47-continuation-rc-beta6-first-attributed-row.md](../report/2026-12-25-v47-continuation-rc-beta6-first-attributed-row.md)):**

1. **RC v1.6.0-beta.6** — release-prep `a907ab6` (bentuk diff identik
   preseden beta.5; F26 re-pin: CORE_SHA256 `6a21d3da…`,
   UPDATER/anchor tak berubah), baterai lokal penuh hijau pada SHA eksak
   (termasuk T6p/M6 pada tag lokal); CI run **#51787355463 SUCCESS**
   pada SHA tag eksak (satu flake kelas starvation terdokumentasi
   di-re-run jujur tanpa perubahan apa pun — catatan lengkap di
   ci-verification.txt); kit dibangun+ditandatangani di VPS-0
   (signer #6; self-check semua lolos; transfer uaeg 13/13 terverifikasi
   ganda); **GitHub release 497334313** — 13 aset, seluruh URL live
   byte-identik.
2. **Deployment ter-tanda tangan** VPS-1 → VPS-2 → VPS-0 (backup per
   node; updater digest-pinned; manifest Ed25519 + anti-rollback
   terverifikasi): ketiga node `committed 1.6.0-beta.6`, unit aktif,
   digest on-disk == kit amd64 `e344ad7a…`, LKG sidecars hidup.
   Pasca-deploy: registry 3/3 sehat+reachable+heartbeat segar; locator
   rev 7; discovery ter-tanda tangan segar (13:11:03Z oleh controller
   beta.6); hello 200 eksternal 3/3 endpoint.
3. **Baris produksi pertama ter-atribusi penuh (V47-Q2):** satu sesi
   klien resmi 1.3.0.102 nonpublishing (P1 opsi (a)) terhadap VPS-1
   nyata via hostname registrasi — EXIT=0, `persisted=false`, result
   `95cab2ee-b944-4daf-9ce0-ad47e5a9f253`; **seluruh 865.602.402 byte
   payload node ter-atribusi UUID sesi; UNATTRIBUTED=0**; rekonsiliasi
   dalam toleransi (DL 106,4%, UL 101,1%); VPS-2 nol payload. Celah
   V46-09 TERTUTUP di jalur produksi. **BUKAN klaim G3** (distribusi
   tetap 1-host per arah — jujur).
4. **Gate ketat aktual** (`sessioneval gate` dari SHA kandidat eksak):
   **overall NOT_VERIFIED: G1 PASS · G2 PASS · G3 FAIL (kombinasi
   01/12/02/012 tak tertutup) · G4 PASS · G5 PASS · G6 NOT_VERIFIED
   (operator)**. BETA_READY tetap NO.
5. **Watch segar:** D5/D6 kunci absen (4 fetch config live); kanal CLI
   1.3.0.102 tetap terbaru (1.3.1/1.4.0 → 403). Delta jujur
   non-material: blok `loadedLatency` kini absen dari config live
   (bukan kunci watch; kanal itu sudah REJECTED H-A8) — tangkapan mentah
   di bundle.
6. **Vonis arsitektur:** TIDAK berubah — Distribusi C tetap TECHNICAL
   NO-GO pada klien ter-pin di bawah batasan beku; antrean operator
   V47-Q1/Q2 TER-RESOLVE persis rekomendasi agen; Q3 (deviasi
   denyInvalid dipertahankan) + Q4 (catatan instrumen) terkonfirmasi
   tanpa tindakan.

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6). Seluruh batasan
dipegang: nol publikasi (`persisted=false` pada satu-satunya
peluncuran klien resmi); nol modifikasi klien; nol relay; nol mutasi
DNS/registrasi; evaluator/ambang tak diubah; kredensial tak masuk repo.

---

---

## 2026-12-25 — V48 checkpoint (independent verification cycle + watch re-probe; NO-GO diaudit ulang secara independen dan tetap berdiri)

Mandat operator 2026-12-25: "lanjutkan sampai benar-benar selesai semua
proses reverse engineering dan target dari project ini". Baseline awal
`main` `44d42f8` (V47 closing; CI #51753032238 SUCCESS; nol commit
pasca-V47).

**Hasil (dapat direproduksi — bukti:
[report/evidence/v48-independent-verification/](../report/evidence/v48-independent-verification/));
laporan:
[report/2026-12-25-v48-independent-verification-and-watch-cycle.md](../report/2026-12-25-v48-independent-verification-and-watch-cycle.md)):**

1. **Replikasi independen rantai V47 LULUS di lingkungan segar keempat**
   (sandbox baru, toolchain dingin): E1/E1i (identitas hello — uuid arg
   == UPPERCASE(result id); JWT RS256 kid ServerTokenDev-0,
   aud ookla-server, exp−iat 180 dtk, data.guid == uuid; taksonomi UDP),
   E5 (acuan 2.11.5.2 ter-verifikasi-pin: registrasi sinkron t=0 +
   retraksi asinkron t+5 dtk, PING tetap PONG), E6 (registry
   case-sensitive), E6c/E7 (batas parse — jalur-tolak identik-byte
   antara acuan dan native), E8/E8b (end-to-end EXIT=0, persisted=false,
   **nol byte payload TCP tak-teratribusi**, kedua generasi klien).
2. **Watch cycle segar — SEMUA kondisi pembuka-ulang UNMET**: kanal CLI
   1.3.1/1.4.0/1.5.0/1.6.0/1.7.0/1.7.1/1.8.0/2.0.0 → 403 semua (tiga
   baris probe baru melampaui register V40); kunci D5/D6 absen pada
   config live segar; kanal server-stabil byte-identik dengan pin
   2.11.5.2 (`ce180aa3…`); `saveTestResultUrl` tetap ada (basis AUD-44).
   Catatan vantage: flag `loadedLatency` absen pada capture HK
   (hipotesis vantage/bucket — bukan permukaan distribusi, H-A8 tetap).
3. **Audit independen rantai penutupan NO-GO Distribusi C**: ke-8
   tautan penutupan DIREPLIKASI logika + buktinya (resolver-limit-1
   struktural; respons fixed-form; failover seleksi = availabilitas;
   abort mid-sesi; tanpa delay-race; engine multi-server config-only;
   http-download nonaktif; fabric provider luar lingkup operator) →
   **NO-GO berlaku untuk set klien ter-pin di bawah kendala beku;
   mekanisme sah yang tersisa MILIK Ookla (D5/D6/versi) atau operator
   (disposisi G3, V30)**.
4. **Kunci watch BARU H-V48-W4**: knob batas pertimbangan-alamat dial
   (default 1, temuan statis V40) sebagai permukaan kelas-D5 — grep
   watch diperluas (addressLimit/dialCandidates/maxAddresses/
   candidateCount). UNMET, prior rendah, spekulatif-terdokumentasi.
5. **Verifikasi lokal R7 PENUH hijau di HEAD** (go1.23.4 segar):
   build/gofmt/vet/unit/race/e2e/config-parity/R15/NGP12/AUD38/E3-replay/
   version-coherence/shell — SEMUA LULUS.
6. **Fleet 3/3 hidup (read-only)**: VPS-0 controller 200; VPS-1 (75239)
   + VPS-2 banner paritas `2.11 (2.11.5) 2026-06-04.1737.7d0993d`;
   advertise 3902 HTTPS 200 semua.
7. **Tidak ada perubahan kode produksi, gerbang, ambang, evaluator,
   DNS/registrasi/fleet; semua peluncuran klien nonpublishing
   (persisted=false ×4); tidak ada hasil ter-publish.**

**Dampak acceptance:** G1/G2/G4/G5 tidak berubah (PASS); G3 TETAP FAIL
(distribusi belum tercapai — jujur); G6 NOT_VERIFIED → BETA_READY tetap
NO. Sisa jalur lengkap dan eksplisit: operator (V47-Q1 upacara beta.6 +
deployment, V47-Q2 baris fleet ter-atribusi pertama, V47-Q3/Q4, disposisi
formal G3) + watch (D5/D6/kanal/W4 — siklus berikutnya).

*Catatan integrasi (sesi lanjutan, 13:5xZ):* siklus V48 di atas
dieksekusi ~11:00Z dari lingkungan verifikasi segar yang TIDAK memegang
kredensial push (artefak handoff bundle+patch di
`/home/z/my-project/download/`); sesi lanjutan ini mengintegrasikannya
setelah upacara beta.6 (checkpoint V47-continuation di atas) — item
"next steps" V47-Q1/Q2 yang tercantum pada poin 2 V48 kini TEREKSEKUSI
(bukti: `report/evidence/v47-cont-20261225/`); suite lokal V48 dijalankan
pada HEAD-then `44d42f8`; baterai pada SHA rilis eksak `a907ab6` ada di
`report/evidence/v47-cont-20261225/ci-verification.txt`.


## 2026-12-25 — V47 checkpoint (session-identity differential + attribution closure + product hardening; NO-GO distribusi dikonfirmasi ulang dengan model protokol lengkap)

Mandat operator 2026-12-25: master prompt V47 (CRITICAL; reverse
engineering first, evidence before implementation). Baseline awal `main`
`3567968` (V46 final; CI #51737240180 SUCCESS; nol commit pasca-V46).

**Hasil (dapat direproduksi — bukti:
[report/evidence/v47-re-hello-differential/](../report/evidence/v47-re-hello-differential/)):**

1. **E1 (wire, 9 replikasi):** hello 3-token 1.3.0.102 =
   `HI <UUID-UPPER> <RS256 JWT>` dengan UUID == result id (upper) dan
   klaim `data.guid` == UUID yang sama (aud `ookla-server`, iss `ookla`,
   kid `ServerTokenDev-0`, exp=iat+180 dtk, klaim deviceId/model/ip/ua);
   1.2.0.84 identik tanpa JWT.
2. **E1i:** UUID UDP SELALU UPPERCASE di wire (loaded + unloaded);
   tampilan lowercase pada bukti lama = ARTEFAK INSTRUMEN mock v45/v46
   (`parts[3].lower()`) — dikoreksi di instrumen V47 (`uuid_raw`);
   analisis masa-depan tidak boleh mengutip tampilan itu sebagai
   perilaku klien.
3. **E2b/E5 (diferensial acuan 2.11.5.2 ter-pin):** acuan
   **MENDAFTARKAN sesi dari hello 3-token** (INITPLOSS → OK pada t=0;
   kontrol tanpa-HI → ERROR — gerbang F3); validasi RS256 **ASINKRON**
   dan menarik sesi bila gagal (t=+5 dtk dst ERROR sementara PING tetap
   PONG); `denyInvalid=true` men-disallow koneksi (baris log tercatat).
4. **E6c/E6b:** gerbang token = parse struktural (header/claims JSON
   base64url; segmen tanda tangan bebas/boleh kosong; `a.b.c` → close);
   argumen uuid cacat → ERROR (bukan strike).
5. **E6:** registry loss acuan case-sensitive; klien resmi UPPERCASE di
   kedua jalur — tidak pernah tergigit; native menyimpan as-sent
   (parity benar; TANPA normalisasi kasus).
6. **Perbaikan produk (bukti mendahului kode):** `internal/native/netgauge.go`
   — lengan HI 3-token kini mendaftarkan sesi (jalur-accept acuan) +
   gerbang parse acuan (`parsesAsClientJWT`); `internal/native/ws.go` —
   DOWNLOAD jalur WS kini mengisi registry `downloadSessions` (sensus
   guard F04/DownloadSummaries sebelumnya buta terhadap byte WS — temuan
   audit). Tes: `v47_jwthello_test.go` + `v47_wsdownload_test.go`; suite
   penuh + race + e2e + R15 + AUD-38 + E3 + ngp12 + parity + gofmt/vet
   hijau lokal; evaluator TIDAK diturunkan.
7. **E7/E8 (lab end-to-end):** sesi resmi 1.3.0.102 DAN 1.2.0.84
   melawan native ter-patch: EXIT=0, `persisted=false`, event payload
   membawa UUID sesi, **payload TCP tak-teratribusi = 0 byte** — celah
   V46-09 DITUTUP di jalur lab; jalur-tolak identik-byte terhadap
   acuan. Deviasi terdokumentasi: tanpa retraksi validasi asinkron
   (daemon offline tanpa material kepercayaan Ookla).
8. **Watch (pihak-pertama 2026-12-25):** kunci D5/D6 absen pada config
   hidup; kanal CLI 1.3.1/1.4.0 → 403 (1.3.0.102 tetap terbaru).
9. **Vonis arsitektur (R5):** TIDAK ada mekanisme distribusi baru —
   validasi asinkron hanya menggerbangi serving pada koneksi yang sama;
   tidak ada kanal alamat. **Distribusi C TETAP TECHNICAL NO-GO** —
   kini dengan model protokol LENGKAP (mesin-status + taksonomi
   identitas + batas parse + disiplin kasus, `docs/v47/`). G3 tetap
   FAIL; kombinasi 01/12/02/012 tetap tak tertutup; BETA_READY tetap NO.
10. **Dokumentasi:** paket V47 12 dokumen di `docs/v47/` + laporan
    seri + traceability + antrean keputusan operator baru V47-Q1..Q4
    (upacara beta.6 + attempt fleet ter-atribusi penuh pertama;
    deviasi denyInvalid — dipertahankan; catatan integritas instrumen).

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6); seluruh batasan
dipegang (nol publikasi — semua `persisted=false`; nol modifikasi klien;
nol relay — perubahan internal server; nol mutasi DNS/registrasi/fleet;
kredensial tak masuk bukti; evaluator/ambang tak diubah).

---

## 2026-12-25 — V46 checkpoint (X-series real-fleet closure: ketiga keluarga steering admission sisi-node tertutup bukti runtime; RC beta.5 live; state-updater rollback konsisten)

Mandat operator 2026-12-25: master prompt V46 (CRITICAL; audit → reverse
engineering → validasi hipotesis → implementasi → deployment → evaluasi).
Baseline awal `main` `00f32ae` (V45 final; CI #51705882681 SUCCESS
diverifikasi segar; nol commit pasca-V45).

**Hasil (dapat direproduksi):**

1. **X4a — failover seleksi kelas-timeout TERBUKTI** (mock lane, TEST-NET
   blackhole diverifikasi + kontrol urutan + kontrol abort dua-record):
   EXIT=0, seluruh sesi di record kedua — kelas B6 lama tidak berlaku
   pada lapisan seleksi 1.3.0. Temuan baru.
2. **X4b — timeout MID-SESI DIBANTAHKAN** (fleet fisik, kanal uaeg
   berwenang + audit + verifikasi pembersihan): v6 cold-gate = failover
   seleksi di fleet nyata (`server_ip=VPS-2`, VPS-1 nol payload); v8 gate
   t+5,65 dtk (drop SYN + drain pool half-open) = DL 352 MB lalu ABORT
   `Cannot open socket` — keluaran identik kelas refusal X1 (V45).
3. **X5 — delay-race per-koneksi DIBANTAHKAN** (netem SYN-ACK 250/600/
   1200/2000 ms di VPS-1, sweep ×4): seluruh payload tetap di VPS-1
   setiap run — engine mem-pin seluruh koneksi pengukuran pada record
   terpilih; delay hanya menurunkan throughput.
4. **Vonis gabungan V45+V46: ketiga keluarga steering admission sisi-node
   TERTUTUP RUNTIME** (refusal X1 → abort; timeout X4b → abort; delay-race
   X5 → tidak ada). Satu-satunya perilaku multi-record = failover PADA
   SELEKSI (availabilitas, mem-pin satu sesi ke SATU host). **Distribusi
   C = TECHNICAL NO-GO — REAL-FLEET CONFIRMED** (klien ter-pin
   1.2.0.84/1.3.0.102; D5/D6 watch aktif). Tidak ada fitur spekulatif;
   tidak ada evaluator/ambang diubah (peta jalan V42 §3.3).
5. **Temuan lingkungan struktural jujur**: kedua provider memasang L4
   edge dengan pool backend half-open pra-buka pada 8080 (instrumen
   admission benar = drop SYN + `ss -K state syn-recv`); VPS-2 menjalankan
   nPerfServer provider + cron speedtest loopback 5 menit (kelas-peer
   wajib dipisahkan); VPS-2 daemon sempat TANPA SPEEDTESTSERVER_METRICS
   (drift — diperbaiki sesi ini, registry 421→422); daemon di belakang
   edge hanya melihat IP proxy.
6. **Perbaikan produk V46 §10.1 — konsistensi state rollback updater**
   (commit `c5f5837`; menutup temuan live V45-09): sidecar LKG
   `.ver`/`.sha256` pada setiap simpan; commit state atomik; deteksi
   binary-swap manual + penyelarasan atomik + re-konvergensi jalur
   ter-tanda tangan pada run yang sama; subcommand `--rollback` kelas
   pertama; guard tamper tetap fail-closed. Lab U12/U13/U14/U14b;
   installer+updater lab ALL PASS (227); go test + vet + gofmt hijau.
7. **RC v1.6.0-beta.5 + deployment fleet ter-tanda tangan TEREKSEKUSI
   PENUH**: release-prep `b2f63f2` (tag eksak; CI #51731663271 SUCCESS);
   kit 13 file dibangun + ditandatangani DI VPS-0 (provenance menamai
   `b2f63f2…`; digest amd64 `e7a4c3e7…` / arm64 `4ae24f7e…` / UPDATER
   `13bab5d7…` / anchor `b1c483c6…`); transfer uaeg ter-chunk 13/13
   terverifikasi; **rilis GitHub 496985302** dengan verifikasi URL hidup
   byte-identik 13/13; **deployment ketiga node** (VPS-1 → VPS-2 → VPS-0)
   melalui jalur update ter-tanda tangan — semua `committed 1.6.0-beta.5
   (probe passed, last-known-good kept)`, sidecar LKG §10.1 kini LIVE di
   ketiga node, registry 3/3 `1.6.0-beta.5` healthy+reachable, locator
   rev 7 terpelihara + guest discovery ter-tanda tangan hidup, hello:200
   eksternal ×3. Bukti: [report/evidence/v46-rc-beta5/](../../report/evidence/v46-rc-beta5/).
8. **Evaluator ketat DIEKSEKUSI SEBAGAI MESIN** (`sessioneval gate`
   dibangun dari SHA kandidat eksak di VPS-0; paket keputusan
   [gate-bundle.json](../../report/evidence/v46-rc-beta5/gate-bundle.json)
   → [gate-result.json](../../report/evidence/v46-rc-beta5/gate-result.json)):
   **G1 PASS · G2 PASS · G4 PASS · G5 PASS · G3 FAIL (keempat kombinasi
   §7 tak tertutup — disposisi formal klausul V30 milik operator,
   evaluator tidak diredam) · G6 NOT_VERIFIED (sign-off operator)** →
   **overall NOT_VERIFIED, exit 2**. Baris attempt `x5-d250-cli-lane`
   jujur: bukti klien lengkap + rekonsiliasi byte node-side utuh (dl_done
   224.000.000 + dl_interrupted 343.933.216 + ul_done 32.000.000 +
   ul_interrupted 43.377.244 ≈ klien 529.144.436/73.494.756), judge
   NOT_VERIFIED karena jalur TCP 1.3.0.102 tidak dapat
   diatribusi-UUID-kan menurut perilaku protokol resmi (hello 3-arg
   `HI <uuid> <RS256 JWT>` dijawab HELLO tanpa sesi — sesuai katalog wire
   V40; UUID sesi hanya tampak di jalur udp_loss).

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6); seluruh target/
batasan proyek dipegang (nol publikasi hasil — semua `persisted=false`;
nol modifikasi klien; nol relay; nol mutasi DNS/Cloudflare/registrasi;
instrumen hanya menyentuh timing ESTABLISHMENT, bukan payload/hasil;
kredensial tidak masuk repo/bukti/log; evaluator tidak diturunkan).

---

# [SUPERSEDED BY V46 CHECKPOINT ABOVE] V45 EXECUTED: mandat penyelesaian penuh (P1 ratifikasi; X-series runtime; X1 DIBANTAHKAN runtime; dua upacara RC + deployment fleet ter-tanda tangan; drill G4 nyata; U-14 rerun → defect live ditemukan+diperbaiki+ditutup; evaluasi G-gate aktual: G1/G2/G4/G5 PASS, G3 FAIL (X1 runtime-refuted, disposisi V30), G6 NOT_VERIFIED (sign-off operator); BETA_READY tetap NO (2026-12-25); fase sebelumnya dipertahankan di bawah

## 2026-12-25 — V45 checkpoint (mandat penyelesaian penuh: P1→P9 jalur dieksekusi; target §0.7 dijawab runtime dengan vonis jujur)

Mandat operator 2026-12-25 ("lanjutkan sampai selesai. anda punya semua credential penting yg di perlukan untuk melakukan semua nya sampai benar-benar selesai dan memenuhi target project"). Addendum keputusan operator:
[OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md](OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md).

**Hasil (dapat direproduksi):**

1. **P1 ratifikasi kelas AUD-44 OPSI (a)** + **P4 opsi (a)** + **P6-U16 opsi A** + **P7 drill** + **P8 upacara RC** tercatat bertanggal pada addendum; U-15/U-01/multi-A publik/VPSxxx tetap item eksternal jujur (§3).
2. **X-series runtime resmi (pertanyaan penentu X1 sejak V43):** instrumen namespace-hosts + mock v45 (lengan JWT-shape paritas daemon — temuan wire: hello plaintext 1.3.0.102 = `HI <UUID> <JWT RS256>`); P/S1–S4 pada 1.3.0.102 (B3/B4 pin-first + B5 failover waktu-seleksi 3/3 + B6 abort — re-terbukti pada lapisan dial baru); **X1 DIBANTAHKAN RUNTIME** (X1, X1-rep3, X1dl throttle, X2 kontrol: penolakan listener mid-sesi → `Cannot open socket` abort, NOL koneksi baru ke record berikutnya; kursor alamat hanya menyala pada dial seleksi). **Distribusi C = TECHNICAL NO-GO — RUNTIME-CONFIRMED**; failover waktu-koneksi tetap properti availabilitas. Bukti: [report/evidence/v45-xseries-runtime/](../../report/evidence/v45-xseries-runtime/).
3. **Dua upacara RC lengkap + deployment fleet ter-tanda tangan:** v1.6.0-beta.3 (SHA 6a2c979; kit ditandatangani di VPS-0 dengan keypair #6; rilis GitHub 496770474; verifikasi URL byte-identik; ketiga node konvergen melalui auto-update ter-tanda tangan; lease-keeper V44 hidup) dan v1.6.0-beta.4 (SHA f1dcec3; CI #51702262472 SUCCESS; rilis 496814200; deployment ulang seluruh fleet).
4. **Drill resiliensi G4 nyata (P7):** restart ×3 + rejoin otomatis (registry 413); controller-outage 93 dtk dengan kedua node tetap melayani (hello 200) + pemulihan penuh (registry 416); rollback nyata + guard tamper fail-closed terverifikasi + re-konvergensi jalur ter-tanda tangan; temuan jujur (rollback manual meninggalkan installed_version basi — pemulihan via penyelarasan state).
5. **U-14 rerun live-lane (P6):** run-1 pada fleet beta.3 menemukan DEFECT LIVE baru (UL=0.00: atribusi byte POST completion-only menggagalkan stream UPLOAD_STATS tick-pertama pada RTT nyata; akar kaus diisolasi dengan eksperimen mikro; tangkapan produksi V21 b=8192 pra-komplet membuktikan atribusi inkremental adalah perilaku resmi) → **diperbaiki (attrReader) + regresi dengan kontrol-negatif + RC beta.4 + deployment** → run-2 PENUH PASS: 66 ms / 293,56 Mbps / 83,43 Mbps, hasil terpublikasi 20064489911, bukti sisi-server stream 301 baris. Bukti: [report/evidence/v45-u14-webclient/](../../report/evidence/v45-u14-webclient/).
6. **Evaluasi G-gate aktual oleh evaluator ketat** ([report/evidence/v45-gate/](../../report/evidence/v45-gate/)): **G1 PASS · G2 PASS · G4 PASS · G5 PASS · G3 FAIL (kombinasi 01/12/02/012 tak tertutup — X1 runtime-refuted; disposisi formal klausul V30 di lapis operator, evaluator tidak diredam) · G6 NOT_VERIFIED (sign-off operator)** → **overall NOT_VERIFIED, exit 2** — jujur: seluruh gerbang yang dapat dieksekusi agen TERTUTUP; tersisa G3 (terblokir semantik dial klien resmi — watch D5/D6 aktif) dan sign-off G6 operator.
7. Baseline awal `main` `3b28b2d` (V44 final, CI #51682570406 SUCCESS diverifikasi segar); seluruh push sesi ini CI hijau pada SHA eksak (1f57c20 #51692718444; 6a2c979 #51694233024; 66826f5 GAGAL gofmt-gate → diperbaiki f1dcec3 #51702262472 SUCCESS).

**Acceptance:** BETA_READY tetap NO (G3 + sign-off G6); seluruh target/batasan proyek dipegang (nol relay; nol manipulasi; evaluator tidak diturunkan; bukti LAB/REAL terlabel jujur; kredensial tidak masuk repo/bukti/log).

---

# [SUPERSEDED BY V45 CHECKPOINT ABOVE] V44 EXECUTED: koreksi identitas Controller (domain kanonik VPS-0; V43-dns-01 dicabut; lease-keeper; migrasi fleet teruji; BETA_READY NO)

## 2026-12-25 — V44 checkpoint (koreksi identitas Controller + domain kanonik VPS-0 + Guest Discovery sebagai distributor locator + lease-keeper)

Mandat operator 2026-12-25 (master prompt V44 "CONTROLLER IDENTITY CORRECTION, VPS-0 CANONICAL ENDPOINT, AUTOMATIC GUEST DISCOVERY & ARCHITECTURE-WIDE RECONCILIATION"). Addendum keputusan operator:
[OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md](OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md).

**Hasil (dapat direproduksi):**

1. **Akar konsep salah diverifikasi dari bukti runtime (P1, MCP uaeg read-only, RUNTIME-OBSERVED):**
   `.env` controller VPS-0 (`STS_ADVERTISE_ENDPOINT`), `locator.json` (rev 5,
   source=announce), dokumen discovery bertanda tangan yang dilayani VPS-0,
   `STS_MASTER_API` + `master_locator.json` kedua node — SEMUANYA memakai
   `https://controller.lumajangnetworks.my.id:8080` (domain zone VPS-1)
   sebagai locator Controller. CONTRACT §0.2.1 selalu menyatakan bootstrap
   locator = `speedtest.yapsidarussalam.or.id:8080` (domain VPS-0 sendiri).
   Kesalahan konsep lahir pada V19 (2026-12-13) dan ter-encode di
   templates/installer/live fleet + guard CI parity (yang sampai V43
   MELARANG domain kanonik muncul). Bukti:
   [report/evidence/v44-controller-correction/](../../report/evidence/v44-controller-correction/).
2. **Koreksi sumber (P5):** `templates/env.controller` (STS_ADVERTISE_ENDPOINT),
   `templates/env.node` (STS_MASTER_API), `installer/install-core.sh`
   (DEFAULT_MASTER), `.env.example` — kini domain kanonik VPS-0
   `https://speedtest.yapsidarussalam.or.id:8080`.
   `tests/config/parity.sh` guard V44: domain kanonik WAJIB hadir, hostname
   VPS-1-zone LARANG hadir di permukaan aktif, installer default diverifikasi
   (Test H ter-enforce di CI).
3. **Lease-keeper announcement (P5, defect baru ditemukan + diperbaiki):**
   announcement locator rev 5 berumur 7 hari dan lease-nya KEDALUWARSA
   sejak 12-19 (dokumen discovery dilayani hidup membawa `expires_at`
   lampau; jalur pemulihan Guest akan menolaknya). Controller kini menjaga
   lease segar: `StartAnnouncementLeaseKeeper` (tiap 30 mnt; sisa lease <
   1/4 → force re-announce URL SAMA, revision maju, lease baru, preflight
   penuh, audit) — `internal/control/locator.go`; distart di kedua jalur
   controller main.go. Uji: 4 test lease-keeper (sehat-diperbarui, kadaluwarsa-
   diperbarui, endpoint-mati-ditolak-gagal-terlihat, loop-otomatis).
4. **Migrasi fleet (P6, Test G):** `internal/swarm/v44_migration_test.go`
   mereplikasi kondisi live fleet (node pending, seed + LKG = legacy domain
   mati, daftar Guest dipelajari dari snapshot bertanda tangan) dan
   membuktikan migrasi OTOMATIS via jalur Guest (verifikasi signature/
   NetworkID/freshness/expiry → enroll di locator kanonik → persist) tanpa
   edit manual per-node — node test bermigrasi ~0,6 dtk. Identitas
   (NetworkID/signer/NodeID) tidak berubah.
5. **Dokumentasi direkonsiliasi (P7/P8):** configuration-reference,
   vpsxxx-runbook, network-entropy doc, controller-discovery (catatan V44),
   antrean keputusan — **V43-dns-01 ditandai SUPERSEDED — INCORRECT
   CONTROLLER IDENTITY ASSUMPTION** (operator tidak diminta memperbarui
   record A domain VPS-1; temuan basi tetap valid sebagai bukti). Dokumen
   lama dipertahankan sebagai sejarah dengan penanda superseded, tidak
   dihapus. ARCHITECTURE_CONSTITUTION tidak pernah menyandang domain salah
   (tidak ada klausul yang bertentangan) — tidak ada amendment diperlukan
   (keputusan dicatat di laporan + addendum).
6. **Acceptance TIDAK BERUBAH:** V44 PASS koreksi Controller TIDAK otomatis
   berarti Production Beta PASS; G1–G6/toleransi klien resmi/distribusi
   multi-node satu sesi tetap harus dibuktikan terpisah. BETA_READY NO /
   VPSxxx LOCKED tetap. Lanjutan sesi (live correction VPS-0 + verifikasi
   fleet) tercatat pada laporan V44.

## 2026-12-25 — V43 checkpoint (pemulihan VPS-0 + akar kaus DNS kontrol-plane + kursor dial statis) — *item operator V43-dns-01 di bawah ini kemudian DICABUT oleh V44 (lihat checkpoint V44 di atas)*

Mandat operator 2026-12-25 ("VPS0 sudah bisa di akses. lanjutkan … jangan
berhenti validasi dan verifikasi reverse engineering … pastikan semua
target dan batasan di docs benar-benar di taati"). Laporan:
[report/2026-12-25-v43-fleet-recovery-and-dialpath-cursor-executed.md](../../report/2026-12-25-v43-fleet-recovery-and-dialpath-cursor-executed.md),
register mandiri [REQUIREMENT_TRACEABILITY_V43.md](../../report/REQUIREMENT_TRACEABILITY_V43.md),
bukti [report/evidence/v43-fleet-recovery/](../../report/evidence/v43-fleet-recovery/) +
[report/evidence/v43-dialpath-cursor/](../../report/evidence/v43-dialpath-cursor/),
register riset [docs/research/official-client-1.3.0-dial-cursor-research.md](../research/official-client-1.3.0-dial-cursor-research.md).
Baseline `main` = `6268149` (V42 final) diverifikasi segar (FETCH_HEAD ==
HEAD; nol commit pasca-V42). **Hasil (dapat direproduksi):** (1) host
VPS-0 PULIH (boot 24 Des 16:26 WIB; controller aktif, discovery 200
lokal, biner == manifest, firewall host terbuka) — tahap host OPERATOR-0
selesai; (2) **akar kaus split-brain kontrol-plane terverifikasi
3-vantage: IP publik VPS-0 berubah → record `controller.lumajangnetworks.
my.id` masih ke IP lama yang mati** — node→IP-lama timeout semua port;
node→IP-BARU TCP 8080 OPEN + discovery 200 dari kedua jaringan node —
perbaikan = SATU record A (item operator **V43-dns-01**, format jawaban
tersedia; DNS = murni keputusan operator addendum 2026-12-19 §4.3);
(3) loop retry node terverifikasi hidup (challenge 03:20:43/03:15:13
WIB) → re-enroll otomatis pasca-perbaikan tanpa restart; datum jendela
outage dari registry: heartbeat diterima hingga 23 Des 10:03 WIB;
(4) caveat struktural IP dinamis dicatat (tiga opsi operator); (5)
**pendalaman statis mesin dial 1.3.0.102** (nol eksekusi biner; pin
resmi diverifikasi segar): pola registrasi V40 terurai (tag
"HAPPY-EYEBALLS"/"TCP"; tabel keadaan SETUP/PROTOCONNECT/…; dial-setup +
async-wait = handler satu mesin), walk cache DNS per-famili penuh, loop
retry tuntas (0x51-saja), wrapper koneksi gagal-cepat diperkuat;
**KURSOR ALAMAT DUA-FAMILI DITEMUKAN** (`0x1064f8` ambil + `incl`
ordinal = advance ke A-record berikutnya; "check for next AAAA
address: %s"; dipicu counter inconclusive/gagal); **delta lintas-versi:
mesin ini NOL kemunculan pada 1.2.0.84** — lapisan koneksi ditulis
ulang pada 1.3.0; bukti wire S3/B5 (1.2.0) tidak otomatis membawa;
jalur kursor = satu-satunya mekanisme multi-record 1.3.0 → **X1 =
pertanyaan tunggal penentu multi-A pada 1.3.0**; vonis jujur: X1 tetap
RUNTIME-DECISIVE, prior menguat, menyusut ke SATU pivot (pemetaan
errno→status poll transport konkret — ECONNREFUSED masuk kelas-8
"inconclusive" [kursor menyala] vs gagal-cepat [mesin keluar]); 11
observables baru untuk P2 pasca-P1. **Tidak bersentuhan:** nol
peluncuran klien resmi (AUD-36/44 dipegang), nol eksekusi biner klien,
nol mutasi host/DNS/Cloudflare/registrasi/fleet/UAEG, nol perubahan
evaluator/ambang/dokumen-terkunci/RC. **Acceptance tidak berubah:**
G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN →
ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI.


## 2026-12-25 — V42 checkpoint (investigasi sisi-server: baseline + kapabilitas + distribusi + koordinasi + fleet read-only)

Mandat operator 2026-12-25 (master prompt "SERVER-SIDE DEEP REVERSE ENGINEERING, NATIVE OOKLASERVER REPLACEMENT & INTELLIGENT SWARM DISTRIBUTION"). Laporan:
[report/2026-12-25-server-side-investigation-baseline.md](../../report/2026-12-25-server-side-investigation-baseline.md),
[report/2026-12-25-native-server-capability-analysis.md](../../report/2026-12-25-native-server-capability-analysis.md),
[report/2026-12-25-swarm-distribution-feasibility.md](../../report/2026-12-25-swarm-distribution-feasibility.md),
[report/2026-12-25-swarm-coordination-and-scheduling.md](../../report/2026-12-25-swarm-coordination-and-scheduling.md),
[report/2026-12-25-target-achievement-roadmap.md](../../report/2026-12-25-target-achievement-roadmap.md),
[report/2026-12-25-investigation-verdict.md](../../report/2026-12-25-investigation-verdict.md),
register mandiri [REQUIREMENT_TRACEABILITY_V42.md](../../report/REQUIREMENT_TRACEABILITY_V42.md),
bukti [report/evidence/v42-server-side-investigation/](../../report/evidence/v42-server-side-investigation/).
Baseline `main` = `02ebb245` (V41 final) diverifikasi segar: CI run #51644812745 SUCCESS; nol PR; **nol commit pasca-V41** (prompt baseline akurat). **Hasil (semua dapat direproduksi):** (1) matriks uji lokal penuh + race hijau pada pohon baseline (15 paket ber-uji; native/swarm/control race-clean); (2) harness X-series direproduksi di lingkungan segar KEEMPAT (konformasi 25/25; skenario 7/7; T1–T4 ALL PASS; gerbang `--official` menolak exit 2 tanpa `--ratify-aud44` — vonis "P2 siap, hanya menunggu P1" kini 4 lingkungan); (3) register perilaku klien ditinjau ulang — TIDAK ada temuan baru (nol peluncuran klien; permukaan pembuka-ulang UNMET per V40); B1–B14 tetap acuan; (4) laporan kapabilitas native (12 kapabilitas + jawaban 8 pertanyaan mandat §6.2), kelayakan distribusi (A tersedia / B menunggu X1+P1 / C TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS — dipisah tegas), koordinasi swarm (pemisahan control/data plane; jawaban 12 pertanyaan §6.3), roadmap (jalur kritis: pulihkan VPS-0 → P1 → P2 → P4/P5 → P8 → P6/P7 → P9), dan vonis akhir ter-deliver; (5) **probe fleet BACA-SAJA via MCP uaeg: PENEMUAN V42-obs-01 — Master Controller VPS-0 (36.90.174.87) TIDAK TERJANGKAU dari 3 titik pandang independen (sandbox, VPS-1, VPS-2; port 3902+8080); agen kedua node `pending` dengan loop retry tetap hidup (challenge-timeout; agent_seq bertambah hingga ±02:16 WIB 25 Des); snapshot registry last_seen 2026-12-22 03:26 WIB; guest worker hidup, tembolok discovery "not found"**; KEDUA node pekerja TETAP melayani (`/hello` eksternal 200; biner `2e0ddb46…` == manifest v1.6.0-beta.2; journal bersih relay) — bukti runtime fisik PERTAMA untuk properti desain "node melayani ketika controller tidak tersedia"; item operator baru: pemulihan host VPS-0 (prasyarat praktis lane bukti + upacara RC signer #6); (6) backfill konteks tertunda V41 DITUTUP (checkpoint CURRENT_STATE V41 + V42, entri START_HERE 3o, register kumulatif §V38–§V42, blok status README). **Tidak bersentuhan:** nol peluncuran klien resmi (AUD-36/44 dipegang), nol eksekusi biner klien, nol mutasi host/DNS/Cloudflare/registrasi/fleet/UAEG (fleet hanya di-probe baca-saja), nol perubahan evaluator/ambang/dokumen-terkunci/RC. **Acceptance tidak berubah:** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI.

## V41 checkpoint (25 December 2026, ~01:15–02:00 WIB) — baseline closure + G6 evidence-half + operator decision queue

- Session V41 (mandate: "lanjutkan dan pastikan tetap mengikuti aturan baku dari project"; direct continuation of the 2026-12-25 V40 mandate): documentation + HARNESS-SELFTEST lab reproducibility; zero official-client launches (AUD-36/44); zero host/DNS/Cloudflare/fleet/UAEG mutation; no evaluator/threshold/locked-doc/RC change.
- Baseline `main` `2db7ed4` (V40's final commit) verified: **CI run #877 (ID 51632399328) SUCCESS** via fresh API check — the successor verification V40 could not record for its own final SHA; run #876 (`5529168`) SUCCESS; `61c95a9` (51628446024) per the V40 record; intermediate Dec-24 SHAs carry per-session register claims (API listing truncated by the fetch channel — recorded honestly).
- V40 artifact existence audit: achievability map, report, standalone register, evidence bundle (11 files + 4 lab-tools), START_HERE 3m — ALL present at HEAD.
- Reviewer primary-evidence spot pass: `emission-catalog.json` = exactly 51 cases; `address_bearing_findings` = only the static root-HTML brand strings — consistent with the zero-address claim.
- Harness reproduced in a THIRD fresh environment: conformance 25/25; scenario selftests 7/7 (S4 shape 0/0 per blackhole design); T1–T4 ALL PASS; the `--official` mode REFUSES without `--ratify-aud44` (fail-closed verified). Class: HARNESS-SELFTEST (internal client only — NOT official-client evidence).
- G6 evidence-half: VPSxxx runbook reconciled by a dated V41 note (the V17-era `v1.6.0-beta.1` tag literal marked as an RC-ceremony-bound placeholder; the V30-superseded fabric/VIP/route-lease and per-worker-attribution passages in §4/§5/§8 marked HISTORICAL; arch note amd64+arm64 per G5). README accuracy check: latest block V37-continuation, no accuracy defect; V38–V41 blocks not yet reflected (successor item).
- **Operator decision queue delivered** (docs/operations/operator-decision-queue-2026-12-25.md): P1 AUD-44 ratification remains the keystone; every remaining path to BETA_READY is an operator decision with a ready-to-answer format; the agent takes none of them.
- Main cumulative register observation: §V38/§V39/§V40 never appended to REQUIREMENT_TRACEABILITY.md (standalone-register pattern since V36); merge-ready condensed backfill delivered in the V41 session report Appendix A.
- Context continuity: START_HERE entry 3n PUSHED; this CURRENT_STATE checkpoint was prepared-but-not-pushed by V41 (transcription-risk decision, disclosed in V41-10) and backfilled mechanically by this commit.
- Acceptance UNCHANGED: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → **BETA_READY = NO, VPSxxx LOCKED**; closed registers stay closed (reopening conditions probed UNMET by V40 the same day, CLI channel through 1.7.0).
- CI on V41's pushed SHAs: verified post-push (runs recorded in the closing commit message and the session reply).

## 2026-12-25 — V40 checkpoint (RE client↔biner: X1 + closure emisi + peta production-beta)

Mandat operator 2026-12-25 (lanjutkan sampai selesai; pastikan semua batasan wajib ditaati — production beta = no proxy, no relay, all swarm member high entropy and unique, dll. — cek di docs; pastikan target masuk production beta tercapai dengan cara apapun, dimulai dari RE antara speedtest client official <> OoklaServer binary official). Laporan:
[report/2026-12-25-v40-dialpath-emission-executed.md](../../report/2026-12-25-v40-dialpath-emission-executed.md),
register mandiri [REQUIREMENT_TRACEABILITY_V40.md](../../report/REQUIREMENT_TRACEABILITY_V40.md),
bukti [report/evidence/v40-dialpath-emission/](../../report/evidence/v40-dialpath-emission/),
register riset [docs/research/official-client-dialpath-x1-and-emission-closure.md](../research/official-client-dialpath-x1-and-emission-closure.md),
peta [docs/operations/production-beta-achievability-map.md](../operations/production-beta-achievability-map.md).
Baseline `main` = `1c7f1c7` (V39 final; diverifikasi; nol PR terbuka). **Hasil (semua dapat
direproduksi):** (1) **closure emisi server→klien LENGKAP DUA SISI** — katalog wire 51 kasus
byte-exact melawan biner acuan ter-pin 2.11.5.2 di lab terisolasi (banner terverifikasi live;
daemon diberhentikan bersih): setiap emisi kanal pengukuran terklasifikasi
(konstanta/waktu-server/turunan-klien/counter/payload), **pemindaian pembawa-alamat = NOL
temuan**; sisi server statis: tidak ada kunci `OoklaServer.*` yang menyuntik konten ke respons
NetGauge, daftar CAPABILITIES = tabel 2-entri tetap; sisi klien: 1.3.0.102 TIDAK memiliki
string `SERVER_HOST_AUTH`, 1.2.0.84 hanya membawanya dalam tabel pointer tanpa referensi kode
— tidak ada versi yang mem-parsing flag kapabilitas → RE-6 kini tertutup dua sisi dengan bukti
primer segar; (2) **pin-first 1.3.0 struktural di resolver**: limit pertimbangan-alamat default
= 1 (0x9634e) — prior X3 naik kelas; (3) **semantik retry dial 1.3.0 terurai**: budget 6
per-koneksi dikonsumsi status 0x51 ("pending" dari cache percobaan per-family
`ctx+0x138[family]`), ECONNREFUSED TIDAK di-retry di lapisan dial (errno retryable =
{9,32,40,52}) — penolakan gagal-cepat dan keputusan naik ke lapisan stage;
`SameServerConnectionStrategy::next()` melempar tanpa syarat (pin scope-reconnect; validasi
scope initial/scaled/reconnect level kode); X1 TETAP RUNTIME-DECISIVE dengan jangkar statis
baru; (4) seluruh permukaan pembuka-ulang register TIDAK TERPENUHI (kanal CLI di-probe
sampai 1.7.0 = 403; kunci watch config live absen — scaling dinamis ON, strategi multi-server
absen; kanal stabil byte-identik pin); (5) **peta ketercapaian production-beta diserahkan**
(matriks batasan C1–C10 dari docs + definisi tiga-gerbang + graf keputusan P1–P9; vonis jujur:
BETA_READY terjangkau iff keputusan operator diambil; P1 = ratifikasi AUD-44; keputusan
definisi-gerbang P4/P5 milik operator — sesi ini tidak mengubah satu ambang/gerbang pun).
**Celahan penyerahan V39 DITEMUKAN & DITUTUP (V40-16):** CURRENT_STATE.md di `1c7f1c7` TIDAK
memuat checkpoint V38/V39 (klaim V39-17 "DONE" tidak pernah ter-push; kelas celah V39-10) —
backfill kedua checkpoint ada di bawah sesi ini. **Tidak bersentuhan:** nol peluncuran klien
resmi (AUD-36/44 dipegang), nol eksekusi biner klien unduhan (statis saja; biner acuan hanya
driver lab ter-establasi), nol mutasi host/DNS/Cloudflare/registrasi/fleet/UAEG, nol
perubahan evaluator/ambang/dokumen-terkunci/RC. **Acceptance tidak berubah:** G1/G3/ALL_VPS/
G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO,
VPSxxx TERKUNCI.

## 2026-12-24 — V39 checkpoint (BACKFILL oleh V40 — pembaruan CURRENT_STATE sesi V39 tidak pernah ter-push; disusun ulang dari laporan/register V39 yang SUDAH ter-push)

Mandat: kelanjutan arahan operator 2026-12-24 (RE klien resmi; metode distribusi dalam
koridor; jangan terpaku satu metode). Laporan:
[report/2026-12-24-v39-crossplatform-dialpath-executed.md](../../report/2026-12-24-v39-crossplatform-dialpath-executed.md),
register [REQUIREMENT_TRACEABILITY_V39.md](../../report/REQUIREMENT_TRACEABILITY_V39.md),
bukti [report/evidence/v39-platform-dialpath/](../../report/evidence/v39-platform-dialpath/).
Baseline `e868b1c`. Hasil: RE statis lintas-platform (win64 + macosx-universal kedua slice,
digest segar): mesin multi-server + kosakata config 1.3.0 yang diperluas + stage
`http-download` hadir di SEMUA platform resmi (perluasan bukti, bukan pembukaan);
macOS = Network.framework + libresolv + URLSession, NOL simbol MPTCP (D7 tertutup statis,
X6 opsional); lapisan dial 1.3.0 terpetakan (mesin status tunnel/proxy-aware
Happy-Eyeballs; seleksi alamat dua-slot per-family; budget retry per-koneksi 6 identik
linux+win64); klaster 498-string `suite.*` terpetakan (daftar watch diperluas); man-page
resmi 1.2.0 mengakui "experimental support for multi-server testing"; harness X-series
DISERAHKAN dan tervalidasi mesinnya (konformansi protokol 25/25 + mesin skenario 7/7 —
kelas HARNESS-SELFTEST, klien internal, BUKAN bukti klien resmi); lingkungan eksekusi
terbukti mampu listener TCP/UDP lokal (pemblokir V38-09 tidak berlaku kelas ini); watch
pasif: SEMUA kondisi pembuka TIDAK terpenuhi; hostname fleet masih single-A; artefak AAAA
`::ffff:` tercatat untuk operator. Acceptance TIDAK BERUBAH (BETA_READY NO / VPSxxx
LOCKED); nol peluncuran klien resmi, nol eksekusi biner, nol mutasi. CATATAN KOREKSI V40:
klaim register V39-17 bahwa pembaruan CURRENT_STATE "DONE (this commit series)" tidak
pernah mencapai main — diperbaiki oleh backfill ini (V40-16).

## 2026-12-24 — V38 checkpoint (BACKFILL — celah yang ditemukan V39 [V39-10]; pembaruan CURRENT_STATE tidak pernah ter-push; disusun ulang oleh V40 dari laporan/register V38 yang SUDAH ter-push)

Mandat: arahan operator 2026-12-24 (RE klien resmi; distribusi payload cerdas oleh semua
member; sedalam mungkin; dalam koridor). Laporan:
[report/2026-12-24-v38-client-1.3.0-delta-and-methods.md](../../report/2026-12-24-v38-client-1.3.0-delta-and-methods.md),
register [REQUIREMENT_TRACEABILITY_V38.md](../../report/REQUIREMENT_TRACEABILITY_V38.md),
bukti [report/evidence/v38-client-delta/](../../report/evidence/v38-client-delta/).
Baseline `b9c67f8`. Hasil: dua sesi CLI resmi TERDAFTAR-ASLI melawan endpoint 75239
(1.3.0.102 EXIT=0 — bukti wayar 1.3.0 PERTAMA; 1.2.0.84 EXIT=0 kontrol; persisted=false;
kualifikasi prosedur AUD-44 dicatat jujur dan RATIFIKASI OPERATOR DIMINTA — V38 §3);
delta statis penuh 1.2.0↔1.3.0 (kosakata `reconnectionStrategy`/`firstServerIndex`/
`serverCount`/`connectionStrategy`; stage `http-download` kelas-pertama berkorelasi wayar
pergeseran enum; jalur DNS di-rework: `DnsQueryRecorder`+`HAPPY_EYEBALLS` → re-test S1–S4
di 1.3.0 = HUTANG [X3]); `serverhost=` config API menghormati seleksi eksplisit lintas-geo;
register D-series disusun (Tier 1 valid hari ini: D1 seleksi-latency populasi tanpa delay
artifisial, D2 failover seleksi, D3 failover alamat waktu-koneksi multi-A [keputusan
operator], D4 fail-fast [terimplementasi V33]; Tier 2 watch: D5 engine multi-server, D6
lane http-download, D7 MPTCP, D8 steering web; Tier 3 luar koridor) + desain X-series;
sandbox V38 memblokir listener TCP lokal (intersepsi transparan — dicatat jujur). Acceptance
TIDAK BERUBAH; insiden publikasi tidak terulang. CATATAN V40: harness yang didesain V38
diserahkan V39 (commit 4180b96); celah manifest V38 lain ditutup V39.

## 2026-12-23 — HTTP 302 forensic research checkpoint (riset sempit operator: redirect 302 & kelayakan zero-relay)

Mandat operator 2026-12-23 (master prompt HTTP 302 redirect forensic research). Laporan:
[report/2026-12-23-http302-redirect-forensic-research.md](../../report/2026-12-23-http302-redirect-forensic-research.md),
register §HTTP302 pada [REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md),
bukti statis [report/evidence/http302/](../../report/evidence/http302/). Baseline `main` =
`b02a293c` (identik baseline mandat; tidak tersupersesi; nol PR terbuka; VERSION
`1.6.0-beta.2`; rilis tetap `v1.6.0-beta.2`). **Hasil (semua dapat direproduksi):**
(1) vonis **NO-GO — 302 tidak applicable untuk target proyek**: jalur pengukuran CLI resmi
1.2.0.84/1.3.0.102 = NetGauge native dengan NOL permintaan HTTP (B1–B14; S1–S4; E-suite;
tangkapan V23 42 aliran TCP ke satu endpoint ter-pin) → Gate A FAIL; stop-condition §12.1
tercapai; rekomendasi format-A mandat; register R1–R5/AUD-03/AUD-43 tidak dibuka ulang;
(2) **reproduksi pin segar 5/5 digest** (`31f1124c…` / `84645c4e…` / `f19e5ed2…` + kedua
arsip) dari lingkungan eksekusi baru; probe pasif kanal resmi 1.3.0 byte-identik — tanpa
eksekusi biner (disiplin V37); (3) **RE statis segar**: kedua CLI menyematkan stack libcurl
dengan mesin redirect (`CURLOPT_*`, `Enable redirect follow`, `Location:`) HANYA pada jalur
config/telemetri milik Ookla (`app.saveTestResultUrl` — basis statis AUD-44); RTTI mesin
strategi identik antar versi; biner acuan 2.11.5.2: stack penyaji Poco+`OoklaWebSocket`,
tabel frasa-alasan 3xx TANPA frasa "Found" (302) berdiri-sendiri, mesin redirect hanya
outbound (Poco HTTPClientSession + OpenSSL OSSL_HTTP), `hostMatches`/`handoff` NEGATIF;
307 tetap perilaku 2.11.7 versi-qualified (U-17); (4) **riwayat 468 commit dipickaxe**:
tidak pernah ada mekanisme 302 di produk; satu-satunya `http.StatusFound` =
uji-negatif probe anti-redirect F29 (`internal/control/v6_test.go:122`); (5) jalur
web-client (XHR/WS) dinilai TERPISAH: end-to-end NOT-TESTED, upload-302 NOT_SUPPORTED
struktural (POST→GET, body hilang — alasan lane Direct Edge historis memakai 307), bukan
client acceptance; (6) satu sel basi matriks kompatibilitas DIKOREKSI (CFG-32:
edgeHandoffUrl dihapus V25/F01; legacyAssetsDir tetap). **Tidak bersentuhan:** nol mutasi
host/DNS/Cloudflare/registrasi/fleet (endpoint MCP uaeg tidak digunakan); nol peluncuran
client resmi (AUD-36/44); nol eksekusi biner resmi; evaluator/ambang/dokumen-terkunci tidak
disentuh. **Acceptance tidak berubah:** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL,
ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI; Sasaran B
tetap TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS.

## 2026-12-22 — V37 checkpoint (verifikasi baseline + penyempurnaan evaluator + regresi arsip + verifikasi fleet baca-saja)

Mandat Master Prompt V37 (21 Des 2026). Laporan eksekusi:
[report/V37-all-vps-production-beta.md](../../report/V37-all-vps-production-beta.md),
register §V37 pada [REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md),
bukti [report/evidence/v37/](../../report/evidence/v37/). Baseline awal
`main` = `69a2fc9` (V36 follow-up). **Hasil sesi (semua dapat
direproduksi):** (1) **integrasi V36 TERVERIFIKASI SELESAI** — commit
operator `605dc23` ancestor main via PR #19 merge commit `b87f33b`
(dua parent — bukan squash; `git diff` atas 5 berkas patch = kosong;
branch v23/v35 juga ancestor); (2) **CI pada SHA integrasi lengkap dan
jujur** — run push main `50878411235` @ `b87f33b` GAGAL sekali di job
scale-lab (overhead CPU/byte 7,38% > 5%; runner bersama menjalankan dua
workflow serentak) sementara pohon yang sama hijau pada 6 run lain
hari itu → transient kelas variansi runner terdokumentasi (V34
AUD-42/V35 §5); celah kutipan laporan V36 §9.1 DITUTUP; (3) **evaluator
gate DIPERKETAT sesuai §6 mandat**: setiap peran wajib kombinasi harus
terkualifikasi sebagai host langsung pada KEDUA arah (012 dengan
DL={0,1}/UL={1,2} — "dua dari tiga" — kini DITOLAK; sebelumnya lolos
lewat union), dan baris 02 mewajibkan koordinator (peran fleet 1, VPS1)
dideklarasikan dengan payload nol (fail-closed; byte sub-ambang pun
ditolak) — 5 tes negatif baru + 26 tes gate hijau; (4) **regresi replay
arsip E3** (§4.2 mandat): `tests/differential/test_e3_replay.py` — 151
sampel acuan pada 15 ukuran potongan (1 byte … seluruh rekaman), 15/15
OK tanpa kehilangan/duplikasi; di-wire ke CI; (5) **kampanye
diferensial AUD38 DIULANG** pada kandidat terintegrasi dengan acuan
ter-pin diverifikasi driver (`f19e5ed2…`): 10/10 skenario × 2 engine —
MEREPRODUKSI baseline arsip V35 (deviasi terdaftar U-16 + V35-obs-01
tetap; tanpa divergensi baru); (6) **verifikasi offline CLI resmi** —
1.2.0.84 `31f1124c…` == pin dan 1.3.0.102 `84645c4e…` == bukti V34 dari
kanal resmi; TIDAK ada versi CLI terbaru yang baru dipublikasikan →
tidak ada bukti material baru (eksperimen negatif tertutup tidak
diulang); (7) **fleet 3/3 baca-saja sehat 2026-12-22 08:25 WIB** —
digest `2e0ddb46…` == manifest seragam; kebersihan relay BERTAHAN
lintas reboot VPS-1 (0 baris relay/distribusi sejak penghapusan V36);
port VPS-2 = 8080-only terkonfirmasi `ss` live; cert controller LE s.d.
2027-03-11; (8) matriks lokal penuh HIJAU (gofmt/build/vet/unit/e2e/race/
crossbuild/parity/r15) pada pohon kandidat; CI pada SHA final push =
gerbang otoritatif. **Tidak berubah:** tanpa sesi client resmi baru
(AUD-36/44 mengikat; preflight tetap menolak) → G3/ALL_VPS
NOT_VERIFIED; Sasaran B tetap TECHNICAL NO-GO UNDER CURRENT
CONSTRAINTS; BETA_READY = NO; VPSxxx TERKUNCI; tidak ada RC; nol mutasi
host (sesi baca-saja); nol kredensial dalam artefak.

### V37 continuation (2026-12-22, post-report)

Passive reopening-surface probes: NO material change (CLI 1.3.0.102 still newest, pinned digests match; live config unchanged — saveTestResultUrl present, connectionStrategies absent; OoklaServer stable channel ships the pinned 2.11.5.2 binary byte-identical) → every closed-register reopening condition remains unmet; the negative experiments stay closed. Fleet read-only re-verified 3/3 healthy on v1.6.0-beta.2 (uniform digest 2e0ddb46…, relay-clean on all hosts, VPS-2 8080-only, VPS-2 load ~6.4 noted). Register corrections: U-03 RESOLVED by V24 (stale cells fixed; regression re-verified green on the execution tree) and U-14 closed at code level by V24 (live-lane rerun tied to the next release) — the G2 blocker list is corrected, verdict unchanged. V35-obs-01 ANALYZED (mechanism proven: passive-discard RST vs active-discard FIN; official path unaffected; ratification stays with the operator). Full local matrix 14/14 green. Acceptance unchanged: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx LOCKED. Evidence: report/evidence/v37/continuation-2026-12-22.md + cont/ + report §11 + register V37-11..16.

### V37 continuation-2 (2026-12-22, second post-report session)

The operator's uploaded `ookla-url-database.json` (main `6413b65b`, CI green on that SHA) was executed to its embedded rules: official CLI channel re-probed from the official CDN (1.3.0/1.3.0.102 still newest; 1.2.1–1.5.0 = HTTP 403; all five linux 1.3.0 architectures downloaded and digest-verified); the official OoklaServer installer was read as TEXT and never executed — the stable-channel binary URLs resolved per platform and verified by download + sha256 (x86_64 binary == the reference pin `f19e5ed2…`; tarball byte-identical to the earlier same-day probe; aarch64/macosx digests recorded as fresh data; freebsd13_64 = AccessDenied recorded honestly); all three reference pins (`31f1124c` / `84645c4e` / `f19e5ed2`) reproduced fresh from a new execution environment; live config re-probed materially unchanged (saveTestResultUrl present; connectionStrategies absent); fleet read-only re-verified 3/3 healthy on v1.6.0-beta.2 (uniform digest, relay-clean including post-reboot VPS-1, VPS-2 8080-only, controller cert notAfter 2027-03-11 re-verified at `/etc/speedtestserver/tls/controller-fullchain.pem`, VPS-2 load ~4.8–5.7 noted). Every reopening surface remains unmet → the closed negative experiments were not re-run; acceptance unchanged: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx LOCKED. Zero client launch (AUD-36/44), zero downloaded-binary execution, zero host mutation. Evidence: report/evidence/v37/url-database-verification-2026-12-22.md + cont/{fleet-readonly2-2026-12-22.md, fleet2-VPS*.txt, cli-config-2026-12-22b.json} + report §12 + register V37-17..V37-20.

## 2026-12-21/22 — V36 checkpoint (fleet re-verification over authorized MCP uaeg + operator action #1: VPS-1 residual V8 relay key REMOVED and VERIFIED)

Mandat operator langsung (eksekusi ke semua VPS via MCP uaeg dari lingkungan
berwenang; commit → merge → push, main only). Laporan eksekusi:
[report/V36-fleet-reconciliation-and-relay-removal.md](../../report/V36-fleet-reconciliation-and-relay-removal.md),
register §V36 pada [REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md)
+ register mandiri [REQUIREMENT_TRACEABILITY_V36.md](../../report/REQUIREMENT_TRACEABILITY_V36.md),
bukti [report/evidence/v36/](../../report/evidence/v36/). Baseline `5e6cebf`
(finalisasi V35) → komit berantai di main: `8888bf8` (laporan+bukti) →
`d78108a` (START_HERE 3f) → `b87f33b` (merge AUD38 evidence-integrity fixes
PR #19 — operator-authored `605dc23`; CI GREEN runs `50878169785` +
`50816590893`) → `51e1f6d` (README) → `bdaf1b3` (CONTRACT) → `fb72c31`
(register mandiri) → finalisasi `7b66a55`.

**Hasil sesi (semua dapat direproduksi):** (1) **pemblokir V35 §6 TERATASI**
— ketiga endpoint MCP uaeg (VPS-0/VPS-1/VPS-2 :3902) terjangkau dan
terautentikasi dari lingkungan eksekusi berwenang (UAEG v1.1.6; key-id
k-aa0a5f5043e8 / k-9906c5d6c249 / k-5ab60bb76b08 sesuai registrasi
operator); (2) inventaris read-only: 3/3 node sehat pada v1.6.0-beta.2,
digest proses `2e0ddb46…` == manifest pada ketiga host, membership
revision 398, heartbeat segar, discovery bertanda tangan (net-cab5e1b2,
node_count 3), port 5060/8080 listening pada VPS-1, VPS-2 = 8080-only
sesuai kebijakan port node Swarm (banner startup daemon `ports=[8080]`
otoritatif; sel port VPS-2 "5060" pada tabel bukti V36 adalah salah-salin
kolom VPS-1), `/hello` eksternal 200; (3) **aksi operator #1 EXECUTED &
VERIFIED** — residual `STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080`
pada `/opt/speedtestserver-node/.env` VPS-1 (baris 22; banner journal "V8
ingress-relay / distribution: enabled" pada setiap start — temuan V34
terkonfirmasi hidup) DIHAPUS dengan backup byte-exact `cp -a` →
`.env.bak-relay-removal-20261221T103907Z`, restart service, dan
diverifikasi: 0 baris relay/distribusi pada journal pasca-restart, port
tetap listening, nol koneksi ke backend lama, `.env` tetap 600 root:root
(1178→1127 byte), re-enroll epoch 35, registry revision 399, 3/3 healthy
— pelanggaran kontrak zero-relay pada endpoint resmi 75239 DITUTUP di
fleet, dan prasyarat runbook upgrade VPS-1 (V35 §12) terpenuhi; (4) bukti
read-only item operator lain (cron pengukuran VPS-2, layanan pendamping
nPerf/ZeroTier, instalasi duplikat VPS-2 tidak berjalan, cert controller
LE `CN=controller.lumajangnetworks.my.id` notAfter 2027-03-11 — koreksi
atas catatan "static pair" V34); (5) AUD38 evidence-integrity fixes (karya
operator `605dc23`) di-merge ke main melalui PR #19 dengan CI GREEN;
(6) nol peluncuran client resmi (AUD-36/44 tetap binding), nol RC
dipotong, nol perubahan kode/DNS/registrasi/identitas oleh sesi.

**Tindak lanjut berkas-utama (2026-12-22, SELESAI):** pembaruan yang
tertunda pada laporan V36 §9.2 (kendala ukuran berkas tunggal pada kanal
push sesi sebelumnya — jujur dicatat, bukan dilewati diam-diam)
diselesaikan: checkpoint V36 ini pada CURRENT_STATE.md, register §V36
pada berkas utama REQUIREMENT_TRACEABILITY.md, dan catatan penyelesaian
pada laporan + register mandiri, semuanya didorong ke main melalui
commit → merge → push. Pra-push, fleet diverifikasi ulang read-only:
ketiga endpoint MCP uaeg masih terjangkau; layanan aktif 3/3 pada
v1.6.0-beta.2 dengan digest manifest utuh; registry controller revision
401 dengan 3/3 reachable; discovery bertanda tangan menyaji node_count 3
(locator_rev 5); `/hello` eksternal 200 pada VPS-1/VPS-2; **penghapusan
relay VPS-1 BERTAHAN melewati restart pasca-reboot host** (startup bersih
2026-12-22 03:25 WIB, 0 baris relay/distribusi sejak penghapusan, kunci
`.env` tetap tiada).

**Status acceptance TIDAK BERUBAH: BETA_READY = NO (NO-GO); VPSxxx
TERKUNCI; gate G1–G6 NOT_VERIFIED (tidak ada bukti baru yang mengubah
vonis `evidence/v35/gate-current.json`); Sasaran B tetap TECHNICAL NO-GO
UNDER CURRENT CONSTRAINTS.**

## 2026-12-20 — V35 checkpoint (production-beta mandate: baseline re-verified at 73aa70e, mandatory engineering results §4, gate tooling, Ookla questions draft)

Master prompt V35 (this session; execution record
[report/V35-production-beta.md](../../report/V35-production-beta.md), register
[REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md) §V35
+ pemetaan Master-Requirements §1–16; bukti
[report/evidence/v35/](../../report/evidence/v35/)). Baseline `73aa70e`
(CI `50532171536` + `50575381759` SUKSES pada SHA sama; angka 21,94%/13,25%
diverifikasi dari log job scale-lab).

**Hasil sesi (semua dapat direproduksi):** (1) evaluator agregat G1–G6
(`sessioneval gate`) dengan keluaran JSON per-syarat + exit nonzero selain
PASS penuh + 15+ tes negatif §4.5 — dijalankan pada paket status aktual:
**NOT_VERIFIED exit 2** (konsisten BETA_READY=NO); (2) preflight offline
nonpublishing (`internal/preflight`) — peluncur tiruan membuktikan NOL
panggilan pada setiap kasus gagal; pada realita AUD-44 preflight MENOLAK;
(3) alat pembaca log tersanitasi per-percobaan (`cmd/attempttimeline`) —
urutan kandidat→pilihan→kontak→tambahan→unggah→finalisasi, endpoint
pra-kontak vs pasca-respons (kausalitas tidak dibuktikan oleh urutan waktu),
dua sisi, unknown eksplisit; (4) kampanye diferensial segar vs biner acuan
ter-pin (sha256 `f19e5ed2…` diverifikasi) — 10 skenario (S1, E1–E6,
D1–D3) data MENTAH per skenario tersimpan (`evidence/v35/aud38-campaign/`)
— menutup celah "E/D hanya diringkas"; semua MATCH kecuali deviasi U-16
terdaftar (diukur segar: 65502 pada burst 200k; 112 pada chunk-kecil) dan
**V35-obs-01 baru** (E5: acuan menutup stream dengan RST, Go dengan FIN —
terdaftar, tidak diakali); regresi Go baru: atribusi terlambat + koneksi
paralel di bawah cap 15 s (LULUS); (5) scale-lab berpasangan urutan
DIBALIK (saklar `scalelab -ab-reverse`) — 6 run dilaporkan bersama:
median regresi 6,27%, median CPU overhead +1,00%, seluruh ≤5% target;
urutan bukan penjelas sebaran (run terbalik 2,25% di dalam sebaran lokal
0,00–6,49%); selisih CI 100-node = runner-dependent (konsisten V34),
tanpa ambang baru; (SHA eksekusi 053a8fa; CI run 50619917697 pada exact SHA = SUCCESS,
https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50619917697).
(6) fleet re-check BLOCKED dari lingkungan eksekusi
(endpoint VPS tidak terjangkau dari sandbox — egress; inventaris
2026-12-19 tetap bukti terakhir; **aksi operator #1 belum terverifikasi
terhapus**); (7) draft pertanyaan Ookla disiapkan (nonpublishing,
multihost UL/DL, koordinator tanpa payload, daemon drop-in) — TIDAK
dikirim tanpa mandat. Matriks lokal penuh hijau (unit/race/e2e/parity/
r15/probe/cross-build/installer/guest 16/16). RC v1.6.0-beta.3 TIDAK
dipotong (signing operator + gate gagal). Sasaran B tetap TECHNICAL NO-GO
UNDER CURRENT CONSTRAINTS; target tidak diubah.

## 2026-12-19 — V34 checkpoint (single-session acceptance mandate: AUD-32..44, §4 research verdict, fleet inventory, release-gate status)

Master prompt V34 (this session; mandate transcript + evidence in
[report/evidence/v34/](../../report/evidence/v34/), register in
[REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md)
§V34). Baseline `0d61f05` (CI `50449392873` green).

**§4 research verdict (the determining question).** Re-verified with
FRESH primary evidence (hash-verified pinned client binary from the
official CDN; static RE; live-config passive capture; the NEW official
client 1.3.0.102 analyzed differentially): NO lawful server-side action
can make a stock official client send UL payload to a second physical
address while still sending UL to the first within one session 75239.
H1/H2 refuted for the tested combination, H3 investigated (1.3.0.102 =
platform/transport fixes only; connection-strategy machinery, protocol
surface and CLI options identical; no nonpublishing mode). Full chain
of endpoint-decision sources: 7 links, each evidence-backed
([aud43-endpoint-decision-sources.md](../../report/evidence/v34/aud43-endpoint-decision-sources.md)).
**Objective B verdict: TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS
(unchanged, now with fresh primary evidence). Objective B is NOT
replaced by population distribution (mandate §1) — the V33 PONG-steering
feature was REMOVED from the product (AUD-35; V34 §2 bans artificial
selection delay in production AND evidence runs).**

**AUD-32..44 (source fixes, all regression-proven, red/green where
reproducible):**
- AUD-35: pongsteer.go deleted; `STS_PONG_STEER_CAPACITY_MBPS` =
  CONFIG_INVALID for ANY value; capacity telemetry unchanged.
- AUD-32: the drain/resume LISTENER transition now runs inside the
  durable directive application — a failed Resume rebind (busy port)
  REFUSES the directive (no false ack; drain state kept; controller
  re-delivers; recoverable); persist-failure compensates the listener.
- AUD-34: bind-all-endpoints-then-serve in `mux.go` (no partial port
  set can ever serve; TCP+UDP collision regressions).
- AUD-33: honest TCP dial classification (ECONNREFUSED only = refused;
  timeout/blackhole and other errors fail the fail-fast tests closed).
- AUD-38: LIVE differential vs the pinned OoklaServer 2.11.5.2
  (available in-repo via the parent repo, hash-verified) — NEW parity
  gap found and FIXED: the ~15 s UPLOAD_STATS stream cap (151 samples,
  clean close; the V31b "runs until disconnect" claim is DISPROVEN and
  superseded); U-16 swallow refined (deterministic per-UUID ~64 KiB
  first-burst discard; remains a registered deviation — byte-exact
  replication is impossible across TCP chunkings).
- AUD-39: the V31b claims lawfully re-produced with primary evidence.
- AUD-42: paired scale-lab repetition (30 nodes; sandbox-limited)
  reported with variance + CPU/byte + runner conditions.
- AUD-36/AUD-44: official-client acceptance BLOCKED — no nonpublishing
  mode exists in either CLI version; hosts-file/DNS mocking banned by
  V34 §2; the 7-published-results incident must not repeat.

**Fleet read-only inventory (2026-12-19T09:25Z snapshot; evidence
[evidence/v34/fleet-inventory-*](../../report/evidence/v34/)).** All
three nodes healthy on v1.6.0-beta.2 (process digest `2e0ddb46…` ==
release manifest), 3/3 membership, fresh heartbeats, TLS certs valid
into 2027 (controller static pair — operator renewal decision pending).
**CRITICAL FINDING: VPS1 (the official endpoint, ID 75239) runs with
the V8 ingress-relay ENABLED** — residual `STS_DISTRIBUTOR_BACKENDS=
vps0@125.164.211.195:8080` in its `.env`; the beta.2 binary's journal
proves "distribution: enabled" at every start. No transit observed at
snapshot time (no established backend connections), but the machinery
is live on the production official endpoint — a zero-relay contract
violation. The session's fleet access is READ-ONLY by mandate, so this
is recorded as the #1 operator action: remove the key (the next
release's guard rejects it CONFIG_INVALID — VPS1's upgrade runbook must
remove the key first or the daemon will refuse to start). Also pending
operator review (carried from V31): VPS2 measurement crons (official
CLI 1.3.0.102 every 5 min + hourly against its own endpoint — ~288
published results/day), nPerf + ZeroTier companion services on VPS1/2,
VPS2 residual duplicate install dir, VPS1 legacy OoklaServer tree.

**Release engineering.** Next release number per procedure:
**v1.6.0-beta.3** (source changes since beta.2: V33 fail-fast/lifecycle
+ V34 AUD fixes). NOT cut this session: (a) the signing key (keypair #6)
is operator-held on VPS-0 and fleet access is read-only by mandate;
(b) the G-gates FAIL (G1 BLOCKED nonpublishing; G3 Objective B NO-GO).
CI green on the exact pushed SHA is verified post-push (see the V34
report). **BETA_READY = NO (NO-GO). VPSxxx LOCKED. BETA_DEPLOYED /
PRODUCTION_FINAL = NO.**



## 2026-12-19 — V33 checkpoint (server-side parity workstream: CI F1 forensic fix + fail-fast + PONG steering + acceptance-CI path change)

Master prompt V33 (this session). Baseline verified live: `main` `d6c433c`,
release `v1.6.0-beta.2`, latest CI run `50393120119` on exactly `d6c433c` =
**FAILURE** with only `v15-lab` red (build-test/scale-lab/v9-lab green).

**F1 forensic closure (root cause at source level, evaluator correct).**
Artifact `17270145493` downloaded and hash-verified (`9e1befb3…` matches the
job log). The attempt-1 R10 violation is ONE post-withdrawal conn_open on
worker2: source `10.99.3.2` (worker3, a swarm peer — NOT the client
`10.99.0.2`), 371 µs lifetime, zero payload bytes, no UUID (conn_open never
carries one), +40 ms after the SIGTERM, 169 ms BEFORE the attempt's capture
window opened (w2 pcap: 0 packets). Root cause: `native.Server.Close()`
closed only the `closed` channel — the TCP/UDP listeners stayed BOUND, so
the accept loops kept accepting during the shutdown linger (`main.go` sleeps
50 ms after ctx cancel). The R10 evaluator is CORRECT (fail-closed by
design: an unattributable post-withdrawal conn_open is a new-flow
violation; it was never excluded by IP, and the new R10c regression proves
a backdated timestamp cannot hide it either). The fix is in the SOURCE
LIFECYCLE, exactly where the mandate points: `Close()` now unbinds all
listeners, and the accept path gained `Suspend(reason)`/`Resume()` listener
supervision. Regression-proven hermetically
(`internal/native/failfast_lifecycle_test.go`): post-Close and
post-Suspend dials are refused fast, no conn_open is recorded, in-flight
connections keep serving (drain semantics), UDP rebinds on resume.

**Fail-fast (V33 Phase 4, operator addendum 2026-12-19 §4.4) IMPLEMENTED.**
The durable drain state (F22) now translates into a CLOSED measurement
port: drain directive → `Suspend` (RST for new connections, in-flight
sessions untouched), resume directive → `Resume` (rebind after the health
preflight, bind failure keeps the port closed), and a node restarting into
durable drain starts with the measurement port never opened
(`Config.StartSuspended`, wired from `agent.Draining()` restored from
`maintenance.json`). Controller/Guest/peers are NOT dependencies for a
healthy local native plane (a standalone node serves; the drain state is
the only local no-serve condition). All transitions emit the existing
`serving_gate` metrics event with a reason + are logged.

**Per-CLIENT PONG steering (V33 Phase 3, B2/E5b) IMPLEMENTED (opt-in,
disabled by default).** `internal/native/pongsteer.go`: the node's REAL
serving load (the same capacityTracker EWMA the heartbeat reports, ticked
every second) drives a bounded, deterministic +200 ms PONG response delay
(the E5b-proven magnitude) while load stays ≥70% of a configured capacity
reference (`STS_PONG_STEER_CAPACITY_MBPS`; unset = no steering, no
fabricated "busy"), hysteresis exit <50%, 5 s dwell both ways. The
probe-vs-session discriminator is evidence-backed: official selection
probes are exactly `HI + PING x3-5` (E0/B2), while every session
connection type issues a non-PING command first (session latency lane
`GETIP|PING x5` — d1/c1/f1 captures; DL `HI|DOWNLOAD`; UL `HI|UPLOAD`;
loss `HI|INITPLOSS`; stats `HI|CAPABILITIES|UPLOAD_STATS`) — so steering
touches probe-shaped connections only, never measurement connections,
never the PONG payload, never DL/UL/loss/stats traffic, never the WS lane;
per-connection cap 8 pongs bounds unknown client variants. Tests:
`internal/native/pongsteer_test.go` (thresholds, boundary, hysteresis,
dwell, recovery, disabled fail-safe, negative clamp, concurrency,
probe-vs-session, cap, idle no-op).

**Acceptance-CI path change (V33 §2.1 items 6–8 / Phase 1 item 6).**
`v15-lab` and `v9-lab` jobs are REMOVED from `.github/workflows/ci.yml`:
they gate the provider-fabric/ECMP emulation that the network-entropy
addendum (V30/V31) closed as OUT OF SCOPE — a runner emulation can never
be PASS_REAL for the network-island architecture. The harnesses stay
in-tree with `HISTORICAL / NOT AN APPROVED SOLUTION PATH` banners. Their
invariants are preserved hermetically with UNCHANGED strictness: R1–R11
evaluator regressions incl. the new R10c clock-skew case
(`tests/v15/r15_regression.sh` + sessioneval unit tests), the native
listener-lifecycle regressions, and the F01 zero-relay rejection matrix.
No thresholds were lowered; the failing F1 evidence and its run stay in
history untouched.

**Local verification (sandbox):** gofmt/build/vet clean; full unit
`./internal/... ./cmd/...` green; e2e green; race green; cross-build
amd64/arm64 green; config parity green; r15 regression green (incl.
R10c); installer+updater lab green; guest typecheck+vitest green.
Scale-lab is NOT reproducible in this 2-vCPU sandbox (100-daemon
convergence starved: 0/100 enrolled in 300 s) — environmental, not a
source regression (the scale job was green on `d6c433c` at GitHub infra,
run 50393120119, and this session's diff does not touch the
enrollment/convergence path); the authoritative gate is CI on the pushed
SHA.

**No live-host mutation this session** (no VPS credentials in scope):
fleet inventory, VPS-1 real-client validation, RC signing and any
deployment remain operator-gated. Full record:
[report/V33-server-side-parity-per-client-steering-fleet-readiness.md](../../report/V33-server-side-parity-per-client-steering-fleet-readiness.md).

## 2026-12-19 — Client-behavior foundation + SAED closure

Operator directive 2026-12-19 (all server-side; no BGP/DNS-modification/MITM;
analyze the official client as the foundation) recorded in
[OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md](OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md).
Executed: multi-A experiments S1–S4 (stock client, LIVE official config,
official `-o`, namespace-private hosts-override instrument, 3/3 replications
on key scenarios) — client **pins the FIRST A record for the whole session**
(no rotation, order-sensitive), **fails over to the next record only when the
first REFUSES (RST)**, and **aborts on blackhole** — plus recovery of the
E0–E6i server-side suite and RE-1..RE-7 binary findings. Consolidated into
[docs/research/official-client-behavior-specification.md](../research/official-client-behavior-specification.md)
(B1–B14 + server-side consequence per behavior).
Consequence: the R1–R5 referral register is CLOSED —
**TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** for per-session multi-node
distribution with the unmodified official client (CLI 1.2.0.84 Linux/x86_64):
no protocol referral surface (RE-6), client multi-server engine config-gated
+ upload pinned (RE-1..RE-4, E6h/E6i), DNS resolve-once/pin-first (S1–S4).
The swarm target is restated server-side-only: drop-in replacement (Sasaran A),
per-CLIENT distribution via PONG-latency steering (E5b), mandatory fail-fast
(RST on unhealthy), optional connect-time failover via multi-A registration
record (operator decision pending). Zero-relay unchanged. Open: real-machine
VPS-1 validation (credentials unavailable this session), operator decision on
multi-A. Full record:
[report/2026-12-19-client-behavior-foundation-executed.md](../../report/2026-12-19-client-behavior-foundation-executed.md).

## 2026-12-18 — V31 checkpoint (installer AUD-10/11/12 closed + fleet read-only audit + AUD register opened; fabric decision superseded by V30)

Executed against baseline `main @ 24757fd1` (re-verified: CI 50315813471
4/4, tag v1.6.0-beta.2 → 41b5ad9, VERSION coherent). New session HEAD
`93ab1b3` (fix + regression suite). Full record:
[report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md](../../report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md).

- **Operator decision recorded:** V30 network entropy — every node is an
  independent network island; provider fabric (BGP/anycast/shared VIP/
  pass-through L4) is OUT OF SCOPE as a solution path; solution space is
  node/server-controlled only; SAED is the primary candidate, status
  INVESTIGATION; client must stay unmodified; zero-relay criteria unchanged.
  Addendum: [OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md](OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md);
  superseded markers added to zero-relay-physical-fabric.md,
  distributed-data-plane-research.md, single-session-distribution.md and the
  reverse-engineering dossier; README/CONTRACT reconciled (fabric statements).
- **Installer defects closed (AUD-10/11/12):** undefined `trap_no` on the
  TLS success path (stderr noise + 3 leaked mktemp files on every install
  with an ACTIVE TLS pair — shipped in the beta.2 channel) removed with
  success-path cleanup; the V20 5.3 SAN gate no longer trusts
  `openssl x509 -checkhost` exit codes (inert on OpenSSL 3.0.22 live on
  VPS-2, enforced on 3.5.10) — SAN is parsed from the -text dump with DNS/IP
  SANs separated, CN not a fallback, canonical IPv4/IPv6 matching, and
  `https://[2001:db8::1]:8080` now parses to host `2001:db8::1`; a newly
  proven defect class is fixed too: an IP-literal advertise with a VALID IP
  SAN was rejected by -checkhost on 3.5.x. New AUD series in
  tests/installer/run.sh (19 assertions, split-stderr + isolated TMPDIR):
  verified FAILING pre-patch (10 FAIL lines) and ALL PASS post-patch with
  the whole installer/updater lab green (207 PASS / 0 FAIL); go build/gofmt/
  vet/unit green; per-file `bash -n` green.
- **Fleet (read-only, live 2026-12-18):** 3/3 services active; 3/3 active
  binaries match the signed beta.2 manifest digest `2e0ddb46…` (AUD-01
  partial, RC pending); registry rev 395, 3/3 healthy+reachable on per-node
  domain endpoints; VPS-2 runs OpenSSL 3.0.22 (new gate is version-proof);
  VPS-0 controller TLS is a static pair expiring 2027-03-11 (AUD-13 open);
  honest new findings: VPS-2 legacy 5-minute official-CLI cron +
  nPerfServer (:8081/:8443, unrelated benchmark workload) + load ~4;
  VPS-1 zt-moon-updater/php cron; VPS-2 stale duplicate install recorded
  for operator cleanup.
- **Still open (unchanged honesty):** SAED/R1–R5 decisive experiment not run
  (needs authorized lab + verified client + pcap) — no NO-GO declared and no
  mechanism proven; §0.7 physical zero-relay target NOT achieved; U-03,
  U-14/U-15, U-16/U-17 register items, AUD-02..09 and AUD-13..20 open; no RC
  cut, no signing, no live mutation, VPSxxx untouched. Live fleet keeps
  running v1.6.0-beta.2 (pinned installers; next release must carry the
  AUD-10/11/12 fixes before any reinstall campaign).

## 2026-12-16 — V25 checkpoint (pinned-ref differential + relay removal + session evaluator + fail-closed gate)

Executed against the re-verified baseline `main @ 48041ea`. Full record
(Indonesian, per the 2026-12-16 master-prompt mandate):
[report/2026-12-16-v25-execution.md](../../report/2026-12-16-v25-execution.md) ·
evidence: [report/evidence/v25-differential-pinned-ref/](../../report/evidence/v25-differential-pinned-ref/)
(16 files + SHA256SUMS; reference digests re-verified).

- **First-hand differential vs the PINNED reference (2.11.5.2,
  f19e5ed2, digest re-verified):** HEP-18 — the pinned daemon serves EVERY
  Host (missing/mismatched/IP/SNI, cert AND cert-less, allowedDomains set
  and unset): the implemented 307/missing-Host-500 was a 2.11.7
  version-qualified observation (now registered U-17); the Go host
  validation is REMOVED to match the pin (3 parity tests rewritten).
  NGP-12 TCP lane — with attributed bytes the official streams 100 ms
  lines (e=idx*100, i from idx), no dur close, no idle close, any other
  command closes cleanly; quiet sessions stay open; the official's ~64 KiB
  first-read b-swallow / i=0 lag / dead-stream races are registered U-16
  and NOT replicated. startUploadStatsTCP rewritten + 4 new tests
  (the old test accepted a read timeout as "closed" — fixed).
- **F01 CLOSED AT SOURCE:** the V8 distributor engine is deleted from the
  product (distributor.go/−851, distributor_test.go/−507); every legacy
  relay key (STS_DISTRIBUTOR_*, STS_DATAPLANE_MODE=ingress-relay,
  SPEEDTESTSERVER_EDGE_URL) is CONFIG_INVALID before bind on every path
  (incl. the controller-only hatch); ThroughputTotals preserved
  (internal/native/capacity.go).
- **F02 IMPLEMENTED (opt-in):** STS_SERVING_GATE=1 fail-closed serving
  gate — TCP/TLS/HTTP/WS refused at accept before reading client bytes,
  UDP datagrams dropped, until the swarm route agent reports an ACTIVE
  fabric lease (Agent.ServingEligible); no agent ⇒ stays closed. Unit +
  e2e negative/positive proofs. Production templates do NOT mandate it
  yet (F05 fabric decision open).
- **F06 FIXED:** every sess.last access now under sess.mu (5 sites incl.
  the LossSummaries sort — previously unlocked); concurrent race test
  green under -race. **F07 BUG FIXED:** bounded report merge is now
  map-order independent (existing sessions always updated; the 16 cap
  applies to new upload-only entries only); 300-iteration regression.
- **R1–R11 evaluator:** new typed production evaluator
  (internal/sessioneval + cmd/sessioneval: `judge` + `nodebytes`) wired
  into tests/v15/anycast-lab.sh D1/C1/F1 (per-attempt JSON evidence
  `.v15-lab/eval/*.json`; F1 passes the real withdraw offset) and into
  the rewritten tests/v15/r15_regression.sh (calls the binary; no logic
  copy). CI: unit+race now include ./cmd/... (F13).
- No locked document touched; K §§7.6–7.7 + Guest reconciliation
  proposal: [docs/context/RECONCILIATION_PROPOSAL_2026-12-16.md](RECONCILIATION_PROPOSAL_2026-12-16.md).
  No host/DNS/Cloudflare/VPS mutation; no release/signing/deployment.
  Still open P0: F03 (self-VPS0 parity), F04 runtime per-session
  enforcement, F05 fabric decision.
- **CI outcome (run 49849889266 on 0bb590b):** build-test/scale-lab/v9-lab
  GREEN; v15-lab RED on C1 only — the newly-wired production evaluator
  exposed a REAL, previously-hidden controller-outage coherence gap: the
  client's result upload.bytes credits exactly one worker's UL volume
  while 2+ workers served the same session UUID (141-352% vs the 90..115%
  band; DL reconciles at 100%). The gate stays strict per the mandate
  (R11: keep the failure of every successful session that violates); the
  pre-evaluator green C1 runs were false greens. Open P0: pcap-level
  reconciliation of the C1 window (see report/2026-12-16-v25-execution.md
  §6).

## 2026-12-16 — Phase 1 checkpoint (audit R1–R5 evaluator-integrity closure)

Executed against the re-verified baseline `main @ a387ee3` (HEAD identical to
the audit mandate's snapshot; all §1 baseline claims re-confirmed: 798 runs,
HEAD run 49566056054 green on 4 jobs, 18 closed PRs, 14 tags/releases,
`VERSION` 1.6.0-beta.2). The five audit counterexamples R1–R5 were reproduced
on the pristine judge code (false passes confirmed), then fixed on `main`
(disposable operator PAT, main-only): per-direction ≥2-worker distribution
gate for D1/C1/F1 (union gate removed as a pass condition), invalid-client-total
attribution rejection, per-UUID/`intr`/`mixed`/`MISSING` evidence handling in
`node_bytes`, missing-evidence guards at every judge site, and the standalone
`tests/v15/r15_regression.sh` (all counterexample rejections hold, positive
controls pass) wired into CI together with per-file `bash -n`. First CI run
of b94c09a (49789669877): build-test/v9-lab/scale-lab GREEN; v15-lab FAILED —
not as a distribution verdict but because the new mixed-UUID flag counted
the EMPTY uuid of control events (initploss no-session-error, udp_loss
invalid-uuid) as a second session, rejecting sessions that actually met the
per-direction minimum (C1 attempt 1: dl_workers=2 ul_workers=2). The
follow-up commit fixes `mixed` to consider only payload events with a
non-empty uuid, aligns F1's final gate with the ambiguity rule, and adds
case R4c to `r15_regression.sh` so the CI-observed false rejection stays a
permanent regression. Second run (79cbd84, run 49792753012): D1 attempt 1
PASS (2 workers both directions) and C1 attempt 1 PASS (dl=3, ul=2 under the
new gate) — but F1 attempt 1 was flagged multi-UUID (attempt 2 then passed
every gate). Ground truth from the run's own metrics (extracted from the
5.07 GB artifact via HTTP-range reads): the window held one trailing
ul_interrupted from a stale 12:09-session socket beside the live session —
a stale peer can only ever emit interrupted events, so `mixed` now counts
only dl_done/ul_done with a non-empty uuid (case R4d locks this in);
interrupted bytes stay visible in `intr`. Honest consequence remains: a
session that truly concentrates one direction on a single worker still
fails the lab — that is the mandated gate, not a regression. Evidence-integrity re-check (F12): U14
README + mid-digest engine-probe mismatches and the absent network-transcript
stay recorded; V23 manifest matches 8/8. No locked document touched; no host/DNS/Cloudflare/VPS
mutation; no release/signing/deployment. Full record:
[report/2026-12-16-phase1-evaluator-integrity.md](../../report/2026-12-16-phase1-evaluator-integrity.md).
All remaining audit P0 items (F01–F05, F06–F08 acceptance, self-VPS0 parity,
fabric A1/A2) remain OPEN — this checkpoint closes only the evaluator-integrity
class.

## 2026-12-15 — V23 checkpoint (P0 closure + client dossier + fabric architecture)

Executed against the re-fetched baseline `main @ 6305f876a19c` (identical
to the mandate's audit baseline; no newer commits existed) on branch
`v23/zero-relay-closure` → PR → CI 4/4 GREEN → merged. Full record:
[report/2026-12-15-v23-execution.md](../../report/2026-12-15-v23-execution.md) ·
[baseline matrix](../../report/2026-12-15-v23-baseline-matrix.md) ·
[traceability V23](../../report/REQUIREMENT_TRACEABILITY_V23.md).

- **P0 defects closed at source (both regression-proven, race-green):**
  1. `internal/native/mux.go` constructed TCP and UDP listener addresses
     with `fmt.Sprintf("%s:%d"` — every IPv6 literal bind host failed at
     bind. Now `net.JoinHostPort` on both listener sets; new IPv6
     loopback-literal and wildcard dual-stack tests.
  2. `internal/swarm/lossmeta.go` performed the controller
     loss/upload-aggregate query SYNCHRONOUSLY on cache-miss inside the
     PLOSS / UPLOAD_STATS / UDP-loss handler paths (up to 5–10 s stalls
     under controller outage). Now: cache-served (fresh 1 s, stale-serve
     ≤30 s), single-flight per-UUID async refresh, process-wide in-flight
     bound (8), 15 s failure backoff, bounded 4096 cache — the measurement
     hot paths never touch remote I/O. Five new tests (slow-controller,
     single-flight, stale-serve, failure-backoff, upload merge).
  - Verified already-closed (no change needed): strict fail-closed
    config, ToS `tos-2026-12-10` end-to-end, the sealed signed audited
    root authority (live on all three nodes), the 4:1 route-weight clamp.
- **Official-client dossier (V23 §4):**
  [docs/research/official-client-zero-relay-reverse-engineering.md](../research/official-client-zero-relay-reverse-engineering.md)
  — the parent diversion lab, V16–V18 wire observations, the V21
  differential battery, the V22 live session streams AND a new independent
  external-vantage capture (unmodified CLI 1.2.0.84, EXIT=0 against
  registered server 75239: 42 TCP flows, peak 34 concurrent ESTAB, all to
  the one pinned endpoint, result persisted; evidence under
  `report/evidence/v23-official-client-capture/`).
- **Fabric architecture (V23 §5):**
  [docs/architecture/zero-relay-physical-fabric.md](../architecture/zero-relay-physical-fabric.md)
  — Class A1 (own /24+ASN+BGP) and the NEW A2 (provider pass-through L4:
  AWS NLB / GCP regional passthrough NLB, citations included) decision
  matrix, failure model and the operator decision package. The live
  BLOCKED verdict on the current NAT-fronted hosts is unchanged and
  restated honestly.
- **Honest limits of this session:** no VPS was mutated (VPS-1's registered
  service only observed by one genuine official test); no §9 artifact
  downloads (operator-authorized token session required); no release cut
  (channel stays v1.6.0-beta.2); §0.7 physical acceptance, U-14/U-15,
  U-03/U-01/U-05, deviation ratifications, the offline signer ceremony and
  the VPSxxx deployment all remain open exactly as recorded in V22.

---

# V22 checkpoint (historical, superseded by V23 above as the current state)

## 2026-12-15 — V22 checkpoint (fleet reconciliation verified + V21 official-client acceptance)

Two standing V21 close-out items are **EXECUTED and CLOSED**
([report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md](../../report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md)):

- **Fleet reconciliation to `v1.6.0-beta.2` — EXECUTED and verified** on
  all three live nodes (operator-upgraded binaries installed 2026-12-14
  21:34–21:36 UTC, services restarted 2026-12-14 21:36 UTC / 2026-12-15
  04:17–04:26 UTC): byte-identical published release binaries (sha256
  `2e0ddb46…` == the release asset digest) on VPS-0
  (`n-878cd6ff…`, controller+node, TLS locator), VPS-1
  (`n-41c463c2…`, official F-Node, registered Ookla ID 75239 intact,
  5060+8080 registered-host policy) and VPS-2 (`n-d9da0edc…`);
  controller registry all-healthy at revision 386, `locator_rev 5`
  acked by both non-controller nodes, signed discovery live
  (`node_count: 3`), zero error-priority journal entries since the
  upgrade. The V19-C9 leftover duplicate on VPS-2 (old beta.1 binary,
  not running) is unchanged, recorded for operator cleanup.
- **Official-client acceptance for the V21 build — U-13 CLOSED
  PASS_REAL**: two consecutive sessions of the unmodified, SHA-pinned
  official Ookla CLI `1.2.0.84` from an external vantage against
  registered server **75239** with real DNS
  (`speedtest.lumajangnetworks.my.id:8080`), both **EXIT=0**
  (≈410.2/403.1 Mbps DL, 81.8/123.9 Mbps UL, packetLoss 4.19%/0.37%),
  with full client↔server session-UUID coherence in VPS-1 metrics,
  live V21 remediation behavior (INITPLOSS session gate, UPLOAD_STATS
  TCP-idle semantics) and the §0.6 INTERMEDIATE distribution serving
  both sessions across VPS-1 (ingress+local) and VPS-0 (backend,
  with honest failover on 3 backend dial timeouts). Genuine tests
  against the intended registered endpoint use the official results
  normally (CONTRACT §0.1); result IDs recorded in the report.
- **DNS configuration verified** via the Cloudflare API: the three
  fleet records (`speedtest.lumajangnetworks.my.id` → 45.126.249.250,
  `controller.lumajangnetworks.my.id` → 125.164.211.195,
  `kudus.an-group.my.id` → 157.20.207.213) are present and DNS-only.
  One corrective cleanup: the invalid IPv4-mapped AAAA
  (`::ffff:157.20.207.213`) on `kudus.an-group.my.id` was deleted
  (RFC 4291 violation; A record unchanged).
- **V21 release ceremony — DONE**: `v1.6.0-beta.2` published (release
  id 482327163) from green `main` `41b5ad9`, and the live fleet
  binaries match the published asset digests byte-for-byte.

**Still open (honest, unchanged posture):** U-14 (official web-client
acceptance) and U-15 (Host Tester, operator involvement per §0.1);
U-03 (expired-cert lab); U-01/U-05 (REA/encrypted engine, vendor);
operator ratification of the remaining registered deviations; the
§0.7 zero-relay fabric decision (network assets); the offline
release-signer rotation ceremony before PRODUCTION_FINAL; and the
manual VPSxxx Production Beta deployment (BETA_DEPLOYED per §0.4
starts there — runbook current, installer channel `v1.6.0-beta.2`).

---

# V21 checkpoint (historical, superseded by V22 above as the current state)

## 2026-12-15 — V21 differential campaign checkpoint (the U-12 P0)

The V20 P0 blocker — the differential campaign against the reference
binary — is **EXECUTED and CLOSED**. The pinned reference artifact
(2.11.5.2, `f19e5ed2…`) was verified on the operator's VPS-2 and run as an
isolated lab instance; the live official 2.11.7 production daemon was
probed read-only. The campaign ran 96 wire-battery probes + 59 refinement
probes against BOTH daemons with identical harnesses, found **21 real
behavioral divergences** (D-1..D-21 in
[report/2026-12-15-v21-differential.md](../../report/2026-12-15-v21-differential.md)),
and remediated all remediable ones in this tree:

- INITPLOSS session gate; cert-gated Host validation (cert-less serves
  every Host — the pre-V21 `allowedDomains` fallback was a divergence);
  307 Keep-Alive + continue-serving (D-10 closed); WS reply framing
  (CAPABILITIES/SERVERID/UPTIME strip the newline); WS frame `
`-glue
  semantics; WS DOWNLOAD single binary frame; UPLOAD_STATS official
  semantics (WS first-line-at-first-tick with ABSOLUTE `b`, close 1000 at
  dur; TCP ack-only + quiescence close — the pre-V21 TCP data lines were
  an unfounded extrapolation); **per-header-value 8192** enforcement with
  the minimal 400 (U-02: the `maxHeadersSize` key is INERT upstream);
  cert-gated HSTS/CSP with a DYNAMIC max-age (seconds to cert expiry) and
  the official double-space CSP byte-shape; structural JWT gate
  (garbage.token.value → minimal 500); HEAD-404 keep-alive; HTTP/1.0
  status-line echo; chunked-upload hold (HEP-30); **no ALPN** (official
  parity; the old config aborted h2-only clients); and the
  **official-parity fallback certificate** (X509v1, serial 1,
  sha1WithRSA, C=US/O=OoklaServer/CN=localhost, RSA-2048, 2-year
  validity, no SAN — hand-assembled DER, Go's x509 cannot emit v1).

Post-remediation closed loop: **MATCH 85/96**, every remaining diff
accounted for (comparator artifacts + the registered NGP-14/NGP-31
deviations). HEP-33's registered deviation is DISSOLVED (the official
counts raw urlencoded bytes — Go was already correct; the legacy Σ(k+v+3)
formula was a misread). Local gate matrix ALL GREEN (gofmt/vet/unit/
e2e/race/crossbuild/parity/installer lab). Official-client acceptance for
the V21 build remains NOT_RUN (the live fleet still runs v1.6.0-beta.1);
U-02/U-04/U-06 resolved; U-03 and the encrypted engine remain open; the
zero-relay fabric remains BLOCKED (operator assets).

## 2026-12-14 — V20 final checkpoint (full OoklaServer binary behavioral replacement)

The V20 mandate is EXECUTED on `main` directly (operator session directive;
no other branch): REA re-verification BLOCKED in the agent environment
(documented, no claims); all six V19 findings independently verified at
`2a5cf91` and remediated (atomic `.env` rendering, TLS SAN gate +
service-user read gate + ownership strategy, fail-closed properties
duplicates, independent TCP/UDP listener lists, tag-consistent launcher
pins); the production-verified web-client lane implemented (CORS, CSP,
`/hello`, `/getip`, `/ping`, `/capabilities`, `/download?size=`,
`/upload-stats`, `UPLOAD_STATS` JSON stream, raw WS upload frames, WS
DOWNLOAD framing + 43-B HELLO frame, keep-alive fixes). Local gate matrix
green (gofmt/vet/unit/e2e/race/crossbuild/parity/installer lab ALL PASS);
CI **4/4 GREEN on the final implementation SHA `ef4c120`** (one honest
post-push iteration: the v15-lab UL attribution initially failed at 430.9%
because the official CLI measures uploads remotely via UPLOAD_STATS —
fixed with cross-worker upload-byte metadata over the existing
session-metadata channel; the known-flaky L2 impaired-session check was
re-run per its documented exit-2 abort class).
**Verified binary-behavior coverage: 81.8% of applicable rows**
([compatibility matrix](../../docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md));
official-client acceptance for the V20 SHA is NOT_RUN (operator environment
+ rate-limit window); REA/differential campaigns blocked on the artifact;
fabric unchanged BLOCKED. No release cut, no tag, no version bump, no live
changes. Evidence: [V20 execution](../../report/2026-12-14-v20-execution.md) ·
[initial audit](../../report/2026-12-14-v20-initial-audit.md) ·
[REA investigation](../../report/2026-12-14-v20-rea-investigation.md) ·
[compatibility audit](../../report/2026-12-14-v20-compatibility-audit.md) ·
[traceability V20](../../report/REQUIREMENT_TRACEABILITY_V20.md) ·
[operator addendum](OPERATOR_REQUIREMENT_ADDENDUM_2026-12-14.md).

## 2026-12-13 — V19 final checkpoint (SUPERSEDED by V20 as current mandate; kept as history) (production-fabric-resolution, canonical-configuration & compliance-closure execution)

The V19 mandate is EXECUTED (Phases 0–2 + fleet/fabric audits + docs; no live
service mutations — the V19 scope required none; VPS-1 untouched). Evidence:
[execution report](../../report/2026-12-13-v19-execution.md) ·
[initial audit](../../report/2026-12-13-v19-initial-audit.md) ·
[configuration audit](../../report/2026-12-13-v19-configuration-audit.md) ·
[port-policy decision](../../report/2026-12-13-v19-port-policy-decision.md) ·
[fabric feasibility](../../report/2026-12-13-v19-production-fabric-feasibility.md) ·
[traceability V19](../../report/REQUIREMENT_TRACEABILITY_V19.md).

- **Baseline repaired:** the mandate baseline `0a968596` was **CI-RED**
  (build-test M3 + v15-lab L2) — root-caused (migration `dirname ""` + the
  newly committed root reference file + `set -u` unbound vars; official-CLI
  abort flakiness) and FIXED in-session; the full local gate matrix is green
  (176 installer-lab PASS, 16/16 config-parity, unit/e2e/race/cross-build,
  guest 16/16, v9/v15 selftests) before the push.
- **Canonical configuration architecture (P0 core):** the installer RENDERS
  `templates/env.controller` / `templates/env.node` (same-invocation value
  collection; structural verification against the template); the root
  `OoklaServer.properties` is the byte-stable OFFICIAL REFERENCE BASELINE
  (sha256-pinned in CI); the deployment template stays the only active
  profile with documented, CI-guarded deviations; legacy-key repair is
  atomic + per-key backed up; TLS pairs are installer-validated
  (placeholders/match/expiry; https-locator gating);
  `openSSL.server.minimumTLSProtocol` and the official
  `OoklaServer.http.maxHeadersSize` key are now honored. Operative
  reference: [docs/operations/configuration-reference.md](../operations/configuration-reference.md).
- **Migration hardened (Part 8):** verified disable (fail-closed), honest
  inventory proof columns, durable orphan records, TCP+UDP 8080 checks on
  BOTH migration paths, fail-closed inventory writes — with negative tests
  M7 (disable failure), M8 (inventory write failure), M9 (UDP occupancy).
- **Port policy resolved with official evidence** (Ookla acceptance policy:
  5060+8080 TCP+UDP REQUIRED for registered hosts; 8080-only stays the
  Swarm/new-node default; no CONTRACT change needed; no VPS-1 mutation).
- **Fleet (read-only audit):** all three nodes healthy on v1.6.0-beta.1,
  one NetworkID net-cab5e1b2; recorded findings: VPS-2 on-disk properties
  (5060,8080 + LE pair) pending a restart to apply (V19-C8), leftover
  duplicate `/opt/speedtestserver` installs on VPS-1/VPS-2 (V19-C9),
  stale `STS_MANIFEST_URL` pins (V19-C10), mixed workloads unchanged
  (operator decisions F04/F05/F07).
- **Fabric:** BLOCKED — live-proven (no operator ASN/prefix/BGP); decision
  package refreshed with 2026-12-13 provider evidence (Vultr BGP free with
  /24 BYOIP; NetActuate shared-anycast caveat). No purchases. Gate stays
  BLOCKED — no partial claims.
- **Official acceptance:** NOT_RUN — blocked by the fabric + the Ookla
  rate-limit window (V18-F08 carried).
- **Release:** unchanged (`v1.6.0-beta.1`, signer keypair #6). V19 pushes
  source+docs to main only; cutting the next signed release from a green
  V19 SHA is an operator ceremony (offline custody requirement unchanged).
- **Pushed & verified:** commits `4dfdbe6` (code/tests/installer) →
  `838bc20` (V19 docs) → `ea2113b` (CI YAML quoting fix — the first push
  failed workflow validation) → `4610c9c` (lab-check fixes: transit-vs-
  concentration) — **CI GREEN 4/4 on the final SHA** (build-test, scale-lab,
  v9-lab, v15-lab, via the check-runs API).
- **Verdict:** DEVELOPMENT_READY (NOT BETA_READY — the §0.7 zero-relay
  physical proof remains open).

---

# V18 checkpoint (historical, superseded by V19 above)

# Current state — V18 EXECUTION COMPLETE: release v1.6.0-beta.1 published and running on ALL THREE live nodes; zero-relay fabric BLOCKED (operator decision); official-CLI acceptance pending rate-limit window

## 2026-12-13 — V18 final checkpoint (production-beta-closure execution)

The V18 mandate (operator in-session) is EXECUTED. Full evidence + per-gate
verdicts: [report/2026-12-13-v18-execution.md](../../report/2026-12-13-v18-execution.md);
Phase A audit: [report/2026-12-13-v18-initial-audit.md](../../report/2026-12-13-v18-initial-audit.md);
fabric decision package: [report/2026-12-13-v18-production-fabric.md](../../report/2026-12-13-v18-production-fabric.md).

- **Release:** `v1.6.0-beta.1` PUBLISHED (release id 480364440) from CI-green
  main `151f540` (4/4 jobs). Kit built+signed on the operator's VPS-0 with
  the ROTATED signer keypair #6 (the #5 private half was proven unrecoverable —
  V18 F15; full custody history in CONTRACT §9's dated note; the true
  offline ceremony remains required before PRODUCTION_FINAL). Clean-install
  gate against the PUBLISHED URLs: 14/14 PASS (launcher pin, signed-manifest
  binary, ToS at tag, migration stage, verified trust bootstrap, executor,
  STATUS=ENROLLED one invocation, installed binary == published binary).
- **Live fleet (all three nodes on v1.6.0-beta.1, all healthy+reachable):**
  VPS-0 controller+node `n-878cd6ff…` (upgraded in place; self-member now
  probed — F02 fix proven live); VPS-1 official F-Node `n-41c463c2…`
  (upgraded in place, official Ookla identity 75239 intact, inherited
  official properties preserved — the 5060 decision stays with the
  operator, F06; nPerf pre-existing workload allowed via the documented
  operator flag, nothing killed); VPS-2 `n-d9da0edc…` RECONCILED onto the
  official P0 installer layout with its identity preserved byte-identically
  (the undocumented manual deployment found by the V18 audit — F03 — was
  backed up, stopped, migrated and re-enrolled; the legacy failed
  `ooklaserver.service` was cleaned by the new V18 Part 7 migration
  machinery — its first production use; inventory
  `ookla-mig-20261213T121710Z`).
- **Implemented in V18:** generic legacy official OoklaServer migration
  (installer STEP 3.5; lab M1–M6); one-invocation input collection (TTY
  prompts with working defaults, non-TTY fail-closed; Part 8/12);
  reachability probe fixes F01/F02 (endpoint-bound probe guard + self-probe;
  regression tests; proven live: AN-GROUP and controller+node both
  reach=True); rotation-safe rerun upgrades (F16: install-time trust-record
  proof + version-aware SIGNED upgrade path + no silent downgrade + keep
  idempotency; lab M6; proven live on both VPS-0 and VPS-1 upgrades);
  8080-only port policy enforced in installers/runbook; launcher headers
  tell the truth (one invocation); root-aware durability-failure test
  skips; release-signer fingerprint correction (F14) + rotation (F15).
- **Fabric (UNCHANGED, live-proven BLOCKED):** all three hosts cannot
  announce a shared VIP (VPS-0 Telkom NAT, VPS-1 provider-owned /29, VPS-2
  LXC NAT). Same-session zero-relay on a public endpoint requires the
  operator's network ASSET decision (BYOIP+BGP ~US$130–300/mo recommended
  formation, provider anycast, or stay honestly INTERMEDIATE). The V8
  ingress-relay stays the LIVE production data plane (VPS-1 ingress,
  backend VPS-0), honestly labeled INTERMEDIATE.
- **Pending operator items (none silently waived):** fabric decision;
  one official-CLI session against registered server 75239 once the
  Ookla rate-limit window frees the fleet's IPs (the CLI is verified
  working from a fresh vantage; last fleet EXIT=0 evidence 2026-12-11/12);
  the 5060 decision for VPS-1's official properties; relocation decision
  for pre-existing mixed workloads; UAEG 3902 exposure decision; offline
  signer ceremony before PRODUCTION_FINAL; the manual VPSxxx deployment
  (BETA_DEPLOYED per CONTRACT §0.4 starts there, runbook verified).

## 2026-12-13 — V17 integration checkpoint (two parallel sessions unified)

TWO parallel V17 executions answered the same V16 forensic audit:
(1) `v17/evidence-integrity-corrections` (merged to main via PR #16, CI
green twice) and (2) `v17/multi-network-zero-relay` (the operator's V17
mandate per SSC-DEC-2026-12-13-ADDENDUM below). This branch
(`v17/multi-network-integration`) unifies them: the multi-network
implementation is the base (cross-worker loss metadata, transactional
route lifecycle, deterministic ECMP, VPS-0 root-lab harness) and the
evidence-integrity session's non-overlapping contributions (its execution
report, executor regression test) are layered in. The full merged tree
passes go build/vet/gofmt + the complete test suite locally.

## 2026-12-13 — V17 session checkpoint (multi-network zero-relay fabric; V16 remediation; three-node development cluster)

The V17 operator mandate (supplied in-session; decisions recorded in
[OPERATOR_DECISION_ADDENDUM_2026-12-13.md](OPERATOR_DECISION_ADDENDUM_2026-12-13.md))
supersedes V15/V16 as the current execution mandate. Work happens on branch
`v17/multi-network-zero-relay` from `main @ 2515926` (the V16 audit HEAD).

- **Why:** the V16 forensic audit (24 findings) proved the V15 evidence
  surface had integrity defects (vacuous loss PASS on `packetloss` field
  misreading, heuristic PLOSS correlation, loose no-transit bounds, manual
  route programming in the acceptance path, no established-flow testing)
  and that the production fabric remains a provider capability gap.
- **Implemented in V17 (source):** exact-session loss correlation (INITPLOSS/
  PLOSS bind the connection's own `HI <uuid>`), cross-worker loss-metadata
  aggregation over the signed heartbeat (controller index + node-key-signed
  `/swarm/v1/loss` merge for PLOSS), UUID+port+actual-byte attribution on
  every measurement event, actual-byte DOWNLOAD/UPLOAD accounting with
  interrupted-transfer events, transactional route lifecycle (verified-lease
  object as restart truth, kernel compensation on persist failure,
  fail-visible withdrawal retry, del-while-disabled executor cleanup,
  controller-side full rollback, leave-driven route cleanup), direction-
  independent conservative capacity weights with signed per-direction
  evidence, honest capacity telemetry floor.
- **Fabric (LAB) flow stability:** the fabric agent's ECMP reprogramming is
  now deterministic and idempotent — a shuffled nexthop order previously
  rehashed every established TCP flow mid-session (reproduced as an RST
  storm under the V17 L2 impaired-distributed test; fixed).
- **Harness:** v15-lab reads `packetLoss`; missing loss = FAIL; L1 is
  per-flow-affinity + RECV-from-flow-worker + exact-correlation evidence;
  D1/A0 run on the AUTOMATIC fabric route only (no manual `ip route`);
  no-transit is per-direction; new L2 (netem 8% deliberate loss vs impaired
  single-node baseline), M1 (mid-session worker SIGKILL) and M2 (mid-session
  controller kill) tests; the CLI alias prefers the operator's own 75239
  registration with honest recorded fallback.
- **Live fleet (unchanged during V17 development until deployment phase):**
  V14 `v1.5.0-beta.1` — VPS-0 controller+node, VPS-1 official F-Node
  (Server ID 75239, V8 relay INTERMEDIATE). VPS-2 (kudus.an-group.my.id)
  runs a pre-existing OoklaServer + mixed workloads and is NOT yet a Swarm
  member; V17 authorizes its enrollment as the third development F-Node.
- **Fabric decision (still operator/commercial):** VPS-0 and VPS-2 are
  provider-NAT-fronted (V14 Test D); the zero-relay multi-worker payload
  objective on the public endpoint requires a provider fabric (BYOIP+BGP
  or provider anycast) — the V16 Part 7 decision package remains current.


## 2026-12-12 — V15 session checkpoint (zero-relay data plane)

The V15 operator mandate ([MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md](MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md)) supersedes V14 as the current execution mandate. Session work on branch `v15/zero-relay-data-plane` (from `main` @ `ada3533`) is **MERGED to `main` at `08a3ebbe` (PR #15)** and the branch is deleted — **only `main` remains** (mandate §51). CI on the exact head `4965acda` is GREEN twice (push run 48957178816 + PR run 48959592014: build-test incl. race + installer lab + guest suite, scale-lab, v9-lab, v15-lab all success); the v15-lab job ran the FULL official-client acceptance protocol — ALL CHECKS PASS (one-session multi-worker distribution both directions, attribution DL 100.5% / UL 100.1%, NO-TRANSIT NIC bound, loss-channel coherent, controller-outage survival + auto-renewal, worker-outage withdrawal + recovery re-announce, single-path rollback). Full detail: [report/2026-12-12-v15-zero-relay-data-plane.md](../../report/2026-12-12-v15-zero-relay-data-plane.md) §F.4.

- **Implemented (control plane only; no payload path added):** `internal/routeplan` controller-signed route leases; the heartbeat-driven capacity-weighted scheduler (`internal/control/routescheduler.go`, durable `routes.json`/`ops.json`, F28 supersede, TTL refresh at half-life); the fail-closed node state machine (`internal/swarm/routeagent.go`: durable `route_lease.json`, restart re-verify/re-apply/**re-announce**, expiry watch, replay guard); the root-executor `routelink` op (+ LAB-only direct applier); daemon wiring fail-closed (`STS_ROUTE_ENABLED` OFF by default; §29.2 `STS_DATAPLANE_MODE` zero-relay/intermediate separation); per-node `udp_loss` attribution events (§12.1/§41).
- **LAB:** `tests/v15/anycast-lab.sh` + `tests/v15/fabric-agent.go` (provider-side fabric emulation: signature-verified announcements, health probing, per-flow ECMP; LAB-only, no payload) and the `v15-lab` CI job (real-root runners run the FULL official-client protocol S1/A0/D1/L1/C1/F1/RB).
- **Evidence (2026-12-12 sandbox, LAB-labeled):** SELFTEST ALL PASS (official CLI 1.2.0.84 EXIT=0, persisted=false, real payload); FULL-lab machinery S1/C1/F1/RB ALL PASS (3 workers enrolled+leased+announced, ECMP 3 weighted nexthops; controller-outage renewal; fabric withdrawal + recovered-worker re-announce; single-path rollback). Session-based checks SKIPPED honestly (sandbox cannot forward/NAT — host netns not owned); the CI job runs them on the pushed head. Full detail: [report/2026-12-12-v15-zero-relay-data-plane.md](../../report/2026-12-12-v15-zero-relay-data-plane.md).
- **In-session defects found BY the lab and fixed at source:** scheduler op-id reuse (auto directives after the first reused OpID 1 → node replay guard refused renewals; regression `TestRouteSchedulerOpIdsMonotonic`), missing restart re-announce (F1; regression in `TestRouteLeaseLoadValidReapplies`), announcer URL path, user-ns lab robustness.
- **Verdict per the mandate §64 scale:** **IMPLEMENTED** (machinery + full official-client lab protocol PASS_LAB on CI — recorded in the report §F.4; physical VPS pilot NOT_RUN — operator-gated per §59/§60: current providers are NAT-fronted, the fabric arrangement is the decisive operator decision). No PASS_LAB→PASS_REAL conversion; the V8 ingress stays INTERMEDIATE.
- **Live fleet:** unchanged — VPS-0/VPS-1 run `v1.5.0-beta.1` P0 (V14) with the INTERMEDIATE distribution ingress; VPS-2 not deployed; official Ookla ID 75239 intact.

---

# Previous checkpoint — V14 COMPLETE (2026-12-12): signed release published; VPS-0 + VPS-1 deployed P0; official-client payload distribution LIVE at the official endpoint (§0.6 INTERMEDIATE); §0.7 final NO-GO on current NAT infrastructure

## 2026-12-12 — V14 final checkpoint

The V14 mandate is EXECUTED end to end. Full evidence: [report/2026-12-12-v14-final-implementation-deployment.md](../../report/2026-12-12-v14-final-implementation-deployment.md); traceability updated with the V14 section.

- **Repository:** only `main` remains (16 stale branches deleted after the audit; unique work ported at `db269f7`). Final session commits: `db269f7` (mandate + ports + reconciliation) → `cbb3dcb` (battery-e2e readiness fix) → `1fcaeec` (launcher re-pin; RELEASE SHA) → `9ad3d1b` (four live-rollout defect fixes) → docs. CI green on each.
- **Release:** `v1.5.0-beta.1` SIGNED (on VPS-0) and PUBLISHED (release id 478801281); all URLs fetched back and digest-verified. Installed and running on BOTH live hosts.
- **VPS-0:** v1.5.0-beta.1, controller+node (n-878cd6ff…), consent tos-2026-12-10 (SSC-DEC-2026-12-10), executor live, **TLS locator** `https://controller.lumajangnetworks.my.id:8080` (LE cert to 2027-03-11, locator_rev 5, fallback http), guest worker registered + serving the rev-5 record. Distribution keys removed (role swap: VPS-1 is the ingress).
- **VPS-1:** v1.5.0-beta.1 node, ENROLLED as `n-41c463c2d06460e7cff251881742b4fa` (key-material continuity from the verified legacy seed; canonical form is mandatory for enrollment), official Ookla ID 75239 intact, TLS/NetGauge/HTTP/UDP surfaces verified, **distribution ingress LIVE** (backend vps0@125.164.211.195:8080, probe-healthy ~80-86 Mbps).
- **Acceptance (official CLI 1.2.0.84, non-publishing, server 75239 real DNS):** baseline 425-466 Mbps DL / 120-160 Mbps UL / 0.38-0.76% loss; distributed runs 404-439 Mbps DL with per-run NIC-verified splits of 40.0-44.0% DL and 52.6-75.6% UL served by VPS-0 (every run exceeds the ≥20%/node/direction threshold); VPS-0 outage test passed (VPS-1 continues; auto-rejoin verified). Verdict per the mandate's own scale: **FAIL for the no-relay final objective — proven impossible on the current NAT-fronted fleet (both hosts behind provider NAT, no BGP/anycast/L2/DSR possible; live evidence in the V14 report §5 Test D); everything else PASS.** The §0.6 INTERMEDIATE is deployed live with honest labeling; the ECMP lab (V9-A1..A7 PASS_LAB) is the validated mechanism for the operator's routing-layer decision.
- **VPS-2:** not deployed (operator-only; the frozen install command now resolves to the published release).

## 2026-12-12 — V14 session start

The V14 operator mandate ([MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md](MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md)) supersedes V13 and authorizes the full production rollout. Session-start checkpoint:

- **Repository:** `main` @ `e8a6c32` green (CI run 48819245197).
- **Branch reconciliation done** (this commit): all 16 non-main remote branches audited and dispositioned in [report/2026-12-12-v14-branch-reconciliation.md](../../report/2026-12-12-v14-branch-reconciliation.md); only `main` remains active.
- **Release:** `v1.5.0-beta.1` pending cut+sign on VPS-0.
- **P0 rollout:** deployment on VPS-0/VPS-1 authorized and in progress.
- **VPS-2:** not deployed (operator-only).

---

Updated: 2026-12-11 WIB. This checkpoint records the V13 Phase-1 documentation-first audit of repository `main` at `22a5ae9c445009383e4c435a78976eabf17b2f87` (identical to the V13 prompt baseline) and the first Phase-2 corrections pushed with it. Full detail: [report/2026-12-11-v13-phase1-documentation-audit.md](../../report/2026-12-11-v13-phase1-documentation-audit.md).

- **Mandate:** the operator's V13 master prompt is recorded in-repo (`docs/context/MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md`) and supersedes V12 as the current execution mandate.
- **Source truth at 22a5ae9:** the P0 migration is IMPLEMENTED (ToS `tos-2026-12-10`, one-invocation installer with transactional rollback, signed/encrypted full-root admin channel with the root-owned executor, mandatory controller+node `NodeActive=1`). The 2026-12-10 "source is not P0-compliant" verdicts are historical (they were true at `172d9a7`).
- **CI truth:** build-test was RED on 22a5ae9 (Race step: `TestRevokeOnLeaveMarksIssuedTasks` — control-fixture TempDir shutdown race, run 48798520748). The V13 Phase-2 push fixed it (executor shutdowns joined in the control/admin fixtures; journal write failures no longer silent). CI on the pushed head `08890a4` is **GREEN** (run 48817641750: build-test incl. Race + installer lab, scale-lab and v9-lab all success).
- **Release truth:** `v1.5.0-beta.1` is pinned everywhere (VERSION, daemonVersion, launchers, installer default) but the tag/signed release is NOT published — the release signer exists only on the operator's VPS-0, so cutting it is operator-gated. Until then the launcher is non-functional (would 404) and `v1.4.0-beta.3` remains the last published release (NOT P0-compliant).
- **Live truth:** no P0 deployment has occurred; VPS-0/VPS-1 still run the pre-P0 deployment. Phase 5 read-only verification is COMPLETE (report/2026-12-11-v13-phase5-vps0-vps1-verification.md): both hosts match the documented pre-P0 baseline; the VPS-0 locator is still plain HTTP (the §5.3 live-transport gap); VPS-1's registered ID 75239 is healthy and an unmodified official-CLI run returned EXIT=0 (438.7/97.9 Mbps, loss 0.38%, persisted=false). Phase 6 VPS2 readiness is recorded (report/2026-12-11-v13-phase6-vps2-readiness.md) with the frozen install command. Any mutation requires explicit operator authorization.
- **V9 truth:** V9-A1..A7 PASS_LAB (CI run 47855170573); V9-A8 NOT_RUN (operator-gated real-transport pilot); V8 remains PASS_REAL INTERMEDIATE (ingress-relay bound).
- **Official-client evidence policy (operator decision 2026-12-11):** acceptance runs use the project's OWN registered Ookla server ID 75239 with real DNS; no third-party hosts overrides.

---

# Previous checkpoint (2026-12-10): P0 policy approved; documentation reconciliation complete on PR branch

Updated: 2026-12-10 WIB. This checkpoint records a read-only audit of repository `main` at `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2` and the operator-approved P0 policy. The end-to-end documentation reconciliation is complete on branch `docs/p0-approved-host-authority-2026-12-10`, PR #14; final-head CI/merge status must be rechecked. This is not a source-code or live-host deployment claim.

Read [START_HERE.md](START_HERE.md), the locked [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md), [Operator Decision Baseline](OPERATOR_DECISION_BASELINE_2026-12-10.md), [CONTRACT](../../CONTRACT.md), [ToS](../../TERMS_OF_SERVICE.md), [V12 master prompt](MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md) and [P0 reconciliation report](../../report/2026-12-10-p0-policy-reconciliation.md) and [P0 source-gap inventory](../../report/2026-12-10-p0-source-gap-inventory.md) and [final documentation reconciliation report](../../report/2026-12-10-p0-final-documentation-reconciliation.md).

## Current verdict

- **Policy:** OPERATOR-APPROVED P0 baseline, effective 2026-12-10.
- **Documentation:** end-to-end policy reconciliation and V12 implementation handoff are prepared on the dedicated branch; PR #14 is open. The pre-V12 head `84230bfc050e948345d4faa1f9174902e6145681` passed `build-test`, `scale-lab` and `v9-lab`. V12 and its entrypoint updates advanced the branch to `d9f6057d47f1b2b96d3ce7bde42fcb9df23f8619`; at the last check its `build-test`, `scale-lab` and `v9-lab` runs were queued/in progress. Recheck the exact final head. PR #14 has not been merged.
- **Source implementation:** NOT YET P0-COMPLIANT. The audited source still uses `tos-2026-11-29`, typed-only `POST /swarm/v1/admin/ops`, optional `--admin-authorized`, a config-first/two-invocation installer and legacy optional `NodeActive` controller-only behavior.
- **Deployment:** no VPS-0/VPS-1/VPS-2/UAEG mutation was performed in this documentation task. The old `v1.4.0-beta.3` release is not a P0-compliant deployment artifact.
- **Data plane:** preserve the independent V9 target: same unmodified official-client session, multiple physical nodes directly serving real DL and UL payload, no single-node transit bottleneck. V8 remains INTERMEDIATE; V9 physical acceptance remains a separate gate.

## Binding P0 decisions

1. Exactly one NetworkID and one fleet exist. Every project VPS is a native member; there is no standalone, optional-enrollment, installed non-member or independent-NetworkID mode.
2. VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted all terms of `tos-2026-12-10` by the operator's 2026-12-10 decision; persist that acceptance against existing NodeIDs without another prompt. VPS-2 and future installs show the complete ToS and obtain explicit acceptance in the same invocation before project changes. Decline/cancel means no project installation remains.
3. Successful install automatically creates/restores identity, verifies Controller trust, installs the project and enrolls. If trust or enrollment cannot complete, fail closed and roll back; do not leave a successful pending-unenrolled host.
4. Every member host is dedicated to OoklaServer/SpeedtestServerSwarm; unrelated application, tenant, customer and benchmark workloads are prohibited. Necessary OS and management/security/monitoring/backup/recovery infrastructure are allowed.
5. VPS-0 is always Controller+Node, counted once. VPS-1, VPS-2 and every future project installation are native members.
6. Owner retains legal ownership but delegates full root-level remote OS administration to the Master Controller over every project VPS, including VPS-0 itself; the project has no installed non-member host state.
7. Controller administration includes OS/package update/upgrade, dependency management, project/OoklaServer install/update/configuration, systemd, firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts. These are examples, not a closed allowlist.
8. No separate `--admin-authorized` flag or per-command owner prompt. No shared root password or unauthenticated public shell.
9. Privileged execution requires authenticated/encrypted transport, Controller-signed target-bound tasks, NetworkID/NodeID binding, expiry, replay protection, durable audit, protected output and a root-owned executor separated from the least-privilege daemon.
10. Peers and Guest Workers cannot issue or execute host-admin tasks. Guest remains discovery-only.
11. VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision; persist acceptance against their existing NodeIDs without another prompt. VPS-2 and future installs explicitly accept during the same invocation. The old consent record alone is not the source of approval.
12. F32/T21's earlier withdrawal is historical and superseded by the explicit operator-approved decision dated 2026-12-10.

## P0 implementation work still required

| Workstream | Audited source state | Required closure |
|---|---|---|
| ToS/version | Source still uses `tos-2026-11-29` | Set `ToSVersion=tos-2026-12-10`; persist operator-approved consent for existing VPS-0/VPS-1 without prompting; future installs require same-invocation accept/decline tests |
| Installer | Config-first, two invocations, separate flags | One-invocation ToS + host preflight + config generation + signed install + auto-enrollment + rollback |
| Membership | Agent enrolls with durable consent, but installer permits pending states | No production success without membership; no opt-out or controller-only production |
| VPS-0 role | Legacy `NodeActive` can make Controller controller-only | Force controller+node and one member record |
| Admin authority | Typed `drain|resume|restart|repair|diagnostic` only | Secure full root task channel and root-owned local executor |
| Admin transport | Controller uses existing API/bearer/signatures; encrypted authenticated task channel is not proven | TLS/mTLS or equivalent authenticated encrypted channel before enabling root execution |
| Audit/revocation | Typed op audit exists | Full task lifecycle audit, redaction, replay/expiry, local leave and remote revocation |
| Updates | Signed updater exists, opt-in manifest trigger | Controller-managed mandatory OS/project update capability, staged health checks and rollback |
| Docs/traceability | Old withdrawal statements and ToS references exist | Keep canonical docs aligned and mark old prompts historical |
| Acceptance/CI | Prior CI evidence exists | New positive/negative P0 tests; exact-SHA green CI; physical-host acceptance separately gated |

## Repository and live-infrastructure baseline

- Audited repository: `smahud/SpeedtestServerSwarm`, branch `main`, base SHA `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2`.
- Last recorded release in the audited docs: `v1.4.0-beta.3`; it predates the V8/V9/V10 source and all P0 changes. Do not use it for VPS-2 or a P0 deployment.
- Last recorded V9 lab evidence: V9-A1..A7 PASS_LAB on CI run `47855170573`; V9-A8/physical multi-node pilot remains NOT_RUN/OPEN.
- VPS-0/VPS-1 observations are dated 2026-12-07 and must be revalidated read-only before any live operation. VPS-2 was not deployed in the last recorded report. UAEG remains protected.
- No credentials or private keys are present in this checkpoint. The operator will provide secrets separately in an authorized execution session.

## Next sequence

1. Finish/review the documentation-only P0 reconciliation branch; verify exact commit and GitHub Actions.
2. Merge the approved policy documents only after branch checks are green.
3. Implement P0 source/installer/security changes strictly against the V12 master prompt; V11 is historical.
4. Add positive and negative tests for every P0 requirement; verify exact-SHA CI green.
5. Produce a new signed release using the operator-controlled release signing process.
6. Obtain explicit deployment authorization before making live changes to VPS-0/VPS-1 or deploying VPS-2. This is separate from their already-approved ToS acceptance.
7. Run physical-host and official-client acceptance gates; do not claim production final before they pass.

## Historical V6 record — archival only

Everything below this note is a dated V6 release/session record. Preserve it
as historical evidence, not as the current decision or active implementation
instruction. Any old statement below that treats F32/T21 as a mandatory
root-equivalent Controller authority, uses ToS `tos-2026-12-06`, or calls
VPS-2 BETA_READY, the F32/T21 withdrawal and the old ToS references below are historical only and are superseded by the operator-approved P0 decisions and Architecture Constitution v1.2 dated 2026-12-10. The current ToS is `tos-2026-12-10`; VPS-0 and VPS-1 are already approved under it. Do not use the archived V6 text as current instructions.

## V6 session summary (what was implemented, tested and evidenced)

Executed MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md on branch
`v6/beta-completion`, merged via PR #5 (CI 47575813029 green) + follow-up
main commits (CI green on each):

- **F26** signed install chain (launcher core pins, embedded anchor,
  updater pin, signed-manifest binary verification, root-owned trusted
  manifest, fail-closed everywhere) — lab K1–K9.
- **F27** strict SemVer 2.0.0 updater comparator — 42-case table.
- **F28** pending-until-signed-ack maintenance directives (expiry,
  supersede, idempotent retry across response loss AND restarts,
  durable-application-before-ack with rollback).
- **F29** endpoint admission policy (strict daemon default; loopback lab
  allowance), SSRF-safe probes (no redirects, HTTP 200, dial-time
  resolved-IP guard, bounded concurrency), serialized fail-visible
  durable sequences, honest native-readiness selfHealth.
- **F22 remainder**: restart (graceful, supervisor-gated) + repair
  (bounded checks + report) typed ops; full audit lifecycle
  queued|delivered|applied|expired|superseded.
- **F17**: Guest KV persistence (cold-isolate restore),
  signature-verified publish from ANY authorized node, controller push
  (rate-bounded), node bootstrap consumer (verified last-resort recovery)
  — runtime-tested on real workerd (W1–W10) + Go integration (G1–G3).
- **F23**: 100 REAL daemons — convergence 6.1s (≤120s), recovery 1.5–4.5s
  (≤300s), server CPU-per-byte overhead 0.4% (worst 4.1%, ≤5%), RSS
  13.7MB/daemon; 1000-identity production-path stress p95 3.7ms; measured
  rev-skip optimization. Evidence report/2026-12-05-scale-lab-f23.json.
- Bonus verified defects fixed: CI push trigger (plain YAML string since
  the first CI commit — only PR triggers ever fired), controller+node
  self-record sweeper decay, updater equal-version tamper detection,
  updater release-asset URL (caught by live-URL verification).
- Release signer ROTATED to keypair #4 (templates/release.pub DER SHA-256
  d7f1d31b…01c55); private half off-repo, delivered to the operator with
  the release kit (offline ceremony before production-final remains
  documented and required).
- Version coherence 1.4.0-beta.2 across VERSION/daemon/installers.

Full matrix: report/REQUIREMENT_TRACEABILITY.md; session evidence:
report/2026-12-05-v6-beta-completion.md. All suites green (unit+e2e+race,
94 installer-lab checks, scale lab ALL TARGETS MET twice, workerd runtime
tests, CI green on the exact release commit).

## RELEASE RECORD — v1.4.0-beta.2 (the BETA_READY evidence)

- Tag: `v1.4.0-beta.2` on main **5962783ce4b493ee86883f528e94691f0e5b8971**
  (CI run 47576592798 SUCCESS: build/vet/unit/e2e/race + installer
  K-series/semver lab + guest workerd runtime tests + 100-daemon scale
  lab, all on GitHub runners).
- Assets (13): linux/amd64 + linux/arm64 binaries (CGO_ENABLED=0
  -trimpath, each arch DOUBLE-BUILT byte-identical), .sha256 sidecars,
  per-arch Ed25519-SIGNED manifests, SHA256SUMS, SBOM.spdx,
  BUILD_PROVENANCE.md, release.pub, auto-update.sh, both installers.
- Kit verifications (tools/build-release.sh, all required to pass):
  manifest round-trip (signature + digest) per arch, tamper-negative
  REFUSED, launcher CORE_SHA256 pins == installer/install-core.sh at the
  commit, anchor == templates/release.pub at the commit.
- LIVE-URL byte verification (fetched exactly as an operator, all
  byte-identical to the kit): install-controller.sh, install-node.sh,
  installer/install-core.sh (raw.githubusercontent @ tag),
  speedtestserver-linux-amd64, manifest-linux-amd64.json,
  auto-update.sh (release download URLs).
- LIVE-URL CLEAN INSTALL (real URLs, no lab asset dir): first run
  STATUS=CONFIG_REQUIRED exit 10 (config-first; nothing installed);
  after operator edits + `--accept-terms`: binary verified against the
  Ed25519-SIGNED manifest, updater installed with the sha256 pin
  verified from the release asset URL, trust anchor installed from the
  embedded (pinned) value, health OK, native HI→HELLO OK,
  STATUS=NATIVE_READY_PENDING_ENROLLMENT exit 0; idempotent rerun: no
  restart, signed-manifest revalidation, exit 0. Signed updater against
  the LIVE manifest: "already at 1.4.0-beta.2" exit 0 (equal-version
  no-op with digest verification).
- OFFICIAL UNMODIFIED OOKLA CLI evidence (client 1.2.0.84,
  sha256-verified, non-publishing runs per the parent runbook —
  results.speedtest.net mocked to loopback; persisted=false verified):
  - LIVE VPS-1 (registered network ID 75239; server IDs mocked to
    45.126.249.250 per the operator's runbook): 66281 → EXIT=0,
    454.3/166.8 Mbps, ping 64.3ms, loss 0.39%; 48532 → EXIT=0,
    475.5/166.7 Mbps, ping 64.4ms.
  - LOCAL CANDIDATE (THIS repo's v1.4.0-beta.2 binary on 127.0.0.1:8080,
    server ID 66281 mocked to loopback): EXIT=0 twice — 102.9/46.3 Gbps
    and 97.0/45.8 Gbps (loopback), loss 0.33–0.42%. Direct proof the
    candidate's native plane serves genuine official clients.
- INCIDENT (honest, resolved): the first cut of the tag (created and
  deleted within minutes, ZERO downloads/consumers) fetched the updater
  from a wrong URL (templates/ path); the live-URL installation
  verification caught it; fixed (release asset URL), release re-cut from
  5962783 and fully re-verified. tools/release-pin.sh was also made
  idempotent (the placeholder-based version silently no-op'd on re-runs).

## Infrastructure state (read-only observations, 2026-12-06)

- VPS-1 (45.126.249.250): live and serving; :8080 answers the native
  surface (parent implementation, registered ID 75239). Official-CLI
  sessions above prove it end-to-end. NOT modified.
- VPS-0 (speedtest.yapsidarussalam.or.id): :8080 answers 404 on
  /swarm/v1/discovery (Go default mux) — a service listens but THIS
  project's controller is NOT deployed there yet. OPERATOR PREREQUISITE
  for BETA_DEPLOYED: install the controller on VPS-0 with the verified
  command below (the planned seed), then export the signer public key
  for the node operators (README documents the path).
- Cloudflare guest: **DEPLOYED LIVE (2026-12-06, additive only)** at
  https://speedtestserver-guest.lumajangnetworks.workers.dev (workers.dev
  route; ZERO zone/DNS changes — the registered
  speedtest.lumajangnetworks.my.id record untouched, DNS-only). KV
  namespace `speedtestserver-guest` (id 4f124602…) bound as SWARM_KV;
  SWARM_ORIGIN pre-set to the planned VPS-0 controller
  (http://speedtest.yapsidarussalam.or.id:8080). Live verification:
  /healthz reports guest v3, kv_bound=true, origin_configured=true;
  /discovery answers the honest 503 (no controller deployed yet);
  /publish is REFUSED fail-closed (no anchor pinned). Remaining operator
  step once VPS-0's controller is deployed: set the TRUST_PUB var to the
  controller signer hex (from /var/lib/speedtestserver/
  controller_signer.json — the public half of the "priv" field, last 64
  hex chars) with one API call or `wrangler secret put`-equivalent; the
  guest then auto-serves the verified signed discovery documents
  (TTL-bounded origin refresh). The worker was deployed with the
  operator-provided scoped credential; no tokens live in the repo.

## Historical beta.2 install examples — HOLD / DO NOT EXECUTE (superseded by V7)

The commands below are placeholders until V7 closes F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn),
VPS-0/VPS-1 validation completes, a new release is signed, and its URLs
are verified. Do not substitute beta.2.

Controller (VPS-0):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-controller.sh | bash
# edit /opt/speedtestserver/.env (STS_CONTROL_TOKEN, STS_ADVERTISE_ENDPOINT)
# rerun the SAME command with --accept-terms
```
Node (VPS-2):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-node.sh | bash
# edit /opt/speedtestserver-node/.env (NodeName/NodeAddress/NodeCity/
#   NodeProvince/NodeCountry, STS_MASTER_API=https://speedtest.yapsidarussalam.or.id:8080,
#   STS_ADVERTISE_ENDPOINT=http(s)://<vps2-host>:8080, STS_TRUST_PUB=<from VPS-0 operator>)
# rerun the SAME command with --accept-terms (ToS tos-2026-11-29)
```
Prerequisites: inbound TCP+UDP 8080 only; outbound DNS/HTTPS; consent via
--accept-terms; rollback = rerun the previous release's command
(anti-rollback override STS_ALLOW_ROLLBACK=1 only for explicit recovery).

Acceptance checklist (operator manual acceptance, CONTRACT §0.4): network
auto-learning (controller/node/Guest exchange without manual registry
editing), same identity across restart, native official-CLI/Host-Tester
results, controller inventory/health, P2P/outage/IP-change recovery,
typed maintenance drain/resume/restart/repair + audit, no unexpected open
ports, crash-restart vs intentional stop, UAEG non-interference, 7-day
soak. PRODUCTION_FINAL only after these pass on the SAME functional
release; defects → fix + new beta.

## Post-release follow-up on main (2026-12-06, after the beta.2 tag)

- CI push trigger repair immediately exposed a latent test race in
  TestHeartbeatSeqDurableAcrossRestart (the cancelled agent's in-flight
  allocation fires its hook after cancel()); de-flaked deterministically
  (quiescence wait; test-only change, no product impact).
- F23 follow-up: the rev-skip optimization was COMPLETED on the SYNC loop
  (heartbeat+gossip already skipped identical revisions; sync did not —
  visible as CPU/byte overhead on faster hosts like the GitHub runner),
  and the A/B verdict metric moved to phase-aggregated scheduler-tick
  accounting (per-round schedstat sums are non-monotonic under thread
  churn). Local scale lab with both: server CPU/byte 0.109 vs 0.106
  ms/MB (overhead -3.5%, target ≤5%) — ALL TARGETS MET; CI on main
  HEAD 064caa0 GREEN (both jobs).
- These are POST-RELEASE improvements on main: the v1.4.0-beta.2 release
  tag stands at 5962783 with its own green CI (47576592798); the
  improvements ship in the next beta or via the signed update channel
  after operator acceptance (CONTRACT §0.4: promote the SAME functional
  implementation the operator accepted; a version/signing-metadata-only
  refresh after acceptance is the documented path).

## Remaining gates (all operator-only; none silently waived)

1. VPS-0 controller deployment (prerequisite above) + authorized
   validation.
2. VPS-2 deployment + manual acceptance (the production beta window,
   incl. the 7-day soak).
3. Real-host authorization evidence for typed maintenance
   (MANAGED_READY not claimed).
4. Official-client acceptance runs from the deployed nodes (hosts-override
   runbook; the sandbox evidence above is real but lab-originated).
5. Offline root-of-trust ceremony for the release signer before
   production-final promotion.
6. Set the deployed guest's TRUST_PUB anchor after the VPS-0 controller
   exists (one var update; see the infrastructure section above).
7. SLSA provenance attestation + full reproducible-build program
   (deterministic builds + SBOM + provenance ARE shipped).

## Latest operator decision and verified checkpoint — 6 December 2026

Root [CONTRACT §0](../../CONTRACT.md) (cd3912a) and [README](../../README.md)
(c7f5da5) lock original architecture, official unmodified Ookla client
only, automatic transitive sharing, any-authorized-node Guest Discovery,
cooperative native serving, and deployment-defined production beta.
[MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md)
(494719e) is the latest execution contract; V5 technical findings and
all non-conflicting gates remain mandatory. The V6 session closed its original lab implementation scope and published
beta.2. The 6 Dec operator clarification adds F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn); current
VPS-2 verdict is NO-GO until those gaps, live VPS-0/VPS-1 validation and
green CI are complete. BETA_DEPLOYED starts only when the operator deploys
VPS-2 with the new verified release.

## Post-PR#4 independent audit / V5 handoff (30 November 2026 WIB)

**Latest execution contract (V5):** [MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) — read in full before work. Includes the post-PR#4 audit and F26–F29; preserves V4 acceptance criteria. Publication alone is NOT completion. (All V5 blockers were closed by the V6 session — see the record above.)

Source audit baseline f009728ab72a8f1716f16e97e9855f275a0000eb; main CI run 46349739312 green, PR #3/#4 merged. Latest public release still v1.3.0 at audit; v1.4.0-beta.1 kit reported built from 7502568 but not published or independently verified. F17/F20/F22/F23 remain incomplete; new F26 (unsigned first install/bootstrap), F27 (SemVer beta-to-final comparator), F28 (maintenance ack/retry), F29 (endpoint security/native health/durable concurrency) require closure. (CLOSED by V6.) The older statement below that publication is the sole operator-gated step concerns the old kit only, not the complete product gate. V5 instructions committed at 89b0b7bace82711ee5d6caee6540752273ef5ff9.

## Latest operator decision (unchanged, binding)

VPS-2 must receive a feature-complete production beta, not an incomplete
implementation. Manual acceptance on the same beta plus remaining
real-world gates determines production-final promotion. Read
[PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md).
VPS-2 is NOT deployed; operator-only after the beta gate. (The beta gate
is now MET — v1.4.0-beta.2.)

## Baseline and refs (V6 session)

- main = 5962783ce4b493ee86883f528e94691f0e5b8971 (tag v1.4.0-beta.2)
- PR #5 (v6/beta-completion) merged at fe6c70f; follow-ups: e9a3989
  (build-release tool), 2564248 (lab-output cleanup), b96d1db (updater
  release-asset URL fix + repin), 5962783 (idempotent release-pin +
  repin). CI green on each; final CI 47576592798.
- Release: https://github.com/smahud/SpeedtestServerSwarm/releases/tag/v1.4.0-beta.2
- Scale-lab evidence: report/2026-12-05-scale-lab-f23.json
- Session evidence: report/2026-12-05-v6-beta-completion.md
- Release-signing kit (keypair #4 private half + instructions): handed to
  the operator via the agent's sandbox deliverables; keep OFFLINE and
  OFF-repo; rotate via offline ceremony before production final.

## Required checkpoint schema fields (V6 end)

- Timestamp: 2026-12-06 WIB.
- Main/working SHA: main = 5962783 (tag v1.4.0-beta.2), CI 47576592798.
- Requirements changed: none (no operator authority changes; CONTRACT §0
  untouched as target, implementation sections synced).
- Completed work: F26, F27, F28, F29, F22-remainder, F17, F23 + CI repair
  + sweeper fix + release v1.4.0-beta.2 (built, signed, published,
  live-URL verified, clean-installed, updater-verified, official-CLI
  evidenced).
- Open F/T IDs: none open in lab scope; T13 (real multi-VPS + soak),
  T15-admin-path, T17-real-host, T18-diagnostic remain operator-gated;
  F20 ceremony remainder (offline root, SLSA, reproducible program)
  operator-gated.
- Tests/environment: sandbox go1.23.12/amd64 (2 CPU, 4 GiB) + GitHub
  runners (ubuntu-latest); full suite, race, 94-check installer lab,
  workerd runtime tests, scale lab (twice ALL TARGETS MET).
- Limitations: LAB evidence except the official-CLI runs (real client,
  real VPS-1 network + real local candidate process); no real systemd
  host evidence yet (VPS-2 deployment provides it).
- Operator-only tasks: VPS-0 controller install, VPS-2 install + manual
  acceptance + soak, real-host typed-maintenance authorization evidence,
  official-client acceptance from deployed nodes, offline root ceremony,
  optional live guest deployment.
- Deployment/rollback: none by the agent (no VPS touched; no UAEG
  access; CF zone untouched).
- README/CONTRACT changes: synced (signed install chain, full typed ops,
  guest, config table, verified beta URLs).
- GO/NO-GO: **BETA_READY — GO for operator VPS-2 deployment.**
  BETA_DEPLOYED and PRODUCTION_FINAL follow the operator's acceptance
  per CONTRACT §0.4.

---

# Historical checkpoints below (pre-V6; superseded where they conflict)

## Release kit status (2026-11-30, post-merge of PR #4 at `7502568`) — SUPERSEDED by v1.4.0-beta.2

The v1.4.0-beta.1 kit (from 7502568) was NEVER published and is
superseded by v1.4.0-beta.2. Do not publish or use it.
