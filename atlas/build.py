"""Public fictional history over a catalog snapshot. Times relative to present."""
import math, json, hashlib, sys
from pathlib import Path
from records import make_record, recover

# start, cessation, speed c, baseline industrial lag years, preferred flux
CULTURES = dict(Vey=(-94000,-39500,.008,4000,2.4),
                Orra=(-56000,19000,.020,2000,1.0),
                Niv=(10000,96000,.004,6000,.035))

def pos(s,t):
    return [s[k]+s['v'+k]*t for k in 'xyz']

def flux(s,t):
    return s['lum']*(1+.08*t/1e9)/s['orbit']**2

def intercept(a,b,t,v):
    # Solve moving-target light cone by bracketing the first intercept.
    origin=pos(a,t)
    if math.hypot(*(b['v'+k] for k in 'xyz'))>=v:
        raise ValueError('target velocity exceeds vehicle speed')
    lo,hi=0,1
    while math.dist(origin,pos(b,t+hi))>v*hi:
        hi*=2
    while hi-lo>1:
        mid=(lo+hi)//2
        if math.dist(origin,pos(b,t+mid))<=v*mid: hi=mid
        else: lo=mid
    return t+hi

def seal(e):
    return hashlib.sha256(json.dumps(e,sort_keys=True).encode()).hexdigest()

def simulate(stars):
    events,records=[],[]
    def event(year,kind,civ,site,text,**extra):
        e=dict(year=year,type=kind,civ=civ,site=site,text=text,**extra)
        e['id']=seal(e)
        events.append(e)
        return e['id']
    homes=set()
    for civ,(start,stop,speed,lag,preferred) in CULTURES.items():
        def penalty(s,t):
            return abs(math.log2(flux(s,t)/preferred))
        home=min((s for s in stars if s['id'] not in homes),
                 key=lambda s:(penalty(s,start),s['id']))
        homes.add(home['id'])
        occupied={home['id']}
        visits=[(start,home,None)]
        # One outward expedition per settlement. Synthetic enclosed habitats
        # pay 500 years per flux doubling away from the preferred niche.
        for year,s,parent in visits:
            site=s['id']
            label='First register opened' if not parent else 'Settlement founded from '+parent
            witness=event(year,'ORIGIN' if not parent else 'SETTLE',civ,site,label,
                          local_flux=flux(s,year))
            finds=[]
            for old in records:
                if old['site']!=site or old['civ']==civ: continue
                if CULTURES[old['civ']][1]<=year<old['year']+150000:
                    reading=recover(old,civ,year)
                    find=event(year,'DISCOVER',civ,site,reading['text'],record_id=old['id'],
                          status=reading['status'],source=old['write_event'])
                    finds.append((old['id'],find))
            r=make_record(civ,site,year,civ+'-'+str(len(occupied)))
            line=f'Year {year:+d} • {label} at {site}.'
            r['parent_copy']=records[-1]['id'] if parent else None
            r['references']=[f for _,f in finds]
            if finds:
                copies=', '.join(i for i,_ in finds)
                line+=f' Survey register: {len(finds)} earlier inscription(s), {copies}. Readings disputed.'
                r['edition']=2
                r['law']+=' §2. Preserve each earlier inscription in place. File conjectures separately from the copy.'
                r['lore']={'Orra':'The first well was dug to cool the fires of strangers.',
                           'Niv':'At the second bell the buried cities answer in different voices.'}.get(civ,r['lore'])
            elif parent:
                r['law']+=f' The {site} ward shall send a duplicate register to {parent}.'
            r['history']=line+' '+r['history']
            r['text']='\n'.join((r['text'].splitlines()[0],r['law'],r['history'],r['lore']))
            r['copy_sha256']=seal(r['text'])
            r['source_event']=witness
            r['write_event']=event(year,'WRITE',civ,site,r['code']+' deposited',record_id=r['id'],source=witness,copy_sha256=r['copy_sha256'])
            records.append(r)
            event(stop,'END',civ,site,'Last broadcast. Cause unknown.')
            depart=year+lag
            options=[]
            for b in stars:
                if b['id'] in occupied: continue
                arrival=intercept(s,b,depart,speed)
                if arrival>=stop: continue
                ready=arrival+math.ceil(500*penalty(b,arrival))
                if ready+lag<stop:
                    options.append((ready,b['id'],arrival,b))
            if not options: break
            ready,target,arrival,b=min(options)
            event(depart,'LAUNCH',civ,site,f'Expedition to {target} • arrival {arrival:+d}',
                  target=target,arrival=arrival,speed=speed)
            occupied.add(target)
            visits.append((ready,b,site))
    # Exchange requires a causal round trip between active settlements.
    sites={s['id']:s for s in stars}
    for a in records:
        for b in records:
            if a['civ']>=b['civ'] or a['site']==b['site']: continue
            t=max(a['year'],b['year'])
            x,y=sites[a['site']],sites[b['site']]
            receive=intercept(x,y,t,1)
            reply=intercept(y,x,receive,1)
            if receive<CULTURES[b['civ']][1] and reply<CULTURES[a['civ']][1]:
                event(reply,'CONTACT',a['civ'],a['site'],f"Reply received from {b['civ']} at {b['site']}.",
                      sent=t,received=receive,target=b['site'])
    events.sort(key=lambda e:e['year'])
    return dict(start=-100000,end=100000,stars=stars,events=events,records=records,
                grade='SYNTHETIC_HISTORY',ledger_sha256=seal(events))

def render(data,out):
    template=Path(__file__).with_name('view.html').read_text()
    assert template.count('__ATLAS_DATA__')==1
    payload=json.dumps(data,sort_keys=True,ensure_ascii=False).replace('<',r'\u003c')
    (out/'atlas.json').write_text(payload)
    (out/'Atlas.html').write_text(template.replace('__ATLAS_DATA__',payload))

if __name__=='__main__':
    from collections import Counter
    import stars,base64,zlib
    out=Path('evidence')
    out.mkdir(exist_ok=True)
    systems=sorted(stars.load(out),key=lambda s:(math.hypot(*pos(s,0)),s['id']))[:32]
    assert len(systems)>=6
    data=simulate(systems)
    counts=Counter(e['type'] for e in data['events'])
    print('ATLAS',len(systems),counts,data['ledger_sha256'])
    print('STARS64',base64.b64encode(zlib.compress(json.dumps(systems).encode())).decode())
    assert counts['SETTLE']>=3 and counts['DISCOVER'] and counts['CONTACT']
    if Path(__file__).with_name('view.html').exists(): render(data,out)
