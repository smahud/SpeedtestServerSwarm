# V40 evidence bundle — dial-path X1 deep-dive + server-emission closure + achievability map

Session V40 (2026-12-25). Operator mandate: continue to completion; hold every
binding constraint; ensure the production-beta target is reachable by every
lawful means, starting with the reverse engineering between the official
speedtest client and the official OoklaServer binary.

Execution record: [../../2026-12-25-v40-dialpath-emission-executed.md](../../2026-12-25-v40-dialpath-emission-executed.md)
Standalone register: [../../REQUIREMENT_TRACEABILITY_V40.md](../../REQUIREMENT_TRACEABILITY_V40.md)
Research register: [docs/research/official-client-dialpath-x1-and-emission-closure.md](../../../docs/research/official-client-dialpath-x1-and-emission-closure.md)
Operations map: [docs/operations/production-beta-achievability-map.md](../../../docs/operations/production-beta-achievability-map.md)

| File | Class | Content |
|---|---|---|
| `SHA256SUMS` | PIN | All reference pins reproduced fresh (both CLIs, OoklaServer stable tarball + inner binary — full 64-hex pin value recorded) |
| `environment-capability-2026-12-25.md` | ENVIRONMENT | T1–T4 ALL PASS (local TCP/UDP listeners work; the V38 interception limit does not apply to this environment class) |
| `static-x1-dialpath-2026-12-25.md` | STATIC-OBSERVED | X1 deep-dive on CLI 1.3.0.102: connection-strategy RTTI/vtables, SameServer unconditional-throw, scope validation, dial retry semantics (budget 6 / status 0x51 / per-family cache), ECONNREFUSED non-retryable, Happy-Eyeballs family slots, **resolver limit-1 default (pin-first structural)** |
| `emission-closure-2026-12-25.md` | STATIC + LAB-WIRE | Server-emission closure both sides: property-key enumeration, CAPABILITIES fixed table, wire-catalog field classification, client-side consumer closure (1.3.0 lacks SERVER_HOST_AUTH; 1.2.0 tokens unreferenced) |
| `emission-catalog.json` | LAB-WIRE | 51 byte-exact probe records against the pinned reference daemon (field-classified; address-bearing scan = ZERO hits) |
| `passive-probes-2026-12-25.md` | RUNTIME-OBSERVED (passive) | Reopening-surface probes: CLI 1.3.1–1.7.0 all 403; live-config watch keys absent; stable channel byte-identical to the pin |
| `live-config-2026-12-25.json` | RUNTIME-OBSERVED (passive, sanitized) | Live config capture (only `licensekey` sanitized per the V38 discipline; raw digest in `live-config-raw-sha256.txt`) |
| `lab-daemon-log.txt` | LAB | Reference daemon startup/shutdown log (banner + instance ID + clean stop) |
| `lab-tools/` | TOOLING | The session's executed tools: `v40_emission_catalog.py` (wire battery), `v40_envtest.py` (T1–T4), `v40_vtfind.py` (typeinfo/vtable finder), `v40_funcwin.py` (disassembly window extractor) |

Discipline held: zero official-client launches (AUD-36/44 — ratification still
pending with the operator); zero executions of downloaded client binaries
(static analysis only); the pinned reference OoklaServer binary was executed
ONLY as the established isolated-lab differential driver (digest verified
before start, clean stop, lab ports 18080, auto-update disabled); zero
host/DNS/Cloudflare/registration/fleet/UAEG mutation; no evaluator/threshold/
locked-document change; no RC.
