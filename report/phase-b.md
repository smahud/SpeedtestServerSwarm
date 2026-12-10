> **HISTORICAL EXECUTION EVIDENCE — NOT CURRENT POLICY OR EXECUTION INSTRUCTIONS (2026-12-10).** This report records source, tests, infrastructure and policy at its original date. Preserve its claims as historical evidence only. Current binding policy is Architecture Constitution v1.2, `CONTRACT.md`, `TERMS_OF_SERVICE.md` (`tos-2026-12-10`), `OPERATOR_DECISION_BASELINE_2026-12-10.md` and `START_HERE.md`. Any older ToS/consent, Controller authority, enrollment or installer statements are superseded. Do not execute commands copied from this report without revalidation and explicit deployment authorization.

---

# Phase B — real runtime swarm agent (finding A02) + daemon-level e2e

Date: 2026-11-28 · Branch: phase-a/p0-trust-auth (continued) · Base: f5ed57e

## What changed

- `internal/swarm/agent.go` (NEW): the node agent runtime —
  challenge→consent-signed enroll over HTTP, exponential backoff+jitter
  while pending, periodic members sync once enrolled, durable identity
  via state dir, states standalone/pending/enrolled. Best-effort by
  design: NEVER fails the native data plane.
- `cmd/speedtestserver/main.go`: the agent is actually WIRED —
  `SPEEDTESTSERVER_MASTER_API` env starts `go agent.Run(ctx)` for
  non-master roles (A02 closed: no more swarm code reachable only from
  unit tests). Master construction now uses `NewAPIServerState` with
  the durable state dir (S03 at production wiring level).
- `internal/httpapi/httpapi.go`: two control-plane carve-outs in the
  HTTP parity gates (both REQUIRED for the wired control plane to work
  on a cert-less node and both security-neutral — the mux itself
  enforces fail-closed auth):
  1. `/swarm/` bypasses the speedtest Host allowlist check (previously
     a cert-less node 307-redirected its OWN control API to
     https://localhost — enrollment could never land);
  2. `/swarm/` bypasses the JWT-shape bearer gate (control token is an
     opaque operator credential, verified by the mux, not a JWT).
  All other speedtest-surface parity behavior is untouched.
- `internal/swarm/agent_test.go` (NEW): live-HTTP tests against a real
  control APIServer (httptest): enroll over network, agent restart
  keeps same NodeID, master restart keeps membership, unreachable
  master keeps agent pending without minting a second identity.
- `tests/e2e/daemon_swarm_test.go` (NEW): daemon-level e2e — the REAL
  built binary as master, an in-process agent enrolling through the
  binary's actual /swarm/v1 HTTP surface; asserts 401/200 fail-closed
  auth, durable members.json on disk, member present with key bound,
  and the native NetGauge plane (raw TCP HI→HELLO) still answering.

## Test evidence (Go 1.27.4, linux/amd64)

- `go build ./...` PASS · `go vet ./...` PASS
- `go test ./...` PASS — all packages, incl. new agent + e2e tests
- `go test -race ./internal/swarm ./internal/control` PASS
- New: TestAgentEnrollsOverNetwork, TestAgentPendingWhenMasterUnreachable,
  TestMasterRegistrySurvivesRestart (swarm pkg); TestDaemonSwarmEnrollE2E
  (e2e, real binary).

## Structural note (documented honestly)

Two FULL daemons cannot coexist on one lab host under the repo's
mandatory-8080 rule (any port clash is fatal by design — fail-closed
bind). The daemon-level e2e therefore runs one real daemon + an
in-process agent; process-boundary coverage for a second full daemon
needs a second host/container (G3 on real VPS remains open until the
authorized rollout phase).

## Next (Phase C)

- Peer-to-peer gossip transport between agents (member records signed
  per-owner), health probes, leave/tombstone propagation end-to-end.
