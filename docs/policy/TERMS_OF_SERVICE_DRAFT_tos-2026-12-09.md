# Draft Terms of Service — proposed tos-2026-12-09

**APPROVED & FROZEN FOR P0 IMPLEMENTATION — NOT ACTIVE**

**Proposed version:** tos-2026-12-09  
**Status:** Exact wording approved by the project operator on 2026-12-10 and frozen as the P0 implementation baseline. This document is not yet active in source or installer and does not itself record consent from any host. Jurisdiction-specific legal review remains required before public legal publication.  
**Activation condition:** Implement and test the source consent version, immutable SHA-256 binding, installer consent UX, durable consent migration, signed enrollment proof, Controller validation and release metadata; require fresh explicit acceptance from every existing installation. Until that release is deployed and each host re-accepts, the active source version remains tos-2026-11-29.

## 1. Acceptance and automatic membership

Before making persistent project changes, the installer must display the complete exact ToS text from the signed release and obtain one explicit affirmative acceptance. Interactive acceptance must default to NO; non-interactive installation requires an explicit acceptance flag. Silence, EOF, running as root, executing the installer or using sudo is not acceptance. The consent record must bind the exact ToS version and SHA-256 digest of the displayed document.

By accepting this ToS and completing installation, the owner authorizes this host to become a member of the configured SpeedtestServerSwarm NetworkID automatically. There is no per-node manual approval, invitation or allow-list step. If the owner declines or does not affirmatively accept, a clean installation aborts before creating persistent project files, identity keys, resident agents, services, privileged helpers, timers or membership. If an existing installation's owner declines a new-version upgrade, the installer must preserve the existing working release, configuration and data without applying the new release or enabling new authority.

The owner also explicitly declares that the host is dedicated to the SpeedtestServerSwarm measurement and management workload and will not run unrelated workloads. The official Ookla-compatible service and Swarm components are part of that dedicated workload. If this declaration is not true, the installation must not proceed under this version of the terms.

After acceptance, the installation creates or restores a durable node identity, binds the installation to the accepted NetworkID and Controller trust anchor, starts the native measurement service and Swarm Agent, and automatically registers using cryptographic proof-of-possession. Cryptographic, endpoint, NetworkID, revocation, freshness and policy checks are automatic security checks, not human approval gates. If the Controller is offline, the node remains an accepted member pending synchronization and retries through trusted Guest/peer paths until it can synchronize; no human approval is requested when connectivity returns. Remote administration is not considered online until the node authenticates the Controller and completes its privileged management channel.

## 2. Data and operational participation

The owner authorizes the node to:
- run the native Ookla-compatible measurement service and Swarm Agent;
- contribute eligible native capacity to cooperative measurement sessions, including serving genuine download and upload payload directly to official clients when assigned;
- consume CPU, memory, storage and network bandwidth for measurement, control, discovery, updates, diagnostics and recovery;
- incur provider bandwidth, data-transfer or egress charges that arise from genuine client measurement traffic and project operations;
- publish signed operational metadata required for discovery, health, capacity, software version, endpoint and recovery;
- exchange verified membership, revocation, Controller locator and Guest locator information through P2P and the shared Guest bridge;
- retain bounded last-known-good state and retry synchronization during outages.

Operational metadata may include NodeID, NetworkID, public-key identity, public endpoint, role, display name, coarse location, health, capacity, software version, last-seen time, sequence/expiry and signed membership/revocation or locator records. Exact physical address and other operator-only inventory must remain Controller-protected and must not be published in peer gossip or Guest records.

The project must not fabricate measurement results, manipulate reported bytes, modify official clients or route measurement payload through Cloudflare Guest. Cloudflare processes and stores the signed discovery/metadata records sent to the Guest Worker; it does not receive measurement payload, root credentials, node private keys or the Cloudflare API token.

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

The owner accepts that the Controller can initiate legitimate host-level administrative actions without asking the owner to approve every individual job, and that such actions can cause material host changes, service interruption, data loss or downtime. Because the Controller's authority is fleet-wide, compromise of VPS-0, its management signing authority or an authorized operator credential could expose every accepted member to host-level compromise. The owner acknowledges this concentration of trust and operational blast radius. The project must mitigate it through mutual authentication, separate key purposes, authorization, signed jobs, audit, key protection, revocation and recovery, but cannot promise that compromise risk is zero. The Controller must authenticate each job, authorize it centrally, sign and protect its integrity, enforce replay protection/expiry/idempotency, bound execution/output, and durably audit actor, target, purpose, job ID, timing and result. This is a broad technical authority, not a hidden or unauthenticated public shell. It is limited to legitimate operation, security, maintenance, repair and recovery of the accepted Swarm member, not unrelated activity.

No peer node, ordinary node, Cloudflare Guest Worker or third party receives this root-equivalent authority. Root passwords and private keys are not shared between nodes. The Controller's privileged management channel must be revocable and auditable.

## 4. Ownership and limitations

This ToS does not transfer legal ownership of the host, provider account, billing account, domain, DNS zone or credentials held outside the host. The owner retains control of the hosting-provider account and an out-of-band recovery path. The project must provide a documented leave/revocation/uninstall path. Once the node's trust is revoked and removal is acknowledged, Controller authority over that node ceases.

The owner remains responsible for choosing a suitable dedicated host, complying with hosting-provider terms, ensuring adequate bandwidth and capacity, paying applicable provider charges, maintaining backups and protecting external account security. Controller authority is limited to the accepted project-management purpose and must not be used for unrelated activity.

## 5. Cloudflare Guest and metadata handling

VPS-1 is the designated initial Guest provisioner. Its operator-supplied Cloudflare API token is held locally on VPS-1 with narrow scope and is never sent to the Worker, other nodes, Git, logs or reports. The Worker is shared discovery/metadata infrastructure for the NetworkID. Cloudflare may process and store signed discovery and operational metadata needed for that function. Records are bounded, signed, NetworkID-bound and freshness/expiry-aware; expired or stale records must not be treated as proof of current liveness. The Worker can validate, store and forward signed records but cannot create policy, sign as Controller, approve/revoke membership, administer a host or carry Ookla measurement payload.

The project must document the concrete retention periods for Guest metadata, Controller inventory and privileged-management audit logs before activating this ToS. At minimum, Guest records must honor their signed expiry, exact physical inventory must remain Controller-protected, and privileged audit records must be durable and access-controlled.

## 6. Revocation, leaving and fresh acceptance

Consent may be revoked by the documented leave/uninstall process. The Controller records a signed revocation/tombstone and distributes it through trusted peers and Guest. The privileged management channel must stop after trust revocation. A removed node cannot silently rejoin; rejoining requires a new explicit acceptance and fresh identity/policy lifecycle.

A material change to this ToS requires a new version and fresh explicit acceptance. No prechecked, inferred or silent consent is permitted. Re-acceptance is bound to the exact document digest, NodeID, NetworkID and accepted authority scope; changing the document bytes without changing the digest/version must fail closed.

## 7. Effective date and implementation condition

This approved and frozen policy baseline becomes the active ToS only after the source version constant and signed release metadata are updated, the installer displays this complete document before persistent mutation, the durable consent schema and Controller enrollment proof bind all claims, metadata/audit retention periods are published, and acceptance tests pass on one coherent release. Existing tos-2026-11-29 records do not count as acceptance of this baseline. Jurisdiction-specific legal review is required before public legal publication. Any substantive wording change requires a new ToS version and explicit operator approval.
