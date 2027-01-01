package native

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// randomUUIDv4 makes a lowercase UUIDv4 string.
func randomUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func makeDownloadPool() []byte {
	// 2 MiB deterministic printable-ASCII pool (upstream parity: random
	// printable bytes; deterministic here for reproducible tests).
	const n = 2 << 20
	pool := make([]byte, n)
	seed := uint32(0x9e3779b9)
	for i := range pool {
		// xorshift32 in printable range 0x20..0x7E
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		pool[i] = byte(0x20 + (seed % 0x5f))
	}
	return pool
}

// connState tracks the per-connection session identity (the UUID this
// connection announced via `HI <uuid>`). Every post-selection measurement
// connection announces the session UUID first (parent evidence
// NETGAUGE_SESSION_MAP §2.1) — carrying it into the accounting events and
// the INITPLOSS/PLOSS correlation is the V17 §5 exact-session fix
// (V16-02/V16-16: no more latest-by-IP / global-latest heuristics when the
// exact identity is known).
type connState struct {
	uuid string
	// cancelStats stops an active UPLOAD_STATS stream when a second
	// UPLOAD_STATS replaces it or the connection ends (verified replace
	// semantics, production 2026-11-27). Only the owning read-loop goroutine
	// touches this field.
	cancelStats func(reason string)
	// statsActive marks an active TCP-lane UPLOAD_STATS stream. While
	// set, every other command on the connection is consumed and
	// discarded silently (pinned-reference parity, corrected 2026-12-19);
	// the stream itself ends only on client disconnect (or the dur/4
	// idle-grace close when it started with zero attributed bytes).
	statsActive bool
	// V27 (§4.3): bounded per-connection UPLOAD_STATS observation.
	// Written by the stream goroutine (writeObs) and consumed by the
	// terminal emitter; obsMu guards the handoff. Never stores frame
	// bodies — only the successful-frame count and the LAST frame's
	// b/e/i metadata.
	obsMu sync.Mutex
	obs   *statsObservation
}

// statsObservation is the bounded per-stream diagnostic (V27 §4.3,
// master prompt "pekerjaan produk" 3): netgauge.go previously recorded
// lines=0 on a write failure with no proof of the frames that preceded
// it. This struct counts SUCCESSFUL frames and keeps the last frame's
// metadata so every terminal event proves how far the stream actually
// got. One struct per active stream — the overhead is bounded and the
// diagnostics can be disabled entirely (Config.DisableNetGaugeDiag).
type statsObservation struct {
	uuid   string
	lane   string // "tcp" | "ws"
	frames int64
	lastB  int64
	lastE  int64
	lastI  int64
}

// connEndpoints returns the connection's local and remote addresses
// ("-" when unavailable) for the V27 §4.3 terminal observation.
func connEndpoints(c net.Conn) (string, string) {
	local, remote := "-", "-"
	if la := c.LocalAddr(); la != nil {
		local = la.String()
	}
	if ra := c.RemoteAddr(); ra != nil {
		remote = ra.String()
	}
	return local, remote
}

// emitStatsTerminal records the terminal state of one UPLOAD_STATS stream
// (V27 §4.3): the successful-frame count, the LAST frame's metadata (never
// a body), the connection endpoints and an explicit reason (client-close |
// replaced | conn-end | duration | idle-first-tick). Exactly one terminal
// per stream (obs is nil after the first emit). Skipped entirely when
// diagnostics are disabled.
func (s *Server) emitStatsTerminal(cs *connState, local, remote, reason string, dur, interval int64) {
	if s.cfg.DisableNetGaugeDiag {
		return
	}
	cs.obsMu.Lock()
	defer cs.obsMu.Unlock()
	if cs.obs == nil {
		return
	}
	o := *cs.obs
	cs.obs = nil
	fields := map[string]any{
		"uuid": o.uuid, "lane": o.lane, "local": local, "remote": remote,
		"duration_ms": dur, "interval_ms": interval,
		"lines": o.frames, "reason": reason,
	}
	if o.frames > 0 {
		fields["last_frame"] = map[string]any{"b": o.lastB, "e": o.lastE, "i": o.lastI}
	}
	s.emit(EventUploadStatsDone, fields)
}

// parseUploadStatsArgs parses "UPLOAD_STATS <durationMillis>
// <intervalMillis> [<index>]" (verified production shape, 2026-11-27:
// `UPLOAD_STATS 15000 50 0` streamed 1 ack + 301 lines then closed).
func parseUploadStatsArgs(fields []string) (dur, interval, idx int64, ok bool) {
	if len(fields) < 3 || len(fields) > 4 {
		return 0, 0, 0, false
	}
	var err error
	if dur, err = strconv.ParseInt(fields[1], 10, 64); err != nil || dur < 0 {
		return 0, 0, 0, false
	}
	if interval, err = strconv.ParseInt(fields[2], 10, 64); err != nil || interval <= 0 {
		return 0, 0, 0, false
	}
	idx = 0
	if len(fields) == 4 {
		if idx, err = strconv.ParseInt(fields[3], 10, 64); err != nil || idx < 0 {
			return 0, 0, 0, false
		}
	}
	return dur, interval, idx, true
}

// startUploadStatsWS runs the official WS-lane UPLOAD_STATS stream (V21
// differential, 2026-12-15 — F2c + the production capture 2026-11-26 + F2/F2b):
//
//   - immediate ack {"t":"u"}
//   - NO immediate data line: the FIRST line is emitted at the first TICK
//     (interval ms after the ack) ONLY IF upload bytes were attributed to the
//     session by then; it carries e=0 and i=idx, and the elapsed clock starts
//     AT that first line (production capture: first line {"b":8192,"e":0,...})
//   - one line per tick afterwards: {"b":<cumulative-delta>,"e":<ms since
//     first line>,"i":idx+k,...} (production capture: e=50,100,...,15027)
//   - the transport closes (WS close code 1000) dur ms after the FIRST line
//   - if no bytes were attributed by the first tick, the stream closes
//     silently right there (F2c-2117 differential evidence)
//
// "b" is the session's cumulative upload byte delta since the stream started
// (UploadSessionRegistry: HTTP POST /upload?guid= attribution + the raw WS
// upload frames; official never attributes TCP UPLOAD-command bytes — F1).
// A second UPLOAD_STATS on the same connection replaces the active stream.
func (s *Server) startUploadStatsWS(cs *connState, uuid string, dur, interval, idx int64, local, remote string, writeLine func(string) bool, finish func()) bool {
	if s.uploadSessions == nil || uuid == "" {
		return false
	}
	if cs.cancelStats != nil {
		cs.cancelStats("replaced") // verified: a second stream replaces the active one
		cs.cancelStats = nil
	}
	// sessionBytes = LOCAL registry + merged PEER share (behind a
	// multi-worker fabric the peers' shares arrive as heartbeat metadata
	// through the controller. Metadata only — never payload, never a relay).
	sessionBytes := func() int64 {
		n := s.uploadSessions.UploadBytes(uuid)
		if s.cfg.RemoteUploadLookup != nil {
			if remote, ok := s.cfg.RemoteUploadLookup(uuid); ok {
				n += remote
			}
		}
		return n
	}
	// V21 differential (production capture 2026-11-26): the first line's
	// b=8192 carries the bytes attributed BEFORE the stats command — "b" is
	// the ABSOLUTE session byte count (local registry + merged peer share),
	// NOT a delta from a stream-start baseline.
	// V27 (§4.3): bounded stream observation — successful frames counted,
	// last frame metadata kept, bodies never stored.
	cs.obsMu.Lock()
	cs.obs = &statsObservation{uuid: uuid, lane: "ws"}
	cs.obsMu.Unlock()
	writeObs := func(line string, b, e, i int64) bool {
		// counted-before-write + rollback-on-failure (same terminal
		// race as the TCP lane — see startUploadStatsTCP).
		cs.obsMu.Lock()
		if cs.obs != nil {
			cs.obs.frames++
			cs.obs.lastB, cs.obs.lastE, cs.obs.lastI = b, e, i
		}
		cs.obsMu.Unlock()
		ok := writeLine(line)
		if !ok {
			cs.obsMu.Lock()
			if cs.obs != nil {
				cs.obs.frames-- // the frame never landed
			}
			cs.obsMu.Unlock()
		}
		return ok
	}
	cancel := make(chan struct{})
	var once sync.Once
	cs.cancelStats = func(reason string) {
		once.Do(func() {
			s.emitStatsTerminal(cs, local, remote, reason, dur, interval)
			close(cancel)
		})
	}
	if !writeLine(`{"t":"u"}`) {
		return true // started; transport already gone
	}
	go func() {
		t := time.NewTicker(time.Duration(interval) * time.Millisecond)
		defer t.Stop()
		k := int64(0)
		firstLineAt := time.Time{}
		// V49-N6 (unbounded stream, 2026-12-27): the TCP lane caps an
		// UPLOAD_STATS stream at uploadStatsStreamCap (~15 s, AUD-38
		// reference parity) but the WS lane closed only at `dur` — a
		// hostile `UPLOAD_STATS 9223372036854775807 1` kept a 1 ms
		// interval stream running for as long as the client kept reading
		// (bounded only by MaxConnectionSeconds per frame). The same
		// reference cap now bounds this lane, checked AFTER the crossing
		// sample is emitted — mirroring the TCP lane's measured close
		// 11-16 ms behind the last line.
		streamStart := time.Now()
		for {
			select {
			case <-cancel:
				return
			case <-t.C:
				b := sessionBytes()
				if b < 0 {
					b = 0
				}
				if firstLineAt.IsZero() {
					if b == 0 {
						// F2/F2b/F2c-2117: no bytes at the first tick — close
						// silently (no data line was ever emitted).
						s.emitStatsTerminal(cs, local, remote, "idle-first-tick", dur, interval)
						finish()
						return
					}
					firstLineAt = time.Now()
					if !writeObs(fmt.Sprintf(`{"b":%d,"e":0,"i":%d,"t":"u"}`, b, idx), b, 0, idx) {
						s.emitStatsTerminal(cs, local, remote, "client-close", dur, interval)
						return
					}
					k = 1
					continue
				}
				e := time.Since(firstLineAt).Milliseconds()
				if !writeObs(fmt.Sprintf(`{"b":%d,"e":%d,"i":%d,"t":"u"}`, b, e, idx+k), b, e, idx+k) {
					s.emitStatsTerminal(cs, local, remote, "client-close", dur, interval)
					return
				}
				k++
				if time.Since(firstLineAt) >= time.Duration(dur)*time.Millisecond {
					s.emitStatsTerminal(cs, local, remote, "duration", dur, interval)
					finish()
					return
				}
				// V49-N6: the AUD-38 ~15 s reference cap (same check as the
				// TCP lane's, after the crossing sample).
				if time.Since(streamStart) >= uploadStatsStreamCap {
					s.emitStatsTerminal(cs, local, remote, "cap-15s", dur, interval)
					finish()
					return
				}
			}
		}
	}()
	return true
}

// startUploadStatsTCP runs the official TCP-lane UPLOAD_STATS behavior
// (REVERIFIED differential 2026-12-16, pinned reference 2.11.5.2
// f19e5ed2; evidence: report/evidence/v25-differential-pinned-ref/):
//   - immediate ack {"t":"u"};
//   - WITH attributed session bytes at stream start: the first line
//     {"b":N,"e":idx*100,"i":idx,"t":"u"} is emitted immediately,
//     then one line every 100 ms with e += 100 and i += 1; the stream
//     does NOT stop at dur — and it does NOT run until the client
//     disconnects either: the pinned reference CAPS it at ~15 s from
//     stream start (AUD-38, V34 §6.2 differential 2026-12-19: measured
//     clean closes at 15011–15016 ms across dur 2000/4000/8000 and
//     late-upload variants, 151 samples e=0..15000, robust to upload
//     activity at t=10 s; the previous "runs until the client
//     disconnects" registration was measured only inside <8 s windows
//     and is superseded); every other command arriving on the
//     connection (including a second UPLOAD_STATS, HI, PING, UPLOAD,
//     INITPLOSS, DOWNLOAD) is consumed and DISCARDED silently — no
//     reply, no close, no replacement (corrected 2026-12-19; the V25
//     close-on-command claim was the F-case dur/4 grace ambiguity);
//   - WITHOUT attributed bytes at stream start: ack only — NO data
//     lines, and the connection is CLOSED cleanly at exactly dur/4 ms
//     from the stream start (deterministic 7-point reference evidence
//     2026-12-19, re-verified pinned 2.11.5.2: dur 2000→0.500 s,
//     3000→0.750 s, 4000→1.000 s, 6000→1.500 s, 7000→1.750 s,
//     8000→2.000 s, ×3 reps each). The decision is made AT START:
//     bytes attributed later (e.g. an UPLOAD at t < dur/4) do NOT
//     cancel the close. The V25 "no close for quiet sessions"
//     observation is DISPROVEN — those probes sent HI with an invalid
//     UUID (the fup script's %02d rendered 13-char last groups for
//     3-digit intervals), so the session never started (ack ERROR)
//     and nothing was ever going to close;
//   - the official's ~64 KiB first-read swallow of TCP UPLOAD bytes, its
//     i=0 b-lag race and its occasional dead-stream windows are
//     NON-REPLICATED races (registered deviation U-16): "b" here is the
//     deterministic session registry value (local + merged peer share).
const uploadStatsStreamCap = 15 * time.Second // AUD-38: pinned-reference ~15 s stats-stream cap (see the comment block above)

func (s *Server) startUploadStatsTCP(cs *connState, uuid string, dur, interval, idx int64, local, remote string, writeLine func(string) bool, finish func()) bool {
	if s.uploadSessions == nil || uuid == "" {
		return false
	}
	if cs.cancelStats != nil {
		// Defense in depth only: the dispatch discards a second
		// UPLOAD_STATS while statsActive (pinned-reference parity,
		// 2026-12-19 — the reference IGNORES a second UPLOAD_STATS on
		// the connection), so this guard is unreachable from the wire
		// today; kept so a future call path can never double-stream.
		cs.cancelStats("replaced")
		cs.cancelStats = nil
	}
	sessionBytes := func() int64 {
		n := s.uploadSessions.UploadBytes(uuid)
		if s.cfg.RemoteUploadLookup != nil {
			if remote, ok := s.cfg.RemoteUploadLookup(uuid); ok {
				n += remote
			}
		}
		return n
	}
	// V27 (§4.3): bounded stream observation — successful frames counted,
	// last frame metadata kept, bodies never stored.
	cs.obsMu.Lock()
	cs.obs = &statsObservation{uuid: uuid, lane: "tcp"}
	cs.obsMu.Unlock()
	writeObs := func(line string, b, e, i int64) bool {
		// The frame is counted BEFORE the write and rolled back on
		// failure: counting after the write let a concurrent
		// terminal (replaced/client-close) snapshot the observation
		// between the successful writeLine and the frames++
		// increment — a frame that HAD landed was reported as 0
		// (flaky TestV27TCPStatsTerminalReplacementReason under
		// -race). Residual window, documented: a write that FAILS
		// while a terminal snapshot is already in flight can be
		// over-counted by 1 in the diagnostic event — never the
		// wire behavior. No I/O under the observation mutex.
		cs.obsMu.Lock()
		if cs.obs != nil {
			cs.obs.frames++
			cs.obs.lastB, cs.obs.lastE, cs.obs.lastI = b, e, i
		}
		cs.obsMu.Unlock()
		ok := writeLine(line)
		if !ok {
			cs.obsMu.Lock()
			if cs.obs != nil {
				cs.obs.frames-- // the frame never landed
			}
			cs.obsMu.Unlock()
		}
		return ok
	}
	cancel := make(chan struct{})
	var once sync.Once
	cs.cancelStats = func(reason string) {
		once.Do(func() {
			s.emitStatsTerminal(cs, local, remote, reason, dur, interval)
			close(cancel)
		})
	}
	cs.statsActive = true // other commands on this conn are discarded now
	if !writeLine(`{"t":"u"}`) {
		return true // started; transport already gone
	}
	// AUD-38: the first sample line is emitted IMMEDIATELY at stream
	// start when session bytes already exist (reference: 151 samples for
	// idx=0, e=0..15000, close at ~15.01 s — the first line cannot wait
	// for the first 100 ms tick or the cap lands one sample early).
	firstEmitted := false
	if b := sessionBytes(); b > 0 {
		if !writeObs(fmt.Sprintf(`{"b":%d,"e":%d,"i":%d,"t":"u"}`, b, idx*100, idx), b, idx*100, idx) {
			s.emitStatsTerminal(cs, local, remote, "client-close", dur, interval)
			return true
		}
		firstEmitted = true
	}
	// idle-grace (pinned-reference parity, corrected 2026-12-19): a
	// stream that starts with ZERO attributed session bytes closes
	// cleanly at dur/4 ms UNLESS session bytes exist at that moment
	// (e.g. attributed from a parallel connection of the same session
	// UUID), which cancels the close. The timer is owned by the
	// goroutine below (this function returns as soon as the goroutine
	// is spawned, so a defer here would stop the timer immediately).
	var grace <-chan time.Time
	var graceTimer *time.Timer
	if sessionBytes() <= 0 && dur > 0 {
		graceTimer = time.NewTimer(time.Duration(dur) * time.Millisecond / 4)
		grace = graceTimer.C
	}
	go func() {
		streamStart := time.Now() // AUD-38: the ~15 s cap anchors at stream start
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		defer func() {
			if graceTimer != nil {
				graceTimer.Stop()
			}
		}()
		i := idx
		if firstEmitted {
			i++ // the immediate start line already used idx
		}
		first := !firstEmitted
		for {
			select {
			case <-cancel:
				return
			case <-grace:
				// At the grace moment the reference re-checks the session
				// bytes (cross-connection evidence 2026-12-19: bytes
				// attributed from ANOTHER connection of the same UUID at
				// t=0.1s/0.4s on dur=2000 keep the stream open; at
				// t=0.7s the 0.5s grace already closed it). Bytes
				// attributed by an in-stream command cannot exist (the
				// dispatch discards them), but peer/parallel-connection
				// attribution can — and it cancels the close.
				if sessionBytes() <= 0 {
					// clean close, exactly like the pinned reference's
					// dur/4 quiet-session termination
					s.emitStatsTerminal(cs, local, remote, "idle-grace", dur, interval)
					finish()
					return
				}
				// bytes exist (e.g. attributed from a parallel
				// connection): the close is canceled and the stream keeps
				// running (grace = nil never fires again)
				grace = nil
			case <-t.C:
				b := sessionBytes()
				if b <= 0 {
					continue // quiet session: no lines (grace timer closes it)
				}
				if first {
					first = false
					// the first line carries the idx-anchored e/i pair
					if !writeObs(fmt.Sprintf(`{"b":%d,"e":%d,"i":%d,"t":"u"}`, b, i*100, i), b, i*100, i) {
						s.emitStatsTerminal(cs, local, remote, "client-close", dur, interval)
						return
					}
					i++
					continue
				}
				if !writeObs(fmt.Sprintf(`{"b":%d,"e":%d,"i":%d,"t":"u"}`, b, i*100, i), b, i*100, i) {
					s.emitStatsTerminal(cs, local, remote, "client-close", dur, interval)
					return
				}
				i++
				// AUD-38 (pinned 2.11.5.2, 2026-12-19): once the stream has
				// been emitting for ~15 s the reference closes it cleanly
				// (151 samples for idx=0; robust to late uploads). Cap AFTER
				// emitting the crossing sample, then finish — matching the
				// measured close 11–16 ms behind the last line.
				if time.Since(streamStart) >= uploadStatsStreamCap {
					s.emitStatsTerminal(cs, local, remote, "cap-15s", dur, interval)
					finish()
					return
				}
			}
		}
	}()
	return true
}

// V49-N2 cleanup (2026-12-27): the DEAD serveNetGauge loop was removed.
// It duplicated the LIVE serveNetGaugeReader (internal/native/mux.go) while
// missing the first-byte deadline, and historically carried the guard-unregister
// defer the live path lacked — a trap for every future reader. The live path
// now owns the guard/cancel defers (V49-N2).

// parsesAsClientJWT reports whether tok has the pinned reference
// daemon's client-JWT structure (OoklaServer 2.11.5.2 clientAuthToken
// parse gate; V47 differential, evidence
// report/evidence/v47-re-hello-differential/): three dot-separated
// segments where the HEADER and CLAIMS segments are non-empty base64url
// that decode to JSON values; the SIGNATURE segment is unconstrained and
// may be empty. This is stricter than the pre-V47 charset-only shape
// check, which accepted e.g. "a.b.c" — a form the reference closes
// ("Disconnect Exception: JWT parsing failed"). Signature and expiry
// are NOT verified here: on the reference the RS256 validation runs
// asynchronously after the hello is answered (a failed validation
// retracts the session; an offline daemon has no Ookla trust material
// to verify against — documented deviation, structure-only parse).
func parsesAsClientJWT(tok string) bool {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts[:2] {
		if p == "" {
			return false
		}
		raw, err := base64.RawURLEncoding.DecodeString(p)
		if err != nil {
			raw, err = base64.URLEncoding.DecodeString(p)
			if err != nil {
				return false
			}
		}
		var v any
		if json.Unmarshal(raw, &v) != nil {
			return false
		}
	}
	return true
}

func replyIsError(reply []byte) bool {
	return len(reply) >= 5 && string(reply[:5]) == "ERROR"
}

func isHIbadArg(line string) bool {
	fields := strings.Fields(line)
	return len(fields) >= 2 && fields[0] == "HI" && !validUUID(fields[1])
}

// connAttribution returns the (ip, port) pair for the connection's remote
// endpoint — the attribution keys carried by every measurement event
// (V17 §12.1: per-flow evidence must identify the exact client endpoint,
// not just the IP).
func connAttribution(c net.Conn) (string, int) {
	if ra := c.RemoteAddr(); ra != nil {
		host, port, err := net.SplitHostPort(ra.String())
		if err == nil {
			p, _ := strconv.Atoi(port)
			return host, p
		}
		return ra.String(), 0
	}
	return "", 0
}

// rawStrictGetIP reports whether the raw line is exactly "GETIP" (strict
// upstream behavior); malformed variants (extra args) mute the connection.
func rawStrictGetIP(raw string) bool {
	if raw == "GETIP" {
		return true // handled by dispatch below
	}
	// Malformed GETIP-ish lines mute ONLY if first command overall; we
	// approximate upstream: strict match required, else mute. See tests.
	if strings.HasPrefix(raw, "GETIP") && raw != "GETIP" {
		return true // mute
	}
	return false
}

// readLineRaw reads one line terminated by \n, WITHOUT stripping \r.
func readLineRaw(br *bufio.Reader, max int) (string, error) {
	var sb []byte
	for {
		b, err := br.ReadByte()
		if err != nil {
			return "", err
		}
		if b == '\n' {
			return string(sb), nil
		}
		sb = append(sb, b)
		if len(sb) > max {
			return "", errLineTooLong
		}
	}
}

var errLineTooLong = fmt.Errorf("line too long")

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, ch := range s {
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')) {
				return false
			}
		}
	}
	return true
}

// dispatchCommand executes one NetGauge command; returns (reply, mute, close).
// cs carries the connection's announced session UUID (exact correlation).
func (s *Server) dispatchCommand(c net.Conn, br *bufio.Reader, line string, cs *connState) (reply []byte, mute bool, close bool) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return []byte("ERROR\n"), false, false
	}
	// V70 P0.4 + Phase 3 (F70-03): direction-aware activity is recorded
	// only where it is TRUE. Control verbs mark the session "seen"
	// (correlation/GC surface — the UUID is always HI-validated connection
	// state or empty, never per-command input, so no registry growth from
	// junk). DOWNLOAD/UPLOAD payload activity is recorded INSIDE their
	// handlers AFTER argument validation — a rejected command is not
	// payload activity, and the actual transfer is tracked as an EXACT
	// in-flight payload connection (PayloadBegin/PayloadEnd, sessions.go).
	switch fields[0] {
	case "DOWNLOAD", "UPLOAD":
		// payload verbs: no pre-validation touch (see the handlers)
	default:
		s.msessions.TouchControl(cs.uuid)
	}
	// CORRECTED differential (re-run 2026-12-19, pinned 2.11.5.2,
	// evidence report/evidence/v31b-differential-rerun/): while a
	// TCP-lane stats stream is active, EVERY other command — including a
	// second UPLOAD_STATS and including HI — is consumed and DISCARDED
	// silently: no reply, no close, no replacement (proven with PING,
	// UPLOAD, HI, INITPLOSS, DOWNLOAD and second UPLOAD_STATS on healthy
	// active streams ×3; the stream keeps emitting 100 ms lines). The
	// V25 "any other command closes cleanly" claim is DISPROVEN — it
	// was the dur/4 idle-grace firing in the F-case probe (upload at
	// t=1.0s on a dur=4000 quiet stream; 4000/4 = 1000 ms). The command
	// PAYLOAD (e.g. UPLOAD bytes) stays unread in the kernel buffer, so
	// a later clean close of such a connection is an RST — the same
	// close kind the reference produces for unread command bytes.
	if cs.statsActive {
		return nil, false, false
	}
	ip, sport := connAttribution(c)
	// (AUD-35, V34 §2: the V33 probe-shape discriminator and its
	// bounded PONG-delay steering were REMOVED from the product — an
	// artificial delay that influences official-client server selection
	// is selection manipulation, banned in production and in evidence
	// runs alike. PONG is answered immediately, always.)
	switch fields[0] {
	case "HI":
		if len(fields) == 1 {
			return []byte("HELLO " + s.cfg.Version + "\n"), false, false
		}
		if len(fields) == 2 {
			if validUUID(fields[1]) {
				cs.uuid = fields[1] // exact per-connection session identity
				s.registerSession(fields[1], c.RemoteAddr())
				// F04 guard: track the connection under its
				// session so a concentrated session can be
				// closed deterministically (opt-in).
				s.GuardRegisterConn(cs.uuid, c)
				return []byte("HELLO " + s.cfg.Version + "\n"), false, false
			}
			return []byte("ERROR\n"), false, false // bad arg: not a strike
		}
		// 3+ tokens (or trailing space): the daemon parses token 2 as a client
		// JWT (clientAuthToken) and token 1 as the session UUID.
		//
		// V47 differential parity (pinned reference OoklaServer 2.11.5.2,
		// evidence report/evidence/v47-re-hello-differential/): the reference
		// REGISTERS THE SESSION from this form exactly like the 2-token form
		// (INITPLOSS answers OK immediately after the hello; without any HI it
		// answers ERROR — the F3 session gate) and only retracts the session
		// if its ASYNC token validation later fails. The offline native
		// performs no signature validation (no Ookla trust material;
		// documented deviation — same posture as before), so the registration
		// is unconditional. Wire identity evidence (same bundle, E1): official
		// clients >= 1.3.0 send the session UUID (== the client result id,
		// uppercase) as token 1 on every TCP measurement connection —
		// registering it restores TCP-path per-session attribution (the
		// V46-09 gap).
		//
		// Reject paths (T03 + the E6c boundary): a token that does not PARSE
		// as a client JWT -> "Disconnect Exception: JWT parsing failed" ->
		// close, no reply. A malformed UUID argument -> ERROR (not a strike),
		// mirroring the 2-token arm.
		if len(fields) >= 3 {
			if !validUUID(fields[1]) {
				return []byte("ERROR\n"), false, false // bad arg: not a strike
			}
			if !parsesAsClientJWT(fields[2]) {
				return nil, false, true
			}
			cs.uuid = fields[1] // exact per-connection session identity
			s.registerSession(fields[1], c.RemoteAddr())
			s.GuardRegisterConn(cs.uuid, c)
			return []byte("HELLO " + s.cfg.Version + "\n"), false, false
		}
		return nil, false, true
	case "GETIP":
		if line == "GETIP" {
			ip := peerIP(c)
			return []byte("YOURIP " + ip + "\n"), false, false
		}
		return nil, true, false // strictness: mute
	case "CAPABILITIES":
		return []byte("CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n"), false, false
	case "SERVERID":
		return []byte("SERVERID " + s.uuid + "\n"), false, false
	case "UPTIME":
		up := int64(time.Since(s.started) / time.Second)
		return []byte("UPTIME " + strconv.FormatInt(up, 10) + "\n"), false, false
	case "PING":
		// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14 web-client
		// campaign): the official PING parser splits on SPACE ONLY and answers
		// PONG whenever at least one space follows the verb — the argument may
		// be EMPTY ("PING " is the official web client's exact opening latency
		// packet; "PING  " and the WS-glued "PING <ms>\n" are PONG too) — and
		// ERROR only for the spaceless "PING" (a lone TAB is NOT a separator:
		// "PING\t123" -> ERROR).
		if !strings.HasPrefix(line, "PING ") {
			return []byte("ERROR\n"), false, false
		}
		return []byte("PONG " + strconv.FormatInt(time.Now().UnixMilli(), 10) + "\n"), false, false
	case "INITPLOSS":
		// V21 differential (2026-12-15, official 2.11.5.2 + 2.11.7, F3/F3b
		// evidence): the official daemon requires a HI-with-UUID session on
		// THIS connection — without one it answers ERROR for every INITPLOSS
		// variant (bare, 1/2/3-arg, garbage); WITH a session every variant
		// answers OK (the arguments are not shape-validated). The former
		// latest-by-IP fallback arm was a divergence and is removed.
		if cs.uuid == "" {
			s.emit(EventInitploss, map[string]any{"ip": ip, "port": sport, "uuid": "", "mode": "no-session-error"})
			return []byte("ERROR\n"), false, false
		}
		s.bindLossAnchor(cs.uuid, c.RemoteAddr())
		s.emit(EventInitploss, map[string]any{"ip": ip, "port": sport, "uuid": cs.uuid, "mode": "exact"})
		return []byte("OK\n"), false, false
	case "PLOSS":
		// Exact session stats merged with the peer workers' summaries for
		// the same UUID (metadata-only; see mergedLossStats). The event
		// records BOTH contributions — the acceptance evidence for V17-03
		// (loss-channel correctness with multiple serving workers).
		var cnt, dupes, maxSeq int64
		mode := "exact"
		remoteMerged := false
		if cs.uuid != "" {
			cnt, dupes, maxSeq, remoteMerged = s.mergedLossStats(cs.uuid)
			if !remoteMerged {
				mode = "exact-local-only"
			}
		} else {
			cnt, dupes, maxSeq = s.latestLossStatsForIP(ip)
			mode = "ip-latest-fallback"
		}
		s.emit(EventPloss, map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid, "mode": mode,
			"count": cnt, "dupes": dupes, "max_seq": maxSeq,
		})
		return []byte(fmt.Sprintf("PLOSS %d %d %d\n", cnt, dupes, maxSeq)), false, false
	case "UPLOAD_STATS":
		// Argless form answers ERROR even with a session (verified
		// 2026-11-27 on production 2.11.5 AND 2.11.7). The ARG form is
		// the web-client remote upload measurement lane. REVERIFIED
		// 2026-12-16 (pinned 2.11.5.2): the TCP lane acks immediately,
		// STREAMS 100 ms {"b","e","i","t":"u"} lines while session bytes
		// are attributed at start (never stopping at dur), closes
		// cleanly when ANY other command arrives during the stream, and
		// closes a b=0 quiet stream at dur/4 (see startUploadStatsTCP).
		// The WS lane intercepts this command BEFORE dispatch (framed
		// transport + close code 1000), so this TCP path writes raw
		// lines. REQUIRES a session ("HI <uuid>").
		if f := strings.Fields(line); len(f) >= 3 {
			if dur, interval, idx, ok := parseUploadStatsArgs(f); ok && cs.uuid != "" {
				local, remote := connEndpoints(c)
				if s.startUploadStatsTCP(cs, cs.uuid, dur, interval, idx, local, remote,
					func(l string) bool { _, err := io.WriteString(c, l+"\n"); return err == nil },
					func() { c.Close() }) {
					return nil, false, false
				}
			}
		}
		return []byte("ERROR\n"), false, false
	case "DOWNLOAD":
		if len(fields) < 2 {
			return []byte("ERROR\n"), false, false
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || n < 0 || n > s.cfg.MaxDownloadBytes {
			return []byte("ERROR\n"), false, false
		}
		t0 := time.Now()
		// V70 Phase 3 (F70-02): this validated command is ONE in-flight
		// DL payload connection — exact accounting begins here and ends
		// when the transfer completes or is interrupted. The per-connection
		// handle makes the release exactly-once (defect C), and it ends
		// BEFORE the done/interrupted event so the completion timestamp
		// reflects the end of payload activity (defect A).
		dlConn := s.msessions.PayloadBegin(cs.uuid, ActivityDownload)
		// ACTUAL-BYTE ACCOUNTING (V17 §6 / V16-04-class evidence fix): the
		// event reports the bytes actually written to the socket AFTER
		// sendDownload completes — a requested byte count is never proof of
		// transmission, and dl_done must not precede the transfer.
		// F04 (V27 continuation): the write hook ALSO feeds the per-session
		// download registry PROGRESSIVELY (chunk-granular, counted as
		// written — the same honesty rule as dl_done) so the distribution
		// guard and the P2P census see live bytes, not end-of-command
		// totals.
		written := s.sendDownloadTo(n, func(b []byte) bool {
			if _, err := c.Write(b); err != nil {
				return false
			}
			s.downloadSessions.AddBytes(cs.uuid, int64(len(b)))
			return true
		})
		s.ipStats.RecordTransfer(ip, written, 0)
		ev := map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid,
			"bytes": written, "requested": n,
			"elapsed_ms": time.Since(t0).Milliseconds(),
		}
		// defect A: the end bracket (final activity accounting) fires
		// BEFORE the completion event — lastDL can never be newer than
		// doneDL for a completed leg.
		dlConn.End()
		if written >= n {
			s.emit(EventDownload, ev)
		} else {
			ev["error"] = true
			s.emit(EventDlInterrupted, ev)
		}
		return nil, false, false
	case "UPLOAD":
		if len(fields) < 2 {
			return nil, false, false // non-numeric: silently ignored
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || n < 0 {
			return nil, false, false // silently ignored, connection continues
		}
		if n > s.cfg.MaxUploadBytes {
			return []byte("ERROR\n"), false, false
		}
		lineLen := int64(len(line) + 1) // + \n
		if n < lineLen {
			return []byte("ERROR\n"), false, false
		}
		t0 := time.Now()
		// V70 Phase 3 (F70-02): this validated command is ONE in-flight
		// UL payload connection (exact accounting; ends on completion
		// OR interruption). The per-connection handle makes the release
		// exactly-once (defect C) and ends BEFORE the completion event
		// (defect A).
		ulConn := s.msessions.PayloadBegin(cs.uuid, ActivityUpload)
		read, derr := s.drainUpload(br, c, n-lineLen)
		actual := lineLen + read
		s.ipStats.RecordTransfer(ip, 0, actual)
		// upload-session attribution (V20 web-client lane): the
		// connection's announced GUID accumulates UPLOAD bytes for
		// the UPLOAD_STATS {"b"} counter (upstream parity).
		s.uploadSessions.AddUploadBytes(cs.uuid, actual)
		// defect A: end bracket first, completion event after.
		ulConn.End()
		if derr != nil {
			// interrupted upload: reported, not swallowed (V17 §6)
			s.emit(EventUlInterrupted, map[string]any{
				"ip": ip, "port": sport, "uuid": cs.uuid,
				"bytes": actual, "requested": n,
				"elapsed_ms": time.Since(t0).Milliseconds(),
			})
			return nil, false, true
		}
		s.emit(EventUpload, map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid,
			"bytes": actual, "requested": n,
			"elapsed_ms": time.Since(t0).Milliseconds(),
		})
		return []byte(fmt.Sprintf("OK %d %d\n", n, time.Now().UnixMilli())), false, false
	case "QUIT":
		return nil, false, true
	default:
		return []byte("ERROR\n"), false, false // includes encrypted-binary hello
	}
}

// sendDownload writes exactly n bytes: "DOWNLOAD " prefix, pool bytes, \n.
// It returns the number of bytes ACTUALLY written (V17 §6 accounting: a
// requested count is not proof of transmission; partial writes on a
// broken connection are reported, never assumed).
// sendDownloadTo writes exactly n bytes: "DOWNLOAD " prefix, pool bytes, \n.
// write is transport-specific (TCP socket; WS binary frames). It returns the
// number of bytes ACTUALLY written (V17 §6 accounting: a requested count is
// not proof of transmission; partial writes on a broken connection are
// reported, never assumed).
func (s *Server) sendDownloadTo(n int64, write func([]byte) bool) int64 {
	const prefix = "DOWNLOAD "
	var written int64
	var remaining int64 = n
	if remaining > 0 {
		// prefix bytes count toward n
		plen := int64(len(prefix))
		if plen > remaining-1 {
			plen = remaining - 1 // truncated prefix; last byte is \n
		}
		if write([]byte(prefix[:plen])) {
			written += plen
			remaining -= plen
		} else {
			return written
		}
	}
	if remaining > 0 {
		remaining-- // trailing \n
	}
	const chunk = 512 << 10
	for remaining > 0 {
		k := int64(chunk)
		if remaining < k {
			k = remaining
		}
		off := int64(0)
		for off < k {
			m := k - off
			if m > int64(len(s.pool)) {
				m = int64(len(s.pool))
			}
			if !write(s.pool[off : off+m]) {
				return written
			}
			written += m
			atomic.AddInt64(&downloadBytes, m)
			off += m
		}
		remaining -= k
	}
	if n > 0 {
		if write([]byte("\n")) {
			written++
		}
	} else if n == 0 {
		if write([]byte("\n")) {
			written++
		}
	}
	return written
}

// drainUpload reads exactly n payload bytes (payload is not parsed) and
// returns the number of bytes ACTUALLY read (V17 §6: interrupted
// transfers are attributed with their real byte count, not the request).
func (s *Server) drainUpload(br *bufio.Reader, c net.Conn, n int64) (int64, error) {
	buf := make([]byte, 256<<10)
	var read int64
	for read < n {
		want := int64(len(buf))
		if n-read < want {
			want = n - read
		}
		r, err := io.ReadFull(br, buf[:want])
		read += int64(r)
		atomic.AddInt64(&uploadBytes, int64(r))
		if err != nil {
			return read, err
		}
	}
	return read, nil
}

var downloadBytes, uploadBytes int64 // atomic counters (observability)

// Counters exposes cumulative byte counters for telemetry.
func (s *Server) Counters() (dl, ul int64) {
	return atomic.LoadInt64(&downloadBytes), atomic.LoadInt64(&uploadBytes)
}

func peerIP(c net.Conn) string {
	host, _, err := net.SplitHostPort(c.RemoteAddr().String())
	if err != nil {
		return c.RemoteAddr().String()
	}
	// strip IPv4-mapped IPv6 prefix
	if strings.HasPrefix(host, "::ffff:") {
		host = host[7:]
	}
	return host
}
