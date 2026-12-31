#!/usr/bin/env python3
# transparent TCP+UDP relay 127.0.0.1:8080 -> 127.0.0.2:8080 with packet logging
import socket, threading, time, sys, select

LOG = open('/tmp/v66lab/local-lab/relay.log', 'a', buffering=1)
def log(*a):
    print(time.strftime('%H:%M:%S', time.gmtime()), *a, file=LOG)

def tcp_pipe(src, dst, tag):
    try:
        while True:
            d = src.recv(65536)
            if not d: break
            log(tag, 'len', len(d))
            dst.sendall(d)
    except Exception as e:
        log(tag, 'err', e)
    finally:
        try: src.close(); dst.close()
        except: pass

def tcp_relay(c, addr):
    log('TCP-OPEN from', addr)
    s = socket.socket(); s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    s.connect(('127.0.0.2', 8080))
    threading.Thread(target=tcp_pipe, args=(c, s, 'TCP-C2S'), daemon=True).start()
    threading.Thread(target=tcp_pipe, args=(s, c, 'TCP-S2C'), daemon=True).start()

def handle_udp(d, addr):
    # forward to backend, remember the client flow; relay the reply back
    line = d.decode('utf-8', 'replace').strip()
    fields = line.split()
    if len(fields) >= 4 and fields[0] == 'LOSS':
        log('UDP C2S LOSS seq', fields[2], 'echo_req', len(fields) == 5)
    elif fields and fields[0] == 'RECV':
        log('UDP S2C->client RECV seq', fields[1] if len(fields) > 1 else '?')
    # send to backend
    b = SOCKS.get(addr)
    if b is None:
        nb = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        nb.connect(('127.0.0.2', 8080))
        SOCKS[addr] = nb
        b = nb
    b.send(d)

def udp_relay_reply(addr, sock):
    try:
        while True:
            d, _ = sock.recvfrom(65536)
            fields = d.decode('utf-8', 'replace').strip().split()
            log('UDP S2C RECV seq', fields[1] if len(fields) > 1 else '?')
            USOCK.sendto(d, addr)
    except Exception as e:
        log('udp reply err', e)

USOCK = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
USOCK.bind(('127.0.0.1', 8080))
SOCKS = {}
def udp_loop():
    while True:
        d, addr = USOCK.recvfrom(65536)
        handle_udp(d, addr)
        if addr not in RTHREADS:
            t = threading.Thread(target=udp_relay_reply, args=(addr, SOCKS[addr]), daemon=True)
            t.start(); RTHREADS[addr] = t

RTHREADS = {}
L = socket.socket()
L.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
L.bind(('127.0.0.1', 8080)); L.listen(512)
threading.Thread(target=udp_loop, daemon=True).start()
while True:
    c, a = L.accept()
    threading.Thread(target=tcp_relay, args=(c, a), daemon=True).start()
