#!/usr/bin/env python3
"""LAB ONLY. Four network namespaces: one client, three "physical nodes".

Each has exactly one interface (tun0, fed by the WAN emulator) and no route to
the real internet.

  netns.py up | down
  netns.py exec <ns> [--etc DIR] -- command...

--etc lays DIR over /etc for that one command (private mount namespace), so
hosts and trust store of the machine itself are never touched.
"""
import os
import sys

from pyroute2 import NetNS, netns

NODES = {"wh-cl": "198.51.100.2", "wh-n1": "203.0.113.1", "wh-n0": "203.0.113.10", "wh-n2": "203.0.113.2"}


def down():
    for name in NODES:
        try:
            netns.remove(name)
        except OSError:
            pass


def up():
    down()
    for name, addr in NODES.items():
        netns.create(name)
        with NetNS(name) as ns:
            ns.link("set", index=ns.link_lookup(ifname="lo")[0], state="up")
            ns.link("add", ifname="tun0", kind="tuntap", mode="tun")
            tun = ns.link_lookup(ifname="tun0")[0]
            ns.addr("add", index=tun, address=addr, prefixlen=32)
            ns.link("set", index=tun, mtu=1500, txqlen=2000, state="up")
            for net in ("198.51.100.0/24", "203.0.113.0/24"):
                ns.route("add", dst=net, oif=tun)


def execute(argv):
    name, argv = argv[0], argv[1:]
    netns.setns(name)
    if argv[0] == "--etc":
        import ctypes

        libc = ctypes.CDLL(None, use_errno=True)

        def mount(src, dst, fs, flags, data):
            if libc.mount(src, dst, fs, flags, data):
                sys.exit("mount %s: %s" % (dst.decode(), os.strerror(ctypes.get_errno())))

        os.unshare(os.CLONE_NEWNS)
        mount(b"none", b"/", None, 0x4000 | 0x40000, None)  # MS_REC | MS_PRIVATE
        lower = os.path.abspath(argv[1]) + ":/etc"
        mount(b"overlay", b"/etc", b"overlay", 1, ("lowerdir=" + lower).encode())  # MS_RDONLY
        argv = argv[2:]
    if argv[0] == "--":
        argv = argv[1:]
    os.execvp(argv[0], argv)


if __name__ == "__main__":
    verb, rest = sys.argv[1], sys.argv[2:]
    {"up": up, "down": down}[verb]() if verb != "exec" else execute(rest)
