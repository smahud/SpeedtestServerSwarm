# REQUIREMENT TRACEABILITY — V40 (session register, 2026-12-25)

Standalone per-session register (V36/V38/V39 precedent). The main
[REQUIREMENT_TRACEABILITY.md](REQUIREMENT_TRACEABILITY.md) remains the
authoritative cumulative register; this file records the V40 session rows.
Mandate: the operator's 2026-12-25 directive (continue until complete; ensure
every binding constraint is obeyed — production beta = no proxy, no relay, all
swarm members high-entropy and unique, etc.; verify the allowed/prohibited set
and the production-beta target from the docs; ensure the production-beta target
is reachable by every lawful means, starting with the reverse-engineering method
between the official speedtest client and the official OoklaServer binary).
Baseline: `main` `1c7f1c7` (V39's last commit) — verified unchanged (commit
listing; zero open PRs) before this session's pushes.

| ID | Requirement / question (mandate) | Evidence | Verdict |
|---|---|---|---|
| V40-01 | Verify the V39 baseline before continuing | main `1c7f1c7` per fresh commit listing; zero open PRs; VERSION `1.6.0-beta.2` | DONE |
| V40-02 | Constraints & target verification from the docs ("anda cek saja di docs") | Constraint matrix C1–C10 + the three-gate target definition (§0.4) + the G1–G6 coded floors, each bound to its source doc; delivered as docs/operations/production-beta-achievability-map.md §1–2 and re-verified against CONTRACT/Constitution/dated decisions at `1c7f1c7` | DONE (verification; no gate changed) |
| V40-03 | Reproduce all reference pins fresh | evidence SHA256SUMS: CLI 1.2.0.84 `31f1124c…` == pin; CLI 1.3.0.102 `84645c4e…` == pin; OoklaServer stable tarball `ce180aa3…` == channel pin, inner binary `f19e5ed240dc185b…d92f027a` == full project pin | DONE (5 digests + 1 full-value pin recorded) |
| V40-04 | Environment capability for the lab | environment-capability-2026-12-25.md: T1–T4 ALL PASS (same class as V39; V38 interception absent) | ENVIRONMENT — recorded |
| V40-05 | X1 static deepening (mandate: RE client↔binary as deep as possible) | static-x1-dialpath-2026-12-25.md: strategy RTTI/vtables recovered; SameServer next() unconditional throw (reconnect-scope pin); config scope validation (scope 2 = reconnect); dial retry budget 6 consumed by 0x51 "pending" from the per-family attempt cache; ECONNREFUSED non-retryable at the dial layer; Happy-Eyeballs family-scoped with remaining-count gates | STATIC-OBSERVED — DONE (linux 1.3.0.102) |
| V40-06 | Resolver-level pin-first question (X3 prior) | static-x1 §3: address-consideration limit DEFAULTS TO 1 (0x9634e, override ctx+0x98 gated by ctx+0x9d); full list recorded by DnsQueryRecorder but only the first N feed the dial | STATIC-OBSERVED — pin-first structural at resolver level (X3 runtime test still owed) |
| V40-07 | Server-emission closure, server side (static) | emission-closure-2026-12-25.md §2: complete OoklaServer.* property enumeration (no measurement-content key); CAPABILITIES = fixed 2-entry table, no config feed; HELLO = netgaugeVersionString only | STATIC-OBSERVED — DONE |
| V40-08 | Server-emission closure, wire catalog (lab) | emission-catalog.json (51 cases byte-exact vs the pinned reference daemon, live banner verified, clean stop): all emissions field-classified (constant / server-time / client-derived / counter / payload); **address-bearing scan: ZERO hits**; UDP unannounced-UUID drop re-proven ([D] deviation) | LAB-WIRE — DONE (internal probe client; NOT official-client evidence) |
| V40-09 | Client-side consumer closure (both pinned clients) | emission-closure §3: 1.3.0.102 lacks SERVER_HOST_AUTH entirely (CAPABILITIES/UPLOAD_STATS send-side xrefs only); 1.2.0.84 capability tokens exist only in an unreferenced pointer table (0 code xrefs, 0 relocs) — neither client parses capability flags | STATIC-OBSERVED — RE-6 closure complete both sides |
| V40-10 | Passive reopening-surface probes | passive-probes-2026-12-25.md: CLI 1.3.1–1.7.0 all 403 (probe extended; 1.3.0.102 still newest); live config watch keys ALL absent (saveTestResultUrl present; engine defaults 4/15/32 unchanged; dynamic-scaling ON); stable channel ships the pinned 2.11.5.2 | RUNTIME-OBSERVED (passive) — ALL REOPEN CONDITIONS UNMET |
| V40-11 | Production-beta achievability map (mandate: ensure the target is reachable) | docs/operations/production-beta-achievability-map.md: dependency graph P1–P9 (AUD-44 ratification = keystone; X-series runtime; the two operator gate-decisions P4/P5; G2/G4/RC/runbook items), honest verdict (reachable iff operator decisions taken; §0.7's only live corridor candidate = X1; if X1 disproves per-dial failover the G3 decision belongs to the operator — no threshold lowered, no gate changed) | DELIVERED (decision map; agent takes no gate decision) |
| V40-12 | AUD-36/44 discipline | Zero official-client launches; zero downloaded-client-binary executions; reference binary run only as the established lab differential driver; zero results published | HELD |
| V40-13 | Host/fleet/DNS discipline | Zero mutation of any host, DNS, Cloudflare, registration, fleet or UAEG endpoint (the V36-authorized window does not extend to this session; read-only posture) | HELD |
| V40-14 | Acceptance impact | None: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → BETA_READY NO, VPSxxx LOCKED; closed registers stay closed (reopen conditions probed UNMET) | UNCHANGED |
| V40-15 | Context-document continuity | CURRENT_STATE.md V40 checkpoint on top; START_HERE.md entry 3m added (this commit series) | DONE |
| V40-16 | Delivery-gap audit of the V39 context-doc claim | FRESH FINDING: CURRENT_STATE.md at baseline `1c7f1c7` contains NO V38 and NO V39 checkpoint (top section still HTTP302 2026-12-23) — the V39-17 claim "CURRENT_STATE.md: V39 section on top + V38 backfill … DONE (this commit series)" was written in that session but the commit was NEVER PUSHED (the four pushed V39 commits are research/report, evidence, lab-tools, START_HERE+url-database; none touches CURRENT_STATE). Same failure class as the V38 gap V39 itself discovered (V39-10). CLOSED by this session: V38 + V39 checkpoints backfilled from their pushed reports/registers + the V40 checkpoint added, with the V39-17 over-claim corrected in place | AUDIT (repo verification) — GAP CLOSED this session |

CI on this session's pushed SHAs: verified post-push per CONTRACT §0.5
(result recorded in the commit message and the CURRENT_STATE checkpoint).
