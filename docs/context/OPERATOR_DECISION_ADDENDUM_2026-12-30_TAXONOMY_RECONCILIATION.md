# Operator Decision Addendum 2026-12-30 — CANONICAL NODE TAXONOMY, ADMINISTRATIVE ROLES & VPS INVENTORY RECONCILIATION (Part 3, §3.7–3.14)

**Type:** BINDING operator decision addendum (records the operator's "PART 3 — CANONICAL
NODE TAXONOMY, ADMINISTRATIVE ROLES & VPS INVENTORY" input, 2026-12-30, plus the live
operational directives that accompanied it). **Priority:** binding for every
Reviewer/Executor. **Hierarchy:** continues and EXTENDS the node-model decision recorded in
[OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md](OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md)
(V55c); consistent with the V55 final-architecture-lock addendum. It changes NO acceptance
gate, NO evaluator floor, NO locked document.

---

## 0. Accompanying live operational directives (operator's words, 2026-12-30)

> "abaikan dulu deployment ke vps1. yg penting anda aware jika sewaktu-waktu vps1 kembali
> aktif. vps2 juga termasuk F-Node yg bisa menjadi target pengganti sementara waktu."

Dispositions:
1. **VPS-1 deployment work is SUSPENDED for now** (the host is DOWN since ~22:12 WIB
   2026-12-29 — V56 incident; Q-V56-1 provider-console recovery is operator-only).
   Nothing in this repo depends on VPS-1 being reachable.
2. **Every future session's FIRST fleet act: re-probe VPS-1** (one-line /hello probe) and
   record its state — the operator wants awareness the moment it returns.
3. **VPS-2 (Server ID 16143, verified platform-sourced) is the TEMPORARY REPLACEMENT
   official target** for any authorized target-side work while VPS-1 is out. This is an
   operational directive, not a change to the frozen acceptance matrix (whose initial
   target remains VPS-1; VPS-2-as-target is the already-recorded F2 generalized scenario —
   now activated temporarily for operational purposes).

## 1. The operator's Part 3 §3.7–3.14 (verbatim)

*[The operator's text — sections 3.7 Authoritative taxonomy (wajib mengikuti repository),
3.8 Pisahkan klasifikasi node dari administrative role, 3.9 Reconciled VPS classification
(authoritative current inventory, incl. the VPS-2 mandatory correction), 3.10 Node
capability and serving eligibility matrix, 3.11 Operational state, 3.12 Frozen network and
payload invariants, 3.13 Required reconciliation audit, 3.14 Acceptance criteria for
taxonomy reconciliation — recorded verbatim in the session transcript and executed in
[report/2026-12-30-v57-taxonomy-reconciliation-audit.md](../../report/2026-12-30-v57-taxonomy-reconciliation-audit.md);
the full text is preserved there §-by-§ together with the audit results.]*

## 2. Agent reconciliation notes (labeled as such)

1. **VPS-2 Server ID — VERIFIED, not pending.** The operator's §3.9 matrix marks VPS-2's
   Server ID "Belum diverifikasi dalam dokumen ini" and orders the agent to find and
   verify it. It IS verified, platform-sourced and re-verified fresh 2026-12-30:
   **Server ID 16143, sponsor "AN . NET"** (config-API `serverhost=kudus.an-group.my.id`;
   evidence: [report/evidence/v55c-node-model-addition/02-platform-registration-2026-12-29.json](../v55c-node-model-addition/02-platform-registration-2026-12-29.json)
   + the fresh probe recorded in the V57 audit report §1). The repo therefore records
   VPS-2 = **F-Node, Server ID 16143 (VERIFIED)** — the "pending verification" fallback
   is not needed.
2. **VPS-1 Server ID 75239 stands** (operator-confirmed + platform-verified repeatedly
   through 2026-12-29; the CURRENT platform-listing absence during the outage is recorded
   as an observed state, not a demotion — per §3.10's own rule).
3. **VPS-0 = H-Node + Controller + Native Swarm Node** (the operator's correct
   representation). No active document misclassifies VPS-0 as F-Node; the audit adds the
   explicit H-Node label where current-state inventory lists appear.
4. **The locked Architecture Constitution conflict is recorded, not edited** (V55 Part 2.3
   rule): Constitution §2.2's table row "VPS-2 | Native Swarm Node (STC Functional
   classification)" reflects the 2026-12-01 snapshot and is SUPERSEDED by this addendum's
   §3.9 inventory (VPS-2 = F-Node). The Constitution's substantive rule immediately below
   that table ("The F-Node, STC-Node, H-Node and E-Node labels describe operational
   classification... They do not determine Swarm membership and do not create different
   security authorities") remains fully consistent and in force. Effective disposition:
   for every current purpose the §3.9 inventory matrix governs; the locked file stays
   byte-unchanged pending an explicit operator re-lock.
5. **Taxonomy in source/installer/tests:** the product code, installer, templates and
   tests use the runtime role model (controller+node / node) + health states and contain
   ZERO F/STC/H/E classification logic — consistent with §3.11 ("reuse the existing
   source-level state model... do not introduce unnecessary new enums") and with the
   anti-overengineering rule. Nothing to change there; recorded as verified.

## 3. What this addendum binds going forward

- The canonical taxonomy source is the parent repository's
  `docs/SWARM_NODE_MODEL.md` (read-only reference) TOGETHER WITH the operator's later
  decisions (V55-06 and this §3.9 correction): **VPS-2 is an F-Node** (the parent doc's
  Dec-1-2026 "STC Functional" row is historical).
- Administrative roles (Controller / Agent / Guest) are a SEPARATE dimension from node
  classification; runtime roles (controller+node / node) remain the product's
  administrative implementation; no Controller-Node/Master-Node/Worker-Node taxonomy.
- The 3.13 audit and the 3.14 checklist are now standing acceptance criteria for the
  repository's documentation state — see the audit report (which satisfies every
  checkbox) — and the audit must be RE-RUN whenever node-model docs change.
- Frozen invariants (§3.12's fourteen items, incl. no-relay/no-fallback, tunnels for
  control plane only, official client unmodified, single NetworkID/Master Controller,
  VPS-0/1/2 in the deployment baseline, TCP/UDP 8080) — all unchanged and already binding.

## 4. Queue effect

- NEW: every future session's first fleet act = one-line VPS-1 re-probe (record state).
- NEW: VPS-2 is the temporary replacement official target for authorized target-side
  work while VPS-1 is out (F2-class; the frozen matrix itself is unchanged).
- Carried: Q-V56-1/Q-V56-2 (VPS-1 host restoration + Ookla portal check for 75239),
  Q-V55-3 (5060), Q-V54-2 (public-IP worker), conditional routes, VPSxxx LOCKED.
