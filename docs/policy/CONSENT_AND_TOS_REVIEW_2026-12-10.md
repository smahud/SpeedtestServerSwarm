# Consent and ToS Technical Review — 2026-12-10

**Repository:** smahud/SpeedtestServerSwarm  
**Review scope:** Proposed ToS `tos-2026-12-09`, durable consent, installer acceptance UX and Controller enrollment proof.  
**Decision status:** Technical review complete. The operator approved and froze the exact ToS baseline on 2026-12-10. See [Approved ToS Baseline](APPROVED_TOS_BASELINE_2026-12-10.md). This review remains the source-level implementation checklist; it does not activate the ToS.  
**Active source version:** `tos-2026-11-29` — unchanged.

## 1. Executive verdict

The proposed ToS correctly communicates the two most important product conditions:
1. explicit install acceptance automatically enrolls a project installation into the configured NetworkID; decline must abort; and
2. the Master Controller has full host-wide root-equivalent administrative authority, not typed-maintenance-only authority.

It also correctly discloses fleet-wide compromise blast radius, node/Guest trust boundaries, measurement integrity, revocation and the requirement for fresh acceptance after material policy changes.

**The draft is not ready to activate.** The implementation currently cannot record, prove or enforce all of the consent claims described in the draft. A version-string change alone would create a false sense of consent.

## 2. Verified source facts

| Area | Exact source | Verified current behavior |
|---|---|---|
| ToS version | `internal/swarm/swarm.go:14-18` | Source still uses `tos-2026-11-29`. |
| Consent schema | `internal/consent/consent.go:27-34` | Record binds version, NodeID, accepted timestamp, DedicatedHost and legacy AdminAuthorized. It does not bind NetworkID, exact ToS document digest or accepted authority scope. |
| Consent acceptance | `internal/consent/consent.go:46-79` | Accept writes the above fields; no NetworkID or document hash is supplied. |
| Consent validation | `internal/consent/consent.go:100-120` | Check validates source version, optional NodeID and DedicatedHost. |
| Dedicated-host assertion | `cmd/speedtestserver/main.go:648-661` | The daemon always writes `DedicatedHost=true`; the owner is not actually asked to attest this value. |
| Installer writes before consent | `installer/install-core.sh:417-448` | Workspace/state directories and missing config templates are created before the consent gate. |
| Installer consent UX | `installer/install-core.sh:590-613` | Installer tells the operator to read ToS; it does not display the complete ToS or provide an interactive yes/no prompt. It asks for `--accept-terms`; the old optional `--admin-authorized` flag is still described. |
| Installer test coverage | `tests/installer/run.sh:145-195` | Tests prove no systemd unit is installed before acceptance and existing config is preserved, but they do not prove a clean decline leaves no persistent project artifacts. |
| Enrollment schema | `internal/control/api.go:56-85` | Enrollment contains ToS version, TermsAccepted, DedicatedHost and AdminAuthorized but no NetworkID or document digest; Binder omits DedicatedHost and AdminAuthorized. |
| Enrollment validation | `internal/control/api.go:574-625` | Controller checks TermsAccepted and ToS version, identity proof and endpoint; it does not independently enforce NetworkID, DedicatedHost, AdminAuthorized or the new authority scope. |
| Controller self role | `cmd/speedtestserver/main.go:150-162,244-262` | VPS-0 remains controller-only unless `NodeActive=1`; this is a separate GAP-02 and must be corrected in the membership/role phase. |

These facts were read from the current branch source. They are not inferred from older reports.

## 3. Frozen ToS content and required implementation guarantees

### 3.1 Explicit informed consent

The installer must display the complete exact ToS text (or an equivalent signed release-bound copy) before asking for acceptance. The consent screen must prominently disclose:
- automatic membership in the configured NetworkID;
- node participation in genuine DL/UL measurement traffic and resulting bandwidth/provider egress usage;
- operational metadata shared with Controller, peers and Guest;
- full root-equivalent host-wide authority of the VPS-0 Controller;
- the ability to install/update packages, change filesystems/network/firewall/services, reboot and perform other legitimate host administration;
- the possibility of downtime or host-level impact;
- fleet-wide compromise blast radius if VPS-0 or its management signing authority is compromised;
- how the owner leaves/revokes the node and retains out-of-band recovery.

Acceptance must be affirmative, unambiguous and version-specific. No prechecked box, implicit acceptance, acceptance by running as root, or silent migration.

### 3.2 Decline and upgrade behavior

- **Clean install:** decline or non-response aborts before persistent project files, resident services, privileged helpers, keys, timers or membership are created.
- **Existing install / upgrade:** stale old consent must not authorize the new release. If the owner declines re-acceptance, abort the upgrade without overwriting the working old release, current configuration or existing data. Do not enable the new privileged management plane.
- **Accepted but incomplete setup:** preserve only files created after an affirmative acceptance; make the state explicit and resumable. Do not label an incomplete setup as installed/enrolled.
- **Uninstall/revocation:** revoke Controller trust first, distribute a signed tombstone when reachable, disable privileged management locally, then remove project-owned services/files according to the owner's selected data-retention behavior. Never remove unrelated UAEG or host configuration.

### 3.3 Consent record and version binding

The new durable record should bind at minimum:
- schema version;
- exact ToS version;
- SHA-256 digest of the exact ToS document bytes distributed in the signed release;
- canonical NodeID/public-key fingerprint;
- configured NetworkID;
- accepted authority scope identifier (for example, `controller-root-equivalent-v1`);
- explicit host-eligibility declaration, if retained;
- UTC acceptance timestamp;
- acceptance method (interactive or explicit non-interactive flag).

Use atomic write, restrictive permissions, fail-closed parsing and durable fsync/rename semantics. A version without a content digest is not enough to prove which exact terms were shown. The source/installer must reject any mismatch between the displayed ToS, release manifest digest and stored consent.

### 3.4 Enrollment proof binding

The node-signed enrollment challenge must bind every security-relevant claim:
- NodeID and public-key fingerprint;
- NetworkID;
- ToS version and ToS document digest;
- authority scope;
- explicit acceptance flag/receipt;
- host-eligibility declaration, if retained;
- role and advertised endpoint;
- relevant metadata;
- one-time challenge nonce.

The Controller must independently validate the expected NetworkID, ToS version/digest, accepted authority scope, host policy, role policy, endpoint policy, challenge freshness and revocation state before writing membership. No field that changes authorization may be omitted from the signature binder. Remove the legacy optional typed-admin consent semantic; it is not the new authority model.

## 4. Host-eligibility policy — approved

The old active ToS (`TERMS_OF_SERVICE.md §1`) and source consent checker (`internal/consent/consent.go:32,117-119`) require a dedicated host with no mixed workloads. The revised draft now explicitly preserves this condition and requires a real owner declaration. The source still records `DedicatedHost=true` automatically, so it is not a genuine attestation.

**Decision:** The operator approved retaining the dedicated-host / no-unrelated-workloads requirement on 2026-12-10. The ToS is frozen with this condition. The installer must obtain an explicit owner declaration; never infer it from the source's old hard-coded boolean.

## 5. Technical implementation sequence after sign-off

1. Freeze and hash the approved ToS bytes; add the digest to the signed release manifest.
2. Add the consent schema and strict validator; keep old records stale and never auto-upgrade them.
3. Update CLI consent recording so it accepts the exact version, digest, NetworkID, authority scope and host declaration; remove `--admin-authorized`.
4. Update installer to show the complete ToS before persistent changes; require explicit affirmative acceptance; cleanly abort decline; preserve existing installations on declined upgrade.
5. Update Enrollment schema and canonical binder; include NetworkID, ToS digest, authority scope and all consent claims.
6. Update Controller validation and durable membership registry; reject mismatched, missing, stale, foreign-network and replayed claims.
7. Update VPS-0 role defaults and one-identity dual-role behavior in the separate GAP-02 phase.
8. Add clean install, decline, non-interactive acceptance, existing install, old-consent migration, changed-document digest, corrupt/missing/mismatched record, network partition, reaccept, rollback and idempotency tests.
9. Run full CI on exact SHA. Do not deploy VPS-1 or VPS-2 until separately authorized.

## 6. Operator approval checklist

- [x] Confirm dedicated-host / no-mixed-workload condition remains.
- [x] Approve the exact ToS wording and the full root-equivalent authority disclosure.
- [x] Approve the disclosed measurement bandwidth / provider-egress participation.
- [x] Approve the metadata sharing and retention description, with concrete retention periods required before activation.
- [x] Approve the leave/revocation/uninstall behavior and out-of-band recovery description.
- [x] Freeze ToS version `tos-2026-12-09` and its SHA-256 digest.
- [ ] Complete P0 source/installer implementation and tests before activation.

## 7. Current decision

**APPROVED AND FROZEN FOR P0 — NOT ACTIVE IN SOURCE OR ON ANY HOST.**

The operator explicitly approved the revised text, including dedicated-host/no-mixed-workload, on 2026-12-10. The exact bytes and SHA-256 are recorded in `TERMS_OF_SERVICE_APPROVAL_2026-12-10.md` and `TERMS_OF_SERVICE_LOCK_2026-12-10.sha256`. Do not edit the frozen ToS. P0 implementation must verify the lock and bind the exact digest into consent and release metadata. Existing `tos-2026-11-29` consent remains insufficient. Jurisdiction-specific legal review is still required before public legal publication.
