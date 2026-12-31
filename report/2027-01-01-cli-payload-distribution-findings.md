# CLI Payload Distribution — Reverse-Engineering & Feasibility Findings (2027-01-01)

**Session scope:** official Speedtest **CLI ONLY** (1.2.0.84 / 1.3.0.102). Web / desktop / mobile / Edge families are explicitly OUT OF SCOPE for this report.
**Evidence class:** **LAB** unless a line is explicitly marked `PASS_REAL`. No fleet node was touched, no evaluator or gate was changed, nothing was published.
**Mandate:** operator-directed deep reverse engineering — "serve ONE unmodified official CLI from many high-entropy nodes without modifying the client or the network."

---

## TL;DR (ringkas, untuk operator)

- **Download CLI BISA didistribusikan** sampai batas jalur klien walau server terdaftar berbandwidth rendah (mis. target 100 Mbps → klien 1 Gbps dapat ~950 Mbps di lab). Mekanismenya **kontrol sisi server** (steering kernel node target = DSR), **bukan manipulasi jaringan**. Syaratnya: node worker berada di jaringan yang mengizinkan egress ber-source alamat target (BCP38/uRPF tidak aktif). Dengan armada high-entropy cukup **memilih** node yang lolos.
- **Upload CLI TIDAK bisa didistribusikan** tanpa memodifikasi klien atau jaringan. Terkunci di kapasitas **inbound node terdaftar**. Ini batas routing, bukan celah implementasi.
- Tidak ada mekanisme di dalam CLI yang bisa disetir server untuk memindah endpoint (tak ada field alamat/referral/redirect di jalur ukur). Dibuktikan langsung dari binernya.

---

## 1. Method

### 1.1 Binary reverse engineering
- Artifact: official `ookla-speedtest-1.2.0-linux-x86_64` from the parent repo's pinned tarball. Extracted binary sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` — **identical to the CLI hash the project pins** (`tests/v9/ecmp-lab.sh`). C++ (boost + libcurl), statically linked, stripped. Analysis = symbol/string extraction + control-flow reasoning (no debugger).
- Cross-checked against the existing 1.3.0 dial-path research in the repo (Happy-Eyeballs, retry budget 6, resolver address-consideration limit 1).

### 1.2 Faithful network lab (the "hard" test)
Built specifically to avoid lab artifacts that would fake real-world entropy (operator's explicit constraint: no BGP / no FORWARD-NAT / no anycast magic in the lab):
- **Dumb router** (Linux netns): forwards **by destination only**. No DNAT, no NAT, no anycast, no ECMP/multipath, no BGP. The only L3/L4 policy it applies is **real uRPF (`-m rpfilter`)** on a per-node basis and `tbf` rate-limiting (capacity modelling).
- **Target node steers with its own kernel**: per-connection stateless hash (`HMARK`) → policy routing (`ip rule fwmark`) → **VXLAN** to the chosen worker, preserving inner dest = VIP. This is the project's own `vxlan-DR` recipe class (V61), i.e. **node-controlled** steering (in scope per V30 §2).
- **Each worker** terminates the connection (VIP on `lo`) and replies **VIP→client directly via its own uplink** (direct server return).
- **Entropy modelled honestly**: each node is marked egress-permissive with probability ≈ the real-world fraction (CAIDA/OSAVRoute: roughly one fifth to one quarter of ASes permit source-foreign egress; ~84% of ASes do not deploy outbound SAV). A non-permissive node's VIP-sourced reply is **dropped by the router's uRPF** — the real BCP38 obstacle, never a redirect.

**Known LAB limitations (do not over-read the absolute Mbps):**
- The kernel here has **no `netem`** → no RTT/delay was applied. Absolute throughput is therefore optimistic; the **distribution pattern and the upload wall are structural** and independent of delay.
- `ip_vs` / `ipip` modules were unavailable → steering used `VXLAN` + `HMARK` + policy routing instead of IPVS-TUN. Functionally equivalent node-controlled DSR.
- The test client is a faithful wire-level stand-in for the CLI (one pinned IP, many TCP conns, `HI`/`DOWNLOAD`/`UPLOAD`). The **real** official CLI DSR acceptance is already `PASS_REAL` in the repo (V64-D1/D2: official CLI 1.3.0.102 served cross-host by VPS-2, EXIT=0).

---

## 2. Binary findings (official CLI 1.2.0)

| Candidate server-controlled vector | Verdict | Primary evidence (in the binary) |
|---|---|---|
| In-protocol endpoint referral (server tells client another address) | **ABSENT** | NetGauge verbs `HELLO/GETIP/CAPABILITIES/SERVERID/PING/PONG/INITPLOSS/PLOSS/DOWNLOAD/UPLOAD/UPLOAD_STATS` carry **no** address/host field. Confirms the "51-case, zero address-bearing field" prior finding at the source. |
| `LookupConnectionStrategy` / `lookup` scope (suspected referral) | **NOT a referral** | `IpLookup` = `GETIP`→`YOURIP` (client learns its **own** IP). Not an endpoint-fetch vector. |
| HTTP redirect / `Location` follow on the measurement path | **Control-plane only** | `Enable redirect follow`, `Location`, `Host:` live in the **libcurl control HTTP** (config / server-list / result-save). The measurement lane is `SocketFactory` NetGauge TCP — no redirect surface. |
| Multi-server engine (`RoundRobin/SingleServer/SameServer ConnectionStrategy`, `numServers`, scopes connect/reconnect/lookup) | **Exists, but NOT server-controllable** | Driven by the **server list** (platform-fed / `-s`) + the **suite config** (Ookla config service, license-gated). `SameServerConnectionStrategy may only be used to reconnect`. Nothing our server emits on the wire changes it. |
| NetGauge dial | **Single destination address** (1.2.0) | One `SocketFactory` connect; Happy-Eyeballs/multi-address logic is libcurl control-plane only. Client resolves once, pins one IP. |

**Conclusion:** there is **no field or mode inside the CLI that our server can trigger on the measurement wire** to move connections to other nodes. Distribution therefore reduces to network physics, not protocol.

---

## 3. The physical result (pinned-IP client, no client/network modification)

Packets addressed to the one pinned IP reach **only the machine that owns that IP**, unless the **network** is modified (anycast/ECMP/BGP — forbidden, V30 §2) or the **client** is modified (forbidden). From the IP owner (the target node) two directions diverge:

### 3.1 DOWNLOAD — distributable (server-side control)
The target node steers each connection to a worker with its own kernel; the worker serves **directly to the client** with the target's source IP (DSR). The target carries only tiny inbound ACKs.

**Faithful lab (dumb router, real uRPF, node-controlled VXLAN steering); target 100 Mbps, client 1 Gbps, worker 300 Mbps, no RTT:**

| Egress-permissive nodes serving | Download at client |
|---|---|
| 0 (target alone) | 96 Mbps |
| 1 | 286 Mbps |
| 3 | 857 Mbps |
| 6 | **952 Mbps** |
| 10 | 953 Mbps (client ceiling) |

**Real entropy, 24 nodes, only 5 permissive (~25%):**
- **Smart** (steer only to nodes that pass an egress probe): **951 Mbps, 5 nodes served, 0 errors.**
- **Naive** (steer to all 24, including filtered): 856 Mbps but **27 failed connections** (those steered to a filtered node die, because uRPF drops the VIP-sourced reply).

### 3.2 UPLOAD — hard wall at the target's inbound link
The client's upload bytes are addressed to the pinned IP → they physically arrive at the target's NIC. Forwarding them to workers is **relay** (banned, V55-05) and is still bounded by the target's inbound pipe anyway.

| Nodes | Upload at client (target inbound 100 Mbps) |
|---|---|
| 1 | 92 Mbps |
| 6 | **92 Mbps** |

Only forbidden network modification (anycast/ECMP) breaks this (lab control run with a fabric: ~930 Mbps) — out of scope.

---

## 4. Was there traffic manipulation, or server-side control?

**No forbidden network manipulation.** The lab router is dumb (forward-by-destination only; uRPF only *drops*, never redirects; `tbf` only models capacity). The result comes from **server-side control**: the target node's own kernel DSR steering — the same class the project already classifies as in-scope (V30 §2 node-controlled kernel steering).

**One honest dependency that is NOT server-side:** the worker's reply uses the **target's registered address as source**. From the worker's network this is source-foreign egress, which succeeds **only** where the worker's provider does not egress-filter (BCP38/uRPF). The operator **selects** such nodes (high entropy); it does not manipulate anything. This is exactly why `smart` (probe-qualified) works and `naive` fails.

---

## 5. Verdict (CLI)

- **Download:** the project target ("low-bandwidth registered node, high-bandwidth client → client gets its own line rate") is **achievable** via node-controlled DSR from a handful of egress-permissive workers. **Node count is not the lever** — aggregate egress capacity of *permissive* workers is. The current 3-node fleet failed C-3′ DL only because none of its three providers is egress-permissive; with a high-entropy fleet this becomes a **selection** problem, not a purchase (reframes the "VPSxxx prerequisite": it is any egress-permissive worker, not a specific host).
- **Upload:** **TECHNICAL NO-GO** for an unmodified CLI without client or network modification. Upload throughput ≤ the registered node's own inbound capacity. To raise CLI upload you must grow **that one node's** inbound (multi-home / upgrade it); other nodes cannot contribute. This is a routing limit, consistent with the standing V52/V63/V64 upload verdict.

No gate moved: **G3 stays FAIL** (DL = PASS_LAB mechanism + external egress-selection dependency; UL = mechanism-absent). This report adds **method and precision**, not a gate change.

---

## 6. Recommendations for the next agent

1. **Build an egress-permissiveness self-probe** (default OFF): each node tests whether a packet it emits with the target's source address survives its own provider (reaches an external observer). Record the verdict in the signed heartbeat.
2. **Qualify DL workers by that probe** in the steer scheduler: only egress-permissive, measured-capacity nodes get a DL steering lease. This turns "high entropy" into automatic DL distribution and avoids the `naive` failure mode (connections dying on filtered nodes).
3. **Do not re-open CLI upload distribution** as a server-side mechanism — it is bounded by routing. Track only: (a) a future client with multi-endpoint upload, or (b) growing the registered node's own inbound. Both are external/operator events.
4. **Capacity reporting bug (pre-existing, V53 audit) still stands:** reported `CapacityDL/UL` is recent *utilization* (EWMA), not *capability* — an idle 1 Gbps node reads ~0 and a busy 20 Mbps node reads 20. Any capacity-weighted DL scheduling will mis-rank nodes until headroom is modelled. Fix before relying on weights for worker selection.

---

## 7. Evidence index (this session)
- Binary: extracted CLI sha256 `31f1124c…` (= project pin); RE notes in §2.
- Faithful lab: dumb router + node-controlled VXLAN DSR + real `rpfilter` entropy; DL scaling, 25% entropy smart/naive, UL wall (§3). LAB class; no RTT; VXLAN+HMARK in place of IPVS-TUN.
- Real-world anchor: `report/V64_OFFICIAL_CLI_ACCEPTANCE.md` (official CLI 1.3.0.102 cross-host DSR, PASS_REAL) — single worker; this session adds scaling + entropy selection + the upload wall.
- External entropy figures: CAIDA Spoofer / OSAVRoute (outbound SAV absence ≈ 20–25% of ASes; ~84% of ASes do not deploy oSAV).
