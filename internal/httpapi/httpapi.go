// Package httpapi implements the HTTP surface parity of the upstream
// daemon: /hi, /latency.txt, /, crossdomain.xml, upload, randomNxN.jpg,
// with the upstream security headers and 404 semantics. Served on the same
// ports as NetGauge via the multiplexer.
package httpapi

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// defaultPool mirrors the native 2 MiB deterministic printable pool.
func defaultPool() []byte {
	const n = 2 << 20
	pool := make([]byte, n)
	seed := uint32(0x9e3779b9)
	for i := range pool {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		pool[i] = byte(0x20 + (seed % 0x5f))
	}
	return pool
}

// New builds the parity HTTP handler. domains = allowed domains for CSP
// connect-src and crossdomain.xml; ports = served TCP ports list.
func New(domains []string, ports []int, downloadPool []byte) http.Handler {
	mux := http.NewServeMux()
	pool := downloadPool
	if pool == nil {
		pool = defaultPool()
	}
	allowed := domains
	if len(allowed) == 0 {
		allowed = []string{"*"}
	}
	portsStr := make([]string, len(ports))
	for i, p := range ports {
		portsStr[i] = strconv.Itoa(p)
	}
	portsList := strings.Join(portsStr, ",")

	mux.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		fmt.Fprintf(w, "hello %s\n", Version)
	})
	mux.HandleFunc("/latency.txt", latency)
	mux.HandleFunc("/speedtest/latency.txt", latency)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			parity404(w)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html><head><title>OoklaServer</title></head><body><h1>OoklaServer</h1><p>It worked!<br /></p></body></html>\n")
	})
	mux.HandleFunc("/crossdomain.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, `<?xml version="1.0"?>`+"\n<cross-domain-policy>\n")
		for _, d := range allowed {
			fmt.Fprintf(w, "<allow-access-from domain=\"%s\" to-ports=\"%s\"/>\n", d, portsList)
		}
		fmt.Fprint(w, "</cross-domain-policy>\n")
	})
	mux.HandleFunc("/upload", upload)
	mux.HandleFunc("/upload.php", upload)
	mux.HandleFunc("/randomNxN.jpg", randomImage)

	return withSecurityHeaders(mux, allowed)
}

// Version mirrors the native daemon version string.
var Version = "2.11 (2.11.5) 2026-06-04.1737.7d0993d"

func latency(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	fmt.Fprint(w, "test=test\n")
}

func upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		parity404(w)
		return
	}
	if r.ContentLength > 512<<20 {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	n, _ := io.Copy(io.Discard, r.Body)
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	fmt.Fprintf(w, "size=%d\n", n)
}

func randomImage(w http.ResponseWriter, r *http.Request) {
	// /random350x350.jpg (deterministic size map, upstream parity)
	base := strings.TrimPrefix(r.URL.Path, "/random")
	base = strings.TrimSuffix(base, ".jpg")
	dims := strings.SplitN(base, "x", 2)
	if len(dims) != 2 || dims[0] != dims[1] {
		parity404(w)
		return
	}
	n, ok := jpegSize(dims[0])
	if !ok {
		parity404(w)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	// deterministic body from the shared pool, offset 0
	total, _ := strconv.Atoi(n)
	buf := defaultPool()
	written := 0
	for written < total {
		k := total - written
		if k > len(buf) {
			k = len(buf)
		}
		if _, err := w.Write(buf[:k]); err != nil {
			return
		}
		written += k
	}
}

// jpegSize maps N to the deterministic byte size (upstream parity table).
func jpegSize(dim string) (string, bool) {
	sizes := map[string]string{
		"250": "129145", "350": "245388", "500": "505544", "750": "1118012",
		"1000": "1986284", "1500": "4468241", "2000": "7907740",
		"2500": "12407926", "3000": "17816816", "3500": "24262167",
		"4000": "31625365", "5000": "49454450", "6000": "71154024",
		"7000": "96912152",
	}
	v, ok := sizes[dim]
	return v, ok
}

func withSecurityHeaders(h http.Handler, domains []string) http.Handler {
	connect := strings.Join(domains, " ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Cache-Control", "no-store")
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		if connect == "*" {
			hd.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; script-src 'none'; object-src 'none'; connect-src *; upgrade-insecure-requests")
		} else {
			hd.Set("Content-Security-Policy", fmt.Sprintf("default-src 'none'; frame-ancestors 'none'; script-src 'none'; object-src 'none'; connect-src %s *.ookla.com *.speedtest.net *.speedtestcustom.com; upgrade-insecure-requests", connect))
		}
		h.ServeHTTP(w, r)
	})
}

func parity404(w http.ResponseWriter) {
	w.Header().Set("Connection", "Close")
	w.WriteHeader(http.StatusNotFound)
}

// ServeConn adapts a raw net.Conn (from the native multiplexer) into the
// HTTP handler with connection-close semantics.
func ServeConn(h http.Handler) func(net.Conn) {
	return func(c net.Conn) {
		br := bufio.NewReader(c)
		req, err := http.ReadRequest(br)
		if err != nil {
			c.Close()
			return
		}
		// missing Host -> minimal 500 (upstream parity)
		if req.Host == "" {
			c.Write([]byte("HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n"))
			c.Close()
			return
		}
		w := &connWriter{c: c}
		h.ServeHTTP(w, req)
		if w.hijacked == false {
			c.Close()
		}
	}
}

type connWriter struct {
	c        net.Conn
	hijacked bool
	status   int
}

func (w *connWriter) Header() http.Header { return http.Header{} }
func (w *connWriter) WriteHeader(code int) {
	w.status = code
	fmt.Fprintf(w.c, "HTTP/1.1 %d %s\r\n", code, http.StatusText(code))
}
func (w *connWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
		w.c.Write([]byte("\r\n"))
	}
	return w.c.Write(b)
}
func (w *connWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	w.hijacked = true
	return w.c, bufio.NewReadWriter(bufio.NewReader(w.c), bufio.NewWriter(w.c)), nil
}

var _ io.Writer = (*connWriter)(nil)
