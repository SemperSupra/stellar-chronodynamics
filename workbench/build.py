"""Build the portable, synthetic R014 workbench with exact Atlas input."""
import hashlib,json,pathlib,sys
root=pathlib.Path(__file__).parent
d=pathlib.Path(sys.argv[1])
def checked(path,digest):
 raw=path.read_bytes()
 if hashlib.sha256(raw).hexdigest()!=digest:raise ValueError('source changed '+str(path))
 return json.loads(raw)
atlas=checked(root/'atlas.json','4a5fad45a2899732a4eefc3a3272eaab26b000c4654db19e58f5841aaf3dfd68')
h=checked(d/'histories.json','85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589')
cases=json.loads((d/'cases.json').read_bytes())
assert cases['60']==h[1] and len(cases)==101
events={e['id']:e for e in atlas['events']}
assert len({r['id'] for r in atlas['records']})==len(atlas['records'])
for r in atlas['records']:
 e=events[r['source_event']]
 assert e['type'] in ('ORIGIN','SETTLE') and all(e[k]==r[k] for k in ('site','year','civ'))
from history14 import project
sites=project(json.loads((d/'sites.json').read_bytes()))
assert set(sites)=={r['id'] for r in atlas['records']}
for r in atlas['records']:
 assert sites[r['id']]['founding']==r['source_event']
payload=json.dumps(dict(sites=sites,atlas=atlas,steady=h[0],cases=cases),separators=(',',':'),ensure_ascii=True).replace('<',r'\u003c')
page=(root/'shell.html').read_text().replace('@@ATLAS@@',(root/'atlas13.html').read_text()).replace('@@SITE@@',(root/'site14.js').read_text()).replace('@@PERSIST@@',(root/'persist14.js').read_text()).replace('@@DATA@@',payload)
(d/'WorldBuilding-R014.html').write_text(page)
