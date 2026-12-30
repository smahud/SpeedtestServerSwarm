# V59 evidence — verified node intelligence (Part 5)

Session: SSC-V59 (2026-12-30). All read-only.

| File | What it is |
|---|---|
| 01-live-fleet-node-intel.json | LIVE reconciliation: the classification engine (internal/control/nodeclass.go) driven with the live fleet mirror (controller membership rev 484: NodeIDs, endpoints, roles, health, reachability) + the operator's V59 Part 2 declarations, running ONE tick against the REAL official platform config API (the ratified passive `serverhost=` GET). Product recognition: VPS0 = hnode/operator_confirmed, controller+node role, no registration evidence; VPS1 = fnode, Server ID 75239, "LUMAJANG NETWORKS", listed; VPS2 = fnode, Server ID 16143, "AN . NET", listed. Reproduce: `STS_NODE_INTEL_LIVE=1 go test ./internal/control/ -run TestNodeClassLiveFleetReconciliation -v` |
| 02-fleet-recovery-probes.txt | Phase 0 fleet verification: VPS-1 recovery (host/daemon/executor/membership/NodeID/TLS/platform listing), VPS-2 and VPS-0 reconciliation, UAEG vantage records |
