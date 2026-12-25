#!/bin/sh
# V47 lab adapter: run the patched native daemon with the probe-supplied
# OoklaServer.properties (next to this wrapper) and a local state dir.
DIR=$(cd "$(dirname "$0")" && pwd)
exec /home/z/my-project/work/v47-lab/bin/speedtestserver -config "$DIR/OoklaServer.properties" -state "$DIR"
