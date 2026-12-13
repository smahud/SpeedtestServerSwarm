# MASTER PROMPT V19 — PRODUCTION FABRIC RESOLUTION, CANONICAL CONFIGURATION & FLEET COMPLIANCE CLOSURE

**Recorded:** 2026-12-13 (operator-supplied in-session; this file is the
durable repository record of the V19 execution mandate — historical prompts
are historical evidence, V19 is the CURRENT mandate after this record).
**Project:** SpeedtestServerSwarm · **Repository:** `smahud/SpeedtestServerSwarm`
**Baseline at delivery:** latest `main` `0a968596ece825919fada0a9084ca7d81e609e15`
(the commit that added the root-level `OoklaServer.properties`).
**Previous execution:** V18 · **Previous release:** `v1.6.0-beta.1`.
**Priority:** P0 — final product objective above all other work.

The full operator text is preserved below, lightly reformatted for the
repository (no semantic change). Execution evidence:
[report/2026-12-13-v19-execution.md](../../report/2026-12-13-v19-execution.md),
[initial audit](../../report/2026-12-13-v19-initial-audit.md),
[configuration audit](../../report/2026-12-13-v19-configuration-audit.md),
[port-policy decision](../../report/2026-12-13-v19-port-policy-decision.md),
[fabric feasibility](../../report/2026-12-13-v19-production-fabric-feasibility.md).

---

## PART 1 — Mission and non-negotiable objective

VPS-1 (registered official Ookla F-Node, Server ID 75239) remains the
official public endpoint. When an authentic, unmodified official Speedtest
client performs a measurement against VPS-1, multiple eligible Swarm nodes
must directly contribute their own measurement capacity to the same client
session. The client stays unmodified; the endpoint and registration stay
intact; one session uses multiple physical workers; each worker serves its
own connections; DOWNLOAD and UPLOAD both distributed; no Swarm VPS becomes
a mandatory payload transit bottleneck; no payload relayed through
Controller, peers or Cloudflare Worker; results authentic and attributable.
The Swarm is the coordination, discovery, authorization, health and
routing-control system — **not the payload transport**.

Permanent architecture (operator-approved): VPS-0 Master Controller + native
measurement Node; VPS-1 official F-Node 75239; VPS-2 third physical
development F-Node; VPSxxx future operator-deployed Production Beta host;
one NetworkID and one fleet; automatic membership; dedicated-host policy;
full Controller root authority; Cloudflare Guest Discovery metadata-only;
membership and serving eligibility separate; never fake serving eligibility
(NAT/CGNAT members stay members but not direct-serving-eligible).

## PART 2 — Mandatory reading

START_HERE, ARCHITECTURE_CONSTITUTION (locked), operator decision baseline
2026-12-10 + addendum 2026-12-13, CONTRACT, TERMS_OF_SERVICE, README,
CURRENT_STATE, REQUIREMENT_TRACEABILITY (+V18), the V18 reports, runbooks,
and the architecture research docs; plus implementation files, tests,
installer, CI, release tooling. Historical prompts never override newer
operator decisions.

## PART 3 — Baseline and initial audit

Verify latest SHA/branch consolidation/CI on the exact SHA, current release
and tag, whether the root-level properties file ships in any release
package, active installer template paths, and live-vs-repository
configuration comparison without exposing secrets. V18 findings (zero-relay
fabric blocked, CLI acceptance pending, migration edge cases, dedicated-host
problems, port-policy inconsistencies, stale docs, release governance gaps)
must not be closed by documentation status changes alone.

## PART 4 — P0 canonical configuration architecture

Two configuration files become the actual operational sources:
`.env` (Swarm; role-specific, rendered from `templates/env.controller` /
`templates/env.node` by the same installation invocation; required values
collected then; defaults/optional documented; existing valid `.env`
preserved byte-for-byte on upgrades; required legacy-key migration atomic,
backed up, auditable; duplicates rejected; invalid values fail closed;
parsed as DATA, never sourced; installer and Go runtime agree; installed
files verified against the release templates) and `OoklaServer.properties`
(native measurement server: ports, HTTP compatibility, domains, TLS,
limits, tracking — preserved during ordinary upgrades; no secrets inside).

Single source of truth per responsibility (the table in the mandate);
systemd carries only paths; no undocumented command-line overrides in
production (`-ports` stays an isolated-test override). Fix the installer
defect where `TEMPLATE_ENV` is assigned but `.env` is printf-generated.
Permissions: `.env` 0600 root; properties 0640-ish root+service-readable;
protected certificates; no live `.env` or credentials in Git (gitignore
without excluding the committed templates or `.env.example`).

Reconcile the root reference `OoklaServer.properties` (169-line official
sample) against the active deployment template: preserve the root file as
the official reference baseline, reconcile active settings, document
intentional deviations, add automated drift tests, ensure the installer
uses the approved template, and cover the delivered configuration in
release packaging/checksums. Never create three competing defaults.

## PART 5 — Detailed properties audit and correction

Port policy (5060 vs 8080): verify the official requirements from
authoritative documentation, inspect the live registered VPS-1 properties
and real listeners, distinguish Ookla hosting requirements from Swarm
management requirements, and prepare a documented port-policy decision.
Never silently add/remove 5060 on VPS-1; no VPS-1 official
properties/DNS/firewall/registration change without explicit operator
approval; if verified official requirements contradict CONTRACT, report
the evidence and request the operator decision first.

TLS: placeholder certificate lines must never ship as valid production
configuration (comment them out in the deployment profile); validate the
pair together (readability, match, expiry, hostname SAN); validate reload/
renewal; never silently downgrade production HTTPS to self-signed;
self-signed stays LAB-only; do not claim Let's Encrypt support unless it
actually works (the Go daemon has no internal issuer — design the smallest
reliable provisioning/renewal mechanism instead of a framework). Cert paths
belong in properties; private key material never in `.env` or Git;
production locators advertised only after the certificate is valid and
externally verified.

Allowed domains: verify upstream matching semantics; keep official-client
compatibility without opening everything. Logging: choose systemd journal
(console) or a dedicated project directory with correct
owner/permissions/rotation; never depend on hard-coded `/root/speedtest`;
never run as root just for logging.

Property implementation parity: classify every property (IMPLEMENTED /
IMPLEMENTED WITH DEVIATION / UPSTREAM REFERENCE ONLY / NOT IMPLEMENTED /
INVALID) — including `http.maxHeadersSize` vs the key the Go daemon reads,
`udpPorts` listener application, `httpPorts`, `useIPv6`,
`enableAutoUpdate`, `workerThreadPool.*`, `clientAuthToken.denyInvalid`,
`logging.*`, `minimumTLSProtocol` (previously hardcoded TLS 1.2),
`ipTracking.*`. Never advertise an upstream property as functional if the
daemon ignores it. Consistent parser behavior across installer, runtime
and tests; duplicate/invalid/conflicting settings detected; unrelated
official properties preserved during migration.

## PART 6 — Fix defaults and stale references

Audit all templates, `.env.example`, installer, main.go, configfile, unit
generation, README, runbooks and release templates; reconcile inconsistent
controller locators against the actual signed discovery record; remove
stale pre-V10 bootstrap comments and historical V8 static-backend examples
from the final product configuration; templates complete and independently
usable; every new install gets a valid role-specific configuration in one
invocation.

## PART 7 — Production fabric resolution

The primary functional blocker (VPS-0 NAT-fronted; VPS-1 provider-owned
subnet without customer BGP; VPS-2 LXC/NAT; no shared-VIP multipath
fabric). Investigate BYOIP+ASN+BGP, managed anycast with genuine per-flow
distribution, provider ECMP, alternative hosting — with public prefix/ASN
requirements, provider routing support, per-flow ECMP, return-path
symmetry, withdrawal, BFD, cross-provider limits, complexity, cost, lead
time, and impact on the official registration. Prove routing behavior;
never assume anycast gives per-flow distribution; no Swarm VPS may become
an application-layer relay; no purchases without explicit operator
approval. Integration requirements (controller-signed leases, expiry and
replay protection, capacity-aware per-direction eligibility, per-flow
routing, fail-closed, withdrawal/recovery); `STS_ROUTE_ENABLED` stays
disabled until a real production fabric is verified. Serving eligibility
ladder: member / online / reachable / network-attached / fabric-attached /
serving-eligible / serving / draining / degraded / offline / revoked.

## PART 8 — Legacy migration corrections

Verify `is-enabled` after disabling (fail on failure); inventory never
claims stopped+disabled without proof; orphan termination durable in the
migration record (executable identity preserved); inventory write failure
fails closed; TCP and UDP port occupancy both verified; robust generated
and custom unit discovery; byte-for-byte properties backups with SHA256;
active-properties adoption only when unambiguous; rollback safe; never two
competing measurement services; negative tests for failed disable, failed
inventory write, orphan process, invalid backup, occupied UDP port and
interrupted migration.

## PART 9 — Dedicated host and security compliance

Inventory all listeners/services/processes on VPS-0/1/2; classify
infrastructure vs prohibited workloads (nPerfServer etc.); prepare safe
migration/removal plans with recoverable backups; verify final workload
state, firewall rules, external exposure, UAEG 3902 exposure, SSH exposure;
no unnecessary open ports; `--dedicated-allow` is never a permanent
exception. Maintain Controller full root authority, root-owned executor,
signed/encrypted task channel, NetworkID/NodeID binding, replay
protection, durable audit, credential redaction, secure rollback; never
commit or disclose credentials.

## PART 10 — Official client physical acceptance

The mandatory client is the authentic unmodified official Ookla CLI against
Server ID 75239, after the fabric is genuinely available; all node
combinations; DOWNLOAD, UPLOAD, packet loss, latency, stability, worker
failure/recovery, controller outage, route withdrawal, session completion.
Required proof per worker: session UUID, client source port, actual TCP
connection attribution, actual DL/UL bytes, NIC counters, packet captures,
route/nexthop state, controller lease, health/capacity, client-reported
totals; prove every participating node served real traffic and no node
relayed another's payload; control-plane traffic distinguished; a healthy
node or issued lease is not proof of payload contribution; ECMP LAB is
PASS_LAB only — a real physical test must be labeled PASS_REAL; if
rate-limited, wait for an authorized window — never bypass.

## PART 11 — Documentation reconciliation

Audit every document individually; correct all stale references; create
the V19 mandate record, execution report, configuration audit, canonical
configuration reference, port-policy decision report, production-fabric
architecture/feasibility report, updated traceability, CURRENT_STATE,
README, START_HERE, operational runbooks. The configuration reference
explains controller `.env`, node `.env`, properties, required/optional
values, defaults, permissions, installation behavior, upgrade
preservation, TLS, ports, validation, reload/restart requirements.
Historical evidence preserved, marked HISTORICAL; no document contradicts
the CONTRACT or approved architecture.

## PART 12 — Testing and release discipline

Every pushed commit passes the complete required CI suite (gofmt, go vet,
full unit, E2E, race, cross-build amd64/arm64, installer, updater,
configuration parser, configuration parity, migration, Guest, scale-lab,
V9-lab, V15-lab, new configuration regression suite, release integrity).
Automated tests cover the official reference file AND the active deployment
profile. No release with an open mandatory gate. Release requirements:
exact source SHA, green CI on that SHA, deterministic builds, signed
manifests, verified checksums, SBOM, build provenance, offline signer
custody ceremony for Production Final, signed tag, immutable release
governance, verified installer URLs and configuration assets. V18 is not
retroactively presented as V19 or Production Final.

## PART 13 — Execution order

Phase 0 baseline verification → Phase 1 configuration architecture →
Phase 2 installer and migration → Phase 3 fleet compliance → Phase 4
production fabric resolution (keep working while the network decision
pends) → Phase 5 physical acceptance → Phase 6 release and Beta handoff
(VPSxxx stays operator-only).

## PART 14 — Authorization boundaries

VPS-1 Server ID 75239 never sacrificed for a test; no changes to its
official properties, DNS, ports, firewall or registration without explicit
operator approval; no purchases (BYOIP/ASN/Anycast); no VPSxxx deployment;
no credentials in GitHub or reports; no Constitution modification; no ToS/
dedicated-host weakening; no client modification; no relay substituted for
zero-relay. Credentials are supplied per session by the operator.

## PART 15 — Required final report

Repository (starting/final SHA, commits, branches, PRs, CI evidence,
release status); configuration (root/template/env analyses, precedence,
property support matrix, TLS status, port policy, installer behavior,
upgrade preservation proof); fleet (per-VPS version, NodeID, NetworkID,
role, health, reachability, eligibility, fingerprints, listeners,
firewall, workload compliance, controller management verification — no
secrets); fabric (selected architecture, capabilities, proof, remaining
requirements); official acceptance (CLI version, results, per-worker bytes,
NIC accounting, zero-relay proof); requirement traceability with
PASS_LAB / PASS_REAL / PARTIAL / FAIL / BLOCKED / NOT_RUN / N_A; final
readiness verdict (DEVELOPMENT_READY / BETA_READY / BETA_DEPLOYED /
PRODUCTION_FINAL per CONTRACT §0.4 and the V17 addendum).

## PART 16 — Final instruction

Do not over-engineer; keep the existing architecture; the two configuration
files become the operational foundation of every installation; the product
must be easy to install, maintain, consistent across all VPSs, capable of
controlled remote administration — but above everything else:

**THE PROJECT IS NOT COMPLETE UNTIL ONE UNMODIFIED OFFICIAL SPEEDTEST CLIENT
CAN TEST THE REGISTERED VPS-1 ENDPOINT AND HAVE ITS ACTUAL DOWNLOAD AND
UPLOAD PAYLOAD SERVED DIRECTLY BY MULTIPLE PHYSICAL SWARM NODES IN THE SAME
SESSION, WITHOUT ANY SWARM NODE BECOMING A PAYLOAD RELAY OR BOTTLENECK.**

Swarm coordinates. The network fabric routes. Every worker serves its own
traffic. Do not declare victory before it is physically proven.
