# REQUIREMENT TRACEABILITY — V21 (differential campaign)

**Document ID:** SSC-TRACE-V21 · **Date:** 2026-12-15
**Predecessor:** [REQUIREMENT_TRACEABILITY_V20.md](REQUIREMENT_TRACEABILITY_V20.md) — the V20 gates and their outcomes stand unchanged; this sheet records the V21 session only.

## 1. V21 gate dispositions

| Gate | Source | Verdict | Evidence |
|---|---|---|---|
| Differential campaign: reference daemon vs Go daemon under equivalent stimuli (U-12) | V20 close-out blocker list item 1; V20 compatibility-audit P0 #1 | **DONE — CLOSED** | `report/2026-12-15-v21-differential.md` §1–§3. Pinned reference `f19e5ed2…` verified on the VPS-2 lab; 2.11.7 live reference probed read-only; identical probe harnesses both sides; 96-battery + 59 refinement probes |
| Divergence remediation (21 findings, D-1..D-21) | the campaign's own findings | **DONE** for all remediable rows: 18 code fixes (INITPLOSS gate, cert-gated host validation, 307 keep-alive, WS framing ×3, WS single-frame download, UPLOAD_STATS both lanes, per-header-value 8192 + 400 shape, cert-gated HSTS/CSP + dynamic max-age, structural JWT, HEAD-404 keep-alive, HTTP/1.0 echo, chunked hold, no-ALPN, v1/SHA-1 fallback cert) + 1 matrix correction (HEP-33 dissolved) + 2 deviations confirmed/retained (NGP-14, NGP-31) | same report §2 table; regression tests `internal/native/v21_differential_test.go`, `internal/httpapi/v21_differential_test.go` + the updated V20 suites |
| Post-remediation closed loop | campaign discipline | **DONE** — MATCH 85/96, all 11 remaining diffs accounted (7 comparator artifacts, 2×NGP-14, 1×NGP-31, 1 timing) | `report/2026-12-15-v21-differential.md` §3; probe JSON in the campaign workspace |
| U-02 (maxHeadersSize overflow semantics) | UNKNOWN register | **RESOLVED** — per-header-value 8192, minimal 47-B 400, key INERT upstream | report §2 D-9; `TestMaxHeadersPerHeaderValue` |
| U-04 (UDP session registration exactness) | UNKNOWN register | **RESOLVED** — official silent; auto-register kept as registered deviation NGP-31 | report §2 D-18; `UDP-02` probe rows |
| U-06 (307 keep-alive scope) | UNKNOWN register | **RESOLVED** — 307 Keep-Alive + continues serving; D-10 closed | report §2 D-3; `TestHostMismatch307KeepsServing` |
| Local gate matrix | standing CI contract | **ALL PASS** — gofmt, vet, unit (incl. new differential tests), e2e battery, race, crossbuild amd64/arm64, config parity, installer+updater lab | session log; CI must confirm on push |
| Matrix + register + state docs updated | standing discipline | **DONE** — SSC-ARCH-COMPAT-V21, SSC-REA-UNKNOWN-V21, SSC-OPS-CONFIG-REF CFG-17 note, CURRENT_STATE V21 checkpoint, README V21 entry | the committed files |

## 2. Still open (unchanged posture, honest record)

| Item | Owner | Blocker |
|---|---|---|
| Official-client acceptance for the V21 build (U-13/U-14: CLI + web client; U-15 Host Tester) | operator ceremony | the live fleet still runs v1.6.0-beta.1; needs the V21 release + deployment (or an operator-authorized lab endpoint) |
| U-03 expired-cert-on-load | lab | an expired-pair lab run |
| U-01/U-05 (internal inventory; encrypted engine NGP-20) | REA + vendor | deep binary RE in an authorized environment |
| Operator ratification of the remaining registered deviations (NGP-14, NGP-31, HEP-09-content, HEP-13, CFG-05, CFG-17-inert-key, CFG-19, TLS-1.3-cipher-order, WS-DOWNLOAD >16 MiB, LIF-02/03/04/08) | operator | decision |
| Zero-relay fabric (U-16, Objective B) | operator | network assets (unchanged decision package) |
| Release ceremony for the V21 tree (re-run `tools/release-pin.sh`, tag) | operator | V20 addendum §3 excluded releases from that session; the V21 tree is release-ready pending the ceremony |

## 3. Verdict line

The V21 differential campaign CLOSED the V20 P0 gap (U-12): the remediated
daemon is differentially equivalent to the pinned reference across the full
probed surface — **PASS_DIFF applied to 56 matrix rows**, three UNKNOWNs
resolved, one registered deviation dissolved (HEP-33), two closed
(HEP-30/HEP-32), and zero unexplained differences remain. The 100%
replacement objective's remaining open items are exactly: official-client
acceptance runs against this build, the U-03 lab, the encrypted engine, the
operator's deviation ratifications, and the vendor-blocked rows.
