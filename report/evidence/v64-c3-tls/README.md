# V64 Workstream D — TLS cross-hostname serving evidence (V64-D1/D2)

**Question (master prompt V64 §8):** when a client opens a connection to
`speedtest.lumajangnetworks.my.id` (target identity, F-Node 75239) but the
connection terminates on a DIFFERENT worker daemon (VPS-2, serving the
`*.an-group.my.id` certificate), does the official Ookla client's TLS
hostname verification still succeed?

**Instrument:** the ratified nonpublishing namespace-hosts lane (V45
addendum P1 option (a); V55b x7_runner class): pinned official CLI
`1.3.0.102` (binary sha256 `84645c4e…` re-verified fresh from the official
channel this session; tarball `e0ab79b6…` == the V48 pin), `unshare -Urm`
user+mount namespace, private HOME, /etc/hosts bind-mount with ONLY the
target-identity override plus `results.speedtest.net` refused at loopback.
The fleet target is REAL (no mock): VPS-2's production daemon on
`157.20.207.213:8080` serving its own valid Let's Encrypt
`CN=*.an-group.my.id` certificate. Zero client modification, zero DNS
mutation, zero relay.

## Runs

| Run | Hosts override (`-o` target → actual IP) | EXIT | persisted | Server identity reported | Serving IP | Client DL/UL bytes |
|---|---|---|---|---|---|---|
| run-ctrl2-kudus | `kudus.an-group.my.id` → 157.20.207.213 (its own address; control) | 0 | **false** | 16143 / kudus.an-group.my.id | 157.20.207.213 | 56,046,111 / 96,000,000 |
| run-d2-cross-host | `speedtest.lumajangnetworks.my.id` → 157.20.207.213 (**cross-hostname**) | 0 | **false** | **75239 / speedtest.lumajangnetworks.my.id** | **157.20.207.213** | 57,452,235 / 113,616,914 |
| run-ctrl-kudus | (same as ctrl2 — see defect note) | 0 | true | 16143 / kudus | 157.20.207.213 | 232,653,243 / 71,193,778 |
| run-d1-cross-host | (same as d2 — see defect note) | 0 | true | 75239 / lumajangnetworks | 157.20.207.213 | 99,581,755 / 160,000,000 |

## Verdict — V64-D1 CONFIRMED (PASS_REAL, official client, real fleet)

The official CLI `1.3.0.102` **completed a full measurement session
(EXIT=0, DL + UL + ping + the UDP loss channel) against the target
identity 75239 while every byte was served by VPS-2's daemon presenting
the `*.an-group.my.id` certificate** — i.e. the official measurement lane
does NOT fail a TLS handshake whose certificate does not cover the
target hostname. The client's own JSON reports the TARGET identity
(`server.id=75239`, `server.host=speedtest.lumajangnetworks.my.id`,
`server.name=LUMAJANG NETWORKS`) with `server.ip=157.20.207.213` —
exactly the C-3′ delegated-serving premise.

Server-side attribution (VPS-2 `/var/lib/speedtestserver-node/metrics.jsonl`,
session UUID `28CC5639-B59C-42EE-AFEB-995D90605501` = the client's result id,
V47 parity):

```
initploss 1 | udp_loss 300 | ploss 24 | upload_stats_done 1
dl_interrupted 8  bytes=65,011,748   (client received 57,452,235 → 113% reconciliation)
ul_done 2         bytes=64,000,000
ul_interrupted 4  bytes=51,555,130    (total server-side UL 115.5 MB vs client 113.6 MB → 101.7%)
```

## Consequence for C-3′ (Workstream D)

1. **A worker does NOT need a certificate for the target's hostname** to
   serve official-CLI sessions: its own valid certificate suffices on the
   measurement lane. No private-key sharing, no cross-node identity
   transfer, no `OoklaServer.properties` change — the contract §3.4
   constraints all hold.
2. The daemon's single-certificate serving (no SNI-based selection) is
   NOT a C-3′ blocker for the CLI lane. (The web lane serves the same
   class of leniency historically — the platform's own fallback
   certificate is self-signed `CN=localhost`, V21 differential F6 — but
   the WEB client was not re-tested this session; recorded as such.)
3. `run-d2-cross-host` is the FIRST recorded official-client session
   where the target identity (75239) and the serving node (VPS-2) are
   different hosts — the C-3′ identity/serving split proven at the TLS
   layer on the real fleet.

## Instrument defect — disclosed honestly

The first two runs (`run-ctrl-kudus`, `run-d1-cross-host`) were launched
with a hosts override that LACKED the `results.speedtest.net` loopback
refusal, so the client published those two results (`persisted: true`):
result IDs `74b8d27d-045f-4ea2-9830-e37f01a2625c` (control, kudus) and
`9608eae5-cc70-4654-9f38-3ce1b24b8238` (cross-host). This violated the
ratified instrument's nonpublishing discipline (the session content
itself was identical in kind: a genuine measurement of the operator's
own nodes). Both runs were immediately re-executed with the correct
blocking (`run-ctrl2-kudus`, `run-d2-cross-host`), which reproduce the
same verdicts with `persisted=false`. The TLS-leniency conclusion is
independent of publishing (the handshake and payload completed before
any publish attempt). Lesson recorded: always copy the FULL ratified
hosts template, not just the override line.

## Files

- `run-*/hosts.override` — the exact namespace hosts file per run
- `run-*/stdout.json` — the client's own JSON output
- `run-*/stderr.txt` — client stderr
- `run-*/home/` — the private HOME (license acceptance isolation)
