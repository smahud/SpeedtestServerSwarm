#!/usr/bin/env bash
# ============================================================================
# SpeedtestServerSwarm — shared installer core (V3 §7 config-first flow)
# ----------------------------------------------------------------------------
# Invoked by the stable entrypoints install-controller.sh / install-node.sh:
#   installer/install-core.sh <controller|node> [options] RESUME_CMD=<cmd>
#
# FIRST-RUN ALGORITHM (operator's latest instruction, overrides V2):
#   1. Resolve the deterministic dedicated workspace for the role and create
#      it first. All project files live there; configs are never tracked
#      with secrets.
#   2. Check for .env AND OoklaServer.properties in that directory. If
#      either is absent, download/create only the missing official-format
#      template(s). Existing files are preserved byte-for-byte. Download
#      failure stops visibly — no partial install.
#   3. If any file was prepared on this run, stop in CONFIG_REQUIRED: print
#      both absolute paths, an edit checklist, and the SAME resume command.
#      No service install/start, enrollment, user creation, privilege grant,
#      firewall change, or destructive action happens before both files are
#      valid. Preparing workspace/templates only is allowed.
#   4. On rerun (or first run with both present), validate both files as
#      DATA (dotenv is parsed, never sourced): role, required identity /
#      location / consent, ports (8080 mandatory), conflicts, OS/arch,
#      artifact authenticity. Invalid config stops without modifying any
#      live service.
#   5. Only then: install the verified binary, provision directories /
#      permissions / unit, enable+start automatically, and verify real
#      health and enrollment status.
#   6. Rerun on a valid installed host is idempotent: no environment
#      truncation, no new identity, no duplicate units, no unnecessary
#      restart; deliberate user config changes are protected.
#
# STATUS OUTPUT (single machine-readable line) + EXIT CODES:
#   STATUS=CONFIG_REQUIRED                  exit 10
#   STATUS=CONFIG_INVALID                    exit 11
#   STATUS=INSTALL_FAILED                   exit 12
#   STATUS=CONSENT_REQUIRED                  exit 10
#   STATUS=CONTROLLER_READY / _PLUS_NODE     exit 0
#   STATUS=NATIVE_READY_PENDING_ENROLLMENT   exit 0
#   STATUS=ENROLLED                         exit 0
# Uninstall (--uninstall [--purge])           exit 0
#
# TEST HOOKS (documented; used by tests/installer — never needed in prod):
#   STS_INSTALLER_PREFIX  relocate ALL absolute paths under this prefix
#   STS_SYSTEMCTL         systemctl binary/shim to use
#   STS_ASSET_DIR         local release asset dir (binary + .sha256 + templates)
#   STS_SKIP_USER         skip system user creation (lab)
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
OPT_ADMIN_AUTH=0
OPT_UNINSTALL=0
OPT_PURGE=0
OPT_AUTO_UPDATE=0
for a in "$@"; do
  case "$a" in
    --accept-terms)     OPT_ACCEPT_TERMS=1 ;;
    --admin-authorized) OPT_ADMIN_AUTH=1 ;;
    --uninstall)        OPT_UNINSTALL=1 ;;
    --purge)            OPT_PURGE=1 ;;
    --auto-update)      OPT_AUTO_UPDATE=1 ;; # explicit opt-in: daily signed-update timer
    *) printf 'unknown option: %s\n' "$a" >&2; exit 11 ;;
  esac
done

# ---- role layout -----------------------------------------------------------
if [ "$ROLE_ARG" = "controller" ]; then
  ROLE_NAME="controller"
  WORKDIR_DEF="/opt/speedtestserver"; STATE_DEF="/var/lib/speedtestserver"
  UNIT_NAME="speedtestserver.service"; SYS_USER="speedtestserver"
  TEMPLATE_ENV="env.controller"
else
  ROLE_NAME="node"
  WORKDIR_DEF="/opt/speedtestserver-node"; STATE_DEF="/var/lib/speedtestserver-node"
  UNIT_NAME="speedtestserver-node.service"; SYS_USER="speedtestserver-node"
  TEMPLATE_ENV="env.node"
fi

PREFIX="${STS_INSTALLER_PREFIX:-}"
WORKDIR="$PREFIX$WORKDIR_DEF"
STATE="$PREFIX$STATE_DEF"
BINDIR="$WORKDIR/bin"
UNITFILE="$PREFIX/etc/systemd/system/$UNIT_NAME"
SYSTEMCTL="${STS_SYSTEMCTL:-systemctl}"
TEMPLATE_BASE="${STS_ASSET_DIR:-}"
RELEASE_TAG="${STS_RELEASE_TAG:-v1.4.0-beta.1}"
ENV_FILE="$WORKDIR/.env"
PROPS_FILE="$WORKDIR/OoklaServer.properties"
BIN="$BINDIR/speedtestserver"

status_line() { printf 'STATUS=%s\n' "$1"; }
err() { printf 'install-core: %s\n' "$*" >&2; }

# ---- sources ----------------------------------------------------------------
template_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/%s' "$TEMPLATE_BASE" "$1"; return; fi
  printf 'https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/%s/templates/%s' "$RELEASE_TAG" "$1"
}
bin_url() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/speedtestserver-linux-%s' "$TEMPLATE_BASE" "$ARCH_TAG"; return; fi
  printf 'https://github.com/smahud/SpeedtestServerSwarm/releases/download/%s/speedtestserver-linux-%s' "$RELEASE_TAG" "$ARCH_TAG"
}
bin_sha_file() {
  if [ -n "$TEMPLATE_BASE" ]; then printf '%s/speedtestserver-linux-%s.sha256' "$TEMPLATE_BASE" "$ARCH_TAG"; return; fi
  printf 'speedtestserver-linux-%s.sha256' "$ARCH_TAG" # fetched via curl below
}
fetch() { # $1=source(file path|URL) $2=dest — fails visibly, never partial
  local src="$1" dest="$2"
  if [ -f "$src" ]; then cp "$src" "$dest"; return $?; fi
  curl -fsSL --retry 2 -o "$dest" "$src"
}

# env_kv: print KEY=VALUE pairs (quotes stripped) from an .env file, one per
# line — DATA parsing only (no sourcing). Used to pass env to child binaries.
env_kv() { # $1 = .env path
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

run_with_env() { # $1=.env path, rest = command — run command with the parsed env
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

# ============================================================================
# UNINSTALL (project-owned paths only; state/config preserved unless --purge)
# ============================================================================
if [ "$OPT_UNINSTALL" = "1" ]; then
  echo "== Uninstalling $ROLE_NAME (project paths only) =="
  if [ -f "$UNITFILE" ]; then
    "$SYSTEMCTL" stop "$UNIT_NAME" 2>/dev/null || true
    # best-effort signed leave announcement BEFORE removing the binary
    if [ -x "$BIN" ] && [ -f "$ENV_FILE" ]; then
      run_with_env "$ENV_FILE" "$BIN" -state "$STATE" --leave >/dev/null 2>&1 || true
    fi
    "$SYSTEMCTL" disable "$UNIT_NAME" 2>/dev/null || true
    rm -f "$UNITFILE"
    "$SYSTEMCTL" daemon-reload 2>/dev/null || true
    echo "unit removed: $UNIT_NAME"
  else
    echo "no unit installed: nothing to stop"
  fi
  # release channel + update timers are project-owned too (F21)
  for u in speedtestserver-update.timer speedtestserver-node-update.timer; do
    if [ -f "$PREFIX/etc/systemd/system/$u" ]; then
      "$SYSTEMCTL" disable "$u" 2>/dev/null || true
      rm -f "$PREFIX/etc/systemd/system/$u" "$PREFIX/etc/systemd/system/${u%.timer}.service"
      echo "update timer removed: $u"
    fi
  done
  rm -rf "$BINDIR"
  echo "binary removed: $BINDIR"
  if [ "$OPT_PURGE" = "1" ]; then
    echo "--purge: removing state (identity/consent/registry) at $STATE"
    rm -rf "$STATE" "$WORKDIR"
  else
    echo "state preserved: $STATE (identity + consent + registry)"
    echo "config preserved: $ENV_FILE and $PROPS_FILE"
  fi
  status_line UNINSTALLED
  exit 0
fi

# ============================================================================
# STEP 1 — deterministic workspace, created first
# ============================================================================
echo "== SpeedtestServerSwarm $ROLE_NAME installer (release $RELEASE_TAG) =="
echo "workspace: $WORKDIR (deterministic for this role)"
echo "state:     $STATE"
if ! mkdir -p "$WORKDIR" "$BINDIR" "$STATE" 2>/dev/null; then
  err "cannot create $WORKDIR (run as root, or set STS_INSTALLER_PREFIX for lab)"
  status_line INSTALL_FAILED
  exit 12
fi

# ============================================================================
# STEP 2 — two-file check; prepare ONLY missing templates
# ============================================================================
prepared=0
prepare_one() { # $1=dest $2=template name
  if [ -f "$1" ]; then
    echo "exists (preserved byte-for-byte): $1"
    return 0
  fi
  local tmp; tmp="$(mktemp)"
  if ! fetch "$(template_url "$2")" "$tmp"; then
    rm -f "$tmp"
    err "template download failed: $(template_url "$2")"
    err "stopping BEFORE any install — no partial install is performed"
    status_line INSTALL_FAILED
    exit 12
  fi
  mv "$tmp" "$1"
  chmod 600 "$1"
  echo "prepared: $1"
  prepared=1
}
prepare_one "$ENV_FILE" "$TEMPLATE_ENV"
prepare_one "$PROPS_FILE" "OoklaServer.properties"

if [ "$prepared" = "1" ]; then
  # STEP 3 — explicit CONFIG_REQUIRED stop; NOTHING installed/started
  echo
  echo "== CONFIG_REQUIRED =="
  echo "Both files must be reviewed by the operator before installation:"
  echo "  1. $ENV_FILE"
  echo "  2. $PROPS_FILE"
  echo
  echo "Edit checklist ($ROLE_NAME):"
  if [ "$ROLE_NAME" = "controller" ]; then
    echo "  - STS_CONTROL_TOKEN: long random value (openssl rand -hex 24)"
    echo "  - STS_ADVERTISE_ENDPOINT: your controller URL (port 8080)"
    echo "  - OoklaServer.properties: TLS certificate pair if available"
    echo "  - NodeActive is opt-in: add NodeActive=1 BY HAND only (see README)"
  else
    echo "  - NodeName / NodeCity / NodeProvince / NodeCountry: display location"
    echo "  - NodeAddress: exact physical server location (controller-only data)"
    echo "  - STS_MASTER_API: your controller endpoint"
    echo "  - STS_ADVERTISE_ENDPOINT: this node's public endpoint (8080)"
    echo "  - optional STS_TRUST_PUB: controller signer pubkey hex (enables P2P)"
    echo "  - OoklaServer.properties: keep 8080; TLS pair if available"
  fi
  echo
  echo "Review the terms: TERMS_OF_SERVICE.md (release/repository)."
  echo "Then resume with THE SAME command:"
  printf '  %s\n' "${RESUME_CMD:-<the same install command you used>}"
  status_line CONFIG_REQUIRED
  exit 10
fi
echo "both config files present — validating"

# ============================================================================
# STEP 4 — preflight validation (DATA parsing; never source .env)
# ============================================================================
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

fail_invalid() {
  err "CONFIG_INVALID: $1"
  status_line CONFIG_INVALID
  exit 11
}

[ -z "$invalid" ] || fail_invalid "$invalid"
[ ${#ENVS[@]} -gt 0 ] || fail_invalid ".env has no settings"

role_env="${ENVS[STS_ROLE]:-}"
if [ "$ROLE_NAME" = "controller" ] && [ "$role_env" != "controller" ]; then
  fail_invalid ".env STS_ROLE=${role_env:-<empty>} but the controller installer was used"
fi
if [ "$ROLE_NAME" = "node" ] && [ "$role_env" != "node" ]; then
  fail_invalid ".env STS_ROLE=${role_env:-<empty>} but the node installer was used"
fi

# field safety: length bound + no pipe/control chars (binder safety)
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
    ""|"0"|"1") ;;
    *) fail_invalid "NodeActive=$na (valid: unset | 0 | 1) — malformed values are never silently accepted" ;;
  esac
fi

# properties: ports parsed as DATA; 8080 mandatory (single port authority)
tcp_ports="$(grep -E '^[[:space:]]*OoklaServer\.tcpPorts[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
[ -n "$tcp_ports" ] || fail_invalid "OoklaServer.tcpPorts missing in $PROPS_FILE"
case ",$tcp_ports," in
  *,8080,*) : ;;
  *) fail_invalid "OoklaServer.tcpPorts must include 8080 (got: $tcp_ports)" ;;
esac

# TLS pair validation BEFORE any mutation (F21): an explicitly configured
certificate/key that cannot be read is an operator error — stop in
# CONFIG_INVALID without touching the live service (the daemon would fall
# back to self-signed, hiding the misconfiguration from the operator).
tls_cert="$(grep -E '^[[:space:]]*openSSL\.server\.certificateFile[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
tls_key="$(grep -E '^[[:space:]]*openSSL\.server\.privateKeyFile[[:space:]]*=' "$PROPS_FILE" | head -1 | cut -d= -f2- | tr -d ' ')"
if [ -n "$tls_cert" ] && [ ! -r "$tls_cert" ]; then
  fail_invalid "TLS certificate unreadable: $tls_cert (fix permissions or the path; no mutation performed)"
fi
if [ -n "$tls_key" ] && [ ! -r "$tls_key" ]; then
  fail_invalid "TLS private key unreadable: $tls_key (fix permissions or the path; no mutation performed)"
fi

echo "preflight: role OK, required fields OK, 8080 present, TLS pair readable"

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH_TAG="amd64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *) fail_invalid "unsupported architecture $ARCH (builds: amd64, arm64)" ;;
esac
command -v systemctl >/dev/null 2>&1 || [ -n "${STS_SYSTEMCTL:-}" ] \
  || err "note: systemctl not found in PATH (lab mode? set STS_SYSTEMCTL)"

# ============================================================================
# consent gate (explicit, durable — F01)
# ============================================================================
have_bin=0
[ -x "$BIN" ] && have_bin=1
consent="unknown"
if [ "$have_bin" = "1" ]; then
  st="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2-)"
  consent="$(printf '%s' "$st" | sed -n 's/.*"consent":"\([^"]*\)".*/\1/p')"
fi

if [ "$consent" != "ok" ] && [ "$OPT_ACCEPT_TERMS" != "1" ]; then
  echo
  echo "== CONSENT REQUIRED (explicit, durable; never automatic) =="
  echo "Current consent state: ${consent:-unknown}"
  echo "Read the Terms of Service (TERMS_OF_SERVICE.md in the repository/release)."
  echo "The dedicated-host declaration is required; controller-side typed"
  echo "administration authorization is optional. Record your acceptance by"
  echo "re-running the SAME command with:"
  echo "  --accept-terms                       (dedicated host, no admin auth)"
  echo "  --accept-terms --admin-authorized    (also authorize typed admin)"
  status_line CONSENT_REQUIRED
  exit 10
fi

# ============================================================================
# STEP 5 — install (verified binary, dirs, unit, enable+start, verify)
# ============================================================================
CREATED_UNIT=0
CREATED_BIN=0
install_failed() {
  err "INSTALL_FAILED: $1 — rolling back what this run created"
  "$SYSTEMCTL" stop "$UNIT_NAME" 2>/dev/null || true
  if [ "$CREATED_UNIT" = "1" ]; then
    # transactional unit restore (F21): the prior unit returns first, then
    # the new file is removed — a failed rerun keeps the last working unit.
    if [ -f "$STATE/unit.prev" ]; then
      cp -f "$STATE/unit.prev" "$UNITFILE" 2>/dev/null || true
    else
      rm -f "$UNITFILE"
    fi
    "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  fi
  [ "$CREATED_BIN" = "1" ] && rm -f "$BIN"
  # state and config are ALWAYS preserved through failure
  status_line INSTALL_FAILED
  exit 12
}

need_bin=1
if [ "$have_bin" = "1" ]; then
  need_bin=0   # idempotent rerun: existing verified binary is kept — but
  # F21: its bytes are REVALIDATED against the sha256 recorded at install
  # time, so a tampered/replaced binary never silently passes a rerun.
  recorded_sha="$(cat "$STATE/binary.sha256" 2>/dev/null || true)"
  actual_sha="$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
  if [ -n "$recorded_sha" ] && [ "$actual_sha" != "$recorded_sha" ]; then
    err "CONFIG_INVALID: installed binary sha256 changed since install (tampering or uncontrolled replacement)"
    status_line CONFIG_INVALID
    exit 11
  fi
  echo "existing binary revalidated (sha256 OK): $BIN"
fi
if [ "$need_bin" = "1" ]; then
  echo "acquiring verified binary for $ARCH_TAG ..."
  tmpbin="$(mktemp)"
  fetch "$(bin_url)" "$tmpbin" || { rm -f "$tmpbin"; install_failed "binary download failed"; }
  sha_src="$(bin_sha_file)"
  if [ -f "$sha_src" ]; then
    expected="$(awk '{print $1}' "$sha_src")"
  else
    expected="$(curl -fsSL "https://github.com/smahud/SpeedtestServerSwarm/releases/download/$RELEASE_TAG/speedtestserver-linux-$ARCH_TAG.sha256" 2>/dev/null | awk '{print $1}')"
  fi
  if [ -z "$expected" ]; then
    rm -f "$tmpbin"
    install_failed "checksum file unavailable — refusing unverified artifact"
  fi
  actual="$(sha256sum "$tmpbin" | awk '{print $1}')"
  [ "$actual" = "$expected" ] || { rm -f "$tmpbin"; install_failed "artifact checksum mismatch (got ${actual}, want ${expected})"; }
  chmod 0755 "$tmpbin"
  mv "$tmpbin" "$BIN"
  CREATED_BIN=1
  printf '%s\n' "$expected" > "$STATE/binary.sha256" 2>/dev/null || true
  echo "binary verified (sha256 OK): $BIN"
fi

# the daemon's own version string becomes the durable installed_version
# authority (F19: the updater compares against THIS, never a stale tag).
installed_version="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')"
[ -n "$installed_version" ] && printf '%s\n' "$installed_version" > "$STATE/installed_version" 2>/dev/null || true

# consent recording (explicit opt-in from THIS run's flags)
if [ "$consent" != "ok" ] && [ "$OPT_ACCEPT_TERMS" = "1" ]; then
  extra=""
  [ "$OPT_ADMIN_AUTH" = "1" ] && extra="--admin-authorized"
  run_with_env "$ENV_FILE" "$BIN" -state "$STATE" --accept-terms $extra \
    || install_failed "consent recording failed"
  echo "consent recorded (durable, identity-bound)"
fi

# system user + state dir ownership (F21 privilege split):
#   executable/config/workspace: ROOT-owned (daemon never writes them)
#   state dir: service user-owned (identity/consent/registry live there)
# The daemon reads properties (0644) as the service user; systemd reads the
# .env (0600 root) as root before dropping privileges.
if [ "${STS_SKIP_USER:-0}" != "1" ] && ! id "$SYS_USER" >/dev/null 2>&1; then
  useradd --system --home-dir "$STATE" --shell /usr/sbin/nologin "$SYS_USER" \
    || install_failed "cannot create system user $SYS_USER"
  echo "system user created: $SYS_USER"
fi
chown -R "$SYS_USER" "$STATE" 2>/dev/null || err "note: chown $STATE skipped (lab?)"
chmod 0755 "$BINDIR"
chmod 0644 "$PROPS_FILE" 2>/dev/null || true   # daemon-readable, root-owned
chmod 0600 "$ENV_FILE" 2>/dev/null || true      # operator secret, root-owned

# systemd unit (generated; compared for idempotence)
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
# lifecycle contract (V3 §7.1): unexpected exits (including clean unexpected
# exit) restart automatically; CONFIG_INVALID (78) never restarts; an
# intentional systemctl stop is respected by systemd itself.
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
  # transactional unit update (F21): the PRIOR unit is snapshotted and
  # restored if this run fails — a failed rerun never leaves a broken unit.
  UNIT_PREV="$STATE/unit.prev"
  [ -f "$UNITFILE" ] && cp -f "$UNITFILE" "$UNIT_PREV" 2>/dev/null || true
  unit_content > "$UNITFILE" || install_failed "cannot write unit"
  CREATED_UNIT=1
  "$SYSTEMCTL" daemon-reload 2>/dev/null || true
  echo "unit written: $UNITFILE"
else
  echo "unit unchanged: $UNITFILE"
fi

# config fingerprints for idempotent reruns (protect deliberate changes:
# a changed config re-applies; unchanged config never restarts)
MARKER="$STATE/.install-marker"
new_fp="$(sha256sum "$ENV_FILE" "$PROPS_FILE" 2>/dev/null | awk '{print $1}' | tr '\n' ' ')"
old_fp="$(cat "$MARKER" 2>/dev/null || true)"
files_changed=1
[ "$new_fp" = "$old_fp" ] && files_changed=0

"$SYSTEMCTL" enable "$UNIT_NAME" >/dev/null 2>&1 || install_failed "systemctl enable failed"

is_active() { "$SYSTEMCTL" is-active --quiet "$UNIT_NAME" 2>/dev/null; }
if ! is_active || [ "$files_changed" = "1" ] || [ "$unit_changed" = "1" ]; then
  "$SYSTEMCTL" restart "$UNIT_NAME" 2>/dev/null || install_failed "service start failed"
  echo "service started: $UNIT_NAME"
else
  echo "service already active and config unchanged — no restart (idempotent)"
fi
printf '%s\n' "$new_fp" > "$MARKER" 2>/dev/null || true

# ============================================================================
# release channel (F20/F21 substrate): the role-aware updater + the release
# trust anchor land in the role WORKDIR (root-owned; the daemon never reads
# them; the updater runs as root via its own timer/unit).
# ============================================================================
UPDATER_SRC="${STS_UPDATER_SRC:-}"
[ -n "$UPDATER_SRC" ] || UPDATER_SRC="$(template_url auto-update.sh)"
TRUST_SRC="${STS_TRUST_SRC:-}"
[ -n "$TRUST_SRC" ] || TRUST_SRC="$(template_url release.pub)"
mkdir -p "$WORKDIR/trust" 2>/dev/null || true
if [ ! -f "$WORKDIR/auto-update.sh" ]; then
  if fetch "$UPDATER_SRC" "$WORKDIR/auto-update.sh" 2>/dev/null; then
    chmod 0755 "$WORKDIR/auto-update.sh"
    echo "role updater installed: $WORKDIR/auto-update.sh"
  else
    err "note: release-channel updater not installed (source unavailable)"
  fi
else
  echo "role updater present: $WORKDIR/auto-update.sh"
fi
if [ ! -f "$WORKDIR/trust/release.pub" ]; then
  if fetch "$TRUST_SRC" "$WORKDIR/trust/release.pub" 2>/dev/null; then
    chmod 0644 "$WORKDIR/trust/release.pub"
    echo "release trust anchor installed: $WORKDIR/trust/release.pub"
  else
    err "note: release trust anchor not installed — the updater will refuse updates until it exists"
  fi
else
  echo "release trust anchor present: $WORKDIR/trust/release.pub"
fi

# optional signed-update timer (EXPLICIT opt-in, F21): a daily oneshot that
# runs the role updater with the .env's STS_MANIFEST_URL. Never installed
# silently.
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
# verification: role-specific functional probes (real checks, no assumptions)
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

# node role: the NATIVE measurement plane must really answer the protocol
# (role-specific verification, F21) — controller-only has no native plane.
if [ "$ROLE_NAME" = "node" ]; then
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
fi

st="$(run_with_env "$ENV_FILE" "$BIN" -state "$STATE" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2-)"
agent_state="$(printf '%s' "$st" | sed -n 's/.*"agent_state":"\([^"]*\)".*/\1/p')"
na="${ENVS[NodeActive]:-}"

echo
echo "== INSTALLATION COMPLETE ($ROLE_NAME) =="
if [ "$ROLE_NAME" = "controller" ]; then
  if [ "$na" = "1" ]; then
    status_line CONTROLLER_PLUS_NODE
    echo "controller+node mode (NodeActive=1): control plane + native node on 8080"
  else
    status_line CONTROLLER_READY
    echo "controller-only mode (no native measurement candidate advertised)"
  fi
  echo "admin view: curl -H 'Authorization: Bearer <STS_CONTROL_TOKEN>' http://127.0.0.1:8080/swarm/v1/members"
else
  case "$agent_state" in
    enrolled)
      status_line ENROLLED
      echo "agent state: enrolled (heartbeats + gossip active)"
      ;;
    *)
      status_line NATIVE_READY_PENDING_ENROLLMENT
      echo "agent state: ${agent_state:-standby} — native plane independent and up;"
      echo "verify STS_MASTER_API reachability from this host when enrollment is expected"
      ;;
  esac
fi
exit 0
