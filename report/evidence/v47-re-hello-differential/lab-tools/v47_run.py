#!/usr/bin/env python3
"""v47_run.py — V47 official-client capture run (P1-ratified lane).

Purpose (MASTER PROMPT V47 PART 4.3): capture, from the wire, the FULL
3-token hello `HI <uuid> <JWT RS256>` of the official CLI 1.3.0.102 so the
session-identity semantics can be established by evidence:

  - uuid argument of the 3-token HI on every TCP connection
  - the JWT itself (offline claim decode; no secret material involved)
  - the client's own result id / persisted flag / byte accounting
  - UDP loss channel UUIDs (loaded and unloaded)
  - byte reconciliation between client totals and mock-side totals

Instrument: user+mount-namespace-private /etc/hosts override (P1 option
(a), ratified 2026-12-25); unmodified sha256-pinned official CLI; live
config fetched normally over the real internet; nonpublishing enforced
(results.speedtest.net refused at loopback; persisted=false verified from
the client's own result JSON).
"""
import argparse
import hashlib
import json
import os
import signal
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

A1 = ("127.0.0.2", 8080)
REGISTERED_HOST = "speedtest.lumajangnetworks.my.id"
RESULTS_HOST = "results.speedtest.net"

CLIENT_PINS = {
    "1.3.0.102": "84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f",
    "1.2.0.84": "31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051",
}

MOCK = os.path.join(HERE, "v47_mock.py")


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def start_mock(outdir):
    import socket
    log = os.path.join(outdir, "attribution-A1.jsonl")
    if os.path.exists(log):
        os.remove(log)
    capdir = os.path.join(outdir, "hello-capture")
    cmd = [sys.executable, MOCK, "--id", "A1", "--host", A1[0],
           "--port", str(A1[1]), "--log", log, "--capture-hello", capdir]
    p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL,
                         stderr=subprocess.DEVNULL)
    deadline = time.time() + 10
    while time.time() < deadline:
        try:
            s = socket.create_connection(A1, timeout=0.5)
            s.close()
            return p, log, capdir
        except OSError:
            time.sleep(0.1)
    raise RuntimeError("mock A1 did not listen")


def write_hosts(path, ips):
    with open(path, "w") as f:
        f.write("127.0.0.1\tlocalhost\n")
        f.write("::1\tlocalhost ip6-localhost ip6-loopback\n")
        f.write("fe00::0\tip6-localnet\n")
        f.write("fe00::0\tip6-mcastprefix\n")
        f.write("fe00::1\tip6-allnodes\n")
        f.write("fe00::2\tip6-allrouters\n")
        for ip in ips:
            f.write(f"{ip}\t{REGISTERED_HOST}\n")
        f.write(f"127.0.0.1\t{RESULTS_HOST}   # non-publishing refused\n")


def parse_client_result(stdout_path, stderr_path, exit_code):
    out = {"exit_code": exit_code, "persisted": "missing",
           "server_ip": None, "dl_bytes": None, "ul_bytes": None,
           "dl_bw": None, "ul_bw": None, "result_id": None,
           "server_id": None, "packet_loss": None, "latency": None,
           "jitter": None}
    try:
        with open(stdout_path) as f:
            for line in f:
                line = line.strip()
                if not line.startswith("{"):
                    continue
                try:
                    d = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if d.get("type") == "result":
                    out["persisted"] = str(d.get("result", {}).get("persisted"))
                    out["result_id"] = d.get("result", {}).get("id")
                    srv = d.get("server", {})
                    out["server_ip"] = srv.get("ip")
                    out["server_id"] = srv.get("id")
                    out["dl_bytes"] = d.get("download", {}).get("bytes")
                    out["ul_bytes"] = d.get("upload", {}).get("bytes")
                    out["dl_bw"] = d.get("download", {}).get("bandwidth")
                    out["ul_bw"] = d.get("upload", {}).get("bandwidth")
                    out["packet_loss"] = d.get("packetLoss")
                    out["latency"] = (d.get("ping") or {}).get("latency")
                    out["jitter"] = (d.get("ping") or {}).get("jitter")
    except FileNotFoundError:
        pass
    try:
        with open(stderr_path, errors="replace") as f:
            err = f.read()
        out["results_host_refusal_evidence"] = (
            "results.speedtest.net" in err and
            ("Failure during HTTP request" in err or "refused" in err.lower()))
    except FileNotFoundError:
        pass
    return out


def jwt_decode(token):
    """Offline claim decode (header + payload); signature NOT verified."""
    import base64
    out = {}
    parts = token.split(".")
    if len(parts) < 2:
        return out
    for i, key in ((0, "header"), (1, "claims")):
        pad = "=" * (-len(parts[i]) % 4)
        try:
            out[key] = json.loads(
                base64.urlsafe_b64decode(parts[i] + pad).decode("utf-8",
                                                                "replace"))
        except Exception as e:
            out[key] = {"decode_error": str(e)}
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--ratify-aud44", action="store_true")
    ap.add_argument("--timeout", type=int, default=180)
    args = ap.parse_args()

    if not args.ratify_aud44:
        print("REFUSING: --ratify-aud44 not given (AUD-36/44 discipline; "
              "operator ratification: OPERATOR_DECISION_ADDENDUM_2026-12-25_"
              "V45_COMPLETION_MANDATE.md P1 option (a)).")
        return 2
    if not args.bin or not os.path.exists(args.bin):
        print("REFUSING: official binary path missing/invalid.")
        return 2
    digest = sha256_file(args.bin)
    version = next((v for v, pin in CLIENT_PINS.items() if digest == pin), None)
    if version is None:
        print(f"REFUSING: binary sha256 {digest} matches NO pinned client.")
        return 2
    print(f"[pin] {version} ({digest[:16]}...) OK")

    outdir = os.path.abspath(args.outdir)
    os.makedirs(outdir, exist_ok=True)
    mock_proc, log_path, capdir = start_mock(outdir)
    hosts_path = os.path.join(outdir, "hosts.override")
    write_hosts(hosts_path, [A1[0]])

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
            p.send_signal(signal.SIGKILL)
            p.wait()
            exit_code = -1
    elapsed = time.time() - t0
    print(f"[client] exit={exit_code} elapsed={elapsed:.1f}s")
    time.sleep(1.0)

    try:
        mock_proc.send_signal(signal.SIGKILL)
        mock_proc.wait(timeout=5)
    except Exception:
        pass

    # ---- analysis -------------------------------------------------------
    client = parse_client_result(stdout_path, stderr_path, exit_code)
    client["client_version"] = version
    client["client_sha256"] = digest
    client["elapsed_s"] = round(elapsed, 1)

    events = []
    try:
        with open(log_path) as f:
            for line in f:
                line = line.strip()
                if line:
                    try:
                        events.append(json.loads(line))
                    except json.JSONDecodeError:
                        pass
    except FileNotFoundError:
        pass

    hi_jwt_uuids = sorted({e.get("session") for e in events
                           if e.get("ev") == "hi_jwt" and e.get("session")})
    hi_plain_sessions = sorted({e.get("session") for e in events
                                if e.get("ev") == "hi" and e.get("session")})
    udp_uuids = {}
    for e in events:
        if e.get("ev") == "udp_loss" and e.get("session"):
            d = udp_uuids.setdefault(e["session"], {"loaded": 0, "unloaded": 0})
            d["loaded" if e.get("loaded") else "unloaded"] += 1
    dl_mock = sum(e.get("n", 0) for e in events if e.get("ev") == "download")
    ul_mock = sum(e.get("n", 0) for e in events if e.get("ev") == "upload")
    conns = sum(1 for e in events if e.get("ev") == "conn_open")

    # full hello captures
    captures = []
    if os.path.isdir(capdir):
        for fn in sorted(os.listdir(capdir)):
            with open(os.path.join(capdir, fn)) as f:
                for line in f:
                    line = line.strip()
                    if line:
                        try:
                            captures.append(json.loads(line))
                        except json.JSONDecodeError:
                            pass
    jwt_samples = {}
    for c in captures:
        if c.get("jwt") and c["jwt"] not in jwt_samples:
            jwt_samples[c["jwt"]] = {
                "uuid_arg": c.get("uuid_arg"),
                "jwt_len": c.get("jwt_len"),
                "decoded": jwt_decode(c["jwt"]),
            }

    analysis = {
        "label": "v47-fullhello-capture",
        "client": client,
        "mock_side": {
            "connections": conns,
            "dl_bytes": dl_mock,
            "ul_bytes": ul_mock,
            "hi_jwt_uuid_args": hi_jwt_uuids,
            "hi_plain_sessions": hi_plain_sessions,
            "udp_loss_uuids": udp_uuids,
        },
        "session_identity": {
            "client_result_id": client.get("result_id"),
            "hi_jwt_uuid_args": hi_jwt_uuids,
            "hi_uuid_equals_result_id": (
                client.get("result_id") in hi_jwt_uuids
                if client.get("result_id") else None),
            "udp_uuids": sorted(udp_uuids.keys()),
            "result_id_on_udp": (
                client.get("result_id") in udp_uuids
                if client.get("result_id") else None),
        },
        "jwt_samples": list(jwt_samples.values()),
        "nonpublishing_lane": "namespace-hosts (P1 option a, ratified 2026-12-25)",
    }
    with open(os.path.join(outdir, "analysis.json"), "w") as f:
        json.dump(analysis, f, indent=1)
    print(json.dumps(analysis["session_identity"], indent=1))
    print(json.dumps(analysis["mock_side"], indent=1))
    print("[persisted]", client.get("persisted"),
          "[result_id]", client.get("result_id"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
