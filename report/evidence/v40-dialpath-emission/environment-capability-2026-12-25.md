# V40 environment capability (T1–T4, V39 precedent) — 2026-12-25

- T1 TCP listener (127.0.0.1, accept + echo): PASS
- T2 closed port -> ECONNREFUSED: PASS
- T3 UDP listener (datagram round-trip): PASS
- T4 two simultaneous listeners (multi-node mock prerequisite): PASS
- Verdict: ENVIRONMENT_CAPABILITY = ALL_PASS (same class as the V39 sandbox;
  the V38 interception limitation does not apply here).
- Consequence: the reference-binary wire-catalog lab was executable in this
  session (executed; see emission-catalog.json). The X-series OFFICIAL-client
  runs remain gated by the AUD-44 procedure-class ratification (unchanged).
- Tool: scripts committed with the evidence bundle (v40_envtest.py).
