#!/usr/bin/env bash
# ============================================================================
# install-node.sh — SpeedtestServerSwarm NODE one-command installer
# ----------------------------------------------------------------------------
# Stable entrypoint (pinned to the release tag below). The heavier core is
# fetched from the SAME pinned tag (immutable ref over HTTPS).
#
# Bootstrap (documented, copy-paste):
#   curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.4.0-beta.1/install-node.sh | bash
#
# First run  : prepares /opt/speedtestserver-node/{.env,OoklaServer.properties}
#              from templates and stops in CONFIG_REQUIRED (exit 10).
# Rerun      : validates both files (identity/location fields, ports), then
#              installs/enables/starts/verifies (8080 is the only inbound port
#              this node needs for native + control traffic).
# Consent    : add --accept-terms (see CONSENT_REQUIRED output) when asked.
# Uninstall  : add --uninstall (state preserved) or --uninstall --purge.
# ============================================================================
set -u
set -o pipefail

RELEASE_TAG="v1.4.0-beta.1"
REPO="https://github.com/smahud/SpeedtestServerSwarm"
RESUME_CMD="curl -fsSL ${REPO%/}/raw/${RELEASE_TAG}/install-node.sh | bash"

CORE_SRC="${STS_CORE_FILE:-$(mktemp -t sts-core.XXXXXX)}"
if [ -z "${STS_CORE_FILE:-}" ]; then
  if ! curl -fsSL --retry 2 -o "$CORE_SRC" \
    "https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/${RELEASE_TAG}/installer/install-core.sh"; then
    echo "install-node.sh: cannot fetch the installer core from the pinned tag" >&2
    echo "verify network access to raw.githubusercontent.com" >&2
    rm -f "$CORE_SRC"
    exit 12
  fi
fi

export RESUME_CMD
exec bash "$CORE_SRC" node "$@"
