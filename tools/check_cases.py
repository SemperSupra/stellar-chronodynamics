"""Check the synthetic shock sweep independently of the Go implementation."""
import hashlib
import json
from pathlib import Path
import sys


def unique(items):
    result = dict(items)
    if len(result) != len(items):
        raise ValueError("duplicate key")
    return result


def require(condition, context):
    if not condition:
        raise ValueError(context)


def check(folder):
    raw = (folder / 'histories.json').read_bytes()
    require(hashlib.sha256(raw).hexdigest() == '85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589', 'baseline')
    _, base = json.loads(raw)
    cases = json.loads((folder / 'cases.json').read_bytes(), object_pairs_hook=unique)
    require(set(cases) == set(map(str, range(101))) and cases['60'] == base, 'case coverage')
    for key, history in cases.items():
        shock = int(key)
        require(history['id'] == 'disrupted' and history['evidence_class'] == 'SYNTHETIC', key)
        require(history['opening'] == base['opening'] and len(history['days']) == 5, key)
        for i, day in enumerate(history['days']):
            context = (shock, i + 10)
            original = base['days'][i]
            require(day['day'] == i + 10 and day['resources'] == original['resources'], context)
            current = day['society']
            require(current['state']['damage'] == max(0, shock - (20 if i < 3 else 60)), context)
            effects = []
            if i == 0 and shock:
                effects = [('DAMAGE_SHOCK', 0, shock), ('DAMAGE_REPAIRED', shock, max(0, shock - 20))]
            if i == 3 and shock > 20:
                effects = [('DAMAGE_REPAIRED', shock - 20, max(0, shock - 60))]
            events = current['events'] or []
            require([(e['kind'], e['before'], e['after']) for e in events
                     if e['kind'].startswith('DAMAGE_')] == effects, context)
            require([e for e in events if not e['kind'].startswith('DAMAGE_')] ==
                    [e for e in original['society']['events'] or [] if not e['kind'].startswith('DAMAGE_')], context)
    print("PASS 101 synthetic cases, 505 daily states, shock and repair events, scripted movement, resources")


if __name__ == '__main__':
    check(Path(sys.argv[1]))
