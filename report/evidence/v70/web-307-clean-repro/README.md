# V70 P0.3 — Web 307 clean-checkout reproduction (LAB-LOOPBACK class)

Reproduced from a FRESH clone of main at source SHA `6308a1d`
(contains the V70 harness fix for the orphaned stub — see the commit
message; the pre-fix SHA 20c101f produces false "client exit 1" for the
second and later combos because a leftover stub served their pages).

## Provenance
- Source: `git clone` → checkout `6308a1d` (clean tree; `git status` empty)
- Binaries: labnode + sessioneval built from that clean source
  (sha256 in binary-hashes.txt); harness deps (node_modules for the
  browser driver) supplied from the canonical lab cache — they are
  gitignored tooling, not source.
- Browsers: playwright 1.63.0 — chromium 153.0.8010.12, firefox 155.0
  (newer than the V67-era binaries; both pass identically).
- Isolation: the lab's canonical loopback namespaces (browser in mount-ns
  with pinned hosts; nodes = loopback aliases). Class LAB-LOOPBACK —
  mechanism-level, one machine, no WAN emulator (the canonical
  multi-machine evidence remains report/evidence/g3-web-handoff-2026-12-31).

## Results (canonical evaluator, unchanged)

| run | verdict | per-node DL/UL MB (seen by node metrics) | relay | attribution |
|---|---|---|---|---|
| chromium base | **FAILED (correct negative control)** | dispatcher alone | 0 | ~100% |
| chromium 01 | **PASS** | 2 nodes, full DL+UL | 0 | ~100% |
| chromium 012 | **PASS** | 3 nodes, full DL+UL | 0 | ~100% |
| firefox base | **FAILED (correct)** | dispatcher alone | 0 | ~101% |
| firefox 01 | **PASS** | 2 nodes, full DL+UL | 0 | ~100% |
| firefox 012 | **PASS** | 3 nodes, full DL+UL | 0 | ~101% |

Full per-run evidence (client.json with request/WS/console/screens,
per-node metrics jsonl, www.log result-save requests, run.json
summary) in `runs/`.

## V70 Phase-3 regeneration note (2027-01-01, F70-16 correction)

`summary.json` (and `evaluator.json`) in every `runs/*/` subdirectory were
REGENERATED from the untouched raw artifacts (www.log, *.jsonl, client.json,
netgauge.json, wan.json, run.json) with the corrected judge wrapper
(`tests/web-handoff/tools/report.py`): an empty `wan.json` (no WAN emulator
in this loopback class) is now recorded as `wan_available: false` with the
inter-node relay bytes **UNKNOWN** — never as a measured `0`, which
previously made the summary's "relay 0" read as an independently verified
zero-transit claim (F70-16). The canonical evaluator is untouched (locked);
its verdicts are unchanged. Raw evidence files were not modified.
