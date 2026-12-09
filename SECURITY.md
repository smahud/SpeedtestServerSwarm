> **BINDING OPERATOR CORRECTION — 2026-12-09:** Read [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) (relative path may differ from this file) before relying on this document. Where any text below conflicts with that amendment, the amendment controls. The binding decisions are: install + explicit acceptance automatically makes every project installation a Swarm member without per-node manual approval; declining means do not install; VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + designated Guest provisioner; VPS-2 and every later installation auto-join; Controller has full root-equivalent remote administrative authority over all accepted members as disclosed at install; Guest is a shared signed metadata/discovery bridge, not a root administrator or payload proxy; one official-client session to VPS-1 must receive real direct DL and UL payload from multiple physical nodes without a single-node mandatory transit relay. This document has not yet been fully line-by-line reconciled merely by this notice; see the reconciliation report for remaining work and evidence.

---

# Security policy

## Reporting

Report vulnerabilities privately to the repository owner via GitHub
security advisories ("Report a vulnerability" on this repository's Security
tab). Do not open public issues for vulnerabilities. Reports are handled
personally by the operator; there is no formal bounty program.

## Canonical security boundaries

Read [CONTRACT.md](CONTRACT.md) and
[the canonical roles and authority model](docs/architecture/roles-and-authority.md)
before changing security-sensitive code. The project has one Master
Controller, native Swarm Nodes on VPS hosts, and optional Guest Discovery
Workers on Cloudflare. Master Discovery is an API served by the Controller;
a Guest Worker is never a node, controller replica or administrator.

## Threat model highlights

- **Controller identity:** the Controller uses a persistent Ed25519 signer.
  Nodes pin its PUBLIC key and verify controller-signed membership and
  discovery records. Ordinary domain/IP/TLS changes do not change the
  signer or NetworkID.
- **Key separation:** the controller identity signer and software release
  signer are distinct. The offline root-of-trust hierarchy and mutual
  client-certificate control transport remain known gaps; do not claim
  those controls are complete. Cryptographic root-of-trust terminology
  does not imply OS-root access to a host.
- **Enrollment:** automatic but explicit-consent-gated and identity-proofed
  (challenge signed by the node's own key). Consent is durable,
  identity-bound and versioned; current ToS/source version is
  `tos-2026-11-29`. Dedicated-host declaration is required. Optional
  typed administration requires separate `--admin-authorized` consent.
- **Control plane:** authenticated operator administration; controller-
  signed, expiry/replay-protected typed maintenance operations only
  (`drain|resume|restart|repair|diagnostic`). The Swarm does not provide
  general remote shell or arbitrary command execution. General OS/root
  administration, if needed, remains on a separate legitimate
  owner-provisioned authenticated channel outside the public Swarm
  protocol.
- **Node/peer boundary:** peers may relay verified controller-signed
  state but cannot create policy, promote themselves to Controller,
  issue maintenance or obtain another node's credentials.
- **Guest Worker:** optional Cloudflare discovery cache only. It receives
  the controller PUBLIC trust key, never the private signer, operator
  bearer, Cloudflare deployment token, node private key or host-admin
  credentials. It cannot enroll/revoke nodes, sign policy, issue commands
  or relay measurement payload. Current `POST /publish` validates the
  record signature, not the publishing caller's NodeID. The origin-refresh
  path can cache/serve an `unverified` record when TRUST_PUB is absent;
  with an anchor it verifies signature but does not yet enforce full
  NetworkID/freshness/monotonicity/revocation policy. The Agent Guest
  consumer also lacks full NetworkID/freshness/expiry/revision validation.
  Therefore current Guest source is not yet trusted end-to-end recovery;
  fail closed until F31/T20 is implemented and tested.
- **Data plane:** each native Swarm Node independently serves Ookla-
  compatible measurement traffic. No shared secret is placed in the
  repository; per-connection state stays with the socket owner; spoofed-IP
  UDP loss datagrams are dropped. Measurement payload never passes through
  Controller, peer or Guest.
- **Updates:** signed manifest + SHA-256 + fail-closed verification; on
  health-check failure after update, automatic rollback to last-known-good.

## Host hardening expectations

Dedicated machine; least-privilege service user; root-owned executable and
configuration; writable state isolated to the state directory; systemd
protections as shipped by the installer (NoNewPrivileges, ProtectHome,
ProtectSystem=strict, PrivateTmp); firewall limited to service ports; no
other services sharing the speedtest ports. Port 8080 is the only
mandatory inbound Swarm port. Existing UAEG and unrelated services are
protected and are not dependencies for a new node.

The Controller does not receive mandatory root-equivalent authority over
every node. The optional typed-maintenance consent does not grant general
host-root access. Do not add such authority or change the ToS version
without explicit dated operator approval and matching source/test changes.

## What we will never do

Ship secret material in the repository, embed management credentials in
the binary, weaken TLS verification, accept unverifiable update artifacts,
provide public arbitrary shell execution, or let a Guest Worker or ordinary
peer acquire controller/admin authority.
