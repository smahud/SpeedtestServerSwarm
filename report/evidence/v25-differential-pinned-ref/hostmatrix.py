#!/usr/bin/env python3
# Focused HEP-18 trigger matrix against a running daemon.
import socket, sys, json

PORT = int(sys.argv[1])
UUID = "66666666-7777-4888-9999-555555555555"

def http(host, target="/getip", extra="", timeout=5.0):
    if host is None:
        req = f"GET {target} HTTP/1.1\r\nUser-Agent: probe\r\n{extra}\r\n"
    else:
        req = f"GET {target} HTTP/1.1\r\nHost: {host}\r\nUser-Agent: probe\r\n{extra}\r\n"
    s = socket.create_connection(("127.0.0.1", PORT), timeout=timeout)
    try:
        s.sendall(req.encode())
        s.settimeout(timeout)
        buf = b""
        try:
            while True:
                b = s.recv(65536)
                if not b: break
                buf += b
        except socket.timeout:
            pass
        return buf.split(b"\r\n")[0].decode("utf-8", "replace") or "<empty>"
    finally:
        s.close()

cases = {
    "host_ip_literal": lambda: http("127.0.0.1"),
    "host_ip_with_port": lambda: http("127.0.0.1:%d" % PORT),
    "host_dns_with_port": lambda: http("evil.example.com:%d" % PORT),
    "host_uppercase": lambda: http("EVIL.EXAMPLE.COM"),
    "host_trailing_dot": lambda: http("evil.example.com."),
    "host_empty_value": lambda: http("", extra="X-Pad: 1\r\n"),
    "target_root": lambda: http("evil.example.com", "/"),
    "target_hi": lambda: http("evil.example.com", "/hi"),
    "target_ws": lambda: http("evil.example.com", "/ws"),
    "matching_ok": lambda: http("speedtest.lumajangnetworks.my.id"),
    "matching_sub": lambda: http("www.speedtest.lumajangnetworks.my.id"),
    "post_method": lambda: http("evil.example.com", "/upload?guid=%s" % UUID, extra="Content-Length: 0\r\n"),
}
out = {}
for name, fn in cases.items():
    try:
        out[name] = fn()
    except Exception as e:
        out[name] = f"ERR {type(e).__name__}"
print(json.dumps(out, indent=1))
