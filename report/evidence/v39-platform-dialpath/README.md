# V39 evidence bundle — cross-platform static research, 1.3.0 dial-path deep-dive, live-config watch, harness delivery (2026-12-24)

Session V39 continues the operator's 2026-12-24 reverse-engineering mandate
(the same mandate session V38 opened; "continue … do not fixate on one
method … within the project corridor"). Zero official-client launches
(AUD-36/44 held — the ratification request from V38 is still pending with
the operator); zero binary executions (strings/RTTI/readelf/objdump only);
zero host/DNS/Cloudflare/registration/fleet/UAEG mutation.

| File | Content |
|---|---|
| `static-findings-2026-12-24.md` | All STATIC-OBSERVED findings with addresses and method limits: cross-platform parity matrix, macOS transport stack (Network.framework, no MPTCP), Windows MSVC ABI, the 1.3.0 tunnel/Happy-Eyeballs dial layer, per-connect retry budget 6, the full `suite.*` config-schema cluster |
| `config-watch-2026-12-24.md` | Passive live-config capture (sanitized), CLI-channel negative probes (1.3.1–1.6.0 all 403; 1.3.0 still newest), web `engine=js` API shape, fleet DNS A/AAAA state |
| `environment-capability-2026-12-24.md` | THIS sandbox CAN host local TCP/UDP listeners (T1–T4), unlike the V38 sandbox — the physical blocker for the X-series lab is removed here; only the AUD-44 ratification remains |
| `harness-selftest-2026-12-24.md` | The V38-designed harness, actually delivered and validated: 25/25 protocol-conformance checks, 7/7 scenario machinery selftests (P, S1–S4, X1, X2) |
| `SHA256SUMS` | Digests of every official artifact reproduced/verified fresh this session (both Linux CLI pins, win64, macosx-universal + both fat slices, 5 FreeBSD pkgs, win64 exe) + digests of the raw session dumps (preserved with the session deliverables, not committed — V23 size-discipline precedent) |
| `xplatform-scan.json` | NOT committed (raw dump; sha256 `3ef637cf…` in SHA256SUMS; preserved with the session deliverables) — the condensed matrix lives in `static-findings-2026-12-24.md` |
| `config-cluster-1.3.0.txt` | NOT committed (raw 498-string dump; sha256 `a52732b6…` in SHA256SUMS; preserved with the session deliverables) — the load-bearing rows with addresses live in `static-findings-2026-12-24.md` F-5 |
| `lab-tools/` | The delivered harness: `netgauge_mock.py`, `ngtest_client.py`, `swarm_dns_lab.py`, `mock_conformance_check.py` + usage README (completes the V38 delivery gap) |
| `selftest-artifacts/` | Representative analysis.json + client-result.json copies from the validated scenarios |

Register: [report/REQUIREMENT_TRACEABILITY_V39.md](../../REQUIREMENT_TRACEABILITY_V39.md)
· Execution record: [report/2026-12-24-v39-crossplatform-dialpath-executed.md](../../2026-12-24-v39-crossplatform-dialpath-executed.md)
· Research register: [docs/research/official-client-crossplatform-and-dialpath-research.md](../../../docs/research/official-client-crossplatform-and-dialpath-research.md)
