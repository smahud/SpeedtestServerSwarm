import json,collections,sys,glob
R=sys.argv[1]
d=json.load(open(R+'/session.json'))
names={'127.0.1.1':'VPS-1','127.0.1.10':'VPS-0','127.0.1.2':'VPS-2','203.0.113.1':'VPS-1','203.0.113.10':'VPS-0','203.0.113.2':'VPS-2'}
print('RUN',R.split('/')[-1],'| Chromium',d['browser'],'| select',d['mode'],'| elapsed',d['elapsed'])
c=collections.Counter(); hop=collections.Counter()
for r in d['req'].values():
    for h in r['hops']:
        p=h['u'].split('8080')[1].split('?')[0]
        c[(p,h['m'],h.get('status'),names.get(h.get('ip'),h.get('ip')),h.get('proto'),'→307' if h.get('redirected') else ('done' if r.get('done') else r.get('fail')))]+=1
for k,v in sorted(c.items(),key=str):
    if k[0] in('/download','/upload'): print('  %4d'%v,k)
tot=collections.defaultdict(lambda: collections.Counter())
for n in ('vps1','vps0','vps2'):
    for l in open(f'{R}/{n}.jsonl'):
        e=json.loads(l)
        if e['event'] in('dl_done','dl_interrupted','ul_done','ul_interrupted','handoff'):
            tot[n][e['event']+('_'+e['dir'] if e['event']=='handoff' else '')]+= (1 if e['event']=='handoff' and e['dir']=='dl' else e['bytes'])
            if e['event']=='handoff' and e['dir']=='ul': tot[n]['n_handoff_ul']+=1
            tot[n]['uuid:'+e['uuid']]+=1
res=None
for l in open(R+'/www.log'):
    r=json.loads(l)
    if 'results.php' in r['u'] and r['blen']>100: res=json.loads(r['body']); code=r['code']
for n in ('vps1','vps0','vps2'):
    t=tot[n]; print('  %-5s DL=%8.1f MB (intr %6.1f)  UL=%8.1f MB (intr %6.1f)  handoff dl=%d ul=%d (ul body seen by target %.1f MB) uuids=%d'%(n,t['dl_done']/1e6,t['dl_interrupted']/1e6,t['ul_done']/1e6,t['ul_interrupted']/1e6,t['handoff_dl'],t['n_handoff_ul'],t['handoff_ul']/1e6,sum(1 for k in t if k.startswith('uuid:'))))
if res:
    dl=res['servers']['download']; ul=res['servers']['upload']
    print('  CLIENT RESULT: serverid=%s selection=%s dl=%.1f Mbps ul=%.1f Mbps method=%s | dl servers %s | ul servers %s | save→HTTP %s'%(res['serverid'],res['serverSelectionMethod'],res['download']*1e-3,res['upload']*1e-3,res.get('uploadMeasurementMethod'),[(x['id'],round(x['bytes']/1e6,1)) for x in dl],[(x['id'],round(x['bytes']/1e6,1)) for x in ul],code))
    nd=sum(tot[n]['dl_done']+tot[n]['dl_interrupted'] for n in tot); nu=sum(tot[n]['ul_done']+tot[n]['ul_interrupted'] for n in tot)
    cd=sum(x['bytes'] for x in dl); cu=sum(x['bytes'] for x in ul)
    print('  RECONCILE: DL nodes/client = %.1f%%  UL nodes/client = %.1f%%'%(100*nd/cd if cd else 0,100*nu/cu if cu else 0))
    print('  same guid in result & nodes:', all(('uuid:'+res['guid']) in tot[n] for n in tot if any(k.startswith('uuid:') for k in tot[n])))
else: print('  NO RESULT PAYLOAD (session did not finish)')
ce=[x for x in d['console'] if not any(s in x for s in('Geolocation','503','AxiosError'))]
print('  console:',len(ce),ce[:4])

import os
if os.path.exists(R+'/wan.json'):
    w=json.load(open(R+'/wan.json')); nm={'cl':'client','n1':'VPS-1','n0':'VPS-0','n2':'VPS-2'}
    print('  NIC/WAN matrix (MB):', {('%s→%s'%(nm[k.split('/')[0].split('>')[0]],nm[k.split('/')[0].split('>')[1]])+'/'+k.split('/')[1]):round(v/1e6,2) for k,v in w.items() if '>' in k})
