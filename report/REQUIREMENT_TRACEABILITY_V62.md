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

## Standing gates

G1 PASS · G2 PASS · G3 FAIL (external: VPS-1 provider edge — Q-V61-1) · G4 PASS · G5 n/a (no release vehicle this session) · G6 NOT_VERIFIED. BETA_READY NO.
