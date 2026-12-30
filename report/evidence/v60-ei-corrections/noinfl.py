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
if cli_dl:
    ratio = served_dl / cli_dl if cli_dl else 0
    verdict = "PASS" if 0.95 <= ratio <= 1.10 else "FAIL"
    if verdict == "FAIL": ok = False
    print("    %s DL reconciliation: served/client = %.3f (evaluator attribution band 0.95–1.10)" % (verdict, ratio))
if cli_ul:
    ratio = served_ul / cli_ul if cli_ul else 0
    verdict = "PASS" if 0.90 <= ratio <= 1.15 else "FAIL"
    if verdict == "FAIL": ok = False
    print("    %s UL reconciliation: served/client = %.3f (evaluator attribution band 0.90–1.15)" % (verdict, ratio))
# duplicate session accounting: a uuid carrying payload on two nodes is the
# transit/inflation signature (the same bytes counted as served twice).
seen = {}
dup = []
for k in roles:
    for u in e[k].get("uuids", []):
        if u in seen and u not in dup:
            dup.append(u)
        seen[u] = k
if dup:
    print("    FAIL duplicate session accounting: uuid(s) %s carried payload on more than one node (transit/inflation class)" % ", ".join(dup[:4]))
    ok = False
else:
    nu = len(seen)
    print("    PASS duplicate accounting: %d distinct session uuid(s), each terminating on exactly one node" % nu)
sys.exit(0 if ok else 1)
