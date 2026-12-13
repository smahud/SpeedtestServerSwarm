# V20 REA Investigation Report (Phase 2)

**Date:** 2026-12-14 · **Mandate:** V20 Part 2/3 (REA forensic investigation)

## 1. Verdict

**BLOCKED — environment lacks the required tooling and artifacts.** The V20 mandate requires a structured REA investigation of the reference OoklaServer binary before implementation claims. This session cannot perform it:

1. The `reverse-engineer-anything` (REA) skill is **not installed** in the agent environment (skill inventory verified — see `docs/research/rea/EVIDENCE_INDEX.md` §1).
2. The reference OoklaServer binary (`2.11.5.2 / 2026-06-04.1737.7d0993d`, SHA-256 `f19e5ed2…`) is **not present**, and re-downloading vendor artifacts was not part of this session's authorization.
3. Per the mandate: *"If REA is unavailable, report the precise limitation. Do not claim reverse engineering has been completed using guesses or strings alone."* — this report is that precise limitation. **No new binary-level evidence is claimed.**

## 2. What was done instead (and is NOT REA)

- The `morluto/rea` methodology repository was read (SKILL.md and the reference set: native-and-artifacts, runtime-observation, evidence-workflows, environments, connection-and-recovery) and is recorded as the REQUIRED workflow for the future authorized campaign.
- The complete historical evidence base was re-indexed (see `docs/research/rea/EVIDENCE_INDEX.md`): the pinned upstream `smahud/SpeedtestServer` v1.7.0 carries the prior sessions' STATIC/DECOMPILED/RUNTIME/DIFFERENTIAL/OFFICIAL-CLIENT evidence for the same reference version, including the production web-client verification (2026-11-26/27) that V20 used to remediate the web-client lane.
- Every V20 implementation in this session is derived from that recorded, evidence-classed material and is tested against the *verified contract*, never against the binary — statuses are honestly `PASS_LAB`, not `PASS_DIFF`.
- The reference-artifact manifest and the unknown-behavior register were created (`docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md`, `UNKNOWN_BEHAVIOR.md`).

## 3. What a real REA campaign must cover (Phase 2 backlog, unchanged from the mandate)

1. Complete executable/subsystem inventory of the reference daemon; 2. process architecture (Manager/Ward); 3. listener architecture; 4. encrypted-binary protocol; 5. NetGauge command handling; 6. HTTP request handling; 7. WebSocket/WSS; 8. UDP loss; 9. TLS/certificate management; 10. configuration loading; 11. authentication; 12. metrics/external services; 13. update/maintenance; 14. resource/lifecycle. Evidence exported via the REA evidence workflows; every conclusion classed (STATIC/DECOMPILED/RUNTIME/NETWORK/DIFFERENTIAL/OFFICIAL_CLIENT/INFERENCE/UNKNOWN).

## 4. Precondition checklist for the operator

- [ ] Provide the reference binary (authorized channel) in the REA-equipped environment (SHA-256 re-verified against the manifest).
- [ ] Install/connect the REA toolchain (skill or repo runtime).
- [ ] Authorize the isolated lab for runtime/network observation.
- [ ] Then: re-run Phase 2, refresh the compatibility matrix evidence column from PASS_LAB → PASS_DIFF where applicable.
