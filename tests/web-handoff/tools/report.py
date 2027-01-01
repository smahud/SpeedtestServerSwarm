#!/usr/bin/env python3
"""Summarise lab runs and have the project's own evaluator judge them.

  report.py judge <run dir> <sessioneval binary>   -> evaluator.json, summary.json, one line of text
  report.py table <run dir>...                     -> Markdown table of the summaries

Byte counts come from three independent places: the client's own result, the
metrics of each node, and the WAN emulator's counters.
"""
import json
import os
import subprocess
import sys

NODES = {"vps0": "VPS-0", "vps1": "VPS-1", "vps2": "VPS-2"}
WAN = {"wh-cl": "client", "wh-n0": "VPS-0", "wh-n1": "VPS-1", "wh-n2": "VPS-2"}
FLOOR = 1_000_000


def lines(path):
    with open(path) as f:
        return [json.loads(line) for line in f if line.strip()]


def client_result(run):
    """What the client itself would have reported, and how it ended."""
    if os.path.exists(run + "/netgauge.json"):
        docs = lines(run + "/netgauge.json")
        return (docs[0], 0) if docs else (None, 1)
    for r in lines(run + "/www.log"):
        if "results" in r["url"] and r["bytes"] > 100:
            d = json.loads(r["body"])
            dl, ul = d["servers"].get("download") or [], d["servers"].get("upload") or []
            return {"server": str(d["serverid"]), "selection": d.get("serverSelectionMethod"), "dl_mbps": d["download"] / 1e3, "ul_mbps": (d.get("upload") or 0) / 1e3,
                    "dl_bytes": int(sum(x["bytes"] for x in dl)), "ul_bytes": int(sum(x["bytes"] for x in ul)),
                    "ul_protocol": d.get("uploadProtocol"), "uuid": d["guid"]}, 0
    return None, 1


def node_totals(run):
    out = {}
    for f, name in NODES.items():
        t = out[name] = {"dl": 0, "ul": 0, "handoffs": 0}
        for e in lines("%s/%s.jsonl" % (run, f)):
            kind = e["event"]
            if kind in ("dl_done", "dl_interrupted", "ul_done", "ul_interrupted"):
                t[kind[:2]] += e["bytes"]
            elif kind == "http_req" and e.get("status") == 307:
                t["handoffs"] += 1
    return out


def judge(run, evaluator):
    with open(run + "/run.json") as f:
        info = json.load(f)
    client, code = client_result(run)
    nodes = node_totals(run)
    # V70 Phase 3 (F70-16): the WAN dimension is honest about its own
    # absence. An empty or missing wan.json (the loopback lab has no WAN
    # emulator) is recorded as wan_available=false with the inter-node
    # relay bytes UNKNOWN — NEVER as a measured zero, so an empty counter
    # file can never underwrite a "zero-relay verified" claim. The
    # canonical evaluator is untouched (locked); this wrapper labels the
    # evidence class instead.
    try:
        with open(run + "/wan.json") as f:
            wan = json.load(f)
    except (FileNotFoundError, json.JSONDecodeError):
        wan = None
    links = {}
    if wan:
        for k, v in wan.items():
            if ">" in k:
                pair, proto = k.split("/")
                links["%s to %s (%s)" % (*(WAN[x] for x in pair.split(">")), proto)] = v
    # V70 Phase 3 CORRECTIVE (audit defect: false zero on WAN counters).
    # "zero-observed" is claimable ONLY when the inter-node counters are
    # actually AVAILABLE for the measurement window:
    #   - the dump must be a FINAL one (the emulator writes "drops" in every
    #     clean-exit dump — run.sh kills the nodes FIRST, then the emulator,
    #     so a final dump postdates all node activity);
    #   - the dump must postdate the last client-side evidence file
    #     (netgauge.json / client.json / www.log) — a stale or mid-run
    #     snapshot never brackets the measurement;
    #   - at least one client<->node counter must exist (proof the counted
    #     dimension was live while the client measured).
    # Missing counters are UNKNOWN, never a measured zero; incomplete
    # coverage is UNKNOWN; a POSITIVE inter-node byte count is
    # traffic-observed regardless (positive evidence needs no completeness).
    wan_coverage = {"final_dump": False, "after_client_evidence": False,
                    "client_flows_present": False}
    if isinstance(wan, dict) and wan:
        wan_coverage["final_dump"] = "drops" in wan
        latest_client = 0
        for f in ("netgauge.json", "client.json", "www.log"):
            try:
                latest_client = max(latest_client, os.path.getmtime(run + "/" + f))
            except OSError:
                pass
        try:
            wan_written = os.path.getmtime(run + "/wan.json")
        except OSError:
            wan_written = 0
        wan_coverage["after_client_evidence"] = bool(latest_client) and wan_written >= latest_client
        wan_coverage["client_flows_present"] = any(
            ">" in k and "wh-cl" in k.split("/")[0] for k in wan)
    wan_available = bool(links)
    inter = sum(v for k, v in links.items() if "client" not in k) if wan_available else None
    covered = all(wan_coverage.values())
    if not wan_available:
        between, verify = None, "UNKNOWN"
    elif inter and inter > 0:
        between, verify = inter, "traffic-observed"
    elif covered:
        between, verify = inter, "zero-observed"
    else:
        between, verify = None, "UNKNOWN"
    summary = {**info, "client_result": client, "client_exit": code, "nodes": nodes,
               "wan_available": wan_available,
               "wan_bytes": links,
               "wan_bytes_between_nodes": between,
               "wan_coverage": wan_coverage,
               "wan_relay_verification": verify,
               "evidence_class": (info.get("class") or "LAB-LOOPBACK") +
                                 (" (no WAN emulator: inter-node relay NOT independently verified)"
                                  if not wan_available else
                                 (" (incomplete WAN counter coverage: inter-node relay NOT independently verified)"
                                  if verify == "UNKNOWN" else "")),
               "dl_nodes": sorted(n for n, t in nodes.items() if t["dl"] >= FLOOR), "ul_nodes": sorted(n for n, t in nodes.items() if t["ul"] >= FLOOR)}
    if client:
        cmd = [evaluator, "judge"]
        for i, f in enumerate(NODES):
            cmd += ["-worker", "id=w%d,file=%s/%s.jsonl,host=%s" % (i, run, f, f)]
        cmd += ["-client-dl", str(client["dl_bytes"]), "-client-ul", str(client["ul_bytes"]), "-client-exit", str(code),
                "-client-result-id", "LAB-" + info["run"], "-client-persisted-raw", "false", "-min-hosts", "2", "-min-bytes", str(FLOOR),
                "-expect-uuid", client["uuid"], "-json", run + "/evaluator.json"]
        subprocess.run(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        with open(run + "/evaluator.json") as f:
            v = json.load(f)
        summary["evaluator"] = {"verdict": v["Verdict"], "reasons": v.get("Reasons") or [], "attributed_dl_pct": v["AttrDL"], "attributed_ul_pct": v["AttrUL"]}
    with open(run + "/summary.json", "w") as f:
        json.dump(summary, f, indent=1)
        f.write("\n")
    print(row(summary))


def mb(n):
    return "%.1f" % (n / 1e6)


def row(s):
    c, ev = s["client_result"], s.get("evaluator")
    n = s["nodes"]
    cells = [s["run"], s["client"] + " " + s["client_version"], s["combination"]]
    cells += ["%.1f / %.1f" % (c["dl_mbps"], c["ul_mbps"]) if c else "no result"]
    cells += ["%s / %s" % (mb(n[x]["dl"]), mb(n[x]["ul"])) for x in ("VPS-1", "VPS-0", "VPS-2")]
    # WAN columns: honest about the missing emulator (F70-16) — an
    # unavailable counter is UNKNOWN, never a measured 0.0. A WAN run with
    # incomplete counter coverage is likewise UNKNOWN (V70 corrective:
    # missing inter-node counters are not zeros).
    if s.get("wan_available") and s.get("wan_bytes_between_nodes") is not None:
        cells += [mb(s["wan_bytes"].get("client to VPS-1 (tcp)", 0)),
                  "%.2f" % (s["wan_bytes_between_nodes"] / 1e6)]
    else:
        cells += ["UNKNOWN", "UNKNOWN"]
    cells += ["%.1f / %.1f" % (ev["attributed_dl_pct"], ev["attributed_ul_pct"]) if ev else "-", ev["verdict"] if ev else "-"]
    return "| " + " | ".join(cells) + " |"


def table(runs):
    print("| Run | Client | Combination | DL / UL Mbps | VPS-1 DL / UL MB | VPS-0 DL / UL MB | VPS-2 DL / UL MB | Client to VPS-1 MB | Between nodes MB | Attributed DL / UL % | Evaluator |")
    print("|---|---|---|---|---|---|---|---|---|---|---|")
    for run in runs:
        with open(run + "/summary.json") as f:
            print(row(json.load(f)))


if __name__ == "__main__":
    verb, rest = sys.argv[1], sys.argv[2:]
    judge(rest[0].rstrip("/"), rest[1]) if verb == "judge" else table(rest)
