"""cut.py br: fills a store, and then cuts or changes each of its files in many ways; what does Open say?"""
import subprocess,sys,os,random,time,tempfile,shutil,collections
br=sys.argv[1]; S=os.environ['S']; random.seed(5); base=tempfile.mkdtemp(dir=S+'/work',prefix='cut'); d=base+'/a'
out=open(base+'/out','w+'); p=subprocess.Popen([br,'writer',d,'0'],stdout=out); time.sleep(float(sys.argv[2])); p.kill(); p.wait(); out.seek(0)
last=int(out.read().split('\n')[-2])
print('files',{f:os.path.getsize(d+'/'+f) for f in os.listdir(d)},'last',last)
tally=collections.Counter(); ex={}
for f in sorted(os.listdir(d)):
  if f=='lock': continue
  n=os.path.getsize(f'{d}/{f}')
  for how in ['cut']*12+['bit']*12+['gone']:
    t=base+'/b'; shutil.rmtree(t,ignore_errors=True); shutil.copytree(d,t); at=random.randrange(n)
    if how=='cut': os.truncate(f'{t}/{f}',at)
    elif how=='bit':
      with open(f'{t}/{f}','r+b') as h: h.seek(at); b=h.read(1)[0]; h.seek(at); h.write(bytes([b^(1<<random.randrange(8))]))
    else: os.remove(f'{t}/{f}')
    c=subprocess.run([br,'check',t,str(last)],capture_output=True,text=True); e=(c.stderr+c.stdout).replace(t,'DIR')
    kind='opens, all there' if c.returncode==0 and 'WARN' not in c.stderr else 'opens with a warning, all there' if c.returncode==0 else 'refused' if 'panic' in e else 'opens, lacks writes, warned' if 'WARN' in e else 'OPENS, LACKS WRITES, SILENT'
    tally[(f if f=='save' else 'log',how,kind)]+=1; ex.setdefault((f[:3],how,kind),e.strip().split('\n')[0][:330])
for k,v in sorted(tally.items()): print(v,k)
for k,v in ex.items(): print(k,'->',v)
shutil.rmtree(base)
