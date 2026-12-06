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

VPS-2 is NOT deployed and remains operator-only. Do not use the published
`v1.4.0-beta.2` as the VPS-2 handoff candidate. Current main has a red
exact-SHA CI check and F30/F31/T19/T20/T22/T23 are not closed; see
[CURRENT_STATE.md](../context/CURRENT_STATE.md).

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
revision, all-ingress Agent adoption, durable acknowledgements and
dashboard coverage are still open F30/T19 work. Do not claim this workflow
is implemented until its tests pass.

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

Current implementation does NOT yet perform installer-driven Worker/KV
provisioning or registration. Controller `STS_GUEST_URLS` and node
`STS_GUEST_BOOTSTRAP` are still static. Automatic Guest-list propagation
and Worker origin rollover remain F31/T20 OPEN. A deployed Worker with
missing/wrong `TRUST_PUB` is not a trusted discovery path. The current
origin-refresh path may serve a record marked `unverified` when the trust
key is absent; with a key, it does not yet enforce all
NetworkID/freshness/monotonicity/revocation checks. The current Agent
consumer also lacks full NetworkID/freshness/expiry/revision checks.
Treat Guest recovery as NOT production-trusted until F31/T20 closes these
gaps. The Worker validates the controller-signed record, not the publishing
caller's NodeID. No-CF mode must remain fully operational.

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

## 7. Historical records

Older entries in this file's Git history refer to the V1/V2 hybrid
prototype, including 5060/8080, `install.sh`, per-operator Guest wording,
and early trust/manifest commands. They are historical only and must not
be used as current deployment instructions. See
[`deployment-vps1.md`](deployment-vps1.md) and
[`vps0-gate.md`](vps0-gate.md) for dated records, not current status.
