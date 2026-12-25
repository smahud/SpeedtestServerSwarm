#!/usr/bin/env python3
"""v45_live_run.py — genuine registered-endpoint official-client run
(V22 lane, P1-ratified nonpublishing instrument), with server-side
attribution read back from the live fleet daemon via MCP uaeg.

Lane (V38 live-runs-2026-12-24.md §2 precedent, P1 option (a) ratified
2026-12-25): stock official CLI, live config over the real internet,
real DNS for the registered endpoint; ONLY results.speedtest.net is
refused at loopback inside a user+mount namespace (nonpublishing;
persisted=false verified from the client's own result JSON).

Steps:
  1. probe the live endpoint (read-only, from the sandbox)
  2. snapshot the daemon's metrics.jsonl offset on VPS-1 (via uaeg)
  3. run the official client (nonpublishing)
  4. read back the metrics window (via uaeg) — server-side attribution
  5. write evidence bundle: client stdout/stderr/exit + metrics window +
     analysis.json
"""
import argparse
import hashlib
import json
import os
import subprocess
import sys
import time

REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"
VPS1_MCP = ("VPS-1", "https://speedtest.lumajangnetworks.my.id:3902/mcp",
             "uaeg_VeGAlPzOSHpXKoAp1HA3QVdt3ZCVoQbqS2jDFguRmt4")
CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


# ---------------------------------------------------------------- uaeg MCP

def rpc(url, token, method, params, timeout=60, session=None, want_id=True):
    import ssl
    import urllib.request
    payload = {"jsonrpc": "2.0", "method": method}
    if params is not None:
        payload["params"] = params
    if want_id:
        payload["id"] = 1
    req = urllib.request.Request(url, data=json.dumps(payload).encode(), method="POST")
    req.add_header("Content-Type", "application/json")
    req.add_header("Accept", "application/json, text/event-stream")
    req.add_header("Authorization", "Bearer " + token)
    if session:
        req.add_header("Mcp-Session-Id", session)
    ctx = ssl.create_default_context()
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    with urllib.request.urlopen(req, timeout=timeout, context=ctx) as r:
        body = r.read().decode()
        sid = r.headers.get("Mcp-Session-Id")
        ctype = r.headers.get("Content-Type", "")
        out = {}
        if "text/event-stream" in ctype:
            for line in body.splitlines():
                if line.startswith("data:"):
                    try:
                        out = json.loads(line[5:].strip())
                    except ValueError:
                        continue
        else:
            try:
                out = json.loads(body)
            except ValueError:
                out = {}
        return out, sid


def unwrap(env):
    if isinstance(env, dict) and isinstance(env.get("result"), dict):
        return env["result"]
    return {}


def uaeg_exec(cmd, timeout=45):
    name, url, token = VPS1_MCP
    _, sid = rpc(url, token, "initialize", {
        "protocolVersion": "2024-11-05", "capabilities": {},
        "clientInfo": {"name": "v45-live-run", "version": "1.0"}})
    try:
        rpc(url, token, "notifications/initialized", None, session=sid, want_id=False)
    except Exception:
        pass
    tools = unwrap(rpc(url, token, "tools/list", {}, session=sid)[0])
    exec_tool = next(t for t in tools["tools"] if "exec" in t.get("name", ""))
    props = exec_tool.get("inputSchema", {}).get("properties", {})
    args = {}
    for k in props.keys():
        if k in ("command", "cmd", "script"):
            args[k] = cmd
        elif k in ("timeout", "timeout_sec", "timeoutSec"):
            args[k] = timeout
    res = unwrap(rpc(url, token, "tools/call",
                     {"name": exec_tool["name"], "arguments": args},
                     session=sid)[0])
    for c in res.get("content", []):
        if c.get("type") == "text":
            return json.loads(c["text"])
    return {}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--label", required=True)
    ap.add_argument("--timeout", type=int, default=180)
    args = ap.parse_args()
    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)

    digest = sha256_file(args.bin)
    version = next((v for v, pin in CLIENT_PINS.items() if digest == pin), None)
    if version is None:
        print("REFUSING: client binary not pinned:", digest)
        sys.exit(2)
    print(f"[pin] {version} ({digest[:16]}…) OK")

    # 1. endpoint probe (read-only)
    import socket
    ip = socket.gethostbyname(REGISTERED_HOST)
    print(f"[dns] {REGISTERED_HOST} -> {ip}")
    probe = subprocess.run(
        ["bash", "-c",
         f"timeout 8 bash -c 'exec 3<>/dev/tcp/{ip}/8080 && echo TCP-OPEN'"],
        capture_output=True, text=True)
    print("[probe]", probe.stdout.strip() or probe.stderr.strip()[:80])

    # 2. daemon metrics offset snapshot (server-side attribution start)
    off = uaeg_exec(
        "wc -c /var/lib/speedtestserver-node/metrics.jsonl 2>/dev/null | awk '{print $1}'; "
        "date -u '+%Y-%m-%dT%H:%M:%SZ'")
    offset_before = off.get("stdout", "0\n").strip().splitlines()[0]
    print(f"[server] metrics offset before: {offset_before}")

    # 3. run the official client (nonpublishing instrument)
    hosts_path = os.path.join(outdir, "hosts.override")
    with open(hosts_path, "w") as f:
        f.write("127.0.0.1\tlocalhost\n")
        f.write("::1\tlocalhost ip6-localhost ip6-loopback\n")
        f.write("fe00::0\tip6-localnet\n")
        f.write("fe00::0\tip6-mcastprefix\n")
        f.write("fe00::1\tip6-allnodes\n")
        f.write("fe00::2\tip6-allrouters\n")
        f.write(f"127.0.0.1\t{RESULTS_HOST}   # non-publishing refused\n")
    home = os.path.join(outdir, "home")
    os.makedirs(home, exist_ok=True)
    bin_abs = os.path.abspath(args.bin)
    inner = (f"mount --bind {hosts_path} /etc/hosts && "
             f"exec {bin_abs} --accept-license --accept-gdpr "
             f"-o {REGISTERED_HOST} -f json")
    cmd = ["unshare", "-Urm", "--propagation", "private", "bash", "-c", inner]
    env = dict(os.environ)
    env["HOME"] = home
    stdout_path = os.path.join(outdir, "client-stdout.json")
    stderr_path = os.path.join(outdir, "client-stderr.txt")
    t0 = time.time()
    with open(stdout_path, "w") as so, open(stderr_path, "w") as se:
        p = subprocess.Popen(cmd, cwd=outdir, env=env, stdout=so, stderr=se)
        try:
            exit_code = p.wait(timeout=args.timeout)
        except subprocess.TimeoutExpired:
            p.kill()
            p.wait()
            exit_code = -1
    elapsed = time.time() - t0
    print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")

    # 4. server-side attribution window read-back
    time.sleep(1.5)
    win = uaeg_exec(
        f"tail -c +{int(offset_before) + 1} /var/lib/speedtestserver-node/"
        f"metrics.jsonl 2>/dev/null | head -6000; "
        "date -u '+%Y-%m-%dT%H:%M:%SZ'")
    metrics_window = win.get("stdout", "")
    with open(os.path.join(outdir, "daemon-metrics-window.jsonl"), "w") as f:
        f.write(metrics_window)

    # 5. analysis
    result = {}
    try:
        with open(stdout_path) as f:
            for line in f:
                line = line.strip()
                if line.startswith("{"):
                    d = json.loads(line)
                    if d.get("type") == "result":
                        result = d
    except FileNotFoundError:
        pass
    srv_events = []
    for line in metrics_window.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            srv_events.append(json.loads(line))
        except json.JSONDecodeError:
            pass
    # per-uuid attribution (1.2.0.84 clients register the session uuid on
    # the daemon; 1.3.0.102 JWT-form hello does not — recorded honestly)
    per_uuid = {}
    for e in srv_events:
        u = e.get("uuid")
        if not u:
            continue
        d = per_uuid.setdefault(u, {"dl_done": 0, "ul_done": 0,
                                    "udp_loss": 0, "events": 0})
        d["events"] += 1
        if e.get("event") in ("dl_done", "ul_done"):
            d[e["event"]] += e.get("bytes", 0)
        if e.get("event") == "udp_loss":
            d["udp_loss"] += 1
    unattributed = {"dl_done": sum(e.get("bytes", 0) for e in srv_events
                                    if e.get("event") == "dl_done" and not e.get("uuid")),
                    "ul_done": sum(e.get("bytes", 0) for e in srv_events
                                    if e.get("event") == "ul_done" and not e.get("uuid")),
                    "count": sum(1 for e in srv_events
                                  if e.get("event") in ("dl_done", "ul_done")
                                  and not e.get("uuid"))}
    dl_bytes = sum(e.get("bytes", 0) for e in srv_events
                   if e.get("event") == "dl_done")
    ul_bytes = sum(e.get("bytes", 0) for e in srv_events
                   if e.get("event") == "ul_done")
    sessions = sorted({e.get("uuid") for e in srv_events if e.get("uuid")})
    analysis = {
        "label": args.label,
        "lane": "genuine-registered-endpoint (V22) + nonpublishing instrument "
                "(P1 option a, ratified 2026-12-25)",
        "client_version": version,
        "client_sha256": digest,
        "registered_server_id": result.get("server", {}).get("id"),
        "client": {
            "exit_code": exit_code,
            "elapsed_s": round(elapsed, 1),
            "persisted": (result.get("result", {}) or {}).get("persisted"),
            "result_id": (result.get("result", {}) or {}).get("id"),
            "server_ip": result.get("server", {}).get("ip"),
            "server_host": result.get("server", {}).get("host"),
            "dl_bytes": result.get("download", {}).get("bytes"),
            "ul_bytes": result.get("upload", {}).get("bytes"),
            "packet_loss": result.get("packetLoss"),
            "ping_latency": result.get("ping", {}).get("latency"),
        },
        "server_side": {
            "metrics_offset_before": int(offset_before),
            "window_events": len(srv_events),
            "dl_done_bytes": dl_bytes,
            "ul_done_bytes": ul_bytes,
            "sessions": sessions,
            "per_uuid": per_uuid,
            "unattributed_payload": unattributed,
        },
    }
    with open(os.path.join(outdir, "analysis.json"), "w") as f:
        json.dump(analysis, f, indent=1)
    print(json.dumps(analysis, indent=1))


if __name__ == "__main__":
    main()
