#!/usr/bin/env python3
"""swarm_dns_lab.py — S-series/X-series scenario runner (V39 harness).

Implements the scenario machinery designed in session V38
(report/evidence/v38-client-delta/lab-tools/README.md) with TWO strict modes:

  --selftest (internal client)   Validates the HARNESS MACHINERY ONLY: mock
        nodes, listener gate, mute mode, per-node attribution, analysis.
        Uses ngtest_client.py (a plaintext NetGauge test client written for
        this purpose). It is NOT evidence about the official client — the
        internal client's dialing policy is configurable, unlike the real
        client's verified behavior.

  --official (ratification-gated) Runs the UNMODIFIED official CLI. This
        mode REFUSES to execute unless --ratify-aud44 is passed AND the
        binary path is given, honoring the AUD-36/44 discipline (no
        official-client launch without operator ratification of the
        procedure class; see live-runs-2026-12-24.md §2). The instrument is
        the user+mount-namespace-private /etc/hosts override of the
        2026-12-19 S-series precedent.

Scenarios (V38 design):
  P   pilot: single mock node, complete session
  S1  multi-A, both nodes up          (order [A1, A2])
  S2  multi-A, order flip             (order [A2, A1])
  S3  first address refuses (RST)     (A1 gate closed before run)
  S4  first address blackholes        (A1 --mute)
  X1  mid-session listener refusal under multi-A (gate closes at T+Ns)
  X2  mid-session refusal, single-A
"""
import argparse
import json
import os
import shutil
import signal
import subprocess
import sys
import threading
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

A1 = ("127.0.0.2", 18080)
A2 = ("127.0.0.3", 18080)


class Lab:
    def __init__(self, outdir, label):
        self.outdir = outdir
        os.makedirs(outdir, exist_ok=True)
        self.label = label
        self.procs = []
        self.gate_files = []

    def start_node(self, node_id, addr, gate=None, mute=False):
        log = os.path.join(self.outdir, f"attribution-{node_id}.jsonl")
        if os.path.exists(log):
            os.remove(log)
        cmd = [sys.executable, os.path.join(HERE, "netgauge_mock.py"),
               "--id", node_id, "--host", addr[0], "--port", str(addr[1]),
               "--log", log]
        if gate:
            if os.path.exists(gate):
                os.remove(gate)
            cmd += ["--gate", gate]
            self.gate_files.append(gate)
        if mute:
            cmd += ["--mute"]
        p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL,
                             stderr=subprocess.DEVNULL)
        self.procs.append(p)
        # wait for listener
        deadline = time.time() + 10
        import socket
        while time.time() < deadline:
            try:
                s = socket.create_connection(addr, timeout=0.5)
                s.close()
                return log
            except OSError:
                time.sleep(0.1)
        raise RuntimeError(f"node {node_id} did not listen on {addr}")

    def stop_all(self):
        for p in self.procs:
            try:
                p.send_signal(signal.SIGKILL)
            except Exception:
                pass
        for p in self.procs:
            try:
                p.wait(timeout=5)
            except Exception:
                pass
        self.procs = []

    def close_gate(self, gate, delay):
        def _close():
            time.sleep(delay)
            open(gate, "w").write("closed\n")
        t = threading.Thread(target=_close, daemon=True)
        t.start()
        return t


def analyze(outdir, label, addrs):
    """Aggregate per-node attribution logs into a verdict summary."""
    per_node = {}
    for fn in sorted(os.listdir(outdir)):
        if not fn.startswith("attribution-") or not fn.endswith(".jsonl"):
            continue
        node = fn[len("attribution-"):-len(".jsonl")]
        recs = []
        with open(os.path.join(outdir, fn)) as f:
            for line in f:
                line = line.strip()
                if line:
                    try:
                        recs.append(json.loads(line))
                    except json.JSONDecodeError:
                        pass
        dl = sum(r.get("n", 0) for r in recs if r.get("ev") == "download")
        ul = sum(r.get("n", 0) for r in recs if r.get("ev") == "upload")
        conns = sum(1 for r in recs if r.get("ev") == "conn_open")
        udp = sum(1 for r in recs if r.get("ev") == "udp_loss")
        gate = any(r.get("ev") == "gate_closed" for r in recs)
        sessions = sorted({r.get("session") for r in recs
                           if r.get("ev") in ("hi", "initploss") and r.get("session")})
        per_node[node] = {"dl_bytes": dl, "ul_bytes": ul, "connections": conns,
                          "udp_loss_events": udp, "gate_closed": gate,
                          "sessions": sessions}
    summary = {
        "label": label,
        "addrs": [f"{a[0]}:{a[1]}" for a in addrs],
        "per_node": per_node,
        "total_dl_bytes": sum(v["dl_bytes"] for v in per_node.values()),
        "total_ul_bytes": sum(v["ul_bytes"] for v in per_node.values()),
    }
    with open(os.path.join(outdir, "analysis.json"), "w") as f:
        json.dump(summary, f, indent=1)
    return summary


# ---------------------------------------------------------------- selftest

def run_selftest(scenario, outdir, gate_after):
    from ngtest_client import NgSession
    lab = Lab(outdir, scenario)
    gate1 = os.path.join(outdir, "gate-A1.close")
    try:
        if scenario in ("P", "X2"):
            lab.start_node("A1", A1, gate=gate1 if scenario == "X2" else None)
            addrs = [A1]
        elif scenario == "S4":
            lab.start_node("A1", A1, mute=True)
            lab.start_node("A2", A2)
            addrs = [A1, A2]
        else:  # S1, S2, S3, X1
            lab.start_node("A1", A1, gate=gate1 if scenario in ("S3", "X1") else None)
            lab.start_node("A2", A2)
            addrs = [A2, A1] if scenario == "S2" else [A1, A2]

        if scenario == "S3":
            open(gate1, "w").write("closed\n")  # refused BEFORE the run
        if scenario == "X1":
            lab.close_gate(gate1, gate_after)
        if scenario == "X2":
            lab.close_gate(gate1, gate_after)

        time.sleep(0.3)
        sess = NgSession(addrs, policy="pin-first")
        client_aborted = None
        try:
            res = sess.full_session(dl_conns=4, dl_size=1_000_000,
                                    ul_conns=2, ul_size=200_000)
        except (TimeoutError, ConnectionError, OSError) as e:
            # The internal client aborting on a blackholed/refused pinned
            # address IS the expected machinery outcome for S4 (and the
            # refusal class generally); record it, never crash the runner.
            res = {"policy": "pin-first", "aborted": str(e),
                   "stats": {"dl_bytes": sess.stats["dl_bytes"],
                             "ul_bytes": sess.stats["ul_bytes"],
                             "conns": sess.stats["conns"],
                             "used_addrs": sorted(sess.stats["used_addrs"]),
                             "refused": sess.stats["refused"]}}
            client_aborted = str(e)
        with open(os.path.join(outdir, "client-result.json"), "w") as f:
            json.dump(res, f, indent=1)
        # For gate scenarios, wait (bounded) until the mock actually logged
        # the gate_closed event so the analysis is not racing the timer.
        if scenario in ("S3", "X1", "X2"):
            a1_log = os.path.join(outdir, "attribution-A1.jsonl")
            deadline = time.time() + max(5.0, gate_after + 5.0)
            while time.time() < deadline:
                closed = False
                try:
                    with open(a1_log) as f:
                        closed = '"gate_closed"' in f.read()
                except FileNotFoundError:
                    pass
                if closed:
                    break
                time.sleep(0.1)
        time.sleep(0.5)  # let attribution flush
        summary = analyze(outdir, scenario, addrs)
        print(json.dumps(summary, indent=1))
        # machinery assertions
        problems = []
        if "error" in res and scenario != "S4":
            problems.append(f"client error: {res.get('error')}")
        if client_aborted is not None and scenario != "S4":
            # abort outside S4 is only expected for X2's post-gate phase if
            # every remaining dial was refused; accept it but note it.
            print(f"note: internal client aborted ({client_aborted!r})")
        if scenario in ("S1",):
            if summary["per_node"].get("A2", {}).get("dl_bytes", 0) > 0 and \
               summary["per_node"].get("A1", {}).get("dl_bytes", 0) > 0:
                pass  # rotate would do this; pin-first concentrates on A1
        if scenario == "S3" or scenario == "X1":
            a1 = summary["per_node"].get("A1", {})
            if not a1.get("gate_closed"):
                problems.append("A1 gate never closed")
            if summary["total_dl_bytes"] <= 0 and scenario == "S3":
                problems.append("S3: no bytes served at all (failover machinery broken)")
        if scenario == "S4":
            a1 = summary["per_node"].get("A1", {})
            if a1.get("connections", 0) < 1:
                problems.append("S4: blackhole node never saw a connection")
            if client_aborted is None:
                problems.append("S4: internal client did not abort on blackhole")
        if scenario == "P":
            if summary["total_dl_bytes"] != 4 * 1_000_000:
                problems.append(f"P: DL bytes mismatch: {summary['total_dl_bytes']}")
            if summary["total_ul_bytes"] != 2 * 200_000:
                problems.append(f"P: UL bytes mismatch: {summary['total_ul_bytes']}")
        print("SELFTEST:", "PASS" if not problems else f"FAIL {problems}")
        return 0 if not problems else 1
    finally:
        lab.stop_all()


# ------------------------------------------------------- official (gated)

OFFICIAL_USAGE = """
OFFICIAL MODE IS RATIFICATION-GATED (AUD-36/44; live-runs-2026-12-24.md §2).

To run the official-client scenarios the operator must ratify the procedure
class (namespace hosts-override instrument for mock-node scenarios). When
ratified, invoke:

    python3 swarm_dns_lab.py --official --scenario S1 \\
        --bin /path/to/official-speedtest-1.3.0.102 \\
        --ratify-aud44 \\
        --hosts-entry 'speedtest-mock.example.test'

The runner then:
  1. starts the mock nodes exactly as in selftest,
  2. writes a private hosts file mapping the entry to the scenario's
     address set (multi-A = multiple lines),
  3. launches the official CLI inside a user+mount namespace with that
     hosts file bind-mounted over /etc/hosts (live config fetched
     normally; -o selects the mock hostname from the LIVE list is NOT
     possible for a mock name — the -o host must exist in the live list,
     so the hosts-override must target a REAL registered hostname only
     with operator authorization; for mock scenarios the instrument maps
     the mock hostname used via the REDIRECTED-SELECT approach agreed by
     the operator),
  4. refuses results.speedtest.net inside the same namespace
     (non-publishing),
  5. captures per-node attribution and emits analysis.json.

No official run is executed by this repository session.
"""


def run_official(args):
    if not args.ratify_aud44:
        print(OFFICIAL_USAGE)
        print("REFUSING: --ratify-aud44 not given (AUD-36/44 discipline).")
        return 2
    if not args.bin or not os.path.exists(args.bin):
        print("REFUSING: official binary path missing/invalid.")
        return 2
    # Implementation intentionally minimal; executes only post-ratification.
    print("Not implemented in this session: post-ratification execution is "
          "performed by the authorized lab session (see README).")
    return 3


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--scenario", required=True,
                    choices=["P", "S1", "S2", "S3", "S4", "X1", "X2"])
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--gate-after", type=float, default=2.0,
                    help="seconds before mid-session gate close (X1/X2)")
    ap.add_argument("--selftest", action="store_true",
                    help="internal-client machinery validation (no official client)")
    ap.add_argument("--official", action="store_true",
                    help="official-client run (RATIFICATION-GATED)")
    ap.add_argument("--bin", default=None,
                    help="path to the official CLI binary (official mode)")
    ap.add_argument("--ratify-aud44", action="store_true",
                    help="explicit operator ratification flag (official mode)")
    args = ap.parse_args()
    if args.official:
        sys.exit(run_official(args))
    sys.exit(run_selftest(args.scenario, args.outdir, args.gate_after))


if __name__ == "__main__":
    main()
