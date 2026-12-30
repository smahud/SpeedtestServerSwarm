import json, sys
want = sys.argv[2]
if not want:
    print("  NOT_VERIFIED no-inflation (C012): no floor-passing C012 attempt this run — evidence not claimed"); sys.exit(1)
e = None
for line in open(sys.argv[1]):
    try: r = json.loads(line)
    except Exception: continue
    if r.get("attempt", "") == want:
        e = r
if e is None:
    print("  NOT_VERIFIED no-inflation: accepted row %s missing from the evidence file" % want); sys.exit(1)
roles = ("role1_ingress", "role0_worker1", "role2_worker2")
served_dl = sum(e[k]["dl"] for k in roles)
served_ul = sum(e[k]["ul"] for k in roles)
cli_dl = e.get("download_bytes", 0)
cli_ul = e.get("upload_bytes", 0)
print("  no-inflation (accepted attempt %s, result=%s):" % (want, e.get("result_id") or "n/a"))
print("    per-node served: dl=%.1fMB ul=%.1fMB (ingress=%.1f/%.1f, worker1=%.1f/%.1f, worker2=%.1f/%.1f)" % (
    served_dl/1e6, served_ul/1e6,
    e["role1_ingress"]["dl"]/1e6, e["role1_ingress"]["ul"]/1e6,
    e["role0_worker1"]["dl"]/1e6, e["role0_worker1"]["ul"]/1e6,
    e["role2_worker2"]["dl"]/1e6, e["role2_worker2"]["ul"]/1e6))
if not cli_dl and not cli_ul:
    print("  NOT_VERIFIED no-inflation: client-measured bytes absent from the session JSON (recorded, not claimed)"); sys.exit(1)
print("    client-measured: dl=%.1fMB (%.1fs) ul=%.1fMB (%.1fs)" % (cli_dl/1e6, e.get("download_elapsed", 0), cli_ul/1e6, e.get("upload_elapsed", 0)))
ok = True
# DL reconciliation is SEMANTICALLY COMPARABLE in this topology: every DL
# byte is served once, DSR-direct (ingress own share + worker shares), so
# the evaluator's attribution band applies unchanged.
if cli_dl:
    ratio = served_dl / cli_dl if cli_dl else 0
    verdict = "PASS" if 0.95 <= ratio <= 1.10 else "FAIL"
    if verdict == "FAIL": ok = False
    print("    %s DL reconciliation: served/client = %.3f (evaluator attribution band 0.95–1.10)" % (verdict, ratio))
# UL is NOT semantically comparable here: the C-3' lab counts UL PER HOP
# (client -> ingress -> tunnel -> worker is the documented half-duplex
# transit design, V55-05 — never the §0.7 production form). The multiplier
# is RECORDED as the transit evidence, never compared against the
# single-serving band and never claimed as compliant.
if cli_ul:
    ratio = served_ul / cli_ul if cli_ul else 0
    print("    RECORDED UL per-hop accounting: served/client = %.3f (the C-3\' documented UL-transit multiplier — per-hop counting by design; the production form forbids this transit, so no single-serving band is applied)" % ratio)
# session-distribution accounting, PER DIRECTION (EI-02, third-iteration
# correction taught by the live lab): the metric uuid identifies the
# SESSION, not the connection — one session's DL connections spread across
# the serving nodes is the DISTRIBUTION the C-3' lab exists to prove
# (observed live: one uuid, two nodes, served/client DL ratio ~1.0 —
# different connections, no double-counted bytes). The inflation guard is
# the byte reconciliation above; the uuid spread below is recorded as the
# distribution signature, never a FAIL by itself.
# UL — the same-session overlap across nodes is additionally the EXPECTED
# transit signature of the documented half-duplex design (V55-05).
seen_dl, seen_ul = {}, {}
for k in roles:
    for u in e[k].get("dl_uuids", []):
        seen_dl.setdefault(u, []).append(k)
    for u in e[k].get("ul_uuids", []):
        seen_ul.setdefault(u, []).append(k)
spread_dl = [u for u, ks in seen_dl.items() if len(set(ks)) > 1]
spread_ul = [u for u, ks in seen_ul.items() if len(set(ks)) > 1]
print("    RECORDED DL session distribution: %d session uuid(s); %d served on more than one node (each connection terminates on exactly one node; the DL byte reconciliation guards against double-counting)" % (len(seen_dl), len(spread_dl)))
if spread_ul:
    print("    RECORDED UL transit signature: %d of %d session uuid(s) carry UL payload on more than one node — the documented C-3' per-hop UL design (the §0.7 production form forbids it; recorded, not claimed)" % (len(spread_ul), len(seen_ul)))
else:
    print("    note: no cross-node UL uuid overlap recorded this attempt")
sys.exit(0 if ok else 1)
