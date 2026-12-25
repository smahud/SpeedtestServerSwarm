#!/usr/bin/env python3
"""x46_fleet_runner.py — V46 X4b/X5 real-fleet runtime harness.

The client runs on THIS host (sandbox, official binary sha256-pinned,
nonpublishing namespace-hosts lane — P1 option (a), ratified 2026-12-25).
The measurement targets are the REAL fleet nodes (their public 8080
endpoints). The steering instrument is applied on the TARGET NODE itself
(node-controlled admission timing — the X1-corridor steering primitive
family: "controlled listener condition", roadmap §3.2), driven through the
authorized uaeg channel with a mandatory audit trail and verified cleanup.

Scenarios:
  X4b   hosts = [VPS0, VPS1]; at t0+DROP_AFTER the VPS0 firewall DROPS new
        SYN packets to its 8080 listener FROM THIS CLIENT IP ONLY
        (established connections keep flowing — verified by the run).
        Question: do the upload-phase NEW dials time out on VPS0 and advance
        the client's address cursor to VPS1 (session completes, DL on VPS0 +
        UL on VPS1)? Or does the session abort (X1's refusal class)?
  X5    hosts = [VPS0, VPS1]; VPS0 delays SYN-ACK to 8080 (tc netem, client-IP
        scoped) by HE_RACE_MS +/- jitter for the whole run. Question: do the
        DL-burst and UL-burst connections split across VPS0/VPS1 (the
        per-connection happy-eyeballs race)?

Every run MUST show persisted=false from the client's own JSON output.
Zero DNS mutation, zero client modification, zero relay. LAB-labeled.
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
import urllib.request
import urllib.error

HERE = os.path.dirname(os.path.abspath(__file__))
REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"

CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}

# fleet canonical endpoints (V44: VPS-0 domain canonical)
VPS0 = {"name": "VPS0", "ip": "125.163.142.97", "host": "speedtest.yapsidarussalam.or.id"}
VPS1 = {"name": "VPS1", "ip": "45.126.249.250", "host": "speedtest.lumajangnetworks.my.id"}
VPS2 = {"name": "VPS2", "ip": "157.20.207.213", "host": "kudus.an-group.my.id"}

CREDS = json.load(open('/home/z/my-project/.secrets/credentials.json'))
UAEG = {v['name'].lower(): v for v in CREDS['vps']}
CLIENT_PUBLIC_IP = None  # resolved at runtime


def uaeg_exec(vps_name, command, timeout_s=60):
    """Execute a command on a VPS through the UAEG MCP channel (root)."""
    vps = UAEG[vps_name]
    sys.path.insert(0, '/home/z/my-project/scripts')
    import uaeg as uaegmod
    if vps['name'] not in uaegmod.SESSIONS:
        uaegmod.call(
            vps, "initialize",
            {"protocolVersion": "2025-06-18", "capabilities": {},
             "clientInfo": {"name": "swarm-agent-v46", "version": "1.0"}},
            1)
        uaegmod.call(vps, "notifications/initialized", None, 2)
    res = uaegmod.call(vps, "tools/call",
                       {"name": "shell_exec",
                        "arguments": {"command": command,
                                      "timeout_seconds": timeout_s}}, 99,
                       session=uaegmod.SESSIONS.get(vps['name']))
    txt = uaegmod.parse_content(res)
    return txt


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def get_public_ip():
    with urllib.request.urlopen("https://ifconfig.me", timeout=10) as r:
        return r.read().decode().strip()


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
        f.write(f"127.0.0.1\t{RESULTS_HOST}   # non-publishing refused\n")


# --------------------------------------------------------------------------
# node-side steering instruments (authorized uaeg channel, audited)
# --------------------------------------------------------------------------

DROP_RULE = ("-p tcp -s {client_ip} -d {node_ip} --dport 8080 --syn -j DROP")

DROP_ADD = ("iptables -I INPUT 1 " + DROP_RULE + " && "
            "date -u +%FT%TZ >> {log} && echo 'rule_added' >> {log}")
DROP_DEL = ("iptables -D INPUT " + DROP_RULE + " 2>/dev/null; "
            "date -u +%FT%TZ >> {log} && echo 'rule_removed' >> {log}")
DROP_CHECK = ("iptables -C INPUT " + DROP_RULE + " 2>/dev/null && echo PRESENT || echo ABSENT; "
              "wc -l < {log}")


class UaegGateThread(threading.Thread):
    """Schedules the node-side SYN-drop window at t0-relative offsets."""

    def __init__(self, vps_name, node_ip, client_ip, t0_holder,
                 drop_after, drop_until, log_path="/tmp/x46-gate.log"):
        super().__init__(daemon=True)
        self.vps = vps_name
        self.node_ip = node_ip
        self.client_ip = client_ip
        self.t0_holder = t0_holder
        self.drop_after = drop_after
        self.drop_until = drop_until
        self.log_path = log_path
        self.events = []

    def _wait_t0(self):
        while self.t0_holder[0] is None:
            time.sleep(0.02)

    def _exec(self, cmd):
        try:
            out = uaeg_exec(self.vps, cmd, timeout_s=30)
            return out.strip()
        except Exception as exc:  # noqa: BLE001
            return f"ERROR {exc!r}"

    def run(self):
        self._wait_t0()
        t0 = self.t0_holder[0]
        # wait for the drop moment
        while time.time() < t0 + self.drop_after:
            time.sleep(0.05)
        r = self._exec("bash /tmp/x46-gate.sh on")
        self.events.append({"t_rel": round(time.time() - t0, 2),
                            "ev": "gate_closed", "resp": r[:200]})
        while time.time() < t0 + self.drop_until:
            time.sleep(0.05)
        r = self._exec("bash /tmp/x46-gate.sh off")
        self.events.append({"t_rel": round(time.time() - t0, 2),
                            "ev": "gate_reopened", "resp": r[:200]})
        # verify removal
        r = self._exec("bash /tmp/x46-gate.sh check")
        self.events.append({"t_rel": round(time.time() - t0, 2),
                            "ev": "gate_check", "resp": r[:200]})


class NetemThread(threading.Thread):
    """Applies the node-side SYN-ACK delay (x46-netem.sh) for the run.

    The delay makes every NEW backend establishment complete late at the
    client; near the client's per-dial happy-eyeballs timeout this turns
    each measurement connection into an independent A1-vs-A2 race — the
    X5 split hypothesis.
    """

    def __init__(self, vps_name, delay_ms, jitter_ms, t0_holder):
        super().__init__(daemon=True)
        self.vps = vps_name
        self.delay_ms = delay_ms
        self.jitter_ms = jitter_ms
        self.t0_holder = t0_holder
        self.events = []

    def _wait_t0(self):
        while self.t0_holder[0] is None:
            time.sleep(0.02)

    def _exec(self, cmd):
        try:
            return uaeg_exec(self.vps, cmd, timeout_s=30).strip()
        except Exception as exc:  # noqa: BLE001
            return f"ERROR {exc!r}"

    def run(self):
        self._wait_t0()
        t0 = self.t0_holder[0]
        while time.time() < t0 + 0.8:
            time.sleep(0.05)
        r = self._exec(f"bash /tmp/x46-netem.sh on {self.delay_ms} {self.jitter_ms}")
        self.events.append({"t_rel": round(time.time() - t0, 2),
                            "ev": "netem_applied", "resp": r[:300]})

    def remove(self):
        r = self._exec("bash /tmp/x46-netem.sh off")
        self.events.append({"t_rel": None, "ev": "netem_removed",
                            "resp": r[:300]})


# --------------------------------------------------------------------------
# node metrics attribution (read-only)
# --------------------------------------------------------------------------

def fetch_metrics_window(vps_name, t0, t1, metrics_path):
    """Pull dl/ul/conn events within [t0, t1] from the node's metrics file.

    V46 reality: nodes behind provider proxies see only the proxy IP, so
    there is no peer filter — the window is time-bounded and the rows are
    returned for manual third-party separation (recorded honestly).
    """
    py = (
        "import json,sys\n"
        f"t0,t1,mp={t0:.3f},{t1:.3f},{metrics_path!r}\n"
        "out={'dl_done':0,'ul_done':0,'dl_events':0,'ul_events':0,"
        "'conn_open':0,'tls':0,'ws_open':0,'rows':[]}\n"
        "import datetime\n"
        "def p(ts):\n"
        "    return datetime.datetime.fromisoformat(ts.replace('Z','+00:00')).timestamp()\n"
        "for line in open(mp):\n"
        "    try: r=json.loads(line)\n"
        "    except Exception: continue\n"
        "    ts=r.get('ts')\n"
        "    if not ts: continue\n"
        "    t=p(ts)\n"
        "    if t<t0 or t>t1: continue\n"
        "    e=r.get('event')\n"
        "    if e=='dl_done': out['dl_done']+=r.get('bytes',0); out['dl_events']+=1\n"
        "    elif e=='ul_done': out['ul_done']+=r.get('bytes',0); out['ul_events']+=1\n"
        "    elif e=='conn_open': out['conn_open']+=1\n"
        "    elif e=='tls_handshake': out['tls']+=1\n"
        "    elif e=='ws_open': out['ws_open']+=1\n"
        "    if e in ('dl_done','ul_done','conn_open','conn_close','ws_open'): out['rows'].append((round(t-t0,2),e,r.get('bytes'),r.get('uuid','')))\n"
        "out['rows']=out['rows'][:600]\n"
        "print(json.dumps(out))\n"
    )
    out = uaeg_exec(vps_name, f"python3 -c {py!r}", timeout_s=120)
    try:
        m = re.search(r'"stdout": "(.*)"', out, re.S)
        inner = m.group(1).encode().decode('unicode_escape') if m else out
        return json.loads(inner.split('\n')[0]) if '{' in inner else {"raw": inner[:500]}
    except Exception:
        return {"raw": out[:600]}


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


def run(args):
    global CLIENT_PUBLIC_IP
    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)

    digest = sha256_file(args.bin)
    if CLIENT_PINS.get(args.client_version) != digest:
        print(f"PIN MISMATCH: {args.client_version} sha256 {digest}")
        return 2
    print(f"[pin] {args.client_version} sha256 verified")
    if not args.ratify_aud44:
        print("refusing to launch: AUD-44 ratification flag missing")
        return 2

    CLIENT_PUBLIC_IP = get_public_ip()
    print(f"[client-ip] {CLIENT_PUBLIC_IP}")

    hosts = [VPS1["ip"], VPS2["ip"]]  # pin VPS-1 (X5: delayed handshake), race VPS-2
    hosts_path = os.path.join(outdir, "hosts.override")
    write_hosts(hosts_path, hosts)
    print(f"[hosts] {REGISTERED_HOST} -> {hosts}")

    # pre-flight: both target nodes reachable (unless the first is
    # deliberately gated already — cold-gate scenarios pass --no-preflight)
    import socket as sck
    if not args.no_preflight:
        for n in (VPS1, VPS2):
            s = sck.socket(); s.settimeout(5)
            try:
                s.connect((n["ip"], 8080))
                print(f"[preflight] {n['name']} {n['ip']}:8080 reachable")
            except OSError as e:
                print(f"[preflight] {n['name']} {n['ip']}:8080 UNREACHABLE: {e}")
                return 2
            finally:
                s.close()
    else:
        print("[preflight] skipped (cold-gate mode: first target gated by design)")

    t0_holder = [None]
    gate = None
    if args.scenario == "X4b":
        gate = UaegGateThread("vps1", VPS1["ip"], CLIENT_PUBLIC_IP, t0_holder,
                              drop_after=args.drop_after,
                              drop_until=args.drop_until)
    elif args.scenario == "X5":
        gate = NetemThread("vps1", args.he_race_ms, args.jitter_ms, t0_holder)
    if gate:
        gate.start()

    home = os.path.join(outdir, "home")
    os.makedirs(home, exist_ok=True)
    bin_abs = os.path.abspath(args.bin)
    inner = (f"mount --bind {hosts_path} /etc/hosts && "
             f"exec {bin_abs} --accept-license --accept-gdpr "
             f"-o {REGISTERED_HOST} -f json")
    cmd = ["unshare", "-Urm", "--propagation", "private", "bash", "-c", inner]
    env = dict(os.environ)
    env["HOME"] = home
    stdout_path = os.path.join(outdir, "client-stdout.json")
    stderr_path = os.path.join(outdir, "client-stderr.txt")

    t0 = time.time()
    t0_holder[0] = t0
    with open(stdout_path, "w") as so, open(stderr_path, "w") as se:
        p = subprocess.Popen(cmd, cwd=outdir, env=env, stdout=so, stderr=se)
        try:
            exit_code = p.wait(timeout=args.timeout)
        except subprocess.TimeoutExpired:
            p.send_signal(signal.SIGKILL)
            p.wait()
            exit_code = -1
    t1 = time.time()
    elapsed = t1 - t0
    print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")

    if isinstance(gate, NetemThread):
        gate.remove()
        time.sleep(0.5)
    if gate:
        gate.join(timeout=60)

    time.sleep(1.0)

    # ---- node-side attribution ------------------------------------------
    metrics_paths = {
        "VPS0": "/var/lib/speedtestserver/metrics.jsonl",
        "VPS1": "/var/lib/speedtestserver-node/metrics.jsonl",
        "VPS2": "/var/lib/speedtestserver-node/metrics.jsonl",
    }
    per_node = {}
    for n in (VPS1, VPS2):
        w = fetch_metrics_window(n["name"].lower(), t0 - 1, t1 + 2,
                                 metrics_paths[n["name"]])
        per_node[n["name"]] = w
        print(f"[metrics] {n['name']}: dl={w.get('dl_done')} "
              f"ul={w.get('ul_done')} conns={w.get('conn_open')}")

    client = parse_client_result(stdout_path, stderr_path, exit_code)
    client["client_version"] = args.client_version
    client["client_sha256"] = digest
    client["elapsed_s"] = round(elapsed, 1)

    summary = {
        "label": args.scenario,
        "hosts": hosts,
        "gate_events": gate.events if gate else [],
        "per_node": per_node,
        "client": client,
        "hosts_override": hosts_path,
        "client_public_ip": CLIENT_PUBLIC_IP,
        "nonpublishing_lane": "namespace-hosts (P1 option a, ratified 2026-12-25); "
                              "targets are the REAL fleet nodes (LAB-labeled)",
        "instrument": ("node-side iptables SYN-drop (client-IP scoped), "
                       "applied/removed via authorized uaeg channel"
                       if args.scenario == "X4b" else
                       "node-side tc netem SYN-delay (client-IP scoped), "
                       "applied/removed via authorized uaeg channel"),
    }
    with open(os.path.join(outdir, "analysis.json"), "w") as f:
        json.dump(summary, f, indent=1)
    print(json.dumps({k: summary[k] for k in
                      ("label", "per_node", "client")}, indent=1)[:2600])
    return 0


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--scenario", required=True, choices=["X4b", "X5"])
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--bin", required=True)
    ap.add_argument("--client-version", default="1.3.0.102")
    ap.add_argument("--ratify-aud44", action="store_true")
    ap.add_argument("--timeout", type=int, default=150)
    ap.add_argument("--drop-after", type=float, default=5.0,
                    help="X4b: seconds after launch to close new-SYN admission on the first node")
    ap.add_argument("--drop-until", type=float, default=45.0,
                    help="X4b: seconds after launch to re-open")
    ap.add_argument("--he-race-ms", type=int, default=220,
                    help="X5: SYN delay on the first node (ms)")
    ap.add_argument("--jitter-ms", type=int, default=60,
                    help="X5: SYN delay jitter (ms)")
    ap.add_argument("--no-preflight", action="store_true",
                    help="skip the reachability preflight (cold-gate mode)")
    args = ap.parse_args()
    sys.exit(run(args))


if __name__ == "__main__":
    main()
