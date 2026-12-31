// wan: LAB ONLY user-space "internet" between four isolated namespaces.
// Per-node access port: rate (Mbps, each direction) + drop-tail queue; fixed one-way delay.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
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
	name       string
	ip         [4]byte
	fd         int
	mbps       float64
	up, down   *link
	pairs      map[string]*uint64
}

type pkt struct {
	at time.Time
	b  []byte
}

// link = one direction of one node's access port
type link struct {
	mu   sync.Mutex
	next time.Time
	rate float64 // bytes/s
	q    time.Duration
}

func (l *link) admit(n int, now time.Time) (time.Time, bool) {
	if l.rate <= 0 {
		return now, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.next.Before(now) {
		l.next = now
	}
	if l.next.Sub(now) > l.q {
		return now, false
	}
	l.next = l.next.Add(time.Duration(float64(n) / l.rate * 1e9))
	return l.next, true
}

type ifreq struct {
	name  [16]byte
	flags uint16
	_     [22]byte
}

func openTun(ns string) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cur, _ := os.Open("/proc/self/task/" + strconv.Itoa(syscall.Gettid()) + "/ns/net")
	f, err := os.Open("/var/run/netns/" + ns)
	if err != nil {
		log.Fatal(err)
	}
	if _, _, e := syscall.RawSyscall(308, f.Fd(), 0x40000000, 0); e != 0 {
		log.Fatal("setns ", e)
	}
	fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR, 0)
	if err != nil {
		log.Fatal(err)
	}
	var r ifreq
	copy(r.name[:], "tun0")
	r.flags = 0x0001 | 0x1000 // IFF_TUN|IFF_NO_PI
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), 0x400454ca, uintptr(unsafe.Pointer(&r))); e != 0 {
		log.Fatal("TUNSETIFF ", e)
	}
	syscall.RawSyscall(308, cur.Fd(), 0x40000000, 0)
	return fd
}

func main() {
	spec := flag.String("ports", "cl=198.51.100.2=0,n1=203.0.113.1=100,n0=203.0.113.10=100,n2=203.0.113.2=100", "ns=ip=mbps")
	rtt := flag.Duration("rtt", 60*time.Millisecond, "")
	q := flag.Duration("q", 60*time.Millisecond, "queue")
	out := flag.String("stats", "", "")
	flag.Parse()
	var ports []*port
	byIP := map[[4]byte]*port{}
	var drops [2]uint64
	flows := sync.Map{} // "src>dst/proto" -> *uint64 bytes
	for _, s := range strings.Split(*spec, ",") {
		f := strings.Split(s, "=")
		p := &port{name: f[0]}
		var a, b, c, d byte
		fmt.Sscanf(f[1], "%d.%d.%d.%d", &a, &b, &c, &d)
		p.ip = [4]byte{a, b, c, d}
		p.mbps, _ = strconv.ParseFloat(f[2], 64)
		p.up = &link{rate: p.mbps * 1e6 / 8, q: *q}
		p.down = &link{rate: p.mbps * 1e6 / 8, q: *q}
		p.fd = openTun(p.name)
		ports = append(ports, p)
		byIP[p.ip] = p
	}
	for _, p := range ports {
		ch := make(chan pkt, 1<<16)
		p := p
		// writer: ordered delay line towards p
		go func() {
			for k := range ch {
				if d := time.Until(k.at); d > 50*time.Microsecond {
					time.Sleep(d)
				}
				syscall.Write(p.fd, k.b)
			}
		}()
		p.pairs = nil
		chans.Store(p, ch)
	}
	for _, p := range ports {
		p := p
		go func() {
			buf := make([]byte, 65536)
			for {
				n, err := syscall.Read(p.fd, buf)
				if err != nil {
					if err == syscall.EINTR || err == syscall.EAGAIN {
						continue
					}
					log.Fatal(err)
				}
				if n < 20 || buf[0]>>4 != 4 {
					continue
				}
				dst := byIP[[4]byte{buf[16], buf[17], buf[18], buf[19]}]
				if dst == nil {
					continue
				}
				now := time.Now()
				t, ok := p.up.admit(n, now)
				if !ok {
					atomic.AddUint64(&drops[0], 1)
					continue
				}
				t2, ok := dst.down.admit(n, t)
				if !ok {
					atomic.AddUint64(&drops[1], 1)
					continue
				}
				key := p.name + ">" + dst.name + "/" + map[byte]string{6: "tcp", 17: "udp", 1: "icmp"}[buf[9]]
				v, _ := flows.LoadOrStore(key, new(uint64))
				atomic.AddUint64(v.(*uint64), uint64(n))
				ch, _ := chans.Load(dst)
				b := append([]byte(nil), buf[:n]...)
				select {
				case ch.(chan pkt) <- pkt{t2.Add(*rtt / 2), b}:
				default:
					atomic.AddUint64(&drops[1], 1)
				}
			}
		}()
	}
	log.Printf("wan up rtt=%v ports=%s", *rtt, *spec)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	m := map[string]uint64{"drop_up": drops[0], "drop_down": drops[1]}
	flows.Range(func(k, v any) bool { m[k.(string)] = *(v.(*uint64)); return true })
	b, _ := json.MarshalIndent(m, "", " ")
	if *out != "" {
		os.WriteFile(*out, b, 0644)
	}
}

var chans sync.Map
