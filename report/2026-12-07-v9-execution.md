> **HISTORICAL EXECUTION EVIDENCE — 2026-12-09 ARCHITECTURE CHANGE:** This report records what was tested at its original date/SHA/topology only. It is not current design authority. Read docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. In particular, old evidence describing VPS-1 as external/static backend, manual enrollment/approval, optional Guest-only cache or typed-maintenance-only authority does not satisfy the newly approved requirements. Do not rewrite historical observations as if the new design had already been implemented. Re-run applicable acceptance tests against the corrected design.

---

# V9 execution record — documentation correction milestone + live-proof transcription

Date: 2026-12-07 (WIB). Session: MASTER PROMPT V9
(docs/context/MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md — the active
execution prompt). Audited main HEAD at session start: `2dc9d054d29c505a68349bc12e79965fc9722c9d`
(matched the operator's stated audited HEAD; verified live: 11 merged PRs,
latest release v1.4.0-beta.3, VERSION 1.4.0-beta.3).

This record serves two purposes the V8 session left open: (1) transcribe
the LIVE V8 official-client evidence that existed ONLY in the `2dc9d05`
commit message (runbook §5 discipline: evidence must reach report/), and
(2) record the V9 first milestone (documentation correction) and the
build repair it required.

## 1. V8 LIVE official-client proof — transcribed (source: commit `2dc9d05`, 2026-12-07)

Environment: VPS-0 ingress (distribution enabled: NodeActive=1,
STS_DISTRIBUTOR_BACKENDS=45.126.249.250:8080) + VPS-1 static backend
(parent-repo production daemon, untouched). Client: official Ookla CLI
1.2.0.84, unmodified, non-publishing (persisted=false verified),
hosts-override pointing the chosen server ID at the VPS-0 public address.
The first live run exposed that the real client is REQUEST/RESPONSE (HI
then WAIT for HELLO), which the passive classifier never satisfied
(observed live: 103 control / 0 measure routes — zero distribution); the
protocol-aware HELLO gate in `2dc9d05` fixed it. Evidence, as recorded at
that commit:

- 5 distributed sessions: EXIT=0, persisted=false, packet loss 0.33%.
- VPS-0 metrics (dist_route/dist_close, per-backend attribution):
  39 measure connections routed REMOTE (download 15–23 MB per connection,
  upload ~117 MB per connection), 38 measure connections LOCAL, 128
  control connections LOCAL.
- VPS-1 (independent `ss` capture): 7+ concurrent ESTABLISHED
  connections from the ingress egress IP during one session while the
  client connected ONLY to VPS-0.
- Comparative throughput (same client and network; baseline = VPS-1
  only vs distributed = VPS-0 ingress + VPS-1 backend):
  upload 156 → 226 Mbps (+45%); download 486 → 151 Mbps — the
  ingress-egress bound: VPS-0's egress to the client is the smaller
  pipe, so aggregate DL is capped by the ingress. Documented, not
  hidden; this bound is exactly why V8 is INTERMEDIATE under CONTRACT
  §0.7.

Labels earned by this evidence: F33 = **PASS_REAL** (single-session
multi-node distribution, within one pinned endpoint, official unmodified
client, per-node attribution, both directions attributed) — with the
explicit qualifier **INTERMEDIATE, not final** (all remote payload
transits the ingress node). Raw run artifacts (CLI outputs, per-node
counters, timestamps) live with the V8 session's sandbox deliverables;
the durable in-repo record is this transcription + the commit trail
(`2dc9d05` message; deployment record: `7859db3` docs commit and the V8
execution record's LIVE deployment section).

## 1a. CI status of this session's commits (verified post-push)

- Repair commit `b5c8a2295d0a326173740b99eff5105ad358b597`: build-test
  SUCCESS (run 146596270002) + scale-lab SUCCESS (run 146596270723).
- Documentation milestone commit
  `52865f2be2722c7925138bc24e7cdc19f58c730b`: build-test SUCCESS (run
  146601038311) + scale-lab SUCCESS (run 146601038899).
- The follow-up commit carrying this addendum is verified in the same
  way; revalidate every claim from the Actions history.

## 2. Audit finding: main was broken at HEAD (repaired first)

`2dc9d05` pushed ONLY `internal/native/distributor.go` (+656/−543): the
new 4-argument `newDistributor(cfg, sessionCap, helloVersion, sink)` and
the `classify` → `gateClassify` / `ClassifyGrace`-removed API left
`server.go` (still 3-argument call) and `distributor_test.go` (old
`d.classify` + `ClassifyGrace`) uncompilable. CI run **#167 was RED** at
main HEAD — a T23 violation (every pushed commit must be green on its
exact SHA). The commit message's claim of passing local tests was not
true of the pushed tree, and its claimed new gate tests
(REAL-client-pacing, winner-probe, swallow-correctness) were partially
lost in transport — the same partial-push class that session itself had
documented for a backtick incident.

Repair commit **`b5c8a22`** (V9 session; verified locally before push,
go1.23.12 linux/amd64): `go build ./...`, `go vet ./...`,
`go test ./internal/... -count=1`, `-race -count=1`,
`go test ./tests/e2e/ -count=1` — ALL GREEN (native failed to compile
before the fix; the exact CI failure reproduced locally first). CI on the
pushed exact SHA `b5c8a229`: build-test SUCCESS (run 146596270002) +
scale-lab SUCCESS (run 146596270723) — never trust a commit message's
claim alone, including this one; revalidate from the Actions history.

## 3. Documentation correction milestone (master prompt §4)

Delivered in this session's documentation commit(s) on main:

- **Contradiction matrix** (24 findings, every canonical + historical
  document covered):
  [2026-12-07-v9-documentation-audit.md](2026-12-07-v9-documentation-audit.md).
- **CONTRACT**: document-hierarchy + status-label definitions in the
  preamble; §0.2 dated supersession note; §0.6 status flipped to the
  recorded PASS_REAL with the INTERMEDIATE qualifier; NEW §0.7 (V9 owner
  decision: true distributed payload; 8 acceptance criteria; binding
  constraints); §8/§9 updated.
- **README**: V8 labels flipped (PASS_REAL recorded; INTERMEDIATE); V9
  target pointer added; the stale pre-V7b "Current gaps" paragraph
  replaced with the V7b-closed status.
- **START_HERE**: obsolete §2 prohibition corrected; read order rebuilt
  (V9 prompt ACTIVE; V8 architecture + V9 research + audit matrix added;
  duplicate "9." numbering fixed); delivery gates extended with the V9
  target, F33 status and the CI-repair note.
- **CURRENT_STATE**: top rewritten to the actual state (V8 LIVE on
  VPS-0, PASS_REAL recorded, V8 = INTERMEDIATE, §0.7 OPEN/NO-GO,
  baseline + gates + observations refreshed); historical sections below
  preserved.
- **architecture docs**: single-session-distribution.md (status header,
  honest limits vs §0.7, runbook execution record, §7 reconciliation);
  feasibility.md (V9 paragraph); architecture.md (§6 data-plane
  feasibility rewritten; §5 guest gap → V7b closure); roles-and-authority.md
  (§6 data-plane boundary reconciled; §4/§5 V7b closure);
  controller-discovery.md (dated supersession banners over the pre-V7b
  audit gaps).
- **operations/research**: runbook.md (three stale paragraphs corrected);
  protocol-parity.md (stale gaps closed with dates; dead link noted);
  p0-feasibility.md (historical supersession banner).
- **V8 record addendum** (report/2026-12-07-v8-single-session-distribution.md):
  Phase C/D executed same-day; labels flipped; the two honest defects of
  the follow-up commit recorded; missing MASTER_PROMPT_V8 noted.
- **Traceability** (report/REQUIREMENT_TRACEABILITY.md): F33/F34 rows
  with earned labels; V9-A1..A8 acceptance gates; baseline and
  infrastructure observations refreshed.
- **New files**: the V9 prompt record (durable handoff; credentials
  stripped by rule), the contradiction matrix, the distributed data-plane
  research doc
  (docs/architecture/distributed-data-plane-research.md — INVESTIGATION,
  nothing validated), and this record.

Historical documents were NOT rewritten to change old decisions; banners
and dated addenda carry the corrections (matrix finding F-23 policy).

## 4. Honest status labels (this session)

| Item | State |
|---|---|
| V8 single-session distribution (F33) | PASS_REAL — LIVE on VPS-0 ingress; INTERMEDIATE (ingress-relay bound) |
| V8 capacity reporting (F34) | PASS_LAB; live population observed on VPS-0 |
| V9 §0.7 true distributed payload | OPEN — INVESTIGATION; NO-GO for §0.7 acceptance (nothing tested) |
| main build/test at HEAD | REPAIRED (b5c8a22) after the partial 2dc9d05 push (CI #167 red) |
| T23 (exact-SHA green CI) | Violated by the previous session at 2dc9d05; restored by b5c8a22 + this milestone (verify from Actions) |
| VPS-2 | NOT deployed; operator-only |
| VPS-1 / UAEG / Guest / DNS | Untouched this session (no VPS access used; documentation + repair only) |

## 5. Known limitations / outstanding actions

- The V9 data-plane investigation has produced the framework and
  candidate list only; NO lab or real tests have run. All candidates
  (including the operator-decision items: anycast/BGP or provider L4
  costs) remain unvalidated — do not treat any as feasible.
- Raw V8 live-run artifacts are not in Git (session-deliverable scope);
  the durable record is this transcription + commit messages.
- MASTER_PROMPT_V8 itself is not recoverable (never committed); its
  binding content is preserved via CONTRACT §0.6 and the V8 record.
- Operator-only: VPS-2 deployment decision; release cut for the V8/V9
  work (release signer keypair #5 custody); optional additional Guest
  deployments.

## 6. Next session entry point

Read START_HERE → CONTRACT §0.6 + §0.7 →
report/2026-12-07-v9-documentation-audit.md → CURRENT_STATE →
docs/architecture/distributed-data-plane-research.md. Then execute the
investigation: build a lab (namespaces/ECMP emulation where available)
for the highest-value candidates (C-1 anycast/ECMP VIP; C-3 DSR-family
half-duplex), run the CONTRACT §0.7 acceptance protocol with LAB labels
first, and record per-node counters. Preserve V8 as the working
fallback. Real-VPS pilots only with operator authorization (UAEG),
REAL-labeled, with rollback documented. Rollback for VPS-0: restore
`.env.bak-v8-*` + `bin/speedtestserver.bak-beta3`, restart
`speedtestserver.service`.
