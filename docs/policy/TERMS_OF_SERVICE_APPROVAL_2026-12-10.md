# Operator Approval and ToS Freeze — P0 Baseline

**Decision date:** 2026-12-10  
**Repository:** smahud/SpeedtestServerSwarm  
**ToS version:** `tos-2026-12-09`  
**Status:** APPROVED AND FROZEN FOR P0 IMPLEMENTATION — NOT YET ACTIVE ON ANY HOST

## 1. Recorded operator decision

The project operator explicitly approved the complete revised text in [TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md](TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md), including the dedicated-host/no-mixed-workload condition, and authorized it to be frozen as the baseline for P0 implementation.

This record captures that decision. It does not represent acceptance by any VPS owner, host operator or third party; it does not activate the terms in the running software; and it does not authorize production infrastructure changes or deployment.

## 2. Frozen document identity

- **Canonical file:** `docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md`
- **Version identifier:** `tos-2026-12-09`
- **SHA-256 (UTF-8 exact file bytes):** `9ed6b7dbf844e20685cc4f26c0cb0bc567f46b7fd1287a820a99448f0f0d5020`
- **Digest manifest:** [TERMS_OF_SERVICE_LOCK_2026-12-10.sha256](TERMS_OF_SERVICE_LOCK_2026-12-10.sha256)

The CI documentation contract must verify this digest on every pull request and push. A content change without an explicitly approved new version and digest must fail closed. The frozen ToS must not be edited in place.

## 3. Approved policy points

1. Every project installation becomes a member of the configured Swarm NetworkID only after explicit acceptance and successful installation.
2. Decline or absence of affirmative acceptance means no installation. A clean decline must leave no project artifacts. A declined upgrade must preserve the previous working installation.
3. Every accepted host is dedicated to SpeedtestServerSwarm; unrelated mixed workloads are not permitted.
4. The owner expressly authorizes the Master Controller on VPS-0 to exercise full root-equivalent host-wide administrative authority for legitimate operation, security, maintenance, repair and recovery of the accepted member.
5. The owner acknowledges fleet-wide compromise blast radius and the possibility of host changes, downtime, data loss and provider bandwidth/egress charges.
6. Nodes may contribute genuine DL/UL measurement traffic directly to official clients as assigned. Cloudflare Guest carries signed discovery/operational metadata only, never measurement payload, node private keys, root credentials or Cloudflare API tokens.
7. Metadata handling, Guest processing, expiry, inventory protection, audit and revocation are governed by the frozen ToS.
8. Existing `tos-2026-11-29` consent is insufficient. Every existing installation must explicitly re-accept the frozen version before the new authority and automatic-membership release is enabled.

## 4. Freeze and change control

- This document and its SHA-256 lock are the authoritative P0 ToS baseline.
- No agent, developer or automated workflow may edit the frozen ToS or silently replace its digest.
- A requested policy/content change requires explicit, dated operator authorization. The revised document must receive a new version identifier, digest, approval record and migration plan.
- The architecture Constitution and Operator Architecture Amendment remain separately read-only and cannot be modified by this ToS approval.
- Any code, installer, consent schema, enrollment binder, release manifest or tests must implement this exact frozen text; code must not silently narrow or expand its scope.

## 5. P0 implementation boundary

P0 may implement:
- a versioned consent record bound to NodeID, NetworkID, ToS version, exact document SHA-256, authority scope and an explicit dedicated-host declaration;
- a fail-closed installer flow that displays the full frozen document before persistent project mutation and requires explicit acceptance;
- clean-decline behavior and safe declined-upgrade preservation;
- signed enrollment proof and Controller validation of every authorization-relevant consent claim;
- removal of the obsolete optional typed-admin consent semantic;
- automatic role/membership behavior already mandated by the approved architecture;
- comprehensive tests, release metadata and CI digest enforcement.

P0 does **not** authorize deployment to VPS-0, VPS-1 or VPS-2; Cloudflare, DNS, UAEG or provider-account changes; production root-management activation; or Production Beta rollout. Those require their own operational gates and explicit authorization.

## 6. Activation conditions

The ToS becomes active in a release only after:
1. the frozen digest is verified and embedded in the signed release metadata;
2. source consent and enrollment protocol enforce every bound claim;
3. installer displays this exact document before persistent mutation;
4. clean install, decline, upgrade preservation, migration, replay, tamper, rollback and idempotency tests pass;
5. all mandatory CI jobs pass on the exact release SHA;
6. each existing installation performs fresh explicit acceptance; and
7. the operator separately authorizes the relevant deployment.

Jurisdiction-specific legal review remains required before public legal publication.
