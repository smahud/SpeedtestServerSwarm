#!/usr/bin/env python3
"""v47_ref_probe3.py — E2c: reference case-matrix + catalog-faithful UDP
+ denyInvalid variants (MASTER PROMPT V47 PART 4.3, Dimension 7 phase 3).

Open questions from E2b (evidence/E2b-ref-liveanchor):
  Q1  Why was same-IP UDP not counted while 127.0.0.5 was? Case matrix:
      D1 2-arg HI lower + UDP lower (same IP)   -> counted?
      D2 2-arg HI UPPER + UDP lower (same IP)   -> counted?
      D3 2-arg HI lower + UDP lower (127.0.0.5) -> counted? [CU repeat]
      D4 2-arg HI UPPER + UDP UPPER (same IP)   -> counted?
      D5 3-arg HI JWT UPPER + UDP UPPER same IP -> counted?
      D6 3-arg HI JWT UPPER + UDP lower same IP -> counted? [C3L repeat]
      D7 3-arg HI JWT lower    + UDP lower same IP
  Q2  Catalog-faithful UDP flow (V40 S04->S05): persistent UDP socket,
      4-field init datagram first, then 5-field loaded from the SAME
      socket while the TCP anchor is alive -> RECV?
  Q3  denyInvalid=true (production config value): does a fake-signature
      or expired JWT get DENIED (close) while a real fresh JWT passes?
      (Runs as a separate daemon instance with the property set.)
"""
import argparse
import base64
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
from v47_ref_probe2 import LiveConn, jwt_tamper_sig, sha256_file, REF_SHA256


def case_matrix(port, fresh_jwt):
    res = {}
    def d_case(name, hi_line, udp_uuid, src_ip=None):
        su = str(uuid_mod.uuid4())
        c = LiveConn(port)
        c.send("HI", hi_line(su).encode())
        c.send("INITPLOSS", b"INITPLOSS\n")
        c.udp_from("udp_loaded_1", f"LOSS 100 1 {udp_uuid(su)} 300\n".encode(), port, src_ip=src_ip)
        c.udp_from("udp_loaded_2", f"LOSS 100 2 {udp_uuid(su)} 300\n".encode(), port, src_ip=src_ip)
        c.send("PLOSS_live", b"PLOSS\n")
        c.close()
        res[name] = c.steps
    d_case("D1_hi2lower_udp_lower_sameip",
           lambda su: f"HI {su}", lambda su: su)
    d_case("D2_hi2UPPER_udp_lower_sameip",
           lambda su: f"HI {su.upper()}", lambda su: su)
    d_case("D3_hi2lower_udp_lower_otherip",
           lambda su: f"HI {su}", lambda su: su, src_ip="127.0.0.5")
    d_case("D4_hi2UPPER_udp_UPPER_sameip",
           lambda su: f"HI {su.upper()}", lambda su: su.upper())
    d_case("D5_hi3jwtUPPER_udp_UPPER_sameip",
           lambda su: f"HI {su.upper()} {fresh_jwt}", lambda su: su.upper())
    d_case("D6_hi3jwtUPPER_udp_lower_sameip",
           lambda su: f"HI {su.upper()} {fresh_jwt}", lambda su: su)
    d_case("D7_hi3jwt_lower_udp_lower_sameip",
           lambda su: f"HI {su} {fresh_jwt}", lambda su: su)
    return res


def udp_persistent_flow(port, fresh_jwt):
    """Catalog-faithful: one persistent UDP socket; init (4-field) first,
    then loaded (5-field) from the same socket, TCP anchor alive."""
    res = {}
    # E: 2-arg HI anchor (the catalog's S-series shape)
    su = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI", f"HI {su}\n".encode())
    c.send("GETIP", b"GETIP\n")
    c.send("INITPLOSS", b"INITPLOSS\n")
    us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    us.settimeout(1.0)
    us.bind(("127.0.0.1", 0))
    udp_port = us.getsockname()[1]
    recs = []
    # init datagram (4-field): LOSS <timer> <seq> <uuid>
    us.sendto(f"LOSS 100 0 {su}\n".encode(), ("127.0.0.1", port))
    try:
        d, _ = us.recvfrom(4096)
        recs.append({"step": "udp_init", "reply_repr": repr(d[:200])})
    except socket.timeout:
        recs.append({"step": "udp_init", "reply_repr": "<NO-REPLY>"})
    # loaded datagrams (5-field) from the SAME socket
    for seq in (1, 2, 3):
        us.sendto(f"LOSS 150 {seq} {su} 300\n".encode(), ("127.0.0.1", port))
        try:
            d, _ = us.recvfrom(4096)
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": repr(d[:200])})
        except socket.timeout:
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": "<NO-REPLY>"})
    us.close()
    c.send("PLOSS_live", b"PLOSS\n")
    c.close()
    res["E_catalog_udp_flow_2arg"] = c.steps + recs

    # F: same but anchored by the 3-arg JWT hello (the 1.3.0.102 shape)
    su2 = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI_jwt", f"HI {su2.upper()} {fresh_jwt}\n".encode())
    c.send("GETIP", b"GETIP\n")
    c.send("INITPLOSS", b"INITPLOSS\n")
    us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    us.settimeout(1.0)
    us.bind(("127.0.0.1", 0))
    recs = []
    us.sendto(f"LOSS 100 0 {su2}\n".encode(), ("127.0.0.1", port))
    try:
        d, _ = us.recvfrom(4096)
        recs.append({"step": "udp_init", "reply_repr": repr(d[:200])})
    except socket.timeout:
        recs.append({"step": "udp_init", "reply_repr": "<NO-REPLY>"})
    for seq in (1, 2, 3):
        us.sendto(f"LOSS 150 {seq} {su2} 300\n".encode(), ("127.0.0.1", port))
        try:
            d, _ = us.recvfrom(4096)
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": repr(d[:200])})
        except socket.timeout:
            recs.append({"step": f"udp_loaded_{seq}", "reply_repr": "<NO-REPLY>"})
    us.close()
    c.send("PLOSS_live", b"PLOSS\n")
    c.close()
    res["F_catalog_udp_flow_3arg_jwt"] = c.steps + recs
    return res


def deny_invalid_cases(port, fresh_jwt, expired_jwt):
    res = {}
    su = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI_jwt_real", f"HI {su.upper()} {fresh_jwt}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.close()
    res["G1_deny_real_jwt"] = c.steps

    c = LiveConn(port)
    c.send("HI_jwt_fake", f"HI {su.upper()} {jwt_tamper_sig(fresh_jwt)}\n".encode())
    c.send("INITPLOSS_if_alive", b"INITPLOSS\n")
    c.close()
    res["G2_deny_fake_jwt"] = c.steps

    if expired_jwt:
        su6 = str(uuid_mod.uuid4())
        c = LiveConn(port)
        c.send("HI_jwt_expired", f"HI {su6.upper()} {expired_jwt}\n".encode())
        c.send("INITPLOSS_if_alive", b"INITPLOSS\n")
        c.close()
        res["G3_deny_expired_jwt"] = c.steps

    c = LiveConn(port)
    c.send("HI_garbage", f"HI {su.upper()} garbage\n".encode())
    c.send("PING_if_alive", b"PING 1\n")
    c.close()
    res["G4_deny_garbage"] = c.steps
    return res


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18082)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True)
    ap.add_argument("--expired-jwt", default=None)
    ap.add_argument("--label", default="ref")
    args = ap.parse_args()

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)
    with open(args.fresh_jwt) as f:
        fresh_jwt = f.read().strip()
    expired_jwt = None
    if args.expired_jwt and os.path.exists(args.expired_jwt):
        with open(args.expired_jwt) as f:
            expired_jwt = f.read().strip()

    # --- instance 1: denyInvalid unset (default) ---
    run_dir = os.path.join(outdir, f"{args.label}-case-run")
    if os.path.exists(run_dir):
        shutil.rmtree(run_dir)
    os.makedirs(run_dir)
    local_bin = os.path.join(run_dir, "OoklaServer")
    shutil.copy2(args.ref_bin, local_bin)
    os.chmod(local_bin, 0o755)
    props = f"""OoklaServer.tcpPorts = {args.port}
OoklaServer.udpPorts = {args.port}
OoklaServer.openFirewall = false
OoklaServer.maxConnections = 100
OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id
OoklaServer.enableAutoUpdate = false
"""
    with open(os.path.join(run_dir, "OoklaServer.properties"), "w") as f:
        f.write(props)
    log = open(os.path.join(run_dir, "daemon.log"), "w")
    proc = subprocess.Popen([local_bin], cwd=run_dir, stdout=log,
                             stderr=subprocess.STDOUT)
    time.sleep(4)
    ok = False
    for _ in range(30):
        try:
            s = socket.create_connection(("127.0.0.1", args.port), timeout=0.5)
            s.close()
            ok = True
            break
        except OSError:
            time.sleep(0.4)
    if not ok:
        print("FATAL: reference instance 1 did not listen")
        log.close()
        proc.kill()
        sys.exit(2)
    print(f"[ref-1] listening on {args.port}")
    cases = {}
    try:
        cases.update(case_matrix(args.port, fresh_jwt))
        cases.update(udp_persistent_flow(args.port, fresh_jwt))
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc.kill()
        log.close()
        time.sleep(1)
        subprocess.run(["pkill", "-9", "-f", "OoklaServer"])
    # persist instance-1 results immediately (crash-safety)
    with open(os.path.join(outdir, f"{args.label}-probe3.json"), "w") as f:
        json.dump({"label": args.label, "binary_sha256": sha256_file(args.ref_bin),
                   "pinned_reference": sha256_file(args.ref_bin) == REF_SHA256,
                   "default_instance_cases": cases}, f, indent=1)

    # --- instance 2: denyInvalid = true (production value) ---
    port2 = args.port + 1
    run_dir2 = os.path.join(outdir, f"{args.label}-deny-run")
    if os.path.exists(run_dir2):
        shutil.rmtree(run_dir2)
    os.makedirs(run_dir2)
    local_bin2 = os.path.join(run_dir2, "OoklaServer")
    shutil.copy2(args.ref_bin, local_bin2)
    os.chmod(local_bin2, 0o755)
    props2 = (f"OoklaServer.tcpPorts = {port2}\n"
              f"OoklaServer.udpPorts = {port2}\n"
              "OoklaServer.openFirewall = false\n"
              "OoklaServer.maxConnections = 100\n"
              "OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id\n"
              "OoklaServer.enableAutoUpdate = false\n"
              "OoklaServer.clientAuthToken.denyInvalid = true\n")
    with open(os.path.join(run_dir2, "OoklaServer.properties"), "w") as f:
        f.write(props2)
    log2 = open(os.path.join(run_dir2, "daemon.log"), "w")
    proc2 = subprocess.Popen([local_bin2], cwd=run_dir2, stdout=log2,
                              stderr=subprocess.STDOUT)
    time.sleep(4)
    ok = False
    for _ in range(30):
        try:
            s = socket.create_connection(("127.0.0.1", port2), timeout=0.5)
            s.close()
            ok = True
            break
        except OSError:
            time.sleep(0.4)
    if not ok:
        print("FATAL: reference instance 2 did not listen")
        log2.close()
        proc2.kill()
        sys.exit(2)
    print(f"[ref-2] listening on {port2} (denyInvalid=true)")
    try:
        deny_cases = deny_invalid_cases(port2, fresh_jwt, expired_jwt)
    finally:
        proc2.terminate()
        try:
            proc2.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc2.kill()
        log2.close()
        time.sleep(1)
        subprocess.run(["pkill", "-9", "-f", "OoklaServer"])

    result = {
        "label": args.label,
        "binary_sha256": sha256_file(args.ref_bin),
        "pinned_reference": sha256_file(args.ref_bin) == REF_SHA256,
        "default_instance_cases": cases,
        "deny_invalid_cases": deny_cases,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe3.json")
    with open(out_json, "w") as f:
        json.dump(result, f, indent=1)
    for group, gcases in (("default", cases), ("denyInvalid=true", deny_cases)):
        print("#" * 6, group)
        for name, steps in gcases.items():
            print("=" * 6, name)
            for s in steps:
                print(f"  {s['step']:<22} {s.get('status',''):<8} {s.get('reply_repr','')[:58]}")
    print("[out]", out_json)


if __name__ == "__main__":
    main()
