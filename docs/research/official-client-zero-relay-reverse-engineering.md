# Official-client zero-relay reverse engineering — dossier

> **[STATUS UPDATE 2026-12-18 — V30/V31]** The captures and client-model findings in this
> dossier remain HISTORICAL EVIDENCE. §4's conclusion that the provider fabric is "the only
> viable zero-relay steering point" is **SUPERSEDED** by the network-entropy operator decision
> (fabric paths OUT OF SCOPE, [addendum](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md));
> the open question is now server-advertised endpoint referral to the unmodified client —
> current register: [official-client-endpoint-referral-feasibility.md](official-client-endpoint-referral-feasibility.md)
> (decisive R1–R5 experiment still owed; a re-test against the current target client version
> is mandatory before any general NO-GO claim).

**Document ID:** SSC-RE-V23-CLIENT · **Date:** 2026-12-15
**Mandate:** V23 §4 — the central technical workstream: what the UNMODIFIED
official Ookla client actually does on the wire, and exactly which of its
behaviors enable or forbid direct-serving (zero-relay) distribution.
Every load-bearing statement cites observable evidence; no behavior is
assumed from intuition. The official client was never modified; all
captures are of sessions the client itself initiated.

## 1. Reference binaries (all SHA256-verified)

| Artifact | SHA256 | Verified |
|---|---|---|
| Ookla Speedtest CLI 1.2.0.84 (`ea6b6773cf`), linux x86_64 | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` | re-verified on download 2026-12-15 (this session) and identical to the pin used by `tests/v9`/`tests/v15` (parent repo artifact `ookla-speedtest-1.2.0-linux-x86_64.tgz`) |
| OoklaServer reference 2.11.5.2 | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` | verified on the operator's VPS-2 lab (V21 differential campaign) |
| Live production reference 2.11.7 daemon | probed read-only with identical harnesses | V21 differential campaign |

## 2. Capture methodology (three independent evidence classes)

1. **Client-side socket capture (NEW, this session, external vantage):**
   unmodified CLI `speedtest --accept-license --accept-gdpr -s 75239
   -f json` against the registered endpoint with real DNS, while a 100 ms
   `ss -tn/-un` poller recorded every TCP/UDP socket toward the server IP,
   including process ownership. Environment: Linux sandbox vantage (egress
   45.126.249.249, the VPS-1 /29 transit exit — the same egress class V22
   recorded), 2026-12-15T07:48:04–30Z. Evidence:
   [report/evidence/v23-official-client-capture/](../../report/evidence/v23-official-client-capture/).
2. **Server-side event streams (V22, live production):** full
   `metrics.jsonl` windows for two official sessions on VPS-1 —
   `conn_open`, TLS, `ws_open`, `initploss` (exact session UUID),
   `dl_done`/`ul_done`, `udp_loss`, `ploss`, `upload_stats_done`,
   `dist_route`/`dist_fail` (report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md).
3. **Controlled labs (CI-reproducible):** parent-repo diversion lab (3/3
   reproductions), v9-lab (netns ECMP + official CLI), v15-lab (full
   zero-relay acceptance protocol, both in CI on every push), V21 wire
   battery (96 + 59 probes against the pinned reference binary).

## 3. The verified connection/phase model

Answers to the V23 §4.1 questions, with evidence for each:

1. **How many TCP connections?** A full CLI session opens ~34 parallel
   measurement connections to the SAME endpoint, plus sequential control
   connections — V16/V18 labs recorded **34 TCP + 3 UDP flows** per
   session; this session's fresh capture recorded **42 distinct TCP
   flows** over the session with **peak 34 concurrent ESTAB** (the 34
   measurement burst, the remainder phase-sequential control/probe
   connections). V22's server-side streams: 51 and 63 `conn_open` per
   window (their vantage/transit multiplexes; the model is the same).
2. **Is download multi-connection?** YES — the download phase saturates
   through many parallel TCP connections (peak 34 concurrent in this
   capture; 8 × `dl_done` 32 MB chunks server-side in V22 run 1).
3. **Is upload multi-connection?** YES — upload streams are separate
   connections (2 × `ul_done` 64 MB server-side, V22; TCP flows counted in
   the same burst window in this capture).
4. **Sequential or parallel?** Parallel within a phase: the capture shows
   all 34 conns ESTAB simultaneously for the measurement window
   (`estab_concurrency_run_length` in the analysis JSON: 34 held for 84
   consecutive 100 ms samples); control connections (HI/GETIP/probes) are
   short-lived and sequential around the phases.
5. **Concurrency vs configuration?** The CLI's connection count is the
   client's own choice (test length and connection count are not
   operator-configurable server-side; the server sees what the client
   opens — evidenced across every capture class).
6. **Is the UDP loss channel separate?** YES — the packet-loss
   measurement runs on separate TCP INITPLOSS/PLOSS connections AND UDP
   LOSS datagrams, distinct 5-tuples from the data flows (V22: 636 and
   1012 `udp_loss` events server-side; F8a/F8b: splitting the loss
   channel across backends corrupts the reported loss — the diversion-lab
   finding that pins the coherence constraint). Capture limitation
   recorded honestly: unconnected UDP sockets are not visible to the
   unprivileged `ss dst` filter on this vantage; the channel's existence
   is evidenced server-side and by the client-computed packetLoss
   (9.375% on this vantage — a property of the shared-egress path, in the
   same honest band discipline as V22's 4.19% vs 0.37%).
7. **Stable client session identifier across connections?** YES — every
   connection performs its own `HI <uuid>` handshake with the SAME
   session UUID (diversion lab 3/3; V17 exact-correlation design; V22:
   client result id == server-side `initploss` session UUID, uppercase).
8. **How does the client correlate connections?** By its own session UUID
   in each connection's handshake, and by aggregating the independent
   streams itself; there is no cross-connection server-side transport
   state requirement beyond the shared UUID and loss-channel coherence.
   (Diversion lab: connections served by DIFFERENT backends behind one
   endpoint still aggregate into a legitimate EXIT=0 result.)
9. **How is the registered server identified?** By the server-list entry:
   this session's client reported `server.id=75239`,
   `host=speedtest.lumajangnetworks.my.id`, port 8080, IP 45.126.249.250,
   "LUMAJANG NETWORKS", Lumajang, Indonesia — the registered identity.
10. **Can a worker independently terminate and serve one connection?**
    YES — proven: each connection is self-contained (own handshake);
    the v9/v15 CI labs serve the SAME official session's flows on 2–3
    workers behind one ECMP VIP with per-node attribution and client
    EXIT=0 (ALL CHECKS PASS).
11. **Client affinity requirements?** Endpoint pinning only: the client
    pins ONE host:port for the whole session and never re-resolves
    (diversion lab; this capture: every one of the 42 flows went to
    `45.126.249.250:8080`, zero to any other address). There is no
    connection-to-worker affinity requirement the client can observe —
    per-flow placement is invisible to it as long as the endpoint is one
    address.
12. **TLS/WebSocket/native protocol phases?** The first bytes on a
    connection select the lane: TLS ClientHello (0x16) → TLS-wrapped
    NetGauge; HTTP method head → HTTP/WS surface (`GET /ws` upgrade);
    otherwise plaintext NetGauge line protocol (HI, GETIP, GETVEL,
    INITPLOSS, PLOSS, DOWNLOAD, UPLOAD, UPLOAD_STATS…). Phase semantics
    are pinned by the V21 differential battery (MATCH 85/96; INITPLOSS
    session gate, UPLOAD_STATS absolute-`b` semantics, WS framing).
13. **Client-side aggregation of independent connections?** The client
    sums the streams it opened and computes its own result (446.2 Mbps DL
    / 124.1 Mbps UL this session; EXIT=0; the server never injects or
    rewrites values). This is what makes per-flow distribution
    legitimate: every byte the client counts is a byte a real worker
    served it.
14. **Packet-loss/session coherence to preserve?** The loss-channel
    coherence class (F8a/F8b) — INITPLOSS/PLOSS/UDP-loss must stay
    interpretable per session UUID across workers — closed on the Swarm
    side by V17 UUID correlation + signed cross-worker metadata and
    hardened in V23 (asynchronous aggregation: the stats handlers can
    never block on controller I/O). The L1 harness re-tests it at every
    acceptance.

**Connection/phase map (this capture, timestamps relative to poll start):**
connect/DNS-resolve (t≈0s, one A-record pinned) → control connections
(HI/GETIP, brief) → measurement burst: 34 concurrent TCP ESTAB to :8080
(ramp 1→5→6→7→11→15→20→25→29→34 over ~2 s, then 34 held for ~8.4 s
during download, then re-burst ~6–7 conns for the upload phase ~8 s) →
close-wave (CLOSE-WAIT sightings as the server ends connections).

## 4. Direct-serving feasibility conclusions (evidence-based)

1. **Per-flow distribution is real and legitimate:** the client's
   connections are independent, self-handshaking, parallel, and
   aggregated client-side; serving them from different physical workers
   behind ONE address does not modify the client or fabricate any
   result (diversion lab 3/3; v9-lab CI ALL PASS; v15-lab CI ALL PASS;
   this capture's flow-attribution).
2. **The ONLY viable zero-relay steering point is the network fabric**
   (ECMP/BGP or a provider pass-through L4), because the client pins one
   address and there is no application-level redirect surface (0 HTTP
   requests during NetGauge; no re-resolution). See
   [zero-relay-physical-fabric.md](../architecture/zero-relay-physical-fabric.md).
3. **No single-connection splitting mechanism exists or is needed:**
   each connection is one flow; the fabric hashes per 5-tuple; no
   transport-state sharing between workers is required (and none exists).
4. **Loss-channel pinning is the one real constraint:** INITPLOSS/PLOSS/
   UDP flows may land on other workers than the data flows; the Swarm
   metadata channel (V17/V20/V23-async) keeps the SERVER-side aggregate
   coherent while the client-visible loss figure remains per-flow honest.
5. **Client modification is never used**; nothing in this dossier depends
   on client changes.

## 5. Reproducible test instructions

- Client: download the pinned artifact (parent repo
  `speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz`),
  verify `sha256` against §1, run
  `speedtest --accept-license --accept-gdpr -s 75239 -f json` (genuine
  registered-endpoint test → official result used normally per CONTRACT
  §0.1) while polling `ss -tnH 'dst <server-ip>'` at 50–100 ms; parse with
  `scripts/analyze_capture.py` (this session's poller/analyzers, archived
  with the evidence). Non-root suffices for client-side socket listing
  (own-process ownership via `ss -p`); server-side evidence requires the
  authorized fleet access used by V22.
- Labs: `tests/v9/ecmp-lab.sh` and `tests/v15/anycast-lab.sh` run in CI
  (root/CAP_NET_ADMIN runners) and reproduce the full acceptance protocol
  with the same pinned CLI.

## 6. Raw evidence references (this session)

`report/evidence/v23-official-client-capture/`:
`result.json` (the official result — server 75239, EXIT=0,
`persisted=true`, id `7369f954-eca8-4eef-bee7-bdf42660628d`),
`analysis.json` (flow model: 42 TCP flows, peak 34 ESTAB held for 84
consecutive 100 ms samples, state sightings, process attribution
`speedtest,pid…`, run-length concurrency series), `poll-sample.log`
(the connection-establishment window, verbatim), `run-meta.txt`,
`exit.txt`, the reproducible tooling (`ss_poll.sh`,
`analyze_capture.py`), `SHA256SUMS`, and `full-poll-reference.txt`
(sha256 of the complete 450 KB poll — preserved with the session
deliverables per the §9 size discipline, not committed).

## 7. Architecture consequences

- The fabric decision (Class A) stands on verified client behavior, not
  on hope: per-flow ECMP/passthrough steering + direct termination +
  V17/V20/V23 metadata coherence is the complete server-side answer.
- The V8 ingress-relay stays INTERMEDIATE (its egress bound is physics of
  relaying, not a client constraint).
- The frozen §0.7 acceptance criteria are all measurable with the existing
  harnesses; the blocker is network assets, not protocol unknowns.
