#!/usr/bin/env python3
"""V53 sanitizer — usage:
  python3 tools/v53-sanitize.py SCAN_JSON
Applies in-place redaction to files listed in the scanner output (categories: uaeg secret,
JWT, license key). Writes a manifest (original sha256 + counts, never values) next to SCAN_JSON.
Recommended flow: scan -> review -> sanitize -> re-scan (must be clean) -> commit."""
import hashlib, json, os, re, sys

SCAN = sys.argv[1] if len(sys.argv) > 1 else "secret_scan_report.json"
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MANIFEST = SCAN.rsplit(".", 1)[0] + "_SANITIZATION_MANIFEST.json"

RX_UAEG = re.compile(rb"uaeg_[A-Za-z0-9_\-]{20,}")
RX_JWT = re.compile(rb"eyJ[A-Za-z0-9_\-]{15,}\.eyJ[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}")
RX_LIC = re.compile(rb"(\"licenseKey\"\s*:\s*\")[^\"]{8,}(\")")

def sha(p):
    return hashlib.sha256(open(p, "rb").read()).hexdigest()

def main():
    scan = json.load(open(SCAN))
    man = {"tool": "v53-sanitize", "scan_source": SCAN, "files": {}}
    for rel, hits in scan.get("affected_files", {}).items():
        p = os.path.join(ROOT, rel)
        if not os.path.exists(p):
            continue
        data = open(p, "rb").read()
        counts = {"uaeg_secret": len(RX_UAEG.findall(data)), "jwt": len(RX_JWT.findall(data)),
                  "license_key": len(RX_LIC.findall(data))}
        new = RX_UAEG.sub(b"[REDACTED:uaeg_secret]", data)
        new = RX_JWT.sub(b"[REDACTED:jwt]", new)
        new = RX_LIC.sub(rb"\1[REDACTED:license_key]\2", new)
        if new != data:
            man["files"][rel] = {"original_sha256": sha(p), "sanitized_sha256": None,
                                 "redactions": counts}
            open(p, "wb").write(new)
            man["files"][rel]["sanitized_sha256"] = sha(p)
            print(f"sanitized {rel}: {counts}")
    with open(MANIFEST, "w") as f:
        json.dump(man, f, indent=1)
    print("manifest:", MANIFEST)

if __name__ == "__main__":
    main()
