# V20 Initial Audit — Repository Baseline (Phase 0)

**Date:** 2026-12-14 · **Mandate:** V20 (full OoklaServer binary behavioral replacement) · **Audit SHA at session start:** `main @ 2a5cf91c0f54949fbeae7eff9e6fb147de849ec7`

## 1. Repository state

| Item | Finding |
|---|---|
| Default branch | `main` (only branch; no outstanding feature branches — `git ls-remote --heads` returns exactly `main`) |
| HEAD | `2a5cf91` "docs: V19 close-out — final CI-green SHA recorded (4610c9c, 4/4)…" — exactly the V19-audited baseline; NO commits since V19 close-out |
| Working tree | clean |
| Tags | `v1.3.0` … `v1.6.0-beta.1` (latest `v1.6.0-beta.1` = `151f540`, GitHub release id 480364440, signer keypair #6) |
| VERSION | `1.6.0-beta.1`; `daemonVersion` (`cmd/speedtestserver/main.go:~1430`) = `1.6.0-beta.1` — coherent |
| CI at HEAD | **4/4 GREEN** via check-runs API: `build-test`, `scale-lab`, `v15-lab`, `v9-lab` (all `completed/success`) |
| Commits since V19 baseline | none (session start == baseline) |

## 2. Release / installer pin verification (exact bytes)

| Pin | Location | Value at HEAD | Status at HEAD |
|---|---|---|---|
| `RELEASE_TAG` | `install-controller.sh:37`, `install-node.sh:37`, `install-core.sh:~190` | `v1.6.0-beta.1` | OK (tag exists) |
| `CORE_SHA256` | both launchers line 38 | `483958538fe92571872b393f798dbc29ebdf3bc0edf34098b4db6ff1541aca6e` | **BROKEN** — matches neither the tag's core (`86f21fa9…`, verified `git show v1.6.0-beta.1:installer/install-core.sh \| sha256sum`) nor HEAD's core (`c9087cde…`). It matches `d7397e5`'s core (post-tag commit that ran `release-pin.sh` mid-development). Net effect: the HEAD one-command install path fetches the TAG's core and fails the pin comparison — exit 12 (fail closed). |
| `UPDATER_SHA256` | `install-core.sh` | unchanged at tag and HEAD | OK |
| `RELEASE_ANCHOR_PEM` | `install-core.sh` | = `templates/release.pub` | OK |
| reference props pin | `tests/config/parity.sh` | `97927b69…` | OK (verified against the file) |

**V20 remediation applied:** launcher pins restored to the tag-consistent `86f21fa9…` (the live release's core); regression test T6p added; the next release ceremony re-runs `tools/release-pin.sh` at its release-prep commit.

## 3. V19 findings verification (independent, verbatim code level)

All six audit findings independently CONFIRMED at HEAD (verbatim quotes in `report/2026-12-14-v20-execution.md` §A):

1. **render non-atomicity** — `render_env_from_template` wrote the destination directly via `open(dest,"w")`, mode 0644 during render→verify→chmod window, crash-unsafe. HOLDS.
2. **TLS private-key permissions** — preflight readability checks ran as root only; the daemon runs as `speedtestserver(-node)`; runtime silently downgrades to self-signed on unreadable keys. HOLDS.
3. **TLS SAN validation** — no hostname-vs-SAN check anywhere (SANs only fed the Host allowlist). HOLDS.
4. **properties parser duplicates** — `p.Raw[k] = v` silently last-wins duplicate active keys (only `.env` parsing failed closed). HOLDS.
5. **TCP/UDP port independence** — `portList = props.TCPPorts`; single `Ports` list drove both TCP and UDP binds; `udpPorts` was dead configuration (echoed in the startup log only). HOLDS.
6. **release handoff** — the pin incoherence above. HOLDS.

## 4. Additional V20 audit discoveries (beyond the V19 findings)

| ID | Finding | Severity |
|---|---|---|
| A-1 | **CORS Origin reflection entirely missing** in the Go HTTP surface — the official web client REQUIRES it (production-verified). The web-client XHR/WSS lane could never complete. | High (parity) |
| A-2 | CSP `connect-src` always `*` (setEffectiveCSP never called); 404 carried a placeholder `connect-src no-conn` value | High (parity) |
| A-3 | Missing verified web-client endpoints: `/hello`, `/getip`, `/ping`, `/capabilities`, `/download?size=`, `/upload-stats` (400) | High (parity) |
| A-4 | `UPLOAD_STATS <dur> <int> [<idx>]` JSON stream not implemented (argless ERROR only) — web-client remote upload measurement broken | High (parity) |
| A-5 | WS raw `UPLOAD `-prefixed frames parsed as the CLI size-command (would ERROR) | High (parity) |
| A-6 | `DOWNLOAD 0` over WS answered `\n` (official: ERROR); WS DOWNLOAD payload written unframed | Medium (parity) |
| A-7 | WS HELLO frame carried a trailing newline (44 B) — official is 43 B without | Medium (parity) |
| A-8 | `GET /` always `Connection: Close` (wrong argument passed to the response writer — hard-coded bug) | Medium (parity) |
| A-9 | upload.php full-body reply always closed (official honors keep-alive) | Medium (parity) |
| A-10 | `OoklaServer.websocket.frameSizeLimitBytes` hard-coded (silent ignore of configured values) | Medium (config) |
| A-11 | `ipTracking.gcIntervalMinutes` parsed but GC never scheduled in production | Low (operational) |
| A-12 | `useIPv4`/`useIPv6`/`addresses` not parsed at all (silent) | Medium (config) |
| A-13 | `effectiveDomains` wildcard collapse semantics missing (list with `*` + defaults appended) | Low (parity) |
| A-14 | chunked upload.php body answered normally (official holds until timeout); urlencoded PHP-form accounting formula not implemented | Registered deviation (kept, documented) |

## 5. Environment statement

- REA skill not installed; reference binary absent → REA investigation BLOCKED (documented, no claims).
- Historical repo (`smahud/SpeedtestServer` @ master `05bc776…`, pinned reference v1.7.0) fully readable — used as evidence source, not copied.
- All four repositories (`SpeedtestServerSwarm`, `SpeedtestServer`, `uaeg`, `morluto/rea`) cloned read-only for analysis; no live VPS/Cloudflare/DNS access performed or required by this mandate.
