# REQUIREMENT TRACEABILITY — V23 (P0 correctness closure + client reverse-engineering dossier + physical fabric architecture)

**Document ID:** SSC-TRACE-V23 · **Date:** 2026-12-15
**Predecessor:** [REQUIREMENT_TRACEABILITY_V21.md](REQUIREMENT_TRACEABILITY_V21.md)
(V20 rows stand; V22 closed rows 1 and 7 there). This sheet records the V23
session only.

## 1. V23 gate dispositions

| Gate | Source | Verdict | Evidence |
|---|---|---|---|
| P0 re-audit against actual HEAD (V23 §3: verify, do not assume) | V23 §3 preamble | **DONE** — 5 named areas verified at `6305f876a19c`: IPv6 listener construction (DEFECT), strict config (PASS), UPLOAD_STATS remote metadata (DEFECT), ToS constant (PASS), Controller authority (PASS); plus the 4:1 clamp reconciliation (PASS) | [2026-12-15-v23-baseline-matrix.md](2026-12-15-v23-baseline-matrix.md) |
| §3.1 IPv6-safe listener construction | V23 §3.1 | **CLOSED** — `net.JoinHostPort` on both TCP and UDP listener loops (was `fmt.Sprintf("%s:%d"`); fail-closed bind unchanged; IPv4/"" behavior byte-identical | `internal/native/mux.go`; new `mux_bind_test.go` (loopback-literal + wildcard dual-stack, environment-guarded skip) |
| §3.3 UPLOAD_STATS/PLOSS never blocks on remote metadata | V23 §3.3 | **CLOSED** — `Agent.LossPeers`/`UploadBytesPeers` now serve from cache and schedule asynchronous single-flight background refreshes (process-wide in-flight bound 8, 30 s stale-serve, 15 s failure backoff, bounded 4096 cache); no synchronous remote I/O on any TCP/WS/UDP loss hot path; controller-outage tests prove instant local-only degradation | `internal/swarm/lossmeta.go`; new `lossmeta_async_test.go` (5 tests, incl. slow-controller and failure-backoff) |
| §3.2 / §3.4 / §3.5 verification | V23 §3.2–3.5 | **VERIFIED PASS at HEAD** (no code change required) — strict fail-closed config; ToS `tos-2026-12-10` end-to-end; sealed signed audited root executor deployed on all three live nodes | matrix rows 4/6/7 |
| Official-client reverse-engineering dossier | V23 §4.4 | **DONE** — new canonical dossier consolidating the diversion lab, V16–V22 evidence, and a NEW external-vantage capture session (unmodified CLI, EXIT=0, 42 TCP flows / peak 34 ESTAB, single pinned endpoint `45.126.249.250:8080`, server 75239, persisted result) | [docs/research/official-client-zero-relay-reverse-engineering.md](../docs/research/official-client-zero-relay-reverse-engineering.md); [report/evidence/v23-official-client-capture/](evidence/v23-official-client-capture/) |
| Physical zero-relay fabric architecture doc | V23 §5.3 | **DONE** — canonical fabric doc: Class A1/A2, decision matrix, NEW provider passthrough-L4 candidate (AWS NLB / GCP passthrough NLB, citations), failure model, acceptance protocol, operator decision package; BLOCKED verdict unchanged and honestly restated | [docs/architecture/zero-relay-physical-fabric.md](../docs/architecture/zero-relay-physical-fabric.md) |
| §9 evidence artifact archiving | V23 §9 | **OPEN (operator-gated)** — the four CI artifacts (runs 48957178816, 48959592014, 48961836009) remain unexpired (reported expiry 2027-03-12) but downloading them requires an authorized token session; the V23 execution session performed no credential handling by policy | matrix row 10 |
| V23 mandate in-repo archival | repo convention | **OPEN (operator one-command)** — the owner-held mandate text (source sha256 `335e31ba…`) is to be committed at `docs/context/MASTER_PROMPT_V23_ZERO_RELAY_CLOSURE.md`; agent-side re-typing of the 25 KB text was honestly not attempted (transcription-unsafe; see the session's evidence-fix commit for the error class) | execution report §5 |
| Local gate matrix before push | standing CI contract | **ALL PASS** — gofmt, vet, unit (9 pkgs), e2e battery, race (full internal), config parity | session log; CI must confirm on the pushed head |
| CI on the exact branch head; PR; merge | V23 §11 / CONTRACT §0.5 | branch `v23/zero-relay-closure` → PR → **CI 4/4 GREEN** → merged to `main`; exact SHAs and run IDs recorded in the close-out commit and the execution report | PR #18 + CI runs (see execution report) |

## 2. Still open (honest, unchanged posture)

| Item | Owner | Blocker |
|---|---|---|
| §0.7 zero-relay physical acceptance (U-16/Objective B) | operator | fabric assets decision (A1 BYOIP+BGP or A2 provider passthrough L4 — package in the fabric doc §8) |
| Ookla registered-host review for any endpoint move (IP/geo/ports/HTTPS) | operator | Ookla portal process |
| U-14 official web-client acceptance; U-15 Host Tester | operator | ceremonies |
| U-03 expired-cert lab; U-01/U-05 REA/encrypted engine | lab/vendor | authorized environments |
| Evidence artifact archival (§9) + V23 mandate in-repo archival | operator | authorized token session / one-command copy from the owner-held text (sha256 recorded) |
| Offline release-signer rotation before PRODUCTION_FINAL | operator | ceremony |
| VPSxxx manual Production-Beta deployment | operator | after BETA_READY gates (operator directive 2026-12-15: deploy when the project is ready) |

## 3. Verdict line

V23 closed the two real P0 correctness defects that survived at HEAD
(IPv6 listener construction; synchronous remote metadata on the
UPLOAD_STATS/PLOSS hot paths), verified the other named P0 areas as
already closed, delivered the mandated client reverse-engineering dossier
with fresh official-client evidence, and delivered the mandated physical
fabric architecture document with an expanded, citation-backed operator
decision package. The §0.7 zero-relay target remains **NO-GO — BLOCKED on
the operator fabric decision** (network assets), which is now the single
decisive external prerequisite. No relay was promoted; no acceptance
criterion was weakened; V8 remains the labeled INTERMEDIATE.
