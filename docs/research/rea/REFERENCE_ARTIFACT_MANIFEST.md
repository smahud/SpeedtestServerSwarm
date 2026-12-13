# REA — Reference Artifact Manifest

**Document ID:** SSC-REA-ARTIFACTS-V20
**Date:** 2026-12-14
**Status:** operative. Records the reference artifacts for the binary behavioral-replacement objective and their provenance. **None of these artifacts are stored in this repository.**

## 1. Reference daemon

| Field | Value |
|---|---|
| Product | OoklaServer (official Ookla daemon) |
| Version | 2.11 (2.11.5.2) |
| Build | 2026-06-04.1737.7d0993d |
| x86-64 binary SHA-256 | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` |
| Official tarball SHA-256 | `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` |
| Distribution channel | `https://install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz` |
| Format | ELF64 x86-64, static-pie, stripped, 15,550,832 B; C++ (Boost + POCO + OpenSSL); multi-process Manager/Ward with shared-memory IPC |
| Provenance | downloaded 2026-11-04 from the official channel; all five platform binaries re-downloaded and verified byte-identical on 2026-11-05 (historical repo, `validation/REFERENCE_BINARY_MANIFEST.md`) |
| V20 session status | NOT re-downloaded / NOT re-verified (artifact not present in the V20 agent environment; availability through the authorized channel was not re-checked). All V20 work uses the recorded historical evidence. A REA re-verification campaign requires the operator to supply the artifact in an authorized analysis environment. |
| Redistribution | FORBIDDEN in this repository (rights not established; vendor binaries excluded per NOTICE and SOURCES.md) |

## 2. Reference client (CLI)

| Field | Value |
|---|---|
| Product | Speedtest by Ookla (official CLI) |
| Version | 1.2.0.84 (ea6b6773cf), Linux x86-64 musl |
| Tarball SHA-256 | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` |
| Binary SHA-256 | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` |
| License posture | proprietary EULA accepted at runtime (`--accept-license`); never modified, never redistributed |
| V20 session status | not present in the V20 agent environment; official-client acceptance is NOT_RUN for the V20 SHA |

## 3. Reference web client

| Field | Value |
|---|---|
| Product | speedtest.net web client (React bundle, speedtestJsEngine SDK 3.1.3, commit b6ba2b05) |
| Observed against | production OoklaServer 2.11.5 / 2.11.7 endpoints, 2026-11-26/27 (Playwright captures; upstream `docs/WEB_CLIENT_REVERSE_ENGINEERING_2026-11-26.md`) |
| Key verified surfaces | XHR lanes `/hello`, `/getip`, `/capabilities`, `/ping`, `/download?size=`, `POST /upload?guid=`, `/upload-stats`; WSS `/ws` with `UPLOAD_STATS <dur> <int> <idx>` JSON stream and raw `UPLOAD `-prefixed binary frames; CORS reflection REQUIRED |

## 4. Upstream learning-material pin (unchanged)

`smahud/SpeedtestServer` @ `v1.7.0` / `1a7629f5f3eab814510d0583b74f8dfd74479134` (2026-11-27) — documentation input only; nothing copied verbatim (no license at pin → original descriptions of verified behavior only; see `docs/learning_module/SOURCES.md` and `NOTICE`).

## 5. Version-comparison policy

If a newer official artifact appears: preserve this baseline, build a version-comparison matrix, and never silently change the reference version (V20 mandate §3.1).
