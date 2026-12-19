#!/usr/bin/env bash
# tests/v15/r15_regression.sh — evaluator-integrity regression (audit
# 2026-12-16, master prompt Phase 1 / counterexamples R1-R11).
#
# DELEGATION RATIONALE: ONE evaluator for every session-claiming scenario
# (R11 / master prompt Phase 1). The judges no longer live in this repo's
# bash — the production evaluator is cmd/sessioneval (internal/sessioneval),
# and BOTH tests/v15/anycast-lab.sh and this regression call THE SAME
# BINARY. This script therefore does NOT extract or eval any lab fragment
# (no logic copy that can drift): it builds the production evaluator and
# replays every audit counterexample R1-R11 — mirroring the fixtures of
# internal/sessioneval/sessioneval_test.go — through its CLI, asserting
# the exit-code contract:
#
#   judge exit codes:     0 PASS | 1 FAILED | 2 NOT_VERIFIED | 3 usage/IO | 4 MISSING
#   nodebytes exit codes: 0 ok | 1 MISSING | 3 usage/IO | 5 integrity signal
#
# Counterexamples (the a387ee3 judges wrongly accepted each of these,
# report/2026-12-16-phase1-evaluator-integrity.md):
#   R1  attribution accepted node sums against a client total of ZERO
#       (pct() returned 100.0 for a <=0 denominator);
#   R2  the C1 union gate passed a session with ONE DL worker and ONE UL
#       worker (union=2 across directions);
#   R3  the F1 survivor gate checked DOWNLOAD only — survivors with zero
#       UL contribution passed;
#   R4  node_bytes summed across mixed session UUIDs and made 4 MB of
#       interrupted payload invisible;
#   R5  node_bytes read an absent metrics file as a measured zero;
#   R6  two single-host sessions merged into one "distributed" pass;
#   R7  payload (dl_done/ul_done) with an empty uuid summed beside a valid
#       session;
#   R8  corrupted lines / offsets beyond EOF silently zeroed;
#   R9  negative/absurd byte values silently aggregated;
#   R10 post-withdraw service on a dead worker counted as survivor work;
#   R11 one violating session in the window escaped judgment.
#
# This is a pure CLI-level test of the PRODUCTION evaluator: no network
# namespaces, no daemons, synthetic inputs ONLY. It is NOT physical
# acceptance evidence and proves nothing about production client or host
# behavior; its PASS means only "the one evaluator rejects
# invalid/ambiguous evidence and accepts exact reconciliation".
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
reg_fail=0
say()   { printf '  -- %s\n' "$*"; }
r_ok()  { printf '  PASS  %s\n' "$1"; }
r_bad() { printf '  FAIL  %s\n' "$1"; reg_fail=1; }

# ---- build the PRODUCTION evaluator (no logic copy; CI calls the same
# binary the lab delegates to) ---------------------------------------------
GO="$(command -v go || true)"
if [ -z "$GO" ]; then
  echo "r15_regression: go toolchain required to build ./cmd/sessioneval" >&2
  exit 1
fi
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SEVAL="$WORK/sessioneval"
if ! ( cd "$ROOT" && "$GO" build -o "$SEVAL" ./cmd/sessioneval ); then
  echo "r15_regression: sessioneval build failed" >&2
  exit 1
fi

# ---- fixture helpers (data-plane metrics shapes) --------------------------
UA="aaaaaaaa-1111-2222-3333-444444444444"   # session A (live)
UB="bbbbbbbb-1111-2222-3333-444444444444"   # session B (second live)
US="eeeeeeee-1111-2222-3333-444444444444"   # stale session (interrupted only)

ev() { # $1=event $2=uuid $3=bytes -> one byte-carrying metrics line
  printf '{"ts":"2026-12-16T12:00:00Z","event":"%s","uuid":"%s","bytes":%s}\n' "$1" "$2" "$3"
}
conn_open() { # worker-level control event: NO uuid field (mux.go shape)
  printf '{"ts":"2026-12-16T12:00:00Z","event":"conn_open","ip":"10.99.0.2","port":51234}\n'
}
initploss_no_session() { # control event with an EMPTY uuid (R4c)
  printf '{"ts":"2026-12-16T12:00:00Z","event":"initploss","uuid":"","ip":"10.99.0.2","port":51234,"mode":"no-session-error"}\n'
}

# jrun <judge args...> -> JRC (exit code) + JOUT (one-line summary)
jrun() {
  JOUT="$("$SEVAL" judge "$@" 2>/dev/null)"; JRC=$?
}
# nbrun <nodebytes args...> -> NRC (exit code) + NOUT (7 fields | MISSING)
nbrun() {
  NOUT="$("$SEVAL" nodebytes "$@" 2>/dev/null)"; NRC=$?
}

# ---- R1: invalid client totals are rejected, never a 100% match ----------
w1="$WORK/r1-w1.jsonl"; w2="$WORK/r1-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 0 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R1 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "R1: judge rejects a zero client dl total (NOT_VERIFIED, was a false PASS at a387ee3)"
else r_bad "R1: judge STILL accepts node sums vs client total ZERO (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl=-5 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R1b judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "R1b: judge rejects a negative client total"
else r_bad "R1b: judge accepts a negative client total (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R1c judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "R1c: positive control — exact reconciliation still passes"
else r_bad "R1c: positive control failed (judge over-rejects, rc=$JRC)"; fi

# ---- R2: union-of-two across directions is not a distribution -----------
w1="$WORK/r2-w1.jsonl"; w2="$WORK/r2-w2.jsonl"
{ ev dl_done "$UA" 2500000; } > "$w1"
{ ev ul_done "$UA" 2500000; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 2500000 -client-ul 2500000 -client-exit 0 -client-persisted-raw false
say "R2 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R2: per-direction minimum rejects one DL worker + one UL worker (union=2, C1 gate)"
else r_bad "R2: union-only counterexample accepted as distribution (rc=$JRC)"; fi

# ---- R3: DL-only survivors are not an outage-qualified session ----------
w1="$WORK/r3-w1.jsonl"; w2="$WORK/r3-w2.jsonl"
{ ev dl_done "$UA" 2500000; } > "$w1"
{ ev dl_done "$UA" 2500000; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 5000000 -client-ul 1500000 -client-exit 0 -client-persisted-raw false
say "R3 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R3: per-direction minimum rejects DL-only survivors (UL never checked at a387ee3)"
else r_bad "R3: DL-only survivors accepted (rc=$JRC)"; fi

# ---- R4: mixed-UUID window + interrupted-byte reconciliation ------------
w1="$WORK/r4-w1.jsonl"; w2="$WORK/r4-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev dl_interrupted "$UA" 4000003; } > "$w1"
{ ev ul_done "$UB" 3000002; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 2000001 -client-ul 3000002 -client-exit 0 -client-persisted-raw false
say "R4 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R4: mixed-UUID window judged per-UUID — each single-host session FAILS (no cross-UUID summing)"
else r_bad "R4: mixed-UUID window not rejected per-UUID (rc=$JRC)"; fi
# nodebytes on the uuid-filtered file returns A's row only: field 2 = A's
# dl bytes, field 7 mixed==0 (the original R4b counterexample).
nbrun -file "$w1" -offset 0 -uuid "$UA"
say "R4b nodebytes (uuid A) said: $NOUT (exit=$NRC)"
read -r _ r4_dl _ _ _ r4_intr r4_mixed <<< "$NOUT"
if [ "$NRC" = "0" ] && [ "$r4_dl" = "2000001" ] && [ "$r4_mixed" = "0" ]; then
  r_ok "R4b: uuid-filtered aggregation returns session A's row only (dl=2000001, mixed=0)"
else
  r_bad "R4b: uuid filter broken (dl=$r4_dl mixed=$r4_mixed rc=$NRC)"
fi
if [ "$r4_intr" = "4000003" ]; then
  r_ok "R4b: interrupted bytes reconciled separately (intr=4000003, never merged into done sums)"
else
  r_bad "R4b: interrupted bytes lost (intr=$r4_intr)"
fi
# the ORIGINAL single-file R4 shape: mixed must still be flagged by nodebytes
# (the lab display contract), so ambiguous windows are never silently summed.
w1="$WORK/r4-mixed.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UB" 3000002; ev dl_interrupted "$UA" 4000003; } > "$w1"
nbrun -file "$w1" -offset 0
say "R4-mixed nodebytes said: $NOUT (exit=$NRC)"
read -r _ _ _ _ _ _ r4m_mixed <<< "$NOUT"
if [ "$r4m_mixed" = "1" ]; then r_ok "R4-mixed: mixed-UUID window still flagged by nodebytes (ambiguous attribution visible, never silently summed)"
else r_bad "R4-mixed: mixed-UUID window NOT flagged — ambiguous attribution still sums ($NOUT)"; fi

# ---- R4c: control events with an empty uuid must not fabricate ambiguity
# (observed on CI run 49789669877: initploss no-session-error, udp_loss
# dropped-invalid-uuid and conn_open legitimately carry empty/no uuid).
w1="$WORK/r4c-w1.jsonl"; w2="$WORK/r4c-w2.jsonl"
{ conn_open; initploss_no_session
  ev udp_loss "" 1400; ev udp_loss "$UA" 600
  ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R4c judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "R4c: control events with empty/absent uuid do NOT fabricate ambiguity (clean PASS stays possible)"
else r_bad "R4c: empty-uuid control events still block a clean session (rc=$JRC)"; fi

# ---- R4d: trailing ul_interrupted from a stale uuid beside the live
# session (observed on CI run 49792753012): the live session is judged, the
# stale one is REPORTED with zero done bytes, nothing fails because of it.
w1="$WORK/r4d-w1.jsonl"; w2="$WORK/r4d-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; ev ul_interrupted "$US" 12345; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R4d judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "R4d: trailing interrupted event from a stale session reported, live session judged PASS"
else r_bad "R4d: stale interrupted event fabricated a failure (rc=$JRC)"; fi

# ---- R5: absent evidence is MISSING, not a measured zero ---------------
nbrun -file "$WORK/absent.jsonl" -offset 0
say "R5 nodebytes said: $NOUT (exit=$NRC)"
if [ "$NOUT" = "MISSING" ] && [ "$NRC" = "1" ]; then
  r_ok "R5: absent metrics file reported MISSING with exit 1 (distinct from a measured zero)"
else
  r_bad "R5: absent metrics file still reported as numbers ($NOUT, rc=$NRC)"
fi
w1="$WORK/r5-w1.jsonl"; absent="$WORK/r5-absent.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$absent" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R5b judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "4" ]; then r_ok "R5b: judge reports an absent worker file as MISSING (never a zero)"
else r_bad "R5b: judge did not report MISSING for the absent worker (rc=$JRC)"; fi
: > "$WORK/empty.jsonl"
nbrun -file "$WORK/empty.jsonl" -offset 0
if [ "$NOUT" = "0 0 0 0 0 0 0" ] && [ "$NRC" = "0" ]; then
  r_ok "R5c: an existing empty metrics file stays a MEASURED zero (not MISSING)"
else
  r_bad "R5c: measured zero misreported ($NOUT, rc=$NRC)"
fi

# ---- R6: two single-host sessions never merge into a distribution ------
w1="$WORK/r6-w1.jsonl"; w2="$WORK/r6-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UB" 2000001; ev ul_done "$UB" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R6 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R6: per-UUID judging rejects two single-host sessions (worker totals looked distributed)"
else r_bad "R6: single-host sessions merged into a pass (rc=$JRC)"; fi

# ---- R7: unattributed payload (dl_done with empty uuid) blocks judgment -
w1="$WORK/r7-w1.jsonl"; w2="$WORK/r7-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; ev dl_done "" 999999; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R7 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "R7: payload with an empty uuid is unattributed — judgment blocked (NOT_VERIFIED)"
else r_bad "R7: unattributed payload summed into a verdict (rc=$JRC)"; fi

# ---- R8: corrupted lines and offset-beyond-EOF are integrity violations -
w1="$WORK/r8-w1.jsonl"; w2="$WORK/r8-w2.jsonl"
{ ev dl_done "$UA" 2000001
  printf '{"ts":"2026-12-16T","event":"dl_do\n'
  ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R8 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "R8: corrupted metrics line -> NOT_VERIFIED with file+offset, never a silent zero"
else r_bad "R8: corrupted line silently zeroed (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1,offset=999999" -client-dl 2000001 -client-ul 2000001 -client-exit 0 -client-persisted-raw false
say "R8b judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "R8b: start offset beyond EOF -> NOT_VERIFIED (gap reported)"
else r_bad "R8b: offset beyond EOF silently ignored (rc=$JRC)"; fi

# ---- R9: invalid byte values are never aggregated ----------------------
for r9_case in "negative:-1" "absurd:18014398509481984"; do
  r9_name="${r9_case%%:*}"; r9_bytes="${r9_case#*:}"
  w1="$WORK/r9-$r9_name.jsonl"
  { ev dl_done "$UA" 2000001; ev dl_done "$UA" "$r9_bytes"; } > "$w1"
  jrun -worker "id=w1,file=$w1" -client-dl 2000001 -client-ul 2000001 -client-exit 0 -client-persisted-raw false
  say "R9 ($r9_name bytes) judge said: $JOUT (exit=$JRC)"
  if [ "$JRC" = "2" ]; then r_ok "R9: $r9_name bytes -> NOT_VERIFIED, the offending line never aggregated"
  else r_bad "R9: $r9_name bytes accepted (rc=$JRC)"; fi
done

# ---- R10: withdraw rules (F1 withdrawal) -------------------------------
# conn_open after the withdraw offset is a NEW FLOW -> FAILED.
w1="$WORK/r10-w1.jsonl"; w3="$WORK/r10-w3.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w3"
w2="$WORK/r10-newflow-w2.jsonl"
{ conn_open; } > "$w2"
r10_withdraw="$(stat -c %s "$w2" 2>/dev/null)"   # withdraw point: after the first conn_open
{ conn_open; } >> "$w2"                          # this one is POST-withdraw
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2,offset=0,withdraw=$r10_withdraw" -worker "id=w3,file=$w3" \
  -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R10 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R10: conn_open after the withdraw offset is a NEW FLOW -> FAILED"
else r_bad "R10: post-withdraw conn_open not a violation (rc=$JRC)"; fi
# drain bytes after withdraw on a pre-withdraw session are NOT failed for
# drain alone: W1+W2 both directions pre-withdraw, W2 drains one download
# post-withdraw, client success -> PASS (drain reported separately).
w2="$WORK/r10-drain-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
r10_drain_off="$(stat -c %s "$w2" 2>/dev/null)"   # withdraw point: after w2's pre-withdraw service
{ ev dl_done "$UA" 500000; } >> "$w2"             # post-withdraw DRAIN on the pre-active session
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2,offset=0,withdraw=$r10_drain_off" \
  -client-dl 4500002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R10b judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "R10b: drain after withdraw on a pre-withdraw session is reported, not failed (PASS)"
else r_bad "R10b: drain alone failed the attempt (rc=$JRC)"; fi
# R10c (V33 Phase 1, run 50393120119 forensics): a post-withdraw conn_open
# with a BACKDATED timestamp (clock skew / late event) stays a violation —
# the withdraw OFFSET is the classification authority, never the wall
# clock, and no IP/source whitelist excludes it (the real F1 event's
# source was a swarm peer, 10.99.3.2, not the client).
w2="$WORK/r10c-w2.jsonl"
{ conn_open; } > "$w2"
r10c_withdraw="$(stat -c %s "$w2" 2>/dev/null)"
printf '{"ts":"2026-12-16T11:00:00Z","event":"conn_open","ip":"10.99.3.2","port":52728}\n' >> "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2,offset=0,withdraw=$r10c_withdraw" -worker "id=w3,file=$w3" \
  -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R10c judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R10c: backdated (clock-skewed) post-withdraw conn_open stays a NEW FLOW -> FAILED"
else r_bad "R10c: a backdated timestamp evaded the withdraw window (rc=$JRC)"; fi

# ---- R11: every session in the window is judged; any violation fails ---
w1="$WORK/r11-w1.jsonl"; w2="$WORK/r11-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; ev dl_done "$UB" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 6000003 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "R11 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "1" ]; then r_ok "R11: session B's violation (1 DL host) fails the client-successful attempt — every session judged"
else r_bad "R11: one violating session escaped judgment (rc=$JRC)"; fi

# ---- V27 (audit 2026-12-17 §2.2): judge-CLI mandatory fields --------------
# The pre-V27 CLI had zero-value defaults on MANDATORY client fields: an
# unsupplied -client-exit read as "client success" and an unsupplied
# persisted read as a verified "false". Both counterexamples must now block.
w1="$WORK/v27-w1.jsonl"; w2="$WORK/v27-w2.jsonl"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w2"
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002
say "V27-P1 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "3" ]; then r_ok "V27-P1: -client-exit is MANDATORY (no zero-value default on client success)"
else r_bad "V27-P1: missing -client-exit silently defaulted (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0
say "V27-P2 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ]; then r_ok "V27-P2: an unsupplied persisted value is UNKNOWN (NOT_VERIFIED), never false"
else r_bad "V27-P2: unsupplied persisted defaulted to false (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw true
say "V27-P3 judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "2" ] && printf '%s' "$JOUT" | grep -q "PUBLISHING"; then
  r_ok "V27-P3: persisted=true (PUBLISHING run) blocked at NOT_VERIFIED with the retry-halt reason"
else r_bad "V27-P3: publishing run accepted or mis-reasoned (rc=$JRC)"; fi
jrun -worker "id=w1,file=$w1" -worker "id=w2,file=$w2" -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "V27-P3b judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "V27-P3b: explicit persisted=false still PASSes a clean window"
else r_bad "V27-P3b: explicit false rejected (rc=$JRC)"; fi

# ---- V27 (§2.2): persisted_typed — raw JSON read once, type validated ----
# BEFORE any conversion: the JSON BOOLEAN false and the JSON STRING "False"
# both printed "False" through the old cli_field repr chain.
pt() { printf '%s' "$2" > "$WORK/pt-$1.json"; }
pt bool_false '{"result":{"persisted":false}}'
pt str_false  '{"result":{"persisted":"False"}}'
pt bool_true  '{"result":{"persisted":true}}'
pt absent     '{"result":{"id":"x"}}'
pt broken     '{"result":'
ptv() { python3 "$HERE/persisted_typed.py" "$WORK/pt-$1.json"; }
if [ "$(ptv bool_false)" = "false" ]; then r_ok "V27-T1: boolean false -> false (verified non-publishing)"; else r_bad "V27-T1: boolean false misclassified ($(ptv bool_false))"; fi
if [ "$(ptv str_false)" = "invalid:str" ]; then r_ok "V27-T2: the STRING \"False\" is a wrong type (invalid:str), never false"; else r_bad "V27-T2: string \"False\" collapsed into false ($(ptv str_false))"; fi
if [ "$(ptv bool_true)" = "true" ]; then r_ok "V27-T3: boolean true -> true (a PUBLISHING run)"; else r_bad "V27-T3: boolean true misclassified ($(ptv bool_true))"; fi
if [ "$(ptv absent)" = "missing" ]; then r_ok "V27-T4: absent persisted -> missing (unknown, not false)"; else r_bad "V27-T4: absent misclassified ($(ptv absent))"; fi
if [ "$(ptv broken)" = "missing" ]; then r_ok "V27-T5: unparseable client report -> missing"; else r_bad "V27-T5: unparseable report misclassified ($(ptv broken))"; fi

# ---- V27 (§2.2): the all-attempts scanner (eval_attempts.py) -------------
# The four audit counterexamples against the REAL scanner (fixtures shaped
# like the judge evidence; the scanner reads Verdict/Client only).
ev27="$WORK/eval27"; rm -rf "$ev27"; mkdir -p "$ev27"
ev27_judge() { # $1=phase $2=idx $3=verdict $4=exit $5=persisted(json)
  printf '{"Verdict":"%s","Integrity":{},"Sessions":[],"AttrDL":0,"AttrUL":0,"Client":{"ResultID":"r","DLBytes":1,"ULBytes":1,"ExitCode":%s,"Persisted":%s,"PersistedMissing":false,"PersistedInvalid":""},"Reasons":[]}' \
    "$3" "$4" "$5" > "$ev27/$1-attempt-$2.json"
}
ev27_inv() { # $1=phase $2=idx $3=kind
  printf '{"kind":"%s","phase":"%s","attempt":%s,"session":"s%s","offsets":{"w1":0,"w2":0,"w3":0},"cmd":"test","t_utc":"2026-12-17T00:00:00Z","t_mono":1.0}\n' \
    "$3" "$1" "$2" "$2" >> "$ev27/$1.inventory.jsonl"
}
# S1 positive control: one attempt, PASS, exit 0, explicit false
ev27_judge s1 1 PASS 0 false
ev27_inv s1 1 open; ev27_inv s1 1 close
ev27_scan="$(python3 "$HERE/eval_attempts.py" "$ev27" s1 2>/dev/null)"
say "V27-S1 scanner said: $ev27_scan"
if [ "$ev27_scan" = "attempts=1 ever_pass=1 violations=0" ]; then r_ok "V27-S1: compliant phase -> 0 violations (positive control)"
else r_bad "V27-S1: positive control broken ($ev27_scan)"; fi
# S2 (audit row 2): attempt-1 crashed before evidence, only attempt-2 PASS
rm -rf "$ev27"; mkdir -p "$ev27"
ev27_inv s2 1 open; ev27_inv s2 2 open; ev27_inv s2 2 close
ev27_judge s2 2 PASS 0 false
ev27_scan="$(python3 "$HERE/eval_attempts.py" "$ev27" s2 2>/dev/null)"
say "V27-S2 scanner said: $ev27_scan"
if printf '%s' "$ev27_scan" | grep -q 'violations=[1-9]'; then
  r_ok "V27-S2: crashed attempt-1 (inventory open, no judge evidence) stays a violation"
else r_bad "V27-S2: missing attempt evidence shrank the count ($ev27_scan)"; fi
# S3 (audit row 3): FAILED without Client.ExitCode, then PASS
rm -rf "$ev27"; mkdir -p "$ev27"
printf '{"Verdict":"FAILED","Integrity":{},"Sessions":[],"AttrDL":0,"AttrUL":0,"Client":{"ResultID":"r"},"Reasons":[]}' > "$ev27/s3-attempt-1.json"
ev27_judge s3 2 PASS 0 false
ev27_inv s3 1 open; ev27_inv s3 1 close
ev27_inv s3 2 open; ev27_inv s3 2 close
ev27_scan="$(python3 "$HERE/eval_attempts.py" "$ev27" s3 2>/dev/null)"
say "V27-S3 scanner said: $ev27_scan"
if printf '%s' "$ev27_scan" | grep -q 'violations=[1-9]'; then
  r_ok "V27-S3: a FAILED attempt without Client.ExitCode is a schema violation (never a zero default)"
else r_bad "V27-S3: missing ExitCode skipped ($ev27_scan)"; fi
# S4 (audit row 4): PASS exit 0 persisted=true, then a valid PASS (retry
# after publication)
rm -rf "$ev27"; mkdir -p "$ev27"
ev27_judge s4 1 PASS 0 true
ev27_judge s4 2 PASS 0 false
ev27_inv s4 1 open; ev27_inv s4 1 close
ev27_inv s4 2 open; ev27_inv s4 2 close
ev27_scan="$(python3 "$HERE/eval_attempts.py" "$ev27" s4 2>/dev/null)"
ev27_viol="$(printf '%s' "$ev27_scan" | grep -o 'violations=[0-9]*' | cut -d= -f2)"
say "V27-S4 scanner said: $ev27_scan"
if [ "${ev27_viol:-0}" -ge 2 ]; then
  r_ok "V27-S4: publishing attempt (2 violations: PUBLISHING + retry-after-publication)"
else r_bad "V27-S4: publishing/retry counterexample accepted ($ev27_scan)"; fi
# S5: judge evidence WITHOUT an inventory record (fabricated/untracked)
rm -rf "$ev27"; mkdir -p "$ev27"
ev27_judge s5 1 PASS 0 false
ev27_scan="$(python3 "$HERE/eval_attempts.py" "$ev27" s5 2>/dev/null)"
say "V27-S5 scanner said: $ev27_scan"
if printf '%s' "$ev27_scan" | grep -q 'violations=[1-9]'; then
  r_ok "V27-S5: judge evidence without an inventory record is a violation"
else r_bad "V27-S5: untracked evidence accepted ($ev27_scan)"; fi

# ---- V27-continuation (F04): guard/gate events stay classified -----------
# The data plane's full emit set must stay classified (metrics.go invariant):
# serving_gate (F02) and distribution_guard (F04) are CONTROL events — their
# presence in a judged window is evidence, never an R9 unknown-event
# integrity violation. A clean 2-host both-direction session with BOTH
# control events present must still PASS.
w1="$WORK/v27g-w1.jsonl"; w3="$WORK/v27g-w3.jsonl"
{ conn_open
  ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001
  printf '{"ts":"2026-12-17T12:00:00Z","event":"serving_gate","ip":"10.99.0.2","reason":"no-lease"}\n'
  printf '{"ts":"2026-12-17T12:00:00Z","event":"distribution_guard","uuid":"%s","reason":"concentrated-dl","local_dl":4096,"peer_dl":0,"peers":2,"announced_peers":2,"connections":2}\n' "$UA"
} > "$w1"
{ ev dl_done "$UA" 2000001; ev ul_done "$UA" 2000001; } > "$w3"
jrun -worker "id=w1,file=$w1" -worker "id=w3,file=$w3" \
  -client-dl 4000002 -client-ul 4000002 -client-exit 0 -client-persisted-raw false
say "V27-G judge said: $JOUT (exit=$JRC)"
if [ "$JRC" = "0" ]; then r_ok "V27-G: distribution_guard + serving_gate are classified control events (PASS unchanged)"
else r_bad "V27-G: control events broke the judgment (rc=$JRC)"; fi

# ---- verdict -------------------------------------------------------------
echo
if [ "$reg_fail" = "0" ]; then
  echo "R15 EVALUATOR-INTEGRITY REGRESSION: ALL COUNTEREXAMPLE REJECTIONS HOLD"
  exit 0
fi
echo "R15 EVALUATOR-INTEGRITY REGRESSION: FAILURES PRESENT"
exit 1
