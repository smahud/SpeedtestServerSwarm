#!/usr/bin/env python3
"""eval_attempts - V27 all-attempts acceptance scanner (audit 2026-12-17
SS2.2).

The V26 scanner counted ONLY the judge evidence files present and accepted
four audit counterexamples:

  * only c1-attempt-2.json present + PASS      -> attempts=1, violations=0
    (attempt 1 crashed before its verdict and the attempt count shrank);
  * FAILED without Client.ExitCode, then PASS   -> violations=0
    (a missing mandatory field silently read as "not client-success");
  * PASS exit=0 persisted=true, then valid PASS -> violations=0
    (a PUBLISHING run counted as a compliant attempt; retries continued);
  * boolean false vs the STRING "False"         -> both "false"
    (fixed in persisted_typed.py; the scanner re-checks the TYPED state
    recorded by the judge, never a repr).

This scanner requires a BIJECTION between the attempt INVENTORY (written
by the lab the moment each attempt STARTS) and the judge evidence files,
enforces schema completeness (a missing/invalid Verdict or a missing or
non-integer Client.ExitCode is a violation - never a zero default), treats
EVERY non-publishing attempt's persisted state as mandatory (true is a
standing violation; any attempt AFTER a publication is a
retry-after-publication violation), and keeps every client-successful
non-PASS verdict a standing violation.

Usage: eval_attempts.py <eval_dir> <phase>
Output (stdout): attempts=N ever_pass=B violations=M
Violations go to stderr (the lab appends them to the evidence trail).
Exit code: 0 always (the caller parses the tokens).
"""
import glob
import json
import os
import sys

VERDICTS = {"PASS", "FAILED", "NOT_VERIFIED", "MISSING"}


def load_inventory(evd, phase):
    opens, closes = {}, {}
    path = os.path.join(evd, "%s.inventory.jsonl" % phase)
    if not os.path.exists(path):
        return opens, closes
    with open(path) as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except Exception:
                continue
            try:
                idx = int(rec.get("attempt"))
            except Exception:
                continue
            if rec.get("kind") == "open":
                opens[idx] = rec
            elif rec.get("kind") == "close":
                closes[idx] = rec
    return opens, closes


def persisted_state(client):
    """The TYPED persisted state recorded by the judge (never a repr)."""
    if not isinstance(client, dict):
        return None
    if client.get("PersistedMissing"):
        return "missing"
    if client.get("PersistedInvalid"):
        return "invalid"
    if "Persisted" not in client:
        return None
    v = client["Persisted"]
    if isinstance(v, bool):
        return "true" if v else "false"
    return "invalid"


def scan(evd, phase):
    violations = []
    ever = False
    opens, closes = load_inventory(evd, phase)

    files = {}
    for p in sorted(glob.glob(os.path.join(evd, "%s-attempt-*.json" % phase))):
        base = os.path.basename(p)
        try:
            idx = int(base.split("-attempt-")[1].split(".")[0])
        except Exception:
            violations.append("%s: unparseable attempt index (evidence outside the inventory scheme)" % p)
            continue
        if idx in files:
            violations.append("%s: duplicate attempt index %d" % (p, idx))
            continue
        files[idx] = p

    # Bijection: every judge file maps to an inventoried open; every open
    # has exactly one judge file and a close record.
    for idx, p in sorted(files.items()):
        if idx not in opens:
            violations.append("%s: judge evidence WITHOUT an inventory record (untracked/fabricated attempt)" % p)
    for idx in sorted(opens):
        if idx not in files:
            violations.append("attempt %d: inventory recorded but NO judge evidence exists "
                              "(attempt crashed before a verdict; session=%s)" % (idx, opens[idx].get("session", "?")))
        elif idx not in closes:
            violations.append("attempt %d: inventory has NO close record (crashed before the exit code was recorded)" % idx)

    # Attempt rules. Order matters for the publication guard.
    published_at = None
    for idx in sorted(opens):
        p = files.get(idx)
        if p is None:
            continue
        try:
            with open(p) as f:
                d = json.load(f)
        except Exception as e:
            violations.append("%s: unparseable judge evidence (%s)" % (p, e))
            continue
        v = d.get("Verdict")
        if v not in VERDICTS:
            violations.append("%s: verdict missing or invalid (%r) - incomplete schema blocks the verdict" % (p, v))
            continue
        client = d.get("Client")
        ex = client.get("ExitCode") if isinstance(client, dict) else None
        if not isinstance(ex, int) or isinstance(ex, bool):
            violations.append("%s: Client.ExitCode missing or non-integer (%r) - never a zero default" % (p, ex))
            continue
        ps = persisted_state(client)
        if ps is None:
            violations.append("%s: client persisted state missing from the judge evidence - incomplete schema" % p)
            continue
        if v == "PASS":
            ever = True
        if ex == 0 and v != "PASS":
            violations.append("%s: client exit=0 verdict=%s - standing violation (retry cannot erase)" % (p, v))
        if ps == "true":
            violations.append("%s: client persisted=true (PUBLISHING run in a non-publishing lab) - standing violation" % p)
            if published_at is None:
                published_at = idx
        elif ps != "false":
            violations.append("%s: client persisted state %r (a non-publishing attempt requires an explicit false)" % (p, ps))

    if published_at is not None:
        for idx in sorted(opens):
            if idx > published_at:
                violations.append("attempt %d: retried AFTER the publishing attempt %d - retry-after-publication violation" % (idx, published_at))

    return opens, ever, violations


def main():
    if len(sys.argv) != 3:
        print("usage: eval_attempts.py <eval_dir> <phase>", file=sys.stderr)
        sys.exit(2)
    evd, phase = sys.argv[1], sys.argv[2]
    opens, ever, violations = scan(evd, phase)
    for msg in violations:
        print("  VIOLATION %s" % msg, file=sys.stderr)
    print("attempts=%d ever_pass=%d violations=%d" % (len(opens), 1 if ever else 0, len(violations)))


if __name__ == "__main__":
    main()
