#!/usr/bin/env python3
"""tests/official-cli/lab/configserver.py — LAB ONLY.

The lab's stand-in for the official client's configuration service
(cli.speedtest.net). Inside the isolated network namespace the client
cannot reach the real platform; this server answers the ONE endpoint
the CLI needs before any measurement:

    GET /api/cli/config?appName=...&appVersion=...&deviceId=...

Two modes:

* SERVE (default): answers with the archived configuration document
  (lab/cli-config.json — the real app/suite blocks verbatim + a
  PROJECT-OWNED lab server entry). The licenseKey in that document is
  the lab-minted offline key (see report/V68_LICENSE_RE.md) — no platform
  contact of any kind.

* RELAY (LAB_RELAY_DIR set): the client's own bootstrap request is
  passed through verbatim — query string and User-Agent — to the real
  configuration service by an out-of-namespace helper (relay-fetch.py),
  and the platform's response is served back byte-for-byte. This exists
  ONLY because the official client refuses to run without a
  platform-issued license key; the measurement traffic itself still
  goes exclusively to the lab daemon (default-deny egress is unchanged
  inside the namespace). Publication attempts are refused with 503 in
  both modes.

Run inside the netns (see run-netns.sh): binds 127.0.0.1:443 with the
lab certificate covering cli.speedtest.net.
"""
import http.server, ssl, json, os, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
CONFIG = os.path.join(HERE, "cli-config.json")
LOGPATH = os.environ.get("LAB_CONFIG_LOG", "/dev/null")
RELAY_DIR = os.environ.get("LAB_RELAY_DIR")  # set => relay mode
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

    def _relay_fetch(self):
        """Hand the client's own request to the out-of-namespace helper and
        wait (bounded) for the platform's response file."""
        req = {"path": self.path, "ua": self.headers.get("User-Agent")}
        with open(os.path.join(RELAY_DIR, "request.json"), "w") as f:
            json.dump(req, f)
        resp_path = os.path.join(RELAY_DIR, "response.json")
        deadline = time.time() + 25
        while time.time() < deadline:
            if os.path.exists(resp_path):
                try:
                    with open(resp_path, "rb") as f:
                        return f.read()
                except Exception:
                    pass
            time.sleep(0.05)
        return None

    def do_GET(self):
        if "/api/cli/config" in self.path:
            if RELAY_DIR:
                body = self._relay_fetch()
                if body is not None:
                    # The platform does not know the project-owned lab
                    # server id (999001), so its answer carries no server
                    # list — splice the lab's own entry in. Everything
                    # else (the platform-issued licenseKey, the auth
                    # token, the suite settings) is served verbatim.
                    try:
                        doc = json.loads(body)
                        lab_srv = json.load(open(CONFIG))["servers"]
                        if not doc.get("servers"):
                            doc["servers"] = lab_srv
                        body = json.dumps(doc, indent=1).encode() + b"\n"
                    except Exception:
                        pass
                    self._send(200, body)
                    self._log(200)
                    return
                self._send(503, '{"error":"LAB: relay timeout"}')
                self._log(503)
                return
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
    print("lab config service up on 127.0.0.1:%d (relay=%s)" % (port, bool(RELAY_DIR)), flush=True)
    srv.serve_forever()

if __name__ == "__main__":
    main()
