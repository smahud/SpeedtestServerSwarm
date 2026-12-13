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
