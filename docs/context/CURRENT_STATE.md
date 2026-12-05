# Current state — V6 architecture lock, NOT BETA_READY

Updated 2026-11-29 WIB (V4 Phase B session). This checkpoint is the live
handoff for the next agent session.

## Latest operator decision and verified checkpoint — 6 December 2026

Root [CONTRACT §0](../../CONTRACT.md) (cd3912a) and [README](../../README.md)
(c7f5da5) now lock original architecture, official unmodified Ookla client
only, automatic transitive sharing, any-authorized-node Guest Discovery,
cooperative native serving, and deployment-defined production beta.
[MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md)
(494719e) is the latest execution contract; V5 technical findings and
all non-conflicting gates remain mandatory.

Verified pre-doc main 80890e543cb1f9f86c772202e99d94252eba3fd1;
comparison to f009728 showed documentation-only changes. No V5 code
closure visible; latest published release v1.3.0, source 1.4.0-beta.1.
CI 46710780749 success on 80890e5, not proof of new implementation.
F26–F29 and residual F17/F20/F22/F23 remain open, plus original gates.
VPS-1 reported registered official ID 75239 (1 Dec; see operator milestone);
VPS-2 STC Functional, NOT deployed; protect existing VPS/UAEG.
No source, runtime, credentials, release or VPS changed by this doc update.
BETA_READY = verified feature-complete signed release and actual tested
installer after pre-deployment gates. BETA_DEPLOYED = operator installs
VPS-2 using new script; nodes/controller/configured Guest automatically
learn/share and serve actual official clients cooperatively. PRODUCTION_FINAL
only after manual and required real acceptance. Current verdict NO-GO.
Next: implement/test/push remaining V5/V6 requirements; do NOT simply
publish old kit or use custom client. No operator deployment yet.

## Post-PR#4 independent audit / V5 handoff (30 November 2026 WIB)

**Latest execution contract (V5):** [MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) — read in full before work. Includes the post-PR#4 audit and F26–F29; preserves V4 acceptance criteria. Publication alone is NOT completion.

Source audit baseline f009728ab72a8f1716f16e97e9855f275a0000eb; main CI run 46349739312 green, PR #3/#4 merged. Latest public release still v1.3.0 at audit; v1.4.0-beta.1 kit reported built from 7502568 but not published or independently verified. F17/F20/F22/F23 remain incomplete; new F26 (unsigned first install/bootstrap), F27 (SemVer beta-to-final comparator), F28 (maintenance ack/retry), F29 (endpoint security/native health/durable concurrency) require closure. Therefore NO-GO for feature-complete production beta and VPS-2. The older statement below that publication is the sole operator-gated step concerns the old kit only, not the complete product gate; do not publish it as the final beta. Rebuild from the final tested commit after fixes. No source/runtime/VPS changes in this audit. V5 instructions committed at 89b0b7bace82711ee5d6caee6540752273ef5ff9. Recheck current HEAD, release and evidence on each session.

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

## Release kit status (2026-11-30, post-merge of PR #4 at `7502568`)

The complete v1.4.0-beta.1 release kit is BUILT, SIGNED and VERIFIED in
the agent sandbox deliverables (`download/release-v1.4.0-beta.1/` +
`download/release-signing-v1.4.0-beta.1/`, handed to the operator):

- binaries linux/amd64 + linux/arm64, `CGO_ENABLED=0 -trimpath`
  go1.23.12, from the exact merge commit `7502568`; each arch
  double-built byte-identical (rebuild determinism evidence)
- `.sha256` sidecars + SHA256SUMS; per-arch Ed25519-signed manifests
  (`manifest-linux-*.json`) verified round-trip against
  `templates/release.pub` at the commit; tampered-manifest negative
  REFUSED; REAL-artifact updater test PASSED ("already at
  1.4.0-beta.1") and tampered version refused with installed_version
  untouched; minimal SPDX SBOM + BUILD_PROVENANCE.md
- `cut-release-publish.sh`: one-command publication (creates the
  prerelease tag `v1.4.0-beta.1` on `7502568` + uploads all assets with
  the VPS-2 handoff release notes). PAT is read from
  `STS_RELEASE_PAT` or prompted; never written to any file.

HISTORICAL KIT NOTE ONLY (superseded by V5/V6): publication was described as the single operator-gated step for that incomplete kit (the agent had
no GitHub release-write capability): run
`bash cut-release-publish.sh` with a Contents Read & Write PAT.

## Historical kit actions (SUPERSEDED — do not execute until V6 closure)

1. Publish: `cd release-v1.4.0-beta.1 && STS_RELEASE_PAT=<PAT> bash
   cut-release-publish.sh` (owner runs locally; never paste a PAT into chat).
2. LIVE-URL verification (not template fetch): fetch installer + binary
   + manifest URLs exactly as an operator would; byte-compare against
   the kit; run a clean disposable-lab install through the live URLs.
3. VPS-2 handoff per PRODUCTION_BETA_VPS2_EXECUTION.md §7 (two commands,
   config fields, trust export, status meanings, rollback).
4. Record release SHA + URL evidence in the traceability matrix and this
   checkpoint; final beta GO/NO-GO.
5. Keep the release signer private key (`release-signing/` kit)
   OFFLINE and OFF-repo; rotate via offline ceremony before
   production-final promotion.

## Required checkpoint schema fields

- Timestamp: 2026-11-30 (post-PR#4-merge, release kit ready).
- Main/working SHA: main = `7502568` (PR #3 `66b6d7f` → PR #4 merged).
  Release key pair: third keypair; private half delivered to the
  operator in the release-signing kit (OUTSIDE repo; public =
  `templates/release.pub`, fingerprint 6fa5a9ec…6460).
- Requirements changed: none (no operator authority changes).
- Completed work: Phase B rescue-merge (PR #3) + beta-prep (PR #4) +
  docs sync + release kit built/signed/verified.
- Open F/T IDs: F17(P1, Phase C), F20(P0, ceremony remainder,
  operator-gated), F22(P0, substrate closed-lab; restart/repair +
  real-host authorization open), F23(P1, Phase C); T05/T07/T11/T12
  partial, T13/T15-admin-path/T17-real-host/T18 partial or blocked
  (operator-gated).
- Tests/environment: full suite green (see
  report/2026-11-29-v4-phase-b.md); CI runs 46314541098 (PR #3) +
  46347235259 (PR #4).
- Limitations: LAB only; loopback-alias sockets; no real-host evidence;
  release signer generated in agent sandbox (rotate via offline
  ceremony before production final).
- Operator-only tasks: publish the prerelease (cut-release-publish.sh
  + PAT), live-URL verification, VPS-2 install on the beta release,
  VPS-0 authorized validation, official-CLI hosts-override runbook, CF
  deployment decision, soak gate, offline root ceremony.
- Deployment/rollback: none this session (code + docs only; no VPS
  touched; no UAEG access).
- README/CONTRACT changes: CONTRACT §5/§7/§9 + README synced with typed
  maintenance substrate, updater contract, installer privilege model,
  release trust anchor, beta URLs.
- Evidence location: report/REQUIREMENT_TRACEABILITY.md,
  report/2026-11-29-v4-phase-b.md, PR #3 + CI 46314541098, PR #4 +
  CI 46347235259, release kit BUILD_PROVENANCE.md.
- GO/NO-GO: Lab GO (all P0 code gaps closed at lab level and merged);
  production NO-GO pending operator real-world gates and the beta
  release + URL verification steps above.
