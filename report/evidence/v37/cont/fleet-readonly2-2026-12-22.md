# Fleet read-only re-verification 2 — 22 December 2026 12:46 UTC (V37 continuation-2)

Method: UAEG MCP (v1.1.6) over HTTPS, bearer-authenticated with the
operator-registered host keys supplied for this session; READ-ONLY commands
only (systemctl list/is-active/show, sha256sum, ss, journalctl grep -c,
grep -c on config files, uptime, openssl x509 -enddate, find). **Zero host
mutation.** Sanitized transcripts (no secrets, session IDs not printed):
`fleet2-VPS0.txt` / `fleet2-VPS1.txt` / `fleet2-VPS2.txt` (same directory).

| Host | Unit(s) | Active | Binary digest (16) | TCP listen | relay/distrib journal lines | STS_DISTRIBUTOR_BACKENDS | Uptime / load |
|---|---|---|---|---|---|---|---|
| VPS-0 (yapsidarussalam, controller+node) | speedtestserver + executor | yes | 2e0ddb4667bb1b91 | 8080 | 0 (controller & node lanes) | 0 | 5d 10h, load 0.05 |
| VPS-1 (lumajangnetworks, node; official ID 75239) | speedtestserver-node + executor-node | yes | 2e0ddb4667bb1b91 | 8080 + 5060 | 0 | 0 | 16h 20m (start 2026-12-22 03:25:43 WIB), load 0.00 |
| VPS-2 (kudus.an-group, node) | speedtestserver-node + executor-node | yes | 2e0ddb4667bb1b91 | 8080-only | 0 | 0 | 13d 4h, load 4.81/5.32/5.65 |

All three active binaries hash to
`2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33`
== the v1.6.0-beta.2 release asset digest. Relay cleanliness persists
fleet-wide (0 journal lines on every host since the V36 removal; VPS-1
survives its 2026-12-22 reboot). Port set matches the V36/V37 record
(VPS-2 = 8080-only). VPS-2 keeps the recorded not-running legacy duplicate
(`/opt/speedtestserver/bin/speedtestserver`, digest `e4b62432…` — not the
active unit) and the companion-workload load average ~4.8–5.7 (operator
decision item V36 §8 unchanged). Controller TLS pair verified read-only at
`/etc/speedtestserver/tls/controller-fullchain.pem` (path from
`OoklaServer.properties` `openSSL.server.certificateFile`):
`CN=controller.lumajangnetworks.my.id`, **notAfter 2027-03-11 20:36 GMT**
(reproduces the prior record). Snapshot in time, not a continuity
guarantee; zero mutation this session.
