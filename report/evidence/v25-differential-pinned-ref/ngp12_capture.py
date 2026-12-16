#!/usr/bin/env python3
# Focused NGP-12 TCP capture: full line log with timestamps.
import socket, sys, time, json

PORT = int(sys.argv[1])
UUID = "88888888-9999-4aaa-bbbb-cccccccccccc"

def capture(dur, interval, idx, pre_upload=0, read_extra=1.5):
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
    hello = rt(f"HI {UUID}\n")
    upload_reply = None
    if pre_upload > 0:
        n = pre_upload
        s.sendall(b"UPLOAD %d\n" % n)
        line_len = len(b"UPLOAD %d\n" % n)
        rest = n - line_len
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
    events = []  # (t_rel_s, line)
    ack_t = time.monotonic() - t0
    deadline = t0 + dur/1000.0 + read_extra + 4
    s.settimeout(0.2)
    close_kind = None
    while time.monotonic() < deadline:
        try:
            b = s.recv(8192)
        except socket.timeout:
            continue
        except ConnectionResetError:
            close_kind = "rst"; break
        if not b:
            close_kind = "eof"; break
        now = round(time.monotonic() - t0, 3)
        for ln in b.decode("utf-8", "replace").split("\n"):
            if ln.strip():
                events.append((now, ln.strip()))
    total_t = round(time.monotonic() - t0, 3)
    s.close()
    return {
        "hello": hello, "upload_reply": upload_reply, "ack": ack.decode().strip(),
        "ack_at_s": round(ack_t, 3), "close_kind": close_kind, "ended_at_s": total_t,
        "line_total": len(events),
        "lines": events[:8] + (["..."] if len(events) > 16 else []) + events[-8:] if len(events) > 16 else events,
    }

out = {
  "q1_upload_2000_200_after_upload200k": capture(2000, 200, 0, pre_upload=200000, read_extra=3.0),
}
print(json.dumps(out, indent=1))
