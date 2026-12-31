#!/bin/bash
# Run the PROJECT'S OWN evaluator (unmodified, built from HEAD) on a lab run.
# Only change to metrics: lab-only event name "handoff" -> "http_req" (known control event), bytes field dropped.
R=/home/claude/lab/runs/$1; J=$R/judge; mkdir -p $J
python3 - "$R" "$J" <<'P'
import json,sys
R,J=sys.argv[1:]
for n in ('vps0','vps1','vps2'):
    with open(f'{J}/{n}.jsonl','w') as o:
        for l in open(f'{R}/{n}.jsonl'):
            e=json.loads(l)
            if e['event']=='handoff': e={'event':'http_req','uuid':e['uuid'],'dir':e['dir'],'ts':e['ts']}
            o.write(json.dumps(e)+'\n')
res=None
for l in open(R+'/www.log'):
    r=json.loads(l)
    if 'results.php' in r['u'] and r['blen']>100: res=json.loads(r['body'])
dl=sum(x['bytes'] for x in res['servers']['download']); ul=sum(x['bytes'] for x in res['servers']['upload'])
open(f'{J}/env','w').write(f"DL={int(dl)}\nUL={int(ul)}\nG={res['guid']}\n")
P
. $J/env
/home/claude/lab/bin/sessioneval judge -worker id=w0,file=$J/vps0.jsonl,host=vps0 -worker id=w1,file=$J/vps1.jsonl,host=vps1 -worker id=w2,file=$J/vps2.jsonl,host=vps2 \
 -client-dl $DL -client-ul $UL -client-exit 0 -client-result-id "LAB-$1" -client-persisted-raw false -min-hosts 2 -min-bytes 1000000 -expect-uuid $G -json $J/result.json
echo "exit=$?"
