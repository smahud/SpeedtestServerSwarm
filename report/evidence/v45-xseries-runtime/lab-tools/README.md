# lab-tools V45 — official X-series runner (P1-ratified execution)

Session V45 executes the ratified procedure class (P1 option (a),
OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md §1):
official-client runtime experiments against mock nodes and against the
live registered endpoint, all non-publishing (`persisted=false` verified
from the client's own result JSON).

Files (V45 additions over the V39 harness):

| File | Purpose |
|---|---|
| `netgauge_mock_v45.py` | V39 mock + three V45 extensions, all default-off: (1) HI 3-token JWT-shape arm — parity with the live Go daemon's `validJWTShape` gate, required to serve official clients ≥1.3.0 whose plaintext hello carries the config-API client auth token (captured on the wire this session: `HI <uuid> <RS256 JWT>`); (2) content-driven gate control (`closed`/`open`) enabling scheduled close→reopen windows (X1R); (3) `--dl-rate` DOWNLOAD throttle for the X1dl variant. Conformance re-run against the extended mock: 25/25 PASS. |
| `official_x_runner.py` | The post-ratification executor the V39 stub reserved: sha256-pinned official client (refuses non-pinned binaries), mock nodes on 127.0.0.2/.3:8080, private hosts file (registered hostname → multi-A mock IPs + results host refused at loopback), `unshare -Urm` + bind-mount namespace instrument, per-node attribution JSONL, relative-time analysis, client result capture (exit / persisted / server.ip / bytes). Scenarios: P, S1, S2, S3, S4, X1, X2, X1dl, X1R. |
| `v45_live_run.py` | Genuine registered-endpoint run (V22 lane): live config over real internet, real DNS, `-o speedtest.lumajangnetworks.my.id`, only `results.speedtest.net` refused at loopback (nonpublishing instrument); snapshots the live daemon's `metrics.jsonl` offset before/after via MCP uaeg and reads back the server-side attribution window (per-uuid dl_done/ul_done). |

Environment verification before any launch: local TCP listeners work
(V45 sandbox — unlike V38's), `unshare -Urm` + bind-mount /etc/hosts works,
real DNS resolves normally inside the namespace, mock conformance 25/25,
gate close→reopen machinery verified. Client binaries downloaded from
`install.speedtest.net`, sha256-verified against the project pins BEFORE
launch (1.3.0.102 `84645c4e…b3442f`; 1.2.0.84 `31f1124c…453c051`).

Evidence directories: `P/ S1/ S2/ S3/ S3-rep2/ S3-rep3/ S4/ X1/
X1-rep2/ X1-rep3/ X1dl/ X2/` (mock-lane, instrumented) and
`live-r45-1/ live-r45-2m120/` (genuine registered-endpoint lane;
daemon metrics windows sanitized — third-party IPs truncated to /24).

Wire finding (recorded for the protocol register): official client
1.3.0.102's plaintext hello is `HI <UUID> <JWT>` (RS256, kid
"ServerTokenDev-0" — the config-API client auth token), not the bare
`HI <UUID>` of 1.2.0.84. The live Go daemon replies HELLO on
JWT-shape without registering the session uuid (parity per
`internal/native/netgauge.go`), so 1.3.x sessions attribute their
TCP payload events without uuid on the daemon side (honest note in
each analysis.json: `unattributed_payload`), while 1.2.0.84 sessions
are fully uuid-attributed server-side.
