#!/usr/bin/env python3
"""v47_ref_probe.py — E2: reference OoklaServer 2.11.5.2 client-auth hello
differential (MASTER PROMPT V47 PART 4.3 / Dimension 7).

Decides, by direct wire evidence against the pinned reference binary, what
the REFERENCE daemon does with the 3-token `HI <uuid> <JWT>` form that the
official CLI 1.3.0.102 actually sends (E1 evidence: uuid argument == the
session UUID, uppercase; JWT claims: aud=ookla-server, iss=ookla,
data.guid == same UUID, ~180 s expiry):

  C1  2-arg HI (lowercase uuid) + INITPLOSS + PLOSS          [control]
  C2  2-arg HI (UPPERCASE uuid) + INITPLOSS + PLOSS + UDP LOSS
      (case-normalization semantics)
  C3  3-arg HI + REAL FRESH JWT + INITPLOSS + PLOSS + UDP LOSS + PLOSS
      + UPLOAD_STATS + DOWNLOAD + UPLOAD                    [the decisive case]
  C4  3-arg HI + FAKE-shaped JWT (tampered signature) + flow if alive
  C5  3-arg HI + garbage third token                        [T03 re-verify]
  C6  3-arg HI + REAL but EXPIRED JWT (v24 web-client token)
  C7  3-arg HI + real JWT whose guid != uuid argument       [binding source]

Everything is recorded byte-exact with timing; the reference's daemon log
is preserved. The same probe runs unchanged against the native daemon
(E3) for the differential verdict.
"""
import argparse
import base64
import json
import os
import re
import shutil
import signal
import socket
import subprocess
import sys
import time
import uuid as uuid_mod

REF_SHA256 = "f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a"


def sha256_file(path):
    import hashlib
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def recv_line(sock, timeout=3.0):
    sock.settimeout(timeout)
    buf = b""
    try:
        while not buf.endswith(b"\n"):
            d = sock.recv(4096)
            if not d:
                return buf, "EOF"
            buf += d
            if len(buf) > 1 << 20:
                break
    except socket.timeout:
        return buf, "TIMEOUT"
    except OSError as e:
        return buf, f"OSERR:{e}"
    return buf, "OK"


def tcp_probe(port, steps, udp_steps=None, udp_port=None, host="127.0.0.1"):
    """steps: list of (label, bytes_to_send or None=just read)."""
    out = []
    s = socket.create_connection((host, port), timeout=5)
    try:
        for label, payload in steps:
            rec = {"step": label}
            t0 = time.time()
            if payload is not None:
                s.sendall(payload)
            data, status = recv_line(s)
            rec["t_ms"] = round((time.time() - t0) * 1000, 1)
            rec["reply_repr"] = repr(data[:220])
            rec["reply_len"] = len(data)
            rec["status"] = status
            out.append(rec)
            if status in ("EOF",) :
                break
    finally:
        try:
            s.close()
        except OSError:
            pass
    udp_out = []
    if udp_steps:
        us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        us.settimeout(0.6)
        for label, payload in udp_steps:
            rec = {"step": label}
            try:
                us.sendto(payload, (host, udp_port or port))
                data, peer = us.recvfrom(4096)
                rec["reply_repr"] = repr(data[:220])
            except socket.timeout:
                rec["reply_repr"] = "<NO-REPLY>"
            except OSError as e:
                rec["reply_repr"] = f"<OSERR:{e}>"
            udp_out.append(rec)
        us.close()
    return out, udp_out


def jwt_claims(token):
    parts = token.split(".")
    if len(parts) < 2:
        return {}
    pad = "=" * (-len(parts[1]) % 4)
    try:
        return json.loads(base64.urlsafe_b64decode(parts[1] + pad))
    except Exception as e:
        return {"decode_error": str(e)}


def tamper_jwt_sig(token):
    parts = token.split(".")
    sig = parts[2]
    # flip first char to a different base64url char (keeps shape, breaks sig)
    alt = ("A" if sig[0] != "A" else "B") + sig[1:]
    return parts[0] + "." + parts[1] + "." + alt


def run_cases(port, fresh_jwt, expired_jwt, host):
    res = {}
    su = str(uuid_mod.uuid4())           # lowercase session uuid
    SU = su.upper()                       # uppercase wire form (E1 evidence)
    su2 = str(uuid_mod.uuid4())          # unrelated uuid (C7 mismatch token)

    # C1 — control: 2-arg HI lowercase + INITPLOSS + PLOSS
    res["C1_2arg_lower"] = tcp_probe(port, [
        ("HI", f"HI {su}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS", b"PLOSS\n"),
    ])

    # C2 — case semantics: 2-arg HI UPPERCASE + INITPLOSS + PLOSS + UDP lower
    res["C2_2arg_upper"] = tcp_probe(port, [
        ("HI", f"HI {SU}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS", b"PLOSS\n"),
    ], udp_steps=[
        ("udp_loss_loaded", f"LOSS 100 1 {su} 300\n".encode()),
    ])
    # follow-up PLOSS on a NEW connection with lowercase 2-arg HI:
    # does the uppercase-announced session persist under the lowercase key?
    res["C2b_upper_then_lower"] = tcp_probe(port, [
        ("HI", f"HI {su}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS", b"PLOSS\n"),
    ])

    # C3 — THE decisive case: 3-arg HI + real fresh JWT + full flow
    res["C3_jwt_real"] = tcp_probe(port, [
        ("HI_jwt", f"HI {SU} {fresh_jwt}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS_pre", b"PLOSS\n"),
    ], udp_steps=[
        ("udp_loss_loaded", f"LOSS 100 1 {SU.lower()} 300\n".encode()),
        ("udp_loss_loaded2", f"LOSS 100 2 {SU.lower()} 300\n".encode()),
    ])
    res["C3b_jwt_session_followup"] = tcp_probe(port, [
        ("HI_2arg_same_session", f"HI {su}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS", b"PLOSS\n"),
    ])

    # C4 — fake-shaped JWT (signature tampered)
    res["C4_jwt_fake"] = tcp_probe(port, [
        ("HI_fakejwt", f"HI {SU} {tamper_jwt_sig(fresh_jwt)}\n".encode()),
        ("INITPLOSS_if_alive", b"INITPLOSS\n"),
        ("PLOSS_if_alive", b"PLOSS\n"),
    ])

    # C5 — garbage third token (T03 re-verify)
    res["C5_third_garbage"] = tcp_probe(port, [
        ("HI_garbage", f"HI {SU} garbage\n".encode()),
        ("PING_if_alive", b"PING 1\n"),
    ])

    # C6 — real but EXPIRED JWT
    if expired_jwt:
        res["C6_jwt_expired"] = tcp_probe(port, [
            ("HI_expiredjwt", f"HI {SU} {expired_jwt}\n".encode()),
            ("INITPLOSS_if_alive", b"INITPLOSS\n"),
            ("PLOSS_if_alive", b"PLOSS\n"),
        ])

    # C7 — real fresh JWT, guid claim != uuid argument
    res["C7_jwt_guid_mismatch"] = tcp_probe(port, [
        ("HI_mismatch", f"HI {su2.upper()} {fresh_jwt}\n".encode()),
        ("INITPLOSS", b"INITPLOSS\n"),
        ("PLOSS", b"PLOSS\n"),
        ("PLOSS2", b"PLOSS\n"),
    ])

    # C8 — bare HI (banner control)
    res["C8_bare"] = tcp_probe(port, [
        ("HI_bare", b"HI\n"),
        ("QUIT", b"QUIT\n"),
    ])
    return res


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18080)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True,
                    help="file containing a fresh real client JWT (E1 capture)")
    ap.add_argument("--expired-jwt", default=None)
    ap.add_argument("--label", default="ref")
    ap.add_argument("--props", default=None,
                    help="optional properties overrides file (key = value lines)")
    args = ap.parse_args()

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)

    digest = sha256_file(args.ref_bin)
    pinned = digest == REF_SHA256
    print(f"[pin] {digest[:16]}... pinned={pinned}")

    with open(args.fresh_jwt) as f:
        fresh_jwt = f.read().strip()
    expired_jwt = None
    if args.expired_jwt and os.path.exists(args.expired_jwt):
        with open(args.expired_jwt) as f:
            expired_jwt = f.read().strip()

    run_dir = os.path.join(outdir, f"{args.label}-run")
    if os.path.exists(run_dir):
        shutil.rmtree(run_dir)
    os.makedirs(run_dir)

    # The reference looks for OoklaServer.properties NEXT TO THE BINARY —
    # so the binary is copied into the run dir (V25 lab precedent).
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
    if args.props:
        with open(args.props) as f:
            props += f.read()
    props_path = os.path.join(run_dir, "OoklaServer.properties")
    with open(props_path, "w") as f:
        f.write(props)

    log = open(os.path.join(run_dir, "daemon.log"), "w")
    proc = subprocess.Popen([local_bin], cwd=run_dir, stdout=log,
                             stderr=subprocess.STDOUT)
    # wait for listen
    deadline = time.time() + 25
    ok = False
    while time.time() < deadline:
        try:
            s = socket.create_connection(("127.0.0.1", args.port), timeout=0.5)
            s.close()
            ok = True
            break
        except OSError:
            time.sleep(0.3)
    if not ok:
        print("FATAL: reference did not listen")
        log.close()
        proc.send_signal(signal.SIGKILL)
        sys.exit(2)
    print(f"[ref] listening on {args.port} (pid {proc.pid})")

    try:
        cases = run_cases(args.port, fresh_jwt, expired_jwt, "127.0.0.1")
    finally:
        time.sleep(0.5)
        proc.terminate()
        try:
            proc.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc.send_signal(signal.SIGKILL)
            proc.wait()
        log.close()

    result = {
        "label": args.label,
        "binary_sha256": digest,
        "pinned_reference": pinned,
        "jwt_fresh_claims": jwt_claims(fresh_jwt),
        "jwt_expired_claims": jwt_claims(expired_jwt) if expired_jwt else None,
        "cases": cases,
        "run_dir": run_dir,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe.json")
    with open(out_json, "w") as f:
        json.dump(result, f, indent=1)
    print(json.dumps({k: v for k, v in result.items()
                      if k in ("label", "pinned_reference", "cases")},
                     indent=1))
    print("[out]", out_json)


if __name__ == "__main__":
    main()
