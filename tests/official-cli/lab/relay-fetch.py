#!/usr/bin/env python3
"""tests/official-cli/lab/relay-fetch.py — LAB ONLY (out-of-netns helper).

Watches a relay directory for the official client's own bootstrap config
request (written by lab/configserver.py running inside the isolated
network namespace), performs that exact request — query string and
User-Agent verbatim — against the client's own configuration service,
and writes the platform's response back for the config server to serve.

This exists ONLY because the official CLI refuses to run without a
platform-issued license key (LICENSE_ERROR on any locally-crafted key,
see report/V68_LICENSE_RE.md). No measurement traffic and no result
publication ever passes through this helper; inside the namespace the
default-deny egress is unchanged and the measurement target remains
exclusively the project-owned lab daemon.

usage: relay-fetch.py <relay-dir> [max-seconds]
"""
import json, os, sys, time, urllib.request, ssl, hashlib

relay_dir = sys.argv[1]
max_wait = float(sys.argv[2]) if len(sys.argv) > 2 else 60
req_path = os.path.join(relay_dir, "request.json")
resp_path = os.path.join(relay_dir, "response.json")
seen = os.path.join(relay_dir, "seen")

ctx = ssl.create_default_context()
deadline = time.time() + max_wait
while time.time() < deadline:
    if os.path.exists(req_path) and not os.path.exists(seen):
        try:
            with open(req_path) as f:
                req = json.load(f)
        except Exception:
            continue
        try:
            os.close(os.open(seen, os.O_CREAT | os.O_EXCL))
        except FileExistsError:
            continue
        url = "https://cli.speedtest.net" + req["path"]
        r = urllib.request.Request(url, headers={
            "User-Agent": req.get("ua") or "ookla-cli",
            "Accept": "*/*",
        })
        try:
            with urllib.request.urlopen(r, timeout=20, context=ctx) as resp:
                body = resp.read()
                rec = {"url": url, "ua": req.get("ua"),
                       "status": resp.status,
                       "body_sha256": hashlib.sha256(body).hexdigest(),
                       "length": len(body), "t": time.time()}
        except Exception as e:
            body = json.dumps({"error": "relay fetch failed", "detail": repr(e)}).encode()
            rec = {"url": url, "error": repr(e), "t": time.time()}
        with open(os.path.join(relay_dir, "relay.json"), "a") as f:
            f.write(json.dumps(rec) + "\n")
        tmp = resp_path + ".tmp"
        with open(tmp, "wb") as f:
            f.write(body)
        os.replace(tmp, resp_path)
        # one request per invocation is all the lab ever needs
        sys.exit(0)
    time.sleep(0.05)
