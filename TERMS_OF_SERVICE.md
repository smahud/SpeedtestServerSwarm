# Terms of Service — SpeedtestServerSwarm participation

Status: operator-approved policy baseline; unchanged from the V6 beta.2 ToS and matched by the current source consent version. **Version string: `tos-2026-11-29`**
(this exact string is bound into the durable consent record and the
enrollment proof; a material change ships a new version, which makes older
consent records fail closed until re-accepted).

## 1. What you contribute

By enrolling a host you dedicate that machine to running the Swarm's
native speedtest service. Requirements: a dedicated server or virtual
machine (no shared desktops, no mixed workloads on the service ports), a
public IPv4 (IPv6 optional), 8080 TCP+UDP reachable (any additional ports
are OPTIONAL and configured only in OoklaServer.properties — the official
port authority), no traffic shaping on the service ports, and outbound
DNS/HTTPS.

You accept that speedtest traffic will consume the host's bandwidth and may
incur provider costs. **You keep ownership of your host at all times**; the
Swarm's authority covers ONLY the Swarm service on that host, and your
consent is revocable (Section 5).

## 2. Explicit consent (one time, durable, identity-bound)

Enrollment is automatic (no manual approval) but requires EXPLICIT consent,
recorded durably on YOUR host, bound to your node's ed25519 identity and
this version string (consent.json in the state dir; written only by an
operator action such as the installer's `--accept-terms` step or
`speedtestserver --accept-terms`). Merely running the daemon, running as
root, or default env fields do NOT constitute consent, and a node without a
valid durable consent record is refused enrollment by its own agent.

Consent covers:

- dedicated-host commitment and bandwidth/provider costs as above;
- telemetry: node health, measured capacity, latency/loss, software
  version, public network info (ASN/region), coarse location
  (name/city/province/country) — shared with swarm members and the
  controller; NO user-identifying data, NO client identifiers;
- automatic signed software updates (staged rollout, health-checked,
  rollback-protected) — no repeated prompts;
- permitted service maintenance: drain, restart, signed update, rollback —
  via the authenticated control plane, TYPED operations only;
- optional, separately-flagged (`--admin-authorized`): owner-authorized
  controller-side typed administration of the Swarm service files on this
  dedicated host (Section 4).

## 3. What the Swarm never does

- Never executes arbitrary commands, delivers scripts, or opens remote
  shells through the swarm;
- never relays or aggregates measurement payload through the controller,
  the peers, or the Cloudflare guest; per-session cross-VPS aggregation is
  NOT offered (the official CLI pins one endpoint per test);
- never distributes your private keys, exact physical address (protected
  controller-side inventory only), or admin credentials;
- never claims ownership of your host or treats consent as irrevocable.

## 4. Optional administration authorization (dedicated hosts)

If — and only if — you record consent with `--admin-authorized`, you
authorize the controller's OPERATOR to run TYPED, audited maintenance of
the Swarm service on this host (Swarm lifecycle: validated config changes,
diagnostics, drain, restart, repair of project-owned files/services,
signed update/rollback, approved service-related dependency maintenance)
through a narrowly scoped local privilege boundary. This is service
maintenance, not general root access; general root administration of your
host stays with you and your own channels. You may revoke by leaving
(Section 5) or by clearing the consent record. No command propagation
between peers; node/guest processes never administer anything.

## 5. Leaving and revocation

You may leave at any time: `speedtestserver --leave` (best-effort signed
leave announcement; local stop always wins, works offline), or uninstall
(`--uninstall` preserves your identity/consent state by default). After a
leave, your membership is tombstoned (revoked) and cannot be silently
resurrected; re-joining requires a fresh explicit consent record for the
current version.
