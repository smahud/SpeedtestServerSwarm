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
	// V17 (V16-02/V16-16) session-attribution events: every loss-channel
	// and measurement event carries the session UUID and source port, so
	// multi-worker evidence can attribute each session/flow to exactly one
	// worker and distinguish same-IP sessions.
	EventTcpInitPloss   = "tcp_initploss"    // INITPLOSS on the loss TCP connection
	EventTcpPloss       = "tcp_ploss"        // PLOSS poll on the loss TCP connection
	EventUdpRecv        = "udp_recv"         // RECV echo result (RECORDS the send outcome)
	EventUdpLossInvalid = "udp_loss_invalid" // malformed/spoofed datagram (counted, never answered)
)
