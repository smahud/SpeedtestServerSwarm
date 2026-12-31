# V60 release + deployment evidence — v1.6.0-beta.9 (Q-V59-1 / NI-10)

## A. Release candidate (SIGNED_RELEASE_VERIFIED)

- **Source commit == tag**: `1419c20d50448a1b68f44308414df81e34e6ed90`
  (`v1.6.0-beta.9`); VERSION == daemonVersion == 1.6.0-beta.9; launcher
  CORE_SHA256 pins re-injected via `tools/release-pin.sh`
  (`CORE_SHA256=d2326bfb…`, self-verified; UPDATER_SHA256/anchor unchanged).
- **CI on the exact SHA**: run **52802076772 — all 3 jobs SUCCESS**
  (build-test + scale-lab + v53-dsr-lab; the intermediate honest failures of
  the candidate cycle are recorded in the session report:
  a5a4cfc gofmt gate, ae407a5 EI writer argv, 77015a3 EI-02 direction
  semantics, 099cfc3 installer release-prep chain).
- **Kit** (built on VPS-0, signer key #6 `/root/rel-key-kp6.pem`,
  `GOCACHE=/root/.cache/go-build`): linux/amd64 + linux/arm64, each built
  TWICE byte-compared; per-arch Ed25519 manifests round-trip VERIFIED
  against `templates/release.pub`; tamper-negative REFUSED; launcher pins
  match `installer/install-core.sh` at the commit; SBOM + BUILD_PROVENANCE.
  - amd64 binary sha256 `0b0789bb98a3dde0…` (manifest-linux-amd64.json)
  - arm64 binary sha256 in manifest-linux-arm64.json
- **GitHub release v1.6.0-beta.9**: 13 assets uploaded; every live asset URL
  re-fetched and verified **byte-identical 13/13 OK**.

## B. Signed fleet deployment (VPS-1 → VPS-2 → VPS-0)

Per-node: pre-update backup (.env+bin+updater+state+trust) → `.env`
STS_MANIFEST_URL rendered to the beta.9 manifest → signed update via
`auto-update.sh` (manifest Ed25519 + sha256 + strict SemVer anti-rollback:
1.6.0-beta.8 → 1.6.0-beta.9) → post-deploy verification.

| Node | backup dir | result |
|---|---|---|
| VPS-1 (node, F-Node 75239) | /root/pre-beta9-backup-20261230T174046Z | **committed 1.6.0-beta.9** (probe passed, LKG kept: lkg.ver=1.6.0-beta.8); service active; bin sha256 `0b0789bb98a3dde0…` == kit amd64; health `ok`; hello parity `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| VPS-2 (node, F-Node 16143) | /root/pre-beta9-backup-20261230T174121Z | **committed 1.6.0-beta.9** (probe passed, LKG kept); service active; bin sha256 == kit amd64; health `ok`; hello parity |
| VPS-0 (controller+node) | /root/pre-beta9-backup-20261231T000026Z (taken at close-out) | **RECOVERED + COMMITTED 1.6.0-beta.9** (close-out 2026-12-31 ~00:00Z; details in `02-vps0-recovery-deploy.log`) — host returned from the V56/V57 uplink-flap class outage (uptime 3d19h at recovery => no reboot; pure network), auto-reconnect of VPS-1/VPS-2 verified (rev 491 all healthy). Forensic correction of the outage-time status: the interrupted deployment had NOT reached the backup/render steps (.env still pointed at the beta.2 manifest; no pre-beta9 backup existed) — the transactional updater left beta.8 fully intact, so the close-out re-ran the ceremony from a fresh backup. bin sha256 `0b0789bb98a3dde0…` == kit; health `ok`; LKG beta.8 kept. |

## C. Post-deploy controller verification (node intelligence LIVE) — PASS_REAL

Executed at the close-out (artifacts 03-06, captured 2026-12-31T00:01Z–00:32Z):

- **Fleet version table 3/3 v1.6.0-beta.9, membership rev 491, all members
  healthy+reachable** (auto-reconnect after the controller outage verified).
- **First real classification pass** (tick 00:30:44Z, 1077 ms for the whole
  fleet — NI-08 measured pass cost live):
  - VPS-1 `n-41c463c2…`: class **fnode**, state **verified**, server_id 75239
    "LUMAJANG NETWORKS", listing reproduced, TLS identity verified
    (NotAfter 2027-03-10 == known LE) — assistance_candidate;
  - VPS-2 `n-d9da0edc…`: class **fnode**, state **verified**, server_id 16143
    "AN . NET", listing reproduced (the V61 pilot had recorded it absent —
    transient, health-based delisting class), TLS verified (2027-02-03);
  - VPS-0 `n-878cd6ff…`: state **pending**, honest — no platform listing and
    no operator declaration (declaring hnode via
    PUT /swarm/v1/admin/classification is an operator decision); TLS
    identity verified (2027-02-25).
- **New NI-06 route** `GET /swarm/v1/admin/intel-status` answers: revision 3,
  records 3, per-pass stats (3 jobs / 3 lookups / 3 TLS probes).
- **One cosmetic defect found live**: `enabled:false` in intel-status —
  `NodeIntelConfig.Enabled` is never armed by `StartNodeIntel` (engine runs
  regardless; the flag is a status surface only). Identical at the deployed
  SHA `1419c20` and post-V62 main `d82cdcd`; recorded in artifact 04; fix
  candidate for the next release vehicle (arm the flag in StartNodeIntel).
