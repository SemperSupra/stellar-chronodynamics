"""Refuse drift on copies of one installed, frozen trial."""
from pathlib import Path
import tempfile, subprocess, sys, shutil, json

def denied(cmd):
    p=subprocess.run(cmd,capture_output=True,timeout=12,input=b'')
    if not p.returncode or p.stdout or b'frozen' not in p.stderr.lower() and b'unexpected model' not in p.stderr.lower():
        raise RuntimeError([cmd,p.returncode,p.stdout[:80],p.stderr[:120]])

with tempfile.TemporaryDirectory() as tmp:
    d=Path(tmp)/'trial'
    shutil.copytree(sys.argv[1],d)
    if list((d/'notices').rglob('*.go')): raise ValueError('unexpected Go source in notices')
    cli=['node',d/'tools/welfare18.cjs','Niv-3','Niv-2','0','100','1','19','water']
    assert json.loads(subprocess.check_output(cli))['welfare']['goods']==98
    for name in ['sites.json','cases.json','model.txt','population.json','tools/welfare18.cjs']:
        p=d/name
        raw=p.read_bytes()
        if name=='sites.json':
            sites=json.loads(raw)
            sites['Niv-3']['flux']=1
            p.write_text(json.dumps(sites))
        elif name=='model.txt':p.write_text('0'*64+'\n')
        else:p.write_bytes(raw+b' ')
        denied([d/'worldbuilding-mcp'])
        if name=='model.txt':denied([d/'workbench-journal','-dir',tmp,'-register','Niv-3','-action','SHOW'])
        if name in ['sites.json','cases.json','model.txt']:
            denied(cli)
            denied(['node',d/'tools/season16.cjs','Niv-3','0','100'])
            denied(['node',d/'tools/relief17.cjs','Niv-3','Niv-2','0','100','1','19','1'])
        p.write_bytes(raw)
    for n in ['resources16','migration16','relief18','welfare18']:
        p=d/('workbench/'+n+'.js')
        raw=p.read_bytes()
        p.write_bytes(raw+b' ')
        denied(cli)
        p.write_bytes(raw)
    print('PASS 19 refusals across frozen input, code and journal drift')
