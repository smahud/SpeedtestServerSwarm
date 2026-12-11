# V14 — Final Implementation & Deployment Report (2026-12-12)

Session mandate: [MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md](../docs/context/MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md)
(operator instruction, delivered 2026-12-12). Starting state: `main` @ `e8a6c32`
(CI run 48819245197 green). This report records the repository work, the signed
release, the VPS-0/VPS-1 production rollout, and the mandatory end-to-end
acceptance campaign (Tests A–G), with the explicit final verdict at the end.

All official-client evidence below was produced with the unmodified official
Ookla CLI **1.2.0.84 (ea6b6773cf)**, sha256-pinned
(`31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`),
non-publishing (`persisted=false` verified on every run). Client origin: the
audit sandbox (Alibaba egress; NAT-egress `45.126.249.249` as seen by the
servers — the provider NAT is documented below).

## 1. Repository work (mandate §7)

| Item | Commit | Result |
|---|---|---|
| V14 mandate + ToS policy records + canonical topology doc + F-13-02/F-13-03 corrections + branch reconciliation | `db269f7` | pushed; 16 stale branches audited; unique content ported to main; PRs #12/#13 closed as superseded |
| Battery-e2e flake fix (CI run 48838245985: blind 400 ms sleep vs unbounded self-signed-cert keygen) | `cbb3dcb` | bounded dial-retry readiness wait; CI green (48864993844) |
| Launcher CORE_SHA256 re-pin (stale after 22a5ae9; caught by build-release.sh's own guard) | `1fcaeec` | release-pin.sh re-run; CI green (48866395389) |
| Four live-rollout defects fixed (updater %s placeholder; arch-specific manifest URL in installer; legacy unbound-consent migration refusal; getty@template preflight misclassification) | `9ad3d1b` | U9 lab case + 2 consent regression tests added; installer lab ALL PASS; full local suite + race green |

Branch audit (full table in
[2026-12-12-v14-branch-reconciliation.md](2026-12-12-v14-branch-reconciliation.md)):
12 branches content-merged or superseded, the `p0/consent-and-membership-2026-12-10`
divergent consent design REJECTED for merge with its unique operator sign-off
records preserved on main (`docs/policy/`). Remote branches deleted at session
end; only `main` remains (operator rule).

## 2. Signed release v1.5.0-beta.1 (P0 baseline)

- Cut from green `1fcaeec` ON VPS-0 (the release signer never left the host;
  signer public half verified against `templates/release.pub`, keypair #5,
  DER SHA-256 `f60952f14d42b5eecc9183c4d6a4462cd4f6293e78bf1bb6abacae396fe8c727`).
- Determinism (double build per arch, byte-identical), per-arch Ed25519
  manifests, tamper-negative, launcher pins and anchor cross-checks all pass.
- Published as GitHub prerelease `v1.5.0-beta.1` (release id 478801281) with
  the full 13-asset kit; all asset URLs fetched back and digest-matched
  (the beta.2 incident class re-verified).
- Binaries: `speedtestserver-linux-amd64`
  `39301d5f00c79717d46f711877a1f2615cec7c2cb6a09c2547aceabb6b9da408`,
  `-arm64` `ffaad528da92e7234286e8bd7429b507d130347e1854c0df5eda69ccf074245b`.

## 3. VPS-0 production rollout (controller+node, P0)

Method: signed updater → installer `--migrate-existing` (operator decision
`SSC-DEC-2026-12-10`), full backup first
(`/root/backup-v14-20261212/`: .env, properties, unit, beta.3 binary, state).

Findings and actions (all documented, all with rollback records):

1. **Stale trust anchor (live defect)**: the installed `trust/release.pub`
   was still keypair #4 (the beta.3 keypair rotation never reached this
   host because its Dec-6/7 deployment was a manual binary swap). Refreshed
   from two verified channels (release asset + tag URL, sha-matched, equal
   to the built kit) after backing up the old anchor.
2. **Consent migration refused (live defect, fixed at `9ad3d1b`)**: the
   legacy tos-2026-11-29 record carries no network binding;
   `AcceptOperatorApproved` refused ("bound to network ; refusing to
   re-target"). Host-side: the legacy record was preserved
   (`consent.json.legacy-tos-2026-11-29`) and the operator-approved record
   written. Source fix + regression tests landed in the same session.
3. Updater rolled back cleanly on its own failed probe (the v1.5.0 daemon
   refuses to run controller+node without current consent — correct
   fail-closed behavior, exit 78).
4. Final state: `STATUS=CONTROLLER_PLUS_NODE`, v1.5.0-beta.1,
   NodeID `n-878cd6ff2a32e6a8b76c0e269f057335` (preserved), consent
   `tos-2026-12-10` (source `SSC-DEC-2026-12-10`), root-owned privileged
   executor installed and answering, NodeActive=1, one member record.
5. **TLS locator hardening (§5.3 gap closed)**: Let's Encrypt cert for
   `controller.lumajangnetworks.my.id` (DNS-only A → 125.164.211.195, the
   VPS-0 NAT public address; DNS-01 via the operator's Cloudflare zone),
   installed at `/etc/speedtestserver/tls/`, TLS mux enabled on 8080
   (NetGauge + TLS + HTTP parity). Locator announced: rev 3→5, primary
   `https://controller.lumajangnetworks.my.id:8080`, fallback
   `http://speedtest.yapsidarussalam.or.id:8080`. VPS-1 adopted it
   (durable `master_locator.json`, locator_rev 5) and heartbeats over TLS.
   Cert valid to 2027-03-11 (renewal procedure recorded below).
6. **Guest Discovery completed**: the live Worker
   `https://speedtestserver-guest.lumajangnetworks.workers.dev` registered
   via the authenticated route (`{"approve":[...]}`, locator_rev 5) and now
   serves the controller-signed discovery with the NEW https locator (origin
   rollover verified). Discovery payload carries `guest_locators`.
7. Distribution role swap: the V8-era `STS_DISTRIBUTOR_*` keys were REMOVED
   from VPS-0's .env (the official endpoint VPS-1 is now the single ingress;
   this also prevents ingress→ingress relay loops). VPS-0's native plane
   remains the backend worker.
8. Known environmental limit (recorded): the controller's self-reachability
   probe shows `reachable:false` because its uplink NAT does not support
   hairpin connections to its own public address. Same class as V13's note;
   not fixable from inside the NAT.

## 4. VPS-1 production rollout (official Ookla F-node, P0 member)

Method (safe-deployment per mandate §9.3): full backup
(`/root/backup-pre-p0-20261212/`), asset pre-staging (release binary +
manifest + anchor verified on-host BEFORE stopping anything — minimised
downtime), state-dir migration preserving identity, installer
`--migrate-existing` with node-layout flags, then post-install config.

1. **Identity preservation**: the deployed v1.x-era daemon kept a
   base64 ed25519 seed in `state.json` (a pre-open-source lineage — the
   format exists in no repo history). The seed was verified on-host to
   reproduce the deployed legacy NodeID `n-6e25d1cba2f9e223` exactly
   (pub[:8] fingerprint match), then materialized as `identity.json`
   (`{"priv": seed||pub}`, 0600). Under the swarm daemon the same key
   material enrolls under its canonical fingerprint
   **`n-41c463c2d06460e7cff251881742b4fa`** (the legacy 8-byte-truncated ID
   form is not enrollable by design — the controller rejects non-fingerprint
   IDs). Identity CONTINUITY is by key material; the ID string necessarily
   took its canonical form.
2. **Incompatible legacy state (live defect, handled)**: the old daemon's
   shutdown hook wrote a legacy-format `registry.json` (`{"members":[]}` —
   object, vs the agent's `[]swarm.Member`), which hard-fails the v1.5
   agent ("corrupt"). Quarantined as `registry.json.legacy-standalone`;
   the fresh peer cache is learned from the controller. (The class only
   affects hosts migrating from that private lineage.)
3. `STATUS=ENROLLED` (verified same-invocation): heartbeats + gossip active,
   `registry_members:2`, executor OK, consent tos-2026-12-10.
4. **Official identity preserved**: Ookla server **ID 75239 "LUMAJANG
   NETWORKS"** (verified in the live server list used by the official CLI),
   host `speedtest.lumajangnetworks.my.id:8080` → 45.126.249.250,
   `*.lumajangnetworks.my.id` LE certificate loaded (valid to 2027-01-08;
   TLS pair ownership fixed for the service user), NetGauge HI→HELLO,
   HTTPS and HTTP surfaces verified from outside, ports 5060+8080 TCP/UDP.
5. Node inventory recorded (Lumajang / Jawa Timur / Indonesia;
   NodeAddress "undisclosed" — exact address is protected inventory).
6. **Distribution ingress enabled at the official endpoint**:
   `STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080` (VPS-0 measured
   healthy by the real capacity probe: ~79–86 Mbps, RTT ~58–60 ms),
   local weight 1. The hybrid-era `edgeHandoffUrl` (dead lane to the old
   CF worker payload experiment; FROZEN by decision and prohibited by
   mandate §2.4) was removed from the properties.
7. Pre-existing `nperf-server` (8081/8443) was explicitly allowed
   (`--dedicated-allow`) as an operator decision item — flagged for the
   operator to relocate or formally exempt (dedicated-host ToS §1).

## 5. Acceptance campaign (mandate §10, Tests A–G)

Configuration under test: VPS-1 ingress distributor (control/loss local;
measure-class connections weighted-RR local+vps0), VPS-0 native engine as
remote backend. Client: the sandbox official CLI against server ID 75239
(real DNS) unless labeled otherwise. NIC attribution is computed from
per-node `eth0` counters around each run (V9-A3-style independent
measurement): for each run, client DL D = VPS1.txΔ − VPS0.rxΔ, client UL
U = VPS1.rxΔ − VPS0.txΔ, VPS-0 DL share = VPS0.txΔ/D, VPS-0 UL share =
VPS0.rxΔ/U.

### Test A — official server integrity: **PASS**
CLI selected 75239 from the live list (`server: id 75239, host
speedtest.lumajangnetworks.my.id:8080, name LUMAJANG NETWORKS, ip
45.126.249.250`); NetGauge/TLS/HTTP/UDP surfaces verified; EXIT=0,
persisted=false (run A: DL 421.6 Mbps / UL 126.1 Mbps / ping 64.2 ms /
loss 0.403%).

### Test B — single-node baseline (distribution off): **PASS (evidence recorded)**
| Run | DL Mbps | UL Mbps | ping ms | loss % |
|---|---|---|---|---|
| B1 | 449.5 | 160.3 | 65.4 | 0.376 |
| B2 | 465.8 | 137.5 | 63.1 | 0.388 |
| B3 | 425.1 | 120.2 | 65.4 | 0.763 |

Median DL 449.5 / UL 137.5. Client egress is the practical DL ceiling
(~450–465 Mbps).

### Test C — two-node actual payload distribution: **PASS**
Every run EXIT=0, persisted=false; 108 measurement connections split 54/54
local/remote (perfect round-robin); per-run NIC-verified splits:

| Run | DL Mbps | UL Mbps | loss % | VPS0 DL share | VPS0 UL share |
|---|---|---|---|---|---|
| C1 | 424.4 | 142.0 | 0.370 | 40.0% | 60.0% |
| C2 | 403.9 | 152.0 | 0.413 | 43.4% | 53.4% |
| C3 | 438.5 | 117.5 | 0.420 | 42.2% | 75.6% |

Threshold (≥20% per node per direction, repeated): EXCEEDED on every run
(worst local share 24.0% UL; worst VPS-0 share 40.0% DL). Raw artifacts:
`runs/C-distributed-{1,2,3}.json` + `.vps` snapshots (session deliverables).

### Test D — no-relay verification: **NOT MET — physically impossible on the current fleet (NO-GO, evidenced)**
Measured honestly: VPS-1's NIC tx carries **100% of client DL** (D plus the
relayed-UL leg; e.g. C1: VPS1 txΔ 719.5 MB vs client DL 552.1 MB) and VPS-0's
contributed DL transits VPS-1 (VPS0 txΔ 207–230 MB/run → VPS1 rxΔ). This is
the CONTRACT §0.6 ingress-relay INTERMEDIATE, not the §0.7 final. The
mandate's no-relay acceptance CANNOT be met on this infrastructure, proven by
live network facts gathered this session:

- VPS-0 has NO public IP on its NIC (RFC1918 172.16.103.103/23 behind a NAT
  router; public 125.164.211.195 via port-forward) → it is structurally
  unable to emit or receive foreign-IP packets; no BGP/anycast/L2 sharing.
- VPS-1's /29 is provider-fronted: every inbound client connection arrives
  source-NATed as 45.126.249.249 (verified live) → DSR/LVS-DR and any
  MAC/IP-level steering is impossible behind the provider's proxy NAT.
- The official client pins ONE endpoint for the whole session (diversion-lab
  3/3 + V8/V9 live evidence) → any byte served by the other node must
  either transit the pinned node (relay) or spoof its source (prohibited
  by mandate §4.2 and blocked by both providers' NAT).
- No provider anycast/L4-VIP product exists for this fleet (audited
  2026-11-27; the current NAT topologies reconfirm it).
- Cloudflare carries no payload: the deployed Worker serves discovery-only
  lanes (GET /discovery, POST /publish, GET /healthz — verified), and the
  dead hybrid `edgeHandoffUrl` was removed from the live properties.

The validated no-transit mechanism remains the C-1 ECMP/anycast lab
(CI-green `v9-lab`, V9-A1..A7 PASS_LAB at run 47855170573). Achieving
§0.7 needs an operator infrastructure decision: (a) provider(s) offering
anycast/ECMP VIP or BGP for the fleet, (b) same-L2 provider fleet with
authorized DSR (half-duplex at best), or (c) provider L4 LB with client-IP
preservation. Per mandate §4.3 this is documented, not worked around.

### Test E — performance comparison: **NO MEASURABLE DL GAIN (client-bound); UL within variance**
Baseline median DL 449.5 vs distributed median ~424 (−6%, within the
baseline's own 425–466 spread); UL 137.5 vs 142 (+3%, within variance).
The sandbox client's ~450 Mbps egress is the binding ceiling, so added
server capacity cannot show in DL through this client (mandate §10-E warns
about exactly this). No material degradation from the distribution layer.

### Test F — failure and recovery: **PASS**
VPS-0 stopped (controller + backend down): VPS-1 continued serving official
traffic at normal throughput (DL 441.1 / 459.2 Mbps) with the dead backend
excluded and local fallback. VPS-0 restarted: both members `healthy` again,
backend probe healthy (85.2 Mbps), and the next distributed run resumed
multi-node serving (DL 42.0% / UL 52.6% from VPS-0). Elevated packet-loss
readings during this phase (5–36%) were isolated by a control run with the
distributor OFF (same elevation) — an environmental/back-to-back artifact
of the client path at that hour, not a distribution defect (documented in
the parent repo's testing guide).

### Test G — repeated official CLI validation: **PASS**
Nine official sessions across configurations (3 baseline, 3 distributed,
failure run, post-recovery run, final hardened run) plus 2 operator-instructed
hosts-override runs (server IDs 66281 / 61853 pinned to 45.126.249.250 in an
isolated namespace; LAB-labeled — third-party IDs used only as selection
aliases for our own endpoint, never attributed to those servers, never
published). All EXIT=0, persisted=false, per-node attribution recorded for
every distributed run (final hardened run: DL split 44.0/56.0, UL split
56.3/43.7).

## 6. Live fleet state at session end

| Host | Role | Version | State |
|---|---|---|---|
| VPS-0 (125.164.211.195 via NAT) | controller+node | 1.5.0-beta.1 | healthy, NodeActive=1, executor live, TLS locator (LE cert to 2027-03-11), native plane serves distribution payload as backend |
| VPS-1 (45.126.249.250) | node (official Ookla ID 75239) | 1.5.0-beta.1 | healthy, enrolled (n-41c463c2d06460e7cff251881742b4fa), executor live, ingress distributor (vps0 backend), official surfaces intact |
| Guest Worker | discovery-only | v3 | TRUST_PUB pinned, serves the rev-5 https locator |
| Swarm | net-cab5e1b2 | — | 2 members, heartbeats over TLS, locator_rev 5 |

## 7. Operator follow-ups (recorded, not blockers to this report)

1. V9-A8 real-transport pilot decision (anycast/ECMP/L4 — see Test D).
2. TLS cert renewal: `controller.lumajangnetworks.my.id` valid to
   2027-03-11 (renew from any host with the Cloudflare token via DNS-01;
   credentials never placed on any VPS or in the repo, per policy). VPS-1's
   official cert valid to 2027-01-08; a renewed pair is already staged in
   `/var/lib/speedtestserver-node/certs/` (rotate before expiry).
3. `nperf-server` on VPS-1: relocate or formally exempt (ToS §1).
4. SSH brute-force noise on VPS-1 (all sources appear as 45.126.249.249
   through the provider NAT) — consider key-only + fail2ban.
5. The four live defects fixed at `9ad3d1b` ship in the NEXT release; the
   deployed hosts' configs were hand-corrected to arch-specific manifest
   URLs this session (documented in §3/§4).
6. `reachable:false` on the controller's self-record (NAT hairpin limit).

## 8. Final verdict (mandate §12)

- Repository: clean, only `main`, tags/releases preserved, CI green on the
  final SHA, no uncommitted changes — **PASS**
- Signed release v1.5.0-beta.1 published + URL-verified — **PASS**
- VPS-0 deployed (controller + active worker + discovery + admin channel) — **PASS**
- VPS-1 deployed (official F-node ID 75239 intact + active worker + swarm
  member + distribution ingress) — **PASS**
- Swarm coordination (membership, heartbeats, TLS locator, guest discovery,
  self-healing after outage) — **PASS**
- Same-session official-client payload distribution across both nodes, both
  directions, repeated (Tests A/C/F/G) — **PASS (connection-level, the
  CONTRACT §0.6 sanctioned INTERMEDIATE)**
- **No-relay final architecture (mandate §3.4/§3.5, CONTRACT §0.7) —
  NOT SATISFIED and proven impossible on the current NAT-fronted fleet
  (Test D NO-GO with evidence).** The ECMP lab is the validated mechanism;
  the operator's routing-layer decision (§5 above) is the remaining gate.

**Overall: FAIL as the final acceptance objective is defined in §1/§3 of the
mandate** — the payload of a single official session IS distributed across
VPS-1 and VPS-0 (both directions, every run), but VPS-0's share transits
VPS-1, which the mandate explicitly prohibits as the final architecture.
This is an infrastructure limitation (both hosts behind provider NAT, no
routing control), not an unexplored engineering avenue; it is documented
with live evidence, and the sanctioned intermediate is deployed live with
honest labeling. No result was falsified and no relay was silently
presented as the final architecture.
