V46 RC — X-series real-fleet closure + updater state-consistency.

Distribution-corridor verdict (runtime, real fleet): mid-session timeout class ABORTS the session (X4b, same output as refusal X1 in V45); per-connection delay-race does not exist at engine level (X5 x4 sweeps, all payload stays pinned); selection-time timeout failover IS proven on the physical fleet (X4a/v6 — availability property, pins a whole session to one host). Distribution C remains TECHNICAL NO-GO — real-fleet confirmed on pinned official clients 1.2.0.84/1.3.0.102.

Updater V46 §10.1 — rollback state consistency (closes live finding V45-09): LKG sidecar version+sha256 on every save; atomic state commit; manual binary-swap detection + atomic realignment + same-run re-convergence through the signed channel; first-class `--rollback` subcommand (LKG digest validated, fail-closed on tampered/missing sidecars); tamper guard unchanged. New lab cases U12/U13/U14/U14b; installer+updater lab ALL PASS (227).

Built + signed on the operator VPS-0 with release signer keypair #6 (anchor b1c483c6cfc47f2f13dfa23abd08273d7f782970a627b7a57fa1c3be010bbc45). CI run #51731663271 SUCCESS on the exact tag SHA b2f63f2. Deterministic double-build per arch; per-arch Ed25519 signed manifests; SHA256SUMS; SBOM; BUILD_PROVENANCE.
