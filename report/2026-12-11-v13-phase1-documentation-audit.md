# V13 Phase 1 — Documentation-First Audit (2026-12-11)

**Session mandate:** [MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md](../docs/context/MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md)
(recorded in-repo by this commit; supersedes the V12 mandate per operator
instruction of 2026-12-11).

**Audited baseline:** `main` @ `22a5ae9c445009383e4c435a78976eabf17b2f87` —
identical to the SHA stated in the V13 prompt (no drift between prompt
authoring and audit start).

**Audit method:** full read of every canonical/binding document and the
current execution prompts; delegated structured inventory of the remaining
docs, reports and code packages; code-level recheck of the V12 §5 findings
against HEAD; CI evidence retrieved from the GitHub Actions API and logs;
read-only DNS/Ookla-listing/live-port verification; full local test suite
run in a clean sandbox (go1.23.12, 2 CPU, 4 GiB).

**Statuses use the CONTRACT vocabulary only.** Nothing in this report
promotes PASS_LAB to PASS_REAL. No live host was modified during Phase 1.

---

## 1. Repository and CI snapshot (2026-12-11)

- 177 tracked files; one workflow `.github/workflows/ci.yml` (jobs:
  `build-test`, `scale-lab`, `v9-lab`).
- Branches: `main` plus 16 stale implementation/docs branches
  (`docs/canonical-topology-vps0-vps2-correction`,
  `docs/operator-architecture-reconciliation-2026-12-09`,
  `docs/p0-approved-host-authority-2026-12-10`, `integration/*` (5),
  `p0/consent-and-membership-2026-12-10`, `phase-a/*` (2), `phase-b/*` (2),
  `v6/beta-completion`, `v7b/production-beta-closure`,
  `v8/single-session-distribution`). Open PRs: **#12** ("docs: correct
  canonical VPS topology") and **#13** ("docs: reconcile Swarm architecture
  and freeze approved ToS P0 baseline") — both predate the P0 merge state
  and reference superseded baselines; disposition needs an operator
  decision (review/rebase or close).
- Tags/releases: latest tag `v1.4.0-beta.3` (2026-12-06). **No
  `v1.5.0-beta.1` tag or release exists**, while `VERSION`,
  `daemonVersion` (cmd/speedtestserver/main.go:1273), installer default
  `RELEASE_TAG` (installer/install-core.sh:190) and both launcher pins
  (install-controller.sh/install-node.sh:23-25) all reference
  `v1.5.0-beta.1`. The release chain is therefore **INCOHERENT at HEAD**:
  running a launcher today would fetch a nonexistent tag. Cutting the
  release requires the release signer that exists only on the operator's
  VPS-0 (commit 884dad4 anchored `/var/lib/speedtestserver/release_signer.json`,
  pub `4a2ddbc3…641c5b`) — an **operator-gated** action (correctly so:
  the signing key must never enter an agent sandbox).
- CI on recent `main` pushes (retrieved from the Actions API):

| Run | ID | Commit | Result |
|---|---|---|---|
| #672 | 48798520748 | 22a5ae9 (HEAD) | **FAIL** — build-test step 9 `Race (full internal suite)` |
| #671 | 48742010112 | b6b6d47 | FAIL — `Installer + updater lab` (legacy `.env` repair block: `set -u` unbound `ENVS[…]`, fixed by 22a5ae9) |
| #670 | 48740933555 | f1ef11e | FAIL — same installer-lab step |
| #669 | 48740342204 | 4abcec1 | FAIL — same installer-lab step |
| #668 | 48739873910 | 884dad4 | success |
| #667 | 48739392763 | 42b4640 | success |

- Exact failure on HEAD (from run 48798520748 logs):
  `--- FAIL: TestRevokeOnLeaveMarksIssuedTasks (0.07s)` in
  `internal/control` — `testing.go:1232: TempDir RemoveAll cleanup: unlinkat
  /tmp/TestRevokeOnLeaveMarksIssuedTasks…/007: directory not empty`.
  `scale-lab` and `v9-lab` were green on the same SHA.
- Root cause (source-level, same class as PR #7 and the 22a5ae9 executor
  fixture fix): `newAdminFixture` cancelled the executors' context via
  `t.Cleanup(cancel)` **without joining `ListenAndServe` shutdown**. The
  node worker — still finishing the interrupted `/bin/sleep 60` task —
  wrote its final journal/durable task state into the fixture TempDir
  while `RemoveAll` ran. Two secondary `srv2` launches in
  `internal/executor/executor_test.go` had the same unjoined pattern.
  **Fixed in this push** (see §6); full local suite green; CI on the
  pushed head is the final proof.

## 2. Documentation inventory (Gate A)

Authority classes: **A** canonical/locked, **B** binding technical
contract, **C** operational/implementation, **H** historical evidence.

| Document | Class | Purpose | Status / action |
|---|---|---|---|
| docs/architecture/ARCHITECTURE_CONSTITUTION.md | A (locked v1.2) | product invariants, topology, authority, membership, discovery, data plane, security, Gates A–E | binding; **defect F-13-01** (footer says v1.1); §13 snapshot stale (informational) |
| docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md | A | SSC-DEC-2026-12-10 P0 decisions | binding, current |
| CONTRACT.md | B | binding implementation contract (§0 target incl. §0.6/§0.7 data plane, §7 installer transaction, §9 signing) | current; §0.7 open per V9 status |
| TERMS_OF_SERVICE.md | B | ToS `tos-2026-12-10` | current, operator-approved |
| docs/architecture/roles-and-authority.md | B | canonical role/authority glossary | current |
| docs/architecture/controller-discovery.md | B | identity-vs-address, signed locator, Guest boundaries | current; "optional Guest" wording vs Constitution §6.1 (F-13-02) |
| docs/architecture/architecture.md | C | architecture summary | update needed (stale gap statements; F-13-02) |
| docs/architecture/distributed-data-plane-research.md | C | V9 research, C-1..C-6 candidates, 8-step protocol | current data-plane truth; stale "configuration-first" line (F-13-03) |
| docs/architecture/single-session-distribution.md | C | V8 engine runbook | current (INTERMEDIATE, PASS_REAL 2026-12-07) |
| SECURITY.md | B | security policy, threat model, hardening | current |
| README.md | C | user-facing contract, install HOLD | current; release section will need updating when v1.5.0-beta.1 is cut |
| docs/context/START_HERE.md | C | mandatory agent entry point | updated by this commit (V13 current mandate; implementation truth) |
| docs/context/CURRENT_STATE.md | C | dated repository/ops checkpoints | updated by this commit (new 2026-12-11 checkpoint) |
| report/REQUIREMENT_TRACEABILITY.md | C | requirement/evidence matrix | V13 Phase-1 recheck appended by this commit |
| docs/operations/runbook.md | C | install/maintenance/leave/revocation runbook | current; §7 historical block banner-protected |
| docs/operations/migration.md | C | legacy→swarm migration guide | current |
| docs/operations/deployment-vps1.md, vps0-gate.md | H | dated deployment records | preserved |
| docs/validation/swarm-baseline.md | H | 2026-11-29 S01–S09 baseline audit | preserved (root cause ledger) |
| docs/research/test-evidence.md, p0-feasibility.md, adr001-bench.md, 2026-11-27-execution.md, ssl-props/* | C/H | dated research/evidence | preserved; N04/N05 + "no provider L4 VIP" flagged REVERIFY for V9-A8 |
| docs/context/MASTER_PROMPT_V2…V12 (+ session handoffs, audit handoff, operator milestone, V4 target) | H | historical mandates/evidence | preserved; banners updated chain needed (V13 now current) |
| report/2026-12-10-p0-{policy-reconciliation,source-gap-inventory,final-documentation-reconciliation}.md | C | P0 doc reconciliation at 172d9a7 | **stale source verdicts** (F-13-04) — superseded by this recheck for HEAD |
| report/2026-11-29-v4-phase-{a,b}.md … 2026-12-07-v9-*.md, 2026-12-10 V10/V10b reports, FINAL_SWARM_READINESS.md, phase-a/b.md, 2026-12-05-v6-beta-completion.md, scale-lab-f23.json | H | execution evidence with CI run IDs | preserved |
| docs/context/MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md | B (execution mandate) | current mandate | **added by this commit** |

Code-package mapping verified during the audit: `internal/swarm`
(membership/agent/gossip, `ToSVersion="tos-2026-12-10"` at swarm.go:21),
`internal/admintask` (signed+sealed task envelopes), `internal/executor`
(root-owned privileged executor), `internal/consent` (P0 consent store),
`internal/control` (controller plane + admin task relay + revocation),
`internal/native` (OoklaServer-compatible data plane + V8 distributor),
`internal/httpapi` (official HTTP parity), `internal/configfile`
(8080-mandatory port policy), `guest/` (Guest Discovery Worker, workerd),
`installer/` + launchers + `tools/` (release kit), `tests/` (e2e, installer
lab, scale lab, v9 ECMP lab).

## 3. Conflicts and defects found

- **F-13-01 (locked document defect):** Constitution header and amendment
  record say v1.2; the closing line (L1149) still says "**Version 1.1**".
  The constitution is locked/read-only — fixing the footer needs explicit
  operator authorization. Reported; not edited.
- **F-13-02 (wording conflict, class C):** architecture.md and
  controller-discovery.md say Guest Workers are "optional / zero or more";
  Constitution §6.1 states at least one approved Guest Worker is part of
  the intended baseline production topology. Suggested reconciliation
  (operator decision): keep install-time optionality, state the baseline
  production topology includes ≥1 approved Guest. Not edited pending
  authorization because both documents carry normative weight.
- **F-13-03 (stale statement, class C):** distributed-data-plane-research.md
  L54 says installation stays "configuration-first" — contradicts the P0
  one-invocation installer (Constitution §8.1). Needs a dated correction
  note in a documentation commit (with authorization to touch an active
  research record).
- **F-13-04 (stale verdicts, class C):** the three 2026-12-10 P0 reports
  correctly described the source as non-compliant **at 172d9a7**; at HEAD
  22a5ae9 the P0-A..P0-E source migration is implemented (commit 42b4640
  and follow-ups). Their verdicts are now historical; this report is the
  current recheck.
- **F-13-05 (stale pointers):** START_HERE/CURRENT_STATE referenced V12 as
  the current mandate. Fixed by this commit (V13 recorded as current).
- **F-13-06 (history incident, recorded — do NOT rewrite history):** commit
  66d70a3 accidentally pushed `tests/installer/lab/**` including lab-only
  Ed25519 test private keys and lab `.env` fixtures; removed in 2564248 and
  the path is gitignored. Blobs remain retrievable in history. The v10b
  report verified those lab key fingerprints differ from all CONTRACT §9
  release anchors. Recorded as a lab-hygiene incident; no production
  credential reuse exists (re-swept: current tree is clean; only synthetic
  test fixtures match secret-shaped patterns).
- **F-13-07 (Constitution §13):** the pinned audit snapshot (8b93c73,
  2026-12-08) predates the P0 implementation; informational staleness only.

## 4. V12 findings §5.1–§5.8 recheck at HEAD 22a5ae9

| # | Finding | Status at HEAD | Evidence | Residual |
|---|---|---|---|---|
| 5.1 | Root executor signing oracle | **IMPLEMENTED + PASS_LAB** | executor isolation model (executor.go header comments): root-owned socket 0660/0600, everything re-derived from raw sealed bytes against the root-owned pinned anchor; `sign` op exists only on role=controller executors; node-role refuses. Tests: TestNodeRoleRefusesToSign, TestForeignSignatureRejectedOnSubmit, TestPeerIssuedSignatureRejected, TestAnonymousEnvelopeRejected, TestControllerSignsSelfTargetTaskQueuesAndExecutes (self-target through the same submit path) | none known at source level |
| 5.2 | Trust bootstrap | **IMPLEMENTED + PASS_LAB** | embedded release anchor (`RELEASE_ANCHOR_PEM`) verifies the signed manifest before any artifact use; operator-provided `STS_TRUST_PUB` compared exactly; mismatch fail-closed; `network_id`+`admin_pub` captured only from the VERIFIED signed discovery; installer lab B-series negatives (B2 unreachable→CONFIG_INVALID, B3 corrupted signature REFUSED, B4 anchor-locator binding REFUSED, B5 pre-V10 REFUSED); plain-HTTP master API prints an explicit unencrypted-transport warning; `STS_TLS_SKIP_VERIFY=1` is loud and lab-only | fleet admin-anchor rotation procedure to re-verify at Phase 5; live VPS-0 locator currently http (see 5.3) |
| 5.3 | Operator API transport | **IMPLEMENTED + PASS_LAB (source)** | TLS intent from official OoklaServer.properties parity with self-signed fallback; admin task channel additionally sealed (X25519 ECDH + HKDF-SHA256 + AES-256-GCM) and Controller-signed; operator routes fail-closed on bearer (TestAdminTaskRoutesRequireOperatorBearer, TestFailClosedAuth); redaction prevents token/secret leakage (TestRedaction); no tokens in URLs | **live-infrastructure gap for Phase 5:** the deployed VPS-0 controller locator was recorded serving plain HTTP (2026-12-07 reports). The P0 rollout must move the controller locator to verified TLS before production admin use |
| 5.4 | Replay protection & durable audit | **IMPLEMENTED + PASS_LAB** | durable accept-before-ack with full rollback on persist failure (opSubmit rolls back record+seqHigh and refuses); durable seq high-water; idempotent duplicates never re-executed; restart honesty (TestExecutorRestartMarksInterruptedHonest); TestReplayRejectedByDurableSequence; bounded journal with rotation + redaction | audit found `journal()` silently swallowed sink write failures — **closed by this push** (journal append/write failures now log loudly to stderr, captured by systemd) |
| 5.5 | Existing-host migration & consent | **IMPLEMENTED + PASS_LAB** | consent.go binds version+NodeID+NetworkID+dedicated-host+provenance (ApprovalSource/ApprovalEffectiveAt distinct from AcceptedAt); operator-approved migration idempotent, re-target refused, corrupt fail-closed; AdminAuthorized removed; old tos-2026-11-29 alone never authorizes (consent_test.go) | none |
| 5.6 | Installer rollback | **IMPLEMENTED + PASS_LAB** | one-invocation CONTRACT §7 transaction; rollback ledger; DECLINED leaves nothing (L1); full rollback (L8b); upgrade-path restart on binary change (4abcec1); legacy .env repair (22a5ae9); installer lab ALL PASS re-verified locally 2026-12-11 (L/K/U/semver/B series) | none at lab level |
| 5.7 | VPS-1 official preservation | **NOT_RUN (live)** | historical evidence: parent implementation live on 45.126.249.250:8080, registered Ookla ID 75239, official-CLI campaigns EXIT=0 non-publishing (2026-12-06/07) | scheduled Phase 5 read-only verification; migration/rollback proof on the actual host follows operator authorization |
| 5.8 | Reliability & concurrency | **PARTIAL at baseline → closed by this push** | b6b6d47+22a5ae9 closed the executor record-copy and shutdown-join classes; CI #672 exposed the last residue in the control admin fixture (unjoined executor shutdowns racing TempDir cleanup) | fixed by this push; CI on head SHA is the final proof (record the run ID when green) |

## 5. Implementation gap matrix (compact)

| Requirement | Doc | Code | Tests | Evidence | Status |
|---|---|---|---|---|---|
| P0-A ToS/consent migration | ToS §2/§9, Constitution §4.3 | swarm.go, consent.go, installer | consent_test.go, L-series | 42b4640..22a5ae9 | IMPLEMENTED, PASS_LAB |
| P0-B one-invocation installer | CONTRACT §7, runbook §2 | install-core.sh, launchers | installer lab (119 checks) | lab ALL PASS 2026-12-11 | IMPLEMENTED, PASS_LAB |
| P0-C admin channel + root executor | ToS §3-4, SECURITY.md | admintask/, executor/, control/ | negative matrix + integration | 42b4640 | IMPLEMENTED, PASS_LAB |
| P0-D lifecycle/wrappers/revocation | CONTRACT §5 | control/admintasks.go, executor | TestRevokeOnLeaveMarksIssuedTasks etc. | 42b4640 | IMPLEMENTED, PASS_LAB |
| P0-E V9 evidence | CONTRACT §0.7 | v9 ECMP lab | v9-lab job | CI run 47855170573 @ 253eefc | V9-A1..A7 PASS_LAB (2-node netns); **V9-A8 NOT_RUN** |
| V8 distribution (intermediate) | CONTRACT §0.6 | native/distributor.go | e2e + live sessions | report 2026-12-07-v9-execution | PASS_REAL INTERMEDIATE (ingress-relay bound) |
| CI green on exact final SHA | V13 §8 | ci.yml | all jobs | run 48798520748 | **FAIL at baseline → fixed by this push; verify head run** |
| Release coherence | V13 §6 | VERSION, launchers, release kit | release-pin self-check | tags/releases list | **INCOHERENT: v1.5.0-beta.1 unpublished (operator-gated signing on VPS-0)** |
| Live production (VPS-0/VPS-1 P0 state) | V13 §10 | — | — | live state predates P0 | NOT_RUN — Phase 5 read-only next |
| VPS-2 deployment | V13 §3 | installer | — | — | BLOCKED on signed release + operator authorization |

## 6. Changes in this push (Phase 1 + Phase 2 start)

1. `fix(test): join executor shutdowns in control/admin fixtures before
   TempDir cleanup` — internal/control/admintasks_test.go (both fixture
   executors joined; cleanup waits for both shutdowns) and
   internal/executor/executor_test.go (two `srv2` launches joined).
   Root cause of the CI-red Race step on 22a5ae9; same PR #7 class as the
   fixes the repo already accepted. Local verification: gofmt clean;
   build; vet; unit full; race full internal (8/8 ok); e2e ok;
   TestRevoke/TestIssueTask stress -count=30 ok.
2. `fix(executor): journal write failures are no longer silent` —
   internal/executor/executor.go: audit-sink append/write failures now
   log to stderr (captured by the systemd unit), closing the §5.4
   residual. Durable accept/finish state was already fail-closed
   (verified in opSubmit/finish).
3. `docs(v13): record V13 mandate, Phase 1 audit, current-state checkpoint`
   — this report; MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md
   (verbatim operator mandate, credential-swept clean);
   START_HERE.md (V13 current mandate; implementation truth at HEAD);
   CURRENT_STATE.md (2026-12-11 checkpoint);
   REQUIREMENT_TRACEABILITY.md (Phase-1 recheck section).

Local suite results for the pushed tree (sandbox go1.23.12, 2 CPU):
build OK; vet OK; gofmt clean; `go test ./internal/... -count=1` 8/8 ok;
`go test ./internal/... -race -count=1` 8/8 ok; `go test ./tests/e2e/` ok;
installer lab ALL PASS (L/K/U/semver/B series); guest `tsc --noEmit` ok +
`vitest run` 16/16; cross-build amd64+arm64 OK; installer shell syntax OK.
`scale-lab`/`v9-lab` run on GitHub runners — verify on the pushed head run.

## 7. Infrastructure reality check (read-only, 2026-12-11)

- `speedtest.lumajangnetworks.my.id` → A `45.126.249.250`, DNS-only (no
  Cloudflare proxy), no AAAA. Correct for the registered Ookla service.
- Ookla server listing (public API): **ID 75239 "LUMAJANG NETWORKS"**,
  Lumajang, ID, host `speedtest.lumajangnetworks.my.id:8080`,
  https_functional=1 — the project's own server is registered. VPS-1
  :8080 answers HTTPS with the official-parity 307 → native surface alive.
- `speedtest.yapsidarussalam.or.id` → A `125.164.211.195` — VPS-0 and
  VPS-1 are distinct hosts (topology separation confirmed against the
  canonical-topology confusion risk flagged in V13 §3/VPS2 note).
- **Official-client evidence decision (operator-selected, 2026-12-11):**
  acceptance runs use the project's OWN registered server ID **75239**
  with real DNS — no third-party hosts overrides. Any hosts-override lab
  evidence must use project-owned hostnames only and must be labeled LAB.
  This supersedes the older per-report practice of locally mapping
  third-party server IDs to project IPs and is stricter than it: evidence
  artifacts must never attribute a test to another operator's server.

## 8. Phase plan and blockers

- **Phase 2 (security):** §5.1–§5.6 verified closed in source (PASS_LAB);
  §5.4 residual closed by this push. Next: confirm CI green on the pushed
  head; no further source changes without new evidence.
- **Phase 3/4 (installer/consent/reliability):** verified IMPLEMENTED +
  PASS_LAB at HEAD; further action only on failing evidence.
- **Phase 5 (VPS-0/VPS-1 production verification):** read-only inspection
  next (operator approved "sesuai fase"): installed versions vs HEAD,
  identity/consent records, executor status, TLS posture (VPS-0 locator
  currently plain HTTP — flag), Guest Discovery on VPS-1, official Ookla
  health on VPS-1. No mutation without explicit authorization.
- **Phase 6 (VPS2 readiness):** blocked on cutting + signing
  `v1.5.0-beta.1` ON VPS-0 (operator action; signer deliberately never
  leaves the operator host), then release-URL verification and installer
  command freeze.
- **Phase 7 (V9 physical acceptance):** blocked on (a) P0 rollout to
  VPS-0/VPS-1 (needs the signed release + operator authorization) so ≥2
  physical nodes serve the swarm plane, and (b) the operator's decision
  on the real-transport pilot (anycast/L4-VIP provider dependency,
  V9-A8). Netns lab evidence (V9-A1..A7 PASS_LAB) remains supplementary.
- **Phase 8 (final release):** after the above.

**Operator-gated blockers:** (1) cut+sign v1.5.0-beta.1 on VPS-0;
(2) authorize the P0 rollout sequence for VPS-0/VPS-1 after Phase 5;
(3) decide the V9-A8 real-transport pilot; (4) disposition of PRs #12/#13
and the 16 stale branches; (5) Constitution footer errata (F-13-01);
(6) F-13-02 wording reconciliation decision.

## 9. Security handling

- No credentials, tokens or private keys are committed by this push; the
  V13 mandate file was credential-swept before commit (clean; its only
  long hex string is the audit baseline SHA).
- The current tree re-sweep is clean (only synthetic test fixtures);
  the historical lab-key incident (F-13-06) is recorded without history
  rewrite per project policy.
- This report avoids exploit-level reproduction detail appropriate to a
  public repository; file:line references are given for the operator.

## 10. Honest completion status

- **Phase 1 (documentation-first audit): COMPLETE** with this report.
- **Phase 2: started** — the CI-red root cause is fixed and the §5.4
  residual closed; completion requires the pushed head's CI to be green
  (record the run ID in REQUIREMENT_TRACEABILITY when available).
- No PASS_REAL is claimed by this report. The only recorded PASS_REAL
  remains the V8 ingress-relay INTERMEDIATE proof (2026-12-07); live-host
  claims await Phase 5+ evidence.
