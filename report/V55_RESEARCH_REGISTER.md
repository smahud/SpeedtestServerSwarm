# V55 — Consolidated Research Register (final-architecture-lock reconciliation)

**Document ID:** SSC-V55-REGISTER · **Date:** 2026-12-29
**Mandate:** the V55 master prompt Part 9 (one consolidated active hypothesis register) +
Part 6 (C-3'/V54 reconciliation without discarding valid research) + Part 21 (final answers).
**Position:** this register CONSOLIDATES the standing registers (R-series referral closure,
D-series distribution methods, X-series, H52/H53 series) under the V55 deployment premises
(100+ heterogeneous nodes with guaranteed public TCP/UDP 8080; multiple official F-Nodes;
WireGuard-inspired coordination tunnels permitted; 8080-only product). It re-opens NOTHING
on its own; every status below carries its evidence class. Supersession authority: the
[2026-12-29 V55 addendum](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md).

Label set: VERIFIED · OBSERVED · STATIC-OBSERVED · RUNTIME-OBSERVED · PARTIAL · INFERRED ·
HYPOTHESIS · UNKNOWN · NOT-TESTED · BLOCKED · REJECTED · DISPROVEN.

## A. The core question, restated under V55 premises

**Q:** Can one unmodified official-client session's DL AND UL payload be served by ≥2
physical nodes with zero measurement-payload transit, under server-side coordination, on a
fleet of ~100 heterogeneous 8080-reachable nodes?

**Current answer (evidence-summarized):**
1. **DL direction — mechanism families that exist:** (a) client-side multi-server
   round-robin (web engine, observed live E-D: 4 endpoints, one GUID, per-endpoint bytes) —
   requires the endpoint POOL to be operator-owned (H52-10) and is download-only;
   (b) C-3' DSR (kernel-steered, worker-replies-direct with VIP source) — lab-proven
   (CI #918), egress leg network-feasibility on the real fleet PARTIAL (see §C-1), upload
   leg forbidden-as-final-form (transit). Both are real; neither satisfies the frozen G3
   alone.
2. **UL direction — no available mechanism for pinned clients:** platform-gated (D5
   multi-server engine OFF in live config, verified absent again 2026-12-29; forced-on
   distribution is DL-only per E6h/E6i), per-dial address cursor refuted as a splitting
   primitive (X5; V45/V46 refusals/timeout classes closed REAL-FLEET), shared-address
   fabrics prohibited (V30 §2, reaffirmed V55 §8.4), transit prohibited (V55-05).
3. **The 100-node premise changes pool SIZE, not client behavior.** It makes the C-3'
   DL-leg worker pool and the D1/H52-10 population-distribution story far stronger (real
   capacity headroom across ISPs/ASNs), and it makes the fleet genuinely heterogeneous —
   exactly the V30 network-entropy field condition at scale.

## B. Standing closed verdicts (re-verified fresh this session where marked)

| ID | Verdict | V55 check |
|---|---|---|
| R1–R5 (in-protocol endpoint referral; MPTCP; DNS RR per-session; HTTP redirect; metadata delegation) | REJECTED | holds; CLI config API re-probed 2026-12-29: no D5/D6 keys; OoklaServer stable channel byte-identical pin `ce180aa3…159` (download+sha) — RE-VERIFIED |
| X1 (mid-session multi-A failover as a per-dial steering primitive) | DISPROVEN (V45 mock; V46 real-fleet) | holds |
| B4/D3 (multi-A splits a session) | DISPROVEN | holds (availability-only property unchanged) |
| **X7 (dual-stack family split — the AAAA variant owed since V39 §3)** | **DISPROVEN (RUNTIME 2026-12-29, V55b)** | **NEW closure: [report/evidence/v55b-x7-dualstack/](evidence/v55b-x7-dualstack/) — 7/7 runs EXIT=0 persisted=false; with A + AAAA records both pinned clients (1.3.0.102 AND 1.2.0.84) deterministically pin ONE family (IPv6 in every dual run, order-independent) and the other endpoint receives ZERO connections and ZERO payload; whole-session-over-v6 CONFIRMED on both clients (new runtime fact); the cross-family corner of the multi-record corridor is now closed by evidence, not inference** |
| H52-02 (web UL multi-server) | REJECTED (code + runtime 146/146) | holds; `upload.connectionStrategies` re-checked absent in today's app bundle (0 hits; the reopen condition stays UNMET — watch tool now verifies the ENGINE COMMIT inside the app bundle, upgraded this session) |
| V8 relay (any form) | REMOVED/superseded (V25); V55 S-6 | never resurrectable |
| Provider fabric family (BGP/anycast/shared VIP/ECMP steering/DNS payload manipulation/MITM) | OUT OF SCOPE (V30 §2) | reaffirmed by V55 Part 8.4 |

## C. Corrections and reclassifications executed by V55

### C-1. V54 DSR-egress evidence: VERIFIED-STRONG/WEAK → **PARTIAL** (mandate §6.2)

What V54 showed: payload-marked raw-socket packets with VIP source, emitted by both
NAT-fronted workers, traversed their NATs and the internet and arrived at VPS-1's segment;
VPS-2's copy carried an intact ICMP id while control packets were remapped.
What that proves: egress-path traversal and NAT non-rewrite for ICMP-protocol probes under
subnet-matched masquerade.
What it does NOT prove (per the mandate): an end-to-end TCP DSR measurement flow; that the
original source address survives for TCP flows; anything about the provider L4 edge that
full-NATs INBOUND traffic (the daemon sees clients as `.249` — an address-rewriting edge;
captures behind it cannot independently establish the original received source address).
**Classification: PARTIAL — network-feasibility observation, ICMP instrument.** The TCP-flow
demonstration remains the first act of any future pilot session (as V54 itself recorded).
The "NAT kills DSR" assumption stays DISPROVEN for that instrument/NAT class only.

### C-2. C-3' overall: PASS_LAB (CI #918) + real-fleet egress PARTIAL + inbound IPIP BLOCKED
and — decisively under V55-05 — the UL direction's ingress transit is the FORBIDDEN relay
form, so C-3' can never be the production final form as-is (V55 Part 6: research
authorization ≠ production acceptance). Its DL-leg lessons (independent connection
ownership, multiple native workers, logical server identity, loss-channel coherence via
gossip, direct-serving behavior) carry forward as design assets only.

### C-3. Watch-tool classification defect (mandate §14.3): FIXED
`tools/v53-watch.sh` now reports HTTP 403 artifact probes as UNREACHABLE (H-V49-08
vantage-block; NOT verified-unchanged) and an invisible web-bundle commit as UNVERIFIED;
only a 200 + digest comparison yields CHANGED_VERIFIED/UNCHANGED_VERIFIED. Today's fresh
cycle was run with the corrected semantics: all channels quiet, OoklaServer channel
UNCHANGED_VERIFIED (byte-identical).

## D. Active hypotheses under the V55 premises

| ID | Hypothesis | Class | Status | Next executable step |
|---|---|---|---|---|
| H55-01 | A 100-node heterogeneous fleet materially strengthens the two LEGITIMATE distribution forms available today: per-CLIENT population distribution across individually registered F-Nodes (D1/H52-10) and the future C-3'-DL worker pool | fleet/architecture | HYPOTHESIS (design) — D1's per-client steering is banned (AUD-35); distribution comes from real latency + placement | operator decision H52-10; when F-Nodes multiply, measure real selection spread |
| H55-02 | The D5 platform activation (multi-server engine in live config) would give per-session multi-endpoint DOWNLOAD across the operator's registered pool on every official platform at once (12 CLI platforms + desktop + Android carry the machinery; web carries the live round-robin already) | platform | WATCH (CLIENT_SUPPORTED · PLATFORM-GATED) — live-config probes (incl. 2026-12-29) all absent of strategy keys | weekly `tools/v53-watch.sh`; on ALARM run the V47 release-day hello-differential BEFORE anything else |
| H55-03 | Mobile config payloads (`sdk/v1/config`) may already carry plan/strategy keys for the Android SharedSuite engine (vocabulary CONFIRMED static; payload UNKNOWN/BLOCKED — needs a legitimate device/emulator capture) | platform | UNKNOWN/BLOCKED (H53-06 carried) | operator-supplied device/emulator capture of the live config fetch |
| H55-04 | On any future fleet with ≥2 directly-attached-public-IP members (per the V54 procurement spec), the C-3' DL-leg pilot becomes executable — and under V55-05 it may ONLY be pursued as the DOWNLOAD-direction capability within a broader zero-transit design (never the final both-direction form) | server/node | BLOCKED (fleet composition) + scope-limited by V55-05 | acquire the public-IP worker (Q-V54-2), re-run the V54 instrument, then the lab matrix |
| H55-05 | A WireGuard-inspired coordination channel would harden Swarm control traffic (peer key identities, NAT-aware keepalives) WITHOUT changing any data-plane capability — a security improvement, not a distribution mechanism | control-plane | HYPOTHESIS (design) — no necessity measured yet (V55 Part 7.3: identify the actual problem first; existing signed channel satisfies current needs) | needs-analysis doc before any implementation; must prove UDP-8080 coexistence if it ever binds a listener |
| H55-06 | Any compliant upload-distribution breakthrough for pinned clients must come from (i) platform activation including upload strategies, (ii) a new official client version changing dial/endpoint behavior, or (iii) an operator amendment of the fabric prohibition — there is no fourth family after R/X/D/H series closures | boundary | INFERRED from the complete closure set (this is the honest feasibility boundary, scope-limited to tested clients/versions) | maintain the watch; re-test on any new client version (X-series re-run discipline) |

## E. Remaining uncertainty (explicit)

1. Mobile live-config payloads (H55-03) and iOS runtime — unchanged from V53 §D.
2. Any CLI version > 1.3.0.102 — artifact channel 403 from every recent vantage
   (H-V49-08); a 200 from a different vantage would be a RELEASE-DAY trigger.
   (Noted 2026-12-29: BOTH pinned CLI tarballs downloaded 200 from the V55b sandbox
   vantage — the block is vantage-dependent, not global; the discipline for any future
   artifact is unchanged: sha256-pin before launch, AUD-36/44 lane.)
3. The provider uRPF question for VIP-sourced TCP egress on any FUTURE public-IP worker
   (the V54 instrument tested ICMP from NAT-fronted workers only — different question).
4. Desktop engine runtime (strings-level only).
5. X7 scope limits (honest): the dual-stack runs executed on a host with loopback +
   link-local IPv6 only (no global v6 — recorded in every analysis.json); a
   cross-family SYN-ACK DELAY race was not run (needs root netns netem; the v4
   delay-race class is closed to 2 s by X5). Neither affects the split-vs-pin verdict.

## F. Next high-value experiments (ordered)

1. **Continue the watch** (weekly + on-demand) — the only legitimate day-one detection of
   the platform activation that would open per-session multi-endpoint download
   fleet-wide. (Executable now; zero cost.)
2. **Operator-side route decisions** (H52-10 multi-registration; Speedtest Custom
   evaluation) — these make the observed web round-robin mechanism serve the operator's
   own pool for download today. (Operator queue.)
3. **Public-IP worker acquisition → C-3' DL-leg TCP-flow pilot** (scope-limited per C-2) —
   proves the first server-controlled per-session DOWNLOAD distribution on real hardware.
4. **Mobile config capture** (operator device) — opens the last unobserved live-config
   surface.
5. On any new client artifact: full X-series re-run (pin-first, refusal/timeout classes,
   multi-A) on the new version before any verdict update.

## G. Non-claims (explicit)

- No per-session two-direction multi-node claim is made or implied anywhere in V55 work.
- No new mechanism was implemented this session — by design, the mandate's Phase 0/1
  (reconciliation + audit) executed first, and no compliant Phase-3 mechanism exists to
  prototype (the only candidate with a real data plane is scope-limited to DL by V55-05).
- The V54 evidence correction (C-1) does not accuse the V54 session of dishonesty — its own
  §7 already labeled the limits; V55 tightens the classification per the mandate's §6.2.
