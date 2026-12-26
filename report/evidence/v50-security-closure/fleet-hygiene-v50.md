# V50 — fleet hygiene execution record (V49-Q3 executed under the locked §0.2.2 dedicated-host term)

Date: 2026-12-27. Authorization basis: the operator's full-completion
mandate + CONTRACT §0.2.2 ("Every managed Swarm host is dedicated to
OoklaServer and SpeedtestServerSwarm. No unrelated application, tenant,
customer workload, public service or benchmark workload may share the
host or compete with the measurement service."). All actions below are
reversible; every backup is byte-exact and root-owned.

## VPS-2 (kudus.an-group.my.id, node)

1. **Dormant legacy tree REMOVED** (V49 Phase 6 finding C-hygiene-1):
   /opt/speedtestserver (beta.1 binary e4b62432…, 7,418,008 B, dated
   Dec 13) + /var/lib/speedtestserver (installed_version=1.6.0-beta.1)
   — inert drift/confusion hazard beside the active node install.
   Byte-exact backup FIRST: /root/v50-hygiene-backup-20261226T203331Z/
   legacy-speedtestserver-tree.tar.gz (3,149,148 B).
   Rollback: tar -xzf <backup>/legacy-speedtestserver-tree.tar.gz -C /
2. **Operator measurement crons REMOVED** (the 5-minute + hourly
   loopback speedtest loops — benchmark workload on the measurement
   host; crontab backed up to the same dir). zt-moon-updater kept
   (network management infrastructure).
   Rollback: crontab <backup>/crontab.bak
3. **nPerfServer STOPPED + DISABLED** (observed at 1336% CPU by V49,
   101% at execution time; unrelated benchmark workload competing with
   the measurement service; load was 6.6–7.6 pre-cleanup). Unit file
   preserved (no uninstall).
   Rollback: systemctl enable --now nperf-server
4. Verification: speedtestserver-node ACTIVE, hello parity banner,
   installed_version 1.6.0-beta.7, registry healthy; post-cleanup CPU:
   top consumer zerotier-one at 0.5% (host effectively idle; the load
   average decays from the pre-cleanup period).

## VPS-1 (speedtest.lumajangnetworks.my.id, official F-Node 75239)

1. **.env master-domain NORMALIZED** (V49 Phase 6 finding C-hygiene-3):
   STS_MASTER_API https://controller.lumajangnetworks.my.id:8080 ->
   https://speedtest.yapsidarussalam.or.id:8080 (the V44 canonical
   domain). Backup: /root/v50-hygiene-backup-20261226T203348Z/env-node.bak.
   Service restarted; agent re-started with the canonical seed
   (journal: master=https://speedtest.yapsidarussalam.or.id:8080
   anchor=true); heartbeats resumed (registry last_seen fresh);
   the signed locator remains authoritative either way.
2. **nPerfServer STOPPED + DISABLED** (same C5 dedicated-host class;
   was idle at execution time).
   Rollback: systemctl enable --now nperf-server
3. Verification: service ACTIVE, hello parity, journal clean, registry
   3/3 reachable with fresh heartbeats post-restart.

## Intentionally NOT touched

- ZeroTier (zt-moon-updater): management/network-access infrastructure
  (permitted class); removing it could cut an operator access path.
- DNS, registration, Ookla identity 75239, provider infrastructure: no
  mutation of any kind.
