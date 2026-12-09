# Learning module sources & curation map

**Authority:** The learning module is reference material, not architecture authority. The current binding architecture is in CONTRACT.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. All agents must read docs/context/START_HERE.md first.

The module may contain older source material. Historical, upstream or training examples do not override the current project contract. Do not copy an old design or code sample into the active implementation without checking it against the current architecture and requirement matrix.

# Learning module sources & curation map

The upstream repository `smahud/SpeedtestServer` (read-only reference,
pinned at v1.7.0 @ `1a7629f5f3eab814510d0583b74f8dfd74479134`, 2026-11-27)
does NOT contain a `docs/learning_module/` directory — reported per master
prompt §3 instead of silently substituting. The equivalent learning
material in that repository is spread across `docs/`, `validation/`,
`speedtest-cli_analysis/`, and `reverse-engineered/`. That material was
copied first into a PRIVATE reference workspace (not committed), then the
license-compliant, sanitized, still-true technical knowledge was curated
into THIS directory as Swarm-specific documents with provenance below.

## Map: curated document ← upstream source (pinned commit)

| This repo | Upstream source | Notes |
|---|---|---|
| `protocol-parity.md` | `reverse-engineered/typescript/src/server/{NetGaugeEngine,ServerCore,UdpLossEngine,HttpApi}.ts` + `validation/PROTOCOL_CONTRACT.md` | byte-exact semantics; sanitized (no endpoints/IPs) |
| `feasibility.md` | `validation/{OFFICIAL_CLI_RESULTS,OFFICIAL_CLI_FAILURE_ANALYSIS,DIFFERENTIAL_MATRIX}.md`, `docs/DIRECT_EDGE_LANE_2026-11-27.md`, `speedtest-cli_analysis/KESIMPULAN-FINAL.md` | verdicts + mechanism; all sensitive identifiers stripped |
| `../../evidence/adr001-bench.md` (workspace) | new measurements (this project) | not upstream |

## Excluded upstream material and why

- OoklaServer proprietary binaries in the upstream repo root (`OoklaServer-linux-*`, `OoklaServer-windows-*`): redistribution rights not verified — NOT copied anywhere, ever.
- `docs/CLOUDFLARE_CREDENTIALS.md`, `.env`/`.env.bak`, UAEG key IDs, production VPS IP addresses, mock-host mapping instructions, publishing-battery procedures, packet captures, published result URLs, worker domains: credentials/sensitive/interception instructions — stay private, never in a public repo.
- Hybrid Worker/gateway implementation & marketing claims: superseded architecture; the Swarm is native-only by binding decision.
- Historical screenshots, build caches, node_modules, prior agent workspaces.

## License posture

Upstream repo carries no LICENSE file (checked at the pinned commit); no
license means default copyright — ALL RIGHTS RESERVED. Therefore nothing is
copied verbatim from upstream: the curated documents here are original
descriptions of protocol behavior (facts, verified by our own tests), not
text excerpts. Facts are not copyrightable; expression is, and ours is new.
The reference implementation was used as documentation input only.
