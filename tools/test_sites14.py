"""Conservation and one-factor contrasts on synthetic ledgers."""
import json
from pathlib import Path
import math
import sys
from sites14 import project

folder = Path(sys.argv[1])
sites = json.loads((folder/'sites.json').read_text())
cases = json.loads((folder/'cases.json').read_text())
atlas = json.loads((Path(__file__).resolve().parents[1]/'workbench'/'atlas.json').read_text())
records = {r['id']:r for r in atlas['records']}
events = {e['id']:e for e in atlas['events']}
assert set(sites) == set(records) and len(sites)==34
counts = dict(shock=0, flux=0, route=0)
for k,s in sites.items():
    event = events[records[k]['source_event']]
    assert s['flux']==event['local_flux'] and s['site']==event['site']
    assert len(s['routes'])==2
    for route in s['routes']:
        assert set(route['scenarios'])==set(cases)
        assert route['days']==route['scenarios']['60']['days']
        for key,row in route['scenarios'].items():
            e,w=28,36
            assert len(row['days'])==5
            for i,d in enumerate(row['days']):
                level=cases[key]['days'][i]['society']['state']['damage']
                assert abs(d['solar']-min(48,24*s['flux'])*(100-level)/100)<=0.50000001
                assert d['load']==16+math.ceil(6*abs(math.log2(s['flux'])))
                assert d['served']+d['unserved']==d['load']
                assert d['consumed']+d['shortage']==24
                assert d['haul'] in [0,route['haul']] and d['delivered']==(24 if d['haul'] else 0)
                assert e+d['solar']==d['served']+d['haul']+d['spill']+d['energy']
                assert w+d['delivered']==d['consumed']+d['water']
                e,w=d['energy'],d['water']
                assert 0<=e<=64 and 0<=w<=36
            assert (e,w)==(row['energy'],row['water'])
            for metric in ('shortage','unserved'):
                assert row[metric]==sum(d[metric] for d in row['days'])
        path = (route['name'],route['km'],route['climb_m'])
        fixed = project(1.0,path,[40,40,40,0,0])
        counts['flux'] += fixed['shortage']!=route['shortage']
        counts['shock'] += route['scenarios']['100']['shortage']!=route['scenarios']['0']['shortage']
    counts['route']+=s['routes'][0]['shortage']!=s['routes'][1]['shortage']
assert all(counts.values()), counts
for bad in (None,0,float('nan'),-1):
    try:
        project(bad,path,[0]*5)
    except ValueError:
        continue
    raise AssertionError('unavailable flux accepted')
print('PASS 34340 synthetic route-days, paired shortage differences',counts)
