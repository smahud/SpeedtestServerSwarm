# V70 entropy-lab coverage

Runs: 28 | nodes provisioned: 455 | baseline PASS: 450/450

| run | scale | baseline | fault | target | others | recovered | members |
|---|---|---|---|---|---|---|---|
| daemon-s20-ctrl | 20 | 20/20 | - | - | - | - | 21 |
| daemon-s3 | 3 | 3/3 | - | - | - | - | - |
| daemon-s3 | 3 | 3/3 | - | - | - | - | - |
| daemon-s5-floss_burst-P003 | 5 | 5/5 | loss_burst | alive, damaged | 4/4 | 5/5 | - |
| daemon-s5-frate_collapse-P003 | 5 | 5/5 | rate_collapse | alive, damaged | 4/4 | 5/5 | - |
| daemon-s6-isp1 | 6 | 6/6 | - | - | - | - | - |
| daemon-s6-isp1 | 6 | 6/6 | - | - | - | - | - |
| infra-s1 | 1 | 1/1 | - | - | - | - | - |
| infra-s1 | 1 | 1/1 | - | - | - | - | - |
| infra-s10 | 10 | 10/10 | - | - | - | - | - |
| infra-s10 | 10 | 10/10 | - | - | - | - | - |
| infra-s100 | 100 | 100/100 | - | - | - | - | - |
| infra-s100 | 100 | 100/100 | - | - | - | - | - |
| infra-s2 | 2 | 2/2 | - | - | - | - | - |
| infra-s2 | 2 | 2/2 | - | - | - | - | - |
| infra-s20 | 20 | 20/20 | - | - | - | - | - |
| infra-s20 | 20 | 20/20 | - | - | - | - | - |
| infra-s3 | 3 | 3/3 | - | - | - | - | - |
| infra-s3 | 3 | 3/3 | - | - | - | - | - |
| infra-s5 | 5 | 5/5 | - | - | - | - | - |
| infra-s5 | 5 | 5/5 | - | - | - | - | - |
| infra-s5-fdaemon_kill-P003 | 5 | 5/5 | daemon_kill | **dead** | 4/4 | 5/5 | - |
| infra-s5-flink_down-P003 | 5 | 5/5 | link_down | **dead** | 4/4 | 5/5 | - |
| infra-s5-foneway_drop-P003 | 5 | 5/5 | oneway_drop | **dead** | 4/4 | 5/5 | - |
| infra-s5-fudp_silent-P003 | 5 | 5/5 | udp_silent | **dead** | 4/4 | 5/5 | - |
| infra-s50 | 50 | 50/50 | - | - | - | - | - |
| infra-s50 | 50 | 50/50 | - | - | - | - | - |
| wg-resilience-s5 | 5 | ?/? | - | - | - | - | - |

## WG resilience (P0.6 — wg-resilience.py, run dir wg-resilience-s5-*)

Controller outage (5-node shaped lab, daemon at f6d95b6):
- native plane kept SERVING 5/5 while the controller was DOWN (independence);
- agents detected the outage in 50 s (3-missed-heartbeat window) -> pending;
- controller restart with the SAME state dir (same identity + NetworkID):
  5/5 re-enrolled in 30 s, member IDs IDENTICAL, no duplicates;
- node restart with durable identity: refused while down, re-enrolled as
  the SAME member (6->6, zero new IDs), final serving 5/5.

## Concurrent bench (P0.7 aggregate-goodput formula)

daemon-s3 (new binary, 20270101T134002): C=5 aggregate 587.02 Mbps in a
common 33.5 s window (per-client spread 1.9-241.9 Mbps = each member's own
loss/RTT physics). Synthetic infrastructure evidence ONLY.

Provenance: source ['20c101ff4c', '6308a1d9c0', 'f6d95b6c85'] | daemons ['686c4eaaf7', '797273f098']
