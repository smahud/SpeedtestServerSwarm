#!/usr/bin/env python3
"""x46_runner.py — V46 X4-series runtime harness (official client 1.3.0.102,
sha256-pinned, nonpublishing namespace-hosts lane — P1 option (a), ratified
2026-12-25 by the V45 addendum §1.1/§1.7).

X4-series asks the question X1 could NOT answer (V45 refuted the REFUSAL
class only): does a CONNECT-LEVEL TIMEOUT (SYN blackhole, inconclusive
class) on the pinned first A record make the official client's dial machine
advance its two-family address cursor to the NEXT record — at selection
time (X4a) and mid-session on NEW dials (X4b, fleet variant)?

Scenarios implemented here (all sandbox-local, mock-based):
  X4a       hosts = [BLACKHOLE, MOCK] — selection-time connect-timeout
            failover question. BLACKHOLE is a TEST-NET address verified to
            drop SYNs from this vantage (instrument check recorded).
  X4a-ctrl  hosts = [MOCK, BLACKHOLE] — order control (pin-first to the
            mock; the blackhole record must never carry payload).
  X4a-2     hosts = [BLACKHOLE, BLACKHOLE2] — both records time out: the
            abort-class control (expected EXIT=2, mirrors B6/S4 class).

No DNS mutation, no client modification, no relay. The only instrument is
the user+mount namespace /etc/hosts override + the local mock (the ratified
AUD-44 class). Every client run must show persisted=false from the client's
own JSON output.
"""
import argparse
import hashlib
import json
import os
import re
import signal
import subprocess
import sys
import threading
import time

HERE = os.path.dirname(os.path.abspath(__file__))
MOCK = os.path.join(HERE, "netgauge_mock_v45.py")
REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"

CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}

BLACKHOLE = "203.0.113.1"      # TEST-NET-3 — verified SYN blackhole from this vantage
BLACKHOLE2 = "198.51.100.1"    # TEST-NET-2 — second blackhole for X4a-2
MOCK_ADDR = "127.0.0.2"

SCENARIOS = {
    # scenario: (hosts list for the registered hostname, label)
    "X4a":      [BLACKHOLE, MOCK_ADDR],
    "X4a-ctrl": [MOCK_ADDR, BLACKHOLE],
    "X4a-2":    [BLACKHOLE, BLACKHOLE2],
}


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def write_hosts(path, ips):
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


class Lab:
    def __init__(self, outdir):
        self.outdir = outdir
        self.procs = []

    def start_mock(self, node_id, addr):
        log = os.path.join(self.outdir, f"mock-{node_id}.jsonl")
        if os.path.exists(log):
            os.remove(log)
        cmd = [sys.executable, MOCK,
               "--id", node_id, "--host", addr, "--port", "8080", "--log", log]
        p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL,
                             stderr=subprocess.DEVNULL)
        self.procs.append(p)
        time.sleep(0.5)  # listener bind
        return log

    def stop_all(self):
        for p in self.procs:
            try:
                p.terminate()
            except OSError:
                pass
        for p in self.procs:
            try:
                p.wait(timeout=3)
            except subprocess.TimeoutExpired:
                p.kill()


def read_mock_log(path):
    recs = []
    if not os.path.exists(path):
        return recs
    with open(path) as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            try:
                recs.append(json.loads(line))
            except json.JSONDecodeError:
                pass
    return recs


def parse_client_result(stdout_path, stderr_path, exit_code):
    out = {
        "exit_code": exit_code,
        "persisted": "missing",
        "server_ip": None,
        "dl_bytes": None,
        "ul_bytes": None,
        "result_id": None,
        "server_id": None,
        "uuid": None,
    }
    try:
        with open(stdout_path) as f:
            raw = f.read()
        # client may print progress lines before the JSON object; find the
        # outermost JSON object that contains "type"
        start = raw.find('{"type"')
        if start >= 0:
            depth = 0
            for i in range(start, len(raw)):
                if raw[i] == "{":
                    depth += 1
                elif raw[i] == "}":
                    depth -= 1
                    if depth == 0:
                        obj = json.loads(raw[start:i + 1])
                        r = obj.get("result", {}) or {}
                        out["persisted"] = str(r.get("persisted", "missing"))
                        out["result_id"] = r.get("id")
                        out["uuid"] = r.get("id")
                        s = obj.get("server", {}) or {}
                        out["server_ip"] = s.get("ip")
                        out["server_id"] = s.get("id")
                        dl = obj.get("download", {}) or {}
                        ul = obj.get("upload", {}) or {}
                        out["dl_bytes"] = dl.get("bytes")
                        out["ul_bytes"] = ul.get("bytes")
                        break
    except Exception as exc:  # noqa: BLE001
        out["parse_error"] = repr(exc)
    if exit_code != 0:
        try:
            with open(stderr_path) as f:
                out["stderr_tail"] = f.read()[-600:]
        except OSError:
            pass
    return out


def analyze(outdir, scenario, hosts, t0):
    """Aggregate mock attribution + relative-time connection timeline."""
    per_node = {}
    timeline = []
    total_dl = total_ul = 0
    for node in ("A1", "A2"):
        log = os.path.join(outdir, f"mock-{node}.jsonl")
        recs = read_mock_log(log)
        conns, dl, ul, udp, opens = 0, 0, 0, 0, []
        for r in recs:
            ev = r.get("ev")
            if ev == "conn_open":
                conns += 1
                opens.append({"t_rel": round(r["t"] - t0, 3)})
                timeline.append({"t_rel": round(r["t"] - t0, 3),
                                 "node": node, "ev": "conn_open"})
            elif ev == "conn_close":
                dl += r.get("dl_bytes", 0)
                ul += r.get("ul_bytes", 0)
            elif ev == "udp_loss":
                udp += 1
        if conns or dl or ul:
            per_node[node] = {
                "addr": hosts[0] if node == "A1" else (hosts[1] if len(hosts) > 1 else None),
                "dl_bytes": dl, "ul_bytes": ul, "connections": conns,
                "udp_loss_events": udp, "conn_open_times": opens,
            }
            total_dl += dl
            total_ul += ul
    timeline.sort(key=lambda e: e["t_rel"])
    return {
        "label": scenario,
        "hosts": hosts,
        "per_node": per_node,
        "total_dl_bytes": total_dl,
        "total_ul_bytes": total_ul,
        "timeline": timeline,
    }


def run(args):
    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)

    # ---- pin verification (fail-closed) --------------------------------
    digest = sha256_file(args.bin)
    version = args.client_version
    if CLIENT_PINS.get(version) != digest:
        print(f"PIN MISMATCH: {version} sha256 {digest}")
        return 2
    print(f"[pin] {version} sha256 verified")
    if not args.ratify_aud44:
        print("refusing to launch: AUD-44 ratification flag missing (P1 option (a), 2026-12-25)")
        return 2

    hosts = SCENARIOS[args.scenario]
    hosts_path = os.path.join(outdir, "hosts.override")
    write_hosts(hosts_path, hosts)
    print(f"[hosts] {REGISTERED_HOST} -> {hosts}")

    lab = Lab(outdir)
    try:
        # start the mock on every loopback member of the host set
        if hosts[0] == MOCK_ADDR:
            lab.start_mock("A1", MOCK_ADDR)
        if len(hosts) > 1 and hosts[1] == MOCK_ADDR:
            lab.start_mock("A2", MOCK_ADDR)
        if not lab.procs:
            print("no mock needed for this scenario (X4a-2: both blackhole)")
        time.sleep(0.3)

        # ---- private HOME (license acceptance isolation) ----------------
        home = os.path.join(outdir, "home")
        os.makedirs(home, exist_ok=True)

        # ---- launch -------------------------------------------------------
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
        t0 = time.time()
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
        elapsed = time.time() - t0
        print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")

        # let attribution flush
        time.sleep(0.8)

        # ---- analysis ----------------------------------------------------
        summary = analyze(outdir, args.scenario, hosts, t0)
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
                          ("label", "hosts", "per_node", "total_dl_bytes",
                           "total_ul_bytes", "client")}, indent=1))
        return 0
    finally:
        lab.stop_all()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--scenario", required=True,
                    choices=sorted(SCENARIOS.keys()))
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--bin", required=True,
                    help="path to the official CLI binary (sha256-pinned)")
    ap.add_argument("--client-version", default="1.3.0.102")
    ap.add_argument("--ratify-aud44", action="store_true",
                    help="explicit operator ratification flag (recorded in the "
                         "V45 operator addendum, P1 option (a))")
    ap.add_argument("--timeout", type=int, default=150)
    args = ap.parse_args()
    sys.exit(run(args))


if __name__ == "__main__":
    main()
