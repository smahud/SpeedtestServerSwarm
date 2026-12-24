# Official-Client 1.3.0 Delta and the Distribution-Methods Register (D-series)

**Status:** RESEARCH REGISTER (session V38, 2026-12-24; operator mandate:
"lanjutkan reverse engineering pada client speedtest official — cari cara
yang memungkinkan dilakukan oleh project SpeedtestServerSwarm agar bisa
menangani distribusi payload secara cerdas oleh semua member swarm-nya …
jangan terpaku pada 1 metode … masih di batas koridor yang diizinkan
oleh batasan project ini").
**Position in the document hierarchy:** additive research below the closed
registers; it re-opens NOTHING by itself. The R1–R5 referral register stays
CLOSED (TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS for the tested
combination); the 2026-12-23 HTTP302 verdict stands; CONTRACT/Constitution
invariants are untouched. Every method below is mapped to the corridor that
governs it, with fresh evidence labels (STATIC-OBSERVED / RUNTIME-OBSERVED /
NOT-TESTED / WITHDRAWN).
**Pins:** official CLI `1.2.0.84` (`31f1124c…`) and `1.3.0.102`
(`84645c4e…`), OoklaServer `2.11.5.2` (`f19e5ed2…`) — all re-verified this
session. Evidence: [report/evidence/v38-client-delta/](../../report/evidence/v38-client-delta/)
· execution record: [report/2026-12-24-v38-client-1.3.0-delta-and-methods.md](../../report/2026-12-24-v38-client-1.3.0-delta-and-methods.md).

## 1. What is new since the last register closure

1. **Current client version re-tested at the completion level (RUNTIME).**
   Two genuine sessions against the registered endpoint 75239 (live
   v1.6.0-beta.2 fleet): 1.3.0.102 EXIT=0 (first recorded completion with
   the current client) and 1.2.0.84 EXIT=0 (control). Flow model identical:
   42/43 TCP flows, peak 34 ESTAB, upload re-burst 6–7; single-address
   pinning held on 1.3.0 under single-A DNS. Partly discharges the closed
   register's scope caveat ("re-test against the current target client
   version is mandatory"). Procedure class + AUD-44 qualification:
   evidence/live-runs-2026-12-24.md §2 (operator ratification requested).
2. **Static 1.3.0 delta (STATIC-OBSERVED, fresh):** the multi-server
   engine's config vocabulary EXPANDED (per-stage `reconnectionStrategy`,
   `firstServerIndex`, `serverCount`, `connectionStrategy`); a distinct
   **`http-download` stage type** exists in the 1.3.0 stage model
   (`StageDownloadHttp`/`HttpEventHandler` classes; legacy HTTP endpoints
   already served in daemon parity); the DNS/connection path was REWORKED
   (`DnsQueryRecorder`, HAPPY_EYEBALLS strings, AAAA-fix changelog) —
   hence the S-series behaviors (B3–B6) are only 1.2.0-verified and the
   behavioral re-test (X3) is owed. Full detail:
   evidence/static-1.3.0-delta-2026-12-24.md.
3. **Cross-geo explicit selection is available to the operator's own test
   procedures (RUNTIME):** the live config API honors
   `serverhost=<registered-fqdn>` from any vantage, returning exactly that
   server — `-o` works for 75239 even where the geo-list would not include
   it. Operational knowledge for the genuine-test lane (V22 class); never a
   distribution mechanism by itself.
4. **Environment limitation recorded honestly:** the V38 sandbox's network
   policy intercepts ALL local TCP (proxy-completes-then-RSTs local
   listeners; repro included), so the mock-node S/X-series could not run
   there. The complete harness is delivered ready-to-run on an authorized
   lab (evidence/lab-tools/) — no negative or positive behavioral claim is
   made from this sandbox about multi-A behavior on 1.3.0.

## 2. The Distribution-Methods Register (the mandate's question)

"Intelligent payload distribution by all swarm members" resolves, inside the
corridor, into: (a) methods that work TODAY with verified client behavior,
(b) surfaces that are REAL in the client but currently unreachable from the
server (watch/reopen conditions — exactly the register's recorded reopen
class), and (c) methods that are OUT of the corridor (kept listed so nobody
re-proposes them).

### Tier 1 — Valid today (server-side only; verified client behavior)

| ID | Method | Basis | Status / corridor notes |
|---|---|---|---|
| **D1** | **Population distribution via client-native latency selection across individually registered nodes.** Each swarm member registers as its own Ookla server (own ID + hostname); auto-selecting clients pick the genuinely-lowest-PONG server (B2/E5/E5b). Traffic distributes across members geographically/per-RTT with zero manipulation. | B2 (verified) | VALID. The ONLY selection metric is PONG latency. **Artificial selection delay is BANNED** (V34 §2 / AUD-35 removed `pongsteer.go`); distribution comes from real latency differences and node placement. Per-node Ookla hosting approval is the operator/third-party gate; registered hosts must keep the official port set (V19 port policy). This is per-USER distribution — it does NOT satisfy §0.7 (per-session) and is never claimed to. |
| **D2** | **Selection-level failover for auto-selecting clients.** Dead/unhealthy top candidate → next candidate (B11/E1). | B11 (verified) | VALID. Requires D1 (multiple registered entries). Complements D4. |
| **D3** | **Connect-time address failover via multi-A on the registered hostname.** Operator chooses to publish multiple A records under one registered hostname; a node that REFUSES (RST) is skipped and the client completes on the next record (B5/S3, 3/3 on 1.2.0). | B5/S3 (1.2.0) | VALID as an AVAILABILITY property; never a per-session split (B4). Operator DNS decision (V31 recorded it as operator-pending). **1.3.0 re-test owed (X3)** — resolution path reworked. |
| **D4** | **Fail-fast node supervision.** An unhealthy node must close its listener (RST), never mute (B6/S4: blackhole = abort, no failover). | B6 (verified) | **IMPLEMENTED in the product** (V33: `Suspend`/`Resume` listener supervision, `StartSuspended`, AUD-32/33 hardening). The enabling primitive for D2/D3. |

### Tier 2 — Real in the client, currently server-unreachable (watch/reopen)

| ID | Surface | Evidence | Watch condition / preparation |
|---|---|---|---|
| **D5** | **Native multi-server engine** (`connectionStrategies: round-robin(skip, numServers=10)`, scopes initial/scaled/reconnect). Exists in BOTH pinned versions (identical strategy RTTI). DOWNLOAD-only distribution when forced; UPLOAD stays 100% primary (E6h/E6i). OFF by default; reachable only through the client's own live config. | RE-1..RE-4, E6a..E6i, B12; 2026-12-23 §4(b); V38 fresh RTTI re-diff | **NEW (V38 STATIC):** the knob vocabulary EXPANDED in 1.3.0 — per-stage `reconnectionStrategy`, `firstServerIndex`, `serverCount`, `connectionStrategy` (serializer-verified) — active Ookla-side engineering on exactly this machinery. Cannot be activated by the swarm (B12; V30 §5 forbids client modification). PREPARATION: implement D1 (individual registration) so that ANY future Ookla-side activation instantly turns swarm members into the round-robin's server set (per-session multi-node DOWNLOAD at that moment); extend the `ookla-url-database.json` check discipline to LIVE-CONFIG SCHEMA (watch for `connectionStrategies`/`serverCount`/`http-download`/`serverHTTPFallback` keys and for CLI releases > 1.3.0.102). |
| **D6** | **`http-download` stage lane (1.3.0).** A first-class testStage type in the 1.3.0 stage model (stage-name switch: latency=2, http-download=3, download=4, upload=5, packet-loss=8; `StageDownloadHttp` + `HttpEventHandler` classes; endpoints `latency.txt` / `random*.jpg` / `upload.php` — the legacy surface the daemon already serves in parity). | V38 STATIC (fresh) | Activation is client-config-side (the lane-selection branch keys on the config-produced stage type). If Ookla ships the stage in live config, the download measurement moves to the HTTP lane where multi-origin semantics at least become conceivable: redirect-following on that lane is UNKNOWN (no `Location` handling observed in the suite's own client; curl's redirect engine serves only the control plane — consistent with the 2026-12-23 §4(a) finding). 302-on-upload is structurally method-breaking (2026-12-23 row 9); 307's historical Direct Edge precedent is REMOVED from the product (F01) and must not be revived without explicit operator authorization. Decisive experiment X5 pre-designed (lab-tools/README). |
| **D7** | **MPTCP.** Rejected for the Linux CLI (plain TCP; forcing client-side adoption = client-environment tampering). **NEW lead:** 1.3.0's macOS build switched to a native Apple networking socket implementation (changelog) — Apple platforms expose MPTCP; whether Ookla's Apple builds use it is UNKNOWN. | R2 (register), V38 changelog/static | Platform test X6 (operator-gated, needs a device). Low prior probability; cheap to check; zero product impact. |
| **D8** | **Web-client steering properties.** The web lane is real and already served in parity (U-14 CLOSED at code level, V24: two genuine web sessions). Browser-side steering properties (per-connection address rotation under multi-A, WS-upgrade behavior on non-101) are NOT-TESTED and the web client is NOT the acceptance target. | U-14 (V24), 2026-12-23 rows 8–11 | OPEN-NONACCEPTANCE. Secondary surface; browser-based experiments possible later only if the operator expands scope. |

### Tier 3 — Out of corridor (do not re-propose)

| Class | Governing decision |
|---|---|
| Any relay/proxy/tunnel/splice/kernel-forward making a member a payload transit (incl. "half-duplex" variants) | V30 §14–15; F01 (relay keys CONFIG_INVALID; Direct Edge removed) |
| Provider fabric: BGP/anycast/shared VIP/pass-through L4/NOC steering | V30 §2 (out of scope as a production path) |
| Client modification / custom or patched clients / synthetic results | CONTRACT §0.1; V30 §5 |
| Client-environment tampering for isolated/candidate testing (hosts/DNS/config interception) | V34 §2; AUD-44 |
| Artificial selection delay (PONG steering) | V34 §2; AUD-35 (feature removed) |
| Result manipulation of any kind; misattributed or misleading published results | CONTRACT §0.1; AUD-44 incident |
| DNS round-robin as a per-session split | B4 (refuted on the wire); Constitution §7.5 |

## 3. The X-series (owed experiments; harness delivered)

Ordered by acceptance relevance; designs in
[evidence/lab-tools/README.md](../evidence/v38-client-delta/lab-tools/README.md):

- **X1 mid-session listener-refusal under multi-A** — THE open behavioral
  question (is S3's failover a per-DIAL property?). If YES: loaded nodes can
  RST new connections and the client lands on the next member — a
  capacity-aware, zero-relay, per-connection steering primitive built purely
  from the client's own failover semantics. If NO: B7's same-server bound is
  confirmed and fail-fast (V33) remains the only refusal consumer.
- **X2 single-A mid-session refusal** — retry-budget/abort bound on 1.3.0.
- **X3 S1–S4 re-run on 1.3.0.102** — mandated by the DNS-path rework
  (pin-first / order-flip / refused-failover / blackhole-abort + AAAA/dual-stack
  variant).
- **X5 http-download lane effects** — blocked on Ookla config activation.
- **X6 macOS Apple-socket probe** — operator-gated.

All X-series runs on an authorized lab only; procedure class (namespace
hosts-override instrument for mock-node scenarios) pending operator
ratification under AUD-44 — see live-runs-2026-12-24.md §2.

## 4. Non-claims (explicit)

- No reopening of R1–R5/AUD-03/AUD-43 is claimed; every closed verdict stands.
- The two live runs change NO acceptance gate (G1–G6 unchanged;
  BETA_READY=NO, VPSxxx LOCKED).
- No product code, host, DNS, Cloudflare, registration, fleet, or evaluator
  change was made in this session; no UAEG endpoint was touched.
- The D-series register makes no per-session §0.7 claim: Tier 1 is per-user/
  availability distribution; §0.7 remains OPEN exactly as recorded.
