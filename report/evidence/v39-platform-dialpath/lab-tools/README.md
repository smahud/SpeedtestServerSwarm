# lab-tools (V39 delivery) — validated X-series harness

This directory completes the V38 X-series design
(`../../v38-client-delta/lab-tools/README.md`): the harness programs the
V38 session designed but could not deliver (its sandbox intercepted all
local TCP and the session ended before the final manifest commits —
recorded in `../harness-selftest-2026-12-24.md`) are implemented here and
machinery-validated in a working environment (25/25 conformance checks,
7/7 scenario selftests; no official client involved).

## Files

| File | Purpose |
|---|---|
| `netgauge_mock.py` | Minimal OoklaServer 2.11.5.2 NetGauge mock (plaintext-fallback contract per the parent `validation/PROTOCOL_CONTRACT.md` rev 4 + UDP LOSS/RECV), per-connection JSONL attribution, per-node SERVERID, `--gate FILE` listener-closed mid-run primitive, `--mute` blackhole mode, encrypted-binary-hello → single ERROR → plaintext re-negotiation path |
| `ngtest_client.py` | INTERNAL plaintext NetGauge test client (handshake, PING, INITPLOSS/PLOSS + UDP probes, byte-exact DOWNLOAD/UPLOAD verification, QUIT; multi-connection session shape; dialing policies `pin-first`/`rotate`). **Harness-machinery validation ONLY — never a substitute for the official client (CONTRACT §0.1)** |
| `swarm_dns_lab.py` | Scenario runner P / S1 / S2 / S3 / S4 / X1 / X2 (V38 designs). `--selftest` uses the internal client; `--official` is RATIFICATION-GATED (refuses without `--ratify-aud44` + binary path — AUD-36/44 discipline) |
| `mock_conformance_check.py` | 25-check byte-level conformance battery of the mock against PROTOCOL_CONTRACT rev 4 edge rows |

## Usage

```bash
# machinery selftest (no official client; validates mock + gate + mute +
# attribution + scenario orchestration):
python3 swarm_dns_lab.py --scenario P  --selftest --outdir lab/p
python3 swarm_dns_lab.py --scenario S3 --selftest --outdir lab/s3
python3 swarm_dns_lab.py --scenario X1 --selftest --outdir lab/x1 --gate-after 0.05

# protocol conformance battery:
python3 mock_conformance_check.py

# OFFICIAL runs (the actual X-series behavioral evidence) — blocked until
# the operator ratifies the AUD-44 procedure class; the runner fails closed:
python3 swarm_dns_lab.py --scenario X1 --official \
    --bin /path/to/official-speedtest-1.3.0.102 --ratify-aud44
```

## Validation state (2026-12-24, this repo session)

- Conformance: **25/25 PASS** (see `../harness-selftest-2026-12-24.md`).
- Scenario machinery: **7/7 PASS** (P, S1, S2, S3, S4, X1, X2).
- Class: HARNESS-SELFTEST. **No behavioral claim about the official
  client is made by these runs** — the internal client's dialing policy
  is configurable, unlike the verified client behavior (B1–B14).
- The official-client X-series (X1/X2/X3) remain owed and decisive; run
  them only post-ratification, every attempt recorded, non-publishing.

## Known limits

- The mock's encrypted-binary-hello path (single ERROR, no strike) is
  implemented per the EXP-0 fallback precedent; its first REAL-client
  exercise happens in the post-ratification pilot run (P scenario with
  the official binary) — validate there before drawing X-series
  conclusions.
- The official-mode runner documents the user+mount-namespace hosts
  instrument; it requires an environment that permits those namespaces
  and the operator's explicit procedure ratification.
