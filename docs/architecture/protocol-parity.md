> **BINDING OPERATOR CORRECTION — 2026-12-09:** This document is subordinate to the operator-approved architecture amendment at docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any older description of VPS-1 as external/static/read-only, Controller typed-maintenance-only, per-node manual approval, optional Guest, or permanent standalone membership is superseded. Install + explicit acceptance automatically joins every project installation; Controller has full root-equivalent remote administration authority over accepted members; VPS-0 and VPS-1 are both native members; VPS-1 provisions shared Guest Discovery; VPS-2 and later installs auto-join. The data-plane acceptance target is one unmodified official client session to VPS-1's registered endpoint with direct actual DL and UL contribution from multiple physical nodes and no mandatory single-node transit relay. Do not confuse historical V8 ingress relay or namespace labs with final physical acceptance. See the amendment for complete binding semantics.

---

# Protocol parity — verified semantics and known gaps

Upstream reference pinned at smahud/SpeedtestServer v1.7.0 @ `1a7629f`
(reverse-engineered TypeScript daemon, validated against the official CLI).
This file records what the Go port implements byte-exactly and every
intentional deviation. (The "evidence/tests.md" reference in the original
draft pointed to the private execution workspace; the in-repo evidence
trail is docs/research/test-evidence.md.)

## Implemented (locked by tests — see evidence/tests.md)

NetGauge TCP (one line = ASCII + \n):
- `HI` → `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d`; `HI <uuid>` registers the session; bad arg → ERROR (not a strike); 3+ tokens → close silently.
- `GETIP` (strict) → `YOURIP <ip>` (IPv4-mapped prefix stripped); malformed GETIP mutes.
- `CAPABILITIES` → `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS`.
- `SERVERID` → `SERVERID <instance-uuid>`; `UPTIME` → `UPTIME <s>`.
- `PING <arg>` → `PONG <epoch-ms>`; bare PING → ERROR.
- `INITPLOSS` → `OK` (touches session); `PLOSS` → `PLOSS <count> <dupes> <maxseq>` (latest session); `UPLOAD_STATS` → ERROR (daemon parity).
- `DOWNLOAD <n>` → exactly n bytes: `"DOWNLOAD "` prefix truncated to fit, pool bytes, trailing `\n`; invalid n → ERROR.
- `UPLOAD <n> [ms] [c]` → consumes n bytes inclusive of the command line, replies `OK <n> <epoch-ms>`; `n < lineLen` → ERROR; non-numeric → ignored silently.
- `QUIT` → close. Unknown/encrypted-binary → ERROR. One trailing `\r` stripped. Three cumulative ERRORs → close. Line cap 1 MiB.

UDP loss: `LOSS <timer> <seq> <uuid>` counted no-reply; `LOSS ... <clientTimer>` → `RECV <seq> <clientTimer> [<count> <seq> <dupes>]`; anti-spoof (per-IP session ownership); bounds 2048 global / 64 per-IP; GC 5 min.

Multiplexer per port: first byte 0x16 + TLS → TLS-wrapped NetGauge; HTTP method prefix → HTTP; else plaintext NetGauge.

HTTP parity: `/hi` → `hello <version>\n`; `/latency.txt`, `/speedtest/latency.txt` → `test=test\n`; `/` → OoklaServer HTML; `crossdomain.xml`; `upload`/`upload.php` POST → `size=<n>\n` (OPTIONS 200; >512 MiB 413); `randomNxN.jpg` deterministic sizes; security headers (Cache-Control no-store, nosniff, DENY, HSTS, CSP); 404 no-body close; missing Host → minimal 500.

## Intentional deviations (rationale)

| # | Deviation | Why |
|---|---|---|
| 1 | DOWNLOAD capped at 0x7fffffff and refuses beyond | reference implementation refusal; upstream daemon streams unbounded — bounded memory is a safety invariant |
| 2 | 307 host-redirect + per-UA filter not ported | part of the legacy hybrid edge-offload surface; irrelevant to native CLI parity (CLI sends 0 HTTP requests) |
| 3 | WS/WSS NetGauge on `/ws` NOT yet ported *(historical V1-era row — WS/WSS framing CLOSED 2026-11-28, see "Known gaps")* | used by web SDK clients, not the official CLI |

## Known gaps (not claimed) — updated 2026-12-07 (V9 audit)

- WS/WSS framing: CLOSED 2026-11-28 (v0.3.1-era `internal/native/ws.go` +
  `ws_test.go`: one-command-per-frame, bare-frame commands, QUIT→ERROR,
  5 MiB frame guard). The deviation-table entry above is retained as
  history of the initial port state.
- TLS-wrapped NetGauge: CLOSED with the SAN/host-check integration suite
  (`internal/native/tls_test.go`, TestNetGaugeInTLS) plus the live VPS-1
  verification (2026-11-28, P1b).
- Official-CLI live verification: CLOSED with multiple recorded campaigns
  (2026-11-28 P1a sandbox+VPS-1 EXIT=0 x2/x3; V6 beta.2 campaign; V7b
  VPS-1 9/9 servers EXIT=0; V8 distributed live runs 2026-12-07 —
  report/2026-12-07-v9-execution.md). Evidence trail:
  docs/research/test-evidence.md (2026-11-27/28 sections).
