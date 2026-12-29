"""Append one validated, read-only scenario comparison to an offline studio."""
import hashlib
from html import escape
import json
from pathlib import Path
import sys

folder = Path(sys.argv[1])
raw = (folder / 'histories.json').read_bytes()
sha = hashlib.sha256(raw).hexdigest()
result = json.loads((folder / 'preview.json').read_bytes())
candidate = result['candidate']
base = json.loads(raw)
# Pinned demonstration uses Go Encoder with two-space indentation and final LF.
serialized = json.dumps(candidate, indent=2, ensure_ascii=False)
for char in '<>&\u2028\u2029':
    serialized = serialized.replace(char, '\\u%04x' % ord(char))
digest = hashlib.sha256((serialized+'\n').encode()).hexdigest()
if (sha != '85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589'
        or result['base_sha256'] != sha or digest != result['candidate_sha256']
        or len(candidate) != 2 or base[0] != candidate[0]
        or candidate[1]['id'] != 'disrupted' or candidate[1]['evidence_class'] != 'SYNTHETIC'):
    raise ValueError('Stale or inconsistent scenario pair')

changes, days = [], []
for old, new in zip(base[1]['days'], candidate[1]['days'], strict=True):
    day = old['day']
    if new['day'] != day or old['resources'] != new['resources']:
        raise ValueError('Unmatched day or unexpected resource change')
    if new != old:
        days.append(day)
    left, right = old['society']['events'] or [], new['society']['events'] or []
    for i in range(max(len(left),len(right))):
        pair = {}
        for key, events, source in [('before',left,sha),('after',right,digest)]:
            if i < len(events):
                pair[key] = {k:events[i][k] for k in ('kind','before','after')}
                pair[key+'_id'] = f'histories.json:sha256:{source}:disrupted:{day}:{i}'
        if pair.get('before') != pair.get('after'):
            changes.append(pair)
if (changes != result['changes'] or days != result['affected_days'] or not changes
        or changes[0]['before'] != dict(kind='DAMAGE_SHOCK',before=0,after=60)
        or changes[0]['after'] != dict(kind='DAMAGE_SHOCK',before=0,after=40)):
    raise ValueError('Unexpected demonstration or inconsistent event comparison')

def side(pair, key, label):
    if key not in pair:
        return f'<p>{label} · No event at this position</p>'
    event = pair[key]
    return (f'<p>{label} · {escape(event["kind"])} · {int(event["before"])} → {int(event["after"])}</p>'
            f'<code>{escape(pair[key+"_id"])}</code>')

items = ''.join('<li>'+side(pair,'before','Original')+side(pair,'after','Preview')+'</li>' for pair in changes)
panel = f"""
<section id="comparison" aria-label="Scenario comparison" style="max-width:980px;margin:1rem auto;overflow-wrap:anywhere">
<h2>Initial damage · Disrupted history</h2>
<p>Precomputed synthetic comparison. The review queue stays on the original. No approval or saved changes.</p>
<button id="compare" aria-expanded="false" aria-controls="difference">Preview damage 60 → 40</button>
<div id="difference" hidden>
<p>Changed days · {', '.join(map(str,days))}. Steady history and resource records unchanged.</p>
<p>Events are paired by day and position. A difference does not establish cause.</p>
<ol>{items}</ol>
<button id="restore">Restore original view</button>
</div>
</section>
<script>
(()=>{{
 const control=document.getElementById('compare'),detail=document.getElementById('difference');
 function toggle(show){{detail.hidden=!show;control.setAttribute('aria-expanded',String(show));control.textContent=show?'Hide comparison':'Preview damage 60 → 40';}}
 control.onclick=()=>toggle(detail.hidden);
 document.getElementById('restore').onclick=()=>{{toggle(false);control.focus()}};
}})();
</script>
"""
path = folder / 'studio.html'
source = path.read_text()
if sha not in source or source.count('<main>') != 1 or 'id="comparison"' in source:
    raise ValueError('Rebuild the original studio before adding a preview')
path.write_text(source.replace('<main>', panel+'<main>'))
