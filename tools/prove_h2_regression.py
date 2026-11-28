#!/usr/bin/env python3
"""Prove the v1.1.0 ALPN-h2 regression: negotiated h2 + HTTP/2 preface
must get a SETTINGS frame; production answers 'ERROR\\n' (NetGauge error
line) instead — a real h2 client (tester/browser) cannot work."""
import socket, ssl
HOST, PORT, SNI = "45.126.249.250", 8080, "speedtest.lumajangnetworks.my.id"

ctx = ssl.create_default_context()
ctx.set_alpn_protocols(["h2"])
raw = socket.create_connection((HOST, PORT), 10); raw.settimeout(8)
tls = ctx.wrap_socket(raw, server_hostname=SNI)
print("negotiated ALPN:", tls.selected_alpn_protocol())
# HTTP/2 client preface: magic + empty SETTINGS frame
tls.sendall(b"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n" + b"\x00\x00\x00\x04\x00\x00\x00\x00\x00")
resp = tls.recv(128)
ok_h2 = resp[:1] == b"\x00"  # frame header starts with length byte, not 'ERROR'/'HTTP'
print(f"server answer: {resp[:24]!r}")
print("VERDICT:", "H2-BROKEN (answers NetGauge ERROR to h2 preface)" if not ok_h2 else "h2 works")
tls.close()
