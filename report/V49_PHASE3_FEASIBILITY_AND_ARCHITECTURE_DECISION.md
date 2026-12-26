# V49 Phase 3 — Architecture Feasibility and Decision

**Document ID:** SSC-V49-PHASE3 · **Date:** 2026-12-27

## A. The 8-link closure chain — V49 re-audit

Each link re-examined against the primary evidence and the fresh watch cycle (Phase 2):

| # | Closure link | V49 verdict |
|---|---|---|
| 1 | Client resolves one host and pins its FIRST address for the whole session; the resolver walk's address-consideration limit defaults to 1 (V40 disasm `movl $0x1` @ 0x9634e; B3/B4/S1/S2 wire; V45/V46 X-series fleet) | **HOLDS** — W4 knob still absent from live config |
| 2 | Every server response is fixed-form; no message carries an address (V40 51-case catalog; both-side static closure; V47/V48 re-verification) | **HOLDS** — server channel byte-identical to the 2.11.5.2 pin |
| 3 | Selection-time failure pins the session to ONE next host (availability, not distribution) | **HOLDS** (X4 series; unchanged) |
| 4 | Mid-session refusal/timeout aborts (EXIT=2), never advances | **HOLDS** (X1/X4b-v8; unchanged) |
| 5 | No per-connection delay race (netem ×4) | **HOLDS** (X5; unchanged) |
| 6 | The client's multi-server engine is OFF by default and reachable only through Ookla's live config | **HOLDS** — D5 keys absent in the fresh capture |
| 7 | The http-download stage lane is not activated | **HOLDS** — D6 keys absent |
| 8 | Provider-fabric paths are out of scope by operator decision (2026-12-18 addendum) | **HOLDS** — operator-owned; not reopened |

## B. Feasibility decision

**Distribution C remains TECHNICAL NO-GO under the frozen constraints for the pinned client set (official CLI 1.2.0.84 / 1.3.0.102, Linux).** The verdict class is unchanged from V47/V48: *mechanism not found, bound to the pinned client set* — NOT universal impossibility. No architecture-compliant mechanism was invented to satisfy the assignment, and none will be.

What WOULD legitimately reopen the objective (unchanged, now with V49 channel-state precision):

1. A future official client release whose dial machinery considers >1 address, carries multiple endpoints, or activates the multi-server/http-download engine by default or via live config (D5/D6/W4/H-V49-01/08) — proven by the pre-designed release-day differential, not assumed from a version number.
2. An operator decision re-authorizing provider-fabric paths (explicitly out of scope today).
3. A formal operator G3 disposition under the V30 clause (the operator's instrument to close, defer or re-scope the target — NOT the agent's).

## C. Workstream priority applied this session

Per master prompt Part VIII: Workstream B (distribution breakthrough) had no lawful new mechanism to implement — the honest output is the register and the watch. Workstream A (native product reliability/security) had a MATERIAL defect surface discovered by the audits (including a remote unauthenticated daemon kill) — the session's implementation capacity went there, exactly as the priority rules require. No trade-off was made silently: the decision and its basis are recorded here.
