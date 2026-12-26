# REQUIREMENT TRACEABILITY — V50 session register

**Session:** V50 (2026-12-27) — security-backlog closure + dual release ceremony + fleet hygiene.
**Baseline:** `main` `bd3f3fc` (V49 final). **Commits:** `39116b7` (code+tests+RC beta.8) → docs closing.
**Mandate:** operator full-completion class (V45 §1 precedent). All rows below are EXECUTED results with evidence; no row is a plan.

## Mandate rows

| ID | Requirement (source) | Status | Evidence |
|---|---|---|---|
| V50-1 | V49-Q1 release vehicle for v1.6.0-beta.7 (agent recommendation (a): run the RC ceremony + signed fleet deployment promptly — the crash-class defect argues for it) | **EXECUTED** — kit built+signed on VPS-0 (keypair #6), 13/13 chunked transfer double-verified, GitHub release 498829674 (13/13 live URLs byte-identical), fleet deployed VPS-1→VPS-2→VPS-0 through the signed update path, 3/3 committed beta.7, registry 456 healthy, signed discovery live, external hello 200 ×3 | [beta7-release-ceremony.md](evidence/v50-security-closure/beta7-release-ceremony.md) |
| V50-2 | V49-Q2 item 1 (HIGH): unauthenticated node-side task-status reads | **CLOSED** — admintask.StatusQuery (signed, bound, 90s TTL, nonce cache) + executor status_signed/sign_status ops + mux X-Status-Query gate (uniform 401, no enumeration) + controller per-poll signing; 12 new tests | §C of the execution report; internal/admintask/statusquery_test.go, internal/executor/statusquery_test.go, internal/control/node_mux_v50_test.go |
| V50-3 | V49-Q2 item 2: plain-HTTP TOFU bootstrap | **CLOSED** — installer fails closed without STS_TRUST_PUB or the explicit STS_ALLOW_HTTP_TOFU=1 override; lab rows U17 (default refusal) + U17b (pinned-anchor path) | installer/install-core.sh; tests/installer/run.sh |
| V50-4 | V49-Q2 item 3: routelink lease verification + Iface validation | **CLOSED** — executor re-verifies the controller-signed lease (signature/binding/expiry/field match) against its own pinned controller_pub; Iface structurally validated; add fails closed without the anchor; del stays cleanup; 6 new tests | internal/executor/routelink.go + statusquery_test.go (V50-S3 battery) |
| V50-5 | V49-Q2 item 4: inbound gossip/peerloss rate limiting | **CLOSED** — per-IP token bucket (600/min default, burst 300, bounded table, env-tunable); CI scale-lab (100 daemons) GREEN with the limiter live | internal/control/node_mux.go; CI run on the pushed SHA |
| V50-6 | V49-Q2 item 5: durable writes (fsync) + root-owned update-critical state | **CLOSED (fsync + installed_version/journal ownership)** — internal/durable.WriteFileAtomic at every control-plane persist site; auto-update.sh fsync chain + root-owned installed_version/.sha256/update.txn. Residual (documented): the state DIR remains daemon-writable for registry/locator/identity — an architectural change with operational trade-offs, kept open honestly | internal/durable/; auto-update.sh; §C residual note |
| V50-7 | V49-Q3 fleet hygiene (dedicated host §0.2.2) | **EXECUTED** — VPS-2 legacy beta.1 tree removed (backup), measurement crons removed (backup), nPerfServer stopped+disabled both workers (reversible, rollback documented); VPS-1 .env normalized to the canonical domain (backup, re-seeded, heartbeats resumed); ZeroTier kept (management infrastructure) | [fleet-hygiene-v50.md](evidence/v50-security-closure/fleet-hygiene-v50.md) |
| V50-8 | Continuity contract: fresh watch cycle, artifact channel FIRST | **EXECUTED** — CLI channel 403 persists (H-V49-08); NEW honest note: OoklaServer stable channel now also AccessDenied from this vantage (H-V49-08 extension); live config D5/D6/W4 ALL ABSENT; saveTestResultUrl present; EVERY reopening condition UNMET | [watch-cycle-2026-12-27.md](evidence/v50-security-closure/watch-cycle-2026-12-27.md) |
| V50-9 | Release discipline: RC v1.6.0-beta.8, full battery, CI green on exact SHAs, ceremony + deployment | **EXECUTED** — battery rows §F; CI GREEN on every pushed SHA: `39116b7` == tag `v1.6.0-beta.8` (run #52012796383 attempt 2 — attempt 1 failed only on the two tag-dependent T6p rows pre-tag, re-run green after the tag push per the beta.6/beta.7 precedent) and `6ebd59d` (docs; run #52019869686, build-test + scale-lab success); ceremony executed per the beta.6/beta.7 precedent (kit on VPS-0 signer #6; releases 498829674/498923720; 13/13 live URLs byte-identical each; fleet deployed through the signed path, 3/3 committed per release) | execution report §D/§F; releases 498829674 + 498923720; evidence bundle |
| V50-10 | Honesty discipline: evaluator/thresholds untouched; frozen files untouched; acceptance not overstated | **HELD** — R15 counterexamples re-run PASS; BETA_READY stays NO (G3 honest FAIL, G6 operator); no published results; credentials excluded from repo/evidence | §G/§H of the execution report |

## Gate rows (unchanged where no new evidence)

| Gate | Status | Basis |
|---|---|---|
| G1 | PASS | unchanged (no new official-client incident; the two V49 attributed rows stand) |
| G2 | PASS | parity/differential chain unchanged; V50 changes touch only degenerate/hostile-input bounds + control-plane surfaces (all pre-existing parity tests pass unmodified) |
| G3 | FAIL (honest) | the distribution mechanism remains absent; every reopening condition UNMET (V50 watch) |
| G4 | PASS | resilience suite green (V46/V47/V49 basis; V50 changes ship with the full local battery + CI green) |
| G5 | PASS | deployed basis advances: fleet on v1.6.0-beta.7 then beta.8, releases published with verified URLs |
| G6 | NOT_VERIFIED | operator sign-off (unchanged — operator-only) |

**BETA_READY = NO · VPSxxx LOCKED** (unchanged; the remaining path is the operator's G6 sign-off + G3 disposition under the V30 clause).

## Non-claims

- The V50 security work is NOT a claim that the control plane is now "fully hardened" — the documented residuals stand (state-dir ownership model, offline root-of-trust ceremony, control-plane mTLS).
- The hygiene actions are NOT a claim of provider-side compliance — nPerfServer is disabled locally and reversible; whether the provider requires it is an operator/provider question.
- No official-client session was launched this session (AUD-36/44 discipline; the two V49 production rows remain the standing evidence).
