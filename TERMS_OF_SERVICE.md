# Terms of Service — SpeedtestServerSwarm participation

**Status:** OPERATOR-APPROVED P0 POLICY BASELINE  
**Version:** `tos-2026-12-10`  
**Effective date:** 2026-12-10 (WIB)  
**Applies to:** VPS-0, VPS-1, VPS-2 and every future VPS/server installed as part of this private SpeedtestServerSwarm NetworkID.

This version supersedes `tos-2026-11-29` and the withdrawn draft `tos-2026-12-06`. It is the approved policy for P0 implementation. The current source constant and installer have not yet been migrated; this document's approval is not proof that the current binary already enforces it.

## 1. Dedicated host and contribution

By accepting these terms and completing installation, the host owner dedicates the VPS/server to OoklaServer and SpeedtestServerSwarm.

**Dedicated-host / no-mixed-workload is mandatory.** The host must not run unrelated applications, customer/tenant workloads, public services, benchmark jobs or other workloads that compete with or interfere with the measurement service. The operating system and components strictly required to administer, secure, monitor, back up or recover the host are permitted as management infrastructure, not as a second application workload. UAEG or an equivalent owner-approved management facility may remain available, but is not a Swarm runtime dependency.

The owner acknowledges that official speedtest traffic consumes bandwidth, CPU, memory, disk and network resources and may incur provider charges. The owner is responsible for ensuring that the provider permits this use and that the host meets documented network and Ookla requirements.

## 2. Install-time acceptance and automatic membership

The installer must present the complete current ToS and dedicated-host declaration before it makes project changes.

- The owner must explicitly accept this exact version during the same installation invocation.
- If the owner declines, cancels or cannot confirm acceptance, installation stops. No project daemon, Swarm Agent, privileged executor, systemd unit, persistent project service or membership is left installed.
- Acceptance is durable, identity-bound and version-bound to the node's Ed25519 identity and NetworkID.
- Once accepted and host/trust preflight succeeds, the installer installs the project and automatically enrolls the host into the same Swarm. There is no separate opt-in enrollment, standalone project installation, manual per-node approval or second administrative-consent step.
- A production Controller installation also runs its native measurement-node role and appears exactly once as a member.
- If the Controller cannot be reached through a verified trusted path, or signature/NetworkID/endpoint validation fails, the installer fails closed and rolls back the incomplete project installation. It must not leave an unmanaged standalone installation or report success while enrollment is pending.
- Reinstallation or upgrade preserves the node's durable identity where valid. A material ToS version change requires explicit acceptance of the new version; old consent is not silently upgraded.

No silent consent is inferred from running as root, executing a shell command, accepting a default, or having accepted an earlier ToS version.

## 3. Controller authority over member hosts

While a host is an active member of this NetworkID, the owner delegates to the Master Controller full remote operating-system administrative authority, including root-level capability, over that enrolled host.

This authority includes operating-system updates/upgrades, package and dependency installation or repair; installation, update, configuration, restart, rollback and repair of SpeedtestServerSwarm and OoklaServer; systemd/service lifecycle and host reboot/recovery; project-required firewall, routing and network configuration; filesystem/configuration repair, diagnostics, log collection and incident response; and execution of administrative commands or scripts with root privileges where required.

This delegation is granted once by accepting this ToS during installation. It does not require a separate `--admin-authorized` flag or a per-command owner prompt. The Controller may perform necessary maintenance automatically under its authority and policy.

The authority is strictly scoped to VPS/server hosts enrolled in this one NetworkID. It does not grant access to non-member hosts, unrelated networks, the owner's other accounts or infrastructure, or Cloudflare accounts beyond separately granted provisioning credentials. The Controller does not acquire legal ownership of the host; the owner retains ownership while delegating the stated operational authority for the duration of membership.

## 4. Secure execution and authority boundaries

Full root authority must not be implemented as an unauthenticated public shell or by distributing a shared root password.

The implementation must provide authenticated and encrypted transport; Controller-authorized, cryptographically signed task envelopes; explicit target NodeID and NetworkID binding; bounded expiry, monotonic sequence/nonce and replay protection; durable audit records for task issuance, delivery, execution and result; protected/redacted output and secret handling; and a root-owned local privileged executor separated from the least-privilege network-facing daemon.

The Controller is the only Swarm authority that may issue administrative tasks. P2P peers may exchange verified discovery/membership information but cannot create, authorize, alter or execute administrative tasks. Cloudflare Guest Discovery Workers are discovery-only and have zero host-administration authority. Release-signing credentials and Cloudflare provisioning tokens are never used as host-administration credentials.

The Controller's administrative capability is full root-level authority on enrolled member hosts; do not weaken it into the former closed typed-operation-only model. Security controls protect who may exercise the authority and where it applies; they do not remove the approved scope of that authority.

## 5. Information, telemetry and privacy

The Swarm may collect and exchange the minimum host and node information needed to operate and protect the network, including NodeID, public endpoint, software version, health, measured capacity, resource pressure, reachability, coarse location and maintenance status.

Exact physical address and private inventory remain protected controller-side data. Private keys, root passwords, Cloudflare API tokens, operator secrets and unrelated personal data must not be placed in public discovery records, ordinary gossip, Guest Worker storage, source control or unredacted logs.

## 6. Measurement and network behavior

The host contributes its own native Ookla-compatible measurement capacity. The official Ookla client remains unmodified. The final Swarm target is that multiple physical nodes directly serve actual download and upload payload for one official-client session without one node becoming the mandatory transit bottleneck for the others.

The Controller, P2P peers and Guest Workers are not measurement-payload relays. Guest Workers carry bounded discovery metadata only. No synthetic results, duplicated byte accounting, result manipulation or ranking manipulation is permitted.

## 7. Automatic updates and maintenance

The owner authorizes the Controller to manage the member host's project lifecycle and perform necessary system/project updates and repairs. Software releases must be signature- and digest-verified, version-bound, staged where appropriate, health-checked and rollback-capable. The Controller may schedule or initiate maintenance without repeated owner prompts.

## 8. Leaving, revocation and removal of Controller access

The owner may leave the Swarm or revoke consent. Leaving must stop new measurement assignments, disable the local privileged executor and Controller administration channel, stop project services as specified by the leave procedure, and revoke/tombstone the member identity at the Controller. A local leave operation must work when offline; it must disable local remote-administration acceptance immediately and publish the signed leave/revocation when a trusted path returns.

After revocation, the Controller must not issue or execute new tasks for that NodeID. Previously issued tasks must be short-lived and rejected after expiry or when revocation is known. Uninstall must remove the privileged executor, credentials and project services. Rejoining requires a fresh install-time acceptance of the current ToS and verified enrollment.

## 9. Existing installations and ToS migration

Consent recorded under `tos-2026-11-29` did not authorize the full root-level Controller authority defined here. Existing installations must not silently receive that new capability. Each existing host must explicitly accept `tos-2026-12-10` through the approved migration/upgrade flow before the privileged executor is enabled. A host that does not accept the new ToS must leave or remain without the new privileged capability; no old consent may be rewritten as if it accepted this version.

## 10. Implementation status — do not confuse policy with delivery

This ToS is the operator-approved P0 target. At the repository baseline audited on 2026-12-10, the source still uses `tos-2026-11-29`, the installer still has a configuration-first/two-invocation flow, and the administration implementation is still the bounded typed-operation model. Those are known implementation mismatches, not exceptions to this policy.

No production release may claim compliance until source, installer, privileged executor, migration, security controls, tests, traceability and CI all satisfy this version.
