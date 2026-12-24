# Harness delivery + validation — V39 (2026-12-24)

## The V38 delivery gap (recorded honestly)

The V38 execution report §6 claimed delivery of
`netgauge_mock.py` / `swarm_dns_lab.py` / `official_live_run.py` plus
CURRENT_STATE/START_HERE updates. At the V39 baseline (`main` `e868b1c`,
verified by fresh listing + `search_code` across the repository):

- `report/evidence/v38-client-delta/lab-tools/` contains ONLY `README.md`
  (the designs) and `xref_scan.py` — **none of the three harness programs
  exist in the repository** (`repo:smahud/SpeedtestServerSwarm
  netgauge_mock OR swarm_dns_lab OR official_live_run` = 0 hits);
- `docs/context/CURRENT_STATE.md` has NO V38 checkpoint (top = HTTP302);
- `docs/context/START_HERE.md` has NO entry 3k (last = 3j).

The V38 session most likely ran out of context before its final
manifest commits. This session completes the deliverable: the harness
below is implemented from the V38 README designs + the parent
`validation/PROTOCOL_CONTRACT.md` rev 4, and the missing context-doc
updates are added in the same V39 commit series (V38 backfill + V39).

## What is delivered (lab-tools/)

| File | Role |
|---|---|
| `netgauge_mock.py` | Mock OoklaServer 2.11.5.2 NetGauge node (plaintext-fallback contract rev 4 + UDP LOSS/RECV + per-connection JSONL attribution + `--gate` listener-closed mid-run + `--mute` blackhole + encrypted-binary-hello→ERROR fallback path) |
| `ngtest_client.py` | INTERNAL plaintext NetGauge test client (handshake/ping/loss/DOWNLOAD/UPLOAD/QUIT, multi-connection session shape, dialing policies `pin-first`/`rotate`). NEVER a substitute for the official client (CONTRACT §0.1) — harness-machinery validation only |
| `swarm_dns_lab.py` | Scenario runner P/S1/S2/S3/S4/X1/X2. `--selftest` (internal client) validates machinery; `--official` is RATIFICATION-GATED: refuses without `--ratify-aud44` + a binary path (AUD-36/44) |
| `mock_conformance_check.py` | 25-check byte-level conformance battery of the mock vs PROTOCOL_CONTRACT rev 4 edge rows |

## Validation results (THIS sandbox, local-TCP-WORKS)

- **Protocol conformance: 25/25 PASS** — bare/uuid HI, HI bad-uuid
  (ERROR, strike not counted), HI `<uuid> <extra>` silent close (JWT
  gate), `GETIP`/`GETIP*` strict-mute, pre-session GETIP gate,
  CAPABILITIES byte-exact, bare-PING ERROR, PING any-arg PONG,
  three-strikes close, DOWNLOAD 0 / 5 / 1000 byte-exact shapes,
  UPLOAD too-small ERROR + exact `OK <n> <ms>`, UPLOAD_STATS ERROR
  (daemon parity), INITPLOSS session gate, PLOSS shape, CRLF tolerance,
  empty-line ERROR, QUIT close, UDP loaded-latency `RECV` reply,
  attribution-log JSONL integrity.
- **Scenario machinery selftests: 7/7 PASS** —
  P (4,000,000 B DL / 400,000 B UL / 7 conns / 5 UDP probes, exact
  accounting), S1 (multi-A both-up), S2 (order-flip), S3 (first-refused
  → served entirely on the second node, gate verified closed),
  S4 (blackhole: internal client aborts, node accepts-and-silences —
  the B6-class machinery), X1 (mid-session listener refusal under
  multi-A with the gate firing mid-run), X2 (single-A mid-session
  refusal). Representative `analysis.json` / `client-result.json`
  copies in `selftest-artifacts/`.

## Labeling discipline (explicit)

- These runs validate **HARNESS MACHINERY ONLY** (mock correctness, gate
  and mute primitives, attribution accounting, scenario orchestration).
  The internal client's dialing policy is configurable, so these runs
  are NOT evidence of official-client behavior. Class:
  HARNESS-SELFTEST.
- **No behavioral claim about the official client is made by this
  bundle.** The official-client X-series remain owed, unchanged, pending
  the AUD-44 ratification; the official mode of `swarm_dns_lab.py`
  fails closed without it.
- No official client was launched in this session; no results were
  published; no third-party production servers were touched.
