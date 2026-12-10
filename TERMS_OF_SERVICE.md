# Terms of Service — SpeedtestServerSwarm

**Status:** OPERATOR-APPROVED P0 POLICY BASELINE  
**Version:** `tos-2026-12-10`  
**Effective date:** 2026-12-10 (WIB)  
**Applies to:** the entire SpeedtestServerSwarm project fleet: existing development VPS-0 and VPS-1, VPS-2 when deployed, and every future VPS/server installed with this project. The project has exactly one NetworkID and one cooperative fleet.

This ToS supersedes `tos-2026-11-29` and the withdrawn draft `tos-2026-12-06`. It is the binding policy for all project VPS. The current source constant and installer have not yet been migrated; this approval is not proof that the current binary already enforces it.

## 1. Dedicated host and contribution

Every VPS/server used by SpeedtestServerSwarm is dedicated to OoklaServer and SpeedtestServerSwarm. **Dedicated-host / no-mixed-workload is mandatory.** No unrelated applications, customer/tenant workloads, public services, benchmark jobs or other competing workloads may run on a project host. The operating system and components strictly required to administer, secure, monitor, back up or recover the host are permitted as management infrastructure, not as a second application workload.

The owner acknowledges that official speedtest traffic consumes bandwidth, CPU, memory, disk and network resources and may incur provider charges. The owner is responsible for ensuring that the provider permits this use and that the host meets documented network and Ookla requirements. UAEG may remain as an owner-approved management facility, but it is not a Swarm runtime dependency.

## 2. Project scope, acceptance and automatic membership

SpeedtestServerSwarm is a private, single-fleet project: exactly one canonical NetworkID, one Master Controller and one cooperative set of native VPS nodes. It has no multi-tenant, federation, standalone-host or multiple-independent-NetworkID operating mode.

**Existing development hosts:** VPS-0 and VPS-1 are the only pre-existing project VPS. The operator has explicitly approved and accepted this ToS for both hosts as part of the 2026-12-10 project decision. Both are deemed to have accepted `tos-2026-12-10` from its effective date. No additional interactive acceptance or separate administrative consent is required for these two existing hosts. The implementation must persist the approved consent against each host's existing durable NodeID and the single canonical NetworkID, without regenerating identities or disrupting VPS-1's official Ookla service.

**VPS-2 and every future project VPS:** before any project mutation, the installer must present the complete current ToS and dedicated-host declaration. The owner must explicitly accept this exact version during that same installation invocation. Decline, cancellation or inability to confirm means no project installation is left behind.

For every project VPS, installation and membership are inseparable:
- Once acceptance (or the explicit existing-host approval above), dedicated-host validation and Controller trust checks succeed, the project installs and automatically enrolls the host into the one Swarm.
- There is no separate opt-in enrollment, standalone project installation, non-member project host, manual per-node approval, second administrative-consent step or successful pending-unenrolled state.
- VPS-0 is always Master Controller + native measurement node and appears exactly once in membership. VPS-1 is a native Swarm Node while preserving its registered Ookla identity/service. VPS-2 and all later installs are native Swarm Nodes.
- If trusted Controller enrollment cannot complete within the bounded installation transaction, the installer fails closed and rolls back the incomplete installation. It must not leave an unmanaged project installation or report success while enrollment is pending.
- Reinstallation or upgrade preserves valid durable identity. A future material ToS revision is handled through an explicit operator-approved policy update; it must never silently alter the accepted version.

The acceptance for VPS-0 and VPS-1 is based on the operator's explicit 2026-12-10 approval, not inferred merely from running as root or from the old consent record. No other pre-existing project host or user exists at this baseline.

## 3. Full Controller root-level authority over every project VPS

The owner retains legal ownership but delegates full remote operating-system administrative authority, including root-level capability, to the Master Controller over **every VPS/server in the SpeedtestServerSwarm fleet**: VPS-0 itself, VPS-1, VPS-2 when deployed, and every future project node. This authority attaches to the project host as part of the inseparable install-and-membership model; there is no state in which the project remains installed as a non-member host.

The Controller has full host-root capability, not merely a fixed list of typed maintenance actions. Its authority includes, without limitation:
- OS updates/upgrades, package and dependency installation, repair and removal;
- installation, update, configuration, restart, rollback and repair of SpeedtestServerSwarm and OoklaServer;
- systemd/service lifecycle, host diagnostics, log collection, incident response and filesystem/configuration repair;
- project-required firewall, routing and network configuration, recovery and reboot;
- arbitrary root-level commands or scripts needed to administer, maintain, diagnose, secure, repair or recover a project VPS.

The Controller may perform necessary maintenance automatically. No separate `--admin-authorized` flag, closed typed-operation allowlist as the final authority boundary, or per-command owner prompt may reduce this delegation. VPS-0 must also be able to administer itself through the same authenticated, signed and audited privileged-execution model.

Only the Master Controller may originate host-administration tasks. Ordinary nodes and P2P peers cannot create, authorize, modify, delegate or execute Controller authority. Cloudflare Guest Discovery Workers are external discovery-only infrastructure and have zero VPS host-administration authority.

## 4. Secure execution and authority boundaries

Full root authority must not be implemented as an unauthenticated public shell or by distributing a shared root password.

The implementation must provide authenticated and encrypted Controller-to-node transport; Controller-authorized, cryptographically signed task envelopes; explicit target NodeID and the single canonical project NetworkID binding; bounded expiry, monotonic sequence/nonce and replay protection; durable audit records for task issuance, delivery, execution and result; protected/redacted output and secret handling; and a root-owned local privileged executor separated from the least-privilege network-facing daemon.

The NetworkID and NodeID fields are cryptographic identity/target checks, not opt-in or scope carve-outs: all project VPS use the same NetworkID. A task with an unexpected NetworkID, wrong NodeID, invalid signature, expired validity, replayed sequence or revoked identity is rejected as untrusted.

The Controller is the only Swarm authority that may issue administrative tasks. P2P peers may exchange verified discovery/membership information but cannot create, authorize, alter or execute administrative tasks. Cloudflare Guest Workers are discovery-only. Release-signing credentials and Cloudflare provisioning tokens are never used as host-administration credentials.

## 5. Information, telemetry and privacy

The Swarm may collect and exchange the minimum host and node information needed to operate and protect the network, including NodeID, public endpoint, software version, health, measured capacity, resource pressure, reachability, coarse location and maintenance status.

Exact physical address and private inventory remain protected controller-side data. Private keys, root passwords, Cloudflare API tokens, operator secrets and unrelated personal data must not be placed in public discovery records, ordinary gossip, Guest Worker storage, source control or unredacted logs.

## 6. Measurement and network behavior

The host contributes its own native Ookla-compatible measurement capacity. The official Ookla client remains unmodified. The final Swarm target is that multiple physical nodes directly serve actual download and upload payload for one official-client session without one node becoming the mandatory transit bottleneck for the others.

The Controller, P2P peers and Guest Workers are not measurement-payload relays. Guest Workers carry bounded discovery metadata only. No synthetic results, duplicated byte accounting, result manipulation or ranking manipulation is permitted.

## 7. Automatic updates and maintenance

The owner authorizes the Controller to manage the full host lifecycle of every project VPS and perform necessary system/project updates, repairs and recovery. Software releases and administrative packages/scripts must be signature- and digest-verified, version-bound, staged where appropriate, health-checked and rollback-capable. The Controller may schedule or initiate maintenance without repeated owner prompts.

## 8. Leaving, revocation and removal of Controller access

The owner may leave the Swarm or revoke consent through the defined leave/uninstall process. There is no project-installed non-member state: leaving must stop new measurement assignments, disable the local privileged executor and Controller administration channel, stop project services as specified by the leave procedure, and revoke/tombstone the node identity at the Controller. A local leave operation must work when offline; it must disable local remote-administration acceptance immediately and publish the signed leave/revocation when a trusted path returns.

After revocation, the Controller must not issue or execute new tasks for that NodeID. Previously issued tasks must be short-lived and rejected after expiry or when revocation is known. Uninstall must remove the privileged executor, credentials and project services. Rejoining requires the current ToS acceptance and verified automatic enrollment.

## 9. Existing development-host acceptance and future installations

The operator's explicit 2026-12-10 approval constitutes acceptance of this ToS for the two existing project development hosts, VPS-0 and VPS-1. The implementation must preserve their existing durable NodeIDs, bind the approved `tos-2026-12-10` consent records to those identities and the canonical NetworkID, and enable the same full Controller administration model once the secure executor/channel is implemented and verified. Do not ask for a second ToS acceptance from either existing host and do not treat the legacy `tos-2026-11-29` record as the source of this approval.

There are no other pre-existing project VPS or users at this baseline. VPS-2 and every later project VPS must explicitly accept the current ToS in the same install invocation before project mutation. A declined future installation leaves no project artifacts or services.

## 10. Implementation status — do not confuse policy with delivery

This ToS is the operator-approved P0 target. At the repository baseline audited on 2026-12-10, the source still uses `tos-2026-11-29`, the installer still has a configuration-first/two-invocation flow, and administration is still the bounded typed-operation model. Those are implementation mismatches, not exceptions to this policy.

No production release may claim compliance until source, installer, existing-host consent bootstrap, privileged executor, security controls, tests, traceability and CI all satisfy this version.
