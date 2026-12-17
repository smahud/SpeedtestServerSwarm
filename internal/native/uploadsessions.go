package native

import (
	"sync"
)

// uploadSessionMaxSessions bounds the registry (upstream parity: the
// reference implementation caps client-supplied GUIDs — an exhaustion
// vector — and evicts the least-recently-added entry).
const uploadSessionMaxSessions = 4096

// UploadSessionRegistry is the bounded per-run-GUID cumulative upload byte
// accounting shared across transports (V20, official web-client lane):
//
//   - the web client announces its run GUID on the WebSocket ("HI <uuid>")
//     and tags every XHR upload with "?guid=<uuid>";
//   - WS frames whose payload begins with the 7-byte ASCII prefix "UPLOAD "
//     are RAW upload data counted by their full frame length (verified
//     2026-11-27 against production OoklaServer 2.11.5/2.11.7);
//   - CLI-style TCP UPLOAD payloads are attributed to the connection's own
//     announced session UUID;
//   - "UPLOAD_STATS <dur> <int> [<idx>]" streams {"b","e","i","t":"u"}
//     lines whose "b" is this registry's delta for the session GUID.
//
// Only UUID-shaped keys allocate registry entries (junk GUID parameters
// from HTTP requests must not create state — same bound as the loss
// registry).
type UploadSessionRegistry struct {
	mu          sync.Mutex
	totals      map[string]int64
	order       []string
	maxSessions int
}

// NewUploadSessionRegistry creates a registry capped at max sessions
// (max <= 0 -> uploadSessionMaxSessions).
func NewUploadSessionRegistry(max int) *UploadSessionRegistry {
	if max <= 0 {
		max = uploadSessionMaxSessions
	}
	return &UploadSessionRegistry{totals: make(map[string]int64), maxSessions: max}
}

// AddUploadBytes adds n upload bytes to the session identified by guid.
// Non-UUID-shaped guids are ignored (no registry entry is created).
func (r *UploadSessionRegistry) AddUploadBytes(guid string, n int64) {
	if r == nil || guid == "" || !validUUID(guid) || n <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.totals[guid]; !ok {
		if len(r.order) >= r.maxSessions {
			// evict the least-recently-added entry (bounded state)
			oldest := r.order[0]
			r.order = r.order[1:]
			delete(r.totals, oldest)
		}
		r.order = append(r.order, guid)
	}
	r.totals[guid] += n
}

// UploadBytes returns the cumulative upload byte total for guid
// (0 when unknown).
func (r *UploadSessionRegistry) UploadBytes(guid string) int64 {
	if r == nil || guid == "" {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.totals[guid]
}

// UploadSummaries returns the per-UUID upload byte totals of this server's
// registry (heartbeat metadata; V20 UPLOAD_STATS cross-worker coherence).
func (s *Server) UploadSummaries() map[string]int64 {
	return s.uploadSessions.Snapshot()
}

// Snapshot returns a bounded copy of all session totals (heartbeat
// metadata; V20 cross-worker UPLOAD_STATS coherence).
func (r *UploadSessionRegistry) Snapshot() map[string]int64 {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]int64, len(r.totals))
	for k, v := range r.totals {
		out[k] = v
	}
	return out
}

// ---- generic byte-registry surface (F04 V27-continuation) ---------------
//
// The registry type itself is a plain bounded per-GUID byte counter; the
// upload-specific method names above are kept for wire-parity documentation.
// The distribution guard reuses the SAME type for per-session DOWNLOAD
// bytes through the generic aliases below, so one bounded implementation
// covers both directions (no second registry type, no second bound).

// AddBytes adds n bytes to the session identified by guid (generic alias;
// same UUID-shape and bounds discipline as AddUploadBytes).
func (r *UploadSessionRegistry) AddBytes(guid string, n int64) {
	r.AddUploadBytes(guid, n)
}

// Bytes returns the cumulative byte total for guid (generic alias).
func (r *UploadSessionRegistry) Bytes(guid string) int64 {
	return r.UploadBytes(guid)
}

// DownloadSummaries returns the per-UUID DOWNLOAD byte totals of this
// server's registry (F04 P2P census metadata — answers peers, never the
// client's own measurement).
func (s *Server) DownloadSummaries() map[string]int64 {
	return s.downloadSessions.Snapshot()
}

// SessionSummary is the live per-UUID server-side accounting snapshot a peer
// node answers the signed P2P census with (metadata only; no payload). It
// combines the loss registry entry with the upload/download registries.
type SessionSummary struct {
	UUID          string `json:"uuid"`
	Count         int64  `json:"count"`
	Dupes         int64  `json:"dupes"`
	MaxSeq        int64  `json:"max_seq"`
	UploadBytes   int64  `json:"upload_bytes"`
	DownloadBytes int64  `json:"download_bytes"`
}

// SessionSummary returns the live per-UUID summary (zero values when the
// session is unknown — a measured zero, never an error).
func (s *Server) SessionSummary(uuid string) SessionSummary {
	out := SessionSummary{UUID: uuid}
	if uuid == "" {
		return out
	}
	for _, r := range s.LossSummaries(64) {
		if r.UUID == uuid {
			out.Count, out.Dupes, out.MaxSeq = r.Count, r.Dupes, r.MaxSeq
			break
		}
	}
	out.UploadBytes = s.uploadSessions.UploadBytes(uuid)
	out.DownloadBytes = s.downloadSessions.Bytes(uuid)
	return out
}
