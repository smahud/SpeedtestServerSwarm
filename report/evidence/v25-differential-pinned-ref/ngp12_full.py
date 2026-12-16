#!/usr/bin/env python3
import socket, sys, time, json

PORT = int(sys.argv[1])

def capture(uuid, dur, interval, idx, pre_upload):
    s = socket.create_connection(("127.0.0.1", PORT), timeout=10)
    s.settimeout(10)
    def rt(line):
        s.sendall(line.encode())
        buf = b""
        while not buf.endswith(b"\n"):
            b = s.recv(4096)
            if not b: break
            buf += b
        return buf.decode().strip()
    hello = rt(f"HI {uuid}\n")
    upload_reply = None
    if pre_upload > 0:
        n = pre_upload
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
        upload_reply = up.decode().strip()
    t0 = time.monotonic()
    s.sendall(f"UPLOAD_STATS {dur} {interval} {idx}\n".encode())
    ack = b""
    while not ack.endswith(b"\n"):
        b = s.recv(4096)
        if not b: break
        ack += b
    events = []
    deadline = t0 + dur/1000.0 + 6.0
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
    total_t = round(time.monotonic() - t0, 3)
    s.close()
    return {"hello": hello, "upload_reply": upload_reply, "ack": ack.decode().strip(),
            "close_kind": close_kind, "ended_at_s": total_t, "line_total": len(events),
            "all_lines": events}

out = {}
out["A_upload200k_dur2000_int200"] = capture("aaaaaaaa-1111-4222-8333-000000000001", 2000, 200, 0, 200000)
out["B_upload200k_dur2000_int300"] = capture("aaaaaaaa-1111-4222-8333-000000000002", 2000, 300, 0, 200000)
out["C_upload200k_dur3000_int500"] = capture("aaaaaaaa-1111-4222-8333-000000000003", 3000, 500, 0, 200000)
out["D_upload50k_dur2000_int100"] = capture("aaaaaaaa-1111-4222-8333-000000000004", 2000, 100, 0, 50000)
out["E_upload1m_dur4000_int1000"] = capture("aaaaaaaa-1111-4222-8333-000000000005", 4000, 1000, 0, 1000000)
print(json.dumps(out, indent=1))
