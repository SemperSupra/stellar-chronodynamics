"""Fictional local politics in the coupled branch. Law is not compliance."""
from build import seal

def run(data):
    rows=[]
    for e in data['relief']['events']:
        if e['type'] not in ('SHORTAGE','RECOVER','RELIEF'): continue
        def issue(kind,text):
            row=dict(year=e['year'],site=e['site'],civ=e.get('recipient',e['civ']),
                     type=kind,text=text,cause=e['id'],previous=rows[-1]['id'] if rows else None)
            row['id']=seal(row)
            rows.append(row)
        if e['type']=='SHORTAGE':
            issue('PETITION','The field guild demands that seed reserves stay sealed.')
            issue('EMERGENCY_ACT',f"At {e['reserve']} units, ration water by household. Record every draw in the well register.")
            issue('DISSENT','The dock crews reject household quotas. Who speaks for crews still at sea?')
        elif e['type']=='RELIEF':
            issue('RECEIPT',f"Custody passes to the well keepers. {e['credited']} units credited from {e['source']}.")
        else:
            issue('SUNSET','Emergency quotas expire. The assembly keeps the well register open to appeal.')
    return rows
