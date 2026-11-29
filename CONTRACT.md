# CONTRACT — SpeedtestServerSwarm (current binding product contract)

This is the CURRENT contract of record. It supersedes the historical
`docs/context/` documents (kept intact as history — see
`docs/context/MASTER_PROMPT_...V2.md` and
`docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md`). Where
this file and older documents disagree, this file wins. Honesty rule:
features listed here are IMPLEMENTED and lab-tested unless explicitly
marked otherwise; untested items say so.

## 1. Product and roles

One Go product (`speedtestserver`), one binary, all roles by configuration:

| Role | What runs | How selected |
|---|---|---|
| controller (controller-only) | control plane ONLY on 8080 (no native measurement service, no native candidate advertised) | `STS_ROLE=controller`, NodeActive absent or 0 |
| controller+node | control plane + native node on the same 8080 (single member record `controller+node`, counted once) | `STS_ROLE=controller` + operator-added `NodeActive=1` |
| node | native measurement daemon + swarm agent (gossip/health surface on its 8080) | `STS_ROLE=node` |

**NodeActive (binding rule):** a case-sensitive OPTIONAL controller-only
setting. It does NOT appear in `.env.example` or in any auto-downloaded
default template — not even as a commented placeholder. The operator adds
`NodeActive=1` by hand; `NodeActive=0` or absent means controller-only; a
malformed value is CONFIG_INVALID (exit 78) and never silently activates
the node role. Documentation lives in this file and README only.

## 2. Ports and properties (single authority)

`OoklaServer.properties` is the ONLY port authority. Port 8080 is
mandatory everywhere (fail-closed). Additional ports are OPTIONAL,
configured only in properties, advertised/inventoried with verified
reachability and usable only as genuine fallback. 5060, 8443, 22, and UAEG
ports are never required by the swarm. The controller-only control service
rides 8080. Outbound DNS/HTTPS for bootstrap/updates is not a public
inbound requirement.

## 3. Identity, trust, consent

- Node identity: Ed25519 key generated locally; canonical NodeID
  `n-` + sha256(pub)[:16] hex (128-bit fingerprint), full key binding
  checked at enroll/rejoin; private key stays local (0600, mode-checked).
- Enrollment binds the FULL metadata (endpoint, role, display name,
  coarse location, exact address) into the challenge proof; nonce is
  single-use; role forgery needs an operator grant; revoked members
  cannot re-enroll.
- Consent: durable, identity-bound, version-pinned ToS acceptance
  (`consent.json`); no enrollment without it; malformed/stale records fail
  closed (see TERMS_OF_SERVICE.md, version `tos-2026-11-29`).
- Trust anchors: the controller signer is a persistent Ed25519 key
  (state dir, 0600). All membership data travels ONLY inside
  controller-SIGNED snapshot envelopes (members + revision + MasterAPI +
  network id). Nodes pin the controller signer (STS_TRUST_PUB hex,
  out-of-band) — with the anchor, peers exchange verified snapshots P2P;
  without it, nodes sync directly with the configured controller only.
  A separate release signer key exists for the update channel.
  KNOWN GAP (documented honestly): the offline root-of-trust hierarchy and
  client-certificate validation are NOT implemented; the controller signer
  is the online anchor today. Lab plaintext control via
  STS_TLS_SKIP_VERIFY=1 is a loud, lab-only escape hatch.

## 4. Membership, P2P, self-healing

- Controller: durable registry (members.json, inventory.json), persisted
  writes are fail-visible (an enrollment that cannot persist is not
  acknowledged), health sweeper (suspect/offline transitions), heartbeats
  (signed, clock-skew-bounded, LastSeen durable), reachability probes
  (bounded, known members only, role-aware — controller-only members are
  not native-probed).
- Heartbeat acceptance is REPLAY-SAFE (V4, F18): the controller keeps a
  durable per-member sequence high-water (members.json `hb_high`);
  a heartbeat at or below the accepted high-water is rejected —
  regardless of the 300s skew bound and across controller restarts.
  A failed durable write rolls the in-memory record back — the
  heartbeat is NOT acknowledged (fail-visible) and the rejected
  sequence remains reusable. The agent persists its request sequence
  (agent_seq.json) before each signed request, so a restarting node
  continues above the controller's accepted high-water.
- Nodes: heartbeats + master sync + bounded peer gossip
  (push-pull anti-entropy, per-peer rate limits, dedup). Member records
  enter a node ONLY through verified controller-signed envelopes — a
  malicious peer cannot forge membership. Durable peer cache
  (registry.json): a long-offline node keeps its last-known members;
  recovery is possible while any known peer/seed path exists; without any
  reachable known peer or seed, rediscovery is impossible (stated, not
  hidden). No node promotes itself to controller on controller outage.
- Runtime schedules are INDEPENDENT (V4, F15): enrollment retry,
  heartbeat, master sync and peer gossip each advance on their own
  timer. Peer gossip runs in EVERY agent state (pending and freshly
  restarted included) from the durable peer cache — a controller
  outage never freezes P2P knowledge flow, verified by regression
  test (gossip continues during outage + across cold restart with the
  controller dead; native service and peer gossip continue as stated).
- Dynamic controller locator (V4, F16): every verified snapshot
  envelope carries the controller's MasterAPI; the agent adopts it ONLY
  from strictly-fresher (revision-monotonic) verified envelopes (any
  source: enroll/heartbeat/sync/peer gossip), keeps a durable
  last-known-good copy (master_locator.json) restored on cold restart,
  and tries [active locator, operator seed] as enrollment candidates.
  A controller that moves (old URL dead) is re-learned through peer
  gossip without operator intervention; a forged locator from an
  untrusted key is never adopted (verified by regression test).
- Topology evidence: 100-identity sparse-chain convergence test
  (node81→98→76→54→198 + 95 more in short chains) over real HTTP with
  one-record seeds; multi-process daemon e2e over independent 8080
  sockets (loopback-alias lab; true netns needs a privileged lab).

## 5. Administration and UAEG continuity

- Controller is the only initiator of project maintenance. Typed,
  audited, service-scoped operations only — no generic remote shell, no
  command propagation among peers, no shared root passwords, no hidden
  persistence. The typed-operations execution surface itself is
  IMPLEMENTED ONLY AS THE CONTROL PLANE's SIGNED metadata + heartbeat
  updates so far; the full typed maintenance API (drain/restart/repair)
  is a documented PENDING item (see report/FINAL_SWARM_READINESS.md F11
  status) — MANAGED_READY is therefore NOT claimed.
- Existing UAEG on VPS-0/VPS-1 is a development asset: unchanged,
  untouched, no credential rotation, no port/config change. Nodes never
  require UAEG or another public port to enroll.
- Native network-facing daemon runs least-privilege (system user, hardened
  systemd unit).

## 6. Guest (Cloudflare Worker) — optional, discovery-only

Frozen to DISCOVERY ONLY (direct-edge lanes removed; hybrid migration
deferred). The guest caches the controller-SIGNED coarse discovery
document (no endpoints, no exact addresses, no keys), verifies it with the
pinned signer when configured, serves last-known-good under origin outage
with bounded staleness, backs off on refresh, holds no admin credentials
and relays nothing. No-CF mode is fully supported — nodes are independent
of the guest. Live deployment is OPERATOR-OPTIONAL and currently NOT
deployed (PENDING).

## 7. Installer and lifecycle

Two stable entrypoints, `install-controller.sh` and `install-node.sh`
(pinned release tag), sharing installer/install-core.sh. First run
prepares ONLY the two config templates (.env + OoklaServer.properties) in
a deterministic role workspace and stops in CONFIG_REQUIRED (exit 10) —
no service, no enrollment, no user, no firewall change before both files
are valid. Rerun validates as DATA (dotenv parsed, never sourced),
requires explicit durable consent, installs the sha256-verified binary,
writes a hardened systemd unit (Restart=always, RestartPreventExitStatus=78,
non-root, EnvironmentFile), enables+starts, verifies health and
enrollment status (STATUS= line + exit codes; documented in README).
Reruns are idempotent (no restart without change, no env truncation, no
new identity); failure rolls back without touching state/config;
`--uninstall` preserves state unless `--purge`.

Systemd lifecycle evidence: unit contract + installer lab with a REAL
daemon-spawning systemctl shim; REAL reboot/crash-loop evidence on a real
host is PENDING (operator deploys VPS-2).

## 8. Compatibility and claims

OoklaServer protocol parity (NetGauge, HTTP surface, WS, TLS/ALPN, SSL
properties semantics, UDP, byte accounting, ipTracking) is implemented and
regression-tested against the official binary's empirically documented
behavior (docs/research/ssl-props, tests/e2e). Protocol parity is NOT
official Ookla platform acceptance; per-session cross-VPS aggregation is
NOT offered; multi-user aggregate capacity is the real capability.
Measurement results are never manipulated.

## 9. What is explicitly NOT done yet (honest list)

- Real VPS-2 deployment and real-systemd reboot/crash soak (PENDING —
  operator executes the verified install command).
- Offline root-of-trust hierarchy; client-cert mutual TLS on control.
- Full typed maintenance operations API (drain/restart/repair) — only its
  consent/metadata substrate exists (F22, Phase B).
- Auto-update rewrite (F19, Phase B): auto-update.sh still references
  legacy layout; the role-aware updater with signed version/arch metadata,
  monotonic anti-rollback, transactional swap and crash recovery is
  PENDING. The earlier "anti-rollback checks exist" claim was overstated
  (only an equality test) — reconciled here (F24).
- Signed release chain (F20, Phase B): v1.3.0 assets are binary +
  checksums only; signed manifest/SBOM/provenance and pinned CI
  dependencies are PENDING.
- Installer privilege hardening (F21, Phase B): BINDIR chown to service
  user and unit WORKDIR write remain to be removed; transactional
  installer/update and rollback tests PENDING.
- Durable Cloudflare guest storage (F17, Phase C): worker cache Map is
  per-isolate volatile; KV persistence PENDING. Live CF deployment
  operator-optional (PENDING).
- 100/1000-node runtime lab + resource metrics (F23, Phase C) —
  100-identity simulation is not 100 real daemons.
- Hybrid (direct-edge) migration: FROZEN by decision; legacy experiments
  preserved, not activated.

V4 Phase A closed at lab level (this branch): F15 (gossip during
outage/restart), F16 (dynamic verified locator + durable last-known-good),
F18 (replay-safe heartbeat acceptance + transactional persistence),
F25 (VERSION file). See report/REQUIREMENT_TRACEABILITY.md for the full
matrix and report/2026-11-29-v4-phase-a.md for session evidence.
