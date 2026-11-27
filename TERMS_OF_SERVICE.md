# Terms of Service — SpeedtestServerSwarm participation (DRAFT v0.1.0)

Status: operator draft, pending operator/legal review. Version string:
`tos-2026-11-27`.

## 1. What you contribute

By enrolling a host you dedicate that machine to running the Swarm's
native speedtest service. Requirements: a dedicated server or virtual
machine (no shared desktops), a public IPv4 (IPv6 optional), 8080 TCP+UDP
reachable (5060 optional for full official-host port parity), no traffic
shaping on the service ports, and outbound HTTPS 443.

You accept that speedtest traffic will consume the host's bandwidth and may
incur provider costs. You keep ownership of your host at all times; the
Swarm's authority covers ONLY the Swarm service on that host.

## 2. Explicit consent (one time, at enrollment)

Enrollment is automatic (no manual approval) but requires explicit consent,
recorded with this version string and your node's ed25519 identity:

- dedicated-host commitment and bandwidth/provider costs as above;
- telemetry: node health, measured capacity, latency/loss, software
  version, public network info (ASN/region) — shared with swarm members and
  the controller; NO user-identifying data, NO client identifiers;
- automatic signed software updates (staged rollout, health-checked,
  rollback-protected) — no repeated prompts;
- permitted service maintenance: drain, restart, signed update, rollback —
  via authenticated control plane, typed operations only;
- revocable operator administration of the Swarm service, and your right
  to leave at any time (below).

Noninteractive/unattended installs provide consent by pre-reading these
terms and passing the version string at enrollment; that is the documented
consent mechanism, not a bypass.

## 3. What the Swarm never does

- Never executes arbitrary commands, delivers scripts, or opens remote
  shells on your host from the control plane (typed service-lifecycle
  operations only).
- Never routes measurement payload through controllers or Cloudflare.
- Never exposes your OS credentials, private keys, or management access to
  other members.

## 4. Leave / uninstall

Any time: `sudo ./install.sh --uninstall` stops and removes the service and
local identity; the node announces its departure to reachable peers. Your
membership record expires by staleness; you may also request explicit
revocation from the operator.

## 5. Revocation & failure behavior

The operator may revoke a node (signed revocation list). Revoked or
stale-trust nodes: the native speedtest service keeps running standalone;
privileged swarm actions fail closed. Master outage: enrolled nodes continue
cooperative operation via peer exchange; fresh installs wait and retry with
jitter.

## 6. Warranty

None. Software as-is, MIT-licensed, no performance or availability
guarantees. This document is not legal advice; operator review pending.
