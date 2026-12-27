#!/usr/bin/env python3
"""V52 Agent3 — RE-6 re-verification scanner.
Scans EVERY recorded response byte-stream (run1 + run2 batteries) for any
address / host / endpoint / URL-like content beyond the fixed vocabulary.
Fixed vocabulary (allowed): HELLO line, YOURIP <client-IP>, CAPABILITIES tokens,
PONG, size=, OK, RECV, PLOSS, UPTIME, SERVERID <instance-uuid>, ERROR,
HTTP boilerplate (Date/Connection/Cache-Control/CSP/X-* headers), html stub,
crossdomain.xml allow-domains, body 'pong'. CSP connect-src / crossdomain.xml
reflect operator allowedDomains (recorded separately as knob effect, not an
endpoint advertisement)."""
import json, re, os, glob

BASE = "/home/z/my-project/work/v52/artifacts/agent3-server"
FILES = sorted(glob.glob(os.path.join(BASE, "probe_results*.jsonl")) +
               glob.glob(os.path.join(BASE, "probe_run2_*.jsonl")))

PATTERNS = {
    "url":        re.compile(rb"https?://[^\s\"'<>\x00-\x1f]{3,}"),
    "ipv4":       re.compile(rb"(?<![0-9])(?:[0-9]{1,3}\.){3}[0-9]{1,3}(?![0-9])"),
    "location":   re.compile(rb"[Ll]ocation\s*:", re.I),
    "host_hdr":   re.compile(rb"^[Hh]ost\s*:", re.I),
    "endpoint":   re.compile(rb"endpoint|handoff|redirect|edge-url|edgeUrl|serverUrl|server_url", re.I),
    "domainlike": re.compile(rb"(?:[A-Za-z0-9-]+\.)+(?:com|net|org|io|id|my|dev|xyz|co|info|name|site|online|tech)\b"),
}
ALLOWED_IPS = {b"127.0.0.1", b"0.0.0.0"}          # client IP echo + bind addr if ever echoed
hits = []
scanned = 0
total_bytes = 0

for path in FILES:
    for ln in open(path):
        try: d = json.loads(ln)
        except Exception: continue
        scanned += 1
        # gather raw response bytes from whichever field exists
        raw = b""
        if d.get("resp_hex"):
            h = d["resp_hex"].split("...")[0]
            try: raw = bytes.fromhex(h)
            except Exception: pass
        if not raw and d.get("resp"):
            raw = d["resp"].encode("utf-8", "backslashreplace")
        total_bytes += len(raw)
        case = f"{os.path.basename(path)}::{d.get('surface','?')}::{d.get('case','?')}"
        for name, pat in PATTERNS.items():
            for m in pat.finditer(raw):
                frag = raw[max(0, m.start()-25):m.end()+25]
                if name == "ipv4":
                    ip = m.group(0)
                    if ip in ALLOWED_IPS:
                        continue
                hits.append({"file_case": case, "pat": name,
                             "match": m.group(0)[:120].decode("utf-8","replace"),
                             "context": frag.decode("utf-8","replace").replace("\r","\\r").replace("\n","\\n")})

out = {"meta": {"files_scanned": [os.path.basename(f) for f in FILES],
                "records_scanned": scanned, "response_bytes_scanned": total_bytes,
                "allowlist_ips": [x.decode() for x in ALLOWED_IPS]},
       "hits": hits}
with open(os.path.join(BASE, "re6_scan_results.json"), "w") as f:
    json.dump(out, f, indent=1)
print(f"scanned {scanned} records / {total_bytes} response-bytes across {len(FILES)} files")
print(f"hits: {len(hits)}")
for h in hits[:40]:
    print(f"  [{h['pat']}] {h['file_case']} -> {h['match']!r} ctx={h['context']!r}")
