# V8 execution record — single-session multi-node distribution

Date: 2026-12-07 (WIB) · Branch: `v8/single-session-distribution` →
main via PR #11 (squash `40aeebe`, exact head `3d251ee`, CI runs
47759913227 / 47759921347 green: build-test + scale-lab). This session
executed MASTER PROMPT V8 (docs/context/ upload 2026-12-07).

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

## Evidence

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

## Status labels (honest)

- Single-session multi-node distribution: `PASS_LAB` (two real daemons,
  per-node byte attribution). LIVE official-client multi-VPS run:
  `IMPLEMENTED_NOT_VALIDATED` — requires the authorized VPS-0 ingress +
  VPS-1 backend execution per the runbook in
  docs/architecture/single-session-distribution.md (UAEG-authorized,
  non-publishing official CLI, baseline vs distributed comparisons).
- Aggregate throughput is bounded by the ingress node's port capacity
  (relayed backend traffic transits the ingress) — documented, not hidden.
- VPS-2: unchanged verdict — operator-only deployment after the live
  proof and the next signed release.

## Not done this session (and why)

- **Live VPS-0/VPS-1 run**: the agent sandbox's outbound network was
  unavailable for most of this session (tool timeouts), so UAEG MCP
  live commands, the official-CLI campaign and Cloudflare verification
  could not be executed here. The complete runbook (baseline, ingress
  preparation with backup/rollback, distributed capture, comparative
  reporting) is in the architecture doc; the credentials provided by
  the owner remain valid for that execution.
- **Release cut for the V8 feature**: needs the operator-held release
  signer (keypair #5); version stays 1.4.0-beta.3 on main per the
  post-release pattern.
- Docs reconciliation beyond this commit set: CONTRACT §0.6 amendment,
  README capability section, feasibility verdict, traceability rows
  F33/F34 and CURRENT_STATE/START_HERE pointers — delivered in the same
  docs push as this record.

## Next agent entry point

Read START_HERE → CURRENT_STATE → CONTRACT §0.6 →
docs/architecture/single-session-distribution.md. Execute the runbook
Phase A–D with the owner-authorized UAEG credentials, record evidence
under report/, flip IMPLEMENTED_NOT_VALIDATED → PASS_REAL where earned.
