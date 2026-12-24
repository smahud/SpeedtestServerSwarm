# Environment capability — V39 execution sandbox (2026-12-24)

The V38 session recorded (V38-09) that ITS sandbox transparently
intercepted ALL local TCP (a proxy completed the handshake, then RST),
making the mock-node X-series experiments physically impossible there.

THIS session's sandbox was tested with a minimal self-contained
python instrument (four loopback tests, zero official client involvement):

| Test | What | Result |
|---|---|---|
| T1 | bind+listen+connect+echo on `127.0.0.1:18080` | **OK** (echo verified) |
| T2 | same on `127.0.0.2:18081` (the harness mock-node alias) | **OK** |
| T3 | connect to a port with NO listener | **ECONNREFUSED, as expected** (no proxy-completes-then-RST interception) |
| T4 | UDP loopback send/recv `127.0.0.1:18082` | **OK** |

**VERDICT: LOCAL-TCP-WORKS.** The physical blocker for the X-series lab
does not exist in this environment class. The remaining gate for the
official-client runs is procedural only: the AUD-36/44 discipline
(operator ratification of the procedure class, requested by V38 §3),
which this session continues to honor — no official client was launched.

Consequence for the operator: once the procedure class is ratified, the
delivered + machinery-validated harness (`lab-tools/`) can execute the
X-series immediately in this environment class; the netns /etc/hosts
instrument still needs an environment that permits user+mount namespaces
(the official-mode runner documents the requirement).
