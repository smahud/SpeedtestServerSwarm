#!/usr/bin/env bash
# ============================================================================
# tools/build-release.sh — deterministic signed release kit (v1.4.0-beta.2).
# ----------------------------------------------------------------------------
# Builds from the EXACT commit given (default: HEAD, which must be clean and
# matched by the caller to the merged, CI-verified commit):
#   - linux/amd64 + linux/arm64 binaries, CGO_ENABLED=0 -trimpath
#   - EACH arch built TWICE; byte-identical rebuild required (determinism)
#   - sha256 sidecars + SHA256SUMS
#   - per-arch Ed25519-SIGNED manifests {version,arch,sha256,url,signature}
#     (canonical JSON, openssl ed25519 — the exact format auto-update.sh and
#     install-core.sh verify against templates/release.pub)
#   - minimal SPDX SBOM + BUILD_PROVENANCE.md
#   - manifest round-trip verification + tamper-negative + launcher-pin
#     cross-check (the pinned CORE_SHA256/anchor in the kit MUST match the
#     tag's installer files)
# Usage: tools/build-release.sh <commit-or-HEAD> <out-dir> <signing-key.pem>
# ============================================================================
set -euo pipefail

COMMIT="${1:-HEAD}"
OUT="${2:?out dir}"
KEY="${3:?signing key (ed25519 PEM, private half — OFF-repo)}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

VERSION="$(git -C "$ROOT" show "$COMMIT":VERSION | tr -d '[:space:]')"
TAG="v${VERSION}"
echo "build-release: commit=$(git -C "$ROOT" rev-parse "$COMMIT") version=$VERSION tag=$TAG"

# F25 defect-class guard: VERSION and the compiled-in daemonVersion must
# match EXACTLY (daemonVersion is a plain var in main.go — the build does
# NOT inject it via ldflags; a silent mismatch would ship a binary that
# reports the wrong version to the controller, installer and updater).
DAEMON_VERSION="$(git -C "$ROOT" show "$COMMIT":cmd/speedtestserver/main.go | sed -n 's/^var daemonVersion = "\([^"]*\)".*/\1/p')"
if [ -z "$DAEMON_VERSION" ] || [ "$DAEMON_VERSION" != "$VERSION" ]; then
  echo "build-release: VERSION ($VERSION) != daemonVersion ($DAEMON_VERSION) in cmd/speedtestserver/main.go — refusing (bump them together at release-prep)" >&2
  exit 1
fi

# the working tree must be exactly the commit being released
if [ "$(git -C "$ROOT" rev-parse HEAD)" != "$(git -C "$ROOT" rev-parse "$COMMIT")" ]; then
  echo "build-release: checking out $COMMIT (tree must match the release commit)" >&2
  git -C "$ROOT" checkout --quiet "$COMMIT"
fi
if [ -n "$(git -C "$ROOT" status --porcelain)" ]; then
  echo "build-release: dirty tree — refusing" >&2; exit 1
fi

mkdir -p "$OUT"
rm -rf "$OUT"/*
GOFLAGS=(-trimpath)
export GOCACHE="${GOCACHE:-$(mktemp -d)}"

for ARCH in amd64 arm64; do
  echo "build-release: linux/$ARCH (double build for determinism)"
  CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build "${GOFLAGS[@]}" -o "$OUT/speedtestserver-linux-$ARCH.a" ./cmd/speedtestserver
  CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build "${GOFLAGS[@]}" -o "$OUT/speedtestserver-linux-$ARCH.b" ./cmd/speedtestserver
  cmp "$OUT/speedtestserver-linux-$ARCH.a" "$OUT/speedtestserver-linux-$ARCH.b" || { echo "determinism FAIL for $ARCH" >&2; exit 1; }
  mv "$OUT/speedtestserver-linux-$ARCH.a" "$OUT/speedtestserver-linux-$ARCH"
  rm -f "$OUT/speedtestserver-linux-$ARCH.b"
  SHA="$(sha256sum "$OUT/speedtestserver-linux-$ARCH" | awk '{print $1}')"
  printf '%s  speedtestserver-linux-%s\n' "$SHA" "$ARCH" > "$OUT/speedtestserver-linux-$ARCH.sha256"

  # signed manifest (canonical JSON -> openssl ed25519), EXACTLY the format
  # the updater/installer verify
  URL="https://github.com/smahud/SpeedtestServerSwarm/releases/download/$TAG/speedtestserver-linux-$ARCH"
  python3 - "$OUT/speedtestserver-linux-$ARCH" "$VERSION" "$ARCH" "$URL" "$KEY" "$OUT/manifest-linux-$ARCH.json" <<'PY'
import json, sys, subprocess, hashlib, base64, tempfile, os
binpath, version, arch, url, key, out = sys.argv[1:7]
sha = hashlib.sha256(open(binpath, "rb").read()).hexdigest()
canon = json.dumps({"arch": arch, "sha256": sha, "url": url, "version": version},
                   sort_keys=True, separators=(",", ":")).encode()
fd, tmp = tempfile.mkstemp(); os.write(fd, canon); os.close(fd)
try:
    sig = subprocess.run(["openssl", "pkeyutl", "-sign", "-inkey", key, "-rawin", "-in", tmp],
                         capture_output=True, check=True).stdout
finally:
    os.unlink(tmp)
doc = {"version": version, "arch": arch, "sha256": sha, "url": url,
       "signature": base64.b64encode(sig).decode()}
open(out, "w").write(json.dumps(doc, indent=2) + "\n")
print("  manifest:", out)
PY
done

# installer + updater + templates ride with the release (the tag serves them)
cp "$ROOT/install-controller.sh" "$ROOT/install-node.sh" "$ROOT/auto-update.sh" "$OUT/"
cp "$ROOT/templates/release.pub" "$OUT/release.pub"

# global checksums
( cd "$OUT" && sha256sum speedtestserver-linux-* manifest-linux-*.json install-controller.sh install-node.sh auto-update.sh release.pub > SHA256SUMS )

# round-trip verification of every manifest against the PUBLIC anchor
PUB="$OUT/release.pub"
for ARCH in amd64 arm64; do
  python3 - "$OUT/manifest-linux-$ARCH.json" "$OUT/canon.$ARCH" "$OUT/sig.$ARCH" <<'PY'
import json, sys, base64
m = json.load(open(sys.argv[1]))
canon = json.dumps({k: m[k] for k in ("arch", "sha256", "url", "version")},
                   sort_keys=True, separators=(",", ":")).encode()
open(sys.argv[2], "wb").write(canon)
open(sys.argv[3], "wb").write(base64.b64decode(m["signature"]))
PY
  openssl pkeyutl -verify -pubin -inkey "$PUB" -rawin -in "$OUT/canon.$ARCH" -sigfile "$OUT/sig.$ARCH" > /dev/null || { echo "manifest round-trip FAIL $ARCH" >&2; exit 1; }
  WANT="$(python3 -c "import json;print(json.load(open('$OUT/manifest-linux-$ARCH.json'))['sha256'])")"
  GOT="$(sha256sum "$OUT/speedtestserver-linux-$ARCH" | awk '{print $1}')"
  [ "$WANT" = "$GOT" ] || { echo "manifest digest mismatch $ARCH" >&2; exit 1; }
  rm -f "$OUT/canon.$ARCH" "$OUT/sig.$ARCH"
  echo "  verified: manifest-linux-$ARCH.json (signature + digest)"
done

# tamper-negative: a flipped manifest byte must fail verification
python3 - "$OUT" <<'PY'
import json, sys, subprocess, base64, tempfile, os
out = sys.argv[1]
m = json.load(open(f"{out}/manifest-linux-amd64.json"))
m["version"] = "9.9.9-tampered"
canon = json.dumps({k: m[k] for k in ("arch", "sha256", "url", "version")},
                   sort_keys=True, separators=(",", ":")).encode()
sig = base64.b64decode(m["signature"])
fd, cf = tempfile.mkstemp(); os.write(fd, canon); os.close(fd)
open("/tmp/tamper.sig", "wb").write(sig)
r = subprocess.run(["openssl", "pkeyutl", "-verify", "-pubin", "-inkey", f"{out}/release.pub",
                    "-rawin", "-in", cf, "-sigfile", "/tmp/tamper.sig"], capture_output=True)
os.unlink(cf); os.unlink("/tmp/tamper.sig")
sys.exit(0 if r.returncode != 0 else 1)
PY
[ $? -eq 0 ] && echo "  tamper-negative: REFUSED (good)" || { echo "tamper-negative FAILED" >&2; exit 1; }

# launcher pin cross-check: the CORE_SHA256 in the shipped launchers must
# equal the actual sha256 of the shipped installer core at this commit
CORE_SHA_ACTUAL="$(git -C "$ROOT" show "$COMMIT":installer/install-core.sh | sha256sum | awk '{print $1}')"
for L in install-controller.sh install-node.sh; do
  PIN="$(grep -o 'CORE_SHA256="[0-9a-f]*"' "$OUT/$L" | head -1 | cut -d'"' -f2)"
  [ "$PIN" = "$CORE_SHA_ACTUAL" ] || { echo "launcher pin mismatch in $L (pin=$PIN actual=$CORE_SHA_ACTUAL)" >&2; exit 1; }
done
echo "  launcher CORE_SHA256 pins match installer/install-core.sh at $COMMIT"

# anchor cross-check
ANCHOR_AT_COMMIT="$(git -C "$ROOT" show "$COMMIT":templates/release.pub)"
[ "$ANCHOR_AT_COMMIT" = "$(cat "$PUB")" ] || { echo "anchor mismatch vs commit" >&2; exit 1; }
echo "  release.pub matches templates/release.pub at $COMMIT"

# minimal SPDX SBOM
GO_VERSION="$(go version | awk '{print $3}')"
cat > "$OUT/SBOM.spdx" <<EOF
SPDXVersion: SPDX-2.3
DataLicense: CC0-1.0
SPDXID: SPDXRef-Document
DocumentName: SpeedtestServerSwarm $VERSION
DocumentNamespace: https://github.com/smahud/SpeedtestServerSwarm/releases/tag/$TAG
Creator: Tool: tools/build-release.sh
Created: $(date -u +%Y-%m-%dT%H:%M:%SZ)

PackageName: speedtestserver-linux-amd64
SPDXID: SPDXRef-Package-amd64
PackageDownloadLocation: https://github.com/smahud/SpeedtestServerSwarm/releases/download/'$TAG'/speedtestserver-linux-amd64
PackageChecksum: SHA256: $(sha256sum "$OUT/speedtestserver-linux-amd64" | awk '{print $1}')

PackageName: speedtestserver-linux-arm64
SPDXID: SPDXRef-Package-arm64
PackageChecksum: SHA256: $(sha256sum "$OUT/speedtestserver-linux-arm64" | awk '{print $1}')

PackageName: golang.org stdlib-only build
SPDXID: SPDXRef-Runtime
PackageVersion: $GO_VERSION
ExternalRef: SECURITY cpe23Type cpe:2.3:a:golang:go:${GO_VERSION#go}
EOF

cat > "$OUT/BUILD_PROVENANCE.md" <<EOF
# Build provenance — $TAG

- Source commit: \`$(git -C "$ROOT" rev-parse "$COMMIT")\` (git tree; VERSION=$VERSION)
- Builder: tools/build-release.sh on $(uname -m), $(go version | awk '{print $3}'), CGO_ENABLED=0
- Determinism: each arch built TWICE, byte-compared (cmp) — identical
- Flags: -trimpath; module github.com/smahud/SpeedtestServerSwarm (go.mod, no third-party deps)
- Signing: per-arch Ed25519 manifests over canonical JSON
  {arch,sha256,url,version} with the release key whose PUBLIC half is
  templates/release.pub at the commit (DER SHA-256
  $(openssl pkey -pubin -in "$PUB" -outform DER 2>/dev/null | sha256sum | awk '{print $1}')).
  The private half is held OFF-repo by the operator.
- Verification: manifest round-trip (signature + digest), tamper-negative,
  launcher CORE_SHA256 pin cross-check, anchor cross-check — all executed
  by this script and required to pass.
- CI: the release commit's CI run (build/vet/unit/e2e/race/installer+K+
  semver lab/guest runtime/scale lab) must be green before publication.
EOF

echo "build-release: KIT COMPLETE at $OUT"
( cd "$OUT" && ls -la )
