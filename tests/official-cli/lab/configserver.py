#!/usr/bin/env python3
"""tests/official-cli/lab/configserver.py — LAB ONLY.

The lab's stand-in for the official client's configuration service
(cli.speedtest.net). Inside the isolated network namespace the client
cannot reach the real platform; this server answers the ONE endpoint
the CLI needs before any measurement:

    GET /api/cli/config?appName=...&appVersion=...&deviceId=...

It answers with the archived configuration document
(lab/cli-config.json — the archived app/suite shape + a PROJECT-OWNED
lab server entry; the licenseKey field is a placeholder). No platform
contact of any kind occurs (the V68 relay mode was removed by V69 §4.2
— see quarantine/README.md): the official client's license key is
session-bound, so this document deliberately produces the honest
LICENSE_ERROR negative result inside the isolated lab. Publication
attempts are refused with 503.

Run inside the netns (see run-netns.sh): binds 127.0.0.1:443 with the
lab certificate covering cli.speedtest.net.
"""
import http.server, ssl, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
CONFIG = os.path.join(HERE, "cli-config.json")
LOGPATH = os.environ.get("LAB_CONFIG_LOG", "/dev/null")
LOG = open(LOGPATH, "a")

class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def _log(self, code):
        try:
            rec = {"t": time.time(), "host": self.headers.get("Host"),
                   "method": self.command, "path": self.path, "code": code,
                   "ua": self.headers.get("User-Agent")}
            LOG.write(json.dumps(rec) + "\n")
            LOG.flush()
        except Exception:
            pass

    def _send(self, code, body=b"{}", ctype="application/json"):
        b = body.encode() if isinstance(body, str) else body
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(b)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(b)

    def do_GET(self):
        if "/api/cli/config" in self.path:
            with open(CONFIG, "rb") as f:
                doc = json.loads(f.read())
            body = json.dumps(doc, indent=1).encode() + b"\n"
            self._send(200, body)
            self._log(200)
            return
        self._send(404)
        self._log(404)

    def do_POST(self):
        host = (self.headers.get("Host") or "")
        # publication is refused in the lab: the same shape the official
        # web lab stub uses (503, application/json)
        if "results" in host or "save" in self.path.lower():
            self._send(503, '{"error":"LAB: publishing refused"}')
            self._log(503)
            return
        self._send(404)
        self._log(404)

def main():
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 443
    cert = sys.argv[2] if len(sys.argv) > 2 else "/tmp/official-cli-netns/certs/config.crt"
    key = sys.argv[3] if len(sys.argv) > 3 else "/tmp/official-cli-netns/certs/leaf.key"
    srv = http.server.ThreadingHTTPServer(("127.0.0.1", port), H)
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(cert, key)
    srv.socket = ctx.wrap_socket(srv.socket, server_side=True)
    print("lab config service up on 127.0.0.1:%d" % port, flush=True)
    srv.serve_forever()

if __name__ == "__main__":
    main()
