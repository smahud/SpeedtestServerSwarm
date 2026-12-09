# SpeedtestServerSwarm

Native, cooperative Ookla-compatible speedtest infrastructure with one Controller, automatic Swarm membership, peer discovery and a shared Cloudflare Guest bridge.

**Current architecture authority:** [Architecture Constitution](docs/architecture/ARCHITECTURE_CONSTITUTION.md) and [Operator Architecture Amendment](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).  
**Binding product contract:** [CONTRACT.md](CONTRACT.md).  
**Agent entrypoint:** [START_HERE.md](docs/context/START_HERE.md).  
**Current implementation gaps:** [Implementation Gap Register](docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md).  
**Documentation audit:** [Documentation Reconciliation Report](docs/context/DOCUMENTATION_RECONCILIATION_2026-12-09.md).

## What the project must become

Every installation of this project that receives explicit owner consent automatically joins the configured Swarm NetworkID. There is no per-node manual approval and no permanent standalone/reference-only project installation. Declining the ToS means the installer aborts without installing a resident agent or service.

The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member. This is disclosed before installation and accepted in the versioned ToS. It is not limited to project-service maintenance or a fixed typed command list. The Controller must use authenticated, signed, audited and revocable privileged jobs. Peers and Cloudflare Guest never receive root authority.

## Canonical topology

| Host/service | Target role | Current fact |
|---|---|---|
| VPS-0 | Master Controller + native Swarm node | Controller deployment has prior live evidence; revalidate exact current runtime before operation |
| VPS-1 | Registered official Ookla F-Node, Server ID 75239; native Swarm node; initial Guest provisioner | Existing Ookla endpoint is registered; project membership and Guest provisioning must be verified separately |
| VPS-2 | Native Swarm node; Production Beta acceptance host | Not yet deployed with this project |
| Later VPS/server | Native Swarm node | Automatically joins after install + consent |
| Cloudflare Guest | Shared signed metadata/discovery bridge | Not a VPS, node, measurement server, Controller or root administrator |

The primary official-client acceptance endpoint is speedtest.lumajangnetworks.my.id:8080 (Ookla directory Server ID 75239, VPS-1). F-Node/STC-Node/H-Node classifications describe host capability, not Swarm membership eligibility.

## Non-negotiable end state

One unmodified official Ookla client session to VPS-1 must receive actual DL and UL payload directly from multiple independent physical Swarm nodes. At least two nodes must contribute in each direction. No single VPS may forward all remote payload as transit. The client computes a genuine result; no result or byte inflation is permitted.

The V8 ingress-relay implementation is intermediate only. V9 ECMP lab evidence is not physical production proof. See [single-session distribution](docs/architecture/single-session-distribution.md) and [data-plane research](docs/architecture/distributed-data-plane-research.md).

## Installation model

The supported installer entrypoints are:
- install-controller.sh — VPS-0 Controller + native node target.
- install-node.sh — VPS-1, VPS-2 and every later member.

The two entrypoints share installer/install-core.sh. Use only a verified release tag and the exact command published for that release. Do not install from an unpinned main branch or use the legacy install.sh path.

The target user experience is config-first and simple:
1. Installer preflights host, architecture, ports and configuration.
2. It displays the full current ToS and the Controller's root-equivalent authority.
3. Owner explicitly accepts. Declining aborts installation.
4. Installer creates/restores node identity, starts native service and Agent, then automatically registers and synchronizes membership.
5. It reports enrolled, pending synchronization, Controller management status and Guest provisioning status separately.

There is no install-but-stay-outside-Swarm option. The current source has not completed this target: ToS source version remains tos-2026-11-29, NodeActive=1 is still required for VPS-0's native role, and optional typed-maintenance consent still exists. Do not treat the current release as satisfying the new authority model. See the gap register.

## Cloudflare Guest bridge

VPS-1 is the initial designated provisioner and holds the operator's Cloudflare API token locally with narrow scope. The token never enters Git, Worker, Controller registry, peer nodes, logs or reports. The Worker is shared by the entire NetworkID and stores/forwards verified signed metadata and discovery records. It is not in the measurement payload path and cannot administer hosts or create membership policy.

If Guest is unavailable, direct Controller and P2P paths continue. A Controller outage must not require manual per-node approval when accepted nodes synchronize after recovery.

## Ports and compatibility

Port 8080 is the only mandatory inbound Swarm port. OoklaServer.properties is the single authority for official measurement ports. Additional ports are not silently opened or treated as Swarm prerequisites. Preserve existing UAEG and unrelated host configuration; UAEG is not a runtime dependency.

Use authentic, unmodified official Ookla clients for end-to-end acceptance. Unit tests, protocol fixtures, health probes and CI labs are diagnostics, not substitutes for official-client physical acceptance.

## Repository documentation

- [CONTRACT.md](CONTRACT.md) — binding product behavior and acceptance.
- [TERMS_OF_SERVICE.md](TERMS_OF_SERVICE.md) — currently source-bound ToS version; not yet the new root-authority consent.
- [ToS draft for next version](docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md) — draft only; not active until source and installer migration.
- [SECURITY.md](SECURITY.md) — current and target threat model.
- [Architecture documents](docs/architecture/) — detailed subsystem design.
- [Operations runbook](docs/operations/runbook.md) — safe operational procedures and explicit no-deploy boundaries.
- [Requirement traceability](report/REQUIREMENT_TRACEABILITY_2026-12-10.md) — requirement/test/evidence mapping.
- [Historical reports](report/) — dated evidence, not current architecture authority.

## Current state — 2026-12-10

The operator-approved design is binding. Documentation reconciliation is still in progress on branch docs/operator-architecture-reconciliation-2026-12-09 and PR #13. This is not a production release or source implementation.

Known implementation gaps:
- Full root-equivalent Controller management and new consent version are not implemented.
- VPS-0 Controller+node must become the default install role; source still uses NodeActive=1 opt-in.
- VPS-1 must be installed as a native Swarm member and configured as Guest provisioner; prior read-only qualification does not prove membership.
- Guest currently serves Controller-signed discovery cache, not the full node-signed shared metadata bridge.
- V8 still relays remote measurement payload through the ingress.
- V9 ECMP evidence is lab-only; physical multi-node DL+UL acceptance is open.
- GitHub main branch protection/ruleset is not active. CODEOWNERS and a CI hash guard detect changes, but without branch protection they do not enforce mandatory owner review.

No VPS-2 deployment, production host modification, DNS change or Cloudflare deployment is authorized by this documentation work. See [CURRENT_STATE.md](docs/context/CURRENT_STATE.md) for the exact audit checkpoint.

## Development checks

The CI workflow currently includes the docs-contract guard (active-document links, targeted withdrawn-policy phrases, ToS/source version, required agent entrypoint references, CODEOWNERS and locked architecture hashes), Go build/vet/unit/race/e2e, cross-build, installer tests, Guest Worker typecheck/runtime tests, scale lab and V9 ECMP lab. A green CI result applies only to the exact commit SHA and lab scope shown in GitHub Actions. It does not prove real-host root management, Guest deployment or physical multi-node payload distribution.
