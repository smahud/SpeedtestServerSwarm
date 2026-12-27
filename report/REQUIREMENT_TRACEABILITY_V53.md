# REQUIREMENT TRACEABILITY — V53 (A: delegated-distribution session)

**Sesi paralel V53-A (2026-12-28, operator chat mandate "distribution must run"):** baseline `a3e6f4b`; disiplin evaluator/LOCKED tak tersentuh; PASS_LAB/PASS_REAL dijaga; nol relay; nol klaim G3 PASS dari sesi tersebut.

| Req / ID | Sumber | Deliverable | Status |
|---|---|---|---|
| V53-1 | Operator addendum 2026-12-28 §2 | `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md` | TARGET recorded (binding) |
| V53-2 | §0.7 langkah 2 (lab first) | `tests/v53/dsr-lab.sh` (C-3' netns lab: IPVS-on-ingress, IPIP tunnel, DSR worker return, CLI resmi 1.2.0.84 ter-pin nonpublishing) | IMPLEMENTED; CI LAB green (run #918) |
| V53-3 | Evaluator row-02 (coordinator payload-free) | lab check `V53-C02-coordinator` | IMPLEMENTED |
| V53-4 | §0.7 kriteria 5 (DL no-transit) | lab check `V53-DLT`; UL transit-inbound dicatat jujur (`V53-UL`) | IMPLEMENTED; §0.7 final tetap OPEN |
| V53-5 | §0.7 kriteria 4 (loss coherence) | lab band check | IMPLEMENTED |
| V53-6 | §0.7 kriteria 8 (rollback) | `V53-RB` + `ipvs_reset` | IMPLEMENTED |
| V53-7 | CONTRACT §0.5 | CI job `v53-dsr-lab` + artifact evidence | IMPLEMENTED (tiap SHA) |
| V53-8 | V52 P0 watch | `tools/v53-watch.sh` (5 kanal + ALARM-on-move) | IMPLEMENTED (manual/scheduled) |
| V53-9 | Mandat klien CLI/web/Android/iOS | `docs/research/mobile-clients-delegation-reachability.md` | DESK-RESEARCH (mobile disasm BLOCKED) |
| V53-10 | V30 §5 zero-relay | steering = source-preserving; tanpa splicing | HONORED |
| V53-11 | Swarm coordination | wiring produksi: steering schedule ter-tanda (route-lease V15+) + lossmeta gossip (V27+) | DESIGN (slice berikut) |
| V53-12 | G3 evaluator | TIDAK ada gate diubah; TIDAK ada PASS diklaim | HONORED |

Non-claims sesi paralel: no G3 PASS, no §0.7 PASS, no BETA_READY change; tidak ada klaim uRPF provider; CURRENT_STATE/START_HERE sengaja tidak diubah sesi itu (dilakukan oleh sesi RE ini).

---

# REQUIREMENT TRACEABILITY — V53 (B: deep multi-connection control RE session)

**Sesi paralel V53-B (2026-12-28, master prompt V53 deep RE):** pemetaan mandat §→deliverable→bukti; konvensi V52.

| Mandat V53 | Deliverable | Bukti kanonis | Status |
|---|---|---|---|
| §1 Baca repo + V52 dulu | seluruh laporan dibangun di atas V52 (register di-audit, tidak diulang mekanis) | V53_HYPOTHESIS_REGISTER §A | EXECUTED |
| §2 G3-A/G3-B dua kebutuhan terpisah | DOWNLOAD/UPLOAD/CAPACITY analysis + G3_ACCEPTANCE_EVIDENCE | evidence lead-experiments | EXECUTED (diukur independen per arah) |
| §3.1 larangan relay/forwarding | dipatuhi; G3-D PASS di semua run; nol proposal relay | G3_ACCEPTANCE_EVIDENCE; EXECUTIVE §3 | COMPLIANT |
| §3.2 integritas klien resmi | nol modifikasi; APK/dll strings-only; browser stock; RE diperbolehkan, aktivasi paksa tidak | semua laporan RE; AUDIT §"kekuatan" | COMPLIANT |
| §3.3 integritas pengukuran | hasil sesi genuine normal-publish; rekonsiliasi byte dengan penjelasan framing | EXP_RESULTS E-F; SERVER_RE §3 | COMPLIANT |
| §3.4 larangan fabric eksternal | audit routeplane VIP/ECMP → usul nonaktif-default | CAPACITY §1.9, §3; ARCHITECTURE §II.2 | COMPLIANT (temuan selaras) |
| §3.5 arsitektur beku utuh | tidak ada perubahan keputusan beku; antrean diperluas bukan diganti | ARCHITECTURE_PROPOSAL; IMPL_PLAN P3 | COMPLIANT |
| §5 A1 matriks versi CLI | 20 biner, 12 platform, 129 URL kanal, sha256, build | V53_CLI_RE + agent1-cli/ | EXECUTED |
| §5 A2 asal connectionStrategies | rantai SOURCE→SOCKET dipetakan 4 keluarga klien | MULTI_CONNECTION_CONTROL_MATRIX §3 | EXECUTED |
| §5 A3 titik kendali server | 7 titik kendali operator final; sisanya platform | MULTI_CONNECTION_CONTROL_MATRIX §2 | EXECUTED |
| §5 A4/A5 multi-server + DL/UL independen | DOWNLOAD/UPLOAD analysis; E-D/E-E runtime; matriks RTTI | dua laporan arah | EXECUTED |
| §6 B1–B4 web client | bundle unchanged; state machine re-verified; runtime E-D/E-E | V53_WEB_CLIENT_RE | EXECUTED (runtime ditambah) |
| §7 C1–C3 mobile | Android APK diperoleh+RE; iOS BLOCKED terdokumentasi rutenya | V53_ANDROID_RE / V53_IOS_RE | EXECUTED (iOS = batas jujur) |
| §8 Workstream D server | reference unchanged; paritas 3/3; E-F rekonsiliasi; nol kanal delegasi baru | V53_SERVER_PROTOCOL_RE | EXECUTED |
| §9 Workstream E identitas | peta identitas; delegasi nihil; atribusi≠identitas dipisah | V53_LOGICAL_IDENTITY_DELEGATION | EXECUTED |
| §10 Workstream F mekanisme alternatif | H53-01..12 (multi-A dibantah; desktop config.php; mobile SDK; Custom Premium R2) | HYPOTHESIS_REGISTER §B | EXECUTED |
| §11 Workstream G kapasitas | 11 jawaban + gap-table + kesimpulan G3-B | V53_CONCURRENT_SESSION_CAPACITY_ANALYSIS + agent6 audit | EXECUTED |
| §12 metodologi eksperimen | record per eksperimen (H-ID, prosedur, hasil, putusan, limitasi) | V53_EXPERIMENT_RESULTS | EXECUTED |
| §13 standar bukti nyata | per-IP byte, GUID match, rekonsiliasi, putaran ulang auditor | EXP_RESULTS + INDEPENDENT_AUDIT | EXECUTED |
| §14 organisasi swarm agent | 5 spesialis + lead + auditor independen; koordinasi lead; istilah seragam | eksekusi ini; AUDIT | EXECUTED |
| §15 persistensi | register + kondisi reopening eksplisit per hipotesis | HYPOTHESIS_REGISTER | EXECUTED |
| §16 higiene bukti | audit kategorilengkap; CRITICAL ditemukan+rotasi dimandatkan; 26 sanitasi + manifest; tools di-commit | SECURITY_AND_EVIDENCE_AUDIT + security/ | EXECUTED (rotasi = operator) |
| §17 audit repo/dokumentasi | HEAD `a3e6f4b` diverifikasi; stale docs DIDAPAT (START_HERE berhenti di V47u; CURRENT_STATE tanpa checkpoint V48+) → di-backfill surgical | patch konteks sesi ini | EXECUTED |
| §18 gerbang implementasi | hanya desain+usulan; nol deploy produksi; instrumen lab terisolasi | ARCHITECTURE_PROPOSAL §II/III | COMPLIANT |
| §19 deliverable 20 dokumen | 20 laporan + eksekusi + traceability ini; nol placeholder | report/ | EXECUTED |
| §20 gate | tabel gate + daftar terlarang dipatuhi | G3_ACCEPTANCE_EVIDENCE | EXECUTED |
| §21 keputusan | **CONDITIONAL GO** dengan syarat eksplisit R1/R2/R3 + P0 rotasi | FINAL_TECHNICAL_VERDICT §C | DELIVERED |
=======
# REQUIREMENT_TRACEABILITY_V53

Session: 2026-12-28 — V53 delegated distribution (operator mandate: "distribution must run").
Baseline: main = `a3e6f4b` (V52 final; commit a3e6f4b08ad6692322ff54c8f178a9d8753fa10a).
Discipline: evaluator/LOCKED docs untouched; no client modification; no relay
(V8-class splicing stays disqualified); LAB/REAL labels kept distinct; no
requirement lowered anywhere.

| Req / ID | Source | Deliverable | Status | Evidence / notes |
|---|---|---|---|---|
| V53-1 | Operator addendum 2026-12-28 §2.2 | `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md` | TARGET recorded | binding mandate text + dispositions |
| V53-2 | §0.7 protocol step 2 (lab first) | `tests/v53/dsr-lab.sh` (C-3' netns lab: IPVS-on-ingress steering, IPIP tunnel, DSR worker return, official CLI 1.2.0.84 pinned+nonpublishing) | IMPLEMENTED; LAB run via CI | attempt matrix = G3 combinations 01/12/02/012; per-node metrics JSONL + NIC counters |
| V53-3 | Evaluator row-02 semantics (coordinator payload-free) | lab check `V53-C02-coordinator` | IMPLEMENTED | ingress daemon metrics delta must be zero while roles 0+2 serve; evidence in v53-attempts.jsonl |
| V53-4 | §0.7 criterion 5 (no transit of ALL remote payload) — DL direction | lab check `V53-DLT` (ingress client-facing TX carries no DL payload when role 1 absent) | IMPLEMENTED | UL inbound transit honestly recorded (`V53-UL` note); §0.7 final form stays OPEN — never claimed |
| V53-5 | §0.7 criterion 4 (loss coherence) | lab check loss-band vs in-lab baseline (v9 A4 logic) | IMPLEMENTED | band = max(2x, base+2%) and <= 5% |
| V53-6 | §0.7 criterion 8 (rollback) | lab check `V53-RB` + `ipvs_reset` single-worker re-config | IMPLEMENTED | steering removal returns to a working single path |
| V53-7 | CONTRACT §0.5 (evidence in-tree) | CI job `v53-dsr-lab` + artifact `v53-dsr-lab-evidence` | IMPLEMENTED | runs on every pushed SHA; loud annotations on failure (v9 lesson) |
| V53-8 | V52 IMPLEMENTATION_PLAN P0 (unfinished work) | `tools/v53-watch.sh` (5-channel watch + optional node parity probes) | IMPLEMENTED (manual/scheduled; not wired into CI by design — network probes must never redden CI) | exit 1 = release-day trigger for the V47 differential procedure |
| V53-9 | Operator mandate (clients: CLI, web, Android, iOS) | `docs/research/mobile-clients-delegation-reachability.md` | DESK-RESEARCH recorded | mobile disassembly BLOCKED (no legitimate artifact channel in this environment); C-3' is transport-level → applies to any client family dialing the pinned endpoint |
| V53-10 | V30 §5 zero-relay invariants | steering = source-preserving forwarding by the SERVING node; no splicing | HONORED | ingress never terminates/re-encrypts remote payload; documented NIC asymmetry is reported, not hidden |
| V53-11 | Swarm coordination (mandate: "existing swarm coordination path") | production wiring design: controller-signed steering schedule (route-lease machinery V15+) + lossmeta gossip (V27+) for cross-worker loss coherence | DESIGN (next session implements the executor ops + config keys) | the lab proves the DATA PLANE; the signed control wiring is the next engineering slice |
| V53-12 | G3 evaluator | NO gate changed, NO PASS claimed from this session | HONORED | PASS_LAB/PASS_REAL separation preserved; real-VPS pilot = operator-gated (provider uRPF test per provider) |

## Non-claims

- No G3 PASS, no §0.7 PASS, no BETA_READY change.
- No claim that provider uRPF permits VIP-sourced egress on any real provider.
- No claim of Android/iOS disassembly verification (BLOCKED: artifact channel).
- CURRENT_STATE.md/START_HERE.md checkpoints intentionally not modified this
  session (V52 precedent); the session report + traceability above are the
  record of record until the next checkpoint session.
