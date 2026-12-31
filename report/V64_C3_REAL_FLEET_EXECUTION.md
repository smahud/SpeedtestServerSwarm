# V64 C-3′ Real-Fleet Productionization Execution (Phase 3)

**Mandate:** PART 7 — audit the C-3′ implementation against the seven
flagged findings, then build the target-aware production machinery.
**Result:** all seven findings CONFIRMED and CLOSED at code level; the
production chain is IMPLEMENTED (unit + integration green, race clean,
CI-validated by the push run); real-fleet ACTIVATION stays
operator-gated/default-OFF with the external blocker unchanged.

## 1. The seven audit findings — verified, then closed

| # | Mandate finding | Verified at baseline | V64 closure |
|---|---|---|---|
| 1 | `STS_ROUTE_VIP` accepts a literal IP, not a hostname | `cmd/speedtestserver/routeplane.go:136` | the C-3′ config surface is `STS_C3_TARGET_HOSTNAME` — a HOSTNAME, and an IP literal is REFUSED at validation (`steerplane.go`) |
| 2 | `ValidateVIP()` uses `net.ParseIP()` (no identity) | `internal/routeplan/routeplan.go:190` | VIPs are still validated as addresses where appropriate, but the SERVING identity now lives in `internal/targetid` (hostname + ServerID + NodeID + TLS identity + DNS evidence, signed) and the `routeplan.SteeringLease` binds it |
| 3 | Route lease does not bind the official target identity | V15 `RouteLease` = {VIP, prefix, iface, weight} only | `SteeringLease` carries the full target binding (hostname, Server ID, target NodeID, resolved VIP, identity rev + sha256 digest, DNS TTL + observation) |
| 4 | Executor `routelink` = ip addr add/delete (VIP-on-lo class) | `internal/executor/routelink.go:95` | NEW typed op `steerlink` — DNAT-to-local (iptables/nft), never assigns an address; `routelink` stays untouched for the V15 lab path |
| 5 | Not identical to the V61 DNAT-to-local mechanism | routelink ≠ V61 recipe | `steerlink` IS the V61 recipe's bounded production form: `{vip, iface, local_ip, local_port}` DNAT with lease re-verification (V50-S3 pattern) and a LOCAL-ADDRESS gate |
| 6 | VIP-on-lo hijacks worker routing | V61 finding (banned) | structurally impossible now: no op in the steer path can put an address on lo; the DNAT match is `iif <steering iface> -d <target VIP>` only |
| 7 | Real-fleet implementation differs from lab | V53 lab = IPVS+IPIP manual | the production chain (signed leases, typed executor, agent state machine, scheduler) is now product code exercised by tests; the INGRESS side (IPVS/tunnel provisioning on the target) remains the operator-authorized V61 recipe — honestly recorded as the remaining manual slice |

## 2. What was built (the minimal, measured slice)

- `internal/targetid` — Workstream A (see V64_TARGET_IDENTITY_AUDIT.md).
- `internal/routeplan/steerlease.go` — the target-bound SteeringLease v2 +
  Sign/Verify + the V15-namespace disjointness (a V15 envelope can never
  verify as a steer lease and vice versa — regression-tested).
- `internal/executor/steerlink.go` — the typed DNAT op (both backends,
  idempotent, journaled, disabled-node safety-cleanup semantics).
- `internal/swarm/steeragent.go` — `steer_announce`/`steer_withdraw`
  directive actions in the SAME durable-before-ack critical path as V15
  route actions: kernel compensation on persist failure, durable
  `steer_lease.json`, restart re-verification (fail-closed), and the
  expiry/target-staleness watch loop.
- `internal/control/steerscheduler.go` — the allow-listed worker
  scheduler + the target-identity keeper (rotation rebind, staleness
  withdrawal, capacity-weighted refresh, V16-14-style stale sweeps).
- `cmd/speedtestserver/steerplane.go` + main wiring — the env surface
  (§configuration-reference) on both roles; worker local-IP/backend envs.
- Contract discipline: the directive action set is extended in the same
  closed typed family (CONTRACT §5 already grants the family; the
  architecture doc carries the V64 section). No new public port, no
  properties change, no relay surface.

## 3. Tests (all green; race clean)

New regressions (30+):
- targetid: record validation matrix, sign/verify/tamper, digest binding,
  TTL clamping, every ServingEligible gate (expired/stale/split-horizon/
  unreachable/expired-TLS), raw-wire DNS parsing (compression pointers,
  TTL capture), multi-vantage consensus + split-horizon fail-closed, TLS
  probe identity capture + full-verification rejection of self-signed.
- routeplan: steering-lease validation matrix (incl. private-target
  refusal, transport closed set, IP-literal hostname refusal), roundtrip,
  worker-not-target binding, V15/steer namespace disjointness, expiry.
- executor: lease enforcement battery (no envelope / foreign key / wrong
  worker / field mismatch / non-local DNAT destination / V15-envelope
  injection / expired), iptables check-then-add idempotency + typed-argv
  shape, nft present-check + handle-exact delete, disabled-node
  add-refused/del-served, structural validation.
- swarm: announce applies+persists, every refusal class, withdraw clears,
  replay guard, apply-error keeps the directive pending, restart
  fail-closed on a tampered durable record.
- control: scheduler validation (allow-list required), no-identity issues
  nothing, target-bound issuance (digest + serving contract verified),
  allow-list + target-exclusion enforcement, rotation rebind, stale
  target withdrawal, pending non-steer directive respected, endpoint→
  NodeID resolution, durable restart.

Full local matrix on the final tree: `go build ./...` + `go test ./internal/... ./cmd/...`
ALL GREEN; `-race` on every modified package GREEN; gofmt clean.

## 4. Honest status labels

| Component | Label |
|---|---|
| targetid package + keeper | IMPLEMENTED (unit-proven) |
| SteeringLease v2 + signing | IMPLEMENTED (unit-proven) |
| executor steerlink op | IMPLEMENTED (unit-proven, stub backends; NOT yet exercised on a real host's iptables/nft — first fleet use rides the release + operator gates) |
| swarm steer agent | IMPLEMENTED (unit-proven) |
| control steer scheduler | IMPLEMENTED (unit-proven) |
| TLS cross-hostname serving | **PASS_REAL** (V64-D1/D2, official client, real fleet, nonpublishing) |
| C-3′ DL multi-node on official client | BLOCKED_EXTERNAL (VPS-1 provider edge; VPSxxx prerequisite — unchanged per the V63 lock) |
| C-3′ UL | RESEARCH-ONLY (ingress transit = functional relay; V55 S-2) |
| Ingress-side IPVS provisioning automation | NOT IMPLEMENTED (operator V61 recipe; documented) |
| Live pair-qualification probing subsystem | NOT IMPLEMENTED (evidence-based matrix delivered instead — see the DSR report §4) |

## 5. Activation runbook (operator-gated, default OFF)

Controller: `STS_C3_ENABLED=1` + `STS_C3_TARGET_HOSTNAME` (+ optional
`STS_C3_SERVER_ID`), `STS_C3_WORKERS=<NodeIDs>`, `STS_C3_TRANSPORT`,
`STS_C3_IFACE`, then restart (fail-closed validation at startup).
Worker(s): `STS_C3_LOCAL_IP`/`STS_C3_BACKEND` as needed + executor socket
(already present) + the V61 kernel-tunnel provisioning on the ingress.
Every step is reversible (disable the env → withdraw directives → the
agent removes the DNAT; the expiry loop is the backstop).
