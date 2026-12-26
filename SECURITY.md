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

- **Controller identity:** the Controller uses a persistent Ed25519 signer. Nodes pin its PUBLIC key and verify controller-signed membership and discovery records. Ordinary domain/IP/TLS changes do not change the signer or NetworkID.
- **Key separation:** the Controller identity signer and software release signer are distinct. The offline root-of-trust hierarchy and authenticated encrypted control transport are known gaps until implementation evidence closes them. Cryptographic root-of-trust terminology is distinct from OS root privileges.
- **Enrollment and consent:** exactly one project NetworkID/fleet exists. VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision; persist that approval against their existing NodeIDs without a second prompt. VPS-2 and all future project installs require explicit same-invocation ToS acceptance before mutation. Every project VPS automatically becomes a native member; no installed non-member state exists.
- **Controller host administration:** the Master Controller has full root-level administration authority over every project VPS, including VPS-0 itself, VPS-1, VPS-2 when deployed and all future project nodes. The listed OS/package updates, dependency repair, project/OoklaServer updates, configuration, systemd, firewall/network changes, diagnostics, repair, recovery and rollback are examples, not an exhaustive allowlist; arbitrary root-level commands/scripts are within the delegated host authority.
- **Privileged execution safeguards:** commands travel over authenticated/encrypted transport in Controller-authorized signed task envelopes bound to NetworkID + target NodeID, with expiry, sequence/nonce replay protection, durable audit, protected output and secret redaction. A root-owned local executor is separated from the least-privilege public daemon. No shared root password, unauthenticated public shell or per-command owner prompt.
- **Authority isolation:** only the Master Controller may originate administration tasks. Peers may relay verified discovery/membership information but cannot create or execute admin authority. Guest Workers are discovery-only and never receive root credentials, private keys, operator bearer tokens or host-admin authority.
- **Data plane:** each native Swarm Node independently serves Ookla-compatible measurement traffic. Controller, peer and Guest do not relay measurement payload as authority. Per-connection state stays with the socket owner; spoofed-IP UDP loss datagrams are dropped.
- **Updates:** releases and administrative packages/scripts must be signature/digest verified, version-bound and health-checked; failures must roll back to last-known-good. The Controller may schedule system/project updates under the approved host-admin delegation.

## Host hardening expectations

Dedicated machine; no unrelated application or tenant workloads; least-privilege measurement/control daemon; separate root-owned privileged executor; root-owned executable/configuration and protected secrets; writable state isolated to required paths; hardened systemd units; firewall limited to required service/management ports; no competing service on Ookla ports. Port 8080 is the only mandatory inbound Swarm port unless the official Ookla configuration requires an explicitly reviewed additional port.

The privileged executor must not expose an unauthenticated network shell. It accepts only authenticated/encrypted, Controller-signed, target-bound, expiry-bounded and replay-protected tasks for the single canonical project NetworkID. NetworkID/NodeID are cryptographic target checks, not a membership opt-in or carve-out; every project VPS is in this fleet. All execution is audited; secret output is redacted. Local leave disables it immediately, including while offline. UAEG may remain as approved management infrastructure but is not a runtime dependency.

**Implementation status (V49, 2026-12-27 — supersedes the earlier "not
currently implemented" note):** the P0-C channel described above IS
implemented and deployed: sealed, Ed25519-signed, target-bound,
expiry-bounded, replay-protected admin tasks (`internal/admintask`), the
root-owned executor with a durable journal and secret redaction
(`internal/executor`), and the operator HTTP surface
(`internal/control/admintasks.go`). The remaining hardening backlog from
the V49 security audit is tracked in
[report/V49_PHASE1_IMPLEMENTATION_AUDIT.md](report/V49_PHASE1_IMPLEMENTATION_AUDIT.md)
(unauthenticated node-side task-status reads, plain-HTTP trust bootstrap,
routelink lease verification, inbound rate limiting) — each queued for an
operator decision; none is silently waived.

## What we will never do

Ship secret material in the repository, embed management credentials in the binary, weaken TLS verification, accept unverifiable update artifacts, expose an unauthenticated public shell, distribute shared root passwords, or let a Guest Worker or ordinary peer acquire Controller host-administration authority. Controller-authorized root tasks on every project VPS are permitted and required under the approved ToS.
