# VPSxxx Manual Production Beta Runbook

**Document ID:** SSC-OPS-VPSXXX-RUNBOOK
**Version:** V17 (2026-12-13)
**Audience:** the operator, performing the Production Beta deployment
**Status:** part of the V17 BETA_READY package

**V19 update (2026-12-13):** the one-invocation installer now RENDERS the
role templates (`templates/env.node`) instead of generating a parallel
`.env`; the rendered file is structurally verified against the release
template, TLS pairs are validated before any mutation (placeholder values,
mismatch, expiry = CONFIG_INVALID), and the official reference properties
baseline is documented in
[configuration-reference.md](configuration-reference.md). The interactive
forms below are unchanged in shape — the values you supply land in the
rendered `.env` exactly as before. 8080-only remains the port policy for
new nodes.

> **V41 update (2026-12-25) — reconciliation note (additive; no historical
> text removed):**
>
> 1. **Release-tag binding.** The `v1.6.0-beta.1` tag literal in §2/§3 is a
>    V17-era PLACEHOLDER, not the deployment tag. The recorded release
>    procedure targets `v1.6.0-beta.3` as the next RC (cut from a green
>    `main` SHA, signed by keypair #6 held on VPS-0 — CONTRACT §9), and the
>    source installer at current `main` pins `v1.6.0-beta.2`. Bind the tag
>    ONLY from the accepted release notes at the RC ceremony (map item P8)
>    and re-verify the `CORE_SHA256` pin at that tag before use.
> 2. **V30 network-entropy supersession (operator decision 2026-12-18).**
>    The fabric/VIP/route-lease passages in §4, the "per-worker
>    attribution" checklist row in §5 and the fabric paragraphs in §8
>    predate that decision: provider fabric (BYOIP+BGP, anycast, shared
>    VIP, pass-through L4, NOC steering) is OUT OF SCOPE as a solution
>    path. Serving-eligibility evaluation proceeds through
>    node-controlled, signed control-plane state, and NO BETA gate may
>    rely on multi-worker payload contribution until a client-usable
>    referral mechanism is proven (V30 clause; X1 is the only live
>    corridor candidate — see
>    [production-beta-achievability-map.md](production-beta-achievability-map.md)).
>    The marked passages read as HISTORICAL, not as current instructions.
> 3. **Architectures.** The release chain supports amd64 and arm64 (gate
>    G5); confirm the arch row below against the accepted RC release
>    notes.
> 4. This runbook remains operator-only; `VPSxxx` stays LOCKED until
>    BETA_READY (acceptance unchanged at the time of this note).

This runbook documents the OPERATOR-ONLY manual deployment of the
SpeedtestServerSwarm release candidate on a fresh, operator-selected host
(`VPSxxx`). The deployment is deliberately performed by the operator —
not by a development agent — as the product acceptance test of generic
installation and multi-node extensibility (operator decision addendum
[SSC-DEC-2026-12-13-ADDENDUM](../context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md) §1/§5/§6).

VPSxxx may be at ANY provider, ISP, ASN, country or network. There must be
NO manually preconfigured backend list, NO manual registry editing on
existing nodes, NO separate manual enrollment and NO hardcoded VPS-2
identity, address or hostname anywhere in the flow below.

---

## 1. Preconditions

| Item | Requirement |
|---|---|
| Host | A FRESH VPS, dedicated to this project (no unrelated workloads; the installer's dedicated-host preflight enforces this — competing speedtest daemons, web panels or tenant services cause a fail-closed refusal) |
| OS | Debian 12/13 or Ubuntu 22.04/24.04, amd64, systemd |
| Root | The operator holds root (the installer must run as root) |
| Ports | Inbound 8080/tcp+udp only (Swarm + measurement). The approved public serving policy is 8080-only — no 5060, no additional public ports (V18 Part 9; UAEG port stays on VPS-0 only) |
| Internet | The host can reach the controller endpoint and the release URLs |
| Identity | Nothing preinstalled from this project — a truly fresh host |

## 2. Release candidate (produced by V17)

- Release tag: `v1.6.0-beta.1` (cut from the exact green `main` SHA; see the
  release notes for the SHA and the CI run URL).

> **[V41 2026-12-25]** The tag literal above is a placeholder — bind it at
> the RC ceremony; see the V41 update note at the top of this file.

- The installer entrypoint `install-node.sh` at the tag pins the sha256 of
  the installer core; the core embeds the release trust anchor and pins the
  updater; the binary is verified against a signed per-arch manifest.
- Verify out-of-band before trusting the channel:
  `sha256sum` of the launcher at the tag, and the tag's git commit signature
  and CI status (the release notes list the exact run).

## 3. One-invocation installation

The installer is ONE invocation and collects everything it needs inside
that invocation (ToS acceptance, controller locator, public endpoint) —
there is no config-first stop and no second run. Because the ToS requires
an affirmative response IN the invocation, use the interactive form at a
root terminal (recommended — every input is prompted with defaults):

```bash
curl -fsSL -o install-node.sh https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.6.0-beta.1/install-node.sh
less install-node.sh                       # review; verify the CORE_SHA256 pin
sudo bash install-node.sh
# -> the complete ToS is displayed; type ACCEPT (or rerun with --accept-terms)
# -> controller locator: press Enter for the fleet default
#    (https://speedtest.yapsidarussalam.or.id:8080 — VPS-0's own domain,
#    the V44 canonical Controller locator)
# -> public node endpoint: press Enter for the auto-detected http://<ip>:8080
```

For non-interactive provisioning (no TTY), pass every input explicitly —
a piped invocation without them fails closed in CONFIG_INVALID by design:

```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.6.0-beta.1/install-node.sh \
  | sudo bash -s -- --accept-terms \
      --master https://speedtest.yapsidarussalam.or.id:8080 \
      --advertise http://<VPSXXX-PUBLIC-IP>:8080
```

If the host already runs an official OoklaServer (any unit name, any
directory, provider images included), the installer discovers it,
preserves its OoklaServer.properties byte-for-byte, stops + disables the
legacy service, records the migration inventory and adopts the legacy
properties automatically (V18 Part 7).

What the one invocation does (fail-closed at every step):

1. Preflight: dedicated-host check, systemd, root, arch, disk.
2. Full ToS display (`TERMS_OF_SERVICE.md`, version `tos-2026-12-10`) and
   the dedicated-host commitment. The operator accepts with
   `--accept-terms` IN THE SAME INVOCATION. Declining leaves ZERO project
   artifacts (no daemon, no user, no unit, no state).
3. Controller trust bootstrap: the installer fetches the CONTROLLER's
   SIGNED discovery document from the master endpoint, verifies the
   Ed25519 signature against the pinned trust anchor, and captures the
   canonical NetworkID (`net-…`) from the VERIFIED document — never from a
   guess, never hand-edited.
4. Signed release download: the binary must match the signed per-arch
   manifest (version, arch, sha256) verified against the embedded anchor.
5. Automatic enrollment: the node joins THE SAME NetworkID with a durable
   identity generated on the host. No manual approval, no standalone mode,
   no pending state is ever reported as success.
6. The privileged root-owned executor is installed (P0-C), systemd units
   start, and the node begins heartbeating.

## 4. Post-install automatic behavior (verify, do not configure)

Within a few heartbeat intervals (~60 s) VPSxxx must, WITHOUT any manual
action:

- appear in the fleet registry on the controller (member, healthy);
- exchange signed membership/endpoint/capacity metadata with VPS-0/VPS-1/VPS-2
  through the controller and bounded P2P;
- report REAL measured capacity (independent DL/UL EWMA from its own
  serving counters);
- receive route-lease policy only if it is (and while it remains) healthy,
  reachable and worker-capable — a NAT-fronted host without a direct
  serving path stays a MEMBER but is never misreported as a serving worker;
- if its network path supports direct serving under the operator's fabric
  arrangement, announce the shared serving VIP locally strictly while a
  verified, unexpired, node-bound lease is held (fail-closed on expiry).

> **[V41 2026-12-25]** The route-lease/VIP/serving-eligibility bullets
> above are HISTORICAL under the V30 network-entropy decision — see the
> V41 update note at the top of this file.

## 5. BETA_DEPLOYED acceptance checklist

Tick every box with evidence (commands are diagnostics; see §7):

- [ ] One-invocation install completed; second invocation is a no-op
      (idempotent) or a verified update.
- [ ] Same NetworkID as the development cluster (from the SIGNED discovery
      document — no manual network-id typing beyond the installer flow).
- [ ] Automatic membership: `systemctl status speedtestserver-node` running;
      the controller's member view lists VPSxxx with its durable NodeID.
- [ ] Automatic discovery: VPSxxx learns the fleet members and endpoints
      from signed snapshots; P2P converges.
- [ ] Automatic endpoint + capacity propagation: the member's heartbeat
      capacity fields show real measured DL/UL (not zero, not noise).
- [ ] Serving eligibility is CORRECT for this host's network: direct path
      verified where the fabric permits; otherwise the node is honestly
      reported as member/not-serving-eligible.
- [ ] Real contribution where the fabric permits: an official-client session
      (non-publishing) shows per-worker attribution including VPSxxx.
        **[V41 2026-12-25: superseded wording — V30 clause; see the V41
        update note at the top of this file.]**
- [ ] No static VPS-2 dependency anywhere: nothing references VPS-2's
      address, hostname or backend list.
- [ ] No manual backend registry configuration was performed at any step.
- [ ] Restart test: `systemctl restart` preserves identity, membership and
      (if leased) the serving announcement.
- [ ] Recovery test: after a host reboot, the node re-enrolls from durable
      state automatically.
- [ ] Update test: the signed updater applies a same-channel release and
      rolls back on failure.
- [ ] Revocation/leave test (optional but recommended): operator-initiated
      leave leaves no project artifacts.

## 6. Rollback

```bash
sudo bash install-node.sh --uninstall        # leave + stop + remove (state preserved)
sudo bash install-node.sh --uninstall --purge # additionally remove local state/identity
```

The leave announcement is best-effort; local teardown never blocks on
controller reachability. Existing development-cluster nodes need NO manual
changes when VPSxxx joins or leaves (membership converges automatically).

## 7. Diagnostics on VPSxxx

```bash
systemctl status speedtestserver-node speedtestserver-executor-node
journalctl -u speedtestserver-node -n 100 --no-pager
cat /var/lib/speedtestserver-node/agent_state.json     # enrolled state
cat /var/lib/speedtestserver-node/route_lease.json     # lease (when fabric-authorized)
tail /var/lib/speedtestserver-node/metrics.jsonl       # measurement events
ss -tlnp | grep -E ':8080'                              # serving port (8080-only policy)
```

## 8. Expected honest limitations

- If VPSxxx's provider is NAT-fronted (no routable prefix, no BGP), the
  node joins and reports capacity but CANNOT receive a serving VIP
  announcement from the shared-endpoint fabric. That is the documented,
  honest state (member / not serving-eligible) — not an installation
  failure and never a misreported "serving worker".
- A production anycast/ECMP fabric (BYOIP+BGP or provider anycast) is an
  operator commercial decision; the signed route-lease control surface is
  ready and drives any FRR/BIRD-style announcer the operator arranges.

> **[V41 2026-12-25]** HISTORICAL under V30 — the provider-fabric route is
> out of scope as a solution path; see the V41 update note at the top of
> this file.

- LAB evidence from the development cluster never substitutes for the
  physical acceptance above.
