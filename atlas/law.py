"""Append-only fictional municipal casebooks. Issuance is not compliance."""
import hashlib
import json
from collections import Counter

def digest(o):
    return hashlib.sha256(json.dumps(o,sort_keys=True).encode()).hexdigest()

def validate(rows):
    last={}
    for row in rows:
        key=row['scope']
        prev=last.get(key)
        if row['previous']!=(prev['id'] if prev else None) or row['id']!=digest(
                {k:v for k,v in row.items() if k!='id'}):
            raise ValueError('broken legal history')
        if prev and row['year']<prev['year']:
            raise ValueError('retroactive entry')
        last[key]=row

def as_of(rows,scope,year):
    validate(rows)
    active={}
    for r in rows:
        if r['scope']!=scope or r['year']>year: continue
        if r['act']=='REPEAL':
            if active.pop(r['clause'],None) is None: raise ValueError('missing target')
        if r['act'] in ('CONSTITUTION','ENACT','AMEND'):
            active[r['clause']]=r['text']
    return active

def run(data):
    events={e['id']:e for e in data['events']}
    ends={(e['site'],e['civ']):e['year'] for e in events.values() if e['type']=='END'}
    rows=[]
    for r in data['records']:
        anchor=events[r['write_event']]
        if anchor['copy_sha256']!=digest(r['text']) or r['law'] not in r['text'].splitlines():
            raise ValueError('unverified charter')
        y=r['year']
        previous=None
        def issue(delay,act,clause,text,source=None):
            nonlocal previous
            if y+delay>=ends[r['site'],r['civ']]: return
            item=dict(scope=r['id'],site=r['site'],civ=r['civ'],year=y+delay,
                      authority=r['issuer'],act=act,clause=clause,text=text,
                      previous=previous,source=source or anchor['id'])
            item['id']=previous=digest(item)
            rows.append(item)
        issue(0,'CONSTITUTION','charter',r['law'])
        if r['references']:
            trigger=r['references'][0]
            witness=events[trigger]
            if (witness['type'],witness['site'],witness['civ'])!=('DISCOVER',r['site'],r['civ']) or witness['year']>y:
                raise ValueError('no local evidence')
            issue(1,'ENACT','seal','Only the registrar may inspect earlier inscriptions.',trigger)
            issue(2,'DISPUTE','seal','The surveyors petition to compare independent transcriptions. Can a sole reader correct a mistaken gloss?')
            issue(3,'RULING','seal','The council upholds physical custody but orders access to copies. No gloss establishes title.')
            issue(3,'AMEND','seal','Keep the original sealed. Two independent readers may inspect facsimiles.')
            issue(12,'REPEAL','seal','The temporary access restriction expires. The original preservation charter remains in force.')
    rows.sort(key=lambda r:r['year'])
    validate(rows)
    return dict(grade='SYNTHETIC_LOCAL_CASEBOOK',entries=rows,sha256=digest(rows),
                counts=dict(Counter(r['act'] for r in rows)))
