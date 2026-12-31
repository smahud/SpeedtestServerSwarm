# V67 DL Breakthrough — Server-Controlled Multi-Node Download, Proven on Main

**Workstream:** V67 §5 (P0: DL distribution breakthrough)
**Statuses used:** the run classes are LAB-LOOPBACK (this session, one machine) and the historical LAB (g3 branch, multi-machine, WAN-capped). No PASS_REAL is claimed anywhere in this file.

---

## 1. The result

**A mechanism exists, is on main, and is evaluator-judged: the 307 web handoff.** One official web-client session (archived page + engine 3.1.3, sha256-checked, stock Chromium) against ONE target F-Node identity (VPS-1, server 75239):

- the target's dispatcher answers every measurement GET with `307 + Location: <payload-node>/download?guid=<uuid>` (method and query preserved);
- the browser re-issues the request DIRECTLY to the payload node (cross-origin reflected only for the delegated UUID);
- each payload node serves its own bytes and accounts them per UUID (`dl_done` events, lane `http`);
- the project's own `sessioneval judge` (unmodified) attributes the session across nodes and PASSES on ≥2 nodes.

Loopback rows (one machine, this session — evidence `report/evidence/v67/web-handoff-loopback/`):

| Run | DL per node (MB) | Judge |
|---|---|---|
| chromium-01 | VPS-1 4016.5 + VPS-0 3957.1 | **PASS** |
| chromium-02-r2 | VPS-0 3877.2 + VPS-2 3863.3 (dispatcher 307-only) | **PASS** |
| chromium-012-r3 | VPS-1 31094.2 + VPS-0 2757.0 + VPS-2 2697.6 | **PASS** |
| chromium-base (control: no handoff) | VPS-1 7363.1 alone | **FAILED — correct** |

Zero payload transited any node (`between nodes 0.00 MB` in every run). The C-3′ reference path (C01/C12/C02/C012) is untouched (hooks inert; no CAP_NET_ADMIN here to re-run it — CI v53-dsr-lab stays authoritative).

## 2. Why this satisfies the mandate's DL question set (§5's eight questions)

1. **How does the target make the client learn worker endpoints?** The 307 Location header — a native HTTP mechanism the browser engine follows for the NEXT measurement request.
2. **How does the client open direct connections to workers?** It re-issues the request itself (same method/body/query) — the connection is the browser's own, TLS-terminated at the worker with the worker's certificate.
3. **How do worker connections join the SAME measurement session?** The engine tags every request with `?guid=<session-uuid>`; the dispatcher delegates that UUID to the workers before the first payload byte; the accounting keys on it.
4. **How do identity and validation stay consistent?** The user-visible server identity is the chosen F-Node (75239) throughout; the result is computed by the same engine over the same session UUID; the evaluator cross-checks the client's own counters against per-node accounting.
5. **How does the server control the connection count without touching the client?** The dispatcher 307s each measurement request — the connection count the engine opens is its own, but WHICH node serves each one is the server's choice (round-robin over the delegated set; weighted targets supported).
6. **How does load split without the target becoming a transit?** The dispatcher answers control requests and 307s only; every payload byte flows client↔worker directly (byte counters prove it).
7. **How does a worker leave when capacity runs short?** The dispatcher's target set is dynamic (the labnode's weighted set; the product form is the qualification matrix + signed channel) — a removed worker stops receiving 307s; the browser's in-flight requests to it fail and the engine retries per its own rules (the A3 result for CLI does not apply to the web engine: each request is independent).
8. **How is the worker's contribution verified to actually count?** The evaluator's attribution (this session: 100.4% DL) + the client's own reported throughput (4.2–4.6 Gbps loopback).

## 3. What the CLI cannot do (closed empirically this session)

The mandate's §5 target — "minimal dua node fisik memberikan payload langsung kepada satu official CLI dalam satu sesi" — remains UNSOLVED for the CLI family: multi-A is pin-first with connect-time failover only (V67_PROTOCOL_DISCOVERY §1). The CLI's five endpoints are one address. **No CLI-side mechanism is known; the honest path is the web family first** (proven above), then platform decisions K2–K5.

## 4. Honest limitations of this session's evidence class

1. LAB-LOOPBACK: one machine — the nodes are separate PROCESSES with separate TLS/HTTP stacks and byte accounting, but one kernel/CPU. Physical separation evidence remains the g3 branch's multi-machine runs (carried to `report/evidence/g3-web-handoff-2026-12-31/`).
2. No WAN emulator: at loopback speed the engine opens and aborts far more upload streams than under a 100 Mbps cap; node-side byte totals for ABORTED streams exceed what the client kept. The WAN-capped canonical runs show tight byte triads; this session's DL attribution (100.4%) is within the evaluator's tolerance.
3. The dispatcher's own payload lane: in combination 01, VPS-1's payload hostname is among the targets; in 02/012 the registered endpoint carries NO payload (307-only) — the strict zero-transit form.
4. The mechanism is UNWIRED in the product daemon (hooks nil by default; labnode is the reference implementation). Wiring it is K2–K5 gated.

## 5. Path to the mandate's success definition (§3 acceptance)

For the WEB family the minimum acceptance ("satu sesi official-client, satu target F-Node, minimal dua node fisik ... kontribusi langsung, tanpa transit") is now demonstrated at LAB and LAB-LOOPBACK classes with the evaluator's own judgment. What separates this from PASS_REAL: the fleet wiring (dispatcher on the real target with the signed swarm channel as the delegation/authorization plane), operator decisions K2–K5, and an external-vantage acceptance run — none of which this session was authorized to perform.
