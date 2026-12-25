#!/usr/bin/env python3
"""v47_ref_probe4.py — E4: reference async client-token validation model.

Hypothesis under test (from E2b vs E2c divergence):
  H-V47-A1: `HI <uuid> <JWT>` gets an immediate HELLO + session
  registration (shape gate), and the daemon validates the JWT
  ASYNCHRONOUSLY; while pending, the connection serves normally; once
  validation completes NEGATIVELY (this lab cannot fetch the Ookla
  verification key — same 401 class as the LE-cert failure), subsequent
  commands on that connection answer ERROR ("disallowed"), and later
  connections with the same form poison quickly (cached result).
  A 2-arg HI (no token) is unaffected.

Probe:
  L1  fresh daemon, fresh real JWT: 3-arg HI, then PING every 1 s for 25 s
      recording the reply transition (PONG -> ERROR) and its timing.
  L2  a second 3-arg connection 10 s later: where in the sequence does the
      poison begin?
  L3  2-arg control on the same warm daemon: unaffected?
  L4  3-arg connection with a REAL JWT on the denyInvalid=true instance:
      same transition + "Connection disallowed" log line.
  L5  garbage 3rd token: close/no-reply (control, T03).
"""
import argparse
import json
import os
import shutil
import signal
import socket
import subprocess
import sys
import time
import uuid as uuid_mod

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from v47_ref_probe2 import LiveConn, sha256_file, REF_SHA256


def longitudinal(port, hi_line, label, seconds=25, gap=1.0):
    su = str(uuid_mod.uuid4())
    c = LiveConn(port)
    recs = []
    t0 = time.time()
    c.send("HI", hi_line(su).encode(), timeout=20.0)
    i = 0
    while time.time() - t0 < seconds:
        i += 1
        r = c.send(f"PING_{i}", b"PING 1\n", timeout=20.0)
        r["t_rel"] = round(time.time() - t0, 2)
        recs.append(r)
        time.sleep(gap)
    c.close()
    return recs


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18084)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True)
    ap.add_argument("--label", default="ref-async")
    args = ap.parse_args()

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)
    with open(args.fresh_jwt) as f:
        fresh_jwt = f.read().strip()

    def start_instance(port, extra_props=""):
        run_dir = os.path.join(outdir, f"{args.label}-{port}-run")
        if os.path.exists(run_dir):
            shutil.rmtree(run_dir)
        os.makedirs(run_dir)
        local_bin = os.path.join(run_dir, "OoklaServer")
        shutil.copy2(args.ref_bin, local_bin)
        os.chmod(local_bin, 0o755)
        props = (f"OoklaServer.tcpPorts = {port}\n"
                 f"OoklaServer.udpPorts = {port}\n"
                 "OoklaServer.openFirewall = false\n"
                 "OoklaServer.maxConnections = 100\n"
                 "OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id\n"
                 "OoklaServer.enableAutoUpdate = false\n") + extra_props
        with open(os.path.join(run_dir, "OoklaServer.properties"), "w") as f:
            f.write(props)
        log = open(os.path.join(run_dir, "daemon.log"), "w")
        proc = subprocess.Popen([local_bin], cwd=run_dir, stdout=log,
                                 stderr=subprocess.STDOUT)
        for _ in range(40):
            try:
                s = socket.create_connection(("127.0.0.1", port), timeout=0.5)
                s.close()
                return proc, log, run_dir
            except OSError:
                time.sleep(0.4)
        log.close()
        proc.kill()
        raise RuntimeError(f"instance on {port} did not listen")

    results = {}

    # ---- default instance ----
    proc, log, run_dir = start_instance(args.port)
    print(f"[ref] default instance on {args.port}")
    try:
        results["L1_first_3arg_longitudinal"] = longitudinal(
            args.port, lambda su: f"HI {su.upper()} {fresh_jwt}",
            "L1", seconds=25)
        time.sleep(2)
        results["L2_second_3arg"] = longitudinal(
            args.port, lambda su: f"HI {su.upper()} {fresh_jwt}",
            "L2", seconds=12)
        results["L3_2arg_control"] = longitudinal(
            args.port, lambda su: f"HI {su}", "L3", seconds=8)
        # L5 garbage control
        su = str(uuid_mod.uuid4())
        c = LiveConn(args.port)
        c.send("HI_garbage", f"HI {su.upper()} garbage\n".encode(), timeout=4.0)
        c.send("PING_if_alive", b"PING 1\n", timeout=2.0)
        c.close()
        results["L5_garbage_control"] = c.steps
    finally:
        time.sleep(0.5)
        proc.terminate()
        try:
            proc.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc.kill()
        log.close()
        time.sleep(1)
        subprocess.run(["pkill", "-9", "-f", "OoklaServer"])

    # ---- denyInvalid=true instance ----
    port2 = args.port + 1
    proc2, log2, run_dir2 = start_instance(
        port2, "OoklaServer.clientAuthToken.denyInvalid = true\n")
    print(f"[ref] denyInvalid instance on {port2}")
    try:
        results["L4_deny_3arg_longitudinal"] = longitudinal(
            port2, lambda su: f"HI {su.upper()} {fresh_jwt}",
            "L4", seconds=20)
    finally:
        time.sleep(0.5)
        proc2.terminate()
        try:
            proc2.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc2.kill()
        log2.close()
        time.sleep(1)
        subprocess.run(["pkill", "-9", "-f", "OoklaServer"])

    out = {
        "label": args.label,
        "binary_sha256": sha256_file(args.ref_bin),
        "pinned_reference": sha256_file(args.ref_bin) == REF_SHA256,
        "cases": results,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe4.json")
    with open(out_json, "w") as f:
        json.dump(out, f, indent=1)
    for name, steps in results.items():
        print("=" * 6, name)
        if isinstance(steps, list) and steps and "t_rel" in steps[0]:
            prev = None
            for s in steps:
                mark = ""
                cur = s["reply_repr"][:9]
                if prev is not None and cur != prev:
                    mark = "  <<< TRANSITION"
                print(f"  t={s['t_rel']:>6}  {s['step']:<12} {s.get('status',''):<7} {s['reply_repr'][:40]}{mark}")
                prev = cur
        else:
            for s in steps:
                print(f"  {s['step']:<18} {s.get('status',''):<7} {s.get('reply_repr','')[:40]}")
    print("[out]", out_json)


if __name__ == "__main__":
    main()
