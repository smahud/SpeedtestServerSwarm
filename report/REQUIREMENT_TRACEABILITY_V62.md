# REQUIREMENT TRACEABILITY — V62 (2026-12-31)

Session: V62 — WireGuard intelligent relay + security hardening + lifecycle independence + WG scale matrix (master prompt V62 Parts 7–11, 17).
Baseline: feature/native-wireguard-v61 @ 36da1ea (CI green 52832844928). Report: [2026-12-31-v62-wireguard-intelligent-relay-execution.md](2026-12-31-v62-wireguard-intelligent-relay-execution.md).

## Mandate rows

| # | Requirement | Implementation | Evidence | Status |
|---|---|---|---|---|
| V62-1 | Part 4 branch reconciliation | branch audit; V61 evidence deletion REVERSED (restored from main 155db3b); v23/v35/v36/v53 verified 0 unique commits | git history of this merge | VERIFIED |
| V62-2 | Part 8 relay: RTT-based intelligent selection | relayselect.go: Path RTT = RTT(A,R)+RTT(R,B) scoring (in-tunnel RPC EWMA + relay-advertised views), eligibility (reachability/saturation), hysteresis, per-destination | TestRelaySelectionPrefersMeasuredRTT | PASS_LAB |
| V62-3 | Part 8: any eligible member relays; controller not mandatory | RelayCapable default-on for all roles (STS_WG_RELAY=0 opt-out); member WgRelay advertised on all enrollment paths | TestRelayFailoverAndReplacement (plain-member relays; controller-never) | PASS_LAB |
| V62-4 | Part 8: relay failover + replacement | relay-dead detection via the relay peer's failSince (seconds); excluded-candidate reselection; bounded retry | TestRelayFailoverAndReplacement | PASS_LAB |
| V62-5 | Part 8: automatic return to P2P | direct reprobe with backoff 75s→10min; engine-roaming restore; wg_peer_direct_restored | tunnel_test + relayselect_test | PASS_LAB |
| V62-6 | Part 8: loop prevention / single hop | relay refuses route-string destinations; epLookupForRelay filters routes | relay.go forward() | PASS_LAB |
| V62-7 | Part 8: authenticated app-level path probes | RTT measured on the in-tunnel RPC itself (never ICMP) | wgtunnel.go TunnelCall + warmColdPeers | PASS_LAB |
| V62-8 | WG-SEC-01 signed key binding | versioned "wg1" attestation (heartbeat At nonce / enroll challenge nonce); controller verify before record; substitution dropped+counted; rotation accepted; floor 1.6.0-beta.10 prerelease-aware | TestWGAttestVerify, TestWGAttestVersionFloor | PASS_LAB |
| V62-9 | WG-SEC-02 relay authentication | WGR2 frames: HMAC-SHA256 per-member controller-issued relay key (wg_rkey, signed-snapshot distribution); claims-until-verified | classify_test tamper cases | PASS_LAB |
| V62-10 | WG-SEC-03 cache integrity | verification (HMAC+ts+nonce ring) BEFORE any cache update/forward/engine handoff — structural fix | TestRelayFrameReplayAndSpoof | PASS_LAB |
| V62-11 | WG-SEC-04 resource protection | per-source 600/min + global 4800/min budgets; bounded caches/logs; relay load advertised for selection | relay.go | PASS_LAB |
| V62-12 | WG-SEC-05 observability exposure | no key material on any status surface; attest rejections as counts on the operator-bearer admin route | api.go handleAdminWireguard | PASS_LAB |
| V62-13 | Part 10 shared UDP 8080 | classifier before gate in ServeUDP; Suspend keeps UDP bound for overlay; Ookla lane silent; B6 TCP untouched; pinned tests green | TestOverlaySurvivesServingSuspension + native suite | PASS_LAB |
| V62-14 | Part 10 independent lifecycle | overlay runs through serving-gate closures and start-suspension; socket detach only on real close | mux.go/udploss.go | PASS_LAB |
| V62-15 | Part 11 scale baseline (WG off) | unchanged protocol + thresholds; run.sh order preserved | run.sh + CI | PASS (CI authoritative) |
| V62-16 | Part 11 WG scale 3/10/50/100 | driver -wg-overlay + overlay convergence as ADDITIONAL target (120s, >=50% handshakes); run.sh matrix; CI wiring | local 3/10/50 ALL TARGETS MET; 100 BLOCKED_TEST_VANTAGE (sandbox 2-CPU thread cap) → CI | PASS_LAB (3/10/50) / CI (100) |
| V62-17 | Part 11 scenarios (relay failure / direct recovery / concurrent) | relay failure+replacement, direct recovery, P2P return covered by the dedicated suite; concurrent measurement = the A/B throughput phases (CPU <=5% unchanged) | wgtunnel tests + lab | PASS_LAB |
| V62-18 | Part 12 infrastructure preservation | no contract/discovery/installer changes; dsr-lab untouched; V61 evidence restored | diff of this merge | VERIFIED |
| V62-19 | Part 13 DL baseline protection | V61 evidence + dsr-lab intact; the edge blocker (Q-V61-1) remains the DL_PASS_REAL external limit | git + report | VERIFIED |

## Merge gates (Part 17)

M01 ✓ · M02..M09 PASS_LAB · M10 PASS_LAB · M11 CI-run (100-node WG row) · M12 PASS_LAB · M13 PASS_LAB · M14 untouched-PASS · M15 adversarial+self review (operator review open) · M16 PASS (CI 52861451648 branch f33ff5a 3/3 SUCCESS setelah dua perbaikan akar) · M17 PASS (merge main 5cf7905 + CI main SHA eksak + tag v1.6.0-beta.10).

## Session-2 rows (2026-12-31, release+deploy+validation)

| # | Requirement | Implementation | Evidence | Status |
|---|---|---|---|---|
| V62-20 | Part 11 M11 (CI 100-node WG) — HONEST CORRECTION | run.sh `exit $rc` made the WG matrix dead code (every prior "scale-lab success" ran baseline only, wg_overlay:false); fixed at 56f4ac9; CI run 52879585117 executed WG 3/10/50/100 — 100-node overlay conv 13.8s frac 0.98 ALL TARGETS MET | report/2026-12-31-scale-wg-*.json (CI-authoritative) + CI log | **PASS (asli)** |
| V62-21 | Part 18 signed release vehicle beta.10 | kit from tag d82cdcd built on VPS-0 (double-build determinism, Ed25519 manifests round-trip, tamper-negative REFUSED, launcher pins); GitHub release 504779434; 13/13 assets re-fetched byte-identical from external vantage | evidence/v62-release-beta10/README.md §A | PASS_REAL |
| V62-22 | Part 18 active-fleet deployment from main | rolling VPS-1→VPS-2→VPS-0, per-node backup→manifest render→auto-update (transactional, probe, commit, LKG beta.9); 3/3 committed beta.10, bin == kit digest, hello parity | evidence §B | PASS_REAL |
| V62-23 | Part 19 WG real-fleet acceptance | 3/3 engines live (tunnel IPs 100.100.0.1/.2/.3); controller peers direct+connected fresh handshakes; VPS1↔VPS2 pair empirically captured (32B keepalive + data frames); rpc_served 124 growing; relay authorized=3 forwarded=0; attest rejections none | evidence §C (vps0-wg-final.json, vps1-evidence.txt) | PASS_REAL |
| V62-24 | Part 15/16 external official-client validation | official CLI 1.3.0.102 from external sandbox, official server selection: 75239 PASS (693MB DL/172.5MB UL), 16143 PASS (942.9MB DL/114.7MB UL), result IDs recorded; sessions SOLO | evidence §D (cli-75239.json, cli-16143.json) | PASS (solo basis) |
| V62-25 | Part 13 DL real-fleet reproduction path | edge-constraint matrix completed with NEW finding: VPS-1 egress uRPF (spoofed SYNs egress VPS-1, 0 arrive at VPS-0 observer); no viable DSR target/worker pair on current 3-node fleet | evidence §E | BLOCKED_EXTERNAL (prasyarat: VPSxxx-class host) |
| V62-26 | Part 4 branch reconciliation (g3/web-handoff-307, new) | audited: 8 pre-V62 commits, web-lane 307 hooks dormant, LAB-only, explicit operator gate (fleet enable forbidden); NOT merged; WS-fragment Edge fix (adfe6b2) cherry-pick candidate | git + branch docs | VERIFIED (held at operator gate) |
| V62-27 | G4 regression discipline | CI run 52881612265 failure = test-side flake (code-identical to green run; local 5/5 pass); root-caused and fixed at cae2636 (state assert moved after re-enroll loop); CI re-run triggered | internal/swarm/v7b_locator_test.go | PASS (fixed at root) |
| V62-28 | G4 regression discipline (dsr-lab) | run 52884772616 (docs-only commit) v53-dsr-lab FAIL = C01 loss-coherence single-combination outlier 13,7% vs band 2,42% (C12/C02/C012 semua ~0,42% di run yang sama; kode identik dgn 4 run hijau sebelumnya); re-run job yang sama 3/3 SUCCESS — kelas flake runner, bukan regresi (kelas yang sama dgn temuan sesi-1) | CI runs 52884772616 + rerun | PASS (flake confirmed by re-run) |

## Standing gates (end of session-2)

G1 PASS · G2 PASS · G3 FAIL (external edge matrix — fully characterized: VPS-1 edge RST-kill inbound + uRPF egress [NEW]; VPS-0 conntrack rewrite; only Proxmox VPS-2 egress-strong) · G4 PASS · G5 RC beta.10 SIGNED+PUBLISHED+DEPLOYED 3/3 · G6 NOT_VERIFIED. BETA_READY NO. PRODUCTION_BETA_READY NO (DL/UL_PASS_REAL blocked external — prasyarat VPSxxx-class worker).
