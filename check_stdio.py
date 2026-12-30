"""Independent offline JSON-RPC client for the synthetic author tools."""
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
 assert {x['name'] for x in b['tools']}=={'list_settlements','inspect_site','inspect_colony','inspect_relief','inspect_welfare'}
 schema=next(x['inputSchema'] for x in b['tools'] if x['name']=='inspect_relief')
 assert set(schema['required'])=={'id','peer','route','shock','beds','day','extra'}
 cat=send(3,'tools/call',name='list_settlements',arguments={})['structuredContent']
 sites=json.load(open(d/'sites.json'))
 assert len(cat['records'])==len(sites)==34
 for n,r in enumerate(cat['records'],4):
  s=send(n,'tools/call',name='inspect_site',arguments={'id':r['id']})['structuredContent']
  assert json.loads(s['site_json'])==sites[r['id']]
 assert send(38,'tools/call',name='inspect_site',arguments={'id':'missing'})['isError']
 population=json.load(open(d/'population.json'))
 model=(d/'model.txt').read_text().strip()
 i=40
 for k in population:
  for route in [0,1]:
   for damage in [0,60,100]:
    args=dict(id=k,route=route,damage=damage)
    ans=send(i,'tools/call',name='inspect_colony',arguments=args)['structuredContent']
    assert ans['scope']==args and ans['days']==population[k][route][str(damage)] and ans['model']==model
    i+=1
 for args in [dict(id=k,route=2,damage=0),dict(id=k,route=0,damage=101)]:
  assert send(i,'tools/call',name='inspect_colony',arguments=args)['isError']
  i+=1
 print('PASS 204 scoped colony projections and 2 refusals')
 print('PASS 34 sites exact and unknown rejected')
 base=dict(id='Niv-3',peer='Niv-2',route=0,shock=100,beds=1,day=19,extra=1)
 for q in (base,dict(base,extra=0),dict(base,route=1,shock=0,beds=0,day=10),
           dict(base,id='Niv-2',peer='Niv-3',day=69,beds=3)):
  raw=subprocess.check_output(['node',d/'tools/relief17.cjs',*map(str,q.values())],timeout=5,text=True)
  ans=send(i,'tools/call',name='inspect_relief',arguments=q)['structuredContent']
  assert ans['projection_json']==raw.strip()
  value=json.loads(ans['projection_json'])
  assert value['model']==model and value['query']==q
  assert [r['day'] for r in value['days']]==list(range(10,70))
  i+=1
 for bad in (dict(id='missing'),dict(peer='missing'),dict(peer='Niv-3'),dict(route=2),
             dict(shock=101),dict(beds=4),dict(day=9),dict(day=70),dict(extra=2)):
  assert send(i,'tools/call',name='inspect_relief',arguments=dict(base,**bad))['isError']
  i+=1
 print('PASS 4 exact 60-day CLI/MCP relief projections and 9 refusals')
 del base['extra']
 for action in ['none','bed','water','power']:
  q=dict(base,action=action)
  raw=subprocess.check_output(['node',d/'tools/welfare18.cjs',*map(str,q.values())],timeout=5,text=True)
  result=send(i,'tools/call',name='inspect_welfare',arguments=q)['structuredContent']
  assert raw.strip()==result['projection_json']
  obj=json.loads(raw)
  assert len(obj['welfare']['byDay'])==60 and obj['query']==q and obj['model']==model
  i+=1
 for bad in [dict(action='bad'),dict(action='bed',day=70),dict(action='water',peer='Niv-3')]:
  assert send(i,'tools/call',name='inspect_welfare',arguments=dict(base,**bad))['isError']
  i+=1
 print('PASS 4 welfare projections with CLI parity and 3 refusals')
finally:
 proc.stdin.close()
 assert proc.wait(timeout=5)==0
