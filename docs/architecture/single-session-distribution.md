# Single-Session Multi-Node Measurement Distribution

**Binding requirement:** [CONTRACT §6](../../CONTRACT.md) and [Operator Architecture Amendment](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).

## 1. Final objective

One unmodified official Ookla client session connects to the registered VPS-1 endpoint:

- speedtest.lumajangnetworks.my.id:8080
- Ookla directory Server ID 75239
- physical registered host: VPS-1

Within that one session, at least two independent physical Swarm nodes must directly serve actual Download payload and at least two independent physical nodes must directly receive actual Upload payload. No single VPS may carry all remote measurement payload as transit. Cloudflare Guest and the Controller control plane never carry measurement payload.

The client remains unmodified and computes a genuine result. Do not combine separate client sessions, manipulate bytes/results, spoof server identity or use DNS tricks to claim one-session distribution.

## 2. Required flow model

The client uses the registered endpoint as its logical entry point. The Swarm must steer eligible per-connection measurement flows to healthy native physical nodes. Each selected node terminates its own measurement flow and sends/receives payload directly with the client through a validated symmetric network path.

The design must preserve:
- official server identity and directory registration;
- TLS certificate, SNI, ALPN and daemon identity semantics;
- per-connection handshake and session state;
- HTTP/HTTPS/WebSocket behavior;
- UDP loss/control-channel affinity and correct attribution;
- symmetric routing for both DL and UL;
- health/capacity-aware selection, withdrawal and fallback;
- exact per-node byte accounting and genuine client completion.

Do not assume the Ookla directory Server ID is identical to a native daemon protocol UUID. Verify each identity field and its client behavior.

## 3. What does not satisfy the target

- A central ingress that terminates client TCP and proxies every remote backend flow.
- One VPS forwarding all remote DL or UL payload for other nodes.
- DNS round-robin or multiple independent endpoints where the client pins one endpoint.
- Multiple official-client sessions or multi-user aggregate throughput.
- Separate test results combined by a dashboard.
- Namespace-only lab results presented as physical VPS proof.
- Synthetic counters, guessed capacity or fabricated client output.
- A Worker/Cloudflare path carrying measurement payload.

## 4. Current V8 implementation — intermediate only

The current Go V8 distributor is implemented in internal/native/distributor.go and wired by cmd/speedtestserver/distribution.go. It classifies measurement commands and proxies eligible connections to remote backends. Its own comments and metrics describe relayed connections and bytes. All remote backend payload transits the ingress node.

The V8 path has historical live official-client evidence and is useful as an intermediate/fallback experiment. It is not the approved final data plane because the ingress remains a mandatory transit bottleneck. Keep it only until a replacement has passed the full acceptance protocol and rollback is proven.

## 5. V9 ECMP candidate status

The repository contains tests/v9/ecmp-lab.sh and a CI v9-lab job. The recorded V9 campaign reports A1–A7 PASS_LAB for an ECMP/netns laboratory topology using the official client. This is lab evidence on the CI/test environment, not proof that independent physical VPS-0/VPS-1/VPS-2 nodes contribute payload in production.

A candidate is not selected for production solely because its namespace lab passes. It must be deployed and tested on the real provider network, including symmetric return routing, provider anti-spoofing, public endpoint behavior, UDP loss channel and TLS identity.

## 6. Candidate mechanisms

Candidates may include:
1. Anycast/ECMP VIP with per-flow hashing and direct server return.
2. Provider L4 load balancer with direct-server-return/client-IP preservation.
3. LVS-DR/LVS-IPIP or eBPF/kernel steering.
4. A minimal application-aware edge only if it does not transit bulk payload and preserves loss/control semantics.

The method is flexible; the final behavior is not. A candidate requiring a new paid service must be presented to the operator before adoption. Avoid adding frameworks or dependencies without measurable need.

## 7. Mandatory physical acceptance procedure

1. Record release SHA, VPS identities, public endpoint, route, NIC names and baseline health.
2. Run a matched VPS-1-only baseline using the same official client/version and comparable conditions.
3. Start at least two independent physical serving nodes and verify their signed membership, health and capacity.
4. Start per-node native counters and physical NIC counters on all participating nodes.
5. Execute one official, unmodified client session to the registered VPS-1 hostname/Server ID.
6. Prove at least two physical nodes contributed real DL bytes and at least two contributed real UL bytes.
7. Prove no node carried all remote payload transit; compare daemon bytes and NIC ingress/egress per node.
8. Verify client EXIT=0, result integrity, TLS/session behavior and UDP loss/control semantics.
9. Withdraw one node and verify safe re-steering/fallback without corrupting the session.
10. Restore ordinary VPS-1 single-node behavior and prove rollback.

The evidence package must include client version/output, exact command, timestamps, release SHA, node identities, native metrics, NIC counters, routing/steering state, loss-channel evidence, baseline comparison and rollback result. No production PASS is claimed without this package.

## 8. Status

- V8 ingress proxy: IMPLEMENTED / PASS_REAL historical, INTERMEDIATE only.
- V9 ECMP candidate: PASS_LAB in the recorded lab campaign; physical multi-VPS acceptance NOT_RUN / OPEN.
- Final one-session direct multi-node DL+UL: TARGET / NOT YET PROVEN.
