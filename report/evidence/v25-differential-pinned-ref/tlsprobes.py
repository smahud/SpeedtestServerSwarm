#!/usr/bin/env python3
# TLS-lane Host validation probes with SNI.
import socket, ssl, sys, json

PORT = int(sys.argv[1])

def tls_probe(host_header, sni, target="/getip"):
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    s = socket.create_connection(("127.0.0.1", PORT), timeout=6)
    try:
        s = ctx.wrap_socket(s, server_hostname=sni)
        if host_header is None:
            req = f"GET {target} HTTP/1.1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
        else:
            req = f"GET {target} HTTP/1.1\r\nHost: {host_header}\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
        s.sendall(req.encode())
        s.settimeout(4)
        buf = b""
        try:
            while True:
                b = s.recv(65536)
                if not b: break
                buf += b
        except Exception:
            pass
        return buf.split(b"\r\n")[0].decode("utf-8", "replace") or "<empty>"
    except Exception as e:
        return f"ERR {type(e).__name__}: {str(e)[:60]}"
    finally:
        try: s.close()
        except Exception: pass

DOM = "speedtest.lumajangnetworks.my.id"
out = {
    "tls_sni_match_host_mismatch": tls_probe("evil.example.com", DOM),
    "tls_sni_match_host_match": tls_probe(DOM, DOM),
    "tls_sni_match_host_missing": tls_probe(None, DOM),
    "tls_sni_mismatch_host_match": tls_probe(DOM, "other.example.org"),
    "tls_sni_evil_host_evil": tls_probe("evil.example.com", "evil.example.com"),
    "tls_sni_match_host_ip": tls_probe("127.0.0.1", DOM),
}
print(json.dumps(out, indent=1))
