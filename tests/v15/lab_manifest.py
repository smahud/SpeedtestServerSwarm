#!/usr/bin/env python3
"""lab_manifest - V27 v15-lab one-run diagnostic manifest (audit
2026-12-17 SS2.3).

The pre-V27 job only archived raw files: diagnosing a failed v15-lab run
meant downloading a multi-GB artifact. This tool turns the run's OWN
evidence into (a) one machine-readable manifest and (b) a masked human
summary suitable for the CI job summary — per attempt, INCLUDING failed
attempts, with no pcap download needed.

Per attempt line (the master prompt's required fields):
  phase, attempt, masked session UUID(s) (stable sha256[:12] — the raw
  UUID never leaves the artifact), client exit, TYPED persisted
  (true/false/missing/invalid:<type>), verdict + reasons, DL/UL host
  counts and labels, client bytes, per-worker local bytes, interrupted
  and drain bytes, RECV-ok event count, first/last UPLOAD_STATS stream
  observation per worker (the stats OWNER), metadata age (null = not
  measured by the current event vocabulary), lease status per worker,
  window start/end (UTC + monotonic), capture integrity per worker
  (present, packets, first/last packet time, dropped, size, sha256,
  stop reason).

Empty, measured-zero and not-measured are DISTINCT (null = not measured).

Usage: lab_manifest.py <lab_dir> [--out manifest.json]
Exit code: always 0 (a diagnostics step must never mask the lab result).
"""
import glob
import hashlib
import json
import os
import sys
import time

PHASES = ("d1", "c1", "f1")


def mask_uuid(u):
    if not u:
        return None
    return hashlib.sha256(u.encode()).hexdigest()[:12]


def load_json(path):
    try:
        with open(path) as f:
            return json.load(f)
    except Exception:
        return None


def persisted_state(client):
    if not isinstance(client, dict):
        return None
    if client.get("PersistedMissing"):
        return "missing"
    if client.get("PersistedInvalid"):
        return "invalid"
    v = client.get("Persisted")
    if isinstance(v, bool):
        return "true" if v else "false"
    return "invalid"


def read_inventory(lab, phase):
    opens, closes = {}, {}
    path = os.path.join(lab, "eval", "%s.inventory.jsonl" % phase)
    if not os.path.exists(path):
        return opens, closes
    try:
        with open(path) as f:
            for line in f:
                try:
                    rec = json.loads(line)
                except Exception:
                    continue
                idx = rec.get("attempt")
                if not isinstance(idx, int):
                    continue
                if rec.get("kind") == "open":
                    opens[idx] = rec
                elif rec.get("kind") == "close":
                    closes[idx] = rec
    except Exception:
        pass
    return opens, closes


def scan_worker_window(path, offset):
    """Light OBSERVATION pass over one metrics window (no judge logic
    here): the UPLOAD_STATS streams (per uuid first/last, lines, reason —
    the stats OWNER), the RECV-ok echo answers, and the F04 distribution
    guard kills (a guard-killed attempt's honest evidence)."""
    out = {"stats_streams": {}, "recv_ok": 0, "recv_err": 0, "guard_kills": [], "read": False}
    try:
        with open(path, "rb") as f:
            f.seek(offset)
            for line in f:
                try:
                    e = json.loads(line)
                except Exception:
                    continue
                ev = e.get("event")
                if ev == "upload_stats_done":
                    u = mask_uuid(e.get("uuid", ""))
                    st = out["stats_streams"].setdefault(u, {"first_ts": None, "last_ts": None, "lines": None, "reason": None})
                    ts = e.get("ts")
                    if st["first_ts"] is None:
                        st["first_ts"] = ts
                    st["last_ts"] = ts
                    if isinstance(e.get("lines"), int):
                        st["lines"] = e["lines"] if st["lines"] is None else max(st["lines"], e["lines"])
                    if e.get("reason") and st["reason"] is None:
                        st["reason"] = e["reason"]
                elif ev == "distribution_guard":
                    out["guard_kills"].append({
                        "uuid_masked": mask_uuid(e.get("uuid", "")),
                        "reason": e.get("reason"),
                        "local_dl": e.get("local_dl"), "local_ul": e.get("local_ul"),
                        "peer_dl": e.get("peer_dl"), "peer_ul": e.get("peer_ul"),
                        "peers": e.get("peers"), "announced_peers": e.get("announced_peers"),
                    })
                elif ev == "udp_loss":
                    if e.get("echo"):
                        if str(e.get("recv", "")) == "ok":
                            out["recv_ok"] += 1
                        else:
                            out["recv_err"] += 1
        out["read"] = True
    except Exception:
        pass
    return out


def lease_status(lab, node):
    p = os.path.join(lab, node, "route_lease.json")
    d = load_json(p)
    if d is None:
        return {"present": False}
    lease = d.get("lease", d)
    expires = lease.get("expires_at")
    age = None
    if isinstance(expires, (int, float)):
        age = round(time.time() - expires, 1)
    return {"present": True, "applied": bool(d.get("applied")),
            "expires_at": expires, "seconds_since_expiry": age}


def capture_meta(lab, phase, attempt):
    m = load_json(os.path.join(lab, "cap-%s-attempt-%s.meta.json" % (phase, attempt)))
    if m is None:
        return None
    return m


def attempt_record(lab, phase, idx, opened, closed):
    evd = os.path.join(lab, "eval")
    judge = load_json(os.path.join(evd, "%s-attempt-%d.json" % (phase, idx)))
    rec = {
        "phase": phase,
        "attempt": idx,
        "session_file": opened.get("session"),
        "cmd": opened.get("cmd"),
        "window": {
            "start_utc": opened.get("t_utc"),
            "end_utc": closed.get("t_utc") if closed else None,
            "start_mono": opened.get("t_mono"),
            "end_mono": closed.get("t_mono") if closed else None,
            "duration_s": round(closed["t_mono"] - opened["t_mono"], 3)
            if closed and isinstance(closed.get("t_mono"), (int, float))
            and isinstance(opened.get("t_mono"), (int, float)) else None,
        },
        "judge_evidence_present": judge is not None,
        "judge_rc": closed.get("judge_rc") if closed else None,
        "exit": (judge or {}).get("Client", {}).get("ExitCode",
                   closed.get("exit") if closed else None),
        "persisted": persisted_state((judge or {}).get("Client")) if judge else None,
        "verdict": (judge or {}).get("Verdict"),
        "reasons": (judge or {}).get("Reasons", []),
        "sessions": [],
        "workers": {},
        "metadata_age_s": None,  # not measured by the current event vocabulary
        "leases": {},
        "capture": capture_meta(lab, phase, idx),
    }
    # client totals + per-session, per-worker contributions from the JUDGE
    # (the single evaluator — this manifest never re-judges).
    client = (judge or {}).get("Client", {})
    if isinstance(client, dict):
        rec["client_bytes"] = {"dl": client.get("DLBytes"), "ul": client.get("ULBytes"),
                                "result_id": client.get("ResultID")}
    for s in (judge or {}).get("Sessions", []) or []:
        rec["sessions"].append({
            "uuid_masked": mask_uuid(s.get("UUID")),
            "dl_hosts": s.get("DLHosts", []),
            "ul_hosts": s.get("ULHosts", []),
            "per_worker": {k: {"dl": v.get("DL"), "ul": v.get("UL"),
                               "intr": v.get("Intr"), "udp_events": v.get("UDPEvents")}
                           for k, v in (s.get("PerWorker") or {}).items()},
            "intr_bytes": s.get("IntrBytes", {}),
            "drain_bytes": s.get("DrainBytes", {}),
        })
    # worker observations from the metrics windows (offsets from inventory)
    offs = opened.get("offsets", {})
    for widx, node in ((1, "node-1"), (2, "node-2"), (3, "node-3")):
        off = offs.get("w%d" % widx)
        if off is None:
            continue
        w = scan_worker_window(os.path.join(lab, node, "metrics.jsonl"), off)
        rec["workers"]["w%d" % widx] = {
            "read": w["read"], "recv_ok": w["recv_ok"], "recv_err": w["recv_err"],
            "guard_kills": w["guard_kills"],
            "stats_streams": w["stats_streams"],
        }
        rec["leases"]["w%d" % widx] = lease_status(lab, node)
    # stats owners = workers with an upload_stats stream for a session uuid
    owners = {}
    for widx, w in rec["workers"].items():
        for u in w.get("stats_streams", {}):
            owners.setdefault(u, []).append(widx)
    for s in rec["sessions"]:
        s["stats_owner_workers"] = owners.get(s["uuid_masked"], [])
    return rec


def diag_sessions(lab):
    """Non-judged diagnostic sessions (A0/L2/M1/M2/RB): light summary."""
    out = []
    for p in sorted(glob.glob(os.path.join(lab, "session-*.json"))):
        d = load_json(p)
        if not isinstance(d, dict):
            out.append({"file": os.path.basename(p), "parse": False})
            continue
        exit_code = None
        ext = p + ".exit"
        if os.path.exists(ext):
            try:
                exit_code = int(open(ext).read().strip())
            except Exception:
                pass
        r = d.get("result") if isinstance(d.get("result"), dict) else {}
        v = r.get("persisted")
        persisted = None
        if isinstance(v, bool):
            persisted = "true" if v else "false"
        elif "persisted" in r:
            persisted = "invalid:%s" % type(v).__name__
        else:
            persisted = "missing"
        out.append({
            "file": os.path.basename(p), "parse": True, "exit": exit_code,
            "persisted": persisted,
            "uuid_masked": mask_uuid(str(r.get("id") or "")) or None,
            "packetLoss": d.get("packetLoss"),
            "download_bytes": (d.get("download") or {}).get("bytes") if isinstance(d.get("download"), dict) else None,
            "upload_bytes": (d.get("upload") or {}).get("bytes") if isinstance(d.get("upload"), dict) else None,
        })
    return out


def render_summary(manifest):
    lines = ["## V15 lab diagnostic summary (V27, audit 2026-12-17 §2.3 — masked; per attempt incl. failures)", ""]
    if not manifest["attempts"]:
        lines.append("_No judged attempts recorded (no inventory) — see the raw artifact for machinery evidence._")
    for a in manifest["attempts"]:
        lines.append("### %s attempt %d — verdict `%s` exit `%s` persisted `%s`" % (
            a["phase"], a["attempt"], a.get("verdict"), a.get("exit"), a.get("persisted")))
        s = a["sessions"][0] if a["sessions"] else None
        if s:
            lines.append("- session `%s`: DL hosts %d %s, UL hosts %d %s; stats owners %s" % (
                s["uuid_masked"], len(s["dl_hosts"]), s["dl_hosts"],
                len(s["ul_hosts"]), s["ul_hosts"], s.get("stats_owner_workers")))
            per = "; ".join("%s dl=%s ul=%s intr=%s" % (k, v["dl"], v["ul"], v["intr"])
                            for k, v in sorted(s["per_worker"].items()))
            lines.append("- per-worker: %s" % (per or "n/a"))
        wsum = "; ".join("%s recv_ok=%s stats_streams=%d" % (k, v["recv_ok"], len(v["stats_streams"]))
                         for k, v in sorted(a["workers"].items()))
        if wsum:
            lines.append("- observations: %s" % wsum)
        gkills = [(k, g) for k, v in sorted(a["workers"].items()) for g in v.get("guard_kills", [])]
        for k, g in gkills:
            lines.append("- distribution_guard (%s): session `%s` closed by %s — local dl=%s ul=%s vs peer dl=%s ul=%s (peers=%s announced=%s)" % (
                k, g.get("uuid_masked"), g.get("reason"), g.get("local_dl"), g.get("local_ul"),
                g.get("peer_dl"), g.get("peer_ul"), g.get("peers"), g.get("announced_peers")))
        cap = a.get("capture")
        if cap:
            csum = "; ".join("%s present=%s pkts=%s drop=%s" % (
                k, v.get("present"), v.get("packets"), v.get("dropped_by_kernel"))
                for k, v in sorted((cap.get("workers") or {}).items()))
            lines.append("- capture (%s): %s" % (cap.get("stop_reason"), csum))
        else:
            lines.append("- capture: no sidecar (not run, tcpdump absent, or synthetic)")
        for r in (a.get("reasons") or [])[:6]:
            lines.append("  - %s" % r)
    if manifest["diag_sessions"]:
        lines.append("")
        lines.append("### diagnostic (non-judged) sessions: %d file(s)" % len(manifest["diag_sessions"]))
    lines.append("")
    return "\n".join(lines)


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    out_path = None
    for i, a in enumerate(sys.argv):
        if a == "--out" and i + 1 < len(sys.argv):
            out_path = sys.argv[i + 1]
    lab = args[0] if args else ".v15-lab"
    manifest = {
        "generated_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "lab_dir": os.path.abspath(lab),
        "attempts": [],
        "diag_sessions": [],
        "notes": [],
    }
    if not os.path.isdir(lab):
        manifest["notes"].append("lab dir absent — the job failed before the lab created it (or no run happened)")
        print(render_summary(manifest))
        return 0
    for phase in PHASES:
        opens, closes = read_inventory(lab, phase)
        for idx in sorted(opens):
            manifest["attempts"].append(
                attempt_record(lab, phase, idx, opens[idx], closes.get(idx)))
    manifest["diag_sessions"] = diag_sessions(lab)
    write_failed = None
    if out_path:
        try:
            os.makedirs(os.path.dirname(out_path) or ".", exist_ok=True)
            with open(out_path, "w") as f:
                json.dump(manifest, f, indent=1)
            try:
                os.chmod(out_path, 0o644)
            except Exception:
                pass
        except Exception as e:
            # V27 continuation: a failed write was previously silent (the
            # note lived only inside the never-written manifest), so the
            # artifact upload with if-no-files-found: ignore dropped the
            # machine manifest without a trace. Print the failure on the
            # job summary too — a diagnostics step must be fail-visible.
            write_failed = "manifest write failed (%s)" % e
            manifest["notes"].append(write_failed)
    print(render_summary(manifest))
    if write_failed:
        print()
        print("!! " + write_failed + " — the machine manifest is NOT in the artifact")
    return 0


if __name__ == "__main__":
    sys.exit(main())
