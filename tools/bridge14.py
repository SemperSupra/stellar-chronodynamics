import sys,json,pathlib,tempfile,subprocess
d=pathlib.Path(sys.argv[1]).resolve()
file=d/'synthetic-export.json'
n=json.loads(file.read_text())['notes'][0]
with tempfile.TemporaryDirectory() as root:
 def call(*args):
  return json.loads(subprocess.check_output([d/'workbench-journal','-dir',root,'-register',n['id'],'-input',file,*args]))
 p=call()
 assert p['model']==(d/'model.txt').read_text().strip() and n['route'] in (0,1)
 assert p['note']==n and call('-action','SHOW')==[]
 a=call('-action','APPROVE','-confirm',p['token'])
 assert f"route={n['route']} model={p['model']}" in a['request']['reason']
 assert call('-action','SHOW')==[a] and a['active_sha256']==p['candidate_sha256']
 r=call('-action','RESTORE')
 b=call('-action','RESTORE','-confirm',r['token'])
 assert call('-action','SHOW')==[a,b] and b['active_sha256']==p['base_sha256']
 print('PASS Chromium export to explicit synthetic CLI confirmation, restart, restore')
