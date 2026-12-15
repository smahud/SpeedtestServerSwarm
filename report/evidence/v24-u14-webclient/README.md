# V24 U-14 evidence — official web-client sessions against the FIXED build

Date: 2026-12-15 · Client: speedtest.net web client (speedtestJsEngine,
anonymous) in real Chromium · Server: the V24-fixed Go daemon built from
repository HEAD after the four web-lane remediations, running in this
session's sandbox (cert-less self-signed profile, port 8080).

## Sessions (both completed end-to-end, results PERSISTED at Ookla)

| # | Result ID | DL Mbps | UL Mbps | Ping ms | Jitter ms |
|---|-----------|---------|---------|---------|------------|
| 1 | https://www.speedtest.net/result/20029240626 | 1,984.82 | 2,651.92 | 8 | 1 |
| 2 | https://www.speedtest.net/result/20029247201 | 2,273.64 | 2,853.52 | 8 | 1 |

(Loopback-class throughput — client and daemon share the sandbox host; the
measurement lanes are the genuine official engine, unmodified.)

## Method (honest scope)

- The Ookla **server-list API response was intercepted in the browser**
  (`network route` mock, `discovery-mock-entry.json`) so the registered
  entry for server **75239 "LUMAJANG NETWORKS"** pointed at the local
  fixed daemon instead of the live v1.6.0-beta.2 host (which still carries
  the pre-fix code — the live web lane waits for the next release +
  fleet reconciliation).
- Everything downstream of server DISCOVERY was 100% genuine: the real
  engine's WSS pre-warm (HI/GETIP/CAPABILITIES/bare-PING), 10-sample
  latency, XHR download lanes with adaptive sizes (25 MB → 191 MB
  observed), the CORS-preflighted upload POSTs, and the upload measurement
  via the WS UPLOAD_STATS JSON stream (the reported UL figures come from
  that channel — it can only work if the stream is served correctly).
- Zero engine errors in either session (console clean). 474 requests to
  the daemon, 469 answered 200 (the rest are the engine's own end-of-phase
  cancels).

## Files

- `SCREENSHOTS.sha256` — the seven session screenshots (01-server-selected,
  02-download-phase, 03-result-state, 10-pre-go, 11-mid-test,
  12-result-final, 13-result-session2) are BINARY session deliverables
  kept OUT of Git (per the evidence-size discipline; their sha256 values
  are recorded here): 01/10 show the engine selected "LUMAJANG NETWORKS"
  after the WSS pre-warm SUCCEEDED (the pre-fix daemon failed exactly
  here with "SERVER FETCH FAILED"); 12/13 show the two COMPLETED results
  with the official result IDs. The result IDs themselves are the
  stronger, publicly-verifiable evidence (speedtest.net/result/<id>).
- `network-transcript.txt` — every request to the daemon (both sessions).
- `engine-sequence-probe.js` — the differential prober that reproduced the
  exact engine latency-stage packet order (with a User-Agent header; run
  `node engine-sequence-probe.js wss://host:port/ws`).
- `discovery-mock-entry.json` — the intercepted config-sdk response.

## The four remediated divergences (all differentially proven against the
pinned reference OoklaServer 2.11.5.2, sha256 f19e5ed2…, isolated lab)

1. **Bare-PING**: the web client's opening latency packet is `PING `
   (one trailing space, NO argument); the official answers
   `PONG <epoch-ms>`. The pre-V24 daemon answered ERROR (parsed via
   strings.Fields) — the U-14 root cause (engine aborts in
   serverSelection). Official parser splits on SPACE ONLY: `PING` →
   ERROR, `PING\t123` → ERROR, `PING ` / `PING  ` / `PING 123` → PONG.
2. **WS upgrade User-Agent gate**: the official DROPS a WS upgrade with NO
   User-Agent header during the handshake (no 101; present-but-empty is
   accepted; Origin is not validated on this lane). The pre-V24 daemon
   served it. (The HTTP lane's no-UA minimal-500 was already parity.)
3. **OPTIONS preflight acknowledgement**: every official OPTIONS answer
   with `Access-Control-Request-Method` carries
   `Access-Control-Allow-Methods: OPTIONS, <the path's own method>`
   (upload → POST, GET lanes → GET — the requested method is NOT echoed)
   and with `Access-Control-Request-Headers` an `Access-Control-Allow-Headers`
   VERBATIM echo (any value incl. empty/comma lists), both BEFORE the
   reflected Origin block. The pre-V24 daemon omitted them — the browser
   refused the upload POST (`net::ERR_FAILED
   HeaderDisallowedByPreflightResponse`; the engine reported UL 0.00).
4. **?guid= UUID gate**: the official answers the guid-400 shape (Date +
   Connection: Close, no body) whenever a PRESENT `?guid=` is not
   UUID-shaped — on /hi, /hello AND the whole upload family (OPTIONS and
   POST, /upload and the legacy upload.php paths). The pre-V24 daemon
   served those requests 200.
