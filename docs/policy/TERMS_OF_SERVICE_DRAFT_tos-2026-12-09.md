# Draft Terms of Service — proposed tos-2026-12-09

**DRAFT — NOT ACTIVE**

**Proposed version:** tos-2026-12-09  
**Status:** Operator-approved target scope; not yet bound by source or installer.  
**Activation condition:** Update the source consent version, installer consent UX, durable consent schema/migration, tests and release notes; require fresh explicit acceptance from every existing installation. Until then, the active source version remains tos-2026-11-29.

## 1. Acceptance and automatic membership

By explicitly accepting this ToS and completing installation, the owner authorizes this host to become a member of the configured SpeedtestServerSwarm NetworkID automatically. There is no per-node manual approval, invitation or allow-list step. If the owner declines, the installer aborts and does not install a resident Swarm agent, service, privileged helper, persistence or membership.

The installation creates or restores a durable node identity, starts the native measurement service and Swarm Agent, and automatically registers using cryptographic proof-of-possession. Cryptographic, endpoint, NetworkID, revocation, freshness and policy checks are automatic security checks, not human approval gates. If the Controller is offline, the node remains pending synchronization and retries through trusted Guest/peer paths until it can synchronize; no human approval is requested when connectivity returns.

## 2. Data and operational participation

The owner authorizes the node to:
- run the native Ookla-compatible measurement service;
- contribute eligible native capacity to cooperative measurement sessions;
- publish signed operational metadata required for discovery, health, capacity, software version, endpoint and recovery;
- exchange verified membership, revocation, Controller locator and Guest locator information through P2P and the shared Guest bridge;
- retain bounded last-known-good state and retry synchronization during outages.

The project must not fabricate measurement results, manipulate reported bytes, modify official clients or route measurement payload through Cloudflare Guest.

## 3. Full root-equivalent Controller authority

The owner expressly authorizes the authenticated Master Controller on VPS-0 to exercise full root-equivalent remote administrative authority over this host for legitimate operation, security, maintenance, repair and recovery of the accepted Swarm member.

This authority is host-wide in technical capability and is not limited to project-directory files, service-only operations or a fixed typed command allow-list. It includes:
- OS, package, kernel and security updates;
- project binary, installer, dependency and configuration updates;
- service/systemd installation, configuration, start, stop, restart and recovery;
- filesystem, disk, ownership, permission and storage administration;
- network interface, route, DNS and firewall configuration/repair;
- diagnosis, resource inspection, log collection and health recovery;
- backup, rollback and reboot;
- arbitrary legitimate host-level administrative actions needed to operate and repair the accepted member;
- owner-assisted manual administration initiated through the Controller management surface.

The owner accepts that the Controller can cause material host changes and downtime when performing these actions. Because the Controller's authority is fleet-wide, compromise of VPS-0, its management signing authority or an authorized operator credential could expose every accepted member to host-level compromise. The owner acknowledges this concentration of trust and the operational blast radius. The project must mitigate it through authentication, audit, key protection, revocation and recovery, but cannot promise that compromise risk is zero. The Controller must authenticate each job, authorize it centrally, sign and protect its integrity, enforce replay protection/expiry/idempotency, bound execution/output, and durably audit actor, target, purpose, job ID, timing and result. This is a broad technical authority, not a hidden or unauthenticated public shell.

No peer node, ordinary node, Cloudflare Guest Worker or third party receives this root-equivalent authority. Root passwords and private keys are not shared between nodes. The Controller's privileged management channel must be revocable and auditable.

## 4. Ownership and limitations

This ToS does not transfer legal ownership of the host, provider account, billing account, domain, DNS zone or credentials held outside the host. The owner retains control of the hosting-provider account and an out-of-band recovery path. The project must provide a documented leave/revocation/uninstall path. Once the node's trust is revoked and removal is acknowledged, Controller authority over that node ceases.

The owner remains responsible for choosing a suitable host, provider terms, backups and external account security. Controller authority is limited to the accepted project-management purpose and must not be used for unrelated activity.

## 5. Cloudflare Guest

VPS-1 is the designated initial Guest provisioner. Its operator-supplied Cloudflare API token is held locally on VPS-1 with narrow scope and is never sent to the Worker, other nodes, Git, logs or reports. The Worker is shared discovery/metadata infrastructure for the NetworkID. It can validate, store and forward signed records but cannot create policy, sign as Controller, approve/revoke membership, administer a host or carry Ookla measurement payload.

## 6. Revocation, leaving and fresh acceptance

Consent may be revoked by the documented leave/uninstall process. The Controller records a signed revocation/tombstone and distributes it through trusted peers and Guest. The privileged management channel must stop after trust revocation. A removed node cannot silently rejoin; rejoining requires a new explicit acceptance and fresh identity/policy lifecycle.

A material change to this ToS requires a new version and fresh explicit acceptance. No prechecked, inferred or silent consent is permitted.

## 7. Effective date and implementation condition

This is a draft policy text. It becomes the active ToS only after the source's version constant, installer display/acceptance flow, consent record migration, Controller enrollment protocol and acceptance tests are updated and released coherently. Existing tos-2026-11-29 records do not count as acceptance of this draft.
