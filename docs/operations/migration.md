# Migration Guide — Existing Ookla Hosts into SpeedtestServerSwarm

**Status:** Target migration procedure; production execution requires explicit operator authorization.  
**Binding source:** CONTRACT.md and Operator Architecture Amendment 2026-12-09.

## 1. Migration principles

- Every project installation that receives explicit ToS acceptance becomes a Swarm member automatically.
- Declining ToS means do not install.
- There is no standalone/reference-only project mode and no per-node approval.
- VPS-1 remains the registered official F-Node (Server ID 75239) and must become a native Swarm member plus initial Guest provisioner.
- VPS-0 becomes Controller + native node.
- VPS-2 is not deployed with this project; it is the future Production Beta node.
- Existing Ookla service, UAEG and unrelated host configuration must be preserved.
- The migration must be reversible and must not create a single-node payload relay as the final data plane.

## 2. Pre-migration inventory

Before changing any host, record:
- provider/host identity and operator authorization;
- current Ookla Server ID, hostname, public endpoint and properties;
- active daemon version, binary path, service unit and process owner;
- open ports and firewall/security-group rules;
- TLS certificate/key paths and expiry;
- CPU, memory, disk, NIC capacity and recent performance;
- UAEG and unrelated services/configuration;
- current project binary/Agent/Controller membership if present;
- backup location, restore test and rollback command.

Do not infer current live state from historical reports. Revalidate from an authorized management session immediately before migration.

## 3. Consent and installation

Before installing the new architecture, publish and activate the new ToS version in source and installer. The current source-bound tos-2026-11-29 does not cover full root-equivalent Controller authority. Existing hosts must explicitly accept the new version; no silent migration.

After acceptance, use the stable pinned release entrypoint:
- VPS-0: Controller + native node install.
- VPS-1 and all other hosts: native node install.
- VPS-1 additionally provisions the shared Guest Worker using its local Cloudflare API token.

The installer must preserve existing configuration, validate port/service conflicts, create/restore identity, install the Agent and native daemon, and automatically enroll. Do not manually approve the NodeID or edit a Controller allow-list.

## 4. VPS-1-specific migration

VPS-1 is already an official Ookla F-Node with Server ID 75239. That fact does not prove it is a Swarm member. The project migration must:
1. verify existing Ookla daemon and properties;
2. take backups and confirm rollback;
3. install the project native Agent/Swarm integration without disrupting registered service;
4. accept the current ToS version;
5. automatically enroll as a standard native node;
6. configure its Guest provisioner using the Cloudflare API token held locally;
7. provision Worker + persistent storage;
8. verify Controller and node signatures, KV persistence and shared metadata exchange;
9. verify official client remains functional and UAEG is unchanged.

Never replace the registered Ookla identity, change server directory metadata or alter properties without explicit authorization.

## 5. VPS-0-specific migration

VPS-0 hosts the only Master Controller and must also run the native measurement node. The target installer selects Controller + node by default and counts it once. No manual NodeActive=1 step remains in the target UX.

The management plane must establish root-equivalent authority on every accepted member using the new ToS, mutual authentication, signed jobs, audit, revocation and recovery. Current typed maintenance does not satisfy this requirement.

## 6. VPS-2 and later nodes

VPS-2 is not deployed with this project. It is the Production Beta acceptance host and is deployed only after the prerequisite gates and explicit operator authorization. Its install + acceptance automatically joins. Every later VPS/server uses the same node install and consent flow.

## 7. Data-plane migration

Do not call V8 ingress relay final. A direct physical multi-node solution must be tested against the official client and actual provider network. Keep a tested VPS-1-only rollback path. No production data-plane migration until:
- two physical nodes contribute DL and UL in one session;
- per-node daemon and NIC counters corroborate;
- no single node carries all remote payload transit;
- TLS, protocol identity, UDP loss and symmetric routing pass;
- rollback succeeds.

## 8. Explicit non-goals

- No Hybrid Worker payload relay.
- No client modification.
- No DNS round-robin as proof of one-session distribution.
- No separate sessions combined into one result.
- No migration that removes or modifies UAEG as a shortcut.
- No new mandatory paid external dependency without operator approval.
