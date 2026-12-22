#!/usr/bin/env python3
"""E5-mechanism lab (mandate V37 continuation, 2026-12-22).

Question: WHY does the pinned OoklaServer reference close the E5
UPLOAD_STATS stream with RST while the Go candidate closes with FIN?

Hypothesis under test: the reference NEVER READS from the socket while
the UPLOAD_STATS stream is running (passive discard), so mid-stream
bytes remain UNREAD in the kernel receive buffer; close() of a TCP
socket with unread receive data makes the kernel send RST
(RFC 1122 4.2.2.13). The Go candidate actively reads-and-discards
in-stream input, so its receive buffer is empty at close -> FIN (eof).

Discriminator: ONE non-command byte (b"P", NO newline) mid-stream.
RST on that single byte => the trigger is UNREAD BYTES, not command
semantics -> hypothesis proven.

Cases (each on a fresh UUID; single fresh engine pair, per-UUID state
isolation exactly as in the archived aud38_campaign_v35 run that
produced the E5 observation):
  C1 ref  control : no mid-stream input                  expect eof
  C2 ref  1byte   : b"P" at t~2s (no newline)             record
  C3 ref  3cmds   : the three E5 command lines            expect rst (archive)
  C4 cand 3cmds   : same vs the candidate                 expect eof (archive)
  C5 ref  QUIT    : b"QUIT\n" at t~2s — does the ref ACT on it mid-stream?
  C6 cand 1byte   : b"P" at t~2s                          record

LAB ONLY: our own Go daemon + the operator-provided pinned OoklaServer
reference binary, loopback, no official speedtest client launched, no
host mutation, no internet measurement.
"""
import hashlib, json, os, socket, subprocess, sys, time

REPO = "/home/z/my-project/work/swarm"
OUT_DIR = "/home/z/my-project/work/out/v37-cont"
sys.path.insert(0, os.path.join(REPO, "tests", "differential"))

# campaign building blocks (API matched to aud38_campaign_v35.py):
# Peer / recv_records / wait_port / hi / upload / stats_open / read_stream
# / preload / b_values / start_ref / REF_SHA256. FramedReader (used inside
# Peer) comes from ngp12_probe.py in the same directory.
from aud38_campaign_v35 import (
    REF_SHA256, Peer, recv_records, wait_port, hi, upload, stats_open,
    read_stream, preload, b_values, start_ref,
)

REF_BIN = "/home/z/my-project/work/parent/OoklaServer-linux-x86_64"
CAND_BIN = "/tmp/cand_native"
REF_WORKDIR = "/tmp/e5mech-ref"
CAND_LOG = "/tmp/e5mech-cand.log"
REF_PORT, CAND_PORT = 28191, 38191

CASES = [
    ("C1", "ref", None, "control: no mid-stream input (expect eof)"),
    ("C2", "ref", b"P", "single NON-command byte b'P' (no newline) at ~2s"),
    ("C3", "ref", b"PING 123\nUPLOAD_STATS 4000 500\nGETIP\n",
     "the three E5 command lines (archive reproduction, expect rst)"),
    ("C4", "cand", b"PING 123\nUPLOAD_STATS 4000 500\nGETIP\n",
     "three E5 command lines vs candidate (archive reproduction, expect eof)"),
    ("C5", "ref", b"QUIT\n",
     "QUIT line mid-stream: does the ref ACT on it (active parse) or ignore it (passive discard)?"),
    ("C6", "cand", b"P", "single non-command byte vs candidate"),
]
UUID_BASE = 5101  # AAAA5101..AAAA5106 — unique per case, no campaign collision


def wait_port_free(port, timeout=30.0):
    """True once no process is accepting on `port` (bind-able again)."""
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        try:
            c = socket.create_connection(("127.0.0.1", port), timeout=0.5)
            c.close()
            time.sleep(0.25)
        except OSError:
            return True
    return False


def start_engines():
    """Start ref (campaign start_ref, isolated workdir, port 28191) and
    cand_native (-port 38191); verify both listening."""
    ref = start_ref(REF_BIN, REF_PORT, REF_WORKDIR)
    log = open(CAND_LOG, "w")
    cand = subprocess.Popen([CAND_BIN, "-port", str(CAND_PORT)],
                            stdout=log, stderr=subprocess.STDOUT,
                            start_new_session=True)
    if wait_port(REF_PORT, 30.0) and wait_port(CAND_PORT, 30.0):
        return ref, cand
    return None


def stop_engines(ref, cand):
    """Kill both engines exactly like the campaign finally-block (killpg,
    then pkill -f the exact paths because the reference daemonizes out of
    the process group); return True once BOTH ports are free."""
    for p in (ref, cand):
        if p is None:
            continue
        try:
            os.killpg(os.getpgid(p.pid), 15)
        except Exception:
            try:
                p.kill()
            except Exception:
                pass
    for extra in ("", "-9"):
        for pattern in (os.path.join(REF_WORKDIR, "OoklaServer"), CAND_BIN):
            try:
                subprocess.run(["pkill"] + (["-9"] if extra else []) +
                               ["-f", pattern], timeout=5,
                               stdout=subprocess.DEVNULL,
                               stderr=subprocess.DEVNULL)
            except Exception:
                pass
    ok = wait_port_free(REF_PORT, 15.0) and wait_port_free(CAND_PORT, 15.0)
    return ok


def run_case(port, uuid, mid):
    """One E5-shaped case: preload 150000 B on conn B (scenario_E2 pattern),
    open UPLOAD_STATS 8000 200 on conn A, read 2 s of samples, optionally
    send `mid` on conn A at t~2 s, then read to terminal."""
    t0 = time.monotonic()
    p2, up_reply = preload(port, uuid, 150000)
    p = Peer(port)
    hello = hi(p, uuid)
    ack = stats_open(p, uuid, 8000, 200)
    start = p.pending[0][0] if p.pending else time.monotonic()
    deadline = start + 2.0
    pre, pre_term = [], None
    while time.monotonic() < deadline:
        recs, term = p.records(deadline)
        pre.extend({"t_ms": round((ts - start) * 1000, 3), "raw": r}
                   for ts, r in recs)
        if term:
            pre_term = term
            break
    mid_sent_ms = None
    # a pre_term of "timeout" is the NORMAL deadline exit of the 2 s
    # pre-read (recv_records returns "timeout" once the deadline passes
    # inside the blocking recv) — the campaign's scenario_E5 sends the
    # mid-stream bytes regardless; only a REAL terminal (eof/rst) means
    # the connection is gone and the send must be skipped.
    if mid is not None and pre_term not in ("eof", "rst"):
        p.send(mid)
        mid_sent_ms = round((time.monotonic() - start) * 1000, 3)
    stream = read_stream(p, 15.0 + 6.0 - 2.0, start=start)
    p.close(); p2.close()
    bs = b_values(stream)
    non_json = [s["raw"] for s in stream["samples"]
                if not s["raw"].lstrip().startswith("{")]
    close_ms = stream.get("close_ms")
    return {
        "uuid": uuid,
        "hello": hello,
        "upload_reply": up_reply,
        "ack": ack,
        "n_pre": len(pre),
        "pre_samples": pre,
        "pre_phase_terminal": pre_term,
        "mid_bytes": None if mid is None else mid.decode("utf-8", "replace"),
        "mid_sent_ms": mid_sent_ms,
        "non_json_records": non_json,
        "stream_terminated_early": bool(close_ms is not None and close_ms < 13000.0),
        "last_sample_b": bs[-1] if bs else None,
        "wall_s": round(time.monotonic() - t0, 2),
        **stream,
    }


def main():
    os.makedirs(OUT_DIR, exist_ok=True)

    # provenance gate (same as the campaign)
    ref_sha = hashlib.sha256(open(REF_BIN, "rb").read()).hexdigest()
    if ref_sha != REF_SHA256:
        print("REF REFUSED: sha256 %s != pinned %s" % (ref_sha, REF_SHA256),
              file=sys.stderr)
        return 2
    cand_sha = hashlib.sha256(open(CAND_BIN, "rb").read()).hexdigest()
    head = subprocess.run(["git", "-C", REPO, "rev-parse", "HEAD"],
                          capture_output=True, text=True).stdout.strip()
    meta = {
        "tool": "out/v37-cont/e5mech.py (reuses tests/differential/aud38_campaign_v35.py blocks)",
        "mandate": "V37 continuation, 2026-12-22 — E5 mechanism lab (local)",
        "purpose": "explain E5 close_kind rst(ref) vs eof(cand): passive (unread-bytes RST) "
                   "vs active (read-and-discard FIN) — RFC 1122 4.2.2.13",
        "hypothesis": "the reference never reads conn A during the UPLOAD_STATS "
                      "stream; ANY unread byte at close (even one non-command "
                      "byte) triggers RST; QUIT is not acted on mid-stream",
        "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "repo": {"path": REPO, "head": head},
        "reference": {"binary": REF_BIN, "sha256": ref_sha,
                      "version": "OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d (pinned)"},
        "candidate": {"binary": CAND_BIN, "sha256": cand_sha,
                       "built_from": "./tests/differential/cand_native @ " + head[:7]},
        "ports": {"ref": REF_PORT, "cand": CAND_PORT},
        "engine_policy": "single fresh engine pair for all 6 cases; unique UUID "
                         "per case (per-UUID state isolation, exactly the "
                         "archived campaign methodology); one restart+retry "
                         "only if a case errors or never terminates",
        "revision": "R2 — attempt 1 had a driver defect (a benign pre-read "
                    "'timeout' suppressed the mid-send for C3/C4/C6, which "
                    "then ran as accidental controls; C2/C5 were valid). "
                    "Fixed: send mid bytes unless the pre-read ended with a "
                    "REAL terminal (eof/rst). Attempt-1 console log kept as "
                    "e5mech-run-attempt1.log; all 6 cases re-run fresh.",
        "notes": "LAB ONLY — loopback against our own daemon and the pinned "
                 "reference binary; no official speedtest client launched, no "
                 "host mutation, no internet measurement.",
    }

    pair = start_engines()
    if not pair:
        print("engine start failure", file=sys.stderr)
        return 3
    ref, cand = pair
    print("both engines listening (ref :%d, cand :%d)" % (REF_PORT, CAND_PORT))

    cases, restarts = {}, []
    try:
        for i, (label, engine, mid, desc) in enumerate(CASES):
            uuid = "AAAA%04d-0001-0002-0003-000000000005" % (UUID_BASE + i)
            port = REF_PORT if engine == "ref" else CAND_PORT
            row = {"engine": engine, "desc": desc,
                   "mid_bytes_planned": None if mid is None
                   else mid.decode("utf-8", "replace")}
            t0 = time.monotonic()
            try:
                res = run_case(port, uuid, mid)
                err = None
            except Exception as e:
                res, err = None, repr(e)
            if err is not None or (res and res.get("close_kind") == "timeout"):
                # possible weird engine state -> fresh engines, retry once
                stop_engines(ref, cand)
                pair = start_engines()
                if not pair:
                    row["error"] = err or "close_kind=timeout; engine restart failed"
                    cases[label] = row
                    break
                ref, cand = pair
                restarts.append(label)
                uuid = "AAAA%04d-0001-0002-0003-000000000005" % (UUID_BASE + 40 + i)
                try:
                    res = run_case(port, uuid, mid)
                    err = None
                except Exception as e:
                    res, err = None, repr(e)
                row["retried_with_fresh_engines"] = True
                if err is not None:
                    row["error"] = err
            row.update(res or {})
            row["uuid"] = res["uuid"] if res else uuid
            cases[label] = row
            print("  %-3s %-4s mid=%-24r n_samples=%-4s close_ms=%-10s close_kind=%s"
                  % (label, engine, (mid or b"")[:22],
                     row.get("n_samples"), row.get("close_ms"),
                     row.get("close_kind")))
    finally:
        ports_free = stop_engines(ref, cand)
    meta["finished_utc"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    meta["final_ports_free"] = ports_free
    meta["engine_restarts"] = restarts

    def ck(lbl):
        c = cases.get(lbl) or {}
        return c.get("close_kind")

    verdict = {
        "C1_ref_control_close_kind": ck("C1"),
        "C2_ref_single_non_command_byte_close_kind": ck("C2"),
        "C3_ref_three_cmd_lines_close_kind": ck("C3"),
        "C4_cand_three_cmd_lines_close_kind": ck("C4"),
        "C5_ref_quit_close_kind": ck("C5"),
        "C6_cand_single_non_command_byte_close_kind": ck("C6"),
        "unread_bytes_hypothesis_proven":
            ck("C1") == "eof" and ck("C2") == "rst" and ck("C3") == "rst"
            and ck("C4") == "eof",
        "C5_quit_ignored_mid_stream":
            bool(cases.get("C5")
                 and (cases["C5"].get("close_ms") or 0) >= 13000.0
                 and not cases["C5"].get("non_json_records")),
    }
    data = {"meta": meta, "cases": cases, "verdict": verdict}
    out_path = os.path.join(OUT_DIR, "e5-mechanism.json")
    with open(out_path, "w") as f:
        json.dump(data, f, indent=1)
    print("wrote %s (%d bytes)" % (out_path, os.path.getsize(out_path)))

    # engine logs as auxiliary raw evidence
    for src, dst in ((os.path.join(REF_WORKDIR, "ref.log"),
                      os.path.join(OUT_DIR, "e5mech-ref.log")),
                     (CAND_LOG, os.path.join(OUT_DIR, "e5mech-cand.log"))):
        try:
            with open(src, "rb") as a, open(dst, "wb") as b:
                b.write(a.read())
        except OSError:
            pass

    print()
    print("%-4s %-5s %-28s %-9s %-10s %-6s %-9s %s" %
          ("case", "eng", "mid_bytes", "n_samp", "close_ms", "kind", "last_b", "leftover"))
    for label, engine, mid, _ in CASES:
        c = cases.get(label, {})
        print("%-4s %-5s %-28s %-9s %-10s %-6s %-9s %r" %
              (label, engine,
               repr(mid)[:28] if mid is not None else "-",
               c.get("n_samples"), c.get("close_ms"), c.get("close_kind"),
               c.get("last_sample_b"), c.get("leftover")))
    print()
    print("C2 (ONE non-command byte) close_kind on ref: %s" % ck("C2"))
    print("unread-bytes hypothesis (C1=eof & C2=rst & C3=rst & C4=eof): %s"
          % verdict["unread_bytes_hypothesis_proven"])
    print("C5 QUIT ignored mid-stream (ran to cap, no reply): %s"
          % verdict["C5_quit_ignored_mid_stream"])
    print("final ports free: %s" % ports_free)
    return 0


if __name__ == "__main__":
    sys.exit(main())
