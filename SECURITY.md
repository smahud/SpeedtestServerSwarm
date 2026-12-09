# Security Policy and Threat Model

**Last reconciled:** 2026-12-10  
**Binding design:** [Architecture Constitution](docs/architecture/ARCHITECTURE_CONSTITUTION.md), [Operator Architecture Amendment](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md), and [CONTRACT §3–5](CONTRACT.md).

## 1. Reporting

Report suspected vulnerabilities privately to the repository owner/maintainer. Do not publish credentials, private keys, Cloudflare tokens, operator bearer tokens, private host addresses, raw environment files or exploit details in public issues. Include affected commit, component, impact and a safe reproduction. Rotate any credential that may have been exposed.

## 2. Security architecture

The Swarm has one NetworkID and one Master Controller authority on VPS-0. Every accepted installation has a unique durable NodeID and private identity key. The Controller has two separate trust responsibilities:
- policy/membership signing and discovery;
- authenticated privileged administration of accepted hosts.

These responsibilities must use cryptographically distinct key material or explicitly separated key purposes. The software release-signing key is also a separate trust domain. Cloudflare Guest has no Controller signing key and no administrative authority.

The operator-approved design grants the Master Controller full root-equivalent remote administrative authority over every accepted member. This is disclosed and accepted in the ToS before installation. This authority is not optional typed maintenance and must not be weakened to project-directory-only access. Security is achieved by authenticating, authorizing, auditing, revoking and recovering the privileged channel—not by removing the approved authority.

## 3. Trust boundaries and actors

**Controller compromise has fleet-wide impact:** because the approved Controller holds root-equivalent authority over every accepted member, compromise of VPS-0, its management signing authority or an authorized operator credential can lead to host-level compromise across the Swarm. VPS-0 is therefore the highest-trust and highest-impact asset. Protect it with hardened access, MFA at the human access boundary, minimal operator accounts, protected key storage, independent backups, monitoring and a tested emergency revocation procedure. Never describe this risk as eliminated by typed commands or by the Worker; the accepted design deliberately grants broad authority.

| Actor/component | Trusted capability | Explicitly not trusted for |
|---|---|---|
| Operator / host owner | Owns host/provider account; grants installation consent; controls out-of-band recovery | Must not expose provider credentials to Swarm |
| Master Controller VPS-0 | Sole membership/policy authority; root-equivalent admin authority over accepted members | Must not accept peer/Guest policy or unverified jobs |
| Native Swarm node | Own identity; serves its own measurement flows; signs its own announcements; verifies Controller jobs | Cannot administer peers or grant Controller authority |
| Peer node | Exchanges signed, bounded, verified records | Cannot invent membership, policy, revocation or admin commands |
| Cloudflare Guest Worker | Validates/stores/forwards signed discovery and metadata envelopes | No root, policy, Controller signing, enrollment approval or measurement payload |
| Official Ookla client | Genuine measurement client | Never modified, spoofed or supplied synthetic results |
| Release channel | Publishes signed version/architecture-bound artifacts | Release key cannot sign membership or administrative jobs |

## 4. Mandatory controls

### 4.1 Identity, consent and admission
- Generate a unique Ed25519 identity locally per node; protect private key with restrictive permissions.
- Bind NodeID to public-key fingerprint and proof-of-possession.
- Bind endpoint, role, NetworkID and consent version into authenticated enrollment proof.
- Use single-use challenge nonce, expiry, replay protection and durable sequence high-water.
- Store explicit ToS consent durably, identity-bound and versioned; fail closed on absent, corrupt, stale or mismatched consent.
- Install + accept automatically joins; no human per-node approval. Cryptographic/policy checks are automatic security gates.
- Revocation is durable and monotonic; a revoked identity cannot silently rejoin.

### 4.2 Root-equivalent Controller management
The target management plane must provide:
- mutual authentication between Controller and each node;
- Controller-only authorization of privileged jobs;
- signed, integrity-protected job envelopes and authenticated encrypted transport;
- monotonically increasing job IDs, expiry, replay protection and idempotent retry;
- bounded job execution, resource use and output capture;
- durable audit at both Controller and node, including operator/actor, target, purpose, job ID, action, time, result and relevant output;
- secure key storage, rotation, revocation and compromise response;
- safe transactional updates, backups, rollback and crash recovery;
- an emergency disable and owner-controlled out-of-band recovery path;
- no shared root passwords or private keys;
- no public unauthenticated shell and no peer-originated privileged execution.

The Controller may perform any legitimate host-level administrative action required for the accepted project purpose. The executor must not be limited to a fixed typed action enum. A root-capable local management agent may execute a signed Controller job; the public data-plane listener must not become a shell interface.

### 4.3 P2P and Guest
- Verify Controller-signed membership/policy/revocation snapshots and node-signed node announcements independently at each receiver.
- Bind every record to NetworkID, NodeID, sequence/revision and expiry.
- Reject foreign-network, malformed, stale, replayed, revoked or conflicting records.
- Bound message size, rate, peer count, retries and storage.
- Treat Guest records as untrusted until their signatures and semantics are verified.
- Label cached last-known-good data stale; it is not proof of current liveness.
- Never forward Controller private keys, root credentials, bearer tokens, Cloudflare API tokens or measurement payload through Guest.
- A Worker may store and forward signed envelopes but may not create, edit or sign their authority.

### 4.4 Software supply chain
- Pin installer core and updater digests in reviewed release entrypoints.
- Verify signed release manifest, version, architecture and artifact digest before execution.
- Keep release signing key separate from Controller and node identity keys.
- Protect trusted manifest metadata from daemon writes.
- Use transactional binary replacement, functional health check and rollback.
- Do not run code from unpinned main branch as a production installer.
- Preserve checksums, SBOM and provenance evidence; do not claim SLSA/reproducibility gates passed without artifacts.

### 4.5 Measurement integrity
- Preserve official Ookla client compatibility; do not modify the client or fabricate results.
- Each node's counters must reflect bytes it actually served/received.
- Independent physical NIC counters must corroborate daemon counters.
- No single VPS may relay all remote payload in the final distributed data plane.
- Guest and Controller control traffic must never become a measurement payload path.

## 5. Data minimization and secrets

Only the minimum metadata needed for membership, discovery, health, capacity and measurement coordination may be shared. Exact physical address and operator-only inventory must not be gossiped publicly unless separately approved. Node private keys, Controller private key, release private key, root credentials, API tokens and operator bearer tokens must never be placed in public discovery records, Guest storage, Git, reports or logs.

VPS-1 stores the operator-provided Cloudflare API token locally for Guest provisioning. Use the narrowest practical Cloudflare permissions and restrictive file/process environment handling. The Worker receives only public trust metadata and configuration; it never receives the API token.

## 6. Current source security posture — verified boundary

The current source includes:
- durable NodeID identity and Ed25519 proof-of-possession;
- explicit versioned consent records and fail-closed consent checks;
- controller-signed membership snapshots and monotonic/replay checks;
- operator bearer authentication for Controller administrative HTTP routes;
- typed maintenance directives (drain, resume, restart, repair) with expiry, sequence checks and durable acknowledgement;
- signed discovery records and a Guest Worker that verifies Controller signatures, freshness and NetworkID;
- a pinned signed release/update chain.

The current source does NOT yet implement the approved root-equivalent Controller management plane. The current maintenance action set is typed and restricted. The current consent version is tos-2026-11-29 and its admin-authorized field represents optional typed maintenance consent only. The current Guest Worker does not implement the full node-signed shared metadata bridge. The current Controller endpoint's TLS/mTLS posture must be revalidated; message-level Ed25519 signatures and an operator bearer do not by themselves prove mutual TLS.

## 7. Release blockers

Do not release the expanded architecture as implemented until:
1. A new ToS version is active in source and installer and every existing member has freshly accepted it.
2. The root-capable management agent/protocol, audit, revocation and recovery are implemented and tested.
3. VPS-0 is automatically configured as Controller + native node.
4. VPS-1 is installed as a native member and provisions the shared Guest bridge.
5. Guest supports node-signed metadata exchange with independent verification and outage/recovery tests.
6. One official-client session physically demonstrates direct multi-node DL and UL with no single-node transit relay.
7. CI and security checks pass on the exact release SHA.
8. CODEOWNERS and GitHub rulesets/branch protection technically protect the locked architecture documents.

Security controls are mandatory, but they must not be used as a rationale to silently withdraw the operator-approved authority or data-plane objective.
