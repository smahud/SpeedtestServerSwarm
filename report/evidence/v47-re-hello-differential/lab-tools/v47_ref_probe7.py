#!/usr/bin/env python3
"""v47_ref_probe7.py — E6b: reference HI edge forms (parity closure)."""
import sys, os, json, shutil, socket, subprocess, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from v47_ref_probe2 import LiveConn
import uuid as uuid_mod

d = 'evidence/E1i-fullhello-130/hello-capture'
tok = json.loads(open(os.path.join(d, os.listdir(d)[0])).readline())['jwt']
open('evidence/jwt-fresh.txt', 'w').write(tok)

outdir = os.path.abspath('evidence/E6b-ref-edge')
os.makedirs(outdir, exist_ok=True)
run_dir = os.path.join(outdir, 'edge-run')
if os.path.exists(run_dir):
    shutil.rmtree(run_dir)
os.makedirs(run_dir)
shutil.copy2('/home/z/my-project/work/SpeedtestServer/OoklaServer-linux-x86_64',
            run_dir + '/OoklaServer')
os.chmod(run_dir + '/OoklaServer', 0o755)
port = 18090
open(run_dir + '/OoklaServer.properties', 'w').write(
    f"OoklaServer.tcpPorts = {port}\n"
    f"OoklaServer.udpPorts = {port}\n"
    "OoklaServer.openFirewall = false\n"
    "OoklaServer.maxConnections = 100\n"
    "OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id\n"
    "OoklaServer.enableAutoUpdate = false\n")
log = open(run_dir + '/daemon.log', 'w')
proc = subprocess.Popen([run_dir + '/OoklaServer'], cwd=run_dir,
                         stdout=log, stderr=subprocess.STDOUT)
for _ in range(40):
    try:
        s = socket.create_connection(('127.0.0.1', port), timeout=0.5)
        s.close()
        break
    except OSError:
        time.sleep(0.4)
print('[ref] up on', port)

res = {}


def edge(name, hi, follow=b"INITPLOSS\n"):
    c = LiveConn(port)
    c.send(name, hi.encode(), timeout=8.0)
    if follow:
        c.send('INITPLOSS_after', follow, timeout=8.0)
    c.close()
    res[name] = c.steps


su = str(uuid_mod.uuid4())
edge('HI_notauuid_jwt', f"HI notauuid {tok}")
edge('HI_uuid_jwt_extra', f"HI {su.upper()} {tok} extra")
edge('HI_uuid_tinyshape', f"HI {su.upper()} a.b.c")
edge('HI_uuid_lower_jwt', f"HI {su} {tok}")
edge('HI_uuid_jwt_garbage4', f"HI {su.upper()} garbage extra")

time.sleep(0.5)
proc.terminate()
try:
    proc.wait(timeout=6)
except subprocess.TimeoutExpired:
    proc.kill()
log.close()
time.sleep(1)
subprocess.run(['pkill', '-9', '-f', 'OoklaServer'])
json.dump({'cases': res}, open(outdir + '/edge-probe.json', 'w'), indent=1)
for n, steps in res.items():
    print('=' * 6, n)
    for s in steps:
        print(f"  {s['step']:<22} {s.get('status',''):<7} {s.get('reply_repr','')[:56]}")
