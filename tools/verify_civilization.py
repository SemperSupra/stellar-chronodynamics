"""Fixture-scoped independent stock and resilience witnesses."""
import json, pathlib, sys
d=pathlib.Path(sys.argv[1])
ks=['food','water','energy','oxygen','material']
expected={
 'steady': {'stock':[[12,12,12,12,12],[10,10,10,10,10],[11,8,7,8,7],[12,6,4,6,4],[13,4,1,4,1]],'unmet':[[0]*5]*5,'stage':['STABLE']*5,'colony':[4]*5,'damage':[0]*5},
 'disrupted': {'stock':[[2]*5,[0]*5,[0]*5,[11,8,7,8,7],[12,6,4,6,4]],'unmet':[[0]*5,[0]*5,[2]*5,[0]*5,[0]*5],'stage':['STABLE','STABLE','ABANDONED','STABLE','STABLE'],'colony':[4,4,0,4,4],'damage':[0,0,50,0,0]}
}
for key,e in expected.items():
 r=json.loads((d/f'civilization-{key}.json').read_text())
 assert r['evidence_class']=='SYNTHETIC'
 a=r['stock']['days']; b=r['ecology']['days']
 assert [[x['stock'][k] for k in ks] for x in a]==e['stock']
 assert [[x['unmet'][k] for k in ks] for x in a]==e['unmet']
 assert [x['stage'] for x in b]==e['stage']
 assert [x['colony'] for x in b]==e['colony']
 assert [x['damage'] for x in b]==e['damage']
 for x,y in zip(a,b):
  for k in ks:
   assert x['opening'][k]+x['delivered'][k]+x['produced'][k]-x['inputs'][k]-x['consumed'][k]==x['stock'][k]
   assert x['demand'][k]==x['consumed'][k]+x['unmet'][k]
  assert y['colony']+y['refuge']==4
 for beat in r['beats']:
  assert a[beat['stock_index']]['day']==beat['day']==b[beat['ecology_index']]['day']
 print('PASS',key,'stocks',e['stock'],'colony',e['colony'],'story beats',len(r['beats']))
