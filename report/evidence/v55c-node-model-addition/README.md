# V55c evidence — canonical node model addition session (2026-12-29)

**Session:** SSC-V55c (agent label for the operator's unnumbered post-V55b addition —
"CANONICAL NODE MODEL ADDITION", sections 3.7–3.12). **Baseline:** `main` @ `93507ee`
(V55b flake-disclosure closure) — zero commits after V55b verified at session start.
**Mandate:** record the operator's canonical node model addition as a binding addendum
and reconcile the active documentation; verify what can be verified with the freshly
supplied operator credentials. **Method note:** ALL fleet interaction below is READ-ONLY
over the operator-authorized UAEG MCP channels (all three nodes — including the first
live VPS-1 observation since V54). No host, DNS, Cloudflare, registration, or
Ookla-channel mutation of any kind. No official-client launch. Zero relay introduced.
No credential material of any kind is stored in this repository.

Evidence classes used: OBSERVED (direct live observation) · VERIFIED (independently
checked against raw bytes/platform sources) · RUNTIME (executed instrument).

## Inventory

| File | What it is | Class |
|---|---|---|
| `01-credentials-verified.txt` | The operator's fresh UAEG credentials for all three nodes verified LIVE (MCP initialize + server_info; key IDs/names only — never secrets). **Q-V55-1 RESOLVED**: the fresh VPS-1 key `k-989de2e67eb8` ("debian") works; the pre-rotation secret remains dead | OBSERVED |
| `02-platform-registration-2026-12-29.json` | Fresh read-only Ookla platform config-API lookups: VPS-1 = Server ID **75239** ("LUMAJANG NETWORKS"), VPS-2 = Server ID **16143** ("AN . NET"), both `host:8080`, both `host_functional=1` — closes the 3.10 inventory instruction "verify exact Server ID" for VPS-2 | VERIFIED |
| `03-fleet-audit-read-only.txt` | Live listeners + deployed-config reads on all three nodes (read-only `ss`/`systemctl`/`grep`/loopback `/hello` over UAEG): VPS-0 and VPS-2 daemons bind TCP+UDP `*:8080` ONLY; **VPS-1 daemon binds TCP+UDP `5060+8080` from its deployed properties** (the explicit operator external-compliance extra per V55 addendum §6 — first live VPS-1 observation since V54; Q-V55-3 unchanged); node `.env`s on the canonical V44 locator (V55b Q-V55-2 fix holds); `/hello` 200 everywhere; DNS resolutions | OBSERVED |
| `04-membership-snapshot.json` | Controller-SIGNED membership snapshot (loopback read-only GET with the on-host admin token): NetworkID `net-cab5e1b2`, revision 481, locator rev 7, canonical `master_api`; 3/3 members `healthy`+`reachable`, all `v1.6.0-beta.8` — VPS-0 `controller+node`, VPS-1 "LUMAJANG NETWORKS" (`node`), VPS-2 "AN-GROUP" (`node`), with Swarm NodeIDs | VERIFIED |

## Cross-references

* Binding addition (operator text verbatim + reconciliation):
  `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md`
* Execution report: `report/2026-12-29-v55c-node-model-addition-executed.md`
* Prior-session context: `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md`
  and `report/evidence/v55-architecture-lock/` (V55-06 Server-ID verification this session
  re-confirmed), `report/evidence/v55b-x7-dualstack/` (V55b).

## Honest limits

* The fleet audit is a point-in-time read-only snapshot, not continuous monitoring.
* The VPS-1 5060 listener is OBSERVED from the deployed properties + live sockets; its
  external reachability (path/NAT/firewall) was not probed from outside this session —
  only loopback health was checked, plus the registered endpoint form `host:8080`.
* No official-client session was run (AUD-36/44 discipline held; nothing to test against
  a new mechanism this session — the addition changes no code).
* The ~100 candidate fleet inventory (3.10) is operator-stated and NOT yet accessible;
  no candidate node was contacted, enrolled, or verified. No classification count within
  the candidate fleet is claimed.
