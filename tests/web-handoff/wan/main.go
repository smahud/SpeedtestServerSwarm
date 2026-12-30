// Command wan is a user-space stand-in for the internet between the lab
// namespaces. LAB ONLY.
//
// Every node has one access port: a rate limit and a drop-tail queue per
// direction. Between any two nodes there is a fixed delay. The emulator also
// counts bytes per (source, destination, protocol), which is the independent
// proof that no payload crosses a second node.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type port struct {
	name     string
	fd       int
	up, down *link
	out      chan packet
}

type packet struct {
	at time.Time
	b  []byte
}

// link is one direction of one access port.
type link struct {
	mu      sync.Mutex
	next    time.Time
	bytesPS float64 // 0 = unlimited
	queue   time.Duration
}

// admit returns when the packet has left the port, or false if the queue is
// full.
func (l *link) admit(n int, now time.Time) (time.Time, bool) {
	if l.bytesPS <= 0 {
		return now, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.next.Before(now) {
		l.next = now
	}
	if l.next.Sub(now) > l.queue {
		return now, false
	}
	l.next = l.next.Add(time.Duration(float64(n) / l.bytesPS * 1e9))
	return l.next, true
}

func main() {
	spec := flag.String("ports", "", "namespace=ip=mbps,... (0 = unlimited)")
	rtt := flag.Duration("rtt", 60*time.Millisecond, "round-trip time between any two nodes")
	queue := flag.Duration("queue", 60*time.Millisecond, "queue length of every port")
	stats := flag.String("stats", "", "write byte counters here on exit")
	flag.Parse()

	byIP := map[netip.Addr]*port{}
	for _, s := range strings.Split(*spec, ",") {
		f := strings.Split(s, "=")
		mbps, err := strconv.ParseFloat(f[2], 64)
		if err != nil {
			log.Fatal(err)
		}
		p := &port{name: f[0], fd: openTun(f[0]), out: make(chan packet, 1<<16),
			up: &link{bytesPS: mbps * 1e6 / 8, queue: *queue}, down: &link{bytesPS: mbps * 1e6 / 8, queue: *queue}}
		byIP[netip.MustParseAddr(f[1])] = p
	}
	var drops atomic.Uint64
	var flows sync.Map // "src>dst/proto" -> *atomic.Uint64
	for _, p := range byIP {
		go func() { // delay line towards p
			for k := range p.out {
				if d := time.Until(k.at); d > 50*time.Microsecond {
					time.Sleep(d)
				}
				syscall.Write(p.fd, k.b)
			}
		}()
		go func() { // packets from p
			buf := make([]byte, 65536)
			for {
				n, err := syscall.Read(p.fd, buf)
				if err == syscall.EINTR || err == syscall.EAGAIN {
					continue
				}
				if err != nil {
					log.Fatal(err)
				}
				if n < 20 || buf[0]>>4 != 4 {
					continue
				}
				dst := byIP[netip.AddrFrom4([4]byte(buf[16:20]))]
				if dst == nil {
					continue
				}
				t, ok := p.up.admit(n, time.Now())
				if ok {
					t, ok = dst.down.admit(n, t)
				}
				if !ok {
					drops.Add(1)
					continue
				}
				proto := map[byte]string{6: "tcp", 17: "udp", 1: "icmp"}[buf[9]]
				v, _ := flows.LoadOrStore(p.name+">"+dst.name+"/"+proto, new(atomic.Uint64))
				v.(*atomic.Uint64).Add(uint64(n))
				select {
				case dst.out <- packet{t.Add(*rtt / 2), append([]byte(nil), buf[:n]...)}:
				default:
					drops.Add(1)
				}
			}
		}()
	}
	log.Printf("wan up: rtt=%v queue=%v ports=%s", *rtt, *queue, *spec)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	m := map[string]uint64{"drops": drops.Load()}
	flows.Range(func(k, v any) bool { m[k.(string)] = v.(*atomic.Uint64).Load(); return true })
	b, _ := json.MarshalIndent(m, "", " ")
	if err := os.WriteFile(*stats, append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

// openTun attaches to tun0 inside a named network namespace.
func openTun(ns string) int {
	const (
		sysSetns  = 308 // linux/amd64
		newNet    = 0x40000000
		tunSetIff = 0x400454ca
		tunNoPI   = 0x0001 | 0x1000
	)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	home, err := os.Open("/proc/self/task/" + strconv.Itoa(syscall.Gettid()) + "/ns/net")
	if err != nil {
		log.Fatal(err)
	}
	defer home.Close()
	f, err := os.Open("/var/run/netns/" + ns)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if _, _, e := syscall.RawSyscall(sysSetns, f.Fd(), newNet, 0); e != 0 {
		log.Fatal("setns: ", e)
	}
	fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR, 0)
	if err != nil {
		log.Fatal(err)
	}
	var req struct {
		name  [16]byte
		flags uint16
		_     [22]byte
	}
	copy(req.name[:], "tun0")
	req.flags = tunNoPI
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tunSetIff, uintptr(unsafe.Pointer(&req))); e != 0 {
		log.Fatal("TUNSETIFF: ", e)
	}
	if _, _, e := syscall.RawSyscall(sysSetns, home.Fd(), newNet, 0); e != 0 {
		log.Fatal("setns back: ", e)
	}
	return fd
}
