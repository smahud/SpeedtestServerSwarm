#!/usr/bin/env python3
"""V53 secret scanner (kategorilengkap) — usage:
  python3 tools/v53-secret-scan.py [ROOT] [OUT_JSON]
Defaults: ROOT = repo root (parent of tools/), OUT_JSON = secret_scan_report.json in CWD.
Categories: JWTs (raw + bearer), GitHub PAT, uaeg/Cloudflare token prefixes, private keys,
license keys, auth headers, cookies, clientAuth tokens, AWS keys, generic secret assignments.
READ-ONLY scan; report file+line+category+12-char prefix ONLY, NEVER the value.
Exit code 1 when hits are found (usable as a CI/pre-push gate)."""
import os, re, sys, json

ROOT = os.path.abspath(sys.argv[1]) if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = sys.argv[2] if len(sys.argv) > 2 else "secret_scan_report.json"

PATTERNS = {
    "jwt_bearer": re.compile(rb"Bearer\s+eyJ[A-Za-z0-9_\-]{20,}\.[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}"),
    "jwt_raw": re.compile(rb"eyJ[A-Za-z0-9_\-]{20,}\.eyJ[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}"),
    "github_pat": re.compile(rb"github_pat_[A-Za-z0-9_]{20,}"),
    "gh_classic": re.compile(rb"\bghp_[A-Za-z0-9]{30,}"),
    "uaeg_secret": re.compile(rb"uaeg_[A-Za-z0-9_\-]{20,}"),
    "cf_global_key": re.compile(rb"cfk_[A-Za-z0-9_\-]{20,}"),
    "cf_token": re.compile(rb"cfut_[A-Za-z0-9_\-]{20,}"),
    "private_key": re.compile(rb"-----BEGIN (RSA |EC |OPENSSH |PGP |DSA )?PRIVATE KEY-----"),
    "license_key": re.compile(rb"(?i)[\"']?license[_-]?key[\"']?\s*[:=]\s*[\"']?[A-Za-z0-9\-_]{16,}"),
    "auth_header": re.compile(rb"(?im)^Authorization\s*:\s*(Bearer|Basic)\s+\S{16,}"),
    "cookie_session": re.compile(rb"(?im)^set-cookie:\s*\S+=[A-Za-z0-9_\-+%]{24,}"),
    "client_auth_token": re.compile(rb"(?i)clientautht?o?k?e?n?[\"']?\s*[:=]\s*[\"']?eyJ[A-Za-z0-9_\-\.]{30,}"),
    "ookla_app_token": re.compile(rb"\{\"token\"\s*:\s*\"eyJ[A-Za-z0-9_\-\.]{30,}\""),
    "aws_creds": re.compile(rb"(AKIA|ASIA)[0-9A-Z]{16}"),
    "generic_secret_assign": re.compile(rb"(?i)\b(secret|password|passwd|api_?key|access_?token)\b\s*[\"']?\s*[:=]\s*[\"']?[A-Za-z0-9_\-]{24,}"),
}

def scan_file(path):
    hits = []
    try:
        with open(path, "rb") as f:
            data = f.read()
    except Exception:
        return hits, 0
    for name, rx in PATTERNS.items():
        for m in rx.finditer(data):
            off = m.start()
            line = data[:off].count(b"\n") + 1
            hits.append({"category": name, "line": line, "offset": off,
                         "prefix": m.group(0)[:12].decode("utf-8", "replace") + "...", "length": len(m.group(0))})
    return hits, len(data)

def main():
    report = {"root": ROOT, "scanned_files": 0, "scanned_bytes": 0, "affected_files": {}, "summary": {}}
    for dirpath, _, files in os.walk(ROOT):
        if ".git" in dirpath:
            continue
        for fn in files:
            p = os.path.join(dirpath, fn)
            if os.path.islink(p):
                continue
            try:
                size = os.path.getsize(p)
            except Exception:
                continue
            if size > 40 * 1024 * 1024:
                continue
            hits, n = scan_file(p)
            report["scanned_files"] += 1
            report["scanned_bytes"] += n
            if hits:
                report["affected_files"][os.path.relpath(p, ROOT)] = hits
                for h in hits:
                    report["summary"][h["category"]] = report["summary"].get(h["category"], 0) + 1
    with open(OUT, "w") as f:
        json.dump(report, f, indent=1)
    print(f"scanned {report['scanned_files']} files ({report['scanned_bytes']} bytes) -> {OUT}")
    print("summary:", json.dumps(report["summary"]))
    for rel, hs in report["affected_files"].items():
        cats = sorted(set(h["category"] for h in hs))
        print(f"  {rel}: {len(hs)} hits {cats}")
    sys.exit(1 if report["affected_files"] else 0)

if __name__ == "__main__":
    main()
