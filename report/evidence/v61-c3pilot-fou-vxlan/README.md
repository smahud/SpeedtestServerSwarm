# V61 — C-3′ real-fleet pilot: worker-side steering infrastructure PROVEN, provider-edge return-path blocker found (executed 2026-12-31)

Session label V61 (continuation of the V59/V60 line under the C-3′ baseline-lock mandate).
Baseline: `main` @ `95b1277` (V60 final; verified clean at session start).
Access: UAEG MCP on all three nodes (root, via the task-supplied agent keys); GitHub push via the task-supplied disposable PAT. No DNS/Cloudflare/Ookla mutation.

## What this session set out to do

Mandate Workstream A: reproduce the C-3′ download distribution on the ACTIVE fleet
(VPS-0/VPS-1/VPS-2) with the unmodified official CLI, per the 10-step sequence.

## State verification first (steps 1–3) — all read-only

| Item | Result |
|---|---|
| VPS-0 recovery | UP (host up since 2026-12-27 11:26; the V60 outage was network-level, recovered; DDNS now `125.163.136.19` — the task block's `125.163.142.97` is STALE) |
| Versions | VPS-1 + VPS-2 = `1.6.0-beta.9` (digest `0b0789bb…` == kit); **VPS-0 = `1.6.0-beta.8`** (the interrupted deployment never completed — controller binary digest `aa6128a3…`) |
| Services | 3/3 daemons+executors active; TCP+UDP `*:8080` listeners on all three |
| Fleet reachability | MCP via hostnames only (raw-IP TLS cert mismatch on VPS-1/VPS-2) |
| Official listing | **75239 present (`host_functional=1`)**; **16143 ABSENT** (new finding — VPS-2's host is up and serving; classification stays operator-confirmed F-Node per node-model §3.10; recorded as an operator item) |
| Kernel modules | VPS-0/VPS-1: ip_vs+ipip+fou+vxlan all loadable. VPS-2 (LXC, shared Proxmox 6.17.2 kernel): **no ip_vs/ipip/fou module files, but vxlan+bridge WORK** |
| NAT forwards | VPS-0 home router: TCP 8080/3902 + **UDP 8080 AND UDP 3902 statically forwarded** (new finding). VPS-2 Proxmox: TCP 8080/3902 + **UDP 8080 forwarded**; UDP 3902/4789 NOT forwarded |

## The pilot (steps 5–9) — what was built and what was proven

Two NAT-traversing kernel steering paths were designed, built, and verified live
(the V54 blocker "IPIP inbound leg blocked for every current non-ingress member" is SOLVED):

1. **fou-IPIP path to VPS-0** (`PASS_INFRA`): ingress `t-vps0` (ipip + `encap fou
   encap-sport 5555 encap-dport 3902`, remote `125.163.136.19`) → home router's
   STATIC UDP-3902 forward → VPS-0 `ip fou add port 3902 ipproto 4` → tunl0 decap
   (requires the inner tunnel address `10.99.11.2/32` LOCAL on tunl0 — the missing
   detail that initially blackholed the decap) → nft/iptables DNAT `iif tunl0,
   daddr VIP → 172.16.103.103` → local listener. **Verified end-to-end**: SYNs
   steered, inner SYN emerges on tunl0, DNAT matches, SYN-ACK egresses eth0 with
   source = VIP (conntrack reverse translation = DSR semantics).
2. **vxlan-DR path to VPS-2** (`PASS_INFRA`): `vx61` (id 61, dstport 4789) both
   sides; VPS-1 sends via `iptables nat OUTPUT DNAT` to 157.20.207.213:**8080**
   (the Proxmox's only forwarded UDP port); VPS-2 receives via an nft rule matching
   the VXLAN header (flags 0x08000000 + VNI 0x3d) on dport 8080 → `redirect to
   :4789`; **`nolearning` on both devices is REQUIRED** (without it, FDB learning
   follows the NAT-rewritten remote addresses and sends replies to the gateway).
   **Verified**: ARP adjacency resolves, 4/4 pings, full TCP connections steered
   to the production daemon on VPS-2 (metrics recorded), handshake completes,
   daemon data + DSR egress with VIP source observed on eth0.

Also proven live: the sandbox client and a VPS-0 client can connect through the
whole chain (edge → IPVS → tunnel → worker), and the workers terminate the
connections (the production daemon's `conn_open` events from the edge-SNAT'd
client `45.126.249.249`).

## The blocker (step 6–10 outcome) — precisely evidenced

**The VPS-1 provider edge (the L4 front at `45.126.249.249`) kills every session
whose server-side returns arrive from a non-/29 path.** Evidence chain:

* Dual-side captures show: SYN (steered to worker) → SYN-ACK egresses worker with
  VIP source (DSR) → handshake completes → client data reaches the worker's
  daemon → worker's ACK+data egress DSR → **~60 ms later a RST arrives from the
  edge** (`.249:P`, seq = client seq space, `id 0`, **TTL 51 vs client TTL 47**
  — a middlebox ~4 hops closer than the client, i.e. the edge), the client's data
  then retransmits (the return packets were never relayed).
* Replicated: from the sandbox AND from VPS-0 (two different client ISPs), on
  test port 8081 AND **production port 8080**.
* On 8080 with `wrr` localnode:VPS-2 = 1:1: exactly the 4 probes steered to VPS-2
  (nft counter = 4 SYNs) got RST'd; the 2 localnode probes answered
  `HELLO 2.11 (2.11.5)` — perfect correlation (the ONLY variable is the backend's
  return path).
* Mechanism (best-supported reading): the edge SYN-proxies/pre-warms client
  handshakes ("pre-warmed half-open L4 edge pool", V46) and accepts the
  backend-destined traffic, but its pool **un-NAT path never relays WAN-side
  packets whose source is the /29 backend subnet** (anti-spoof class) — the
  workers' DSR returns (VIP-sourced from the internet) are dropped, and the edge
  resets the session. This is consistent with V54's finding that VIP-sourced
  packets **addressed to VPS-1 itself** DO traverse (backend-destined passes;
  pool-destined does not).

Open discriminator (deliberately not run on the production host): a netem-delayed
localnode realserver would distinguish "anti-spoof on pool returns" from "a
sub-40 ms backend-ACK deadline". Both readings leave remote workers blocked
today; the discriminator matters for whether a same-metro worker could pass.

**Consequence**: the official client's sessions against 75239 can currently use
only the VPS-1 localnode path; every remotely-served connection is killed within
~100 ms. PASS_REAL for the C-3′ matrix is therefore blocked at the provider edge
(NOT at the workers — the worker-side infrastructure is now proven).

## Rollback (step 10) — executed and verified

Removed on VPS-1: both IPVS services (8080/8081) + `ipvsadm -C`, `vx61`, `t-vps0`,
fou port 5555, the OUTPUT-DNAT rule, the echo unit. On VPS-0: tunnel inner addr,
DNAT rule, fou ports (5555/3902), tunl0 down, `ip_forward` restored to 0, the
keepalive + listener units stopped. On VPS-2: the three nft rules (by handle —
the pre-existing nPerfServer rules untouched), `vx61`, the listener units.
Post-rollback verification: 4/4 HI probes to VIP:8080 → `HELLO 2.11 (2.11.5)`
(normal single-node path); external `/hello` HTTP 200 ×3; the 75239 listing intact;
no leftover v61 units/tunnels/fou rules on any node; the controller journal clean.

## Honest classification

* Worker-side steering infrastructure (fou-IPIP to VPS-0; vxlan-DR to VPS-2):
  **PASS_INFRA** (runtime-verified end-to-end up to the edge).
* C-3′ distribution session on the active fleet: **BLOCKED (external)** — the
  VPS-1 provider edge kills remotely-served sessions. NOT PASS_REAL, NOT a
  mechanism failure.
* VPS-0 DSR egress: **BLOCKED** at source preservation (V54's ICMP-id evidence
  re-confirmed: the home router conntrack-processes spoofed sources; its
  masquerade rewrites them). VPS-2 DSR egress: PROVEN (V54 VERIFIED-STRONG +
  this session's live SYN-ACK/data egress with VIP source).
* Operator-relevant findings: VPS-0's dynamic IP moved; VPS-0 still on beta.8;
  16143 absent from the listing; the edge behavior itself.

## Files

* `natprobe2.txt` / `sweep.txt` — NAT port behavior probes (outbound passes,
  source ports remapped per-flow; the provider edge SNATs all inbound to `.249`)
* `vps0-udpfwd.txt` / `vps2-udp8080.txt` — static UDP-forward discovery
  (home router: UDP 8080+3902; Proxmox: UDP 8080 only)
* `vps1-8081test.txt`, `vps0-8081t*.txt`, `vps0-tunl.txt`, `vps0-any3.txt` —
  the fou-IPIP chain build + the decap blackhole fix + DSR egress proof (VPS-0)
* `vps2-vx.txt`, `vps2-both.txt` — the vxlan build, the learning trap, nolearning fix
* `vps2-tcp.txt`, `vps2-anyv.txt`, `vps2-ttl.txt` — the full worker-side exchange
  + the RST timeline + TTL forensics (VPS-2)
* `vps1-edge2.txt` — the RST seen arriving at VPS-1's eth0 from the edge
* Session log: `../2026-12-31-v61-execution.md`
