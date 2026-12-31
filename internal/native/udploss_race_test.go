package native

// udploss_race_test.go — F06 regression (audit 2026-12-16): the loss
// registry's per-session `last` field is written under sess.mu (udpCount,
// bindLossAnchor, touchSession) while LossSummaries/latestLossStats/
// evictOldestLocked/lossGC previously READ it unlocked. This test drives
// every one of those paths concurrently — the real wire surface for the
// producers and the in-package call surface for the summary readers — so
// the race detector catches any remaining unlocked access.

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestLossSessionConcurrentAccess(t *testing.T) {
	// F06: LossSummaries sorting read sess.last unlocked while udpCount
	// writes it under sess.mu — run the producers and the readers
	// concurrently under the race detector.
	port, srv, stop := serveOne(t, nil)
	defer stop()

	done := make(chan struct{})
	var wg sync.WaitGroup

	// 8 producer goroutines: each opens a TCP conn, announces a unique
	// session UUID, arms the loss anchor (INITPLOSS) and then hammers
	// PING/PLOSS for the window — registerSession, bindLossAnchor and
	// mergedLossStats run against the concurrent readers below.
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			uuid := fmt.Sprintf("%08d-2222-4333-8444-555555555555", g)
			c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
			if err != nil {
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(4 * time.Second))
			br := bufio.NewReader(c)
			write := func(line string) bool {
				_, err := c.Write([]byte(line))
				return err == nil
			}
			skip := func() bool { // drain one reply line
				_, err := br.ReadString('\n')
				return err == nil
			}
			if !write("HI "+uuid+"\n") || !skip() {
				return
			}
			if !write("INITPLOSS\n") || !skip() {
				return
			}
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
				}
				if i%2 == 0 {
					if !write("PING 1\n") || !skip() {
						return
					}
				} else if !write("PLOSS\n") || !skip() {
					return
				}
				time.Sleep(2 * time.Millisecond)
			}
		}(g)
	}

	// 2 reader goroutines hammer the summary surfaces (the F06 sort in
	// LossSummaries and the latest-loss scan).
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				_ = srv.LossSummaries(16)
				_, _, _ = srv.latestLossStatsForIP("127.0.0.1") // V49-N4: fallback is IP-filtered now
			}
		}()
	}

	// 2 writer goroutines race the exact udpCount write path (sess.last
	// updates under sess.mu) against the readers above.
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var seq int64
			for {
				select {
				case <-done:
					return
				default:
				}
				uuid := fmt.Sprintf("%08d-2222-4333-8444-555555555555", seq%8)
				srv.udpCount(fmt.Sprintf("%d", seq), uuid, "127.0.0.1")
				seq++
			}
		}()
	}

	// touchSession (legacy latest-by-IP fallback) races bindLossAnchor's
	// and udpCount's writes on the same 127.0.0.1 sessions.
	wg.Add(1)
	go func() {
		defer wg.Done()
		i := 0
		for {
			select {
			case <-done:
				return
			default:
			}
			srv.touchSession(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 40000 + i})
			i++
		}
	}()

	// run the concurrent producers/readers/writers for ~2 s wall clock
	time.Sleep(2 * time.Second)
	close(done)
	wg.Wait()
	// no panic above + a clean wg drain is the assertion; the race
	// detector (go test -race) does the rest.
}

// TestTuneUDPBuffers (V66 P0-6.3): the loss-socket queue deepening is
// best-effort, never fatal, and actually requests a larger queue when the
// OS allows it. On hosts that clamp rmem_max/wmem_max the kernel keeps its
// own bound — the test then only asserts the call path itself (no error,
// socket still usable), never a specific depth.
func TestTuneUDPBuffers(t *testing.T) {
	c, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := tuneUDPBuffers(c); err != nil {
		t.Fatalf("buffer tuning must be best-effort non-fatal, got: %v", err)
	}
	// V67 7.3 (effective-buffer readback): SO_RCVBUF/SO_SNDBUF are READ
	// BACK after the set — the kernel reports the EFFECTIVE values
	// (Linux doubles the requested SO_RCVBUF within the net.core limit
	// and CLAMPS to rmem_max/wmem_max when the request exceeds it). The
	// readback is recorded as the run's evidence; the assertion is the
	// honest floor: the effective buffer must be at least the system
	// default class (a clamp far below it would mean the tuning is
	// silently useless).
	rcv, snd := socketBuffers(t, c)
	t.Logf("effective buffers: rcv=%d snd=%d (requested %d; kernel may double or clamp)", rcv, snd, udpLossBufferSize)
	if rcv < 208*1024 || snd < 208*1024 {
		t.Fatalf("effective buffers far below the system default class (rcv=%d snd=%d — the tuning is silently useless)", rcv, snd)
	}
	// the socket must remain fully functional after tuning (round-trip)
	other, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	msg := []byte("LOSS 1.0 7 11111111-2222-3333-4444-555555555555 99")
	if _, err := other.WriteToUDP(msg, c.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 128)
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := c.Read(buf)
	if err != nil || n != len(msg) {
		t.Fatalf("socket unusable after tuning: n=%d err=%v", n, err)
	}
	// nil-tolerance: no panic on nil (defensive contract)
	if err := tuneUDPBuffers(nil); err != nil {
		t.Fatalf("nil conn must be a no-op, got %v", err)
	}
}

// socketBuffers reads back the EFFECTIVE SO_RCVBUF/SO_SNDBUF of a UDP
// socket (V67 7.3: verify-what-you-set evidence; Linux doubles the
// requested value and clamps to net.core.{r,w}mem_max — the readback is
// the truth, not the request).
func socketBuffers(t *testing.T, c *net.UDPConn) (rcv, snd int) {
	t.Helper()
	rc, err := c.SyscallConn()
	if err != nil {
		t.Fatalf("syscall conn: %v", err)
	}
	var rerr, werr error
	rc.Control(func(fd uintptr) {
		rcv, rerr = syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF)
		snd, werr = syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_SNDBUF)
	})
	if rerr != nil {
		t.Fatalf("getsockopt rcv: %v", rerr)
	}
	if werr != nil {
		t.Fatalf("getsockopt snd: %v", werr)
	}
	return rcv, snd
}
