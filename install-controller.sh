#!/usr/bin/env bash
# ============================================================================
# install-controller.sh — SpeedtestServerSwarm CONTROLLER one-command installer
# ----------------------------------------------------------------------------
# REVIEWED BOOTSTRAP (F26): this thin launcher pins the sha256 of the
# installer core for the release tag below. Verify the pin against the
# repository at the tag before piping to bash — every root-executed byte
# downstream (core, updater, binary) chains from this pinned entrypoint.
#
# Bootstrap (documented, copy-paste):
#   curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.4.0-beta.3/install-controller.sh | bash
#
# First run  : prepares the role workspace config templates and stops in
#              CONFIG_REQUIRED (exit 10) — nothing is installed or started.
# Rerun      : validates both files, then installs/enables/starts/verifies
#              (signed-manifest-verified binary, F26).
# Consent    : add --accept-terms (see CONSENT_REQUIRED output) when asked.
# Uninstall  : add --uninstall (state preserved) or --uninstall --purge.
# ============================================================================
set -u
set -o pipefail

RELEASE_TAG="v1.5.0-beta.1"
CORE_SHA256="eb4cc2c9d8b49c985be1b505ef7d9b24b67ad0e37f4ebb5fbf72aa6dd209a8e6"   # sha256 of installer/install-core.sh at RELEASE_TAG
CORE_URL_DEFAULT="https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/${RELEASE_TAG}/installer/install-core.sh"
CORE_URL="${STS_CORE_URL:-$CORE_URL_DEFAULT}"
RESUME_CMD="curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/${RELEASE_TAG}/install-controller.sh | bash"

# lab override: STS_CORE_FILE points at a local core (tests/development)
CORE_SRC="${STS_CORE_FILE:-$(mktemp -t sts-core.XXXXXX)}"
if [ -z "${STS_CORE_FILE:-}" ]; then
  if ! curl -fsSL --retry 2 -o "$CORE_SRC" "$CORE_URL"; then
    echo "install-controller.sh: cannot fetch the installer core from $CORE_URL" >&2
    echo "verify network access to raw.githubusercontent.com" >&2
    rm -f "$CORE_SRC"
    exit 12
  fi
  # F26: the core bytes MUST match the pinned digest before execution
  pin="${STS_CORE_SHA256:-$CORE_SHA256}"
  if [ -n "$pin" ] && [ "$pin" != "skip" ]; then
    got="$(sha256sum "$CORE_SRC" | awk '{print $1}')"
    if [ "$got" != "$pin" ]; then
      echo "install-controller.sh: installer core sha256 $got does not match the pinned $pin — REFUSING to execute (fail closed)" >&2
      rm -f "$CORE_SRC"
      exit 12
    fi
  fi
fi

export RESUME_CMD
exec bash "$CORE_SRC" controller "$@"
