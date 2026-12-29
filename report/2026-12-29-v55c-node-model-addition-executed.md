# V55c — Canonical node model addition: recorded, reconciled, and verified (executed 2026-12-29)

**Session label note:** "V55c" is the agent-side continuity label for the operator's
unnumbered post-V55b input (the operator's text carries no V-number). The operator's
deliverable was the "CANONICAL NODE MODEL ADDITION" — sections 3.7–3.12 — plus a fresh
full-fleet credential block (three UAEG keys, Cloudflare zone credentials, and a
repository push credential). The operator's own document is the authority; this report
records what was executed around it and claims nothing the evidence does not support.

**Baseline:** `main` @ `93507ee` (V55b flake-disclosure closure). **Acceptance after this
session: UNCHANGED — G3 FAIL (honest), BETA_READY NO, VPSxxx LOCKED.** This session is
documentation-governance + read-only verification only: no product code changed, no
acceptance surface moved, no client launch, no mutation anywhere.

---

## 0. What the operator delivered

1. The canonical node model addition (§3.7 classification matrix · §3.8 classification
   vs administrative role · §3.9 assistance and measurement-target matrix · §3.10
   current/future inventory + registration-verification discipline · §3.11 state and
   eligibility matrix · §3.12 promotion, generalization and acceptance). It is
   mandatory for every future implementation, documentation update, architectural
   review, installer, membership model, capacity scheduler, and acceptance procedure.
2. Fresh credentials for all three fleet nodes (UAEG), Cloudflare zone credentials, and
   a repository push credential with the instruction: commit, merge, then push to
   `main`/`master` only (no other branches).
3. A restatement that VPSxxx (the future production-beta host) stays LOCKED until the
   project is ready to deploy — unchanged.

## 1. The binding addendum (D1)

Recorded verbatim in
[docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md)
with the repo's addendum conventions (type/priority/hierarchy header; the operator's
words unmodified in §1; the agent's reconciliation clearly labeled in §2). It changes
no gate, floor, or locked document; the §3.12-D frozen combination matrix is the
unchanged locked acceptance requirement and the generalized scenarios (F2-A, F2-B, F-N,
H-A, STC-A, CONCURRENT-F, SCALE-100) are explicitly ADDITIVE future-fleet validation.

Key structural points the addendum locks in for every future session:

- Classification (F/STC/H/E) · administrative role · membership · registration ·
  reachability · eligibility · operational state are SEPARATE dimensions.
- No administrative authority from classification; one Master Controller (VPS-0), one
  NetworkID, one generic enrollment/lifecycle architecture; no per-classification
  product forks (anti-overengineering §3.12-E).
- H-Nodes and STC-Nodes may contribute genuine measurement payload when legitimately
  eligible; E-Nodes never; measurement-payload relay is FORBIDDEN for everyone.
- ONLINE/REACHABLE/heartbeat/tunnel-success never imply SERVING_ELIGIBLE; eligibility
  is per-direction and evidence-based.
- STC→F promotion requires genuine external Ookla approval — internal tests never
  equal it; no CAPTCHA bypass, no fabricated Server IDs.

## 2. Verification executed with the fresh credentials (all READ-ONLY)

Evidence: [report/evidence/v55c-node-model-addition/](evidence/v55c-node-model-addition/).

1. **All three fresh UAEG credentials verified LIVE** (VPS-0 `k-d9834a02579c`, VPS-1
   `k-989de2e67eb8`, VPS-2 `k-5f18f8cfac20`; UAEG v1.1.8, root exec). **Q-V55-1 is
   RESOLVED** — the operator minted a fresh VPS-1 key instead of collecting
   /root/v54-rotation.txt; the pre-rotation secret remains dead (V54/V55 records stand).
2. **F-Node registrations re-verified platform-sourced** (passive `serverhost=` config
   API): VPS-1 = **75239** ("LUMAJANG NETWORKS"), VPS-2 = **16143** ("AN . NET"), both
   `host:8080` + `host_functional=1`. This closes the 3.10 inventory instruction
   "verify exact Server ID" for VPS-2 with independently verified evidence — consistent
   with V55-06; no inventory cell needed to change from unknown to invented.
3. **First live VPS-1 observation since V54** (V55 was blind there): the native install
   runs under `speedtestserver-node.service` (+ executor), active since 2026-12-27;
   `/hello` 200; canonical V44 locator in `.env`. **New observed fact:** the VPS-1
   daemon binds TCP+UDP `5060+8080` per its deployed properties — the explicit
   operator external-compliance extra documented in V55 addendum §6 (Ookla public-host
   policy expects 8080 AND 5060). Port 5060 is NOT a project fallback; Q-V55-3 (the
   operator's per-host disposition) remains open. VPS-0 and VPS-2 remain 8080-only.
4. **Controller-signed membership snapshot:** `net-cab5e1b2`, rev 481, locator rev 7,
   canonical `master_api`; 3/3 members healthy + reachable on `v1.6.0-beta.8` with
   Swarm NodeIDs recorded (VPS-0 `controller+node` `n-878cd6ff…`; VPS-1 "LUMAJANG
   NETWORKS" `n-41c463c2…`; VPS-2 "AN-GROUP" `n-d9da0edc…`) — the 3.10
   registration-verification fields now have a live evidence base.
5. **DNS:** all three canonical domains resolve to their live IPs.

## 3. Documentation reconciliation (D2)

- **Addendum created** (verbatim operator text + labeled reconciliation).
- **[roles-and-authority.md](../docs/architecture/roles-and-authority.md)** — the
  classification overlay now points at the three binding matrices; §9 links the
  addendum.
- **[topology-and-deployment-state.md](../docs/architecture/topology-and-deployment-state.md)**
  — dated V55c note: classification matrices binding + fresh inventory evidence pointer.
- **[START_HERE.md](../docs/context/START_HERE.md)** — reading-order entry 3ad + queue
  update (Q-V55-1 resolved; Q-V55-3 now has a live VPS-1 observation attached).
- **[CURRENT_STATE.md](../docs/context/CURRENT_STATE.md)** — dated checkpoint section +
  header.
- CONTRACT/README/Constitution: no change needed — CONTRACT §"F/STC/H/E" already states
  classification ≠ administrative role and 8080-only; the addition is consistent with
  them. Acceptance docs unchanged (G3 floors, frozen combination matrix).

## 4. What this session deliberately did NOT do

- No product code change (nothing in the addition mandates one; 3.11 explicitly says
  reuse the existing source-level state model — no new enums/services for the matrix's
  sake).
- No candidate-fleet contact: the ~100-node inventory is operator-stated; no node was
  contacted, verified, or enrolled, and no classification count within the candidate
  fleet is claimed (3.10's own rule).
- No acceptance reinterpretation: the generalized scenarios are future ADDITIVE
  validation, not a substitute for the frozen matrix; the honest boundary stands — for
  pinned official clients, no per-session two-direction multi-node mechanism exists
  today.
- No VPSxxx action (LOCKED). No E-Node revival, no relay, no new ports, no
  per-classification installers.
- No credential material committed: secrets (UAEG, Cloudflare, push token) exist only
  in the session context, never in the repository.

## 5. Operator queue after this session

Q-V55-3 (5060 disposition on registered hosts — now with the live VPS-1 5060+8080
observation attached) · Q-V54-2 (one public-IP worker to unlock the C-3' DL pilot) ·
conditional routes (H52-10 multi-registration, Speedtest Custom, D5 release-day watch)
· candidate-fleet inventory discovery awaits operator-provided authorized access.
**Resolved this session:** Q-V55-1 (fresh VPS-1 credential verified live).
