# V20 Compatibility Audit — Full Feature-by-Feature Status (Phase 3)

**Date:** 2026-12-14 · **Canonical matrix:** `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` (this report is the narrative + percentages; the matrix is the inventory of record)

## 1. The seven mandated answers

**1. What is already fully equivalent (contract-verified in the lab)?**
The complete native NetGauge line protocol as verified against the reference daemon (HI family, GETIP strictness, CAPABILITIES/SERVERID/UPTIME/PING, INITPLOSS/PLOSS, DOWNLOAD/UPLOAD byte accounting, QUIT, three-strikes, CRLF rules, UDP LOSS protocol + anti-spoof, all WebSocket quirks incl. the 43-B HELLO frame, raw UPLOAD frames, DOWNLOAD 0, frame-limit RST) and — after V20 — the complete production-verified web-client lane (UPLOAD_STATS JSON stream, /hello, /getip, /ping, /capabilities, /download?size=, /upload-stats 400, CORS reflection, CSP effective domains, keep-alive fixes), the transport surface (TCP/UDP independent listener lists, family gating, TLS floor/ALPN), and the configuration subset that the applicable profile exercises.

**2. What is only CLI-compatible?**
Nothing is *only* CLI-compatible anymore at the surface level: the plaintext-fallback profile serves both the CLI and the web client. What remains CLI-only is the *acceptance evidence*: official-client runs exist historically for the CLI profile (3/3 exit-0 + VPS-1 registration run) but NOT for the V20 SHA and not for the web-client lane (U-13/U-14).

**3. What is partially implemented?**
`http.maxHeadersSize` (parsed, transported, not enforced — official oversize behavior never differentially observed); `clientAuthToken` (shape-only JWT gate vs the official validator — vendor token infra); HTTP upload edge semantics (chunked body hold, urlencoded PHP-form accounting) implemented as documented deviations.

**4. What was intentionally excluded?**
Decommissioned upstream-reference subsystems (host registration/Host API, server-side metrics/error upload, traceroute, vendor auto-update) — vendor-controlled contracts, never faked (RULE 4). The encrypted-binary engine protocol (D-2 approved deviation — verified plaintext fallback). Manager/Ward internals replaced by the operational equivalent (systemd supervision).

**5. What is still unknown?**
`docs/research/rea/UNKNOWN_BEHAVIOR.md` U-01…U-16: internal daemon inventories, oversize-header behavior, expired-cert-on-load policy, D-10 scope, encrypted-engine details, all vendor contracts, and every NOT_RUN acceptance surface for the V20 SHA.

**6. What requires vendor authorization?**
Host registration and every server-side Ookla integration (U-07…U-11); certificate provisioning via host management. Operating registered host VPS-1 (ID 75239) remains the only sanctioned channel; the project's replacements are documented divergences.

**7. What prevents a 100% replacement claim?**
(1) No REA re-verification against the binary for the V20 SHA (blocked, documented). (2) No differential campaign (reference daemon vs V20 daemon). (3) No official-client acceptance runs for the V20 SHA (CLI or web). (4) Ten registered deviations awaiting operator ratification (NGP-14, NGP-31, HEP-13, HEP-30, HEP-32, HEP-33, CFG-05, CFG-19, TLS-10, LIF-02/03/04/08 class). (5) External integrations blocked by vendor contracts (TLS-11, EXT-01..06).

## 2. Coverage percentages (computed from the matrix inventory)

Counting script and raw counts: `report/2026-12-14-v20-execution.md` §percentages (same numbers).

| Dimension | Verified (PASS_LAB/PASS_OFFICIAL_CLIENT) | Approved/registered deviations | Applicable rows | Verified % |
|---|---|---|---|---|
| Native protocol (NGP-01..32 applicable) | 26 | 2 (NGP-14, NGP-31) + 1 approved N/I (NGP-20) | 29 | **89.7%** (26/29) |
| HTTP surface (HEP-01..33 applicable) | 26 | 5 (HEP-13, 30, 32, 33 + HEP-34 EXT excluded) + 1 INVESTIGATION (HEP-31) | 32 | **81.3%** (26/32) |
| TLS (TLS-01..10 applicable) | 8 | 1 (TLS-10) + 1 BLOCKED (TLS-11) | 10 | **80.0%** (8/10) |
| Transport (TRN-01..09) | 8 | 1 (TRN-05) | 9 | **88.9%** |
| Configuration (CFG-01..28 applicable property rows) | 18 | 3 (CFG-05, CFG-19, CFG-31) + 1 INVESTIGATION (CFG-17) | 22 | **81.8%** |
| Lifecycle (LIF-01..08 applicable) | 4 | 4 (LIF-02/03/04/08) | 8 | **50.0%** |
| **Overall binary behavioral coverage (applicable rows)** | **90** | **16 registered** | **110** | **81.8%** |

Row exclusion rule: UPSTREAM REFERENCE ONLY / N/A by design / EXT rows are out of the applicable denominator but listed in full in the matrix (CFG-09/13/20/24/25/26/27/28/29/30/32, NGP-33, HEP-34, LIF-07/09/10, EXT-*). External integrations are tracked as BLOCKED, not counted.

**Official-client interoperability (current SHA): 0% acceptance evidence — NOT_RUN (U-13/U-14). Historical evidence covers the same surface for the TS implementation and pre-V20 profiles.**
**Operational/lifecycle compatibility: 50%** (deviations are the documented systemd-vs-Manager/Ward class — operator ratification pending).
**Swarm control-plane completion: unchanged from V19 (DEVELOPMENT_READY; control plane implemented + PASS_LAB, scale lab met).**
**Zero-relay physical acceptance: 0% — BLOCKED (fabric assets; live-proven).**
**Production readiness: NOT DETERMINED — gated on the above (VPSxxx ceremony is the operator's).**

## 3. Prioritized remediation list (post-V20)

1. **P0** — differential campaign (reference daemon vs V20 daemon, all matrix rows) — needs artifact + lab.
2. **P0** — official-client acceptance battery for the V20 SHA (CLI + web client + Host Tester).
3. **P1** — operator ratification of the 16 registered deviations (or remediation orders per row).
4. **P1** — encrypted-binary engine protocol (NGP-20): implement or formally accept the fallback-only posture (requires vendor protocol research; currently BLOCKED).
5. **P2** — chunked upload hold + PHP-form accounting (HEP-30/33) and 307 keep-alive (HEP-32) if differential evidence shows client-visible impact.
6. **P2** — maxHeadersSize enforcement after U-02 is differentially observed.
7. **P2** — openFileLimit/rlimit handling or documented systemd equivalence ratification (LIF-08).
8. **P3** — fabric assets decision (Objective B; unchanged from V19 decision package).
