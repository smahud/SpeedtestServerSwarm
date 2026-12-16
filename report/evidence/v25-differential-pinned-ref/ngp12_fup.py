#!/usr/bin/env python3
import socket, sys, time, json

PORT = int(sys.argv[1])

def connect():
    s = socket.create_connection(("127.0.0.1", PORT), timeout=12)
    s.settimeout(12)
    return s

def rt(s, line):
    s.sendall(line.encode())
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    return buf.decode().strip()

def case_upload_during_stream():
    """Stats first, upload starts 1s later."""
    s = connect()
    hello = rt(s, "HI bbbbbbbb-1111-4222-8333-00000000000f\n")
    t0 = time.monotonic()
    s.sendall(b"UPLOAD_STATS 4000 200 0\n")
    # read ack only up to first newline
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    ack = buf.decode().strip()
    # at t=1s send an UPLOAD command with payload
    time.sleep(1.0)
    cmd = b"UPLOAD 300000\n"
    s.sendall(cmd + b"X" * (300000 - len(cmd)))
    events = []
    deadline = t0 + 14.0
    s.settimeout(0.2)
    close_kind = None
    while time.monotonic() < deadline:
        try:
            b = s.recv(65536)
        except socket.timeout:
            continue
        except ConnectionResetError:
            close_kind = "rst"; break
        if not b:
            close_kind = "eof"; break
        now = round(time.monotonic() - t0, 3)
        for ln in b.decode("utf-8", "replace").split("\n"):
            if ln.strip():
                events.append([now, ln.strip()])
    total = round(time.monotonic() - t0, 3)
    s.close()
    return {"hello": hello, "ack": ack, "close_kind": close_kind, "ended_at_s": total,
            "line_total": len(events), "lines": events[:5] + ["..."] + events[-5:]}

def case_quiet_close_timing(interval):
    """No upload at all; measure exact close delay after ack."""
    s = connect()
    hello = rt(s, "HI bbbbbbbb-1111-4222-8333-0000000000%02d\n" % interval)
    t0 = time.monotonic()
    s.sendall(("UPLOAD_STATS 8000 %d 0\n" % interval).encode())
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    s.settimeout(0.05)
    close_kind = None
    deadline = t0 + 12.0
    while time.monotonic() < deadline:
        try:
            b = s.recv(4096)
        except socket.timeout:
            continue
        except ConnectionResetError:
            close_kind = "rst"; break
        if not b:
            close_kind = "eof"; break
    total = round(time.monotonic() - t0, 3)
    s.close()
    return {"interval": interval, "close_kind": close_kind, "close_after_s": total}

def case_idx(idx):
    """Does i start from the passed idx?"""
    s = connect()
    hello = rt(s, "HI bbbbbbbb-1111-4222-8333-0000000000e0\n")
    cmd = b"UPLOAD 200000\n"
    s.sendall(cmd)
    s.sendall(b"X" * (200000 - len(cmd)))
    up = b""
    while not up.endswith(b"\n"):
        b = s.recv(65536)
        if not b: break
        up += b
    s.sendall(("UPLOAD_STATS 1500 100 %d\n" % idx).encode())
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    events = []
    deadline = time.monotonic() + 1.6
    s.settimeout(0.2)
    while time.monotonic() < deadline:
        try:
            b = s.recv(65536)
        except socket.timeout:
            continue
        except ConnectionResetError:
            break
        if not b: break
        for ln in b.decode("utf-8", "replace").split("\n"):
            if ln.strip():
                events.append(ln.strip())
    s.close()
    return {"idx_arg": idx, "first_lines": events[:4]}

out = {
  "F_upload_during_stream": case_upload_during_stream(),
  "G_quiet_int100": case_quiet_close_timing(100),
  "G_quiet_int200": case_quiet_close_timing(200),
  "G_quiet_int500": case_quiet_close_timing(500),
  "H_idx7": case_idx(7),
  "H_idx0": case_idx(0),
}
print(json.dumps(out, indent=1))
