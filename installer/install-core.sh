#!/usr/bin/env bash
# ============================================================================
# SpeedtestServerSwarm — shared installer core (P0-B one-invocation flow,
# operator baseline SSC-DEC-2026-12-10 / tos-2026-12-10)
# ----------------------------------------------------------------------------
# Invoked by the stable entrypoints install-controller.sh / install-node.sh:
#   installer/install-core.sh <controller|node> [options] RESUME_CMD=<cmd>
#
# CHAIN OF TRUST (V6/F26 — first install and every rerun, unchanged):
#   the REVIEWED LAUNCHER pins the sha256 of THIS core for the release tag;
#   this core embeds the RELEASE TRUST ANCHOR (templates/release.pub, Ed25519
#   public half) and the pinned sha256 of the updater. Every root-executed
#   byte is verified before execution:
#     - the release BINARY must match a SIGNED per-arch manifest
#       {version,arch,sha256,url,signature} verified against the embedded
#       anchor — a tampered binary with a matching .sha256 SIDECAR no longer
#       passes (the sidecar is same-channel and was never a root of trust);
#     - the manifest version must equal the release tag version, the arch
#       must match this host, the digest must match the fetched bytes;
#     - on RERUN the installed binary is revalidated against the ROOT-OWNED
#       trusted manifest in $WORKDIR/trust/ (never the daemon-writable state
#       dir); a missing/tampered trusted manifest is re-verified against the
#       release channel and repaired, or the install fails CLOSED;
#     - the UPDATER (auto-update.sh) is sha256-pinned by this core;
#     - the trust anchor written to $WORKDIR/trust/release.pub comes from the
#       EMBEDDED value, not from the download channel.
#   Missing/malformed key, manifest or digest anywhere = fail CLOSED.
#
# P0-B ONE-INVOCATION FLOW (CONTRACT §7; supersedes the config-first/two-
# invocation legacy — CONFIG_REQUIRED, CONSENT_REQUIRED, --admin-authorized
# and NATIVE_READY_PENDING_ENROLLMENT are REMOVED from the production path):
#   1. Resolve the deterministic workspace for the role.
#   2. PRESENT the complete current ToS (tos-2026-12-10) + the mandatory
#      dedicated-host declaration BEFORE any project mutation. Obtain
#      explicit acceptance IN THIS INVOCATION: --accept-terms (the
#      affirmative response) or an interactive "ACCEPT" prompt. Decline,
#      cancel or EOF → STATUS=DECLINED: NO daemon, Agent, executor, unit,
#      state, membership or partial success remains.
#   3. EXISTING-HOST MIGRATION (--migrate-existing): VPS-0/VPS-1 carry the
#      operator-approved tos-2026-12-10 acceptance (decision SSC-DEC-2026-12-10)
#      persisted against their EXISTING durable NodeIDs without a prompt.
#   4. Dedicated-host preflight: classify listeners/services; unrelated
#      application workloads FAIL the install with a report (never an
#      automatic kill); OS/management/security/monitoring/backup agents are
#      infrastructure, not violations.
#   5. Auto-generate the MINIMUM valid configuration (fresh install); an
#      existing .env/properties is preserved byte-for-byte and validated
#      (advanced overrides may be edited AFTER a successful install).
#      The Controller always installs NodeActive=1 (production controller+
#      node; controller-only is not an installable production role).
#   6. Verify the signed release chain; trust-bootstrap the Controller
#      anchor for nodes (VERIFIED fetch; pins STS_TRUST_PUB + captures
#      network_id + admin_pub from the SIGNED discovery document).
#   7. Install: daemon unit (least-privilege) + ROOT-OWNED privileged
#      executor (unit + root-owned state + pinned administration anchor).
#   8. Same-invocation consent write (fresh: --accept-terms --network-id;
#      migration: --migrate-consent with the operator decision provenance).
#   9. Start; verify native health (HI→HELLO), executor ping, and VERIFIED
#      enrollment within the bounded wait. Success is only
#      STATUS=ENROLLED (node) or STATUS=CONTROLLER_PLUS_NODE (controller).
#      Otherwise ROLL BACK everything this invocation created.
#
# STATUS OUTPUT (single machine-readable line) + EXIT CODES:
#   STATUS=DECLINED                          exit 13 (nothing installed)
#   STATUS=CONFIG_INVALID                    exit 11
#   STATUS=INSTALL_FAILED                    exit 12 (rolled back)
#   STATUS=ENROLLED                          exit 0
#   STATUS=CONTROLLER_PLUS_NODE              exit 0
#   STATUS=UNINSTALLED                       exit 0
#
# TEST HOOKS (documented; used by tests/installer — never needed in prod):
#   STS_INSTALLER_PREFIX   relocate ALL absolute paths under this prefix
#   STS_SYSTEMCTL          systemctl binary/shim to use
#   STS_ASSET_DIR          local release asset dir (binary + .sha256 + templates)
#   STS_SKIP_USER          skip system user creation (lab)
#   STS_TOS_FILE           local complete ToS text (lab; production fetches
#                         the release-tag TERMS_OF_SERVICE.md)
#   STS_LAB_NO_ENROLL=1    LOUD LAB hatch: skip the enrollment verification
#                         gate for the F26/F27 asset-verification cases
#                         (production NEVER sets it; P0 forbids
#                         pending-unenrolled success)
#   STS_LAB_NETWORK_ID     lab network id for consent binding in no-enroll lab
#   STS_LAB_PREFLIGHT_FIXTURE  lab: a file listing fake "listening services"
#                         for the dedicated-host classifier test
# ============================================================================
set -u
set -o pipefail

ROLE_ARG="${1:-}"; shift || true
case "$ROLE_ARG" in
  controller|node) ;;
  *) printf 'usage: installer/install-core.sh <controller|node> [options]\n' >&2; exit 11 ;;
esac

RESUME_CMD="${RESUME_CMD:-}"

OPT_ACCEPT_TERMS=0
OPT_MIGRATE_EXISTING=0
OPT_UNINSTALL=0
OPT_PURGE=0
OPT_AUTO_UPDATE=0
OPT_MASTER=""
OPT_ADVERTISE=""
OPT_BIND=""
OPT_TOKEN=""
OPT_NAME=""
OPT_ADDRESS=""
OPT_CITY=""
OPT_PROVINCE=""
OPT_COUNTRY=""
OPT_EXTRA_ALLOW=""
next_value_for=""
for a in "$@"; do
  if [ -n "$next_value_for" ]; then
    case "$next_value_for" in
      master)    OPT_MASTER="$a" ;;
      advertise) OPT_ADVERTISE="$a" ;;
      bind)      OPT_BIND="$a" ;;
      token)     OPT_TOKEN="$a" ;;
      name)      OPT_NAME="$a" ;;
      address)   OPT_ADDRESS="$a" ;;
      city)      OPT_CITY="$a" ;;
      province)  OPT_PROVINCE="$a" ;;
      country)   OPT_COUNTRY="$a" ;;
      dedicated-allow) OPT_EXTRA_ALLOW="$a" ;;
    esac
    next_value_for=""
    continue
  fi
  case "$a" in
    --accept-terms)     OPT_ACCEPT_TERMS=1 ;;
    --migrate-existing) OPT_MIGRATE_EXISTING=1 ;;
    --uninstall)        OPT_UNINSTALL=1 ;;
    --purge)            OPT_PURGE=1 ;;
    --auto-update)      OPT_AUTO_UPDATE=1 ;;
    --master|--advertise|--bind|--token|--name|--address|--city|--province|--country|--dedicated-allow)
                        next_value_for="${a#--}" ;;
    --master=*)         OPT_MASTER="${a#*=}" ;;
    --advertise=*)       OPT_ADVERTISE="${a#*=}" ;;
    --bind=*)           OPT_BIND="${a#*=}" ;;
    --token=*)          OPT_TOKEN="${a#*=}" ;;
    --name=*)           OPT_NAME="${a#*=}" ;;
    --address=*)        OPT_ADDRESS="${a#*=}" ;;
    --city=*)           OPT_CITY="${a#*=}" ;;
    --province=*)       OPT_PROVINCE="${a#*=}" ;;
    --country=*)        OPT_COUNTRY="${a#*=}" ;;
    --dedicated-allow=*) OPT_EXTRA_ALLOW="${a#*=}" ;;
    *) printf 'unknown option: %s\n' "$a" >&2; exit 11 ;;
  esac
done

# ---- role layout -----------------------------------------------------------
if [ "$ROLE_ARG" = "controller" ]; then
  ROLE_NAME="controller"
  WORKDIR_DEF="/opt/speedtestserver"; STATE_DEF="/var/lib/speedtestserver"
  UNIT_NAME="speedtestserver.service"; SYS_USER="speedtestserver"
  TEMPLATE_ENV="env.controller"
  EXEC_UNIT="speedtestserver-executor.service"
  EXEC_STATE_DEF="/var/lib/speedtestserver-executor"
  EXEC_RUN_DEF="/run/speedtestserver-executor"
else
  ROLE_NAME="node"
  WORKDIR_DEF="/opt/speedtestserver-node"; STATE_DEF="/var/lib/speedtestserver-node"
  UNIT_NAME="speedtestserver-node.service"; SYS_USER="speedtestserver-node"
  TEMPLATE_ENV="env.node"
  EXEC_UNIT="speedtestserver-executor-node.service"
  EXEC_STATE_DEF="/var/lib/speedtestserver-node-executor"
  EXEC_RUN_DEF="/run/speedtestserver-executor-node"
fi

PREFIX="${STS_INSTALLER_PREFIX:-}"
WORKDIR="$PREFIX$WORKDIR_DEF"
STATE="$PREFIX$STATE_DEF"
EXEC_STATE="$PREFIX$EXEC_STATE_DEF"
EXEC_RUN="$PREFIX$EXEC_RUN_DEF"
EXEC_SOCKET="$EXEC_RUN/executor.sock"
if [ -n "$PREFIX" ]; then
  # unix sockets are bound by the 107-byte sun_path limit; deep lab prefixes
  # need a short deterministic path (same value lands in the unit AND .env)
  socket_len=${#EXEC_SOCKET}
  if [ "$socket_len" -gt 90 ]; then
    EXEC_SOCKET="/tmp/sts-exec-$(printf '%s' "$EXEC_SOCKET" | sha256sum | cut -c1-8).sock"
  fi
fi
BINDIR="$WORKDIR/bin"
UNITFILE="$PREFIX/etc/systemd/system/$UNIT_NAME"
EXEC_UNITFILE="$PREFIX/etc/systemd/system/$EXEC_UNIT"
SYSTEMCTL="${STS_SYSTEMCTL:-systemctl}"
TEMPLATE_BASE="${STS_ASSET_DIR:-}"
RELEASE_TAG="${STS_RELEASE_TAG:-v1.6.0-beta.10}"
ENV_FILE="$WORKDIR/.env"
PROPS_FILE="$WORKDIR/OoklaServer.properties"
BIN="$BINDIR/speedtestserver"
TRUSTDIR="$WORKDIR/trust"
TOS_VERSION="tos-2026-12-10"
APPROVAL_SOURCE="SSC-DEC-2026-12-10"
APPROVAL_EFFECTIVE="2026-12-10"

# ---- F26 chain of trust: embedded release anchor + updater pin -----------
RELEASE_ANCHOR_PEM="-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEA5y4rxKBNeK/wQ+8EzxKCJG4GSl3zELpExUOd82YxemM=
-----END PUBLIC KEY-----"
UPDATER_SHA256="91d3fb4e858c2be90031405a0a1b9489e49bbff5403372aada7307d69b6bdbad"

ANCHOR_PATH=""
setup_anchor() { # materialize the trust anchor for this run (idempotent)
  if [ -n "${STS_ANCHOR_FILE:-}" ] && [ -f "$STS_ANCHOR_FILE" ]; then
    ANCHOR_PATH="$STS_ANCHOR_FILE" # documented LAB hook only
    return 0
  fi
  ANCHOR_PATH="$(mktemp -t sts-anchor.XXXXXX)"
  printf '%s\n' "$RELEASE_ANCHOR_PEM" > "$ANCHOR_PATH"
  return 0
}

expected_version() { printf '%s' "${RELEASE_TAG#v}"; }

verify_signed_manifest() {
  # $1 = manifest path; $2 (optional) = anchor PEM — defaults to the
  # EMBEDDED release anchor (the channel). Passing the TRUST DIR's own
  # release.pub proves a binary against the anchor the host installed WITH.
  local mf="$1" canon sig
  local _anchor="${2:-$ANCHOR_PATH}"
  # trust-record mode ($3=trust): the manifest under $TRUSTDIR is the proof
  # of what THIS host originally installed — during an upgrade rerun its
  # version legitimately differs from the release channel's tag, so the
  # version equality check applies to CHANNEL manifests only (arch and
  # signature checks always apply).
  local _trust="${3:-}"
  [ -f "$_anchor" ] || { err "verification anchor missing: $_anchor"; return 2; }
  canon="$(mktemp)"; sig="$(mktemp)"
  python3 - "$mf" "$canon" "$sig" <<'PY' || { rm -f "$canon" "$sig"; return 2; }
import json, sys, base64
m = json.load(open(sys.argv[1]))
for k in ("version", "arch", "sha256", "url", "signature"):
    if not isinstance(m.get(k), str) or not m[k]:
        sys.exit(1)
canon = json.dumps({k: m[k] for k in ("arch", "sha256", "url", "version")},
                   sort_keys=True, separators=(",", ":")).encode()
open(sys.argv[2], "wb").write(canon)
open(sys.argv[3], "wb").write(base64.b64decode(m["signature"]))
PY
  if ! openssl pkeyutl -verify -pubin -inkey "$_anchor" -rawin -in "$canon" -sigfile "$sig" >/dev/null 2>&1; then
    rm -f "$canon" "$sig"
    err "manifest SIGNATURE INVALID against the verification anchor ($_anchor) — refusing"
    return 2
  fi
  rm -f "$canon" "$sig"
  MF_VERSION="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["version"])' "$mf")"
  MF_ARCH="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["arch"])' "$mf")"
  MF_SHA="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["sha256"])' "$mf")"
  if [ "$_trust" != "trust" ] && [ "$MF_VERSION" != "$(expected_version)" ]; then
    err "manifest version $MF_VERSION does not match release $RELEASE_TAG ($(expected_version)) — refusing"
    return 2
  fi
  if [ "$MF_ARCH" != "$ARCH_TAG" ]; then
    err "manifest arch $MF_ARCH does not match this host ($ARCH_TAG) — refusing"
    return 2
  fi
  return 0
}

manifest_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/manifest-linux-%s.json' "$TEMPLATE_BASE" "$ARCH_TAG"; return; fi
  printf 'https://github.com/smahud/SpeedtestServerSwarm/releases/download/%s/manifest-linux-%s.json' "$RELEASE_TAG" "$ARCH_TAG"
}

status_line() { printf 'STATUS=%s\n' "$1"; }
err() { printf 'install-core: %s\n' "$*" >&2; }

template_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/%s' "$TEMPLATE_BASE" "$1"; return; fi
  printf 'https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/%s/templates/%s' "$RELEASE_TAG" "$1"
}
tos_url() {
  if [ -n "${STS_TOS_FILE:-}" ] && [ -f "${STS_TOS_FILE:-}" ]; then printf '%s' "$STS_TOS_FILE"; return; fi
  if [ -n "$TEMPLATE_BASE" ] && [ -f "$TEMPLATE_BASE/TERMS_OF_SERVICE.md" ]; then printf '%s/TERMS_OF_SERVICE.md' "$TEMPLATE_BASE"; return; fi
  printf 'https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/%s/TERMS_OF_SERVICE.md' "$RELEASE_TAG"
}
bin_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/speedtestserver-linux-%s' "$TEMPLATE_BASE" "$ARCH_TAG"; return; fi
  printf 'https://github.com/smahud/SpeedtestServerSwarm/releases/download/%s/speedtestserver-linux-%s' "$RELEASE_TAG" "$ARCH_TAG"
}
updater_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/auto-update.sh' "$TEMPLATE_BASE"; return; fi
  printf 'https://github.com/smahud/SpeedtestServerSwarm/releases/download/%s/auto-update.sh' "$RELEASE_TAG"
}
bin_sha_file() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/speedtestserver-linux-%s.sha256' "$TEMPLATE_BASE" "$ARCH_TAG"; return; fi
  printf 'speedtestserver-linux-%s.sha256' "$ARCH_TAG"
}
fetch() { # $1=source(file path|URL) $2=dest — fails visibly, never partial
  local src="$1" dest="$2"
  if [ -f "$src" ]; then cp "$src" "$dest"; return $?; fi
  curl -fsSL --retry 2 -o "$dest" "$src"
}

env_kv() { # $1 = .env path — DATA parsing only (never sourced)
  awk -F= '
    /^[[:space:]]*#/ || /^[[:space:]]*$/ { next }
    {
      k=$1; sub(/^[[:space:]]+/, "", k); sub(/[[:space:]]+$/, "", k)
      v=substr($0, index($0, "=") + 1)
      sub(/^[[:space:]]+/, "", v); sub(/[[:space:]]+$/, "", v)
      if (k == "" || index(k, " ") > 0) next
      if (v ~ /^".*"$/) { v = substr(v, 2, length(v) - 2) }
      else if (v ~ /^'"'"'[^'"'"']*'"'"'$/) { v = substr(v, 2, length(v) - 1) }
      print k "=" v
    }' "$1"
}

env_key_present() { # $1=.env path, $2=key — set -u safe key-existence check
  env_kv "$1" 2>/dev/null | awk -F= -v want="$2" '$1 == want { found = 1 } END { exit !found }'
}

run_with_env() { # $1=.env path, rest = command
  local envfile="$1"; shift
  local -a arr=()
  while IFS= read -r line; do
    arr+=("$line")
  done < <(env_kv "$envfile")
  if [ "${#arr[@]}" -gt 0 ]; then
    env "${arr[@]}" "$@"
  else
    env "$@"
  fi
}

fail_invalid() {
  err "CONFIG_INVALID: $1"
  status_line CONFIG_INVALID
  exit 11
}

# ============================================================================
# UNINSTALL (project-owned paths only; state/config preserved unless --purge)
# ============================================================================
if [ "$OPT_UNINSTALL" = "1" ]; then
  echo "== Uninstalling $ROLE_NAME (project paths only) =="
  for u in "$UNIT_NAME" "$EXEC_UNIT"; do
    if [ -f "$PREFIX/etc/systemd/system/$u" ]; then
      "$SYSTEMCTL" stop "$u" 2>/dev/null || true
      "$SYSTEMCTL" disable "$u" 2>/dev/null || true
      rm -f "$PREFIX/etc/systemd/system/$u"
      echo "unit removed: $u"
    fi
  done
  # best-effort signed leave BEFORE removing the binary; the leave also
  # disables local privileged acceptance (root-owned marker)
  if [ -x "$BIN" ] && [ -f "$ENV_FILE" ]; then
    run_with_env "$ENV_FILE" "$BIN" -state "$STATE" --leave >/dev/null 2>&1 || true
  fi
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  for u in speedtestserver-update.timer speedtestserver-node-update.timer; do
    if [ -f "$PREFIX/etc/systemd/system/$u" ]; then
      "$SYSTEMCTL" disable "$u" 2>/dev/null || true
      rm -f "$PREFIX/etc/systemd/system/$u" "$PREFIX/etc/systemd/system/${u%.timer}.service"
    fi
  done
  rm -rf "$BINDIR"
  echo "binary removed: $BINDIR"
  if [ "$OPT_PURGE" = "1" ]; then
    echo "--purge: removing state (identity/consent/registry) + executor state"
    rm -rf "$STATE" "$EXEC_STATE" "$WORKDIR"
  else
    echo "state preserved: $STATE (identity + consent + registry)"
    echo "config preserved: $ENV_FILE and $PROPS_FILE"
  fi
  status_line UNINSTALLED
  exit 0
fi

# ============================================================================
# STEP 1 — workspace + rollback ledger
# ============================================================================
echo "== SpeedtestServerSwarm $ROLE_NAME installer (release $RELEASE_TAG, $TOS_VERSION) =="
echo "workspace: $WORKDIR   state: $STATE   executor: $EXEC_STATE"
if ! mkdir -p "$WORKDIR" "$BINDIR" "$STATE" 2>/dev/null; then
  err "cannot create $WORKDIR (run as root, or set STS_INSTALLER_PREFIX for lab)"
  status_line INSTALL_FAILED
  exit 12
fi
WORKDIR_EXISTED=1; [ -d "$WORKDIR" ] || WORKDIR_EXISTED=0
STATE_EXISTED=1; [ -f "$STATE/identity.json" ] || STATE_EXISTED=0
EXEC_STATE_EXISTED=1; [ -f "$EXEC_STATE/anchor.json" ] || EXEC_STATE_EXISTED=0
ENV_EXISTED=1; [ -f "$ENV_FILE" ] || ENV_EXISTED=0
PROPS_EXISTED=1; [ -f "$PROPS_FILE" ] || PROPS_EXISTED=0

CREATED_UNIT=0
CREATED_EXEC_UNIT=0
CREATED_BIN=0
CREATED_ENV=0
CREATED_PROPS=0
CREATED_EXEC_STATE=0

rollback_created() {
  err "INSTALL_FAILED: $1 — rolling back what this run created"
  "$SYSTEMCTL" stop "$EXEC_UNIT" 2>/dev/null || true
  "$SYSTEMCTL" stop "$UNIT_NAME" 2>/dev/null || true
  if [ "$CREATED_EXEC_UNIT" = "1" ]; then rm -f "$EXEC_UNITFILE"; fi
  if [ "$CREATED_UNIT" = "1" ]; then
    if [ -f "$STATE/unit.prev" ]; then
      cp -f "$STATE/unit.prev" "$UNITFILE" 2>/dev/null || true
    else
      rm -f "$UNITFILE"
    fi
  fi
  if [ "$CREATED_BIN" = "1" ]; then
    # V49-U3: an upgrade rerun RESTORES the backed-up previous binary
    # instead of leaving the host with none.
    if [ "${UPGRADE_BACKUP:-0}" = "1" ] && [ -f "$STATE/binary.pre-upgrade" ]; then
      if cp -f "$STATE/binary.pre-upgrade" "$BIN" 2>/dev/null; then
        [ -f "$STATE/binary.pre-upgrade.sha256" ] && cp -f "$STATE/binary.pre-upgrade.sha256" "$STATE/binary.sha256" 2>/dev/null || true
        [ -f "$STATE/binary.pre-upgrade.version" ] && cp -f "$STATE/binary.pre-upgrade.version" "$STATE/installed_version" 2>/dev/null || true
        err "restored the pre-upgrade binary (V49-U3 rollback safety)"
      else
        rm -f "$BIN"
      fi
    else
      rm -f "$BIN"
    fi
  fi
  if [ "$ENV_EXISTED" = "0" ]; then rm -f "$ENV_FILE"; fi
  if [ "$PROPS_EXISTED" = "0" ]; then rm -f "$PROPS_FILE"; fi
  if [ "$EXEC_STATE_EXISTED" = "0" ]; then rm -rf "$EXEC_STATE"; fi
  if [ "$STATE_EXISTED" = "0" ]; then rm -rf "$STATE"; fi
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  status_line INSTALL_FAILED
  exit 12
}
install_failed() { rollback_created "$1"; }

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH_TAG="amd64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *) fail_invalid "unsupported architecture $ARCH (builds: amd64, arm64)" ;;
esac
command -v systemctl >/dev/null 2>&1 || [ -n "${STS_SYSTEMCTL:-}" ] \
  || err "note: systemctl not found in PATH (lab mode? set STS_SYSTEMCTL)"

# ============================================================================
# STEP 2 — the COMPLETE current ToS + dedicated-host declaration BEFORE any
# mutation; explicit same-invocation acceptance (P0-A/P0-B). Decline/EOF
# leaves NOTHING behind.
# ============================================================================
TOS_TMP="$(mktemp)"
if ! fetch "$(tos_url)" "$TOS_TMP"; then
  rm -f "$TOS_TMP"
  fail_invalid "cannot display the complete Terms of Service ($TOS_VERSION) from $(tos_url) — refusing to install without presenting it (lab: set STS_TOS_FILE/STS_ASSET_DIR with TERMS_OF_SERVICE.md)"
fi
if ! grep -q "tos-2026-12-10" "$TOS_TMP"; then
  rm -f "$TOS_TMP"
  fail_invalid "the fetched Terms of Service is not the current tos-2026-12-10 version — refusing"
fi

accept_needed=1
if [ -x "$BIN" ]; then
  st="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- || true)"
  consent="$(printf '%s' "$st" | sed -n 's/.*"consent":"\([^"]*\)".*/\1/p')"
  [ "$consent" = "ok" ] && accept_needed=0
fi

if [ "$accept_needed" = "1" ] && [ "$OPT_MIGRATE_EXISTING" = "1" ]; then
  echo "== EXISTING-HOST MIGRATION =="
  echo "The operator decision $APPROVAL_SOURCE (effective $APPROVAL_EFFECTIVE) already"
  echo "accepted $TOS_VERSION for the existing project hosts. The approved consent"
  echo "is persisted against this host's EXISTING durable NodeID without a prompt."
  accept_needed=0
fi

if [ "$accept_needed" = "1" ]; then
  echo "================ TERMS OF SERVICE ($TOS_VERSION) ================"
  cat "$TOS_TMP"
  echo "===================================================================="
  echo "DEDICATED HOST (mandatory): every project VPS is dedicated to"
  echo "OoklaServer + SpeedtestServerSwarm. Unrelated application, tenant,"
  echo "customer, public-service or benchmark workloads are prohibited."
  echo "The Master Controller receives FULL root-level administration over"
  echo "this host, including arbitrary root-level commands/scripts, over the"
  echo "authenticated, encrypted, signed and audited privileged channel."
  echo "Installation and membership are inseparable: a successful install"
  echo "automatically joins the single NetworkID."
  if [ "$OPT_ACCEPT_TERMS" != "1" ]; then
    printf 'Accept these terms in THIS invocation? type ACCEPT to continue: '
    read -r answer || answer=""
    if [ "$answer" != "ACCEPT" ]; then
      rm -f "$TOS_TMP"
      echo "== DECLINED: no project installation is left behind =="
      # P0-INSTALL-02: decline leaves NO project files/services/state. Only
      # the empty workspace dirs created by this invocation are removed.
      if [ "$WORKDIR_EXISTED" = "0" ]; then rm -rf "$WORKDIR"; fi
      if [ "$STATE_EXISTED" = "0" ] && [ -z "$(ls -A "$STATE" 2>/dev/null)" ]; then rm -rf "$STATE"; fi
      status_line DECLINED
      exit 13
    fi
  else
    echo "acceptance: --accept-terms recorded for THIS invocation ($TOS_VERSION)"
  fi
fi
rm -f "$TOS_TMP"

# ============================================================================
# STEP 3 — dedicated-host preflight (bounded, testable; never auto-kills)
# ============================================================================
dedicated_allow_base='systemd ssh sshd dropbear dbus dbus-daemon cron crond rsyslog syslog-ng getty agetty console-getty container-getty login logind uaeg zerotier-one chrony chronyd ntp ntpd systemd-timesyncd srsync fail2ban unattended-upgrades apt apt-daily dpkg polkit polkitd logrotate e2scrub man-db motd newsly networkd resolved journald udev udevd user wpa_supplicant NetworkManager gpg-agent hv-kvp-daemon hv-vss-daemon hv-fcopy-daemon systemd-journal systemd-logind systemd-networkd systemd-resolved systemd-udevd systemd-user-sessions systemd-update-umount'
preflight_dedicated() {
  local -a lines=()
  if [ -n "${STS_LAB_PREFLIGHT_FIXTURE:-}" ] && [ -f "$STS_LAB_PREFLIGHT_FIXTURE" ]; then
    mapfile -t lines < "$STS_LAB_PREFLIGHT_FIXTURE"
  elif [ -n "$PREFIX" ]; then
    echo "preflight(dedicated-host): PREFIX lab mode — global workload enumeration skipped (fixture hook: STS_LAB_PREFLIGHT_FIXTURE)"
    return 0
  else
    # real host: listening sockets with owning processes
    if command -v ss >/dev/null 2>&1; then
      mapfile -t lines < <(ss -ltnp 2>/dev/null | awk 'NR>1 {print $4" "$NF}')
    elif command -v netstat >/dev/null 2>&1; then
      mapfile -t lines < <(netstat -ltnp 2>/dev/null | awk 'NR>2 {print $4" "$NF}')
    fi
    # plus running services
    if command -v systemctl >/dev/null 2>&1; then
      while IFS= read -r svc; do
        lines+=("service:$svc")
      done < <("$SYSTEMCTL" list-units --type=service --state=running --no-legend --no-pager 2>/dev/null | awk '{print $1}')
    fi
  fi
  local -a offenders=()
  local ln proc addr
  for ln in "${lines[@]:-}"; do
    [ -z "$ln" ] && continue
    proc="$(printf '%s' "$ln" | sed -n 's/.*users:(("\([^"]*\)".*/\1/p')"
    [ -z "$proc" ] && proc="$(printf '%s' "$ln" | sed -n 's/^service:\([^.@]*\).*/\1/p')"
    [ -z "$proc" ] && proc="$(printf '%s' "$ln" | sed -n 's/.*pid=[0-9]*,fd=[0-9]*)) *\([^ ]*\).*/\1/p')"
    [ -z "$proc" ] && continue
    local base="${proc%% *}"
    base="${base##*/}"
    base="${base%%:*}"
    local short="${base%%-*}"
    local ok=0
    for a in $dedicated_allow_base $OPT_EXTRA_ALLOW; do
      if [ "$base" = "$a" ] || [ "$short" = "$a" ]; then ok=1; break; fi
    done
    # project-owned services are the point of the host
    case "$base" in
      speedtestserver*|OoklaServer*|ooklaserver*) ok=1 ;;
    esac
    [ "$ok" = "0" ] && offenders+=("$ln")
  done
  if [ "${#offenders[@]}" -gt 0 ]; then
    err "DEDICATED-HOST PREFLIGHT FAILED: unrelated workloads detected (no action was taken; extend only with the operator's explicit approval):"
    for o in "${offenders[@]}"; do err "  $o"; done
    err "install refused (CONTRACT §0.2.2 / ToS §1). Remove/relocate them or (operator decision) rerun with --dedicated-allow=<names>"
    return 1
  fi
  echo "preflight(dedicated-host): no unrelated workloads detected"
  return 0
}
preflight_dedicated || fail_invalid "dedicated-host policy violated (see the report above)"

# port 8080 must be free OR owned by this project / the official OoklaServer
# being migrated — never silently shared with another application.
preflight_port() {
  [ -n "$PREFIX" ] && { echo "preflight(port 8080): PREFIX lab mode — skipped"; return 0; }
  local owner
  owner="$(ss -ltnp 2>/dev/null | awk '$4 ~ /:8080$/ {print $NF}' | head -1)"
  [ -z "$owner" ] && { echo "preflight(port 8080): free"; return 0; }
  case "$owner" in
    *speedtestserver*|*OoklaServer*|*ooklaserver*)
      echo "preflight(port 8080): held by the project/official Ookla service (migration/upgrade path): $owner"
      return 0 ;;
    *)
      err "port 8080 is held by a non-project listener: $owner"
      return 1 ;;
  esac
}
preflight_port || fail_invalid "port 8080 conflict (see above)"

# ============================================================================
# STEP 3.5 — LEGACY OFFICIAL OOKLASERVER MIGRATION (V18 mandate Part 7)
# ----------------------------------------------------------------------------
# Discovers every existing official OoklaServer installation — standard unit
# names, CUSTOM unit names, wrapper-script units, provider-image units — with
# nothing hardcoded. Preserves the configuration byte-for-byte (sha256 +
# timestamped backup), stops + disables the legacy services, cleans residual
# processes (identity-verified ONLY, TERM-first with a bounded KILL
# fallback), verifies port 8080 release, and records a durable, secret-free
# migration inventory. Legacy unit files and binaries are NEVER deleted:
# re-enabling them stays an explicit operator rollback action.
#
# A unit is a migration candidate when its FILE NAME or CONTENT references
# OoklaServer (Description / ExecStart / WorkingDirectory / PIDFile) — this
# covers `OoklaServer.service`, custom names like `st-legacy.service` running
# the official binary, and wrapper units like `ooklaserver.sh`.
#
# A PROCESS is a target only when its executable identity is verified
# (exe basename is OoklaServer* or its cmdline references an
# OoklaServer.properties) AND it is not this project's own binary/executor.
#
# LAB hooks (tests/installer): $PREFIX isolates unit discovery to the prefix
# unit dir; in PREFIX mode process discovery additionally requires the
# prefix in exe/cmdline, so only lab fixture processes can ever match.
# ============================================================================
# Durable migration evidence root — deliberately OUTSIDE the role state dir
# so an install rollback can never destroy migration records (Part 7.6/7.7:
# the migration inventory must survive; rollback of the migration itself is
# an explicit authorized operator action, never a side effect).
MIGDIR="$PREFIX/var/lib/speedtestserver-migration"
OOKLA_UNITS=""           # "unit<TAB>unitfile" lines
OOKLA_PROPS_CAND=""      # newline list
OOKLA_PROPS_ACTIVE=""    # properties of the unit that was ACTIVE

ookla_unit_dirs() {
  if [ -n "$PREFIX" ]; then
    printf '%s\n' "$PREFIX/etc/systemd/system"
    return 0
  fi
  printf '%s\n' /etc/systemd/system /lib/systemd/system /usr/lib/systemd/system /usr/local/lib/systemd/system
}

ookla_discover_units() {
  local d u content match
  while IFS= read -r d; do
    [ -d "$d" ] || continue
    for u in "$d"/*.service; do
      [ -f "$u" ] || continue
      # NEVER migrate this project's own units (any role): by name, and by
      # content — our own ExecStart legitimately references the project's
      # OoklaServer.properties file, which must not count as legacy evidence.
      case "$(basename "$u")" in
        speedtestserver*) continue ;;
      esac
      content="$(cat "$u" 2>/dev/null || true)"
      case "$content" in
        *"$BINDIR"*|*"$WORKDIR"*) continue ;;
      esac
      match=0
      case "$(basename "$u")" in
        *[Oo]okla*) match=1 ;;
      esac
      if [ "$match" = "0" ]; then
        case "$content" in
          *[Oo]okla[Ss]erver*) match=1 ;;
        esac
      fi
      [ "$match" = "1" ] && printf '%s\t%s\n' "$(basename "$u")" "$u"
    done
  done < <(ookla_unit_dirs)
}

ookla_unit_props() { # $1=unitfile -> newline list of candidate properties
  local uf="$1" wd="" es="" pid="" esdir="" piddir="" dir p
  wd="$(grep -m1 '^WorkingDirectory=' "$uf" 2>/dev/null | cut -d= -f2-)"
  es="$(grep -m1 '^ExecStart=' "$uf" 2>/dev/null | cut -d= -f2-)"
  pid="$(grep -m1 '^PIDFile=' "$uf" 2>/dev/null | cut -d= -f2-)"
  # V19-M3: dirname of an EMPTY field is "." — running the installer from a
  # directory that itself contains an OoklaServer.properties (e.g. the repo
  # root since the official reference baseline was committed) produced a
  # spurious "./OoklaServer.properties" candidate and corrupted the
  # migration inventory. An unset field contributes NO directory. (The
  # dirname vars must be pre-initialized: under set -u an unset PIDFile/
  # ExecStart made the loop reference an unbound variable and silently
  # killed the whole candidate scan for that unit — V19-M2/M3.)
  [ -n "$es" ] && esdir="$(dirname "$es")"
  [ -n "$pid" ] && piddir="$(dirname "$pid")"
  for dir in "$wd" "$esdir" "$piddir"; do
    [ -n "$dir" ] && [ -d "$dir" ] || continue
    p="$dir/OoklaServer.properties"
    [ -f "$p" ] && printf '%s\n' "$p"
  done
  if [ -n "$es" ]; then
    while IFS= read -r p; do
      [ -f "$p" ] && printf '%s\n' "$p"
    done < <(printf '%s\n' "$es" | tr ' ' '\n' | grep -E 'OoklaServer\.properties$' || true)
  fi
}

ookla_residual_processes() {
  local pid exe cmd
  for pid in /proc/[0-9]*; do
    [ -d "$pid" ] || continue
    pid="${pid#/proc/}"
    exe="$(readlink "/proc/$pid/exe" 2>/dev/null || true)"
    cmd="$(tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)"
    [ -n "$exe" ] || [ -n "$cmd" ] || continue
    # never touch this project's own daemon/executor. Identity is the
    # EXECUTABLE, never the config FILE NAME: our own daemons legitimately
    # reference OoklaServer.properties in their cmdline (-config $WORKDIR/..)
    # — under BOTH role workspaces (/opt/speedtestserver and
    # /opt/speedtestserver-node; in the lab also the lab controller running
    # from the assets dir with a config under the prefix).
    case "$exe" in "$BINDIR"/*) continue ;; esac
    case "$cmd" in
      *"$WORKDIR"/*|*"${PREFIX:-/nonexistent-prefix}"/opt/speedtestserver*|/opt/speedtestserver*)
        continue ;;
    esac
    if [ -n "$PREFIX" ]; then
      # lab: only fixture processes can match (prefix-bound identity)
      case "$exe$cmd" in *"$PREFIX"*) ;; *) continue ;; esac
    fi
    case "$(basename "${exe:-x}")" in
      OoklaServer|OoklaServer.*|ooklaserver*)
        printf '%s\t%s\n' "$pid" "${exe:-$cmd}"
        continue ;;
    esac
    case "$cmd" in
      *OoklaServer.properties*)
        printf '%s\t%s\n' "$pid" "${exe:-$cmd}" ;;
    esac
  done
}

# V19-M8/M9: port-8080 occupancy check covering BOTH TCP and UDP (V18
# checked TCP only). Scoping: production (no prefix) checks ANY address;
# the lab may scope to one host via STS_PORT_CHECK_HOST so the check is
# testable without colliding with the lab controller on 127.0.0.1:8080.
# Owners matching *speedtestserver* are this project's own daemon.
port8080_owner() { # $1=tcp|udp -> nonempty when a foreign process holds 8080
  local host="${STS_PORT_CHECK_HOST:-}" owner u
  if [ "$1" = "tcp" ]; then
    owner="$(ss -ltnp 2>/dev/null | awk -v host="$host" '
      substr($4, length($4)-4) == ":8080" && (host == "" || $4 == host ":8080") { print $NF }' | head -1)"
  else
    owner="$(ss -ulnp 2>/dev/null | awk -v host="$host" '
      substr($4, length($4)-4) == ":8080" && (host == "" || $4 == host ":8080") { print $NF }' | head -1)"
  fi
  case "$owner" in
    ""|*speedtestserver*) return 1 ;;
    *) printf '%s' "$owner"; return 0 ;;
  esac
}

# V19 Part 8: port-8080 occupancy check covering BOTH TCP and UDP (V18
# checked TCP only, and ONLY on the units-found path — a host with legacy
# only as ORPHAN processes never got checked at all). Runs on BOTH migration
# paths. Scoping: production (no prefix) checks ANY address; the lab may
# scope to one host via STS_PORT_CHECK_HOST so the check is testable without
# colliding with the lab controller on 127.0.0.1:8080.
ookla_port_check() { # sets OOKLA_PORT_OK=1 when verified; returns 1 on foreign holders
  OOKLA_PORT_OK=0
  [ -z "$PREFIX" ] || [ -n "${STS_PORT_CHECK_HOST:-}" ] || return 0
  local own8080 proto
  for proto in tcp udp; do
    # free (owner returns 1) -> next protocol; a foreign holder -> fail
    own8080="$(port8080_owner "$proto")" || continue
    err "migration(ookla): port 8080/$proto still held by $own8080 after legacy stop"
    return 1
  done
  OOKLA_PORT_OK=1
  echo "  port 8080: released for the project (tcp+udp verified)"
  return 0
}

ookla_migration_run() {
  local u uf p was_active was_enabled stamp sha bkp stop_result
  OOKLA_ADOPTED_OUTCOME="none-found"
  OOKLA_UNITS="$(ookla_discover_units)"
  if [ -z "$OOKLA_UNITS" ]; then
    echo "migration(ookla): no legacy OoklaServer service found"
    # No unit does NOT mean a clean host: an official OoklaServer may be
    # running as an ORPHAN (killed service manager, manual start, container
    # sidecar). The identity-verified residual scan still runs (V18 Part
    # 7.1 step 12-13), and the port check still applies on real hosts.
    # V19 Part 8: even in this unit-less case the termination is RECORDED
    # durably (orphans.tsv + a minimal inventory entry).
    local pidp0 exe0 found_orphan=0
    while IFS=$'\t' read -r pidp0 exe0; do
      [ -n "$pidp0" ] || continue
      [ "$found_orphan" = "0" ] && mkdir -p "$MIGDIR" && : > "$MIGDIR/orphans.tsv" && found_orphan=1
      echo "  residual legacy process verified: pid $pidp0 ($exe0) — TERM"
      printf '%s\t%s\tTERM\n' "$pidp0" "${exe0:-unknown}" >> "$MIGDIR/orphans.tsv"
      kill "$pidp0" 2>/dev/null || true
    done < <(ookla_residual_processes)
    sleep 1
    while IFS=$'\t' read -r pidp0 exe0; do
      [ -n "$pidp0" ] || continue
      kill -0 "$pidp0" 2>/dev/null || continue
      echo "  residual legacy process survived TERM: pid $pidp0 — KILL"
      printf '%s\t%s\tKILL\n' "$pidp0" "${exe0:-unknown}" >> "$MIGDIR/orphans.tsv"
      kill -9 "$pidp0" 2>/dev/null || true
    done < <(ookla_residual_processes)
    if [ "$found_orphan" = "1" ]; then
      python3 - "$MIGDIR" "$ROLE_NAME" <<'PYMIG0' || true
import json, sys, os, time
migdir, role = sys.argv[1], sys.argv[2]
orphans = []
try:
    for line in open(os.path.join(migdir, "orphans.tsv")):
        parts = line.rstrip("\n").split("\t")
        if len(parts) >= 3 and parts[0].isdigit():
            orphans.append({"pid": int(parts[0]), "executable": parts[1], "action": parts[2]})
except OSError:
    pass
inv = {
    "migration_id": "ookla-mig-" + time.strftime("%Y%m%dT%H%M%SZ", time.gmtime()),
    "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    "installer": "installer/install-core.sh (V18 Part 7; V19 Part 8 hardening)",
    "role": role,
    "units": [],
    "properties": [],
    "adopted_properties": "none-found",
    "residual_processes": orphans,
    "completion": "completed (no legacy units; residual orphans terminated and recorded)",
}
out = os.path.join(migdir, "ookla-migration.json")
hist = {"migrations": []}
try:
    hist = json.load(open(out))
except Exception:
    pass
hist["migrations"].append(inv)
json.dump(hist, open(out, "w"), indent=1)
os.chmod(out, 0o644)
PYMIG0
      echo "migration(ookla): orphan-only record: $MIGDIR/ookla-migration.json"
    fi
    # V19 Part 8: the port check applies on BOTH paths (the V18 code only
    # checked it when legacy UNITS existed — a host with an orphan-only or
    # clean legacy state never verified 8080 occupancy).
    ookla_port_check || return 1
    return 0
  fi
  mkdir -p "$MIGDIR/properties-backups"
  stamp="$(date -u +%Y%m%dT%H%M%SZ)"
  : > "$MIGDIR/units-pre.tsv"
  echo "migration(ookla): legacy installation(s) found:"
  while IFS=$'\t' read -r u uf; do
    [ -n "$u" ] || continue
    if "$SYSTEMCTL" is-active --quiet "$u" 2>/dev/null; then was_active=1; else was_active=0; fi
    if "$SYSTEMCTL" is-enabled "$u" >/dev/null 2>&1; then was_enabled=1; else was_enabled=0; fi
    printf '  unit %s (file %s active=%s enabled=%s)\n' "$u" "$uf" "$was_active" "$was_enabled"
    printf '%s\t%s\t%s\t%s\n' "$u" "$uf" "$was_active" "$was_enabled" >> "$MIGDIR/units-pre.tsv"
    # $( ) strips trailing newlines: append an explicit separator per unit
    OOKLA_PROPS_CAND="${OOKLA_PROPS_CAND}$(ookla_unit_props "$uf")"$'\n'
    [ "$was_active" = "1" ] && [ -z "$OOKLA_PROPS_ACTIVE" ] && OOKLA_PROPS_ACTIVE="$(ookla_unit_props "$uf" | head -1)"
  done < <(printf '%s\n' "$OOKLA_UNITS")
  OOKLA_PROPS_CAND="$(printf '%s\n' "$OOKLA_PROPS_CAND" | awk 'NF' | awk '!seen[$0]++' || true)"

  # 1) preserve every candidate properties byte-for-byte (sha256 + copy + cmp)
  : > "$MIGDIR/properties-ledger.tsv"
  while IFS= read -r p; do
    [ -n "$p" ] || continue
    sha="$(sha256sum "$p" | awk '{print $1}')"
    bkp="$MIGDIR/properties-backups/$(basename "$p").$stamp.$(printf '%s' "$p" | sha256sum | cut -c1-8).properties"
    cp -p "$p" "$bkp" || install_failed "cannot back up legacy properties $p"
    cmp -s "$p" "$bkp" || install_failed "legacy properties backup is not byte-identical: $p"
    printf '%s\t%s\t%s\n' "$p" "$sha" "$bkp" >> "$MIGDIR/properties-ledger.tsv"
    echo "  properties preserved: $p (sha256 $sha)"
  done < <(printf '%s\n' "$OOKLA_PROPS_CAND")

  # 2) adopt the ACTIVE service's properties into the project ONLY when the
  #    project does not own one yet; with several candidates and no
  #    identifiable active service NOTHING is adopted silently (backups win)
  OOKLA_ADOPTED_OUTCOME="kept-existing"
  if [ ! -f "$PROPS_FILE" ]; then
    if [ -n "$OOKLA_PROPS_ACTIVE" ]; then
      cp -p "$OOKLA_PROPS_ACTIVE" "$PROPS_FILE" && CREATED_PROPS=1
      cmp -s "$OOKLA_PROPS_ACTIVE" "$PROPS_FILE" || install_failed "properties adoption is not byte-identical"
      OOKLA_ADOPTED_OUTCOME="adopted-active-legacy"
      echo "  properties ADOPTED into the project: $OOKLA_PROPS_ACTIVE -> $PROPS_FILE"
    else
      echo "  note: no identifiable ACTIVE legacy properties — none adopted arbitrarily (all preserved as backups)"
    fi
  else
    echo "  project-owned properties already present — legacy file kept as backup only"
  fi

  # 3) stop + disable every legacy unit (TERM via the service manager; unit
  #    files and binaries are left in place for rollback). V19 Part 8: a
  #    FAILED disable must fail the migration closed — the inventory may
  #    never claim "stopped+disabled" without the verified proof below.
  : > "$MIGDIR/units-stop.tsv"
  local disable_failed=0
  while IFS=$'\t' read -r u uf; do
    [ -n "$u" ] || continue
    "$SYSTEMCTL" stop "$u" 2>/dev/null || true
    "$SYSTEMCTL" disable "$u" >/dev/null 2>&1 || true
    if "$SYSTEMCTL" is-active --quiet "$u" 2>/dev/null; then
      err "migration(ookla): unit $u still active after stop"
      return 1
    fi
    if "$SYSTEMCTL" is-enabled "$u" >/dev/null 2>&1; then
      err "migration(ookla): unit $u STILL ENABLED after disable — refusing to continue (V19: no unproven stopped+disabled claim)"
      disable_failed=1
    fi
  done < <(printf '%s\n' "$OOKLA_UNITS")
  [ "$disable_failed" = "0" ] || return 1
  # second pass: record the VERIFIED post-stop state (proof columns)
  while IFS=$'\t' read -r u uf; do
    [ -n "$u" ] || continue
    local now_active=0 now_enabled=0
    "$SYSTEMCTL" is-active --quiet "$u" 2>/dev/null && now_active=1
    "$SYSTEMCTL" is-enabled "$u" >/dev/null 2>&1 && now_enabled=1
    stop_result="stopped+disabled"
    [ "$now_active" = "1" ] && stop_result="still-active"
    [ "$now_enabled" = "1" ] && stop_result="$stop_result+still-enabled"
    printf '%s\t%s\tactive=%s\tenabled=%s\n' "$u" "$stop_result" "$now_active" "$now_enabled" >> "$MIGDIR/units-stop.tsv"
    echo "  unit stopped+disabled: $u (verified: active=$now_active enabled=$now_enabled)"
  done < <(printf '%s\n' "$OOKLA_UNITS")

  # 4) residual legacy processes: identity-verified only; TERM first, then a
  #    fresh re-scan and a bounded KILL for survivors. V19 Part 8: the
  #    termination is RECORDED durably (pid, exe, action, outcome) — an
  #    orphan kill without a migration record is not auditable.
  local pidp exe
  : > "$MIGDIR/orphans.tsv"
  while IFS=$'\t' read -r pidp exe; do
    [ -n "$pidp" ] || continue
    echo "  residual legacy process verified: pid $pidp ($exe) — TERM"
    printf '%s\t%s\tTERM\n' "$pidp" "${exe:-unknown}" >> "$MIGDIR/orphans.tsv"
    kill "$pidp" 2>/dev/null || true
  done < <(ookla_residual_processes)
  sleep 1
  while IFS=$'\t' read -r pidp exe; do
    [ -n "$pidp" ] || continue
    kill -0 "$pidp" 2>/dev/null || continue
    echo "  residual legacy process survived TERM: pid $pidp — KILL"
    printf '%s\t%s\tKILL\n' "$pidp" "${exe:-unknown}" >> "$MIGDIR/orphans.tsv"
    kill -9 "$pidp" 2>/dev/null || true
  done < <(ookla_residual_processes)

  # 5) verify port 8080 is free (or already owned by THIS project) — BOTH
  #    TCP and UDP, on this path too (V19 Part 8).
  ookla_port_check || return 1

  # 6) durable, SECRET-FREE migration inventory (no .env values, no tokens).
  #    V19 Part 8: an inventory WRITE FAILURE fails the migration closed —
  #    a migration without its durable record is not complete.
  python3 - "$MIGDIR" "$stamp" "$ROLE_NAME" "$OOKLA_ADOPTED_OUTCOME" "$OOKLA_PORT_OK" <<'PYMIG' || install_failed "migration inventory write failed (fail closed — see $MIGDIR)"
import json, sys, time, os, hashlib
migdir, stamp, role, adopted, port_ok = sys.argv[1:6]

def read_tsv(name):
    rows = []
    path = os.path.join(migdir, name)
    if not os.path.exists(path):
        return rows
    for line in open(path):
        line = line.rstrip("\n")
        if line:
            rows.append(line.split("\t"))
    return rows

units = []
for u, uf, active, enabled in read_tsv("units-pre.tsv"):
    stoprow = next((r for r in read_tsv("units-stop.tsv") if r[0] == u), None)
    stop = stoprow[1] if stoprow else "not-stopped"
    # V19 Part 8: the record carries the VERIFIED post-stop proof columns,
    # never a bare unproven "stopped+disabled" string.
    proof = dict(kv.split("=", 1) for kv in stoprow[2:]) if stoprow and len(stoprow) > 2 else {}
    es = wd = pidf = ""
    try:
        for line in open(uf):
            if line.startswith("ExecStart=") and not es:
                es = line.split("=", 1)[1].strip()
            elif line.startswith("WorkingDirectory=") and not wd:
                wd = line.split("=", 1)[1].strip()
            elif line.startswith("PIDFile=") and not pidf:
                pidf = line.split("=", 1)[1].strip()
    except OSError:
        pass
    units.append({
        "unit": u, "unit_file": uf,
        "was_active": active == "1", "was_enabled": enabled == "1",
        "exec_start": es, "working_directory": wd, "pid_file": pidf,
        "stop_result": stop,
        "verified_active_after": proof.get("active", "0") == "1",
        "verified_enabled_after": proof.get("enabled", "0") == "1",
        "enabled_state_now": "disabled-by-migration (verified)" if proof.get("enabled", "0") != "1" else "still-enabled",
    })
props = []
for p, sha, bkp in read_tsv("properties-ledger.tsv"):
    props.append({
        "original_path": p,
        "original_sha256": sha,
        "backup_path": bkp,
        "backup_sha256": hashlib.sha256(open(bkp, "rb").read()).hexdigest(),
    })
# V19 Part 8: durable orphan-termination record (pid, executable, action)
orphans = [{"pid": int(r[0]), "executable": r[1], "action": r[2]}
           for r in read_tsv("orphans.tsv") if len(r) >= 3 and r[0].isdigit()]
inv = {
    "migration_id": "ookla-mig-" + stamp,
    "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    "installer": "installer/install-core.sh (V18 Part 7; V19 Part 8 hardening)",
    "role": role,
    "units": units,
    "properties": props,
    "adopted_properties": adopted,
    "residual_processes": orphans if orphans else "none matched the identity rules",
    "port_8080_release": "verified tcp+udp (real host)" if port_ok == "1" else "skipped (lab prefix without STS_PORT_CHECK_HOST)",
    "env_preservation": "existing project .env never modified by migration",
    "rollback": {
        "procedure": "stop+disable the replacement service, restore the adopted/backup properties if needed, and re-enable the previous unit ONLY through an explicit authorized rollback action",
        "unit_files_binary": "never deleted by the installer",
    },
    "completion": "completed",
}
out = os.path.join(migdir, "ookla-migration.json")
hist = {"migrations": []}
try:
    hist = json.load(open(out))
except Exception:
    pass
hist["migrations"].append(inv)
json.dump(hist, open(out, "w"), indent=1)
os.chmod(out, 0o644)
PYMIG
  echo "migration(ookla): inventory recorded: $MIGDIR/ookla-migration.json"
  return 0
}

ookla_migration_run || install_failed "legacy OoklaServer migration failed (see the report above; this run is rolled back — the migration inventory and backups survive at $MIGDIR)"

# ============================================================================
# STEP 4 — configuration: preserve existing (byte-for-byte) or generate the
# minimum valid config automatically; the Controller ALWAYS gets NodeActive=1.
# ----------------------------------------------------------------------------
# V19 Part 4.3 (canonical configuration architecture): a FRESH install
# RENDERS the role template (templates/env.controller / templates/env.node,
# fetched through the same pinned-release chain as the binary) instead of
# printf-generating a parallel .env. The templates are the actual
# configuration source; the rendered file is verified structurally against
# the selected template before the install proceeds.
# ============================================================================
ENV_TEMPLATE_TMP=""
fetch_env_template() { # $1=template name -> prints temp path
  local tmp src
  src="$(template_url "$1")"
  tmp="$(mktemp)"
  if ! fetch "$src" "$tmp"; then
    rm -f "$tmp"
    install_failed "template download failed: $1 (the role template is the configuration source — fail closed)"
  fi
  printf '%s' "$tmp"
}

render_env_from_template() { # $1=template path $2=dest, rest KEY=VALUE overrides
  # V20 5.1 — ATOMIC rendering: stage in the destination directory, render,
  # structurally validate, enforce mode 0600, then rename atomically. A
  # previous .env survives ANY failure untouched and a partially rendered
  # production .env is impossible (a crash mid-render only destroys the
  # staging file).
  local tpl="$1" dest="$2"; shift 2
  local tmp
  tmp="$(mktemp "${dest}.tmp.XXXXXX")" || install_failed "cannot stage .env rendering for $(basename "$dest") (fail closed)"
  python3 - "$tpl" "$tmp" "$@" <<'PYRENDER' || { rm -f "$tmp"; install_failed ".env rendering from $(basename "$tpl") failed (fail closed; any previous $(basename "$dest") is preserved)"; }
import sys
tpl, dest = sys.argv[1], sys.argv[2]
kv = {}
for a in sys.argv[3:]:
    k, _, v = a.partition("=")
    if k:
        kv[k] = v

def quote(v):
    if v == "" or any(c in v for c in ' \t"\''):
        return '"' + v.replace("\\", "\\\\").replace('"', '\\"') + '"'
    return v

lines = open(tpl).read().splitlines()
out, seen = [], set()
for line in lines:
    s = line.strip()
    if s.startswith("#") or "=" not in line:
        out.append(line)
        continue
    key = line.split("=", 1)[0].strip()
    if key in kv:
        out.append("%s=%s" % (key, quote(kv[key])))
        seen.add(key)
    else:
        out.append(line)
missing = [k for k in kv if k not in seen]
if missing:
    out.append("")
    out.append("# --- installer-rendered additions (keys not active in the template) ---")
    for k in missing:
        out.append("%s=%s" % (k, quote(kv[k])))
open(dest, "w").write("\n".join(out) + "\n")
PYRENDER
  # structural validation BEFORE the swap (V20 5.1: verify-then-rename)
  if ! verify_env_matches_template "$tpl" "$tmp"; then
    rm -f "$tmp"
    install_failed ".env structural verification failed for $(basename "$dest") (fail closed; any previous $(basename "$dest") is preserved)"
  fi
  chmod 600 "$tmp"
  # ATOMIC same-filesystem swap (mktemp staged in the destination directory)
  mv -f "$tmp" "$dest"
}

verify_env_matches_template() { # $1=template path $2=installed .env (V19 4.3.12)
  python3 - "$1" "$2" <<'PYVERIFY' || fail_invalid "rendered .env does not structurally match the release template $(basename "$1")"
import sys
tpl, env = sys.argv[1], sys.argv[2]
def active_keys(path):
    keys = set()
    for line in open(path):
        s = line.strip()
        if not s or s.startswith("#") or "=" not in s:
            continue
        keys.add(s.split("=", 1)[0].strip())
    return keys
missing = active_keys(tpl) - active_keys(env)
if missing:
    sys.stderr.write("missing template keys in rendered .env: %s\n" % sorted(missing))
    sys.exit(1)
PYVERIFY
}

repair_env_key_atomic() { # $1=key $2=value $3=comment — atomic, backed up, auditable
  local key="$1" val="$2" comment="$3" tmp backup
  # the KEY names the backup: two repairs in the same second (manifest +
  # socket) must not collide on one timestamped filename
  backup="$ENV_FILE.repair-$key.backup.$(date -u +%Y%m%dT%H%M%SZ)"
  cp -p "$ENV_FILE" "$backup" || install_failed "cannot back up .env before repair ($key)"
  tmp="$(mktemp)"
  {
    cat "$ENV_FILE"
    printf '# %s\n' "$comment"
    printf '%s=%s\n' "$key" "$val"
  } > "$tmp" || { rm -f "$tmp"; install_failed "cannot stage the .env repair"; }
  # validate the staged file parses without duplicate keys before the swap
  if env_kv "$tmp" | awk -F= -v k="$key" '$1 == k { n++ } END { exit !(n == 1) }'; then
    mv -f "$tmp" "$ENV_FILE" || { rm -f "$tmp"; install_failed "cannot apply the .env repair"; }
    echo "legacy .env repaired (atomic): $key added; backup: $backup"
  else
    rm -f "$tmp"
    install_failed ".env repair for $key failed validation (duplicate key) — left untouched, backup at $backup"
  fi
}

if [ "$ENV_EXISTED" = "0" ] || [ "$PROPS_EXISTED" = "0" ]; then
  echo "generating configuration (rendered from the release role template; advanced overrides may be edited AFTER a successful install)"
  [ "$ENV_EXISTED" = "0" ] || echo "exists (preserved): $ENV_FILE"
  [ "$PROPS_EXISTED" = "0" ] || echo "exists (preserved): $PROPS_FILE"
  if [ "$ENV_EXISTED" = "0" ]; then
    [ -f "$PROPS_FILE" ] || { fetch "$(template_url OoklaServer.properties)" "$PROPS_FILE" || install_failed "template download failed (properties)"; chmod 0644 "$PROPS_FILE"; CREATED_PROPS=1; }
    if [ "$ROLE_NAME" = "controller" ]; then
      [ -n "$OPT_ADVERTISE" ] || fail_invalid "controller: --advertise=<https://host:8080> required (the public controller endpoint)"
      [ -n "$OPT_TOKEN" ] || OPT_TOKEN="$(openssl rand -hex 24 2>/dev/null || head -c 24 /dev/urandom | xxd -p | tr -d '\n')"
      ENV_TEMPLATE_TMP="$(fetch_env_template env.controller)"
      render_env_from_template "$ENV_TEMPLATE_TMP" "$ENV_FILE" \
        "STS_CONTROL_TOKEN=$OPT_TOKEN" \
        "STS_ADVERTISE_ENDPOINT=$OPT_ADVERTISE" \
        "STS_MANIFEST_URL=https://github.com/smahud/SpeedtestServerSwarm/releases/download/${RELEASE_TAG}/manifest-linux-${ARCH_TAG}.json" \
        "STS_EXECUTOR_SOCKET=$EXEC_SOCKET" \
        $( [ -n "$OPT_BIND" ] && printf 'STS_BIND_HOST=%s' "$OPT_BIND" ) \
        $( [ -n "$PREFIX" ] && printf 'STS_ALLOW_PRIVATE_ENDPOINTS=1' )
      verify_env_matches_template "$ENV_TEMPLATE_TMP" "$ENV_FILE"
      rm -f "$ENV_TEMPLATE_TMP"
      echo "controller .env rendered from templates/env.controller (release $RELEASE_TAG)"
    else
      # V18 Part 12: the one-invocation installer COLLECTS missing required
      # inputs interactively on a TTY (with working defaults) instead of
      # documenting a command that needs undisclosed arguments. Non-TTY runs
      # (CI, curl|bash without a terminal, provisioning tools) keep the
      # explicit fail-closed CONFIG_INVALID — never a silent guess.
      # V44 controller-identity correction (2026-12-25): the canonical
      # Controller locator is VPS-0's own domain (CONTRACT §0.2.1 bootstrap
      # locator; addendum OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_).
      # controller.lumajangnetworks.my.id (V19 era) is SUPERSEDED.
      DEFAULT_MASTER="${STS_DEFAULT_MASTER:-https://speedtest.yapsidarussalam.or.id:8080}"
      if [ -n "$OPT_MASTER" ]; then
        master="$OPT_MASTER"
      elif [ -t 0 ]; then
        printf 'Controller locator [press Enter for %s]: ' "$DEFAULT_MASTER"
        IFS= read -r master || master=""
        [ -n "$master" ] || master="$DEFAULT_MASTER"
      else
        fail_invalid "node: --master=<controller locator> required (non-interactive run; the current fleet locator is $DEFAULT_MASTER)"
      fi
      if [ -n "$OPT_ADVERTISE" ]; then
        adv="$OPT_ADVERTISE"
      elif [ -t 0 ]; then
        guessed=""
        guessed="$(timeout 8 curl -4 -s https://ipinfo.io/ip 2>/dev/null | tr -dc '0-9.' || true)"
        [ -n "$guessed" ] || guessed="$(ip route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") {print $(i+1); exit}}')"
        if [ -n "$guessed" ]; then
          printf 'Public node endpoint [press Enter for http://%s:8080]: ' "$guessed"
          IFS= read -r adv || adv=""
          [ -n "$adv" ] || adv="http://${guessed}:8080"
        else
          printf 'Public node endpoint (http://<this-host>:8080): '
          IFS= read -r adv || adv=""
          [ -n "$adv" ] || fail_invalid "node: --advertise=<http://this.host:8080> required (auto-detection failed and no value entered)"
        fi
      else
        fail_invalid "node: --advertise=<http://this.host:8080> required (non-interactive run)"
      fi
      ENV_TEMPLATE_TMP="$(fetch_env_template env.node)"
      render_env_from_template "$ENV_TEMPLATE_TMP" "$ENV_FILE" \
        "NodeName=${OPT_NAME:-SpeedtestNode}" \
        "NodeAddress=${OPT_ADDRESS:-undisclosed}" \
        "NodeCity=${OPT_CITY:-Unknown}" \
        "NodeProvince=${OPT_PROVINCE:-Unknown}" \
        "NodeCountry=${OPT_COUNTRY:-Indonesia}" \
        "STS_MASTER_API=$master" \
        "STS_ADVERTISE_ENDPOINT=$adv" \
        "STS_MANIFEST_URL=https://github.com/smahud/SpeedtestServerSwarm/releases/download/${RELEASE_TAG}/manifest-linux-${ARCH_TAG}.json" \
        "STS_EXECUTOR_SOCKET=$EXEC_SOCKET" \
        $( [ -n "$OPT_BIND" ] && printf 'STS_BIND_HOST=%s' "$OPT_BIND" ) \
        $( [ -n "$PREFIX" ] && printf 'STS_ALLOW_PRIVATE_ENDPOINTS=1' )
      verify_env_matches_template "$ENV_TEMPLATE_TMP" "$ENV_FILE"
      rm -f "$ENV_TEMPLATE_TMP"
      echo "node .env rendered from templates/env.node (release $RELEASE_TAG)"
    fi
    chmod 600 "$ENV_FILE"
    CREATED_ENV=1
  fi
fi
if [ "$ENV_EXISTED" = "1" ]; then
  echo "existing .env present — preserving byte-for-byte; legacy-key repair below when needed"
fi
# V19 Part 4.3.7: the legacy-key repair runs for ANY existing .env missing
# the mandatory keys (both-present case AND the mixed props-regeneration
# case), atomically, backed up, auditable.
if [ "$ENV_EXISTED" = "1" ]; then
  if ! env_key_present "$ENV_FILE" STS_MANIFEST_URL; then
    repair_env_key_atomic STS_MANIFEST_URL "https://github.com/smahud/SpeedtestServerSwarm/releases/download/${RELEASE_TAG}/manifest-linux-${ARCH_TAG}.json" "P0-D repair: signed-update manifest channel (added by the installer rerun)"
  fi
  if ! env_key_present "$ENV_FILE" STS_EXECUTOR_SOCKET; then
    repair_env_key_atomic STS_EXECUTOR_SOCKET "$EXEC_SOCKET" "P0-C repair: local privileged executor socket (added by the installer rerun)"
  fi
fi

# ---- validate .env as DATA (never source it) ----
declare -A ENVS=()
invalid=""
while IFS='=' read -r key rest; do
  case "$key" in
    '#'*) continue ;;
  esac
  if [ "$key" = "" ]; then continue; fi
  key="$(printf '%s' "$key" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  if [ -z "$key" ]; then continue; fi
  val="${rest%$'\r'}"
  val="$(printf '%s' "$val" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  case "$val" in
    \"*\") val="${val#\"}"; val="${val%\"}" ;;
    \'*\') val="${val#\'}"; val="${val%\'}" ;;
  esac
  if [ -n "${ENVS[$key]+x}" ]; then
    invalid="duplicate key: $key"
    break
  fi
  ENVS["$key"]="$val"
done < <(env_kv "$ENV_FILE")

[ -z "$invalid" ] || fail_invalid "$invalid"
[ ${#ENVS[@]} -gt 0 ] || fail_invalid ".env has no settings"

role_env="${ENVS[STS_ROLE]:-}"
if [ "$ROLE_NAME" = "controller" ] && [ "$role_env" != "controller" ]; then
  fail_invalid ".env STS_ROLE=${role_env:-<empty>} but the controller installer was used"
fi
if [ "$ROLE_NAME" = "node" ] && [ "$role_env" != "node" ]; then
  fail_invalid ".env STS_ROLE=${role_env:-<empty>} but the node installer was used"
fi

bad_field() {
  local v="$1"
  [ ${#v} -gt 128 ] && return 0
  printf '%s' "$v" | LC_ALL=C grep -q $'[|\x01-\x1f\x7f]' && return 0
  return 1
}

if [ "$ROLE_NAME" = "node" ]; then
  for f in NodeName NodeAddress NodeCity NodeProvince NodeCountry; do
    v="${ENVS[$f]:-}"
    [ -z "$v" ] && fail_invalid "$f is empty (required for node identity/inventory)"
    bad_field "$v" && fail_invalid "$f has unsafe characters or exceeds 128 chars"
  done
  for f in STS_MASTER_API STS_ADVERTISE_ENDPOINT; do
    v="${ENVS[$f]:-}"
    [ -z "$v" ] && fail_invalid "$f is required"
    bad_field "$v" && fail_invalid "$f has unsafe characters"
  done
  if [ -n "${ENVS[STS_TRUST_PUB]:-}" ]; then
    printf '%s' "${ENVS[STS_TRUST_PUB]}" | grep -qE '^[0-9a-fA-F]{64}$' \
      || fail_invalid "STS_TRUST_PUB must be 64 hex chars (controller signer pubkey)"
  fi
else
  [ -z "${ENVS[STS_CONTROL_TOKEN]:-}" ] && fail_invalid "STS_CONTROL_TOKEN is required (operator admin bearer)"
  [ -z "${ENVS[STS_ADVERTISE_ENDPOINT]:-}" ] && fail_invalid "STS_ADVERTISE_ENDPOINT is required (discovery seed)"
  na="${ENVS[NodeActive]:-}"
  case "$na" in
    "1") ;;
    ""|"0") fail_invalid "production Controllers are always controller+node: NodeActive=1 is mandatory (P0-INSTALL-04)" ;;
    *) fail_invalid "NodeActive=$na (valid: 1)" ;;
  esac
fi

# ============================================================================
# V31 AUD-11/12 — SAN coverage gate helper: parse the SAN extension from the
# certificate -text dump instead of trusting `openssl x509 -checkhost` exit
# codes (live V28b §7.2 evidence, 2026-12-18: OpenSSL 3.0.22 ALWAYS exits 0
# on -checkhost mismatch — VPS-2 passed with an IP advertise + domain cert —
# while 3.5.10 enforces; exit codes are version-dependent and must not gate).
# Matching rules: DNS SANs and IP SANs are checked SEPARATELY (an IP literal
# must be covered by an IP SAN, never by a same-text DNS SAN, and vice versa;
# IPv4/IPv6 literals are compared canonically), a hostname matches an exact
# DNS SAN or a single leftmost-label wildcard, and the subject CN is NOT a
# fallback (SAN-only, fail closed). rc 0 = covered, rc 1 = not covered,
# rc 2 = unparseable/no SAN extension (also refused by the caller).
# ============================================================================
tls_san_covers() { # $1 = `openssl x509 -noout -text` dump file, $2 = advertised host
  python3 - "$1" "$2" <<'PY'
import ipaddress, sys
try:
    text = open(sys.argv[1], encoding="utf-8", errors="replace").read()
except OSError:
    sys.exit(2)
host = sys.argv[2].strip()
if host.endswith(".") and len(host) > 1:
    host = host[:-1]  # one trailing dot is legal in hostnames; normalize
if not host:
    sys.exit(2)
lines = text.splitlines()
header = idx = None
for i, ln in enumerate(lines):
    if "Subject Alternative Name" in ln:
        header, idx = ln, i
        break
if idx is None:
    sys.exit(2)  # no SAN extension: cannot cover anything -> fail closed
base_indent = len(header) - len(header.lstrip())
entries = []
for ln in lines[idx + 1:]:
    if not ln.strip():
        break
    indent = len(ln) - len(ln.lstrip())
    if indent <= base_indent:  # next extension / section reached
        break
    entries.append(ln.strip())
if not entries:
    sys.exit(2)
dns_names, ip_addrs = [], []
for raw in " ".join(entries).split(","):
    entry = raw.strip()
    if not entry:
        continue
    if entry[:4].upper() == "DNS:":
        dns_names.append(entry[4:].strip().lower().rstrip("."))
        continue
    ip = None
    lowered = entry.lower()
    if lowered.startswith("ip address:"):
        ip = entry[len("ip address:"):]
    elif lowered.startswith("ip:"):
        ip = entry[len("ip:"):]
    elif ":" in entry:
        ip = entry  # e.g. "IP Address 2001:db8::1" (colon-separated forms)
    if ip is not None:
        try:
            ip_addrs.append(ipaddress.ip_address(ip.strip()))
        except ValueError:
            pass  # unparsable IP SAN cannot cover -> ignore
    # other SAN types (email, URI, otherName) cannot cover a host
def _is_ip_literal(s):
    try:
        ipaddress.ip_address(s)
        return True
    except ValueError:
        return False
if _is_ip_literal(host):
    want = ipaddress.ip_address(host)  # canonicalizes the literal
    sys.exit(0 if any(want == x for x in ip_addrs) else 1)
h = host.lower()
for pattern in dns_names:
    if pattern.startswith("*."):
        suffix = pattern[1:]  # ".example.com"
        if h.endswith(suffix) and "." not in h[: -len(suffix)]:
            sys.exit(0)  # exactly one label left of the wildcard suffix
    elif pattern == h:
        sys.exit(0)
sys.exit(1)
PY
}

# properties: 8080 mandatory (single port authority)
tcp_ports="$(grep -E '^[[:space:]]*OoklaServer\.tcpPorts[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
[ -n "$tcp_ports" ] || fail_invalid "OoklaServer.tcpPorts missing in $PROPS_FILE"
case ",$tcp_ports," in
  *,8080,*) : ;;
  *) fail_invalid "OoklaServer.tcpPorts must include 8080 (got: $tcp_ports)" ;;
esac

# TLS pair validation BEFORE any mutation (F21 + V19 Part 5.2):
#   1. placeholder values are rejected (the official reference file ships
#      ACTIVE <change_to_...> placeholders — they are never valid config);
#   2. readability (F21, unchanged);
#   3. an ACTIVE pair must MATCH (certificate <-> private key) and be valid
#      (not expired) — a mismatched/expired pair would otherwise silently
#      downgrade the daemon to a SELF-SIGNED certificate at runtime;
#   4. an https:// advertise endpoint REQUIRES a valid configured pair
#      (production locators are only advertised over verifiable TLS).
tls_cert="$(grep -E '^[[:space:]]*openSSL\.server\.certificateFile[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
tls_key="$(grep -E '^[[:space:]]*openSSL\.server\.privateKeyFile[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
for tlsval in "$tls_cert" "$tls_key"; do
  case "$tlsval" in
    *"<"*|*"change_to_"*)
      fail_invalid "TLS placeholder value is ACTIVE in OoklaServer.properties ($tlsval) — comment the pair out or point it at real files (placeholders are never valid production config)" ;;
  esac
done
if [ -n "$tls_cert" ] && [ ! -r "$tls_cert" ]; then
  fail_invalid "TLS certificate unreadable: $tls_cert (no mutation performed)"
fi
if [ -n "$tls_key" ] && [ ! -r "$tls_key" ]; then
  fail_invalid "TLS private key unreadable: $tls_key (no mutation performed)"
fi
if [ -n "$tls_cert" ] && [ -n "$tls_key" ]; then
  # pair matching + expiry (V19 5.2): both must parse, the public keys must
  # match, and the leaf certificate must not be expired.
  cert_pub="$(mktemp)"; key_pub="$(mktemp)"; cert_txt="$(mktemp)"
  tls_tmp_cleanup() { rm -f "$cert_pub" "$key_pub" "$cert_txt"; }
  if ! openssl x509 -in "$tls_cert" -noout -text >"$cert_txt" 2>/dev/null; then
    tls_tmp_cleanup; fail_invalid "TLS certificate does not parse: $tls_cert (no mutation performed)"
  fi
  if ! openssl x509 -in "$tls_cert" -noout -pubkey >"$cert_pub" 2>/dev/null; then
    tls_tmp_cleanup; fail_invalid "TLS certificate public key unreadable: $tls_cert"
  fi
  if ! openssl pkey -in "$tls_key" -pubout >"$key_pub" 2>/dev/null; then
    tls_tmp_cleanup; fail_invalid "TLS private key does not parse: $tls_key"
  fi
  if ! cmp -s "$cert_pub" "$key_pub"; then
    tls_tmp_cleanup; fail_invalid "TLS certificate and private key do NOT match ($tls_cert vs $tls_key) — refusing (runtime would silently fall back to a self-signed certificate)"
  fi
  if openssl x509 -in "$tls_cert" -noout -checkend 86400 >/dev/null 2>&1; then
    : # expires more than 24h away: OK
  else
    tls_tmp_cleanup; fail_invalid "TLS certificate is EXPIRED or expires within 24h: $tls_cert — renew before installing (no silent self-signed downgrade)"
  fi
  # V20 5.3 — certificate SAN must cover the ADVERTISED hostname:
  # otherwise every client fails TLS validation. V31 AUD-11/12: matching no
  # longer trusts `openssl x509 -checkhost` exit codes (inert on OpenSSL
  # 3.0.x per the live V28b §7.2 finding, enforced on 3.5.x); the SAN list is
  # parsed from the already captured -text dump via tls_san_covers with DNS
  # and IP SANs handled separately, and https://[2001:db8::1]:8080 now
  # advertises host 2001:db8::1 (the old `%%:*` truncation produced "[2001").
  adv_url="${ENVS[STS_ADVERTISE_ENDPOINT]:-}"
  if [ -n "$adv_url" ]; then
    adv_host="${adv_url#*://}"; adv_host="${adv_host%%/*}"; adv_host="${adv_host%%\?*}"; adv_host="${adv_host%%\#*}"
    case "$adv_host" in
      "["*"]"*) adv_host="${adv_host#\[}"; adv_host="${adv_host%%\]*}" ;;
      "["*)     tls_tmp_cleanup; fail_invalid "malformed STS_ADVERTISE_ENDPOINT host (unterminated '['): $adv_url (no mutation performed)" ;;
      *)        adv_host="${adv_host%%:*}" ;;
    esac
    if [ -n "$adv_host" ] && ! tls_san_covers "$cert_txt" "$adv_host"; then
      tls_tmp_cleanup; fail_invalid "TLS certificate SAN does not cover the advertised hostname '$adv_host' ($tls_cert) — clients would fail TLS validation; refusing (no mutation performed)"
    fi
  fi
  tls_notafter="$(openssl x509 -in "$tls_cert" -noout -enddate 2>/dev/null | cut -d= -f2-)"
  # V31 AUD-10: this success path used to call an undefined `trap_no`
  # (V19-era merge leftover, live on the v1.6.0-beta.2 channel): bash
  # printed "command not found" to stderr on every install with an ACTIVE
  # TLS pair (exit 0 — invisible to exit-code assertions) and the three
  # mktemp TLS scratch files leaked. Every failure path already cleans up
  # via tls_tmp_cleanup; the success path now does the same.
  tls_tmp_cleanup
  echo "preflight: TLS pair valid and matching (expires: ${tls_notafter:-unknown})"
fi
# https advertise endpoints require the configured pair (V19 5.2)
adv_scheme="${ENVS[STS_ADVERTISE_ENDPOINT]:-}"
adv_scheme="${adv_scheme%%://*}"
if [ "${ENVS[STS_ADVERTISE_ENDPOINT]:-}" != "" ] && [ "${adv_scheme}" = "https" ] && [ -z "$tls_cert" -o -z "$tls_key" ]; then
  fail_invalid "STS_ADVERTISE_ENDPOINT is https:// but no TLS pair is configured in OoklaServer.properties — production HTTPS locators are advertised only with a verified certificate pair"
fi
echo "preflight: role OK, required fields OK, 8080 present, TLS pair readable"

# ============================================================================
# STEP 5 — trust bootstrap (node): VERIFIED anchor pin + capture the signed
# discovery's network_id + admin_pub (fleet-bound consent + executor anchor).
# Runs BEFORE any service mutation. (Controller role: it IS the authority.)
# ============================================================================
NET_ID="${STS_LAB_NETWORK_ID:-}" # LOUD LAB hook: asset-verification cases; production captures net-* from the VERIFIED discovery
ADMIN_PUB=""
bootstrap_trust_anchor() {
  [ "$ROLE_NAME" = "node" ] || return 0
  if [ -n "${ENVS[STS_TRUST_PUB]:-}" ]; then
    echo "trust anchor: operator-provided STS_TRUST_PUB (validated)"
  fi
  if [ "${STS_TRUST_BOOTSTRAP:-}" = "off" ]; then
    err "WARNING: STS_TRUST_BOOTSTRAP=off — controller trust anchor NOT pinned (LAB ONLY): P2P gossip stays disabled and the node syncs with the controller only"
    return 0
  fi
  local master="${ENVS[STS_MASTER_API]:-}"
  case "$master" in
    https://*) : ;;
    http://*)
      # V50-S7 (V49-Q2 item 2): TOFU over plain HTTP previously WARNED and
      # proceeded — an on-path attacker could substitute its own key during
      # first bootstrap. It now FAILS CLOSED unless the operator pinned the
      # controller signer out-of-band (STS_TRUST_PUB) or explicitly took
      # the risk (STS_ALLOW_HTTP_TOFU=1, labs/emergency only).
      if [ -z "${ENVS[STS_TRUST_PUB]:-}" ] && [ "${STS_ALLOW_HTTP_TOFU:-}" != "1" ]; then
        fail_invalid "trust bootstrap: STS_MASTER_API uses plain HTTP and no STS_TRUST_PUB is pinned — TOFU over unencrypted transport is REFUSED (V50-S7). Pin the controller signer out-of-band (STS_TRUST_PUB, 64 hex), or use an https:// locator; labs/emergency override: STS_ALLOW_HTTP_TOFU=1"
      fi
      err "WARNING: STS_MASTER_API uses plain HTTP with an operator-pinned anchor — the anchor fetch transport is NOT encrypted; the pinned key fingerprint was verified out-of-band by the operator" ;;
    *) fail_invalid "trust bootstrap: STS_MASTER_API must start with http:// or https:// (got: ${master:-<empty>})" ;;
  esac
  local doc pem payload sigfile pubhex netfile adminfile
  doc="$(mktemp)"; pem="$(mktemp)"; payload="$(mktemp)"; sigfile="$(mktemp)"; pubhex="$(mktemp)"; netfile="$(mktemp)"; adminfile="$(mktemp)"
  local -a curl_args=(-fsS -m 20)
  [ "${STS_TLS_SKIP_VERIFY:-}" = "1" ] && curl_args+=(-k)
  if ! curl "${curl_args[@]}" -o "$doc" "$master/swarm/v1/discovery"; then
    rm -f "$doc" "$pem" "$payload" "$sigfile" "$pubhex" "$netfile" "$adminfile"
    fail_invalid "trust bootstrap: cannot reach $master/swarm/v1/discovery — set STS_TRUST_PUB manually and rerun"
  fi
  if ! python3 - "$doc" "$pem" "$payload" "$sigfile" "$pubhex" "$master" "$netfile" "$adminfile" <<'PY'
import json, sys, base64, binascii, time
doc, pem, payload, sigfile, pubhex, master, netfile, adminfile = sys.argv[1:9]
env = json.load(open(doc))
pub = env.get("signer_pub")
if not isinstance(pub, str) or len(pub) != 64:
    sys.stderr.write("discovery envelope carries no signer_pub (controller predates the V10 bootstrap surface)\n")
    sys.exit(1)
try:
    raw = binascii.unhexlify(pub)
except Exception:
    sys.stderr.write("signer_pub is not valid hex\n")
    sys.exit(1)
if len(raw) != 32:
    sys.exit(1)
der = bytes.fromhex("302a300506032b6570032100") + raw
b = base64.b64encode(der).decode()
open(pem, "w").write("-----BEGIN PUBLIC KEY-----\n" +
                     "\n".join(b[i:i+64] for i in range(0, len(b), 64)) +
                     "\n-----END PUBLIC KEY-----\n")
pb = env.get("payload_b64", "")
try:
    raw_payload = base64.b64decode(pb, validate=True)
except Exception:
    sys.exit(1)
try:
    inner = json.loads(raw_payload)
except Exception:
    sys.exit(1)
advertised = inner.get("master_api", "")
if advertised.rstrip("/") != master.rstrip("/"):
    sys.stderr.write("advertised master_api %r != configured STS_MASTER_API %r\n" % (advertised, master))
    sys.exit(1)
exp = inner.get("expires_at")
if isinstance(exp, (int, float)) and exp < time.time():
    sys.stderr.write("discovery document expired\n")
    sys.exit(1)
net = inner.get("network_id", "")
if not isinstance(net, str) or not net.startswith("net-"):
    sys.stderr.write("discovery document carries no canonical network_id\n")
    sys.exit(1)
admin = inner.get("admin_pub", "")
if not isinstance(admin, str) or len(admin) != 64:
    sys.stderr.write("discovery document carries no admin_pub (controller predates the P0-C admin channel)\n")
    sys.exit(1)
try:
    open(payload, "wb").write(raw_payload)
    open(sigfile, "wb").write(base64.b64decode(env["signature"], validate=True))
    open(pubhex, "w").write(pub)
    open(netfile, "w").write(net)
    open(adminfile, "w").write(admin)
except Exception:
    sys.exit(1)
PY
  then
    rm -f "$doc" "$pem" "$payload" "$sigfile" "$pubhex" "$netfile" "$adminfile"
    fail_invalid "trust bootstrap: discovery document invalid (no signer_pub/admin_pub/network_id, bad payload or master_api mismatch) — set STS_TRUST_PUB manually and rerun"
  fi
  if ! openssl pkeyutl -verify -pubin -inkey "$pem" -rawin -in "$payload" -sigfile "$sigfile" >/dev/null 2>&1; then
    rm -f "$doc" "$pem" "$payload" "$sigfile" "$pubhex" "$netfile" "$adminfile"
    fail_invalid "trust bootstrap: discovery SIGNATURE INVALID — refusing to pin (possible tampering; set STS_TRUST_PUB manually after verifying with the controller operator)"
  fi
  local key fp net admin
  key="$(cat "$pubhex")"
  net="$(cat "$netfile")"
  admin="$(cat "$adminfile")"
  fp="$(printf '%s' "$key" | python3 -c 'import sys,hashlib;print(hashlib.sha256(bytes.fromhex("302a300506032b6570032100"+sys.stdin.read().strip())).hexdigest())')"
  rm -f "$doc" "$pem" "$payload" "$sigfile" "$pubhex" "$netfile" "$adminfile"
  if [ -z "${ENVS[STS_TRUST_PUB]:-}" ]; then
    {
      printf '# --- trust anchor bootstrapped by the installer (V10 §6.4) ---\n'
      printf '# fetched from %s ; Ed25519 signature verified over the signed\n' "$master"
      printf '# discovery payload; DER-SHA256 fingerprint: %s\n' "$fp"
      printf '# Verify out-of-band with the controller operator, or replace this\n'
      printf '# value with the operator-provided key and rerun.\n'
      printf 'STS_TRUST_PUB=%s\n' "$key"
    } >> "$ENV_FILE"
    chmod 600 "$ENV_FILE"
    ENVS[STS_TRUST_PUB]="$key"
  fi
  NET_ID="$net"
  ADMIN_PUB="$admin"
  echo "trust anchor: bootstrapped (verified) from $master"
  echo "  STS_TRUST_PUB=$key"
  echo "  DER SHA-256 fingerprint: $fp  (verify out-of-band with the controller operator)"
  echo "  network: $NET_ID   admin_pub: ${ADMIN_PUB:0:12}…"
}

bootstrap_trust_anchor

# ============================================================================
# STEP 6 — signed binary acquisition (F26, unchanged)
# ============================================================================
# install_trusted_manifest copies the LAST VERIFIED manifest + the embedded
# anchor into the ROOT-OWNED trust dir. Must run right after a successful
# verify_signed_manifest.
install_trusted_manifest() { # consumes $tmpmf while it is still alive
  mkdir -p "$TRUSTDIR" 2>/dev/null || true
  if [ -n "${STS_ANCHOR_FILE:-}" ] && [ -f "$STS_ANCHOR_FILE" ]; then
    cp -f "$STS_ANCHOR_FILE" "$TRUSTDIR/release.pub" 2>/dev/null || true
  else
    printf '%s\n' "$RELEASE_ANCHOR_PEM" > "$TRUSTDIR/release.pub" 2>/dev/null || true
  fi
  chmod 0644 "$TRUSTDIR/release.pub" 2>/dev/null || true
  if [ -n "${tmpmf:-}" ] && [ -s "${tmpmf:-}" ]; then
    cp -f "$tmpmf" "$TRUSTDIR/manifest-linux-$ARCH_TAG.json"
  fi
  chmod 0644 "$TRUSTDIR/manifest-linux-$ARCH_TAG.json" 2>/dev/null || true
}

setup_anchor

have_bin=0
[ -x "$BIN" ] && have_bin=1
need_bin=1
if [ "$have_bin" = "1" ]; then
  actual_sha="$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
  # V18-F16: prove the INSTALLED binary against the anchor the host
  # installed WITH (the trust dir's own manifest + release.pub). This is
  # what makes reruns across a signer ROTATION work: the old channel's
  # signature is verified by the old anchor (still in the trust dir), the
  # new channel's by the embedded anchor. Only a binary provable by
  # neither is treated as tampering.
  trusted_ok=0
  if [ -f "$TRUSTDIR/manifest-linux-$ARCH_TAG.json" ] && [ -f "$TRUSTDIR/release.pub" ]; then
    if verify_signed_manifest "$TRUSTDIR/manifest-linux-$ARCH_TAG.json" "$TRUSTDIR/release.pub" trust; then
      if [ "$actual_sha" = "$MF_SHA" ]; then
        trusted_ok=1
        echo "existing binary proven intact by its install-time trust record: $BIN"
      else
        err "CONFIG_INVALID: installed binary no longer matches the trusted signed manifest (tampering or uncontrolled replacement)"
        status_line CONFIG_INVALID
        exit 11
      fi
    fi
  fi
  if [ "$trusted_ok" = "0" ]; then
    echo "install-time trust record missing/invalid — re-verifying installed binary against the release channel"
    tmpmf="$(mktemp)"
    if ! fetch "$(manifest_url)" "$tmpmf"; then
      rm -f "$tmpmf"
      err "CONFIG_INVALID: cannot verify the installed binary (no trusted manifest, release channel unreachable)"
      status_line CONFIG_INVALID
      exit 11
    fi
    if ! verify_signed_manifest "$tmpmf"; then
      rm -f "$tmpmf"
      status_line CONFIG_INVALID
      exit 11
    fi
    if [ "$actual_sha" != "$MF_SHA" ]; then
      rm -f "$tmpmf"
      err "CONFIG_INVALID: installed binary does not match the SIGNED release manifest (tampering or uncontrolled replacement)"
      status_line CONFIG_INVALID
      exit 11
    fi
    mkdir -p "$TRUSTDIR" 2>/dev/null || true
    install_trusted_manifest
    rm -f "$tmpmf"
    echo "existing binary revalidated (release channel OK; trusted manifest repaired): $BIN"
  fi
# ---- strict SemVer 2.0.0 precedence (V49-U1, 2026-12-27) ---------------------
# Verbatim copy of auto-update.sh's F27 comparator (single-file deployment
# constraint: install-core.sh must stay standalone — CORE_SHA256-pinned —
# so it cannot source the updater). `sort -V` is NOT SemVer: it orders
# "1.6.0" BEFORE "1.6.0-beta.6" (a prerelease ABOVE its release), so the
# pre-V49 keep-decision silently took the "signed upgrade" path when a
# FINAL release was installed and the channel carried a PRERELEASE — a
# downgrade the updater itself would have refused (strict comparator +
# anti-rollback), bypassed through the installer's own swap.
semver_re='^([0-9]+)\.([0-9]+)\.([0-9]+)(-([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$'

semver_split() {
  local v="$1"
  [[ "$v" =~ $semver_re ]] || return 2
  local maj="${BASH_REMATCH[1]}" min="${BASH_REMATCH[2]}" pat="${BASH_REMATCH[3]}" pre="${BASH_REMATCH[5]}"
  local n
  for n in "$maj" "$min" "$pat"; do
    [[ "$n" =~ ^0[0-9] ]] && return 2
  done
  if [ -n "$pre" ]; then
    local id
    local IFS='.'
    for id in $pre; do
      [ -n "$id" ] || return 2
      if [[ "$id" =~ ^[0-9]+$ ]]; then
        [[ "$id" =~ ^0[0-9] ]] && return 2
      elif [[ ! "$id" =~ ^[0-9A-Za-z-]+$ ]]; then
        return 2
      fi
    done
  fi
  printf -v "$2" '%s' "$maj"
  printf -v "$3" '%s' "$min"
  printf -v "$4" '%s' "$pat"
  printf -v "$5" '%s' "$pre"
}

semver_id_class() { [[ "$1" =~ ^[0-9]+$ ]] && echo 0 || echo 1; }

semver_pre_cmp() {
  local a="$1" b="$2"
  if [ "$a" = "$b" ]; then echo 0; return 0; fi
  if [ -z "$a" ] && [ -n "$b" ]; then echo 1; return 0; fi
  if [ -n "$a" ] && [ -z "$b" ]; then echo -1; return 0; fi
  local ia=() ib=() x
  local IFS='.'
  for x in $a; do ia+=("$x"); done
  for x in $b; do ib+=("$x"); done
  local i len=${#ia[@]}; [ ${#ib[@]} -lt "$len" ] && len=${#ib[@]}
  local ca cb na nb
  for ((i=0; i<len; i++)); do
    if [ "${ia[$i]}" = "${ib[$i]}" ]; then continue; fi
    ca="$(semver_id_class "${ia[$i]}")"; cb="$(semver_id_class "${ib[$i]}")"
    if [ "$ca" -ne "$cb" ]; then
      [ "$ca" -lt "$cb" ] && echo -1 || echo 1
      return 0
    fi
    if [ "$ca" = "0" ]; then
      na=$((10#${ia[$i]})); nb=$((10#${ib[$i]}))
      [ "$na" -lt "$nb" ] && echo -1 || echo 1
      return 0
    fi
    [[ "${ia[$i]}" < "${ib[$i]}" ]] && echo -1 || echo 1
    return 0
  done
  [ ${#ia[@]} -lt ${#ib[@]} ] && echo -1 || echo 1
}

semver_cmp() {
  local a1 a2 a3 a4 b1 b2 b3 b4
  semver_split "$1" a1 a2 a3 a4 || { echo "install-core: malformed SemVer $1" >&2; return 2; }
  semver_split "$2" b1 b2 b3 b4 || { echo "install-core: malformed SemVer $2" >&2; return 2; }
  local f
  for f in 1 2 3; do
    local av bv
    eval "av=\$a$f; bv=\$b$f"
    if [ "$av" != "$bv" ]; then
      [ "$av" -lt "$bv" ] && echo -1 || echo 1
      return 0
    fi
  done
  semver_pre_cmp "$a4" "$b4"
}

  # version-aware decision (V18-F16 + V49-U1): a proven-intact binary
  # OLDER than the release channel takes the SIGNED UPGRADE path (download
  # + verify against the embedded anchor); NEWER is kept (no silent
  # downgrade); equal is the idempotent keep. Pre-V49 this decision used
  # `sort -V`, which is not SemVer (see the comparator block above): a
  # final release installed against a prerelease channel was judged
  # "older" and silently downgraded through the installer swap.
  installed_version="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- | sed -n 's/.*"version":"\([^"]*\)".*/\1/p' || true)"
  channel_version="$(expected_version)"
  # keep decision (V18-F16): a proven-intact installed binary is KEPT by
  # default; ONLY an older-than-channel binary takes the SIGNED upgrade
  # path below (the keep echo prints for the non-upgrade paths).
  need_bin=0
  if [ -n "$installed_version" ] && [ "$installed_version" != "$channel_version" ]; then
    cmp_result="$(semver_cmp "$installed_version" "$channel_version")" || cmp_result="malformed"
    case "$cmp_result" in
      -1)
        echo "installed binary $installed_version is older than the release channel $channel_version — taking the SIGNED upgrade path"
        need_bin=1
        ;;
      0|1)
        echo "NOTE: installed binary $installed_version is NEWER than or equal to this installer's release channel $channel_version — keeping the installed binary (no silent downgrade)"
        ;;
      *)
        # malformed version strings: FAIL CLOSED — keep the proven-intact
        # binary rather than guessing a direction the spec cannot express.
        echo "WARNING: installed version '$installed_version' or channel '$channel_version' is not valid SemVer — keeping the installed binary (fail closed)"
        ;;
    esac
  fi
  if [ "$need_bin" = "0" ]; then
    echo "existing binary kept: $BIN (version ${installed_version:-unknown})"
  fi
fi
if [ "$need_bin" = "1" ]; then
  echo "acquiring signed-verified binary for $ARCH_TAG ..."
  tmpbin="$(mktemp)"
  fetch "$(bin_url)" "$tmpbin" || { rm -f "$tmpbin"; install_failed "binary download failed"; }
  tmpmf="$(mktemp)"
  if ! fetch "$(manifest_url)" "$tmpmf"; then
    rm -f "$tmpbin" "$tmpmf"
    install_failed "signed manifest unavailable — refusing unverified artifact (fail closed)"
  fi
  if ! verify_signed_manifest "$tmpmf"; then
    rm -f "$tmpbin" "$tmpmf"
    install_failed "signed manifest verification failed (fail closed)"
  fi
  sha_src="$(bin_sha_file)"
  if [ -f "$sha_src" ]; then
    sidecar="$(awk '{print $1}' "$sha_src")"
    if [ -n "$sidecar" ] && [ "$sidecar" != "$MF_SHA" ]; then
      rm -f "$tmpbin" "$tmpmf"
      install_failed "sidecar checksum disagrees with the SIGNED manifest — refusing"
    fi
  fi
  actual="$(sha256sum "$tmpbin" | awk '{print $1}')"
  [ "$actual" = "$MF_SHA" ] || { rm -f "$tmpbin" "$tmpmf"; install_failed "artifact digest mismatch vs SIGNED manifest (got ${actual}, want ${MF_SHA})"; }
  chmod 0755 "$tmpbin"
  # V49-U3 (upgrade-path binary loss, 2026-12-27): on an UPGRADE rerun the
  # mv below used to overwrite the working binary with NO backup; any
  # later install_failed -> rollback_created rm -f'd $BIN, leaving the
  # host with NO binary at all (the updater's LKG protection exists only
  # in auto-update.sh). Back up the proven-intact previous binary first;
  # rollback_created restores it instead of deleting.
  UPGRADE_BACKUP=0
  if [ -f "$BIN" ]; then
    if cp -f "$BIN" "$STATE/binary.pre-upgrade" 2>/dev/null; then
      UPGRADE_BACKUP=1
      [ -f "$STATE/binary.sha256" ] && cp -f "$STATE/binary.sha256" "$STATE/binary.pre-upgrade.sha256" 2>/dev/null || true
      [ -f "$STATE/installed_version" ] && cp -f "$STATE/installed_version" "$STATE/binary.pre-upgrade.version" 2>/dev/null || true
      echo "previous binary backed up (rollback safety): $STATE/binary.pre-upgrade"
    else
      # V70-3E (master prompt Part 11.2 "last-known-good rollback" — audit
      # finding: the installer used to WARN and continue the upgrade without
      # a rollback copy): FAIL CLOSED. An existing installation must have its
      # rollback point before the swap; an upgrade without one is refused.
      # CREATED_BIN is still 0 here (the mv has not run), so the rollback
      # ledger leaves the intact old binary exactly as it was.
      install_failed "could not back up the existing binary before the upgrade swap — upgrade refused without a rollback copy (fail closed)"
    fi
  fi
  mv "$tmpbin" "$BIN"
  CREATED_BIN=1
  printf '%s\n' "$MF_SHA" > "$STATE/binary.sha256" 2>/dev/null || true
  install_trusted_manifest
  rm -f "$tmpmf"
  echo "binary verified (Ed25519-signed manifest OK): $BIN"
fi

installed_version="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')"
[ -n "$installed_version" ] && printf '%s\n' "$installed_version" > "$STATE/installed_version" 2>/dev/null || true

# ---- same-invocation consent write (P0-A) ----
consent_state="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- | sed -n 's/.*"consent":"\([^"]*\)".*/\1/p' || true)"
if [ "$consent_state" != "ok" ]; then
  if [ "$OPT_MIGRATE_EXISTING" = "1" ]; then
    extra_args=(--migrate-consent --approval-source "$APPROVAL_SOURCE" --approval-effective "$APPROVAL_EFFECTIVE")
    if [ "$ROLE_NAME" = "node" ]; then
      [ -n "$NET_ID" ] || fail_invalid "migration needs the canonical NetworkID (verified discovery or STS_LAB_NETWORK_ID)"
      extra_args+=(--network-id "$NET_ID")
    fi
    migout="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" "${extra_args[@]}" 2>&1)" \
      || { err "consent migration failed — CLI output follows:"; printf '%s\n' "$migout" >&2; install_failed "operator-approved consent migration failed"; }
    echo "consent migrated (operator decision $APPROVAL_SOURCE, effective $APPROVAL_EFFECTIVE; no prompt)"
    chown "$SYS_USER" "$STATE/consent.json" 2>/dev/null || err "note: consent chown skipped (root-run CLI on a fresh lab prefix)"
    if [ "$ROLE_NAME" = "controller" ]; then
      ADMIN_PUB="$(printf '%s\n' "$migout" | sed -n 's/.*MIGRATE_ADMIN_PUB=\([0-9a-f]\{64\}\).*/\1/p')"
      NET_ID="$(printf '%s\n' "$migout" | sed -n 's/.*MIGRATE_NETWORK_ID=\(net-[0-9a-f]\{8\}\).*/\1/p')"
      [ -n "$ADMIN_PUB" ] || install_failed "controller migration did not materialize the administration signer"
    fi
  else
    extra_args=(--accept-terms)
    if [ "$ROLE_NAME" = "node" ]; then
      [ -n "$NET_ID" ] || fail_invalid "node consent needs the canonical NetworkID from the VERIFIED signed discovery (lab: STS_LAB_NETWORK_ID)"
      extra_args+=(--network-id "$NET_ID")
    fi
    accout="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" "${extra_args[@]}" 2>&1)" \
      || { err "consent recording failed — CLI output follows:"; printf '%s\n' "$accout" >&2; install_failed "consent recording failed"; }
    echo "consent recorded (durable, identity- and network-bound, same invocation)"
    chown "$SYS_USER" "$STATE/consent.json" 2>/dev/null || err "note: consent chown skipped (root-run CLI on a fresh lab prefix)"
    if [ "$ROLE_NAME" = "controller" ]; then
      ADMIN_PUB="$(printf '%s\n' "$accout" | sed -n 's/.*MIGRATE_ADMIN_PUB=\([0-9a-f]\{64\}\).*/\1/p')"
      NET_ID="$(printf '%s\n' "$accout" | sed -n 's/.*MIGRATE_NETWORK_ID=\(net-[0-9a-f]\{8\}\).*/\1/p')"
      [ -n "$ADMIN_PUB" ] || install_failed "controller consent did not materialize the administration signer"
    fi
  fi
else
  echo "consent already OK (idempotent rerun)"
  if [ "$ROLE_NAME" = "controller" ] && [ -z "$ADMIN_PUB" ]; then
    # rerun after a prior install: the signer exists in the executor state
    if [ -f "$EXEC_STATE/admin_signer.json" ]; then
      ADMIN_PUB="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["priv"][-64:])' "$EXEC_STATE/admin_signer.json" 2>/dev/null || true)"
      NET_ID="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | sed -n 's/.*"consent_network":"\(net-[0-9a-f]\{8\}\)".*/\1/p' || true)"
    fi
  fi
fi

# ---- ROOT-OWNED privileged executor (P0-C): state + pinned anchor + unit --
if ! mkdir -p "$EXEC_STATE" "$EXEC_RUN" 2>/dev/null; then
  install_failed "cannot create the executor state/run dirs ($EXEC_STATE, $EXEC_RUN)"
fi
[ "$EXEC_STATE_EXISTED" = "0" ] && CREATED_EXEC_STATE=1
if [ "$ROLE_NAME" = "node" ]; then
  if [ -z "$ADMIN_PUB" ] && [ -n "${STS_LAB_ADMIN_PUB:-}" ]; then
    ADMIN_PUB="$STS_LAB_ADMIN_PUB" # LOUD LAB hook: asset-verification cases with STS_TRUST_BOOTSTRAP=off
    err "WARNING: STS_LAB_ADMIN_PUB used — LAB ONLY (production pins admin_pub from the VERIFIED signed discovery)"
  fi
  [ -n "$ADMIN_PUB" ] || fail_invalid "node executor anchor needs the controller administration public key (verified discovery admin_pub; this controller may predate the P0 channel)"
  anchor_role="node"
else
  [ -n "$ADMIN_PUB" ] || install_failed "controller executor anchor needs the administration signer public half (MIGRATE_ADMIN_PUB)"
  anchor_role="controller"
fi
python3 - "$EXEC_STATE/anchor.json.tmp" "$NET_ID" "$ADMIN_PUB" "$anchor_role" <<'PY'
import json, os, sys, time
path, net, admin, role = sys.argv[1:5]
doc = {"network_id": net, "admin_pub": admin, "role": role,
       "pinned_at": int(time.time()), "source": "installer"}
open(path, "w").write(json.dumps(doc))
os.chmod(path, 0o600)
PY
mv "$EXEC_STATE/anchor.json.tmp" "$EXEC_STATE/anchor.json" || install_failed "anchor write failed"
chmod 0600 "$EXEC_STATE/anchor.json" 2>/dev/null || true
[ -z "$NET_ID" ] && fail_invalid "executor anchor needs the canonical NetworkID"
echo "executor anchor pinned (role=$anchor_role, network=$NET_ID, admin_pub=${ADMIN_PUB:0:12}…)"

# system user + state ownership (F21 privilege split)
if [ "${STS_SKIP_USER:-0}" != "1" ] && ! id "$SYS_USER" >/dev/null 2>&1; then
  useradd --system --home-dir "$STATE" --shell /usr/sbin/nologin "$SYS_USER" \
    || install_failed "cannot create system user $SYS_USER"
  echo "system user created: $SYS_USER"
fi
chown -R "$SYS_USER" "$STATE" 2>/dev/null || err "note: chown $STATE skipped (lab?)"
chmod 0755 "$BINDIR"
chmod 0644 "$PROPS_FILE" 2>/dev/null || true   # daemon-readable, root-owned
chmod 0600 "$ENV_FILE" 2>/dev/null || true      # operator secret, root-owned

# V20 5.2 — secure TLS key permissions + DAEMON-identity read gate.
# The preflight above ran in the installer's context (typically root); the
# daemon runs as $SYS_USER. A root-readable-but-service-unreadable key would
# pass preflight and the runtime would silently fall back to a self-signed
# certificate. Strategy:
#   1. pairs under a directory THIS installer manage get secure ownership
#      root:$SYS_USER (key 0640, cert 0644) — never world-readable;
#   2. pairs elsewhere (e.g. /etc/letsencrypt) keep operator ownership and
#      are VERIFIED readable by the daemon identity before install proceeds
#      (fail closed with a remediation hint).
tls_mode_readable() { # $1=mode(octal) $2=file_uid $3=file_gid $4=user_uid $5=user_gid — pure permission math (unit-tested)
  local mode="$1" fuid="$2" fgid="$3" uuid="$4" ugid="$5" o g w
  o=$((8#${mode:0:1})); g=$((8#${mode:1:1})); w=$((8#${mode:2:1}))
  [ $((o & 4)) -ne 0 ] && [ "$fuid" = "$uuid" ] && return 0
  [ $((g & 4)) -ne 0 ] && [ "$fgid" = "$ugid" ] && return 0
  [ $((w & 4)) -ne 0 ] && return 0
  return 1
}
if [ -n "$tls_cert" ] && [ -n "$tls_key" ]; then
  case "$tls_cert" in
    "$WORKDIR"/*|"$STATE"/*|"$BINDIR"/*)
      chown "root:$SYS_USER" "$tls_cert" "$tls_key" 2>/dev/null || true
      chmod 0644 "$tls_cert" 2>/dev/null || true
      chmod 0640 "$tls_key" 2>/dev/null || true
      echo "TLS pair ownership secured: root:$SYS_USER 0644/0640 (installer-managed path)"
      ;;
  esac
  if [ "${STS_SKIP_USER:-0}" != "1" ] && id "$SYS_USER" >/dev/null 2>&1; then
    tls_service_ok=1
    if [ "$(id -u)" = "0" ]; then
      # authoritative live check (covers ACLs and any exotic grant)
      runuser -u "$SYS_USER" -- sh -c 'test -r "$1" && test -r "$2"' sh "$tls_cert" "$tls_key" 2>/dev/null || tls_service_ok=0
    else
      for f in "$tls_cert" "$tls_key"; do
        st_mode="$(stat -c '%a' "$f" 2>/dev/null)" || { tls_service_ok=0; break; }
        st_ug="$(stat -c '%u %g' "$f" 2>/dev/null)" || { tls_service_ok=0; break; }
        if ! tls_mode_readable "$st_mode" $(echo "$st_ug") "$(id -u "$SYS_USER")" "$(id -g "$SYS_USER")"; then
          # rescue path: an explicit ACL still grants read
          if command -v getfacl >/dev/null 2>&1 && getfacl -p -- "$f" 2>/dev/null | grep -q "^user:$SYS_USER:.*r"; then
            continue
          fi
          tls_service_ok=0
          break
        fi
      done
    fi
    if [ "$tls_service_ok" != "1" ]; then
      install_failed "TLS pair is NOT readable by the daemon service user $SYS_USER ($tls_cert / $tls_key) — grant read access (chgrp $SYS_USER + 0640, or setfacl -m u:$SYS_USER:r) and re-run; refusing to install a silent self-signed downgrade"
    fi
    echo "preflight: TLS pair readable by service user $SYS_USER (no silent self-signed downgrade)"
  else
    echo "preflight note: service user absent (lab) — TLS service-user readability gate skipped on this host"
  fi
fi

# ---- systemd units (daemon = least-privilege; executor = root) -------------
unit_content() {
  cat <<EOF
[Unit]
Description=SpeedtestServerSwarm ${ROLE_NAME}
Documentation=https://github.com/smahud/SpeedtestServerSwarm
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=${SYS_USER}
Group=${SYS_USER}
WorkingDirectory=${WORKDIR}
EnvironmentFile=${WORKDIR}/.env
ExecStart=${BIN} -config ${WORKDIR}/OoklaServer.properties -state ${STATE}
# lifecycle contract: unexpected exits restart automatically; CONFIG_INVALID
# (78) never restarts; an intentional systemctl stop is respected by systemd.
Restart=always
RestartPreventExitStatus=78
RestartSec=5s
# hardening (F21): non-root native/control plane; the service writes ONLY
# its state dir — the binary/config/workspace stay root-owned read-only.
NoNewPrivileges=yes
PrivateTmp=yes
ProtectHome=yes
ProtectSystem=strict
ReadWritePaths=${STATE}

[Install]
WantedBy=multi-user.target
EOF
}
unit_changed=1
if [ -f "$UNITFILE" ] && [ "$(cat "$UNITFILE")" = "$(unit_content)" ]; then
  unit_changed=0
fi
if [ "$unit_changed" = "1" ]; then
  mkdir -p "$(dirname "$UNITFILE")" || install_failed "cannot create unit directory"
  UNIT_PREV="$STATE/unit.prev"
  [ -f "$UNITFILE" ] && cp -f "$UNITFILE" "$UNIT_PREV" 2>/dev/null || true
  unit_content > "$UNITFILE" || install_failed "cannot write unit"
  CREATED_UNIT=1
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  echo "unit written: $UNITFILE"
else
  echo "unit unchanged: $UNITFILE"
fi

exec_group_arg=""
if [ "${STS_SKIP_USER:-0}" != "1" ] && [ -z "$PREFIX" ] && id "$SYS_USER" >/dev/null 2>&1; then
  exec_group_arg="-socket-group $SYS_USER"
else
  echo "executor socket: owner-only 0600 mode (lab/no-user path; the socket never becomes group-accessible without the real service user)"
fi
exec_unit_content() {
  cat <<EOF
[Unit]
Description=SpeedtestServerSwarm ${ROLE_NAME} privileged executor (P0-C)
Documentation=https://github.com/smahud/SpeedtestServerSwarm
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
# ROOT by design: this is the isolated privileged execution component
# (CONTRACT §7). It holds the administration anchor (and, on the controller
# host, the administration signer) and executes only Controller-signed,
# target-bound, expiring, replay-protected sealed tasks. The network-facing
# daemon stays unprivileged and can only reach it through the restricted
# unix socket.
ExecStart=${BIN} -executor -exec-state ${EXEC_STATE} -node-state ${STATE} -socket ${EXEC_SOCKET} ${exec_group_arg}
Restart=always
RestartSec=5s
# NOTE: intentionally NO sandboxing that would break arbitrary root-level
# OS administration (su/runuser/setuid transitions, /root and /tmp access
# are legitimate maintenance operations under the operator-delegated
# authority). The security boundary is the sealed task channel itself.
RuntimeDirectory=${EXEC_RUN##*/}
RuntimeDirectoryMode=0755

[Install]
WantedBy=multi-user.target
EOF
}
exec_unit_changed=1
if [ -f "$EXEC_UNITFILE" ] && [ "$(cat "$EXEC_UNITFILE")" = "$(exec_unit_content)" ]; then
  exec_unit_changed=0
fi
if [ "$exec_unit_changed" = "1" ]; then
  mkdir -p "$(dirname "$EXEC_UNITFILE")" || install_failed "cannot create executor unit directory"
  exec_unit_content > "$EXEC_UNITFILE" || install_failed "cannot write executor unit"
  CREATED_EXEC_UNIT=1
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  echo "executor unit written: $EXEC_UNITFILE"
else
  echo "executor unit unchanged: $EXEC_UNITFILE"
fi

# config fingerprints for idempotent reruns
MARKER="$STATE/.install-marker"
new_fp="$(sha256sum "$ENV_FILE" "$PROPS_FILE" 2>/dev/null | awk '{print $1}' | tr '\n' ' ')"
old_fp="$(cat "$MARKER" 2>/dev/null || true)"
files_changed=1
[ "$new_fp" = "$old_fp" ] && files_changed=0

"$SYSTEMCTL" enable "$EXEC_UNIT" >/dev/null 2>&1 || install_failed "systemctl enable failed (executor)"
"$SYSTEMCTL" enable "$UNIT_NAME" >/dev/null 2>&1 || install_failed "systemctl enable failed"

is_active() { "$SYSTEMCTL" is-active --quiet "$1" 2>/dev/null; }
# start the executor FIRST (the daemon probes it), then the daemon
if ! is_active "$EXEC_UNIT" || [ "$exec_unit_changed" = "1" ]; then
  "$SYSTEMCTL" restart "$EXEC_UNIT" 2>/dev/null || install_failed "executor service start failed"
  echo "executor service started: $EXEC_UNIT"
fi
if ! is_active "$UNIT_NAME" || [ "$files_changed" = "1" ] || [ "$unit_changed" = "1" ] || [ "$CREATED_BIN" = "1" ]; then
  "$SYSTEMCTL" restart "$UNIT_NAME" 2>/dev/null || install_failed "service start failed"
  [ "$CREATED_BIN" = "1" ] && echo "service restarted: binary upgraded this run ($UNIT_NAME)" || echo "service started: $UNIT_NAME"
else
  echo "service already active and config unchanged — no restart (idempotent)"
fi
printf '%s\n' "$new_fp" > "$MARKER" 2>/dev/null || true

# ============================================================================
# release channel (F20/F21): pinned updater + embedded anchor (unchanged)
# ============================================================================
UPDATER_SRC="${STS_UPDATER_SRC:-}"
[ -n "$UPDATER_SRC" ] || UPDATER_SRC="$(updater_url)"
mkdir -p "$TRUSTDIR" 2>/dev/null || true
want_updater_sha="${STS_UPDATER_SHA256:-$UPDATER_SHA256}"
install_updater() { # $1=source — verifies the pin then installs
  local tmpu; tmpu="$(mktemp)"
  if ! fetch "$1" "$tmpu"; then
    rm -f "$tmpu"
    return 1
  fi
  local got; got="$(sha256sum "$tmpu" | awk '{print $1}')"
  if [ -n "$want_updater_sha" ] && [ "$want_updater_sha" != "skip" ] && [ "$got" != "$want_updater_sha" ]; then
    rm -f "$tmpu"
    err "updater sha256 ${got} does not match the pinned ${want_updater_sha} — refusing (fail closed)"
    return 1
  fi
  chmod 0755 "$tmpu"
  mv -f "$tmpu" "$WORKDIR/auto-update.sh"
  return 0
}
if [ ! -f "$WORKDIR/auto-update.sh" ]; then
  if install_updater "$UPDATER_SRC"; then
    echo "role updater installed (sha256 pin verified): $WORKDIR/auto-update.sh"
  else
    install_failed "release-channel updater unavailable or unverified"
  fi
else
  got="$(sha256sum "$WORKDIR/auto-update.sh" | awk '{print $1}')"
  if [ -n "$want_updater_sha" ] && [ "$want_updater_sha" != "skip" ] && [ "$got" != "$want_updater_sha" ]; then
    if install_updater "$UPDATER_SRC"; then
      echo "role updater REPLACED (previous bytes failed the sha256 pin): $WORKDIR/auto-update.sh"
    else
      install_failed "installed updater failed the sha256 pin and the channel cannot repair it"
    fi
  else
    echo "role updater present (sha256 pin OK): $WORKDIR/auto-update.sh"
  fi
fi
if [ -n "${STS_ANCHOR_FILE:-}" ] && [ -f "$STS_ANCHOR_FILE" ]; then
  cp -f "$STS_ANCHOR_FILE" "$TRUSTDIR/release.pub" 2>/dev/null || true
else
  printf '%s\n' "$RELEASE_ANCHOR_PEM" > "$TRUSTDIR/release.pub"
fi
chmod 0644 "$TRUSTDIR/release.pub" 2>/dev/null || true
echo "release trust anchor installed (embedded, pinned): $TRUSTDIR/release.pub"

# P0-D: the signed-update timer is a mandatory managed capability, not an
# opt-in hidden behind an unset manifest URL. The .env generated above
# always carries STS_MANIFEST_URL; existing .env without it gets repaired
# on reruns by the operator (documented) — the timer itself stays explicit
# (--auto-update) because the Controller can also drive updates through the
# privileged task channel at any time.
if [ "$OPT_AUTO_UPDATE" = "1" ]; then
  TIMER_UNIT="${UNIT_NAME%.service}-update.timer"
  TIMER_SVC="${UNIT_NAME%.service}-update.service"
  mkdir -p "$(dirname "$UNITFILE")" || true
  cat > "$PREFIX/etc/systemd/system/$TIMER_SVC" <<EOF
[Unit]
Description=SpeedtestServerSwarm ${ROLE_NAME} signed update
[Service]
Type=oneshot
EnvironmentFile=${WORKDIR}/.env
ExecStart=${WORKDIR}/auto-update.sh
EOF
  cat > "$PREFIX/etc/systemd/system/$TIMER_UNIT" <<EOF
[Unit]
Description=Daily SpeedtestServerSwarm ${ROLE_NAME} signed update
[Timer]
OnCalendar=daily
Persistent=true
[Install]
WantedBy=timers.target
EOF
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  "$SYSTEMCTL" enable "$TIMER_UNIT" >/dev/null 2>&1 || true
  echo "signed-update timer installed (explicit --auto-update): $TIMER_UNIT"
fi

# ============================================================================
# VERIFICATION (real probes, no assumptions): native health, executor ping,
# verified enrollment — the ONLY valid success states are ENROLLED and
# CONTROLLER_PLUS_NODE (P0-INSTALL-03).
# ============================================================================
PROBE_HOST="${ENVS[STS_BIND_HOST]:-127.0.0.1}"
health_ok=0
for i in $(seq 1 30); do
  if curl -fsS -m 2 "http://${PROBE_HOST}:8080/swarm/v1/health" 2>/dev/null | grep -q '^ok$'; then
    health_ok=1; break
  fi
  sleep 1
done
[ "$health_ok" = "1" ] || install_failed "service did not become healthy on ${PROBE_HOST}:8080/swarm/v1/health"
echo "health: OK (http://${PROBE_HOST}:8080/swarm/v1/health)"

# BOTH roles run a native measurement plane now (P0-INSTALL-04)
native_ok=0
for i in $(seq 1 30); do
  if (
    exec 3<>"/dev/tcp/${PROBE_HOST}/8080" || exit 1
    printf 'HI\n' >&3
    IFS= read -r -t 3 line <&3 || exit 1
    case "$line" in HELLO\ *) exit 0 ;; *) exit 1 ;; esac
  ) 2>/dev/null; then native_ok=1; break; fi
  sleep 1
done
[ "$native_ok" = "1" ] || install_failed "native plane did not answer HI→HELLO on ${PROBE_HOST}:8080"
echo "native: OK (HI→HELLO on ${PROBE_HOST}:8080)"

# executor ping (privileged channel liveness + honest state)
ping_ok=0
ping_dbg=""
for i in $(seq 1 20); do
  ping_dbg="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -executor-ping 2>&1 | head -2)"
  # NOTE: the CLI logs the line (timestamped), so the match is unanchored
  if printf '%s\n' "$ping_dbg" | grep -q 'EXECUTOR_OK=1'; then
    ping_ok=1; break
  fi
  sleep 1
done
[ "$ping_ok" = "1" ] || { err "executor ping failed — CLI output follows:"; printf '%s\n' "$ping_dbg" >&2; install_failed "privileged executor did not answer the ping (unit: $EXEC_UNIT)"; }
echo "executor: OK (anchor pinned, acceptance enabled)"

# membership verification — the ONLY success states
enroll_wait="${STS_ENROLL_WAIT:-180}"
if [ "${STS_LAB_NO_ENROLL:-0}" = "1" ]; then
  err "WARNING: STS_LAB_NO_ENROLL=1 — LAB ONLY: skipping the enrollment verification gate (production NEVER sets this; P0 forbids pending-unenrolled success)"
  enroll_wait=0
fi

enrolled=0
if [ "$enroll_wait" -gt 0 ]; then
  deadline=$((SECONDS + enroll_wait))
  while [ $SECONDS -lt $deadline ]; do
    st="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- || true)"
    if [ "$ROLE_NAME" = "node" ]; then
      state="$(printf '%s' "$st" | sed -n 's/.*"agent_state":"\([^"]*\)".*/\1/p')"
      [ "$state" = "enrolled" ] && { enrolled=1; break; }
    else
      # controller+node: one member record (controller+node) + consent ok
      consent="$(printf '%s' "$st" | sed -n 's/.*"consent":"\([^"]*\)".*/\1/p')"
      idok="$(printf '%s' "$st" | sed -n 's/.*"identity_ok":\([a-z]*\).*/\1/p')"
      if [ "$consent" = "ok" ] && [ "$idok" = "true" ]; then
        if curl -fsS -m 3 "http://${PROBE_HOST}:8080/swarm/v1/discovery" 2>/dev/null | grep -q '"node_count":1\|"node_count":[1-9]'; then
          enrolled=1; break
        fi
      fi
    fi
    sleep 2
  done
  [ "$enrolled" = "1" ] || install_failed "verified enrollment did not complete within ${enroll_wait}s — rolling back (no NATIVE_READY_PENDING_ENROLLMENT success exists under P0)"
fi

echo
echo "== INSTALLATION COMPLETE ($ROLE_NAME) =="
if [ "$ROLE_NAME" = "controller" ]; then
  status_line CONTROLLER_PLUS_NODE
  echo "controller+node verified: control plane + native node on 8080, one member record"
  echo "admin view: curl -H 'Authorization: Bearer <STS_CONTROL_TOKEN>' http://127.0.0.1:8080/swarm/v1/members"
else
  status_line ENROLLED
  echo "agent state: enrolled (heartbeats + gossip active; verified this invocation)"
fi
exit 0
