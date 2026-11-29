#!/usr/bin/env bash
# ============================================================================
# install-controller.sh — SpeedtestServerSwarm CONTROLLER one-command installer
# ----------------------------------------------------------------------------
# Stable entrypoint (pinned to the release tag below). The heavier core is
# fetched from the SAME pinned tag (immutable ref over HTTPS), so this file
# stays a thin, reviewable launcher.
#
# Bootstrap (documented, copy-paste):
#   curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.4.0-beta.1/install-controller.sh | bash
#
# First run  : prepares /opt/speedtestserver/{.env,OoklaServer.properties}
#              from templates and stops in CONFIG_REQUIRED (exit 10).
# Rerun      : validates both files, then installs/enables/starts/verifies.
# Consent    : add --accept-terms (see CONSENT_REQUIRED output) when asked.
# Uninstall  : add --uninstall (state preserved) or --uninstall --purge.
# ============================================================================
set -u
set -o pipefail

RELEASE_TAG="v1.4.0-beta.1"
REPO="https://github.com/smahud/SpeedtestServerSwarm"
RESUME_CMD="curl -fsSL ${REPO%/}/raw/${RELEASE_TAG}/install-controller.sh | bash"

# lab override: STS_CORE_FILE points at a local core (tests/development)
CORE_SRC="${STS_CORE_FILE:-$(mktemp -t sts-core.XXXXXX)}"
if [ -z "${STS_CORE_FILE:-}" ]; then
  if ! curl -fsSL --retry 2 -o "$CORE_SRC" \
    "https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/${RELEASE_TAG}/installer/install-core.sh"; then
    echo "install-controller.sh: cannot fetch the installer core from the pinned tag" >&2
    echo "verify network access to raw.githubusercontent.com" >&2
    rm -f "$CORE_SRC"
    exit 12
  fi
fi

export RESUME_CMD
exec bash "$CORE_SRC" controller "$@"
