package native

// distributor_test.go — V8 single-session distribution tests: command
// classification, byte-exact replay, weighted routing, loss-channel
// coherence (TCP INITPLOSS/PLOSS + UDP LOSS stay local), dead-backend
// fallback, swarm-derived backend refresh and config validation.

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// ---- helpers ----

func distFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func distStartServer(t *testing.T, cfg Config) *Server {
	t.Helper()
	srv, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		srv.Close()
	})
	go func() { _ = srv.ListenAndServe(ctx) }()
	deadline := time.Now().Add(3 * time.Second)
	for !srv.Ready() {
		if time.Now().After(deadline) {
			t.Fatal("native server did not become ready")
		}
		time.Sleep(2 * time.Millisecond)
	}
	return srv
}

func distDial(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	return c
}

func distReadLine(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	line, err := readLineRaw(br, 1<<20)
	if err != nil {
		t.Fatalf("read line: %v", err)
	}
	return line
}

// classifyWithFeed pipes writes[0] as the multiplexer first chunk and the
// remaining writes (with optional per-write delays: delays[i-1] is applied
// before writes[i]) into the ingress gate (which answers handshakes itself;
// the peer goroutine drains those HELLO replies). The pipe stays open until
// classification returns, simulating a live request/response client.
func classifyWithFeed(t *testing.T, d *distributor, writes []string, delays []time.Duration) (DistClass, []byte) {
	t.Helper()
	c1, c2 := net.Pipe()
	hold := make(chan struct{})
	go func() {
		defer c2.Close()
		go func() { // drain the gate's own HELLO replies (request/response client)
			buf := make([]byte, 512)
			for {
				if _, err := c2.Read(buf); err != nil {
					return
				}
			}
		}()
		for i := 1; i < len(writes); i++ {
			if i-1 < len(delays) && delays[i-1] > 0 {
				time.Sleep(delays[i-1])
			}
			if _, err := c2.Write([]byte(writes[i])); err != nil {
				return
			}
		}
		<-hold // keep the pipe open until classification finished
	}()
	g := d.gateClassify(c1, []byte(writes[0]))
	close(hold)
	_ = c1.Close()
	return g.cls, g.head
}

// ---- classification ----

func TestClassifyLine(t *testing.T) {
	cases := []struct {
		line string
		want DistClass
		done bool
	}{
		{"DOWNLOAD 100", DistMeasure, true},
		{"DOWNLOAD 100\r", DistMeasure, true},
		{"UPLOAD 999999 5000", DistMeasure, true},
		{"INITPLOSS", DistControl, true},
		{"PLOSS", DistControl, true},
		{"QUIT", DistControl, true},
		{"HI", DistControl, false},
		{"HI 11111111-2222-3333-4444-555555555555", DistControl, false},
		{"PING 123", DistControl, false},
		{"GETIP", DistControl, false},
		{"CAPABILITIES", DistControl, false},
		{"UPLOAD_STATS", DistControl, false},
		{"GARBAGE", DistControl, false},
		{"", DistControl, false},
	}
	for _, tc := range cases {
		cls, done := classifyLine(tc.line)
		if cls != tc.want || done != tc.done {
			t.Errorf("classifyLine(%q) = (%v,%v), want (%v,%v)", tc.line, cls, done, tc.want, tc.done)
		}
	}
}

func TestDistributorClassifyStream(t *testing.T) {
	uuid := "11111111-2222-3333-4444-555555555555"
	cases := []struct {
		name   string
		writes []string
		delays []time.Duration
		want   DistClass
	}{
		{"measure both lines one chunk", []string{"HI " + uuid + "\r\nDOWNLOAD 5000\r\n"}, nil, DistMeasure},
		{"measure second chunk immediate", []string{"HI " + uuid + "\n", "DOWNLOAD 5000\n"}, []time.Duration{0}, DistMeasure},
		{"measure second chunk within budget", []string{"HI " + uuid + "\n", "DOWNLOAD 5000\n"}, []time.Duration{20 * time.Millisecond}, DistMeasure},
		{"binary hello", []string{"\x17\x00\xa5\x03binaryblob"}, nil, DistControl},
		{"control conn expires budget", []string{"HI\n"}, nil, DistControl},
		{"non-handshake first line routes local immediately", []string{"GETIP\n"}, nil, DistControl},
		{"loss channel classifies control", []string{"HI " + uuid + "\n", "INITPLOSS\n"}, []time.Duration{0}, DistControl},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &distributor{cfg: DistributorConfig{ClassifyWait: 300 * time.Millisecond}}
			start := time.Now()
			cls, head := classifyWithFeed(t, d, tc.writes, tc.delays)
			took := time.Since(start)
			if cls != tc.want {
				t.Fatalf("class = %v, want %v", cls, tc.want)
			}
			if strings.Contains(tc.name, "immediately") && took > 150*time.Millisecond {
				t.Fatalf("immediate routing took %v; the gate must not delay non-measure first lines", took)
			}
			var all strings.Builder
			for _, w := range tc.writes {
				all.WriteString(w)
			}
			if string(head) != all.String() {
				t.Fatalf("replay head is not byte-exact:\n got %q\nwant %q", string(head), all.String())
			}
		})
	}
}

// ---- end-to-end across two real daemons ----

const distUUID = "11111111-2222-3333-4444-555555555555"

// TestDistributorMeasurementAcrossNodes proves the core V8 property at
// lab level: ONE ingress endpoint serves a session whose measurement
// connections are attributed to BOTH the local engine and the remote
// backend daemon (per-node byte attribution via DistStats), while control
// connections and the full download payload stay byte-correct.
func TestDistributorMeasurementAcrossNodes(t *testing.T) {
	backendPort := distFreePort(t)
	backend := distStartServer(t, Config{Ports: []int{backendPort}, BindHost: "127.0.0.1"})
	_ = backend
	ingressPort := distFreePort(t)
	ingress := distStartServer(t, Config{
		Ports:    []int{ingressPort},
		BindHost: "127.0.0.1",
		Distributor: &DistributorConfig{
			Backends:      []BackendSpec{{Name: "remote-a", Addr: fmt.Sprintf("127.0.0.1:%d", backendPort), Weight: 1}},
			LocalWeight:   1,
			ClassifyWait:  5 * time.Millisecond,
			ProbeBytes:    0,
			ProbeEvery:    time.Hour, // no probe churn during the test
		},
	})
	addr := fmt.Sprintf("127.0.0.1:%d", ingressPort)

	// Control connection: HI is answered by the LOCAL engine within the
	// classification grace (never the full budget).
	cc := distDial(t, addr)
	cbr := bufio.NewReader(cc)
	if _, err := cc.Write([]byte("HI\n")); err != nil {
		t.Fatal(err)
	}
	if got := distReadLine(t, cbr); !strings.HasPrefix(got, "HELLO") {
		t.Fatalf("control conn: want HELLO, got %q", got)
	}

	// Four measurement connections. Weighted RR over {local:1, remote:1}
	// alternates remote-first: remote, local, remote, local.
	for i := 0; i < 4; i++ {
		mc := distDial(t, addr)
		mbr := bufio.NewReader(mc)
		if _, err := mc.Write([]byte("HI " + distUUID + "\nDOWNLOAD 5000\n")); err != nil {
			t.Fatal(err)
		}
		// the engine (local or remote, through the relay) answers the HI
		// handshake first, then streams the payload
		if got := distReadLine(t, mbr); !strings.HasPrefix(got, "HELLO ") {
			t.Fatalf("measure conn %d: HELLO = %q", i, got)
		}
		payload := make([]byte, 5000)
		if _, err := io.ReadFull(mbr, payload); err != nil {
			t.Fatalf("measure conn %d: download payload: %v", i, err)
		}
		if !strings.HasPrefix(string(payload), "DOWNLOAD ") {
			t.Fatalf("measure conn %d: payload prefix = %q", i, string(payload[:16]))
		}
		mc.Close()
	}

	// the control conn routes LOCAL once the gate's budget expires; wait
	// deterministically instead of racing the stats check with the timer.
	waitDeadline := time.Now().Add(2 * time.Second)
	for ingress.DistStats().LocalConns < 3 {
		if time.Now().After(waitDeadline) {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	st := ingress.DistStats()
	if !st.Enabled || len(st.Backends) != 1 {
		t.Fatalf("dist stats: %+v", st)
	}
	b := st.Backends[0]
	if b.ConnsServed != 2 {
		t.Fatalf("remote backend conns = %d, want 2 (weighted RR over 4 measure conns)", b.ConnsServed)
	}
	if b.BytesDown < 10000 {
		t.Fatalf("remote backend bytes_down = %d, want >= 10000", b.BytesDown)
	}
	if st.LocalConns < 3 { // 1 control + 2 local measure conns
		t.Fatalf("local conns = %d, want >= 3", st.LocalConns)
	}
}

// TestDistributorUploadAcrossNodes proves the upload direction: the
// client's UPLOAD payload is relayed to the remote backend and the OK
// acknowledgement returns through the ingress byte-correctly.
func TestDistributorUploadAcrossNodes(t *testing.T) {
	backendPort := distFreePort(t)
	_ = distStartServer(t, Config{Ports: []int{backendPort}, BindHost: "127.0.0.1"})
	ingressPort := distFreePort(t)
	ingress := distStartServer(t, Config{
		Ports:    []int{ingressPort},
		BindHost: "127.0.0.1",
		Distributor: &DistributorConfig{
			Backends:      []BackendSpec{{Name: "remote-a", Addr: fmt.Sprintf("127.0.0.1:%d", backendPort), Weight: 1}},
			LocalWeight:   1,
			ClassifyWait:  5 * time.Millisecond,
			ProbeBytes:    0,
			ProbeEvery:    time.Hour,
		},
	})
	addr := fmt.Sprintf("127.0.0.1:%d", ingressPort)

	uc := distDial(t, addr)
	ubr := bufio.NewReader(uc)
	upCmd := "UPLOAD 8192\n"
	payload := bytes.Repeat([]byte{'u'}, 8192-len(upCmd))
	if _, err := uc.Write([]byte("HI " + distUUID + "\n" + upCmd)); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.Write(payload); err != nil {
		t.Fatal(err)
	}
	if got := distReadLine(t, ubr); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("upload conn HELLO = %q", got)
	}
	got := distReadLine(t, ubr)
	if !strings.HasPrefix(got, "OK 8192 ") {
		t.Fatalf("upload ack = %q, want 'OK 8192 <ts>'", got)
	}
	st := ingress.DistStats()
	if len(st.Backends) != 1 || st.Backends[0].BytesUp < 8192 {
		t.Fatalf("remote backend did not receive the upload: %+v", st.Backends)
	}
}

// TestDistributorLossChannelStaysLocal proves the diversion-lab hard
// constraint end-to-end: the TCP loss connection (INITPLOSS/PLOSS) AND
// the UDP LOSS datagrams of one session terminate on the SAME (ingress)
// node — the PLOSS summary and the UDP RECV accounting stay coherent.
func TestDistributorLossChannelStaysLocal(t *testing.T) {
	backendPort := distFreePort(t)
	_ = distStartServer(t, Config{Ports: []int{backendPort}, BindHost: "127.0.0.1"})
	ingressPort := distFreePort(t)
	ingress := distStartServer(t, Config{
		Ports:    []int{ingressPort},
		BindHost: "127.0.0.1",
		Distributor: &DistributorConfig{
			Backends:      []BackendSpec{{Name: "remote-a", Addr: fmt.Sprintf("127.0.0.1:%d", backendPort), Weight: 1}},
			LocalWeight:   1,
			ClassifyWait:  5 * time.Millisecond,
			ProbeBytes:    0,
			ProbeEvery:    time.Hour,
		},
	})
	addr := fmt.Sprintf("127.0.0.1:%d", ingressPort)

	lc := distDial(t, addr)
	lbr := bufio.NewReader(lc)
	if _, err := lc.Write([]byte("HI " + distUUID + "\nINITPLOSS\n")); err != nil {
		t.Fatal(err)
	}
	if got := distReadLine(t, lbr); !strings.HasPrefix(got, "HELLO") {
		t.Fatalf("loss conn HELLO = %q", got)
	}
	if got := distReadLine(t, lbr); got != "OK" {
		t.Fatalf("INITPLOSS reply = %q, want OK", got)
	}
	if _, err := lc.Write([]byte("PLOSS\n")); err != nil {
		t.Fatal(err)
	}
	if got := distReadLine(t, lbr); !strings.HasPrefix(got, "PLOSS ") {
		t.Fatalf("PLOSS reply = %q", got)
	}

	// UDP LOSS on the same ingress node must be accounted (RECV).
	raddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	uc, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { uc.Close() })
	_ = uc.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := uc.Write([]byte("LOSS 1 7 " + distUUID + " 777\n")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 256)
	n, err := uc.Read(buf)
	if err != nil {
		t.Fatalf("UDP RECV: %v (loss channel must stay coherent on the ingress)", err)
	}
	if !strings.HasPrefix(string(buf[:n]), "RECV 7 777") {
		t.Fatalf("UDP reply = %q, want RECV 7 777 ...", string(buf[:n]))
	}

	st := ingress.DistStats()
	if len(st.Backends) != 1 || st.Backends[0].ConnsServed != 0 {
		t.Fatalf("loss channel must not be relayed: %+v", st.Backends)
	}
}

// TestDistributorDeadBackendFallback: a backend whose address refuses
// connections is excluded live and the measurement degrades to the LOCAL
// engine — the client still receives a complete, correct download.
func TestDistributorDeadBackendFallback(t *testing.T) {
	deadPort := distFreePort(t) // reserved, nothing listens
	ingressPort := distFreePort(t)
	ingress := distStartServer(t, Config{
		Ports:    []int{ingressPort},
		BindHost: "127.0.0.1",
		Distributor: &DistributorConfig{
			Backends:      []BackendSpec{{Name: "dead", Addr: fmt.Sprintf("127.0.0.1:%d", deadPort), Weight: 3}},
			LocalWeight:   1,
			ClassifyWait:  5 * time.Millisecond,
			ProbeBytes:    0,
			ProbeEvery:    time.Hour,
		},
	})
	addr := fmt.Sprintf("127.0.0.1:%d", ingressPort)

	mc := distDial(t, addr)
	mbr := bufio.NewReader(mc)
	if _, err := mc.Write([]byte("HI " + distUUID + "\nDOWNLOAD 3000\n")); err != nil {
		t.Fatal(err)
	}
	if got := distReadLine(t, mbr); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("fallback conn HELLO = %q", got)
	}
	payload := make([]byte, 3000)
	if _, err := io.ReadFull(mbr, payload); err != nil {
		t.Fatalf("fallback download: %v", err)
	}
	if !strings.HasPrefix(string(payload), "DOWNLOAD ") {
		t.Fatalf("fallback payload prefix = %q", string(payload[:16]))
	}
	st := ingress.DistStats()
	if len(st.Backends) != 1 || st.Backends[0].Healthy {
		t.Fatalf("dead backend must be marked unhealthy: %+v", st.Backends)
	}
	if st.Backends[0].ConnsServed != 0 {
		t.Fatalf("dead backend must not have served: %+v", st.Backends[0])
	}
}

// ---- unit-level routing and refresh ----

func distHealthyBackend(spec BackendSpec) *distBackend {
	b := &distBackend{spec: spec}
	b.healthy.Store(true)
	return b
}

func TestDistributorWeightedRR(t *testing.T) {
	d := &distributor{
		localWeight: 1,
		backends: []*distBackend{distHealthyBackend(BackendSpec{Name: "a", Addr: "10.0.0.1:8080", Weight: 2})},
	}
	var remote, local int
	for i := 0; i < 6; i++ {
		if b := d.pick(nil); b != nil {
			remote++
		} else {
			local++
		}
	}
	if remote != 4 || local != 2 {
		t.Fatalf("weighted RR over 6 picks: remote=%d local=%d, want 4/2 (local:1 + remote:2)", remote, local)
	}
	// unhealthy backends are excluded; local stays the fallback
	d.backends[0].healthy.Store(false)
	if b := d.pick(nil); b != nil {
		t.Fatal("unhealthy backend must be excluded")
	}
}

func TestDistributorSwarmRefresh(t *testing.T) {
	swarmSpecs := []BackendSpec{{Name: "s1", Addr: "10.0.0.1:8080", Weight: 1}}
	d := &distributor{
		localWeight: 1,
		cfg:         DistributorConfig{SwarmProvider: func() []BackendSpec { return swarmSpecs }},
		backends: []*distBackend{
			distHealthyBackend(BackendSpec{Name: "static", Addr: "10.0.0.9:8080", Weight: 1}),
		},
	}
	d.refreshBackends()
	if len(d.backends) != 2 {
		t.Fatalf("after refresh: %d backends, want 2 (static + s1)", len(d.backends))
	}

	// a member leaving the snapshot drops its backend; static survives
	swarmSpecs = nil
	d.refreshBackends()
	if len(d.backends) != 1 || d.backends[0].spec.Addr != "10.0.0.9:8080" {
		t.Fatalf("after member leave: %+v", d.backends)
	}

	// static wins on address collision with a swarm-derived entry
	swarmSpecs = []BackendSpec{{Name: "collision", Addr: "10.0.0.9:8080", Weight: 5}, {Name: "s2", Addr: "10.0.0.2:8080", Weight: 1}}
	d.refreshBackends()
	if len(d.backends) != 2 {
		t.Fatalf("collision handling: %d backends, want 2", len(d.backends))
	}
	for _, b := range d.backends {
		if b.spec.Addr == "10.0.0.9:8080" && b.fromSwarm {
			t.Fatal("static entry must win the address collision")
		}
	}
}

// ---- config validation ----

func TestDistributorConfigValidation(t *testing.T) {
	// no backends + no provider: distribution stays DISABLED (classic path)
	srv, err := NewServer(Config{Ports: []int{8080}, Distributor: &DistributorConfig{}})
	if err != nil {
		t.Fatalf("empty distributor config must not error: %v", err)
	}
	if srv.dist != nil {
		t.Fatal("empty distributor config must disable distribution")
	}
	// invalid backend address: fail closed
	if _, err := NewServer(Config{Ports: []int{8080}, Distributor: &DistributorConfig{
		Backends: []BackendSpec{{Addr: "no-port-here"}},
	}}); err == nil {
		t.Fatal("invalid backend addr must fail closed")
	}
	// duplicate address: fail closed
	if _, err := NewServer(Config{Ports: []int{8080}, Distributor: &DistributorConfig{
		Backends: []BackendSpec{{Addr: "10.0.0.1:8080"}, {Addr: "10.0.0.1:8080"}},
	}}); err == nil {
		t.Fatal("duplicate backend addr must fail closed")
	}
}
