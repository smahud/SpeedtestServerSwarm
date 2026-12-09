# Operator Runbook — Safe Operations and Acceptance

**Last reconciled:** 2026-12-10  
**Binding architecture:** CONTRACT.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md.  
**Safety boundary:** This runbook does not authorize production deployment, VPS-2 installation, DNS changes, UAEG changes or Cloudflare resource changes.

## 1. Canonical topology

- VPS-0: Master Controller + native Swarm node; one member, counted once.
- VPS-1: registered official Ookla F-Node, Server ID 75239; native Swarm node; initial Cloudflare Guest provisioner.
- VPS-2: not deployed with this project; future Production Beta node.
- Every later project VPS/server: native node and automatic member after explicit ToS acceptance.
- Cloudflare Guest: shared signed metadata bridge, not a node, Controller replica, administrator or payload proxy.

All hosting labels (F/STC/H) are separate from membership. No per-node manual approval is permitted.

## 2. Critical consent and authority rules

Install + explicit acceptance of the complete current ToS automatically joins the host to the configured NetworkID. Decline means do not install. The accepted scope includes full root-equivalent remote administration by the authenticated Master Controller on VPS-0.

The current source is not yet compliant with the new scope:
- source ToS remains tos-2026-11-29;
- Controller still uses NodeActive=1 to activate its native node;
- current remote maintenance is typed-only;
- Guest is currently a Controller-signed discovery cache;
- V8 distribution still relays remote payload through ingress.

Do not treat existing binaries or old consent as the new production design. Use the gap register and current requirement matrix.

## 3. Installation rules

The intended stable entrypoints are install-controller.sh and install-node.sh, sharing installer/install-core.sh. Use only a verified release tag and the exact release-published command. Do not use the legacy install.sh path.

Target installation behavior:
1. Preflight host, architecture, config, ports and existing services without destructive changes.
2. Display the complete ToS including automatic membership and root-equivalent Controller authority.
3. Require explicit fresh acceptance. Decline aborts without installing a resident service/agent/helper.
4. Create/restore durable identity and consent.
5. Install native measurement service and Agent.
6. Automatically enroll; no manual Controller approval.
7. Report MEMBER_ACTIVE or MEMBER_PENDING_SYNC separately from Controller management online/offline.
8. VPS-0 installs Controller + native node automatically.
9. VPS-1 installs native node and provisions shared Guest using its local Cloudflare API token.
10. VPS-2 and later nodes use the same node path and auto-join.

The current installer still has manual NodeActive and optional --admin-authorized prompts. Until the source migration is complete, do not claim the target installer flow exists.

## 4. Controller and node health

A node's liveness is based on recent signed heartbeat and actual native service health. Distinguish:
- active: recent signed heartbeat and native endpoint healthy;
- suspect/degraded: missed or failing checks within policy;
- offline: lease/threshold expired;
- unknown: no recent verified observation;
- pending sync: local consent/identity accepted but Controller has not durably acknowledged membership;
- management offline: no authenticated privileged Controller channel.

A cached Guest document is never proof that Controller or node is currently online.

## 5. Controller outage and recovery

During Controller outage:
- existing trusted native nodes continue serving subject to freshness/security lease policy;
- direct P2P exchanges verified state;
- Guest stores/forwards signed metadata and queued registration information;
- nodes retain bounded last-known-good state and retry independently;
- no peer or Guest creates policy or Controller signatures;
- no human per-node approval is requested when Controller returns.

If Controller, Guest and all known peers are unreachable, recovery waits for a trusted path. Never invent a membership acknowledgement or promote a node to Controller.

## 6. Guest provisioning and operations

VPS-1 is the initial provisioner. The Cloudflare API token is held locally on VPS-1 only, with narrow scope. It must not be stored in Git, Worker, Controller registry, other nodes, logs or reports.

The target Guest Worker:
- uses persistent KV;
- verifies Controller-signed policy/membership/locator records;
- verifies node-signed endpoint/health/capacity/version announcements;
- stores/forwards exact signed envelopes with sequence/expiry;
- supports bounded signed registration queueing while Controller is offline;
- never carries measurement payload or privileged jobs.

Current installer/guest-provision.sh is a manual provisioning script and the Worker currently handles Controller-signed discovery cache only. Do not claim full shared bridge operation until the node-signed protocol and live VPS-1 deployment are tested.

## 7. Root-equivalent Controller administration

The Controller must be able to perform legitimate host-level operations on every accepted node, not only typed service actions. Before enabling this capability:
- confirm fresh ToS acceptance;
- confirm mutually authenticated management channel;
- confirm per-node key identity and Controller-only authorization;
- verify signed job, expiry, replay guard, idempotency and bounded output;
- verify durable local and Controller audit;
- verify key rotation/revocation and emergency disable;
- verify rollback and out-of-band provider recovery.

Do not expose a public unauthenticated shell. Do not share root passwords. Do not accept peer or Guest-originated jobs. Current typed ops route is not the new management plane.

## 8. Measurement distribution operations

The final client path is one unmodified official client session to speedtest.lumajangnetworks.my.id:8080 / Server ID 75239. Before a production claim:
1. Record the exact release SHA and node health/capacity.
2. Capture VPS-1-only baseline.
3. Start native and physical NIC counters on at least two nodes.
4. Run one official client session.
5. Prove at least two physical DL contributors and at least two physical UL contributors.
6. Prove no VPS transits all remote payload.
7. Verify EXIT=0, TLS/session/UDP loss semantics and genuine result.
8. Test node withdrawal, re-steering, rollback and return to VPS-1-only.

V8 ingress relay is intermediate only. V9 ECMP CI/netns is lab only. Neither is final physical acceptance.

## 9. Host protection and rollback

- Preserve UAEG and all unrelated host configuration.
- Back up current binary, properties, environment, service unit, firewall and relevant data before an authorized host change.
- Keep existing Ookla service available during VPS-1 qualification; do not replace its daemon or properties blindly.
- Do not open ports beyond the documented 8080 mandatory Swarm port without operator approval.
- Use transactional update and rollback.
- Never store tokens or private keys in repository files or evidence artifacts.

## 10. Lifecycle: leave, revoke and uninstall

Leaving must:
1. authenticate the node's identity;
2. send a signed leave/revocation request when Controller is reachable;
3. stop privileged management channel and withdraw capacity;
4. propagate durable revocation/tombstone;
5. remove project service safely;
6. preserve or purge identity/state only according to explicit operator choice and documented semantics.

A revoked identity cannot silently rejoin. Rejoining requires fresh ToS acceptance and the defined identity lifecycle.

## 11. VPS-2 Production Beta gate

VPS-2 deployment is operator-only and not authorized by this documentation task. Before deployment:
- new ToS and source consent migration pass;
- Controller root-equivalent management works on VPS-0 and a test node;
- VPS-0 is Controller + native node by default;
- VPS-1 is verified as native member and Guest provisioner;
- shared Guest and Controller-outage recovery pass;
- physical data-plane candidate is validated or beta scope explicitly retains V8 as intermediate without calling it final;
- exact release SHA has all CI checks green, signed artifacts and rollback plan;
- operator explicitly authorizes deployment.

Production Beta validates VPS-0/VPS-1/VPS-2 together. Production Final requires all physical, security, soak, rollback and operational acceptance gates plus operator approval.
