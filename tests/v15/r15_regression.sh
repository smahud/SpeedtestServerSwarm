#!/usr/bin/env bash
# tests/v15/r15_regression.sh — evaluator-integrity regression (audit
# 2026-12-16, master prompt Phase 1 / counterexamples R1-R5).
#
# Proves that the session judges EXTRACTED FROM tests/v15/anycast-lab.sh
# reject the five counterexamples that the a387ee3 judges accepted
# (recorded in report/2026-12-16-phase1-evaluator-integrity.md):
#   R1  attribution accepted node sums against a client total of ZERO
#       (pct() returned 100.0 for a <=0 denominator);
#   R2  the C1 union gate passed a session with ONE DL worker and ONE UL
#       worker (union=2 across directions);
#   R3  the F1 survivor gate checked DOWNLOAD only — survivors with zero
#       UL contribution passed;
#   R4  node_bytes summed across mixed session UUIDs and made 4 MB of
#       interrupted payload invisible;
#   R5  node_bytes read an absent metrics file as a measured zero.
#
# This is a pure fragment-level test of the JUDGE code: no network
# namespaces, no daemons, synthetic inputs ONLY. It is NOT physical
# acceptance evidence and proves nothing about production client or host
# behavior; its PASS means only "the judge rejects invalid/ambiguous
# evidence and accepts exact reconciliation".
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
LAB_SH="$HERE/anycast-lab.sh"
reg_fail=0
say()   { printf '  -- %s\n' "$*"; }
r_ok()  { printf '  PASS  %s\n' "$1"; }
r_bad() { printf '  FAIL  %s\n' "$1"; reg_fail=1; }

extract_fn() { # $1 = function name -> body from the lab script (name-anchored)
  sed -n "/^$1()/,/^}/p" "$LAB_SH"
}

# ---- load the REAL judge code from the lab script ------------------------
node_bytes_text="$(extract_fn node_bytes)"
judge_attribution_text="$(extract_fn judge_attribution)"
judge_distribution_min2_text="$(extract_fn judge_distribution_min2)"
[ -n "$node_bytes_text" ]            || r_bad "extract: node_bytes missing in anycast-lab.sh"
[ -n "$judge_attribution_text" ]     || r_bad "extract: judge_attribution missing in anycast-lab.sh"
[ -n "$judge_distribution_min2_text" ] || r_bad "extract: judge_distribution_min2 missing in anycast-lab.sh"
eval "$node_bytes_text"
eval "$judge_attribution_text"
eval "$judge_distribution_min2_text"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# ---- R1: invalid client totals are rejected, never a 100% match --------
r1_out="$(judge_attribution 2000001 2000001 2000001 2000001 0 0 0 0)"; r1_rc=$?
say "R1 judge said: $r1_out (exit=$r1_rc)"
if [ "$r1_rc" -ne 0 ]; then r_ok "R1: attribution rejects a zero client total (was a false PASS at a387ee3)"
else r_bad "R1: attribution STILL accepts node sums vs client total ZERO"; fi
judge_attribution 2000001 2000001 2000001 2000001 0 0 0 -5 >/dev/null 2>&1 \
  && r_bad "R1b: attribution accepts a negative client total" \
  || r_ok "R1b: attribution rejects a negative client total"
# positive control (judge logic only; synthetic numbers, NOT evidence):
judge_attribution 1000000 1000000 1000000 1000000 1000000 1000000 3000000 3000000 >/dev/null 2>&1 \
  && r_ok "R1c: positive control — exact reconciliation still passes" \
  || r_bad "R1c: positive control failed (judge over-rejects)"

# ---- R2: union-of-two across directions is not a distribution -----------
judge_distribution_min2 2000001 0 0 2000001 0 0 \
  && r_bad "R2: one DL worker + one UL worker (union=2) accepted as distribution" \
  || r_ok "R2: per-direction minimum rejects the union-only counterexample (C1 gate)"

# ---- R3: DL-only survivors are not an outage-qualified session ----------
judge_distribution_min2 2000001 0 2000001 0 0 0 \
  && r_bad "R3: DL-only survivors accepted (UL never checked)" \
  || r_ok "R3: per-direction minimum rejects DL-only survivors (F1 gate)"
# positive control: both survivors serve both directions, third worker dead:
judge_distribution_min2 2000001 2000001 0 0 2000001 2000001 \
  && r_ok "R3c: positive control — 2 survivors x both directions accepted" \
  || r_bad "R3c: positive control failed (judge over-rejects)"

# ---- R4: mixed-UUID window + interrupted-byte reconciliation -----------
cat > "$WORK/mixed.jsonl" <<'EOF'
{"event":"dl_done","uuid":"A","bytes":2000001}
{"event":"ul_done","uuid":"B","bytes":3000002}
{"event":"dl_interrupted","uuid":"A","bytes":4000003}
EOF
r4_out="$(node_bytes "$WORK/mixed.jsonl" 0)"
say "R4 node_bytes output: $r4_out"
read -r _ _ _ _ _ r4_intr r4_mixed <<< "$r4_out"
if [ "$r4_mixed" = "1" ]; then r_ok "R4: mixed-UUID window flagged (judge can reject ambiguous attribution)"
else r_bad "R4: mixed-UUID window NOT flagged — ambiguous attribution still sums"; fi
if [ "$r4_intr" = "4000003" ]; then r_ok "R4: interrupted bytes reconciled separately (4000003, not double-counted into done sums)"
else r_bad "R4: interrupted bytes lost (intr=$r4_intr)"; fi
# per-UUID isolation: filtering by UUID A returns only UUID-A truth
r4a="$(node_bytes "$WORK/mixed.jsonl" 0 A)"
read -r _ r4a_dl r4a_ul _ _ r4a_intr r4a_mixed <<< "$r4a"
if [ "$r4a_dl" = "2000001" ] && [ "$r4a_ul" = "0" ] && [ "$r4a_intr" = "4000003" ]; then
  r_ok "R4b: uuid-filtered aggregation separates session identities"
else
  r_bad "R4b: uuid filter broken (dl=$r4a_dl ul=$r4a_ul intr=$r4a_intr)"
fi

# R4c (observed on CI run 49789669877, first run of b94c09a): control
# events legitimately carry an EMPTY uuid (initploss no-session-error,
# udp_loss dropped-invalid-uuid) or no uuid at all (conn_open). Counting
# "" as a distinct uuid fabricated ambiguity and rejected every real lab
# session whose payload events shared ONE session uuid — that
# over-rejection is part of what this regression must prevent.
cat > "$WORK/ctrl-uuidless.jsonl" <<'EOF'
{"event":"conn_open","ip":"10.99.0.2","port":40000}
{"event":"initploss","ip":"10.99.0.2","port":40000,"uuid":"","mode":"no-session-error"}
{"event":"udp_loss","ip":"10.99.0.2","port":40000,"uuid":"","seq":1,"recv":"dropped-invalid-uuid"}
{"event":"dl_done","ip":"10.99.0.2","port":40000,"uuid":"S1","bytes":2000001}
{"event":"ul_done","ip":"10.99.0.2","port":40000,"uuid":"S1","bytes":2000001}
{"event":"dl_interrupted","ip":"10.99.0.2","port":40001,"uuid":"S1","bytes":100}
EOF
r4c="$(node_bytes "$WORK/ctrl-uuidless.jsonl" 0)"
read -r _ _ _ _ _ _ r4c_mixed <<< "$r4c"
if [ "$r4c_mixed" = "0" ]; then
  r_ok "R4c: empty/absent-uuid control events do NOT fabricate ambiguity (CI false-rejection closed)"
else
  r_bad "R4c: control events with empty uuid still flag mixed ($r4c)"
fi

# R4d (observed on CI run 49792753012, second run): a stale connection from
# an EARLIER session can only emit INTERRUPTED events (its peer is gone) —
# the F1 attempt-1 window carried exactly one trailing ul_interrupted from
# the 12:09 session beside the live session. Interrupted events must stay
# visible in intr but must NOT define session identity (only dl_done /
# ul_done do, because a done event requires a live peer).
cat > "$WORK/trailing-interrupted.jsonl" <<'EOF'
{"event":"dl_done","uuid":"S1","bytes":2000001}
{"event":"ul_done","uuid":"S1","bytes":2000001}
{"event":"ul_interrupted","uuid":"S0","bytes":500000}
EOF
r4d="$(node_bytes "$WORK/trailing-interrupted.jsonl" 0)"
read -r _ _ _ _ _ r4d_intr r4d_mixed <<< "$r4d"
if [ "$r4d_mixed" = "0" ]; then
  r_ok "R4d: a trailing interrupted event from an old session does NOT flag the window mixed"
else
  r_bad "R4d: stale interrupted event still fabricates ambiguity ($r4d)"
fi
if [ "$r4d_intr" = "500000" ]; then
  r_ok "R4d: the stale interrupted bytes stay visible in intr (500000), never hidden"
else
  r_bad "R4d: intr lost the stale interrupted bytes (intr=$r4d_intr)"
fi

# ---- R5: absent evidence is MISSING, not a measured zero ---------------
r5_out="$(node_bytes "$WORK/absent.jsonl" 0)"; r5_rc=$?
say "R5 node_bytes output: $r5_out (exit=$r5_rc)"
if [ "$r5_out" = "MISSING" ] && [ "$r5_rc" -ne 0 ]; then
  r_ok "R5: absent metrics file reported MISSING with nonzero exit (distinct from measured zero)"
else
  r_bad "R5: absent metrics file still reported as numbers ($r5_out, rc=$r5_rc)"
fi
: > "$WORK/empty.jsonl"
r5b_out="$(node_bytes "$WORK/empty.jsonl" 0)"
if [ "$r5b_out" = "0 0 0 0 0 0 0" ]; then
  r_ok "R5b: an existing empty metrics file stays a MEASURED zero (not MISSING)"
else
  r_bad "R5b: measured zero misreported ($r5b_out)"
fi

# ---- verdict -------------------------------------------------------------
echo
if [ "$reg_fail" = "0" ]; then
  echo "R15 EVALUATOR-INTEGRITY REGRESSION: ALL COUNTEREXAMPLE REJECTIONS HOLD"
  exit 0
fi
echo "R15 EVALUATOR-INTEGRITY REGRESSION: FAILURES PRESENT"
exit 1
