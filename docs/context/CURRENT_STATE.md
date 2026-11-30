# Current state — post-Phase-B, production beta v1.4.0-beta.1

Updated 2026-11-29 WIB (V4 Phase B session). This checkpoint is the live
handoff for the next agent session.

## Latest operator decision (unchanged, binding)

VPS-2 must receive a feature-complete production beta, not an incomplete
implementation. Manual acceptance on the same beta plus remaining
real-world gates determines production-final promotion. Read
[PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md).
VPS-2 is NOT deployed; operator-only after the beta gate.

## Baseline and refs

- Audit baseline: `main@a96ee3c` (v1.3.0). Phase A: PR #2 merged at
  `fccda4d`. Phase B: branch `phase-b/v4-beta-runtime` (8 commits)
  rescued and merged via PR #3 at **`66b6d7f`** (CI run 46314541098
  green: build/vet/unit/e2e/race/cross-build/installer lab/guest
  typecheck).
- Beta-prep branch `phase-b/beta-release-prep` (this commit): version
  coherence to 1.4.0-beta.1 (VERSION + daemonVersion + installer
  RELEASE_TAG pins), `templates/release.pub` release trust anchor, CI
  actions pinned to exact SHAs, docs sync (traceability / CURRENT_STATE
  / CONTRACT §5 §7 §9 / README), new evidence report
  `report/2026-11-29-v4-phase-b.md`.

## Completed this session (with proof)

1. **Phase B source rescue complete**: the stranded final commit
   `ce9b277` pushed (fast-forward), PR #3 opened, CI green, merged to
   main `66b6d7f`. All Phase B code is on main — 10 source files,
   F15/F18 residual closure, F19, F21, F22 substrate, F20 substrate.
2. **Beta prep**: v1.4.0-beta.1 coherence verified across VERSION /
   daemonVersion / both installer entrypoints / install-core default;
   release trust anchor committed (`templates/release.pub`, Ed25519
   public half only, DER SHA-256 fingerprint
   `6fa5a9ec3f612b4a1bc7a729c72d2f3d8c05f1fc8bc7314582035e3f54016460`;
   two earlier keypairs lost to sandbox recycles BEFORE any
   release/merge — nothing published referenced them; the third
   keypair's private half is delivered to the operator with the
   release kit outside the repo);
   CI actions SHA-pinned (checkout v4.4.0, setup-go v5.6.0).
3. **Full suite green on the beta-prep tree** (sandbox go1.23.12/amd64):
   build/vet/unit 6/6/e2e/race/cross-build amd64+arm64/shell-syntax all
   exit 0; installer + updater lab **81 PASS / 0 FAIL**; guest
   `npx tsc --noEmit` exit 0. Evidence: `report/2026-11-29-v4-phase-b.md`.
4. **Docs synced**: REQUIREMENT_TRACEABILITY (T08/T09/T12/T14/T17 rows;
   F11/F13/F19/F20/F21/F22/F24/F25 + baselines + GO/NO-GO), CONTRACT
   §5/§7/§9, README (version, URLs, admin-ops + update-channel +
   trust-anchor sections, config rows, lab description).

## Current verdict

**Lab gates GO. Production NO-GO pending operator real-world gates.**
All P0 code-correctness gaps are closed at lab level and merged to
main. The v1.4.0-beta.1 prerelease is the next immediate step (from
the exact tested main commit, with signed manifests + trust anchor +
SBOM + provenance notes), followed by live-URL installer verification
and the beta handoff. Remaining open (recorded, not silently waived):
F20 ceremony remainder (offline root rotation, SLSA provenance,
reproducible-build program), F22 restart/repair ops + real-host
authorization evidence, F17/F23 (Phase C), and ALL real-world evidence
(VPS-0 authorized validation, VPS-2 manual install/acceptance, soak,
official-client acceptance) — operator-gated, never fabricated.

## Exact next actions (next agent session / operator)

1. Merge the beta-prep PR (CI green) → main.
2. Cut GitHub prerelease `v1.4.0-beta.1` from the exact merge commit:
   linux/amd64 + linux/arm64 binaries (CGO_ENABLED=0, -trimpath; verify
   rebuild-determinism), `.sha256` sidecars, SHA256SUMS, per-arch
   SIGNED manifests (canonical `{"arch","sha256","url","version"}`,
   ed25519 via the release key whose public half is
   `templates/release.pub`), minimal SPDX SBOM, build-provenance notes.
   Prerelease flag true; no production-final label.
3. LIVE-URL verification (not template fetch): fetch installer + binary
   URLs exactly as an operator would; byte-compare against the tag; run
   a clean disposable-lab install through the live URLs.
4. VPS-2 handoff per PRODUCTION_BETA_VPS2_EXECUTION.md §7 (two commands,
   config fields, trust export, status meanings, rollback).
5. Record release SHA + URL evidence in the traceability matrix and this
   checkpoint; final beta GO/NO-GO.

## Required checkpoint schema fields

- Timestamp: 2026-11-29 (V4 Phase B session, post-PR#3-merge).
- Main/working SHA: main = `66b6d7f` (PR #3 merged) → beta-prep branch
  on top (this commit). Release key pair: sandbox
  `work/release-signing/` (private OUTSIDE repo; public =
  `templates/release.pub`).
- Requirements changed: none (no operator authority changes).
- Completed work: Phase B rescue-merge (PR #3) + beta-prep + docs sync.
- Open F/T IDs: F17(P1, Phase C), F20(P0, ceremony remainder,
  operator-gated), F22(P0, substrate closed-lab; restart/repair +
  real-host authorization open), F23(P1, Phase C); T05/T07/T11/T12
  partial, T13/T15-admin-path/T17-real-host/T18 partial or blocked
  (operator-gated).
- Tests/environment: full suite green (see
  report/2026-11-29-v4-phase-b.md); CI run 46314541098 on PR #3.
- Limitations: LAB only; loopback-alias sockets; no real-host evidence;
  release signer generated in agent sandbox (rotate via offline
  ceremony before production final).
- Operator-only tasks: VPS-2 install on the beta release, VPS-0
  authorized validation, official-CLI hosts-override runbook, CF
  deployment decision, soak gate, offline root ceremony.
- Deployment/rollback: none this session (code + docs only; no VPS
  touched; no UAEG access).
- README/CONTRACT changes: CONTRACT §5/§7/§9 + README synced with typed
  maintenance substrate, updater contract, installer privilege model,
  release trust anchor, beta URLs.
- Evidence location: report/REQUIREMENT_TRACEABILITY.md,
  report/2026-11-29-v4-phase-b.md, PR #3 + CI run 46314541098.
- GO/NO-GO: Lab GO (all P0 code gaps closed at lab level and merged);
  production NO-GO pending operator real-world gates and the beta
  release + URL verification steps above.
