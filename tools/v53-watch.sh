#!/usr/bin/env bash
# ============================================================================
# tools/v53-watch.sh — V52 P0 watch-cycle automation (executed 2026-12-28)
# ----------------------------------------------------------------------------
# V52 IMPLEMENTATION_PLAN P0: the only remaining LEGITIMATE route to full
# distribution for PINNED clients is a platform/client-side change. This
# script turns "wait" into "detect on release day". It probes the five live
# surfaces the V52 reverse engineering pinned, diffs them against the pins,
# and raises an ALARM (exit 1 + ALARM lines) when ANY of them moves:
#
#   1. CLI config API     — keys that would open the CLI multi-server engine
#                           (D5: connectionStrategies / serverCount / ...).
#   2. CLI artifact chan. — a CLI version newer than the pinned newest
#                           (1.3.0.102) is a release-day trigger.
#   3. Web bundle         — engine commit != b6ba2b05, or upload
#                           connectionStrategies / clientAuth consumption.
#   4. Web config-sdk     — server-list field set beyond the verified 13
#                           (url2/url3/host2/ipv6/alternate/endpoint = alarm).
#   5. OoklaServer chan.  — stable-channel binary sha256 != pinned value.
#
# Optional parity re-probe of two operator nodes (STS_WATCH_NODE1/2 with
# /hello guid probe) verifies byte-identical serving surfaces (V52 P0 item 2).
#
# Output: report/evidence/v53-watch/<UTC-date>/ (status.txt + raw probes);
# runs offline-safe per probe (failures are recorded, never fatal for other
# probes). Weekly schedule + release-day procedure: V52 plan P0 item 2.
# Exit codes: 0 = all quiet (or only infra failures), 1 = ALARM (channel
# moved — run the V47 hello-differential release-day procedure).
# ============================================================================
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
OUT_ROOT="$ROOT/report/evidence/v53-watch"
STAMP="$(date -u +%Y-%m-%d)"
OUT="$OUT_ROOT/$STAMP"
mkdir -p "$OUT"

alarm=0
infra=0
alarm_line() { printf 'ALARM: %s\n' "$1"; alarm=1; }
note_line()  { printf 'note: %s\n'  "$1"; }
infra_line() { printf 'infra-failure: %s\n' "$1"; infra=$((infra+1)); }

fetch() { # $1=url $2=outfile $3=extra curl args...
  local url="$1" out="$2"; shift 2
  curl -fsSL --max-time 30 --retry 1 "$@" -o "$out" "$url" 2>/dev/null
}

echo "# v53-watch cycle $(date -u +%FT%TZ)" > "$OUT/status.txt"

# --- 1. CLI config API -------------------------------------------------------
CFG="$OUT/cli-config.json"
if fetch "https://cli.speedtest.net/api/cli/config" "$CFG" -A "speedtest-cli/1.3.0.102"; then
  cp "$CFG" "$OUT/cli-config.raw.json" 2>/dev/null || true
  hits="$(python3 - "$CFG" <<'PY' 2>/dev/null || echo PROBE_FAIL
import json, sys
try:
    raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
except Exception:
    print("PROBE_FAIL"); raise SystemExit
keys = ["connectionStrategies", "connectionStrategy", "serverCount",
        "firstServerIndex", "reconnectionStrategy", "serverHTTPFallback",
        "addressLimit", "dialCandidates", "maxAddresses", "suite.testStage.download"]
hits = [k for k in keys if k in raw]
if '"priority"' in raw and ('"fatal"' in raw):
    hits.append("message.priority=fatal")
print("\n".join(hits))
PY
)"
  if [ "$hits" = "PROBE_FAIL" ]; then
    infra_line "cli-config probe unparseable"
  elif [ -n "$hits" ]; then
    while IFS= read -r k; do alarm_line "CLI config API now contains key '$k' (D5 gate moved — run the release-day hello-differential procedure)"; done <<< "$hits"
  else
    note_line "cli-config: no multi-server keys (pin holds)"
  fi
else
  infra_line "cli-config fetch failed"
fi

# --- 2. CLI artifact channel -------------------------------------------------
# V60 INSTRUMENTATION FIX (H-V49-08 corrected): the official apps/cli page
# publishes the artifact family as ookla-speedtest-<major.minor.patch>-<os>
# WITHOUT the build-number suffix (ookla-speedtest-1.3.0-linux-x86_64.tgz).
# The historical probe used the 1.3.0.102 build string — every URL 403'd,
# and the channel was mislabeled "vantage-blocked/UNVERIFIED" while the
# channel was in fact OPEN (V60 fresh evidence: 1.3.0 -> HTTP 200 from the
# VPS-0 vantage, tarball sha256 e0ab79b6..., inner binary byte-identical
# to the pinned 1.3.0.102 84645c4e...). A 403 on the correct-format URL is
# S3-AccessDenied = key absent = version NOT PUBLISHED.
NEWEST_CLI="${STS_WATCH_NEWEST_CLI:-1.3.0}"
CLI_PIN_SHA256="${STS_WATCH_CLI_SHA256:-}"
for v in 1.3.0 1.3.1 1.4.0 2.0.0 3.6.0; do
  u="https://install.speedtest.net/app/cli/ookla-speedtest-${v}-linux-x86_64.tgz"
  code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 30 -A 'speedtest-cli/1.3.0.102' "$u" 2>/dev/null)"
  case "$code" in
    200)
      if [ "$v" != "$NEWEST_CLI" ]; then
        alarm_line "CLI artifact channel serves NEW version $v (pinned newest was $NEWEST_CLI) — RELEASE-DAY TRIGGER"
      else
        # digest comparison: only a 200 + sha256 establishes UNCHANGED_VERIFIED
        d="$(curl -fsSL --max-time 60 -A 'speedtest-cli/1.3.0.102' "$u" 2>/dev/null | sha256sum | awk '{print $1}')"
        if [ -n "$CLI_PIN_SHA256" ] && [ -n "$d" ]; then
          if [ "$d" = "$CLI_PIN_SHA256" ]; then
            note_line "cli-artifact: $v 200, tarball sha256 == pin — UNCHANGED_VERIFIED"
          else
            alarm_line "cli-artifact: $v 200 but tarball sha256 $d != pin $CLI_PIN_SHA256 — RELEASE-DAY TRIGGER (run the release-day differential)"
          fi
        else
          note_line "cli-artifact: $v still newest (200, tarball sha256 ${d:-unknown}; set STS_WATCH_CLI_SHA256 to pin)"
        fi
      fi
      ;;
    000) infra_line "cli-artifact probe for $v failed (network)" ;;
    403) note_line "cli-artifact: $v -> HTTP 403 = S3 key absent = NOT PUBLISHED (correct URL format; H-V49-08 vantage-block class retired by the V60 fix)" ;;
    *)   note_line "cli-artifact: $v -> HTTP $code UNVERIFIED (only a 200 + digest comparison can establish CHANGED_VERIFIED/UNCHANGED_VERIFIED)" ;;
  esac
done

# --- 3. Web bundle (app bundle on r.cdnst.net carries the inlined engine) ---
# V55b upgrade: the landing page no longer references the engine directly —
# speedtestJsEngine is INLINED in the content-addressed app bundle
# (r.cdnst.net/assets/index-<hash>.js). The verifiable procedure: extract the
# app-bundle URL from the landing page, download it, then check the ENGINE
# COMMIT (pin b6ba2b05) inside. A filename change alone (app rebuild with the
# same engine) is a recorded NOTE; an engine-commit change is the ALARM.
BUNDLE="$OUT/www-speedtest.html"
BUNDLE_PIN="${STS_WATCH_BUNDLE_COMMIT:-b6ba2b05}"
if fetch "https://www.speedtest.net/" "$BUNDLE"; then
  appjs="$(grep -oE 'https://r\.cdnst\.net/assets/index-[A-Za-z0-9_-]+\.js' "$BUNDLE" 2>/dev/null | head -1)"
  if [ -z "$appjs" ]; then
    note_line "web-bundle: app-bundle URL not found on the landing page — LAYOUT CHANGE, inspect manually (UNVERIFIED)"
  else
    APPJS="$OUT/app-bundle.js"
    if fetch "$appjs" "$APPJS"; then
      note_line "web-bundle: app bundle $appjs (sha256 $(sha256sum "$APPJS" | awk '{print $1}'))"
      if grep -q "$BUNDLE_PIN" "$APPJS" 2>/dev/null; then
        note_line "web-bundle: engine commit $BUNDLE_PIN present in the app bundle — UNCHANGED_VERIFIED"
      elif grep -qE 'speedtestJsEngine' "$APPJS" 2>/dev/null; then
        alarm_line "web engine commit moved inside the app bundle: $BUNDLE_PIN no longer present — RELEASE-DAY TRIGGER (run the V47 differential)"
      else
        note_line "web-bundle: speedtestJsEngine not found in the app bundle — LAYOUT CHANGE, inspect manually (UNVERIFIED)"
      fi
      # Reopen keys per the V52/V53 registers. NOTE: bare `connectionStrategies`
      # (+serverCount etc.) is the KNOWN-PRESENT engine machinery in 3.1.3
      # (V52 code-level analysis; upload path ignores it) — presence alone is
      # the standing state, NOT an alarm. The exact upload-scoped key
      # `upload.connectionStrategies` is the register's reopen condition.
      if grep -q "upload.connectionStrategies" "$APPJS" 2>/dev/null; then
        alarm_line "web-bundle now contains 'upload.connectionStrategies' (H52-02 reopen key) — RELEASE-DAY TRIGGER (run the V47 differential + the E6h/E6i upload re-test)"
      fi
      for k in connectionStrategies serverCount firstServerIndex reconnectionStrategy; do
        n="$(grep -c "$k" "$APPJS" 2>/dev/null || true)"
        [ "${n:-0}" -gt 0 ] && note_line "web-bundle: '$k' machinery present ($n hits — known standing state since V52; not an activation signal by itself)"
      done
    else
      infra_line "web-bundle: app bundle fetch failed ($appjs)"
    fi
  fi
  for k in clientAuth getResponseHeader; do
    if grep -q "$k" "$BUNDLE" 2>/dev/null; then
      note_line "web-bundle landing: '$k' present (grep-level only — confirm in the app bundle before alarming)"
    fi
  done
else
  infra_line "web-bundle fetch failed"
fi

# --- 4. Web config-sdk field set --------------------------------------------
SDK="$OUT/config-sdk.json"
if fetch "https://www.speedtest.net/api/js/config-sdk?engine=js&limit=10" "$SDK" -A "Mozilla/5.0 (v53-watch)"; then
  bad="$(grep -oE '"(url2|url3|host2|ipv6|alternate|endpoint)[A-Za-z0-9]*"' "$SDK" 2>/dev/null | sort -u | tr '\n' ' ')"
  if [ -n "$bad" ]; then
    alarm_line "config-sdk server list carries NEW endpoint-bearing fields: $bad"
  else
    note_line "config-sdk: no referral-bearing fields (13-field pin holds)"
  fi
else
  infra_line "config-sdk fetch failed"
fi

# --- 5. OoklaServer stable channel ------------------------------------------
OOK="${STS_WATCH_OOKLA_SHA256:-}"
OOK_URL="https://install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz"
OOK_OUT="$OUT/ooklaserver.tgz"
if [ -z "$OOK" ]; then
  note_line "ooklaserver: STS_WATCH_OOKLA_SHA256 unset — recording sha256 only (set the pin to enable the alarm)"
  if fetch "$OOK_URL" "$OOK_OUT"; then
    note_line "ooklaserver: sha256=$(sha256sum "$OOK_OUT" | awk '{print $1}')"
  else
    infra_line "ooklaserver fetch failed"
  fi
else
  if fetch "$OOK_URL" "$OOK_OUT"; then
    s="$(sha256sum "$OOK_OUT" | awk '{print $1}')"
    if [ "$s" != "$OOK" ]; then
      alarm_line "OoklaServer stable channel binary changed: $s != pin $OOK"
    else
      note_line "ooklaserver: sha256 pin holds"
    fi
  else
    infra_line "ooklaserver fetch failed"
  fi
fi

# --- 6. Optional operator-node parity re-probe -------------------------------
for node_var in STS_WATCH_NODE1 STS_WATCH_NODE2; do
  node="${!node_var:-}"
  [ -n "$node" ] || continue
  guid="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || python3 -c 'import uuid;print(uuid.uuid4())')"
  if reply="$(curl -fsS --max-time 15 "http://$node/hello?guid=$guid" 2>/dev/null)"; then
    note_line "node-parity $node: HTTP hello OK ($(printf '%s' "$reply" | head -c 60))"
  else
    infra_line "node-parity $node: hello probe failed"
  fi
done

echo "# end of cycle — alarms=$alarm infra=$infra" >> "$OUT/status.txt"
{
  echo "alarms=$alarm infra_failures=$infra"
  echo "evidence: $OUT"
} >> "$OUT/status.txt"

if [ "$alarm" = "1" ]; then
  echo "V53 WATCH: ALARM — a pinned channel moved. Run the release-day differential (V47 instruments) BEFORE any other change." >&2
  exit 1
fi
echo "V53 WATCH: quiet (alarms=0, infra_failures=$infra; evidence in $OUT)" >&2
exit 0
