#!/usr/bin/env python3
"""v47_ref_probe8.py — E6c: reference JWT-parse boundary for token 2."""
import sys, os, json, shutil, socket, subprocess, time, base64
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from v47_ref_probe2 import LiveConn
import uuid as uuid_mod

d = 'evidence/E1i-fullhello-130/hello-capture'
tok = json.loads(open(os.path.join(d, os.listdir(d)[0])).readline())['jwt']

outdir = os.path.abspath('evidence/E6c-ref-jwtboundary')
os.makedirs(outdir, exist_ok=True)
run_dir = os.path.join(outdir, 'boundary-run')
if os.path.exists(run_dir):
    shutil.rmtree(run_dir)
os.makedirs(run_dir)
shutil.copy2('bin/native-wrapper.sh',
            run_dir + '/OoklaServer')
os.chmod(run_dir + '/OoklaServer', 0o755)
port = 8080
open(run_dir + '/OoklaServer.properties', 'w').write(
    f"OoklaServer.tcpPorts = {port}\n"
    f"OoklaServer.udpPorts = {port}\n"
    "OoklaServer.openFirewall = false\n"
    "OoklaServer.maxConnections = 100\n"
    "OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id\n"
    "OoklaServer.enableAutoUpdate = false\n")
log = open(run_dir + '/daemon.log', 'w')
proc = subprocess.Popen([os.path.join(run_dir, 'OoklaServer')], cwd=run_dir,
                         stdout=log, stderr=subprocess.STDOUT)
for _ in range(60):
    try:
        s = socket.create_connection(('127.0.0.1', port), timeout=0.5)
        s.close()
        break
    except OSError:
        time.sleep(0.4)
print('[ref] up on', port)
# warm the daemon with a plain connection (dodge the cold-start stall)
c = LiveConn(port)
c.send('warmup', b"PING 1\n", timeout=25.0)
c.close()
print('[warmup]', c.steps[0].get('reply_repr', ''))

def b64url(raw: bytes) -> str:
    return base64.urlsafe_b64encode(raw).decode().rstrip('=')

real_hdr, real_payload, real_sig = tok.split('.')
# candidate shapes
shapes = {
    'S1_aaa.bbb.ccc': 'aaa.bbb.ccc',
    'S2_a.b.c': 'a.b.c',
    'S3_hdrjson_emptymid': b64url(b'{"alg":"RS256","typ":"JWT"}') + '..' + b64url(b'x'),
    'S4_hdrjson_badmid': b64url(b'{"alg":"RS256","typ":"JWT"}') + '.' + b64url(b'notjson') + '.' + b64url(b'x'),
    'S5_hdrjson_okmid_nosig': b64url(b'{"alg":"RS256","typ":"JWT"}') + '.' + b64url(b'{"aud":"ookla-server"}') + '.',
    'S6_real_mutated_sig': real_hdr + '.' + real_payload + '.' + b64url(b'zzzzzz'),
    'S7_real_minus1': tok[:-1],
    'S8_real': tok,
}

res = {}
for name, candidate in shapes.items():
    su = str(uuid_mod.uuid4())
    c = LiveConn(port)
    c.send(name, f"HI {su.upper()} {candidate}\n".encode(), timeout=12.0)
    c.send('PING_after', b"PING 1\n", timeout=12.0)
    c.close()
    res[name] = c.steps

time.sleep(0.5)
proc.terminate()
try:
    proc.wait(timeout=6)
except subprocess.TimeoutExpired:
    proc.kill()
log.close()
time.sleep(1)
subprocess.run(['pkill', '-9', '-f', 'OoklaServer'])
json.dump({'cases': res}, open(outdir + '/boundary-probe.json', 'w'), indent=1)
for n, steps in res.items():
    print('=' * 6, n)
    for s in steps:
        print(f"  {s['step']:<24} {s.get('status',''):<7} {s.get('reply_repr','')[:48]}")
