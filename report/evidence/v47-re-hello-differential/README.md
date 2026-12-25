# V47 evidence — reference client-auth hello differential + TCP-path session attribution closure

**Session:** V47 (2026-12-25) · **Scope:** MASTER PROMPT V47 PART 4.3/4.4
(session identity deep analysis), PART 5 (experimental program), PART 8
(G3 attribution) · **Pinned artifacts:** official CLI `1.3.0.102`
(`84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`) and
`1.2.0.84` (`31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`);
reference OoklaServer `2.11.5.2` (`f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`,
banner `2026-06-04.1737.7d0993d`); patched native daemon built from the
V47 working tree.

**Launch discipline:** every official-client launch in this bundle used the
P1 option (a) instrument (user+mount-namespace-private `/etc/hosts`,
results.speedtest.net refused at loopback) — `persisted=false` verified
from each client's own result JSON. Zero published results. No client
modification. No relay. The JWTs on file are expired (≤180 s lifetime,
all capture times precede their `exp`) and were minted for this lab
vantage only.

## The finding chain (each row is reproducible from this directory)

| # | Question | Result | Evidence |
|---|---|---|---|
| E1 | What does the official CLI 1.3.0.102 actually send in the 3-token hello `HI <uuid> <JWT>`? | The uuid argument IS the client session UUID — the UPPERCASE form of the result id; the JWT (RS256, kid `ServerTokenDev-0`, iss `ookla`, aud `ookla-server`, exp=iat+180 s) carries `data.guid` = the SAME session UUID plus app/version/deviceId/model/ip/ua claims. The 2-token `HI <uuid>` of 1.2.0.84 carries the same UPPERCASE session UUID. | `E1b-fullhello-130/` (full capture: uuid arg + JWT + raw line), `E1i-fullhello-130/` (RAW wire case of UDP uuids) |
| E1i | What is the wire case of the UDP LOSS uuids? | ALL UPPERCASE (loaded and unloaded channels alike). The V45/V46 mock lowercased `parts[3]` before recording — an instrument artifact; the historical "lowercase udp uuid" appearance in the record is an artifact of the mock, corrected by the V47 instrument (`uuid_raw` field). | `E1i-fullhello-130/attribution-A1.jsonl` (`uuid_raw`) |
| E1 taxonomy | Which UUIDs travel a session? | The session UUID (== result id, UPPERCASE on the wire) on the unloaded loss channel AND as the 3-token hello uuid argument; fresh per-channel UUIDs (UPPERCASE) on each loaded-latency channel. Three UUIDs observed per session. | `E1i-*/analysis.json` (`session_identity`) |
| E2/E2b | Does the reference register a session from the 3-token client-auth hello? | YES. `HI <uuid> <real-fresh-JWT>` → immediate `HELLO`, then `INITPLOSS` → `OK` (the F3 session gate answers OK — impossible without a registered session). Control: `INITPLOSS` with no prior HI at all → `ERROR`. | `E2b-ref-liveanchor/ref-liveanchor-probe.json` (C3L vs C0), `E2-ref-jwt/ref-default-probe.json` |
| E5 | When does the reference's validation act? | The reference validates the JWT ASYNCHRONOUSLY after answering HELLO and registering the session: at t=0 `INITPLOSS` → `OK`; at t=+5 s and later → `ERROR` (session retracted; connection still serves `PING`→`PONG`). In this offline lab the validation always fails (the daemon cannot fetch the Ookla verification key — the same 401 class as its LE-certificate failure), so the accept-path (t=0) is the behavior production servers show for genuine tokens. | `E5-ref-session/ref-m-probe5.json` (M1 time series) |
| E2/E2c | What does `clientAuthToken.denyInvalid = true` (production value) change? | On the denyInvalid instance the failed async validation logs `Connection disallowed due to invalid client token` and the connection answers ERROR for subsequent commands; a garbage 3rd token logs `Disconnect Exception: JWT parsing failed: Not a valid JWT: garbage` and closes. The wire shape with denyInvalid UNSET is otherwise the same (silent retraction). | `E2c-ref-casematrix/ref-case-deny-run/daemon.log`, `E2c-ref-casematrix/ref-case-probe3.json` |
| E6c | What is the reference's JWT parse boundary? | Structure, not signature: 3 dot-separated segments; header and claims segments must be non-empty base64url that decode as JSON; the SIGNATURE segment is unconstrained and may be empty. `a.b.c`, `aaa.bbb.ccc`, non-JSON claims, empty claims → close. Header+claims JSON with empty signature → HELLO. Mutated signature / truncated token → HELLO (signature is NOT checked at parse time). | `E6c-ref-jwtboundary/boundary-probe.json` |
| E6 | Is the reference loss registry case-sensitive? | YES. 2-token HI with UPPERCASE uuid + lowercase UDP datagrams → dropped (no RECV, `PLOSS 0 0 0`); same-case announce + datagrams → full RECV/PLOSS service. Real clients use UPPERCASE on BOTH paths, so the case-sensitivity never bites them (and the V45/V46 mock's lowercase masking hid this). | `E6-ref-case/ref-n-probe6.json` (N1 vs N2/N3) |
| E6b | Edge forms | `HI notauuid <valid JWT>` → ERROR (not a strike); `HI <uuid> <jwt> extra` → HELLO; lowercase uuid argument accepted (registry keying follows the announced case). | `E6b-ref-edge/edge-probe.json` |
| E4 | Cold-start anomaly | On some cold daemons the FIRST command's reply is delayed well past 3 s (observed up to ~20 s), which shifts naive probe reads — an instrument hazard, not a protocol behavior. Generous timeouts + warm-up are required for cold-start probes. | `E4-ref-async/ref-async-probe4.json` (L1) |
| E7 | Same probes against the patched native | Session registered from the 3-token hello; `INITPLOSS` → `OK` at ALL timestamps 0–25 s (no async retraction — the documented offline deviation); reject-path boundary IDENTICAL to the reference (all S1–S4 close, S5–S8 HELLO). | `E7-native-session/native-m-probe5.json` |
| E8 | End-to-end: official client vs patched native | 1.3.0.102: EXIT=0, persisted=false, **all TCP payload events carry the session UUID, unattributed payload bytes = 0** (the V46-09 attribution gap CLOSED). 1.2.0.84 control: same closure. | `E8-native-130/analysis.json`, `E8b-native-120/analysis.json` |
| Watch | D5/D6 live-config re-probe | `https://cli.speedtest.net/api/cli/config` (fetched 2026-12-25, first-party): NO watch keys (`connectionStrategies`, `reconnectionStrategy`, `firstServerIndex`, `serverCount`, `http-download`, `serverHTTPFallback`, `clientAuthToken`, …). CLI channel: 1.3.1/1.4.0 → HTTP 403, 1.3.0 → 200 (1.3.0.102 still newest). | `v47-live-config-2026-12-25.json`, this README |

## Implementation consequence (committed in this session)

`internal/native/netgauge.go` — the 3-token HI arm now registers the
session (uuid argument validated, `cs.uuid` set, `registerSession` +
`GuardRegisterConn`), mirroring the reference's accept-path; the
charset-only `validJWTShape` gate was replaced by the reference's parse
gate (`parsesAsClientJWT`); the malformed-uuid-argument path answers
ERROR (not a strike). Deviation (documented in code): the offline daemon
performs no RS256 signature validation — no Ookla trust material — so the
registration is unconditional (the reference retracts only after its
async validation fails). Tests:
`internal/native/v47_jwthello_test.go`,
`internal/native/v47_wsdownload_test.go`.

## Reproducing

- Reference probes: `lab-tools/v47_ref_probe*.py --ref-bin <pinned
  OoklaServer 2.11.5.2> --port <port> --fresh-jwt <captured token>` (the
  scripts copy the binary into a run dir with a generated
  `OoklaServer.properties`; the reference resolves its config next to
  the binary).
- Official-client capture lane: `lab-tools/v47_run.py --bin <pinned CLI>
  --outdir <dir> --ratify-aud44` (P1 option (a) instrument; mock with
  full-hello capture in `lab-tools/v47_mock.py`).
- End-to-end native lane: `lab-tools/v47_native_run.py --bin <pinned CLI>
  --daemon <built speedtestserver> --outdir <dir> --ratify-aud44`
  (via `lab-tools/native-wrapper.sh` for daemon arguments).
- A fresh real JWT must be captured immediately before each reference
  probe run (≤180 s validity) — `v47_run.py` produces one per run in
  `<outdir>/hello-capture/`.
