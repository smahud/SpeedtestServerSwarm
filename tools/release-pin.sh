#!/usr/bin/env bash
# ============================================================================
# tools/release-pin.sh — F26 pin injection for a release candidate.
# ----------------------------------------------------------------------------
# Computes and injects the F26 chain-of-trust pins so the tree is
# self-consistent for a tag (IDEMPOTENT — refreshes existing pins):
#   1. sha256(auto-update.sh)              -> installer/install-core.sh UPDATER_SHA256
#   2. templates/release.pub (full PEM)    -> installer/install-core.sh RELEASE_ANCHOR_PEM
#   3. sha256(installer/install-core.sh)   -> install-controller.sh / install-node.sh CORE_SHA256
#
# Run AFTER auto-update.sh, templates/release.pub and install-core.sh are
# final, BEFORE building/tagging the release.
# ============================================================================
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

UPDATER="$ROOT/auto-update.sh"
CORE="$ROOT/installer/install-core.sh"
ANCHOR="$ROOT/templates/release.pub"
LAUNCHERS=("$ROOT/install-controller.sh" "$ROOT/install-node.sh")

for f in "$UPDATER" "$CORE" "$ANCHOR" "${LAUNCHERS[@]}"; do
  [ -f "$f" ] || { echo "release-pin: missing $f" >&2; exit 1; }
done

updater_sha="$(sha256sum "$UPDATER" | awk '{print $1}')"
anchor_pem="$(cat "$ANCHOR")"

python3 - "$CORE" "$updater_sha" "$anchor_pem" <<'PY'
import re, sys
core, updater_sha, anchor_pem = sys.argv[1], sys.argv[2], sys.argv[3]
s = open(core).read()
# UPDATER_SHA256: replace the existing assignment (or the placeholder)
s = re.sub(r'UPDATER_SHA256="([0-9a-f]*|@@UPDATER_SHA256@@)"',
           f'UPDATER_SHA256="{updater_sha}"', s, count=1)
# RELEASE_ANCHOR_PEM: replace the whole double-quoted (possibly multiline)
# assignment; the PEM contains no double quotes, so this is unambiguous.
s = re.sub(r'RELEASE_ANCHOR_PEM="[^"]*"',
           'RELEASE_ANCHOR_PEM="' + anchor_pem.replace('\\', '\\\\') + '"', s, count=1, flags=re.S)
open(core, 'w').write(s)
PY

core_sha="$(sha256sum "$CORE" | awk '{print $1}')"
for l in "${LAUNCHERS[@]}"; do
  python3 - "$l" "$core_sha" <<'PY'
import re, sys
launcher, core_sha = sys.argv[1], sys.argv[2]
s = open(launcher).read()
s = re.sub(r'CORE_SHA256="([0-9a-f]*|@@CORE_SHA256@@)"',
           f'CORE_SHA256="{core_sha}"', s, count=1)
open(launcher, 'w').write(s)
PY
done

echo "release-pin: UPDATER_SHA256=$updater_sha"
echo "release-pin: CORE_SHA256=$core_sha"
echo "release-pin: anchor=$(sha256sum "$ANCHOR" | awk '{print $1}')"

# self-verify: the injected pins must match the files
grep -q "UPDATER_SHA256=\"$updater_sha\"" "$CORE" || { echo "release-pin: UPDATER injection FAILED" >&2; exit 1; }
for l in "${LAUNCHERS[@]}"; do
  grep -q "CORE_SHA256=\"$core_sha\"" "$l" || { echo "release-pin: CORE_SHA256 injection FAILED in $l" >&2; exit 1; }
done
echo "release-pin: self-verified"
