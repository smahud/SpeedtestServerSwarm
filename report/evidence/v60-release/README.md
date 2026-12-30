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
| VPS-0 (controller+node) | /root/pre-beta9-backup-* (backup taken; update invocation in flight) | **HOST/NETWORK DOWN mid-deployment** (IP-level: ICMP 100% loss from VPS-1; TCP 3902+8080 refused from two vantages; UAEG unreachable) — the V56/V57 incident class (uplink flap of the Indibiz line), NOT an updater defect class (auto-update.sh touches only its own units; transactional staged→stop→swap→probe→commit with journal; uaeg/network untouched). Status: **PENDING HOST RECOVERY** — re-verify on return, re-run the signed update if beta.8 remains, then complete the post-deploy evidence. |

## C. Post-deploy controller verification (node intelligence LIVE)

PENDING VPS-0 recovery (the controller is the node-intelligence host):
on return — GET /swarm/v1/admin/nodes (classification inventory),
GET /swarm/v1/admin/intel-status (new NI-06 route), membership revision,
fleet version table 3/3 v1.6.0-beta.9.
