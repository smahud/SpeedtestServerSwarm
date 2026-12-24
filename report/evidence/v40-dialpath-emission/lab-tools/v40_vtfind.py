#!/usr/bin/env python3
"""V40: typeinfo -> vtable -> methods finder for stripped static-PIE ELF.

Parses `readelf -rW` R_X86_64_RELATIVE relocations, then:
  1. finds the typeinfo object for a mangled-name string vaddr
     (reloc addend == string vaddr; typeinfo vaddr = offset - 8);
  2. finds vtables pointing at that typeinfo (reloc addend == typeinfo vaddr);
  3. dumps the vtable's method slots (subsequent reloc addends).
Also locates constructor-ish xrefs via the disassembly if requested.

Usage: vtfind.py <elf> <namestr-vaddr> [<namestr-vaddr> ...]
"""
import re
import subprocess
import sys

RELATIVE = "R_X86_64_RELATIVE"


def load_relocs(elf):
    out = subprocess.run(["readelf", "-rW", elf], capture_output=True, text=True).stdout
    rel = []
    for line in out.splitlines():
        m = re.match(r"^([0-9a-f]+)\s+([0-9a-f]+)\s+(\S+)\s+([0-9a-f]+)", line)
        if m and m.group(3) == RELATIVE:
            rel.append((int(m.group(1), 16), int(m.group(4), 16)))
    return rel


def main():
    elf = sys.argv[1]
    targets = [int(a, 16) for a in sys.argv[2:]]
    rel = load_relocs(elf)
    print(f"{len(rel)} RELATIVE relocs")
    for t in targets:
        print(f"\n===== name string 0x{t:x} =====")
        tis = []
        for off, add in rel:
            if add == t:
                ti = off - 8
                tis.append(ti)
                print(f"typeinfo candidate @ 0x{ti:x} (name slot 0x{off:x})")
        for ti in tis:
            print(f"  -- vtables referencing typeinfo 0x{ti:x} --")
            for off, add in rel:
                if add == ti:
                    vt = off - 8
                    print(f"  vtable @ 0x{vt:x} (typeinfo slot 0x{off:x}):")
                    # methods: relocs at off+8, off+16, ...
                    slots = {o: a for o, a in rel}
                    i = off + 8
                    n = 0
                    while i in slots and n < 24:
                        print(f"    [+{n}] 0x{slots[i]:x}")
                        i += 8
                        n += 1


if __name__ == "__main__":
    main()
