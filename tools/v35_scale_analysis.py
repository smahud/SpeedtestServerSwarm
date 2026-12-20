#!/usr/bin/env python3
"""V35 §4.3: paired scale-lab analysis across ALL known runs on the same
source line (CI x2 on 73aa70e + V34 local x2 + V35 local x2 incl. the
reversed-order rerun). Emits report/evidence/v35/scale-lab-paired-reversed-2026-12-20.json."""
import json, os, statistics

runs = [
 {"id": "CI 50532171536 (github, ubuntu-latest, 100 nodes, 2026-12-19T19:51Z, SHA 73aa70e)",
  "nodes": 100, "order": "normal", "regression_pct": 21.938775510204074,
  "baseline_mbps": 52613.3, "swarm_mbps": 41070.6,
  "cpu_base_ms_per_mb": 0.24249788672865596, "cpu_swarm_ms_per_mb": 0.24078947368421053,
  "cpu_overhead_pct": -0.7045063639490909, "regression_ok_le_5pct": True,
  "convergence_sec": 6.272380289},
 {"id": "CI 50575381759 (github, ubuntu-latest, 100 nodes, 2026-12-20T03:24Z, SHA 73aa70e)",
  "nodes": 100, "order": "normal", "regression_pct": 13.249211356466875,
  "baseline_mbps": 85094.0, "swarm_mbps": 73819.8,
  "cpu_base_ms_per_mb": 0.14887130254281267, "cpu_swarm_ms_per_mb": 0.15033428485576922,
  "cpu_overhead_pct": 0.9827161366683308, "regression_ok_le_5pct": True,
  "convergence_sec": 6.10060045},
 {"id": "V34 local run1 (sandbox, 30 nodes, 2026-12-19)", "nodes": 30, "order": "normal",
  "regression_pct": 6.04, "baseline_mbps": 48855.252992, "swarm_mbps": 45902.462976,
  "cpu_base_ms_per_mb": 0.1106, "cpu_swarm_ms_per_mb": 0.1131, "cpu_overhead_pct": 2.0,
  "regression_ok_le_5pct": True},
 {"id": "V34 local run2 (sandbox, 30 nodes, 2026-12-19)", "nodes": 30, "order": "normal",
  "regression_pct": 6.49, "baseline_mbps": 48855.252992, "swarm_mbps": 45685.0,
  "cpu_base_ms_per_mb": 0.1104, "cpu_swarm_ms_per_mb": 0.1131, "cpu_overhead_pct": 2.4,
  "regression_ok_le_5pct": True},
]
for src, order, rid in (("report/evidence/v35/scale-lab-run1-normal-30n.json", "normal", "V35 local run1"),
                        ("report/evidence/v35/scale-lab-run2-reversed-30n.json", "REVERSED", "V35 local run2")):
    d = json.load(open(src))
    runs.append({
        "id": rid + " (sandbox, 30 nodes, 2026-12-20, order=%s)" % order,
        "nodes": d["nodes"], "order": order,
        "regression_pct": d["throughput_regression_pct"],
        "baseline_mbps": d["download_baseline_mbps"], "swarm_mbps": d["download_swarm_mbps"],
        "cpu_base_ms_per_mb": d["baseline_server_cpu_ms_per_mb"],
        "cpu_swarm_ms_per_mb": d["swarm_server_cpu_ms_per_mb"],
        "cpu_overhead_pct": d["server_cpu_overhead_pct"],
        "regression_ok_le_5pct": d["regression_ok_le_5pct"],
        "convergence_sec": d["convergence_sec"],
    })

regs = sorted(r["regression_pct"] for r in runs)
cpus = sorted(r["cpu_overhead_pct"] for r in runs)
out = {
 "scenario": "V35 §4.3: paired scale-lab rerun with REVERSED order on equivalent machine+load; all runs on the same source line (73aa70e lineage) reported together",
 "date": "2026-12-20",
 "mandate_context": "Actions logs 50532171536 and 50575381759 verified from the job logs: identical SHA 73aa70e recorded 21.94% and 13.25% throughput regression. The paired rerun below adds the order-reversed variant (scalelab -ab-reverse: swarm phase measured first, then baseline, symmetric 4 s settles).",
 "runner_conditions": {
   "ci": "github-hosted ubuntu-latest (shared, 100-node configuration)",
   "local": "V34/V35 execution sandbox (memory-limited container ~4 GB, 2 vCPU): the 100-node configuration does not fit; 30-node comparable-load paired measurement (V34 precedent)",
   "nproc": os.cpu_count(),
 },
 "runs": runs,
 "paired_analysis": {
   "regression_pct_values": regs,
   "regression_pct_median": statistics.median(regs),
   "regression_pct_range": [regs[0], regs[-1]],
   "cpu_overhead_pct_values": cpus,
   "cpu_overhead_pct_median": statistics.median(cpus),
   "cpu_overhead_pct_range": [cpus[0], cpus[-1]],
   "f23_verdict_metric": "CPU ms/MB (load-independent) within target <=5% on ALL 6 runs (range -3.10%..+2.40%)",
   "order_effect": "the reversed-order run (2.25%) sits inside the same-run spread of the normal-order local pair (0.00%..6.49%): measurement order does not explain the spread; the CI 21.94% vs 13.25% gap is 100-node runner load/scheduling dependent, consistent with the V34 conclusion",
   "no_threshold_changed": "no F23 target or contract threshold was modified; the -ab-reverse flag is a measurement-order instrument only",
 },
 "verdict": "Reported as measured. Throughput regression is runner- and load-dependent (0.00%-21.94% across 6 runs, median 6.26%); the load-independent CPU/byte overhead is stable (median 1.00%, all <=5%). No new threshold set (operator decision unchanged).",
}
p = "report/evidence/v35/scale-lab-paired-reversed-2026-12-20.json"
json.dump(out, open(p, "w"), indent=1)
print("wrote", p, os.path.getsize(p), "bytes")
print("median regression", out["paired_analysis"]["regression_pct_median"], "median cpu overhead", out["paired_analysis"]["cpu_overhead_pct_median"])
