# Distributed Data-Plane Research — Direct Physical Payload Distribution

**Status:** INVESTIGATION; final physical acceptance OPEN  
**Binding objective:** CONTRACT §6 and Operator Architecture Amendment 2026-12-09.

## 1. Problem statement

Distribute one unmodified official Ookla client session to the registered VPS-1 endpoint across multiple independent physical Swarm nodes. At least two nodes must contribute actual DL payload and at least two nodes actual UL payload in the same session. No single VPS may transit all remote payload. The client result must remain genuine.

The registered entry endpoint is speedtest.lumajangnetworks.my.id:8080 / Ookla Server ID 75239 on VPS-1.

## 2. Fixed constraints

- Official client remains unmodified.
- One client session and one registered endpoint; no aggregation of independent sessions.
- Each serving node terminates its own assigned measurement connection and directly exchanges payload with the client.
- No mandatory single-VPS bulk-payload relay.
- Guest Worker and Controller control plane never carry measurement payload.
- Preserve server identity, TLS/ALPN, HTTP/WebSocket, UDP loss/control behavior and client result integrity.
- Capacity and health determine eligibility; failed nodes withdraw safely.
- A matched VPS-1-only baseline and rollback are mandatory.
- New paid infrastructure or dependencies require an explicit operator decision.

## 3. Candidate matrix

| Candidate | Mechanism | Current evidence | Decision |
|---|---|---|---|
| C1 Anycast/ECMP | One logical VIP, per-flow ECMP hashing to physical nodes, direct symmetric return | V9 CI/netns lab A1–A7 PASS_LAB in historical report; no independent production VPS proof | Continue physical validation; not production-approved |
| C2 Provider L4 + DSR | Provider distributes connections while preserving client source/return path | Not validated on the actual provider network | Investigate only if provider capability and cost are confirmed |
| C3 LVS-DR/IPIP/eBPF | Kernel-level per-flow steering with direct server return | Not validated across actual provider network | Investigate as alternative/fallback |
| C4 Minimal application-aware edge | Handles only control/loss-channel affinity; must not relay bulk measurement payload | Protocol feasibility remains to be tested | Complement to C1–C3 only if no bulk transit |
| C5 DNS round-robin | Multiple endpoint resolution | Client pins one endpoint and DNS does not prove one-session physical distribution | Reject as final solution |
| C6 Multiple sessions/users | Aggregate separate test sessions | Not one official-client session | Reject as final solution |

## 4. V8 is an intermediate relay, not the end state

The current V8 distributor lives in internal/native/distributor.go and cmd/speedtestserver/distribution.go. It accepts a client connection at an ingress and proxies eligible measurement streams to remote backends. Its counters explicitly track relayed client-to-backend and backend-to-client bytes. Therefore all remote backend payload transits the ingress.

Historical official-client PASS_REAL evidence proves V8's intermediate connection distribution works. It does not prove the required no-transit architecture. Keep V8 as a rollback/intermediate path only until a tested direct-distribution replacement is available.

## 5. V9 C1 lab result scope

The repository CI contains tests/v9/ecmp-lab.sh and a v9-lab job. The historical V10/V10b reports record A1–A7 PASS_LAB for the ECMP/netns lab. The lab tests official-client behavior and multiple logical serving namespaces on a CI runner. It is not an independent multi-provider physical VPS campaign and does not establish production routing, anti-spoofing, TLS identity, UDP loss-channel or symmetric-return behavior across the real VPS fleet.

Never upgrade PASS_LAB to PASS_REAL without new physical evidence.

## 6. Protocol and network questions before choosing a candidate

1. Which client TCP connections carry independent measurement streams, and which are session/control channels?
2. Does each backend need a shared daemon protocol UUID or another common identity?
3. How does the official client validate TLS certificate, SNI, ALPN and host identity on every connection?
4. Which connections must remain pinned to one physical node?
5. How is UDP loss/control traffic associated with the correct measurement session and backend?
6. Can UL packets return directly from the serving node without asymmetric-path filtering?
7. Do provider anti-spoofing, source-address validation, security groups or upstream routing prevent direct server return?
8. Can health/capacity steering withdraw a backend without corrupting in-flight client protocol state?
9. How do per-node daemon counters compare with physical NIC counters and client-reported totals?
10. Can the system revert to ordinary VPS-1-only service without changing official client configuration?

These questions must be answered with packet captures, protocol logs and official-client runs. Do not infer behavior from a namespace-only test.

## 7. Physical acceptance protocol

Use the procedure in [single-session-distribution.md](single-session-distribution.md). Minimum proof:
- one official client session to VPS-1's registered hostname/ID;
- two or more independent physical nodes contribute actual DL;
- two or more independent physical nodes contribute actual UL;
- native per-node byte counters and physical NIC counters agree within explained protocol overhead;
- no node transits all remote payload;
- client EXIT=0 and genuine result;
- TLS/session/UDP loss semantics remain correct;
- health withdrawal and fallback work;
- baseline and rollback recorded.

## 8. Current verdict

V8 is IMPLEMENTED / PASS_REAL historically / INTERMEDIATE. V9 C1 is PASS_LAB only. C2/C3/C4 remain INVESTIGATION. The final physical one-session direct multi-node DL+UL objective remains OPEN / NOT PROVEN. Do not select a final mechanism until the exact physical acceptance protocol passes.
