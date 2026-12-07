package native

// distributor.go — V8 single-session multi-node measurement distribution.
//
// OWNER DECISION (V8, 2026-12-07; supersedes the CONTRACT §0.2 prohibition
// on per-session multi-VPS pooling): one unmodified official Speedtest
// client session may be served by MULTIPLE physical Swarm nodes. The
// verified client behavior this builds on (parent-repo diversion-lab,
// 3/3 official CLI 1.2.0.84 runs; evidence: smahud/SpeedtestServer
// validation/diversion-lab/reports/EXECUTIVE_CONCLUSION.md):
//
//   - the client pins ONE endpoint (host:port) for the whole session and
//     never re-resolves;
//   - every measurement connection is independent: each performs its own
//     HI handshake, and an encrypted-hello attempt answered with ERROR
//     makes the client fall back to plaintext ON THAT CONNECTION;
//   - the loss channel (INITPLOSS/PLOSS TCP + UDP LOSS datagrams) MUST
//     terminate on ONE backend — splitting it corrupts the reported
//     packet loss (lab findings F8a/F8b).
//
// Distribution model:
//
//      CONTROL  (hello/probes/ping/getip/INITPLOSS/PLOSS/binary) -> LOCAL engine
//      MEASURE  (DOWNLOAD/UPLOAD)                                -> weighted RR over
//                                                                   healthy backends
//      UDP LOSS                                                   -> LOCAL engine
//
// The UDP loss responder already terminates locally, so the loss channel
// is coherent BY CONSTRUCTION. HTTP (control plane + parity surface),
// WebSocket and TLS demultiplexing stay local. With no backends
// configured the distributor is nil and behavior is byte-identical to the
// classic single-node path.
//
// Honest capacity limit (parent-repo measured evidence): aggregate
// session throughput is bounded by the INGRESS node's port capacity —
// relayed backend traffic transits the ingress. Distribution adds serving
// capacity up to that bound and splits per-connection load across nodes;
// it cannot exceed a single endpoint's egress. See
// docs/architecture/single-session-distribution.md.

import (
        "bufio"
        "bytes"
        "context"
        "fmt"
        "io"
        "net"
        "strings"
        "sync"
        "sync/atomic"
        "time"
)

// Distributor event kinds (metrics-sink attribution).
const (
        EventDistRoute = "dist_route"
        EventDistFail  = "dist_fail"
        EventDistClose = "dist_close"
        EventDistProbe = "dist_probe"
)

// DistClass classifies one inbound NetGauge connection.
type DistClass int

const (
        // DistControl: hello/probe/ping/loss and everything not clearly
        // measurement — ALWAYS served by the LOCAL engine (loss-channel
        // coherence with the local UDP responder).
        DistControl DistClass = iota
        // DistMeasure: DOWNLOAD/UPLOAD — distributable across backends.
        DistMeasure
)

// BackendSpec describes one remote native backend: a Swarm node (or any
// Ookla-compatible server, e.g. the existing production parent-repo
// daemon) reachable on its native NetGauge port.
type BackendSpec struct {
        // Name labels the backend in events/stats (default: Addr).
        Name string
        // Addr is the host:port of the remote native plane.
        Addr string
        // Weight is the relative share of measurement connections (>=1).
        Weight int
}

// DistributorConfig (V8, opt-in) enables single-session distribution.
// Zero-value durations/sizes fall back to the defaults documented per
// field; the daemon wiring (cmd/speedtestserver) sets its own sensible
// defaults for unset env keys.
type DistributorConfig struct {
        // Backends are the STATIC remote backends (operator-configured).
        Backends []BackendSpec
        // LocalWeight is the local engine's share of measurement connections
        // (default 1; 0 = the local engine serves control/loss only but REMAINS
        // the terminal fallback when every remote backend fails).
        LocalWeight int
        // SwarmProvider, when set, is polled every probe cycle to derive
        // ADDITIONAL backends from the VERIFIED controller-signed membership
        // snapshot (healthy, reachable native members). Static entries win on
        // address collisions; swarm-derived backends disappear when the member
        // leaves the snapshot. nil = static-only.
        SwarmProvider func() []BackendSpec
        // ClassifyWait bounds the total gate budget — the time the ingress
        // waits, after answering a handshake itself, for the client's next
        // command line (default 750ms; the unblocked client responds within
        // ~RTT).
        ClassifyWait time.Duration
        // ClassifyMaxBytes bounds the classification buffer (default 16 KiB).
        ClassifyMaxBytes int
        // ClassifyMaxLines bounds how many complete lines are scanned
        // (default 16).
        ClassifyMaxLines int
        // ProbeEvery is the health/capacity probe cadence (default 30s).
        ProbeEvery time.Duration
        // ProbeTimeout bounds one probe round (default 5s).
        ProbeTimeout time.Duration
        // ProbeBytes is the DOWNLOAD size of the per-backend capacity probe
        // (0 = health-only probing; the daemon wiring defaults to 4 MiB).
        ProbeBytes int64
        // DialTimeout bounds backend dial attempts (default 3s).
        DialTimeout time.Duration
}

// distBackend is the runtime state of one remote backend. spec is
// IMMUTABLE after creation (refresh swaps whole objects, never mutates
// fields of a live backend).
type distBackend struct {
        spec      BackendSpec
        fromSwarm bool
        healthy   atomic.Bool

        mu        sync.Mutex
        rtt       time.Duration
        dlMbps    float64
        lastProbe time.Time

        connsServed atomic.Int64 // monotonic total of relayed connections
        bytesC2B    atomic.Int64 // client -> backend (upload direction)
        bytesB2C    atomic.Int64 // backend -> client (download direction)
}

// distributor is the V8 single-session distribution engine.
type distributor struct {
        cfg           DistributorConfig
        localWeight   int
        sessionCap    time.Duration
        sink          MetricsSink
        helloVersion  string // engine version string for the gate's own HELLO replies

        mu       sync.Mutex
        backends []*distBackend
        rr       int64 // weighted round-robin cursor

        localConns atomic.Int64 // control + locally-routed measurement conns
}

// newDistributor validates and builds the distribution engine. It returns
// (nil, nil) when no backends AND no swarm provider are configured — the
// caller then keeps the classic single-node path. Invalid backend specs
// are hard errors (the daemon fails CONFIG-closed at startup).
func newDistributor(cfg DistributorConfig, sessionCap time.Duration, helloVersion string, sink MetricsSink) (*distributor, error) {
        if len(cfg.Backends) == 0 && cfg.SwarmProvider == nil {
                return nil, nil
        }
        if cfg.LocalWeight < 0 {
                cfg.LocalWeight = 0
        }
        seen := map[string]bool{}
        for i, b := range cfg.Backends {
                if b.Addr == "" {
                        return nil, fmt.Errorf("distributor: backend %d has an empty addr", i)
                }
                if _, _, err := net.SplitHostPort(b.Addr); err != nil {
                        return nil, fmt.Errorf("distributor: backend addr %q: %w", b.Addr, err)
                }
                if seen[b.Addr] {
                        return nil, fmt.Errorf("distributor: duplicate backend addr %q", b.Addr)
                }
                seen[b.Addr] = true
                if b.Weight < 1 {
                        b.Weight = 1
                }
                if b.Name == "" {
                        b.Name = b.Addr
                }
                cfg.Backends[i] = b
        }
        if sessionCap <= 0 {
                sessionCap = time.Hour
        }
        if helloVersion == "" {
                helloVersion = DefaultVersion
        }
        d := &distributor{cfg: cfg, localWeight: cfg.LocalWeight, sessionCap: sessionCap, helloVersion: helloVersion, sink: sink}
        for _, b := range cfg.Backends {
                nb := &distBackend{spec: b}
                nb.healthy.Store(true) // optimistic; the startup probe corrects it
                d.backends = append(d.backends, nb)
        }
        return d, nil
}

// ---- tunable defaults ----

func (d *distributor) waitBudget() time.Duration {
        if d.cfg.ClassifyWait > 0 {
                return d.cfg.ClassifyWait
        }
        return 750 * time.Millisecond
}

func (d *distributor) maxScanBytes() int {
        if d.cfg.ClassifyMaxBytes > 0 {
                return d.cfg.ClassifyMaxBytes
        }
        return 16384
}

func (d *distributor) maxLines() int {
        if d.cfg.ClassifyMaxLines > 0 {
                return d.cfg.ClassifyMaxLines
        }
        return 16
}

func (d *distributor) dialTimeout() time.Duration {
        if d.cfg.DialTimeout > 0 {
                return d.cfg.DialTimeout
        }
        return 3 * time.Second
}

func (d *distributor) probeEvery() time.Duration {
        if d.cfg.ProbeEvery > 0 {
                return d.cfg.ProbeEvery
        }
        return 30 * time.Second
}

func (d *distributor) probeTimeout() time.Duration {
        if d.cfg.ProbeTimeout > 0 {
                return d.cfg.ProbeTimeout
        }
        return 5 * time.Second
}

func (d *distributor) probeBytes() int64 { return d.cfg.ProbeBytes }

// emitD sends a distributor event to the metrics sink (no-op when unset).
func (d *distributor) emitD(kind string, fields map[string]any) {
        if d.sink != nil {
                d.sink.Event(kind, fields)
        }
}

// ---- classification ----

// classifyLine maps one complete command line to a routing decision.
// done=false means "keep scanning" — the connection has not revealed a
// routing-relevant command yet. The loss channel and terminal commands
// classify CONTROL immediately: the UDP loss responder terminates on the
// ingress, so the TCP loss connection MUST be on the same node
// (diversion-lab F8a/F8b: splitting the loss channel corrupts packet
// loss accounting).
func classifyLine(line string) (cls DistClass, done bool) {
        if strings.HasSuffix(line, "\r") {
                line = line[:len(line)-1]
        }
        f := strings.Fields(line)
        if len(f) == 0 {
                return DistControl, false
        }
        switch f[0] {
        case "DOWNLOAD", "UPLOAD":
                return DistMeasure, true
        case "INITPLOSS", "PLOSS", "QUIT":
                return DistControl, true
        default:
                return DistControl, false
        }
}

// isHelloLine reports whether the line is an exact protocol handshake the
// ingress can answer itself: "HI" or "HI <uuid>". Anything else (bad arg,
// 3+ tokens, other commands) is left to the engine's full parity handling.
func isHelloLine(line string) bool {
        if strings.HasSuffix(line, "\r") {
                line = line[:len(line)-1]
        }
        f := strings.Fields(line)
        return len(f) == 1 && f[0] == "HI" || len(f) == 2 && f[0] == "HI" && validUUID(f[1])
}

// gateResult is the outcome of the ingress HELLO gate.
type gateResult struct {
        cls     DistClass
        head    []byte // every byte consumed so far (byte-exact replay)
        hellos  int    // handshake lines the INGRESS answered itself
}

// gateClassify implements the protocol-aware ingress gate, correcting the
// flaw found in the first LIVE official-client run (2026-12-07): the real
// client is REQUEST/RESPONSE — it sends "HI" and WAITS for "HELLO" before
// sending the measurement command. A passive classifier therefore never
// sees DOWNLOAD/UPLOAD (the client never sends it) and routes everything
// local (observed live: 103 control / 0 measure routes).
//
// The gate answers handshakes ITSELF ("HELLO <version>\n" — byte-identical
// to the engine), which unblocks the client immediately; when the first
// routing-relevant command arrives the connection is classified and routed.
// The handshakes the ingress answered are replayed to the chosen target
// (engine or backend) and the target's own HELLO replies are swallowed so
// the client sees EXACTLY ONE HELLO (see swallowWriter / swallowLines).
//
// Non-printable first byte (the CLI's encrypted binary hello) routes LOCAL
// immediately — the engine answers ERROR per protocol parity, which the
// official client handles with per-connection plaintext fallback (verified
// upstream). A first line that is NOT a handshake (PING/GETIP/...) also
// routes LOCAL immediately with zero added latency — request/response
// probe connections are not delayed by any wait budget.
func (d *distributor) gateClassify(c net.Conn, first []byte) gateResult {
        defer func() { _ = c.SetReadDeadline(time.Time{}) }() // clear any gate deadline

        head := append([]byte(nil), first...)
        res := gateResult{cls: DistControl, head: head}
        if len(head) > 0 {
                if b := head[0]; (b < 0x20 || b > 0x7e) && b != '\r' && b != '\n' && b != '\t' {
                        return res // binary hello: local, no pre-answered handshake
                }
        }
        deadline := time.Now().Add(d.waitBudget())
        scanned, lines := 0, 0
        for {
                for lines < d.maxLines() {
                        idx := bytes.IndexByte(head[scanned:], '\n')
                        if idx < 0 {
                                break
                        }
                        line := head[scanned : scanned+idx]
                        scanned += idx + 1
                        lines++
                        if isHelloLine(string(line)) {
                                // answer the handshake OURSELVES: unblocks the
                                // request/response client instantly
                                if _, err := c.Write([]byte("HELLO " + d.helloVersion + "\n")); err != nil {
                                        res.head = head
                                        return res
                                }
                                res.hellos++
                                continue
                        }
                        if cls, done := classifyLine(string(line)); done {
                                res.cls, res.head = cls, head
                                return res
                        }
                        // a non-handshake, non-terminal first line (PING, GETIP,
                        // ...) means this connection is not a measurement
                        // prelude: route LOCAL now, zero added latency
                        if res.hellos == 0 && lines == 1 {
                                res.head = head
                                return res
                        }
                        // after an answered handshake, unknown lines keep scanning
                }
                if lines >= d.maxLines() || len(head) >= d.maxScanBytes() {
                        res.head = head
                        return res
                }
                // wait for the next command (the client was unblocked by our
                // HELLO; it responds within ~RTT). Bounded by the total budget.
                wait := time.Until(deadline)
                if wait <= 0 {
                        res.head = head
                        return res
                }
                _ = c.SetReadDeadline(time.Now().Add(wait))
                buf := make([]byte, 4096)
                n, err := c.Read(buf)
                if n > 0 {
                        head = append(head, buf[:n]...)
                        res.head = head
                }
                if err != nil || n == 0 {
                        return res
                }
        }
}

// swallowWriter wraps a net.Conn so the first `lines` newline-terminated
// lines written through it are DISCARDED. Used on the LOCAL routing path:
// the ingress already answered the handshakes, so the engine's own HELLO
// replies to the replayed head must not reach the client (it would see a
// duplicate HELLO).
type swallowWriter struct {
        net.Conn
        remain int // lines still to swallow
        buf    []byte
}

func (w *swallowWriter) Write(p []byte) (int, error) {
        if w.remain <= 0 {
                return w.Conn.Write(p)
        }
        w.buf = append(w.buf, p...)
        for w.remain > 0 {
                idx := bytes.IndexByte(w.buf, '\n')
                if idx < 0 {
                        return len(p), nil // whole write swallowed (partial line)
                }
                w.buf = w.buf[idx+1:]
                w.remain--
        }
        out := w.buf
        w.buf = nil
        if len(out) > 0 {
                if _, err := w.Conn.Write(out); err != nil {
                        return len(p), err
                }
        }
        return len(p), nil
}

// swallowLines reads and discards exactly n newline-terminated lines from r
// and returns the buffered reader wrapping r — the reader's internal buffer
// may already hold payload bytes beyond the swallowed lines, so the caller
// MUST continue reading from the RETURNED reader (never from r directly).
// Used on the REMOTE relay path: the backend answers the replayed
// handshakes; those HELLO lines are consumed here so the client never sees
// duplicates.
func swallowLines(r io.Reader, n int) (*bufio.Reader, error) {
        br := bufio.NewReaderSize(r, 64<<10)
        for i := 0; i < n; i++ {
                if _, err := readLineRaw(br, 64<<10); err != nil {
                        return nil, err
                }
        }
        return br, nil
}

// ---- routing ----

// pick selects the next measurement target: weighted round-robin over the
// LOCAL engine (weight LocalWeight) plus every healthy, non-excluded
// remote backend. It returns nil for LOCAL. When nothing qualifies, LOCAL
// is the terminal fallback (distribution degrades to single-node serving,
// never to a refused measurement).
func (d *distributor) pick(excluded map[string]bool) *distBackend {
        d.mu.Lock()
        defer d.mu.Unlock()
        type slot struct {
                b *distBackend // nil = local engine
                w int
        }
        var slots []slot
        if d.localWeight > 0 {
                slots = append(slots, slot{nil, d.localWeight})
        }
        for _, b := range d.backends {
                if excluded[b.spec.Addr] || !b.healthy.Load() {
                        continue
                }
                w := b.spec.Weight
                if w < 1 {
                        w = 1
                }
                slots = append(slots, slot{b, w})
        }
        if len(slots) == 0 {
                return nil // everything excluded/unhealthy: LOCAL fallback
        }
        total := 0
        for _, s := range slots {
                total += s.w
        }
        d.rr++
        cur := int(d.rr % int64(total))
        for _, s := range slots {
                if cur < s.w {
                        return s.b
                }
                cur -= s.w
        }
        return nil
}

// failBackend marks a backend unhealthy after a live dial/relay failure;
// the next successful probe re-includes it.
func (d *distributor) failBackend(b *distBackend, why string) {
        b.healthy.Store(false)
        b.mu.Lock()
        b.lastProbe = time.Now()
        b.mu.Unlock()
        d.emitD(EventDistFail, map[string]any{"backend": b.spec.Name, "addr": b.spec.Addr, "error": why})
}

// proxyMeasure relays one measurement connection to a remote backend:
// replay the classified head byte-exactly, swallow the backend's HELLO
// replies to the replayed handshakes (the ingress already answered those
// to the client), then splice both directions (with TCP half-close
// propagation) until either side closes, bounded by the session cap. It
// returns false ONLY on pre-relay failure (dial / head write / swallow) —
// the caller then re-picks with the failed backend excluded.
func (d *distributor) proxyMeasure(c net.Conn, g gateResult, b *distBackend, ip string) bool {
        up, err := net.DialTimeout("tcp", b.spec.Addr, d.dialTimeout())
        if err != nil {
                d.failBackend(b, "dial: "+err.Error())
                return false
        }
        deadline := time.Now().Add(d.sessionCap)
        _ = c.SetDeadline(deadline)
        _ = up.SetDeadline(deadline)
        if tc, ok := up.(*net.TCPConn); ok {
                _ = tc.SetNoDelay(true)
        }
        if _, err := up.Write(g.head); err != nil {
                up.Close()
                d.failBackend(b, "replay: "+err.Error())
                return false // c stays open: the caller re-picks (local) with the live conn
        }
        // the backend answers the replayed handshakes; the client must not
        // see those duplicate HELLOs (the ingress already answered them).
        // backendSrc preserves any payload bytes the buffered reader already
        // consumed beyond the swallowed HELLO lines.
        var backendSrc io.Reader = up
        if g.hellos > 0 {
                br, err := swallowLines(up, g.hellos)
                if err != nil {
                        up.Close()
                        d.failBackend(b, "hello-swallow: "+err.Error())
                        return false
                }
                backendSrc = br
        }
        b.bytesC2B.Add(int64(len(g.head))) // the replayed head is upload-direction traffic too
        b.connsServed.Add(1)
        d.emitD(EventDistRoute, map[string]any{"ip": ip, "class": "measure", "backend": b.spec.Name, "addr": b.spec.Addr})
        // LIVE per-backend attribution: the counting readers update the
        // backend byte counters as traffic flows (DistStats/metrics show
        // real per-node contribution DURING a session, not only after it).
        baseUp, baseDown := b.bytesC2B.Load(), b.bytesB2C.Load()
        var wg sync.WaitGroup
        wg.Add(2)
        go func() {
                defer wg.Done()
                _, err := io.Copy(up, countingReader{r: c, n: &b.bytesC2B})
                if err == nil {
                        if tc, ok := up.(*net.TCPConn); ok {
                                _ = tc.CloseWrite() // propagate the client half-close
                        } else {
                                _ = up.Close()
                        }
                } else {
                        _ = up.Close()
                }
        }()
        go func() {
                defer wg.Done()
                _, err := io.Copy(c, countingReader{r: backendSrc, n: &b.bytesB2C})
                if err == nil {
                        if tc, ok := c.(*net.TCPConn); ok {
                                _ = tc.CloseWrite()
                        } else {
                                _ = c.Close()
                        }
                } else {
                        _ = c.Close()
                }
        }()
        wg.Wait()
        d.emitD(EventDistClose, map[string]any{
                "backend": b.spec.Name, "addr": b.spec.Addr,
                "bytes_up":   b.bytesC2B.Load() - baseUp,
                "bytes_down": b.bytesB2C.Load() - baseDown,
        })
        return true
}

// countingReader forwards reads to r while adding the transferred byte
// count to n atomically (live per-backend attribution).
type countingReader struct {
        r io.Reader
        n *atomic.Int64
}

func (cr countingReader) Read(p []byte) (int, error) {
        n, err := cr.r.Read(p)
        if n > 0 {
                cr.n.Add(int64(n))
        }
        return n, err
}

// serveLocalRouted hands a routed-LOCAL connection to the engine. When the
// ingress gate already answered handshake(s), the engine's own HELLO
// replies to the replayed head are swallowed (swallowWriter) so the client
// sees exactly ONE HELLO.
func (s *Server) serveLocalRouted(c net.Conn, g gateResult, class string, ip string) {
        s.dist.localConns.Add(1)
        s.emit(EventDistRoute, map[string]any{"ip": ip, "class": class, "backend": "local"})
        if g.hellos > 0 {
                s.serveNetGaugeChunk(&swallowWriter{Conn: c, remain: g.hellos}, g.head)
                return
        }
        s.serveNetGaugeChunk(c, g.head)
}

// serveNetGaugeDistributed routes one demultiplexed NetGauge connection
// through the protocol-aware ingress gate: control and loss traffic stays
// LOCAL (loss-channel coherence with the UDP responder); measurement
// traffic (DOWNLOAD/UPLOAD) is distributed across the healthy weighted
// backend set, with LOCAL as the terminal fallback when every remote
// candidate fails.
func (s *Server) serveNetGaugeDistributed(c net.Conn, first []byte) {
        ip := ""
        if ra := c.RemoteAddr(); ra != nil {
                ip = normalizeIP(ra.String())
        }
        g := s.dist.gateClassify(c, first)
        if g.cls == DistControl {
                s.serveLocalRouted(c, g, "control", ip)
                return
        }
        excluded := map[string]bool{}
        for {
                b := s.dist.pick(excluded)
                if b == nil {
                        s.serveLocalRouted(c, g, "measure", ip)
                        return
                }
                if s.dist.proxyMeasure(c, g, b, ip) {
                        return
                }
                excluded[b.spec.Addr] = true
        }
}

// ---- health + capacity probing ----

// probeLoop refreshes the swarm-derived backend set and probes every
// backend (TCP dial + HI->HELLO health check + optional bounded DOWNLOAD
// capacity measurement) until the server context ends.
func (d *distributor) probeLoop(ctx context.Context) {
        d.refreshBackends()
        for {
                d.probeAll()
                select {
                case <-ctx.Done():
                        return
                case <-time.After(d.probeEvery()):
                        d.refreshBackends()
                }
        }
}

// refreshBackends merges the swarm provider's current derivation with the
// static list: static entries are kept as-is; swarm entries are matched by
// address (existing runtime state survives); entries that disappear from
// the snapshot are dropped. Specs are IMMUTABLE — refresh swaps objects,
// never mutates a live backend (lock-free reads of spec fields elsewhere).
func (d *distributor) refreshBackends() {
        if d.cfg.SwarmProvider == nil {
                return
        }
        specs := d.cfg.SwarmProvider()
        d.mu.Lock()
        defer d.mu.Unlock()
        byAddr := map[string]*distBackend{}
        for _, b := range d.backends {
                if b.fromSwarm {
                        byAddr[b.spec.Addr] = b
                }
        }
        next := make([]*distBackend, 0, len(d.backends)+len(specs))
        for _, b := range d.backends {
                if !b.fromSwarm {
                        next = append(next, b) // static entries always survive
                }
        }
        seen := map[string]bool{}
        for _, s := range specs {
                if s.Addr == "" || seen[s.Addr] {
                        continue
                }
                seen[s.Addr] = true
                dup := false
                for _, b := range next {
                        if !b.fromSwarm && b.spec.Addr == s.Addr {
                                dup = true // a static entry already owns this address: static wins
                                break
                        }
                }
                if dup {
                        continue
                }
                if prev, ok := byAddr[s.Addr]; ok {
                        next = append(next, prev) // keep runtime state (stats/health)
                        continue
                }
                if s.Weight < 1 {
                        s.Weight = 1
                }
                if s.Name == "" {
                        s.Name = s.Addr
                }
                nb := &distBackend{spec: s, fromSwarm: true}
                nb.healthy.Store(true)
                next = append(next, nb)
        }
        d.backends = next
}

// probe verifies one backend end-to-end: TCP dial, NetGauge HI->HELLO,
// and (when ProbeBytes > 0) a bounded DOWNLOAD whose timing yields a REAL
// measured download capacity for weighting and reporting.
func (d *distributor) probe(b *distBackend) {
        start := time.Now()
        conn, err := net.DialTimeout("tcp", b.spec.Addr, d.dialTimeout())
        if err != nil {
                d.setProbe(b, false, 0, 0)
                return
        }
        defer conn.Close()
        _ = conn.SetDeadline(time.Now().Add(d.probeTimeout()))
        if _, err := conn.Write([]byte("HI\n")); err != nil {
                d.setProbe(b, false, 0, 0)
                return
        }
        br := bufio.NewReaderSize(conn, 64<<10)
        line, err := readLineRaw(br, 4096)
        if err != nil || !strings.HasPrefix(line, "HELLO") {
                d.setProbe(b, false, 0, 0)
                return
        }
        rtt := time.Since(start)
        mbps := 0.0
        if n := d.probeBytes(); n > 0 {
                if _, err := fmt.Fprintf(conn, "DOWNLOAD %d\n", n); err != nil {
                        d.setProbe(b, false, 0, 0)
                        return
                }
                t0 := time.Now()
                if _, err := io.CopyN(io.Discard, br, n); err != nil {
                        d.setProbe(b, false, 0, 0)
                        return
                }
                mbps = float64(n*8) / time.Since(t0).Seconds() / 1e6
        }
        d.setProbe(b, true, rtt, mbps)
}

func (d *distributor) setProbe(b *distBackend, healthy bool, rtt time.Duration, dlMbps float64) {
        b.healthy.Store(healthy)
        b.mu.Lock()
        b.rtt = rtt
        b.dlMbps = dlMbps
        b.lastProbe = time.Now()
        b.mu.Unlock()
}

// probeAll probes every backend sequentially (self-limiting concurrency)
// and emits a summary event (operator evidence).
func (d *distributor) probeAll() {
        d.mu.Lock()
        list := append([]*distBackend(nil), d.backends...)
        d.mu.Unlock()
        for _, b := range list {
                d.probe(b)
        }
        sum := map[string]any{}
        for _, b := range list {
                b.mu.Lock()
                rtt := b.rtt.Milliseconds()
                mbps := b.dlMbps
                b.mu.Unlock()
                sum[b.spec.Name] = map[string]any{
                        "addr": b.spec.Addr, "healthy": b.healthy.Load(), "rtt_ms": rtt,
                        "dl_mbps": mbps, "conns": b.connsServed.Load(),
                        "bytes_down": b.bytesB2C.Load(), "bytes_up": b.bytesC2B.Load(),
                }
        }
        d.emitD(EventDistProbe, sum)
}

// ---- stats surface ----

// DistBackendStats is one backend's distribution statistics snapshot.
type DistBackendStats struct {
        Name        string
        Addr        string
        FromSwarm   bool
        Healthy     bool
        RTTms       int64
        DLMbps      float64
        ConnsServed int64
        BytesUp     int64
        BytesDown   int64
}

// DistStats is the distributor snapshot (tests, operator evidence,
// capacity reporting).
type DistStats struct {
        Enabled     bool
        LocalWeight int
        LocalConns  int64
        Backends    []DistBackendStats
}

// DistStats returns the distribution statistics (zero value when the
// distributor is disabled).
func (s *Server) DistStats() DistStats {
        if s.dist == nil {
                return DistStats{}
        }
        d := s.dist
        d.mu.Lock()
        out := DistStats{
                Enabled:     true,
                LocalWeight: d.localWeight,
                LocalConns:  d.localConns.Load(),
                Backends:    make([]DistBackendStats, 0, len(d.backends)),
        }
        for _, b := range d.backends {
                b.mu.Lock()
                st := DistBackendStats{
                        Name: b.spec.Name, Addr: b.spec.Addr, FromSwarm: b.fromSwarm,
                        Healthy: b.healthy.Load(), RTTms: b.rtt.Milliseconds(), DLMbps: b.dlMbps,
                        ConnsServed: b.connsServed.Load(), BytesUp: b.bytesC2B.Load(), BytesDown: b.bytesB2C.Load(),
                }
                b.mu.Unlock()
                out.Backends = append(out.Backends, st)
        }
        d.mu.Unlock()
        return out
}

// ThroughputTotals returns the cumulative measurement bytes this daemon
// has served, INCLUDING distributor-relayed backend traffic (V8 capacity
// reporting: the ingress reports its REAL total delivery).
func (s *Server) ThroughputTotals() (dl, ul int64) {
        dl, ul = s.Counters()
        if s.dist != nil {
                d := s.dist
                d.mu.Lock()
                for _, b := range d.backends {
                        dl += b.bytesB2C.Load()
                        ul += b.bytesC2B.Load()
                }
                d.mu.Unlock()
        }
        return dl, ul
}
