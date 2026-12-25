# V47 Operator Decision Queue

**Document ID:** SSC-V47-QUEUE · **Date:** 2026-12-25
Continuation of `docs/operations/operator-decision-queue-2026-12-25.md`.
Every decision below belongs to the operator alone (CONTRACT §0; V34 §8
preamble).

## New in V47

| ID | Decision needed | Context | Agent recommendation (non-binding) |
|---|---|---|---|
| V47-Q1 | **Release vehicle for the attribution/parity fix (V47-C1/C2).** Run the RC ceremony (`v1.6.0-beta.6`, precedent V45 §5.1 / V46 §3: release-prep, signed kit, tagged release, signed update path to all three nodes) or hold the fix for the next cycle. | The fix is lab-proven end-to-end (E7/E8: official clients 1.3.0.102 AND 1.2.0.84, EXIT=0, zero unattributed TCP payload bytes, reference-parity reject paths; full local suite green). Until deployed, production 1.3.0.102 sessions keep producing unattributed TCP rows (V46-09 class). | Release beta.6 and deploy via the signed path; afterwards record ONE honest nonpublishing 1.3.0.102 fleet attempt to bank the first fully-attributed production row (evidence-chain validation only — NOT a G3 claim; no §0.7 assertion may be made from it). |
| V47-Q2 | **First fully-attributed fleet attempt** (after V47-Q1): include it as a standing evidence row in the next strict gate run. | Judge R7 will now pass for such rows instead of NOT_VERIFIED; the attribution chain is the V47 deliverable. | Yes, as part of Q1's deployment session; keep it nonpublishing and single-attempt. |
| V47-Q3 | **denyInvalid / async-token-validation parity.** The reference validates the RS256 token asynchronously and retracts the session (with `clientAuthToken.denyInvalid=true` it also disallows the connection — decoded E5/E2c). The native daemon has no Ookla trust material and validates structure only (documented deviation). | Options: (a) keep the deviation (recommended — the Swarm cannot obtain/maintain Ookla's verification keys, and clients complete identically); (b) implement a configurable "retract sessions on unparsable/absent key" mode for strict parity runs. | (a). Revisit only if an operator-obtained key source ever exists. |
| V47-Q4 | **Instrument-integrity note for the record:** the V45/V46 mock lowercased UDP uuids before logging; all historical evidence files remain untouched (history preserved), but analyses must not cite the lowercase appearance as client behavior (wire = UPPERCASE). | Recorded in `V47_REJECTED_HYPOTHESES.md` #17. | Acknowledge; no action. |

## Carried (unchanged status; V46 §6 / queue 2026-12-25)

- G6 operator sign-off (BETA_READY remains NO).
- G3 formal disposition — the V30 clause ("no BETA gate may rely on
  multi-worker contribution") remains the operator's instrument; V47's
  attribution closure does NOT change the distribution verdict.
- U-15 Host Tester (Ookla portal); U-01 encrypted engine (vendor);
  public permanent multi-A on the registration hostname (operator DNS
  decision; runbook exists); VPSxxx manual deploy.
- VPS-2 hygiene: nPerfServer workload + 5-min loopback cron (C5 dedicated
  host concern; attribution class-peer separation mandatory); master
  domain drift in VPS-2 `.env`.

## Watch (agent-observable; no operator action unless triggered)

- D5/D6 live-config keys + CLI channel + server-software channel —
  re-probed 2026-12-25, all UNMET. The V47 instrument
  (`report/evidence/v47-re-hello-differential/lab-tools/`) makes a
  release-day hello differential cheap; recommend re-probing whenever a
  new client version appears.
