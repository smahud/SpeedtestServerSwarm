#!/usr/bin/env python3
"""tests/entropy-lab/profiles.py — V69 Workstream D: seeded network profiles.

MASTER PROMPT V69 Part 9.3: generate >=100 UNIQUE logical network profiles.
Every field below models one dimension of the high-entropy contract
(Part 3): no two members are assumed to share any network property.

The generator is fully SEEDED and deterministic: the same --seed always
yields the same profile set (reproducibility for the coverage report).

Honest scope notes (do not over-claim):
- nat_model / firewall classes are RECORDED but only the routed
  "public-IPv4-direct" class can be provisioned by lab.py in this
  sandbox (no nftables/iptables binary exists here) — see
  tests/entropy-lab/README.md "Blocked emulation".
- CPU/memory limits are NOT modelled (no cgroup control in the sandbox
  userns); resource heterogeneity is recorded as an unmodelled axis.
- RTT/jitter/loss/rate ARE enforced with tc netem on every veth.
"""
import argparse, json, random, hashlib

BW_BUCKETS = [10, 25, 50, 100, 250, 500, 1000, 2000, 5000, 10000]  # Mbps
MTU_CHOICES = [1500, 1500, 1500, 9000, 1280, 1400]                # common case first
LOSS_CHOICES = [0.0, 0.0, 0.0, 0.1, 0.3, 1.0, 2.0]                 # pct
FAULT_TYPES = ["link_down", "oneway_drop", "daemon_kill", "rate_collapse",
               "loss_burst", "udp_silent"]


def gen(count=100, fault_count=20, seed=20270101):
    rng = random.Random(seed)
    profiles = []
    # ISP groups for shared-bottleneck modelling (Part 9.5): ~25% of nodes
    # live behind one of 5 emulated ISP upstreams.
    isp_ids = [1, 2, 3, 4, 5]
    isp_shared = {k: {"dl_mbps": rng.choice([250, 500, 1000]),
                     "ul_mbps": rng.choice([250, 500, 1000]),
                     "rtt_ms": rng.choice([5, 20, 40])} for k in isp_ids}
    for i in range(1, count + 1):
        attach = "isp" if rng.random() < 0.25 else "direct"
        isp = rng.choice(isp_ids) if attach == "isp" else None
        dl = rng.choice(BW_BUCKETS)
        ul = rng.choice(BW_BUCKETS)          # independent: asymmetric links
        rtt = rng.choice([1, 2, 5, 10, 20, 30, 50, 80, 120, 200]) if attach == "direct" \
            else max(2, isp_shared[isp]["rtt_ms"] + rng.choice([0, 2, 5]))
        profiles.append({
            "pid": "P%03d" % i,
            "seed": hashlib.sha256(("elab%d/%d" % (seed, i)).encode()).hexdigest()[:12],
            "kind": "baseline",
            "index": i,                       # lab.py slot
            "attach": attach,
            "isp": isp,
            "nat_model": "none-routed",       # only provisionable class (README)
            "ipv4_node": ("10.%d.0.2" % i) if attach == "direct" else None,
            "ipv4_gw": ("10.%d.0.1" % i) if attach == "direct" else None,
            "ipv4_node_isp": ("172.16.%d.%d.2" % (isp, i)) if attach == "isp" else None,
            "mtu": rng.choice(MTU_CHOICES),
            "ipv6": rng.random() < 0.3,
            "dl_mbps": dl,
            "ul_mbps": ul,
            "rtt_ms": rtt,
            "jitter_ms": rng.choice([0, 0, 1, 2, 5, 10]),
            "loss_pct": rng.choice(LOSS_CHOICES),
            "reorder": rng.random() < 0.1,
            "expected_eligibility": "PASS",
            "expected_note": "common infrastructure contract (Part 3): public TCP+UDP 8080 reachable",
        })
    for j in range(1, fault_count + 1):
        i = count + j                        # slot after baseline
        profiles.append({
            "pid": "F%03d" % j,
            "seed": hashlib.sha256(("elabf%d/%d" % (seed, j)).encode()).hexdigest()[:12],
            "kind": "fault",
            "index": i,
            "attach": "direct",
            "isp": None,
            "nat_model": "none-routed",
            "ipv4_node": "10.%d.0.2" % i,
            "ipv4_gw": "10.%d.0.1" % i,
            "mtu": 1500,
            "ipv6": False,
            "dl_mbps": rng.choice(BW_BUCKETS),
            "ul_mbps": rng.choice(BW_BUCKETS),
            "rtt_ms": rng.choice([5, 20, 50]),
            "jitter_ms": 1,
            "loss_pct": 0.0,
            "reorder": False,
            "fault": {
                "type": FAULT_TYPES[(j - 1) % len(FAULT_TYPES)],
                "expected_eligibility": "FAIL",
                "expected_note": {
                    "link_down": "TCP+UDP both die (no route to host class)",
                    "oneway_drop": "provider one-way failure: client->node dead at the port, node->client still alive (asymmetric path is realistic)",
                    "daemon_kill": "connection refused while the link itself is healthy",
                    "rate_collapse": "still reachable, throughput collapses at the new rate",
                    "loss_burst": "TCP retransmits survive, small UDP probes may drop",
                    "udp_silent": "TCP fine, UDP 8080 dead (native loss channel degraded)",
                }[FAULT_TYPES[(j - 1) % len(FAULT_TYPES)]],
            },
        })
    return {"seed": seed, "isp_shared": isp_shared, "profiles": profiles}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--count", type=int, default=100)
    ap.add_argument("--fault-count", type=int, default=20)
    ap.add_argument("--seed", type=int, default=20270101)
    ap.add_argument("--out", default="profiles.json")
    a = ap.parse_args()
    doc = gen(a.count, a.fault_count, a.seed)
    with open(a.out, "w") as f:
        json.dump(doc, f, indent=1)
    kinds = {}
    for p in doc["profiles"]:
        kinds[p["kind"]] = kinds.get(p["kind"], 0) + 1
    print("profiles.json: %d profiles (%s), seed=%d, isp_groups=%d"
          % (len(doc["profiles"]), kinds, a.seed, len(doc["isp_shared"])))


if __name__ == "__main__":
    main()
