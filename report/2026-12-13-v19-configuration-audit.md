# V19 CONFIGURATION AUDIT — SpeedtestServerSwarm

**Document ID:** SSC-REP-V19-CONFIG  
**Date:** 2026-12-13 (WIB)  
**Mandate:** V19 Parts 4–6 (configuration analysis + corrections)  
**Property support matrix:** [docs/operations/configuration-reference.md](../docs/operations/configuration-reference.md) §4 (the machine-consulted classification)  
**Drift guard:** `tests/config/parity.sh` (16 CI assertions) + T-series in `tests/installer/run.sh`

---

## 1. Root `OoklaServer.properties` analysis (169 lines)

Official Ookla sample, uploaded by the operator in the baseline commit
(`0a96859`). Content classes:

- **Port policy block** (tcp/udp 5060,8080 with the "required for
  speedtest.net servers" comments) — authoritative reference; the official
  hosting requirement is now verified from Ookla's own acceptance policy
  (see the port-policy report).
- **`useIPv6=true`, `allowedDomains`, `userAgentFilterEnabled`** — active
  reference values.
- **`enableAutoUpdate=true`** — official daemon self-update; not consumed by
  the Go daemon (upstream reference only; this project updates through the
  SIGNED manifest channel).
- **`workerThreadPool.*`** — not implemented (Go scheduler).
- **`ipTracking.*` (6 keys)** — implemented subset + one reference-only
  (`metricTopIpCount`).
- **`clientAuthToken.denyInvalid=true`** — behavior implemented
  (hard-wired semantics), property value not read.
- **`websocket.frameSizeLimitBytes` / `http.maxHeadersSize`** — implemented
  (the official header key now wins, V19).
- **TLS block**: `useLetsEncrypt=true` ACTIVE (the official binary's
  post-submission automated LE provisioning — no equivalent here) and the
  two certificate lines carrying ACTIVE `<change_to…>` placeholder VALUES.
  Classification: `useLetsEncrypt` = UPSTREAM REFERENCE ONLY; the pair keys
  are IMPLEMENTED but the placeholder VALUES are NEVER-SHIP — the installer
  now rejects them outright (CONFIG_INVALID before any mutation).
- **`minimumTLSProtocol = 1.2`** — now dynamically applied (V19).
- **Logging blocks** (ConsoleChannel + FileChannel variants +
  `logging.channels.c1.path = /root/speedtest/OoklaServer.log`): UPSTREAM
  REFERENCE ONLY — the daemon logs to stderr → the systemd journal; the
  hard-coded `/root/speedtest` path is never a dependency and never a
  reason to run privileged. Lab/prod both use journald (the V19 decision
  between the two Part 5.4 options).

**Disposition:** preserved byte-stable as the OFFICIAL REFERENCE BASELINE;
sha256 `97927b69ada4d397d7970f87749b9677f3d55af0b49edc461784e0a73df73dbf`
pinned in `tests/config/parity.sh`; any accidental edit fails CI.

## 2. Active deployment template analysis (`templates/OoklaServer.properties`)

8080-only profile, TLS commented, domains active, tracking keys commented
with official defaults, `httpPorts` (project extension) active. All
deviations from the reference are now DOCUMENTED (configuration reference
§5) and CI-guarded: ports (8080-only for non-registered nodes), TLS pair
(never shipped), `useLetsEncrypt` (never claimed), `httpPorts` (project
extension). The installer fetches exactly this file through the
pinned-release chain (`template_url`, F26).

## 3. Controller `.env` / Node `.env` analysis

See the initial audit §B for the baseline state (stale locators, printf
generation, in-place repair). The V19 corrections:

1. **Rendering** (Part 4.3): `install-core.sh` STEP 4 now fetches the role
   template, renders it with the same-invocation values (python renderer;
   comments and optional keys preserved byte-for-byte from the template;
   quoted values handled; missing-from-template keys appended in a labeled
   block), then STRUCTURALLY verifies the result (every active template key
   present) before proceeding. Controller always renders `NodeActive=1`.
   Intervals stay at the template's documented defaults (the runtime
   enrolls immediately on start; the retry cadence defaults to 30/60/30).
2. **Preservation**: existing `.env` stays byte-for-byte on reruns
   (unchanged, now regression-tested: L5/L7 + T3).
3. **Repair** (legacy keys `STS_MANIFEST_URL`/`STS_EXECUTOR_SOCKET`):
   atomic (staged file validated for duplicates, then `mv`), backed up
   (`.env.repair-<KEY>.backup.<timestamp>` — the KEY names the file so two
   same-second repairs cannot collide), auditable (echo + file).
4. **Locators**: canonical `https://controller.lumajangnetworks.my.id:8080`
   in both templates and `.env.example` — verified against the LIVE signed
   discovery document (`master_api` match, signature valid, 2026-12-13).
   Stale pre-V10 bootstrap note removed from `env.node`.
5. **Validation parity**: installer (`env_kv` DATA parsing, duplicate
   rejection, role/field checks, 8080 rule, TLS pair rule) and Go runtime
   agree on every key (verified for the new keys via `propsIntAny` and
   `minTLSVersion` unit tests).

## 4. Actual configuration precedence (as implemented)

```
command line -config/-state (paths only, from systemd)
  └── OoklaServer.properties   → ports, TLS, domains, tracking
  └── EnvironmentFile=.env     → role, locator seeds, intervals, channel, socket
        └── signed discovery (runtime) → durable controller locator, trust anchor
```

Systemd units carry no configuration values. No undocumented production
overrides (`-ports` is an isolated-test override; production ports come
exclusively from the properties file).

## 5. Installer behavior summary (V19 form)

| Scenario | Behavior |
|---|---|
| Fresh controller install | template `env.controller` fetched (pinned release chain) → rendered with `--advertise/--token` (+`--bind`) → verified vs template → 0600 |
| Fresh node install | template `env.node` → rendered with identity+`--master/--advertise` (TTY collection with defaults when interactive; CONFIG_INVALID when non-interactive without flags) → verified → 0600 |
| Properties (fresh) | deployment template fetched → 0644 |
| Properties (legacy present) | ACTIVE legacy properties adopted byte-identically, all candidates backed up with sha256 ledger |
| Upgrade/rerun | `.env` + properties preserved byte-for-byte; fingerprint marker decides restart |
| Legacy `.env` missing mandatory keys | atomic, backed-up, validated repair |
| TLS pair active | placeholder → CONFIG_INVALID; unreadable/unparseable/mismatched/expired → CONFIG_INVALID (no mutation) |
| https advertise without pair | CONFIG_INVALID |
| Migration | discovery (name+content), verified stop+disable (fail-closed), durable orphan record, TCP+UDP 8080 check, secret-free inventory (fail-closed write) |

## 6. Upgrade-preservation proof

- L5 (idempotent rerun: no restart, identity stable), L7 (uninstall
  preserves state/config), L9 (modes: .env 0600, properties 0644, binary
  0755), M5 (migration rerun: backup-only, inventory appends),
  M6 (rotation-safe upgrade with preserved `.env`), T3 (seeded legacy
  `.env` → repair atomic + backup byte-identical + no duplicates) —
  all green in the installer lab (176 PASS) and CI.

## 7. TLS status summary

- Live: VPS-0 valid LE pair (controller, exp 2027-03-11); VPS-1 valid LE
  pair (node, inherited official); VPS-2 drift (on-disk LE wildcard valid
  to 2027-02-03; running daemon self-signed — restart pending, F-03).
- Installer: validates the pair (parse/match/expiry), rejects placeholders,
  gates https locators.
- Daemon: dynamic TLS floor (`minimumTLSProtocol`), official-parity
  self-signed fallback when NO pair is configured (LAB only in practice).
- Provisioning (the smallest reliable mechanism): operator-run ACME
  (certbot/DNS-01) + properties paths + restart — documented as the
  configuration reference §6; no framework, no daemon added. Let's Encrypt
  support is NOT claimed for the daemon itself.
