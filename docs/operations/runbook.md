> **BINDING OPERATOR CORRECTION — 2026-12-09:** Follow docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflicting historical procedure is superseded. Install + accept automatically makes the host a Swarm member without per-node approval; decline aborts. Controller has full root-equivalent administration authority over accepted members. VPS-0 is Controller + node; VPS-1 is official F-Node + node + initial Guest provisioner; VPS-2 and later installations auto-join. Guest is a shared signed metadata bridge, never a payload proxy or root administrator. Final data-plane acceptance is direct multi-physical-node DL and UL contribution to one official-client session using VPS-1's registered endpoint, with no single-node mandatory payload transit. This banner does not convert historical test evidence into a PASS; verify exact implementation and evidence separately.

---

# Operator runbook — current project operations

Status: aligned to canonical architecture on 6 December 2026. This runbook
is subordinate to [CONTRACT.md](../../CONTRACT.md), the
[canonical roles and authority model](../architecture/roles-and-authority.md)
and [CURRENT_STATE.md](../context/CURRENT_STATE.md). Do not execute a
historical command below unless it is explicitly revalidated against the
current signed release.

## 1. Architecture and roles

- VPS-0: one Master Controller. Master Discovery is the signed
  `/swarm/v1/discovery` API served by that Controller.
- VPS-1/VPS-2/later VPS: native Swarm Nodes running Ookla-compatible
  measurement service plus Swarm Agent.
- Cloudflare Guest Discovery: zero or more optional external Workers,
  shared by all nodes. A Guest Worker is not a VPS, member role, controller
  replica, administrator or measurement proxy.
- The Controller is the sole Swarm policy authority. It does not gain
  general OS-root access to nodes. The implemented maintenance surface is
  limited to signed/audited typed project-service operations; optional
  `--admin-authorized` consent applies only to that typed capability.
  General host administration, if needed, remains on a separate legitimate
  owner-provisioned authenticated channel outside the Swarm protocol.

## 2. Install (current release process)

VPS-2 is NOT deployed and remains operator-only. The VPS-2 deployment
release is a NEW signed release cut from a green main SHA with signer
keypair #5 (V10 decision: `v1.4.0-beta.3` predates the V8/V9/V10 source
and is not the VPS-2 release — CONTRACT §9). Until that release is cut,
the README install commands below are the SHAPE of the entrypoints, not
a clearance to deploy.
F30/T19 and F31/T20 are CLOSED at lab level by V7b; T22 (VPS-0/VPS-1
qualification) is COMPLETE; the V9 session repaired a red CI at main
`2dc9d05` (commit `b5c8a22`) — see
[CURRENT_STATE.md](../context/CURRENT_STATE.md) and revalidate live
before acting.

After BETA_READY is independently evidenced and a new signed release is
published, use only the two verified release entrypoints:

- Controller: `install-controller.sh`
- Native node: `install-node.sh`

The exact tag/URL must come from the verified release handoff; do not
replace the placeholder with a guessed version.

The first invocation is configuration-first: it prepares the role
workspace `.env` and official-format `OoklaServer.properties`, then
stops at `CONFIG_REQUIRED` without installing/starting the service.
The operator edits the required fields, reviews the ToS and explicitly
accepts it, then reruns the same verified entrypoint. Use
`--admin-authorized` only if the owner separately consents to the
bounded typed project-maintenance capability.

Port 8080 is the only mandatory inbound Swarm port. Native service uses
TCP+UDP as required by the official properties; control/gossip share the
project's 8080 surface. Other ports are optional and must be configured
through `OoklaServer.properties`. Do not assume 5060 or any other port is
mandatory. Preserve unrelated services, firewall, DNS and UAEG.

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

**Controller unreachable:** existing native services continue; nodes use
their durable state and bounded P2P gossip. New authoritative enrollment
or policy changes wait for a trusted Controller path. No node promotes
itself to Controller.

**Guest fallback:** when direct Controller and known peer paths fail, a
node may query an approved Guest Worker and adopt only a fresh,
network-matching record whose Controller signature verifies against its
pinned trust anchor. A cached Guest record does not prove that the
Controller is currently online. If all trusted paths are unavailable,
rediscovery cannot be guaranteed.

**Maintenance:** use only authenticated Controller typed operations
(`drain|resume|restart|repair|diagnostic`) with the required explicit
typed-maintenance consent. Do not add shell commands, arbitrary scripts,
shared root passwords or peer/Guest authority. Respect the owner's
separate administration channel for any general host-level task.

**Leave:** `speedtestserver --leave` / the current verified uninstall
procedure follows the signed leave/revocation policy. Confirm exact
entrypoint/flags from the release README; do not use legacy `install.sh`.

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

## 7. VPS-2 release handoff checklist (V10b state, 2026-12-07 — OPERATOR-executed)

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
2. Verify the key's public half against CONTRACT §9:
   DER SHA-256 `f60952f14d42b5eecc9183c4d6a4462cd4f6293e78bf1bb6abacae396fe8c727`
   (`templates/release.pub` must match)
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

Older entries in this file's Git history refer to the V1/V2 hybrid
prototype, including 5060/8080, `install.sh`, per-operator Guest wording,
and early trust/manifest commands. They are historical only and must not
be used as current deployment instructions. See
[`deployment-vps1.md`](deployment-vps1.md) and
[`vps0-gate.md`](vps0-gate.md) for dated records, not current status.
