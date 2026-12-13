# V19 PORT-POLICY DECISION REPORT — SpeedtestServerSwarm

**Document ID:** SSC-REP-V19-PORTPOLICY  
**Date:** 2026-12-13 (WIB)  
**Mandate:** V19 Part 5.1 / Part 4.4  
**Evidence basis:** official Ookla Support documentation (verified online
2026-12-13), the live VPS-1 properties, the repository reference baseline,
the CONTRACT §2 / Constitution §8.5 texts.

---

## 1. The question

The operator-uploaded official reference (`OoklaServer.properties`, repo
root) specifies `tcpPorts/udpPorts = 5060,8080` and states the ports are
"required for speedtest.net servers". The project deployment profile
(`templates/OoklaServer.properties`) and the installer enforce 8080-only
for new nodes. V18-F06 recorded the tension as an open operator decision.
V19 Part 5.1 requires the verified official evidence and a documented
decision before anything changes.

## 2. Verified official evidence

**Speedtest Server Network Acceptance Policy — Ookla Support**
(<https://support.ookla.com/hc/en-us/articles/44460660814097-Speedtest-Server-Network-Acceptance-Policy>),
quoted verbatim:

> **Requirements** — The following criteria are required for a server to
> appear for testing on Speedtest.net:
> * **The use of port 8080 and 5060 for OoklaServer traffic and packet loss
>   measurements (TCP and UDP). No traffic policing/blocking or shaping is
>   allowed.**
> * Minimum bandwidth of 1 gigabit per second (1 Gbps)
> * A proper organization name and related website
> * Correct city and country as identified by the geoIP data of the server's
>   IP address
> * **HTTPS must be enabled** (a TLS certificate can be automatically
>   generated after submission of your server — Ookla's automated Let's
>   Encrypt provisioning — or manually installed provided that it is not
>   self-signed)
> * IPv4 and IPv6 functionality (for all servers in countries where IPv6
>   usage is higher than 30%), DNS AAAA and A records for the host name

> **Disqualifications** — A server will be denied for any of these reasons:
> * Duplicate IP address / Duplicate hostname
> * **Multiple OoklaServer hosts on one server**
> * **Not using port 8080 or 5060**
> * …

Corroborating sources: Ookla Support "Basic Server Daemon Configuration
Options" and the reference `OoklaServer.properties` itself ("The server
listens to TCP port 5060 and 8080 by default. These ports are required for
speedtest.net servers").

## 3. Findings

1. **For a REGISTERED speedtest.net host (VPS-1, Server ID 75239), ports
   5060 + 8080 on BOTH TCP and UDP are mandatory** under the official
   acceptance policy. Removing 5060 from VPS-1 would risk de-listing.
2. The live VPS-1 properties (adopted official profile, sha256 `9b0264d7…`
   backup / current `725b9eab…`) already run `5060,8080` TCP+UDP, and the
   live listeners confirm 5060+8080 are bound by the project daemon with
   full protocol parity (V18 audit + V19 fleet audit, 2026-12-13).
3. **CONTRACT §2 is NOT contradicted.** It governs the SWARM's mandatory
   inbound port (8080) and explicitly leaves additional ports optional,
   "configured only in properties". Constitution §8.5 already separates
   "Official Ookla hosting requirements and any additional ports required
   by the actual registered service" from the Swarm management port. The
   two policies govern different things: the Swarm needs 8080 everywhere;
   the OFFICIAL REGISTRATION needs 5060+8080 on the registered host.
   No contract change is required.
4. The deployment profile stays **8080-only**: new Swarm nodes are not
   registered speedtest.net hosts. Adding 5060 on a node that later becomes
   a registered host is a properties edit + registration flow (operator).
5. Two further official requirements are relevant to this project's
   compliance posture:
   - **HTTPS must be enabled** on registered hosts — the live VPS-1 serves
     TLS with a valid Let's Encrypt pair (`/etc/speedtestserver/tls/le-*`);
     V19's installer now validates pairs (match + expiry) and refuses
     https locators without a verified pair. The official binary's
     automated LE provisioning (which starts only after account.ookla.com
     submission) has NO equivalent in this daemon — `useLetsEncrypt=true`
     is upstream-reference-only (see the configuration reference §4).
   - **"Multiple OoklaServer hosts on one server" is a disqualification** —
     the VPS-2 leftover pre-reconciliation install
     (`/opt/speedtestserver`, not running, superseded by
     `/opt/speedtestserver-node`) is project-internal duplication, not a
     second Ookla host; still, it should be cleaned up at the next
     operator-approved VPS-2 maintenance window (one host, one install).

## 4. Decision (recorded; VPS-1 changes remain operator-gated)

| Host | Port set | Status |
|---|---|---|
| VPS-1 (registered, ID 75239) | **5060,8080 TCP+UDP** (official properties preserved) | RECOMMENDATION CONFIRMED with official evidence; the final F06 confirmation stays with the operator — no VPS-1 mutation was performed by V19 |
| VPS-0, VPS-2, future non-registered nodes | **8080-only** (deployment profile; installer-enforced) | ACTIVE policy; 5060 optional per properties if a node is ever registered |
| Firewall/UAEG | 22 (ssh), 3902 (UAEG, operator-approved management channel), 8080 (+5060 on VPS-1) | unchanged; F07 (UAEG public bind) remains an operator decision |

Enforcement already shipped with V19:

- `tests/config/parity.sh` (CI): the deployment profile must stay
  8080-only, must not ship active TLS placeholders, and the reference
  baseline must stay byte-stable (sha256-pinned) — unexplained drift fails
  CI.
- `internal/configfile` + the installer fail closed without 8080; the
  migration port check now covers TCP **and** UDP on both paths.

## 5. Operator items carried forward

1. F06 final confirmation (keep VPS-1 at 5060,8080) — recommendation now
   evidence-backed.
2. VPS-2 leftover `/opt/speedtestserver` (superseded duplicate install):
   schedule removal at the next authorized window.
3. VPS-2 on-disk properties (adopted legacy official profile, 5060,8080 +
   LE pair) are NOT yet applied to the running daemon (restart pending) —
   see the V19 fleet report; the restart is an operator-timed action.
