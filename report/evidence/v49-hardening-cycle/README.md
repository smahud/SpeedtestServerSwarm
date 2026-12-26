# V49 evidence — hardening cycle + watch + fleet session (2026-12-27)

**Session:** V49 (master prompt 2026-12-27) · **Baseline:** `main` `df4aa41` (V47-cont/V48 final closing) · **Environment:** fresh sandbox #5, cold toolchain go1.23.4 · **Scope:** Workstream A hardening (14 fixes, each with tests), fresh watch cycle, authenticated fleet reconciliation, the second fully-attributed nonpublishing official-client production row, and the strict gate evaluation.

## Pinned artifacts (verified this session before use)

| Artifact | Pin | Verification |
|---|---|---|
| OoklaServer stable-channel tarball | `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` | fresh official-channel download, sha256 byte-exact — stable channel still ships pinned 2.11.5.2 |
| Official CLI 1.2.0.84 binary | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` | VPS-0 `/root/v17lab-out/speedtest` re-verified digest-pinned BEFORE the fleet session (the artifact channel is currently opaque to every probe — see §2) |
| Official CLI 1.2.0.84 tarball | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` | operator's parent-repo copy (`smahud/SpeedtestServer`) verified byte-exact |

## 1. Watch cycle (2026-12-27) — ALL REOPEN CONDITIONS UNMET

- `live-config-fresh-2026-12-27.json` (sha256 `a77d7ea0…`): D5/D6/W4 keys ABSENT; `saveTestResultUrl` PRESENT; `loadedLatency` ABSENT (consistent with the V48 HK vantage delta).
- Server channel: tarball byte-identical to the 2.11.5.2 pin (above).
- CLI channel: official apps page still advertises `ookla-speedtest-1.3.0` (newest). **Channel-state change recorded honestly:** every artifact GET (`1.2.0.84` … `3.0.0`) now returns S3 `AccessDenied` from ALL tried vantages (sandbox, VPS-0, VPS-1) — including artifacts V48 downloaded successfully on 2026-12-25. An S3 403 cannot distinguish vantage-blocking from removal; recorded with both explanations, watch-keyed (H-V49-08).

## 2. Local validation

- `local-suite-clean-head-baseline.log` — the FULL battery on clean HEAD `df4aa41` BEFORE any change: ALL PASS (environment #5 replication of V48's R7 claim).
- RC battery after the V49 changes + release-prep: build/version-coherence(1.6.0-beta.7)/gofmt/parity/R15/NGP12/AUD38/E3/vet/unit/e2e/race/cross-builds/shell ALL PASS (log in the session record; the Go suites are re-runnable from the tree).
- `installer-lab-rc-beta7.log` — installer+updater lab on the RC: **235 PASS rows**; the ONLY failures are the two tag-dependent T6p rows (the v1.6.0-beta.7 tag does not exist until the release commit is tagged; `git show <tag>:installer/install-core.sh` therefore hashes empty content `e3b0c442…`). These validate in CI on the tag push — the beta.6 ceremony's exact precedent (CI #51787355463 SUCCESS on the tag SHA).
- New negative tests: U15 (staged-phase journal recovery), U15b (corrupt journal, fail-closed), U16 (wrong-arch manifest refused) — PASS.
- `installer-lab-clean-prefix-allpass.log` — the clean-prefix standalone run on the pre-release-prep tree: ALL PASS (proves U1/U3 changes alone did not regress the lab).

## 3. Authenticated fleet reconciliation (UAEG MCP, read-only)

3/3 nodes: service ACTIVE, binary digest `e344ad7a…` == beta.6 kit, version 1.6.0-beta.6, parity banners exact, agent enrolled (registry 3, identity/consent/executor OK on VPS-1). Signed discovery: `net-cab5e1b2`, canonical master_api (VPS-0 domain), locator_rev 7, admin_pub present, Ed25519-signed.

## 4. Fleet session `fleet-session/` (the second fully-attributed production row)

- Official pinned CLI 1.2.0.84 from the VPS-0 external vantage → registered F-Node 75239 (explicit `-s 75239`); nonpublishing discipline (results.speedtest.net refused at loopback in a mount namespace; `persisted=false` verified from the client's own JSON).
- `window-vps1.jsonl` / `window-vps2.jsonl` — the per-worker session-window extracts (773 / 48 events).
- `v49-judge-result.json` — judge verdict: **FAILED on distribution (honest: single host)** with **UnattributedPayload=0**, attribution DL 107.8% / UL 101.3% (V47-Q2 tolerance class), exit 0, persisted=false.
- `gate-bundle.json` + `gate-result.json` — the strict gate on the actual state: **OVERALL NOT_VERIFIED — G1 PASS · G2 PASS · G3 FAIL · G4 PASS · G5 PASS · G6 NOT_VERIFIED** (BETA_READY stays NO).

## 5. Non-claims

No gate, threshold, or evaluator rule changed. No fleet mutation beyond the single ratified nonpublishing client session. No client modification. No relay. No DNS/registration/provider change. No success claim beyond the evidence above. The V48 NO-GO outcome is preserved; V49 re-audited it and it stands.

## 6. Post-push CI record (2026-12-27)

- `main` `9b80b14` (V49 hardening + release-prep; == tag `v1.6.0-beta.7` SHA): CI run **#51999359909 COMPLETED SUCCESS** — build, version coherence (1.6.0-beta.7), gofmt, config parity, R15, NGP12, AUD38, E3 replay, vet, unit, e2e, race, cross-builds, shell syntax, installer+updater lab (T6p green against the pushed tag), guest worker tests.
- The two tag-dependent T6p rows of the local RC lab run (§2) are therefore closed green in CI — the beta.6 ceremony's exact precedent (CI on the exact tag SHA).
