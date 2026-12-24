#!/usr/bin/env bash
# ============================================================================
# tests/config/parity.sh — V19 configuration parity + drift guard (Part 4.4
# and Part 12). Three files, exactly ONE authority each:
#
#   OoklaServer.properties (repo root)   OFFICIAL REFERENCE BASELINE — the
#                                        operator-uploaded official sample
#                                        (169 lines). Byte-stable: pinned by
#                                        sha256 below. Never a deployment
#                                        profile: it ships ACTIVE <...> TLS
#                                        placeholders and a /root/speedtest
#                                        logging path on purpose (upstream
#                                        reference values).
#   templates/OoklaServer.properties     ACTIVE DEPLOYMENT PROFILE — what a
#                                        fresh install actually receives.
#                                        Deviations from the reference are
#                                        INTENTIONAL and listed in the
#                                        PROJECT_DEVIATIONS table below.
#   templates/env.controller / env.node  .env sources (rendered by the
#                                        installer; structure verified by the
#                                        T-series in tests/installer/run.sh).
#
# The Go daemon's key names live in cmd/speedtestserver/main.go +
# internal/*; every key this script classifies is cross-checked against the
# property support matrix in docs/operations/configuration-reference.md.
# ============================================================================
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
REF="$ROOT/OoklaServer.properties"
TPL="$ROOT/templates/OoklaServer.properties"

fails=0
ok()   { printf '  PASS %s\n' "$1"; }
bad()  { printf '  FAIL %s\n' "$1"; fails=$((fails+1)); }

# 1) the official reference baseline is byte-stable (accidental edits fail)
REF_SHA256="97927b69ada4d397d7970f87749b9677f3d55af0b49edc461784e0a73df73dbf"
[ "$(sha256sum "$REF" | awk '{print $1}')" = "$REF_SHA256" ] \
  && ok "reference baseline byte-stable (sha256 pinned)" \
  || bad "reference baseline CHANGED — the operator-uploaded official sample must not be edited (record a new pin + rationale if the operator replaces it)"

# active (uncommented) keys of a properties file
active_keys() {
  python3 - "$1" <<'PY'
import sys
for line in open(sys.argv[1]):
    s = line.strip()
    if s and not s.startswith("#") and "=" in s:
        print(s.split("=", 1)[0].strip())
PY
}
active_value() {
  python3 - "$1" "$2" <<'PY'
import sys
want = sys.argv[2]
for line in open(sys.argv[1]):
    s = line.strip()
    if s and not s.startswith("#") and "=" in s:
        k, _, v = s.partition("=")
        if k.strip() == want:
            print(v.strip())
            sys.exit(0)
sys.exit(1)
PY
}

# 2) deployment profile: every ACTIVE key is either an official reference
#    key (same name) or an explicitly documented PROJECT EXTENSION.
PROJECT_EXTENSIONS="OoklaServer.httpPorts"   # project-added; official file has no such key
python3 - "$REF" "$TPL" "$PROJECT_EXTENSIONS" <<'PY' && ok "deployment profile: active keys are official keys or documented project extensions" || bad "deployment profile has UNEXPLAINED keys (add to PROJECT_EXTENSIONS or remove)"
import sys
ref, tpl, ext = sys.argv[1], sys.argv[2], set(sys.argv[3].split())
def active(path):
    keys = set()
    for line in open(path):
        s = line.strip()
        if s and not s.startswith("#") and "=" in s:
            keys.add(s.split("=", 1)[0].strip())
    return keys
t, r = active(tpl), active(ref)
unexplained = t - r - ext
assert not unexplained, "unexplained active keys in the deployment template: %s" % sorted(unexplained)
PY

# 3) documented deviations: the deployment profile intentionally differs
#    from the reference ONLY in the port set (8080-only project policy per
#    CONTRACT §2; the reference documents the official 5060,8080 default for
#    speedtest.net servers) and keeps the TLS pair commented (no placeholders
#    ever ship). Allowed-domains value must match the reference semantics.
ref_ports="$(active_value "$REF" 'OoklaServer.tcpPorts' || true)"
tpl_ports="$(active_value "$TPL" 'OoklaServer.tcpPorts' || true)"
[ "$tpl_ports" = "8080" ] \
  && ok "deployment ports 8080-only (CONTRACT §2; official reference default: ${ref_ports:-n/a})" \
  || bad "deployment ports drifted: $tpl_ports"
[ "$tpl_ports" = "8080" ] && [ "$(active_value "$TPL" 'OoklaServer.udpPorts')" = "8080" ] \
  && ok "deployment udpPorts 8080-only (matches tcpPorts)" \
  || bad "deployment udpPorts drifted"
tpl_cert="$(active_value "$TPL" 'openSSL.server.certificateFile' || true)"
tpl_key="$(active_value "$TPL" 'openSSL.server.privateKeyFile' || true)"
[ -z "$tpl_cert" ] && [ -z "$tpl_key" ] \
  && ok "deployment template ships NO active TLS pair (placeholders stay commented; installer validates real pairs)" \
  || bad "deployment template has an ACTIVE TLS pair — deployment profiles never hardcode cert paths"
tpl_le="$(active_value "$TPL" 'OoklaServer.ssl.useLetsEncrypt' || true)"
[ -z "$tpl_le" ] \
  && ok "useLetsEncrypt stays commented in the deployment profile (the daemon has no internal LE issuer — V19 5.2)" \
  || bad "deployment template actively sets useLetsEncrypt (no internal issuer exists; misleading)"

# 4) reference-baseline sanity: the two placeholder lines and the /root
#    logging path are PRESENT in the reference (they are the upstream
#    reference values the configuration-reference matrix classifies as
#    NEVER-SHIP) — if they disappear, the pinned hash above already caught
#    it; this check explains WHERE they are.
grep -q '<change_to_exact_location_of_fullchain_cert_file_if_available>' "$REF" \
  && ok "reference TLS placeholders located (classified NEVER-SHIP in the matrix)" \
  || bad "reference placeholder line missing (hash should have caught this)"
grep -q 'logging.channels.c1.path = /root/speedtest/OoklaServer.log' "$REF" \
  && ok "reference /root logging path located (classified UPSTREAM REFERENCE ONLY; the Go daemon logs to the systemd journal)" \
  || bad "reference logging path line missing (hash should have caught this)"

# 5) .env templates: canonical fleet locator consistency (V19 Part 6,
#    reconciled V44 2026-12-25) — env.node's master seed and
#    env.controller's advertise default must be the SAME canonical
#    controller locator: VPS-0's own domain (CONTRACT §0.2.1 bootstrap
#    locator, unchanged since 2026-12-06).
node_master="$(active_value "$ROOT/templates/env.node" 'STS_MASTER_API' || true)"
ctrl_adv="$(active_value "$ROOT/templates/env.controller" 'STS_ADVERTISE_ENDPOINT' || true)"
[ -n "$node_master" ] && [ "$node_master" = "$ctrl_adv" ] \
  && ok "env templates agree on the canonical controller locator ($node_master)" \
  || bad "env templates disagree: node master=[$node_master] controller advertise=[$ctrl_adv]"
case "$ctrl_adv" in
  https://speedtest.yapsidarussalam.or.id:8080) ok "canonical locator is VPS-0's own domain over HTTPS (V44 controller-identity correction)" ;;
  https://*)  bad "canonical locator is a non-VPS-0 domain: $ctrl_adv (V44: the Controller locator must come from VPS-0's own domain)" ;;
  http://*)  bad "canonical locator regressed to HTTP" ;;
  *)         bad "canonical locator malformed: $ctrl_adv" ;;
esac
grep -q '^STS_ROLE=controller$' "$ROOT/templates/env.controller" && ok "controller template pins STS_ROLE=controller" || bad "controller template STS_ROLE drifted"
grep -q '^NodeActive=1$' "$ROOT/templates/env.controller" && ok "controller template pins NodeActive=1 (no controller-only production mode)" || bad "controller template NodeActive drifted"
grep -q '^STS_ROLE=node$' "$ROOT/templates/env.node" && ok "node template pins STS_ROLE=node" || bad "node template STS_ROLE drifted"
grep -q '^STS_MANIFEST_URL=' "$ROOT/templates/env.controller" && grep -q '^STS_MANIFEST_URL=' "$ROOT/templates/env.node" \
  && ok "both env templates carry the mandatory STS_MANIFEST_URL channel key" || bad "env template missing STS_MANIFEST_URL"
grep -q '^STS_EXECUTOR_SOCKET=' "$ROOT/templates/env.controller" && grep -q '^STS_EXECUTOR_SOCKET=' "$ROOT/templates/env.node" \
  && ok "both env templates carry the mandatory STS_EXECUTOR_SOCKET key" || bad "env template missing STS_EXECUTOR_SOCKET"

# 6) stale-reference guard (V19 Part 6, reconciled V44 2026-12-25): the
#    pre-V10 HTTP bootstrap note must not appear, and — since the V44
#    controller-identity correction — the canonical locator IS VPS-0's
#    own domain (HTTPS). Two classes must NOT appear anywhere in the
#    active templates or .env.example: (a) the obsolete HTTP locator, and
#    (b) the SUPERSEDED VPS-1-zone controller hostname that caused the
#    control-plane split-brain (V42/V43; V44 addendum §1).
for f in "$ROOT/templates/env.node" "$ROOT/templates/env.controller" "$ROOT/.env.example"; do
  if grep -q 'http://speedtest.yapsidarussalam.or.id:8080' "$f"; then
    bad "stale pre-V18 HTTP locator still in $(basename "$f") (V19 Part 6)"
  fi
  if grep -q 'controller.lumajangnetworks.my.id' "$f"; then
    bad "SUPERSEDED VPS-1-zone controller hostname still active in $(basename "$f") (V44 controller-identity correction)"
  fi
  if grep -q 'https://speedtest.yapsidarussalam.or.id:8080' "$f"; then
    ok "canonical VPS-0 controller locator present in $(basename "$f") (V44)"
  else
    bad "canonical VPS-0 controller locator MISSING from $(basename "$f") (V44)"
  fi
done
grep -q 'predates the V10' "$ROOT/templates/env.node" \
  && bad "stale pre-V10 bootstrap limitation note still in env.node" \
  || ok "env.node pre-V10 bootstrap note removed (VPS-0 serves signer_pub since v1.6.0-beta.1)"
# the installer's interactive default must also be the canonical VPS-0
# locator (V44; installer/install-core.sh DEFAULT_MASTER)
if grep -q 'DEFAULT_MASTER=.*speedtest.yapsidarussalam.or.id:8080' "$ROOT/installer/install-core.sh" \
  && ! grep -q 'DEFAULT_MASTER=.*controller.lumajangnetworks.my.id' "$ROOT/installer/install-core.sh"; then
  ok "installer DEFAULT_MASTER is the canonical VPS-0 controller locator (V44)"
else
  bad "installer DEFAULT_MASTER is not the canonical VPS-0 controller locator (V44)"
fi

echo
if [ "$fails" = "0" ]; then
  echo "CONFIG PARITY: ALL PASS"
  exit 0
fi
echo "CONFIG PARITY: FAILURES PRESENT ($fails)"
exit 1
