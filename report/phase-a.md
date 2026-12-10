> **HISTORICAL EXECUTION EVIDENCE — NOT CURRENT POLICY OR EXECUTION INSTRUCTIONS (2026-12-10).** This report records source, tests, infrastructure and policy at its original date. Preserve its claims as historical evidence only. Current binding policy is Architecture Constitution v1.2, `CONTRACT.md`, `TERMS_OF_SERVICE.md` (`tos-2026-12-10`), `OPERATOR_DECISION_BASELINE_2026-12-10.md` and `START_HERE.md`. Any older ToS/consent, Controller authority, enrollment or installer statements are superseded. Do not execute commands copied from this report without revalidation and explicit deployment authorization.

---

# Phase A — baseline, P0 trust/role/port gaps, negative tests

Date: 2026-11-29 · Branch: phase-a/p0-trust-auth · Base: main@7310033

## What changed (files)

- `internal/swarm/identity.go` (NEW): full-fingerprint NodeID
  (sha256(pub)[:16]); durable identity (state/identity.json, 0600,
  atomic rename, fail-closed on corrupt/over-permissive);
  ChallengeStore (issue/consume single-use, expiring, node-bound);
  LeaveRequest type.
- `internal/swarm/swarm.go`: Member gains PubKey + Epoch; Registry.Upsert
  is monotonic (epoch/LastSeen) and tombstones revoked members
  irreversibly.
- `internal/swarm/gossip.go`: Identity moved to identity.go; Apply uses
  the monotonic registry rule (stale write-backs are no-ops).
- `internal/control/api.go`: FAIL-CLOSED Mux (nil auth => 401); role-gated
  route mounting (master-only enroll/leave/members/manifest; node exposes
  health only); enrollment challenge bound to nodeID+nonce+consentVersion
  and CONSUMED exactly once (replay closed); role cannot be caller-selected
  (privileged roles need operator GrantRole); duplicate NodeID with a
  different key rejected 409-style, never overwritten; durable registry
  (members.json + roleGrants, atomic write, loaded at construct); leave
  endpoint with proof-of-possession (enrolled key must sign the leave);
  manifest responses are signed envelopes; request bodies bounded
  (MaxBytesReader 1 MiB).
- `cmd/speedtestserver/main.go`: -state flag (durable identity dir),
  -leave flag (best-effort authenticated leave, local stop always wins);
  control auth wired from SPEEDTESTSERVER_CONTROL_TOKEN env (absent =>
  routes closed); Mux gets the daemon role.
- `guest/src/worker.ts`: EXPLICIT GET-only allowlist
  (health/manifest/members) for /__guest/v1/* — no generic prefix
  proxy; other paths/methods => 403.
- `install.sh`: --role= flag (unit passes -role); --consent= records
  ToS acceptance (never inferred); binary installed ROOT-owned (service
  user cannot replace its own executable); uninstall performs
  best-effort `speedtestserver -leave` before teardown.
- `auto-update.sh`: STS_GITHUB_TOKEN defaults unset-to-empty (no set -u
  abort); flock single-flight; rollback path re-verifies service health.
- `docs/validation/swarm-baseline.md` (NEW): full S01–S09 audit with
  file:line evidence against HEAD 7310033.
- `docs/architecture/architecture.md`: 8443 draft text removed — control
  rides the authenticated /swarm/v1/* namespace on 8080 (S08 doc drift).

## Test evidence (Go 1.27.4, linux/amd64)

- `go build ./...` PASS · `go vet ./...` PASS
- `go test ./...` PASS (all 6 packages)
- `go test -race ./internal/control ./internal/swarm` PASS
- NEW negative tests, all PASS:
  N1 nonce replay · N2 role forgery (grant-required + grant-pass) ·
  N3 duplicate ID/different key (original preserved) · N4 fail-closed
  auth (nil => 401 on every protected route; health public) ·
  N5 node-role mux read-only (404 on enroll/members/manifest) ·
  N6 durable registry across restart (members + grants) ·
  N7 manifest = Signed envelope · N8 leave wrong-key 403 / legit 200
  + tombstone · G1 stale write-back · G2 revoked-not-revived ·
  G3 identity persistence + fail-closed · G4 challenge single-use.
- Worker: `tsc --noEmit` clean (typescript@5 + workers-types).

## Still open (next phases)

- S04 transport/scheduler for gossip (runtime integration), signed
  per-owner member records end-to-end — the merge rules and persistence
  are in place; the exchange loop itself is Phase B.
- S05 Worker signed independent cache (KV) + stale-recovery — the
  allowlist closes the open-proxy half; the availability half is Phase C.
- T01/T02 style multi-process gates need real sockets (Phase B/E).
