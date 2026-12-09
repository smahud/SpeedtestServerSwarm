# Ookla Protocol Parity — Scope, Evidence and Gaps

**Scope:** Native measurement daemon compatibility with official Ookla clients.  
**Architecture authority:** CONTRACT and Operator Architecture Amendment.

## 1. Compatibility principle

The server adapts to authentic, unmodified official Ookla clients. Do not modify the client, patch the client protocol, fake server identity, fabricate measurement results or use a custom client to satisfy an acceptance gate.

Protocol parity and Swarm distribution are separate concerns:
- Protocol parity proves a node can serve the tested official-client protocol behavior.
- Swarm distribution proves one official-client session can be directly served by multiple physical nodes without a single-node payload relay.
- Passing one does not prove the other.

## 2. Existing test/evidence locations

- internal/httpapi/parity_test.go — HTTP response/parity regression coverage.
- internal/native/tls_test.go — TLS/NetGauge behavior.
- internal/native/ws_test.go and internal/native/udploss.go — WebSocket and UDP loss/control behavior.
- tests/e2e/sslprops_test.go — properties/TLS integration coverage.
- tests/e2e/daemon_swarm_test.go — daemon role and Swarm integration.
- docs/research/ssl-props/OFFICIAL_BINARY_SSL_EVIDENCE.md — historical empirical observations against official binary version 2.11.5.2.
- docs/research/test-evidence.md and report/ — dated test evidence.

Each evidence item is limited to its exact version, environment and commit. Historical official-client EXIT=0 runs do not imply current Ookla platform approval or final physical multi-node distribution.

## 3. Required parity surfaces

Validate as applicable:
- HTTP endpoint paths, methods, headers and response semantics;
- NetGauge command framing, TCP line parsing and UDP datagrams;
- WebSocket upgrade and message semantics;
- TLS certificate selection, SNI, ALPN and properties behavior;
- UDP loss/control channel framing, session affinity and attribution;
- upload/download byte accounting and connection lifecycle;
- official client completion, result integrity and EXIT=0.

The exact required properties/ports remain governed by templates/OoklaServer.properties and CONTRACT. Port 8080 is the only mandatory inbound Swarm port; do not silently add ports.

## 4. Additional requirements for distributed sessions

A backend receiving a selected measurement flow must satisfy the official client's expected server identity and TLS/protocol behavior. Determine which connection types may be distributed independently and which must remain pinned. Preserve loss-channel affinity and symmetric UL/DL routing. Never assume the Ookla directory Server ID is identical to the native daemon's protocol UUID.

## 5. Current status and limits

The repository has unit/e2e parity tests and historical official-client campaigns. Those establish only the tested protocol paths and releases. The current V8 ingress proxy can complete official-client sessions but still transits remote payload through one ingress. The V9 ECMP CI lab is not physical VPS acceptance. The final direct multi-node DL+UL objective remains OPEN.

## 6. Required evidence for future changes

Every protocol-affecting change must include:
- exact official client binary/version and provenance;
- exact server release SHA and properties;
- reproducible test command and output;
- protocol/TLS/UDP evidence;
- client EXIT code and genuine result;
- regressions against existing tests;
- if distribution is involved, per-node native and physical NIC counters and routing proof.

Do not label official-client platform acceptance, production performance or final distribution PASS without the corresponding real-world evidence.
