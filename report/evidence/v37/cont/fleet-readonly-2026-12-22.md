# Fleet read-only re-verification — 22 December 2026 (~03:00Z, continuation session)

Method: UAEG MCP (v1.1.6) over HTTPS, bearer-authenticated with the
operator-registered host keys; READ-ONLY commands only (status/digest/
ports/journal grep/uptime). Zero host mutation. Raw sanitized transcripts:
fleet-VPS0.txt / fleet-VPS1.txt / fleet-VPS2.txt (same directory).

| Host | Unit(s) | Active | Binary digest (16) | TCP listen | relay/distrib journal lines | STS_DISTRIBUTOR_BACKENDS | Uptime |
|---|---|---|---|---|---|---|---|
| VPS-0 (yapsidarussalam, controller+node) | speedtestserver + executor | yes | 2e0ddb4667bb1b91 | 8080 | 0 | 0 | 5d 1h, load 0.03 |
| VPS-1 (lumajangnetworks, node; official ID 75239) | speedtestserver-node + executor-node | yes | 2e0ddb4667bb1b91 | 8080 + 5060 | 0 | 0 | 6h33, load 0.00 |
| VPS-2 (kudus.an-group, node) | speedtestserver-node + executor-node | yes | 2e0ddb4667bb1b91 | 8080 | 0 | 0 | 12d 19h, load ~6.4 |

All three active binaries hash to 2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33 == the v1.6.0-beta.2 release asset digest. Relay cleanliness persists (0 journal lines on every host since the V36 removal; VPS-1 survives its 2026-12-22 reboot). Port set matches the V36/V37 record (VPS-2 = 8080-only). VPS-2 load average ~6.4 recorded as a fact — the companion-workload decision items (V36 report §8) remain the operator's. Snapshot in time, not a continuity guarantee.
