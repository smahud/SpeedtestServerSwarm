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

def tcp_upload(s, n):
    cmd = b"UPLOAD %d\n" % n
    s.sendall(cmd)
    rest = n - len(cmd)
    if rest > 0:
        s.sendall(b"X" * rest)
    up = b""
    while not up.endswith(b"\n"):
        b = s.recv(65536)
        if not b: break
        up += b
    return up.decode().strip()

def stats_lines(uuid, dur_ms, read_s, idx=0, interval=100):
    s = connect()
    hello = rt(s, "HI %s\n" % uuid)
    t0 = time.monotonic()
    s.sendall(("UPLOAD_STATS %d %d %d\n" % (dur_ms, interval, idx)).encode())
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    events = []
    deadline = t0 + read_s
    s.settimeout(0.2)
    while time.monotonic() < deadline:
        try:
            b = s.recv(65536)
        except socket.timeout:
            continue
        except ConnectionResetError:
            break
        if not b:
            break
        for ln in b.decode("utf-8", "replace").split("\n"):
            if ln.strip():
                events.append(ln.strip())
    s.close()
    return {"hello": hello, "lines": events[:6], "n_lines": len(events)}

def multi_cmd_b(uuid, sizes):
    """Multiple UPLOAD commands on ONE connection, then stats on the SAME conn."""
    s = connect()
    hello = rt(s, "HI %s\n" % uuid)
    replies = [tcp_upload(s, n) for n in sizes]
    t0 = time.monotonic()
    s.sendall(b"UPLOAD_STATS 1500 100 0\n")
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    events = []
    deadline = t0 + 1.3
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
    return {"uuid": uuid, "sizes": sizes, "upload_replies": replies, "lines": events[:4]}

def http_upload_then_tcp_stats(uuid, n):
    """HTTP POST /upload?guid= on another conn, then TCP stats b on a fresh conn."""
    import urllib.request, urllib.error
    url = "http://127.0.0.1:%d/upload?guid=%s" % (PORT, uuid)
    data = b"Z" * n
    req = urllib.request.Request(url, data=data, method="POST",
        headers={"Host": "speedtest.lumajangnetworks.my.id", "User-Agent": "probe", "Content-Length": str(n)})
    try:
        resp = urllib.request.urlopen(req, timeout=8)
        http_status = resp.status
        http_body = resp.read(200).decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        http_status = e.code
        http_body = e.read(200).decode("utf-8", "replace")
    st = stats_lines(uuid, 1200, 1.2)
    return {"http_status": http_status, "http_body": http_body[:120], "stats": st}

def single_b(uuid, n):
    s = connect()
    hello = rt(s, "HI %s\n" % uuid)
    reply = tcp_upload(s, n)
    t0 = time.monotonic()
    s.sendall(b"UPLOAD_STATS 1500 100 0\n")
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        buf += b
    events = []
    deadline = t0 + 1.3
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
    return {"n": n, "upload_reply": reply, "lines": events[:3]}

out = {}
out["S70k"]   = single_b("cccccccc-1111-4222-8333-000000000001", 70000)
out["S131k"]  = single_b("cccccccc-1111-4222-8333-000000000002", 131072)
out["S66k"]   = single_b("cccccccc-1111-4222-8333-000000000003", 66000)
out["S65502"] = single_b("cccccccc-1111-4222-8333-000000000004", 65502)
out["S65503"] = single_b("cccccccc-1111-4222-8333-000000000005", 65503)
out["M2x200k"] = multi_cmd_b("cccccccc-1111-4222-8333-000000000006", [200000, 200000])
out["M70k_300k"] = multi_cmd_b("cccccccc-1111-4222-8333-000000000007", [70000, 300000])
out["HTTP_300k_TCPstats"] = http_upload_then_tcp_stats("cccccccc-1111-4222-8333-000000000008", 300000)
out["HTTP_300k_TCPstats2"] = http_upload_then_tcp_stats("cccccccc-1111-4222-8333-000000000009", 300000)
print(json.dumps(out, indent=1))
