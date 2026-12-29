# V58 evidence — CI-flake hardening session (2026-12-30)

## 1. Watch-channel probes (new vantage; read-only)

- cli.speedtest.net/api/cli/config: fetched OK; D5/D6 key scan
  (connectionStrategies, connectionStrategy, serverCount, firstServerIndex,
  reconnectionStrategy, serverHTTPFallback, addressLimit, dialCandidates,
  maxAddresses, priority=fatal) = ZERO hits => QUIET.
- www.speedtest.net/api/js/config-sdk?engine=js&limit=10: fetched OK; referral-field
  scan (url2/url3/host2/ipv6/alternate/endpoint) = ZERO hits => QUIET (13-field pin).
- js/servers scoping: serverhost= and server= parameters IGNORED from this vantage
  (75239 lookup and the 16143 control returned the identical nearest-server list);
  search=NAME index unreliable (16143 control hostname returned zero hits). Server
  presence for 75239/16143 => UNVERIFIED here (vantage-blocked, H-V49-08).
- OoklaServer stable channel + CLI artifact channel: not probeable (binary download /
  403-class from this vantage) => UNVERIFIED, recorded as such.

## 2. Fleet probes (V57 first-action directive)

- http://speedtest.lumajangnetworks.my.id:8080/hello (VPS-1): UNREACHABLE from this
  vantage.
- http://kudus.an-group.my.id:8080/hello (VPS-2, CONTROL, verified healthy by V55c/V57):
  UNREACHABLE identically => the block is the vantage (egress proxy refuses external
  8080), NOT a host state. VPS-1 => VANTAGE-BLOCKED (not verified-down, not verified-up).
- https://...:8080 variant: network failure, same class.

## 3. Local hardening validation (mock harness; the V58 helper block verbatim)

- S1 first-try pass: 1 attempt, RR_RETRIES_USED=0, PASS line without re-attempt note => OK.
- S2 degenerate split (role 0 DL-only, role 1 UL-only) recovered on -r2: 2 attempts,
  RR_RETRIES_USED=1, disclosed annotation + log emitted => OK.
- S3 permanent miss: exactly 3 attempts (base + r2 + r3), RR_RETRIES_USED=2, then bad()
  with the honest reason => OK.
- S4 V53_LAB_MAX_RR_RETRIES=0 (disable): 1 attempt, immediate bad() => OK.
- S5 unset LAST_* variables: defaults to 0 safely (no unbound-variable crash under
  set -u) => OK.
- Harness notes: bash, set -uo pipefail mirroring the lab; mb() mocked; the FAIL lines
  printed inside S3/S4/S5 are the DESIGNED bad() outputs of those scenarios.

## 4. Edit inventory (exact)

- tests/v53/dsr-lab.sh: header mode doc; V58 helper block (floor_roles + attempt_floors
  + counters) inserted after floor_check(); four combination blocks switched to
  attempt_floors(); loss-coherence reader regex-matches base-or-suffixed labels and uses
  the LAST row; no-inflation reader regex-matches C012(-rN)? with per-line try/except;
  final summary prints the re-attempt accounting. floor_check() retained unchanged.
- internal/native/v20_webclient_test.go: the default (no-error) branch of the readiness
  failure now retries with fresh ports (try<2) with a t.Logf disclosure before the final
  t.Fatal; comment block extended with the V58 class note.
