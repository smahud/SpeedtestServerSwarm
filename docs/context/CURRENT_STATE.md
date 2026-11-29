# Current state — checkpoint after V3 / before V4
Updated 2026-11-29 WIB. This checkpoint is historical evidence of the state at audit, not a guarantee of live state. Agent must update it as work progresses.

## Baseline and refs
- Source audit: main a96ee3c211e47108b1c9fed9d7fc1e1c1eb1e4ab, release v1.3.0. CI main run 46200021679 green. V3 PR #1 merged; integration/v3-consolidation 4f3144e1963c71fb81178b43ec35e336a2f32855; phase-a/p0-trust-auth 78dbbbf20e9320d171cf4b007df9396e319f4b1d. Subsequent docs-only commits preserve context. Re-fetch current HEAD; these SHAs describe audited code.
- V3 historical prompt archived in commit 32e74cf6ed379bcebba92f39c74af9efe35b83c9. V4 audit target committed at 757ee072289d396c8f7d8a4b38d13b65b7668214.
- No source code/VPS changed during independent context/audit work.

## Completed (lab level, subject to regression)
Branch consolidation, persistent Ed25519 identity and consent, controller-only/dual modes with NodeActive opt-in, signed snapshots, heartbeat and inventory, P2P transport, discovery-only Worker prototype, two config-first URL installers, auto-enable/restart unit definition, README and CONTRACT. V3 report records 106 passing tests, 100-identity simulated chain, three-process lab, installer shim tests. Actual release assets are checksum-only. See report/FINAL_SWARM_READINESS.md for exact claims and limitations.

## Current verdict
NO-GO for enterprise production. V1.3.0 is not recommended for production VPS-2 installation. All F01–F24 and T01–T18 must be reconciled against current code and evidence; F15–F24 details in ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md. Priority P0: independent gossip and dynamic locator recovery; anti-replay health; signed distribution; correct role-aware updater and installer privilege/rollback; authorized maintenance and trust. Then durable Worker/no-CF recovery, scalability and qualification. No hybrid migration yet.

## Operator/environment blockers
- VPS-2 NOT deployed. Operator will install only after safe release candidate handoff; inbound 8080 only. VPS-0 rollout and credentials must be verified with authorized access, not assumed. VPS-1 existing services and UAEG protected.
- Cloudflare Free actual deployment, real systemd reboot/crash, official unmodified CLI and actual Host Tester, multi-VPS validation and seven-day soak not independently verified. External approval/time/access are not PASS.
- Credentials supplied separately by operator; never committed or included in handoff.

## Exact next action
Read START_HERE.md and linked docs. Fetch and verify refs, create requirement traceability matrix, reproduce F15–F24 on current code with negative tests, address P0s first. Deliver tested release candidate and genuine installer URL, with clear operator next steps. Continue phase-by-phase as defined in target doc. Update this checkpoint and reports after each milestone. Preserve all previous requirements, no over-engineering.

## Required checkpoint schema for subsequent sessions
Updated timestamp; actual main and working ref SHA; requirements/decisions changed with operator authority; completed work with proof and commit; open F/T IDs and severity; tests and environment with result; known limitations and external dependencies; exact next actions; operator-only tasks; deployment/rollback status; latest README/CONTRACT changes; evidence location; GO/NO-GO. Never store secrets.
