"""Transmit a public copy. Delivery confers neither legal authority nor truth."""
from build import intercept,seal
from dialects import interpret

def run(data):
    stars={s['id']:s for s in data['stars']}
    copies=[]
    def carry(mode,branch,src,dst,author,reader,doc,written,text,depart,arrive):
        if not written<=depart<arrive<=data['end'] or src==dst:
            raise ValueError('invalid transmission')
        row=dict(type=mode,branch=branch,source=src,site=dst,civ=reader,author=author,
                 year=arrive,depart=depart,written=written,root=doc,text=text)
        row['id']=seal(row)
        copies.append(row)
    events=data['relief']['events']
    for e in events:
        if e['type'] not in ('EXPANSION','RELIEF'): continue
        src,dst=e['source'],e['site']
        if e['type']=='RELIEF':
            # Distress includes the local ordinance, even if a relief flight is delayed.
            act=next(x for x in data['civic'] if x['site']==dst and x['year']==e['request']
                     and x['type']=='EMERGENCY_ACT')
            heard=intercept(stars[dst],stars[src],act['year'],1)
            if heard>e['depart']: raise ValueError('aid before signal')
            carry('SIGNAL','coupled',dst,src,act['civ'],e['civ'],act['id'],act['year'],
                  act['text'],act['year'],heard)
        for act in data['civic']:
            if act['site']==src and act['year']<=e['depart'] and act['civ']==e['civ']:
                carry('TABLET','coupled',src,dst,e['civ'],e['recipient'],act['id'],act['year'],
                      act['text'],e['depart'],e['year'])
    for e in data['events']:
        if e['type']=='LAUNCH':
            for act in data['law']['entries']:
                if act['site']==e['site'] and act['civ']==e['civ'] and act['year']<=e['year']:
                    carry('TABLET','authored',e['site'],e['target'],e['civ'],e['civ'],act['id'],
                          act['year'],act['text'],e['year'],e['arrival'])
    # Duplicate calls for aid to one source are one transmitted packet.
    return sorted({c['id']:c for c in copies}.values(),key=lambda c:(c['year'],c['id']))

def readings(data):
    records={r['id']:r for r in data['records']}
    rows=[]
    for e in data['events']:
        if e['type']=='DISCOVER':
            original=records[e['record_id']]
            reading=interpret(e['text'],original['civ'],e['civ'],original['year'],e['year'])
            rows.append(dict(year=e['year'],site=e['site'],source=e['id'],record=e['record_id'],
                             visible=e['text'],**reading))
    return rows
