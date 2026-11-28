#!/bin/bash
# SpeedtestServerSwarm auto-update — converges to the newest SIGNED release.
# Fail-closed: invalid signature -> keep last-known-good, alert, exit nonzero.
# Does not download the wrapper script itself; only pinned artifacts from a
# release manifest verified against the embedded trust anchor.
set -euo pipefail

VERSION_FILE=/opt/speedtestserver/VERSION
TRUST_PUB=/opt/speedtestserver/trust/release.pub   # embedded public key (no private keys here)
MANIFEST_URL="${STS_MANIFEST_URL:-}"                # e.g. https://github.com/smahud/SpeedtestServerSwarm/releases/latest/download/manifest.json

[ -r "$TRUST_PUB" ] || { echo "trust anchor missing — refusing"; exit 1; }
[ -n "$MANIFEST_URL" ] || { echo "STS_MANIFEST_URL unset — nothing to do"; exit 0; }

# S07 fix: unset token must degrade to anonymous (not abort under set -u)
STS_GITHUB_TOKEN="${STS_GITHUB_TOKEN:-}"

# S07 fix: single-flight lock — a second concurrent run exits cleanly
LOCK=/run/speedtestserver-update.lock
exec 9>"$LOCK" || { echo "cannot open lock"; exit 1; }
flock -n 9 || { echo "another update in flight — skipping"; exit 0; }

TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT
# Private-repo support: attach a GitHub token when the env provides one
# (release assets 404 anonymously on private repos).
GH_CURL_ARGS=()
[ -n "$STS_GITHUB_TOKEN" ] && GH_CURL_ARGS=(-H "Authorization: Bearer $STS_GITHUB_TOKEN")

curl -fsSL "${GH_CURL_ARGS[@]}" "$MANIFEST_URL" -o "$TMP/manifest.json"

# manifest.json: {"version":"x.y.z","sha256":"...","url":"...","signature":"base64 ed25519 over the canonical manifest bytes"}
python3 - "$TMP/manifest.json" "$TRUST_PUB" <<'PY'
import sys, json, base64, hashlib, urllib.request, tempfile, os
mf, trust = sys.argv[1], sys.argv[2]
d = json.load(open(mf))
pub = base64.b64decode(open(trust, "rb").read())
canonical = json.dumps({k: d[k] for k in ("version", "sha256", "url")}, sort_keys=True, separators=(",", ":")).encode()
sig = base64.b64decode(d["signature"])
# ed25519 verify
try:
    import nacl.signing
    vk = nacl.signing.VerifyKey(pub)
    vk.verify(canonical, sig)
except Exception as e:
    print("SIGNATURE INVALID — refusing to update:", e); sys.exit(1)
print("signature OK for version", d["version"])
PY

cur=$(cat "$VERSION_FILE" 2>/dev/null || echo none)
new=$(python3 -c "import json;print(json.load(open('$TMP/manifest.json'))['version'])")
if [ "$cur" = "$new" ]; then echo "already at $new"; exit 0; fi
echo "converging $cur -> $new (staged: download, verify sha256, swap, health check, rollback on failure)"

URL=$(python3 -c "import json;print(json.load(open('$TMP/manifest.json'))['url'])")
SHA=$(python3 -c "import json;print(json.load(open('$TMP/manifest.json'))['sha256'])")
curl -fsSL "${GH_CURL_ARGS[@]}" "$URL" -o "$TMP/sts.new"
echo "$SHA  $TMP/sts.new" | sha256sum -c -

# atomic swap with rollback
systemctl stop speedtestserver
install -m 0755 "$TMP/sts.new" /opt/speedtestserver/speedtestserver.new
mv /opt/speedtestserver/speedtestserver /opt/speedtestserver/speedtestserver.lkg
mv /opt/speedtestserver/speedtestserver.new /opt/speedtestserver/speedtestserver
echo "$new" > "$VERSION_FILE"
systemctl start speedtestserver
sleep 5
health_ok=0
if systemctl is-active --quiet speedtestserver; then
  # protocol health probe: HI must answer HELLO on the mandatory port
  for i in 1 2 3; do
    if printf 'HI\n' | timeout 5 python3 -c "
import socket,sys
s=socket.create_connection(('127.0.0.1',8080),timeout=3); s.settimeout(3)
s.sendall(sys.stdin.buffer.read())
r=s.recv(64)
sys.exit(0 if r.startswith(b'HELLO ') else 1)
"; then health_ok=1; break; fi
    sleep 2
  done
fi
if [ "$health_ok" != "1" ]; then
  echo "post-update health check FAILED — rolling back"
  mv /opt/speedtestserver/speedtestserver.lkg /opt/speedtestserver/speedtestserver
  echo "$cur" > "$VERSION_FILE"
  systemctl restart speedtestserver
  # confirm the rollback itself is healthy before declaring failure
  sleep 3
  if systemctl is-active --quiet speedtestserver; then
    echo "rolled back to $cur (service active)"
  else
    echo "ROLLBACK UNHEALTHY — service down after rollback; investigate journalctl -u speedtestserver"
  fi
  exit 1
fi
echo "updated to $new and healthy (protocol probe passed)"
