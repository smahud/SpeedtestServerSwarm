# REA — Evidence Index

**Document ID:** SSC-REA-EVIDENCE-V20
**Date:** 2026-12-14
**Status:** operative. Every behavioral claim in `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` must trace to an entry here or be classified INFERENCE/UNKNOWN.

## 1. REA tooling availability (V20 session — precise limitation)

- The `reverse-engineer-anything` (REA) skill is **not installed** in the V20 agent environment (`skills/` inventory verified 2026-12-14: ASR, LLM, TTS, VLM, agent-browser, charts, docx, fullstack-dev, image-*, pdf, pptx, site-deploy, skill-creator, skill-finder-cn, task-review, video-understand, xlsx).
- The `morluto/rea` repository (read-only, cloned at `b8c17aa8f9dad688834ac86a14d4e249c3afc201`) documents the methodology (SKILL.md + references: native-and-artifacts, runtime-observation, evidence-workflows, environments, connection-and-recovery) but its toolchain is not present in this environment.
- The reference OoklaServer binary is not present in this environment.
- **Consequence:** no NEW binary-level (static/decompiled/runtime) evidence was produced in V20. All binary-behavior facts below are carried by historical evidence recorded in the pinned upstream reference. The REA blocker is recorded in `report/2026-12-14-v20-rea-investigation.md`; binary re-verification remains a prerequisite for the 100%-replacement claim.

## 2. Historical evidence (carried by the pinned upstream reference `smahud/SpeedtestServer` v1.7.0)

| Evidence class | What it covers | Where it is recorded |
|---|---|---|
| `STATIC_EVIDENCE` / `DECOMPILED_EVIDENCE` | symbol/function inventories, strings (config keys, host-API endpoints, UA patterns, identity strings), Manager/Ward architecture | `reverse-engineered/strings/KEY_STRINGS.md`, `reverse-engineered/documentation/ARCHITECTURE.md`, `reverse-engineering-batch/` (objdump/readelf/rizin/gdb/ghidra reports) |
| `RUNTIME_EVIDENCE` | probe batteries against the reference daemon (37-check differential), rev-4/5/6 labs | `validation/PROTOCOL_CONTRACT.md` ([V]/[P] markers), `validation/evidence/`, `validation/evidence/rea-lab-rev{4,5,6}/` |
| `DIFFERENTIAL_EVIDENCE` | daemon-vs-TS byte comparison: 35/37 identical, 2 expected non-differences | `validation/DIFFERENTIAL_MATRIX.md` |
| `OFFICIAL_CLIENT_EVIDENCE` | CLI 1.2.0.84: daemon baseline 3/3 exit-0; TS 3/3 exit-0 (plaintext fallback, packetLoss 0, persisted=false); 13 published runs incl. VPS-1 registration run (Server ID 75239, persisted:true) | `validation/OFFICIAL_CLI_RESULTS.md`, `validation/FINAL_REPORT.md` §E, `validation/PUBLISHED_RESULT_URLS.md`, `docs/SWARM_NODE_MODEL.md` §1.1 |
| Production web-client evidence | speedtest.net web client vs production 2.11.5/2.11.7: XHR endpoints, WSS UPLOAD_STATS stream (302 frames), raw UPLOAD frames, CORS requirement | `docs/WEB_CLIENT_REVERSE_ENGINEERING_2026-11-26.md`, upstream `NetGaugeEngine.ts`/`HttpApi.ts` verified-annotations (2026-11-27) |
| Empirical SSL behavior of the OFFICIAL binary | self-signed fallback, LE 401, user-pair load, key-mismatch fallback, missing-file fallback | `docs/research/ssl-props/OFFICIAL_BINARY_SSL_EVIDENCE.md` (in THIS repo) + runA–runI logs |

## 3. V20-session evidence (this repository, produced 2026-12-14)

| ID | Evidence | Class | Reproduce |
|---|---|---|---|
| V20-E1 | Verbatim code verification of the six V19 findings at HEAD `2a5cf91` (render non-atomicity, service-user TLS readability gap, missing SAN validation, parser last-wins, dead udpPorts, launcher pin incoherence) | STATIC_EVIDENCE (own code) | `git show 2a5cf91:…` + `report/2026-12-14-v20-initial-audit.md` |
| V20-E2 | Full local gate matrix on the V20 tree: gofmt clean, go vet clean, unit tests (11 packages incl. new V20 tests), e2e, race, cross-build amd64+arm64, config parity (16/16), installer+updater lab (ALL PASS incl. 12 new V20 checks) | INTERNAL_TEST (lab) | commands in `report/2026-12-14-v20-execution.md` §tests |
| V20-E3 | New web-client-lane contract tests (UPLOAD_STATS stream shape, raw upload frames, WS DOWNLOAD 0, WS HELLO 43-B frame, frame-limit boundary, CORS/CSP/keep-alive, /getip /ping /capabilities /hello /download /upload-stats) | INTERNAL_TEST (against the [WEB]-verified contract) | `internal/native/v20_webclient_test.go`, `internal/httpapi/webclient_test.go` |
| V20-E4 | CI 4/4 green on the final V20 SHA (build-test, scale-lab, v15-lab, v9-lab) | CI | GitHub check-runs API for the pushed SHA |
| V20-E5 | Duplicate-key rejection + reference/template file compatibility | INTERNAL_TEST | `internal/configfile/duplicates_test.go` |

## 4. Evidence honesty rules (unchanged)

An inference is not a verified fact. An absent feature in the matrix is not proof it does not exist. A passing unit test is not differential evidence. `NOT_RUN` stays `NOT_RUN` until real evidence exists.
