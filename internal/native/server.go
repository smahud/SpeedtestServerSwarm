package native

import (
	"crypto/tls"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Server is a native OoklaServer-compatible server bound to one or more
// TCP ports plus a UDP loss responder per port.
type Server struct {
	cfg     Config
	uuid    string
	started time.Time

	pool []byte // download payload pool (deterministic printable ASCII)

	mu       sync.Mutex
	sessions map[string]*lossSession // keyed by session UUID (from HI <uuid>)
	perIP    map[string]int64        // session count per source IP
	ipOrder  map[string][]time.Time  // FIFO for per-IP bound

	conns      int64 // atomic
	cmdCounter atomic.Int64
	// ready is set once ALL configured listeners (TCP+UDP) are bound and
	// cleared on Close — the honest native-plane readiness signal consumed
	// by the agent's selfHealth (F29) and the repair report (F22).
	ready atomic.Bool

	listeners []net.Listener
	udps      []*net.UDPConn
	wg        sync.WaitGroup
	closed    chan struct{}
	// closeMu guards closeDone/suspended and every mutation of the
	// listeners/udps sets (Close/Suspend/Resume are rare operations;
	// accept loops and UDP readers only ever touch their OWN sockets).
	closeMu   sync.Mutex
	closeDone bool
	suspended bool // V33 Phase 4: listeners unbound (drain/health); rebinding waits for Resume

	// TLS identity for the multiplexer (optional: nil disables TLS path)
	tlsConf *tls.Config

	// per-IP admission + byte accounting (OoklaServer.ipTracking.* parity)
	ipStats *IpStatsManager
	// metrics sink (optional; JSONL file in production)
	sink MetricsSink

	// uploadSessions attributes upload bytes to run GUIDs (UPLOAD_STATS).
	uploadSessions *UploadSessionRegistry
	// downloadSessions attributes DOWNLOAD bytes to run GUIDs (F04
	// distribution-guard census + evidence; progressively counted).
	downloadSessions *UploadSessionRegistry
	// msessions is the V68 REAL measurement-session registry (session
	// load = measurement activity per UUID, NOT loss-accounting records;
	// see sessions.go). Shared with the HTTP lane via
	// httpapi.Options.SessionActivity (same instance).
	msessions *MeasurementSessions
	// wsFrameLimit is the effective WS frame-size limit (default 5 MiB).
	wsFrameLimit int

	// gate is the optional F02 fail-closed serving gate callback
	// (nil = no gate; mirrors cfg.ServingGate).
	gate func() (bool, string)

	// F04 distribution guard state (opt-in; see distributionguard.go).
	guardMu     sync.Mutex
	guardConns  map[string]map[net.Conn]struct{}
	guardHits   map[string]int
	guardKilled map[string]time.Time
}

// Config configures a native server instance.
type Config struct {
	// Ports to bind TCP (+ HTTP/WS muxing; e.g. 8080 and optionally
	// 5060).
	Ports []int
	// UDPPorts is the independent OoklaServer.udpPorts listener set
	// (official semantics: TCP and UDP bind their OWN lists; the
	// historical project deviation bound UDP to the TCP list). Empty ->
	// same set as Ports (the supported same-set configuration).
	UDPPorts []int
	// WSFrameLimitBytes mirrors OoklaServer.websocket.frameSizeLimitBytes
	// (official default 5242880; a frame above it resets the TCP
	// connection — verified). 0 -> default.
	WSFrameLimitBytes int
	// UploadSessions is the shared per-run-GUID upload byte registry
	// (web-client UPLOAD_STATS lane). nil -> an internal default
	// registry (single-node use); HTTP-attributed uploads need the SAME
	// instance passed to the httpapi handler.
	UploadSessions *UploadSessionRegistry
	// MeasurementSessions (V68) is the REAL measurement-session
	// activity registry (session-load evidence for the swarm heartbeat
	// and the operator surface — see sessions.go). nil -> an internal
	// default; the HTTP lane should get the SAME instance through
	// httpapi.Options.SessionActivity so every lane feeds one registry.
	MeasurementSessions *MeasurementSessions
	// BindHost restricts binding to one local address (multi-homed hosts,
	// lab loopback aliases). Empty = all interfaces (":port", unchanged).
	BindHost string
	// Version string reported by HI. Defaults to DefaultVersion.
	Version string
	// MaxConnections caps concurrent TCP conns (0 -> 4096).
	MaxConnections int64
	// PerIPSessionCap caps concurrent sessions per source IP (0 -> 64,
	// the enforced upstream-parity value). V49-N8 (2026-12-27): this knob
	// was documented but NEVER READ — the registries enforced the
	// hard-coded upstream constant 64 regardless of the configured value
	// (the pre-V49 NewServer default of 500 was silently ignored). The
	// knob is now authoritative; the default keeps the enforced behavior
	// identical (64).
	PerIPSessionCap int
	// MaxLineBytes bounds a single command line (0 -> 1 MiB).
	MaxLineBytes int
	// MaxDownloadBytes / MaxUploadBytes bound DOWNLOAD/UPLOAD n.
	MaxDownloadBytes int64
	MaxUploadBytes   int64
	// MaxConnectionSeconds bounds idle lifetime (0 -> 3600).
	MaxConnectionSeconds int
	// FirstByteSeconds (V49-N3, anti-slowloris): bounds the time from TCP
	// accept to the FIRST read chunk (and the TLS handshake / WS upgrade
	// header phase). 0 -> 30. Official clients send their first bytes
	// immediately (ClientHello / HTTP head / HI line); a silent socket
	// holding a MaxConnections slot forever is a resource-exhaustion
	// vector, previously bounded only by nothing at all. The deadline is
	// CLEARED once the first chunk is consumed — the per-lane loops keep
	// managing their own MaxConnectionSeconds deadlines afterwards.
	FirstByteSeconds int
	// TLSCert, if set, enables TLS-wrapped NetGauge on all ports.
	TLSCert *tls.Config
	// TLSNextProto (optional, nil by default), like http.Server.TLSNextProto,
	// takes over TLS connections that negotiated the given ALPN protocol.
	// The handler owns the connection and returns when it is finished (the
	// per-IP admission slot is released on return). ALPN is only negotiated
	// when TLSCert.NextProtos asks for it; the product sets neither, so the
	// V21 parity (no ALPN in the ServerHello) is unchanged. Clients that do
	// not offer ALPN never reach a handler. Used by the web-handoff lab,
	// see docs/architecture/web-handoff-307.md.
	TLSNextProto map[string]func(*tls.Conn)
	// HTTPHandler, if set, receives HTTP connections demultiplexed from
	// NetGauge traffic (path parity lives in the httpapi subpackage).
	HTTPHandler func(net.Conn)
	// IpTracking mirrors OoklaServer.ipTracking.* (0 fields -> defaults).
	IpTracking IpTrackingConfig
	// MetricsSink receives structured events (nil disables).
	MetricsSink MetricsSink
	// RemoteLossLookup (V17 §5, metadata-only coordination): when set,
	// PLOSS answers merge this worker's local loss accounting with the
	// summaries OTHER workers reported for the same session UUID over
	// the Swarm metadata channel (controller aggregation; never
	// payload). The callback must be fast (cached upstream); a not-ok
	// return degrades the PLOSS figure to local-only — the
	// client-visible loss number is unaffected because it is computed
	// from the per-flow RECV echoes answered by each flow's own worker
	// (parent evidence F8a/F8b).
	RemoteLossLookup func(uuid string) (count, dupes, maxSeq int64, ok bool)
	// RemoteUploadLookup (V20, metadata-only coordination): when set, the
	// UPLOAD_STATS {"b"} counter merges the PEER workers' upload byte
	// totals for the same session UUID (heartbeat-driven aggregation
	// through the controller — never payload). A not-ok return degrades
	// the counter to local-only (single-server semantics; honest under a
	// controller outage).
	RemoteUploadLookup func(uuid string) (bytes int64, ok bool)
	// ServingGate (F02 fail-closed gate): when non-nil, EVERY measurement
	// entry path (TCP accept incl. TLS/HTTP/WS lanes, and every UDP
	// datagram) is refused until the callback reports allowed=true. Nil =
	// no gate (development standalone; the operator fabric decision F05
	// is still open, so production templates do not set it yet).
	ServingGate func() (allowed bool, reason string)
	// DisableNetGaugeDiag (V27 §4.3): when true, the per-connection
	// UPLOAD_STATS terminal observations (upload_stats_done diagnostics:
	// successful frames, last-frame metadata, endpoints, reason) are not
	// emitted. Zero value false — the bounded diagnostics are ON.
	DisableNetGaugeDiag bool

	// DownloadSessions is the shared per-run-GUID DOWNLOAD byte registry
	// (F04 distribution-guard census evidence). nil -> an internal
	// default registry; the daemon passes the SAME instance whose bytes
	// the guard census answers carry (P2P metadata only).
	DownloadSessions *UploadSessionRegistry
	// DistributionGuard (F04 runtime enforcement, V27 continuation):
	// when true, the server runs the bounded distribution guard — a
	// session whose LOCAL bytes are large while every healthy node-peer's
	// signed census answer proves zero peer share (and at least one peer
	// holds an applied fabric lease) is CONCENTRATED and its connections
	// are closed, so the client cannot SUCCEED on an under-distributed
	// session. Opt-in (STS_DISTRIBUTION_GUARD=1); default false keeps
	// the development behavior unchanged.
	DistributionGuard bool
	// StartSuspended (V33 Phase 4, fail-fast): when true, ListenAndServe
	// binds NOTHING until Resume() succeeds — a node restarting into a
	// durable drain state must refuse new measurement connections from
	// the first moment (closed port = RST), never accept-then-idle.
	StartSuspended bool
	// RemoteGuardCensus is the per-UUID peer census the guard consults
	// (the daemon wires the agent's signed P2P peer-loss round). It must
	// be safe to call from the guard's background goroutine; ok=false
	// (or Complete=false) fails the guard OPEN — the evaluator still
	// judges the recorded evidence.
	RemoteGuardCensus func(uuid string) (GuardCensus, bool)
	// GuardMinBytes is the per-direction local byte threshold before a
	// session becomes guard-eligible (0 -> 32 MiB default).
	GuardMinBytes int64
	// WGDemux (V61 native WireGuard overlay): optional classifier hook
	// that SHARES the native UDP sockets with the in-process WireGuard
	// engine. The native read loop hands every datagram to Intercept
	// BEFORE its own handler: a consumed datagram (validated WireGuard /
	// STUN / relay-frame header shape) belongs to the overlay; everything
	// else falls through to the OoklaServer UDP lane byte-for-byte
	// unchanged. Attach/Detach follow the bind lifecycle (bind/suspend/
	// resume/close) so socket ownership stays with the native plane.
	// nil = no overlay (zero overhead: one nil-check per datagram).
	WGDemux WGPacketDemux
}

// WGPacketDemux is the native-side contract of the WireGuard overlay's
// shared-socket demultiplexer (implemented by internal/wgtunnel). Keeping
// the interface here preserves the dependency direction: native knows the
// CONTRACT, not the implementation.
type WGPacketDemux interface {
	// Intercept consumes one inbound datagram when it belongs to the
	// overlay (returns true; the native handler never sees it). It must
	// not retain b (the native read buffer is reused) and must never
	// block: the native UDP loop keeps serving the Ookla lane.
	Intercept(b []byte, addr *net.UDPAddr) bool
	// AttachUDP registers a freshly bound native UDP socket for its port
	// (the overlay sends through the SAME socket — one public port, one
	// kernel socket, no extra listener).
	AttachUDP(port int, c *net.UDPConn)
	// DetachUDP forgets a closing/suspended socket (suspend/resume and
	// shutdown keep the overlay's send path coherent with the plane that
	// owns the socket).
	DetachUDP(c *net.UDPConn)
}

// DefaultVersion is the upstream-reported daemon version string.
const DefaultVersion = "2.11 (2.11.5) 2026-06-04.1737.7d0993d"

// lossSession tracks one client session for UDP loss accounting.
type lossSession struct {
	uuid   string
	ip     string
	mu     sync.Mutex
	count  int64
	dupes  int64
	maxSeq int64
	armed  bool // INITPLOSS seen for this UUID (exact anchor, V17 §5)
	last   time.Time
}

// LossSummary is one session's server-side loss accounting snapshot (V17
// §5/§12.1: per-session, per-worker attribution; the swarm agent ships
// these as heartbeat METADATA — never payload, never a relay path).
type LossSummary struct {
	UUID   string `json:"uuid"`
	IP     string `json:"ip"`
	Count  int64  `json:"count"`
	Dupes  int64  `json:"dupes"`
	MaxSeq int64  `json:"max_seq"`
	Armed  bool   `json:"armed"`
	Last   int64  `json:"last"` // unix seconds
}

// lossRegistry bounds (upstream parity).
const (
	maxLossSessions  = 2048
	maxSessionsPerIP = 64
	lossGCAfter      = 300 * time.Second
	udpMaxDatagram   = 2048
)

// NewServer creates a server. Call ListenAndServe to start.
func NewServer(cfg Config) (*Server, error) {
	if cfg.Version == "" {
		cfg.Version = DefaultVersion
	}
	if cfg.MaxConnections <= 0 {
		cfg.MaxConnections = 4096
	}
	if cfg.PerIPSessionCap <= 0 {
		cfg.PerIPSessionCap = maxSessionsPerIP // V49-N8: 64 (upstream parity; previously documented as 500 but never enforced)
	}
	if cfg.MaxLineBytes <= 0 {
		cfg.MaxLineBytes = 1 << 20
	}
	if cfg.MaxDownloadBytes <= 0 {
		cfg.MaxDownloadBytes = 0x7fffffff
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes = 0x7fffffff
	}
	if cfg.MaxConnectionSeconds <= 0 {
		cfg.MaxConnectionSeconds = 3600
	}
	// V49-N3: first-byte/handshake deadline default (see Config field).
	if cfg.FirstByteSeconds <= 0 {
		cfg.FirstByteSeconds = 30
	}
	ipCfg := cfg.IpTracking
	if ipCfg.MaxConnPerIp <= 0 {
		ipCfg = DefaultIpTracking()
	}
	if cfg.WSFrameLimitBytes <= 0 {
		cfg.WSFrameLimitBytes = WSFrameLimitBytesDefault
	}
	s := &Server{
		cfg:            cfg,
		started:        time.Now(),
		sessions:       make(map[string]*lossSession),
		perIP:          make(map[string]int64),
		ipOrder:        make(map[string][]time.Time),
		closed:         make(chan struct{}),
		tlsConf:        cfg.TLSCert,
		ipStats:        NewIpStatsManager(ipCfg),
		sink:           cfg.MetricsSink,
		uploadSessions: cfg.UploadSessions,
		wsFrameLimit:   cfg.WSFrameLimitBytes,
		gate:           cfg.ServingGate,
	}
	if s.uploadSessions == nil {
		s.uploadSessions = NewUploadSessionRegistry(0)
	}
	s.downloadSessions = cfg.DownloadSessions
	if s.downloadSessions == nil {
		s.downloadSessions = NewUploadSessionRegistry(0)
	}
	s.msessions = cfg.MeasurementSessions
	if s.msessions == nil {
		s.msessions = NewMeasurementSessions()
	}
	s.guardConns = map[string]map[net.Conn]struct{}{}
	s.guardHits = map[string]int{}
	s.guardKilled = map[string]time.Time{}
	s.suspended = cfg.StartSuspended
	s.pool = makeDownloadPool()
	return s, nil
}

// emit sends a structured event to the metrics sink (no-op when unset).
func (s *Server) emit(kind string, fields map[string]any) { // V68: payload events (dl_done/ul_done/*_interrupted, every lane)
	// V70 P0.4: the session registry is direction-aware. Payload events
	// mark their direction ACTIVE; done/interrupted events mark the leg
	// COMPLETED (it stops counting after the done grace — see
	// sessions.go). Everything else is control-only activity.
	if uuid, ok := fields["uuid"].(string); ok {
		switch kind {
		case EventDownload: // dl_done: payload flowed AND the leg completed
			s.msessions.TouchDownload(uuid)
			s.msessions.DoneDownload(uuid)
		case EventUpload:
			s.msessions.TouchUpload(uuid)
			s.msessions.DoneUpload(uuid)
		case EventDlInterrupted:
			s.msessions.DoneDownload(uuid)
		case EventUlInterrupted:
			s.msessions.DoneUpload(uuid)
		default:
			s.msessions.TouchControl(uuid)
		}
	}
	if s.sink != nil {
		s.sink.Event(kind, fields)
	}
}

// UUID returns the per-process instance UUID (SERVERID).
func (s *Server) UUID() string { return s.uuid }

// Ready reports whether the native plane has all listeners bound and is
// not closed (F29: agent selfHealth must reflect REAL native readiness,
// never enrollment state alone).
func (s *Server) Ready() bool { return s.ready.Load() }

func (s *Server) initUUID() error {
	if s.uuid != "" {
		return nil
	}
	id, err := randomUUIDv4()
	if err != nil {
		return err
	}
	s.uuid = id
	return nil
}
