"""table.py files: queries a second at recall .95 and .99, between the two points beside it on a log scale; median and range over the rounds."""
import sys,json,math,collections,statistics as st
pts=collections.defaultdict(list); mem=collections.defaultdict(list); bld=collections.defaultdict(list)
for f in sys.argv[1:]:
  for l in open(f):
    if l[0]!='{': continue
    d=json.loads(l); k=(d.get('set'),d.get('lib'))
    if 'recall' in d: pts[k+(d['round'],)].append(d)
    elif 'mem_open_mb' in d: mem[k].append(d)
    elif 'build_s' in d: bld[k].append(d)
def at(ps,r,q):
  ps=sorted(ps,key=lambda d:d['ef'])
  for a,b in zip(ps,ps[1:]):
    if a['recall']<r<=b['recall']:
      w=(math.log(1-a['recall'])-math.log(1-r))/(math.log(1-a['recall'])-math.log(1-min(b['recall'],.99999)))
      return math.exp(math.log(a[q])*(1-w)+math.log(b[q])*w)
  return ps[0][q] if ps[0]['recall']>=r else None
for s in sorted({k[0] for k in pts}):
  libs=sorted({k[1] for k in pts if k[0]==s}); print('\n##',s); rows={}
  for lib in libs:
    out=[]
    for r in (.95,.99):
      for q in ('qps1','qps4'):
        v=[x for k in pts if k[:2]==(s,lib) if (x:=at(pts[k],r,q))]
        out.append(f'{st.median(v):7.0f} [{min(v):.0f}-{max(v):.0f}]' if v else '      -')
    print(f'{lib:24}',' | '.join(f'{x:22}' for x in out))
for k in sorted(mem): print('mem',k,[tuple(round(d[x],2) for x in ('open_s','mem_open_mb','mem_after_mb')) for d in mem[k]])
for k in sorted(bld): print('build',k,[round(d['build_s'],1) for d in bld[k]],'peak',[round(d['peak_mb']) for d in bld[k]])
