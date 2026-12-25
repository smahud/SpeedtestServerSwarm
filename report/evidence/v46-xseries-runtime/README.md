# V46 X-series runtime evidence — the timeout-class and delay-race steering questions on the REAL fleet

**Session:** V46 (2026-12-25) · **Client:** official Ookla CLI 1.3.0.102, sha256-pinned
(`84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`), launched
only in the ratified AUD-44 nonpublishing lane (P1 option (a), 2026-12-25:
private user+mount namespace `/etc/hosts` override + result-host refused at
loopback; `persisted=false` verified from the client's own JSON on every
completed run; zero result publication — the publication discipline of
2026-12-19 held throughout). **Baseline:** `main` `00f32ae` (V45 final, CI
run #51705882681 SUCCESS verified fresh at session start).

The V45 session refuted X1 (mid-session REFUSAL → abort) and proved
selection-time REFUSAL failover (S3/B5). V46 asked the two questions that
remained open on the §0.7 corridor, with the dial-machine static anchors
from V40/V43 (cursor advance `0x1064f8` fed by the happy-eyeballs timeout
handler `0x10688f`):

1. **X4a — does a CONNECT-LEVEL TIMEOUT (SYN blackhole, the inconclusive
   class that feeds the cursor) fail over at SELECTION time?**
2. **X4b — does the same timeout class, applied MID-SESSION to the pinned
   record's NEW dials, advance the cursor to the next record (a session
   that keeps serving on established connections while new connections
   move)?**
3. **X5 — does a per-connection HANDSHAKE-DELAY race (SYN-ACK delay near
   the per-dial happy-eyeballs timeout) split one session's connections
   across both records?**

## 1. Verdicts (all reproducible from the directories below)

| Scenario | Instrument | Result | Verdict |
|---|---|---|---|
| **X4a** [mock] | hosts=[TEST-NET blackhole, mock] | EXIT=0; whole session on the 2nd record; DL 17.57 GB / UL 1.17 GB; `persisted=false` | **PROVEN: selection-time connect-timeout FAILS OVER to the next record** (a NEW 1.3.0 finding — the 1.2.0-era B6 "blackhole aborts" class does not hold at selection on 1.3.0) |
| **X4a-ctrl** [mock] | hosts=[mock, TEST-NET] | EXIT=0; pinned to the mock; blackhole record never carried payload | pin-first control PASS |
| **X4a-2** [mock] | hosts=[blackhole, blackhole2] | EXIT=2 at 6.3 s | both-records-timeout abort control PASS |
| **X4b-v6** [fleet, COLD gate] | hosts=[VPS-1, VPS-2]; VPS-1:8080 new-connection admission CLOSED before launch | EXIT=0; `server_ip=VPS-2`; VPS-1 zero payload; VPS-2 edge attribution DL 1.248 GB + UL 384 MB (window 04:19) | **PROVEN on the real fleet: selection-time admission-timeout failover** (availability property; the honest name for this is failover, not distribution) |
| **X4b-v7** [fleet, mid-session gate + bare-ACK rule] | gate at t+5.65 on VPS-1; incl. the bare-ACK rule | EXIT=2 at 8.8 s; `dl_interrupted` mass close; client `Cannot read: ` | **INSTRUMENT DEFECT (recorded honestly): the bare-ACK rule also matched PSH+ACK payload of ESTABLISHED flows and stalled the live session** — the rule was retired |
| **X4b-v8** [fleet, mid-session gate, corrected instrument] | gate at t+5.65 (SYN drop + continuous half-open pool drain) | EXIT=2 at 19.3 s; DL 352 MB served on established VPS-1 conns then abort; client `{"error":"Cannot open socket"}`; VPS-2 zero payload (31 edge conns, none used for payload) | **REFUTED: mid-session admission-timeout → session ABORT — the X1 outcome extends to the timeout class on the real fleet** |
| **X5-d250/d600/d1200/d2000** [fleet] | tc netem SYN-ACK delay on VPS-1 (sport 8080, SYN bit only; +pool drain) with jitter; hosts=[VPS-1, VPS-2] | all four: EXIT=0; `server_ip=VPS-1`; ALL payload on VPS-1 every time (attribution windows 04:27-04:32); VPS-2 zero payload | **REFUTED: no per-connection race split — every measurement connection of a session serves from the selected record; handshake delays up to 2 s degrade throughput but never move any payload to the second record** |

**Combined V45+V46 verdict for the §0.7 one-session multi-host corridor
(on the pinned official clients):** all three node-side admission-steering
families are now refuted with runtime evidence — mid-session REFUSAL
aborts (X1, V45), mid-session TIMEOUT aborts (X4b-v8, V46), and a
per-connection DELAY race does not exist at engine level (X5, V46). The
only multi-record behaviour the official client 1.3.0.102 exposes is
SELECTION-time failover (refusal S3; timeout X4a/v6) — an availability
property that pins the whole session to ONE physical host, exactly as the
register recorded for 1.2.0 (B4/B5) and the V45 addendum §2 restated.
Distribution C remains **TECHNICAL NO-GO — REAL-FLEET CONFIRMED**, now with
the timeout and delay classes closed by evidence rather than inference.

## 2. Directory map

- `X4a-mock/` — sandbox mock lane (X4a, X4a-ctrl, X4a-2). Mock =
  `netgauge_mock_v45.py` (byte-identical to the V45 evidence bundle;
  conformance battery 25/25 at V45). TEST-NET addresses verified to
  blackhole SYNs from this vantage (6 s probe, no ICMP unreachable).
- `X4b-fleet/` — real-fleet lane. `X4b` (v1, instrument broken — gate
  events empty; recorded as the orchestration lesson), `X4b-v2`/`v3` (the
  provider-pool discovery runs — see §3), `X4b-v4`/`v5` (rule iteration),
  `X4b-v6-coldgate` (the proven selection-timeout failover), `X4b-v7`
  (the bare-ACK instrument defect), `X4b-v8` (the corrected mid-session
  refutation). `node-side/` holds the audited gate/netem logs and the
  per-minute × per-peer-IP payload attribution windows pulled read-only
  from VPS-1/VPS-2 `metrics.jsonl`.
- `X5-race/` — the four netem delay sweeps (250/600/1200/2000 ms ± jitter)
  with node-side attribution.
- `lab-tools/` — the harnesses: `x46_runner.py` (mock lane), the
  gate/netem node-side scripts (`x46-gate.sh`, `x46-netem.sh`), and
  `x46_fleet_runner.py` (fleet lane; drives the node-side instruments
  through the authorized uaeg channel with a mandatory audit trail and
  verified cleanup).

## 3. Honest findings about the environment (recorded for the register)

1. **Both providers front the measurement port with an L4 edge that keeps
   a pre-opened HALF-OPEN backend pool.** VPS-2's upload backends
   established 11-15 s AFTER a SYN-drop window opened (X4b-v2/v3):
   the edge completes pre-gate half-open connections on attach with a
   bare/final ACK that a `--syn`-only drop never sees. The corrected
   admission window therefore also drains half-open pool entries
   (`ss -K state syn-recv`, see `x46-gate.sh`). A lone fresh connection
   IS blocked by the SYN drop (verified twice per node — the pool is
   only stocked around session bursts).
2. **VPS-2 runs an nPerfServer** (provider-installed, ports 8081/8443 with
   NAT :80/:443 redirects — an unrelated workload on a swarm host, C5
   dedicated-host concern) and **an operator cron runs loopback speedtests
   every 5 minutes** (`/root/speedtest/cron-speedtest5.sh`; observed a
   200 GB / 96 GB loopback burst inside one X5 window, ip=127.0.0.1).
   Node metrics attribution MUST separate `127.0.0.1` (cron), the edge
   proxy IP, and third-party traffic — the evidence windows above do.
3. **VPS-2's daemon ran without SPEEDTESTSERVER_METRICS** until this
   session (fleet drift; fixed 2026-12-25 04:01 UTC via the authorized
   uaeg channel, `.env` + restart, node rejoined, registry rev 421→422).
   VPS-2's live `.env` still carries the V44-superseded
   `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080`
   (harmless while the locator is fresh; recorded as drift).
4. **The daemon behind both edges sees only the proxy IP** — per-client
   attribution on 8080 is time-window + peer-class only (the judge's
   R7 uuid rule remains binding for 1.3.0 rows: `dl_done/ul_done` carry
   an empty uuid because the daemon's 3-token hello arm is wire-parity
   correct in NOT registering the session — V45 finding, unchanged).

## 4. Non-claims

- No evaluation gate, threshold or locked document was changed by this
  evidence. G3 remains evaluator-bound; the evaluator's own verdict is
  in the V46 session report, not here.
- Zero DNS/Cloudflare/registration mutation; zero client modification;
  zero relay (payload bytes flowed only client↔serving-node; the
  instruments touch connection ESTABLISHMENT timing, never payload
  content, measured latency, or results).
- All fleet mutations (iptables/tc windows, the VPS-2 metrics env fix and
  node restart) ran through the authorized uaeg channel with audit logs
  (§ `node-side/`), were verified removed (gate/netem logs +
  `tc qdisc`/`iptables -S` post-checks) and disturbed only the
  measurement port for bounded windows on the session's own target.
