# V56 — Operational incident detected: VPS-1 host DOWN since ~22:12 WIB 2026-12-29, and Server 75239 absent from the Ookla platform list; operator action required (P1)

**Session ID:** SSC-V56 · **Date:** 2026-12-30 (WIB) / 2026-12-29T17:4xZ · **Baseline:**
`main` @ `ad6314b` (V55c; CI run 52440076904 SUCCESS attempt 1 — verified fresh this
session). **Context:** the operator re-supplied the canonical-node-model mandate with the
fresh credential block; the mandate itself was already fully executed as **V55c** (commit
`ad6314b` — verified pushed and CI-green this session, see §1). This session's NEW work is
the detection, verification and recording of a live operational incident (§2) — plus the
P1 operator items it creates (§4). Everything below is read-only evidence; no mutation was
possible or attempted on the down host.

---

## 1. V55c verified complete (the mandate's deliverables already stand)

* `ad6314b` == `origin/main` (pushed): the canonical node model addition (§3.7–3.12)
  recorded VERBATIM as
  [OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md),
  the V55c execution report + evidence (fresh-credential verification, F-Node
  registration re-verification, first live VPS-1 observation since V54, membership
  snapshot), and the documentation reconciliation (START_HERE 3ad, CURRENT_STATE,
  roles-and-authority, topology).
* CI on `ad6314b`: run 52440076904 — **completed success, attempt 1** (all three jobs).
* Q-V55-1 is RESOLVED by the operator's fresh keys (all three verified live in V55c;
  VPS-0 and VPS-2 re-verified live again this session — see evidence).

## 2. The incident (all OBSERVED, read-only, three independent vantages)

**VPS-1 (45.126.249.250, speedtest.lumajangnetworks.my.id, official F-Node Server ID
75239, the frozen acceptance matrix's initial target) is DOWN as a host:**

* ICMP + TCP :8080/:443/:3902 all fail from (a) this sandbox, (b) VPS-0, (c) VPS-2 —
  three independent vantages; DNS still resolves normally.
* The provider gateway (.249) and the egress pool (.131) answer ping — the subnet and
  provider infrastructure are alive; ONLY the host itself is unreachable. This is a
  host-level outage (power/kernel/provider-side), not a routing artifact.
* The controller's signed membership state (rev 483) shows VPS-1 `health: offline`
  with **last_seen 2026-12-29T22:12:03+07:00** (VPS-0/VPS-2 healthy at 00:40 WIB
  2026-12-30). V55c had observed VPS-1 fully healthy at ~11:19 WIB on 2026-12-29 —
  so the outage began roughly 11 hours after that, at ~22:12 WIB.
* The Swarm behaved as designed through the outage: controller + VPS-2 unaffected,
  discovery still serving (locator rev 7), membership correctly marks VPS-1 offline.

**And, discovered during the incident check: Server 75239 is ABSENT from the Ookla
platform config API** (`serverhost=` lookup returns zero servers) while the identical
control query for VPS-2 still returns 16143, and the same query returned 75239 as
recently as 2026-12-29 (V55c evidence). Cause/duration unknown from any agent vantage
(health-based delisting while the host is down is the plausible mechanism). Per
node-model §3.10's own rule, the operator-confirmed F-Node classification is NOT
demoted — the observed absence is recorded honestly, without an invented cause.

**Operational consequence:** while both conditions persist, official clients cannot use
75239 at all (not in the auto-select list; explicit `-s 75239` fails), and every
agent-access channel to VPS-1 (UAEG 3902, SSH 22, daemon 8080) is dead with the host.
No agent-side recovery path exists — this needs the provider console, which only the
operator holds.

## 3. What this session did

* Re-verified the fresh credentials live (VPS-0, VPS-2 — 200 OK via MCP initialize).
* Ran the three-vantage outage diagnosis + subnet/gateway/egress controls (read-only).
* Read the controller's membership state (read-only) to timestamp the outage onset.
* Recorded the platform-listing observation with a working control query.
* Wrote the incident evidence:
  [report/evidence/v56-vps1-outage/](evidence/v56-vps1-outage/) (README + 2 files;
  secret-scan clean — no credential material).
* Updated CURRENT_STATE (V56 checkpoint), START_HERE (entry 3ae) and the operator
  queue with the two new P1 items below.

## 4. Operator queue — new P1 items (Q-V56-1, Q-V56-2)

* **Q-V56-1 (P1, host): restore VPS-1.** The host at 45.126.249.250 is down since
  ~22:12 WIB 2026-12-29 (evidence 01). Recovery is provider-console work (power
  state / console / ticket with the provider) — operator-only. Once the host is back,
  verify: UAEG 3902 reachable, `systemctl status speedtestserver-node`, `/hello` 200,
  and the controller membership returning VPS-1 to healthy.
* **Q-V56-2 (P1, registration): check the Ookla host-portal status for 75239 after the
  host is restored.** If the listing does not return on its own (evidence 02), the
  registration may need operator action in the Ookla host portal (operator-held login).
* Carried, still BLOCKED by the outage: the `/root/v54-rotation.txt` hygiene cleanup
  on VPS-1 (delete the now-redundant rotation file; optionally revoke the unused
  k-6d9078dddd1a) — impossible while the host is down; remains queued.
* Unchanged: Q-V55-3 (5060 disposition), Q-V54-2 (public-IP worker), conditional
  routes, VPSxxx LOCKED.

## 5. Acceptance

UNCHANGED: G3 FAIL (honest), BETA_READY NO, VPSxxx LOCKED. This session changed no
code, no gate, no locked document, and no fleet state (read-only throughout). The
incident does not affect the standing honest boundary — it is an infrastructure event
on the operator's side, recorded with evidence so it is never lost.

## 6. Honest limits

* The outage cause (power/kernel/provider) is not determinable from outside — no
  guess is recorded beyond "host-level".
* The platform-listing absence cause is likewise unknown (health-based delisting is
  the plausible mechanism, labeled as such, not asserted).
* No official-client launch was performed (nothing to test — the target is down;
  AUD-36/44 discipline held).
