> **HISTORICAL BASELINE — 2026-12-09:** Preserve this document as historical context/evidence. It is not the current architecture authority. Read docs/context/START_HERE.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflict with automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership and Guest provisioning, shared Guest metadata exchange, or direct multi-physical-node DL/UL distribution through the VPS-1 registered endpoint is superseded. Historical PASS claims remain limited to the exact scope/environment/SHA originally tested and do not prove the newly approved requirements.

---

# V4 Phase B — session handoff (2026-11-29, WIB)

STATUS AT WRITE TIME: **Phase B implementation COMPLETE and fully tested in
the agent sandbox; code changes NOT yet pushed to this branch** (the sandbox
shell tool failed repeatedly mid-session; the working tree lives at
`/home/z/my-project/repos/SpeedtestServerSwarm` in that agent environment).
This document records exactly what exists, the evidence, and the remaining
steps. It contains no credentials. It supersedes nothing on main; CURRENT_STATE
on main still governs until the code lands.

## Verified baseline at session start
- `main@0b84f8aa2a394613787616c21aa1fff6073a6e59` (docs-only ahead of
  Phase A merge `fccda4d`), verified against the live GitHub refs.
- All branches merged (PR #1, PR #2); no open PRs; `phase-b/v4-beta-runtime`
  created at main HEAD.

## Completed in this session (sandbox lab; all evidence from this session)

1. **F15 residual closure** — `internal/swarm/agent.go` Run() rewritten to
   FOUR independent per-activity goroutines (enroll/heartbeat/sync/gossip
   loops, each owning its own timer). Previously one multi-call enroll/gossip
   round blocked every heartbeat/sync tick for the full network duration.
   Negative reproduction: `TestHeartbeatNotStarvedBySlowController` on
   baseline `0b84f8a` FAILS (only 0–1 syncs in 3s with a 2s heartbeat
   handler); on the fix it passes (≥6). Evidence: sandbox log `work/` + test
   file `internal/swarm/p0_v4b_test.go`.
2. **F18 residual closure** — heartbeat self-report is now honest
   (`selfHealth()`: draining|degraded|healthy; hardcoded "healthy" removed);
   controller probe is now FUNCTIONAL (`GET {endpoint}/swarm/v1/health`
   must answer `ok`; TCP-dial-only removed). Tests:
   `TestProbeFunctionalHealth` (ok=true, 500=false, closed-port=false).
3. **F22 substrate implemented** — typed, controller-signed maintenance
   directives: controller `POST /swarm/v1/admin/ops` (operator bearer;
   drain|resume|diagnostic; bounded ring audit + durable
   `ops_audit.jsonl`; `ops.json` pending-queue), delivery inside the
   heartbeat response (`op` field), node-side verification (pinned anchor +
   node-target match + closed action set + monotonic OpID replay guard +
   admin-authorized durable consent), drain reflected honestly in
   self-reported health and durable in `agent_state.json`. Files:
   `internal/swarm/maintenance.go` (new), `internal/control/api.go`
   (admin ops + probe + delivery), `internal/swarm/agent.go`
   (applyDirectiveOp + selfHealth + Draining), `cmd/speedtestserver/main.go`
   (AdminAuthorized + OnDirective wiring + status fields).
   Tests: `TestMaintenanceDirectiveLifecycle` (drain→health draining→
   durable→resume→healthy→audit), `TestDirectiveRefusedWithoutAdminConsent`,
   `TestDirectiveVerificationNegative` (foreign signature),
   `TestDirectivePolicyNegative` (wrong node, unknown action, replayed
   OpID with flipped action), `TestAdminOpsRouteFailClosed`,
   `TestAdminOpsTypedActionsOnly` (command-like action 400; delivery
   exactly once; audit trail).
4. **F19 role-aware updater** — `auto-update.sh` rewritten: both install
   layouts, openssl-ed25519-verified signed manifest {version,arch,sha256,
   url,signature} against per-role `trust/release.pub`, arch binding,
   monotonic anti-rollback (older signed version refused; explicit
   `STS_ALLOW_ROLLBACK=1` operator override), single-flight flock,
   transactional staged→swapped→committed journal with crash recovery
   (`{STATE}/update.txn`), last-known-good restore, role-specific functional
   probes (controller = HTTP health; node = health + native HI→HELLO),
   `installed_version` authority, both-roles iteration, legacy layout
   migration read.
5. **F21 installer hardening** — `installer/install-core.sh`: root-owned
   executable/config (.env 0600 root / properties 0644 daemon-readable /
   bin 0755 root), unit `ReadWritePaths=${STATE}` only (no WORKDIR write),
   existing-binary sha256 revalidation on rerun, transactional unit update
   (prior unit snapshotted + restored on failure), unreadable TLS pair =
   CONFIG_INVALID before mutation, role-specific post-install verification
   (node: native HI probe), release channel install (auto-update.sh +
   trust/release.pub into WORKDIR), optional `--auto-update` timer
   (explicit opt-in), uninstall removes release channel + timers.
6. **F20 substrate** — signed-manifest verification chain implemented and
   proven in lab (see U2/U3/U4 below). Remaining F20 items (offline root
   ceremony, SBOM, provenance, pinned CI actions, reproducible builds) are
   OPEN — operator-gated for the release cut.
7. **Lab extension** — `tests/installer/run.sh` L9 (privilege hardening
   checks), L10 (TLS validation), U-series updater lab U0–U8 (signed
   update happy path; tampered signature refused; sha mismatch refused;
   anti-rollback + override; broken-binary rollback to LKG; crash-mid-swap
   journal recovery; single-flight; controller-only role update with
   health-only probe). `tests/installer/systemctl-shim.sh`: daemon no
   longer inherits the updater lock fd (9>&-).

## Full-suite evidence (sandbox, go1.23.12/amd64, this session)
- `go build ./...` — PASS; `go vet ./...` — PASS (BUILD_EXIT=0, VET_EXIT=0)
- `go test ./internal/... -count=1` — ok 6/6 packages (UNIT_EXIT=0)
- `go test ./tests/e2e/ -count=1` — ok (E2E_EXIT=0)
- `go test ./internal/... -race -count=1` — RACE_EXIT=0 (earlier window;
  a fresh re-run was started in the final window but its log could not be
  read before the tool failure — re-run to confirm before push)
- Cross-build GOOS=linux GOARCH=amd64 + arm64 — PASS (CROSSBUILD_EXIT=0)
- Guest worker `npx tsc --noEmit` — PASS (TSC_EXIT=0)
- `tests/installer/run.sh` — **INSTALLER + UPDATER LAB: ALL PASS**
  (L1–L10 + U0–U8; final run log preserved as work/lab3.log in sandbox)
- Fresh re-verification in the final window: build/vet/unit/e2e all green
  (v4b_*.log); key tests re-run individually with timings:
  TestGossipContinuesDuringControllerOutage PASS 1.21s;
  TestHeartbeatNotStarvedBySlowController PASS 4.20s;
  TestMaintenanceDirectiveLifecycle PASS 0.90s;
  TestDirectiveRefusedWithoutAdminConsent PASS 0.70s;
  TestDirectiveVerificationNegative PASS 1.55s;
  TestDirectivePolicyNegative PASS 4.10s.
- Negative reproduction on baseline `0b84f8a` re-confirmed in the final
  window via detached worktree: starvation test FAILS with **0 syncs in
  3s** — pre-fix behavior confirmed real before fixing.

Files changed (uncommitted working tree): `auto-update.sh`,
`cmd/speedtestserver/main.go`, `installer/install-core.sh`,
`internal/control/api.go`, `internal/swarm/agent.go`,
`tests/installer/run.sh`, `tests/installer/systemctl-shim.sh`; NEW:
`internal/control/ops_test.go`, `internal/swarm/maintenance.go`,
`internal/swarm/p0_v4b_test.go`.

## Live-host evidence gathered (unauthenticated, weak)
- `http://45.126.249.250:8080/swarm/v1/health` (VPS-1) and
  `http://speedtest.yapsidarussalam.or.id:8080/swarm/v1/health` (VPS-0)
  both respond with non-HTML content consistent with the control-plane
  health route (fetcher cannot render plain-text "ok"). A definitive curl
  check was interrupted by the sandbox tool failure — treat as WEAK
  evidence; no REAL claim is made.
- Official Ookla CLI v1.2.0.84 (from reference repo
  `speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz`)
  extracted and `--version` verified in sandbox
  (`work/cli/speedtest`). The hosts-override live run against VPS-1
  (operator server list → 45.126.249.250) was NOT completed (sandbox tool
  failure mid-test) — exact next step below.

## Remaining steps for the next session (in order)
1. If the sandbox tree still exists: `git status` in
   `/home/z/my-project/repos/SpeedtestServerSwarm`, re-run the full suite
   (commands above; installer lab last; RE-RUN the race suite). All files
   listed above should be present. Then commit + push to
   `phase-b/v4-beta-runtime`, open PR, CI green, merge to main. If the tree
   is gone, re-apply from this document + the sandbox patch scripts under
   `/home/z/my-project/scripts/` (patch_api.py, patch_main.py,
   patch_install.py, patch_runsh2.py + l9l10.txt + useries.txt) against
   `main@0b84f8a`.
2. Live official-CLI test (operator request): add hosts entries for the
   operator's Surabaya server list pointing to 45.126.249.250, run the
   extracted CLI `-s <serverID>` with `--accept-license --accept-gdpr`,
   record real DL/UL/ping + protocol evidence to `report/`.
3. Unauthenticated curl evidence for VPS-0/VPS-1 health endpoints.
4. Write `report/2026-11-29-v4-phase-b.md` evidence report; update
   `report/REQUIREMENT_TRACEABILITY.md` (F15/F18 residuals → closed-lab;
   F19/F21 → closed-lab; F20 → substrate closed, ceremony open; F22 →
   substrate closed-lab, restart/repair ops + real-host authorization
   open; T08/T09/T12/T17 rows updated); update `docs/context/CURRENT_STATE.md`;
   sync `CONTRACT.md` §5/§7/§9 and `README.md` (typed maintenance, updater
   contract, installer privilege model, admin ops route).
5. F17 (Worker KV persistence) and F23 (100-instance lab) remain open for
   Phase C. Beta release cut remains gated on F20 ceremony + operator gates.

## Honesty labels
- Everything above is LAB evidence (sandbox loopback + shim), not REAL VPS.
- The code-push itself is INCOMPLETE at this document's writing — nothing
  in this document should be read as "merged to main".
- Live-host evidence is WEAK (non-HTML response shape) and explicitly
  labeled as such; no REAL claim is made.
