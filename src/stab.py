import json,sys,collections,statistics as st
R=collections.defaultdict(lambda: collections.defaultdict(list)); cur=None
for l in open(sys.argv[1]):
  if l[0]!='{': continue
  d=json.loads(l); lib=d.get('lib')
  if lib: cur=(d['on'],lib)
  for k in ('fill_s','load_s','build_and_save_s','w50','w99','w999','wmax','s50','s99','s999','smax','writes_s','search_s','close_s','reopen_s','recall_default'):
    if k in d: R[cur][k].append(d[k])
for k in sorted(R):
  print(k); print('   ','  '.join(f"{a} {st.median(v):.4g} [{min(v):.4g}-{max(v):.4g}]" for a,v in R[k].items()))
