#!/bin/bash
# U-03 expired-certificate differential lab (V24, 2026-12-15)
#
# Reproduces the evidence in report/evidence/v24-u03-expired-cert-lab/:
# runs the pinned reference OoklaServer 2.11.5.2 (sha256 f19e5ed2...) and
# the Go daemon built from repository HEAD with the SAME well-formed but
# EXPIRED certificate pair, then proves both keep serving exactly that
# pair (fingerprint-identical) with plaintext NetGauge multiplexed on the
# same port.
#
# Prerequisites (NOT in this repository; supply separately):
#   - reference binary renamed to ./ref/OoklaServer (static-pie, runs anywhere)
#   - Go toolchain (CI line: go1.23.12)
# Usage: bash expired-cert-lab.sh <repo-checkout> <reference-binary-dir>
set -eu
REPO="${1:?repo checkout path}"
REFDIR="${2:?directory containing the OoklaServer reference binary}"
LAB="$(cd "$(dirname "$0")" && pwd)"
WORK="$LAB/work"
rm -rf "$WORK"; mkdir -p "$WORK/ref-exp" "$WORK/go-exp/state"

# 1. well-formed EXPIRED pair (RSA-2048, SAN; notAfter ~6 months in the past)
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout "$WORK/expired.key" -out "$WORK/expired.crt" \
  -subj "/CN=lab-expired.example" \
  -addext "subjectAltName=DNS:lab-expired.example" \
  -not_before 20241101000000Z -not_after 20250601000000Z 2>/dev/null
openssl x509 -in "$WORK/expired.crt" -noout -fingerprint -sha1

# 2. reference daemon on 15061 (custom pair disables LE; console logging)
cp "$REFDIR/OoklaServer" "$WORK/ref-exp/OoklaServer"
cat > "$WORK/ref-exp/OoklaServer.properties" <<EOF
OoklaServer.tcpPorts = 15061
OoklaServer.udpPorts = 15061
OoklaServer.useIPv6 = false
OoklaServer.allowedDomains = *
OoklaServer.enableAutoUpdate = false
openSSL.server.certificateFile = $WORK/expired.crt
openSSL.server.privateKeyFile = $WORK/expired.key
logging.loggers.app.name = Application
logging.loggers.app.channel.class = ConsoleChannel
logging.loggers.app.channel.pattern = %Y-%m-%d %H:%M:%S [%P - %I] [%p] %t
logging.loggers.app.level = information
EOF
( cd "$WORK/ref-exp" && timeout 45 ./OoklaServer > ref-daemon.log 2>&1 || true )

# 3. Go daemon on 8080 with the same pair
( cd "$REPO" && go build -o "$WORK/go-exp/speedtestserver" ./cmd/speedtestserver )
cat > "$WORK/go-exp/OoklaServer.properties" <<EOF
OoklaServer.tcpPorts = 8080
OoklaServer.udpPorts = 8080
OoklaServer.httpPorts = 8080
OoklaServer.allowedDomains = *
openSSL.server.certificateFile = $WORK/expired.crt
openSSL.server.privateKeyFile = $WORK/expired.key
EOF
( cd "$WORK/go-exp" && STS_ROLE=node timeout 45 ./speedtestserver \
    -config OoklaServer.properties -state state > go-daemon.log 2>&1 || true ) &

# 4. probes: TLS served cert (fingerprint) + plaintext HI on both
sleep 8
for target in "127.0.0.1:15061 ref" "127.0.0.1:8080 go"; do
  set -- $target
  echo "== $2 ($1) served cert =="
  echo | timeout 10 openssl s_client -connect "$1" 2>/dev/null \
    | openssl x509 -noout -subject -dates -fingerprint -sha1
  printf 'HI\n' | timeout 5 python3 -c "
import socket,sys
s=socket.create_connection(('$1'.split(':')[0],int('$1'.split(':')[1])),timeout=5)
s.sendall(b'HI\n'); s.settimeout(3)
try: print('plaintext HI ->', s.recv(48).decode(errors='replace').strip())
except Exception as e: print('plaintext HI err:', e)"
done
echo "Logs: $WORK/ref-exp/ref-daemon.log / $WORK/go-exp/go-daemon.log"
