> **HISTORICAL BASELINE — 2026-12-09:** Preserve this document as historical context/evidence. It is not the current architecture authority. Read docs/context/START_HERE.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflict with automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership and Guest provisioning, shared Guest metadata exchange, or direct multi-physical-node DL/UL distribution through the VPS-1 registered endpoint is superseded. Historical PASS claims remain limited to the exact scope/environment/SHA originally tested and do not prove the newly approved requirements.

---

# Operator milestone — cross-repo context (verified 1 December 2026)

Status note for any agent session in this repo. It records an
operator-side infrastructure milestone that happened in the companion
repo (smahud/SpeedtestServer) after the 30 Nov V5 audit handoff. It
changes no scope, gate, or requirement in THIS repo.

## Milestone

- **VPS1 is now a REGISTERED Ookla server**: host
  `speedtest.lumajangnetworks.my.id:8080` (45.126.249.250),
  **Server ID 75239**, sponsor LUMAJANG NETWORKS, Lumajang, Indonesia.
  VERIFIED-AUTO 1 Dec 2026 via the official CLI (successful discovery
  — the gap observed 23–24 Nov as `NoServersException` is closed —,
  full session exit 0, persisted native result
  <https://www.speedtest.net/result/c/639909e1-a12d-42d5-83a2-afdabfe03cff>).
- **VPS-2 is NOT deployed** and remains operator-gated (unchanged);
  the operator classifies its current state as **STC Functional**
  (one step below Functional / F-Node in the node-caste model).
- **Planned swarm pilot:** VPS0 (yapsi-darussalam) acts as the minimal
  swarm node first, plus VPS-2 after its beta deployment, testing target
  **Server ID 75239**. Success promotes VPS-2 toward Functional and
  official submission (operator submits via account.ookla.com; agents
  never automate the Ookla portal or host tester — CAPTCHA-protected,
  operator-only).

## Where the authoritative docs live

- Infrastructure status, node castes (F-Node / STC-Node / H-Node /
  E-Node), Controller/Agent/Guest roles, promotion ladder, and the
  F-Node host-requirement checklist: `smahud/SpeedtestServer` →
  `docs/SWARM_NODE_MODEL.md`.
- Agent entry point (read order, binding invariants, credential policy,
  project timeline): `smahud/SpeedtestServer` → `docs/START_HERE.md`.

## Consequences for this repo

- The V5 verdict is unchanged: NO-GO for feature-complete production
  beta and VPS-2 until F26–F29 (plus F17/F20/F22/F23) are closed and
  the kit is rebuilt from the final tested commit. Publication alone
  is NOT completion.
- The eventual real-world gates (VPS-0 authorized validation, VPS-2
  manual install/acceptance, official-client acceptance) now have a
  concrete registered target server (ID 75239) available for
  swarm-side measurement once this product is deployed on the nodes.

## Document history

- 2 Dec 2026 — created (recording the 1 Dec operator milestone and its
  verification evidence from the SpeedtestServer repo).
