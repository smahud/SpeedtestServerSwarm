#!/usr/bin/env python3
"""Protocol conformance spot-checks for netgauge_mock.py (harness validation).

Exercises the byte-exact edge rows of PROTOCOL_CONTRACT rev 4 against one
mock node and prints PASS/FAIL per row. Pure harness validation; no official
client involved.
"""
import json
import os
import socket
import subprocess
import sys
import tempfile
import time

HERE = os.path.dirname(os.path.abspath(__file__))
ADDR = ("127.0.0.2", 18099)


def start_node(gate=None, mute=False):
    logd = tempfile.mkdtemp(prefix="ngconf-")
    log = os.path.join(logd, "attr.jsonl")
    cmd = [sys.executable, os.path.join(HERE, "netgauge_mock.py"),
           "--id", "CONF", "--host", ADDR[0], "--port", str(ADDR[1]),
           "--log", log]
    if gate:
        cmd += ["--gate", gate]
    if mute:
        cmd += ["--mute"]
    p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    deadline = time.time() + 10
    while time.time() < deadline:
        try:
            s = socket.create_connection(ADDR, timeout=0.5)
            s.close()
            return p, log
        except OSError:
            time.sleep(0.1)
    raise RuntimeError("mock did not listen")


def conn():
    s = socket.create_connection(ADDR, timeout=5)
    s.settimeout(5)
    return s


def line(s):
    buf = b""
    while b"\n" not in buf:
        d = s.recv(4096)
        if not d:
            return None  # closed
        buf += d
    return buf.split(b"\n", 1)[0].decode()


results = []


def check(name, ok, detail=""):
    results.append((name, ok, detail))
    print(f"{'PASS' if ok else 'FAIL'}  {name}  {detail}")


def main():
    p, log = start_node()
    try:
        # C1 bare HI
        s = conn(); s.sendall(b"HI\n")
        check("C1 bare HI -> HELLO", line(s).startswith("HELLO 2.11 (2.11.5)"))
        s.close()
        # C2 HI with uuid
        s = conn(); s.sendall(b"HI 12345678-1234-1234-1234-123456789ABC\n")
        check("C2 HI <uuid> -> HELLO", line(s).startswith("HELLO 2.11 (2.11.5)"))
        # C3 HI bad uuid -> ERROR, connection alive (strike not counted)
        s.sendall(b"HI nope\n")
        check("C3 HI bad uuid -> ERROR", line(s) == "ERROR")
        s.sendall(b"GETIP\n")
        check("C3b connection still alive after HI bad uuid", line(s).startswith("YOURIP "))
        s.close()
        # C4 HI <uuid> <extra> -> close, no reply
        s = conn(); s.sendall(b"HI 12345678-1234-1234-1234-123456789ABC extra\n")
        r = line(s)
        check("C4 HI <uuid> <extra> -> silent close", r is None)
        s.close()
        # C5 GETIP<anything> -> mute
        s = conn(); s.sendall(b"GETIPX\n")
        s.settimeout(1.0)
        try:
            d = s.recv(100)
            muted = (d == b"")
        except socket.timeout:
            muted = True  # no reply yet within 1s = mute behavior
        check("C5 GETIP<anything> -> mute (no reply)", muted)
        s.close()
        # C6 pre-session GETIP gate: "GETIP\nGETIP\n" in ONE segment
        s = conn(); s.sendall(b"GETIP\nGETIP\n")
        s.settimeout(1.0)
        try:
            d = s.recv(100)
            gated = (d == b"" or d == b"")
        except socket.timeout:
            gated = True
        check("C6 pre-session GETIP+trailing -> silence", gated)
        s.close()
        # C7 CAPABILITIES
        s = conn(); s.sendall(b"CAPABILITIES\n")
        check("C7 CAPABILITIES byte-exact",
              line(s) == "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS")
        # C8 PING bare -> ERROR; PING 1 -> PONG
        s.sendall(b"PING\n")
        check("C8 bare PING -> ERROR", line(s) == "ERROR")
        s.sendall(b"PING abc\n")
        check("C8b PING non-numeric arg accepted", line(s).startswith("PONG "))
        # C9 three strikes (fresh connection: prior strikes on other
        # connections must not leak; the C8 bare-PING ERROR already spent
        # one strike on ITS connection by design)
        s.close()
        s = conn()
        s.sendall(b"AAA\n")
        e1 = line(s)
        s.sendall(b"BBB\n")
        e2 = line(s)
        s.sendall(b"CCC\n")
        try:
            e3 = line(s)
        except ConnectionResetError:
            e3 = "ERROR(closed-rst)"  # server closed right after the reply
        s.sendall(b"GETIP\n")
        s.settimeout(1.0)
        try:
            d = s.recv(100)
            closed = (d == b"")
        except socket.timeout:
            closed = False
        except ConnectionResetError:
            closed = True
        check("C9 three strikes close (3x ERROR then close)",
              (e1, e2) == ("ERROR", "ERROR") and
              (e3 in ("ERROR", "ERROR(closed-rst)")) and closed)
        s.close()
        # C10 DOWNLOAD 0 -> "\n" (1 byte)
        s = conn(); s.sendall(b"HI 12345678-1234-1234-1234-123456789ABC\n")
        line(s)
        s.sendall(b"DOWNLOAD 0\n")
        d = s.recv(10)
        check("C10 DOWNLOAD 0 -> single 0x0a", d == b"\n")
        # C11 DOWNLOAD 5 -> "DOWN\n" (truncated prefix + \\n, last byte 0x0a)
        s.sendall(b"DOWNLOAD 5\n")
        d = b""
        while len(d) < 5:
            d += s.recv(5)
        check("C11 DOWNLOAD 5 truncated prefix", d == b"DOWN\n")
        # C12 DOWNLOAD 1000 exact count (accumulate >=10 bytes before the
        # prefix check: TCP may fragment the first segment)
        s.sendall(b"DOWNLOAD 1000\n")
        got = 0
        acc = b""
        while got < 1000:
            d = s.recv(1000 - got)
            if len(acc) < 10:
                acc += d
            got += len(d)
        check("C12 DOWNLOAD 1000 exact bytes + prefix",
              got == 1000 and acc.startswith(b"DOWNLOAD "))
        # C13 UPLOAD too small -> ERROR, connection continues
        s.sendall(b"UPLOAD 3\n")
        check("C13 UPLOAD 3 < cmdline -> ERROR", line(s) == "ERROR")
        # C14 UPLOAD 100 exact
        payload = b"x" * 89
        s.sendall(b"UPLOAD 100\n" + payload)
        ok = line(s)
        check("C14 UPLOAD 100 -> OK 100 <ms>", ok.startswith("OK 100 "))
        # C15 UPLOAD_STATS -> ERROR (daemon parity)
        s.sendall(b"UPLOAD_STATS\n")
        check("C15 UPLOAD_STATS -> ERROR", line(s) == "ERROR")
        # C16 INITPLOSS requires session
        s2 = conn(); s2.sendall(b"HI\n")
        line(s2)
        s2.sendall(b"INITPLOSS\n")
        check("C16 INITPLOSS bare-HI session -> ERROR", line(s2) == "ERROR")
        s2.close()
        # C17 INITPLOSS with session -> OK; PLOSS shape
        s.sendall(b"INITPLOSS\n")
        check("C17 INITPLOSS session -> OK", line(s) == "OK")
        s.sendall(b"PLOSS\n")
        check("C17b PLOSS shape", line(s).startswith("PLOSS "))
        # C18 CRLF tolerance
        s.sendall(b"PING 1\r\n")
        check("C18 CRLF PING -> PONG", line(s).startswith("PONG "))
        # C19 empty line -> ERROR
        s.sendall(b"\n")
        check("C19 empty line -> ERROR", line(s) == "ERROR")
        # C20 QUIT closes (fresh connection: this connection already spent
        # its three strikes via C13/C15/C19 — correct contract behavior)
        s.close()
        s = conn()
        s.sendall(b"QUIT\n")
        s.settimeout(2.0)
        try:
            d = s.recv(100)
            q = (d == b"")
        except socket.timeout:
            q = False
        except ConnectionResetError:
            q = True  # closed is closed
        check("C20 QUIT closes connection", q)
        s.close()
        # C21 UDP loss channel (init + loaded with reply)
        u = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        u.settimeout(2.0)
        u.bind(("127.0.0.1", 0))
        u.sendto(b"LOSS 100 7 12345678-1234-1234-1234-123456789ABC\n", ADDR)
        time.sleep(0.2)
        u.sendto(b"LOSS 101 8 12345678-1234-1234-1234-123456789ABC 102\n", ADDR)
        try:
            d, _ = u.recvfrom(2048)
            check("C21 UDP loaded-latency RECV reply",
                  d.startswith(b"RECV 8 101 "), d.decode().strip())
        except socket.timeout:
            check("C21 UDP loaded-latency RECV reply", False, "timeout")
        u.close()
    finally:
        p.kill()
        p.wait()
        time.sleep(0.2)
        with open(log) as f:
            content = f.read()
        # attribution log integrity
        ok = all(json.loads(l).get("node") == "CONF" for l in content.splitlines() if l.strip())
        n = len([l for l in content.splitlines() if l.strip()])
        check("C22 attribution log JSONL integrity", ok, f"{n} events")

    print(f"\n{sum(1 for _, ok, _ in results if ok)}/{len(results)} checks passed")
    return 0 if all(ok for _, ok, _ in results) else 1


if __name__ == "__main__":
    sys.exit(main())
