> **HISTORICAL EXECUTION EVIDENCE — 2026-12-09 ARCHITECTURE CHANGE:** This report records what was tested at its original date/SHA/topology only. It is not current design authority. Read docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. In particular, old evidence describing VPS-1 as external/static backend, manual enrollment/approval, optional Guest-only cache or typed-maintenance-only authority does not satisfy the newly approved requirements. Do not rewrite historical observations as if the new design had already been implemented. Re-run applicable acceptance tests against the corrected design.

---

# V8 execution record — single-session multi-node distribution

> **ADDENDUM (2026-12-07, V9 session):** runbook Phases C/D WERE executed
> later the same day, by the same session's follow-up run: the first LIVE
> run exposed the request/response HELLO flaw (103 control / 0 measure
> routes), fixed by the protocol-aware gate in commit `2dc9d05` — the
> LIVE evidence (5 distributed sessions EXIT=0, per-node attribution on
> both VPS, UL +45%, ingress-egress DL bound) is transcribed in
> report/2026-12-07-v9-execution.md. The labels below flip from
> IMPLEMENTED_NOT_VALIDATED to PASS_REAL accordingly. Two honest defects of
> that follow-up commit: (1) its tree was pushed INCOMPLETE — server.go
> and the tests still used the old distributor API, so main did not
> compile (CI #167 red) until the V9 repair `b5c8a22`; (2) the claimed
> new gate tests were partially lost in transport. Also corrected by the
> V9 audit: no MASTER_PROMPT_V8 file was ever committed to docs/context/
> despite the reference below.

Date: 2026-12-07 (WIB) · Code: `v8/single-session-distribution` → main
via PR #11 (squash `40aeebe`, exact head `3d251ee`, CI runs
47759913227 / 47759921347 green: build-test + scale-lab). This session
executed MASTER PROMPT V8 (docs/context/ upload 2026-12-07 — the prompt
file itself was never committed; see the addendum above).

## What was implemented

1. **Distribution engine** (`internal/native/distributor.go`,
   `PASS_LAB`): opt-in ingress inside the existing port multiplexer.
   Per-connection command classification with byte-exact replay;
   control/probe/ping/loss/binary stay LOCAL (loss-channel coherence with
   the in-process UDP responder — diversion-lab F8a/F8b); DOWNLOAD/UPLOAD
   distributed across healthy weighted backends (static + swarm-derived)
   with LOCAL terminal fallback; health + capacity probing (TCP dial +
   HI→HELLO + bounded DOWNLOAD); LIVE per-backend byte attribution
   (DistStats + dist_route/dist_fail/dist_close/dist_probe metric
   events); TCP half-close propagation; nil distributor = byte-identical
   classic path.
2. **Real capacity reporting** (`PASS_LAB`, closes the V8-prompt audit
   finding "capacity fields never populated"): `NativeStats` hook
   populates the signed heartbeat `capacity_dl/ul` from EWMA over native
   byte counters (incl. relayed traffic); controller-side
   `MembersList`/`SelfID`/`UpdateSelfCapacity` (new selfcapacity.go;
   api.go untouched) for the controller+node ingress and backend
   derivation.
3. **Wiring** (`cmd/speedtestserver/distribution.go` + main.go):
   `STS_DISTRIBUTOR_BACKENDS` / `STS_DISTRIBUTOR_LOCAL_WEIGHT` /
   `STS_DISTRIBUTOR_FROM_SWARM` / `STS_DISTRIBUTOR_PROBE_BYTES`
   (fail-closed CONFIG_INVALID on misuse; never in default templates —
   NodeActive discipline), `.env.example` reference section.

## Evidence (lab)

- `internal/native/distributor_test.go`: classification table + stream
  byte-exactness (incl. grace timing), end-to-end DL and UL distribution
  across two real daemons with per-node attribution, loss TCP+UDP
  coherence on the ingress, dead-backend fallback, weighted RR,
  swarm-refresh merge, config validation.
- `internal/swarm/capacity_test.go`, `internal/control/selfcapacity_test.go`,
  `cmd/speedtestserver/distribution_test.go`: capacity population +
  wire-compat, controller self-capacity, eligibility matrix, IPv6+weight
  parsing, EWMA behavior incl. counter reset.
- Local (sandbox go1.23.12): `go test ./... -count=1` and `-race` green;
  installer lab (L+K+semver+U) ALL PASS; guest tsc + vitest 16/16;
  cross-build amd64/arm64 OK. CI green on the exact merged head.

## LIVE deployment on VPS-0 (operator-authorized, 2026-12-07)

The V8 ingress is **LIVE on VPS-0** (runbook Phase B complete):

- Binary built from merged main (`CGO_ENABLED=0 -trimpath -ldflags
  "-s -w"`, sha256 `8617cca8be6dfc6f33c80a9697cdfc12406b9e44d961a6b5fce3eb202093e0cd`),
  transferred via UAEG MCP in base64 chunks (100 KB per shell_exec — the
  remote MAX_ARG_STRLEN bound; larger chunks fail), decoded and sha256-
  verified byte-exact on the host.
- Backup taken FIRST: `.env.bak-v8-<ts>` and
  `bin/speedtestserver.bak-beta3` (rollback = restore + restart).
- `.env` extended with `NodeActive=1`,
  `STS_DISTRIBUTOR_BACKENDS=45.126.249.250:8080` (VPS-1 as static
  backend — the production F-Node is untouched; it only receives
  ordinary NetGauge connections),
  `SPEEDTESTSERVER_METRICS=/var/lib/speedtestserver/metrics.jsonl`.
- Service restarted and verified: `active`; journal shows
  `NodeActive=1: controller+node registered once (id=n-878cd6ff…)`,
  `metrics JSONL: …`, and **`distribution: enabled (local_weight=1,
  static_backends=1, swarm_derived=false)`**.
- VPS-1 (read-only observation): parent-repo daemon active on :8080,
  UAEG healthy on :3902. DNS `speedtest.lumajangnetworks.my.id →
  45.126.249.250` verified (no DNS change needed or made — the record
  already points correctly; Cloudflare Global Key read access verified).

The LIVE official-client distributed run (runbook Phase C/D: hosts-
override baseline vs distributed, ≥5 runs each, per-node evidence)
remains `IMPLEMENTED_NOT_VALIDATED`: the agent sandbox's outbound
network window closed (tool timeouts) right after the deployment,
before the official-CLI campaign could execute. The ingress stays live
and healthy on VPS-0; the next session executes Phase C/D unchanged.

## Incidents (honest)

- CI failure #1 (run 47757772540/47757654094): the session initially
  bumped VERSION/daemonVersion to 1.5.0-beta.1; the installer lab's
  version-coherence check (lab manifest vs published RELEASE_TAG)
  failed closed — working exactly as designed. Fixed by following the
  V6-established post-release pattern: source stays 1.4.0-beta.3; the
  bump + RELEASE_TAG chain + release-pin refresh belong to the operator's
  release-prep commit (signing keypair #5 private half is off-repo).
- CI failure #2 (run 47759069321/47759075609): the API transport dropped
  ONE closing backtick on a struct tag in main.go (unterminated raw
  string, Build step failed in 21 s). Detected via blob-SHA comparison
  against the locally tested tree; fixed and re-verified byte-exact
  (blob 4e70a2f9…) before merge. Lesson recorded: always verify pushed
  blob SHAs for large files pushed through the API.
- Transfer limit: UAEG shell_exec commands are bounded by the remote
  MAX_ARG_STRLEN (~128 KB); the binary transfer required 40 × 100 KB
  base64 chunks (documented above for reproducibility).

## Status labels (honest)

- Single-session multi-node distribution: `PASS_LAB` (two real daemons,
  per-node byte attribution). **Ingress LIVE on VPS-0** (deployment
  verified, distribution enabled, backend VPS-1 configured).
- LIVE official-client multi-VPS run: `IMPLEMENTED_NOT_VALIDATED` —
  runbook Phase C/D not yet executed (sandbox network window closed
  post-deployment); credentials remain valid.
- Aggregate throughput is bounded by the ingress node's port capacity
  (relayed backend traffic transits the ingress) — documented, not hidden.
- VPS-2: unchanged verdict — operator-only deployment after the live
  proof and the next signed release.

## Not done this session (and why)

- **Runbook Phase C/D (official-CLI campaign)**: sandbox outbound network
  became unavailable immediately after the VPS-0 deployment; the ingress
  remains live for the next session.
- **Release cut for the V8 feature**: needs the operator-held release
  signer (keypair #5); version stays 1.4.0-beta.3 on main per the
  post-release pattern (the live VPS-0 binary reports 1.4.0-beta.3).
- CURRENT_STATE/START_HERE checkpoint refresh and traceability F33/F34
  rows: to be delivered with the Phase C/D evidence update (labels flip
  to PASS_REAL there).

## Next agent entry point

Read START_HERE → CURRENT_STATE → CONTRACT §0.6 →
docs/architecture/single-session-distribution.md. The ingress is ALREADY
LIVE on VPS-0 (distribution enabled, backend = VPS-1:8080, metrics JSONL
active). Execute runbook Phase A (baseline against VPS-1) and Phase C/D
(distributed runs against VPS-0) with the owner-authorized UAEG
credentials; record evidence under report/; flip
IMPLEMENTED_NOT_VALIDATED → PASS_REAL where earned. Rollback for VPS-0:
restore `.env.bak-v8-*`, restore `bin/speedtestserver.bak-beta3`,
restart the service.
