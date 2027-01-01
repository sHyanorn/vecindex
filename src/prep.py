import sys,os,h5py,numpy as np,pyarrow.parquet as pq,faiss,pyarrow as pa
S=sys.argv[1]
f=h5py.File(S+'/dl-sift/sift.hdf5'); d=S+'/data/sift/'
f['train'][:].astype('<f4').tofile(d+'train.f32'); f['test'][:].astype('<f4').tofile(d+'test.f32'); f['neighbors'][:,:100].astype('<i4').tofile(d+'truth.i32'); print('sift',f['train'].shape,f['test'].shape,f['neighbors'].shape)
c=S+'/dl-cohere/'; p=c+'sparse.parquet'
h=os.path.getsize(c+'head.bin'); tail=open(c+'tail.bin','rb').read(); size=3131995162
with open(p,'wb') as o:
  with open(c+'head.bin','rb') as i:
    while b:=i.read(1<<24): o.write(b)
  o.seek(size-len(tail)); o.write(tail)
pf=pq.ParquetFile(p,buffer_size=1<<20,pre_buffer=False); want=280000; out=[];n=0
col=[x for x in pf.schema_arrow.names if x!='id']
for b in pf.iter_batches(batch_size=10000,columns=col,use_threads=False):
  a=b.column(0); v=a.flatten().to_numpy().astype('<f4').reshape(len(a),-1); out.append(v); n+=len(v)
  if n>=want: break
x=np.concatenate(out)[:want]; t=pq.read_table(c+'test.parquet'); print(t.column_names)
q=np.stack([np.asarray(r,dtype='<f4') for r in t['emb'].to_pylist()]); print(x.shape,q.shape,np.isfinite(x).all(),np.linalg.norm(x[:5],axis=1),np.linalg.norm(q[:5],axis=1))
d=S+'/data/cohere/'; x.tofile(d+'train.f32'); q.tofile(d+'test.f32')
xn=x/np.linalg.norm(x,axis=1,keepdims=True); qn=q/np.linalg.norm(q,axis=1,keepdims=True)
xn.tofile(d+'train-unit.f32'); qn.tofile(d+'test-unit.f32')
ix=faiss.IndexFlatIP(x.shape[1]); ix.add(xn); D,I=ix.search(qn,100); I.astype('<i4').tofile(d+'truth.i32'); print('dups at top',(D[:,0]==D[:,1]).sum(),'min/mean gap 10-11',(D[:,9]-D[:,10]).min())
