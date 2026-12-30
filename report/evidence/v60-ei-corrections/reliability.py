import json, re, sys
acc = {}
for a in sys.argv[2:]:
    k, _, v = a.partition("=")
    acc[k] = v
rows = []
for line in open(sys.argv[1]):
    if not line.strip():
        continue
    try:
        rows.append(json.loads(line))
    except Exception:
        continue
FLOOR = 1_000_000
REQ = {"C01": [("role0_worker1", "role 0"), ("role1_ingress", "role 1")],
       "C12": [("role2_worker2", "role 2"), ("role1_ingress", "role 1")],
       "C02": [("role0_worker1", "role 0"), ("role2_worker2", "role 2")],
       "C012": [("role0_worker1", "role 0"), ("role2_worker2", "role 2"), ("role1_ingress", "role 1")]}
def role_floor_misses(e, base):
    out = []
    for key, name in REQ[base]:
        if e[key]["dl"] < FLOOR or e[key]["ul"] < FLOOR:
            out.append("%s below floor (dl=%.1fMB ul=%.1fMB)" % (name, e[key]["dl"]/1e6, e[key]["ul"]/1e6))
    return out
print("  reliability report (every attempt preserved in v53-attempts.jsonl):")
for base in ("C01", "C12", "C02", "C012"):
    pat = re.compile(r"^" + base + r"(-r[0-9]+)?$")
    rs = [e for e in rows if pat.match(e.get("attempt", ""))]
    acc_label = acc.get(base, "")
    if not rs:
        print("    %s: NO ATTEMPT ROWS (denominator 0 — recorded honestly)" % base)
        continue
    first = rs[0]
    parts = ["%s: attempts=%d (denominator includes every retry)" % (base, len(rs))]
    parts.append("first_attempt: exit=%s" % first.get("exit"))
    fa_misses = role_floor_misses(first, base)
    if first.get("exit") == 0 and not fa_misses:
        parts.append("first_attempt_floor=PASS")
    elif first.get("exit") != 0:
        parts.append("first_attempt_floor=N/A(client-exit-%s)" % first.get("exit"))
    else:
        parts.append("first_attempt_floor=MISS(%s)" % "; ".join(fa_misses))
    parts.append("accepted=%s" % (acc_label or "NONE"))
    parts.append("retries=%d" % (len(rs) - 1))
    for e in rs:
        if e.get("attempt") == acc_label:
            continue
        miss = role_floor_misses(e, base)
        cause = ("client exit=%s" % e.get("exit")) if e.get("exit") != 0 else "; ".join(miss or ["floor miss"])
        print("      non-accepted %s: cause=%s" % (e.get("attempt"), cause))
    a = next((e for e in rs if e.get("attempt") == acc_label), None)
    if a is not None:
        print("      accepted %s (result=%s): ingress dl=%.1fMB ul=%.1fMB | worker1 dl=%.1fMB ul=%.1fMB | worker2 dl=%.1fMB ul=%.1fMB" % (
            acc_label, a.get("result_id") or "n/a",
            a["role1_ingress"]["dl"]/1e6, a["role1_ingress"]["ul"]/1e6,
            a["role0_worker1"]["dl"]/1e6, a["role0_worker1"]["ul"]/1e6,
            a["role2_worker2"]["dl"]/1e6, a["role2_worker2"]["ul"]/1e6))
    print("    " + ", ".join(parts))
