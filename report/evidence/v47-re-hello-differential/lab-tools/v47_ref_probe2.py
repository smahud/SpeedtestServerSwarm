#!/usr/bin/env python3
"""v47_ref_probe2.py — E2b: reference OoklaServer 2.11.5.2 client-auth hello
differential, phase 2 (live-anchor + denyInvalid + session-gate controls).

E2 phase-1 findings (evidence/E2-ref-jwt/ref-default-probe.json):
  - `HI <uuid> <real-fresh-JWT>`  -> HELLO, then INITPLOSS -> OK
    (the reference REGISTERS THE SESSION from the 3-arg client-auth form)
  - fake-signature JWT and EXPIRED JWT also got HELLO + OK (shape gate only,
    denyInvalid unset in the lab config)
  - garbage 3rd token -> close, no reply (T03 re-verified)
  - UDP LOSS datagrams sent AFTER the anchor TCP connection closed got no
    RECV and were not counted (PLOSS 0 0 0) — anchor liveness matters.

Phase-2 questions (this probe):
  C0   INITPLOSS with NO prior HI at all            -> expect ERROR (F3 gate)
  C0b  `HI <not-a-uuid>` (2-arg, bad arg)           -> expect ERROR, no strike
  C3L  3-arg HI + real JWT + LIVE anchor: INITPLOSS,
       UDP loaded + unloaded from same IP (anchor alive), PLOSS on the
       SAME connection                                  -> RECV? counts?
  C3Lb follow-up PLOSS on a fresh 2-arg HI connection (same uuid) — does
       the session's loss state survive anchor close?
  C4L  same with FAKE-signature JWT (anchor alive)
  C6L  same with EXPIRED JWT (anchor alive)
  C7L  guid-mismatch JWT (token guid != uuid arg) with live anchor
  CU   UDP from a DIFFERENT source IP (127.0.0.5) while anchor alive
       (IP-guard semantics)
  C9   DOWNLOAD/UPLOAD byte accounting after 3-arg HI (session bytes
       attributed? UPLOAD_STATS stream behavior?)

Each case writes byte-exact replies + timings; the daemon log is kept.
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

REF_SHA256 = "f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a"


def sha256_file(path):
    import hashlib
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


class LiveConn:
    """A TCP connection with step-by-step send/record, kept open."""

    def __init__(self, port, host="127.0.0.1"):
        self.s = socket.create_connection((host, port), timeout=5)
        self.steps = []

    def send(self, label, payload, expect_reply=True, timeout=3.0):
        self.s.sendall(payload)
        rec = {"step": label, "sent": repr(payload)[:100]}
        t0 = time.time()
        if expect_reply:
            self.s.settimeout(timeout)
            buf = b""
            status = "OK"
            try:
                while not buf.endswith(b"\n"):
                    d = self.s.recv(4096)
                    if not d:
                        status = "EOF"
                        break
                    buf += d
            except socket.timeout:
                status = "TIMEOUT"
            except OSError as e:
                status = f"OSERR:{e}"
            rec["t_ms"] = round((time.time() - t0) * 1000, 1)
            rec["reply_repr"] = repr(buf[:200])
            rec["status"] = status
        self.steps.append(rec)
        return rec

    def udp_from(self, label, payload, port, src_ip=None, timeout=0.8):
        us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        if src_ip:
            us.bind((src_ip, 0))
        us.settimeout(timeout)
        rec = {"step": label, "sent": repr(payload)[:100]}
        try:
            us.sendto(payload, ("127.0.0.1", port))
            data, peer = us.recvfrom(4096)
            rec["reply_repr"] = repr(data[:200])
        except socket.timeout:
            rec["reply_repr"] = "<NO-REPLY>"
        except OSError as e:
            rec["reply_repr"] = f"<OSERR:{e}>"
        self.steps.append(rec)
        us.close()
        return rec

    def close(self):
        try:
            self.s.close()
        except OSError:
            pass


def jwt_tamper_sig(token):
    parts = token.split(".")
    sig = parts[2]
    alt = ("A" if sig[0] != "A" else "B") + sig[1:]
    return parts[0] + "." + parts[1] + "." + alt


def run_cases(port, fresh_jwt, expired_jwt):
    res = {}
    su = str(uuid_mod.uuid4())
    SU = su.upper()

    # C0 — session gate control: INITPLOSS with NO HI at all
    c = LiveConn(port)
    c.send("INITPLOSS_no_hi", b"INITPLOSS\n")
    c.send("PING_after", b"PING 1\n")
    c.close()
    res["C0_no_hi"] = c.steps

    # C0b — 2-arg HI with a non-uuid argument
    c = LiveConn(port)
    c.send("HI_badarg", b"HI notauuid\n")
    c.send("PING_after", b"PING 1\n")
    c.close()
    res["C0b_hi_badarg"] = c.steps

    # C3L — real fresh JWT, LIVE anchor, UDP while anchor open
    c = LiveConn(port)
    c.send("HI_jwt", f"HI {SU} {fresh_jwt}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.udp_from("udp_loaded_1", f"LOSS 100 1 {su} 300\n".encode(), port)
    c.udp_from("udp_loaded_2", f"LOSS 100 2 {su} 300\n".encode(), port)
    c.udp_from("udp_loaded_3", f"LOSS 100 3 {su} 300\n".encode(), port)
    c.udp_from("udp_unloaded_1", f"LOSS 100 4 {su}\n".encode(), port)
    c.udp_from("udp_unloaded_2", f"LOSS 100 5 {su}\n".encode(), port)
    c.send("PLOSS_live", b"PLOSS\n")
    c.send("QUIT", b"QUIT\n", expect_reply=False)
    c.close()
    res["C3L_jwt_live"] = c.steps

    # C3Lb — fresh connection, same session uuid (lowercase 2-arg HI)
    c = LiveConn(port)
    c.send("HI_2arg_same", f"HI {su}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.send("PLOSS", b"PLOSS\n")
    c.close()
    res["C3Lb_followup_same_session"] = c.steps

    # C4L — fake-signature JWT with live anchor
    c = LiveConn(port)
    c.send("HI_fakejwt", f"HI {SU} {jwt_tamper_sig(fresh_jwt)}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.udp_from("udp_loaded_1", f"LOSS 100 1 {su} 300\n".encode(), port)
    c.send("PLOSS_live", b"PLOSS\n")
    c.close()
    res["C4L_fakejwt_live"] = c.steps

    # C6L — EXPIRED real JWT with live anchor
    if expired_jwt:
        su6 = str(uuid_mod.uuid4())
        c = LiveConn(port)
        c.send("HI_expiredjwt", f"HI {su6.upper()} {expired_jwt}\n".encode())
        c.send("INITPLOSS", b"INITPLOSS\n")
        c.udp_from("udp_loaded_1", f"LOSS 100 1 {su6} 300\n".encode(), port)
        c.send("PLOSS_live", b"PLOSS\n")
        c.close()
        res["C6L_expiredjwt_live"] = c.steps

    # C7L — guid mismatch (token guid != uuid argument), live anchor
    su7 = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI_mismatch", f"HI {su7.upper()} {fresh_jwt}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.udp_from("udp_arg_uuid", f"LOSS 100 1 {su7} 300\n".encode(), port)
    # guid of fresh_jwt (uppercase in token):
    guid = jwt_guid(fresh_jwt)
    if guid:
        c.udp_from("udp_token_guid", f"LOSS 100 1 {guid.lower()} 300\n".encode(), port)
    c.send("PLOSS_live", b"PLOSS\n")
    c.close()
    res["C7L_guid_mismatch_live"] = c.steps

    # CU — UDP from a different source IP while anchor alive
    su8 = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI_2arg", f"HI {su8}\n".encode())
    c.send("INITPLOSS", b"INITPLOSS\n")
    c.udp_from("udp_other_srcip", f"LOSS 100 1 {su8} 300\n".encode(), port,
               src_ip="127.0.0.5")
    c.send("PLOSS_live", b"PLOSS\n")
    c.close()
    res["CU_udp_other_ip"] = c.steps

    # C9 — DOWNLOAD + UPLOAD accounting after 3-arg HI (session bytes)
    su9 = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send("HI_jwt", f"HI {su9.upper()} {fresh_jwt}\n".encode())
    c.send("GETIP", b"GETIP\n")
    c.send("CAPABILITIES", b"CAPABILITIES\n")
    c.send("DOWNLOAD_1000", b"DOWNLOAD 1000\n", timeout=4.0)
    up = b"UPLOAD 300\n" + b"U" * (300 - len(b"UPLOAD 300\n") - 1)
    c.send("UPLOAD_300", up + b"\n", timeout=4.0)
    c.send("UPLOAD_STATS", b"UPLOAD_STATS 3000 100 1\n", timeout=4.0)
    time.sleep(1.2)
    c.close()
    res["C9_jwt_payload_flow"] = c.steps
    return res


def jwt_guid(token):
    parts = token.split(".")
    pad = "=" * (-len(parts[1]) % 4)
    try:
        claims = json.loads(base64.urlsafe_b64decode(parts[1] + pad))
        return claims.get("data", {}).get("guid")
    except Exception:
        return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=True)
    ap.add_argument("--port", type=int, default=18081)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--fresh-jwt", required=True)
    ap.add_argument("--expired-jwt", default=None)
    ap.add_argument("--label", default="ref")
    ap.add_argument("--props", default=None,
                    help="extra properties lines (e.g. denyInvalid=true)")
    args = ap.parse_args()

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)

    digest = sha256_file(args.ref_bin)
    print(f"[pin] {digest[:16]}... pinned={digest == REF_SHA256}")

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
    with open(os.path.join(run_dir, "OoklaServer.properties"), "w") as f:
        f.write(props)

    log = open(os.path.join(run_dir, "daemon.log"), "w")
    proc = subprocess.Popen([local_bin], cwd=run_dir, stdout=log,
                             stderr=subprocess.STDOUT)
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
        cases = run_cases(args.port, fresh_jwt, expired_jwt)
    finally:
        time.sleep(0.5)
        proc.terminate()
        try:
            proc.wait(timeout=6)
        except subprocess.TimeoutExpired:
            proc.send_signal(signal.SIGKILL)
            proc.wait()
        log.close()
        time.sleep(0.5)
        subprocess.run(["pkill", "-9", "-f", "OoklaServer"], cwd=run_dir)

    result = {
        "label": args.label,
        "binary_sha256": digest,
        "pinned_reference": digest == REF_SHA256,
        "extra_props": args.props,
        "cases": cases,
    }
    out_json = os.path.join(outdir, f"{args.label}-probe.json")
    with open(out_json, "w") as f:
        json.dump(result, f, indent=1)
    for name, steps in cases.items():
        print("=" * 8, name)
        for s in steps:
            print(f"  {s['step']:<22} {s.get('status',''):<8} {s.get('reply_repr','')[:60]}")
    print("[out]", out_json)


if __name__ == "__main__":
    main()
