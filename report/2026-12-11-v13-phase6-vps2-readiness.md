# V13 Phase 6 — VPS2 Deployment Readiness (2026-12-11)

**Scope:** freeze the deployment procedure for VPS2 as the next swarm member
(V13 §3) and record exactly what remains before the operator may execute it.
No VPS2 installation was attempted — V13 §10: "Do not install it until
explicitly authorized."

## Readiness state

| Item | State (2026-12-11) |
|---|---|
| One-invocation P0 installer | IMPLEMENTED + PASS_LAB (installer/install-core.sh; L/K/U/semver/B series ALL PASS, re-run locally 2026-12-11; CI green on 08890a4 run 48817641750) |
| Installer UX (V13 §6) | one command → ToS display → accept/decline → auto install + auto enrollment; decline leaves nothing (L1); dedicated-host preflight (L3); verified release + controller trust (B-series); rollback (L8b) |
| Release channel | **NOT READY (operator-gated):** `v1.5.0-beta.1` is pinned in VERSION, daemonVersion, both launchers and the installer default, but the tag/signed release does not exist yet. The release signer exists only on VPS-0 (release_signer.json, commit 884dad4 anchor). Until the release is cut and published, the launcher is non-functional (its URLs 404). |
| Controller readiness | VPS-0 controller live (v1.4.0-beta.3-era) with signed discovery; the P0 rollout (consent migration to tos-2026-12-10, executor install, HTTPS locator) must complete on VPS-0/VPS-1 before or together with the VPS2 deployment window, per the operator's rollout authorization |
| CI on release candidate | GREEN on 08890a4 (run 48817641750, all three jobs). If the operator cuts the release from this SHA (or a later green SHA), the exact-SHA CI requirement is satisfiable; re-verify on the exact release commit after `tools/build-release.sh` runs. |
| VPS2 identity separation | The installer generates a fresh durable identity for a new host; the canonical inventory must record VPS2 as its own host (V13 §3: never conflate VPS2 with VPS-0). Verified during the audit that VPS-0 (125.164.211.195) and VPS-1 (45.126.249.250) are already distinct records. |

## Exact deployment command (frozen; execute only after the release exists)

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.5.0-beta.1/install-node.sh | bash
```

Operator experience (P0 flow, CONTRACT §7 / runbook §2):

1. The launcher verifies the pinned CORE_SHA256 of install-core.sh at the
   tag, then displays the complete `tos-2026-12-10` ToS and the
   dedicated-host/no-mixed-workload declaration BEFORE any mutation.
2. Accept in the same invocation → install proceeds; decline/cancel →
   nothing is left behind.
3. Dedicated-host preflight rejects unrelated workloads; required ports
   checked; minimum config generated; release verified via the embedded
   anchor + signed manifest; controller trust bootstrapped from the
   operator-provided anchor or the VERIFIED signed discovery.
4. Daemon + Swarm Agent + root-owned privileged executor installed as
   systemd services; automatic enrollment into net-cab5e1b2; success is
   reported ONLY after signed membership + native health + secure
   admin-channel verification; any failure rolls back completely.

Host prerequisites: dedicated host; inbound TCP+UDP 8080; outbound DNS/HTTPS;
no unrelated workloads; NTP sane (task envelopes are expiry/skew-bounded).

## Blockers (operator actions, in order)

1. **Cut and sign `v1.5.0-beta.1` on VPS-0** using the release kit
   (`tools/build-release.sh` + the operator-held signer; private key never
   leaves VPS-0), from a green main SHA (08890a4 qualifies; re-verify CI on
   the exact release commit), publish the release + assets, then re-verify
   the live URLs (the beta.2 incident class) — the release URLs become the
   command above.
2. **Authorize the P0 rollout on VPS-0/VPS-1** (consent migration,
   executor, HTTPS locator, VPS-1 enrollment) per Phase-5 findings — this is
   separate from ToS acceptance, per §10.
3. **Authorize the VPS2 deployment window** and provide the VPS2 host; the
   operator alone runs the command above and performs manual acceptance
   (network auto-learning, identity stability, official-client results,
   controller inventory, P2P recovery, maintenance channel, 7-day soak per
   CONTRACT §0.4).
4. Decide V9-A8 (real anycast/L4-VIP pilot, ≥3 nodes) — the remaining open
   acceptance gate for the V9 physical test (Phase 7).

## Post-deployment acceptance (reminders, per CONTRACT §0.4)

- VPS2 appears as a new member with its own NodeID in the controller
  registry; the swarm learns/shares automatically (no manual injection).
- Official-client acceptance runs use the project's own registered server
  ID 75239 (real DNS; non-publishing) — never third-party hosts overrides.
- The 7-day soak precedes PRODUCTION_FINAL promotion; defects → fix/retest,
  never re-labeled.
