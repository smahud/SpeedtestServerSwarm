# tests/official-cli/quarantine — V69 §4.2

Files here are quarantined per MASTER PROMPT V69 Part 4.2: they performed
automated contact against the official client's platform configuration
service (relaying the client's bootstrap request to obtain a
session-issued license key) without a platform authorization basis.

Status:

- **Do not execute.** The relay path has no authorization basis and must
  not become a product dependency; V69 forbids platform-configuration
  interception as an acceptance route.
- Kept for forensic traceability of the V68 finding only (the license
  key is session-bound — see `report/V68_LICENSE_RE.md`, which documents
  the client's native behavior; that report is retained as protocol
  knowledge, not as a bypass method).
- The runner (`../run-netns.sh`) keeps the real network-namespace
  isolation and lab identity, and now reports the honest negative result
  (LICENSE_ERROR) without any platform contact.

Authorized official-client acceptance uses normal configuration,
legitimate authentication, and actually-registered F-Node targets
(VPS1 id 75239, VPS2 id 16143); isolated official-client labs require a
platform-authorized test facility.
