# Canonical configuration reference — SpeedtestServerSwarm (V19)

**Document ID:** SSC-OPS-CONFIG-REF  
**Status:** OPERATIVE (V19 Part 4/11; supersedes scattered configuration notes)  
**Applies to:** release `v1.6.0-beta.1` sources and the V19 main branch  
**Authority chain:** CONTRACT §2/§7 → this reference → templates → rendered files

---

## 1. The two configuration files (and only two)

Every Controller and Node installation is configured by exactly TWO files.
Systemd carries ONLY the file paths and durable state paths — it is never a
second configuration database.

| File | Authority over | Written by |
|---|---|---|
| `/opt/speedtestserver/.env` (controller) or `/opt/speedtestserver-node/.env` (node) | Swarm role, controller locator, node identity metadata, intervals, channel URLs, executor socket | The installer RENDERS it from `templates/env.controller` / `templates/env.node` (same invocation); afterwards it is operator-owned and preserved byte-for-byte on upgrades |
| `/opt/speedtestserver[-node]/OoklaServer.properties` | Native measurement ports, TLS certificate pair, allowed domains, IP tracking, protocol limits | Fresh install: the deployment profile `templates/OoklaServer.properties`; migration: the ACTIVE legacy properties are adopted byte-identically; afterwards operator-owned and preserved on upgrades |

Production service form (already what the installer writes):

```ini
EnvironmentFile=/opt/speedtestserver/.env
ExecStart=/opt/speedtestserver/bin/speedtestserver \
  -config /opt/speedtestserver/OoklaServer.properties \
  -state /var/lib/speedtestserver
```

`-ports` remains an isolated-test override only; production port
configuration comes exclusively from `OoklaServer.properties`.

### 1.1 File status matrix

| File in the repository | Status | Purpose |
|---|---|---|
| `OoklaServer.properties` (repo root, 169 lines) | OFFICIAL REFERENCE BASELINE — byte-stable, sha256-pinned by `tests/config/parity.sh` | The operator-uploaded official Ookla sample. Reference for key names/semantics. NEVER a deployment profile: it intentionally ships ACTIVE `<change_to…>` TLS placeholders and a `logging.channels.c1.path = /root/speedtest/OoklaServer.log` value. |
| `templates/OoklaServer.properties` (43 lines) | ACTIVE DEPLOYMENT PROFILE | What a fresh install actually receives. 8080-only, TLS pair commented out, no placeholders. Deviations from the reference are documented in §5. |
| `templates/env.controller` | CONTROLLER .env SOURCE | Rendered by `install-controller.sh` in the same invocation that collects the required values. |
| `templates/env.node` | NODE .env SOURCE | Rendered by `install-node.sh`; missing required inputs are collected interactively on a TTY (fail-closed when non-interactive). |
| `.env.example` | HISTORICAL REFERENCE | Documents both roles + the legacy-key mapping. Not used by the installer. |

## 2. Controller `.env` (rendered from `templates/env.controller`)

### Required (installer fills or collects)

| Key | Meaning / rendering |
|---|---|
| `STS_ROLE=controller` | Fixed by the template. |
| `NodeActive=1` | Fixed by the template (P0-INSTALL-04; controller-only is CONFIG_INVALID in production). |
| `STS_CONTROL_TOKEN` | Operator admin bearer for `/swarm/v1` admin routes. `--token` flag or auto-generated (`openssl rand -hex 24`). NEVER in Git. |
| `STS_ADVERTISE_ENDPOINT` | The controller's advertised control endpoint (discovery seed). `--advertise` flag (required). Canonical live locator (V44 correction, 2026-12-25): `https://speedtest.yapsidarussalam.or.id:8080` — VPS-0's own domain, matching CONTRACT §0.2.1's bootstrap locator and the signed discovery `master_api`. https:// requires a valid TLS pair covering THIS hostname in the properties (installer-verified; VPS-0: the Let's Encrypt pair `/etc/speedtestserver/tls/le-*.pem`, certbot-renewed, covers the domain). |
| `STS_MANIFEST_URL` | Signed-update manifest channel. Rendered to the pinned release tag URL. |
| `STS_EXECUTOR_SOCKET` | Root-owned privileged executor socket. Rendered to the role's standard path. |

### Optional (template documents defaults; runtime defaults apply when commented)

`STS_HEARTBEAT_INTERVAL=30`, `STS_GOSSIP_INTERVAL=60`,
`STS_ENROLL_INTERVAL=30`, `STS_BIND_HOST=` (multi-homed/lab).

### V59 — verified node intelligence (controller role; runtime-only keys)

| Key | Meaning |
|---|---|
| `STS_NODE_INTEL` | `1` (default) enables the classification/registration-verification engine (`internal/control/nodeclass.go`): bounded periodic verification of every member's official-registration evidence against the fixed platform config API, with the operator declaration surface `PUT /swarm/v1/admin/classification` and the runtime inventory view `GET /swarm/v1/admin/nodes` (operator bearer). `0` disables — the "no external queries" lab posture. |
| `STS_NODE_INTEL_INTERVAL` | Engine cadence, Go duration, default `30m`. Failure backoff is bounded at 4×; there are NEVER queries on the heartbeat path. |


## 3. Node `.env` (rendered from `templates/env.node`)

### Required (flags or interactive TTY collection; non-TTY without flags fails closed)

| Key | Meaning |
|---|---|
| `NodeName`, `NodeAddress`, `NodeCity`, `NodeProvince`, `NodeCountry` | Display/coarse location (visible to the swarm) + exact address (controller-protected inventory only). Flags `--name/--address/--city/--province/--country` or documented defaults. |
| `STS_ROLE=node` | Fixed by the template. |
| `STS_MASTER_API` | Controller locator seed. `--master` flag; TTY default = the canonical fleet locator. The signed discovery record is the durable authority after bootstrap (dynamic locator, V4 F16). |
| `STS_ADVERTISE_ENDPOINT` | This node's externally reachable native endpoint. `--advertise` flag; TTY default guesses the public IPv4. |
| `STS_MANIFEST_URL` | Same channel semantics as the controller. |
| `STS_EXECUTOR_SOCKET` | Node executor socket path. |

### Optional

`STS_TRUST_PUB` (64-hex controller signer pin — LEAVE UNSET: the installer
auto-bootstraps it from the SIGNED discovery document, V10 §6.4; manual pin
is the documented override), `STS_REGION`, the three intervals
(defaults 30/60/30), `STS_BIND_HOST`, `STS_TLS_SKIP_VERIFY=1` (LAB ONLY).

### Runtime-only keys (not in templates; set per deployment)

`STS_DISTRIBUTOR_BACKENDS` / `STS_DISTRIBUTOR_FROM_SWARM` /
`STS_DISTRIBUTOR_LOCAL_WEIGHT` / `STS_DISTRIBUTOR_PROBE_BYTES` — REMOVED
(V25, zero-relay mandate F01): the V8 ingress-relay no longer exists in
the product; setting any of these keys is CONFIG_INVALID (exit 78) at
startup.

`STS_SERVING_GATE=1` (optional, F02 fail-closed gate): the measurement
plane refuses all TCP/UDP measurement traffic until the swarm route agent
reports an ACTIVE fabric route lease; without an enrolled agent the gate
stays closed. Default unset = development standalone serving (the
operator fabric decision F05 is open; production templates do not set it
yet).

`STS_PONG_STEER_CAPACITY_MBPS` — **REMOVED (AUD-35, V34 §2, 2026-12-19)**:
the V33 bounded PONG-delay steering was removed from the product — an
artificial delay that influences official-client server selection is
ranking/latency manipulation, banned in production and in evidence runs
alike. ANY value of this key is now `CONFIG_INVALID` at startup (a legacy
`.env` can never silently re-enable a selection-affecting delay); remove
the key from existing deployments. Regression proof: `cmd/speedtestserver`
`TestValidateNoSelectionDelayConfig` (rejection matrix) and
`internal/native/pong_ban_test.go` (PONG round-trips stay immediate —
25 consecutive probe-shaped PINGs, worst RTT far below the E5b-proven
200 ms steering magnitude). The legitimate capacity telemetry (the
heartbeat capacity fields' REAL measured-throughput EWMA) is unchanged.

`SPEEDTESTSERVER_METRICS`, `STS_ROUTE_ENABLED` (route leases; default OFF,
fail-closed — only for a verified production fabric),
`STS_GUEST_BOOTSTRAP`, `STS_EXTRA_ENDPOINT_PORTS` (controller).

### V64 — C-3′ steering keys (default OFF; operator-only, not in the templates)

Controller role (target-bound steering-lease scheduler; see
[steerscheduler.go](../../internal/control/steerscheduler.go) and
[c3-prime-node-controlled-steering.md](../architecture/c3-prime-node-controlled-steering.md)):

- `STS_C3_ENABLED=1` — enable the C-3′ scheduler + the DNS-bound
  target-identity keeper. Requires ALL of the following (fail-closed,
  `CONFIG_INVALID` exit at startup on any gap).
- `STS_C3_TARGET_HOSTNAME` — the OFFICIAL registered FQDN of the target
  F-Node (e.g. `speedtest.lumajangnetworks.my.id`). An IP literal is
  REFUSED: the whole point is the DNS-bound dynamic identity. Resolved
  live (multi-vantage DNS + full-verification TLS probe) by the keeper;
  leases re-bind automatically when the identity rotates.
- `STS_C3_SERVER_ID` — the official Ookla Server ID recorded on every
  lease (advisory, for the audit trail).
- `STS_C3_TARGET_NODE_ID` — optional explicit target swarm NodeID
  (default: matched from membership by endpoint hostname; if neither
  matches, issuance refuses — an unaudited target is never served).
- `STS_C3_WORKERS` — the worker NodeID allow-list (comma-separated).
  REQUIRED when enabled: source-address serving authority is granted
  per worker and NEVER implied by membership. The target node itself is
  always excluded (it is the ingress and serves via its own localnode
  path).
- `STS_C3_TRANSPORT` — `fou-ipip` (default) | `vxlan` | `direct` — the
  V61-proven kernel steering path class.
- `STS_C3_IFACE` — the worker-side steering interface the lease
  authorizes for the DNAT match (default `tunl0`; the VPS-2 LXC class
  uses its vxlan device).
- `STS_C3_LOCAL_PORT` — the worker daemon measurement port (default
  8080).
- `STS_C3_TTL_SEC` — steering-lease lifetime (60..86400; default 240).

Node role (the worker-side C-3′ appliance; the agent wires it to the
root-owned executor's typed `steerlink` op):

- `STS_C3_LOCAL_IP` — the worker daemon's local serving address used as
  the DNAT destination (default: auto-detected primary IPv4; must be an
  address of the host — the executor fail-closes on foreign addresses).
- `STS_C3_BACKEND` — `iptables` (default) | `nft` — the host's rule
  backend (the VPS-2 LXC nat table is nft-only; V61 finding).

Restart class: all `STS_C3_*` keys are read at startup (restart).

## 4. `OoklaServer.properties` — property support matrix (V19 Part 5.5)

Every key of the official reference baseline, classified against the GO
daemon (`cmd/speedtestserver/main.go`, `internal/configfile`,
`internal/native`, `internal/httpapi`). Labels: **IMPLEMENTED**,
**IMPLEMENTED WITH DEVIATION**, **UPSTREAM REFERENCE ONLY**,
**NOT IMPLEMENTED**, **PROJECT EXTENSION**, **NEVER-SHIP**.

| Key (reference value) | Classification | Notes |
|---|---|---|
| `OoklaServer.tcpPorts = 5060,8080` | IMPLEMENTED | All ports bound with full protocol parity. 8080 mandatory (fail-closed). **V55 (2026-12-29): the reference value `5060,8080` is the official sample; the Swarm's deployment template and the MISSING-FILE code default are 8080-ONLY** (binding operator decision V55-03 — 5060 is never a silent fallback; adding it is an explicit per-host operator configuration for the external registered-host compliance case, see the addendum §6). |
| `OoklaServer.udpPorts = 5060,8080` | IMPLEMENTED (V20) | Parsed + validated + INDEPENDENTLY BOUND: UDP listeners bind the udpPorts list, TCP listeners bind tcpPorts (official semantics). Same-set configurations behave identically to before. |
| `OoklaServer.httpPorts` | PROJECT EXTENSION | Not an official key. Parsed, validated (8080 mandatory), logged; the daemon multiplexes HTTP compatibility on every configured port, so no separate HTTP listener exists. Kept for configfile parity of the V18 profile. |
| `OoklaServer.useIPv4` / `OoklaServer.useIPv6` | IMPLEMENTED (V20) | Family gating: both true (default) → dual-stack wildcard; IPv4-only → `0.0.0.0`; IPv6-only → `::`. `STS_BIND_HOST` still wins when set. |
| `OoklaServer.addresses` | FAIL-CLOSED (V20) | Only the default wildcard value (`0.0.0.0, ::`) is accepted; anything else is CONFIG_INVALID (the official daemon's handling of this key is a verified defect, upstream F-28). Use `STS_BIND_HOST` for explicit binding. |
| `OoklaServer.allowedDomains` | IMPLEMENTED WITH DEVIATION | Effective domain list = `allowedDomains` ∪ `{*.ookla.com, *.speedtest.net, *.speedtestcustom.com}` unless `OoklaServer.excludeDefaultDomains=true` (also honored). Used for CSP `connect-src`, `crossdomain.xml`, CORS — not an IP firewall. Project hostnames (e.g. controller) are therefore served correctly even when only Ookla domains are listed. |
| `OoklaServer.userAgentFilterEnabled` | IMPLEMENTED | Parsed and carried into the HTTP surface (F-26 semantics). |
| `OoklaServer.workerThreadPool.capacity` | NOT IMPLEMENTED | Go runtime scheduler; no fixed worker pool. Harmless if present. |
| `OoklaServer.workerThreadPool.stackSizeBytes` | NOT IMPLEMENTED | ditto |
| `OoklaServer.enableAutoUpdate = true` | UPSTREAM REFERENCE ONLY | The official binary auto-updates itself from install.speedtest.net. This project's update channel is the SIGNED manifest updater (`auto-update.sh`, sha256-pinned by the installer) — the key is not consumed by the Go daemon. |
| `OoklaServer.ipTracking.gcIntervalMinutes = 5` | IMPLEMENTED | Reference defaults applied when > 0. |
| `OoklaServer.ipTracking.maxIdleAgeMinutes = 35` | IMPLEMENTED |  |
| `OoklaServer.ipTracking.slidingWindowBucketLengthMinutes = 5` | IMPLEMENTED |  |
| `OoklaServer.ipTracking.metricTopIpCount = 5` | UPSTREAM REFERENCE ONLY | Metrics upload endpoint not part of this daemon. |
| `OoklaServer.ipTracking.maxConnPerIp = 500` | IMPLEMENTED | Per-IP admission + byte accounting (native mux). |
| `OoklaServer.ipTracking.maxConnPerBucketPerIp = 20000` | IMPLEMENTED |  |
| `OoklaServer.clientAuthToken.denyInvalid = true` | IMPLEMENTED WITH DEVIATION | Behavior hard-wired to the deny-invalid semantics: 3-token HELLO with a JWT-shaped, unexpired token → HELLO; a malformed token disconnects (`Disconnect Exception: JWT parsing failed` parity). The property value is not read (true/false behave the same). |
| `OoklaServer.websocket.frameSizeLimitBytes = 5242880` | IMPLEMENTED (V20) | WS frame bound, NOW HONORED from the properties file (previously hard-coded to the default); invalid values fail closed. |
| `OoklaServer.http.maxHeadersSize = 65536` | PARSED (inert) + ENFORCED OFFICIAL DEFAULT (V21) | Read via `propsIntAny` (documentation/observability only): the OFFICIAL key wins; the legacy project key remains accepted. V21 differential F4d: **the key is INERT in the official binary** — the enforcement is a fixed PER-HEADER-VALUE bound of 8192 bytes (value 8192 accepted, 8193 answers the minimal 400; two 5 KB headers pass). The Go daemon enforces exactly the official behavior. |
| `OoklaServer.ssl.useLetsEncrypt = true` | UPSTREAM REFERENCE ONLY | The official binary performs automated Let's Encrypt provisioning AFTER the server is submitted to Ookla (account.ookla.com flow). This daemon has NO internal ACME issuer: with no custom pair it generates a SELF-SIGNED certificate (official fallback parity) — never publicly trusted. Do not set `true` and expect a public certificate. Production TLS = operator-provisioned pair (§6). |
| `openSSL.server.certificateFile = <placeholder>` | IMPLEMENTED + NEVER-SHIP placeholder | The placeholder VALUE (`<change_to…>`) is rejected by the installer (CONFIG_INVALID) — it only exists in the reference baseline. With a real pair: chain loaded, TLS on all ports. |
| `openSSL.server.privateKeyFile = <placeholder>` | IMPLEMENTED + NEVER-SHIP placeholder | ditto (pair must match — installer-verified). |
| `openSSL.server.minimumTLSProtocol = 1.2` | IMPLEMENTED (V19) | Applied dynamically: `1.2`/`1.3` honored; `1.1`/`1.0` REFUSED with a loud log (floor stays TLS 1.2 — Go crypto/tls gates them anyway); unrecognized values default to 1.2. |
| `logging.loggers.app.channel.class = ConsoleChannel` etc. | UPSTREAM REFERENCE ONLY | The Go daemon logs to stderr → the systemd journal. `logging.*` keys are not consumed (Poco channels do not exist here). The reference's `logging.channels.c1.path = /root/speedtest/OoklaServer.log` is upstream-reference-only: never a dependency, never a reason to run as root. Log persistence/rotation = journald (`SystemMaxUse` etc.). |
| `logging.channels.c1.*` | UPSTREAM REFERENCE ONLY | ditto |

## 5. Documented deviations (deployment profile vs official reference)

Guarded by `tests/config/parity.sh` (CI step; 16 assertions):

1. **Ports**: profile = `8080` only; reference = `5060,8080`. Reason:
   CONTRACT §2 — 8080 is the only mandatory inbound Swarm port. The OFFICIAL
   requirement (5060+8080 TCP+UDP) applies to REGISTERED speedtest.net hosts
   (VPS-1, server 75239 — see the port-policy decision report). New nodes
   are not registered hosts; adding 5060 later is a properties edit.
2. **TLS pair**: commented in the profile; ACTIVE placeholders in the
   reference. Reason: placeholder values are never valid config; the
   installer validates real pairs (match + expiry) before any mutation.
3. **`useLetsEncrypt`**: commented in the profile; ACTIVE `true` in the
   reference. Reason: no internal ACME issuer exists in this daemon.
4. `httpPorts` is a project extension (not an official key).

## 6. TLS configuration (production)

1. Obtain a certificate for the serving hostname (operator action; e.g.
   `certbot certonly` with DNS validation — the existing live pair on
   VPS-0, `/etc/speedtestserver/tls/controller-fullchain.pem`, was
   provisioned this way and expires 2027-03-11).
2. Point the properties at the pair (`openSSL.server.certificateFile` /
   `openSSL.server.privateKeyFile`) — never at `.env`, never in Git.
3. Rerun/verify via the installer: it validates readability, parsing,
   certificate↔key matching, and expiry (fails closed on mismatch/expiry —
   no silent self-signed downgrade at install time), and refuses an
   `https://` `STS_ADVERTISE_ENDPOINT` without a valid pair.
4. Renewal: rerun the ACME renewal (certbot timer or manual), then
   `systemctl restart speedtestserver[-node]` — the daemon loads the pair
   at startup. There is no in-process reload; a restart is the documented
   apply step (bounded, idempotent via the installer's no-change detection).
5. The self-signed fallback (no pair configured at all) is official-binary
   parity and is only acceptable for LAB use; production locators are
   advertised only with verified pairs (installer-enforced).

## 7. Permissions

| Path | Owner | Mode |
|---|---|---|
| `.env` | root | 0600 |
| `OoklaServer.properties` | root, readable by the service account | 0644 (profile) / adopted legacy preserved |
| `bin/`, `trust/` | root | 0755 / 0644 |
| TLS private key | root (installer-managed path: root:<service user>) | 0640 installer-managed path; otherwise operator-owned — the installer VERIFIES the daemon service user can read cert+key (runuser live check as root, static permission math + ACL rescue otherwise) and fails closed with remediation instead of a silent self-signed downgrade (V20) |
| state dir | service user | 0755 (daemon-writable ONLY there) |

`/.env` is git-ignored (never committed; templates stay tracked).

## 8. Validation, upgrade and repair behavior

- `.env` is parsed as DATA (never `source`d); duplicate keys →
  CONFIG_INVALID; quoted values honored; no inline comments.
- Fresh install → rendered from the release role template; the rendered
  file is STRUCTURALLY verified against the template (every active
  template key present) before the install proceeds.
- Upgrade/rerun → existing `.env` and properties preserved byte-for-byte.
- Legacy `.env` missing `STS_MANIFEST_URL` / `STS_EXECUTOR_SOCKET` →
  ATOMIC repair: pre-repair bytes backed up next to the file
  (`.env.repair-<KEY>.backup.<ts>`), staged file validated (no duplicates)
  before the `mv` swap.
- The same invocation collects all required inputs (flags or TTY);
  non-interactive without flags fails closed (CONFIG_INVALID) — never a
  silent guess.

## 9. Reload/restart semantics

| Change | Apply |
|---|---|
| `.env` values (intervals, locator, token) | `systemctl restart` the daemon unit (idempotent installer rerun detects the fingerprint change and restarts) |
| `OoklaServer.properties` ports/domains | restart (no SIGHUP reload) |
| TLS pair renewal | renewal + restart (§6.4) |
| Route/fabric keys | restart + verified lease machinery (STS_ROUTE_ENABLED default OFF) |

## 10. Where each decision comes from

| Responsibility | Authoritative source |
|---|---|
| Swarm role, intervals, locator seeds, channel, socket | `.env` |
| Controller locator (durable) | signed discovery record (`master_api`), adopted only from strictly-fresher verified envelopes |
| Node identity metadata | `.env` + protected controller inventory |
| Measurement ports, TLS, allowed domains, IP tracking | `OoklaServer.properties` |
| Trust anchors | embedded release anchor (installer) / pinned controller signer (bootstrap) |

No value is maintained in two independent places; systemd carries paths
only; undocumented command-line overrides are not part of production.
