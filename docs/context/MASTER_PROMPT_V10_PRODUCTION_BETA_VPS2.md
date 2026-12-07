# MASTER PROMPT V10 — Production Beta VPS-2 execution (durable record)

Date: 2026-12-07 (WIB). Operator decision record for the V10 session;
the binding interpretation of every item below lives in
[CONTRACT.md](../../CONTRACT.md) (§0.4, §0.6, §0.7 and the V10 notes in
§3/§7). Credentials are NEVER recorded here (they travel only through
operator-controlled channels per the security rules).

## 1. Mandate

Bring the repository to **PRODUCTION BETA READY** for the **VPS-2**
deployment and real-world validation: continue from the actual repository
state (audit baseline main `7418125`, 2026-12-07), do not redo finished
work, no over-engineering, fastest correct path. The priority is the
critical path until VPS-2 is a real Swarm member and ONE unmodified
official client session is served by multiple physical nodes with real
DL/UL payload contribution — the CONTRACT §0.7 target (V9), with the V8
ingress-relay as the working INTERMEDIATE fallback that must never be
presented as final.

## 2. Operator instructions implemented in the V10 session

1. **Trust bootstrap (master prompt §6.4).** A managed Swarm Node must
   always obtain the controller signer trust anchor through a verifiable
   path; the anchor may not remain a commented-out template line; nodes
   fail closed when the bootstrap is invalid; the release-signing key and
   the controller identity key are never mixed; no unnecessary operator
   config burden. → IMPLEMENTED: `signer_pub` in the signed discovery
   envelope (internal/control/api.go) + installer
   `bootstrap_trust_anchor` (manual key > verified fetch with signature/
   locator/expiry checks + printed fingerprint > CONFIG_INVALID
   fail-closed). CONTRACT §3/§7 carry the dated notes. Lab L4 + B-series
   (installer lab) prove the pin and all fail-closed negatives.
2. **Controller endpoint reality (master prompt §6.6).** The live VPS-0
   control plane serves HTTP on 8080 (verified 2026-12-07; its own signed
   discovery advertises `master_api: http://…:8080`); templates must not
   ship an https:// URL the live endpoint cannot serve. → FIXED in
   templates/env.node, templates/env.controller, .env.example with a
   dated switch-to-https note.
3. **V9 data-plane investigation (master prompt §4.3 / CONTRACT §0.7).**
   Evaluate candidates experimentally, not theoretically; lab first,
   official unmodified client, per-node independent counters, honest
   labels. → The C-1 (anycast/ECMP VIP) candidate now has a reproducible
   netns lab with the official client in CI
   (`tests/v9/ecmp-lab.sh`, job `v9-lab`); C-3 (DSR family) remains
   unimplemented pending C-1 verdicts; see
   [distributed-data-plane-research.md](../architecture/distributed-data-plane-research.md).
4. **Real official-client testing against the live fleet.** The operator
   directed hosts-override testing of the official CLI against the live
   servers (server IDs → 45.126.249.250 / VPS-0). → Fresh PASS evidence
   recorded in [report/2026-12-07-v10-execution.md](../../report/2026-12-07-v10-execution.md):
   baseline VPS-1 session, and a distributed session with the sandbox
   ingress + live VPS-1 backend (per-node DL+UL attribution).
5. **Repository hygiene.** Accidental committed binaries are defects. →
   The 9.9 MB root `scalelab` binary removed from the index;
   `.gitignore` broadened (F37).

## 3. Binding constraints (unchanged)

- Official unmodified Ookla clients only (CONTRACT §0.1); no result
  manipulation; non-publishing procedures for candidate testing.
- One Master Controller (VPS-0), Swarm Nodes on VPS hosts, optional
  Cloudflare Guest Discovery Worker (shared, discovery-only).
- VPS-0/VPS-1 are protected: no destructive changes without explicit
  operator authorization; VPS-2 mutates only after operator
  authorization; UAEG untouched; credentials never in the repo/logs.
- ToS `tos-2026-11-29`; F32/T21 root-equivalent authority WITHDRAWN —
  never re-implement; `--admin-authorized` covers only the bounded typed
  set drain|resume|restart|repair|diagnostic.
- Every pushed commit green on its exact SHA (T23); no CI bypasses, no
  `continue-on-error`, no skipped checks; fix root causes.
- No release may be cut without the operator-held signer keypair #5
  (fingerprint in CONTRACT §9); never mint a new private key in an agent
  sandbox; offline rotation ceremony before production-final.
- 8080 is the only mandatory inbound Swarm port; installer UX stays
  config-first, two files, same command rerun.

## 4. V10 session state (what the next session inherits)

- Baseline at session start: main `7418125` (V9 docs milestone), all 11
  PRs merged (squash), release `v1.4.0-beta.3` (does NOT contain V8
  source), CI 2 jobs green at HEAD.
- Delivered by the V10 session (see the execution record for exact
  SHAs and CI run IDs): trust-bootstrap (F35), endpoint templates (F36),
  binary hygiene (F37), documentation re-sync (F38), the V9 C-1 ECMP lab
  + CI job, and fresh official-client evidence.
- Still open (honest):
  - V9-A1..A8 final verdicts: the C-1 lab must produce sustained CI
    evidence, then ≥3-node scale, then a REAL anycast/L4 pilot under
    operator authorization (provider/paid dependency = operator
    decision). NO-GO for §0.7 remains until then.
  - VPS-2 deployment: operator-only, from a NEW signed release cut by
    the operator with keypair #5 (beta.3 predates V8/V9/V10 source).
  - Live VPS-0 controller does not yet serve `signer_pub` (pre-V10
    binary): updating VPS-0 is operator-gated; manual STS_TRUST_PUB
    remains the documented path until then.
  - Real-host systemd reboot/crash soak, typed-maintenance real-host
    authorization evidence, offline signer rotation ceremony, SLSA
    provenance — all operator-gated (CONTRACT §9).

## 5. Next-session entry point

Read [START_HERE.md](START_HERE.md) → CONTRACT (§0.6/§0.7 + V10 notes)
→ [report/2026-12-07-v10-execution.md](../../report/2026-12-07-v10-execution.md)
→ CURRENT_STATE →
[distributed-data-plane-research.md](../architecture/distributed-data-plane-research.md).
Then: verify the `v9-lab` CI evidence on the latest main SHA; if green
and stable, prepare the C-1 real-pilot proposal (provider options +
costs) for the operator; otherwise fix the lab at the root cause. VPS-2
deployment proceeds only from the operator's signed release and explicit
authorization.
