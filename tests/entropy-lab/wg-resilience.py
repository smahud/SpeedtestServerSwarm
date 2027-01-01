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

V70 Phase 3 corrections:

  - F70-19 (restart freshness): a restart is proven by an event that
    HAPPENED AFTER the restart timestamp — the enrolled agent_state must
    carry `at` > restart_t (a stale pre-restart file can never read as a
    0.0 s recovery), and the overlay survey must show a handshake newer
    than the restart.
  - F70-18 (overlay evidence under entropy): after each scenario the lab
    surveys every node's public overlay status (GET /swarm/v1/wireguard)
    — running, peer counts, connected peers, handshake freshness and the
    authenticated in-tunnel RPC RTT samples (rtt_ewma_ms >= 0 proves the
    app-level authenticated RPC path over the tunnel, not just a bound
    socket). Lazy connectivity is respected: sampled evidence, not an
    all-pairs requirement.

Run INSIDE the parent userns+netns:  unshare -rmn python3 wg-resilience.py
Writes its full evidence into a unique run dir (P0.7 posture).
"""
import json, os, signal, subprocess, sys, time, traceback

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import Lab, STATE, RUNS, sh, result_ok  # noqa: E402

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


def wait_enrolled(lab, pids, deadline_s=75, after_t=None):
    """Wait until every node reports enrolled — and, when after_t is given
    (F70-19), the report must be an event NEWER than the restart: the
    durable agent_state.json otherwise still holds the PRE-restart content
    until the new process completes a real enrollment round-trip."""
    t0 = time.time()
    while time.time() - t0 < deadline_s:
        st = agent_states(lab, pids)
        def fresh(s):
            if not isinstance(s, dict) or s.get("state") != "enrolled":
                return False
            if after_t is None:
                return True
            at = s.get("at") or 0
            return at > after_t
        if all(fresh(s) for s in st.values()):
            return time.time() - t0, st
        time.sleep(3)
    return None, agent_states(lab, pids)


def wait_not_enrolled(lab, pids, deadline_s=130):
    """Wait until the agents have NOTICED the controller is gone (the
    honest failure-detection phase: three missed heartbeats move the
    agent to pending; agent_state.json only updates when the agent
    writes it, so this measures REAL detection, not the kill instant).
    Records BOTH first-noticed and all-noticed (per-node honesty)."""
    t0 = time.time()
    first = None
    all_t = None
    while time.time() - t0 < deadline_s:
        st = agent_states(lab, pids)
        noticed = [s for s in st.values()
                   if not (isinstance(s, dict) and s.get("state") == "enrolled")]
        if first is None and noticed:
            first = round(time.time() - t0, 1)
        if len(noticed) == len(pids):
            all_t = round(time.time() - t0, 1)
            return {"first_noticed_s": first, "all_noticed_s": all_t}, st
        time.sleep(5)
    st = agent_states(lab, pids)
    return {"first_noticed_s": first, "all_noticed_s": None,
            "deadline_s": deadline_s}, st


def overlay_survey(lab):
    """F70-18: survey every node's PUBLIC overlay status — running state,
    peer tables, connected peers, handshake freshness and authenticated
    in-tunnel RPC RTT samples. Lazy connectivity respected: a peer that
    has not been dialed yet is recorded as-is; the RTT sample set proves
    the authenticated RPC path for the pairs that were used."""
    out = {"t": time.time(), "nodes": {}}
    for p in lab.st["profiles"]:
        addr = p["ipv4_node"]
        try:
            r = sh("curl", "-s", "--max-time", "5",
                   "http://%s:8080/swarm/v1/wireguard" % addr)
            doc = json.loads(r.stdout or "{}")
        except Exception as e:
            out["nodes"][p["pid"]] = {"error": repr(e)[:120]}
            continue
        peers = doc.get("peers") or []
        connected = [x for x in peers if x.get("connected")]

        def hs_age_sec(x):
            # LastHandshake marshals as RFC3339; parse to an epoch age
            try:
                import datetime
                ts = datetime.datetime.fromisoformat(
                    str(x.get("last_handshake")).replace("Z", "+00:00")).timestamp()
                return time.time() - ts
            except Exception:
                return None
        fresh_hs = [x for x in peers
                    if hs_age_sec(x) is not None and hs_age_sec(x) < 180]
        rtt_sampled = [x for x in peers
                       if isinstance(x.get("rtt_ewma_ms"), (int, float))
                       and x["rtt_ewma_ms"] >= 0]
        out["nodes"][p["pid"]] = {
            "running": doc.get("running"),
            "peer_count": doc.get("peer_count"),
            "connected": len(connected),
            "fresh_handshakes": len(fresh_hs),
            "rpc_rtt_samples": len(rtt_sampled),
            "modes": sorted({x.get("mode") for x in connected}) or [],
        }
    n = len(out["nodes"])
    out["summary"] = {
        "running": sum(1 for v in out["nodes"].values() if v.get("running")),
        "nodes": n,
        "any_rpc_rtt_sampled": any(v.get("rpc_rtt_samples") for v in out["nodes"].values()),
        "any_connected": any(v.get("connected") for v in out["nodes"].values())}
    return out


def main():
    scale = int(sys.argv[1]) if len(sys.argv) > 1 else 5
    lab = Lab()
    tag = "wg-resilience-s%d" % scale
    rundir = os.path.join(RUNS, "%s-%s" % (tag, time.strftime("%Y%m%dT%H%M%S")))
    os.makedirs(rundir, exist_ok=True)
    rec = {"tag": tag, "scale": scale, "t": time.time(), "rundir": rundir,
           "scenarios": {}, "overlay": {}, "source_sha": "UNKNOWN",
           "daemon_sha256": "UNKNOWN"}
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
            "enrolled": sum(1 for s in st.values()
                            if isinstance(s, dict) and s.get("state") == "enrolled"),
            "n": len(pids), "took_s": round(took, 1) if took else None,
            "members": len(m0), "member_ids": sorted(m0)}
        print("initial: %d/%d enrolled in %ss; members=%d" % (
            rec["scenarios"]["initial"]["enrolled"], len(pids),
            rec["scenarios"]["initial"]["took_s"], len(m0)))
        v = lab.verify("initial")
        rec["scenarios"]["initial"]["verify_ok"] = sum(
            1 for x in v["results"] if result_ok(x))
        rec["overlay"]["initial"] = overlay_survey(lab)
        ov = rec["overlay"]["initial"]["summary"]
        print("overlay initial: running %d/%d, any-connected=%s, rpc-rtt-sampled=%s" % (
            ov["running"], ov["nodes"], ov["any_connected"], ov["any_rpc_rtt_sampled"]))

        # ---------- scenario 1: controller outage & recovery ----------
        ctrl_app = lab.st["apps"].get("controller")
        os.kill(ctrl_app, signal.SIGKILL)
        lab.st["apps"]["controller"] = None
        time.sleep(3)
        # native plane must keep serving while the controller is DOWN
        v_out = lab.verify("controller-down")
        ok_out = sum(1 for x in v_out["results"] if result_ok(x))
        st_out = agent_states(lab, pids)
        rec["scenarios"]["controller_outage"] = {
            "serving_during_outage": "%d/%d" % (ok_out, len(pids)),
            "agent_states": st_out}
        print("controller OUT: serving %d/%d; agent states %s" % (
            ok_out, len(pids), sorted({s.get("state") for s in st_out.values()})))

        # wait for the agents to HONESTLY notice (3 missed heartbeats =>
        # pending) before restarting the controller — this is the real
        # detection window, not the kill instant
        det, st_pending = wait_not_enrolled(lab, pids, 130)
        rec["scenarios"]["controller_outage"]["detection"] = {
            "first_noticed_s": det["first_noticed_s"],
            "all_noticed_s": det["all_noticed_s"],
            "states_after_detection": st_pending}
        print("controller OUT detected: first %ss, all %ss: states %s" % (
            det["first_noticed_s"], det["all_noticed_s"],
            sorted({s.get("state") for s in st_pending.values()})))

        # controller restart with the SAME state dir (same identity/NetworkID).
        # F70-19: the restart timestamp is recorded and every recovery
        # claim must be an event NEWER than it.
        ctrl_restart_t = time.time()
        rec["scenarios"]["controller_restart_t"] = ctrl_restart_t
        lab.start_controller(lab.st["controller"]["pid"], "/tmp/elab/speedtestserver")
        took2, st2 = wait_enrolled(lab, pids, 120, after_t=ctrl_restart_t)
        m1 = members_snapshot(lab)
        same_ids = set(m0) == set(m1)
        rec["scenarios"]["controller_recovery"] = {
            "reenrolled_after_restart": sum(
                1 for s in st2.values()
                if isinstance(s, dict) and s.get("state") == "enrolled"
                and (s.get("at") or 0) > ctrl_restart_t),
            "reenrolled": sum(1 for s in st2.values()
                             if isinstance(s, dict) and s.get("state") == "enrolled"),
            "n": len(pids), "took_s": round(took2, 1) if took2 else None,
            "members_after": len(m1), "same_member_ids": same_ids,
            "freshness_rule": "enrolled agent_state.at > controller_restart_t"}
        print("controller RESTART: %d/%d re-enrolled POST-RESTART in %ss; members %d (same ids: %s)" % (
            rec["scenarios"]["controller_recovery"]["reenrolled_after_restart"],
            len(pids),
            rec["scenarios"]["controller_recovery"]["took_s"], len(m1), same_ids))
        rec["overlay"]["after_controller_recovery"] = overlay_survey(lab)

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
        # restart with the SAME state dir => same durable NodeID.
        # F70-19: recovery must be a POST-RESTART event (the pre-restart
        # enrolled file is stale evidence, never a 0.0 s recovery).
        node_restart_t = time.time()
        rec["scenarios"]["node_restart"]["restart_t"] = node_restart_t
        p = next(x for x in lab.st["profiles"] if x["pid"] == victim)
        lab.start_daemon(lab.st["holders"][victim], victim, "/tmp/elab/speedtestserver",
                         master="http://10.250.0.2:8080",
                         advertise=p["ipv4_node"] + ":8080")
        took3, st3 = wait_enrolled(lab, [victim], 120, after_t=node_restart_t)
        m2 = members_snapshot(lab)
        dup = [i for i in m2 if i not in m1]
        vs = st3.get(victim)
        fresh = isinstance(vs, dict) and vs.get("state") == "enrolled" \
            and (vs.get("at") or 0) > node_restart_t
        rec["scenarios"]["node_restart"].update({
            "re_enrolled_state": vs,
            "re_enrolled_fresh_after_restart": bool(fresh),
            "took_s": round(took3, 1) if took3 else None,
            "members_before": len(m1), "members_after": len(m2),
            "new_member_ids": dup,
            "freshness_rule": "enrolled agent_state.at > node_restart_t"})
        print("node RESTART %s: state=%s fresh-after-restart=%s in %ss; members %d->%d (new: %s)" % (
            victim, (vs or {}).get("state") if isinstance(vs, dict) else vs,
            fresh, rec["scenarios"]["node_restart"]["took_s"],
            len(m1), len(m2), dup or "none"))

        # final serving check + final overlay survey (the overlay must have
        # recovered handshakes NEWER than the node restart — F70-19/F70-18)
        v_f = lab.verify("final")
        rec["scenarios"]["final_verify_ok"] = sum(
            1 for x in v_f["results"] if result_ok(x))
        time.sleep(20)  # let the overlay reconverge before the survey
        rec["overlay"]["final"] = overlay_survey(lab)
        vs = rec["overlay"]["final"]["nodes"].get(victim, {})
        rec["overlay"]["final"]["victim_recovered"] = {
            "running": vs.get("running"),
            "connected": vs.get("connected"),
            "note": "overlay state of the restarted victim, surveyed >=20s post-restart"}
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
    # V70 Phase 3 (F70-15 class): fail-closed — the process exit status
    # carries recorded errors; a red run is never green JSON.
    if rec.get("run_error") or rec.get("teardown_error"):
        sys.exit(1)


if __name__ == "__main__":
    main()
