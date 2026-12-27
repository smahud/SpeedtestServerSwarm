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
