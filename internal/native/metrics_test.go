package native

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJSONLSinkRollover(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.jsonl")
	sink, err := NewJSONLSink(path, 256) // tiny limit forces rollover
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	for i := 0; i < 20; i++ {
		sink.Event(EventDownload, map[string]any{"ip": "1.2.3.4", "bytes": i})
	}
	sink.Close()
	if _, err := os.Stat(path + ".old"); err != nil {
		t.Fatalf("rollover .old missing: %v", err)
	}
	// both files hold only valid JSON lines
	for _, p := range []string{path, path + ".old"} {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		n := 0
		for sc.Scan() {
			n++
			if len(sc.Bytes()) < 2 || sc.Bytes()[0] != '{' {
				t.Fatalf("non-JSON line in %s: %q", p, sc.Text())
			}
		}
		if n == 0 {
			t.Fatalf("%s empty after rollover", p)
		}
		f.Close()
	}
}

func TestMetricsEventsEndToEnd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "m.jsonl")
	sink, err := NewJSONLSink(path, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewServer(Config{Ports: []int{8080}, MetricsSink: sink})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()

	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(3 * time.Second))
	c.Write([]byte("DOWNLOAD 5000\n"))
	got := 0
	buf := make([]byte, 4096)
	for got < 5000 {
		n, err := c.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		got += n
	}
	c.Close()
	// the server goroutine emits conn_close asynchronously after EOF —
	// give it a beat before closing the sink.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if b, _ := os.ReadFile(path); len(b) > 0 && indexOf(string(b), `"event":"conn_close"`) >= 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	sink.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	for _, want := range []string{`"event":"conn_open"`, `"event":"dl_done"`, `"bytes":5000`, `"event":"conn_close"`} {
		if !contains(body, want) {
			t.Fatalf("metrics missing %s in:\n%s", want, body)
		}
	}
}

func contains(hay, needle string) bool {
	return len(hay) >= len(needle) && (hay == needle || indexOf(hay, needle) >= 0)
}

func indexOf(h, n string) int {
	for i := 0; i+len(n) <= len(h); i++ {
		if h[i:i+len(n)] == n {
			return i
		}
	}
	return -1
}
