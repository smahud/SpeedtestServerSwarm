# lab-tools — ready-to-run harness for the X-series client-behavior experiments (session V38)

These tools were built and partially validated in the V38 session sandbox.
The MOCK-NODE experiments could NOT run there because the sandbox's network
policy transparently intercepts ALL local TCP (a proxy completes the TCP
handshake then resets any connection to locally-bound servers; verified with
a minimal repro, including inside a private user+mount+net namespace — the
interception follows processes, not netns). They are delivered READY TO RUN
on an authorized lab host (the operator's dev node / VPSxxx dev / an
operator-sanctioned sandbox) where local TCP listeners work.

## Files

| File | Purpose |
|---|---|
| `netgauge_mock.py` | Minimal OoklaServer 2.11.5.2 NetGauge mock (plaintext-fallback contract per the parent `validation/PROTOCOL_CONTRACT.md` rev 4 + UDP LOSS/RECV), JSONL per-node attribution log, per-node SERVERID, listener gate (`gate-<NODE>.close` closes the listener mid-run while established connections keep serving), `--mute` blackhole mode. |
| `swarm_dns_lab.py` | S-series/X-series scenario runner: builds a namespace-private /etc/hosts multi-A override (S-series instrument), starts mock nodes on 127.0.0.2/.3, launches the stock official CLI with live config + `-o` selection, non-publishing (results host refused), analyzes per-node attribution. Scenarios: P (pilot single-A), S1/S2 (multi-A both-up, order-flip), S3 (first-refused), S4 (first-blackhole), X1 (mid-session listener-refusal under multi-A), X2 (mid-session refusal, single-A). |
| `official_live_run.py` | Genuine registered-endpoint run harness (V22/V23 lane): live config, `-o` target, results host refused, `ss` flow poller + analysis. Used for the two 2026-12-24 runs. |
| `xref_scan.py` | RIP-relative xref scanner over `objdump -d` listings (used for the 1.3.0 static delta). |

## The X-series (experiment designs; acceptance-relevant order)

- **X1 — mid-session listener-refusal under multi-A (THE open question).**
  Hostname resolves to A1+A2, both mock nodes up; at T+12s (mid download
  phase) node A's listener is closed (gate file) so NEW connections to A1 get
  ECONNREFUSED while established connections complete. Question: do the
  client's NEW measurement connections (scaling additions, upload burst) fall
  over to A2 — i.e., is the S3 connect-time failover a property of the DIALER
  (per-connection) or only of session bootstrap? If per-connection: a loaded
  swarm node can legitimately shed NEW connections (RST) and the client lands
  on the next member — a capacity-aware, zero-relay, per-connection steering
  primitive within the client's own failover semantics. If not: B7's
  same-server retry bound is confirmed on multi-A and the fail-fast
  supervision (V33) remains the only refusal consumer.
- **X2 — mid-session refusal with a single A** (bounds the retry budget and
  abort timing on the current client; B7 re-test).
- **X3 — S1–S4 re-run on 1.3.0.102** (pin-first, order-flip, refused-failover,
  blackhole-abort). Mandated by the 1.3.0 DNS-path rework (DnsQueryRecorder +
  Happy Eyeballs strings) — the behaviors underpin B3–B6 and were verified on
  1.2.0 only. Also covers dual-stack/AAAA preference (X4 variant).
- **X5 — http-download stage lane effects** (only if Ookla ever ships the
  stage in live config): does the client's HTTP download stage follow
  redirects? Which endpoints does it hit (latency.txt/random*.jpg/upload.php
  are already served in daemon parity)? Pre-designed, blocked on config.
- **X6 — macOS 1.3.0 native Apple socket stack probe** (operator-gated,
  requires a device): does the Apple implementation expose MPTCP?

## Running (authorized lab host, unprivileged user is enough)

```bash
# pilot: does the stock CLI complete against the mock? (validates the mock first)
python3 swarm_dns_lab.py --scenario P --bin ./speedtest-1.3.0 --label pilot-130 --outdir lab/pilot-130
# then S1..S4, X1, X2 for BOTH pinned client versions
python3 swarm_dns_lab.py --scenario S1 --bin ./speedtest-1.2.0 --label s1-120 --outdir lab/s1-120
python3 swarm_dns_lab.py --scenario X1 --bin ./speedtest-1.3.0 --label x1-130 --outdir lab/x1-130 --gate-after 12
```

Procedure class: same instrument as the 2026-12-19 S-series (user+mount-ns
private /etc/hosts; live official config; `-o` selection from the live list;
non-publishing by refusing results.speedtest.net). NOTE: this class of run is
pending operator ratification under the current AUD-44/V34 §2 discipline —
see live-runs-2026-12-24.md §2. On an authorized lab, prefer selecting a
target hostname that is a mock node entry injected into a REDIRECTED-LIST
config only where the operator explicitly approves; never touch third-party
production servers (the A-1 lesson from the parent repo: a failed probe once
silently selected an unrelated production server).

Every attempt must be recorded (per-connection hashing is probabilistic —
the aggregate is the evidence, not a cherry-picked attempt).
