"""kill.py br rounds seed: starts the writer, kills it with SIGKILL at a random moment, checks the store against the model, and goes on in the same directory."""
import subprocess,sys,os,random,time,tempfile,shutil
br,rounds,seed=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); S=os.environ['S']; random.seed(seed); amid=len(sys.argv)>4
d=tempfile.mkdtemp(dir=S+'/work',prefix='kill'); nxt=0; saves=two=0
for r in range(rounds):
  out=open(f'{d}.out','w+'); p=subprocess.Popen([br,'writer',d,str(nxt)],stdout=out,stderr=subprocess.PIPE)
  
  if amid:
    end=time.time()+20
    while time.time()<end and not os.path.exists(d+'/save.tmp'): time.sleep(.0002)
    time.sleep(random.uniform(0,.03))
  else: time.sleep(random.uniform(.05,1.5))
  p.kill(); err=p.stderr.read().decode(); p.wait()
  if 'panic' in err: print('PANIC',err[:800]); sys.exit(1)
  out.seek(0); got=[int(x) for x in out.read().split('\n')[:-1]]; last=got[-1] if got else nxt-1
  f=os.listdir(d); two+=sum(x.startswith('log.') for x in f)>1; saves+='save.tmp' in f
  c=subprocess.run([br,'check',d,str(last)],capture_output=True,text=True)
  if c.returncode or 'MISSED' in c.stdout: print('FAIL round',r,'last',last,c.stdout,c.stderr[:1500],f); sys.exit(1)
  nxt=int(c.stdout.split()[-1])+1
print('ok',rounds,'kills,',nxt,'writes; killed amid a save:',saves,'; two logs:',two); shutil.rmtree(d); os.remove(d+'.out')
