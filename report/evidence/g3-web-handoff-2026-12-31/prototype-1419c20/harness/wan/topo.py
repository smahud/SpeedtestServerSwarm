#!/usr/bin/env python3
# LAB ONLY: four isolated network namespaces (client + 3 "physical" nodes),
# each with ONE NIC (tun0). There is no route to the real internet.
import sys, os
from pyroute2 import NetNS, netns
N={'cl':'198.51.100.2','n1':'203.0.113.1','n0':'203.0.113.10','n2':'203.0.113.2'}
if sys.argv[1]=='down':
    for n in N:
        try: netns.remove(n)
        except Exception as e: pass
    sys.exit()
for n,ipa in N.items():
    try: netns.remove(n)
    except Exception: pass
    netns.create(n); ns=NetNS(n)
    lo=ns.link_lookup(ifname='lo')[0]; ns.link('set',index=lo,state='up')
    ns.link('add',ifname='tun0',kind='tuntap',mode='tun')
    i=ns.link_lookup(ifname='tun0')[0]
    ns.addr('add',index=i,address=ipa,prefixlen=32)
    ns.link('set',index=i,mtu=int(os.environ.get('LABMTU','1500')),txqlen=2000,state='up')
    ns.route('add',dst='198.51.100.0/24',oif=i); ns.route('add',dst='203.0.113.0/24',oif=i)
    ns.close()
print('up')
