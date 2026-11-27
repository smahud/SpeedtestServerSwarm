# Security policy

## Reporting

Report vulnerabilities privately to the repository owner via GitHub
security advisories ("Report a vulnerability" on this repository's Security
tab). Do not open public issues for vulnerabilities. Reports are handled
personally by the operator; there is no formal bounty program.

## Threat model highlights

- **Trust plane:** root ed25519 key is offline-operator-held. Manifests and
  policies are ed25519-signed; rollback, replay, expiry, and foreign-network
  attacks are rejected in code and covered by tests (S01).
- **Enrollment:** automatic but consent-gated and identity-proofed
  (challenge signed by the node's key). Resource-bounded admission
  (MaxConnections, per-IP session caps, 1 MiB line cap, UDP datagram cap).
- **Control plane:** authenticated HTTPS only; no unauthenticated admin
  listener; typed service-lifecycle operations only — the control plane has
  NO general command-execution capability by design.
- **Data plane:** no shared secret in the repo; per-connection state stays
  with the socket owner; spoofed-IP UDP loss datagrams are dropped.
- **Updates:** signed manifest + SHA-256 + fail-closed verification; on
  health-check failure after update, automatic rollback to last-known-good.

## Hardening expectations for hosts

Dedicated machine; least-privilege service user; systemd protections as
shipped in `install.sh` (NoNewPrivileges, ProtectHome, ProtectSystem=strict,
PrivateTmp); firewall limited to service ports; no other services sharing
the speedtest ports.

## What we will never do

Ship secret material in the repository, embed management credentials in the
binary, weaken TLS verification, or accept unverifiable update artifacts.
