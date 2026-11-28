#!/usr/bin/env python3
"""Public-side TLS certificate audit for both VPS speedtest endpoints.
Connects like a strict browser/tester: full chain validation against system
CAs, checks SAN, expiry, protocol floor, ALPN, and chain completeness."""
import socket, ssl, sys, datetime

TARGETS = [
    ("VPS-1", "45.126.249.250", 8080, "speedtest.lumajangnetworks.my.id"),
    ("VPS-0", "speedtest.yapsidarussalam.or.id", 8080, "speedtest.yapsidarussalam.or.id"),
]

def audit(tag, host, port, sni):
    print(f"=== {tag}: {sni}:{port} ({host})")
    try:
        # 1) strict, chain-validating handshake (no InsecureSkipVerify)
        ctx = ssl.create_default_context()
        ctx.set_alpn_protocols(["h2", "http/1.1"])
        raw = socket.create_connection((host, port), timeout=12)
        raw.settimeout(12)
        tls = ctx.wrap_socket(raw, server_hostname=sni)
        cert = tls.getpeercert()
        subject = {d[0][0]: d[0][1] for r in cert.get("subject", ()) for d in [r] for _ in [0]}
        issuer = dict(x[0] for x in cert.get("issuer", ()))
        not_after = cert.get("notAfter")
        expires = datetime.datetime.strptime(not_after, "%b %d %H:%M:%S %Y GMT")
        days = (expires - datetime.datetime.utcnow()).days
        sans = [v for k, v in cert.get("subjectAltName", ()) for _ in [k]]
        print(f"  issuer   : {issuer.get('organizationName', issuer.get('commonName','?'))}")
        print(f"  expiry   : {not_after}  ({days} hari lagi)")
        print(f"  SAN      : {sans}")
        print(f"  TLS ver  : {tls.version()} | cipher: {tls.cipher()[0]}")
        print(f"  ALPN     : {tls.selected_alpn_protocol() or '(tidak dinegosiasikan)'}")
        # 2) HTTP/1.1 over the same TLS session (the daemon surface)
        tls.sendall(f"GET /hi HTTP/1.1\r\nHost: {sni}\r\nUser-Agent: Firefox/2.0.0.3\r\nConnection: close\r\n\r\n".encode())
        resp = tls.recv(200)
        line1 = resp.split(b"\r\n")[0].decode(errors="replace")
        body = resp.split(b"\r\n\r\n", 1)[1][:40].decode(errors="replace") if b"\r\n\r\n" in resp else ""
        print(f"  HTTPS GET /hi: {line1} | body: {body!r}")
        tls.close()
        ok = days > 7 and resp.startswith(b"HTTP/1.1 200")
        print(f"  VERDICT  : {'OK' if ok else 'PERLU TINDAKAN'}")
        return ok
    except Exception as e:
        print(f"  GAGAL: {type(e).__name__}: {e}")
        return False

rc = 0
for t in TARGETS:
    if not audit(*t):
        rc = 1
    print()
sys.exit(rc)
