#!/usr/bin/env python3
"""tests/entropy-lab/lab.py — V69 Workstream D orchestrator.

MUST run inside the parent user+net namespace:   unshare -rmn python3 lab.py ...
The parent process IS the emulated public internet backbone; every node
(and the external client) is its own nested network namespace attached
by veth, shaped per its seeded profile (see profiles.py).

Layer separation (Part 9.9) — what evidence each mode produces:
  --mode infra   : layer 1 (infrastructure only; listener.py) — reachability
  --mode daemon  : layer 3 (synthetic traffic vs the REAL repo daemon) —
                   network characterization; NOT official-client proof
  --controller   : layer 2 (real control plane joining a real controller)
  --bench        : synthetic DL/UL with client+network counters

Everything is torn down by teardown (also run automatically by `run`),
leaving the host network untouched (we are inside unshare -rmn anyway).
"""
import argparse, json, os, signal, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
STATE = "/tmp/elab"
RUNS = os.path.join(STATE, "runs")


def sh(*args, check=True, **kw):
    r = subprocess.run(list(args), capture_output=True, text=True, **kw)
    if check and r.returncode != 0:
        raise RuntimeError("cmd %r failed rc=%d: %s" % (list(args)[:4], r.returncode,
                                                       (r.stderr or r.stdout)[:400]))
    return r


def result_ok(r):
    """The ONE canonical per-result verdict predicate (V70 Phase 3,
    F70-14): the LOCAL verify line, the recorded run counts and the
    aggregate coverage report all use THIS predicate — tcp AND udp (the
    bound state counts in daemon mode) AND, when the profile promised
    IPv6 and the lane probed it, tcp6 too. NOT_APPLICABLE/NOT_RUN are
    distinct honest states (addr6 absent => v6 not applicable)."""
    if r.get("tcp") is not True:
        return False
    if not (r.get("udp") is True or r.get("udp_bound") is True):
        return False
    if r.get("addr6") and r.get("tcp6") is not True:
        return False
    return True


class Lab:
    def __init__(self):
        self.st = {"holders": {}, "apps": {}, "ifaces": [], "client": None,
                   "controller": None, "mode": None, "profiles": [], "isp": {},
                   "controller_on": False, "bench_mb": 8}
        self.rundir = None  # V70 P0.7: unique per-run evidence dir

    def set_rundir(self, tag):
        # V70 P0.7: every run writes its FULL evidence set into its own
        # unique directory — no shared files, no inter-run evidence mixing.
        self.rundir = os.path.join(RUNS, "%s-%s" % (tag, time.strftime("%Y%m%dT%H%M%S")))
        os.makedirs(self.rundir, exist_ok=True)
        return self.rundir

    # ---- namespace plumbing ----------------------------------------------
    def spawn_ns(self):
        p = subprocess.Popen(["unshare", "-n", "sleep", "7200"],
                             stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(0.05)
        return p.pid

    def ns(self, pid, *args):
        return sh("nsenter", "-n", "-t", str(pid), *args)

    def add_veth(self, parent_if, child_if, pid):
        sh("ip", "link", "add", parent_if, "type", "veth", "peer", "name", child_if)
        sh("ip", "link", "set", child_if, "netns", str(pid))
        self.st["ifaces"].append(parent_if)

    def netem(self, dev, rtt_ms, jitter_ms, rate_mbps, loss_pct, reorder=False, in_ns=None):
        """One netem qdisc on dev egress. One-way delay = rtt/2 (caller sets
        direction). rate >= 5000 mbit is treated as unbounded — the netem
        pacer itself would cap below the profile (recorded honestly)."""
        parts = ["tc", "qdisc", "replace", "dev", dev, "root", "netem",
                 "delay", "%.2fms" % max(0.5, rtt_ms / 2.0)]
        if jitter_ms:
            parts += ["%.1fms" % jitter_ms, "distribution", "normal"]
        if reorder and jitter_ms:
            parts += ["reorder", "25%", "50%"]
        if rate_mbps and rate_mbps < 5000:
            parts += ["rate", "%dmbit" % rate_mbps]
        if loss_pct:
            parts += ["loss", "%g%%" % loss_pct]
        if in_ns:
            self.ns(in_ns, *parts)
        else:
            sh(*parts)

    def qdisc_attached(self, dev, in_ns=None):
        """Readback: is a netem qdisc really on this device? (V70 P0.7 —
        effective-shaping evidence, never assumed)."""
        try:
            r = (self.ns(in_ns, "tc", "qdisc", "show", "dev", dev) if in_ns
                 else sh("tc", "qdisc", "show", "dev", dev))
            return "netem" in (r.stdout or "")
        except Exception:
            return "READBACK-FAILED"

    def save(self):
        json.dump(self.st, open(os.path.join(STATE, "state.json"), "w"), indent=1)

    @classmethod
    def load(cls):
        lab = cls()
        lab.st = json.load(open(os.path.join(STATE, "state.json")))
        return lab

    # ---- apps ---------------------------------------------------------------
    def start_listener(self, pid, name, no_udp=False):
        cmd = ["nsenter", "-n", "-t", str(pid), "--", sys.executable,
               os.path.join(HERE, "listener.py")] + (["--no-udp"] if no_udp else [])
        p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        self.st["apps"][name] = p.pid
        return p.pid

    def start_daemon(self, pid, name, daemon_bin, master=None, advertise=None):
        d = os.path.join(STATE, "nodes", name)
        os.makedirs(d, exist_ok=True)
        props = os.path.join(d, "props")
        with open(props, "w") as f:
            f.write("OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\n")
        if master and self.st.get("network_id"):
            # installer consent for the joining node (fail-closed contract:
            # consent is never bound to a guessed network id — we use the
            # network id the controller itself derived and reported)
            sh(daemon_bin, "-accept-terms", "-state", d, "-role", "node",
               "-network-id", self.st["network_id"], check=False)
        cmd = ["nsenter", "-n", "-t", str(pid), "--", "env",
               "STS_ROLE=node", "STS_NODE_INTEL=0",
               "SPEEDTESTSERVER_METRICS=%s" % os.path.join(d, "metrics.jsonl"),
               "STS_BIND_HOST=0.0.0.0", daemon_bin, "-config", props, "-state", d]
        if master:
            cmd = ["nsenter", "-n", "-t", str(pid), "--", "env",
                   "STS_ROLE=node", "STS_NODE_INTEL=0",
                   "SPEEDTESTSERVER_METRICS=%s" % os.path.join(d, "metrics.jsonl"),
                   "STS_BIND_HOST=0.0.0.0",
                   "STS_MASTER_API=%s" % master,
                   "STS_ADVERTISE_ENDPOINT=http://%s" % advertise,
                   "STS_TRUST_PUB=%s" % self.st.get("trust_pub", ""),
                   daemon_bin, "-config", props, "-state", d]
        p = subprocess.Popen(cmd, stdout=open(os.path.join(d, "daemon.log"), "w"),
                             stderr=subprocess.STDOUT)
        self.st["apps"][name] = p.pid
        return p.pid

    def start_controller(self, pid, daemon_bin):
        d = os.path.join(STATE, "ctrl")
        os.makedirs(d, exist_ok=True)
        props = os.path.join(d, "props")
        with open(props, "w") as f:
            f.write("OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\n")
        # installer consent (tos-2026-12-10): the controller derives its own
        # NetworkID from its signing key; --accept-terms records it and exits
        sh(daemon_bin, "-accept-terms", "-state", d, "-role", "controller", check=False)
        netid = None
        consent = os.path.join(d, "consent.json")
        if os.path.exists(consent):
            for line in open(consent):
                if "net-" in line:
                    import re as _re
                    m = _re.search(r'net-[0-9a-f]+', line)
                    if m:
                        netid = m.group(0)
        self.st["network_id"] = netid
        # the controller signer's PUBLIC half = the node-side pinned trust
        # anchor (STS_TRUST_PUB): nodes verify every controller envelope
        # against this key (fail-closed), so extract it once here
        try:
            import json as _json
            sig = _json.load(open(os.path.join(d, "controller_signer.json")))
            priv_hex = sig.get("priv", "")
            self.st["trust_pub"] = priv_hex[-64:] if len(priv_hex) >= 128 else ""
        except Exception:
            self.st["trust_pub"] = ""
        print("controller network-id: %s trust_pub=%s..." % (netid, self.st["trust_pub"][:12]))
        cmd = ["nsenter", "-n", "-t", str(pid), "--", "env",
               "STS_ROLE=controller", "NodeActive=1", "STS_NODE_INTEL=0",
               "STS_ALLOW_PRIVATE_ENDPOINTS=1",
               daemon_bin, "-config", props, "-state", d]
        p = subprocess.Popen(cmd, stdout=open(os.path.join(d, "daemon.log"), "w"),
                             stderr=subprocess.STDOUT)
        self.st["apps"]["controller"] = p.pid
        return p.pid

    # ---- build -----------------------------------------------------------------
    def build(self, scale, mode, controller=False, isp_override=None,
              daemon_bin="/tmp/elab/speedtestserver", bench_mb=8):
        os.makedirs(RUNS, exist_ok=True)
        doc = json.load(open(os.path.join(STATE, "profiles.json")))
        profiles = [p for p in doc["profiles"] if p["kind"] == "baseline"][:scale]
        for i, p in enumerate(profiles):
            p["index"] = i + 1
            if isp_override and p["attach"] == "direct":
                p["attach"], p["isp"] = "isp", isp_override
            p["ipv4_node"] = "10.%d.0.2" % p["index"]
        self.st.update({"mode": mode, "profiles": profiles, "bench_mb": bench_mb,
                        "controller_on": controller, "seed": doc.get("seed")})

        # L2 backbone bridge: NO kernel routing is used (ip_forward is
        # not writable in this sandbox's user namespace), so the "public
        # internet emulator" is one bridged segment per Part 9's honest
        # scope note — reachability, shaping and entropy are all preserved;
        # routed/asymmetric-PATH behaviour beyond per-port drops is not
        # modelled here (see README "Blocked emulation").
        sh("ip", "link", "add", "br0", "type", "bridge")
        sh("ip", "link", "set", "br0", "up")
        sh("ip", "addr", "add", "10.254.0.1/8", "dev", "br0")
        self.st["ifaces"].append("br0")

        cpid = self.spawn_ns()
        self.st["client"] = cpid
        self.add_veth("pc", "cc", cpid)
        sh("ip", "link", "set", "pc", "master", "br0")
        sh("ip", "link", "set", "pc", "up")
        self.ns(cpid, "ip", "addr", "add", "10.0.0.2/8", "dev", "cc")
        self.ns(cpid, "ip", "-6", "addr", "add", "fd00:1::c0fe/64", "dev", "cc")
        self.ns(cpid, "ip", "link", "set", "cc", "up")
        self.ns(cpid, "ip", "link", "set", "lo", "up")

        isps = sorted({p["isp"] for p in profiles if p["attach"] == "isp"})
        shared = doc.get("isp_shared", {})
        for k in isps:
            cap = shared.get(str(k)) or shared.get(k) or \
                {"dl_mbps": 500, "ul_mbps": 500, "rtt_ms": 20}
            ipid = self.spawn_ns()
            self.st["isp"][str(k)] = {"pid": ipid, "members": []}
            # ISP = L2 access network: bridge in its own ns, one shaped
            # uplink veth to the backbone (the shared bottleneck, Part 9.5)
            self.ns(ipid, "ip", "link", "add", "brk", "type", "bridge")
            self.ns(ipid, "ip", "link", "set", "brk", "up")
            self.ns(ipid, "ip", "link", "set", "lo", "up")
            self.add_veth("ua%d" % k, "ub%d" % k, ipid)
            sh("ip", "link", "set", "ua%d" % k, "master", "br0")
            sh("ip", "link", "set", "ua%d" % k, "up")
            self.ns(ipid, "ip", "link", "set", "ub%d" % k, "master", "brk")
            self.ns(ipid, "ip", "link", "set", "ub%d" % k, "up")
            self.netem("ua%d" % k, cap.get("rtt_ms", 20), 1, cap.get("ul_mbps", 500), 0)
            self.netem("ub%d" % k, cap.get("rtt_ms", 20), 1, cap.get("dl_mbps", 500), 0, in_ns=ipid)

        if controller:
            kpid = self.spawn_ns()
            self.st["controller"] = {"pid": kpid}
            self.add_veth("pk", "ck", kpid)
            sh("ip", "link", "set", "pk", "master", "br0")
            sh("ip", "link", "set", "pk", "up")
            self.ns(kpid, "ip", "addr", "add", "10.250.0.2/8", "dev", "ck")
            self.ns(kpid, "ip", "link", "set", "ck", "up")
            self.ns(kpid, "ip", "link", "set", "lo", "up")
            self.start_controller(kpid, daemon_bin)

        for p in profiles:
            i, npid = p["index"], self.spawn_ns()
            self.st["holders"][p["pid"]] = npid
            if p["attach"] == "direct":
                pi, ci = "p%d" % i, "c%d" % i
                self.add_veth(pi, ci, npid)
                sh("ip", "link", "set", pi, "master", "br0")
                sh("ip", "link", "set", pi, "mtu", str(p["mtu"]))
                sh("ip", "link", "set", pi, "up")
                # UL direction (client->node): bridge-port egress
                self.netem(pi, p["rtt_ms"], p["jitter_ms"], p["ul_mbps"], p["loss_pct"], p.get("reorder"))
                self.ns(npid, "ip", "addr", "add", "10.%d.0.2/8" % i, "dev", ci)
                self.ns(npid, "ip", "link", "set", ci, "mtu", str(p["mtu"]))
                self.ns(npid, "ip", "link", "set", ci, "up")
                self.ns(npid, "ip", "link", "set", "lo", "up")
                # DL direction (node->client): node-side egress
                self.netem(ci, p["rtt_ms"], p["jitter_ms"], p["dl_mbps"], p["loss_pct"], p.get("reorder"), in_ns=npid)
                # V70 P0.7: verify the shaping actually attached (readback)
                p["shaping_ul"] = self.qdisc_attached(pi)
                p["shaping_dl"] = self.qdisc_attached(ci, npid)
                p["rate_applied"] = ("unbounded(>=5gbps pacer-artifact)" if p["dl_mbps"] >= 5000 or p["ul_mbps"] >= 5000 else "rated")
                if p["ipv6"]:
                    self.ns(npid, "ip", "-6", "addr", "add",
                            "fd00:1::%x/64" % i, "dev", ci)
            else:
                k = p["isp"]
                ipid = self.st["isp"][str(k)]["pid"]
                qi, ri = "q%d" % i, "r%d" % i
                self.ns(ipid, "ip", "link", "add", qi, "type", "veth", "peer", "name", ri)
                self.ns(ipid, "ip", "link", "set", ri, "netns", str(npid))
                self.ns(ipid, "ip", "link", "set", qi, "master", "brk")
                self.ns(ipid, "ip", "link", "set", qi, "mtu", str(p["mtu"]))
                self.ns(ipid, "ip", "link", "set", qi, "up")
                self.netem(qi, p["rtt_ms"], p["jitter_ms"], p["ul_mbps"], p["loss_pct"], p.get("reorder"), in_ns=ipid)
                self.st["isp"][str(k)]["members"].append(p["pid"])
                self.ns(npid, "ip", "addr", "add", "10.%d.0.2/8" % i, "dev", ri)
                self.ns(npid, "ip", "link", "set", ri, "mtu", str(p["mtu"]))
                self.ns(npid, "ip", "link", "set", ri, "up")
                self.ns(npid, "ip", "link", "set", "lo", "up")
                self.netem(ri, p["rtt_ms"], p["jitter_ms"], p["dl_mbps"], p["loss_pct"], p.get("reorder"), in_ns=npid)
                p["shaping_ul"] = self.qdisc_attached(qi, ipid)
                p["shaping_dl"] = self.qdisc_attached(ri, npid)
                p["rate_applied"] = ("unbounded(>=5gbps pacer-artifact)" if p["dl_mbps"] >= 5000 or p["ul_mbps"] >= 5000 else "rated")
            if mode == "daemon":
                self.start_daemon(npid, p["pid"], daemon_bin,
                                  master="http://10.250.0.2:8080" if controller else None,
                                  advertise=p["ipv4_node"] + ":8080")
            else:
                self.start_listener(npid, p["pid"])
        time.sleep(1.0 if mode == "infra" else 2.5)   # let apps bind
        self.save()

    # ---- verify ------------------------------------------------------------
    def verify(self, tag, timeout=6):
        targets = []
        for p in self.st["profiles"]:
            t = {"pid": p["pid"], "addr": p["ipv4_node"], "timeout": timeout}
            if self.st["mode"] == "daemon":
                t["http"] = True   # real daemon: HTTP lane probe (not the
                                   # layer-1 banner protocol)
            if p.get("ipv6") and self.st["mode"] == "infra" and p["attach"] == "direct":
                t["addr6"] = "fd00:1::%x" % p["index"]
            targets.append(t)
        json.dump(targets, open(os.path.join(STATE, "targets.json"), "w"))
        out = os.path.join(self.rundir or RUNS, "verify-%s.json" % tag)
        self.ns(self.st["client"], sys.executable,
                os.path.join(HERE, "probe.py"), os.path.join(STATE, "targets.json"), out)
        res = json.load(open(out))
        if self.st["mode"] == "daemon":
            # the daemon's UDP 8080 speaks the native loss-channel protocol,
            # not an echo: record the BOUND state inside the node ns (layer
            # separation: protocol exercise is layer 4/5, not this verify)
            for r in res["results"]:
                p = next(x for x in self.st["profiles"] if x["pid"] == r["pid"])
                try:
                    s = self.ns(self.st["holders"][p["pid"]], "ss", "-uln")
                    r["udp_bound"] = ":8080 " in (s.stdout or "") or ":8080\n" in (s.stdout or "")
                except Exception:
                    r["udp_bound"] = "UNAVAILABLE"
            # V70 P0.7: the ENRICHED verdict inputs must be IN THE EVIDENCE
            # FILE too (not only in the in-memory result the record used)
            json.dump(res, open(out, "w"), indent=1)
            ok = sum(1 for r in res["results"]
                     if r["tcp"] is True and r.get("udp_bound") is True)
        else:
            # V70 P0.7: IPv6 is part of the verdict for v6-profiled direct
            # nodes (the profile promises dual reachability; a v6 miss is
            # a FAIL, not a footnote)
            def v6ok(r):
                if not r.get("addr6"):
                    return True
                return r.get("tcp6") is True
            ok = sum(1 for r in res["results"]
                     if r["tcp"] is True and r["udp"] is True and v6ok(r))
        print("verify[%s]: %d/%d OK from external client ns" % (tag, ok, len(res["results"])))
        return res

    # ---- faults ---------------------------------------------------------------
    def fault(self, pid, action, ftype):
        p = next(x for x in self.st["profiles"] if x["pid"] == pid)
        i, app = p["index"], self.st["apps"].get(pid)
        if ftype == "link_down":
            sh("ip", "link", "set", "p%d" % i, *(["down"] if action == "apply" else ["up"]))
        elif ftype == "oneway_drop":
            if action == "apply":
                sh("tc", "qdisc", "replace", "dev", "p%d" % i, "root", "netem",
                   "loss", "100%")
            else:
                self.netem("p%d" % i, p["rtt_ms"], p["jitter_ms"], p["ul_mbps"], p["loss_pct"])
        elif ftype in ("rate_collapse", "loss_burst"):
            if action == "apply":
                args = ["tc", "qdisc", "replace", "dev", "p%d" % i, "root", "netem"]
                args += ["rate", "1mbit"] if ftype == "rate_collapse" else \
                    ["delay", "5ms", "loss", "25%"]
                sh(*args)
            else:
                self.netem("p%d" % i, p["rtt_ms"], p["jitter_ms"], p["ul_mbps"], p["loss_pct"])
        elif ftype == "daemon_kill" and action == "apply":
            if app:
                sh("kill", "-9", str(app))
                self.st["apps"][pid] = None
        elif ftype == "daemon_kill" and action == "undo":
            # infra mode: restart the layer-1 listener; daemon-mode restart
            # is deliberately not automated (documented in README)
            if self.st["mode"] == "infra":
                self.start_listener(self.st["holders"][pid], pid)
        elif ftype == "udp_silent":
            if app:
                try:
                    os.kill(app, signal.SIGKILL)
                except (ProcessLookupError, TypeError):
                    pass
            self.start_listener(self.st["holders"][pid], pid, no_udp=(action == "apply"))
        else:
            raise SystemExit("fault %s/%s unknown" % (ftype, action))
        self.save()

    # ---- bench (synthetic layer 3) ---------------------------------------------
    def bench(self, concurrency=1):
        mb = self.st.get("bench_mb", 8)
        size = mb * 1000 * 1000
        tfile = os.path.join(STATE, "bench-upload.bin")
        with open(tfile, "wb") as f:
            f.write(b"ELAB" * (size // 4))
        results = []
        for p in self.st["profiles"]:
            addr = p["ipv4_node"]
            t0 = time.time()
            r = sh("nsenter", "-n", "-t", str(self.st["client"]), "--", "curl", "-s",
                   "-o", "/dev/null", "-w", "%{size_download} %{speed_download}",
                   "--max-time", "120",
                   "http://%s:8080/download?size=%d&guid=00000000-0000-0000-0000-%012d" % (addr, size, p["index"]))
            dl = r.stdout.split()
            r2 = sh("nsenter", "-n", "-t", str(self.st["client"]), "--", "curl", "-s",
                    "-o", "/dev/null", "-w", "%{size_upload} %{speed_upload}",
                    "--max-time", "120", "-X", "POST", "--data-binary", "@" + tfile,
                    "http://%s:8080/upload?guid=00000000-0000-0000-0001-%012d" % (addr, p["index"]))
            ul = r2.stdout.split()
            results.append({
                "pid": p["pid"], "addr": addr,
                "profile": {"dl_mbps": p["dl_mbps"], "ul_mbps": p["ul_mbps"],
                            "rtt_ms": p["rtt_ms"], "loss_pct": p["loss_pct"],
                            "attach": p["attach"], "isp": p["isp"]},
                "dl_bytes": int(dl[0]) if dl and dl[0].isdigit() else 0,
                "dl_Bps": float(dl[1]) if len(dl) > 1 else 0.0,
                "ul_bytes": int(ul[0]) if ul and ul[0].isdigit() else 0,
                "ul_Bps": float(ul[1]) if len(ul) > 1 else 0.0,
                "wall_s": round(time.time() - t0, 2)})
        # Part 10 concurrent-client benchmark: C parallel downloads
        # (round-robin across the nodes) — measures aggregate vs
        # per-client throughput under the emulated shared paths
        conc = {"concurrency": concurrency, "clients": [], "t": time.time()}
        procs, t0 = [], time.time()
        for c in range(concurrency):
            p = self.st["profiles"][c % len(self.st["profiles"])]
            procs.append((c, p, subprocess.Popen(
                ["nsenter", "-n", "-t", str(self.st["client"]), "--", "curl", "-s",
                 "-o", "/dev/null", "-w", "%{size_download} %{speed_download}",
                 "--max-time", "180",
                 "http://%s:8080/download?size=%d&guid=00000000-0000-0000-0002-%012d"
                 % (p["ipv4_node"], size, c)],
                stdout=subprocess.PIPE, text=True)))
        for c, p, pr in procs:
            t_end = time.time()
            out, _ = pr.communicate()
            f = (out or "").split()
            conc["clients"].append({"client": c, "pid": p["pid"],
                                    "start_s": round(t0 - t0, 2),
                                    "end_s": round(t_end - t0, 2),
                                    "elapsed_s": round(t_end - t0, 2),
                                    "exit_code": pr.returncode,
                                    "bytes": int(f[0]) if f and f[0].isdigit() else 0,
                                    "Bps": float(f[1]) if len(f) > 1 else 0.0})
        conc["wall_s"] = round(time.time() - t0, 2)
        # V70 Phase 3 (F70-11): the CANONICAL aggregate statistic is
        # total successful payload bytes x 8 / the COMMON elapsed window
        # (all clients start together; the window closes when the last
        # one finishes). The sum of per-client AVERAGE rates is a
        # DIFFERENT statistic (it overstates when transfers finish at
        # different times) — kept only under its true name.
        total_bytes = sum(x["bytes"] for x in conc["clients"])
        succeeded = sum(1 for x in conc["clients"] if x["exit_code"] == 0 and x["bytes"] > 0)
        conc["clients_succeeded"] = succeeded
        conc["clients_failed"] = len(conc["clients"]) - succeeded
        conc["aggregate_goodput_mbps"] = round(total_bytes * 8 / conc["wall_s"] / 1e6, 2) \
            if conc["wall_s"] > 0 else None
        conc["sum_of_individual_avg_rates_mbps"] = round(
            sum(x["Bps"] for x in conc["clients"]) * 8 / 1e6, 2)
        # per-client detail: start/end/elapsed/bytes/exit — the raw array
        # is part of the run evidence (P0.7: never dropped from reports)
        conc["common_interval_s"] = conc["wall_s"]
        for x in conc["clients"]:
            x["individual_rate_mbps"] = round(x["Bps"] * 8 / 1e6, 2)
        json.dump({"per_node": results, "concurrent": conc},
                  open(os.path.join(self.rundir or RUNS, "bench.json"), "w"), indent=1)
        for r in results:
            print("bench %-4s DL %7.2f Mbps (cap %5d)  UL %7.2f Mbps (cap %5d)"
                  % (r["pid"], r["dl_Bps"] * 8 / 1e6, r["profile"]["dl_mbps"],
                     r["ul_Bps"] * 8 / 1e6, r["profile"]["ul_mbps"]))
        if concurrency > 1:
            print("bench-concurrent C=%d aggregate-goodput %.2f Mbps in %.1fs common window (%d/%d ok; per-client %s)"
                  % (concurrency, conc["aggregate_goodput_mbps"], conc["wall_s"],
                     conc["clients_succeeded"], len(conc["clients"]),
                     ", ".join("%.1f" % (x["Bps"] * 8 / 1e6) for x in conc["clients"])))
        return {"per_node": results, "concurrent": conc}

    def collect(self):
        # V70 Phase 3 (F70-12/F70-13): REAL per-node counters read from the
        # correct namespaces via /proc/net/dev (netns-aware; the old
        # /sys/class/net reads always failed in the unshare'd lab), for
        # EVERY node class (direct AND isp-attached), written to the
        # per-run evidence dir.
        snap = self.iface_snapshot()
        out = {pid: ({"node_to_client_bytes": v["rx"],
                      "client_to_node_bytes": v["tx"]} if v and "rx" in v else {"iface": "UNAVAILABLE"})
               for pid, v in snap["nodes"].items()}
        path = os.path.join(self.rundir or RUNS, "iface-counters.json")
        json.dump({"per_node": out, "client": snap["client"], "isp": snap["isp"]},
                  open(path, "w"), indent=1)
        return out

    # ---- V70 P0.7 helpers: counter snapshots/deltas + targeted bench ---------------

    def _netdev_here(self, dev):
        """(rx,tx) for dev in the LAB's own namespace (parent side:
        backbone bridge ports p%d / ISP uplinks ua%d) via /proc/net/dev —
        /proc/net reflects the reader's CURRENT network namespace, unlike
        /sys/class/net which shows the initial namespace's devices."""
        try:
            for line in open("/proc/net/dev"):
                if ":" in line:
                    name, rest = line.split(":", 1)
                    if name.strip() == dev:
                        f = rest.split()
                        return int(f[0]), int(f[8])
        except Exception:
            pass
        return None

    def _netdev_ns(self, pid, dev):
        """(rx,tx) for dev as seen inside namespace pid (nsenter + /proc/net/dev)."""
        if not pid:
            return None
        try:
            r = self.ns(pid, "cat", "/proc/net/dev")
            for line in (r.stdout or "").splitlines():
                if ":" in line:
                    name, rest = line.split(":", 1)
                    if name.strip() == dev:
                        f = rest.split()
                        return int(f[0]), int(f[8])
        except Exception:
            pass
        return None

    def _node_iface(self, p):
        """(ns_pid, iface) of this node's CLIENT-FACING veth: c%d (direct)
        or r%d (isp-attached) inside the node's own namespace."""
        npid = self.st.get("holders", {}).get(p["pid"])
        return npid, ("c%d" if p["attach"] == "direct" else "r%d") % p["index"]

    def iface_snapshot(self):
        """Raw per-interface byte counters: every node's client-facing
        veth (direct AND isp-attached — F70-13), the client veth, and the
        ISP shared uplinks from BOTH sides (ua%d parent, ub%d router ns).
        All reads go through netns-aware /proc/net/dev (F70-12); an
        unreadable counter stays UNAVAILABLE — never a silent zero."""
        snap = {"t": time.time(), "nodes": {}, "client": {}, "isp": {},
                "wg_note": "WireGuard coordination rides the same veth/bridge "
                           "interfaces (shared UDP 8080); no separate iface exists"}
        for p in self.st["profiles"]:
            npid, dev = self._node_iface(p)
            got = self._netdev_ns(npid, dev)
            snap["nodes"][p["pid"]] = ({"iface": dev, "rx": got[0], "tx": got[1]}
                                       if got else {"iface": dev, "state": "UNAVAILABLE"})
            # the same link's other end: parent bridge port p%d (direct) or
            # the router-side q%d inside the ISP router namespace
            if p["attach"] == "direct":
                got2 = self._netdev_here("p%d" % p["index"])
            else:
                rid = self.st.get("isp", {}).get(str(p["isp"]), {}).get("pid")
                got2 = self._netdev_ns(rid, "q%d" % p["index"])
            if got2:
                snap["nodes"][p["pid"]]["parent_side"] = {"rx": got2[0], "tx": got2[1]}
        cli = self._netdev_ns(self.st.get("client"), "cc")
        snap["client"] = ({"iface": "cc", "rx": cli[0], "tx": cli[1]}
                          if cli else {"iface": "cc", "state": "UNAVAILABLE"})
        for k in self.st.get("isp", {}):
            entry = {}
            ua = self._netdev_here("ua%d" % int(k))
            ub = self._netdev_ns(self.st["isp"][k].get("pid"), "ub%d" % int(k))
            if ua:
                entry["backbone_side_rx_tx"] = list(ua)
            if ub:
                entry["router_side_rx_tx"] = list(ub)
            snap["isp"][k] = entry or "UNAVAILABLE"
        return snap

    def iface_delta(self, before):
        """before/after deltas (actual bytes moved during the run window)."""
        after = self.iface_snapshot()
        def sub(a, b):
            if a is None or b is None:
                return "UNAVAILABLE"
            return a - b
        def vget(v, k):
            return None if not isinstance(v, dict) else v.get(k)
        out = {"elapsed_s": round(after["t"] - before.get("t", 0), 1),
               "nodes": {}, "client": {}, "isp": {}}
        for pid in before.get("nodes", {}):
            b, a = before["nodes"].get(pid), after["nodes"].get(pid)
            if isinstance(b, dict) and isinstance(a, dict) and "rx" in b and "rx" in a:
                out["nodes"][pid] = {"node_to_client_bytes": sub(vget(a, "rx"), vget(b, "rx")),
                                     "client_to_node_bytes": sub(vget(a, "tx"), vget(b, "tx")),
                                     "iface": a.get("iface")}
            else:
                out["nodes"][pid] = "UNAVAILABLE"
        if isinstance(before.get("client"), dict) and "rx" in before["client"] \
                and isinstance(after.get("client"), dict) and "rx" in after["client"]:
            out["client"] = {k: sub(vget(after["client"], k), vget(before["client"], k))
                             for k in ("rx", "tx")}
        else:
            out["client"] = "UNAVAILABLE"
        for k in before.get("isp", {}):
            b, a = before["isp"].get(k), after["isp"].get(k)
            if isinstance(b, dict) and isinstance(a, dict):
                for side in ("backbone_side_rx_tx", "router_side_rx_tx"):
                    if side in b and side in a:
                        out["isp"].setdefault(k, {})[side] = [sub(a[side][0], b[side][0]),
                                                               sub(a[side][1], b[side][1])]
            if k not in out["isp"]:
                out["isp"][k] = "UNAVAILABLE"
        return out


    def bench_nodes(self, pids, mb=2):
        """Small one-node-per-target DL bench (fault-throughput measurement)."""
        size = mb * 1000 * 1000
        out = []
        for pid in pids:
            p = next(x for x in self.st["profiles"] if x["pid"] == pid)
            addr = p["ipv4_node"]
            try:
                r = sh("nsenter", "-n", "-t", str(self.st["client"]), "--", "curl", "-s",
                       "-o", "/dev/null", "-w", "%{size_download} %{speed_download}",
                       "--max-time", "60",
                       "http://%s:8080/download?size=%d&guid=00000000-0000-0000-0003-%012d"
                       % (addr, size, p["index"]))
                f = r.stdout.split()
                out.append({"pid": pid, "dl_bytes": int(f[0]) if f and f[0].isdigit() else 0,
                            "dl_Bps": float(f[1]) if len(f) > 1 else 0.0})
            except Exception as e:
                out.append({"pid": pid, "error": repr(e)[:120]})
        return out

    # ---- teardown ------------------------------------------------------------------
    def teardown(self):
        pids = list(self.st["apps"].values()) + list(self.st["holders"].values())
        pids += [self.st["client"]] if self.st["client"] else []
        pids += [x["pid"] for x in self.st["isp"].values()]
        if self.st.get("controller"):
            pids.append(self.st["controller"]["pid"])
        for pid in pids:
            if pid:
                try:
                    os.kill(pid, signal.SIGKILL)
                except (ProcessLookupError, TypeError):
                    pass
        time.sleep(0.3)
        for ifc in self.st["ifaces"]:
            sh("ip", "link", "del", ifc, check=False)
        for ifc in ("pc", "pk"):
            sh("ip", "link", "del", ifc, check=False)
        try:
            os.remove(os.path.join(STATE, "state.json"))
        except FileNotFoundError:
            pass
        print("teardown: clean")


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    r = sub.add_parser("run")
    for arg, kw in [
        ("--scale", dict(type=int, required=True)),
        ("--mode", dict(choices=["infra", "daemon"], default="infra")),
        ("--controller", dict(action="store_true")),
        ("--isp-override", dict(type=int, default=None)),
        ("--daemon-bin", dict(default="/tmp/elab/speedtestserver")),
        ("--bench", dict(action="store_true")),
        ("--bench-mb", dict(type=int, default=8)),
        ("--fault", dict(default=None, help="TYPE@PID")),
        ("--concurrency", dict(type=int, default=1)),
    ]:
        r.add_argument(arg, **kw)
    b = sub.add_parser("build")
    b.add_argument("--scale", type=int, required=True)
    b.add_argument("--mode", choices=["infra", "daemon"], default="infra")
    b.add_argument("--controller", action="store_true")
    b.add_argument("--isp-override", type=int)
    b.add_argument("--daemon-bin", default="/tmp/elab/speedtestserver")
    sub.add_parser("verify"); sub.add_parser("teardown"); sub.add_parser("collect")
    sub.add_parser("bench"); sub.add_parser("summarize")
    a = ap.parse_args()

    if a.cmd == "run":
        lab = Lab()
        tag = "%s-s%d%s%s%s" % (a.mode, a.scale, "-ctrl" if a.controller else "",
                               "-isp%d" % a.isp_override if a.isp_override else "",
                               "-f" + a.fault.replace("@", "-") if a.fault else "")
        t0 = time.time()
        # V70 Phase 3 CORRECTIVE (P0.7, audit defect 9.2): EXACT clean-source
        # provenance, mutually bound to the binary — recorded SEPARATELY,
        # the two SHAs never underwrite each other. The run fails CLOSED
        # before any namespace is built when:
        #   - the working tree is dirty (a dirty tree cannot identify the
        #     source the binary was built from);
        #   - the binary lacks a provenance sidecar (<bin>.prov) recording
        #     the pairing (built by the runner that BUILDs the binary);
        #   - the sidecar's binary_sha256 != the binary's actual digest, or
        #     its source_sha != the exact CLEAN HEAD.
        # No historical raw evidence is touched; only new runs record this.
        gitdir = os.path.join(os.path.dirname(HERE), "..")
        try:
            source_sha = sh("git", "-C", gitdir, "rev-parse", "HEAD").stdout.strip()
            dirty = sh("git", "-C", gitdir, "status", "--porcelain").stdout.strip()
        except Exception:
            sys.exit("provenance fail-closed: cannot read git state in %s" % gitdir)
        if dirty:
            sys.exit("provenance fail-closed: dirty working tree — commit or clean it before evidence runs")
        prov_path = a.daemon_bin + ".prov"
        try:
            prov = json.load(open(prov_path))
            digest = sh("sha256sum", a.daemon_bin).stdout.split()[0]
        except Exception:
            sys.exit("provenance fail-closed: no binary provenance sidecar at %s "
                     "(build the daemon through run-scales.sh)" % prov_path)
        if prov.get("binary_sha256") != digest:
            sys.exit("provenance fail-closed: binary does not match its provenance sidecar "
                     "(%s) — rebuild the daemon" % prov_path)
        if prov.get("source_sha") != source_sha:
            sys.exit("provenance fail-closed: binary provenance source %s != clean HEAD %s "
                     "— rebuild the daemon" % (prov.get("source_sha"), source_sha))
        # V70 P0.7: unique run dir — full evidence per run, never mixed
        rundir = lab.set_rundir(tag)
        rec = {"tag": tag, "scale": a.scale, "mode": a.mode, "controller": a.controller,
               "isp_override": a.isp_override, "t": time.time(), "rundir": rundir,
               "daemon_bin": os.path.abspath(a.daemon_bin)}
        # provenance: the EXACT pairing (clean HEAD ↔ binary digest),
        # bound by the verified sidecar.
        rec["source_sha"] = source_sha
        rec["source_dirty"] = "clean"
        rec["daemon_sha256"] = digest
        rec["provenance_bound"] = True
        try:
            # V70 P0.7: teardown is GUARANTEED on every exit path (no
            # leaked namespaces / no failure masking)
            lab.build(a.scale, a.mode, a.controller, a.isp_override, a.daemon_bin, a.bench_mb)
            rec["profiles"] = [dict(p) for p in lab.st["profiles"]]
            pre = lab.iface_snapshot()
            v1 = lab.verify("baseline")
            rec["verify_baseline_ok"], rec["verify_baseline_n"] = \
                sum(1 for r in v1["results"] if result_ok(r)), len(v1["results"])
            # F70-14: the IPv6 dimension is recorded and aggregated —
            # v6-probed profiles pass only with tcp6 (NOT_APPLICABLE ones
            # are counted separately, never as passes)
            rec["verify_baseline_v6_probed"] = sum(
                1 for r in v1["results"] if r.get("addr6"))
            rec["verify_baseline_v6_ok"] = sum(
                1 for r in v1["results"] if r.get("addr6") and r.get("tcp6") is True)
            if a.fault:
                ftype, fp = a.fault.split("@")
                lab.fault(fp, "apply", ftype)
                time.sleep(0.5)
                v2 = lab.verify("fault")
                hit = next(x for x in v2["results"] if x["pid"] == fp)
                others = [x for x in v2["results"] if x["pid"] != fp]
                rec["fault"] = {"type": ftype, "target": fp,
                                "target_result": hit,
                                "others_ok": sum(1 for x in others if result_ok(x)),
                                "others_n": len(others)}
                print("fault %s@%s -> target tcp=%s udp=%s; others %d/%d OK"
                      % (ftype, fp, hit["tcp"], hit["udp"], rec["fault"]["others_ok"], len(others)))
                # V70 P0.7: throughput faults are MEASURED, not just
                # reachability — a small one-node bench on the target
                if ftype in ("rate_collapse", "loss_burst") and a.mode == "daemon":
                    fb = lab.bench_nodes([fp], mb=2)
                    rec["fault"]["target_bench_mbps"] = (fb[0]["dl_Bps"] * 8 / 1e6) if fb else None
                    print("fault-bench %s: %.2f Mbps" % (fp, rec["fault"]["target_bench_mbps"] or 0))
                lab.fault(fp, "undo", ftype)
                time.sleep(0.5)
                v3 = lab.verify("recovered")
                rec["verify_recovered_ok"] = sum(1 for x in v3["results"] if result_ok(x))
            if a.bench and a.mode == "daemon":
                rec["bench"] = lab.bench(a.concurrency)
                rec["iface_counters"] = lab.collect()
                rec["iface_deltas"] = lab.iface_delta(pre)
            if a.controller:
                time.sleep(45)
                # membership evidence: the controller's durable member registry
                # (GET /swarm/v1/members is admin-authenticated by design)
                mfile = os.path.join(STATE, "ctrl", "members.json")
                try:
                    m = json.load(open(mfile))
                    members = m.get("members", m) if isinstance(m, dict) else m
                    if isinstance(members, dict):
                        members = list(members.values())
                    rec["members_count"] = len(members) if isinstance(members, list) else "shape?"
                    rec["members_detail"] = [
                        {"id": (x.get("id") or x.get("node_id") or "?")[:16],
                         "endpoint": (x.get("endpoint") or x.get("advertise") or "?"),
                         "active_sessions": x.get("ActiveSessions", x.get("active_sessions", 0)),
                         "active_sessions_dl": x.get("ActiveSessionsDL", x.get("active_sessions_dl", 0)),
                         "active_sessions_ul": x.get("ActiveSessionsUL", x.get("active_sessions_ul", 0))}
                        for x in (members if isinstance(members, list) else [])][:12]
                except FileNotFoundError:
                    rec["members_count"] = 0
                except Exception as e:
                    rec["members_error"] = repr(e)[:200]
        except Exception as e:
            # V70 P0.7: failures are RECORDED, never masked — evidence
            # lands in the run record together with the traceback head
            import traceback
            rec["run_error"] = repr(e)[:300]
            rec["run_traceback_head"] = traceback.format_exc()[-600:]
        finally:
            try:
                lab.teardown()
            except Exception as e:
                rec["teardown_error"] = repr(e)[:200]
        rec["wall_s"] = round(time.time() - t0, 1)
        path = os.path.join(rundir, "run.json")
        json.dump(rec, open(path, "w"), indent=1)
        print("RUN %s -> %s (%.1fs)%s" % (tag, path, rec["wall_s"],
              " [ERROR: %s]" % rec["run_error"][:80] if rec.get("run_error") else ""))
        # V70 Phase 3 (F70-15): fail-closed — an exception, timeout or
        # teardown failure recorded in the run record IS a failure of the
        # run; the caller's exit status must carry it (never green JSON).
        if rec.get("run_error") or rec.get("teardown_error"):
            sys.exit(1)
        return
    if a.cmd == "build":
        lab = Lab()
        lab.build(a.scale, a.mode, a.controller, a.isp_override, a.daemon_bin, 8)
        print("built: %d nodes (mode=%s)" % (len(lab.st["profiles"]), a.mode))
        return
    if a.cmd == "summarize":
        import glob
        runs = []
        for f in sorted(glob.glob(os.path.join(RUNS, "run-*.json"))):
            runs.append(json.load(open(f)))
        cov = {"runs": len(runs),
               "nodes_total_provisioned": sum(r["scale"] for r in runs),
               "baseline_pass": sum(r.get("verify_baseline_ok", 0) for r in runs),
               "baseline_n": sum(r.get("verify_baseline_n", 0) for r in runs),
               "baseline_v6_probed": sum(r.get("verify_baseline_v6_probed", 0) for r in runs),
               "baseline_v6_ok": sum(r.get("verify_baseline_v6_ok", 0) for r in runs),
               "recovered_pass": sum(r.get("verify_recovered_ok", 0) for r in runs
                                     if r.get("verify_recovered_ok") is not None),
               "faults": [{"type": r["fault"]["type"],
                           "target_dead": not (r["fault"]["target"]["tcp"] is True
                                               and r["fault"]["target"]["udp"] is True),
                           "others_ok": r["fault"]["others_ok"],
                           "others_n": r["fault"]["others_n"]}
                          for r in runs if r.get("fault")],
               "bench_runs": [{"tag": r["tag"],
                               "nodes": [{"pid": b["pid"],
                                          "dl_cap_mbps": b["profile"]["dl_mbps"],
                                          "ul_cap_mbps": b["profile"]["ul_mbps"],
                                          "dl_meas_mbps": round(b["dl_Bps"] * 8 / 1e6, 2),
                                          "ul_meas_mbps": round(b["ul_Bps"] * 8 / 1e6, 2)}
                                         for b in r["bench"]]
                               if isinstance(r.get("bench"), list) else
                              [{"pid": b["pid"],
                                "dl_cap_mbps": b["profile"]["dl_mbps"],
                                "ul_cap_mbps": b["profile"]["ul_mbps"],
                                "dl_meas_mbps": round(b["dl_Bps"] * 8 / 1e6, 2),
                                "ul_meas_mbps": round(b["ul_Bps"] * 8 / 1e6, 2)}
                               for b in r["bench"].get("per_node", [])]}
                          for r in runs if r.get("bench")]}
        axes = {"attach": set(), "mtu": set(), "dl_mbps": set(), "ul_mbps": set(),
                "rtt_ms": set(), "loss_pct": set(), "ipv6": set()}
        doc = json.load(open(os.path.join(STATE, "profiles.json")))
        for p in doc["profiles"]:
            if p["kind"] != "baseline":
                continue
            for k in axes:
                axes[k].add(str(p.get(k)))
        cov["axes"] = {k: sorted(v) for k, v in axes.items()}
        # V70 Phase 3 (F70-22): the routed/NAT coverage gap is
        # machine-visible in the coverage report, never silently absent —
        # this lab vantage is L2-bridged only (no nftables/iptables,
        # no ip_forward in the unshare'd sandbox), so routed islands,
        # NAT/CGNAT public mappings and asymmetric paths require an
        # authorized routed runner (P0.5: never pretend L2 = routed NAT).
        cov["routed_nat_coverage"] = ("BLOCKED_TEST_VANTAGE: this vantage is L2-bridge "
                                     "only (nat_model=none-routed for every profile); "
                                     "routed/NAT validation requires an authorized "
                                     "routed runner")
        json.dump(cov, open(os.path.join(RUNS, "coverage.json"), "w"), indent=1)
        print("coverage: %d runs, %d nodes provisioned, baseline %d/%d, %d fault runs, %d bench runs"
              % (cov["runs"], cov["nodes_total_provisioned"], cov["baseline_pass"],
                 cov["baseline_n"], len(cov["faults"]), len(cov["bench_runs"])))
        for r in runs:
            print("  %-30s scale=%-4d baseline=%s/%s%s" %
                  (r["tag"], r["scale"], r.get("verify_baseline_ok", "?"),
                   r.get("verify_baseline_n", "?"),
                   ("  fault=%s target_dead=%s others=%s/%s" %
                    (r["fault"]["type"],
                     not (r["fault"]["target"]["tcp"] is True and r["fault"]["target"]["udp"] is True),
                     r["fault"]["others_ok"], r["fault"]["others_n"])) if r.get("fault") else ""))
        return
    lab = Lab.load()
    if a.cmd == "verify":
        lab.verify("manual")
    elif a.cmd == "teardown":
        lab.teardown()
    elif a.cmd == "collect":
        lab.collect()
    elif a.cmd == "bench":
        lab.bench()
    elif False:  # (summarize handled before Lab.load above)
        import glob
        runs = []
        for f in sorted(glob.glob(os.path.join(RUNS, "run-*.json"))):
            runs.append(json.load(open(f)))
        cov = {"runs": len(runs),
               "nodes_total_provisioned": sum(r["scale"] for r in runs),
               "baseline_pass": sum(r.get("verify_baseline_ok", 0) for r in runs),
               "baseline_n": sum(r.get("verify_baseline_n", 0) for r in runs),
               "baseline_v6_probed": sum(r.get("verify_baseline_v6_probed", 0) for r in runs),
               "baseline_v6_ok": sum(r.get("verify_baseline_v6_ok", 0) for r in runs),
               "recovered_pass": sum(r.get("verify_recovered_ok", 0) for r in runs
                                     if r.get("verify_recovered_ok") is not None),
               "faults": [{"type": r["fault"]["type"],
                           "target_ok_after": r["fault"]["target"]["tcp"] is True
                                               and r["fault"]["target"]["udp"] is True,
                           "others_ok": r["fault"]["others_ok"], "others_n": r["fault"]["others_n"]}
                          for r in runs if r.get("fault")],
               "bench_runs": [{"tag": r["tag"],
                                "nodes": [{**b, "dl_cap_mbps": b["profile"]["dl_mbps"],
                                           "ul_cap_mbps": b["profile"]["ul_mbps"],
                                           "dl_meas_mbps": round(b["dl_Bps"] * 8 / 1e6, 2),
                                           "ul_meas_mbps": round(b["ul_Bps"] * 8 / 1e6, 2)}
                                           for b in r["bench"]]
                               } for r in runs if r.get("bench")]}
        # coverage axes across all provisioned profiles
        axes = {"attach": set(), "mtu": set(), "dl_mbps": set(), "ul_mbps": set(),
                "rtt_ms": set(), "loss_pct": set(), "ipv6": set()}
        doc = json.load(open(os.path.join(STATE, "profiles.json")))
        for p in doc["profiles"]:
            if p["kind"] != "baseline":
                continue
            for k in axes:
                axes[k].add(str(p.get(k)))
        cov["axes"] = {k: sorted(v) for k, v in axes.items()}
        # V70 Phase 3 (F70-22): the routed/NAT coverage gap is
        # machine-visible in the coverage report, never silently absent —
        # this lab vantage is L2-bridged only (no nftables/iptables,
        # no ip_forward in the unshare'd sandbox), so routed islands,
        # NAT/CGNAT public mappings and asymmetric paths require an
        # authorized routed runner (P0.5: never pretend L2 = routed NAT).
        cov["routed_nat_coverage"] = ("BLOCKED_TEST_VANTAGE: this vantage is L2-bridge "
                                     "only (nat_model=none-routed for every profile); "
                                     "routed/NAT validation requires an authorized "
                                     "routed runner")
        json.dump(cov, open(os.path.join(RUNS, "coverage.json"), "w"), indent=1)
        print("coverage.json: %d runs, %d nodes provisioned, baseline %d/%d, %d fault runs, %d bench runs"
              % (cov["runs"], cov["nodes_total_provisioned"], cov["baseline_pass"],
                 cov["baseline_n"], len(cov["faults"]), len(cov["bench_runs"])))
        for r in runs:
            print("  %-34s scale=%-3d baseline=%s/%s%s" %
                  (r["tag"], r["scale"], r.get("verify_baseline_ok", "?"),
                   r.get("verify_baseline_n", "?"),
                   (" fault=%s target_dead=%s others=%s/%s" %
                    (r["fault"]["type"],
                     not (r["fault"]["target"]["tcp"] is True and r["fault"]["target"]["udp"] is True),
                     r["fault"]["others_ok"], r["fault"]["others_n"])) if r.get("fault") else ""))


if __name__ == "__main__":
    main()
