# V45 G-gate evaluation on the actual state (strict evaluator, RC v1.6.0-beta.4)

Run: `sessioneval gate -bundle gate-bundle.json -json gate-result.json`
(exit 2 = NOT_VERIFIED — the honest aggregate). Bundle bound to RC
`v1.6.0-beta.4` = `f1dcec3dbc2ac9f730528afe3aa5f6d3ab38df36` (CI run
#51702262472 SUCCESS on the exact SHA; digests amd64 `3d468f07…f77198f` /
arm64 `aa3543cb…5630cc6`; signed manifest verified
`1b62c5f0…98a9126f9`; installer lab + updater lab PASS — and the updater
path is ADDITIONALLY proven LIVE: all three fleet nodes converged to this
exact RC through the signed auto-update path 2026-12-25 08:47–08:48 WIB).

## Verdicts

| Gate | Verdict | Basis |
|---|---|---|
| G1 client integrity | **PASS** | P1 option (a) ratified (V45 addendum §1.1) + P4 option (a); pinned client set (1.2.0.84 + 1.3.0.102); a real non-synthetic client-evidence row bound to the RC SHA (live-r45-3m120: exit 0, persisted=false verified from the client's own result JSON, explicit selection of 75239, official nonpublishing mechanism per the ratified instrument lane); publication incidents resolved by the ratified lane |
| G2 Sasaran A parity | **PASS** | parity PASS + inspectable differential evidence (v37 aud38-campaign raw.json digest-bound); U-03 resolved (V24), U-14 live rerun CLOSED this session (v45-u14-webclient evidence), U-16/V35-obs-01 ratified option A (V45 addendum §1.3); U-15/U-01 formally dispositioned as external (operator-portal / vendor — addendum §3, honestly recorded, not silently dropped) |
| G3 Sasaran B §0.7 | **FAIL** | the four combinations (01/12/02/012) are not coverable: X1 REFUTED at runtime this session (official client 1.3.0.102 aborts on mid-session refusal under multi-A; the dial cursor advances only at selection-time dials — S3 ×3 proves B5, X1/X1dl/X2 prove the refutation). Distribution C = TECHNICAL NO-GO, now RUNTIME-CONFIRMED. Formal disposition follows the V30 clause (CONTRACT §0.4 bracket: no BETA gate may rely on multi-worker contribution without a proven client-usable mechanism) — recorded at the operator layer (V45 addendum), the evaluator itself is NOT weakened |
| G4 resilience | **PASS** | live drill on the dev cluster (P7 authorized): restart ×3 via the signed path + automatic rejoin; 93 s controller outage with both worker nodes serving throughout + full recovery; real rollback + tamper-guard fail-closed + signed re-convergence; security rows green |
| G5 release | **PASS** | the RC kit: deterministic double-build per arch, Ed25519-signed manifests (keypair #6, VPS-0), SHA256SUMS/SBOM/PROVENANCE, GitHub release 496814200 with live-URL byte-identical verification, CI green on the exact SHA |
| G6 handover | **NOT_VERIFIED** | traceability consistent + reviewer primary evidence + VPSxxx runbook complete — but the operator acceptance sign-off is the operator's own ceremony and remains open (honest: the blanket completion mandate does not substitute the explicit dated sign-off) |

## Aggregate

`overall: NOT_VERIFIED` (exit 2) — the honest state after V45: every
agent-executable gate closed; the two remaining items are (1) G3, blocked
by the stock official client's own dial semantics (runtime-refuted this
session; D5/D6 watch active) and formally dispositioned under the V30
clause, and (2) G6's operator sign-off ceremony.

## Attempt row

`live-r45-3m120` — genuine registered-endpoint official-client session
against the fleet running the EXACT RC build (v1.6.0-beta.4, VPS-1
serving): exit 0, persisted=false, DL 495.7 MB / UL 113.2 MB, full
uuid server-side attribution (judge: dl_done 256 MB + ul_done 64 MB +
192 udp_loss on the session = result_id; attribution within tolerance
108.4%/101.2%). Judge verdict FAILED on the per-direction host minimum
(1 physical host) — the honest single-node shape; the client-integrity
checks all pass, which is what G1 consumes.
