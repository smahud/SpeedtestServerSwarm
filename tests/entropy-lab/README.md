# tests/entropy-lab — V69 Workstream D: 100-node high-entropy laboratory

A reproducible, seeded, runnable laboratory for the Part 3 high-entropy
architecture contract: **every Swarm member is assumed to have a unique
network configuration**; the only common contract is internet access +
public reachability + TCP/UDP 8080.

Everything runs inside one throwaway `unshare -rmn` (user+mount+net
namespace): the orchestrator process IS the emulated public internet
backbone (an L2 bridge), every node is its own nested netns attached by
veth, shaped per its seeded profile. Nothing touches the host network, and
every run ends with teardown (namespaces die with the parent anyway).

## Files

| file | role |
|---|---|
| `profiles.py` | seeded generator: 100 unique baseline profiles + 20 fault profiles → `profiles.json` (deterministic per `--seed`) |
| `lab.py` | orchestrator: `run` (atomic build→verify→[fault]→[bench]→teardown), `build`, `verify`, `fault`, `bench`, `collect`, `teardown`, `summarize` |
| `listener.py` | layer-1 node listener (dual-stack TCP banner + UDP echo on 8080; `--no-udp` = the udp_silent fault shape) |
| `probe.py` | external-client probe (runs inside the client namespace): TCP+UDP+v6 reachability |
| `run-scales.sh` | the Part 9.7 scale matrix driver (infra + daemon + faults + shared-ISP + controller) |

## Reproduction

```sh
export PATH=/path/to/go/bin:$PATH          # go 1.23.1 (go.mod)
cd tests/entropy-lab
bash run-scales.sh 1 2 3 5 10 20           # infra scales
INFRA_FULL=1 bash run-scales.sh 1 2 3 5 10 20 50 100
DAEMON_SCALES="3 5" bash run-scales.sh 1 2 3 5 10 20   # + layer-3 bench & control-plane
python3 lab.py summarize                   # → /tmp/elab/runs/coverage.json
```

Results land in `/tmp/elab/runs/` (`run-*.json`, `verify-*.json`,
`bench.json`, `iface-counters.json`, `coverage.json`); the committed
evidence snapshot for this session is
`report/evidence/v69/entropy-lab/`.

## What the layers prove (and do NOT prove) — Part 9.9

1. **infra mode** — layer 1: the common infrastructure contract itself
   (public TCP+UDP 8080 reachable from the external client namespace,
   under per-node RTT/jitter/loss/rate/MTU entropy, IPv6 where profiled).
   Scale-100 measured: **100/100 OK**.
2. **controller mode** — layer 2: the real control plane: nodes run the
   real repo daemon, installer consent (`--accept-terms`, network-id
   bound), challenge→enroll→membership (controller `members.json`: 6/6,
   agent state `enrolled`).
3. **daemon + bench mode** — layer 3: synthetic traffic (HTTP
   `/download`+`/upload` with UUID-shaped guids) against the real daemon,
   with client counters (curl) and network-level counters (per-node veth
   statistics). **Synthetic traffic is NOT official-client measurement
   evidence** (Part 9.9); it characterizes the network under load.
4. **fault runs** — negative controls: link_down, oneway_drop,
   daemon_kill, rate_collapse, loss_burst, udp_silent — each kills the
   target in its distinct signature (timeout / refused / silent-UDP / …)
   while all other nodes stay 4/4, and recovery returns to full pass.
5. **concurrent bench** (`--concurrency N`) — Part 10: N parallel client
   downloads across the emulated paths; aggregate vs per-client physics.

## Honest scope — what is NOT emulated here

- **NAT/CGNAT/pATed public endpoints**: this sandbox has no
  nftables/iptables binary, so NAT classes cannot be provisioned; every
  baseline node is the routed "public IPv4 directly on the interface"
  class. NAT-behind-node coverage needs a vantage with nftables (the
  runner is ready for it; profiles record the model).
- **Routing/asymmetric paths beyond per-port drops**: kernel forwarding
  is unavailable in this sandbox's user namespace (`ip_forward` sysctl
  is not writable), so the backbone is an L2 bridge. `oneway_drop`
  models one-way failure at the port; BGP/anycast/multipath remain
  forbidden by Part 2.4 anyway.
- **CPU/memory limits**: no cgroup control in this user namespace.
- **rate >= 5 Gbps** profiles: applied as effectively unbounded (the
  netem packet pacer would otherwise cap below the profile; recorded,
  not hidden).
- Daemon-mode UDP is validated as *bound* (port open in the node
  namespace); exercising the native UDP loss protocol belongs to
  layer-5 (authorized official-client) testing.

## Observed physics sanity (this session)

- RTT: profile RTT shows up directly in the probe (10 ms profile →
  ~34 ms TCP round; 50 ms → ~152 ms; 80 ms → ~255 ms).
- Loss: a 1–2% loss profile collapses a single TCP flow to ~2 Mbps —
  consistent with the Mathis throughput bound (1.22·MSS/(RTT·√p)),
  which is exactly the per-client bottleneck heterogeneity the product
  must reason about.
- Shared-ISP uplink shaping applies to the aggregate of its members
  (Part 9.5): C=5 concurrent clients behind ISP 1 measured 112.33 Mbps
  aggregate with per-client throughput spread (1.6 … 65.8 Mbps) matching
  each member's own loss/RTT physics.
