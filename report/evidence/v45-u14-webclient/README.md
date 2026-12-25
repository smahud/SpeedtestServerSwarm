# V45 U-14 evidence — official web-client LIVE-lane rerun (post-RC fleet reconciliation)

Date: 2026-12-25 · Client: the current speedtest.net web engine (real
Chromium, unmodified, live config over the real internet) · Server: the
LIVE registered endpoint 75239 LUMAJANG NETWORKS served by the fleet
(v1.6.0-beta.3 then v1.6.0-beta.4) · Lane: genuine (server selected
through the real UI: Change Server → search "LUMAJANG NETWORKS" → GO).

## Run 1 — fleet at v1.6.0-beta.3 (the defect discovery)

| Phase | Result |
|---|---|
| Server selection | PASS (75239 selected through the real UI) |
| Latency | PASS — ping 62 ms measured (10-sample lanes served) |
| Download | PASS — 318.51 Mbps (XHR /download lanes, adaptive 25 MB→32 MB+) |
| Upload | **FAIL — UL=0.00** (engine issued 4 upload POSTs; they never delivered data server-side; 7 WS upload-stats lanes idle-closed at the first tick with lines:0; 4 more WS retries) |
| Result submission | POST results.php 200 |

Screenshot: `web-r45-1-beta3-upload-zero.png` (DOWNLOAD 318.51 / UPLOAD
0.00 / Ping 62 — the defect state).

Root-cause chain (isolated by controlled micro-experiments against the
live daemon + the local micro-experiment
`/tmp/ws_stats_probe.py` replication):

1. `serveUpload` attributed POST body bytes to the UPLOAD_STATS session
   registry only at body COMPLETION (the pre-V45 code).
2. The WS upload-stats stream's first tick (50 ms — F2c-2117 verified
   parity: zero bytes at the first tick → silent close) therefore saw
   zero attributed bytes whenever a POST body took longer than 50 ms to
   COMPLETE — i.e. every real-RTT web run (the engine's POST bodies
   take seconds at WAN rate).
3. The engine's upload measurement depends on the stats stream; with the
   stream closed at its first tick the engine's upload lane stalls and
   reports UL=0.00.
4. Production capture evidence (V21 differential, 2026-11-26: first
   stats line carries b=8192 — bytes attributed BEFORE completion)
   shows the official daemon attributes chunks INCREMENTALLY; the
   completion-only attribution was the divergence.
5. The V24 sandbox campaign passed only because localhost POSTs complete
   within the 50 ms first tick — the defect was invisible at loopback.

Also verified while isolating: direct curl POSTs to the same endpoint
succeed (200, CORS intact, correct `size=` accounting), OPTIONS
preflights answer the exact engine shape — the defect was purely the
attribution TIMELINESS.

## The fix (v1.6.0-beta.4, commit 66826f5 + gofmt f1dcec3)

`internal/httpapi/respond.go`: `attrReader` (per-chunk
`AddUploadBytes` wrapper over the request body) for the full-body path,
the slow-upload early-answer background drain, and the chunked-hold
path; the completion-time attribute removed (the incremental chunks
total the same bytes — including interrupted reads — matching the {b}
counter semantics). Regression test
`TestV45IncrementalUploadAttribution` (negative-control verified: FAILS
on pre-fix code, PASSES on the fix).

## Run 2 — fleet at v1.6.0-beta.4 (the fix verified live)

| Phase | Result |
|---|---|
| Server selection | PASS (75239 through the real UI) |
| Latency | PASS — ping 66 ms |
| Download | PASS — 293.56 Mbps |
| Upload | **PASS — 83.43 Mbps** |
| Result | **https://www.speedtest.net/result/20064489911** (publicly verifiable; genuine-lane form per CONTRACT §0.1 / the V24 U-14 precedent) |

Screenshot: `web-r45-3-beta4-complete.png` (DOWNLOAD 293.56 / UPLOAD
83.43 / Ping 66 + Result ID 20064489911).

Server-side proof of the fix (daemon metrics.jsonl, VPS-1 window of the
run): 2 upload_stats streams — one pre-warm stream idle-closed at the
first tick (zero traffic — correct F2c parity), and **one full stream
carrying 301 data lines closing at reason=duration (15 s)** — the
production shape the engine's upload measurement needs.

## Class

RUNTIME-OBSERVED, genuine-lane (real Chromium + live config + real DNS
+ live fleet). The beta.3 run is the honest record of the defect; the
beta.4 run is the closure. U-14's live-lane rerun item (tied to the
next release + fleet reconciliation per the V41 queue) is CLOSED by
this evidence on v1.6.0-beta.4.
