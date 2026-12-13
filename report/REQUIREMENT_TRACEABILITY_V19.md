# V19 TRACEABILITY ADDENDUM — canonical configuration & compliance closure (2026-12-13)

This addendum records the V19 session's gate dispositions for the
REQUIREMENT_TRACEABILITY matrix. Full evidence:
[2026-12-13-v19-execution.md](2026-12-13-v19-execution.md) (per-part
verdicts), [2026-12-13-v19-initial-audit.md](2026-12-13-v19-initial-audit.md)
(Phase 0 + fleet), [2026-12-13-v19-configuration-audit.md](2026-12-13-v19-configuration-audit.md),
[2026-12-13-v19-port-policy-decision.md](2026-12-13-v19-port-policy-decision.md),
[2026-12-13-v19-production-fabric-feasibility.md](2026-12-13-v19-production-fabric-feasibility.md).

Baseline: main `0a968596` — **CI RED at start** (build-test + v15-lab) —
repaired first in-session. Final: this commit (local gate matrix fully
green before push; CI monitored on the pushed SHA).

| Gate / finding | Status | Evidence |
|---|---|---|
| Baseline verification (SHA, branches, release, live-vs-repo config) | DONE — PASS_REAL (read-only) | initial-audit §A/§B/§C; check-runs API on `0a968596` |
| Baseline CI state | WAS RED — root-caused and FIXED | initial-audit §A.C (M3 `dirname ""`+root file+set -u; L2 CLI aborts) |
| 4.3 installer renders the role templates (no printf .env) | DONE — PASS_LAB (T1/T2 + structural verification) | install-core STEP 4; tests/installer T-series |
| 4.3.6/7 upgrade preservation + atomic legacy-key repair | DONE — PASS_LAB | L5/L7/M6/T3; `.env.repair-<KEY>.backup.*` |
| 4.4 root reference vs deployment profile reconciliation + drift tests | DONE — PASS_LAB | tests/config/parity.sh (16 CI assertions; sha256-pinned reference) |
| 5.1 port-policy decision (official evidence, no VPS-1 mutation) | DONE — decision package, operator confirmation pending | port-policy report (official acceptance policy quoted) |
| 5.2 TLS validation (placeholders/match/expiry; https locator gating) | DONE — PASS_LAB (T5) | installer preflight; configuration reference §6 |
| 5.2 minimumTLSProtocol dynamic application | DONE — PASS (unit) | cmd/speedtestserver `minTLSVersion` + tests |
| 5.5 property support matrix (per-key classification) | DONE | configuration reference §4 (all reference keys classified) |
| 5.5 official header key precedence | DONE — PASS (unit) | `propsIntAny` + TestPropsIntAnyOfficialHeaderKeyFirst |
| 5.4 logging decision (journal vs /root path) | DONE — journal (upstream path documented reference-only) | configuration reference §4/§6 |
| 6 stale locators / pre-V10 notes removed | DONE | templates + `.env.example` canonical https locator; parity.sh §6 |
| 8 verified disable + honest inventory + TCP/UDP both paths + orphan record + fail-closed writes | DONE — PASS_LAB (M1–M9 incl. negatives) | install-core migration; M7 (disable fail), M8 (write fail), M9 (UDP occupancy) |
| 9 fleet compliance inventory (workloads, listeners, firewalls, UAEG) | DONE — PASS_REAL (read-only; deviations recorded as operator decisions) | initial-audit §C |
| 9 VPS-2 config drift (on-disk ≠ running) | RECORDED — restart is operator-timed (V19-C8) | initial-audit §C (journal + mtime evidence) |
| 7 production fabric | **BLOCKED — live-proven** (operator network assets required) | fabric feasibility report; no purchases |
| 10 official-CLI physical acceptance (75239, all combinations) | **NOT_RUN — BLOCKED** (fabric + rate-limit window) | V18-F08 carried; harness ready |
| 11 documentation set (mandate record, audits, reference, runbooks, README/START_HERE/CURRENT_STATE) | DONE | the V19 documents + updated entry points |
| 12 CI discipline (gofmt + parity gates added; full matrix green) | DONE locally; CI monitored on push | ci.yml; §A.1 of the execution report |
| 12 release | NOT_RUN — operator ceremony from a green V19 SHA (offline custody unchanged) | execution report §A |
| 6 VPSxxx | untouched (operator-only; runbook updated where affected) | — |

Standing rules honored: no target redefinition (§0.7 stays open/BLOCKED);
every live interaction this session was read-only (UAEG serial inventory);
LAB and REAL evidence strictly separated; no credentials in Git, reports or
logs; the V8 ingress stays the INTERMEDIATE data plane, honestly labeled.
