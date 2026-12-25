# v1.6.0-beta.5 — RC ceremony + signed fleet deployment evidence (V46 §3)

Captured 2026-12-25 (WIB) — continuation session closing the V46 ceremony
that was interrupted before publication. All artifacts are the honest
outputs of the executed steps; nothing is synthesized.

## Chain

1. Release-prep commit `b2f63f2` (tag `v1.6.0-beta.5` on the exact SHA,
   pushed; local == origin). CI on the exact SHA: run **#51731663271**
   (`ci` workflow) — completed `success`; check-runs `build-test` and
   `scale-lab` both `success`. See `ci-verification.txt`.
2. Kit built + signed ON VPS-0 (`tools/build-release.sh`, signer keypair
   #6; deterministic double-build per arch). 13 files at
   `/root/rc-v1.6.0-beta.5`; BUILD_PROVENANCE names source commit
   `b2f63f2…`. Pulled through the authorized uaeg channel in base64
   chunks; EVERY file's sha256 verified against the node-side inventory
   AND against the kit's own SHA256SUMS (10 checksum lines) — 13/13 OK.
   See `kit-transfer.txt`, `SHA256SUMS`.
3. GitHub release **496985302** created; 13 assets uploaded; EVERY live
   download URL re-fetched and verified **byte-identical** (sha256
   local == live) — 13/13. See `release-verification.txt`.
4. Fleet deployment via the SIGNED update path, order VPS-1 → VPS-2 →
   VPS-0 (V45 §5.1 precedent): per node (a) pre-update backup of binary +
   `.env` + updater + `installed_version` + trust anchor; (b) on-node
   updater refreshed from the live release URL, digest-pinned
   `13bab5d7…` (sha256sum -c); (c) `STS_MANIFEST_URL=<release manifest
   URL>` updater run — Ed25519 manifest signature + binary sha256 + SemVer
   anti-rollback verified against the on-node trust anchor. All three
   nodes: `committed 1.6.0-beta.5 (… probe passed, last-known-good kept)`,
   unit active, hello 200, on-disk binary digest == kit amd64 digest
   `e7a4c3e7…`, LKG sidecars (V46 §10.1) now live on all three nodes.
   See `deploy-vps1.txt`, `deploy-vps2.txt`, `deploy-vps0.txt`.
5. Post-deployment: registry 3/3 members `1.6.0-beta.5` healthy +
   reachable, fresh heartbeats; locator revision 7, source announce,
   guest list maintained; signed discovery document live on the guest
   worker (master_api = canonical V44 domain, locator_rev 7, node_count
   3, lease fresh to 2026-12-31 — lease keeper live); external hello:200
   from a real public vantage on all three node endpoints. See
   `postdeploy-registry-locator.txt`.
6. Strict gate evaluation on the actual state (V45 §5.1 precedent,
   machine artifact): `sessioneval gate` built from the EXACT candidate
   SHA `b2f63f2` on VPS-0 and run against `gate-bundle.json` —
   **overall NOT_VERIFIED (exit 2): G1 PASS · G2 PASS · G3 FAIL (the
   four §7 combinations uncovered — Distribution C technical no-go,
   real-fleet confirmed) · G4 PASS · G5 PASS · G6 NOT_VERIFIED (operator
   sign-off)**. See `gate-bundle.json`, `gate-result.json`. The bundle's
   one honest attempt row (`x5-d250-cli-lane`) is the V46 X5-d250
   official-client fleet run: client evidence complete (exit 0,
   persisted=false, pinned 1.3.0.102, explicit:75239), byte
   reconciliation holds node-side (224,000,000 dl_done + 343,933,216
   dl_interrupted + 32,000,000 ul_done + 43,377,244 ul_interrupted on
   VPS-1 ≈ client 529,144,436/73,494,756), and the judge verdict is
   honestly NOT_VERIFIED: the 1.3.0.102 TCP measurement lane is
   UUID-unattributable by official protocol behavior (3-arg
   `HI <uuid> <RS256 JWT>` hello answered HELLO without a session; the
   session UUID `d3918737` is visible only on the udp_loss lane —
   200 events). Reproduction: `x5d250-vps1.jsonl` / `x5d250-vps2.jsonl`
   are the byte-exact node metrics windows (04:27:40Z–04:28:06Z), and
   `x5d250-judge-result.json` is the actual judge output (reproduce via
   the `judge.command` field in the bundle).

## Files

- `ci-verification.txt` — exact-SHA CI status (API evidence)
- `kit-transfer.txt` — transfer + per-file digest verification log
- `SHA256SUMS` — kit checksum file (copied verbatim from the signed kit)
- `release-verification.txt` — release id, asset ids, byte-identical URL check
- `deploy-vps1.txt` / `deploy-vps2.txt` / `deploy-vps0.txt` — full per-node
  deployment logs incl. backups, updater refresh, commit lines, post state
- `postdeploy-registry-locator.txt` — registry/locator/discovery/external probes
- `gate-bundle.json` / `gate-result.json` — the strict gate decision package +
  the machine verdict (sessioneval gate, exit 2)
- `x5d250-judge-result.json` — the actual judge output for the attempt row
- `x5d250-vps1.jsonl` / `x5d250-vps2.jsonl` — byte-exact node metrics windows
  for the judged attempt (reproduction inputs)
- `release-notes.md` — the published release body (verbatim)
