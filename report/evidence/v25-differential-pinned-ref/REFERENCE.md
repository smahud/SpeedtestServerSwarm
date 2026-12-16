# V25 differential evidence — pinned reference 2.11.5.2

Captured 2026-12-16 in an authorized offline lab (this repository's
development workspace). Reference daemon: OoklaServer 2.11.5.2 build
2026-06-04.1737.7d0993d, x86-64, SHA-256
f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a
(digest RE-VERIFIED at capture time; source: operator-provided artifact,
matching docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md). Candidate:
this repository's Go daemon built at the V25 working tree.

## Files

| File | What it is |
|---|---|
| probe.py | full HEP-18 + NGP-12 probe suite (HTTP/TLS/TCP/WS lanes, cert + certless modes) |
| run.sh | sequential lab runner (reference on :18080, Go on :18081) |
| hostmatrix.py | focused HEP-18 Host-trigger matrix (IP/port/uppercase/trailing-dot/empty Host, targets) |
| tlsprobes.py | TLS+SNI Host validation probes |
| ngp12_capture.py / ngp12_full.py / ngp12_fup.py / ngp12_b_verify.py | NGP-12 TCP-lane UPLOAD_STATS lifecycle, interval/idx semantics, upload-during-stream, b-accounting verification |
| ref_*.json / go_*.json | raw probe outputs (before any fix: the Go daemon at the V25 baseline) |
| ngp12_ref_full.json / ngp12_ref_fup.json / ngp12_ref_bverify.json | pinned-reference NGP-12 captures |

## Headline findings (details in report/2026-12-16-v25-execution.md)

1. HEP-18: the pinned 2.11.5.2 daemon with a custom certificate pair
   loaded and verified serves EVERY Host (missing, mismatched, IP literal,
   SNI mismatch — all 200 OK, HTTP and TLS lanes, allowedDomains set and
   unset). The 307/minimal-500 behavior previously implemented came from
   the live 2.11.7 production daemon (version-qualified).
2. NGP-12 TCP lane: with attributed session bytes the pinned reference
   streams {"b","e","i","t":"u"} lines at a FIXED ~100 ms cadence
   (e = i*100, i starts at the idx argument), does NOT stop at dur, has
   NO idle close; a quiet session gets ack only with NO close (open past
   12 s); any other command during an active stream closes the
   connection cleanly. The reference's ~64 KiB first-read b-swallow, its
   i=0 b-lag race and its occasional dead-stream windows are
   non-deterministic races (registered U-16, not replicated).
3. The lab is reproducible: run.sh + the probe scripts against the
   pinned binary and a built candidate.
