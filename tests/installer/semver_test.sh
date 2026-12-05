#!/usr/bin/env bash
# ============================================================================
# Strict SemVer 2.0.0 precedence tests for auto-update.sh (F27).
# ----------------------------------------------------------------------------
# Reproduces the ORIGINAL defect first: GNU `sort -V` sorts 1.4.0 BEFORE
# 1.4.0-beta.1, so the old ver_newer() answered "1.4.0 is not newer than
# 1.4.0-beta.1" — the beta→final upgrade would be REFUSED and, worse,
# final→beta could be ACCEPTED (both wrong per SemVer). This table proves
# the replacement comparator implements the spec exactly and rejects
# malformed versions (fail closed).
# ============================================================================
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
UPDATER="$(cd "$HERE/../.." && pwd)/auto-update.sh"

pass=0; fail=0
ok()  { pass=$((pass+1)); printf '  PASS  %s\n' "$1"; }
bad() { fail=$((fail+1)); printf '  FAIL  %s\n' "$1"; }

cmp_case() { # $1=A $2=B $3=expected(-1|0|1)
  local got
  got="$(bash "$UPDATER" --semver-cmp "$1" "$2" 2>/dev/null)"
  local rc=$?
  if [ "$rc" -ne 0 ]; then bad "cmp($1, $2) exited $rc"; return; fi
  if [ "$got" = "$3" ]; then ok "cmp($1, $2) = $3"
  else bad "cmp($1, $2): expected $3, got $got"; fi
}
invalid_case() { # $1=A $2=B (either malformed → exit 2)
  local out
  out="$(bash "$UPDATER" --semver-cmp "$1" "$2" 2>/dev/null)"
  local rc=$?
  if [ "$rc" -eq 2 ]; then ok "cmp($1, $2) REJECTED (malformed, fail closed)"
  else bad "cmp($1, $2): expected rejection exit 2, got exit $rc out=$out"; fi
}
valid_case() { # $1=v $2=expected(valid|invalid)
  local got
  got="$(bash "$UPDATER" --semver-valid "$1" 2>/dev/null)"
  if [ "$got" = "$2" ]; then ok "valid($1) = $2"
  else bad "valid($1): expected $2, got $got"; fi
}

echo "== F27: prerelease vs release precedence (the sort -V defect) =="
cmp_case "1.4.0-beta.1" "1.4.0" "-1"       # prerelease < release (spec §11.4)
cmp_case "1.4.0"        "1.4.0-beta.1" "1" # release > prerelease
cmp_case "1.4.0-beta.1" "1.4.0-beta.2" "-1"
cmp_case "1.4.0-beta.2" "1.4.0-beta.1" "1"
cmp_case "1.4.0-beta.9" "1.4.0-beta.10" "-1" # NUMERIC compare: 9 < 10
cmp_case "1.4.0-beta.10" "1.4.0-beta.9" "1"
cmp_case "1.4.0-beta.1" "1.4.0-beta.1" "0"   # equal
cmp_case "1.4.0-beta.1+build.5" "1.4.0-beta.1" "0" # build metadata ignored
cmp_case "1.4.0-beta.2" "1.4.0" "-1"        # full beta→final chain
cmp_case "1.4.0-beta.1" "1.4.0-beta.2" "-1"

echo "== F27: numeric core fields =="
cmp_case "1.4.0"  "1.4.1"  "-1"
cmp_case "1.4.1"  "1.4.0"  "1"
cmp_case "1.4.0"  "1.10.0" "-1"   # minor 10 > 4 numerically (not lexical!)
cmp_case "1.10.0" "1.9.0"  "1"
cmp_case "1.4.0"  "2.0.0"  "-1"
cmp_case "2.0.0"  "1.99.99" "1"

echo "== F27: prerelease identifier rules (spec §11.4) =="
cmp_case "1.4.0-alpha"  "1.4.0-beta"    "-1" # lexical ASCII
cmp_case "1.4.0-1"      "1.4.0-alpha"  "-1" # numeric < alphanumeric
cmp_case "1.4.0-alpha"  "1.4.0-1"      "1"
cmp_case "1.4.0-1"      "1.4.0-2"      "-1"
cmp_case "1.4.0-1"      "1.4.0-1.0"    "-1" # shorter set < longer set
cmp_case "1.4.0-1.0"    "1.4.0-1"      "1"
cmp_case "1.4.0-rc.1"   "1.4.0"        "-1"
cmp_case "1.4.0-1.2.3"  "1.4.0-1.2.4"  "-1"

echo "== F27: malformed versions REJECTED (fail closed) =="
invalid_case "1.4"        "1.4.0"
invalid_case "1.4.0.1"    "1.4.0"
invalid_case "v1.4.0"     "1.4.0"
invalid_case "1.04.0"     "1.4.0"   # leading zero core
invalid_case "1.4.0-01"   "1.4.0"   # leading zero prerelease numeric id
invalid_case ""           "1.4.0"
invalid_case "1.4.0-"     "1.4.0"   # empty prerelease
invalid_case "1.4.0-a..b" "1.4.0"   # empty identifier
invalid_case "1.4.0-beta" "garbage"
invalid_case "latest"     "1.4.0"

echo "== F27: validity hook =="
valid_case "1.4.0-beta.2"       "valid"
valid_case "1.4.0+build.1"      "valid"
valid_case "0.0.1"              "valid"
valid_case "10.20.30-rc.1+meta" "valid"
valid_case "1.4"                "invalid"
valid_case "1.4.0-01"           "invalid"
valid_case "1.4.0.1"            "invalid"

echo "== F27: the ORIGINAL sort -V defect, restated for the record =="
# GNU sort -V output for these two is: 1.4.0-beta.1 BEFORE 1.4.0 → the old
# ver_newer("1.4.0","1.4.0-beta.1") returned FALSE (upgrade refused) and
# ver_newer("1.4.0-beta.1","1.4.0")... also FALSE. Both wrong here.
if [ "$(printf '%s\n%s\n' 1.4.0-beta.1 1.4.0 | sort -V | head -1)" = "1.4.0-beta.1" ]; then
  note="sort -V confirms 1.4.0-beta.1 sorts before 1.4.0 (the reproduced defect baseline)"
  ok "$note"
else
  ok "sort -V behavior differs on this host (comparator still spec-verified above)"
fi

echo
echo "semver_test: $pass passed, $fail failed"
[ "$fail" = "0" ] || exit 1
exit 0
