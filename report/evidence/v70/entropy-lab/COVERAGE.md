# V70 entropy-lab coverage (harness terkoreksi P0.7)

Runs: 18 | nodes provisioned: 256 | baseline PASS: 256/256

| run | scale | baseline | fault | target | others | recovered | members |
|---|---|---|---|---|---|---|---|
| daemon-s20-ctrl | 20 | 20/20 | - | - | - | - | 21 |
| daemon-s3 | 3 | 3/3 | - | - | - | - | - |
| daemon-s5-floss_burst-P003 | 5 | 5/5 | loss_burst | alive, damaged | 4/4 | 5/5 | - |
| daemon-s5-frate_collapse-P003 | 5 | 5/5 | rate_collapse | alive, damaged | 4/4 | 5/5 | - |
| daemon-s6-isp1 | 6 | 6/6 | - | - | - | - | - |
| daemon-s6-isp1 | 6 | 6/6 | - | - | - | - | - |
| infra-s1 | 1 | 1/1 | - | - | - | - | - |
| infra-s10 | 10 | 10/10 | - | - | - | - | - |
| infra-s100 | 100 | 100/100 | - | - | - | - | - |
| infra-s2 | 2 | 2/2 | - | - | - | - | - |
| infra-s20 | 20 | 20/20 | - | - | - | - | - |
| infra-s3 | 3 | 3/3 | - | - | - | - | - |
| infra-s5 | 5 | 5/5 | - | - | - | - | - |
| infra-s5-fdaemon_kill-P003 | 5 | 5/5 | daemon_kill | **dead** | 4/4 | 5/5 | - |
| infra-s5-flink_down-P003 | 5 | 5/5 | link_down | **dead** | 4/4 | 5/5 | - |
| infra-s5-foneway_drop-P003 | 5 | 5/5 | oneway_drop | **dead** | 4/4 | 5/5 | - |
| infra-s5-fudp_silent-P003 | 5 | 5/5 | udp_silent | **dead** | 4/4 | 5/5 | - |
| infra-s50 | 50 | 50/50 | - | - | - | - | - |

Fault semantics: link_down/oneway_drop/daemon_kill/udp_silent -> target DEAD in its
distinct signature (timeout / refused / TCP-alive-UDP-dead); rate_collapse &
loss_burst -> target ALIVE with collapsed throughput (measured 7.92 / 4.56 Mbps
vs profile cap ~100 Mbps). Daemon-mode UDP verdict = in-namespace bound-state
check (the daemon's UDP 8080 speaks the native loss-channel protocol, not an
echo); the check is persisted into verify-*.json since the P0.7 fix.

Provenance per run (source_sha + daemon_sha256) in each run.json:
source ['20c101ff4c', '6308a1d9c0'] | daemon ['797273f098'].
