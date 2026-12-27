#!/usr/bin/env python3
"""V52 Agent3 — server-side control-surface experiment runner.
For each config knob, restart the local OoklaServer with a modified
OoklaServer.properties, probe the client-visible surface, record diffs.
Sandbox-local only."""
import subprocess, time, socket, ssl, sys, json, os, base64, signal

LAB = "/home/z/my-project/work/v52/artifacts/agent3-server/lab"
OUT = "/home/z/my-project/work/v52/artifacts/agent3-server/probe_results_knobs.jsonl"
HOST, PORT = "127.0.0.1", 8080

BASE = """# knob experiment config (agent3)
OoklaServer.tcpPorts = 8080
OoklaServer.udpPorts = 8080
OoklaServer.httpPorts = 8080
OoklaServer.useIPv4 = true
OoklaServer.useIPv6 = false
OoklaServer.addresses = 0.0.0.0
OoklaServer.allowedDomains = *
OoklaServer.excludeDefaultDomains = false
OoklaServer.userAgentFilterEnabled = false
OoklaServer.enableAutoUpdate = false
OoklaServer.binaryAutoUpdate = false
OoklaServer.openFirewall = false
OoklaServer.maxConnections = 100
OoklaServer.maxConnectionSeconds = 3600
OoklaServer.clientAuthToken.denyInvalid = false
logging.loggers.app.name = Application
logging.loggers.app.channel.class = ConsoleChannel
logging.loggers.app.level = information
"""

KNOBS = {
    "K00-baseline": {},
    "K01-allowedDomains": {
        "OoklaServer.allowedDomains": "*.ookla.com, probe.example-test.net",
    },
    "K02-excludeDefaults": {
        "OoklaServer.allowedDomains": "*.ookla.com",
        "OoklaServer.excludeDefaultDomains": "true",
    },
    "K03-uaFilter": {
        "OoklaServer.userAgentFilterEnabled": "true",
    },
    "K04-denyInvalidToken": {
        "OoklaServer.clientAuthToken.denyInvalid": "true",
    },
    "K05-maxConnections2": {
        "OoklaServer.maxConnections": "2",
    },
}

def write_config(overrides):
    lines = []
    seen = set()
    for k, v in overrides.items():
        lines.append(f"{k} = {v}")
        seen.add(k)
    for line in BASE.strip().split("\n"):
        key = line.split(" =")[0]
        if key not in seen:
            lines.append(line)
    with open(f"{LAB}/OoklaServer.properties", "w") as f:
        f.write("\n".join(lines) + "\n")

def stop_server():
    subprocess.run(["pkill", "-9", "-f", "lab/OoklaServer"], capture_output=True)
    time.sleep(1.5)

def start_server(tag):
    log = open(f"{LAB}/server_console_{tag}.log", "w")
    p = subprocess.Popen([f"{LAB}/OoklaServer"], cwd=LAB, stdout=log, stderr=subprocess.STDOUT,
                         start_new_session=True)
    # wait until port listens
    for _ in range(40):
        time.sleep(0.5)
        s = socket.socket()
        if s.connect_ex((HOST, PORT)) == 0:
            s.close()
            return p
        s.close()
    return p

def recv_all(sock, timeout=2.5):
    sock.settimeout(timeout)
    buf = b""
    t0 = time.time()
    try:
        while time.time() - t0 < 6:
            d = sock.recv(65536)
            if not d: break
            buf += d
    except Exception:
        pass
    return buf

def http_get(req, use_tls=False):
    try:
        if use_tls:
            ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
            ctx.check_hostname = False; ctx.verify_mode = ssl.CERT_NONE
            s = ctx.wrap_socket(socket.create_connection((HOST, PORT), timeout=5))
        else:
            s = socket.create_connection((HOST, PORT), timeout=5)
        s.sendall(req)
        r = recv_all(s)
        s.close()
        return r
    except Exception as e:
        return f"EXC:{e}".encode()

def engine(cmd):
    try:
        s = socket.create_connection((HOST, PORT), timeout=5)
        s.sendall(cmd)
        r = recv_all(s)
        s.close()
        return r
    except Exception as e:
        return f"EXC:{e}".encode()

results = []
def rec(knob, case, req, resp):
    results.append({"knob": knob, "case": case, "req": req.decode('latin1')[:200],
                    "resp": resp.decode('latin1')[:1200], "resp_len": len(resp)})
    print(f"[{knob}] {case}: {len(resp)}B {resp[:90]!r}")

def probe_knob(knob):
    # HTTP surface probes sensitive to knobs
    probes = [
        ("GET /crossdomain.xml", b"GET /crossdomain.xml HTTP/1.1\r\nHost: x\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET / (CSP header)",   b"GET / HTTP/1.1\r\nHost: x\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /hello UA=hgo",    b"GET /hello?guid=g HTTP/1.1\r\nHost: x\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /hello UA=curl",   b"GET /hello?guid=g HTTP/1.1\r\nHost: x\r\nUser-Agent: curl/7.68.0\r\nConnection: close\r\n\r\n"),
        ("GET /hello UA=python", b"GET /hello?guid=g HTTP/1.1\r\nHost: x\r\nUser-Agent: Python-urllib/3.10\r\nConnection: close\r\n\r\n"),
        ("GET /hello no-UA",     b"GET /hello?guid=g HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n"),
        ("POST /upload badtoken",b"POST /upload HTTP/1.1\r\nHost: x\r\nUser-Agent: hgo/1.0\r\nContent-Type: application/x-www-form-urlencoded\r\nX-Ookla-Client-Auth-Token: garbage.token.here\r\nContent-Length: 8\r\nConnection: close\r\n\r\nabcdefgh"),
        ("POST /upload notoken", b"POST /upload HTTP/1.1\r\nHost: x\r\nUser-Agent: hgo/1.0\r\nContent-Length: 8\r\nConnection: close\r\n\r\nabcdefgh"),
        ("OPTIONS /upload",      b"OPTIONS /upload HTTP/1.1\r\nHost: x\r\nOrigin: http://web.example-test.net\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /hello Origin",    b"GET /hello?guid=g HTTP/1.1\r\nHost: x\r\nOrigin: http://web.example-test.net\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("POST /upload CORS",    b"POST /upload HTTP/1.1\r\nHost: x\r\nOrigin: http://web.example-test.net\r\nUser-Agent: hgo/1.0\r\nContent-Length: 8\r\nConnection: close\r\n\r\nabcdefgh"),
    ]
    for case, req in probes:
        rec(knob, case, req, http_get(req))
    for case, cmd in [
        ("engine CAPABILITIES", b"CAPABILITIES\n"),
        ("engine HI",            b"HI\n"),
        ("engine GETIP",         b"GETIP\n"),
    ]:
        rec(knob, case, cmd, engine(cmd))
    # maxConnections check: open N conns + 1
    conns = []
    refused = 0
    try:
        for i in range(6):
            c = socket.create_connection((HOST, PORT), timeout=3)
            c.sendall(b"PING 1\n"); recv_all(c, 0.8)
            conns.append(c)
        # try 3 more while held
        for i in range(3):
            try:
                c = socket.create_connection((HOST, PORT), timeout=3)
                c.sendall(b"PING 1\n")
                r = recv_all(c, 2.0)
                if b"PONG" not in r: refused += 1
                conns.append(c)
            except Exception:
                refused += 1
        rec(knob, "concurrent-7-conn", b"<7 conns>", f"held-open ok; late conns no-PONG: {refused}".encode())
    except Exception as e:
        rec(knob, "concurrent-7-conn", b"<7 conns>", f"EXC:{e}".encode())
    for c in conns:
        try: c.close()
        except Exception: pass

for knob, overrides in KNOBS.items():
    stop_server()
    write_config(overrides)
    p = start_server(knob)
    time.sleep(1.0)
    probe_knob(knob)
    stop_server()
    # keep ward cleanup
    subprocess.run(["pkill", "-9", "-f", "lab/OoklaServer"], capture_output=True)

# restore baseline
stop_server()
write_config({})
start_server("restored")

with open(OUT, "w") as f:
    for r in results:
        f.write(json.dumps(r) + "\n")
print(f"\n== wrote {len(results)} knob-probe results to {OUT}")
