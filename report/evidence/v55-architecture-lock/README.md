# V55 evidence — final-architecture-lock reconciliation session (2026-12-29)

**Session:** SSC-V55 · **Baseline:** `main` @ `6268fed` (V54 part 6) — zero commits after V54
verified at session start. **Mandate:** operator master prompt V55 (final architecture lock).
**Method note:** all fleet interaction below is READ-ONLY over the operator-authorized UAEG
MCP channels (VPS-0 + VPS-2; VPS-1's supplied credential was dead — see file 02). No host,
DNS, Cloudflare, registration, or Ookla-channel mutation of any kind. No official-client
launch. Zero relay introduced.

Evidence classes used: OBSERVED (direct live observation) · VERIFIED (independently
checked against raw bytes) · RUNTIME (executed instrument) · PARTIAL (re-classified V54) ·
NOT-TESTED · BLOCKED.

## Inventory

| File | What it is | Class |
|---|---|---|
| `01-fleet-audit-mcp.txt` | Live listener + deployed-config reads on VPS-0 and VPS-2 (read-only `ss`/`cat` over UAEG): daemon binds TCP+UDP `*:8080` ONLY (no 5060 listener on either node; UAEG 3902/3903 and other ports are owner management infrastructure, not Swarm runtime deps); deployed `OoklaServer.properties` port lines; role/locator `.env` lines (incl. the VPS-2 stale-locator finding) | OBSERVED |
| `02-vps1-credential-401.txt` | The session-supplied VPS-1 UAEG secret verified DEAD (HTTP 401 "invalid or revoked bearer token") — it is the pre-rotation secret; the live key `k-6d9078dddd1a` awaits operator collection (Q-V55-1/Q-V54-1) | OBSERVED |
| `03-platform-registration.json` | Read-only Ookla platform config-API lookups (2026-12-29): VPS-1 `speedtest.lumajangnetworks.my.id:8080` = Server ID **75239** (sponsor "LUMAJANG NETWORKS"); VPS-2 `kudus.an-group.my.id:8080` = Server ID **16143** (sponsor "AN . NET"), both Indonesia — the V55-06 F-Node verification, platform-sourced, not agent-asserted | VERIFIED |
| `04-watch-cycle-2026-12-29.txt` | Fresh five-channel watch cycle from this vantage (new sandbox; output dir `report/evidence/v53-watch/2026-12-28/` — sandbox UTC stamp; sanitized `cli-config.json` committed there, raw probes preserved in the session sandbox): ALL QUIET — no D5/D6 keys; CLI artifacts 403 = UNREACHABLE (H-V49-08; recorded as such — not "verified unchanged"); OoklaServer stable channel downloaded and byte-identical to pin `ce180aa3…159` (UNCHANGED_VERIFIED); config-sdk 13-field pin holds; message channel still `priority=warning` (unchanged vs V54 capture) | RUNTIME |
| `05-dns-and-locator.txt` | Fleet DNS resolutions (2026-12-29): canonical Controller domain → current VPS-0 IP; the superseded `controller.lumajangnetworks.my.id` → stale 36.90.174.87; both registered F-Node hostnames → their live public IPs | OBSERVED |
| `06-port-default-code-change.txt` | The V55-03 code change: `internal/configfile` missing-file/empty-key default `5060,8080` → `8080`; gofmt/vet/`go test ./internal/configfile`/`go build ./...` outputs; full-suite `go test ./...` result (all packages green) | RUNTIME |
| `07-q-v55-2-vps2-locator-fix.txt` | The V55b continuation's authorized fleet fix: the VPS-2 `.env` bootstrap locator corrected from the superseded `controller.lumajangnetworks.my.id` to the canonical V44 domain — byte-exact backup (sha256 recorded), verified clean restart, post-state (enrolled, canonical locator rev 7, controller probe 200, /hello 200, 8080-only), rollback procedure | OBSERVED |

## Cross-references

* Binding decisions: `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md`
* Execution report: `report/2026-12-29-v55-final-architecture-lock-executed.md`
* Research register (V54 DSR re-classification etc.): `report/V55_RESEARCH_REGISTER.md`
* Traceability: `report/REQUIREMENT_TRACEABILITY_V55.md`

## Honest limits

* VPS-1 live-state was NOT re-observed this session (dead credential) — its 8080-only
  listener status is carried from V54 evidence and the external `/hello` 200 checks.
* The fleet audit is a point-in-time read-only snapshot, not continuous monitoring.
* No official-client session was run (nothing to test against; AUD-36/44 discipline held).
