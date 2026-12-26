# V50 — v1.6.0-beta.7 release ceremony record (V49-Q1 option (a) executed)

Date: 2026-12-27 (session V50). Operator mandate class: full completion
("lanjutkan sampai benar-benar selesai dan memenuhi target dan semua
batasan dan ketentuan yang sudah di kunci dan disepakati") — the V45 §1
precedent: the operator decision queue resolves per the recorded agent
recommendation.

## A. Release vehicle (the V49-Q1 agent recommendation (a))

- Tag: `v1.6.0-beta.7` == `9b80b1446015a121bab9302752674f7c0b42300a`
  (the V49 hardening RC; tag existed pre-session; CI run #51999359909
  SUCCESS on the exact tag SHA, verified fresh this session).
- Kit built + signed ON VPS-0 (root-held signer keypair #6,
  /root/rel-key-kp6.pem; tools/build-release.sh; commit 9b80b14;
  VERSION=1.6.0-beta.7):
  - deterministic double-build per arch (byte-compared, cmp) — PASS
  - manifest round-trip verification (signature + digest) amd64+arm64 — PASS
  - tamper-negative — REFUSED (good)
  - launcher CORE_SHA256 pins match installer/install-core.sh at the tag — PASS
  - release.pub matches templates/release.pub at the tag — PASS
- Kit digests (amd64 bbdb1a759932fb0c…, arm64 e2c36cad607d8214…,
  auto-update.sh cdd9eb7adc1ab7a6…, anchor b1c483c6… unchanged #6).

## B. Transfer (chunked UAEG channel, double-verified)

- Archive tar.zst (12,660,988 B, sha256 0ca2de1d0c65789ab2cc566c3059e94348d89c2e21f4fbbf1b647b7c2f8704ad)
  split into 25 chunks, fetched over the authenticated UAEG MCP channel,
  reassembled, archive digest VERIFIED, then per-file SHA256SUMS 10/10 OK.

## C. GitHub release 498829674 (v1.6.0-beta.7)

- 13 assets uploaded; every live download URL re-fetched and verified
  BYTE-IDENTICAL (13/13 OK / 0 FAIL).

## D. Signed fleet deployment (VPS-1 -> VPS-2 -> VPS-0)

Per-node: pre-update backup (.env+binary+updater+state+release.pub) ->
updater refreshed from the live release (sha256-pinned cdd9eb7a…) ->
signed update (Ed25519 manifest + sha256 + strict SemVer anti-rollback,
verified against the on-node trust anchor) -> verification.

| Node | backup dir | result |
|---|---|---|
| VPS-1 (node, F-Node 75239) | /root/pre-beta7-backup-20261226T203109Z | committed 1.6.0-beta.7, unit active, hello parity banner, bin sha256 == kit amd64, LKG sidecars live (lkg.ver=1.6.0-beta.6) |
| VPS-2 (node) | /root/pre-beta7-backup-20261226T203118Z | committed 1.6.0-beta.7, unit active, hello parity, digest == kit, LKG live |
| VPS-0 (controller+node) | /root/pre-beta7-backup-20261226T203129Z | committed 1.6.0-beta.7, unit active, hello parity, digest == kit, LKG live |

Post-deploy: registry revision 455→456, 3/3 members v1.6.0-beta.7
healthy+reachable with fresh heartbeats; signed discovery live
(net-cab5e1b2, canonical master_api, node_count 3, signature + admin_pub
present, lease fresh ~5 days); external hello 200 ×3
(speedtest.lumajangnetworks.my.id, kudus.an-group.my.id,
speedtest.yapsidarussalam.or.id).

The N1 CRITICAL remote-crash fix is now LIVE on the whole fleet.

## E. v1.6.0-beta.8 ceremony (same session, after CI green on the exact SHA)

- Commit `39116b74b1b14f20839dbf129df89ec7a29dce02` == tag `v1.6.0-beta.8`;
  CI run #52012796383: attempt 1 failed ONLY on the two tag-dependent T6p
  rows (the tag did not exist yet — the recorded beta.6/beta.7 precedent);
  the tag was pushed pointing at this exact SHA and attempt 2 is GREEN
  (build-test + scale-lab success; the T6p pins verified against the real
  tag).
- Kit built+signed on VPS-0 (signer #6; a first build attempt was
  clobbered by an accidentally-concurrent second build — detected via the
  0-byte SHA256SUMS, cleaned and rebuilt ONCE cleanly; KIT COMPLETE,
  EXIT=0).
- Chunked transfer (25 chunks, retry-hardened against the VPS-0 uplink
  flaps this session): archive sha256
  7f4e542a52245f2082effc051c5cddb2a08ed8fe5c91da395951a56cab9d7df1
  verified; per-file SHA256SUMS 10/10 OK.
- **GitHub release 498923720** (v1.6.0-beta.8): 13 assets; every live URL
  re-fetched and byte-identical (13/13). amd64 aa6128a3…, arm64 e2c36cad…,
  updater 5fc0e317…, anchor b1c483c6… (#6 unchanged).
- Fleet deployed VPS-1 → VPS-2 → VPS-0 (per-node backups
  pre-beta8-backup-20261226T2226{58,07,15}Z; updater digest-pinned
  5fc0e317…): all three nodes `committed 1.6.0-beta.8`, on-disk digest ==
  kit amd64, LKG sidecars live (rollback point beta.7), hello parity ×3.
- Post-deploy: registry revision 468, 3/3 members beta.8 reachable with
  fresh heartbeats; signed discovery live (node_count 3, canonical
  master_api, fresh lease); external hello 200 ×3.
- **LIVE security-fix verification:** unsigned GET /swarm/v1/admin/tasks/
  {id} on the production node now answers HTTP 401 "signed status query
  required (X-Status-Query)" (the S1 fix proven in production). The S4
  limiter at production defaults intentionally absorbs ≤300-burst /
  ≤10/s-sustained per IP (live sequential 380-request and parallel
  368-request bursts both stayed under the engagement threshold — designed
  behavior; the mechanism itself is regression-proven with a pinned budget
  and the CI scale-lab is green with the limiter live).
- Honest session observation: the VPS-0 uplink flapped repeatedly during
  the ceremony window (the V42-class dynamic-ISP flakiness; healthy at
  every deployment step, unreachable from all vantages at session close —
  worker nodes keep serving by design; if it persists it is the known
  operator item V43-dns-01/dynamic-IP class).
