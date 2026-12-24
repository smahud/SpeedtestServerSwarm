#!/usr/bin/env python3
"""V40: extract a function window from an objdump -d listing by address."""
import re
import sys

INSN = re.compile(r"^\s*([0-9a-f]+):\s+((?:[0-9a-f]{2} )+)\s*\t?(.*)$")


def load(path):
    insns = []
    with open(path, errors="replace") as f:
        for line in f:
            m = INSN.match(line)
            if m:
                insns.append((int(m.group(1), 16), m.group(3).strip()))
    return insns


def func_window(insns, addr, back=8, max_len=400):
    # find the function start: nearest preceding 'ret/endbr/...' boundary —
    # simpler: walk back until a 'ret' or 'jmp' followed by padding/int3 alignment
    idx = None
    for i, (a, _) in enumerate(insns):
        if a == addr:
            idx = i
            break
    if idx is None:
        print(f"address 0x{addr:x} not found")
        return
    # walk back to function start heuristic: ret/nop boundary
    start = idx
    while start > 0:
        txt = insns[start - 1][1]
        if txt.startswith("ret") or txt.startswith("jmp") or txt.startswith("nop"):
            break
        start -= 1
        if idx - start > 4000:
            break
    end = start
    while end < len(insns) - 1 and end - start < max_len:
        if insns[end][1].startswith("ret"):
            end += 1
            break
        end += 1
    for j in range(start, end):
        mark = ">>" if insns[j][0] == addr else "  "
        print(f"{mark} {insns[j][0]:x}: {insns[j][1]}")


if __name__ == "__main__":
    insns = load(sys.argv[1])
    for a in sys.argv[2:]:
        print(f"\n######## window around 0x{int(a,16):x} ########")
        func_window(insns, int(a, 16))
