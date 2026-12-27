# V53 — Delegated distribution session (2026-12-28): the deadlock path is open and instrumented

**Session ID:** SSC-V53 · **Mandate:** operator chat, 2026-12-28 (binding record:
[OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md))
· **Baseline:** main = `a3e6f4b` (V52 final).

## 1. What the session found (the deadlock, named precisely)

- The V52 verdict is correct for CLIENT-NATIVE mechanisms: no pinned official
  client (CLI 1.2.0.84/1.3.0.102, web engine 3.1.3) can be told by a server to
  use another endpoint; upload is single-server by construction; web download
  round-robin is client-side and out of server control.
- The V52 verdict does NOT close the NODE-CONTROLLED data-plane candidate
  C-3, which the V9/V30 research had identified but never validated: steering
  that lives ON the ingress node (kernel IPVS/tunnel), with direct-server-return
  for the DL direction. The V30 network-entropy table bans PROVIDER pass-through
  L4 — node-local firewall/NAT/socket/kernel steering is explicitly IN scope.
- The evaluator itself (internal/sessioneval/gate.go, row 02) already encodes
  the exact architecture the operator's mandate describes: combination 02
  requires the identity host (VPS-1 role, the coordinator) to be
  PAYLOAD-FREE while roles 0 and 2 serve both directions. C-3' is the
  mechanism that makes row 02 physically realizable without a relay and
  without touching any client: the coordinator's KERNEL steers; its DAEMON
  never sees measurement payload.

## 2. What was built (this session)

1. **`tests/v53/dsr-lab.sh`** — the C-3' validation lab: netns topology where
   the ingress node (VPS-1 role) runs IPVS rr steering into IPIP tunnels toward
   two workers (VPS-0/VPS-2 roles) that reply DIRECTLY to the client with the
   VIP source (DSR), plus a localnode path for combinations including role 1.
   The unmodified official CLI 1.2.0.84 (sha256-pinned, non-publishing) runs in
   the client namespace. Attempt matrix = the G3 combinations
   (01/12/02/012) with the evaluator floors (≥1MB DL AND UL per required role),
   the row-02 coordinator payload-free proof, the DL zero-transit proof
   (V53-DLT), loss-band coherence (§0.7 criterion 4), per-node metrics JSONL +
   NIC counters (criterion 3), rollback (criterion 8). LAB labels only.
2. **CI job `v53-dsr-lab`** — every pushed SHA runs the lab (root runner);
   failures emit public check-run annotations (v9-lab lesson); evidence
   artifact `v53-dsr-lab-evidence` (diag-*.txt, session-*.json/.err,
   v53-attempts.jsonl, daemon logs).
3. **`tools/v53-watch.sh`** — the V52 P0 watch-cycle automation (the top item
   of the V52 unfinished-work plan): five-channel probe (CLI config API keys,
   CLI artifact channel, web bundle commit, config-sdk field set, OoklaServer
   stable-channel sha256) with ALARM-on-move semantics (exit 1) and optional
   operator-node parity probes. Manual/scheduled; deliberately NOT wired into
   CI (network probes must never redden CI).
4. **Docs:** the operator addendum (binding), this report,
   REQUIREMENT_TRACEABILITY_V53.md, the C-3' candidate spec
   (docs/architecture/c3-prime-node-controlled-steering.md), and the mobile
   reachability note (docs/research/mobile-clients-delegation-reachability.md —
   the CLI/web/Android/iOS scope of the mandate; mobile disassembly stays
   BLOCKED on a legitimate artifact channel, while C-3' itself is
   transport-level and applies to any client family).

## 3. CI evidence (appended after the run)

- CI run: recorded in this section post-run (run id + verdict + the
  v53-attempts.jsonl digest) — see REQUIREMENT_TRACEABILITY_V53.md for the
  exact rows. [POST-RUN]

## 4. Honest limits (non-claims)

- LAB evidence only. The real-VPS pilot needs, per provider: verification that
  uRPF/egress filtering permits VIP-sourced worker egress, IPVS/ipip modules on
  the hosts, and operator authorization. §0.7 criterion 5 is NOT claimed for
  the UL direction (documented asymmetry); §0.7 stays OPEN.
- No G3 PASS is claimed: the evaluator decides from real attempt evidence.
- No relay was re-introduced: the ingress never splices remote payload.
- The production control wiring (controller-signed steering schedule +
  executor ops + config keys) is deliberately NOT implemented in this session —
  the data plane is validated first, exactly as the §0.7 protocol orders.

## 5. Next steps (smallest slice to real fleet evidence)

1. Operator: run the per-provider uRPF check on one worker (a single
   `ping -I <VIP-sourced>` style probe or the lab's SNAT equivalence with a
   real worker egress) — the go/no-go for the pilot.
2. Next session: implement the signed steering-schedule wiring
   (routescheduler → executor ops → nftables/IPVS apply + rollback), then the
   physical pilot on the fleet under the existing deployment discipline.
3. Keep the watch cycle weekly; on any alarm, run the V47 release-day
   differential before anything else.
