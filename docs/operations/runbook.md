# Operator runbook — current project operations

Status: P0 policy-aligned on 10 December 2026; V17 update 13 December 2026. This runbook
is subordinate to [CONTRACT.md](../../CONTRACT.md), the
[canonical roles and authority model](../architecture/roles-and-authority.md)
and [CURRENT_STATE.md](../context/CURRENT_STATE.md). Do not execute a
historical command below unless it is explicitly revalidated against the
current signed release.

> **V19 (2026-12-13):** the installer now RENDERS the role templates
> (`templates/env.controller` / `templates/env.node`) in the same
> invocation that collects the required values, and structurally verifies
> the rendered `.env` against the template; existing `.env`/properties are
> preserved byte-for-byte on upgrades and the legacy-key repair is atomic,
> per-key backed up (`.env.repair-<KEY>.backup.<ts>`) and validated. TLS
> pairs are validated at install time (placeholder values, certificate/key
> mismatch and expiry all fail closed BEFORE any mutation; `https://`
> advertise endpoints require a verified pair). The root repository
> `OoklaServer.properties` is the byte-stable official REFERENCE baseline —
> never a deployment profile. See
> [configuration-reference.md](configuration-reference.md) (operative) and
> [report/2026-12-13-v19-configuration-audit.md](../../report/2026-12-13-v19-configuration-audit.md).
> Port policy: REGISTERED speedtest.net hosts (VPS-1, ID 75239) keep
> 5060+8080 TCP+UDP per the official acceptance policy; Swarm/new nodes
> stay 8080-only — [port-policy decision](../../report/2026-12-13-v19-port-policy-decision.md).

> **V17 (2026-12-13):** the canonical topology now includes VPS-2 as the
> third physical DEVELOPMENT F-Node, and the Production Beta target is the
> future operator-selected host `VPSxxx`, deployed MANUALLY by the operator
> with the generic one-invocation installer — see
> [vpsxxx-runbook.md](vpsxxx-runbook.md) (operator decision addendum
> [SSC-DEC-2026-12-13-ADDENDUM](../context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md)).
> Deployment of VPS-2 as a development node is authorized for the V17
> session; VPSxxx deployment is operator-only.

## 1. Architecture and roles

- VPS-0: one Master Controller and one native measurement Swarm Node, represented exactly once.
- VPS-1/VPS-2/later VPS: native Swarm Nodes running Ookla-compatible measurement service, Swarm Agent and isolated privileged executor.
- Cloudflare Guest Discovery: zero or more optional external Workers, shared by all nodes. A Guest Worker is not a VPS, member role, controller replica, administrator or measurement proxy.
- Exactly one NetworkID and one project fleet exist. Every project VPS is a native member; no installed non-member, standalone or independent-NetworkID mode exists.
- VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision. Preserve their existing NodeIDs and persist that acceptance without another prompt. VPS-2 and all future project installs explicitly accept in the same invocation.
- Every project VPS is dedicated to OoklaServer/SpeedtestServerSwarm; unrelated application workloads are prohibited.
- The Master Controller has full root-level host administration authority over every project VPS, including VPS-0 itself. NetworkID/NodeID are cryptographic target bindings, not scope carve-outs. Secure task channel, audit, revocation and executor boundaries are mandatory.
- UAEG may remain as protected management infrastructure but is not a runtime dependency or the sole route for Controller maintenance.

## 2. Install (P0 target — do not deploy legacy tags)

The previously published `v1.4.0-beta.3` and current config-first/two-invocation installer predate the approved P0 policy. Do not deploy them as a compliant P0 release. VPS-2 deployment and live-host migration remain blocked until a new signed release has passed the P0 gates and the operator authorizes deployment.

The approved production installer flow is one invocation:
1. Run the verified Controller or Node entrypoint from the new P0 signed release.
2. For VPS-0/VPS-1 migration, apply the operator-approved `tos-2026-12-10` acceptance to the existing identities without another prompt. For VPS-2 and every future install, display the complete ToS and dedicated-host/no-mixed-workload declaration before changing the host.
3. VPS-2/future owner explicitly accepts in that same invocation. Decline/cancel means no project installation and no residual Agent, daemon, privileged executor, systemd unit or membership.
4. The installer checks host suitability and gathers essential metadata, generates validated configuration, verifies the release and Controller trust anchor, installs the native service/Agent/root executor, then automatically enrolls.
5. Success is reported only after signed membership, native health and secure admin-channel verification. If any mandatory step fails, rollback the incomplete install; do not leave a standalone or pending-unenrolled production install.

There is no separate `--admin-authorized` flag, no optional enrollment and no config-first second run. VPS-0 must always be Controller+Node. Controller-only is test-harness-only.

The old install commands and two-file handoff below historical records are not deployment instructions. Obtain the exact URL/tag only from a new verified signed P0 release. Port 8080 remains the only mandatory inbound Swarm port; additional ports must be justified by official Ookla properties and an approved deployment plan.

## 3. Controller bootstrap and discovery

The initial bootstrap locator is
`speedtest.yapsidarussalam.or.id:8080`. It is a mutable address, not the
Controller identity. Preserve the persistent signer and NetworkID during
ordinary domain/IP changes.

A valid Controller deployment must serve a controller-signed
`/swarm/v1/discovery` document. A generic HTTP 200 or unrelated service
response is not sufficient. The public Controller signing key is exported
from VPS-0 by the operator and pinned out-of-band by nodes/Workers. Never
copy the private signing key off VPS-0.

The manual Change/Force Re-announce operation, independent locator
revision, all-ingress Agent adoption, durable acknowledgements and status
coverage are IMPLEMENTED and lab-tested (V7b) and run LIVE on the VPS-0
controller: `GET /swarm/v1/admin/discovery/status` and
`POST /swarm/v1/admin/discovery/announce` (operator bearer; mandatory
preflight). Do not claim capabilities beyond the recorded evidence.

## 4. Cloudflare Guest Discovery (optional)

A Guest Worker runs on Cloudflare, not on the VPS that provisions it. Any
authorized node's operator may choose to provision/associate a Worker
using that operator's own permitted, scoped Cloudflare access. The Worker
is shared by the whole NetworkID; one Worker is not required per node.

Target installer behavior when enabled: provision Worker + Workers KV,
deploy project Worker code, pin the Controller PUBLIC key, set the initial
origin, verify health, and submit the URL for authenticated/auditable
Controller approval. Cloudflare credentials are provisioning-only and
must never be placed in the Worker, Controller registry, gossip, another
VPS, Git or reports.

Current status (V7b, 2026-12-06): F31/T20 is CLOSED at lab level —
optional installer provisioning (`installer/guest-provision.sh`),
authenticated registration, automatic signed Guest-list propagation and
origin rollover are implemented and lab-tested; the LIVE Worker has
TRUST_PUB pinned and serves verified discovery (locator follows the
newest verified controller locator; anchorless refresh fails CLOSED).
A deployed Worker with missing/wrong `TRUST_PUB` is still not a trusted
discovery path; additional live deployments are operator-optional. The
Worker validates the controller-signed record, not the publishing
caller's NodeID. No-CF mode remains fully operational.

Guest stores/serves only minimal controller-signed public discovery data.
It must never receive controller private keys, node private keys,
Cloudflare deployment tokens, operator bearer tokens, exact physical
addresses, private registry data, admin credentials or measurement payload.

## 5. Recovery and maintenance

**Controller unreachable:** existing native services and verified P2P continue. No new authoritative membership or Controller admin tasks are issued. Previously issued tasks are accepted only inside their signed short validity window; expired/replayed/revoked tasks are rejected. Guest is discovery-only and cannot issue commands.

**Guest fallback:** a node may query an approved Guest Worker and adopt only a fresh, network-matching record whose Controller signature verifies against its pinned trust anchor. A cached Guest record does not prove Controller availability and confers no admin authority.

**Controller maintenance:** the Controller has full root-level authority over every project VPS, including VPS-0 self-administration, VPS-1, VPS-2 when deployed and all future nodes. OS/package upgrades, dependencies, project/OoklaServer updates, systemd, firewall/network configuration, diagnostics, repair, reboot, rollback and recovery are examples, not an exhaustive allowlist. Use only the secure signed administration task channel. Every task must be target-bound, expiry/replay protected and audited. Never use shared root passwords or expose an unauthenticated public shell. The former typed-only `drain|resume|restart|repair|diagnostic` surface is legacy and does not satisfy P0.

**Leave/revocation:** local leave disables the privileged executor and remote task acceptance immediately, even offline; the node stops new measurement assignments and publishes a signed leave when a trusted path returns. Controller revocation blocks new tasks and expires queued work. Uninstall removes the executor, credentials and project services.

**Existing-host ToS approval:** VPS-0 and VPS-1 are the only pre-existing project hosts and the operator explicitly approved `tos-2026-12-10` for both on 2026-12-10. Preserve their existing NodeIDs and persist that approval without another prompt; the old `tos-2026-11-29` record alone is not the source of acceptance. VPS-2 and future installs explicitly accept in the same invocation. Do not confuse ToS acceptance with deployment authorization.

## 6. Protected infrastructure

- VPS-1 is an existing official Ookla F-Node reference. Default to
  read-only qualification. Do not replace its production Ookla service,
  change ports/properties/DNS/firewall/systemd or alter UAEG without
  separate explicit authorization.
- VPS-0 changes require a read-only preflight, service/port ownership
  identification, backup and explicit operator authorization.
- VPS-2 is operator-deployed only after BETA_READY.
- Never put SSH credentials, API tokens, private keys, cookies, raw
  environment files, exact private physical addresses or sensitive logs
  in GitHub, reports or this runbook.

> **HISTORICAL EXECUTION RECORD — DO NOT RUN AS CURRENT INSTRUCTIONS.** The following V10b release commands and two-invocation installer steps predate P0 ToS `tos-2026-12-10`, automatic install-time membership and full Controller root authority. They are retained only as audit history. Current installation policy is in §2 and CONTRACT §7. A new signed P0 release is required.

## 7. Historical VPS-2 release handoff checklist (V10b state, 2026-12-07)

Everything in this section is operator-only: the agent never holds the
signer private key or VPS credentials. Recommended version:
**v1.5.0-beta.1** (minor bump — the V8 distribution engine, the V9 lab
and the V10 trust bootstrap are new capabilities since 1.4.0-beta.3;
final choice is the operator's release-prep decision).

### 7.1 Release-prep commit (from a green main, single commit)

1. `VERSION` -> `1.5.0-beta.1`
2. `cmd/speedtestserver/main.go` `var daemonVersion = "1.5.0-beta.1"`
   (the CI version-coherence step enforces the equality — introduced
   2026-12-07, commit `9cab978`)
3. `RELEASE_TAG` in `install-node.sh`, `install-controller.sh` and
   `installer/install-core.sh` -> `v1.5.0-beta.1`
4. Run `tools/release-pin.sh` (regenerates UPDATER_SHA256 /
   RELEASE_ANCHOR_PEM / CORE_SHA256 pins — idempotent)
5. Update the README install URLs to the new tag
6. Push; require ALL THREE CI jobs green on the exact SHA (build-test,
   scale-lab, v9-lab)

### 7.2 Build, sign, publish (signer keypair #5)

1. `tools/build-release.sh <green-sha> <out-dir> <keypair5-private.pem>`
   — double-build determinism, per-arch Ed25519-signed manifests,
   SHA256SUMS, SBOM, BUILD_PROVENANCE, artifact verification
2. Verify the key's public half against the repo anchor:
   `templates/release.pub` at the release SHA is the authority. Current
   signer: keypair #6 (V18 rotation, 2026-12-13 — the #5 private half was
   lost with the recycled V14 sandbox), DER SHA-256
   `c2dc77bdb30fc64e7d9d5c24b645b9518c8e428e9d60b78ecbe8844408960ee7`;
   the full rotation history is in CONTRACT §9's dated note
3. Tag `v1.5.0-beta.1` at the exact green SHA; publish the GitHub
   prerelease with the kit
4. Live-URL verification + clean-install lab against the published URLs
   (exactly as beta.2/beta.3 were verified)

### 7.3 VPS-0 controller update (operator console; rollback pattern §6)

Backup `.env` + current binary first. Install the new controller build,
restart, then verify: `/swarm/v1/health` = ok; the signed discovery
envelope now carries `signer_pub`; the V8 distribution ingress still
enabled (journal line `distribution: enabled`). Rollback = restore the
backed-up `.env` + binary + restart.

### 7.4 VPS-2 node install (fresh host; the beta acceptance START, §0.4)

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.5.0-beta.1/install-node.sh | bash
# first run: STATUS=CONFIG_REQUIRED (exit 10) — edit the TWO files:
#   /opt/speedtestserver-node/.env  (NodeName/NodeAddress/NodeCity/
#     NodeProvince/NodeCountry, STS_ROLE=node,
#     STS_MASTER_API=http://speedtest.yapsidarussalam.or.id:8080,
#     STS_ADVERTISE_ENDPOINT=http://<vps2-host>:8080)
#   /opt/speedtestserver-node/OoklaServer.properties (keep 8080)
# STS_TRUST_PUB: leave unset — the installer bootstrap fetches signer_pub
# (works once §7.3 is done); until then use the manual pin (VPS-0:
# /var/lib/speedtestserver/controller_signer.json, public half = last 64
# hex of "priv").
# rerun the SAME command with --accept-terms -> STATUS=ENROLLED (exit 0)
```

Open 8080 tcp+udp inbound. Verify on VPS-0: `GET /swarm/v1/members`
(operator bearer) shows the new node. Then the acceptance protocol:
official CLI pinned session vs VPS-2, P2P discovery, capacity reporting,
restart/reboot soak, and the production-beta gates (CONTRACT §0.4).

## 8. Historical records

All V10 and earlier installation commands and administration instructions below are retained as historical evidence only. They are superseded by the P0 policy in CONTRACT §0.2.2, TERMS_OF_SERVICE.md (`tos-2026-12-10`) and the V11 master prompt. Do not execute them as current deployment instructions.


Older entries in this file's Git history refer to the V1/V2 hybrid
prototype, including 5060/8080, `install.sh`, per-operator Guest wording,
and early trust/manifest commands. They are historical only and must not
be used as current deployment instructions. See
[`deployment-vps1.md`](deployment-vps1.md) and
[`vps0-gate.md`](vps0-gate.md) for dated records, not current status.
