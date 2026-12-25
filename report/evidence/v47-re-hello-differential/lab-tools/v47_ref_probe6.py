#!/usr/bin/env python3
"""v47_ref_probe6.py — E6: reference case-sensitivity of the loss registry.

The official clients send `HI <UUID>` with an UPPERCASE uuid (1.2.0.84
2-arg; 1.3.0.102 3-arg — E1 wire evidence) while the UDP LOSS datagrams
carry the SAME uuid in lowercase (E1/P-run evidence). Production packet
loss works, so the reference must bridge the case somewhere — or drop it.

  N1  2-arg HI UPPERCASE + INITPLOSS + persistent-UDP (init 4-field,
      loaded 5-field, LOWERCASE uuid) -> RECV? PLOSS counts?
  N2  2-arg HI lowercase + same lowercase (control, expected working)
  N3  3-arg HI JWT UPPERCASE + INITPLOSS + UDP UPPERCASE (same case,
      immediate — before any async validation could retract)
  N4  2-arg HI UPPERCASE + INITPLOSS + PLOSS with the UPPERCASE key on a
      fresh connection (does the uppercase-announced session survive as
      the PLOSS key?)

Warm daemon, generous timeouts, byte-exact recording.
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


def udp_flow(c, port, su, wire_case):
    us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    us.settimeout(1.2)
    recs = []
    wu = su.upper() if wire_case == "upper" else su
    us.sendto(f"LOSS 100 0 {wu}\n".encode(), ("127.0.0.1", port))
    try:
        d, _ = us.recvfrom(4096)
        recs.append({"step": "udp_init", "reply_repr": repr(d[:200])})
    except socket.timeout:
        recs.append({"step": "udp_init", "reply_repr": "<NO-REPLY>"})
    for seq in (1, 2):
        us.sendto(f"LOSS 150 {seq} {wu} 300\n".encode(), ("127.0.0.1", port))
        try:
            d, _ = us.recvfrom(4096)
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": repr(d[:200])})
        except socket.timeout:
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": "<NO-REPLY>"})
    us.close()
    return recs


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18088)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True)
    ap.add_argument("--label", default="ref-n")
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
    try:
        # N1: 2-arg HI UPPERCASE + UDP lowercase
        su = str(uuid_mod.uuid4())
        c = LiveConn(args.port)
        c.send("HI_2arg_upper", f"HI {su.upper()}\n".encode(), timeout=20.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=20.0)
        recs = udp_flow(c, args.port, su, "lower")
        c.send("PLOSS_live", b"PLOSS\n", timeout=20.0)
        c.close()
        results["N1_hi2UPPER_udp_lower"] = c.steps + recs

        # N2: 2-arg HI lowercase + UDP lowercase (control)
        su = str(uuid_mod.uuid4())
        c = LiveConn(args.port)
        c.send("HI_2arg_lower", f"HI {su}\n".encode(), timeout=20.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=20.0)
        recs = udp_flow(c, args.port, su, "lower")
        c.send("PLOSS_live", b"PLOSS\n", timeout=20.0)
        c.close()
        results["N2_hi2lower_udp_lower"] = c.steps + recs

        # N3: 3-arg HI JWT UPPERCASE + UDP UPPERCASE (immediate)
        su = str(uuid_mod.uuid4())
        c = LiveConn(args.port)
        c.send("HI_jwt_upper", f"HI {su.upper()} {fresh_jwt}\n".encode(),
               timeout=20.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=20.0)
        recs = udp_flow(c, args.port, su, "upper")
        c.send("PLOSS_live", b"PLOSS\n", timeout=20.0)
        c.close()
        results["N3_hi3jwtUPPER_udpUPPER"] = c.steps + recs

        # N4: uppercase-announced session as PLOSS key on a fresh connection
        su = str(uuid_mod.uuid4())
        c = LiveConn(args.port)
        c.send("HI_2arg_upper", f"HI {su.upper()}\n".encode(), timeout=20.0)
        c.send("INITPLOSS", b"INITPLOSS\n", timeout=20.0)
        c.send("PLOSS_upper_key", b"PLOSS\n", timeout=20.0)
        c.close()
        c = LiveConn(args.port)
        c.send("HI_2arg_upper_again", f"HI {su.upper()}\n".encode(),
               timeout=20.0)
        c.send("INITPLOSS2", b"INITPLOSS\n", timeout=20.0)
        c.send("PLOSS_upper_key2", b"PLOSS\n", timeout=20.0)
        c.close()
        results["N4_upper_key_ploss"] = c.steps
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
        "cases": results,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe6.json")
    with open(out_json, "w") as f:
        json.dump(out, f, indent=1)
    for name, steps in results.items():
        print("=" * 6, name)
        for s in steps:
            print(f"  {s['step']:<22} {s.get('status',''):<7} {s.get('reply_repr','')[:52]}")
    print("[out]", out_json)


if __name__ == "__main__":
    main()
