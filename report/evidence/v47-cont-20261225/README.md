# V47 continuation evidence — RC v1.6.0-beta.6 ceremony + first fully-attributed fleet row (2026-12-25)

**Session scope:** operator continuation mandate `lanjutkan sampai selesai`
(V45 completion-mandate class; the V47-Q1/Q2 operator queue items executed).
Execution environment: sandbox `c-6b2e59ee…`, Alibaba HK egress
47.57.232.232, 2 CPU / ~4 GiB RAM / pids-cgroup-limited container (the
authoritative full-scale CI rows run on GitHub's 4-core runner).

## The ceremony chain (every step executed this session, verbatim artifacts below)

1. **Release-prep commit `a907ab6`** (tag `v1.6.0-beta.6` on the exact
   SHA): VERSION + daemonVersion → 1.6.0-beta.6, F26 chain re-pinned
   (`CORE_SHA256` refreshed to `6a21d3da…` for the beta.6 core;
   `UPDATER_SHA256` `13bab5d7…` and anchor `b1c483c6…` unchanged since
   beta.5 — auto-update.sh untouched), M6/T6p references updated. Diff
   shape identical to the beta.5 precedent `b2f63f2` (6 files, 10+/10-).
2. **Full local battery on `a907ab6`:** ALL PASS (see
   `ci-verification.txt` for the complete list incl. the honest
   scale-lab sandbox notes).
3. **Push + CI:** `main` + tag pushed; workflow `ci` run **#51787355463**
   on the exact tag SHA — **SUCCESS** (with the honest flake note: the
   first attempt failed on the documented runner-starvation class of
   `TestUDPPortsIndependentBinding` and was re-run through GitHub's
   re-run mechanism — no code/test/assertion change; details in
   `ci-verification.txt`). Evidence: `ci-verification.txt`.
4. **Kit built + signed ON VPS-0** (`tools/build-release.sh a907ab6 …
   /root/rel-key-kp6.pem`, signer keypair #6): deterministic
   double-build per arch, Ed25519 manifests, SHA256SUMS, SBOM,
   BUILD_PROVENANCE; all script self-checks passed (manifest round-trip,
   tamper-negative REFUSED, launcher pins, anchor). Pulled through the
   authorized uaeg channel in base64 chunks — every file's sha256
   verified against the node-side inventory AND the kit's SHA256SUMS
   (13/13). Evidence: `kit-transfer.txt`, `SHA256SUMS`.
5. **GitHub release 497334313** (`v1.6.0-beta.6`, prerelease): 13 assets
   uploaded; EVERY live download URL re-fetched and verified
   byte-identical (13/13). Release body =
   `release-notes-v1.6.0-beta.6.md` (verbatim).
6. **Signed fleet deployment, order VPS-1 → VPS-2 → VPS-0** (V45 §5.1
   precedent): per node — pre-update backup (binary + .env + updater +
   installed_version + trust anchor), on-node updater refreshed from the
   live release (digest-pinned `13bab5d7…`), `STS_MANIFEST_URL` updater
   run (Ed25519 manifest signature + binary sha256 + SemVer anti-rollback
   verified against the on-node trust anchor). All three nodes:
   `committed 1.6.0-beta.6 (probe passed, last-known-good kept)`, unit
   active, hello 200, on-disk binary digest == kit amd64 digest
   `e344ad7a…`. Evidence: `deploy-vps1.txt`, `deploy-vps2.txt`,
   `deploy-vps0.txt`.
7. **Post-deployment:** registry 3/3 members `1.6.0-beta.6` healthy +
   reachable with fresh heartbeats; locator revision 7, source announce,
   canonical V44 master_api; signed discovery document live on the guest
   worker (locator_rev 7, node_count 3, updated 2026-12-25T13:11:03Z,
   lease fresh to 2026-12-31); external hello 200 from a real public
   vantage on all three node endpoints. Evidence:
   `postdeploy-registry-locator.txt`.
8. **First fully-attributed fleet attempt (V47-Q2)** — official pinned
   CLI 1.3.0.102 against VPS-1 through the registered host via the
   P1-ratified nonpublishing instrument lane (single-A → VPS-1,
   identical to the public DNS state; results host refused):
   **EXIT=0, persisted=false, result `95cab2ee-b944-4daf-9ce0-ad47e5a9f253`,
   server 45.126.249.250:75239, client DL 663,080,083 / UL 158,486,904
   bytes; node-side window: 865,602,402 payload bytes — 100 % attributed
   to the announced session UUID `95CAB2EE-…`, UNATTRIBUTED = 0** (the
   V46-09 attribution gap closed ON THE REAL FLEET — the beta.6 fix's
   production validation); VPS-2 window: zero payload (background
   connections only). Byte reconciliation within judge tolerance (DL
   106.4 % of client bytes, UL 101.1 %). Evidence: `v47q2-attempt/`
   (client stdout + parsed result, hosts override, byte-exact node
   windows, judge output, gate bundle, gate result).
9. **Strict gate evaluation on the actual state** (`sessioneval gate`
   built from the EXACT candidate SHA `a907ab6`, run against
   `gate-bundle.json`): **overall NOT_VERIFIED (exit 2): G1 PASS · G2
   PASS · G3 FAIL (the four §7 combinations uncovered — Distribution C
   technical no-go, unchanged and honest) · G4 PASS · G5 PASS · G6
   NOT_VERIFIED (operator sign-off)**. The difference from the V46
   gate run: this time the honest attempt row passes G1 with a COMPLETE
   attribution chain (V46's row was attribution-NOT_VERIFIED). Evidence:
   `v47q2-attempt/gate-result.json`, `v47q2-attempt/gate-bundle.json`.

## Watch re-probe (first-party, 2026-12-25 ~12:03–12:10 UTC)

- CLI channel: 1.3.0 `linux-x86_64.tgz` → HTTP 200 (last-modified
  2026-12-09, unchanged); 1.3.1 / 1.4.0 → HTTP 403. **1.3.0.102 still
  newest — H-V47-W3 UNMET.**
- Live config `cli.speedtest.net/api/cli/config` (UA of the pinned CLI,
  4 fetches): NO watch keys (`connectionStrategies`,
  `reconnectionStrategy`, `firstServerIndex`, `serverCount`,
  `http-download`, `serverHTTPFallback`, `clientAuthToken`, …).
  **H-V47-W1 (D5) / H-V47-W2 (D6) UNMET.** Raw capture:
  `watch-reprobe-live-config-2026-12-25T1203Z.json`.
- Honest delta (non-watch-key): `suite.global.loadedLatency` (present at
  the morning V47 capture, same vantage class) is ABSENT in all four
  fresh fetches; everything else structurally identical. Materiality for
  the frozen objective: NONE (loaded channels were REJECTED as a
  distribution surface — H-A8, R1–R5 closure); recorded for config-diff
  discipline.

## Non-claims (explicit honesty)

- This session does NOT claim G3: the first-attributed row is
  single-host (VPS-1 served 100 % of the session payload — the judge
  honestly FAILs the ≥2-host requirement per direction). It validates
  the EVIDENCE CHAIN, not distribution.
- No acceptance gate, threshold, or evaluator rule was changed.
- No relay, no client modification, no DNS mutation, no published
  results (`persisted=false` on the only official-client launch).
