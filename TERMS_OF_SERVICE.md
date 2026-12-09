> **BINDING OPERATOR CORRECTION — 2026-12-09:** Read [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) (relative path may differ from this file) before relying on this document. Where any text below conflicts with that amendment, the amendment controls. The binding decisions are: install + explicit acceptance automatically makes every project installation a Swarm member without per-node manual approval; declining means do not install; VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + designated Guest provisioner; VPS-2 and every later installation auto-join; Controller has full root-equivalent remote administrative authority over all accepted members as disclosed at install; Guest is a shared signed metadata/discovery bridge, not a root administrator or payload proxy; one official-client session to VPS-1 must receive real direct DL and UL payload from multiple physical nodes without a single-node mandatory transit relay. This document has not yet been fully line-by-line reconciled merely by this notice; see the reconciliation report for remaining work and evidence.

---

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


## Operator-approved mandatory consent expansion — 2026-12-09 (next ToS version required)

The previous source-matched ToS version (tos-2026-11-29) does NOT establish consent to the materially expanded authority approved on 2026-12-09. Do not silently treat old consent as acceptance of this scope. Before any release implements the new management model, introduce a new versioned ToS identifier (proposed: tos-2026-12-09), bind it into the source consent version, installer prompt and durable consent record, and require fresh explicit acceptance. Decline means installation aborts; there is no install-without-membership mode.

By accepting the new ToS and installing this project, the owner expressly authorizes: (1) automatic membership of this host in the configured Swarm NetworkID without per-node manual approval; (2) sharing signed operational/node metadata and participating in peer/Guest discovery; (3) eligible contribution of this host's native measurement capacity to cooperative sessions; and (4) the Master Controller on VPS-0 to exercise full root-equivalent remote administration over this host for legitimate project operation, including OS/package/security updates, project updates, configuration, service, filesystem, dependency, network/firewall repair, diagnostics, rollback, reboot and owner-assisted manual administration.

This authority is host-wide in technical capability, not restricted to the project directory or a typed command allow-list. It must use strong authentication, authorization, audit, replay protection, revocation, key protection and recovery. It does not transfer host/provider ownership or provider-account credentials. Peers and Cloudflare Guest do not receive root authority. The owner retains provider-account control and out-of-band recovery responsibility. Leave/revocation must terminate Controller authority after trust revocation.

The installer must display this scope before consent and persist the accepted ToS version against the node identity. No implicit consent, prechecked acceptance, or silent upgrade of an existing node is allowed. Existing installations must explicitly re-accept the new version before the expanded privileged management capability is activated.
