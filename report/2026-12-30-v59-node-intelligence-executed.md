# V59 execution report — verified node intelligence + VPS-1 recovery + lifecycle consolidation

**Session:** SSC-V59 (2026-12-30, WIB). **Baseline at start:** `main` =
`a24f81f` (V58 final; verified: no commits after V58, working tree
clean, origin sync). **Mandate:** operator master prompt V59 (addendum
[OPERATOR_DECISION_ADDENDUM_2026-12-30_V59.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-30_V59.md)).
**Discipline held:** read-only fleet operations (zero mutation, zero
official-client launches, zero credential material in-repo); no
gate/floor/locked-doc change; nol perubahan evaluator.
**Final pushed state:** `a8f1c47` (two commits: `1c376c9` implementation
package + `a8f1c47` the Part 5.5 endpoint-change re-verification fix with
its regression test). GitHub Actions on the EXACT SHAs: run
`52719178296` on `1c376c9` — build-test/scale-lab/v53-dsr-lab all
SUCCESS; run `52722183282` on `a8f1c47` — all three jobs SUCCESS
(2026-12-30). Zero retries needed on either run.

## 1. Phase 0 — actual-state recovery + fleet verification (D01/D02)

1. **Repository:** HEAD == V58 baseline `a24f81f` (the prompt's audited
   baseline is CURRENT — no post-V58 work existed to reconcile).
2. **VPS-1 RECOVERY VERIFIED (the mandatory first fleet action):**
   HOST_ONLINE (boot ~08:45 WIB), DAEMON_ONLINE (node + executor-node
   services active), MEMBERSHIP_HEALTHY (controller rev 484: healthy +
   reachable + fresh heartbeat, epoch 66), **NodeID preserved across the
   outage/rejoin** (`n-41c463c2…` — the node-model identity invariant,
   live-proven), PUBLIC_REACHABLE (TCP 8080 `/hello` 200 external, TLS
   Let's Encrypt valid to 2027-03-10), and — the V56 delisting question —
   **Server 75239 RETURNED to the platform config API listing**
   ("LUMAJANG NETWORKS", host_functional=1) together with the host
   recovery. Q-V56-1 RESOLVED (operator console action); Q-V56-2 closed
   observationally (listing returned with the host; labeled OBSERVED —
   authoritative confirmation is Ookla's).
3. **VPS-2 / VPS-0 reconciled:** VPS-2 healthy 8080-only, listing 16143
   "AN . NET" verified; VPS-0 controller serving signed discovery
   (`net-cab5e1b2`, locator_rev 8 — the V44 lease keeper advanced the
   announcement), membership rev 484 with all three members healthy on
   `v1.6.0-beta.8` (fleet digest uniform `aa6128a3…`).
4. **Evidence:** [report/evidence/v59-node-intelligence/](evidence/v59-node-intelligence/)
   (fleet probes + the live node-intel artifact below).

## 2. Phase 1 — VERIFIED NODE INTELLIGENCE IMPLEMENTED (D03)

The V57-audited gap (source code contains ZERO classification logic) is
CLOSED with the minimum-compliant implementation:

1. **`internal/control/nodeclass.go`** — the classification + registration
   verification subsystem:
   - Canonical classes F/STC/H/E with the CLOSED set (pending is a STATE,
     never a fifth class); verification states `verified /
     operator_confirmed / pending / stale / conflict / source_unavailable`.
   - **Platform registration verification engine**: bounded periodic
     (default 30m, bounded failure backoff 4×, ONE serial pass per tick,
     10 s timeout) passive lookup of the FIXED official platform config
     API by each member's enrollment-bound hostname. No arbitrary
     member-supplied URLs (no SSRF surface), **zero queries on the
     heartbeat path**.
   - Lifecycle guarantees from the node model: external-source failure
     NEVER revokes a confirmed class (facts retained, state honest —
     the V56 incident class); listing absence never demotes an
     operator-confirmed F-Node; platform-verified F-Node with a vanished
     listing goes `stale` (class kept); duplicate Server-ID claims and
     declared-vs-platform mismatches are marked `conflict`
     (order-independent end-of-tick scan); STC/H with a live listing
     record promotion evidence without transitioning (operator-only
     promotion); enrollment auto-creates a pending record with a forced
     next-tick verification; leave drops the record (no stale Server-ID
     collisions).
   - **Operator surface (bearer-auth, fail-closed):**
     `GET /swarm/v1/admin/nodes` (merged runtime node-intelligence view
     with the derived, honest `eligibility_basis` — informational only,
     scheduler wiring deliberately deferred per Part 11 until a compliant
     distribution mechanism exists) and `PUT /swarm/v1/admin/classification`
     (declare/clear; validated against the closed class set).
   - Durable via `classifications.json` (fail-visible atomic writes,
     restart-safe). **Zero touch on Member/Enrollment/Heartbeat/
     snapshot structures — signed-surface compatibility preserved by
     construction** (classification never enters gossip).
   - Daemon wiring: controller role starts the engine
     (`STS_NODE_INTEL=1` default, `STS_NODE_INTEL_INTERVAL` cadence;
     documented in configuration-reference §2).
2. **Regression suite `internal/control/nodeclass_test.go`** — 18 tests
   covering every acceptance item of prompt Part 5.10 (auto-discovery,
   pending-not-H-Node, no-demotion under source failure, no-demotion
   under listing absence, stale transition, duplicate/mismatch conflicts,
   promotion evidence, no authority from classification, durability
   across restart, no-lookup-per-heartbeat, enrollment hook, bounded
   backoff, IP-literal honesty, admin-route auth/lifecycle, leave
   cleanup, E/pending never eligible, official-shape parser pin,
   HTTP-error bounded) — ALL PASS.
3. **Live acceptance (5.10):** `nodeclass_live_test.go` (env-guarded,
   never CI) drives the engine with the live fleet mirror (membership
   rev 484 values) + the operator's Part 2 declarations against the REAL
   platform API: the product recognizes **VPS0 = hnode/operator_confirmed
   (controller+node, no registration evidence), VPS1 = fnode 75239
   "LUMAJANG NETWORKS" listed, VPS2 = fnode 16143 "AN . NET" listed** —
   PASS, artifact [01-live-fleet-node-intel.json](evidence/v59-node-intelligence/01-live-fleet-node-intel.json).
4. **Full local matrix green on the final tree:** build, gofmt, vet,
   `go test ./...` (all 15 packages), `-race` on control/swarm/native/
   cmd/sessioneval. CI revalidation of the exact pushed SHA follows the
   push (Part 20).

## 3. Phase 2 — connection lifecycle consolidation + fresh watch (D04/D05)

1. **[docs/research/official-client-connection-lifecycle-v59.md](../docs/research/official-client-connection-lifecycle-v59.md):**
   the consolidated P01–P25 lifecycle model from the registered evidence
   (no new speculation): the earliest legitimate multi-worker decision
   point is P02/P03 (client-owned, platform-fed selection); everything
   from P04 pins a single endpoint; the two live multi-endpoint forms
   (selection-level multi-registration; web download round-robin) are
   catalogued with their scopes; the honest unresolved register (mobile
   live-config payload, D5/D6 activation, upload-side reopening
   conditions) is explicit.
2. **Fresh watch cycle (2026-12-30): ALL CHANNELS QUIET** — CLI config
   free of D5/D6 keys; web engine commit `b6ba2b05` UNCHANGED_VERIFIED
   inside the app bundle; config-sdk 13-field pin holds; OoklaServer
   stable channel byte-identical to the pin `ce180aa3…159`; CLI artifact
   channel vantage-blocked (H-V49-08 standing, honestly UNVERIFIED).
   Every register reopening condition UNMET — the closed corridors stay
   closed; no experiment was repeated (V59 §6.7 discipline).

## 4. Gates (honest, unchanged where unchanged)

| Gate | State | Basis |
|---|---|---|
| G1 | PASS (carried) | official-client integrity — no client modification anywhere in this session |
| G2 | PASS (carried) | protocol parity untouched; full local suite green |
| G3 | **FAIL (honest)** | the distribution mechanism remains nonexistent for pinned clients (lifecycle conclusion above); no new mechanism was found, none was fabricated |
| G4 | PASS (carried) | security posture preserved; new surface is fail-closed operator-auth, SSRF-free, bounded |
| G5 | PASS | exact-SHA CI: runs 52719178296 (1c376c9) + 52722183282 (a8f1c47) — all jobs SUCCESS |
| G6 | NOT_VERIFIED | operator sign-off outstanding (unchanged) |

**BETA_READY = NO. VPSxxx LOCKED.** The precise remaining technical
boundary is unchanged: per-session two-direction multi-node serving
without prohibited transit has no available mechanism for pinned
official clients; the legitimate paths are the release-day watch and
the operator's conditional routes (R1 multi-registration, Speedtest
Custom, platform activation — carried in the operator queue).

## 5. What changed in the repository (this session)

- `internal/control/nodeclass.go` (new, ~630 lines), `nodeclass_test.go`
  (new, 18 tests), `nodeclass_live_test.go` (new, env-guarded live
  evidence form)
- `internal/control/api.go`: classRecs/intel state + routes + enrollment
  hook + leave cleanup + load/save wiring
- `cmd/speedtestserver/main.go`: engine startup (both controller role
  lanes), env knobs
- `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-30_V59.md` (new)
- `docs/research/official-client-connection-lifecycle-v59.md` (new)
- `docs/operations/configuration-reference.md`: V59 env table
- evidence `report/evidence/v59-node-intelligence/` + this report +
  `REQUIREMENT_TRACEABILITY_V59.md` + CURRENT_STATE/START_HERE
  checkpoints

**Deliberately NOT done (honest scope):** no release vehicle was cut and
no live-fleet deployment of the new capability was performed — the
fleet runs `v1.6.0-beta.8` (without node intelligence) until the
operator takes the next release decision (V49-Q1 precedent: a new
fleet deployment requires the full signed RC ceremony; queued as
**Q-V59-1**). No scheduler/eligibility wiring (Part 11 explicitly defers
it to after a compliant mechanism exists). No closed hypothesis was
re-run.
