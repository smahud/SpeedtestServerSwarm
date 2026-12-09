# Terms of Service — current source-bound version

**Active source version:** tos-2026-11-29  
**Source binding:** internal/swarm.ToSVersion  
**Status:** This is the ToS version currently recognized by the source baseline, not the new root-authority ToS required by the 2026-12-09 operator decision.

> IMPORTANT: This version records the previous consent scope. It does not authorize the newly approved full root-equivalent Controller administration. The next release must use the separate draft ToS linked below and require fresh explicit acceptance. Do not treat this file as sufficient consent for the expanded authority.

## 1. Participation and host declaration

By explicitly accepting this version and installing the project, the owner declares that the host is suitable and dedicated to the Swarm service under the policy then in force. The node may run the native Ookla-compatible measurement service and the Swarm Agent, publish approved operational metadata and participate in membership/discovery.

Membership admission is automatic after explicit durable consent, identity proof and successful Controller policy checks. There is no per-node human approval for an ordinary node role. A valid install without Controller connectivity remains pending synchronization and retries when trusted paths return.

## 2. Durable consent

Consent is recorded against the exact ToS version, canonical NodeID and acceptance timestamp. Running as root, invoking sudo, starting the daemon or setting environment variables does not constitute consent. Missing, corrupt, stale-version or identity-mismatched records fail closed.

A material change to the authority or data-sharing scope requires a new ToS version and fresh acceptance. Existing consent must never be silently upgraded.

## 3. Previous administrative scope

This source-bound version permits only the optional, separately declared typed project-maintenance capability represented by the source's admin_authorized field. It does not grant general host-root access. This reflects the old source contract only.

The operator approved a materially expanded root-equivalent Controller authority on 2026-12-09. This current version does not cover that new scope. Before the next release activates it, the owner must review and explicitly accept the [draft tos-2026-12-09](docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md).

## 4. Measurement and metadata

The Swarm may exchange node identity, public endpoint, coarse location, health, capacity, version, freshness and membership/revocation information as needed for operation. Exact physical inventory remains Controller-protected. Measurement results must be genuine; the project does not fabricate results or manipulate client-reported speeds.

Cloudflare Guest is a separate discovery service. It does not receive root credentials, private signing keys or measurement payload.

## 5. Leaving and revocation

Consent is revocable through the documented leave/uninstall process. The Controller records revocation and distributes it through signed membership state. A revoked identity must not silently rejoin; rejoining requires fresh consent and the policy-defined re-admission path.

The owner retains host/provider-account ownership and out-of-band recovery responsibility.
