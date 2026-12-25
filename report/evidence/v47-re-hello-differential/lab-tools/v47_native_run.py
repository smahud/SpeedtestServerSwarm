#!/usr/bin/env python3
"""v47_native_run.py — E8: official client against the PATCHED NATIVE daemon
(end-to-end attribution proof for the V47 3-token-hello session fix).

Lane (P1 option (a), ratified 2026-12-25): unmodified sha256-pinned
official CLI, live config over the real internet, private namespace-hosts
override pointing the registered hostname at the local patched daemon
(127.0.0.2:8080), results.speedtest.net refused at loopback
(nonpublishing; persisted=false verified from the client's own JSON).

Proof targets:
  - EXIT=0 session completion on the patched daemon
  - metrics.jsonl payload events (dl_done/ul_done/dl_interrupted/
    ul_interrupted) carry the announced session UUID (== client result id,
    uppercase) — the V46-09 TCP-path attribution gap CLOSED
  - byte reconciliation: server-side payload bytes vs client totals
"""
import argparse
import hashlib
import json
import os
import signal
import socket
import subprocess
import sys
import time

REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"

CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def start_native(daemon, outdir):
    run_dir = os.path.join(outdir, "native-run")
    os.makedirs(run_dir, exist_ok=True)
    props = os.path.join(run_dir, "OoklaServer.properties")
    with open(props, "w") as f:
        f.write("OoklaServer.tcpPorts = 8080\n"
                "OoklaServer.udpPorts = 8080\n"
                "OoklaServer.httpPorts = 8080\n"
                "OoklaServer.allowedDomains = *.speedtest.net, *.ookla.com\n")
    metrics = os.path.join(run_dir, "metrics.jsonl")
    env = dict(os.environ)
    env["SPEEDTESTSERVER_METRICS"] = metrics
    log = open(os.path.join(run_dir, "daemon.log"), "w")
    p = subprocess.Popen([os.path.abspath(daemon), "-config", props, "-state", run_dir],
                         cwd=run_dir, env=env, stdout=log,
                         stderr=subprocess.STDOUT)
    deadline = time.time() + 15
    while time.time() < deadline:
        try:
            s = socket.create_connection(("127.0.0.2", 8080), timeout=0.5)
            s.close()
            return p, log, metrics, run_dir
        except OSError:
            time.sleep(0.2)
    raise RuntimeError("patched native daemon did not listen on 127.0.0.2:8080")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--daemon", required=True)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--ratify-aud44", action="store_true")
    ap.add_argument("--timeout", type=int, default=180)
    args = ap.parse_args()

    if not args.ratify_aud44:
        print("REFUSING: --ratify-aud44 not given (AUD-36/44 discipline).")
        return 2
    digest = sha256_file(args.bin)
    version = next((v for v, pin in CLIENT_PINS.items() if digest == pin), None)
    if version is None:
        print(f"REFUSING: binary sha256 {digest} matches NO pinned client.")
        return 2
    print(f"[pin] {version} ({digest[:16]}...) OK")

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)
    proc, log, metrics, run_dir = start_native(args.daemon, outdir)

    hosts_path = os.path.join(outdir, "hosts.override")
    with open(hosts_path, "w") as f:
        f.write("127.0.0.1\tlocalhost\n")
        f.write("::1\tlocalhost ip6-localhost ip6-loopback\n")
        f.write("fe00::0\tip6-localnet\n")
        f.write("fe00::0\tip6-mcastprefix\n")
        f.write("fe00::1\tip6-allnodes\n")
        f.write("fe00::2\tip6-allrouters\n")
        f.write(f"127.0.0.2\t{REGISTERED_HOST}\n")
        f.write(f"127.0.0.1\t{RESULTS_HOST}   # non-publishing refused\n")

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
    with open(stdout_path, "w") as so, open(stderr_path, "w") as se:
        p = subprocess.Popen(cmd, cwd=outdir, env=env, stdout=so, stderr=se)
        try:
            exit_code = p.wait(timeout=args.timeout)
        except subprocess.TimeoutExpired:
            p.send_signal(signal.SIGKILL)
            p.wait()
            exit_code = -1
    elapsed = time.time() - t0
    print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")

    time.sleep(1.0)
    try:
        proc.send_signal(signal.SIGKILL)
        proc.wait(timeout=5)
    except Exception:
        pass
    log.close()

    # ---- client result parse ----
    result = {}
    try:
        with open(stdout_path) as f:
            for line in f:
                line = line.strip()
                if line.startswith("{"):
                    try:
                        d = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    if d.get("type") == "result":
                        result = d
    except FileNotFoundError:
        pass
    result_id = (result.get("result", {}) or {}).get("id")
    persisted = (result.get("result", {}) or {}).get("persisted")
    dl_bytes = (result.get("download", {}) or {}).get("bytes")
    ul_bytes = (result.get("upload", {}) or {}).get("bytes")

    # ---- server-side metrics analysis ----
    events = []
    try:
        with open(metrics) as f:
            for line in f:
                line = line.strip()
                if line.startswith("{"):
                    try:
                        events.append(json.loads(line))
                    except json.JSONDecodeError:
                        pass
    except FileNotFoundError:
        pass

    def canon(u):
        return (u or "").lower()

    per_uuid = {}
    unattributed_payload = 0
    for e in events:
        ev = e.get("event")
        u = canon(e.get("uuid"))
        if ev in ("dl_done", "ul_done", "dl_interrupted", "ul_interrupted"):
            if not u:
                unattributed_payload += e.get("bytes", 0)
                continue
            d = per_uuid.setdefault(u, {"dl_done": 0, "ul_done": 0,
                                        "dl_interrupted": 0, "ul_interrupted": 0,
                                        "udp_loss": 0, "events": 0})
            d["events"] += 1
            d[ev] += e.get("bytes", 0)
        elif ev == "udp_loss":
            uu = canon(e.get("uuid"))
            if uu:
                d = per_uuid.setdefault(uu, {"dl_done": 0, "ul_done": 0,
                                             "dl_interrupted": 0,
                                             "ul_interrupted": 0,
                                             "udp_loss": 0, "events": 0})
                d["udp_loss"] += 1

    session_uuid = canon(result_id)
    sd = per_uuid.get(session_uuid, {})
    attributed = {
        "dl_total": sd.get("dl_done", 0) + sd.get("dl_interrupted", 0),
        "ul_total": sd.get("ul_done", 0) + sd.get("ul_interrupted", 0),
        "events": sd.get("events", 0),
        "udp_loss": sd.get("udp_loss", 0),
    }
    unattributed_tcp = sum(
        e.get("bytes", 0) for e in events
        if e.get("event") in ("dl_done", "ul_done", "dl_interrupted",
                              "ul_interrupted") and not canon(e.get("uuid")))

    analysis = {
        "label": "v47-patched-native-attribution",
        "client_version": version,
        "client_sha256": digest,
        "client": {
            "exit_code": exit_code,
            "elapsed_s": round(elapsed, 1),
            "persisted": persisted,
            "result_id": result_id,
            "dl_bytes": dl_bytes,
            "ul_bytes": ul_bytes,
            "server_ip": (result.get("server", {}) or {}).get("ip"),
        },
        "server_side": {
            "window_events": len(events),
            "sessions_seen": sorted(per_uuid.keys()),
            "attributed_to_session": attributed,
            "unattributed_payload_bytes_tcp": unattributed_tcp,
        },
        "verdict": {
            "session_uuid_on_tcp_payload": session_uuid in per_uuid,
            "tcp_attribution_closed": (
                session_uuid in per_uuid and unattributed_tcp == 0),
            "persisted_false": persisted is False,
        },
    }
    with open(os.path.join(outdir, "analysis.json"), "w") as f:
        json.dump(analysis, f, indent=1)
    print(json.dumps(analysis["verdict"], indent=1))
    print(json.dumps(analysis["server_side"], indent=1)[:900])
    return 0


if __name__ == "__main__":
    sys.exit(main())
