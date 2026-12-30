"""Generate fictional council decisions from dated utility shortfalls."""
def chronicle(days):
    policy='Routine'
    result=[]
    stress=stable=0
    for d in days:
        water=d['shortage']>0
        power=d['unserved']>0
        stress=stress+1 if water or power else 0
        stable=0 if stress else stable+1
        old=policy
        if stress>=2: policy='Emergency council'
        elif stress and policy!='Emergency council': policy='Watch'
        elif stable>=2: policy='Routine'
        result.append(dict(day=d['day'],policy=policy,previous=old,
            trigger='Water and power' if water and power else 'Water' if water else 'Power' if power else 'Demand met',
            streak=stress or stable))
    return result

def project(sites):
    assert [r['policy'] for r in chronicle([dict(day=i,shortage=n,unserved=0) for i,n in enumerate([1,1,0,0])])]==['Watch','Emergency council','Emergency council','Routine']
    for site in sites.values():
        for route in site['routes']:
            for s in route['scenarios'].values():
                s['history']=chronicle(s['days'])
    return sites
