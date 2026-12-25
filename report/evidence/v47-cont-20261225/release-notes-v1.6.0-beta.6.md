V47 RC — session-identity attribution closure (TCP-path) + protocol parity.

The official CLI 1.3.0+ 3-token hello (`HI <uuid> <RS256 JWT>`) now registers the session on the native daemon exactly like the reference accept-path: uuid-argument validation, per-connection session registration (`cs.uuid`, `registerSession`, `GuardRegisterConn`), the reference's JWT parse gate (header/claims must be base64url JSON; signature segment unconstrained), and bad-uuid-arg -> ERROR (not a strike). This closes the V46-09 attribution gap: official-client TCP measurement payload is now attributed to the session UUID for BOTH client generations (lab end-to-end 1.3.0.102 and 1.2.0.84: EXIT=0, persisted=false, zero unattributed TCP payload bytes; reject-path boundary identical to the pinned reference OoklaServer 2.11.5.2), and the first fully-attributed production fleet row is banked on v1.6.0-beta.6 (result 95cab2ee-…, 865,602,402 node payload bytes, 100% UUID-attributed, zero unattributed). The WebSocket-lane DOWNLOAD handler now also feeds the per-session download registry (the F04 guard census / DownloadSummaries were blind to WS bytes — audit finding, fixed; regression test included).

Documented deviation (unchanged, now explicit at the implementation site): the offline daemon performs no async RS256 signature validation — no Ookla trust material — so registration is unconditional (the reference retracts only after its async validation fails).

Distribution verdict (unchanged): no distribution mechanism exists in the completed protocol model for the pinned clients under the frozen constraints — Distribution C remains TECHNICAL NO-GO (V47 architecture-candidates NO-GO reconfirmed with the full state machine; watch keys absent on the 2026-12-25 re-probe; CLI 1.3.0.102 still newest). The strict gate on this RC: G1 PASS · G2 PASS · G3 FAIL (honest) · G4 PASS · G5 PASS · G6 NOT_VERIFIED (operator sign-off).

Full battery on the release SHA: build/version-coherence/gofmt/config-parity/R15/ngp12/AUD38/E3-replay/vet/unit/e2e/race/cross-build/shell-syntax/installer+updater lab (incl. T6p + M6)/guest (tsc + vitest) ALL PASS; scale lab ALL TARGETS MET (this tag's CI scale-lab job).

Built + signed on the operator VPS-0 with release signer keypair #6 (anchor b1c483c6cfc47f2f13dfa23abd08273d7f782970a627b7a57fa1c3be010bbc45). CI run #51787355463 SUCCESS on the exact tag SHA a907ab6. Deterministic double-build per arch; per-arch Ed25519 signed manifests; SHA256SUMS; SBOM; BUILD_PROVENANCE.

(This is the verbatim body of the published GitHub release 497334313.)
