# V66 — WGR3 Security Closure (Part 12)

**Workstream:** V66 Part 12 (native WireGuard WGR3 closure)
**Preserved from V65 (verified in-tree):** ed25519 relay origin authentication, separate persistent relay key, signed public-key attestation ("wg2" binder), anti-replay nonce ring, copy-on-write lock-free snapshot in demux, the deadlock correction (snapshot map, NOT peerManager callback), shared UDP 8080, direct P2P preference, coordination-only relay.

---

## 12.1 WGR2 downgrade protection + retirement plan — CLOSED

**Mechanism:** the controller-signed member record is the capability state. Retirement floor `wgr2RelayKeyFloor = "1.6.0-beta.11"` (`internal/control/api.go`):

- heartbeat path: a member at/above the floor no longer receives a controller-issued WGR2 relay key, and an EXISTING key is STRIPPED from its record (`WgRelayKey = ""`, epoch bumped);
- enroll path: key inheritance/issuance only below the floor;
- below-floor members (rolling-upgrade window) keep their key — mixed-version relay keeps working in BOTH directions until the fleet crosses the floor;
- peers re-reconcile from the signed snapshot: the retired key vanishes from their WGR2 verification maps, so a later WGR2 frame from that member (downgrade or forgery — it can no longer legitimately produce one) fails everywhere.

**Downgrade resistance test:** `TestWGR2RejectedAfterRetirement` — a retired member (sign key present, shared relay key absent) has its WGR2 frame REJECTED while its WGR3 frame is still delivered. `TestWGR2AcceptedDuringRollingUpgrade` — the both-keys window accepts WGR2. `TestWGR2RelayKeyRetirementFloor` — the controller strips the key at-floor and keeps it below-floor (heartbeat carries valid `WgPub` + `WgAttest`).

**What was NOT removed:** the relay coordination function itself — only the obsolete shared-secret authentication path rolls out.

## 12.2 Mixed-version relay compatibility — VERIFIED

Origin/relay/destination compatibility is driven by each hop's OWN snapshot of the controller-signed records: a frame is WGR3-verified only where the receiver holds the origin's sign key, and WGR2-verified only where the receiver holds the origin's (not-yet-retired) shared key. The rolling window is tested in both directions (12.1 tests). Rollback (floor retreat) is a controller policy change; no integrity loss occurs mid-roll because both formats verify independently.

## 12.3 Network identity binding — CLOSED (adversarial)

New tests this session (`internal/wgtunnel/wgr3_test.go`):

| Adversarial case | Test | Result |
|---|---|---|
| Wrong network (a legitimately-attested member of ANOTHER network sends a correctly-signed frame) | `TestWGR3CrossNetworkIsolation` | rejected — acceptance is bound to the RECEIVING network's controller-signed snapshot, never to key validity alone; the same sender still verifies inside its own network (sanity leg) |
| Revoked member (key removed at the next snapshot swap; NEW nonce so the replay ring is not the rejector) | `TestWGR3RejectedAfterMembershipRevocation` | rejected + drop counter advances |
| Wrong signer key / forgery | `TestWGR3PipelineRejectsWrongSignerKey` (V65, retained) | rejected |
| Replay | `TestWGR3PipelineRejectsReplay` (V65, retained) | rejected by the nonce ring |
| Stale key / key substitution | covered by the snapshot swap semantics (revocation case) + wrong-signer case: a substituted key either fails verification (not the recorded key) or vanishes from the map (revocation) | rejected |

## 12.4 Intelligent relay — VERIFIED (existing mechanisms, evidence mapped)

- **RTT both legs:** RTT(A,R) is the EWMA over successful authenticated in-tunnel RPCs (`ObserveRTT`); RTT(R,B) comes from the peer's signed-fresh relay view fetched over the same authenticated tunnel (`refreshRelayViews` → `decodeRelayView` with `issued_at` freshness; NO plain-HTTP fallback). Selection scores Path RTT = RTT(A,R) + RTT(R,B) with honest `rttUnknownPen` for unmeasured legs.
- **Any eligible member:** relay candidates are exactly the snapshot members with relay capability; direct P2P preferred, relay on failover.
- **Tests:** `TestRelaySelectionPrefersMeasuredRTT` (path-scored pick + saturation disqualification), `TestRelayFailoverAndReplacement` (relay loss → next eligible member), `TestTunnelRelayFallback` / `TestTunnelWGR3RelayFallback` (data-plane continuity through relay under WGR2/WGR3).

## 12.5 Coordination-only evidence — CLOSED

- **In-tunnel allow surface:** the tunnel RPC serves the daemon's control mux only; the in-tunnel ROUTER enforces the coordination plane by construction: destination must equal THIS node's tunnel IP AND the UDP port must be the coordination port — everything else is dropped with observable counters (`TestTunnelRouterRefusesNonCoordinationPayload`: public-IP destination dropped; non-coordination port dropped; garbage dropped; coordination packet consumed).
- **Counters (operator-visible in Status):** relay forwarded/dropped/cache/auth, transport WG-in/STUN-in/relay-in/sent/send-err/no-socket, RPC served/dropped, in-tun drop.
- **Negative tests:** unknown-signer, wrong-signer, replay, cross-network, revoked-member (all above) — every frame class that is not a verified member frame is dropped and counted.
- **Zero measurement payload in the overlay:** the C-3′ measurement plane (TCP 8080 public, IPVS-steered) never enters the WG overlay; the overlay carries membership decisions, relay views, liveness probes and telemetry only (Part 17 exclusion list respected — WG datagrams are never counted as measurement contribution).

## Fleet posture (unchanged, honest)

All WGR3 closure work is in-tree and lab-proven; fleet PASS_REAL awaits the next signed release vehicle and operator-gated rolling deployment (Part 15 preconditions: full regression on the release SHA, backup, state preservation, rollback readiness). No fleet node was touched this session.
