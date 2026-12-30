"""Independent offline JSON-RPC client for the two synthetic inspection tools."""
from pathlib import Path
import json,subprocess,sys
d=Path(sys.argv[1]).resolve()
proc=subprocess.Popen([d/'worldbuilding-mcp'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
def send(n,method,**params):
 q=dict(jsonrpc='2.0',method=method,params=params)
 if n:q['id']=n
 proc.stdin.write(json.dumps(q)+'\n');proc.stdin.flush()
 if not n:return
 while True:
  res=json.loads(proc.stdout.readline())
  if 'id' in res:
   assert res['id']==n and 'error' not in res,res.get('error')
   return res['result']
try:
 a=send(1,'initialize',protocolVersion='2025-06-18',capabilities={},clientInfo={'name':'independent-python','version':'1'})
 print('negotiated',a['protocolVersion'])
 send(None,'notifications/initialized')
 b=send(2,'tools/list')
 assert {x['name'] for x in b['tools']}=={'list_settlements','inspect_site'}
 cat=send(3,'tools/call',name='list_settlements',arguments={})['structuredContent']
 sites=json.load(open(d/'sites.json'))
 assert len(cat['records'])==len(sites)==34
 for n,r in enumerate(cat['records'],4):
  s=send(n,'tools/call',name='inspect_site',arguments={'id':r['id']})['structuredContent']
  assert json.loads(s['site_json'])==sites[r['id']]
 assert send(38,'tools/call',name='inspect_site',arguments={'id':'missing'})['isError']
 print('PASS 34 sites exact and unknown rejected')
finally:
 proc.stdin.close()
 assert proc.wait(timeout=5)==0
