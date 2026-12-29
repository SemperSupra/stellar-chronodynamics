import json,sys,tempfile,subprocess,pathlib
p=pathlib.Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory() as cwd:
 def run(*args,code=0):
  a=subprocess.run([p/'worldbuilding',*args],cwd=cwd,capture_output=True)
  assert a.returncode==code,(a.returncode,a.stderr)
  return a.stdout
 assert b'inspect' in run('--help')
 assert json.loads(run('capabilities','--json'))['read_only']
 h=['-history',p/'histories.json']
 assert json.loads(run('review',*h,'-input',p/'review-input.json'))==json.loads((p/'neutral.json').read_bytes())
 ids=json.loads(run('inspect',*h,'-id','disrupted'))['evidence_ids']
 assert len(ids)==8
 for i in ids: assert json.loads(run('inspect',*h,'-id',i))['evidence_ids']==[i]
 run('inspect',*h,'-id','unknown',code=3)
 run('inspect','-history','missing',code=1)
 run('inspect',code=2)
 assert not list(pathlib.Path(cwd).iterdir())
 pathlib.Path(cwd,'large').write_bytes(bytes(4194305))
 run('inspect','-history','large',code=2)
 print('PASS CLI cold CWD, eight witnesses, neutral F4, errors and limits')
