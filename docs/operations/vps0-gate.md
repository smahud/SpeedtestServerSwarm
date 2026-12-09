# VPS-0 Acceptance Gate — Master Controller + Native Node

**Purpose:** Current deployment gate for VPS-0.  
**Status:** Target gate; not a deployment authorization.  
**Canonical host role:** Master Controller + native Swarm node, counted once.

## 1. Required conditions before VPS-0 can be called compliant

### Architecture and membership
- [ ] VPS-0 runs the only Master Controller.
- [ ] VPS-0 also runs the native Ookla-compatible measurement service and Swarm Agent.
- [ ] It has one durable NodeID/member record, not separate Controller and node identities.
- [ ] The Controller+node role is the default installer behavior; no manual NodeActive=1 setting.
- [ ] It participates in health/capacity, P2P and Guest discovery like other nodes.
- [ ] It remains the only policy/membership authority.

### Consent and root management
- [ ] New ToS version includes automatic membership and full root-equivalent Controller authority.
- [ ] Existing consent is not silently reused; VPS-0 owner explicitly accepts the new version.
- [ ] Controller can authenticate to every accepted member's privileged management agent.
- [ ] Root jobs are signed, replay-protected, expiring, idempotent and audited.
- [ ] Key rotation, revocation, emergency disable and out-of-band recovery are tested.
- [ ] Peers and Guest cannot issue or execute privileged jobs.

### Control plane and Guest
- [ ] Controller discovery, signed membership, locator revision and revocation work.
- [ ] VPS-0 publishes signed Controller state to the shared Guest.
- [ ] Guest is provisioned initially by VPS-1 and shared by all nodes.
- [ ] Controller outage leaves existing nodes with bounded last-known-good state and P2P/Guest exchange.
- [ ] New accepted nodes automatically synchronize when Controller returns.

### Native measurement and data plane
- [ ] VPS-0 native measurement endpoint is healthy and contributes its own capacity.
- [ ] Port 8080 is correctly configured; properties remain the sole Ookla port authority.
- [ ] Existing UAEG and unrelated services remain unchanged.
- [ ] Final data-plane test proves direct DL+UL contributions from multiple physical nodes without all remote payload transiting VPS-0.
- [ ] VPS-1-only baseline and rollback are recorded.

### Release and operations
- [ ] Exact source SHA and signed release artifacts verified.
- [ ] All mandatory CI jobs green on that exact SHA.
- [ ] Installer idempotency, crash recovery, reboot/soak and rollback pass.
- [ ] Monitoring distinguishes native health, Controller health, Guest health and management-channel health.

## 2. Current source mismatch

At the source audit baseline:
- cmd/speedtestserver/main.go starts Controller native membership only when NodeActive=1.
- installer/install-core.sh instructs the operator to add NodeActive=1 manually.
- the source consent version is tos-2026-11-29.
- Controller admin operations are typed maintenance, not full root-equivalent management.
- V8 distribution relays remote measurement payload through ingress.

Therefore VPS-0 does NOT yet satisfy this new gate solely because an earlier deployment was reported live. The exact live host state must be revalidated after the source and consent migration.

## 3. Safe deployment boundary

This document does not authorize changes to VPS-0, UAEG, DNS, firewall or production services. Before an authorized deployment, prepare backup, rollback, port/service inventory and a maintenance window. Never install an unverified binary or expose unauthenticated root management.

## 4. Final status rule

VPS-0 is compliant only when every mandatory checkbox in §1 is backed by exact commit SHA, test/command, host evidence and operator acceptance. A live Controller-only service, NodeActive manual setup, typed maintenance, CI lab or V8 relay is not sufficient.
