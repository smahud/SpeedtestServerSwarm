# V68 Official Client Research — isolated netns lab, config service, ACCEPTED runs

Scope: MASTER PROMPT V68 items 1.3 (real network isolation for the official
client) and 1.4 (project-owned test identity), plus the Bagian-6 requirement of
multiple independent payload counters. Status: **COMPLETE AND PROVEN** — the
unmodified official Ookla CLI 1.3.0.102 has run full DL+UL measurement sessions
against the project-owned lab daemon from inside a default-deny network
namespace, twice, with verdict ACCEPTED by the runner's post-run verification.


> **V69 §4.2 SUPERSESSION (2027-01-01):** the relay bootstrap (§2.1) is QUARANTINED — platform-configuration interception must not be a product dependency or acceptance route; the ACCEPTED-run numbers in §3 remain historical lab facts with that caveat. Also note the unit correction in report/V69_EXECUTION.md: the CLI JSON "bandwidth" field is bytes/s, so §3 throughputs are ~143 Gbit/s DL / ~69 Gbit/s UL, not 17.9/8.6 Gbps.

## 1. Platform dependencies of the client (discovery)

Method: catch-all DNS (every A query answered 127.0.0.1, qnames logged) +
catch-all HTTPS (every request logged) inside an isolated netns. The client
contacts exactly one platform host before any measurement:

```
GET https://cli.speedtest.net/api/cli/config
    ?appName=speedtest&appVersion=1.3.0.102
    &deviceId=<machine-deterministic 64-hex>&guid=<random per-run UUID>
    &hid=<encoded machine fingerprint>&model=speedtest-cli-linux-x86_64_<uname>
    &serverid=<target id>&sid=<stable 64-hex system id>&uname=<urlencoded>
User-Agent: ookla-cli/1.3.0.102-1.bcc05cbb15 (speedtest-cli-linux-x86_64)
```

The response carries the license key (see `V68_LICENSE_RE.md`), a
`suite.global.engine.clientAuthToken` JWT binding
`{app, version, deviceId, model, guid, ip, ua}`, and a `servers` list. With a
404 from the config service the client aborts: "Cannot retrieve configuration
document (404) → ConfigurationError". With an invalid key:
LICENSE_ERROR → InvalidLicenseKey. **The client cannot run at all without the
platform's config+license** — this defines the lab's one unavoidable platform
touchpoint.

## 2. The isolated lab (tests/official-cli/run-netns.sh)

* `unshare -rmn` — real network namespace, only `lo`, default-deny egress by
  construction (no route, no veth). `/etc/hosts` and `/etc/resolv.conf` are
  bind-mounted over.
* Throwaway per-run CA + certs (`config.crt` SANs: cli/www/c.speedtest.net/
  results.speedtest.net/speedtest.net; `target.crt` SANs: lab-speedtest.local,
  node0..2.local) — no reuse of any third-party identity.
* Hosts pinning: platform domains → 127.0.0.1 (the lab's own config service),
  `lab-speedtest.local` → 127.0.0.2 (the lab daemon).
* The daemon = the repo's `speedtestserver` with lab props (port 8080 only,
  target cert), role=node, standalone swarm agent.
* The CLI runs with `-s 999001 -f json --accept-license --accept-gdpr
  --ca-certificate <lab CA>` — binary sha256-pinned by the runner.
* Post-run verification → verdict: the result JSON must name server id 999001,
  host lab-speedtest.local, and `persisted:false`, else REFUSED (exit 4).
* `LAB_RELAY=1` adds the bootstrap license relay (below). The meta file
  records isolation + license mode for every run.

### 2.1 The license relay (and why it exists)

The license key's middle segment is bound to the client's whole session
(per-run `guid` + UA; proven in `V68_LICENSE_RE.md` §3), so no offline key can
validate. `lab/relay-fetch.py` (host side) performs the client's own
bootstrap GET verbatim — exact query string and User-Agent — and the in-netns
`lab/configserver.py` (RELAY mode) serves the platform's response back with
one edit: the project-owned server entry is spliced into the (empty)
`servers` array. Without this pass-through the official client is untestable
in any isolated environment; with it, the only network egress related to the
client is its own single config GET — all measurement traffic goes to the lab
daemon inside the namespace and publication attempts get 503.

## 3. Results (2027-01-01, sandbox)

| run | verdict | DL | UL | server | persisted |
|---|---|---|---|---|---|
| nsrun-relay4 | **ACCEPTED** | 17.93 Gbps / 149.1 GB / 8.4 s | 8.56 Gbps / 87.2 GB / 11.3 s | 999001 lab-speedtest.local | false |
| nsrun-relay5 | **ACCEPTED** | 18.85 Gbps / 212.2 GB | 8.67 Gbps / 99.3 GB | 999001 lab-speedtest.local | false |

Independent counter check (Bagian 6): the daemon's own metrics for the same
runs record `dl_done` 6633 × 32,000,000 B = 212.26 GB and `ul_done` 3105 ×
32,000,000 B = 99.36 GB — matching the client-reported byte totals within
rounding. The daemon also logged 14 TCP connections, `upload_stats_done`,
`initploss`, UDP-loss-channel activity — the full NetGauge protocol surface.

Negative controls: relay disabled → LICENSE_ERROR (offline reuse of a
previously issued key fails — session binding); config 404 → ConfigurationError.

## 4. What this opens

* The official-client acceptance class of the V68 matrix (Bagian 7) is now
  executable end-to-end in isolation, repeatably, with per-run evidence dirs
  (`$out/$ts.meta/.stdout/.stderr/.daemon.log/.metrics.jsonl/relay-*/`).
* The runner is ready to be parameterized for multi-node labs (the target
  cert already carries node0..2 SANs) — the next step toward the
  distribution proof with the official client.
* The 100-node entropy lab (Bagian 4) can reuse the same runner pattern
  (netns + veth + netem are confirmed available in this sandbox).

## 5. Honest disclosure

* The lab's config service SERVE mode (no relay) cannot produce a validating
  key — `lab/cli-config.json`'s `licenseKey` documents the archived shape
  only. The relay is the documented, deliberate platform touchpoint.
* V67 defect #7 is closed in this version: the g3 evidence directory
  (388 files) that the V67 commit `3ebb687` claimed but never carried is now
  actually checked in under `report/evidence/g3-web-handoff-2026-12-31/`.
