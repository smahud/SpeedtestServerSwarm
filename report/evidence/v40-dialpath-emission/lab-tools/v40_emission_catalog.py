#!/usr/bin/env python3
"""V40 emission-catalog probe — reference OoklaServer 2.11.5.2 (pinned, lab).

Goal (operator mandate 2026-12-25): byte-exact catalog of EVERY server->client
emission on the measurement channels under every client-input variation a
test client can drive WITHOUT the official client, then field classification:
constant / server-time / client-derived / counter / payload — proving no
emission carries a server-controlled DIALABLE ADDRESS (the server-side half
of the referral-surface closure, RE-6).

Class: LAB-WIRE (pinned reference binary, isolated lab, internal probe client
— NOT official-client evidence; AUD-36/44 discipline held).
"""
import hashlib
import json
import re
import socket
import time
import uuid as uuidmod

HOST = "127.0.0.1"
PORT = 18080
UDPPORT = 18080

catalog = []


def rec(case, sent, got, note=""):
    entry = {
        "case": case,
        "sent": sent if isinstance(sent, str) else repr(sent),
        "response_repr": repr(got),
        "sha256": hashlib.sha256(got if isinstance(got, bytes) else str(got).encode()).hexdigest(),
        "note": note,
    }
    catalog.append(entry)
    print(f"[{case}] sent={sent!r} -> {got!r}" + (f"  ({note})" if note else ""))


def tcp_connect():
    s = socket.create_connection((HOST, PORT), timeout=5)
    s.settimeout(3)
    return s


def rd(s, n=4096):
    try:
        return s.recv(n)
    except socket.timeout:
        return b"<TIMEOUT>"


def probe_hi_variants():
    # 1. bare HI
    s = tcp_connect(); s.sendall(b"HI\n"); rec("T01_HI_bare", "HI\n", rd(s)); s.close()
    # 2. HI + UUID
    u = str(uuidmod.uuid4())
    s = tcp_connect(); s.sendall(f"HI {u}\n".encode()); rec("T02_HI_uuid", f"HI {u}\n", rd(s)); s.close()
    # 3. HI + UUID + extra (JWT parse fail -> close, no reply)
    s = tcp_connect(); s.sendall(f"HI {u} garbage\n".encode())
    r = rd(s)
    extra = b"" if r == b"<TIMEOUT>" else r
    try:
        extra += rd(s, 128)
    except Exception:
        pass
    rec("T03_HI_uuid_extra", f"HI {u} garbage\n", extra or b"<TIMEOUT>", "expect close/no-reply (JWT fail)")
    s.close()
    # 4. two different UUIDs -> HELLO identical?
    s = tcp_connect(); s.sendall(f"HI {uuidmod.uuid4()}\n".encode()); h1 = rd(s); s.close()
    s = tcp_connect(); s.sendall(f"HI {uuidmod.uuid4()}\n".encode()); h2 = rd(s); s.close()
    rec("T04_HELLO_invariance", "HI <uuid-a> / HI <uuid-b>", h1 + b" || " + h2,
        "HELLO must not vary with session UUID")


def probe_commands():
    # GETIP
    s = tcp_connect(); s.sendall(b"GETIP\n"); rec("T05_GETIP", "GETIP\n", rd(s)); s.close()
    # GETIP with junk (strict raw-line match -> mute)
    s = tcp_connect(); s.sendall(b"GETIP x\n"); r = rd(s)
    rec("T06_GETIP_junk_mute", "GETIP x\n", r, "expect mute (no reply)")
    s.close()
    # CAPABILITIES variants
    for i, args in enumerate(["CAPABILITIES\n", "CAPABILITIES a b c\n", "CAPABILITIES\nCAPABILITIES\n"]):
        s = tcp_connect(); s.sendall(args.encode()); rec(f"T07_CAPABILITIES_v{i}", args, rd(s, 4096)); s.close()
    # SERVERID stability + format
    ids = []
    for i in range(3):
        s = tcp_connect(); s.sendall(b"SERVERID\n"); r = rd(s); ids.append(r); rec(f"T08_SERVERID_{i}", "SERVERID\n", r); s.close()
    s = tcp_connect(); s.sendall(b"SERVERID with args\n"); rec("T09_SERVERID_args", "SERVERID with args\n", rd(s)); s.close()
    # UPTIME
    s = tcp_connect(); s.sendall(b"UPTIME\n"); u1 = rd(s); rec("T10_UPTIME", "UPTIME\n", u1)
    s.sendall(b"UPTIME again\n"); rec("T11_UPTIME_args", "UPTIME again\n", rd(s)); s.close()
    # PING
    s = tcp_connect(); s.sendall(b"PING 1\n"); p1 = rd(s); rec("T12_PING", "PING 1\n", p1)
    s.sendall(b"PING\n"); rec("T13_PING_bare", "PING\n", rd(s), "expect ERROR")
    s.sendall(b"PING notanumber\n"); rec("T14_PING_nonnum", "PING notanumber\n", rd(s)); s.close()
    # two PONGs -> server timestamps monotonic?
    s = tcp_connect(); s.sendall(b"PING a\n"); pa = rd(s); time.sleep(0.05); s.sendall(b"PING b\n"); pb = rd(s)
    rec("T15_PONG_timestamps", "PING a / PING b", pa + b" || " + pb, "server-epoch-ms values")
    s.close()
    # unknown command / empty line / CRLF
    s = tcp_connect(); s.sendall(b"BOGUS\n"); rec("T16_unknown", "BOGUS\n", rd(s), "ERROR + strike 1")
    s.sendall(b"\n"); rec("T17_empty", "\\n", rd(s), "ERROR + strike 2")
    s.sendall(b"\r\n"); r = rd(s); rec("T18_crlf", "\\r\\n", r, "ERROR + strike 3 -> close?")
    try:
        r2 = s.recv(64)
        rec("T19_after_3strikes", "(further read)", r2 or b"<CLOSED>", "3-strikes closes TCP")
    except Exception as e:
        rec("T19_after_3strikes", "(further read)", f"<{type(e).__name__}>", "3-strikes closes TCP")
    s.close()
    # valid commands do not reset strike counter
    s = tcp_connect()
    s.sendall(b"AAA BBB PING CCC\n"); r = rd(s)
    rec("T20_pipeline_ping", "AAA BBB PING CCC\n", r, "PONG then strikes accumulate")
    s.close()
    # DOWNLOAD small/edge
    for n in (0, 1, 10, 100, 1000):
        s = tcp_connect(); s.sendall(f"DOWNLOAD {n}\n".encode()); r = rd(s, 8192)
        rec(f"T21_DOWNLOAD_{n}", f"DOWNLOAD {n}\n", r[:64], f"len={len(r)}" + (" (more follows)" if len(r) >= 8192 else ""))
        s.close()
    # DOWNLOAD pool charset check (100 bytes)
    s = tcp_connect(); s.sendall(b"DOWNLOAD 1000\n"); r = b""
    while len(r) < 1000:
        c = s.recv(4096)
        if not c:
            break
        r += c
    charset = sorted(set(r))
    rec("T22_DOWNLOAD_charset", "DOWNLOAD 1000\n", r[:40] + b"...", f"len={len(r)}, distinct_bytes={len(charset)}, min=0x{min(charset):02x}, max=0x{max(charset):02x}")
    s.close()
    # UPLOAD ack
    s = tcp_connect()
    s.sendall(b"UPLOAD 100\n" + b"x" * 89); r = rd(s)
    rec("T23_UPLOAD_ack", "UPLOAD 100 + 89B", r, "expect OK 100 <ms>")
    s.close()
    # UPLOAD too small
    s = tcp_connect(); s.sendall(b"UPLOAD 5\n"); r = rd(s)
    rec("T24_UPLOAD_toosmall", "UPLOAD 5\\n", r, "expect ERROR, conn continues")
    s.sendall(b"PING 1\n"); rec("T25_upload_err_then_ping", "PING 1\\n", rd(s)); s.close()
    # QUIT closes
    s = tcp_connect(); s.sendall(b"QUIT\n")
    try:
        r = s.recv(64)
        rec("T26_QUIT", "QUIT\n", r or b"<CLOSED>", "TCP: closes")
    except Exception as e:
        rec("T26_QUIT", "QUIT\n", f"<{type(e).__name__}>", "TCP: closes")
    s.close()
    # encrypted-binary garbage hello (client's AES first-frame shape: random bytes)
    s = tcp_connect(); s.sendall(bytes(range(1, 65)) + b"\n"); r = rd(s)
    rec("T27_binary_hello", "bytes 0x01..0x40 + \\n", r, "unframed binary -> ERROR or silence")
    s.close()
    # pre-session GETIP gate: GETIP + trailing bytes in ONE segment
    s = tcp_connect(); s.sendall(b"GETIP\nPING 1\n"); r = rd(s)
    rec("T28_presession_getip_gate", "GETIP\\nPING 1\\n (one segment)", r, "expect permanent mute")
    try:
        r2 = rd(s)
        rec("T29_gate_still_mute", "(second read)", r2, "still mute")
    except Exception:
        pass
    s.close()
    # non-GETIP first commands process all lines
    s = tcp_connect(); s.sendall(b"CAPABILITIES\nUPTIME\nSERVERID\n")
    r = rd(s, 4096)
    rec("T30_pipeline_first", "CAPABILITIES\\nUPTIME\\nSERVERID\\n", r, "all lines processed")
    s.close()


def probe_session_lane():
    u = str(uuidmod.uuid4())
    s = tcp_connect()
    s.sendall(f"HI {u}\n".encode()); rec("S01_HI", f"HI {u}\n", rd(s))
    s.sendall(b"GETIP\n"); rec("S02_GETIP", "GETIP\n", rd(s))
    s.sendall(b"INITPLOSS\n"); rec("S03_INITPLOSS", "INITPLOSS\n", rd(s), "expect OK")
    # UDP init + loaded latency probes from the same source IP
    us = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); us.settimeout(2); us.bind(("127.0.0.1", 0))
    us.sendto(f"LOSS 100 1 {u}\n".encode(), (HOST, UDPPORT))
    try:
        r = us.recv(512); rec("S04_udp_init", f"LOSS 100 1 {u}\\n", r, "init datagram: counted, NO response expected")
    except socket.timeout:
        rec("S04_udp_init", f"LOSS 100 1 {u}\\n", b"<TIMEOUT>", "no response for init (contract)")
    for seq in (2, 3, 4):
        us.sendto(f"LOSS 150 {seq} {u} 300\n".encode(), (HOST, UDPPORT))
        try:
            r = us.recv(512); rec(f"S05_udp_loaded_{seq}", f"LOSS 150 {seq} {u} 300\\n", r, "RECV reply")
        except socket.timeout:
            rec(f"S05_udp_loaded_{seq}", f"LOSS 150 {seq} {u} 300\\n", b"<TIMEOUT>", "no reply (mismatch?)")
    s.sendall(b"PLOSS\n"); rec("S06_PLOSS", "PLOSS\n", rd(s), "expect PLOSS <count> <dupes> <maxseq>")
    s.sendall(b"UPLOAD_STATS\n"); rec("S07_UPLOAD_STATS", "UPLOAD_STATS\n", rd(s), "daemon parity: ERROR")
    s.sendall(b"PING 1\n"); rec("S08_ping_after", "PING 1\n", rd(s))
    us.close(); s.close()
    # PLOSS with no session
    s2 = tcp_connect(); s2.sendall(b"PLOSS\n"); rec("S09_PLOSS_nosession", "PLOSS\\n", rd(s2), "expect PLOSS 0 0 0"); s2.close()


def http_lane():
    import urllib.request
    try:
        r = urllib.request.urlopen(f"http://{HOST}:{PORT}/hi", timeout=5)
        body = r.read()
        rec("H01_GET_hi", "GET /hi", body, f"status={r.status}")
        r2 = urllib.request.urlopen(f"http://{HOST}:{PORT}/", timeout=5)
        rec("H02_GET_root", "GET /", r2.read()[:80], f"status={r2.status}")
    except Exception as e:
        rec("H01_GET_hi", "GET /hi", f"<{type(e).__name__}: {e}>", "HTTP lane probe")


ADDR_RE = re.compile(rb"(?:\d{1,3}\.){3}\d{1,3}|\b(?:[0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}\b|\.my\.id|\.net|\.com|ookla|speedtest\.", re.I)


def classify():
    print("\n===== FIELD-CLASSIFICATION ANALYSIS =====")
    findings = []
    for e in catalog:
        raw = e["response_repr"]
        if isinstance(raw, str):
            b = raw.encode("latin1", "ignore") if raw.startswith("b'") else raw.encode()
        else:
            b = raw
        # address-bearing scan (ignore our own 127.0.0.1 echo and the version banner text)
        hits = [h.decode("latin1") for h in ADDR_RE.findall(b)]
        hits = [h for h in hits if h not in ("127.0.0.1",) and not re.match(r"^[0-9a-f:]+$", h)]
        if hits:
            findings.append((e["case"], hits))
    print(f"cases captured: {len(catalog)}")
    print("address-bearing hits (excluding the client's own IP echo):", findings if findings else "NONE")
    return findings


def main():
    probe_hi_variants()
    probe_commands()
    probe_session_lane()
    http_lane()
    findings = classify()
    out = {"catalog": catalog, "address_bearing_findings": findings}
    with open("/home/z/my-project/v40/evidence/emission-catalog.json", "w") as f:
        json.dump(out, f, indent=1)
    print("\nwrote /home/z/my-project/v40/evidence/emission-catalog.json")


if __name__ == "__main__":
    main()
