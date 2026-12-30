"""Counterfactual coupled replay. A central allocator reserves destinations.
Distress must reach the sender at light speed. Survey occupancy is shared
instantaneously by assumption. Cargo cannot be recalled or used in flight.
"""
from collections import Counter
import build
import lifecycle

SPEED = .02


def run(data, trade=True, aid=True):
    end = data['end']
    stars = {s['id']: s for s in data['stars']}
    sites = {s['site']: dict(site=s['site'], civ=s['civ'], profile=s['profile'],
             state='LATENT', reserve=0, scale=0, ceiling=20, founded=None,
             expanded=False, request=None) for s in data['lifecycle']['sites']}
    events, pending = [], {}
    shipped = received = lost = 0

    def emit(t, kind, site, text, **fields):
        row = dict(year=t, type=kind, site=site, text=text, **fields)
        row.setdefault('civ', sites[site]['civ'])
        row['id'] = build.seal(row)
        events.append(row)

    def deliveries(t):
        nonlocal received, lost
        for dst, r in sorted(list(pending.items()), key=lambda pair:pair[1]['year']):
            if r['year']>t:
                continue
            del pending[dst]
            s=sites[dst]
            kind=r.pop('kind')
            if kind=='EXPANSION' and s['state']=='LATENT':
                s.update(civ=r['civ'], founded=r['year'], profile=sites[r['source']]['profile'],
                         state='ACTIVE',scale=1)
            elif kind=='EXPANSION' or s['state'] not in ('ACTIVE','DECLINING'):
                kind='LOST'
            credit=min(100-s['reserve'],r['units']) if kind!='LOST' else 0
            s['reserve']+=credit
            received+=credit
            lost+=r['units']-credit
            emit(r.pop('year'),kind,dst,
                 f"From {r['source']}. Stored {credit} of {r['units']} units.",
                 recipient=s['civ'],credited=credit,**r)

    for t in range(data['start']+lifecycle.STEP,end+1,lifecycle.STEP):
        deliveries(t)
        for site,s in sites.items():
            rate=lifecycle.environmental_rate(stars[site],t,s['profile'])
            if s['state'] in ('UNKNOWN','EXTINCT'): continue
            if rate is None:
                s['state']='UNKNOWN'
                continue
            if s['state']=='LATENT':
                s['reserve']=max(0,min(100,s['reserve']+rate-5))
                if s['reserve']==100:
                    s.update(state='ACTIVE',scale=1,founded=t)
                    emit(t,'EMERGE',site,'Local surplus enabled an independent polity.')
                continue
            n=s['reserve']
            n=max(0,min(100,n+n*rate//100)-s['scale'])
            s['reserve']=n
            if n==0:
                s.update(state='EXTINCT',scale=0,request=None)
                emit(t,'EXTINCT',site,'Stock exhausted. The local polity ends.')
            elif n<45 and s['state']=='ACTIVE':
                s.update(state='DECLINING',scale=max(1,s['scale']//3),request=t)
                emit(t,'SHORTAGE',site,f'{n} units left. Sent distress signal.',reserve=n)
            elif n>=65 and s['state']=='DECLINING':
                s.update(state='ACTIVE',ceiling=s['scale'],request=None)
                emit(t,'RECOVER',site,'Reserve restored under reduced demand.')
            elif n>=65:
                s['scale']=min(s['ceiling'],s['scale']+2)
        if not trade: continue
        for src,a in sorted(sites.items()):
            if a['state']!='ACTIVE' or a['reserve']<80 or t-a['founded']<4000: continue
            options=[]
            for dst,b in sites.items():
                if dst in pending or dst==src: continue
                request=b['request']
                if request is not None:
                    if not aid: continue
                    if build.intercept(stars[dst],stars[src],request,1)>t: continue
                    priority=0
                elif b['state']=='LATENT' and not a['expanded']:
                    priority=1
                else: continue
                arrival=build.intercept(stars[src],stars[dst],t,SPEED)
                if arrival<=end: options.append((priority,arrival,dst))
            if not options: continue
            expansion,arrival,dst=min(options)
            units=40 if expansion else 24
            if expansion: a['expanded']=True
            a['reserve']-=units
            shipped+=units
            pending[dst]=dict(kind='EXPANSION' if expansion else 'RELIEF',source=src,
                depart=t,year=arrival,civ=a['civ'],units=units,request=sites[dst]['request'],
                source_after=a['reserve'])
    deliveries(end)
    assert not pending and shipped==received+lost
    return dict(events=events,counts=dict(Counter(e['type'] for e in events)),
                sites=list(sites.values()),shipped=shipped,received=received,lost=lost,
                speed_c=SPEED,grade='SYNTHETIC_COUPLED_REPLAY')
