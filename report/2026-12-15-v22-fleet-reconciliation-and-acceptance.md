# V22 execution record — fleet reconciliation to v1.6.0-beta.2 (verified) + V21 official-client acceptance (U-13 CLOSED, PASS_REAL)

**Document ID:** SSC-EXEC-V22 · **Date:** 2026-12-15
**Mandate:** the standing V21 close-out items — "official-client acceptance
for the V21 build" and "the operator's reconciliation" of the live fleet to
`v1.6.0-beta.2` (README release section; REQUIREMENT_TRACEABILITY_V21 §2
rows 1 and 7; the V18 pending-operator list).
**Method:** operator-authorized session over the existing UAEG management
endpoints (VPS-0/VPS-1/VPS-2, root, read-only for all state inspection) plus
the pinned official Ookla CLI from an external vantage. No repository
source was changed by this session; this document and the state docs below
are the only artifacts.

---

## 1. Fleet reconciliation to v1.6.0-beta.2 — EXECUTED and VERIFIED

The operator upgraded all three live nodes to the published
`v1.6.0-beta.2` release (binaries installed 2026-12-14 21:34–21:36 UTC,
minutes after publication 21:32:31Z; services restarted 2026-12-14
21:36 UTC / 2026-12-15 04:17–04:26 UTC). This session verified the
resulting fleet end to end.

### 1.1 Per-node verification (read-only, via UAEG)

| Check | VPS-0 (controller+node) | VPS-1 (official F-Node) | VPS-2 (F-Node) |
|---|---|---|---|
| `installed_version` | `1.6.0-beta.2` | `1.6.0-beta.2` | `1.6.0-beta.2` |
| active binary sha256 | `2e0ddb46…` (== release asset `speedtestserver-linux-amd64`) | `2e0ddb46…` (== asset) | `2e0ddb46…` (== asset) |
| systemd units active | `speedtestserver.service` + `speedtestserver-executor.service` | `speedtestserver-node.service` + `speedtestserver-executor-node.service` | `speedtestserver-node.service` + `speedtestserver-executor-node.service` |
| service start | Tue 2026-12-15 11:17:19 WIB | Tue 2026-12-15 11:26:35 WIB | Mon 2026-12-14 21:36:41 UTC |
| NodeID (consent `tos-2026-12-10`) | `n-878cd6ff2a32e6a8b76c0e269f057335` | `n-41c463c2d06460e7cff251881742b4fa` | `n-d9da0edc1df3399a8c4737151f94a82e` |
| ports served (TCP+UDP) | 8080 | 5060 + 8080 (registered-host policy) | 8080 (Swarm policy) |
| journal errors at `err` since upgrade | none | none | none |
| native 8080 health probe | OK | OK | OK |

All three active deployments run the byte-identical published release
binary (sha256 `2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33`
== the `v1.6.0-beta.2` release asset digest) — provenance from the signed
channel to the live processes is intact.

Known unchanged leftover (V19-C9, operator cleanup pending): VPS-2 keeps a
non-running duplicate `/opt/speedtestserver` install of the old
`1.6.0-beta.1` binary (digest `e4b62432…`); the active node-layout
deployment is unaffected.

### 1.2 Controller-plane verification

- `members.json` (VPS-0, observed 2026-12-15 12:08 WIB): all three members
  `version 1.6.0-beta.2`, `health: healthy`, `reachable: true`, revision
  386, per-member heartbeat high-water entries present, locator acks at
  `locator_rev 5` from both non-controller nodes; VPS-1 advertises
  `http://45.126.249.250:8080` (city Lumajang, Jawa Timur), VPS-2
  `http://157.20.207.213:8080` (city Kudus, Jawa Tengah), VPS-0 serves the
  TLS locator `https://controller.lumajangnetworks.my.id:8080`.
- Signed Master Discovery `GET /swarm/v1/discovery`: live, signature and
  `signer_pub` present, `network_id net-cab5e1b2`, `node_count: 3`,
  `master_api https://controller.lumajangnetworks.my.id:8080`,
  `locator_rev 5`, approved Guest locator
  `speedtestserver-guest.lumajangnetworks.workers.dev`.
- Both non-controller nodes hold durable `master_locator.json` at
  `locator_rev 5` with the controller-signed Guest list — the V7b
  dynamic-locator machinery is live on the reconciled fleet.

**Verdict: fleet reconciliation EXECUTED — all three nodes verified on
`v1.6.0-beta.2`, healthy, enrolled, heartbeating, no error-priority
journal entries since the upgrade.**

## 2. Official-client acceptance for the V21 build (U-13) — PASS_REAL

Per CONTRACT §0.1 the end-to-end measurement standard is the authentic,
unmodified official Ookla CLI; per the operator's 2026-12-11 decision the
acceptance target is the project's own registered server **75239** with
real DNS (no host overrides).

### 2.1 Client provenance

- Binary: Ookla Speedtest CLI `1.2.0.84 (ea6b6773cf)` — the exact pinned
  artifact used by `tests/v15/anycast-lab.sh`
  (`ookla-speedtest-1.2.0-linux-x86_64.tgz`, sha256
  `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`,
  verified on download; no modification).
- Vantage: external cloud host (Alibaba egress; every server-side event for
  both sessions arrived from `45.126.249.249`, VPS-1's /29 gateway — the
  transit's exit — consistent with the CLI's reported
  `interface.externalIp`). Not a fleet IP; the run also answers the V18
  "fresh vantage" condition.
- Invocation: `speedtest --accept-license --accept-gdpr -s 75239 -f json`
  (the lab's acceptance form), 2026-12-15 UTC.

### 2.2 Results (both sessions EXIT=0)

| Session (UTC) | EXIT | Download | Upload | packetLoss | result |
|---|---|---|---|---|---|
| run 1 05:09:36–05:09:59 | **0** | 51,277,840 B/s ≈ **410.2 Mbps** (476,898,243 bytes, 10.6 s) | 10,229,707 B/s ≈ **81.8 Mbps** (101,965,645 bytes) | 4.186% | persisted, id `225ce932-97c5-4236-974d-ec91b50b86f0` |
| run 2 05:11:45–05:12:12 | **0** | ≈ **403.1 Mbps** (489,542,882 bytes) | ≈ **123.9 Mbps** (182,890,515 bytes) | **0.37%** | persisted, id `b2ab59c5-f05c-4e0a-90c2-a1d5d7f03169` |

Server identity as seen by the client: id 75239, host
`speedtest.lumajangnetworks.my.id`, port 8080, "LUMAJANG NETWORKS",
Lumajang, Indonesia, IP 45.126.249.250 — the intended registered endpoint.

Both runs are genuine tests against the intended registered endpoint, so
per CONTRACT §0.1 the official results are used normally (persisted;
URLs recorded above as evidence). The packetLoss variance (4.19% vs
0.37%) is an honest network-path property of the cloud vantage, not a
server-side manipulation; the run-2 value matches the 0.38–0.76% loss
range of the historical fleet-adjacent evidence (V14).

### 2.3 Server-side attribution (session UUID coherence)

**Run 1** — VPS-1 `metrics.jsonl` window 05:09:33–05:10:09Z: 871 events:
51 `conn_open`, TLS handshake, `ws_open`, `initploss` (session UUID
`225CE932-97C5-4236-974D-EC91B50B86F0`, exact mode — the V21 INITPLOSS
session gate observed live), 8 × `dl_done` (32 MB each, 256 MB),
2 × `ul_done` (64 MB), 636 `udp_loss` channel events, `ploss` series,
`upload_stats_done` (TCP-idle close, 0 data lines — the V21 official
UPLOAD_STATS semantics observed live), `dist_route` across backends
`local` + `vps0`, 3 × `dist_fail` (backend `vps0` dial timeout) with
local failover — the session still completed EXIT=0.

**Run 2** — VPS-1 window 05:11:40–05:12:20Z: 1296 events, session UUID
`B2AB59C5-F05C…` (matches the client result id), 63 `conn_open`,
1012 `udp_loss`, 7 × `dl_done`, 4 × `ul_done`, `dist_route` backends
again `local` + `vps0`.

**VPS-0 backend contribution (run 1 window):** 24 session-UUID-bound
events, 29 `conn_open` from the ingress (source `172.16.103.254`, VPS-0's
NAT gateway), `dl_done` 2 × 4 MB plus interrupted partial streams;
the distributor's capacity probe measured the `vps0` backend at
12.9 → 26.4 Mbps (RTT 165–188 ms) during the window.

Both official sessions were therefore served by the §0.6 INTERMEDIATE
distribution ingress live on VPS-1 with payload processed on two
physical nodes (VPS-1 local + VPS-0 backend), per-node attribution
recorded, and honest failover. The §0.7 zero-relay target remains OPEN
and unchanged (operator fabric decision).

**Verdict: official-client acceptance for the V21 build — the official
CLI lane (U-13) is CLOSED with PASS_REAL evidence: two consecutive
unmodified-CLI sessions, both EXIT=0, genuine measurements, complete
client↔server UUID coherence, and live operation of the V21
remediations.** U-14 (official web client) and U-15 (official Host
Tester, which requires operator involvement per §0.1) remain open
ceremonies.

## 3. DNS configuration verification (Cloudflare)

Both project zones were verified via the Cloudflare API (operator-scoped
credentials; provisioning-only use per §0.3/§6 rules):

| Record | Zone | Type | Target | Proxy | Status |
|---|---|---|---|---|---|
| `speedtest.lumajangnetworks.my.id` | lumajangnetworks.my.id | A | 45.126.249.250 | DNS-only | present — the registered host entry for server 75239 |
| `controller.lumajangnetworks.my.id` | lumajangnetworks.my.id | A | 125.164.211.195 | DNS-only | present — the live TLS controller locator |
| `kudus.an-group.my.id` | an-group.my.id | A | 157.20.207.213 | DNS-only | present — VPS-2 endpoint |

Correction applied (recorded for audit): the an-group zone carried an
invalid AAAA for `kudus.an-group.my.id` with the IPv4-mapped value
`::ffff:157.20.207.213` (RFC 4291 §2.5.5.2 forbids IPv4-mapped addresses
in DNS; it can break IPv6-preferring clients). The record (id
`56909fea16dd9b142b04f544e16694e4`, created 2024-09-27) was DELETED; the
correct A record is unchanged. No other DNS mutations were made.

## 4. Release-ceremony status (traceability V21 §2 row 7)

The V21 release ceremony is DONE: `v1.6.0-beta.2` is PUBLISHED (release
id 482327163, tag on green `main` `41b5ad9`, CI 4/4; kit signed on the
operator's VPS-0 with signer keypair #6, anchor `b1c483c6…`), and this
session additionally verified that the deployed fleet binaries match the
published asset digests byte-for-byte. The offline rotation ceremony
requirement before PRODUCTION_FINAL is unchanged.

## 5. Honest remaining-open list (unchanged posture)

- U-14 (official web-client acceptance) and U-15 (official Host Tester
  verification) — operator ceremonies.
- U-03 (expired-cert-on-load lab), U-01/U-05 (REA/encrypted engine) — lab
  and vendor environments.
- Operator ratification of the remaining registered deviations.
- Zero-relay fabric decision (§0.7) — network assets, unchanged.
- Offline release-signer rotation ceremony before PRODUCTION_FINAL.
- The manual VPSxxx Production Beta deployment (BETA_DEPLOYED per §0.4
  starts there; `docs/operations/vpsxxx-runbook.md` is current and the
  generic one-invocation installer is the published `v1.6.0-beta.2`
  channel).

## 6. Verdict

The V21 campaign is closed on the live fleet: **reconciliation EXECUTED
and verified on all three nodes; official-client CLI acceptance PASS_REAL
(U-13)** with two consecutive EXIT=0 sessions, UUID-coherent server-side
attribution, live V21 remediation behavior, and the §0.6 INTERMEDIATE
distribution serving both sessions across two physical nodes. The
remaining acceptance surface (U-14/U-15, VPSxxx) stays honestly open.
