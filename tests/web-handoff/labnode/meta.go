package main

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/native"
)

// swarmMeta is the lab's metadata channel: session delegation out, upload
// byte counters in. It carries session UUIDs and integers, never payload.
type swarmMeta struct {
	uploads *native.UploadSessionRegistry
	peers   []string
	every   time.Duration
	client  *http.Client

	mu       sync.Mutex
	sessions map[string]time.Time     // delegated TO this node, with expiry
	told     map[string]bool          // delegated BY this node
	remote   map[string]*atomic.Int64 // peer upload bytes per session
}

func newSwarmMeta(up *native.UploadSessionRegistry, peers []string, every time.Duration) *swarmMeta {
	return &swarmMeta{uploads: up, peers: peers, every: every, client: &http.Client{Timeout: time.Second},
		sessions: map[string]time.Time{}, told: map[string]bool{}, remote: map[string]*atomic.Int64{}}
}

func (s *swarmMeta) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /delegate", func(w http.ResponseWriter, r *http.Request) { s.accept(r.FormValue("guid")) })
	mux.HandleFunc("GET /uploads", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, strconv.FormatInt(s.uploads.UploadBytes(r.FormValue("guid")), 10))
	})
	return mux
}

func (s *swarmMeta) accept(guid string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[guid] = time.Now().Add(sessionTTL)
}

// delegated is httpapi.Options.DelegatedSession.
func (s *swarmMeta) delegated(guid string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.sessions[guid])
}

// delegate tells every payload node, once per session, that it may serve it.
func (s *swarmMeta) delegate(guid string) {
	s.mu.Lock()
	first := guid != "" && !s.told[guid]
	if first {
		s.told[guid] = true
		s.sessions[guid] = time.Now().Add(sessionTTL) // this node's own payload lane
	}
	s.mu.Unlock()
	if !first {
		return
	}
	for _, p := range s.peers {
		go func() {
			if resp, err := s.client.PostForm("http://"+p+"/delegate", url.Values{"guid": {guid}}); err == nil {
				resp.Body.Close()
			}
		}()
	}
}

// peerUploads is native.Config.RemoteUploadLookup: the upload bytes of this
// session that landed on the other nodes, so that UPLOAD_STATS reports what
// the client really sent.
func (s *swarmMeta) peerUploads(guid string) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.remote[guid]
	if !ok {
		n = &atomic.Int64{}
		s.remote[guid] = n
		go s.poll(guid, n)
	}
	return n.Load(), true
}

func (s *swarmMeta) poll(guid string, out *atomic.Int64) {
	last := make([]int64, len(s.peers)) // a silent peer keeps its last count
	for end := time.Now().Add(sessionTTL); time.Now().Before(end); time.Sleep(s.every) {
		var sum int64
		for i, p := range s.peers {
			if resp, err := s.client.Get("http://" + p + "/uploads?guid=" + url.QueryEscape(guid)); err == nil {
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if n, err := strconv.ParseInt(string(b), 10, 64); err == nil {
					last[i] = n
				}
			}
			sum += last[i]
		}
		out.Store(sum)
	}
}
