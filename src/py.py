"""py.py build|search set lib kind M efs [ms]: hnswlib, faiss, usearch with batches on 1 and 4 threads."""
import sys,os,time,json,numpy as np
S=os.environ['S']; cmd,sett,lib,kind,M=sys.argv[1:6]; M=int(M)
def status(k):
  for l in open('/proc/self/status'):
    if l.startswith(k+':'): return int(l.split()[1])/1024
dim=128 if sett=='sift' else 768; sfx='' if sett=='sift' else '-unit'
d=f'{S}/data/{sett}/'
rd=lambda p:np.fromfile(p,dtype='<f4').reshape(-1,dim)
Q=rd(d+f'test{sfx}.f32'); T=np.fromfile(d+'truth.i32',dtype='<i4').reshape(-1,100)[:,:10]
name=f'{lib}-{kind}-M{M}'; rr=kind=='sq8rr'; path=f'{S}/idx/{sett}-{lib}-{"sq8" if rr else kind}-M{M}'
l2=sett=='sift'
emit=lambda **m: print(json.dumps(dict(set=sett,lib=name,**m)),flush=True)
if lib=='hnswlib':
  import hnswlib
  def new(): return hnswlib.Index(space='l2' if l2 else 'ip',dim=dim)
  def build(X):
    p=new(); p.init_index(max_elements=len(X),ef_construction=200,M=M); p.add_items(X,num_threads=4); return p
  def save(p): p.save_index(path)
  def load():
    p=new(); p.load_index(path); return p
  def setef(p,ef): p.set_ef(ef)
  def search(p,q,t): return p.knn_query(q,k=10,num_threads=t)[0]
elif lib=='faiss':
  import faiss
  def build(X):
    faiss.omp_set_num_threads(4); mt=faiss.METRIC_L2 if l2 else faiss.METRIC_INNER_PRODUCT
    if kind=='f32': p=faiss.IndexHNSWFlat(dim,M,mt)
    elif kind=='sq8': p=faiss.IndexHNSWSQ(dim,faiss.ScalarQuantizer.QT_8bit,M,mt)
    p.hnsw.efConstruction=200
    if not p.is_trained: p.train(X)
    p.add(X); return p
  def save(p): faiss.write_index(p,path)
  def load():
    p=faiss.read_index(path)
    if rr:
      global X,base_ix; X=np.array(rd(d+f'train{sfx}.f32')); base_ix=p; q=faiss.IndexRefineFlat(p,faiss.swig_ptr(X)); q.k_factor=2; return q
    return p
  def setef(p,ef): (base_ix if rr else p).hnsw.efSearch=ef
  def search(p,q,t): faiss.omp_set_num_threads(t); return p.search(q,10)[1]
elif lib=='usearch':
  from usearch.index import Index
  def new(**k): return Index(ndim=dim,metric='l2sq' if l2 else 'cos',dtype=kind,connectivity=M,expansion_add=200,**k)
  def build(X):
    p=new(); p.add(np.arange(len(X)),X,threads=4); return p
  def save(p): p.save(path)
  def load():
    p=new(); p.load(path); return p
  def setef(p,ef): p.expansion_search=ef
  def search(p,q,t): return p.search(q,10,threads=t).keys.astype('<i4')
if cmd=='build':
  X=rd(d+f'train{sfx}.f32')[:int(os.environ.get('N',10**9))]; path+=os.environ.get('N',''); t0=time.time(); p=build(X); b=time.time()-t0; save(p); emit(n=len(X),build_and_save_s=time.time()-t0)
  emit(build_s=b,peak_mb=status('VmHWM'),file_mb=os.path.getsize(path)/1e6); sys.exit()
base=status('VmRSS'); t0=time.time(); p=load(); op=time.time()-t0; rss=status('VmRSS')-base
mn=float(sys.argv[7])/1000 if len(sys.argv)>7 else 2.0
for ef in map(int,sys.argv[6].split(',')):
  setef(p,ef); t0=time.time(); I=search(p,Q,4); sec=time.time()-t0
  rec=sum(len(np.intersect1d(a,b)) for a,b in zip(I,T))/T.size; r={}
  for t in (1,4):
    reps=max(1,round(mn/(sec*4/t))); qq=np.tile(Q,(reps,1)); t0=time.time(); search(p,qq,t); r[f'qps{t}']=len(qq)/(time.time()-t0)
  emit(ef=ef,recall=rec,**r)
  if rec>0.997: break
emit(open_s=op,mem_open_mb=rss,mem_after_mb=status('VmRSS')-base)
