# V58 — CI-flake hardening session: the two V55b-disclosed flake classes get their recorded engineering candidates (rr-alignment re-attempt class in the V53 DSR lab; fresh-port retry on no-error starvation in the UDP-binding test); watch re-probed from a NEW vantage (quiet where verifiable; host/ID lookups + external-8080 probes VANTAGE-BLOCKED); VPS-1 first-fleet probe executed and recorded

**Session ID:** SSC-V58 · **Date:** 2026-12-30 (WIB) · **Baseline:** main @ 403245b (V57
taxonomy reconciliation; pushed 2026-12-29T19:03Z). **Mandate:** the operator's standing
continuation instruction ("lanjutkan pekerjaan yg belum selesai ... jangan berhenti sampai
menemukan solusi dari kebuntuan"). **Scope held:** no evaluator/gate/threshold/locked-doc
change; no relay; no official-client launch (AUD-36/44); no host/DNS/Cloudflare/
registration/Ookla-channel mutation; zero secrets committed.

---

## 1. Why this session's work is the recorded "future engineering decision"

The V55b report (§8) disclosed TWO CI flakes, both green on attempt 2 with identical code,
and recorded the hardening candidate explicitly: "the candidate hardening is an rr-wheel
pre-alignment or a recorded re-attempt class in the lab — an engineering decision for a
future session, never a threshold change." V58 executes exactly that decision, plus the
same disclosed-retry discipline for the build-test starvation class:

1. **tests/v53/dsr-lab.sh — V58 rr-alignment re-attempt class.** The IPVS rr wheel is
   rebuilt per attempt (deterministic from slot 0), but the official client's
   per-connection traffic pattern is not: a rare alignment can leave a REQUIRED role with
   only-DL or only-UL payload in one session (the V55b C012 degenerate rr-split,
   run 52406583594 attempt 1). New helper attempt_floors(): when a session exits 0 but a
   required role misses the evaluator floor, the SAME combination is re-run up to
   V53_LAB_MAX_RR_RETRIES (default 2; 0 disables) times under a SUFFIXED label
   (C012-r2, C012-r3). Every run — failed and successful — stays recorded in
   v53-attempts.jsonl; usage is printed in the summary, logged, and annotated on the
   check run (disclosed per Part 18). Floors/thresholds are NEVER changed: after the
   budget is exhausted the miss is reported exactly as before (bad + faillog + annotation).
   The loss-coherence and no-inflation readers were updated to LAST-matching-row
   semantics over the base label or its -rN suffixes (regex), so re-attempted
   combinations are judged on their final recorded run.
2. **internal/native/v20_webclient_test.go (TestUDPPortsIndependentBinding) — no-error
   starvation now retries with fresh ports.** The V27 fix already retried on genuine BIND
   errors (fast, with the real reason) and widened the deadline for slow binds under
   -race. The V55b class (run 52410736374) was the OTHER branch: a full 30 s wait with NO
   error from ListenAndServe (loaded shared runner starved the readiness poll) — which
   fataled immediately on try 1. V58: the no-error timeout now retries with a fresh port
   set too (same disclosed-retry discipline, t.Logf on every retry), failing with the
   honest reason only after the 3-try budget is exhausted ("...on every fresh-port try").
   A genuine code defect still fails fast through the error path.

## 2. Local validation (honest)

* The new helper block was extracted VERBATIM into a mock harness and exercised in five
  scenarios: S1 first-try pass (1 attempt, 0 retries); S2 degenerate split recovered on
  -r2 (2 attempts, RR_RETRIES_USED=1); S3 permanent miss (exactly 3 attempts, 2 disclosed
  re-attempts, then bad()); S4 budget disabled via V53_LAB_MAX_RR_RETRIES=0 (1 attempt,
  immediate bad()); S5 unset LAST_* defaults to 0 safely. ALL PASS (evidence README).
* The session sandbox has no Go toolchain and cannot execute the netns lab; CI remains
  the authoritative matrix (the repo's own rule: the pushed commit is the tested state).
  The Go edit is comment + control-flow inside an existing test; no new identifiers.

## 3. Watch + fleet probes from this NEW vantage (all read-only; classifications per the V55-corrected watch semantics)

* **CLI config API: QUIET** — zero D5/D6 keys (connectionStrategies, serverCount,
  firstServerIndex, reconnectionStrategy, serverHTTPFallback, addressLimit,
  dialCandidates, maxAddresses all absent; no priority=fatal message).
* **Web config-sdk: QUIET** — no referral-bearing fields (url2/url3/host2/ipv6/alternate/
  endpoint absent; the 13-field pin holds).
* **VPS-1 first-fleet probe (the binding V57 directive, executed first among fleet
  actions): VANTAGE-BLOCKED** — /hello on speedtest.lumajangnetworks.my.id:8080 AND on the
  CONTROL kudus.an-group.my.id:8080 both UNREACHABLE from this vantage (egress proxy
  blocks external port 8080). The healthy control failing identically proves the block is
  the vantage, not the host: recorded UNREACHABLE, NOT verified-down, NOT verified-up.
* **Platform server presence (75239/16143): UNVERIFIED from this vantage** — the js/servers
  API ignores serverhost=/server= scoping here (75239 lookup and the 16143 control returned
  the IDENTICAL nearest-server list), and the search index is unreliable (the 16143
  control hostname returned zero hits while the V55c/V57 sessions verified it listed hours
  earlier). Per H-V49-08: a vantage-block is never recorded as a verified state.
* **OoklaServer / CLI artifact channels: not probeable from this vantage** (binary
  downloads / 403-class) — UNVERIFIED, recorded as such.

## 4. Acceptance (unchanged; nothing weakened)

G3 FAIL (honest), BETA_READY NO, VPSxxx LOCKED. The frozen matrix 01/12/02/012, the
evaluator floors (>= 2 hosts, >= 1 MB both directions) and every locked document are
untouched. No official-client session ran; no fleet state changed; the V56 P1 operator
items (Q-V56-1 host restore, Q-V56-2 75239 portal check) remain with the operator,
together with the V57 directives (VPS-1 re-probe first every session — executed and
vantage-blocked this session; VPS-2 temporary replacement target).

## 5. Deliverables

* Source: tests/v53/dsr-lab.sh (V58 block + combination wiring + reader semantics + summary),
  internal/native/v20_webclient_test.go (starvation retry + comment).
* Report: this file. Traceability: report/REQUIREMENT_TRACEABILITY_V58.md.
* Evidence: report/evidence/v58-ci-hardening/ (probe digests + harness scenario record).
* Docs reconciled: docs/context/CURRENT_STATE.md (V58 headline + checkpoint), START_HERE
  (entry 3ag), docs/operations/operator-decision-queue-2026-12-25.md (Antrean V58 note).

## 6. Honest limits

* CI has not yet run on this SHA at commit time; the three-job matrix (build-test,
  scale-lab, v53-dsr-lab) is the authoritative validation and any flake recurrence under
  the new class will be disclosed per Part 18.
* Every external probe this session ran from a NEW vantage whose egress proxy blocks
  external port 8080 and whose platform-API scoping is broken; all such results are
  classified UNREACHABLE/UNVERIFIED, never as channel states.
* The rr-split mechanism remains a timing-dependent property of the official client's
  connection pattern; the re-attempt class makes the LAB robust to it, it does not change
  what the mechanism is (the C-3' half-duplex honesty boundary is untouched).
