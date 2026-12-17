#!/usr/bin/env python3
"""persisted_typed - strict client persisted classifier (V27, audit
2026-12-17 SS2.2).

The pre-V27 lab chain read result.persisted through cli_field (a Python
repr print) and then mapped the OUTPUT text: the JSON BOOLEAN false and the
JSON STRING "False" both printed as ``False`` and both collapsed into
"non-publishing verified" - a wrong-typed value passed as false.

This module reads the client's RAW session JSON ONCE and validates
type(v) is bool BEFORE any conversion:

    true            persisted is the boolean true  (a PUBLISHING run)
    false           persisted is the boolean false (verified non-publishing)
    missing         the report is unparseable, or result/persisted is absent
    invalid:<type>  the value is present but not a boolean (str, int, ...)

Usage: persisted_typed.py <session.json>
Exit code: always 0 (the caller consumes the token; an unparseable report
IS the "missing" answer, not an I/O error).
"""
import json
import sys


def classify(path):
    try:
        with open(path) as f:
            d = json.load(f)
    except Exception:
        return "missing"  # unparseable client report: cannot verify anything
    if not isinstance(d, dict):
        return "missing"
    r = d.get("result")
    if not isinstance(r, dict) or "persisted" not in r:
        return "missing"
    v = r["persisted"]
    if v is True:
        return "true"
    if v is False:
        return "false"
    return "invalid:%s" % type(v).__name__


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("usage: persisted_typed.py <session.json>", file=sys.stderr)
        sys.exit(2)
    print(classify(sys.argv[1]))
