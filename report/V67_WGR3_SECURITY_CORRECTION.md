# V67 WGR3 Security Correction (§7.2)

**Workstream:** V67 §7.2 (mandated correction of the V66 WGR2 retirement)
**Commit:** `c9434dd`

---

## 1. The V66 flaw (restated)

V66 retired a member's WGR2 relay key whenever the heartbeat reported a version ≥ `1.6.0-beta.11`. The mandate's finding: **the version string alone is not proof that WGR3 is active** — a node may report the floor version while its `wg_relayid.json` is missing, corrupt, or not yet loaded. Stripping the WGR2 key from such a member leaves it able to sign NOTHING (its WGR2 HMAC key is gone, it has no verified relay-SIGN key), silently breaking the overlay for that member instead of protecting it — and losing mixed-version compatibility "secara tidak sengaja".

## 2. The V67 correction

Retirement now requires the member to be **WGR3-READY**:

```go
func wgr3Ready(version, relaySignPub string) bool {
    return wgr2Retired(version) && validWgRelaySignPub(relaySignPub)
}
```

where the `relaySignPub` passed in is ONLY what survived the "wg2" identity-key attestation gate (NodeID + wg_pub + sign-pub + STUN endpoint + nonce, signed by the member's identity key — a substituted or misbound key is dropped and counted before it can reach this path). This satisfies every mandate condition:

- valid WGR3 relay-sign public key (wire shape + attestation) — ✅ the gate;
- attestation succeeded — ✅ verifyWGAttest2 in the same heartbeat;
- key bound to the node's identity — ✅ the binder covers NodeID and the identity-key signature;
- credential stored and usable — ✅ it is in the controller-SIGNED member record that every peer reconciles (peers verify WGR3 frames against exactly this map);
- peers that need the transition can verify the identity — ✅ the signed snapshot carries both the sign pub and (below floor) the WGR2 key during the window.

Heartbeat path: the sign-pub update runs BEFORE the retirement check, so the FIRST heartbeat that carries a valid attested key retires the WGR2 key in the same round (no extra heartbeat of delay). A floor-version member WITHOUT a usable credential KEEPS its WGR2 key, and the deferral is counted per member (`wgr2_retire_deferred` — surfaced on the admin WireGuard route next to `wg_attest_rejected`).

Enrollment path: the same `wgr3Ready` predicate governs both key inheritance on re-join and new-key issuance.

## 3. Mixed-version compatibility (preserved by design)

- Below the floor: nothing changes (WGR2 key issued/inherited/kept).
- At the floor WITH valid WGR3 credentials: WGR2 key retired (the original 12.1 downgrade-resistance goal — a WGR2 frame from this member now fails verification everywhere).
- At the floor WITHOUT valid WGR3 credentials: WGR2 key kept + deferral counted (the member keeps relay capability; the next valid attest completes the retirement).
- Relay capability never claims readiness without the credential it needs: a member's record carries either the WGR2 key (below floor / not-yet-WGR3-ready) or the WGR3 sign key (or both during the window) — never neither-unless-below-floor.

## 4. Tests

`TestWGR2RelayKeyRetirementFloor` (rewritten):
1. below floor (beta.10) → key issued and kept;
2. **at floor WITHOUT sign key → key KEPT + deferral counter advances** (the V67 correction);
3. **at floor WITH a valid attested sign key → key retired in the SAME heartbeat** and the sign key recorded in the member record;
4. the full adversarial set (wrong-signer, replay, revocation, cross-network) from V65/V66 remains green (`TestWGR3Pipeline*`, `TestWGR2RejectedAfterRetirement`, `TestWGR2AcceptedDuringRollingUpgrade`, `TestWGR3RejectedAfterMembershipRevocation`, `TestWGR3CrossNetworkIsolation`).

## 5. WireGuard remains coordination-only

Unchanged: the in-tunnel router refuses non-coordination destinations/ports with observable counters (`TestTunnelRouterRefusesNonCoordinationPayload`); the overlay carries membership decisions, relay views, liveness and telemetry only — never measurement payload (Part 17 exclusion list).
