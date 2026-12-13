# REQUIREMENT TRACEABILITY — V20 ADDENDUM

**Date:** 2026-12-14 · **Mandate:** V20 (full OoklaServer binary behavioral replacement + V19 remediation)
**Standing rules (unchanged):** full PASS only with required-environment evidence; LAB is not REAL; no fabricated evidence; no release claim while a mandatory gate is open.

| Requirement / Gate | Status — label | Evidence (file + check) |
|---|---|---|
| V20 lineage & objective recorded | DONE — PASS_DOCS | `docs/context/OPERATOR_REQUIREMENT_ADDENDUM_2026-12-14.md` |
| Phase 0 repository verification before edits | DONE — PASS_LAB | `report/2026-12-14-v20-initial-audit.md` (HEAD `2a5cf91`, CI 4/4, pin audit) |
| REA methodology used OR precise blocker | BLOCKED (documented) | `report/2026-12-14-v20-rea-investigation.md`, `docs/research/rea/EVIDENCE_INDEX.md` §1 |
| Reference binary identity verified | RECORDED (historical) | `docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md` |
| Complete binary feature inventory | PARTIAL — matrix built from recorded evidence; binary-level re-verification pending | `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` |
| 5.1 atomic config rendering | DONE — PASS_LAB | installer T2b + `installer/install-core.sh` |
| 5.2 TLS private-key permission strategy | DONE — PASS_LAB | installer T6u (permission math) + runtime gate; root-run live check path included |
| 5.3 TLS SAN validation battery | DONE — PASS_LAB | installer T6 (exact / uncovered / wildcard) + runtime warnings + sslprops suite |
| 5.4 parser fail-closed (duplicates/malformed/empty/conflicting) | DONE — PASS_LAB | `internal/configfile/duplicates_test.go` + existing tests |
| 5.5 TCP/UDP port independence | DONE — PASS_LAB | `TestUDPPortsIndependentBinding` + e2e; port 5060/8080 policy evidence-based and unchanged |
| 5.6 release handoff reconciliation | DONE — PASS_LAB | launcher pins tag-consistent; T6p regression; no release cut (operator ceremony) |
| 5.7 documentation reconciliation | DONE — PASS_DOCS | README/CURRENT_STATE/config-reference/protocol-parity updates; historical docs labeled, never rewritten |
| Web-client lane (CORS/CSP/endpoints/UPLOAD_STATS/raw frames) | DONE — PASS_LAB (contract tests) | `internal/httpapi/webclient_test.go`, `internal/native/v20_webclient_test.go`; official-client run NOT_RUN (U-14) |
| WS frame limit property honored | DONE — PASS_LAB | `TestWSFrameLimitConfigured` |
| Config semantics (useIPv4/useIPv6/addresses/gcInterval) | DONE — PASS_LAB | main.go wiring + config tests |
| Swarm control plane preserved | DONE — PASS_LAB | full internal suite + e2e + scale lab green on the V20 tree |
| Zero-relay data plane | BLOCKED (unchanged) | V19 feasibility package; no partial claims |
| CI green on exact final SHA | DONE — PASS_CI | `ef4c120` = **4/4 GREEN** (build-test, scale-lab, v9-lab, v15-lab) via check-runs API; post-push iteration record in the V20 execution report §I (v15-lab attribution fix + known-flaky L2 re-run) |
| Official-client acceptance (V20 SHA) | NOT_RUN | U-13/U-14/U-15 (operator environment) |
| Differential campaign (reference vs V20) | NOT_RUN | U-12 (artifact + lab) |
| Production Beta (VPSxxx) | NOT_RUN (operator ceremony) | `docs/operations/vpsxxx-runbook.md` |

## Percentage summary (computed from the compatibility matrix inventory)

| Dimension | Verified | Registered deviations | Applicable rows | Verified % |
|---|---|---|---|---|
| Official binary behavioral coverage (overall) | 90 | 16 | 110 | **81.8%** |
| — Native protocol | 26 | 3 | 29 | 89.7% |
| — HTTP surface | 26 | 6 | 32 | 81.3% |
| — TLS | 8 | 2 | 10 | 80.0% |
| — Transport | 8 | 1 | 9 | 88.9% |
| — Configuration | 18 | 4 | 22 | 81.8% |
| — Lifecycle | 4 | 4 | 8 | 50.0% |
| Official-client interoperability (V20 SHA) | — | — | — | **NOT_RUN (0% evidence)** |
| Swarm control-plane completion | — | — | — | unchanged DEVELOPMENT_READY (V19 level) |
| Zero-relay physical acceptance | — | — | — | **BLOCKED (0%)** |
| Production readiness | — | — | — | NOT DETERMINED (gated) |
