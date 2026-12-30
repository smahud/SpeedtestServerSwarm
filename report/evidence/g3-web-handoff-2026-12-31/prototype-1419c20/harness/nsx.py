import sys,os
from pyroute2 import netns
netns.setns(sys.argv[1]); os.execvp(sys.argv[2],sys.argv[2:])
