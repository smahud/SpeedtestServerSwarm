package wgtunnel

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"
)

// tunnelRPC is the coordination protocol INSIDE the WireGuard tunnel. It
// mirrors the public surface byte-for-byte: every request is the SAME JSON
// body the agent already signs, sent to the SAME handler paths
// (/swarm/v1/gossip, /swarm/v1/heartbeat, /swarm/v1/sync, ...) with the
// same HTTP method — only the transport changes (encrypted WireGuard
// datagrams instead of TLS). The server side serves the daemon's EXISTING
// http.Handler (no duplicated logic), with the peer's tunnel IP as the
// request remote address so per-IP limiters keep working unchanged.
//
// Wire framing (one logical message, chunked to the in-tunnel MTU):
//
//	chunk:   [u16 ver=1][u16 flags req|resp][u32 msgID][u16 seq][u16 chunks][u16 len][u16 pad][payload...]
//	message (reassembled): [u16 status][u16 methodLen][method][u32 pathLen][path][u32 bodyLen][body]
//
// Request status is 0; responses carry the HTTP status code. Message IDs
// are unique per call; responses match by (msgID, peer tunnel IP).
type tunnelRPC struct {
	tun    *virtualTUN
	router *tunnelRouter

	nextID  atomic.Uint32
	mu      sync.Mutex
	pending map[uint32]chan rpcReply
	assem   map[asmKey]*asmBuf

	handler  http.Handler
	onActive func(peerIP net.IP) // keepalive/activity hook (peer manager)

	maxMsg      int
	maxAssem    int
	callTimeout time.Duration
	dropped     atomic.Int64
	served      atomic.Int64
}

type rpcReply struct {
	status int
	body   []byte
	err    error
}

type asmKey struct {
	peer [4]byte
	id   uint32
}

type asmBuf struct {
	chunks   [][]byte
	got      map[int]bool
	total    int
	payloads int
	lastAt   time.Time
}

const (
	rpcVer      = 1
	rpcFlagReq  = 1
	rpcFlagResp = 2
	rpcChunkHdr = 18
	// rpcChunkPayload leaves room for IPv4(20)+UDP(8)+chunk header.
	rpcChunkPayload = tunnelMTU - 20 - 8 - rpcChunkHdr
	rpcMaxMsg       = 1 << 19 // 512 KiB: signed snapshots of large fleets fit
	rpcMaxAssem     = 256     // concurrent reassembly buffers
	rpcMaxChunks    = 512     // per message (512 * 1374B > rpcMaxMsg)
	rpcCallWait     = 12 * time.Second
	rpcAssemTTL     = 30 * time.Second
)

// SetHandler installs (or replaces) the http.Handler the tunnel serves —
// the daemon's control-surface mux. Deferred wiring: the subsystem starts
// BEFORE the mux exists in some roles (a request that arrives first
// answers 503 honestly).
func (r *tunnelRPC) SetHandler(h http.Handler) {
	r.mu.Lock()
	r.handler = h
	r.mu.Unlock()
}

func newTunnelRPC(tun *virtualTUN, router *tunnelRouter, handler http.Handler, onActive func(net.IP)) *tunnelRPC {
	r := &tunnelRPC{
		tun:         tun,
		router:      router,
		pending:     map[uint32]chan rpcReply{},
		assem:       map[asmKey]*asmBuf{},
		handler:     handler,
		onActive:    onActive,
		maxMsg:      rpcMaxMsg,
		maxAssem:    rpcMaxAssem,
		callTimeout: rpcCallWait,
	}
	router.attach(r)
	return r
}

// Call performs one request/response exchange with the peer at peerIP:
// method+path+body in, status+body out. The transport is the encrypted
// WireGuard tunnel; the FIRST call to a peer whose session is not yet
// established triggers the on-demand handshake (typically one extra RTT).
func (r *tunnelRPC) Call(ctx context.Context, peerIP net.IP, method, path string, body []byte) (int, []byte, error) {
	dst := peerIP.To4()
	if dst == nil {
		return 0, nil, errors.New("wgtunnel: rpc: bad peer tunnel IP")
	}
	if method == "" {
		method = http.MethodPost
	}
	if len(path) > 4096 || len(body) > r.maxMsg || len(method) > 16 {
		return 0, nil, errors.New("wgtunnel: rpc: request out of bounds")
	}
	id := (r.nextID.Add(1) ^ uint32(time.Now().UnixNano())) | 1

	msg := make([]byte, 0, 2+2+len(method)+4+len(path)+4+len(body))
	var hdr [12]byte
	binary.BigEndian.PutUint16(hdr[0:2], 0) // status 0 = request
	binary.BigEndian.PutUint16(hdr[2:4], uint16(len(method)))
	binary.BigEndian.PutUint32(hdr[4:8], uint32(len(path)))
	binary.BigEndian.PutUint32(hdr[8:12], uint32(len(body)))
	msg = append(msg, hdr[:]...)
	msg = append(msg, method...)
	msg = append(msg, path...)
	msg = append(msg, body...)

	nchunks := (len(msg) + rpcChunkPayload - 1) / rpcChunkPayload
	if nchunks == 0 {
		nchunks = 1
	}
	if nchunks > rpcMaxChunks {
		return 0, nil, errors.New("wgtunnel: rpc: message needs too many chunks")
	}

	ch := make(chan rpcReply, 1)
	r.mu.Lock()
	r.pending[id] = ch
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.pending, id)
		r.mu.Unlock()
	}()

	srcPort := 30000 + int(id%20000)
	for i := 0; i < nchunks; i++ {
		lo := i * rpcChunkPayload
		hi := lo + rpcChunkPayload
		if hi > len(msg) {
			hi = len(msg)
		}
		if err := r.router.send(r.tun, dst, srcPort, r.encodeChunk(rpcFlagReq, id, i, nchunks, msg[lo:hi])); err != nil {
			return 0, nil, err
		}
	}

	select {
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	case <-time.After(r.callTimeout):
		return 0, nil, fmt.Errorf("wgtunnel: rpc: timeout %s %s%s", method, dst, path)
	case rep := <-ch:
		if rep.err != nil {
			return 0, nil, rep.err
		}
		return rep.status, rep.body, nil
	}
}

func (r *tunnelRPC) encodeChunk(flags uint16, id uint32, seq, total int, payload []byte) []byte {
	out := make([]byte, 0, rpcChunkHdr+len(payload))
	var h [rpcChunkHdr]byte
	binary.BigEndian.PutUint16(h[0:2], rpcVer)
	binary.BigEndian.PutUint16(h[2:4], flags)
	binary.BigEndian.PutUint32(h[4:8], id)
	binary.BigEndian.PutUint16(h[8:10], uint16(seq))
	binary.BigEndian.PutUint16(h[10:12], uint16(total))
	binary.BigEndian.PutUint16(h[12:14], uint16(len(payload)))
	binary.BigEndian.PutUint16(h[14:16], 0)
	binary.BigEndian.PutUint16(h[16:18], 0)
	out = append(out, h[:]...)
	return append(out, payload...)
}

// inboundChunk consumes one transport chunk from the router.
func (r *tunnelRPC) inboundChunk(srcIP net.IP, srcPort int, chunk []byte) {
	if len(chunk) < rpcChunkHdr {
		r.dropped.Add(1)
		return
	}
	ver := binary.BigEndian.Uint16(chunk[0:2])
	flags := binary.BigEndian.Uint16(chunk[2:4])
	id := binary.BigEndian.Uint32(chunk[4:8])
	seq := int(binary.BigEndian.Uint16(chunk[8:10]))
	total := int(binary.BigEndian.Uint16(chunk[10:12]))
	plen := int(binary.BigEndian.Uint16(chunk[12:14]))
	if ver != rpcVer || total == 0 || total > rpcMaxChunks || seq >= total || plen != len(chunk)-rpcChunkHdr || id == 0 {
		r.dropped.Add(1)
		return
	}
	src4 := srcIP.To4()
	if src4 == nil {
		r.dropped.Add(1)
		return
	}
	var pk asmKey
	copy(pk.peer[:], src4)
	pk.id = id

	if flags&rpcFlagResp != 0 {
		r.reassemble(pk, seq, total, chunk[rpcChunkHdr:], func(msg []byte) {
			r.mu.Lock()
			ch, ok := r.pending[id]
			r.mu.Unlock()
			if !ok {
				r.dropped.Add(1)
				return
			}
			if len(msg) < 2 {
				ch <- rpcReply{err: errors.New("wgtunnel: rpc: short response")}
				return
			}
			status := int(binary.BigEndian.Uint16(msg[0:2]))
			ch <- rpcReply{status: status, body: msg[2:]}
		})
		return
	}
	r.reassemble(pk, seq, total, chunk[rpcChunkHdr:], func(msg []byte) {
		r.served.Add(1)
		go r.serveRequest(src4, id, msg)
	})
}

// reassemble buffers chunks by (peer, id) and invokes done exactly once per
// completed message. Bounded: concurrent buffers, per-message size, TTL
// eviction — a stalled or hostile peer cannot pin memory.
func (r *tunnelRPC) reassemble(key asmKey, seq, total int, payload []byte, done func([]byte)) {
	r.mu.Lock()
	buf, ok := r.assem[key]
	if !ok {
		if len(r.assem) >= r.maxAssem {
			for k, b := range r.assem {
				if time.Since(b.lastAt) > rpcAssemTTL {
					delete(r.assem, k)
				}
			}
			if len(r.assem) >= r.maxAssem {
				r.mu.Unlock()
				r.dropped.Add(1)
				return
			}
		}
		buf = &asmBuf{chunks: make([][]byte, total), got: map[int]bool{}, total: total}
		r.assem[key] = buf
	}
	buf.lastAt = time.Now()
	if !buf.got[seq] {
		buf.got[seq] = true
		cp := append([]byte(nil), payload...)
		buf.chunks[seq] = cp
		buf.payloads += len(cp)
	}
	complete := len(buf.got) == buf.total
	oversize := buf.payloads > r.maxMsg
	if complete || oversize {
		delete(r.assem, key)
	}
	r.mu.Unlock()

	if oversize || !complete {
		if oversize {
			r.dropped.Add(1)
		}
		return
	}
	msg := make([]byte, 0, buf.payloads)
	for i := 0; i < buf.total; i++ {
		msg = append(msg, buf.chunks[i]...)
	}
	done(msg)
}

// serveRequest handles one reassembled request message: build the SAME
// http.Request the public surface would see (same method, same path, the
// peer's tunnel IP as remote address), serve it through the daemon's
// existing handler, and ship the recorded response back.
func (r *tunnelRPC) serveRequest(src4 []byte, id uint32, msg []byte) {
	if len(msg) < 12 {
		r.respond(src4, id, http.StatusBadRequest, nil)
		return
	}
	methodLen := int(binary.BigEndian.Uint16(msg[2:4]))
	pathLen := int(binary.BigEndian.Uint32(msg[4:8]))
	bodyLen := int(binary.BigEndian.Uint32(msg[8:12]))
	if 12+methodLen+pathLen+bodyLen != len(msg) || methodLen == 0 || methodLen > 16 || pathLen == 0 || pathLen > 4096 {
		r.respond(src4, id, http.StatusBadRequest, nil)
		return
	}
	method := string(msg[12 : 12+methodLen])
	path := string(msg[12+methodLen : 12+methodLen+pathLen])
	body := msg[12+methodLen+pathLen:]

	remote := &net.UDPAddr{IP: append([]byte(nil), src4...), Port: tunnelCoordPort}
	req, err := http.NewRequest(method, "http://tunnel"+path, bytes.NewReader(body))
	if err != nil {
		r.respond(src4, id, http.StatusBadRequest, nil)
		return
	}
	req.RemoteAddr = remote.String()
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	r.mu.Lock()
	handler := r.handler
	r.mu.Unlock()
	if handler == nil {
		r.respond(src4, id, http.StatusServiceUnavailable, nil)
		return
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Body.Len() > r.maxMsg {
		r.respond(src4, id, http.StatusBadGateway, nil)
		return
	}
	r.respond(src4, id, rec.Code, rec.Body.Bytes())
}

// respond sends the response message (chunked) back to the requester.
func (r *tunnelRPC) respond(src4 []byte, id uint32, status int, body []byte) {
	msg := make([]byte, 0, 2+len(body))
	var h [2]byte
	binary.BigEndian.PutUint16(h[0:2], uint16(status))
	msg = append(msg, h[:]...)
	msg = append(msg, body...)

	dst := append([]byte(nil), src4...)
	nchunks := (len(msg) + rpcChunkPayload - 1) / rpcChunkPayload
	if nchunks == 0 {
		nchunks = 1
	}
	if nchunks > rpcMaxChunks {
		r.dropped.Add(1)
		return
	}
	srcPort := 30000 + int(id%20000)
	for i := 0; i < nchunks; i++ {
		lo := i * rpcChunkPayload
		hi := lo + rpcChunkPayload
		if hi > len(msg) {
			hi = len(msg)
		}
		_ = r.router.send(r.tun, dst, srcPort, r.encodeChunk(rpcFlagResp, id, i, nchunks, msg[lo:hi]))
	}
}

// markActive reports coordination activity for a peer (drives adaptive
// keepalive — active paths stay NAT-warm, idle paths emit nothing).
func (r *tunnelRPC) markActive(peerIP net.IP) {
	if r.onActive != nil {
		r.onActive(peerIP)
	}
}

// stats returns RPC counters (observability).
func (r *tunnelRPC) stats() (dropped, served int64) { return r.dropped.Load(), r.served.Load() }
