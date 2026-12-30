import json, pathlib, subprocess, sys, tempfile
exe=pathlib.Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory() as d:
 def call(*args,ok=True):
  p=subprocess.run([exe,'-dir',d,*args],capture_output=True,cwd=d)
  assert (p.returncode==0)==ok,(args,p.stderr)
  if ok:return json.loads(p.stdout)
 assert call()==[]
 for n in (20,40,80):
  v=call('-action','PREVIEW','-damage',str(n),'-reason','test')
  assert v['changes'][0]['after']['after']==n and call()==[]
 for n in (60,101,-1):call('-action','PREVIEW','-damage',str(n),'-reason','test',ok=False)
 a=['-id','test1','-action','APPROVE','-reason','synthetic']
 call(*a,ok=False)
 a+=['-confirm-synthetic']
 first=call(*a)
 assert call(*a)==first and call()==[first]
 b=['-id','test2','-action','RESTORE','-reason','synthetic','-confirm-synthetic']
 call(*b,ok=False)
 second=call(*b,'-head',first['head'])
 assert second['active_sha256']==v['base_sha256'] and call()==[first,second]
 pathlib.Path(d,'HEAD').unlink()
 call(ok=False)
 call(*a,ok=False)
 print('PASS preview 20/40/80, refusals, approval, duplicate, stale revision, restore, lost HEAD')
