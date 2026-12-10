> **HISTORICAL / SUPERSEDED — NOT CURRENT EXECUTION INSTRUCTIONS (2026-12-10).** This file is preserved as a dated milestone record. It is subordinate to [START_HERE](START_HERE.md), [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md), [CONTRACT](../../CONTRACT.md), [Operator Decision Baseline](OPERATOR_DECISION_BASELINE_2026-12-10.md) and [V11 P0 master prompt](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md). Any older ToS, installer, enrollment or host-administration instruction that conflicts with those current sources is superseded. Do not execute this historical prompt as a current task.

---

# MASTER PROMPT V7B — Production Beta Closure (EXECUTION RECORD)

Status: **executing** (6 December 2026, WIB). This is the ACTIVE
continuity prompt/record for the V7B production-beta-closure session; it
supersedes
[MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md](MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md)
as the active execution prompt (the V7 prompt remains as history with a
correction banner). Read together with [START_HERE.md](START_HERE.md), the
binding [CONTRACT.md](../../CONTRACT.md), the canonical
[roles-and-authority.md](../architecture/roles-and-authority.md) and
[controller-discovery.md](../architecture/controller-discovery.md).

Mission (from the operator's V7B prompt): close all V6a/V7 blockers, reach
BETA_READY, prepare (not perform) the VPS-2 operator handoff. F32/T21
stays withdrawn. No VPS-2 deployment by the agent. No over-engineering.

## 1. Verified starting baseline (revalidated this session)

- main HEAD `c96de331c371dd161c8643f38e1d63533e9b17eb` (PR #9, V6a close),
  main CI run `47648923946` (push) SUCCESS — `build-test` + `scale-lab`
  both green on the exact SHA (revalidated 6 Dec 2026 via the GitHub API).
- Work branch: `v7b/production-beta-closure` from that exact SHA.
- ToS `tos-2026-11-29` matched between `internal/swarm.ToSVersion` and
  TERMS_OF_SERVICE.md (verified).

## 2. What was executed (in order, each commit CI-green on its exact SHA)

### Phase A — V6a defect closure (commit 034bbfe, CI 47655665024)

- `runAgent` join guarantee hardened: a 15s deadline expiry is now a REAL
  test failure (`t.Errorf`), and the cleanup KEEPS WAITING for the actual
  goroutine exit before TempDir removal (the previous version only warned
  and let the race through). Finite `go test -timeout` bounds a stuck Run.
  All 29 spawn sites verified routed through the single helper; zero
  unjoined `Agent.Run` goroutines remain in the suite. The three
  historically affected tests: `-count=20` PASS, `-race -count=10` PASS.
- CURRENT_STATE.md: prohibited ToS migration target corrected to
  `tos-2026-12-06` (the withdrawn V7-draft revision; the ACTIVE version is
  `tos-2026-11-29`); PR #9 + final main HEAD + CI run recorded; V6a merge
  chain closed out. Root-of-trust terminology audited: all uses already
  distinguish the cryptographic concept from OS-root (no ambiguous use
  found). V7 prompt: dated historical-baseline correction banner added.

### Phase B1 — F30/T19 core (commit 5f51278, CI 47657012770)

- Controller: durable INDEPENDENT `locator_revision`
  (`stateDir/locator.json`, atomic persist-before-publish, survives
  restart; advances on locator-only changes and force re-announce of an
  unchanged URL; never rides the membership revision); operator routes
  `GET /swarm/v1/admin/discovery/status` (truthful per-member ack
  coverage) and `POST /swarm/v1/admin/discovery/announce` (URL safety,
  bounded fallbacks, MANDATORY live preflight — DNS + public-address
  guard + TLS + no redirects + `/swarm/v1/discovery` signed by the SAME
  signer and NetworkID; preflight cannot be skipped; durable persist
  BEFORE publish; audit; bounded 8-way direct push to known node
  endpoints; Guest publication); per-member signed locator-ack high-water
  (`members.json loc_ack`) from the heartbeat `LocatorRev` (signed in the
  Binder on both wire copies). `SetMasterAPI`: durable announced state
  wins over a stale env seed; env-path migrations still advance the
  revision (audit records the source).
- Agent: adoption keyed on the independent locator revision (legacy
  membership-revision fallback preserved for old envelopes); locator URL
  shape validation; announcement expiry honored; bounded fallbacks + the
  approved Guest list persisted in `master_locator.json` and restored on
  cold restart; `masterCandidates` = active -> verified fallbacks -> seed;
  `ApplyInbound` — the SINGLE verified apply mechanism.
- Ingress correction (the audit's critical finding): inbound gossip
  envelopes now route through the Agent's apply via
  `control.NodeMuxApplier` (wired in `cmd/speedtestserver/main.go`), so an
  INBOUND snapshot updates BOTH the Gossiper state AND the active Agent
  locator with durable persistence. `Gossiper.ApplyEnvelope` rejects
  foreign-NetworkID envelopes at the single apply point.
- Tests (`internal/swarm/v7b_locator_test.go`, 12 daemon-level cases, all
  PASS + race PASS): force re-announce advances revision + acks;
  locator-only change with UNCHANGED membership revision + same
  NetworkID/signer after relocation; direct push; inbound-gossip
  active-locator adoption (ingress regression); 4-hop real-daemon
  sparse-chain transitive propagation (measured per hop); cold restart
  retains the relocated locator with a stale seed; long-offline node
  recovers via peer; fallback failover after primary death; agent rejects
  forged/foreign-NetworkID/stale/equal-conflict/expired/unsafe
  announcements; preflight rejects foreign-signer/dead-endpoint/bad-
  scheme/skip-preflight with NOTHING changed; no-trusted-path stays
  honestly pending; admin routes 401 without operator auth and refuse
  unsafe announces with 400; truthful ack coverage with an offline member.

### Phase B2 — 100-daemon propagation (commit 95dbef0, CI 47657583310)

- `tests/scale/scalelab` phase [8/8]: the controller MOVES to a new
  address (same signer + durable state), the operator force-announces
  through the REAL admin HTTP surface (bearer auth), and the lab waits
  until every node durably applied the new locator AND acked the current
  announcement revision through a SIGNED heartbeat at the new controller
  (operator status surface) — never a stale agent-state flag.
- Local full run (100 real daemons, go1.24.4): convergence 6.1s, recovery
  1.5s, **locator migration 100/100 applied + 100/100 acked in 2.2s**
  (target <=120s), CPU overhead within target — ALL TARGETS MET.
  Verdict now includes `locator_target_met_120s`.

### Phase C1 — F31/T20 worker + agent guest trust (commit 35eb3a0, CI 47658204150)

- Worker v4: origin refresh FAILS CLOSED without the anchor (an
  unverified origin document is never cached/served as trusted); with the
  anchor, refresh + publish verify signature + NetworkID + freshness +
  signed expiry + monotonic locator revision (stale and equal-revision
  conflicts refused); ORIGIN ROLLOVER — the refresh origin list is
  [announced master_api (persisted in KV), ...announced fallbacks,
  configured SWARM_ORIGIN (bootstrap last)]; `/healthz` reports the active
  origin + source.
- Agent: `guestCandidates` merges the controller-ANNOUNCED guest list
  (signed snapshot, durable) with the operator bootstrap; the guest
  consumer enforces NetworkID/freshness/expiry/locator-revision before
  yielding `master_api`.
- Tests: guest W11–W16 on REAL workerd (anchorless fail-closed, origin
  rollover + bootstrap death + cold isolate, foreign network 403, expired
  422, stale revision 409, conflicting equal revision 409; 16/16 PASS);
  `internal/swarm/v7b_guest_test.go` (announced guest list learned with NO
  STS_GUEST_BOOTSTRAP and used for relocation recovery; consumer
  validation refuses foreign/stale/expired/older-revision records —
  honestly pending; cross-guest fan-out).

### Phase C2 — F31/T20 registration + installer provisioning (commit 8e99b30, CI 47658599186)

- `POST /swarm/v1/admin/guests` (operator bearer): approve/revoke Guest
  Worker URLs (public HTTPS only, bounded); persists durably, audits, and
  FORCE RE-ANNOUNCES so every node learns the new approved list through
  the signed snapshot.
- `installer/guest-provision.sh` (OPTIONAL, standalone — the pinned
  launcher/core chain untouched): explicit operator run with LOCAL
  Cloudflare credentials (never transmitted off-host except to
  api.cloudflare.com); creates the KV namespace, deploys the repository's
  unmodified worker code, pins the controller PUBLIC trust key, sets the
  bootstrap origin, verifies `/healthz`, prints the exact approval
  command. Fail-closed validation; `--dry-run`.
- Tests: guest registration (https-only, durable across controller
  restart, revoke + re-announce, 401/400) and the provisioning script's
  fail-closed argument validation.

### Phase D — T22 real-host qualification (operator-authorized UAEG)

- **VPS-1 (45.126.249.250) — read-only qualification COMPLETE, ZERO
  modifications:** Debian 13 trixie x86_64; `speedtestserver.service` is
  the PARENT-repo native daemon (description "SpeedtestServerSwarm native
  daemon", state `enrolled:false`, empty registry — NOT the Swarm
  controller, NOT a swarm member; untouched); native surface live on 8080
  (HTTPS native plane answers; TLS `*.lumajangnetworks.my.id` valid to
  2027-01-08); UAEG on 3902 healthy and protected (hostname-matched TLS).
  REAL official Ookla CLI evidence (client 1.2.0.84
  `ea6b6773cf`, sha256 `31f1124c…53c051` — verified, hosts-override per
  the parent runbook, non-publishing: `results.speedtest.net` to loopback,
  `persisted=false` confirmed):
  - server 66281 (speedtest.tuxsnet.id → 45.126.249.250): EXIT=0,
    462.3/152.9 Mbps, ping 62.8 ms, loss 0.39%.
  - server 48532 (v137170.faznet.co.id → 45.126.249.250): EXIT=0,
    488.1/78.6 Mbps, ping 63.9 ms, loss 16.67% (UDP path property,
    recorded honestly).
  Report ID 75239 remains operator-reported (not independently
  verifiable from the host).
- **VPS-0 (speedtest.yapsidarussalam.or.id / 125.164.211.195) — read-only
  preflight COMPLETE:** Debian 13 trixie x86_64; DNS resolves to the
  host's own public IP; valid Let's Encrypt certificate
  (CN/SAN speedtest.yapsidarussalam.or.id, valid to 2027-02-25); port
  8080 is held by the PARENT-repo `speedtestserver` daemon (state
  `enrolled:false`, `consent_ver tos-2026-11-27` — the frozen hybrid
  experiment; no swarm/controller state exists); NO firewall rules; UAEG
  on 3902 healthy (key yapsi-darussalam, permission all). The V7b
  controller deployment (replacing the non-enrolled legacy daemon, with
  backup + rollback) is the documented operator prerequisite and is in
  progress from the signed release — see CURRENT_STATE.md for its state.

## 3. Honesty labels (V7B close state)

| Item | State |
|---|---|
| F30/T19 | IMPLEMENTED + PASS_LAB (12 daemon tests + scale lab [8/8] 100/100 in 2.2s) |
| F31/T20 | IMPLEMENTED + PASS_LAB (workerd W1–W16 + 3 Go integration suites) |
| V6a runAgent defect | FIXED (hard join guarantee, repeated+race green) |
| Docs (CONTRACT/README/traceability/START_HERE/CURRENT_STATE) | UPDATED this session |
| T22 VPS-1 | PASS_REAL (read-only, official CLI EXIT=0, zero modifications) |
| T22 VPS-0 | PARTIAL (read-only preflight complete; deployment from the signed release in progress) |
| T23 | GREEN on every V7b commit (runs 47655665024, 47657012770, 47657583310, 47658204150, 47658599186) |
| Signed release v1.4.0-beta.3 | PENDING (release signer key custody per the V7B plan; never publish unsigned) |
| VPS-2 | NOT DEPLOYED (operator-only after BETA_READY) |
| Live Guest TRUST_PUB pin | OPERATOR action (optional) |

## 4. What the next agent must do (in order)

1. Revalidate main HEAD + CI from CURRENT_STATE.md (never trust this
   record blindly).
2. If the signed v1.4.0-beta.3 release is not yet published: build it
   from the exact green main commit with tools/build-release.sh and the
   release signer custody model (private half NEVER in the repo; hand it
   to the operator through sandbox deliverables; rotate via offline
   ceremony before production-final). Verify the live URLs byte-for-byte
   and the first-install CONFIG_REQUIRED behavior exactly like the V6
   release kit did.
3. If the VPS-0 controller is not yet live: deploy it with the VERIFIED
   release install command (back up the legacy parent-repo daemon first —
   it is not enrolled and holds no swarm state), export the controller
   PUBLIC trust key, verify `/swarm/v1/discovery` 200 + signature, the
   locator revision durability across restart, and the force re-announce
   action. Record everything in CURRENT_STATE.md.
4. Publish the VPS-2 operator handoff kit (exact commands, five identity
   fields, trust key distribution, rollback, acceptance checklist) — the
   OPERATOR deploys VPS-2; the agent never does.
5. BETA_READY only when: signed release + live-URL verification + VPS-0
   live + VPS-1 qualified + full CI green on the exact release SHA.
   Otherwise report NO-GO with precise blockers.

## 5. Binding rules (unchanged)

Everything in CONTRACT.md, START_HERE.md and the canonical architecture
documents. In particular: one Master Controller; Guest = external shared
Cloudflare cache, never a node or authority; F32/T21 withdrawn; official
unmodified Ookla clients only; no VPS-2 deployment by the agent; evidence
over claims; no credentials in Git, reports or logs.
