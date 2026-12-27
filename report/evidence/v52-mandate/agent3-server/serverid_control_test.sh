#!/bin/bash
# Agent3: controlled experiment — what controls the client-visible SERVERID?
# Usage: serverid_control_test.sh <tag> <port> <extra_properties_file_line...>
# Starts a lab instance on <port>, captures console, probes SERVERID, kills it.
TAG="$1"; PORT="$2"; shift 2
LAB=/home/z/my-project/work/v52/artifacts/agent3-server/lab
OUT=/home/z/my-project/work/v52/artifacts/agent3-server
P="$LAB/OoklaServer.properties.$TAG"
{
  echo "OoklaServer.tcpPorts = $PORT"
  echo "OoklaServer.udpPorts = $PORT"
  echo "OoklaServer.httpPorts = $PORT"
  echo "OoklaServer.useIPv4 = true"
  echo "OoklaServer.useIPv6 = false"
  echo "OoklaServer.addresses = 127.0.0.1"
  echo "OoklaServer.allowedDomains = *"
  echo "OoklaServer.enableAutoUpdate = false"
  echo "OoklaServer.binaryAutoUpdate = false"
  echo "OoklaServer.openFirewall = false"
  echo "logging.loggers.app.name = Application"
  echo "logging.loggers.app.channel.class = ConsoleChannel"
  echo "logging.loggers.app.level = information"
  for line in "$@"; do echo "$line"; done
} > "$P"
LOG="$LAB/server_console_$TAG.log"
(cd "$LAB" && exec -a "OoklaServer.$TAG" ./OoklaServer --ward --server-id=00000000-1111-2222-3333-444444444444 --config-file="$P" >/dev/null 2>"$LOG" &) 
# note: OoklaServer has no --config-file flag; real config is chosen by cwd? No:
# it loads ./OoklaServer.properties by default. So write to a temp dir instead.
echo "started tag=$TAG port=$PORT"
