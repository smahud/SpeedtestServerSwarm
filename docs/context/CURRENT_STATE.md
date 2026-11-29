# Current state — post-Phase-A, production beta target

Updated 2026-11-29 WIB (V4 session, Phase A). This checkpoint is the
live handoff for the next agent session.

## Latest operator decision (supersedes earlier delivery sequencing)
VPS-2 must receive feature-complete production beta, not an incomplete implementation. Manual acceptance on the same beta plus remaining real-world gates determines production-final promotion. Read [PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md) (commit 60a2babd24aa851e96da69df1f72f1acf3b22d43). No beta is published yet. Source main fccda4daef190263668cbeb9b988c9a517ef0911 includes merged PR #2; [main CI](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/46248439327) passed. Later commits are docs only. V4 prompt archive 4046fb7e. Residual source inspection: synchronous ticker handlers may still starve heartbeat; hardcoded healthy and TCP-only reachability remain. Reproduce these before marking F15/F18 fully closed. Continue F19/F20/F21/F22 then F17/F23 and all gates, no over-engineering. VPS-2 is not deployed; operator-only after beta gate. No runtime changes performed in this audit.

## Baseline and refs

- Audit baseline: `main@a96ee3c211e47108b1c9fed9d7fc1e1c1eb1e4ab` (v1.3.0,
  CI run 46200021679 green). Pre-V4 docs-only commits verified:
  `32e74cf` → `757ee07` → `0c525af` → `7a6fd31` (each adds exactly one
  docs/context/*.md; no source change).
- **This session's work**: branch `phase-a/v4-p0-runtime`, PR #2
  (F15/F16/F18 + F25 P0 fixes; 4+ commits; CI green on final SHA
  `6b59be8` — run 46246107611). PR #2 subsequently merged to main at fccda4d; main CI green.
- `integration/v3-consolidation@4f3144e` and `phase-a/p0-trust-auth@78dbbbf`
  are ancestors of the baseline (merged via PR #1) — verified, no unmerged
  work.

## Completed this session (with proof)

1. **F15 FIXED (lab)**: agent Run rewritten with independent control
   schedules; gossip in EVERY state from durable peer cache. Regression
   test FAILS on baseline, PASSES on fix
   (`TestGossipContinuesDuringControllerOutage` + cold-restart case).
2. **F16 FIXED (lab)**: dynamic verified controller locator — MasterAPI
   adopted only from strictly-fresher verified snapshots (any source);
   durable `master_locator.json` restored on cold restart; enroll
   candidates [LKG, seed]. Tests: `TestControllerMigrationViaPeerGossip`
   (migration + cold restart w/ stale seed) + `TestForgedLocatorNeverAdopted`
   (negative).
3. **F18 FIXED (lab)**: controller durable per-member seq high-water
   (`members.json hb_high`) — replay/out-of-order rejected across
   restarts; transactional rollback on persist failure; role-aware probe.
   Agent durable seq (`agent_seq.json`). Tests:
   `TestHeartbeatReplayRejected` / `TestHeartbeatHighWaterSurvivesControllerRestart`
   / `TestHeartbeatPersistFailRollsBack` / `TestHeartbeatSeqDurableAcrossRestart`.
4. **F25 FIXED**: VERSION 1.2.0 → 1.3.0 (stale vs release).
5. **Negative reproduction**: 6/7 new tests FAIL on unfixed `7a6fd31` —
   findings confirmed real before fixing.
6. **Full suite green on fixed tree** (go1.23.4/amd64): build, vet, unit
   (6 pkgs incl. 7 new tests), e2e, race (internal+e2e), installer L1–L8,
   cross-build amd64/arm64, guest tsc. CI green on PR #2 (46246107611).
7. **Requirement traceability matrix created**:
   `report/REQUIREMENT_TRACEABILITY.md` (T01–T18 + F01–F25, evidence
   states, next steps). Evidence report: `report/2026-11-29-v4-phase-a.md`.

## Current verdict

**NO-GO for enterprise production.** F15/F16/F18/F25 closed at lab level
(this branch); remaining release blockers: **F19 (role-aware updater),
F20 (signed release chain), F21 (installer privilege hardening), F22
(typed maintenance API)** — Phase B scope. Then F17 (Worker persistence,
Phase C), F23 (100/1000-node lab, Phase C). All REAL-world evidence
(VPS-0 validation, VPS-2 install, soak, official-client acceptance) is
operator-gated. No hybrid migration yet.

## Operator/environment blockers (unchanged unless noted)

- VPS-2 NOT deployed. Operator installs only after a safe signed release
  candidate handoff; inbound 8080 only. VPS-0 rollout status requires
  authorized verification. VPS-1/UAEG protected and untouched.
- Cloudflare Free deployment, real systemd reboot/crash, official
  unmodified CLI, multi-VPS validation, 7-day soak — NOT independently
  verified; never fabricated.
- Credentials supplied separately by operator; never committed/logged.
- This session's sandbox had transient tool failures (Bash/Read) mid-run;
  recovered; no work was lost. Hosts-override official-CLI test against
  VPS-1 (operator-supplied server list → 45.126.249.250) was NOT run
  (sandbox network constraints) — remains an exact next step when a
  network-capable lab is available.

## Exact next actions (next agent session)

1. Verify main HEAD contains PR #2 merge (or merge it if still open and
   CI green on `6b59be8` or later).
2. Phase B (V4 target §6 gate B): rewrite `auto-update.sh` → role-aware
   updater (F19: layout /opt/speedtestserver[-node]/bin, unit names,
   signed version/arch metadata, monotonic anti-rollback, single-flight
   lock, transactional swap + crash recovery, role-specific probe,
   LKG restoration, real timer). Build signed release chain (F20:
   offline root + scoped release signer, SBOM/SHA256 manifest, pinned CI
   actions, reproducible build). Harden installer (F21: root-owned
   executable/config, separate writable state, precise systemd
   hardening, transactional install/update, failure rollback tests).
   Implement typed maintenance API substrate (F22: drain/restart/repair
   endpoints, audit, revocation).
3. Phase C (gate C): F17 Worker persistence (KV with verified
   current-official-limits check), F23 100-instance runtime lab +
   1000-identity stress with resource metrics.
4. Keep REQUIREMENT_TRACEABILITY.md updated after each milestone; update
   this checkpoint; push tested commits; README/CONTRACT synchronized.

## Required checkpoint schema fields

- Timestamp: 2026-11-29 (V4 Phase A session, post-CI-green).
- Main/working SHA: main source baseline = `fccda4d` (PR #2 merged); historical working =
  `phase-a/v4-p0-runtime@6b59be8` (PR #2, CI green).
- Requirements changed: none (no operator authority changes).
- Completed work: F15/F16/F18/F25 fixed + 7 regression tests + traceability
  matrix + evidence report (this branch).
- Open F/T IDs: F17(P1), F19(P0), F20(P0), F21(P0), F22(P0), F23(P1),
  F24(P1 partial); T05(partial), T07(partial), T08(NOT_RUN),
  T09(partial), T11(partial), T13(BLOCKED), T14(partial),
  T18(partial).
- Tests/environment: full suite green (commands + results in
  report/2026-11-29-v4-phase-a.md); CI run 46246107611 on PR #2.
- Limitations: LAB only; loopback-alias sockets; no real-host evidence.
- Operator-only tasks: VPS-2 install (after signed RC), VPS-0 authorized
  validation, official-CLI hosts-override runbook, CF deployment decision,
  soak gate.
- Deployment/rollback: none this session (code + docs only; no VPS
  touched).
- README/CONTRACT changes: CONTRACT §3/§4 + README trust/join synchronized
  with replay-protected heartbeats, dynamic locator, gossip-during-outage.
- Evidence location: report/REQUIREMENT_TRACEABILITY.md,
  report/2026-11-29-v4-phase-a.md, PR #2, CI run 46246107611.
- GO/NO-GO: Lab GO; production NO-GO (F19–F22 open).
