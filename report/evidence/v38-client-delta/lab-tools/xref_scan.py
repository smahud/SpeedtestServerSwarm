#!/usr/bin/env python3
"""RIP-relative xref scanner over `objdump -d` listings.

Finds all code references (leas, movs, cmps) to a given virtual address in
a stripped static-PIE binary and prints the surrounding instruction window.
Used for the V38 1.3.0 static-delta analysis (stage-name switch, config
key parsers, lane-selection branch).

Usage:
  python3 xref_scan.py dis130.txt 0x1a1eca 0x19e755 ...
"""
import re
import sys

INSN = re.compile(r"^\s*([0-9a-f]+):\s+(?:[0-9a-f]{2} )+\s*\t?(.*)$")
RIPREL = re.compile(r"(-?0x[0-9a-f]+)\(%rip\)")


def load(path):
    insns = []
    with open(path, errors="replace") as f:
        for line in f:
            m = INSN.match(line)
            if m:
                insns.append((int(m.group(1), 16), m.group(2).strip()))
    return insns


def xrefs(insns, target):
    out = []
    for i, (addr, text) in enumerate(insns):
        m = RIPREL.search(text)
        if not m:
            continue
        nxt = insns[i + 1][0] if i + 1 < len(insns) else addr + 1
        disp = int(m.group(1), 16)
        if nxt + disp == target:
            out.append(i)
    return out


def main():
    path = sys.argv[1]
    targets = [int(a, 16) for a in sys.argv[2:]]
    insns = load(path)
    print(f"loaded {len(insns)} instructions")
    for t in targets:
        print(f"\n=== xrefs to 0x{t:x} ===")
        hits = xrefs(insns, t)
        print(f"{len(hits)} refs")
        for i in hits:
            lo = max(0, i - 22)
            hi = min(len(insns), i + 10)
            print(f"--- window @0x{insns[i][0]:x} ---")
            for j in range(lo, hi):
                mark = ">>" if j == i else "  "
                print(f"{mark} {insns[j][0]:x}: {insns[j][1]}")


if __name__ == "__main__":
    main()
