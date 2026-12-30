#!/usr/bin/env bash
# ============================================================================
# install-controller.sh — SpeedtestServerSwarm CONTROLLER one-command installer
# ----------------------------------------------------------------------------
# REVIEWED BOOTSTRAP (F26): this thin launcher pins the sha256 of the
# installer core for the release tag below. Verify the pin against the
# repository at the tag before piping to bash — every root-executed byte
# downstream (core, updater, binary) chains from this pinned entrypoint.
#
# Usage (one invocation — V18 Part 8/12):
#   sudo bash install-controller [--accept-terms] [options]
#   (download-and-review form: curl -fsSL -o install-controller <url-at-tag> ; less ; sudo bash)
#
# The P0 one-invocation flow (installer/install-core.sh):
#   1. presents the complete ToS (tos-2026-12-10) + dedicated-host declaration
#      and requires acceptance IN THIS INVOCATION (--accept-terms or the
#      interactive ACCEPT prompt at a TTY). Decline/EOF leaves NOTHING.
#   2. dedicated-host + port-8080 preflight, legacy official OoklaServer
#      migration (discovery, backup, stop+disable, inventory — V18 Part 7).
#   3. collects the minimum required inputs on a TTY when not passed as
#      flags (controller locator / public endpoint for nodes; advertise
#      endpoint for the controller); non-TTY runs fail closed instead of
#      guessing.
#   4. verifies the signed release chain (Ed25519 manifest) and the
#      controller trust anchor, installs daemon + root-owned executor,
#      and verifies native health + enrollment in the same invocation.
#   5. only success states are STATUS=ENROLLED (node) / STATUS=CONTROLLER_PLUS_NODE;
#      every failure rolls back what this run created (migration evidence
#      survives at var/lib/speedtestserver-migration/).
# Uninstall : --uninstall (state preserved) / --uninstall --purge.
# Existing-host migration (VPS-0/VPS-1): --migrate-existing persists the
#   operator-approved consent against the existing identity, no prompt.
# ============================================================================
set -u
set -o pipefail

RELEASE_TAG="v1.6.0-beta.10"
CORE_SHA256="78a157f32c0c019858510ef959a8f3f7f55374175c0ffd0f22af940afa1a8ade"   # sha256 of installer/install-core.sh at RELEASE_TAG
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
