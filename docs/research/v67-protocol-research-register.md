# V67 Protocol Research Register

**Workstream:** V67 §4 (active protocol discovery)
**Baseline:** `f819b85` (V66 close-out, 2027-01-01)
**Carries forward:** `v66-protocol-research-register.md` (H-66-1..3, R-66-1/2) — unchanged unless amended here.
**Discipline:** scope-bound verdicts only; every new entry carries its falsifier and evidence pointer.

---

## V67 records

### H-67-1 — CLI multi-A: pin-first, connect-time failover only, no mid-session recovery (FALSIFIED-as-distribution / VALIDATED-as-availability; PASS_LAB)

- **Client/Version:** official CLI 1.3.0.102 (bcc05cbb15, sha256 84645c4e…) — the CURRENT official build (1.2.0.84 is no longer downloadable from the bucket).
- **Setup:** /etc/hosts carries TWO addresses for the borrowed platform hostname (66281/speedtest.tuxsnet.id); two lab daemons; every run through the §8 wrapper (evidence: `report/evidence/v67/official-cli/`).
- **Findings (all empirical, session-level):**
  1. both alive → client reports `server.ip = <first address>`; NO connection ever goes to the second (pin-first at session level);
  2. first address refuses connections → client dials the SECOND address and completes a fully valid session (connect-time failover works);
  3. serving node killed ~9 s into the session → `{"error":"Cannot write"}` — total failure; NO re-dial, NO re-resolution.
- **Consequence:** DNS multi-A can NEVER distribute one CLI session, and provides no session resilience. Combined with H-66-2 (multi-A never serving-eligible for C-3′), the DNS mechanism family is closed for the CLI as anything but availability.
- **Falsifier:** a future CLI that re-resolves mid-session or spreads connections across A records (watch new releases).

### H-67-2 — Web 307 handoff REPRODUCED FROM MAIN, evaluator-judged, DL AND UL (REPRODUCED; PASS_LAB-LOOPBACK)

- **Client/Version:** official web page + engine SDK 3.1.3 (archived, sha256-checked) in stock Chromium 153 / Firefox 155 / WebKit (Linux) — engine classes per run.json.
- **Setup:** dispatcher (registered hostname) answers control requests and 307s every measurement request to the delegated payload set; payload nodes reflect `Origin: null` only for delegated UUIDs; per-UUID accounting; project sessioneval judge unmodified.
- **Results (loopback, one machine):** chromium 01/02/012 → judge PASS, 2–3 nodes each serving multi-GB DL and UL directly, between-node payload 0.00 MB; base control → FAIL (single node); netgauge replay → native lane untouched (by design).
- **Engine class exception (matches g3):** Edge-class engines upload over WebSocket — browsers do not follow redirects on WS upgrade → DL splits, UL stays single-node (clean rerun row: edge-01 FAILED by the judge, DL split 4077+3871 MB, UL single 950 MB).
- **Consequence:** the WEB engine family has a PROVEN native server-controlled endpoint assignment on main, in BOTH directions, for the XHR-upload class. Production wiring = K2–K5 (operator).
- **Falsifier:** a browser engine that stops following 307 on measurement XHRs, or drops `Origin: null` reflection (watch browser engine releases).

### H-67-3 — Effective UDP buffer is kernel-clamped (VERIFIED; readback evidence)

- The V66 C12 fix requests 4 MiB; on default kernels (`net.core.rmem_max = 212992`) the EFFECTIVE buffer is 425,984 bytes (readback in `TestTuneUDPBuffers`). The V66 green evidence therefore reflects 208K→416K + qdisc; the full 4 MiB requires an operator sysctl. Recorded so the fleet deployment expectation is honest (and bounded — no unbounded resource growth).

## Amended prior records

- **H-66-2 (multi-A never serving-eligible):** unchanged; now also empirically grounded at the CLIENT level (H-67-1).
- **V66 Part 12.1 retirement floor semantics:** SUPERSEDED by the WGR3-ready predicate (V67 7.2) — see V67_WGR3_SECURITY_CORRECTION.md.
- **V66 P0-04 qualification semantics:** SUPERSEDED by the tri-state/assignment-class model (V67 7.1).

## Open hypotheses (with falsifiers) — the active watch

| ID | Hypothesis | Falsifier / next step | Gate |
|---|---|---|---|
| OH-1 (was web-307) | The web 307 handoff is the production mechanism for the web family | operator K2–K5 decisions + fleet wiring (dispatcher on the real target, signed swarm channel as the delegation plane) + external-vantage acceptance | operator |
| OH-5 (new) | Edge-class engines can hand off WebSocket uploads through some WS-capable mechanism (upgrade-time redirect on some engine, or a config-level WS URL choice) | cross-engine WS-upgrade behavior matrix (canonical lab / operator-controlled browsers) | lab env + operator |
| OH-2 | Mobile engines expose distinct runtime vocabulary | authorized device/emulator capture | operator |
| OH-3 | Client > 1.3.0.102 changes endpoint behavior | release watch | watch |
| OH-4 | Desktop engine is web-like (redirectable) or CLI-like (pin-first) | lawful desktop client + isolated differential | operator |

## Watch items for the next agent

1. **CI green on the pushed V67 SHA** (all jobs; the loopback lab is NOT in CI — it needs Node/Playwright; consider adding it to CI if the runner allows).
2. The mobile/firefox/webkit loopback rows (runs in flight at report time — the harness is one command: `tests/web-handoff/run-loopback.sh <client> 01`).
3. The port-collision trap (disclosed): NEVER run the CLI lab and the loopback web lab concurrently — both bind 127.0.0.2/.3:8080 (this session burned a set of cross-engine runs on it; the contaminated runs were replaced).
4. `net.core.rmem_max` sysctl decision for the fleet (H-67-3).

---

## V70 addendum (2027-01-01, sesi V70-2) — register pembaruan

**OH-5 (WS upload ke node non-dispatcher) — DITUTUP dengan bukti negatif yang bersih:**
Repro web-307 clean-checkout (evidence `report/evidence/v70/web-307-clean-repro/`)
menunjukkan engine membuka WS kedua ke `kudus.an-group.my.id:8080/ws` (server
NON-terpilih) pada SEMUA kombinasi — TERMASUK **base (kontrol negatif)**.
Pada run base, `kudus` tetap **0 byte DL/UL** (evaluator FAILED benar).
Kesimpulan: WS ekstra itu = probe pemilihan server engine (kontrol, tanpa
payload measurement) — BUKAN mekanisme distribusi UL. Hipotesis "WS ke node
non-dispatcher bisa membawa payload UL untuk kelas Edge" difalsifikasi pada
klas bukti ini; jalur UL web tetap 307-POST-handoff (terbukti) — WS-UL
Edge-class tetap terkunci perilaku engine (single-WS-node, temuan V67).
Reopening condition: engine versi baru yang membawa WS endpoint negotiation.

**Ditambahkan (dari sesi V70-2):** tidak ada hipotesis riset protokol baru
yang terbuka dari evidence sesi ini; pekerjaan V70-2 = koreksi produk
(kapasitas/headroom), resilience WG, dan penutupan OH-5.
