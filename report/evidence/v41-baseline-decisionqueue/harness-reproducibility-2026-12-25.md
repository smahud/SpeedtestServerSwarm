# Harness reproducibility — V41 (2026-12-25, ~01:19–01:25 WIB / 2026-12-24 18:19–18:25 UTC)

## Environment (third fresh environment; classes V39/V40 were the first two)

- Linux sandbox; Python 3.12.16; tools fetched from
  `raw.githubusercontent.com/smahud/SpeedtestServerSwarm/main` at HEAD
  `2db7ed4` (the repo-committed V39/V40 lab tools, byte-for-byte as published):
  `netgauge_mock.py`, `ngtest_client.py`, `swarm_dns_lab.py`,
  `mock_conformance_check.py` (V39 bundle) and `v40_envtest.py` (V40 bundle).
- No official client binary present; no official client launched
  (AUD-36/44); the internal test client is NOT a substitute for the official
  client (CONTRACT §0.1). Class of everything below: **HARNESS-SELFTEST**.

## 1. Protocol conformance battery (mock vs PROTOCOL_CONTRACT rev 4)

`python3 mock_conformance_check.py` → **25/25 checks passed** (exit 0):

```
PASS C1 bare HI -> HELLO
PASS C2 HI <uuid> -> HELLO
PASS C3 HI bad uuid -> ERROR
PASS C3b connection still alive after HI bad uuid
PASS C4 HI <uuid> <extra> -> silent close
PASS C5 GETIP<anything> -> mute (no reply)
PASS C6 pre-session GETIP+trailing -> silence
PASS C7 CAPABILITIES byte-exact
PASS C8 bare PING -> ERROR
PASS C8b PING non-numeric arg accepted
PASS C9 three strikes close (3x ERROR then close)
PASS C10 DOWNLOAD 0 -> single 0x0a
PASS C11 DOWNLOAD 5 truncated prefix
PASS C12 DOWNLOAD 1000 exact bytes + prefix
PASS C13 UPLOAD 3 < cmdline -> ERROR
PASS C14 UPLOAD 100 -> OK 100 <ms>
PASS C15 UPLOAD_STATS -> ERROR
PASS C16 INITPLOSS bare-HI session -> ERROR
PASS C17 INITPLOSS session -> OK
PASS C17b PLOSS shape
PASS C18 CRLF PING -> PONG
PASS C19 empty line -> ERROR
PASS C20 QUIT closes connection
PASS C21 UDP loaded-latency RECV reply  RECV 8 101 2 8 0
PASS C22 attribution log JSONL integrity  39 events
25/25 checks passed
```

Identical to the V39 result set (25/25).

## 2. Scenario machinery selftests (internal client)

`python3 swarm_dns_lab.py --scenario <S> --outdir out/<S> --selftest` for
S in {P, S1, S2, S3, S4, X1, X2} → **7/7 SELFTEST: PASS**:

```
P  : SELFTEST: PASS (total_dl 4,000,000 / total_ul 400,000 / 7 conns)
S1 : SELFTEST: PASS (multi-A both-up)
S2 : SELFTEST: PASS (order flip)
S3 : SELFTEST: PASS (first refused -> served on the second node)
S4 : SELFTEST: PASS (blackhole: totals 0/0 — the B6-class abort machinery)
X1 : SELFTEST: PASS (mid-session listener refusal under multi-A, gate fired)
X2 : SELFTEST: PASS (single-A mid-session refusal)
```

Representative `analysis.json` / `client-result.json` / attribution JSONL
artifacts were produced under `out/<S>/` in the execution environment
(not committed; the machinery that writes them is what is being validated).

## 3. Environment capability (V40 T1–T4)

`python3 v40_envtest.py` → **ALL_PASS**:

```
T1_tcp_listener: PASS
T2_econnrefused: PASS
T3_udp_listener: PASS
T4_two_listeners: PASS
ENVIRONMENT_CAPABILITY: ALL_PASS
```

## 4. Official-mode fail-closed gate

`python3 swarm_dns_lab.py --scenario X1 --outdir out/gatecheck --official`
(without `--ratify-aud44`) → **REFUSED**:

```
REFUSING: --ratify-aud44 not given (AUD-36/44 discipline).
```

The ratification gate functions as designed — the X-series official-client
runs remain impossible without the operator's P1 decision, which is exactly
the intended discipline.

## Verdict

The V39 harness and the V40 environment test reproduce EXACTLY in a third
independent environment. The "P2 READY, gated only on P1" readiness fact
now stands on three environments. No behavioral claim about the official
client is made by this bundle.
