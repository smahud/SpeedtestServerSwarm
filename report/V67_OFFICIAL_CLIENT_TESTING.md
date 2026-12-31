# V67 Official Client Testing — Safe Protocol and Results

**Workstream:** V67 §8 (the incident-class eradication mandate)

---

## 1. The protocol (implemented as `tests/official-cli/run.sh`)

The ONE sanctioned way to run the official CLI in this project. Nine enforcement points, matching the mandate's nine requirements:

| Mandate requirement | Implementation |
|---|---|
| 1. Audit available launchers | every historical launcher class was audited; only this wrapper is sanctioned now (the V66 local-lab ad-hoc invocations are superseded) |
| 2. One centralized entrypoint | `tests/official-cli/run.sh` (+ `lab.env` config, `lab.env.example` documentation) |
| 3. Proper network/mount isolation | `unshare -rm` mount namespace with bind-mounted `/etc/hosts`, `/etc/resolv.conf`, CA bundle |
| 4. Endpoint resolution bounded to the authorized lab target | the hosts file pins the target hostname to the lab address; nothing else is named |
| 5. Server ID verified BEFORE the run | the identity is pinned in `lab.env` and forced onto the command line (`-s <id>`); the wrapper refuses a config whose pinned binary hash mismatches |
| 6. Result refused if Server ID mismatches | the post-run JSON parse checks `server.id` (and `server.ip` when single-address); mismatch → verdict REFUSED, exit 4 |
| 7. Results never published | `results.speedtest.net` sinkholed to 127.0.0.1 in the namespace + the parse requires `persisted=false` and an empty result URL |
| 8. Command, hash, env, output, evidence saved | `<ts>.meta` (command line, binary sha256, timestamp, target pin, hosts file, verdict) + `<ts>.stdout` + `<ts>.stderr` + the etc/ dir used |
| 9. Abort if isolation fails | any unshare/bind failure aborts the run before the CLI starts |

CLI flags used are the binary's own documented set (`speedtest --help` / man page — checked this session, NOT invented): `-s <id>`, `-f json`, `--ca-certificate`, `--accept-license`, `--accept-gdpr`. Experiment hooks: `LAB_HOSTS_EXTRA` (verbatim extra hosts lines) and `LAB_VERIFY_IP=any` (relax the IP check for multi-A experiments — the server-ID and nonpublication checks ALWAYS stay).

## 2. The runs performed this session (all through the wrapper)

CLI: official `speedtest 1.3.0.102 (bcc05cbb15)`, sha256 `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`. Lab: daemon from main (`f819b85`+), throwaway CA, target identity borrowed from platform server 66281 (speedtest.tuxsnet.id) — the same class as the V66 lab, per the wrapper's example config.

| Run | Verdict | Evidence |
|---|---|---|
| singleA2 (sanity) | ACCEPTED — server 66281 @ 127.0.0.2, valid session 16.1/8.6 Gbps, persisted=false | `report/evidence/v67/official-cli/singleA2/` |
| multiA-both-alive | session valid; client reports ip 127.0.0.2 — PIN to first address (verdict machinery mid-fix at the time; JSON is the evidence) | `multiA-both-alive/` |
| multiA-failover2 | ACCEPTED — first address down → client connects 127.0.0.3, valid session 15.7/9.5 Gbps | `multiA-failover2/` |
| multiA-midsession-kill | client output `{"error":"Cannot write"}` — session FAILS on serving-node death (no re-dial) | `multiA-midsession-kill/` |

**Zero runs touched a third-party server; zero results were published.** The wrapper's own refusal path was exercised (the midsession-kill run) and behaved correctly.

## 3. The desktop/CLI note for the next agent

The 1.2.0.84 archive is no longer downloadable from the official bucket (`AccessDenied`); 1.3.0.102 is the current official and is what the wrapper pins. The five-endpoint result (§1 of V67_PROTOCOL_DISCOVERY) is therefore scoped to 1.3.0.102 — as every conclusion in this project is version-scoped.

## 4. Live-fleet rule (unchanged)

No fleet testing was performed; no VPS was touched; PASS_REAL requires the external vantage per the operator's standing Part 16 rules.
