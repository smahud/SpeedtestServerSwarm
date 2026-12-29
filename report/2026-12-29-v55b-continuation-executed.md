# V55b — Continuation session ("lanjutan sampai selesai"): X7 dual-stack runtime experiment closes the last open multi-record variant; Q-V55-2 fleet fix executed; updater defect classes fixed with regression tests; watch upgraded to real web-engine verification

**Session ID:** SSC-V55b (the operator's same-session continuation mandate, 2026-12-29) ·
**Baseline:** `main` @ `95a10b6` (the V55 push; CI green on that SHA — run 52362864852
build-test/scale-lab/v53-dsr-lab all `success`). **Standing instructions:** full
completion, authorized fleet operations via UAEG with audit trail, commit/merge/push
main-only. **Discipline held:** no evaluator/gate/threshold/locked-doc change; no
DNS/Cloudflare/registration/Ookla-channel mutation; the only official-client launches
were in the RATIFIED nonpublishing instrument lane (P1 option (a), V45 addendum §1.1/1.7 —
`persisted=false` verified from the client's own JSON on every run); zero relay; no secrets
committed (scanner clean).

---

## 1. Q-V55-2 EXECUTED — the VPS-2 stale bootstrap locator corrected and verified live

The V55 audit finding (the on-disk `.env` still seeded the SUPERSEDED
`controller.lumajangnetworks.my.id`) was fixed over the authorized UAEG channel with the
documented procedure: byte-exact backup (`.env.bak-v55b-20261229`, sha256
`acdf3f74…c7a987`), single-line replacement to the canonical
`https://speedtest.yapsidarussalam.or.id:8080` (mode 600 preserved), verified-clean
restart (3.3 s, no error journal). Post-state verified live: daemon pins
tcp/udp/http=[8080] from its properties; the swarm agent logs the canonical master;
`agent_state.json` = enrolled; `master_locator.json` = canonical (locator_rev 7, Guest
locators intact); direct controller probe from VPS-2 → HTTP 200; `/hello` 200.
Evidence: `report/evidence/v55-architecture-lock/07-q-v55-2-vps2-locator-fix.txt`.
Rollback: restore the `.bak` + restart (single command).

## 2. X7 — the dual-stack (A + AAAA) family-split question, RUNTIME-TESTED for the first time

### 2.1 Why this was the highest-value executable experiment

The V55 register audit found one recorded-but-never-run variant: V39 §3 listed the
"AAAA/dual-stack variant" as owed alongside X3; V45/V46's X-series closed only the IPv4
refusal/timeout/delay classes ("X4b-v6" was an iteration label, not IPv6). The question is
material: if the pinned hostname resolved to an A record (node-1) AND an AAAA record
(node-2), a per-family connection split would be a genuine per-session two-node
distribution primitive with zero relay — client-native, no platform activation needed.

### 2.2 Method (the ratified instrument class, reusing the V46 harness design)

Sandbox lab (fresh vantage where the official artifact channel answered 200):
official CLI 1.3.0.102 AND 1.2.0.84, both sha256-verified against the pins BEFORE any
launch; `netgauge_mock_v55.py` = the ratified V45 NetGauge mock with a two-line
family-aware bind (AF_INET6 for `::1`); `x7_runner.py` = the x46_runner instrument class
(private user+mount namespace `/etc/hosts` override on the project's own registered
hostname; `results.speedtest.net` refused at loopback; `--ratify-aud44` mandatory; per-mock
per-connection JSONL attribution). Scenarios: dual (A=127.0.0.2 + AAAA=::1), flip
(order control), ctrl4/ctrl6 (single-family controls), plus replications.

### 2.3 Results — 7/7 runs EXIT=0, persisted=false (evidence: `report/evidence/v55b-x7-dualstack/`)

| Run | Client | V4 mock | V6 mock | Verdict |
|---|---|---|---|---|
| ctrl6 | 1.3.0.102 | — | all (14 conns, 16.10 GB DL / 2.50 GB UL, 791 udp-loss events) | **whole session over pure IPv6 works** — a NEW runtime fact (v6 never exercised in the record) |
| ctrl4 | 1.3.0.102 | all (11.14 GB DL / 1.94 GB UL) | — | v4 control reproduced |
| dual ×2 | 1.3.0.102 | **0 conns** | all (25.41 / 22.59 GB DL) | **PIN to one family — no split** |
| flip | 1.3.0.102 | **0 conns** | all (17.89 GB DL) | order-independent |
| dual | 1.2.0.84 | **0 conns** | all (14.18 GB DL) | the old dialer ALSO pins |
| ctrl6 | 1.2.0.84 | — | all (7.62 GB DL) | 1.2.0 whole-session v6 works |

### 2.4 Verdicts

1. **DISPROVEN (runtime, both pinned clients): the dual-stack family race does not split
   one session across two endpoints.** When both families resolve, the client
   deterministically pins ONE family (IPv6 in every dual run) and the other endpoint
   receives zero connections and zero payload. The multi-record corridor is now closed
   by evidence in ALL its recorded variants: v4 pin-first, v4 selection failover
   (availability only), mid-session refusal/timeout abort, no delay-race split, and now
   cross-family no-split.
2. **CONFIRMED: whole official sessions complete over pure IPv6 on both pinned clients**
   (engine, TCP measurement, AND the UDP loss channel — 791/588 loss events served on
   the v6 mock).
3. **Operational corollary (placement, not distribution):** a published AAAA on a
   registered hostname becomes the PINNED endpoint for dual-stack clients — a per-CLIENT
   placement lever in the same family as multi-A (never a per-session split). The fleet
   hostnames currently have no real AAAA (the old IPv4-mapped artifacts were deleted V22).
4. Honest limits: loopback+link-local v6 only on the execution host (recorded per-run);
   no cross-family delay race (needs root netem; X5 closed the v4 class to 2 s).

## 3. Updater defect classes (mandate Part 14.1) — audited, FIXED, regression-tested

The audit against the mandate's nine named classes found five real defects; all fixed in
`auto-update.sh` with targeted changes (no rewrite):

| Defect class | Fix |
|---|---|
| Recovery of the `rolledback` journal phase | `recover_journal` now handles `rolledback` explicitly: probe → healthy = commit the LKG version + clear + report; unhealthy = restart + LOUD report (previously the `*)` fallback silently discarded the journal and could leave a stopped service). Unknown phases now warn loudly with the phase name. |
| LKG digest validation on automatic rollback | `rollback_to_lkg` (the AUTOMATIC path) now validates the LKG against its digest sidecar BEFORE installing it — a corrupt rollback point is refused loudly, never installed. Missing sidecar (pre-V46) restores with a loud "unverified" label (legacy behavior preserved). |
| Failed post-rollback probes | `rollback_to_lkg` now PROBES the restored binary and reports PASS/FAILED honestly — "rolled back" is claimed only after the probe. |
| Unchecked explicit rollback state commits | `--rollback`'s `commit_version`/`commit_state_digest` are checked; a failure exits 1 with an honest message and keeps the journal for the next run's idempotent re-commit. |
| Explicit rollback pre-swap journaling | `--rollback` journals `rolledback <lv>` BEFORE the swap — a crash mid-rollback is recovered by the new phase handling instead of depending on the next run's stale-state detection. |
| LKG save failures | `lkg_save` checks every step (copy, digest, sidecars), fsyncs + dir-syncs + root-owns the sidecars, returns non-zero on failure; the caller ABORTS the update BEFORE the swap (previously a failed save went undetected and a later rollback could restore a half-recorded point). |
| Transaction durability | `fsync_dir` added after every state-file rename (journal, version, digest, LKG sidecars) — a rename is durable only after its directory is synced. |

**Regression tests added (same lab, same style): U18 (rolledback-journal recovery),
U19 (unknown-phase loud warning), U20 (automatic-rollback digest refusal + repair),
U21 (honest failed post-rollback probe end-to-end: broken-but-valid LKG → --rollback
failure → next-run loud recovery → repair).** The full installer lab (L/K/U-series,
1470+ lines, real daemon + signed manifests + systemctl shim) runs green locally on the
exact final state; CI re-runs it on push.

## 4. Watch tool upgraded — the web channel is now VERIFIED, not "not visible"

The V55 session's honest gap (the engine commit is invisible on the landing page) is
closed by discovery: the web engine (`speedtestJsEngine`, version 3.1.3, commit
`b6ba2b05`) is INLINED in the content-addressed app bundle
(`r.cdnst.net/assets/index-<hash>.js`). `tools/v53-watch.sh` now: extracts the app-bundle
URL from the landing page, downloads it, records its sha256, verifies the engine commit
INSIDE (today: UNCHANGED_VERIFIED), and alarms on the exact H52-02 reopen key
(`upload.connectionStrategies`; 0 hits today) — while treating the known-present
`connectionStrategies` machinery (3 hits) as the standing state it is (no false alarm).
A full corrected cycle ran end-to-end: ALL QUIET.

## 5. Acceptance after V55b (unchanged; nothing weakened)

G3 remains FAIL (honest): the central both-direction per-session mechanism does not
exist for pinned clients — and the corridor's last untested variant (dual-stack) is now
closed by runtime evidence rather than inference. G1 preserved (all launches in the
ratified nonpublishing lane, persisted=false 7/7). G2 preserved (both pinned official
clients, unmodified, sha-pinned). G4/G5 unchanged (the updater fixes ADD resilience).
G6 NOT_VERIFIED (operator). **BETA_READY NO; VPSxxx LOCKED.**

## 6. Deliverables

* Evidence: `report/evidence/v55b-x7-dualstack/` (runner + v6 mock + 7 run dirs),
  `report/evidence/v55-architecture-lock/07-q-v55-2-vps2-locator-fix.txt`.
* Source: `auto-update.sh` (7 targeted fix blocks), `tools/v53-watch.sh` (web-channel
  verification), `tests/installer/run.sh` (U18–U21).
* Registers: `report/V55_RESEARCH_REGISTER.md` (X7 closure + uncertainty updates),
  `report/REQUIREMENT_TRACEABILITY_V55.md` (V55b rows), this report, plus dated notes in
  the affected research docs.

## 7. What remains open (honest)

The operator queue is unchanged in substance: Q-V55-1 (collect the VPS-1 secret — still
the P0 blocker for any authorized VPS-1 work), Q-V55-3 (registered-host 5060 disposition),
Q-V54-2 (public-IP worker for the C-3' DL pilot), the conditional routes (H52-10 /
Speedtest Custom / platform D5 activation — watch). The agent-executable frontier after
this session: keep the watch (now with real web verification), and on any ALARM run the
V47 release-day differential + the E6h/E6i upload re-test + (for a new CLI artifact) the
X-series re-run including the dual-stack variant.

## 8. CI record (honest flake disclosure, mandate Part 18)

TWO environmental flakes occurred on today's pushes, both disclosed and both resolved
green on re-run with IDENTICAL code — recorded here deliberately instead of hidden:

1. **`6e27997` (run 52406583594, attempt 1): v53-dsr-lab FAILED on the C012
   combination with a degenerate rr-split** (role 0 = DL-only 81.3 GB / ul=0; role 1 =
   UL-only 59.2 GB / dl=0 — the evaluator floor requires ≥1 MB BOTH directions per
   required node; role 2 qualified). Nothing in this commit touches the dsr-lab path
   (identical lab script + identical daemon source as the `95a10b6` run that PASSED
   earlier the same day); the lab's own design records probabilistic per-connection
   outcomes (the rr wheel alignment over {localnode, W1, W2} versus the client's
   connection-replacement sequence). **Attempt 2 of the same run: ALL THREE JOBS
   `success`.** If it recurs, the candidate hardening is an rr-wheel pre-alignment or a
   recorded re-attempt class in the lab — an engineering decision for a future session,
   never a threshold change.
2. **`a6fbe26` (run 52410736374, attempt 1 — a DOCS-ONLY commit): build-test FAILED in
   `TestUDPPortsIndependentBinding` with "server not ready (no bind error — starvation
   beyond 30 s)"** — a runner-resource starvation timeout on a loaded shared runner
   (the same environmental class the V37-era scale-lab flake documented). The Go code on
   this SHA is byte-identical to the `6e27997` attempt-2 run where the same suite
   passed, and the same suite passed locally in this session. **Attempt 2 of the same
   run: ALL THREE JOBS `success`.**

Net CI state at session close: `a6fbe26` (HEAD) green on attempt 2 — build-test,
scale-lab, v53-dsr-lab all `success`; the exact final tree is verified.
