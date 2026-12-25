#!/usr/bin/env python3
"""v47_ref_probe5.py — E5: DEFINITIVE session-registration probe for the
3-arg client-auth hello on the pinned reference OoklaServer 2.11.5.2.

Design (single fresh daemon, single fresh real JWT, generous timeouts,
time-series INITPLOSS checks):

  M1  one connection: `HI <UUID> <realJWT>` (timeout 40 s), then at
      t = 0, +5, +10, +15, +20, +25 s: INITPLOSS + PING (records the
      session-registration state across the async-validation window)
  M2  second connection, SAME session uuid, 2-arg HI + INITPLOSS + PLOSS
      (cross-connection session persistence)
  M3  third connection: catalog-faithful UDP loss flow (persistent UDP
      socket, 4-field init datagram, 5-field loaded) anchored by the
      3-arg JWT hello -> RECV replies? PLOSS counts?
  M4  2-arg control on the same daemon (unaffected baseline)
  M5  the daemon log is preserved; every reply byte-exact with t_ms.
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


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18086)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True)
    ap.add_argument("--label", default="ref-m")
    args = ap.parse_args()

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)
    with open(args.fresh_jwt) as f:
        fresh_jwt = f.read().strip()

    run_dir = os.path.join(outdir, f"{args.label}-run")
    if os.path.exists(run_dir):
        shutil.rmtree(run_dir)
    os.makedirs(run_dir)
    local_bin = os.path.join(run_dir, "OoklaServer")
    shutil.copy2(args.ref_bin, local_bin)
    os.chmod(local_bin, 0o755)
    props = (f"OoklaServer.tcpPorts = {args.port}\n"
             f"OoklaServer.udpPorts = {args.port}\n"
             "OoklaServer.openFirewall = false\n"
             "OoklaServer.maxConnections = 100\n"
             "OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id\n"
             "OoklaServer.enableAutoUpdate = false\n")
    with open(os.path.join(run_dir, "OoklaServer.properties"), "w") as f:
        f.write(props)
    log = open(os.path.join(run_dir, "daemon.log"), "w")
    proc = subprocess.Popen([local_bin], cwd=run_dir, stdout=log,
                             stderr=subprocess.STDOUT)
    for _ in range(40):
        try:
            s = socket.create_connection(("127.0.0.1", args.port), timeout=0.5)
            s.close()
            break
        except OSError:
            time.sleep(0.4)
    print(f"[ref] listening on {args.port}")

    results = {}
    su = str(uuid_mod.uuid4())
    SU = su.upper()

    try:
        # ---- M1: 3-arg hello + INITPLOSS time series ----
        c = LiveConn(args.port)
        t0 = time.time()
        c.send("HI_jwt", f"HI {SU} {fresh_jwt}\n".encode(), timeout=40.0)
        hellos = [dict(c.steps[-1], t_rel=round(time.time() - t0, 2))]
        m1 = []
        for k, delay in enumerate([0, 5, 10, 15, 20, 25]):
            now = time.time() - t0
            if now < delay:
                time.sleep(delay - now)
            r1 = c.send(f"INITPLOSS_{k}", b"INITPLOSS\n", timeout=30.0)
            r1["t_rel"] = round(time.time() - t0, 2)
            r2 = c.send(f"PING_{k}", b"PING 1\n", timeout=10.0)
            r2["t_rel"] = round(time.time() - t0, 2)
            m1 += [r1, r2]
        c.close()
        results["M1_3arg_series"] = hellos + m1

        # ---- M2: second connection, same uuid, 2-arg HI ----
        c = LiveConn(args.port)
        c.send("HI_2arg_same_session", f"HI {su}\n".encode(), timeout=10.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=10.0)
        c.send("PLOSS", b"PLOSS\n", timeout=10.0)
        c.close()
        results["M2_2arg_followup"] = c.steps

        # ---- M3: catalog-faithful UDP flow anchored by 3-arg JWT ----
        c = LiveConn(args.port)
        c.send("HI_jwt", f"HI {SU} {fresh_jwt}\n".encode(), timeout=40.0)
        c.send("GETIP", b"GETIP\n", timeout=10.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=10.0)
        us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        us.settimeout(1.2)
        recs = []
        us.sendto(f"LOSS 100 0 {su}\n".encode(), ("127.0.0.1", args.port))
        try:
            d, _ = us.recvfrom(4096)
            recs.append({"step": "udp_init", "reply_repr": repr(d[:200])})
        except socket.timeout:
            recs.append({"step": "udp_init", "reply_repr": "<NO-REPLY>"})
        for seq in (1, 2, 3):
            us.sendto(f"LOSS 150 {seq} {su} 300\n".encode(),
                      ("127.0.0.1", args.port))
            try:
                d, _ = us.recvfrom(4096)
                recs.append({"step": f"udp_loaded_{seq}",
                             "reply_repr": repr(d[:200])})
            except socket.timeout:
                recs.append({"step": f"udp_loaded_{seq}",
                             "reply_repr": "<NO-REPLY>"})
        us.close()
        c.send("PLOSS_live", b"PLOSS\n", timeout=10.0)
        c.close()
        results["M3_udp_3arg_anchor"] = c.steps + recs

        # ---- M4: 2-arg baseline on the same daemon ----
        c = LiveConn(args.port)
        c.send("HI_2arg", f"HI {str(uuid_mod.uuid4())}\n".encode(),
               timeout=10.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=10.0)
        c.send("PLOSS", b"PLOSS\n", timeout=10.0)
        c.close()
        results["M4_2arg_baseline"] = c.steps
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

    out = {
        "label": args.label,
        "binary_sha256": sha256_file(args.ref_bin),
        "pinned_reference": sha256_file(args.ref_bin) == REF_SHA256,
        "session_uuid": su,
        "cases": results,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe5.json")
    with open(out_json, "w") as f:
        json.dump(out, f, indent=1)
    for name, steps in results.items():
        print("=" * 6, name)
        for s in steps:
            print(f"  t={s.get('t_rel','-')!s:>6} t_ms={s.get('t_ms','-')!s:>8} "
                  f"{s['step']:<22} {s.get('status',''):<7} "
                  f"{s.get('reply_repr','')[:46]}")
    print("[out]", out_json)


if __name__ == "__main__":
    main()
