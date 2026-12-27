# V52 Agent 2 — Bundle Inventory & API Probes (2027-12-27, ~18:53–19:02 UTC)

## Bundle inventory (fetched fresh today, normal browser UA)
| File | Source | Size | sha256 |
|---|---|---|---|
| index-CdAqUtCa.js | https://r.cdnst.net/assets/index-CdAqUtCa.js (main, `<script type="module" crossorigin>`) | 4.389.702 B | 3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d |
| en-BKDOquaK.js | https://r.cdnst.net/assets/en-BKDOquaK.js (locale chunk) | 42.752 B | cab7889f3f1b557c3c94f16d345ff9edc39443a9f475a68f22f3b774c5ac433f |
| index-CdAqUtCa.beauty.js | js-beautify 2.0.3 output of main bundle | 9.902.711 B (238.032 lines) | 87ec47f6700fd6e0bdd7c02f4a8362ba5f8a619d2bcabc45cf25cb68d2bc714a |
| homepage.html | https://www.speedtest.net/ | 205.516 B | f8cf5de714794d4d4d4f97a1ffdc6fa71478ba42f8bc1d9d551eba329e84aad7 |
| single_homepage.html | https://single.speedtest.net/ (HTTP 200 — host is LIVE) | 207.043 B | aa80e4d12a8b0b9f53c8f59a8de93c300bb52fe77998fab156a9f3ab9fdfb068 |

- Bundle filename CHANGED vs 2026-11-26 (index-CUbMX1WR.js → index-CdAqUtCa.js) but the
  **speedtestJsEngine SDK inside is version 3.1.3, commit b6ba2b05ea0c405913ffdb8982221159e4ea3b59 — VERIFIED IDENTICAL**.
- `window.ENV` unset on www (no test overrides); `window.OOKLA.globals` unset inline.

## API probes (all saved in this dir)

### 1. GET /api/js/config-sdk?engine=js&limit=10&https_functional=true → api_configsdk_limit10.json (HTTP 200)
- Top-level keys TODAY: `clientAuth{token: JWT RS256 aud="ookla-server", kid "ServerTokenDev-0"}`, `guid` (uuid),
  `ipAddress`, `ispId`, `ispName`, `location{...}`, `servers[10]`.
- **clientAuth & guid are NEW top-level fields vs the 2026-11-26 documented field set** (engine reads them in
  getTestConfig but v3.1.3 engine does NOT consume them — destructure drops them; see static_mining §8).
- Server object field set (13 fields, UNCHANGED vs baseline): `url, lat, lon, distance, name, country, cc,
  sponsor, id, preferred, isp_id, https_functional, host`. **No url2/url3/host2/ipv6/alternate.**
- Response headers: no `x-cors-token` on anonymous request (matches prior observation).

### 2. Operator nodes (searches, limit=100) — VERIFIED PRESENT
| search | id | sponsor | host | lat/lon | https_functional |
|---|---|---|---|---|---|
| lumajang | **75239** | LUMAJANG NETWORKS | `speedtest.lumajangnetworks.my.id:8080` | -8.1304 / 113.2240 | 1 |
| Kudus | **16143** | AN . NET | `kudus.an-group.my.id:8080` | -6.8073 / 110.8414 | 1 |
- Full entries saved: api_configsdk_lumajang.json (4 servers), api_configsdk_kudus.json (11 servers),
  api_configsdk_serverids_operator.json (server_ids=75239,16143 — direct query works, 2 results).
- isp_id: AN . NET 316445, LUMAJANG NETWORKS 317967. `distance` values (2025/2105) are computed vs this
  sandbox's geoIP (HK), not operator-relevant. https_functional=1 for both.
- Note: both nodes are listed with their own sponsor hosts (NOT `*.prod.hosts.ooklaserver.net`).

### 3. GET /api/js/servers?engine=js&limit=10 (legacy) → api_servers_legacy.json
- `http://` → 301 then 403 (Cloudflare bot block on minimal UA); **https + browser UA + Referer → HTTP 200**.
- Plain array (no wrapper). **Same 13 fields; url2/url3 DO NOT EXIST** (also 0 occurrences in bundle).

### 4. Surabaya search (api_configsdk_surabaya.json): 48 servers; operator's two nodes NOT in Surabaya
   results (they are in Lumajang/Kudus cities). Field set identical.

## Dynamic run (Task 4)
**NOT-TESTED** — reason: engine version UNCHANGED (3.1.3 / b6ba2b05, VERIFIED) and the upload question is
answered decisively by static code (upload stage config structure + servers[0] pinning). No full speedtest
run was needed, per mandate (at most one run, only if required).
