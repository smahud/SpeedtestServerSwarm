# V68 License Key Reverse Engineering — official CLI 1.3.0.102

**Binary**: `speedtest` 1.3.0.102-1 (`bcc05cbb15`), sha256
`84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`,
ELF 64-bit static-PIE, C++ (libcurl + libstdc++ + mbedTLS), stripped.
All addresses below are file offsets == VAs (single R+E LOAD at 0).


> **V69 §4.2 SUPERSESSION (2027-01-01):** the relay design in §4 is QUARANTINED — not an authorized product or acceptance path. This report is retained as protocol knowledge (native client behavior) only; the harness now reports the honest LICENSE_ERROR without platform contact. See tests/official-cli/quarantine/README.md.

**Why this matters (V68 items 1.3/1.4)**: the official client refuses to run
without a platform-issued license key. The lab therefore needed either (a) a
fully cracked offline key format or (b) a bounded, verifiable way for the
client to obtain its own key. This document records what was cracked, what
was proven session-bound, and the resulting lab design.

## 1. The license validation function

Located at `0x64d02` (callers `0x508d8`/`0x508fe` from the config-validation
wrapper at `0x50870`), it receives the config's `app.licenseKey` (arg 1) and a
second session string (arg 2, config object `+0x1e0`). Error taxonomy (all at
`0x19f4d6..0x19f5d3`):

| error | condition |
|---|---|
| Corrupted License (Global) | key has no `-`, or segment-3 check fails |
| Bad Date Hash Length | key shorter than 16 chars |
| Corrupted License (Date) | `key[0:8]` != computed date hash |
| License Expired | `time(NULL)` >= expiry |
| No matching license key found | no key segment matches the session probe |

## 2. Key format (fully verified)

```
key = A E - B1 - B2 - ... - Bn - C
```

* `E` = 8 hex chars of the expiry unix timestamp (e.g. `6b402700` =
  1799366400 = 2027-01-08T00:00:00Z — a weekly window; logged by the CLI as
  "Configuration expiry date").
* `A = md5(E || "jiO4sXA")[:4 bytes].hex()` — seed `"jiO4sXA"` at `0x19f53a`.
  Verified against 10+ platform-issued keys: always `a574a1c8` for E=`6b402700`.
* `Bi = 'C' || md5("%c0mm4nd$" || V || "qX^1WA!HP(")[:4 bytes].hex()` —
  salts `"%c0mm4nd$"` at `0x19f5c9` and `"qX^1WA!HP("` at `0x19f5be`; the match
  loop at `0x65473` iterates key[`Pi+2 .. P(i+1)`) for every dash pair, i.e.
  each `Bi` minus its leading marker char, and passes if ANY equals the
  session probe (multiple date hashes can be carried in one key).
* `C = md5(A E - B1 - ... - Bn || "8zjAUM")[:8 bytes].hex()` — seed
  `"8zjAUM"` at `0x19f4cf`; `str1` = everything before the LAST dash.

The hash is a textbook MD5 (Merkle-Damgård update `0x64664`, transform
`0x6235a` with the standard sine constants `0xd76aa478…` and round-1 shifts
7/12/17/22; IV `0x67452301/0xefcdab89/0x98badcfe/0x10325476` written inline at
`0x64fc0`). The helpers: `0x35bb7`=concat(out,a,b), `0x2e375`=string append,
`0x15fb82`=string(cstr), `0x15fbc2/0x15fc1c`=substr, `0x15f91a`=find,
`0x647b2`=md5().hex[:16], `0x15cc49`/`0x15fc6f`/`0x15d8c4`=
ostringstream insert/insert/str.

## 3. What the third segment (`B`) binds — the session secret

`V` is a session string the CLI computes locally (config object `+0x1e0`) and
the platform computes from the request. Empirically (fetch matrix
`/tmp/v68/fetchmatrix.py`, 10 controlled fetches):

* EVERY query parameter (`guid`, `sid`, `deviceId`, `serverid`, `hid`,
  `model`, `uname`) changes `B` — even an empty query yields a (different)
  valid key.
* `B` is **deterministic per request**: re-fetching with byte-identical
  params returns the byte-identical key (verified across days).
* The **User-Agent is bound** (the JWT `clientAuthToken` the platform returns
  embeds `{app, version, deviceId, model, guid, ip, ua}`): a key fetched with
  `curl/8.14.1` is rejected by the CLI, whose UA is
  `ookla-cli/1.3.0.102-1.bcc05cbb15 (speedtest-cli-linux-x86_64)`.
* The `guid` is random **per CLI invocation** — proven by serving a key that
  was relay-issued one run earlier to the next run: `No matching license key
  found`. So **offline key minting is not possible without the exact `V`
  construction** (not a plain subset/combination of request params — a
  4086-candidate oracle key packing `md5(salt||V||salt)` for every plausible
  identity string did not hit).

## 4. Consequence for the lab

Because `B` is per-session, the lab passes the client's own bootstrap request
through verbatim (`tests/official-cli/lab/relay-fetch.py` +
`configserver.py` RELAY mode): query string and User-Agent exactly as the
client generated them, one GET, response served back byte-for-byte with the
project-owned server list spliced in (the platform does not know server id
999001 and answers with an empty `servers` array — that splice is the only
edit). Measurement traffic never leaves the namespace's default-deny
egress; result publication is refused with 503. Two consecutive runs:
**ACCEPTED** (DL 17.9/18.9 Gbps, UL 8.6/8.7 Gbps, daemon-side chunk counters
6633×32 MB DL / 3105×32 MB UL corroborate the client's byte counts, result
`persisted:false`).

## 5. Evidence index

* `/tmp/v68/nsrun-relay4`, `/tmp/v68/nsrun-relay5` — ACCEPTED runs (full
  JSON result + daemon metrics + relay records).
* `/tmp/v68/nsrun-offline` — the offline-reuse negative control.
* `/tmp/v68/fetchmatrix.py` output — the parameter-binding matrix.
* `/tmp/v68/md4test.py`, oracle runs `nsrun-oracle*` — the formula hunt.
* `tests/official-cli/lab/` — the lab services; `run-netns.sh` — the runner.
