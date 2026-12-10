# P0 source-gap inventory — read-only audit, 2026-12-10

**Repository:** `smahud/SpeedtestServerSwarm`  
**Audited branch:** `main`  
**Audited base SHA:** `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2`  
**Scope:** read-only source inspection; no source files or live hosts changed  
**Verdict:** P0 policy approved; current source is NOT P0-COMPLIANT

This report maps the approved P0 policy to the actual source locations. It supplements, but does not replace, the binding [CONTRACT](../CONTRACT.md), [ToS](../TERMS_OF_SERVICE.md), [Architecture Constitution v1.1](../docs/architecture/ARCHITECTURE_CONSTITUTION.md) and [V11 master prompt](../docs/context/MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md).

## 1. Consent and ToS version

| Source | Observed behavior at audited SHA | Required P0 change |
|---|---|---|
| [internal/swarm/swarm.go](../internal/swarm/swarm.go#L16-L18) | `ToSVersion = "tos-2026-11-29"` | Set exact current version `tos-2026-12-10`; test version mismatch and explicit re-acceptance |
| [internal/consent/consent.go](../internal/consent/consent.go#L27-L35) | Consent record contains Version, NodeID, AcceptedAt, DedicatedHost and optional `AdminAuthorized`; no NetworkID binding | Remove optional admin-consent model; bind consent to NodeID + the single canonical NetworkID + ToS version + acceptance time + dedicated-host declaration. Seed operator-approved `tos-2026-12-10` acceptance for existing VPS-0/VPS-1 identities without a second prompt |
| [internal/consent/consent.go](../internal/consent/consent.go#L39-L79) | `Accept(..., dedicatedHost, adminAuthorized, ...)` persists both booleans | Replace with one explicit acceptance record for current ToS and mandatory dedicated-host policy; atomic migration, permissions and rollback |
| [internal/consent/consent.go](../internal/consent/consent.go#L82-L119) | `Check` validates record, version, optional NodeID and dedicated-host declaration | Also validate NetworkID and exact current policy; ensure old consent cannot enable the new privileged executor |

**Important:** `AdminAuthorized` is a legacy separate permission. The operator explicitly approved `tos-2026-12-10` for the only two existing project hosts, VPS-0 and VPS-1; the implementation must persist those accepted consent records against their existing NodeIDs and the single canonical NetworkID without prompting again. This approval comes from the operator's explicit decision, not from silently reinterpreting old `tos-2026-11-29` records. VPS-2 and future installs explicitly accept during the same invocation. No other pre-existing project VPS/user exists.

## 2. Installer and installation transaction

[installer/install-core.sh](../installer/install-core.sh#L30-L60) documents and implements the old config-first flow:
- missing config files are prepared, then installer exits `CONFIG_REQUIRED`;
- owner edits .env and OoklaServer.properties and reruns;
- `NATIVE_READY_PENDING_ENROLLMENT` is reported as exit 0.

[installer/install-core.sh](../installer/install-core.sh#L81-L90) accepts `--accept-terms`, `--admin-authorized` and `--auto-update` as separate opt-in flags.

[installer/install-core.sh](../installer/install-core.sh#L451-L478) stops before installation to require manual editing and currently describes `NodeActive=1` as an opt-in added by hand.

[installer/install-core.sh](../installer/install-core.sh#L551-L555) accepts Controller `NodeActive` absent/0/1, preserving production controller-only mode.

[installer/install-core.sh](../installer/install-core.sh#L591-L611) requires a second consent invocation; it explicitly describes typed administration as optional.

[installer/install-core.sh](../installer/install-core.sh#L758-L764) writes consent through a separate daemon invocation and passes the optional admin flag.

[installer/install-core.sh](../installer/install-core.sh#L975-L997) reports controller-only or pending-unenrolled states as successful statuses.

**Required P0 transaction:** for existing VPS-0/VPS-1, preserve identity and persist the operator-approved current-ToS consent without another prompt; for VPS-2/future installs, display the full current ToS and dedicated-host commitment before project mutation and obtain explicit acceptance in that same invocation. Then perform dedicated-host/no-mixed-workload preflight; generate minimum config automatically; verify signed release and Controller trust; install; automatically enroll; verify signed membership, native health and secure admin channel; then report success. Decline/cancel or failed trust/enrollment must roll back all project artifacts/services/units/executor. No successful standalone or pending-unenrolled install.

The current source stores `DedicatedHost=true` in consent but the installer path inspected here does not perform a comprehensive host workload isolation check before accepting that declaration. P0 needs a clear, bounded and testable dedicated-host preflight; it must not mistake required OS/security/management agents for unrelated application workloads.

## 3. Production Controller role

[cmd/speedtestserver/main.go](../cmd/speedtestserver/main.go#L150-L160) defaults `NodeActive=false` and allows absent/0 for a Controller.

[cmd/speedtestserver/main.go](../cmd/speedtestserver/main.go#L244-L267) registers VPS-0 as a native member only when `NodeActive=1`; otherwise it starts a controller-only process.

**Required P0 change:** production Controller role always includes the native measurement service and exactly one membership record. Missing/0 `NodeActive` must fail production validation or be removed as a production selector. Controller-only fixtures may remain only in isolated tests.

## 4. Existing administration implementation

[cmd/speedtestserver/main.go](../cmd/speedtestserver/main.go#L72-L74) exposes `--admin-authorized` as a separate consent flag.

[cmd/speedtestserver/main.go](../cmd/speedtestserver/main.go#L575-L635) wires `RequireAdminConsent` into the Agent and refuses directives unless the separate flag was recorded.

[internal/swarm/maintenance.go](../internal/swarm/maintenance.go#L1-L60) explicitly defines maintenance as a closed typed enum and rejects arbitrary commands/scripts.

[internal/control/api.go](../internal/control/api.go#L437-L448) registers the existing `POST /swarm/v1/admin/ops` route.

[internal/control/api.go](../internal/control/api.go#L1537-L1735) implements the bounded typed-operation queue, signed maintenance directive, expiry and bounded audit. This is useful legacy maintenance evidence but is not the approved full root-level administration capability.

**Required P0 change:** implement a dedicated Controller-to-node privileged task channel and isolated root-owned executor. The Controller must be able to perform full root-level administration and arbitrary commands/scripts on every project VPS, including VPS-0 itself; this is not limited to a fixed maintenance allowlist. Retain least privilege for the network-facing measurement/control daemon. The new executor must validate Controller authorization, NetworkID, target NodeID, expiry, sequence/nonce and revocation before execution; audit the full lifecycle and redact secrets.

## 5. Transport and security prerequisites

The current code has Controller-signed snapshots/directives and operator bearer-protected admin routes. A signature authenticates content but does not provide confidentiality or by itself prove an authenticated encrypted transport. The last recorded live VPS-0 endpoint was plain HTTP on port 8080; this must be revalidated before deployment.

**Do not enable root execution over unauthenticated plaintext HTTP.** P0 must provide TLS/mTLS or a demonstrably equivalent authenticated encrypted Controller-to-node channel, with key separation from the release signer and Cloudflare provisioning tokens. The node executor must be root-owned and separated from the network-facing daemon; peer/Guest/anonymous/foreign-network/wrong-target/expired/replayed/revoked tasks must fail closed.

## 6. Agent and membership lifecycle

[internal/swarm/agent.go](../internal/swarm/agent.go#L54-L60) gates enrollment on durable consent.

[internal/swarm/agent.go](../internal/swarm/agent.go#L110-L121) includes a separate `RequireAdminConsent` hook for typed maintenance.

[internal/swarm/agent.go](../internal/swarm/agent.go#L163-L169) models standalone/pending/enrolled/draining/left states, and the Agent retries enrollment in pending/standalone state.

[internal/swarm/agent.go](../internal/swarm/agent.go#L263-L264) documents `NATIVE_READY_PENDING_ENROLLMENT`.

The Agent's retry behavior remains useful for a project node that temporarily loses Controller reachability. Every project VPS is a member by design; there is no installed standalone/non-member state. The installer acceptance gate is different: a fresh production install must not be declared successful until enrollment is verified. If initial trust/enrollment cannot complete within the bounded install transaction, roll back.

## 7. Recommended implementation order

1. Update consent schema and `ToSVersion`; implement explicit migration from the old version with no silent privilege upgrade.
2. Implement one-invocation installer transaction and dedicated-host preflight; remove `--admin-authorized`, config-first second run and pending-unenrolled success.
3. Force VPS-0 controller+node in production; remove controller-only production path.
4. Design and implement authenticated/encrypted admin transport and root-owned executor with target binding, signature, expiry, replay protection, revocation and durable audit.
5. Implement Controller-managed OS/project update, health check and rollback orchestration.
6. Add positive and negative tests for every requirement; keep old typed operations only as convenience wrappers or remove them when redundant.
7. Run full Go, race, installer, Guest, scale and V9 tests; every pushed SHA green.
8. Cut a new signed release only with operator-held release key; deploy only after explicit operator authorization.

## 8. Explicit non-actions

This audit did not modify source code, release assets, VPS-0, VPS-1, VPS-2, UAEG, DNS, firewall, Ookla registration or Cloudflare production. It did not enable root command execution. Source implementation and live-host acceptance remain OPEN.

**End of read-only P0 source-gap inventory.**
