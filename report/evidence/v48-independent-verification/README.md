# V48 evidence — independent verification cycle (fresh environment #4)

**Session:** V48 (2026-12-25) · **Operator mandate:** "lanjutkan sampai
benar-benar selesai semua proses reverse engineering dan target dari
project ini" (continue until every reverse-engineering process and the
project target are truly complete) · **Scope:** independent replication of
the V47 session-identity finding chain, fresh watch re-probe of every
agent-observable reopen surface, read-only fleet verification, and full
local R7 re-verification on `main` HEAD `44d42f8` (V47 closing commit).

**Pinned artifacts (all four re-verified byte-exact in THIS environment
before use):**

| Artifact | Pin | Verified |
|---|---|---|
| Official CLI 1.3.0.102 tarball | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` | sha256 match (fresh download) |
| Official CLI 1.3.0.102 binary | `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f` | sha256 match; runs in this sandbox |
| Official CLI 1.2.0.84 tarball / binary | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` / `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` | sha256 match |
| OoklaServer stable-channel tarball | `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` | sha256 match — **stable channel still ships the pinned 2.11.5.2** (R-series reopen condition UNMET) |
| OoklaServer 2.11.5.2 binary | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` | sha256 match; banner `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` reproduced |

**Launch discipline (unchanged, P1 option (a) ratified 2026-12-25):**
every official-client launch ran sha256-pinned, unmodified, inside the
user+mount-namespace hosts-override instrument with
`results.speedtest.net` refused at loopback; `persisted=false` verified
from each client's own result JSON on every run (E1-capture, E1-fresh,
E8, E8b — all false). Zero published results. No relay. No client
modification. No host/DNS/registration/fleet mutation (fleet probes in
this bundle are passive HTTP GET only).

## 1. The independent replication (V47 chain reproduced in environment #4)

| V47 experiment | V48 replication | Result | Evidence |
|---|---|---|---|
| E1 (3-token hello identity) | `E1-capture-130/` + `E1-fresh-130/` | **REPRODUCED** — uuid argument == UPPERCASE(result id); JWT header `{RS256, ServerTokenDev-0, JWT}`, claims `aud: ookla-server`, `iss: ookla`, `exp−iat = 180 s`, `data.guid == uuid arg`; all 13 hello records carry the same session UUID | `E1-capture-130/analysis.json`, `E1-fresh-130/jwt-decode.json`, `attribution-A1.jsonl` |
| E1i (UDP uuid taxonomy + case) | same runs | **REPRODUCED** — unloaded channel carries the session UUID (UPPERCASE raw); loaded channels carry fresh per-channel UUIDs (2 observed); mock records `uuid_raw` (instrument artifact not repeated) | `E1-capture-130/analysis.json` (`udp_loss_uuids`) |
| E5 (reference registers + async retraction) | `E5-ref-session/` | **REPRODUCED** — pinned reference 2.11.5.2: `INITPLOSS → OK` at t=0 on the 3-token hello (session registered synchronously), `INITPLOSS → ERROR` from t=+5 s (async validation retracts; offline key-fetch failure class), `PING → PONG` throughout; M2/M4 2-token baselines OK | `E5-ref-session/v48-replication-probe5.json` |
| E6 (loss-registry case sensitivity) | `E6-ref-case/` | **REPRODUCED** — same-case announce+datagrams → full RECV/PLOSS service; cross-case → dropped (`PLOSS 0 0 0`, no RECV) | `E6-ref-case/v48-replication-probe6.json` |
| E6c (reference JWT parse boundary) | `E6c-ref-boundary/` | **REPRODUCED** — S1–S4 (non-JSON/empty/bad segments) → close, no reply; S5 (JSON header+claims, empty signature) → HELLO; S6/S7 (mutated/truncated signature) → HELLO; S8 (real fresh token) → HELLO | `E6c-ref-boundary/boundary-probe.json` |
| E7 (patched-native parity, same probes) | `E7-native-boundary/` | **REPRODUCED** — native daemon built from `main` HEAD: boundary matrix byte-identical to the reference (S1–S4 close; S5–S8 HELLO) | `E7-native-boundary/boundary-probe.json` |
| E8 (end-to-end attribution, 1.3.0.102) | `E8-native-130/` | **REPRODUCED** — EXIT=0 in 18.1 s; `persisted=false`; session UUID on all TCP payload events; **unattributed TCP payload bytes = 0** (63,227,768,868 B DL / 76,828,471,649 B UL attributed server-side; 4,385 events + 106 UDP loss events) | `E8-native-130/analysis.json`, `native-run/metrics.jsonl` |
| E8b (control, 1.2.0.84) | `E8b-native-120/` | **REPRODUCED** — EXIT=0 in 23.1 s; `persisted=false`; **unattributed TCP payload bytes = 0** (80,299,497,508 B DL / 80,999,452,616 B UL attributed) | `E8b-native-120/analysis.json` |

**Chain verdict:** every load-bearing V47 finding (H-A1..H-A6, H-A9) and
the V47 implementation claim (attribution closure) is **independently
reproduced** in a fourth fresh environment. The V47 evidence chain is
replication-stable.

## 2. Fresh watch re-probe (2026-12-25, this session) — ALL REOPEN CONDITIONS UNMET

| Surface | Probe | Result |
|---|---|---|
| D5 (multi-server engine keys) | fresh GET `cli.speedtest.net/api/cli/config` (`live-config-fresh-2026-12-25.json`, sha256 `4be4a85a…` after licenseKey sanitization per the V40 capture precedent) | `connectionStrategies` / `connectionStrategy` / `serverCount` / `firstServerIndex` / `reconnectionStrategy` / `serverHTTPFallback` — **ALL ABSENT** |
| D6 (http-download stage) | same capture | `testStage` subtree contains `latency` + `upload` only; no `http-download` / download-stage key — **ABSENT** |
| CLI channel | `install.speedtest.net/app/cli/ookla-speedtest-<v>-linux-x86_64.tgz` for 1.3.0/1.3.1/1.4.0/1.5.0/1.6.0/1.7.0/**1.7.1/1.8.0/2.0.0** (three new probe rows extending V40's register) | 1.3.0 → 200 (published, pinned digest matches); **1.3.1 → 403, 1.4.0 → 403, 1.5.0 → 403, 1.6.0 → 403, 1.7.0 → 403, 1.7.1 → 403, 1.8.0 → 403, 2.0.0 → 403** — 1.3.0.102 remains newest published |
| Server software channel | fresh download `install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz` | tarball sha256 == pinned `ce180aa3…` (byte-identical to the V20-era baseline) — **no new server protocol version** |
| `saveTestResultUrl` (AUD-44 nonpublishing basis) | same capture | PRESENT (unchanged) |

**Vantage note (recorded honestly):** this capture was taken from the
sandbox's egress (HK; `app.ispName: Alibaba`) while the V40/V47 captures
came from the operator's vantage. The `suite.*` engine subtree is
vantage-independent and matches the V47 capture **except** that the
`suite.global.loadedLatency.enableTcp/enableUdp` pair (present in the
V47 capture, same day) is **ABSENT in this capture**. Candidate
explanations (not distinguishable from one capture): vantage/bucket
dependent config or an Ookla-side default change. **Not a distribution
surface** (loaded channels dial the single pinned address — H-A8
rejected) and not acceptance-relevant; flagged so future watch
captures record both possibilities. Raw captures preserved:
`live-config-fresh-2026-12-25.json` here +
`v47-re-hello-differential/v47-live-config-2026-12-25.json` (V47).

## 3. Read-only fleet verification (2026-12-25, this session)

Passive HTTP GET only; no mutation of any kind.

| Node | Endpoint | Result |
|---|---|---|
| VPS-0 (Master Controller) | `http://speedtest.yapsidarussalam.or.id:8080/` | HTTP 200 (0.99 s) |
| VPS-0 advertise | `https://speedtest.yapsidarussalam.or.id:3902/` | HTTPS 200 |
| VPS-1 (official F-Node, Server ID 75239) | `http://speedtest.lumajangnetworks.my.id:8080/` + `/hi` | HTTP 200; banner `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| VPS-1 UDP port | TCP probe `:5060` | OPEN (port present) |
| VPS-1 advertise | `https://speedtest.lumajangnetworks.my.id:3902/` | HTTPS 200 |
| VPS-2 (Swarm member) | `http://kudus.an-group.my.id:8080/` + `/hi` | HTTP 200; banner `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| VPS-2 advertise | `https://kudus.an-group.my.id:3902/` | HTTPS 200 |

**Fleet verdict: all three nodes alive, parity banner uniform, advertise
endpoints serving.** (Depth note: this is an external read-only reachability
+ banner check, not the authenticated swarm-state reconciliation of the
V36/V37 class; that deeper lane remains available on operator instruction.)

## 4. Local R7 re-verification on `main` HEAD `44d42f8`

Executed with go1.23.4 in this sandbox (fresh toolchain, cold cache):

| Check | Result |
|---|---|
| `go build ./...` | PASS |
| `gofmt -l .` | clean |
| `go vet ./...` | PASS |
| `go test ./internal/... ./cmd/... -count=1` | ALL PASS (14 packages) |
| `go test … -race -count=1` | ALL PASS |
| `go test ./tests/e2e/` | PASS |
| `tests/config/parity.sh` | ALL PASS |
| `tests/v15/r15_regression.sh` (evaluator integrity) | ALL counterexample rejections HOLD |
| `tests/differential/test_ngp12_probe.py` | ALL PASS |
| `tests/differential/test_aud38.py` | OK (4 tests) |
| `tests/differential/test_e3_replay.py` | OK (3 tests) |
| VERSION == daemonVersion | coherent (`1.6.0-beta.5`) |
| `bash -n` over every `*.sh` in git | PASS |

## 5. What this cycle adds to the registers

1. **H-V48-W4 (NEW watch key, low prior, agent-added):** the V40 static
   finding that the 1.3.0.102 resolver walk is bounded by an
   **address-consideration limit defaulting to 1** (overridable via
   `ctx+0x98` when flag `ctx+0x9d` is set — dial-path knobs that could be
   live-config-fed like the D5 vocabulary) means a future live-config key
   raising that limit would let the dial machinery consider MULTIPLE
   addresses per family with HAPPY-EYEBALLS racing — a per-connection
   multi-address surface of exactly the D5 class. The watch discipline
   now also greps for address-limit-shaped keys (`addressLimit`,
   `dialCandidates`, `maxAddresses`, `candidateCount`) alongside the
   existing D5/D6 keys. Speculative by nature (STATIC-derived, no key
   observed); recorded so the next watch cycle knows to look.
2. The loadedLatency vantage delta (§2 above) — instrument/watch note.
3. Confirmation that the V47 instrument
   (`…/v47-re-hello-differential/lab-tools/`) runs unmodified in a
   fourth environment (it needed zero patches — only the
   `native-wrapper.sh` daemon path was parameterized for this sandbox).

## 6. Non-claims (explicit)

- This cycle **does not** change any acceptance gate, threshold, or
  evaluator rule. G3 remains FAIL; BETA_READY remains NO.
- This cycle **does not** claim Distribution C is achievable: no
  distribution mechanism was found; the NO-GO under current constraints
  is reconfirmed (see the V48 report for the independent audit of the
  closure chain).
- The fleet verification is read-only; no deployment, no release
  ceremony, no G6 sign-off, no operator decision was taken by this
  session (all remain with the operator per the V47 decision queue).
- No new node-side steering experiment was run (the closed families stay
  closed; the V47 register's "test next" list contains only the watch
  items and the operator-gated fleet row, both executed here to the
  extent an agent may).
