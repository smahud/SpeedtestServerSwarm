package native

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MetricsSink receives structured events; the standard implementation is
// a JSONL file with size-based rollover (upstream log parity: append,
// rollover at 64 MiB -> .old).
type MetricsSink interface {
	Event(kind string, fields map[string]any)
	Close()
}

// jsonlSink appends one JSON object per line, rolling to <name>.old when
// the file reaches maxBytes.
type jsonlSink struct {
	mu       sync.Mutex
	path     string
	oldPath  string
	f        *os.File
	maxBytes int64
}

// NewJSONLSink opens (creating if needed) the JSONL event log at path with
// rollover at 64 MiB (0 -> default).
func NewJSONLSink(path string, maxBytes int64) (MetricsSink, error) {
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		return nil, err
	}
	return &jsonlSink{
		path:     path,
		oldPath:  path + ".old",
		f:        f,
		maxBytes: maxBytes,
	}, nil
}

// Event appends one structured record: {"ts": ..., "event": kind, ...fields}.
func (j *jsonlSink) Event(kind string, fields map[string]any) {
	rec := map[string]any{
		"ts":    time.Now().UTC().Format(time.RFC3339Nano),
		"event": kind,
	}
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.f == nil {
		return
	}
	if st, err := j.f.Stat(); err == nil && st.Size() >= j.maxBytes {
		j.f.Close()
		os.Rename(j.path, j.oldPath) // best effort
		nf, err := os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
		if err != nil {
			j.f = nil
			return
		}
		j.f = nf
	}
	fmt.Fprintf(j.f, "%s\n", b)
}

func (j *jsonlSink) Close() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.f != nil {
		j.f.Close()
		j.f = nil
	}
}

// Event kinds emitted by the data plane (attribution keys upstream-parity).
const (
	EventConnOpen   = "conn_open"
	EventConnClose  = "conn_close"
	EventRefused    = "conn_refused"
	EventDownload   = "dl_done"
	EventUpload     = "ul_done"
	EventHttpReq    = "http_req"
	EventTlsHand    = "tls_handshake"
	EventWsOpen     = "ws_open"
	EventWsOversize = "ws_frame_oversize"
	// V15 loss-channel attribution (mandate §12.1): which worker terminated
	// the client's UDP loss channel — the per-node proof of loss coherence.
	EventUdpLoss = "udp_loss"
	// V17 §5/§6 evidence surface: exact-session loss correlation and
	// actual-byte (including interrupted) transfer accounting.
	EventInitploss     = "initploss"
	EventPloss         = "ploss"
	EventDlInterrupted = "dl_interrupted"
	EventUlInterrupted = "ul_interrupted"
	// V20 web-client lane: the UPLOAD_STATS JSON stream completed its
	// duration and closed the transport (verified production shape).
	EventUploadStatsDone = "upload_stats_done"
	// F02 fail-closed serving gate: a measurement entry path (TCP
	// accept incl. TLS/HTTP/WS lanes) was refused while the node could
	// not prove serving eligibility (no active fabric route lease).
	// UDP datagrams are dropped silently (no per-datagram event — flood
	// guard).
	EventServingGate = "serving_gate"
	// F04 runtime distribution guard (V27 continuation, opt-in): the
	// node closed every connection of a session UUID after a signed
	// P2P census proved the session was served by THIS node alone
	// while at least one peer holds an applied fabric lease — a
	// client-successful under-distributed session must not exist
	// (the client fails; the acceptance lab retries on fresh flows).
	EventDistributionGuard = "distribution_guard"
)
