# Mobile official clients (Android / iOS) — delegation reachability and RE plan

**Status:** DESK-RESEARCH + mechanism analysis (2026-12-28, V53). Disassembly of
the mobile clients is BLOCKED in this environment (no legitimate binary
artifact channel: the Google Play and Apple App Store artifacts are not
fetchable here, and no third-party mirror is an authorized source under this
repository's discipline). Nothing below is a verified client-internals claim;
the labels are explicit.

## 1. Why the V53 delegation path covers the mobile families WITHOUT new client evidence

The C-3' mechanism (node-controlled steering under the pinned endpoint,
direct-server-return for the DL direction) operates BELOW the application
protocol: it re-routes TCP/UDP flows to the endpoint the client ALREADY dialed.
Its client-facing contract is exactly "TCP/UDP to <identity-host>:8080 behaves
like a normal OoklaServer" — the same contract the native daemon already
provides byte-identically to the CLI and web families (V52 spot-checks).

Therefore, for ANY client family that (a) dials the pinned registered endpoint
and (b) speaks the documented NetGauge surface, the delegation mechanism applies
without client modification — including the Android and iOS apps. This is an
ARCHITECTURAL consequence, not an observation of mobile internals.

## 2. What must be verified before a mobile PASS_REAL claim

- The mobile apps pin one server per session and speak NetGauge over TCP 8080
  (and the UDP loss channel) — EXPECTED from the shared engine lineage, to be
  verified, not assumed.
- Nonpublishing control for mobile: a runnable, honest non-publishing
  procedure (hosts-override equivalents are NOT available on stock mobile OS;
  a lab DNS/netns harness on the local network that serves the pinned hostname
  is the candidate procedure).
- Artifact channels for verification: an authorized local copy of the app
  binaries obtained by the OPERATOR from the official stores (operator-side
  step; never a repo artifact), then the V47-style hello-differential against
  the reference server and the fleet nodes.

## 3. Watch integration

`tools/v53-watch.sh` currently watches the CLI, web-bundle, config-sdk and
OoklaServer channels. Mobile verification is gated on the operator-supplied
binaries; when available, the release-day differential procedure (V47
instruments) extends naturally: capture the app's hello/dial path against the
reference server, then against the steered path in a lab network namespace
where the pinned hostname resolves to the steering VIP.

## 4. Honest labeling

Everything in this document is DESK-RESEARCH until the artifact-gated
verification in §2 runs. No claim is made about mobile client internals,
version pins, or behavior differences.
