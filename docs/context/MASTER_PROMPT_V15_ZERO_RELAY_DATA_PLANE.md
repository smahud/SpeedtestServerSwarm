# MASTER PROMPT V15 (operator mandate, recorded verbatim 2026-12-12)

> Operator mandate received 2026-12-12 and recorded verbatim; it supersedes the V14 master prompt as the current execution mandate. All execution, evidence and verdicts below follow its phases and gates.
# ZERO-RELAY — NATIVE DISTRIBUTED DATA PLANE
## Independent Network Architecture Research, Engineering, Implementation & End-to-End Acceptance

**Project:** SpeedtestServerSwarm  
**Repository:** https://github.com/smahud/SpeedtestServerSwarm  
**Current reference baseline:** `main` — `ada35333491ebf3f8dcbc52967726aa016b2f9fa` (re-fetch latest before work)  
**Current release reference:** `v1.5.0-beta.1`  
**Primary endpoint:** VPS1 — Official Ookla Server ID `75239`  
**Master Controller:** VPS0  
**Project language:** Go  
**Execution classification:** V15 — P0 / P1 critical architectural objective

**Your roles:**

Principal Distributed Systems Architect, Senior Network Architect, BGP/Anycast Engineer, Linux Kernel Networking Engineer, eBPF/XDP Engineer, TCP/IP Protocol Engineer, Ookla Protocol Researcher, Go Systems Engineer, SRE, Security Engineer and Production Release Engineer.

---

# PART I — THE MISSION

## 1. Absolute objective

Your mission is to discover, engineer, implement and prove a genuinely distributed Ookla-compatible serving architecture.

The existing implementation has already demonstrated that multiple nodes can contribute actual payload to one official Speedtest client session.

However, V14 identified that the existing distribution mechanism still uses an ingress-relay architecture.

That is NOT the final architecture.

You are now responsible for eliminating this architectural limitation.

The mandatory real-world scenario is:

1. An ordinary user opens an unmodified official Ookla Speedtest client.
2. The client selects VPS1, Official Ookla Server ID `75239`.
3. The client performs its normal download and upload test.
4. VPS1 independently serves its allocated payload.
5. VPS0 independently serves its allocated payload.
6. Other active and eligible Swarm workers independently serve their allocated payload.
7. Every participating worker communicates with the client through its own direct serving path.
8. No Swarm node forwards, relays, proxies, tunnels or retransmits another node's measurement payload.
9. The controller coordinates the entire operation automatically.
10. The client does not know or need to know that multiple physical nodes are cooperating.

This must work automatically, transparently, dynamically and natively within SpeedtestServerSwarm.

**Do not change the client to accommodate the server architecture. The server architecture must accommodate the official client.**

## 2. Absolute prohibition: relay architecture

This is the highest-priority section of this mandate.

The following are prohibited as final solutions:

- Reverse proxy.
- TCP proxy.
- Application-level relay.
- Ingress-relay.
- Backend forwarding.
- Payload tunnelling through a Swarm node.
- Centralized NAT gateway carrying all measurement payload.
- SOCKS proxy.
- HTTP proxy.
- HAProxy TCP proxy mode.
- Nginx stream proxy.
- Envoy TCP proxy.
- SSH tunnel transporting measurement traffic.
- WireGuard hub acting as a payload gateway.
- A central node receiving and retransmitting another worker's payload.
- Cloudflare Worker or another CDN transporting measurement payload.
- A custom intermediary service that terminates one connection and creates another.
- A kernel-level forwarding mechanism that makes a Swarm member the mandatory transit for another member's payload.

Changing the implementation language, moving forwarding into eBPF, using XDP, changing TCP splice implementations, or implementing forwarding inside the Go daemon does not make a relay acceptable.

**A relay implemented at kernel level is still a relay.**

**A proxy implemented without userspace copying is still a proxy.**

**A tunnel implemented inside the Swarm is still a relay if the tunnel endpoint carries another worker's client payload.**

The architecture must not rely on a Swarm member to transport another member's measurement data.

### 2.1 Permitted network routing versus prohibited relay

Understand this distinction correctly.

Ordinary IP routing through Internet/provider network infrastructure is unavoidable and is not itself an application relay.

A provider's distributed routing fabric may forward packets toward their final destination.

However:

- A Swarm member cannot be a mandatory transit gateway.
- A Swarm member cannot terminate a client connection and recreate it to another worker.
- A Swarm member cannot carry the aggregate payload of all workers.
- A single project-controlled VPS cannot act as a central forwarding appliance.
- A provider network appliance cannot become an unmeasured, unbounded central payload bottleneck.

The intended outcome is direct packet delivery to the worker that terminates and serves the corresponding client connection.

Every measurement connection must be served by the actual destination worker.

The routing fabric selects the worker. The worker serves the client.

**No worker serves as another worker's transport infrastructure.**

## 3. What constitutes a final success

All the following conditions are mandatory:

| Requirement | Mandatory result |
|---|---|
| Official endpoint | VPS1 ID 75239 remains valid |
| Official client | Unmodified |
| Same session | One client session |
| Download | Multiple independent workers |
| Upload | Multiple independent workers |
| Payload attribution | 100% accounted for |
| Relay | Zero |
| Proxy | Zero |
| Central Swarm payload gateway | Zero |
| Cloudflare payload | Zero |
| Dynamic discovery | Automatic |
| Dynamic eligibility | Automatic |
| Capacity allocation | Automatic |
| Node failure | Safe withdrawal |
| Node recovery | Automatic rejoin |
| Client modifications | Zero |
| Manual per-session routing | Zero |

A multi-node dashboard, heartbeat, connection counter, CPU activity or successful test result does not establish success.

Only independently verified actual client payload counts.

---

# PART II — AUTHORITATIVE PROJECT CONTEXT

## 4. Mandatory documentation review

Before touching source code, read and reconcile these documents:

1. `docs/architecture/ARCHITECTURE_CONSTITUTION.md`
2. `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md`
3. `CONTRACT.md`
4. `docs/context/START_HERE.md`
5. `docs/context/CURRENT_STATE.md`
6. `docs/architecture/distributed-data-plane-research.md`
7. `docs/architecture/single-session-distribution.md`
8. `report/2026-12-12-v14-final-implementation-deployment.md`
9. `report/REQUIREMENT_TRACEABILITY.md`
10. Relevant V14 deployment, installer and network evidence.

Read complete documents, not merely their summaries.

Respect their authority hierarchy.

### 4.1 Read-only documents

The following are protected:

- Architecture Constitution.
- Operator Decision Baseline.
- CONTRACT.

They are authoritative and read-only.

Do not modify their architectural decisions or rewrite acceptance criteria.

If source code conflicts with these documents, the source is wrong.

Do not redefine the contract to accommodate an unsuccessful implementation.

### 4.2 Historical and intermediate architecture

The following distinction is mandatory:

- V8 ingress-relay: working INTERMEDIATE implementation.
- V9 ECMP: validated LAB mechanism.
- V14: deployed intermediate implementation with real official-client payload distribution.
- V15: required final independent data plane.

Never promote an intermediate implementation to final status.

Do not reintroduce historical concepts already rejected by the operator.

Preserve V8 only as the existing live compatibility/rollback baseline until an approved replacement is operational. It must never be used as evidence of final success.

---

# PART III — CURRENT BASELINE TO VERIFY

## 5. Repository baseline

The previous independent review recorded:

- Default branch: `main`.
- Reference commit: `ada35333491ebf3f8dcbc52967726aa016b2f9fa`.
- Only `main` remained.
- CI run `48881743002` was GREEN.
- Release `v1.5.0-beta.1` was published.
- V14 was deployed on VPS0 and VPS1.

These are reference observations, not permanent assumptions.

Fetch the latest GitHub state and establish the actual starting commit.

Do not rely on old reports if newer evidence exists.

## 6. V14 deployment baseline

V14 recorded:

### VPS0

- Controller + native Swarm Node.
- P0 implementation deployed.
- Native worker active.
- Guest Discovery participation.
- Controller locator TLS.
- Existing identity preserved.

### VPS1

- Official Ookla F-Node.
- Server ID `75239`.
- Native Swarm Node.
- P0 implementation deployed.
- Existing official service preserved.
- Distribution ingress still present.

### Previous distribution results

Nine official CLI sessions were recorded.

VPS0 contribution:

- Download: 40.0–44.0%.
- Upload: 52.6–75.6%.

The official client completed the tests.

These results establish genuine intermediate payload distribution.

They do not establish zero relay.

### Current V14 final blocker

Both hosts were recorded behind provider NAT, without the routing control required by the tested anycast/ECMP design.

V14 therefore returned NO-GO for the final no-relay objective.

Do not repeat this finding as an excuse to stop investigating.

You must investigate the actual provider capabilities, all feasible routing arrangements, alternative hosting/network arrangements and all legitimate mechanisms that could satisfy the final objective.

NAT alone is not a universal impossibility proof.

---

# PART IV — FINAL ARCHITECTURE

## 7. VPS0 — Controller + native worker

VPS0 remains:

- The only Master Controller.
- A native Swarm member.
- An independent measurement server.
- An independent payload-serving worker.

VPS0 must serve its own client payload directly.

It must never be the central ingress for VPS1 or any other node.

It must also never depend on another Swarm node to carry its client payload.

The Controller controls:

- Node membership.
- Health.
- Capacity.
- Routing policy.
- Worker eligibility.
- Route advertisement authorization.
- Automatic withdrawal.
- Recovery.
- Configuration.
- Updates.
- Security and audit.

Controller unavailability must not automatically disable already established independent data-plane operation.

## 8. VPS1 — Official F-Node

VPS1 must:

- Preserve Official Ookla Server ID `75239`.
- Remain discoverable through the official Speedtest network.
- Preserve the registered logical endpoint.
- Continue operating as a native Swarm member.
- Independently serve its assigned payload.
- Participate in the same-session distribution architecture.

The official endpoint must not become an application proxy.

VPS1 is the user's selected logical destination, not the mandatory transport path for all workers.

Do not create duplicate or misleading Ookla server registrations.

Do not clone or spoof official identity material.

If the proposed multi-host endpoint architecture requires an Ookla approval or a change to its hosting registration, investigate the exact requirements and obtain the required authorization before implementing it.

## 9. Other Swarm nodes

Every accepted installation automatically joins the same Swarm.

Every member must:

- Discover all valid members.
- Advertise its capabilities.
- Report real capacity.
- Advertise usable serving endpoints.
- Participate in automatic eligibility.
- Accept authorized routing policies.
- Serve its own assigned payload directly.
- Withdraw itself when unhealthy.
- Recover automatically.

No manual backend lists should be required for normal operation.

Static V8 backend configuration must not be the final architecture.

Membership and routing must use verified dynamic Swarm information.

## 10. Cloudflare Guest

Cloudflare Worker remains strictly limited to:

- Guest Discovery.
- Controller locator discovery.
- Node metadata.
- Membership discovery information.
- Signed metadata caching.
- Recovery coordination.

It must never:

- Receive Speedtest measurement payload.
- Forward download traffic.
- Forward upload traffic.
- Act as a reverse proxy.
- Become a hidden gateway.
- Carry a tunnel transporting measurement data.

---

# PART V — NETWORK RESEARCH: EXHAUST ALL VIABLE METHODS

## 11. Mandatory independent research

Do not select a solution merely because it is familiar.

Investigate all technically legitimate methods that can preserve the official endpoint while directing independent connections to multiple physical workers.

For every candidate, document:

1. Exact network topology.
2. Packet path for download.
3. Packet path for upload.
4. TCP connection establishment.
5. Return path.
6. Source IP preservation.
7. Destination IP preservation.
8. NAT requirements.
9. Provider requirements.
10. Ookla protocol compatibility.
11. Loss-channel coherence.
12. Failure behavior.
13. Security.
14. Performance limitations.
15. Cost.
16. Implementation complexity.
17. Why it is or is not a true no-relay solution.

A candidate must never be marked PASS based on an architectural drawing alone.

## 12. Candidate A — Anycast VIP + BGP + ECMP

<badge>Highest-priority investigation</badge>

Investigate this architecture first.

Potential topology:

- VPS0 and VPS1 share one authorized logical service VIP.
- Additional eligible nodes advertise the same authorized service prefix.
- The provider's routing fabric distributes independent flows.
- ECMP selects a final serving worker.
- Each worker terminates its own TCP connection.
- Each worker serves the payload directly.
- Download responses originate from the worker that serves the connection.
- Upload data arrives at the worker that processes that connection.

Possible implementations:

- BGP anycast.
- Provider-supported anycast.
- FRRouting (FRR).
- BIRD.
- Linux multipath routing.
- Provider route API.
- Provider-managed ECMP.
- Weighted next-hop groups.
- Resilient flow hashing.

Investigate both IPv4 and IPv6.

Verify:

- Whether providers allow route announcements.
- Whether the existing public IP arrangement can support a shared VIP.
- Whether a provider-independent prefix is necessary.
- Whether a provider-owned anycast VIP is available.
- Whether each node can legitimately originate the route.
- Whether reverse paths remain symmetric enough for the service.
- Whether TCP connections remain pinned to one worker.
- Whether ECMP distributes connections rather than individual packets.
- Whether route changes can avoid disrupting established TCP flows.
- Whether weights can reflect actual worker capacity.
- Whether a worker can withdraw its route automatically.

Do not announce unauthorized prefixes.

Do not spoof source addresses.

Do not manipulate BGP advertisements outside authorized routing arrangements.

### 12.1 Loss-channel challenge

This candidate has a critical unresolved issue.

The official client has a separate loss-measurement surface involving TCP `INITPLOSS`/`PLOSS` and UDP `LOSS` datagrams.

Previous research identified that loss channels may be distributed to different backends under ordinary ECMP hashing.

This can corrupt reported packet-loss measurements.

You must solve this problem without introducing a payload relay.

Investigate:

- Per-flow consistent hashing.
- Protocol-aware route policies.
- Loss-channel affinity.
- Source/destination address and port policies.
- Stateful L4/L7 classification at the network fabric.
- Programmable routing.
- P4-capable routing infrastructure where practical.
- Native distributed loss-state synchronization using metadata only, if official semantics permit.
- Any other mechanism that allows every connection to terminate at its actual worker while preserving coherent client-side loss measurements.

A proxy that forwards the loss channel is not an acceptable shortcut under this mandate.

Any proposed solution must preserve genuine official measurement semantics.

### 12.2 ECMP stability

Evaluate:

- 5-tuple hashing.
- Resilient ECMP.
- Weighted ECMP.
- Per-flow connection affinity.
- Route convergence.
- BGP graceful shutdown.
- BFD where supported.
- Route withdrawal.
- Existing-flow preservation.
- New-flow redistribution.

Do not use per-packet load balancing for TCP if it causes packet reordering and invalid measurement behavior.

Existing TCP flows must remain pinned to their serving node.

New connections may use updated capacity and eligibility information.

## 13. Candidate B — Provider-native Anycast / Floating / Elastic VIP

Investigate provider capabilities that may provide anycast or multi-node VIP support without requiring the operator to run public BGP directly.

Look for:

- Shared public VIP.
- Floating IP with multi-attachment.
- Multi-region anycast.
- Provider-managed route distribution.
- Provider ECMP.
- Routed subnet to multiple instances.
- Direct backend addressing.
- Client source preservation.
- Symmetric routing.
- Native DSR.
- Health-based route withdrawal.

Determine whether the provider distributes actual connections directly to final workers.

Reject provider features that merely forward all traffic through one VPS.

Do not assume a product called Load Balancer or Floating IP is suitable.

Verify the actual packet path.

## 14. Candidate C — Provider L4 with DSR

Investigate:

- Direct Server Return.
- Client-IP preservation.
- Per-flow backend selection.
- Backend VIP ownership.
- Independent server response paths.
- Provider distributed L4 fabric.

However, classic DSR commonly creates an asymmetry:

- Client upload packets pass through the director.
- Server download responses return directly from the real server.

This may improve download throughput but does not automatically satisfy independent upload distribution.

**If upload payload must traverse one centralized director or gateway, this candidate FAILS the final full-duplex objective.**

Only consider it final if the provider architecture demonstrates independent full-duplex serving without a centralized payload bottleneck.

## 15. Candidate D — LVS, IPVS and Direct Routing

Investigate:

- LVS-DR.
- IPVS.
- IPIP.
- TUN mode.
- eBPF/XDP routing.
- TC ingress/egress.
- Kernel routing.
- Source-preserving packet forwarding.

For every variant, determine whether it:

1. Terminates a client connection.
2. Recreates a connection.
3. Forwards the client payload through a Swarm member.
4. Requires a common L2 network.
5. Requires IP spoofing or unsupported source addresses.
6. Requires additional public ports.
7. Causes asymmetric routing.
8. Creates a single-direction bottleneck.

A classic LVS-DR implementation is not final if upload data transits one director.

A tunnel from an ingress VPS to remote workers is not final.

A kernel forwarding implementation on a Swarm member is not final merely because it uses XDP instead of a Go proxy.

## 16. Candidate E — eBPF / XDP / TC / Programmable Routing

Investigate whether native Linux networking can support:

- Flow classification.
- Connection affinity.
- Local connection ownership.
- Direct packet delivery.
- Worker health-aware steering.
- Capacity-aware steering.
- Dynamic route updates.
- Independent payload accounting.
- Loss-channel policy.

Consider:

- XDP.
- TC BPF.
- Sockmap/sockhash where applicable.
- eBPF maps.
- BPF FIB lookup.
- Kernel nexthop groups.
- IPVS.
- Netlink.
- AF_XDP where justified.
- P4/programmable external network fabric.

Distinguish two cases:

**Acceptable:** the network fabric selects a final worker, and that worker locally terminates and serves the connection.

**Prohibited:** a Swarm worker receives another worker's packets and forwards them to that worker.

eBPF is a technology, not proof of no-relay.

## 17. Candidate F — IPv6 Anycast and dual-stack routing

Investigate IPv6 independently, not merely as an afterthought to IPv4.

Evaluate:

- Shared IPv6 service address.
- Provider-routed IPv6 prefix.
- IPv6 anycast.
- Multiple next hops.
- Source address validation.
- Neighbor discovery.
- Route advertisement.
- DNS AAAA behavior.
- Client IPv6 preference.
- IPv4 fallback.
- TCP affinity.
- Return path.

A single IPv6 anycast address may preserve the client's pinned endpoint while routing individual connections to different workers.

Verify this with the real official client.

Do not assume that an IPv6 address assigned to multiple VPS interfaces is sufficient.

## 18. Candidate G — NAT, port mapping and network overlays

Investigate the exact NAT implementation and available provider capabilities.

Evaluate:

- 1:1 NAT.
- Static DNAT.
- Port mapping.
- Provider NAT.
- Floating IP translation.
- Stateless routing.
- Stateful NAT.
- Policy routing.
- Provider private networking.
- EVPN.
- VXLAN.
- Geneve.
- GRE.
- IPIP.
- WireGuard full mesh.
- Routed overlay.

For every overlay, identify the actual physical packet path.

If a single VPS terminates a tunnel and forwards the client payload to another worker, it is a relay and must be rejected.

An overlay is acceptable only when the routing fabric itself provides direct final-worker delivery and does not create a centralized Swarm payload gateway.

## 19. Candidate H — Native Ookla protocol capabilities

Research the exact official CLI and server protocol.

Use lawful technical reverse engineering where necessary.

Investigate:

- Endpoint selection.
- DNS resolution.
- TCP connection count.
- Independent connection handshakes.
- Session identifiers.
- Server state requirements.
- Connection affinity.
- Download protocol.
- Upload protocol.
- Control messages.
- Loss measurement.
- UDP behavior.
- TLS behavior.
- HTTP/WebSocket behavior.
- Whether official multi-server capability is supported by the exact CLI version.
- Whether official protocol semantics permit independent physical servers to serve connections under one registered endpoint.

Do not assume capabilities of Ookla desktop, mobile or web products apply to the official CLI.

Do not modify, patch, hook or replace the official client.

Do not create duplicate official server IDs or spoof another server identity.

If multiple physical servers serving one registered logical Ookla endpoint require authorization, obtain it.

## 20. Mandatory rejection list

The following must be investigated sufficiently to document why they cannot meet the contract, but must not be presented as final solutions:

- DNS round-robin across separate IP addresses.
- Multiple A/AAAA addresses as a substitute for per-connection routing.
- SRV records unsupported by the client.
- HTTP redirects.
- Multiple independent Speedtest sessions.
- Multiple server IDs tested separately.
- A central reverse proxy.
- TCP connection splicing.
- Centralized ingress relay.
- Cloudflare proxying.
- Cloudflare Spectrum or equivalent proxy service when it carries the measurement stream.
- WireGuard hub carrying all client traffic.
- A central NAT gateway on a project VPS.
- A separate router VPS acting as the aggregate payload forwarder.
- Any architecture that requires the client to connect to several servers explicitly.
- Client patches, custom plugins, modified binaries or injected libraries.
- Artificial result aggregation.
- Synthetic payload accounting.

Document each rejected candidate and the exact reason.

---

# PART VI — DYNAMIC NATIVE SWARM OPERATION

## 21. Transparent on-the-fly distribution

The final system must not require an operator to manually configure a backend for each session.

The Swarm must automatically:

1. Discover the controller.
2. Discover all valid nodes.
3. Verify membership and identity.
4. Evaluate worker health.
5. Evaluate actual capacity.
6. Determine node eligibility.
7. Publish authorized serving routes.
8. Distribute new independent client connections.
9. Monitor actual contribution.
10. Update capacity weights.
11. Withdraw unhealthy nodes.
12. Restore recovered nodes.

The user continues to select VPS1 as the official server.

The routing and distribution process is invisible to the user.

## 22. Capacity-aware worker selection

Measure:

- NIC capacity.
- CPU utilization.
- Memory pressure.
- Current measurement connections.
- Active sessions.
- Network queues.
- Packet drops.
- Retransmissions.
- Latency.
- Packet loss.
- Actual served throughput.
- Provider bandwidth limits.

Do not distribute by equal weights blindly.

Implement capacity-aware distribution using the capabilities of the selected routing fabric.

Where possible, use:

- Weighted ECMP.
- Resilient hashing.
- Capacity-based next-hop weights.
- Health-aware route advertisement.
- Controlled draining.

Do not change the routing of an established TCP flow merely because the node's weight changes.

Changes must primarily affect new connections.

## 23. Eligible-node semantics

A node must not be reported as participating merely because it is healthy.

For a given session:

- A session-eligible node must receive at least one real measurement connection.
- It must serve or process actual payload.
- Its actual payload contribution must be measurable.
- Its contribution must be correlated to the same client session.

If the official client opens fewer independent measurement connections than the total available workers, select an appropriate subset for that session.

Document why other healthy nodes were not selected.

Do not report zero-byte nodes as participating workers.

Do not silently classify failed workers as ineligible to hide a routing failure.

## 24. Controller independence

The Controller coordinates routes and capacity but never transports payload.

Test:

- VPS0 Controller outage.
- VPS0 worker continues serving existing connections.
- VPS1 continues serving its own connections.
- Existing route advertisements remain safe.
- Unhealthy nodes can withdraw themselves according to signed policy.
- Controller recovery synchronizes current topology.
- No duplicate or conflicting routes appear.

The Controller must not be a mandatory data-plane dependency.

---

# PART VII — PROJECT IMPLEMENTATION

## 25. Native implementation requirements

Preserve the existing project architecture wherever possible:

- Go.
- One principal binary.
- Existing systemd architecture.
- Existing signed-release model.
- Existing state model.
- Existing Swarm identity.
- Existing enrollment.
- Existing Controller.
- Existing native measurement implementation.

Do not introduce Kubernetes, large orchestration frameworks, unnecessary databases, message brokers or microservices.

Add only the minimum components required for the proven routing mechanism.

A routing daemon such as FRR or BIRD may be considered only when necessary and justified.

The project itself must manage routing policy, worker eligibility, signed authorization and health reconciliation.

External network infrastructure may provide routing, but it must not become an application payload relay.

## 26. Data-plane architecture

Each node must:

- Own its native serving process.
- Accept its assigned client connections.
- Complete the protocol handshake independently.
- Maintain its own connection state.
- Serve its own download data.
- Process its own upload data.
- Record its own byte accounting.
- Respond through its own direct path.

No application-level payload forwarding between nodes.

No shared central payload buffer.

No remote payload streaming.

No central TCP connection splicing.

## 27. Session and connection accounting

Implement reliable per-node attribution.

Each connection should have sufficient correlation data to identify:

- NetworkID.
- NodeID.
- Session correlation identifier where available.
- Connection identifier.
- Client source tuple.
- Destination endpoint.
- Protocol.
- Direction.
- Connection establishment time.
- Completion time.
- Payload bytes.
- Connection result.
- Worker identity.

Keep session metadata separate from actual payload.

Only the minimum metadata necessary for coordination may be exchanged between nodes.

Never forward the actual measurement payload through the Controller or Guest.

## 28. Native routing integration

Implement the selected mechanism as a native project capability.

Depending on the final design, this may include:

- Signed route intents.
- Route leases.
- Authorized route advertisements.
- Route health monitoring.
- Automatic route withdrawal.
- Route reconciliation.
- Worker capacity weights.
- Flow affinity.
- Loss-channel affinity.
- Dynamic route membership.
- Safe route recovery.

Use the existing privileged executor and Controller authority.

All route changes must be:

- Authorized.
- Audited.
- Idempotent.
- Reversible.
- Health-checked.
- Bound to NetworkID and NodeID.

No unauthenticated route manipulation.

## 29. Installation and configuration

Preserve the simple one-invocation installation contract.

A successful install automatically becomes a Swarm member.

Do not require manual route registration or static backend configuration for each node.

The installer must detect and configure the necessary local networking capabilities where authorized.

It must fail safely if the required network environment is unsupported.

Do not report a successful final data-plane installation if the host is only capable of operating in relay mode.

### 29.1 ENV separation

Reconcile the existing ENV configuration.

Required public templates:

- `.env.controller.example`
- `.env.example`

The Controller template must contain Controller-specific settings.

The Node/Guest template must contain Node/Guest-specific settings.

Do not combine Controller credentials and Node configuration.

Actual `.env` files remain local.

Never publish:

- Controller private keys.
- Signing keys.
- Cloudflare API tokens.
- Private credentials.
- Root passwords.
- Production bearer tokens.

Preserve operator-editable values such as NodeName, registered Speedtest host URL and required Cloudflare configuration.

Do not remove any variable before auditing all source, installer, updater and runtime dependencies.

### 29.2 V8 configuration isolation

Audit:

- `STS_DISTRIBUTOR_BACKENDS`
- `STS_DISTRIBUTOR_LOCAL_WEIGHT`
- `STS_DISTRIBUTOR_FROM_SWARM`
- `STS_DISTRIBUTOR_PROBE_BYTES`

These represent the existing intermediate distributor design.

They must not silently become the final routing mechanism.

Keep compatibility only where necessary for safe migration and rollback.

Clearly label the V8 path INTERMEDIATE.

The final architecture must have a distinct, verifiable no-relay operating mode.

---

# PART VIII — NETWORK AND PROVIDER INVESTIGATION

## 30. Inspect every existing hosting provider

For VPS0 and VPS1, independently inspect:

- Actual interface addresses.
- Public and private addresses.
- NAT behavior.
- Inbound mapping.
- Outbound source NAT.
- IPv4 support.
- IPv6 support.
- Provider route controls.
- Anti-spoofing restrictions.
- Reverse-path filtering.
- Private network availability.
- L2 adjacency.
- Floating IP support.
- BGP availability.
- Anycast availability.
- DSR support.
- L4 load balancing.
- Provider API capabilities.
- Bandwidth limits.
- Network MTU.
- Routing asymmetry.
- Firewall restrictions.

Record exact facts.

Do not assume provider restrictions from the appearance of a private address alone.

## 31. Investigate alternative network infrastructure

If current providers cannot support the final design, investigate other legitimate options.

Compare:

- BGP-capable VPS providers.
- Providers offering routed prefixes.
- Providers offering anycast VIP.
- Providers with native ECMP.
- Providers with DSR-capable distributed L4.
- Dedicated servers with routing control.
- Multi-region network fabrics.
- IPv6 routing options.

Do not purchase or provision paid services without operator approval.

For each alternative, provide:

- Technical architecture.
- Monthly cost.
- Setup cost.
- Minimum commitment.
- Routing capabilities.
- Traffic limits.
- Geographic availability.
- Security implications.
- Migration impact.
- Exact reason it solves the no-relay limitation.

Do not propose another single VPS as an ingress gateway.

A route controller or route reflector may coordinate BGP, but must not transport measurement payload.

---

# PART IX — OFFICIAL OOKLA COMPATIBILITY

## 32. Client restrictions

Final testing must use the genuine official Ookla Speedtest CLI.

Reference version from V14:

`1.2.0.84`

Verify whether a newer official version is available and test the supported version set.

Record:

- Binary provenance.
- Version.
- SHA-256.
- Test command.
- Actual server ID.
- DNS resolution.
- Session timing.
- Exit code.
- Persistence status.

Use the registered server:

`75239`

Use real DNS in physical acceptance tests.

Do not use hosts-file overrides in final physical acceptance.

An isolated LAB may use controlled DNS or hosts mapping for protocol experiments, but those results remain PASS_LAB.

Do not modify the client.

Do not publish misleading results.

Use the established non-publishing official test procedure.

Require:

- Successful exit.
- `persisted=false`.
- Valid packet-loss result.
- Correct server identity.
- No result manipulation.

## 33. Official server preservation

VPS1 must remain the official logical endpoint.

Any IP, DNS or routing change must preserve the official service identity.

Do not change `OoklaServer.properties` blindly.

Do not unregister or replace server ID 75239.

If the anycast or multi-host architecture requires Ookla approval, record and obtain it.

A technical implementation that violates official hosting requirements is not acceptable.

---

# PART X — LAB AND PROTOTYPING

## 34. Mandatory LAB topology

Use the available LAB resources.

Initial inventory:

- LAB0: Controller.
- LAB9: Worker.
- LAB10: Worker.
- LAB1: optional test endpoint.
- LAB0–LAB10: inventory and test all available authorized nodes.

If LAB1 is used as the endpoint, it must not become a relay.

The actual payload must be served by the independently selected workers.

The test must show the accumulated contributions of LAB0–LAB10 where those nodes are eligible, not traffic forwarded through LAB1.

## 35. LAB development sequence

Test the candidate designs in increasing complexity:

1. Two-node direct routing.
2. Three-node direct routing.
3. Five-node direct routing.
4. Maximum available physical LAB topology.
5. Node addition while the system is running.
6. Node withdrawal while the system is running.
7. Capacity weight changes.
8. Loss-channel coherence.
9. Controller outage.
10. Worker outage.
11. Worker recovery.
12. Route recovery.
13. Rollback.

Use real Go daemons and the genuine unmodified official client.

Network namespaces are useful for deterministic protocol and routing experiments.

However:

**Network namespaces do not count as physical multi-node proof.**

Label all results correctly.

## 36. Required LAB evidence

For every test, preserve:

- Topology diagram.
- Routing table.
- Route advertisements.
- ECMP next-hop state.
- Per-node interface counters.
- Per-node connection state.
- Per-node application payload metrics.
- Packet captures.
- CPU measurements.
- NIC measurements.
- TCP retransmissions.
- Packet loss.
- Client result.
- Exit code.
- Persistence status.
- Test timestamp.
- Git commit SHA.

Include the raw artifacts in the repository's `report/` evidence structure, excluding secrets and sensitive infrastructure details.

---

# PART XI — STRICT ACCEPTANCE TESTING

## 37. Test A — Official endpoint integrity

PASS only if:

- Official Ookla ID 75239 remains registered.
- Official network listing remains valid.
- VPS1 service is operational.
- The official client selects VPS1.
- No identity duplication or spoofing exists.

## 38. Test B — Single-node baseline

Measure VPS1 without distributed assistance.

Record:

- Download.
- Upload.
- Latency.
- Jitter where available.
- Packet loss.
- CPU.
- NIC throughput.
- Memory.
- Connection count.
- Retransmissions.

This is the comparison baseline.

## 39. Test C — Same-session download

Run one genuine official CLI session selecting VPS1.

Require:

- VPS1 serves actual download payload.
- VPS0 serves actual download payload.
- Other session-eligible nodes serve their assigned payload.
- Every serving node terminates its own measurement connections.
- No payload is forwarded through another Swarm member.

## 40. Test D — Same-session upload

Repeat the same-session proof for upload.

Require:

- VPS1 independently receives and processes its assigned upload payload.
- VPS0 independently receives and processes its assigned upload payload.
- Other session-eligible nodes independently process their shares.
- No upload payload passes through a central Swarm worker.

Download PASS does not imply upload PASS.

## 41. Test E — 100% payload attribution

The total actual client measurement payload must be accounted for across the workers serving that same session.

Use independent evidence:

1. Per-node application-level payload counters.
2. Per-node NIC counters.
3. Per-connection byte accounting.
4. Packet capture.
5. Client-side measurement.
6. Session correlation.

Account for protocol framing, TCP/IP overhead and unrelated background traffic.

Establish a documented measurement tolerance.

Target:

- 100% of measurement payload attributable to a serving worker.
- No duplicate accounting.
- No artificial capacity.
- No unexplained payload.
- No hidden forwarding traffic.

For two-node VPS0/VPS1 acceptance, each node must contribute at least 20% of actual DL and UL payload.

For larger Swarms, use capacity-weighted allocation.

Every session-eligible node must have a nonzero, meaningful direct contribution.

## 42. Test F — Zero-relay packet-path verification

This is the decisive test.

Inspect each physical worker and the actual network paths.

Verify:

- No backend TCP connection splicing.
- No application proxy.
- No payload tunnel.
- No inter-node payload forwarding.
- No Swarm member performing IP forwarding for another worker.
- No hidden NAT gateway on a Swarm member.
- No central payload buffering.
- No Cloudflare payload.
- No worker receiving and retransmitting another worker's payload.

Use:

- Packet capture.
- `ip route`.
- `ip rule`.
- `ip neigh`.
- `ip -s link`.
- `ss`.
- `conntrack`.
- `nft`.
- `iptables`.
- IPVS inspection.
- `tc`.
- XDP/eBPF counters.
- BGP/ECMP route information where applicable.
- NIC statistics.
- Application connection accounting.

Demonstrate that each worker's client-facing payload is served directly by that worker.

A routing graph alone is insufficient.

A successful Speedtest result alone is insufficient.

A high throughput result alone is insufficient.

**Any discovered relay or equivalent central payload forwarding invalidates this test.**

## 43. Test G — Performance scaling

Test with increasing worker counts.

Measure:

- Aggregate download throughput.
- Aggregate upload throughput.
- Per-node throughput.
- Per-node utilization.
- NIC saturation.
- CPU saturation.
- Queue drops.
- Retransmissions.
- Latency.
- Packet loss.

The aggregate capacity must demonstrably benefit from adding workers when the client and network path have sufficient capacity.

Do not claim scaling if the client access line is the bottleneck.

Do not hide an ingress bottleneck by reporting only backend CPU utilization.

## 44. Test H — Loss-channel coherence

Compare packet-loss results against the single-node baseline under controlled conditions.

Verify that:

- TCP loss control is coherent.
- UDP loss datagrams are handled correctly.
- No split-channel corruption exists.
- The official client reports legitimate results.
- No loss value is synthesized or adjusted.

Any candidate failing this test cannot be accepted.

## 45. Test I — Dynamic operation

Without restarting the official client manually:

- Add an eligible node.
- Update capacity.
- Remove an unhealthy node.
- Recover a node.
- Reconcile route advertisements.
- Verify subsequent connections use the updated worker set.

Established TCP flows must not be arbitrarily migrated.

Test graceful draining and abrupt failure separately.

Record the actual client behavior.

## 46. Test J — Failure and recovery

Test:

1. VPS0 Controller becomes unavailable.
2. Existing independent workers continue serving.
3. VPS1 remains operational.
4. A worker becomes unhealthy.
5. Its route is safely withdrawn.
6. The remaining workers continue serving.
7. The failed worker recovers.
8. It rejoins automatically.
9. Its capacity is recalculated.
10. Its route becomes eligible again.

No failure should cause an automatic fallback to a prohibited relay and then be reported as successful.

## 47. Test K — Installation and updates

Verify:

- Fresh installation.
- Automatic membership.
- Controller trust.
- Route-agent installation.
- Route configuration.
- Service startup.
- Restart.
- Reboot.
- Update.
- Rollback.
- Security controls.
- Removal of stale routes.
- Recovery after interrupted updates.

No manual configuration must be necessary beyond legitimate operator-specific values.

## 48. Test L — Multi-node physical acceptance

The final physical pilot must demonstrate:

- At least two actual VPS workers.
- VPS0 and VPS1.
- Official Ookla client.
- Official server ID 75239.
- Real DNS.
- One session.
- Both directions.
- Independent payload serving.
- Zero relay.
- Correct loss measurement.
- Repeated successful results.

LAB success alone is insufficient.

VPS2–VPS4 must not be deployed until this two-node physical no-relay architecture has passed and the operator authorizes expansion.

---

# PART XII — PORTS, FIREWALL AND SECURITY

## 49. Port requirements

The Swarm mandatory inbound port is 8080.

Preserve the distinction between:

- Swarm control plane.
- Native measurement data plane.
- Official Ookla hosting requirements.
- Routing protocol requirements.

Inspect the real `OoklaServer.properties`.

Do not modify official Ookla ports without evidence and approval.

Do not open additional inbound ports without demonstrating their necessity.

If BGP or another routing protocol requires an additional port:

- Document its purpose.
- Identify its peer.
- Restrict its source.
- Verify provider support.
- Obtain operator authorization.
- Add firewall rules narrowly.
- Document rollback.

Do not claim that 8080 connectivity proves the data-plane architecture.

## 50. Security

Maintain all P0 security requirements:

- Signed Controller policies.
- Authenticated communications.
- NetworkID and NodeID binding.
- Secure route authorization.
- Expiry and replay protection.
- Root-owned executor.
- Durable audit.
- Secret redaction.
- Safe rollback.

Routing control must not be exposed to Guest Workers or ordinary peers.

No arbitrary BGP route may be accepted from an unauthenticated node.

Use strict prefix filters, allowed next-hop policies, route limits and origin validation where supported.

Protect against route hijacking, route leaks, stale routes and malicious member advertisements.

Never commit credentials.

---

# PART XIII — REPOSITORY AND DEVELOPMENT DISCIPLINE

## 51. Branch strategy

Start from the latest verified `main`.

Use a dedicated V15 work branch:

`v15/zero-relay-data-plane`

Do not directly destabilize the existing live release.

All experimental work must be isolated and reviewable.

Merge only code that passes its required tests.

After successful reconciliation and merge:

- Delete obsolete branches.
- Leave only `main`.
- Preserve tags and release history.
- Do not rewrite published history.

Do not merge an unproven relay implementation under a new name.

## 52. Documentation

Create or update:

- `docs/architecture/distributed-data-plane-research.md`
- A new V15 architecture design document.
- A new V15 execution report.
- `report/REQUIREMENT_TRACEABILITY.md`
- `docs/context/CURRENT_STATE.md`
- `docs/context/START_HERE.md`
- `README.md` where necessary.
- Operations runbook.
- Network deployment runbook.

Keep the protected Constitution, Operator Decision Baseline and CONTRACT unchanged.

Every report must distinguish:

- TARGET.
- INVESTIGATION.
- IMPLEMENTED.
- PASS_LAB.
- PASS_REAL.
- INTERMEDIATE.
- BLOCKED.
- NOT_RUN.
- FAIL.

Do not delete useful historical evidence.

Clearly mark V8 as INTERMEDIATE and V15 as the final target.

No contradictory document may remain as an active implementation instruction.

## 53. GitHub quality

Every pushed commit must have GREEN CI.

Run:

- Go unit tests.
- Integration tests.
- Race tests.
- Build.
- Vet.
- Formatting.
- Static analysis.
- Installer tests.
- Security tests.
- Routing LAB tests.
- Official-client LAB tests.
- Failure/recovery tests.
- Release verification.

Do not disable checks.

Do not weaken tests.

Do not use `continue-on-error` to hide failures.

Do not claim success based on a previous commit's CI.

The final release must be signed and tied to the exact tested commit.

---

# PART XIV — EXECUTION PHASES AND GATES

## 54. Phase 0 — Read-only baseline

First:

1. Fetch latest repository.
2. Verify latest main SHA.
3. Read all authoritative documents.
4. Verify latest V14 evidence.
5. Inspect current source code.
6. Inspect current installer.
7. Inspect ENV configuration.
8. Inspect release assets.
9. Inspect CI.
10. Read-only verify VPS0/VPS1 where authorized.
11. Inventory LAB resources.
12. Inventory provider network capabilities.

Do not modify live configuration.

Produce an initial baseline report.

## 55. Phase 1 — Complete protocol and network investigation

Investigate every candidate in Parts V and VIII.

Do not stop after discovering that current VPS hosts use NAT.

Determine:

- What the client actually does.
- What the endpoint actually sees.
- What the network provider can route.
- Which routing mechanisms preserve independent connections.
- Which mechanisms provide direct responses.
- How loss-channel coherence can be maintained.
- Which mechanisms can dynamically incorporate Swarm members.

Deliver a candidate comparison matrix.

Every candidate must receive one classification:

- VIABLE.
- VIABLE WITH PROVIDER SUPPORT.
- VIABLE WITH OPERATOR APPROVAL.
- INTERMEDIATE ONLY.
- TECHNICALLY INVALID.
- BLOCKED BY VERIFIED CONSTRAINT.

Include evidence and reasons.

## 56. Phase 2 — Final design

Select the best architecture that satisfies every mandatory requirement.

Prefer:

1. Direct anycast/ECMP.
2. Provider-native direct multipath routing.
3. Other independently proven direct-serving network designs.

Do not select an easier architecture if it introduces a relay.

Produce:

- Full topology.
- Packet-path diagrams.
- Download path.
- Upload path.
- Loss path.
- Routing control plane.
- Worker membership flow.
- Capacity policy.
- Failure handling.
- Security model.
- Provider requirements.
- Cost comparison.
- Rollback plan.

No live network changes yet.

## 57. Phase 3 — LAB implementation

Implement the selected candidate in LAB.

Test with actual Go daemons and unmodified official CLI.

Run at least a two-worker and three-worker physical LAB where resources permit.

Prove the packet path.

If a candidate fails, diagnose it and investigate the next viable candidate.

Do not quietly change the acceptance objective.

## 58. Phase 4 — Native project integration

Once a LAB candidate proves the architecture:

- Implement routing control in the existing project.
- Implement automatic eligibility.
- Implement health-based route management.
- Implement capacity-aware routing.
- Implement loss-channel coherence.
- Implement safe route withdrawal.
- Implement recovery.
- Implement audit.
- Implement installation.
- Implement rollback.

Do not add unnecessary services.

Keep the Controller outside the payload path.

## 59. Phase 5 — Review and live pilot authorization

Before any live mutation, provide the operator:

- Exact proposed topology.
- Exact VPS changes.
- Exact provider changes.
- Exact ports.
- Exact routing advertisements.
- Exact DNS changes, if any.
- Exact Ookla registration implications.
- Expected downtime.
- Risk analysis.
- Backup and rollback.
- Cost.
- Security impact.
- Exact test procedure.

Do not modify VPS0, VPS1, Ookla properties, DNS, BGP, provider networking, production release or paid infrastructure without explicit operator authorization.

Once authorization is provided, continue the approved pilot rather than restarting the entire investigation.

## 60. Phase 6 — Physical VPS0/VPS1 pilot

Deploy the verified architecture on VPS0 and VPS1.

Preserve:

- VPS0 Controller identity.
- VPS1 Ookla ID 75239.
- Node identities.
- ToS consent.
- Cloudflare trust.
- Existing official service.

Run the complete physical acceptance tests.

The final pilot must not use V8 ingress-relay as its data-plane mechanism.

## 61. Phase 7 — Expansion readiness

Only after VPS0/VPS1 pass:

- Prepare VPS2.
- Prepare VPS3.
- Prepare VPS4.
- Verify their provider network compatibility.
- Confirm automatic enrollment.
- Confirm direct-serving capability.
- Confirm route eligibility.
- Confirm capacity measurement.

Do not deploy all additional nodes blindly.

Every new node must be capable of direct payload serving under the final network architecture.

## 62. Phase 8 — Production Beta readiness

Production Beta readiness requires:

- Final no-relay physical architecture PASS_REAL.
- Official client PASS_REAL.
- VPS0/VPS1 direct-serving PASS_REAL.
- Both directions PASS_REAL.
- Loss coherence PASS_REAL.
- No relay PASS_REAL.
- Dynamic membership PASS.
- Installer PASS.
- Security PASS.
- Update/rollback PASS.
- CI GREEN on exact SHA.
- Signed release.
- Accurate documentation.
- No unresolved critical/high blocker.

VPS2–VPS4 deployment is a subsequent operator-controlled expansion stage.

Do not redefine `BETA_READY`, `BETA_DEPLOYED` or `PRODUCTION_FINAL` from CONTRACT §0.4.

---

# PART XV — FINAL REPORT AND DECISION

## 63. Required final report

Create:

`report/2026-12-XX-v15-zero-relay-data-plane.md`

The report must contain:

### A. Repository baseline

- Starting SHA.
- Final SHA.
- Branches.
- Commits.
- CI runs.
- Release status.

### B. Protocol research

- Official client behavior.
- Endpoint pinning.
- Connection behavior.
- Loss channel.
- Session state.
- Verified protocol constraints.

### C. Network provider investigation

- VPS0 capabilities.
- VPS1 capabilities.
- NAT facts.
- IPv4/IPv6.
- Routing options.
- Provider restrictions.
- Additional service requirements.

### D. Candidate matrix

For every candidate:

- Architecture.
- DL packet path.
- UL packet path.
- Relay assessment.
- Loss-channel handling.
- Client compatibility.
- Provider requirements.
- Cost.
- Final classification.

### E. Selected architecture

- Exact network topology.
- Exact route selection.
- Worker participation.
- Dynamic capacity.
- Controller behavior.
- Direct packet paths.
- Failure and recovery.

### F. LAB evidence

- Physical node inventory.
- Topology.
- Test results.
- Packet captures.
- Per-node NIC counters.
- Payload attribution.
- Loss measurements.
- Performance scaling.

### G. Physical deployment evidence

- VPS0.
- VPS1.
- Official server ID.
- Official client.
- Download.
- Upload.
- Per-node contribution.
- No-relay packet path.

### H. Remaining blockers

State every unresolved technical, provider, security, licensing, operational or financial dependency.

### I. Operator decisions

List only decisions genuinely requiring operator approval, such as:

- Paid routing service.
- Provider migration.
- Public IP/prefix.
- BGP arrangement.
- Ookla hosting approval.
- Production network modification.

Do not ask the operator to reconfirm decisions already frozen in the Constitution or CONTRACT.

## 64. Mandatory final verdict

Use one of the following:

**PASS_REAL**

The complete no-relay architecture has been demonstrated on physical infrastructure using the genuine official client.

**PASS_LAB**

The architecture has passed laboratory testing but has not yet passed physical VPS acceptance.

**IMPLEMENTED**

Code exists, but mandatory operational proof remains incomplete.

**BLOCKED**

A verified external dependency prevents completion.

**FAIL**

The implementation violates a mandatory architectural requirement.

**NOT_RUN**

The test has not been executed.

Never convert PASS_LAB into PASS_REAL.

Never convert IMPLEMENTED into PASS.

Never call a relay-based implementation final.

---

# PART XVI — ABSOLUTE FINAL DIRECTIVE

You are not being asked to improve V8.

You are not being asked to polish the existing ingress distributor.

You are not being asked to make the Swarm dashboard more impressive.

You are not being asked to increase the number of connected nodes while one node still carries everyone else's traffic.

You are being asked to eliminate the relay architecture entirely.

The final operational picture must be:

**Official Ookla Client**
- Selects VPS1, Server ID 75239.
- Uses its normal, unmodified protocol.
- Opens its normal independent measurement connections.
- Remains unaware of the Swarm.

**VPS1**
- Remains the official logical endpoint.
- Directly serves its assigned payload.
- Is a native Swarm worker.

**VPS0**
- Remains the Master Controller.
- Is also a native worker.
- Directly serves its assigned payload.
- Does not relay VPS1 traffic.

**Other nodes**
- Join automatically.
- Advertise their capacity.
- Become eligible dynamically.
- Directly serve their own assigned payload.
- Withdraw automatically when unhealthy.

**Swarm**
- Coordinates membership.
- Coordinates capacity.
- Coordinates routing.
- Coordinates discovery.
- Coordinates health and recovery.
- Never carries measurement payload.

**Network**
- Distributes independent connections to final workers.
- Preserves TCP connection affinity.
- Preserves official measurement semantics.
- Maintains coherent loss measurements.
- Provides independent serving paths for both DL and UL.

## THE NON-NEGOTIABLE ACCEPTANCE RULE

If VPS0 receives payload belonging to VPS1 and forwards it, FAIL.

If VPS1 receives payload belonging to VPS0 and forwards it, FAIL.

If another Swarm node becomes the mandatory gateway, FAIL.

If all download responses pass through one node, FAIL.

If all upload requests pass through one node, FAIL.

If the implementation uses a proxy, TCP splice, tunnel or equivalent forwarding mechanism to achieve the apparent distribution, FAIL.

If only LAB passes but physical VPS deployment does not, NOT READY.

If the client must be modified, FAIL.

If loss measurement becomes invalid, FAIL.

If the official Ookla server identity is compromised, FAIL.

If the system only distributes connections through an ingress relay, it remains INTERMEDIATE.

**Do not weaken any of these requirements.**

Do not stop at the first NAT limitation.

Do not stop after the first failed routing candidate.

Do not declare technical impossibility without evaluating all legitimate provider, routing, addressing, kernel and network-fabric options.

Investigate, prototype, measure, compare, implement and prove.

If the existing providers cannot support the architecture, identify the precise alternative infrastructure that can, with cost and technical evidence.

If a solution requires operator approval, prepare the exact approval package and continue all work that can safely proceed in LAB.

Do not falsify success to satisfy the assignment.

**THE FINAL PRODUCT MUST BE A NATIVE, TRANSPARENT, AUTOMATIC, MULTI-NODE SPEEDTEST SERVING SYSTEM WITH DIRECT PAYLOAD DELIVERY AND ZERO SWARM RELAY.**

# END OF MASTER PROMPT V15