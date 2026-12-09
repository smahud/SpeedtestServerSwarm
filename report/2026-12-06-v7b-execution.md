> **HISTORICAL EXECUTION EVIDENCE — 2026-12-09 ARCHITECTURE CHANGE:** This report records what was tested at its original date/SHA/topology only. It is not current design authority. Read docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. In particular, old evidence describing VPS-1 as external/static backend, manual enrollment/approval, optional Guest-only cache or typed-maintenance-only authority does not satisfy the newly approved requirements. Do not rewrite historical observations as if the new design had already been implemented. Re-run applicable acceptance tests against the corrected design.

---

# V7B execution evidence — 6 December 2026

Session: MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE (execution record:
[docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](../docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md)).
Branch: `v7b/production-beta-closure` from main `c96de331c371dd161c8643f38e1d63533e9b17eb`
(main CI `47648923946` SUCCESS, revalidated at session start).

Every pushed commit has a green GitHub Actions run on its EXACT SHA (T23):

| Commit | Phase | CI run | Verdict |
|---|---|---|---|
| `034bbfe` | A: runAgent hard join + docs baseline | `47655665024` | SUCCESS |
| `5f51278` | B1: F30/T19 locator revision + announce + ingress | `47657012770` | SUCCESS |
| `95dbef0` | B2: 100-daemon migration in scale lab | `47657583310` | SUCCESS |
| `35eb3a0` | C1: guest trust + origin rollover | `47658204150` | SUCCESS |
| `8e99b30` | C2: guest registration + installer provisioning | `47658599186` | SUCCESS |

## 1. Phase A — V6a lifecycle defect (runAgent)

- Defect: the 15s deadline expiry only WARNED (t.Logf) and returned,
  letting TempDir removal race a still-live `agent.Run` (the exact
  lifecycle race V6a intended to eliminate).
- Fix: deadline expiry is a REAL failure (`t.Errorf`); the cleanup KEEPS
  WAITING for the actual goroutine exit before TempDir removal; a stuck
  Run is bounded by the finite `go test -timeout`.
- Verification: all 29 spawn sites route through the single helper (grep
  audit: zero unjoined `Agent.Run` goroutines in the suite); the three
  historically affected tests (`TestControllerMigrationViaPeerGossip`,
  `TestV6DirectivePendingUntilAckAcrossRestart`,
  `TestV6SelfHealthHonestNativeSignal`) `-count=20` PASS and
  `-race -count=10` PASS (go1.24.4, sandbox).
- Docs: CURRENT_STATE ToS migration target corrected to `tos-2026-12-06`
  (withdrawn draft; active version `tos-2026-11-29` — verified against
  `internal/swarm.ToSVersion` + TERMS_OF_SERVICE.md); PR #9 + main HEAD +
  CI run recorded; V7 prompt historical-baseline banner.

## 2. Phase B — F30/T19 acceptance matrix (all PASS_LAB)

`internal/swarm/v7b_locator_test.go` — 12 REAL daemon-level tests (real
`control.APIServer`, real `swarm.Agent` with consent, real
`control.NodeMuxApplier` surfaces, live HTTP; measured):

| Case | Result |
|---|---|
| Same NetworkID + signer after relocation | PASS (identity preserved, node re-enrolled) |
| Locator change WITHOUT membership change | PASS (registry revision identical; locator_rev advanced) |
| Force re-announce same URL advances revision | PASS + node acked |
| Direct push to live node endpoints | PASS (pushed >= 1; 100/100 at scale) |
| 4-hop real-daemon sparse-chain transitive propagation | PASS (per-hop times logged) |
| Inbound gossip updates ACTIVE Agent locator (ingress fix) | PASS + persisted master_locator.json |
| Cold restart retains latest locator (stale seed) | PASS + same NodeID |
| Long-offline node recovers via peer | PASS (recovered via gossip) |
| Old locator unreachable + fallback works | PASS (failover + enrolled at fallback) |
| Forged signature rejected | PASS (no adoption, no evil traffic) |
| Foreign NetworkID rejected | PASS (single apply point) |
| Stale revision rejected | PASS |
| Conflicting equal revision rejected | PASS |
| Expired announcement rejected | PASS |
| Unsafe URL rejected (agent + announce) | PASS |
| No trusted path → honestly pending | PASS (last-known-good kept) |
| Admin routes auth (401) + unsafe announce 400 | PASS |
| Truthful ack coverage (offline member not fabricated) | PASS |

Scale lab (100 REAL daemon processes, go1.24.4, sandbox; new phase [8/8]):
convergence 6.1s, recovery 1.5s, **locator migration 100/100 nodes applied
+ 100/100 controller ack coverage in 2.2s** (target <=120s), server CPU
overhead 2.2% (<=5%), 1000-identity stress p95 ~3.9ms — ALL TARGETS MET.
1000-identity stress reuses the production snapshot path which now
carries the locator state.

## 3. Phase C — F31/T20 acceptance (all PASS_LAB)

Guest worker on REAL workerd (Miniflare; 16/16 tests, W1–W16):
W1–W10 (V6 suite, still green with worker v4) + W11 anchorless origin
refresh FAILS CLOSED; W12 origin rollover (bootstrap death + cold isolate,
announced master_api followed, /healthz reports the announced source);
W13 foreign network 403 + LKG kept; W14 expired 422; W15 stale locator
revision 409; W16 conflicting equal revision 409.

Go side (real daemons; `internal/swarm/v7b_guest_test.go` +
`v7b_provision_test.go`): announced guest list learned from the SIGNED
snapshot with NO `STS_GUEST_BOOTSTRAP`, durable across restart, and used
for relocation recovery; consumer validation refuses
foreign/stale/expired/older-revision guest documents (node honestly
pending); cross-guest fan-out (both approved guests serve the same
verified record); authenticated registration route
(`POST /swarm/v1/admin/guests`) https-only validation, durable across
controller restart, revoke + re-announce, 401 without operator auth, 400
on invalid URL; `installer/guest-provision.sh` fail-closed argument
validation (missing trust key / non-hex / missing origin / missing
credentials refused; full dry-run plan printed).

## 4. Phase D — T22 real-host qualification (operator-authorized UAEG)

### VPS-1 (45.126.249.250) — read-only, ZERO modifications, PASS_REAL

- Debian 13 trixie x86_64; `speedtestserver.service` = PARENT-repo native
  daemon (NOT the Swarm controller; state `enrolled:false`, empty
  registry); TLS `*.lumajangnetworks.my.id` (to 2027-01-08); UAEG 3902
  healthy (hostname-matched TLS; endpoint
  `https://speedtest.lumajangnetworks.my.id:3902/mcp`).
- REAL official Ookla CLI (client 1.2.0.84 `ea6b6773cf`, x86_64 tarball
  from the parent repo, sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`
  verified). Method per the parent runbook: hosts-override (the nine
  Surabaya server domains → 45.126.249.250; `results.speedtest.net` →
  127.0.0.1), isolated user+mount namespace, real discovery, non-publishing.
  - Run 1 — server 66281 (speedtest.tuxsnet.id): EXIT=0; 462.3 Mbps down /
    152.9 Mbps up; ping 62.833 ms; loss 0.386%; `persisted:false`;
    server ip resolved 45.126.249.250.
  - Run 2 — server 48532 (v137170.faznet.co.id): EXIT=0; 488.1 / 78.6
    Mbps; ping 63.865 ms; loss 16.67% (UDP path property, recorded
    honestly); `persisted:false`.
- Nothing on VPS-1 was modified: no service, config, DNS, firewall or
  UAEG change. Report ID 75239 remains operator-reported.

### VPS-0 (speedtest.yapsidarussalam.or.id / 125.164.211.195) — preflight complete

- Debian 13 trixie x86_64; DNS → the host's own public IP; valid Let's
  Encrypt certificate CN/SAN `speedtest.yapsidarussalam.or.id`
  (to 2027-02-25); port 8080 held by the PARENT-repo daemon (state
  `enrolled:false`, `consent_ver:tos-2026-11-27`, empty registry — no
  swarm state); no nftables/iptables rules; UAEG on 3902 healthy
  (key yapsi-darussalam, permissions all).
- The V7b controller deployment (replacing the legacy non-enrolled
  daemon, with backup) is the documented operator prerequisite and
  proceeds from the SIGNED v1.4.0-beta.3 release — see CURRENT_STATE.md
  for the live state.

## 5. Security posture (unchanged invariants, re-verified)

Ed25519 identities; controller-signed records; owner consent; revocation;
least privilege; signed release manifest; installer bootstrap pinning
(launcher→core→binary chain untouched by this session); updater integrity
+ anti-rollback; audit trail (locator_announce / guests_approved /
locator_env_change events added); endpoint validation (SSRF-safe probes,
strict controller-side policy, agent-side locator shape validation,
announce preflight public-address/TLS/no-redirect/same-signer rules);
bounded network concurrency (8-way push, per-peer gossip limits, guest
publish rate bounds); secret isolation (Cloudflare credentials stay on
the provisioning host; operator tokens never in URLs/page source/logs);
UAEG untouched. No generic remote shell; no credentials in Git, reports
or logs.

## 6. Remaining gates to BETA_READY (honest)

1. Signed v1.4.0-beta.3 release from the exact green main commit
   (release signer key custody; never publish unsigned) + live-URL
   byte verification + first-install CONFIG_REQUIRED + updater checks.
2. VPS-0 controller LIVE from the verified release (backup + rollback of
   the legacy daemon) + discovery/signature/locator-revision/force-
   re-announce verification on the real host.
3. Optional: live Guest TRUST_PUB pin (one var update once the controller
   exists) — operator action, Cloudflare deployment optional.
4. VPS-2 operator handoff kit (the operator deploys; never the agent).

F32/T21 remains withdrawn. VPS-2 remains NOT deployed.
