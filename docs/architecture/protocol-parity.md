# Protocol parity — verified semantics and known gaps

Upstream reference pinned at smahud/SpeedtestServer v1.7.0 @ `1a7629f`
(reverse-engineered TypeScript daemon, validated against the official CLI).
This file records what the Go port implements byte-exactly and every
intentional deviation.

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
| 3 | WS/WSS NetGauge on `/ws` NOT yet ported | used by web SDK clients, not the official CLI; scheduled next milestone (see gaps) |

## Known gaps (not claimed)

- WS/WSS framing (upstream: first-command-per-frame, HELLO without trailing \n, QUIT→ERROR, 5 MiB frame guard).
- TLS-wrapped NetGauge has no integration test with a real certificate yet.
- Official-CLI live re-verification against this Go daemon: NOT RUN (sandboxed; run the authorized lab battery on VPS-0 before any hosting claim).
