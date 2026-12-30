# REQUIREMENT_TRACEABILITY — V59 (2026-12-30)

Scope: the V59 master prompt's mandatory targets → implementation /
test / primary evidence / status / remaining blocker. Evidence classes:
STATIC_OBSERVED, RUNTIME_OBSERVED, PASS_LAB, PASS_REAL, PARTIAL,
HYPOTHESIS, INFERRED, DISPROVEN, REJECTED, BLOCKED, NOT_VERIFIED.

## A. Fleet and classification (Part 26-A)

| # | Mandatory question | Answer | Evidence | Class |
|---|---|---|---|---|
| 1 | Actual current HEAD at session start | `a24f81f` (V58 final; origin-synced, clean) | git log/status | RUNTIME_OBSERVED |
| 2 | Is VPS-1 genuinely online | YES — host/daemon/executor/membership all verified | 02-fleet-recovery-probes.txt | RUNTIME_OBSERVED |
| 3 | Has Server 75239 returned to official discovery | YES — platform config API lists it again | 02 + live query log | RUNTIME_OBSERVED |
| 4 | VPS-2 still verified F-Node 16143 | YES — listing verified fresh | 02 | RUNTIME_OBSERVED |
| 5 | VPS-0 correct Controller + H-Node classification | YES — controller serving; product recognizes hnode/operator_confirmed | 02 + 01-live-fleet-node-intel.json | RUNTIME_OBSERVED |
| 6 | Can the product determine every existing member's classification | IMPLEMENTED: engine + admin view; live proof on the 3-node mirror | nodeclass.go + live test | PASS_LAB (live-data) — fleet deployment = Q-V59-1 |
| 7 | Future members classified automatically where evidence exists | YES (platform listing match → fnode/verified; else honest pending) | nodeclass_test.go: AutoDiscovery, Pending | PASS_LAB |
| 8 | Inventory distinguishes registration/classification/membership/health/eligibility | YES — separate axes in NodeIntelView | same suite + view JSON | PASS_LAB |
| 9 | Conflicting registration claims handled safely | YES — duplicate Server-ID + declared-vs-platform mismatch → conflict state | tests: DuplicateServerID, DeclaredServerIDMismatch | PASS_LAB |
| 10 | Automatic enrollment preserved | YES — untouched; enrollment HOOKS INTO intelligence (pending+forced) | full control suite green | PASS (existing suite) |

## B. Connection lifecycle (Part 26-B)

| # | Question | Answer | Evidence |
|---|---|---|---|
| 11–21 | initial endpoint choice / per-connection establishment / physical ownership / scaled / reconnect / session joining / legitimate distribution opportunity / new hypotheses / runtime-proven / static-only / unresolved blocker | Consolidated in [official-client-connection-lifecycle-v59.md](../docs/research/official-client-connection-lifecycle-v59.md) P01–P25: earliest legitimate multi-worker decision = P02/P03 (client/platform-owned selection); P04+ pins one endpoint; reconnect same-server only; NO new hypothesis was tested this session (all corridors closed with recorded reopening conditions; watch cycle 2026-12-30 all-unmet); the exact unresolved connection-level blocker remains: no mid-lifecycle physical-connection reassignment exists without prohibited transit |

## C. Measurement distribution (Part 26-C)

| # | Question | Answer |
|---|---|---|
| 22/23 | Genuine distributed DL/UL proven | NO — unchanged honest FAIL (G3); no mechanism exists for pinned clients; none fabricated |
| 24–30 | session/floors/transit/identity/semantics/reproducibility/production feasibility | NOT_APPLICABLE until a compliant mechanism exists — the lifecycle conclusion (P02/P03 root) documents why; zero-relay and floors untouched |

## D. Generalization and scale (Part 26-D)

| # | Question | Answer |
|---|---|---|
| 31/32 | VPS2 / generic F-Node assistance | Still gated on the same missing mechanism (unchanged since V55) |
| 33/34 | H-Node / STC-Node contribution | Architecturally enabled by the node model + honest eligibility view; scheduler wiring deferred per Part 11 |
| 35 | Concurrent F-Node assistance | Same gate |
| 36 | Scheduler distinguishes throughput from headroom | Capacity fields untouched this session (audit unchanged: they are observed EWMA throughput, labeled as such) |
| 37/38 | 100+ suitability / scale evidence | Node-intelligence engine is O(members) bounded serial — no new scale risk; the standing scale-lab evidence (CI) revalidates on push; simulated/process/physical distinction unchanged |

## E. Enterprise readiness (Part 26-E)

| # | Question | Answer |
|---|---|---|
| 39/40 | Controller authority / dynamic discovery preserved | YES — untouched (locator_rev 8 live) |
| 41 | TCP/UDP 8080-only Swarm operation | YES — no new ports (the platform lookup is outbound HTTPS to the fixed official API; management-plane 3902 unchanged) |
| 42 | Security/resilience acceptance | Carried PASS; new surface fail-closed + bounded + SSRF-free (tests) |
| 43 | Installer generic + verified | Unchanged (no installer change) |
| 44 | Updater/rollback verified | Unchanged |
| 45 | All required CI green on the exact candidate | YES — run 52719178296 on `1c376c9` and run 52722183282 on final `a8f1c47`: build-test + scale-lab + v53-dsr-lab all SUCCESS, zero retries |
| 46 | Release candidate bound to exact validated SHA | YES — final HEAD `a8f1c47` == the validated tree; both runs bound by head_sha |
| 47 | All mandatory physical acceptance rows valid | NO — G3 unchanged FAIL (honest) |
| 48 | G1–G6 actual | G1 PASS / G2 PASS / G3 FAIL / G4 PASS / G5 PASS(process) / G6 NOT_VERIFIED |
| 49/50 | BETA_READY | **NO** — the precise blocker: no compliant per-session two-direction multi-node serving mechanism exists for pinned official clients (lifecycle root at P02/P03); legitimate remaining paths: release-day watch + operator conditional routes (R1 multi-registration H52-10, Speedtest Custom, platform D5/D6 activation) |

## Operator queue after V59

- **Q-V59-1 (release vehicle):** deploy node intelligence to the live
  fleet via the full signed RC ceremony (V49-Q1/V47-continuation
  precedent) — or defer to the next functional batch.
- **Q-V56-1 / Q-V56-2:** closed observationally this session (host
  recovered by operator; listing returned with the host — OBSERVED).
- Carried: Q-V55-3 (5060 registered-host conflict), Q-V54-2 (public-IP
  worker for the C-3' DL pilot), R1/Custom/D5-watch conditional routes,
  G6 operator sign-off, formal G3 disposition (V30 clause).
