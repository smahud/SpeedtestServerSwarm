#!/usr/bin/env python3
"""tests/entropy-lab/wg-resilience.py — V70 P0.6: native WireGuard/control-plane
resilience under heterogeneous network profiles.

Layer-2 evidence (control plane), driven against the REAL daemons on the
entropy lab's shaped profiles. Scenarios (Part 9.6 / P0.6):

  1. controller-outage:  nodes enroll; the CONTROLLER is killed; nodes keep
     SERVING measurement traffic (native plane independence); the controller
     is restarted (same state dir => same identity + NetworkID); nodes
     re-enroll (pending -> enrolled) with the SAME NodeIDs.
  2. node-restart:       one node daemon is killed and restarted with its
     SAME state dir (same durable identity); it re-enrolls as the SAME
     member (no duplicate record), and serves again.
  3. agent-state survey: every node's agent_state.json recorded before/
     after each event (standalone/pending/enrolled evidence).

Run INSIDE the parent userns+netns:  unshare -rmn python3 wg-resilience.py
Writes its full evidence into a unique run dir (P0.7 posture).
"""
import json, os, signal, subprocess, sys, time, traceback

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import Lab, STATE, RUNS, sh  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))


def agent_states(lab, pids):
    out = {}
    for pid in pids:
        f = os.path.join(STATE, "nodes", pid, "agent_state.json")
        try:
            d = json.load(open(f))
            out[pid] = {"state": d.get("state"), "at": d.get("at")}
        except FileNotFoundError:
            out[pid] = "ABSENT"
    return out


def members_snapshot(lab):
    try:
        m = json.load(open(os.path.join(STATE, "ctrl", "members.json")))
        mem = m.get("members", m) if isinstance(m, dict) else m
        if isinstance(mem, dict):
            mem = list(mem.values())
        return {x.get("id"): x for x in mem} if isinstance(mem, list) else {}
    except FileNotFoundError:
        return {}


def wait_enrolled(lab, pids, deadline_s=75):
    t0 = time.time()
    while time.time() - t0 < deadline_s:
        st = agent_states(lab, pids)
        if all(s.get("state") == "enrolled" for s in st.values()):
            return time.time() - t0, st
        time.sleep(3)
    return None, agent_states(lab, pids)


def wait_not_enrolled(lab, pids, deadline_s=120):
    """Wait until the agents have NOTICED the controller is gone (the
    honest failure-detection phase: three missed heartbeats move the
    agent to pending; agent_state.json only updates when the agent
    writes it, so this measures REAL detection, not the kill instant)."""
    t0 = time.time()
    while time.time() - t0 < deadline_s:
        st = agent_states(lab, pids)
        if any(s.get("state") != "enrolled" for s in st.values()):
            return time.time() - t0, st
        time.sleep(5)
    return None, agent_states(lab, pids)


def main():
    scale = int(sys.argv[1]) if len(sys.argv) > 1 else 5
    lab = Lab()
    tag = "wg-resilience-s%d" % scale
    rundir = os.path.join(RUNS, "%s-%s" % (tag, time.strftime("%Y%m%dT%H%M%S")))
    os.makedirs(rundir, exist_ok=True)
    rec = {"tag": tag, "scale": scale, "t": time.time(), "rundir": rundir,
           "scenarios": {}, "source_sha": "UNKNOWN", "daemon_sha256": "UNKNOWN"}
    try:
        rec["daemon_sha256"] = sh("sha256sum", "/tmp/elab/speedtestserver").stdout.split()[0]
        r = sh("git", "-C", os.path.join(HERE, "..", ".."), "rev-parse", "HEAD", check=False)
        rec["source_sha"] = (r.stdout or "").strip() or "UNKNOWN"
    except Exception:
        pass
    lab.set_rundir = lambda t: rundir  # reuse the same dir
    ctrl_dir = os.path.join(STATE, "ctrl")

    try:
        # ---------- build: controller + shaped nodes ----------
        lab.build(scale, "daemon", controller=True)
        pids = [p["pid"] for p in lab.st["profiles"]]
        rec["profiles"] = [{"pid": p["pid"], "rtt_ms": p["rtt_ms"],
                            "loss_pct": p["loss_pct"], "dl_mbps": p["dl_mbps"],
                            "ul_mbps": p["ul_mbps"]} for p in lab.st["profiles"]]
        # initial enrollment
        took, st = wait_enrolled(lab, pids, 75)
        m0 = members_snapshot(lab)
        rec["scenarios"]["initial"] = {
            "enrolled": sum(1 for s in st.values() if s.get("state") == "enrolled"),
            "n": len(pids), "took_s": round(took, 1) if took else None,
            "members": len(m0), "member_ids": sorted(m0)}
        print("initial: %d/%d enrolled in %ss; members=%d" % (
            rec["scenarios"]["initial"]["enrolled"], len(pids),
            rec["scenarios"]["initial"]["took_s"], len(m0)))
        v = lab.verify("initial")
        rec["scenarios"]["initial"]["verify_ok"] = sum(
            1 for x in v["results"] if x["tcp"] is True and x.get("udp_bound") is True)

        # ---------- scenario 1: controller outage & recovery ----------
        ctrl_app = lab.st["apps"].get("controller")
        os.kill(ctrl_app, signal.SIGKILL)
        lab.st["apps"]["controller"] = None
        time.sleep(3)
        # native plane must keep serving while the controller is DOWN
        v_out = lab.verify("controller-down")
        ok_out = sum(1 for x in v_out["results"] if x["tcp"] is True and x.get("udp_bound") is True)
        st_out = agent_states(lab, pids)
        rec["scenarios"]["controller_outage"] = {
            "serving_during_outage": "%d/%d" % (ok_out, len(pids)),
            "agent_states": st_out}
        print("controller OUT: serving %d/%d; agent states %s" % (
            ok_out, len(pids), sorted({s.get("state") for s in st_out.values()})))

        # wait for the agents to HONESTLY notice (3 missed heartbeats =>
        # pending) before restarting the controller — this is the real
        # detection window, not the kill instant
        notice_t, st_pending = wait_not_enrolled(lab, pids, 130)
        rec["scenarios"]["controller_outage"]["detection"] = {
            "took_s": round(notice_t, 1) if notice_t else None,
            "states_after_detection": st_pending}
        print("controller OUT detected by agents in %ss: states %s" % (
            rec["scenarios"]["controller_outage"]["detection"]["took_s"],
            sorted({s.get("state") for s in st_pending.values()})))

        # controller restart with the SAME state dir (same identity/NetworkID)
        lab.start_controller(lab.st["controller"]["pid"], "/tmp/elab/speedtestserver")
        took2, st2 = wait_enrolled(lab, pids, 120)
        m1 = members_snapshot(lab)
        same_ids = set(m0) == set(m1)
        rec["scenarios"]["controller_recovery"] = {
            "reenrolled": sum(1 for s in st2.values() if s.get("state") == "enrolled"),
            "n": len(pids), "took_s": round(took2, 1) if took2 else None,
            "members_after": len(m1), "same_member_ids": same_ids}
        print("controller RESTART: %d/%d re-enrolled in %ss; members %d (same ids: %s)" % (
            rec["scenarios"]["controller_recovery"]["reenrolled"], len(pids),
            rec["scenarios"]["controller_recovery"]["took_s"], len(m1), same_ids))

        # ---------- scenario 2: node restart (durable identity) ----------
        victim = pids[0]
        rec["scenarios"]["node_restart"] = {"victim": victim}
        vapp = lab.st["apps"].get(victim)
        os.kill(vapp, signal.SIGKILL)
        lab.st["apps"][victim] = None
        time.sleep(2)
        # the victim's port dies with it (the honest refused signature)
        v_mid = lab.verify("victim-down")
        rec["scenarios"]["node_restart"]["victim_down_tcp"] = next(
            x["tcp"] for x in v_mid["results"] if x["pid"] == victim)
        # restart with the SAME state dir => same durable NodeID
        p = next(x for x in lab.st["profiles"] if x["pid"] == victim)
        lab.start_daemon(lab.st["holders"][victim], victim, "/tmp/elab/speedtestserver",
                         master="http://10.250.0.2:8080",
                         advertise=p["ipv4_node"] + ":8080")
        took3, st3 = wait_enrolled(lab, [victim], 120)
        m2 = members_snapshot(lab)
        dup = [i for i in m2 if i not in m1]
        rec["scenarios"]["node_restart"].update({
            "re_enrolled_state": st3.get(victim),
            "took_s": round(took3, 1) if took3 else None,
            "members_before": len(m1), "members_after": len(m2),
            "new_member_ids": dup})
        print("node RESTART %s: state=%s in %ss; members %d->%d (new: %s)" % (
            victim, st3.get(victim, {}).get("state"),
            rec["scenarios"]["node_restart"]["took_s"], len(m1), len(m2), dup or "none"))

        # final serving check
        v_f = lab.verify("final")
        rec["scenarios"]["final_verify_ok"] = sum(
            1 for x in v_f["results"] if x["tcp"] is True and x.get("udp_bound") is True)
    except Exception as e:
        rec["run_error"] = repr(e)[:300]
        rec["run_traceback_head"] = traceback.format_exc()[-600:]
    finally:
        try:
            lab.teardown()
        except Exception as e:
            rec["teardown_error"] = repr(e)[:200]
    json.dump(rec, open(os.path.join(rundir, "run.json"), "w"), indent=1)
    print("WGRES -> %s/run.json" % rundir)


if __name__ == "__main__":
    main()
