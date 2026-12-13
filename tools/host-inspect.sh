#!/bin/bash
# tools/host-inspect.sh — SpeedtestServerSwarm V18 read-only host inventory.
# Collects identity, network, listeners, services, project state and Ookla
# artifacts WITHOUT mutating anything. Evidence tool for V18 Phase A/D/E/F.
# Secrets are never printed: .env is shown as KEYS ONLY; properties values
# are shown except passwords (redacted).
set -u
sec() { echo; echo "##### $1 #####"; }

sec "IDENTITY"
hostname; hostnamectl 2>/dev/null | head -6
grep -E '^(PRETTY_NAME)=' /etc/os-release 2>/dev/null
uptime; nproc; free -m | sed -n 2p; df -h / | tail -1
date -u "+UTC %Y-%m-%d %H:%M:%S"

sec "NETWORK"
ip -br addr
ip route show default; ip -6 route show default 2>/dev/null | head -2
for i in $(ls /sys/class/net | grep -v lo | head -4); do
  echo "$i mtu=$(cat /sys/class/net/$i/mtu 2>/dev/null)"
done
timeout 12 curl -4 -s https://ipinfo.io/json 2>/dev/null | head -14 || echo "(v4 egress fail)"
timeout 8 curl -6 -s https://ipinfo.io/ip 2>/dev/null && echo " (v6 ok)" || echo "(no v6 egress)"

sec "LISTENERS"
ss -ltnp 2>/dev/null | awk 'NR==1 || /LISTEN/' | head -30
echo "--- udp"; ss -lunp 2>/dev/null | head -12

sec "FIREWALL (first 20)"
(nft list ruleset 2>/dev/null || iptables -S 2>/dev/null) | head -20

sec "PROJECT+OOKLA SERVICES"
systemctl list-units --all --no-pager 2>/dev/null | grep -iE 'ookla|speedtest' | head -12
echo "--- unit-files"
systemctl list-unit-files --no-pager 2>/dev/null | grep -iE 'ookla|speedtest' | head -12
echo "--- processes"
ps aux | grep -iE 'ookla|speedtestserver' | grep -v grep | head -8

sec "OOKLA ARTIFACTS"
timeout 25 find / -xdev -name 'OoklaServer.properties' -not -path '/proc/*' 2>/dev/null | head -6
P=$(timeout 25 find / -xdev -name 'OoklaServer.properties' -not -path '/proc/*' 2>/dev/null | head -1)
if [ -n "${P:-}" ]; then
  echo "PROPS=$P"; sha256sum "$P"
  sed -e 's/\([Pp]assword[^=]*=\).*/\1<redacted>/' "$P" | head -25
fi
echo "--- ookla dirs"
ls -d /opt/ookla* /usr/local/ookla* /root/OoklaServer* /opt/speedtestserver* 2>/dev/null

sec "PROJECT STATE"
ls -la /opt/speedtestserver /opt/speedtestserver-node 2>/dev/null | head -20
ls -la /var/lib/speedtestserver /var/lib/speedtestserver-node 2>/dev/null | head -16
for E in /opt/speedtestserver/.env /opt/speedtestserver-node/.env; do
  if [ -f "$E" ]; then echo "ENV=$E KEYS:"; sed 's/=.*/=<redacted>/' "$E"; fi
done
for M in /var/lib/speedtestserver/members.json /var/lib/speedtestserver-node/agent_state.json /var/lib/speedtestserver-node/registry.json; do
  [ -f "$M" ] && echo "--- $M" && head -c 900 "$M" && echo
done

sec "SYSTEMD OOKLA UNITS (raw)"
for U in $(systemctl list-unit-files --no-pager 2>/dev/null | grep -iE 'ookla|speedtest' | awk '{print $1}' | head -4); do
  echo "=== $U ==="; systemctl cat "$U" 2>/dev/null | head -18
done

sec "UAEG"
uaeg version 2>/dev/null; uaeg status 2>/dev/null | head -8
echo; echo "##### END INVENTORY #####"
