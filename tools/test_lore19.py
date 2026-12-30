"""Independent R018 Orra replay and R019 account lineage checks. No writes."""
import hashlib
import json
from copy import deepcopy
from pathlib import Path
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
from lore19 import generate

PIN = '3bce5b5d67fadb20f4395008d7c03d42f6d0374d7920202409d6e60a58c11e57'
AGES = [0, 25, 100, 300, 800]
GRADES = ['TESTIMONY', 'RECOLLECTION', 'LEGEND', 'MYTH', 'FRAGMENT']


def canon(x):
    return json.dumps(x, sort_keys=True, separators=(',', ':'), ensure_ascii=False,
                      allow_nan=False).encode()


def check(ok, label):
    if not ok:
        raise ValueError(label)


def index(items):
    result = {x['id']: x for x in items}
    check(len(result) == len(items) and all(result), 'duplicate or empty ID')
    return result


def pointer(obj, path):
    check(path.startswith('/days/'), 'pointer outside day ledger')
    for key in path.split('/')[1:]:
        key = key.replace('~1', '/').replace('~0', '~')
        if isinstance(obj, list):
            check(key.isdecimal() and str(int(key)) == key, 'bad ledger index')
            key = int(key)
        obj = obj[key]
    return obj


def verify(p, book):
    check(book['schema'] == 'lore19' and book['projection_sha256'] == PIN, 'identity')
    check(book['model'] == p['model'] and canon(book['query']) == canon(p['query']), 'scope')
    people, events = index(book['characters']), index(book['events'])
    check(len(events) == 5, 'event count')
    roles = {'ila': {'dry','fill'}, 'tor': {'fill','empty','wait'}, 'ren': {'leave'}}
    check(len(people) == 9 and 'fictional' in book['subtitle'].lower(), 'fiction boundary')
    for x in people.values():
        check(all(x[k].strip() for k in ('name', 'role', 'personality', 'scope')), 'character')
    for event in events.values():
        check(event['facts'] and event['day'] in range(10, 70), 'unanchored event')
        for f in event['facts']:
            check(f['pointer'].startswith(f"/days/{event['day']-10}/"), 'wrong fact date')
            check(canon(pointer(p, f['pointer'])) == canon(f['value']), 'invented fact')
    eras = book['eras']
    check([e['year'] for e in eras] == AGES, 'age sequence')
    accounts = index([x for e in eras for x in e['accounts']])
    previous = set()
    retained = []
    for era, grade in zip(eras, GRADES):
        links = set()
        current = {a['id'] for a in era['accounts']}
        for a in era['accounts']:
            check(a['speaker'] in people and a['grade'] == grade, 'speaker or grade')
            check(a['text'].strip() and a['change'].strip(), 'missing interpretation')
            check(bool(a['parents']) == bool(era['year']), 'root or parent')
            check(set(a['parents']) <= previous, 'forward or unknown parent')
            check(set(a['conflicts']) <= (current | previous) - {a['id']}, 'bad conflict')
            if era['year']:
                inherited = {e for parent in a['parents'] for e in accounts[parent]['events']}
                check(set(a['events']) <= inherited, 'introduced unavailable knowledge')
            else:
                check(set(a['events']) == roles.get(a['speaker']), 'outside witness scope')
            check(a['events'] and set(a['events']) <= events.keys(), 'unknown event')
            links.update(a['events'])
        previous = current
        retained.append(len(links))
    check(retained == [5, 4, 3, 2, 1], 'event retention')
    return dict(characters=len(people), accounts=len(accounts), retained=retained)


def main(root):
    with tempfile.TemporaryDirectory() as work:
        raw = subprocess.check_output(['node', root/'tools/welfare18.cjs', 'Orra-10',
            'Orra-11', '1', '100', '3', '19', 'water'], cwd=work, timeout=10)
    p = json.loads(raw)
    baseline = canon(p)
    check(hashlib.sha256(baseline).hexdigest() == PIN, 'unexpected R018 trial')
    story = generate(p)
    check(canon(p) == baseline and canon(story) == canon(generate(json.loads(raw))), 'replay')
    summary = verify(p, story)
    check(canon(p) == baseline, 'projection changed')
    bad_inputs = [(['model'], '0'*64), (['query','day'], 17),
                  (['days', 9, 'sentWater'], 0), (['welfare','displaced'], 25)]
    bad_stories = [(['eras', 0, 'accounts', 2, 'events'], ['fill']),
                   (['eras', 1, 'accounts', 0, 'events'], ['fill','leave']),
                   (['events', 0, 'day'], 20),(['events', 0, 'facts', 0, 'value'], 'unverified'),
                   (['eras', 1, 'accounts', 0, 'parents'], ['unknown']),
                   (['eras', 4, 'accounts', 0, 'grade'], 'TESTIMONY'),
                   (['eras', 0, 'accounts', 0, 'speaker'], 'unknown'),
                   (['eras', 2, 'accounts', 0, 'events'], ['unknown'])]
    for original, cases, fn in [(p, bad_inputs, generate), (story, bad_stories, lambda x: verify(p,x))]:
        for path, replacement in cases:
            altered = deepcopy(original)
            target = altered
            for key in path[:-1]:
                target = target[key]
            target[path[-1]] = replacement
            try:
                fn(altered)
            except ValueError:
                continue
            raise RuntimeError(f'unrejected mutation at {path}')
    print(json.dumps(dict(status='PASS', projection=PIN, **summary,
                          inputRefusals=len(bad_inputs), oracleRefusals=len(bad_stories))))


if __name__ == '__main__':
    main(Path(sys.argv[1]).resolve())
