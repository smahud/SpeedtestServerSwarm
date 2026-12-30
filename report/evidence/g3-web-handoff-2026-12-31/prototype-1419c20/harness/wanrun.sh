#!/bin/bash
# usage: wanrun.sh <runname> <node-binary> ; env VPS1_ARGS VPS0_ARGS VPS2_ARGS PORTS RTT
RUN=$1; BIN=$2; R=/home/claude/lab/runs/$RUN; rm -rf $R; mkdir -p $R; cd /home/claude/lab
PORTS=${PORTS:-cl=198.51.100.2=0,n1=203.0.113.1=100,n0=203.0.113.10=100,n2=203.0.113.2=100}
python3 wan/topo.py down 2>/dev/null; python3 wan/topo.py up >/dev/null
./bin/wan -rtt ${RTT:-60ms} -q ${Q:-60ms} -ports "$PORTS" -stats $R/wan.json > $R/wan.out 2>&1 & WAN=$!
X="python3 /tmp/nsx.py"
unset HTTP_PROXY HTTPS_PROXY ALL_PROXY http_proxy https_proxy all_proxy NO_PROXY no_proxy
WWWLOG=$R/www.log $X cl node www/stub.js > $R/stub.out 2>&1 &
S=$!
$X n1 $BIN -bind 203.0.113.1  -cert certs/${CERT1:-vps1}.crt -key certs/leaf.key -metrics $R/vps1.jsonl ${VPS1_ARGS} > $R/vps1.out 2>&1 & A=$!
$X n0 $BIN -bind 203.0.113.10 -cert certs/${CERT0:-vps0}.crt -key certs/leaf.key -metrics $R/vps0.jsonl ${VPS0_ARGS} > $R/vps0.out 2>&1 & B=$!
$X n2 $BIN -bind 203.0.113.2  -cert certs/${CERT2:-vps2}.crt -key certs/leaf.key -metrics $R/vps2.jsonl ${VPS2_ARGS} > $R/vps2.out 2>&1 & C=$!
sleep 1.5
IP1=203.0.113.1 IP0=203.0.113.10 IP2=203.0.113.2 RUNDIR=$R timeout ${TMO:-170} $X cl node ${DRIVER:-tools/session.js}; RC=$?
kill $A $B $C $S 2>/dev/null; sleep 0.3; kill $WAN; sleep 0.5; python3 wan/topo.py down
exit $RC
