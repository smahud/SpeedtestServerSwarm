package main

import (
	"crypto/tls"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/httpapi"
)

// dispatcher is the web lane of the registered endpoint over HTTP/2. It
// answers the small control requests itself and hands every payload request
// to a payload node. It never reads or writes measurement payload.
type dispatcher struct {
	targets *weighted
	swarm   *swarmMeta
	event   func(string, map[string]any)
}

func (d *dispatcher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	if o := r.Header.Get("Origin"); o != "" {
		h.Set("Access-Control-Allow-Origin", o)
		h.Set("Vary", "Origin")
	}
	guid := r.URL.Query().Get("guid")
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Methods", "OPTIONS, GET, POST")
		if v := r.Header.Values("Access-Control-Request-Headers"); len(v) > 0 {
			h.Set("Access-Control-Allow-Headers", strings.Join(v, ", "))
		}
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	switch r.URL.Path {
	case "/hello", "/hi":
		// The client opens every stage with /hello?guid=…, well before the
		// first payload byte: the moment to tell the payload nodes.
		d.swarm.delegate(guid)
		io.WriteString(w, "hello "+httpapi.Version+"\n")
	case "/getip":
		io.WriteString(w, ip+"\n")
	case "/capabilities":
		io.WriteString(w, "capabilities SERVER_HOST_AUTH UPLOAD_STATS\n")
	case "/ping":
		io.WriteString(w, "pong\n")
	case "/download", "/upload":
		d.swarm.delegate(guid)
		// 307 keeps method and body. On HTTP/2 it is sent before the upload
		// body arrives (RFC 9113 8.1), so the body goes to the payload node
		// only; the stream window caps what was already on its way.
		h.Set("Location", d.targets.next()+r.URL.RequestURI())
		w.WriteHeader(http.StatusTemporaryRedirect)
		// "http_req" is a control event the evaluator already knows.
		d.event("http_req", map[string]any{"ip": ip, "uuid": guid, "path": r.URL.Path, "status": 307, "proto": r.Proto})
	default:
		http.NotFound(w, r)
	}
}

// serveH2 adapts an http.Server to native.Config.TLSNextProto: the returned
// function serves one established TLS connection and returns when it ends.
func serveH2(h http.Handler, window int) func(*tls.Conn) {
	ln := &connListener{ch: make(chan net.Conn)}
	var done sync.Map
	srv := &http.Server{
		Handler:   h,
		TLSConfig: &tls.Config{NextProtos: []string{"h2"}},
		HTTP2:     &http.HTTP2Config{MaxReceiveBufferPerStream: window, MaxReceiveBufferPerConnection: max(window, 64<<10)},
		ConnState: func(c net.Conn, st http.ConnState) {
			if st == http.StateClosed || st == http.StateHijacked {
				if ch, ok := done.LoadAndDelete(c); ok {
					close(ch.(chan struct{}))
				}
			}
		},
	}
	go func() { log.Fatal(srv.Serve(ln)) }()
	return func(c *tls.Conn) {
		ch := make(chan struct{})
		done.Store(net.Conn(c), ch)
		ln.ch <- c
		<-ch
	}
}

type connListener struct{ ch chan net.Conn }

func (l *connListener) Accept() (net.Conn, error) { return <-l.ch, nil }
func (l *connListener) Close() error              { return nil }
func (l *connListener) Addr() net.Addr            { return &net.TCPAddr{} }

// weighted is a smooth weighted round robin over payload base URLs.
type weighted struct {
	mu sync.Mutex
	t  []*target
}

type target struct {
	base        string
	weight, cur int
}

func parseTargets(s string) *weighted {
	w := &weighted{}
	for _, part := range split(s) {
		base, weight, ok := strings.Cut(part, "=")
		n, err := strconv.Atoi(weight)
		if !ok || err != nil || n <= 0 || !strings.HasPrefix(base, "https://") {
			log.Fatalf("bad target %q, want https://host:port=weight", part)
		}
		w.t = append(w.t, &target{base: base, weight: n})
	}
	if len(w.t) == 0 {
		log.Fatal("the dispatch lane needs at least one target")
	}
	return w
}

func (w *weighted) next() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	total, best := 0, w.t[0]
	for _, t := range w.t {
		t.cur += t.weight
		total += t.weight
		if t.cur > best.cur {
			best = t
		}
	}
	best.cur -= total
	return best.base
}

const sessionTTL = 2 * time.Minute
