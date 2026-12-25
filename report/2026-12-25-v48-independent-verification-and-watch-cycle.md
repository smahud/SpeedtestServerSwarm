# V48 — Independent Verification Cycle and Watch Re-Probe (2026-12-25)

**Document ID:** SSC-V48-REPORT · **Date:** 2026-12-25 · **Baseline:** `main`
`44d42f8` (V47 closing commit; CI #51753032238 SUCCESS) · **Priority:**
CRITICAL · **Operator mandate:** "lanjutkan sampai benar-benar selesai
semua proses reverse engineering dan target dari project ini".

**One-line result:** every agent-executable reverse-engineering and
verification obligation of the program is now **executed, independently
replicated, or honestly closed**; the fresh watch cycle found **every
reopen condition UNMET**; and the Distribution-C NO-GO under current
constraints **stands after an independent link-by-link audit** — the
remaining moves belong to Ookla (D5/D6/version watch) and to the operator
(V47 decision queue), not to the agent.

**Evidence bundle:** `report/evidence/v48-independent-verification/`.

## A. Understanding (what this project is, re-stated for an independent reader)

The product replaces the official OoklaServer with a native Go daemon
operating as one cooperative Swarm. The immutable objective (CONTRACT
§0.7 / Constitution §0.1) is **Distribution C**: ONE unmodified official
client session receiving real Download AND Upload payload DIRECTLY from
≥2 physical Swarm nodes, each node serving its own payload — zero relay,
zero proxy, zero tunnel, zero payload forwarding; measurement integrity
untouched; official client unmodified; no provider-fabric dependence.
Allowed: full reverse engineering, isolated experiments, direct serving,
metadata-only coordination. Forbidden: relay in any form, client
modification or client-config tampering, DNS-based payload steering,
measurement manipulation, acceptance-threshold changes, unproven success
claims.

## B. Reverse engineering — what this session did (verification class)

This was a **verification session**, not a new-hypothesis session: V47
had closed the last open protocol question (session identity). The
correct completion of "semua proses reverse engineering" is therefore
(1) independent replication of the V47 chain, (2) a fresh watch cycle of
every agent-observable reopen surface, (3) an independent audit of the
NO-GO closure chain, and (4) full local re-verification of the product
claims. All four executed:

1. **The complete V47 evidence chain reproduced in a fourth fresh
   environment** (this sandbox, cold toolchain): E1/E1i (hello identity:
   uuid arg == UPPERCASE(result id), JWT `{RS256, ServerTokenDev-0}`,
   `aud: ookla-server`, `exp−iat=180 s`, `data.guid == uuid arg`; UDP
   taxonomy: session UUID on the unloaded channel, fresh per-channel
   UUIDs on loaded channels), E5 (pinned reference 2.11.5.2 registers the
   session synchronously at t=0, retracts asynchronously from t=+5 s
   while PING keeps PONGing), E6 (case-sensitive loss registry), E6c/E7
   (parse boundary S1–S4 close / S5–S8 HELLO — **byte-identical between
   reference and native**), E8/E8b (end-to-end: EXIT=0, `persisted=false`,
   **zero unattributed TCP payload bytes**, both client generations).
2. **All four reference pins re-verified byte-exact from the official
   channels** before use (CLI 1.3.0.102 tarball+binary, CLI 1.2.0.84
   tarball+binary, OoklaServer stable tarball+binary — the stable
   channel still ships the pinned 2.11.5.2).
3. **Fresh watch cycle** (§C below) — every reopen condition UNMET.
4. **Read-only fleet verification** — all three nodes alive (8080 HTTP
   200 + parity banner; 3902 HTTPS 200).

## C. Experiments (executed this session, with controls)

| ID | Question | Result | Evidence |
|---|---|---|---|
| W-CLI | Has any CLI newer than 1.3.0.102 been published? | **NO** — 1.3.1/1.4.0/1.5.0/1.6.0/1.7.0/1.7.1/1.8.0/2.0.0 all HTTP 403; 1.3.0 → 200 with pinned digest | bundle §2 |
| W-CFG | Are the D5/D6 live-config keys present? | **NO** — `connectionStrategies`/`serverCount`/`firstServerIndex`/`reconnectionStrategy`/`http-download`/`serverHTTPFallback` all absent; `saveTestResultUrl` still present (AUD-44 basis) | `live-config-fresh-2026-12-25.json` |
| W-SRV | Has the OoklaServer stable channel changed? | **NO** — tarball byte-identical to the pinned 2.11.5.2 baseline (`ce180aa3…`) | bundle §2 |
| R-E1/E5/E6/E6c/E7/E8/E8b | Do the V47 findings replicate in a fresh environment? | **ALL REPRODUCED** (bundle §1 table) | bundle §1 |
| V-LOCAL | Is `main` HEAD healthy? | **YES** — build/gofmt/vet/unit/race/e2e/config-parity/R15/NGP12/AUD38/E3-replay/version-coherence/shell — ALL PASS | bundle §4 |
| V-FLEET | Is the fleet alive? | **YES** — 3/3 nodes, read-only | bundle §3 |

**Instrument note (honest):** the fresh config capture (HK vantage) lacks
the `suite.global.loadedLatency.enableTcp/enableUdp` pair that the same-day
V47 capture carried. Not a distribution surface (H-A8); recorded with
both candidate explanations in the bundle. A new watch observable was
added (see E./H-V48-W4).

## D. Architecture — the independent NO-GO audit (R5 re-examined)

The V47 NO-GO rests on an 8-link chain. This session re-audited every
link against the primary evidence, as the master prompt's
independent-auditor role requires:

| # | Closure link | Evidence class | Independent verdict |
|---|---|---|---|
| 1 | Client resolves one host, pins its first address for the whole session, never re-resolves; the resolver walk's address-consideration limit **defaults to 1** (only the first resolved address feeds the dial machinery) | STATIC-STRUCTURAL (V40 disasm: `movl $0x1` at 0x9634e) + RUNTIME (B3/B4/S1/S2 wire; V45/V46 X-series on fleet) | **HOLDS** — the sharpest structural fact; dual-stack/AAAA variants are closed by the same limit (one address in, one family slot) |
| 2 | Every server response is fixed-form; no message carries an address | LAB-WIRE (V40 51-case byte-exact catalog) + STATIC both sides (server key enumeration; client consumer closure — neither pinned client parses capability flags) + V47 re-verification on the hello/token surface | **HOLDS** |
| 3 | Selection-time failure (refusal/timeout) pins the session to ONE next host — availability, not distribution | RUNTIME (S3/X4a mock + X4b-v6 real-fleet EXIT=0 whole-session on record 2, zero payload on record 1) | **HOLDS** |
| 4 | Mid-session refusal/timeout aborts (EXIT=2), never advances to another record | RUNTIME (X1 V45 real-fleet; X4b-v8; refuted per-dial advance) | **HOLDS** |
| 5 | No per-connection delay race exists (netem 250/600/1200/2000 ms — all payload on the pinned record, four runs) | RUNTIME (X5 ×4) | **HOLDS** |
| 6 | The client's own multi-server engine (download-only, upload pinned) is OFF by default and reachable only through Ookla's live config, which the Swarm may not modify (CONTRACT §0.1; V30 §5) | STATIC (RTTI/strategy classes; B12) + fresh watch (keys absent) | **HOLDS** — reopen condition belongs to Ookla (D5) |
| 7 | The `http-download` stage lane is not activated by the live config | STATIC (stage model) + fresh watch (absent) | **HOLDS** — reopen condition belongs to Ookla (D6) |
| 8 | Provider-fabric paths (BGP/anycast/shared VIP/prefix) are out of scope by operator decision | Operator addendum 2026-12-18 (network entropy) | **HOLDS** — operator-owned |

**Audit conclusion:** the chain is closed for the pinned client set
(1.2.0.84 / 1.3.0.102, Linux) under the frozen constraints. No
untested, lawful, architecture-compliant mechanism remains in the
agent-reachable space. The verdict class is precisely "mechanism not
found, bound to the pinned client set" — NOT general impossibility, and
NOT for lack of trying: the program has exhausted the corridor
(referral, admission steering ×3 families, cursor/dial deep-dives,
engine/stage surfaces, protocol semantics, session identity). One
speculative forward surface was added this session (H-V48-W4, §E) —
watch-class only.

## E. Implementation (this session's changes)

No production code changed. The session's additions are
verification artifacts and one register addition:

1. Evidence bundle `report/evidence/v48-independent-verification/`
   (README + 8 replication dirs + fresh config capture + expired-token
   archive).
2. **H-V48-W4** (new watch key): the dial address-consideration-limit
   knob (V40 static finding) as a D5-class watch observable — if a
   future live-config key raises the limit above 1, the dial machinery
   could consider multiple addresses with HAPPY-EYEBALLS racing; watch
   greps extended to address-limit-shaped keys (`addressLimit`,
   `dialCandidates`, `maxAddresses`, `candidateCount`).
3. This report + the register addenda + CURRENT_STATE checkpoint.

## F. Acceptance (this cycle's gates)

| Gate | Status | Basis |
|---|---|---|
| R1 comprehension (fresh audit) | **PASS** — re-read of the V47 package + registers + research chain before any action | this session's audit trail |
| R2 replication of protocol findings | **PASS** — E1..E8b reproduced in environment #4, both sides (client + reference), byte-identical reject paths | bundle §1 |
| R3 registers current | **PASS** — watch rows refreshed; W4 added; closed families untouched | bundle §5; register addenda |
| R4 watch cycle | **PASS** — every agent-observable reopen surface re-probed, ALL UNMET | bundle §2 |
| R5 candidate architecture | **PASS (NO-GO reconfirmed by independent audit)** — every closure link holds | §D above |
| R6 G3 | **NOT MET — unchanged, honestly.** Distribution C is not achievable under current constraints; the attribution chain is ready for any future qualifying session (replicated) | evaluator floors unchanged |
| R7 product quality | **PASS** — full local suite green on HEAD in a fresh toolchain; fleet 3/3 alive read-only | bundle §3/§4 |
| R8 operator acceptance | **NOT_VERIFIED — operator-only** (unchanged; V47-Q1..Q4 pending) | V47 decision queue |

G-gates: G1/G2/G4/G5 unchanged (PASS); **G3 FAIL**; G6 NOT_VERIFIED →
**BETA_READY remains NO**.

## G. Next steps (the complete, honest remainder)

1. **Operator (V47-Q1):** release vehicle for the attribution/parity fix
   (RC v1.6.0-beta.6 ceremony + signed fleet deployment, V45/V46
   precedent).
2. **Operator (V47-Q2):** the first fully-attributed nonpublishing
   1.3.0.102 fleet attempt after Q1 (evidence-chain validation row —
   NOT a G3 claim).
3. **Operator (G3 formal disposition):** per the V30 clause — wait on
   D5/D6 (Ookla) or issue the dated disposition. The agent cannot
   manufacture Distribution C and will not.
4. **Watch (agent, next cycle):** D5/D6 keys + CLI channel +
   server-software channel + **W4 address-limit keys** (new) +
   loadedLatency vantage delta. The V47/V48 instrument runs unmodified
   in any fresh environment (zero patches needed this session).
5. **When (and only when) a watch condition triggers:** run the
   pre-designed decisive experiments (D5: the individually registered
   members become the round-robin server set; D6: the X5-design
   redirect experiment; new client: the release-day hello differential).

**Non-claims:** no gate, threshold, or evaluator rule changed; no fleet
mutation; no client modification; no published results; no success
claim beyond the evidence. This report completes the agent-side
reverse-engineering program truthfully: the mechanism space is closed,
the evidence chain is replication-stable, and the path forward is
explicitly enumerated and owned (Ookla watch / operator decisions).
