# V67 Worker Qualification — Forensic Correction (§7.1) and Scheduler Semantics

**Workstream:** V67 §7.1 (mandated correction of the V66 qualification)
**Commit:** `c9434dd` (workerqual.go rewrite + Member.ActiveSessions + tests)

---

## 1. The four V66 findings and their corrections

| V66 finding | V67 correction |
|---|---|
| ProviderOK was only ClassificationOK && DirectClientOK | `provider_restriction` is its own leg (draining = FAIL; no signal = PASS); classification conflict FAILs its own leg — no derived booleans |
| SessionLoadOK used LastSeen freshness, not actual session load | `session_load` is now the REAL load: armed measurement sessions from the heartbeat's loss-session report — new `Member.ActiveSessions` + `Member.ActiveSessionsAt`, populated in the heartbeat handler (digest-verified reports); `evidence_freshness` is the separate leg for heartbeat age |
| ReachabilityOK presented the controller-side HTTP probe as client reachability | renamed `controller_reachability` with an honest reason string; `direct_client_reachability` is its OWN leg with status **UNKNOWN** (no evidence channel exists — the controller's vantage is not a client's) |
| CapacityDL/UL (EWMA of measured throughput = current LOAD) was used as capability | `LoadMbpsDL/UL` recorded as LOAD on the verdict; `direction_capability` = PASS only with recent serving evidence (EWMA>0), **UNKNOWN when idle** (capability unproven, not disproven); `headroom` = UNKNOWN (no provisioned limit channel) |

## 2. Tri-state legs + assignment classes (the fail-closed structure)

Every leg is `pass | fail | unknown` with a bounded reason. **UNKNOWN is never promoted to PASS.** Which legs are REQUIRED depends on what the authorization is FOR:

- **`c3-research`** (the operator-acknowledged research posture, `STS_C3_RESEARCH=1`): required = {target_identity, authorization, classification, health, controller_reachability, provider_restriction, evidence_freshness, client_family, transport, serving_authority}. Serving proof and headroom are RECORDED, not required — the proven lab path (C01/C12/C02/C012) issues leases to idle workers, so requiring serving evidence would break it; traffic arrives via steering so direct-client reachability is not consulted.
- **`native-direct`** (a worker the client connects to directly — the production target class): required = everything, INCLUDING direct_client_reachability, direction_capability, session_load, headroom → **every native-direct cell fails closed today** with the honest UNKNOWN reasons. This is the truth: no native-assignment evidence channel exists in the product yet (the web-handoff lab is the mechanism reference, unwired).

`working under load never rewards being busy`: the verdict carries LoadMbps + ActiveSessions so a future scheduler prefers the LEAST loaded node; the V66 inversion (busy looked more qualified) is structurally gone.

`serving_authority`: the C-3′ steering lease is the DL serving authority (V65-8.2); UL has NO lease-backed authority (the client's UL terminates at the pinned endpoint) — recorded as a FAIL leg for UL cells rather than pretending a lease covers it.

## 3. What the heartbeat now carries (evidence channel)

`ActiveSessions` = count of ARMED sessions in the digest-verified loss-session report (bound 16 → "16+" semantics), `ActiveSessionsAt` = the heartbeat's own At. This is the first ACTUAL-load signal in the membership record — populated for every daemon with the native plane wired (all current versions).

## 4. Tests (all green)

- `TestQualificationResearchClassIdleWorkerEligible` — idle worker eligible in research class; capability UNKNOWN recorded
- `TestQualificationNativeDirectFailsClosedOnUnknown` — the production class fails on the UNKNOWN legs (direct_client_reachability, headroom)
- `TestQualificationSessionLoadIsTheRealOne` — fresh report PASS + count carried; stale report UNKNOWN
- `TestQualificationSeparatedFailLegs` — each concern disqualifies independently (conflict, draining, stale, unreachable, ghost, target-itself, family, transport)
- `TestQualificationUnknownClassFailsClosed`
- `TestQualificationMatrixGridAndFormat` — grid = direction × family × class; exactly ONE eligible cell (research dl×cli)
- `TestSteerSchedulerDynamicEligibilityDefault` — updated to corrected semantics (idle member eligible; stale/ghost refused)
- `TestWGR2RelayKeyRetirementFloor` — see the WGR3 report

## 5. What this changes for scheduling

The scheduler (`scheduleSteerLocked`) consumes the c3-research verdict — behavior for the research posture is preserved (the C-3′ lab path keeps working; idle workers get leases). The withdraw note now carries the failed required-leg reasons verbatim (audit surface). The `QualificationMatrixLocked` operator surface renders both classes — the native-direct column is the honest "what is still missing" list for the production goal.
