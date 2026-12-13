# OPERATOR REQUIREMENT ADDENDUM — 2026-12-14 (V20)

**Document ID:** SSC-DEC-2026-12-14-V20-ADDENDUM
**Supersedes:** nothing (additive). Slots into the hierarchy BELOW the dated operator decisions and BELOW ARCHITECTURE_CONSTITUTION.md v1.2 (LOCKED — untouched by this mandate).

## 1. The binding product requirement

On 2026-12-14 the operator clarified the foundational requirement:

**SpeedtestServer must be capable of replacing 100% of the observable functional behavior of the official OoklaServer binary.**

- The independent implementation (Go) must reproduce the complete applicable behavior of the reference daemon (`2.11 (2.11.5.2) build 2026-06-04.1737.7d0993d`).
- The server adapts to official clients; clients are never modified.
- The operator must have full control over behavior, configuration, maintenance and cooperation.
- This is behavioral equivalence, not internal-architecture identity (Boost/POCO/Manager-Ward internals are NOT required when observable behavior is equivalent).
- No feature may be declared irrelevant merely because the current CLI test does not exercise it.

## 2. Project lineage (authoritative)

```
OFFICIAL OOKLASERVER BINARY
  -> morluto/rea (reverse-engineering framework)
  -> smahud/SpeedtestServer (TypeScript reconstruction, pinned v1.7.0 @ 1a7629f — documentation input only)
  -> smahud/SpeedtestServerSwarm (independent native Go implementation + Swarm)
  -> FINAL PRODUCT (Objective A: complete replacement; Objective B: true distributed serving)
```

Objective A (complete server replacement) takes priority over Objective B (zero-relay distributed serving) whenever resources conflict. BOTH must be satisfied for completion; neither may be sacrificed to make the other appear complete.

## 3. Session execution directive (authoritative for V20)

- The V20 agent session worked directly on `main` (operator instruction: "commit, merge, then push to github; no other branch except main/master"). This supersedes the V19-era "dedicated V20 branch" branching instruction for THIS session. No force-push, no history rewrite, no release signing, no tag, no version bump, no production deployment in V20.
- The `reverse-engineer-anything` (REA) skill is NOT installed in the V20 agent environment, and the reference OoklaServer binary is not present. REA forensic investigation is therefore **BLOCKED in this session** and is documented as such (`report/2026-12-14-v20-rea-investigation.md`) — no reverse-engineering claims are made from guesses.
- Credentials supplied in the V20 session (agent keys, Cloudflare, GitHub PAT) were used ONLY as authorized (the disposable PAT for the push to main) and are never placed in reports, logs, code or evidence.

## 4. Conflicts with the LOCKED Constitution

No direct conflict was identified. Notable alignment points:

- Constitution §0.1 decisive outcome already requires the registered-endpoint direct multi-node serving (Objective B) AND native Ookla-compatible servers (Objective A) — the 100%-replacement requirement is the sharpening of the latter.
- Constitution §7.1 requires TLS hostname validation to remain legitimate — the V20 SAN-coverage gate IMPLEMENTS this at the installer level (fail-closed) plus a loud runtime diagnostic.
- Constitution §2.4 (no blind protocol-identity cloning) and §8.3 (VPS-1 protection) are preserved: no live VPS was touched by V20.
- One AMENDMENT PROPOSAL is prepared (not applied — Constitution is read-only): the footer of ARCHITECTURE_CONSTITUTION.md still reads "Version 1.1" while the header says v1.2 (inherited V19-era footer bug). An operator instruction is required to fix that exact document.

## 5. Topology (unchanged, confirmed)

| Host | Role |
|---|---|
| VPS-0 | Master Controller + native measurement node |
| VPS-1 | Official Ookla F-Node, Server ID 75239 + native Swarm member (identity NEVER to be altered during development) |
| VPS-2 | Third physical development F-Node |
| VPSxxx | Future operator-selected Production Beta host (deployment is the operator's manual ceremony, AFTER all applicable gates) |

One NetworkID, one fleet, install = membership (ToS-gated), full Controller root administration via the audited executor. Zero-relay fabric stays BLOCKED pending network assets (no purchases without authorization).

## 6. Acceptance gates

The V20 acceptance gates and their honest outcomes are recorded in `report/2026-12-14-v20-execution.md`. Verdict scale unchanged: a CLI pass is not binary replacement; green CI is not production acceptance; a control plane is not payload distribution.
