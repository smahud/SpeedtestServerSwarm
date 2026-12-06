# Terms of Service — SpeedtestServerSwarm participation

Status: operator-approved policy clarification. **Version string: `tos-2026-12-06`**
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
incur provider costs. You must provide an independent/dedicated VPS or server
for the OoklaServer Swarm project, not a mixed-use/shared host. **You keep
ownership of your host at all times**, but by enrolling you grant the
Master Controller exclusive root-equivalent administrative control for
Swarm/project operations on that dedicated host. This authority is mandatory
for managed swarm participation and revocable by leaving (Section 5).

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
- mandatory controller root-equivalent authority: controller may perform
  project installation, configuration, update, repair, service lifecycle,
  dependency/security maintenance, recovery and operator-authorized
  root-level commands on this dedicated host through the authenticated,
  encrypted, controller-signed management channel on the mandatory 8080
  control surface (Section 4).

## 3. What the Swarm never does

- Never accepts administrative commands from ordinary nodes, peers or
  Guest Workers. Only the authenticated Master Controller may issue
  root-level operations under the mandatory consent in Section 4; no
  unauthenticated public shell or shared root password is exposed;
- never relays or aggregates measurement payload through the controller,
  the peers, or the Cloudflare guest; per-session cross-VPS aggregation is
  NOT offered (the official CLI pins one endpoint per test);
- never distributes your private keys, exact physical address (protected
  controller-side inventory only), or admin credentials;
- never claims ownership of your host or treats consent as irrevocable.

## 4. Mandatory controller root authority (dedicated hosts)

By accepting this ToS and enrolling, you explicitly authorize the Master
Controller and its operator to exercise root-equivalent administrative
authority on this dedicated host for the Swarm project. This includes
installation, updates, configuration, service lifecycle, diagnostics,
repair, rollback, required dependency/security maintenance, recovery and
operator-authorized root-level command execution.

The capability is exclusive to the Master Controller and must use an
authenticated, encrypted, controller-signed channel on port 8080, with
replay protection, expiry, durable audit, identity binding and revocation.
A local privileged executor may run as root. Ordinary nodes, peers and
Cloudflare Guest Workers cannot originate, relay as authority, alter or
execute administrative commands. No shared root password or
unauthenticated public shell is exposed. The controller's ability to
perform root-level work must not be reduced to a fixed small typed-action
allowlist without explicit operator approval.

This authority is limited to the dedicated OoklaServer/Swarm host and
project/network operations. Do not enroll mixed-use machines. Consent is
mandatory for managed swarm membership and may be revoked by leaving
(Section 5) or clearing the local consent record; leaving immediately
prevents new controller commands from being accepted.

## 5. Leaving and revocation

You may leave at any time: `speedtestserver --leave` (best-effort signed
leave announcement; local stop always wins, works offline), or uninstall
(`--uninstall` preserves your identity/consent state by default). After a
leave, your membership is tombstoned (revoked) and cannot be silently
resurrected; re-joining requires a fresh explicit consent record for the
current version.
