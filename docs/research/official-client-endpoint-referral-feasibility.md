# Official-Client Endpoint-Referral Feasibility — R1–R5 Register

**Status:** INVESTIGATION (opened by V30 §19.3; refreshed by V31 §3.B) · Date: 2026-12-18
**Question (V31 §3.B, smallest decisive step):** can the official client that starts one
session at endpoint A open a DIRECT measurement connection to an independent address B with
the same session context — without client modification, without payload transiting any member
node?

## 1. Evidence standing today

All currently recorded evidence is HISTORICAL (pre-V30 sessions, chiefly the reverse-engineering
dossier [official-client-zero-relay-reverse-engineering.md](official-client-zero-relay-reverse-engineering.md) §4):
the official client pins ONE address for a measurement session, opens parallel self-contained
connections to it, performs **zero HTTP requests during the NetGauge phase** and **no
re-resolution mid-session**; distribution worked in labs only where an external fabric
re-hashed per-flow destinations (ECMP — now OUT OF SCOPE as a production path per V30 §2).
None of the R1–R5 candidate mechanisms has been re-tested against the current target client
version in an authorized lab with pcap; V31 explicitly forbids treating old server logs or a
single empty capture as general impossibility proof. **This register therefore records NO
final verdict.**

## 2. Candidate matrix (V30 §26 shape; statuses are evidence-status, not conclusions)

| Mechanism | Native client support (evidence) | Direct worker connection (evidence) | Same-session continuity (evidence) | Zero-relay compatibility | Verdict now |
|---|---|---|---|---|---|
| R1 Native Ookla endpoint referral | NO evidence any server command makes the client connect elsewhere; no referral surface identified in handshake/framing so far | none | none | Potential if proven | UNTESTED-recently / leaning unlikely per dossier; decisive experiment not run |
| R2 MPTCP ADD_ADDR/MP_JOIN | No MP_CAPABLE observed in prior captures; client uses plain TCP sockets; kernel MPTCP support ≠ client adoption; LD_PRELOAD/mptcpify FORBIDDEN | none | subflow model would need shared transport state across independent daemons (unproven even in theory) | Potential if client truly negotiates MPTCP | UNTESTED-recently; treat as blocked-until-evidence |
| R3 DNS SVCB/HTTPS RR | No client queries recorded in any capture to date | none | none | Conditional (only if client consults SVCB before measurement) | UNTESTED-recently |
| R4 HTTP redirect / Alt-Svc | 0 HTTP requests during NetGauge (dossier) — no surface on the native lane | none | none | Not applicable to native TCP lane | Rejected for the native lane unless new evidence |
| R5 Server-side connection delegation | Same as R1: no in-protocol surface evidenced | none | none | Only metadata-delegation (condition 1 of V30 §7) would qualify | UNTESTED-recently (depends on R1) |
| Ordinary DNS RR | Multiple A records exist today; client session pinning means RR cannot split ONE session | Not assumed | Not assumed | Rejected unless new evidence (per V30 §26) | Rejected |
| TCP/HTTP proxy, tunnel via member | n/a | No (relay by definition) | possible but forbidden | No | Rejected |
| Provider fabric (ECMP/anycast/BYOIP) | worked in LAB (V9/V15) | yes (per-flow) | per-flow | Yes — but OUT OF SCOPE as production path (V30 §2) | HISTORICAL / SUPERSEDED |

## 3. The decisive experiment still owed (minimum, per V31 §3.B)

Run, in a licensed lab with project-controlled endpoints, non-publishing mode, a
version-verified official client, and full client+node pcap:

1. **R1 probe:** a supported server response variant; observe whether the client opens any
   connection to a worker address, with session-UUID correlation and payload proof.
2. **R2 probe:** confirm presence/absence of MP_CAPABLE in SYN/SYN-ACK on the measurement lane;
   if absent on the client, R2 is dead for that client/platform (document per-version).
3. **R3 probe:** authoritative DNS for the measurement host publishing SVCB/HTTPS; record the
   client's actual queries (none vs. ignored vs. followed) and the next socket destination.
4. **R4 probe:** any redirect surface on lanes the client actually uses for discovery vs
   measurement.
5. **R5 probe:** metadata-only delegation (condition 1) — client must still dial the worker
   itself.

Controls required: negative control (no referral offered → exactly one destination) and
positive control (the capture tool demonstrably sees a second destination when one exists);
observe DNS, SYN/SYN-ACK + options, UDP loss channel, UUIDs, timing, client version + hash;
repeat runs; never use modified clients for acceptance.

## 4. Outcome ladder (V31 §3.B)

- **Layak:** a mechanism satisfies V30 §27 → implement the simplest qualifying mechanism,
  validate both directions, then acceptance.
- **Bukti kurang:** tooling/client/permission/capture inadequate → record the missing minimum
  experiment and continue independent work (current state).
- **NO-GO teknis:** evidence rejects all relevant candidates for the tested client+platform
  combination → report limits, reproducible examples, and the operator decisions needed;
  never generalize beyond the tested combination; never relabel a partial build as Production
  Beta.

## 5. Current honest state

SAED remains INVESTIGATION; Objective B (direct physical serving, ≥2 hosts per direction, one
traceable official session) is NOT achieved; a TECHNICAL NO-GO is NOT declared either, because
the mandated re-test has not run. No session of this project may claim R1–R5 support without
the pcap-level evidence defined above.
