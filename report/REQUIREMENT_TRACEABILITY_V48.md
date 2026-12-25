# V48 Requirement Traceability

**Document ID:** SSC-V48-TRACE · **Date:** 2026-12-25 · **Baseline:** `main`
`44d42f8` (V47 closing; CI #51753032238 SUCCESS) · **Session class:**
independent verification cycle + watch re-probe (no production-code
change).

Series continuity: per-session register below the V47 entry
(`docs/v47/V47_REQUIREMENT_TRACEABILITY.md`). Statuses: PASS /
PASS_LAB / FAIL / NOT_VERIFIED / WATCH / OPERATOR — no silent waivers.

## Mandate rows (operator instruction 2026-12-25: "lanjutkan sampai
benar-benar selesai semua proses reverse engineering dan target dari
project ini")

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| V48-M1 | Audit the current state before acting (session-start baseline, register reconciliation) | PASS | `git` baseline `44d42f8` verified clean; full V47 package + research registers re-read; `V48` report §A |
| V48-M2 | Independently replicate the V47 session-identity findings (both client generations, reference + native) | PASS | `report/evidence/v48-independent-verification/` §1 (E1/E1i/E5/E6/E6c/E7/E8/E8b — all reproduced; zero unattributed TCP payload bytes ×2) |
| V48-M3 | Re-verify every reference pin from the official channels before use | PASS | bundle §preamble (4/4 sha256 byte-exact; stable channel still 2.11.5.2) |
| V48-M4 | Fresh watch cycle of every agent-observable reopen surface (D5/D6/CLI channel/server channel) | PASS | bundle §2 — ALL UNMET (CLI probes extended through 2.0.0) |
| V48-M5 | Independent audit of the Distribution-C NO-GO closure chain | PASS | `V48` report §D — all 8 links HOLD; verdict class preserved (mechanism-not-found, pinned-client-set-bound) |
| V48-M6 | Read-only fleet verification | PASS | bundle §3 — 3/3 nodes alive, parity banners, advertise 200 |
| V48-M7 | Full local R7 re-verification on HEAD (fresh toolchain) | PASS | bundle §4 — build/gofmt/vet/unit/race/e2e/parity/R15/NGP12/AUD38/E3/version/shell ALL PASS |
| V48-M8 | Preserve all constraints (zero-relay, client integrity, measurement integrity, frozen gates) | PASS | zero production-code change; zero fleet/DNS/registration mutation; all launches nonpublishing (`persisted=false` ×4); evaluator untouched (R15 rejections re-run HOLD) |
| V48-M9 | Documentation governance (additive register updates; no history rewrite) | PASS | V47 register addendum + CURRENT_STATE checkpoint + START_HERE entry 3u + this register |
| V48-M10 | Report gates honestly (R/G status with evidence; no fabricated success) | PASS | `V48` report §F |

## Gate rows (G1–G6 — unchanged from V47; this cycle only re-verified)

| Gate | Status | Note |
|---|---|---|
| G1 | PASS (V46/V47 basis; no new official-client incident; all four launches this cycle nonpublishing, `persisted=false`) | — |
| G2 | PASS (V47 basis; differential parity re-verified in the replication: E6c ≡ E7 byte-identical) | — |
| G3 | **FAIL** (Distribution C unachieved under current constraints — NO-GO re-audited; the attribution chain is replication-stable and ready) | evaluator floors unchanged |
| G4 | PASS (V46 basis; updater untouched this cycle) | — |
| G5 | PASS for `v1.6.0-beta.5` (V46 basis; no release this cycle — V47-Q1 remains operator-gated) | — |
| G6 | NOT_VERIFIED (operator sign-off) | — |

## Watch rows (refreshed this cycle)

| ID | Watch | V48 datum |
|---|---|---|
| D5 | client multi-server engine activation | keys absent (fresh capture, HK vantage) |
| D6 | http-download stage activation | keys absent |
| CLI channel | newer client | 1.3.1 … 2.0.0 → 403 all (register extended ×3 rows); 1.3.0.102 newest |
| server channel | newer OoklaServer | stable tarball byte-identical to pinned 2.11.5.2 |
| **W4 (NEW)** | dial address-consideration-limit knob (V40 static; D5-class surface) | absent (greps: `addressLimit`, `dialCandidates`, `maxAddresses`, `candidateCount`); UNMET, low prior |
| vantage delta | `loadedLatency` flags absent in HK capture vs same-day V47 capture | recorded; not a distribution surface (H-A8) |

## Non-claims

- No PASS claim is made for G3/G6/BETA_READY; no distribution mechanism
  was found; the NO-GO under current constraints stands.
- The fleet verification is read-only external reachability + banner
  class; the authenticated swarm-state reconciliation lane (V36/V37
  class) was not run (available on operator instruction).
- This cycle adds no code, no release, no deployment; the push of the
  V48 commits to GitHub requires the operator's channel (no credentials
  in the executing environment — noted for the operator).
