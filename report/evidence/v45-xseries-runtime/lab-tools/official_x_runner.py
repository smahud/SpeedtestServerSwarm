#!/usr/bin/env python3
"""official_x_runner.py — V45 official-client X-series runner (P1-ratified).

Executes the UNMODIFIED official Ookla Speedtest CLI (sha256-pinned before
launch; refuse on mismatch) against NetGauge mock nodes behind a
user+mount-namespace-private /etc/hosts override, per the operator-ratified
procedure class (OPERATOR_DECISION_ADDENDUM_2026-12-25_V45, P1 option (a);
V38 live-runs-2026-12-24.md §2; S-series precedent 2026-12-19).

Instrument:
  - mock nodes (netgauge_mock_v45.py) on 127.0.0.2:8080 / 127.0.0.3:8080
  - private hosts file: registered hostname -> mock IPs (multi-A = multiple
    lines, scenario-dependent order) + results.speedtest.net refused at
    loopback (non-publishing)
  - client launched inside `unshare -Um` with the hosts file bind-mounted
    over /etc/hosts; live config fetched normally over the real internet;
    `-o` selects the registered server by host FQDN (server 75239)
  - per-node attribution JSONL + relative-time analysis

Scenarios:
  P    single-A pilot (one mock node)
  S1   multi-A both up, order [A1, A2]        (B3/B4 on this client)
  S2   multi-A order flip [A2, A1]
  S3   A1 gate closed BEFORE the run          (B5 connect-time failover)
  S4   A1 blackhole (mute), A2 up            (B6 abort class)
  X1   gate A1 closes at --gate-after (permanent) — THE decisive question:
       do post-refusal NEW measurement connections land on A2?
  X2   single-A, gate closes at --gate-after (B7 retry/abort bound)
  X1R  gate schedule (close/reopen windows) via --gate-schedule — the
       both-direction distribution shape test

Non-publishing is verified from the client's own result JSON
(result.persisted=false expected) plus the results-host refusal warning.
"""
import argparse
import hashlib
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

A1 = ("127.0.0.2", 8080)
A2 = ("127.0.0.3", 8080)

REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"

CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}

MOCK = os.path.join(HERE, "netgauge_mock_v45.py")


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


class Lab:
    def __init__(self, outdir):
        self.outdir = outdir
        os.makedirs(outdir, exist_ok=True)
        self.procs = []

    def start_node(self, node_id, addr, gate=None, mute=False, dl_rate=0.0):
        log = os.path.join(self.outdir, f"attribution-{node_id}.jsonl")
        if os.path.exists(log):
            os.remove(log)
        cmd = [sys.executable, MOCK,
               "--id", node_id, "--host", addr[0], "--port", str(addr[1]),
               "--log", log]
        if gate:
            if os.path.exists(gate):
                os.remove(gate)
            cmd += ["--gate", gate]
        if mute:
            cmd += ["--mute"]
        if dl_rate:
            cmd += ["--dl-rate", str(dl_rate)]
        p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL,
                             stderr=subprocess.DEVNULL)
        self.procs.append(p)
        deadline = time.time() + 10
        import socket
        while time.time() < deadline:
            try:
                s = socket.create_connection(addr, timeout=0.5)
                s.close()
                return log
            except OSError:
                time.sleep(0.1)
        raise RuntimeError(f"mock {node_id} did not listen on {addr}")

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


def write_hosts(path, ips, extra_lines=()):
    with open(path, "w") as f:
        f.write("127.0.0.1\tlocalhost\n")
        f.write("::1\tlocalhost ip6-localhost ip6-loopback\n")
        f.write("fe00::0\tip6-localnet\n")
        f.write("fe00::0\tip6-mcastprefix\n")
        f.write("fe00::1\tip6-allnodes\n")
        f.write("fe00::2\tip6-allrouters\n")
        for ip in ips:
            f.write(f"{ip}\t{REGISTERED_HOST}\n")
        # non-publishing: results host refused at loopback (nothing listens
        # on 443 there inside the namespace)
        f.write(f"127.0.0.1\t{RESULTS_HOST}   # non-publishing refused\n")
        for line in extra_lines:
            f.write(line + "\n")


def set_gate(gate_path, state):
    with open(gate_path, "w") as f:
        f.write(state + "\n")


class GateScheduler:
    """Schedules gate state transitions at t-offsets from client launch."""

    def __init__(self, outdir):
        self.schedules = {}
        self.outdir = outdir

    def add(self, node, schedule):
        """schedule: list of (offset_seconds, state) sorted by offset."""
        path = os.path.join(self.outdir, f"gate-{node}.ctl")
        set_gate(path, "open")
        self.schedules[node] = (path, list(schedule))

    def start(self, t0_holder):
        threads = []
        for node, (path, sched) in self.schedules.items():
            def _run(path=path, sched=sched):
                last = None
                for offset, state in sched + [(10**9, None)]:
                    if state is None:
                        return
                    delay = offset - (time.time() - t0_holder[0])
                    if delay > 0:
                        time.sleep(delay)
                    set_gate(path, state)
                    last = state
            t = threading.Thread(target=_run, daemon=True)
            t.start()
            threads.append(t)
        return threads


def analyze(outdir, label, addrs, t0):
    """Aggregate attribution logs + relative-time gate/conn timeline."""
    per_node = {}
    timeline = []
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
        gate_evts = [{"t_rel": round(r["t"] - t0, 3), "ev": r["ev"]}
                     for r in recs if r.get("ev") in ("gate_closed", "gate_reopened")]
        conn_t = [{"t_rel": round(r["t"] - t0, 3)}
                 for r in recs if r.get("ev") == "conn_open"]
        sessions = sorted({r.get("session") for r in recs
                          if r.get("ev") in ("hi", "initploss") and r.get("session")})
        per_node[node] = {"dl_bytes": dl, "ul_bytes": ul, "connections": conns,
                          "udp_loss_events": udp, "gate_events": gate_evts,
                          "conn_open_times": conn_t, "sessions": sessions}
        for r in recs:
            if r.get("ev") in ("gate_closed", "gate_reopened", "conn_open"):
                timeline.append((round(r["t"] - t0, 3), node, r["ev"]))
    timeline.sort()
    return {
        "label": label,
        "addrs": [f"{a[0]}:{a[1]}" for a in addrs],
        "per_node": per_node,
        "total_dl_bytes": sum(v["dl_bytes"] for v in per_node.values()),
        "total_ul_bytes": sum(v["ul_bytes"] for v in per_node.values()),
        "timeline": [{"t_rel": t, "node": n, "ev": e} for t, n, e in timeline],
    }


def parse_client_result(stdout_path, stderr_path, exit_code):
    """Extract the client's own result JSON row if present."""
    out = {"exit_code": exit_code, "persisted": "missing",
           "server_ip": None, "dl_bytes": None, "ul_bytes": None,
           "result_id": None, "server_id": None, "uuid": None}
    try:
        with open(stdout_path) as f:
            for line in f:
                line = line.strip()
                if not line.startswith("{"):
                    continue
                try:
                    d = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if d.get("type") == "result":
                    out["persisted"] = str(d.get("result", {}).get("persisted"))
                    out["result_id"] = d.get("result", {}).get("id")
                    srv = d.get("server", {})
                    out["server_ip"] = srv.get("ip")
                    out["server_id"] = srv.get("id")
                    out["dl_bytes"] = d.get("download", {}).get("bytes")
                    out["ul_bytes"] = d.get("upload", {}).get("bytes")
                    out["uuid"] = (d.get("result", {}) or {}).get("id")
    except FileNotFoundError:
        pass
    # refusal warning evidence (non-publishing)
    try:
        with open(stderr_path, errors="replace") as f:
            err = f.read()
        out["results_host_refusal_evidence"] = (
            "results.speedtest.net" in err and
            ("Failure during HTTP request" in err or "refused" in err.lower()))
    except FileNotFoundError:
        pass
    return out


def run_official(args):
    # ---- ratification + pin gates (fail-closed) -------------------------
    if not args.ratify_aud44:
        print("REFUSING: --ratify-aud44 not given (AUD-36/44 discipline; "
              "operator ratification recorded in "
              "docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_"
              "COMPLETION_MANDATE.md P1 option (a)).")
        return 2
    if not args.bin or not os.path.exists(args.bin):
        print("REFUSING: official binary path missing/invalid.")
        return 2
    digest = sha256_file(args.bin)
    version = next((v for v, pin in CLIENT_PINS.items() if digest == pin), None)
    if version is None:
        print(f"REFUSING: binary sha256 {digest} matches NO pinned client "
              f"({list(CLIENT_PINS)}).")
        return 2
    print(f"[pin] {args.bin} == {version} ({digest[:16]}…) OK")

    scenario = args.scenario
    outdir = os.path.abspath(args.outdir)
    lab = Lab(outdir)
    gate1 = os.path.join(outdir, "gate-A1.ctl")

    # ---- scenario topology ------------------------------------------------
    # ips_order: the multi-A order the client should see for the hostname.
    if scenario == "P":
        ips = [A1[0]]
        addrs = [A1]
    elif scenario == "S2":
        ips = [A2[0], A1[0]]
        addrs = [A2, A1]
    else:
        ips = [A1[0], A2[0]]
        addrs = [A1, A2]
    if scenario == "X2":
        ips = [A1[0]]
        addrs = [A1]
    hosts_path = os.path.join(outdir, "hosts.override")
    write_hosts(hosts_path, ips)

    sched = GateScheduler(outdir)
    try:
        # ---- nodes -------------------------------------------------------
        if scenario == "P" or scenario == "X2":
            lab.start_node("A1", A1, gate=gate1 if scenario == "X2" else None,
                           dl_rate=args.dl_rate)
        elif scenario == "S3":
            # gate closed BEFORE the run (B5 connect-time failover)
            lab.start_node("A1", A1, gate=gate1)
            lab.start_node("A2", A2)
        elif scenario == "S4":
            lab.start_node("A1", A1, mute=True)
            lab.start_node("A2", A2)
        else:  # S1, S2, X1, X1R, X1dl
            lab.start_node("A1", A1,
                           gate=gate1 if scenario in ("X1", "X1R", "X1dl") else None,
                           dl_rate=args.dl_rate)
            lab.start_node("A2", A2, dl_rate=args.dl_rate)

        if scenario == "S3":
            set_gate(gate1, "closed")
        if scenario == "X1":
            sched.add("A1", [(args.gate_after, "closed")])
        if scenario == "X1dl":
            sched.add("A1", [(args.gate_after, "closed")])
        if scenario == "X2":
            sched.add("A1", [(args.gate_after, "closed")])
        if scenario == "X1R":
            sched.add("A1", parse_schedule(args.gate_schedule))

        # ---- private HOME (license acceptance isolation) ----------------
        home = os.path.join(outdir, "home")
        os.makedirs(home, exist_ok=True)

        # ---- launch -------------------------------------------------------
        t0_holder = [None]
        bin_abs = os.path.abspath(args.bin)
        inner = (f"mount --bind {hosts_path} /etc/hosts && "
                 f"exec {bin_abs} --accept-license --accept-gdpr "
                 f"-o {REGISTERED_HOST} -f json")
        cmd = ["unshare", "-Urm", "--propagation", "private",
               "bash", "-c", inner]
        env = dict(os.environ)
        env["HOME"] = home
        stdout_path = os.path.join(outdir, "client-stdout.json")
        stderr_path = os.path.join(outdir, "client-stderr.txt")
        t0_holder[0] = time.time()
        if sched.schedules:
            sched.start(t0_holder)
        with open(stdout_path, "w") as so, open(stderr_path, "w") as se:
            p = subprocess.Popen(cmd, cwd=outdir, env=env,
                                 stdout=so, stderr=se,
                                 preexec_fn=None)
            try:
                exit_code = p.wait(timeout=args.timeout)
            except subprocess.TimeoutExpired:
                p.send_signal(signal.SIGKILL)
                p.wait()
                exit_code = -1
        elapsed = time.time() - t0_holder[0]
        print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")

        # let attribution flush
        time.sleep(0.8)

        # ---- analysis ----------------------------------------------------
        summary = analyze(outdir, scenario, addrs, t0_holder[0])
        client = parse_client_result(stdout_path, stderr_path, exit_code)
        client["client_version"] = version
        client["client_sha256"] = digest
        client["elapsed_s"] = round(elapsed, 1)
        summary["client"] = client
        summary["hosts_override"] = hosts_path
        summary["nonpublishing_lane"] = "namespace-hosts (P1 option a, ratified 2026-12-25)"
        with open(os.path.join(outdir, "analysis.json"), "w") as f:
            json.dump(summary, f, indent=1)
        print(json.dumps({k: summary[k] for k in
                          ("label", "per_node", "total_dl_bytes",
                           "total_ul_bytes", "client")}, indent=1))
        return 0
    finally:
        lab.stop_all()


def parse_schedule(spec):
    """Parse 't1:closed,t2:open,t3:closed' into [(t,state),...]."""
    out = []
    for part in spec.split(","):
        part = part.strip()
        if not part:
            continue
        t, state = part.split(":")
        out.append((float(t), state.strip().lower()))
    out.sort()
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--scenario", required=True,
                    choices=["P", "S1", "S2", "S3", "S4", "X1", "X2", "X1R",
                             "X1dl"])
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--bin", required=True,
                    help="path to the official CLI binary (sha256-pinned)")
    ap.add_argument("--ratify-aud44", action="store_true",
                    help="explicit operator ratification flag (recorded in the "
                         "V45 operator addendum, P1 option (a))")
    ap.add_argument("--gate-after", type=float, default=3.0,
                    help="seconds after client launch for X1/X2 gate close")
    ap.add_argument("--gate-schedule", default=None,
                    help="X1R: 't1:closed,t2:open,t3:closed' offsets from launch")
    ap.add_argument("--dl-rate", type=float, default=0.0,
                    help="throttle mock DOWNLOAD serving (MB/s) — X1dl variant")
    ap.add_argument("--timeout", type=int, default=150)
    args = ap.parse_args()
    sys.exit(run_official(args))


if __name__ == "__main__":
    main()
