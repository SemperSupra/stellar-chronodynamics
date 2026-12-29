"""Compose only the pinned synthetic review and matching inspection envelope."""
import hashlib
import json
from pathlib import Path
import sys

root = Path(__file__).resolve().parents[1]
folder = Path(sys.argv[1])
raw = (folder / 'histories.json').read_bytes()
sha = hashlib.sha256(raw).hexdigest()
info = json.loads((folder / 'inspect.json').read_bytes())
if sha != '85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589' or (
    info['schema_version'], info['status'], info['operation'], info['source_sha256']
) != ('v1', 'OK', 'inspect', sha):
    raise ValueError('Unrecognized source or stale inspection')
histories = json.loads(raw)
ids = []
for h in histories:
    for d in h['days']:
        for i, event in enumerate(d['society']['events'] or []):
            ids.append(f"histories.json:sha256:{sha}:{h['id']}:{d['day']}:{i}")
if ids != info['evidence_ids']:
    raise ValueError('Inspection IDs disagree with source')

def encode(obj):
    return json.dumps(obj, ensure_ascii=True).replace('<',r'\u003c').replace('>',r'\u003e').replace('&',r'\u0026')

queue = json.loads((folder / 'review-input.json').read_bytes())
witnesses = [c['witnesses'][0] for c in queue['candidates']]
if (queue['decisions'] or len(witnesses) != 8 or
    [f"{w['source']}:{w['day']}:{w['index']}" for w in witnesses] != [i for i in ids if ':disrupted:' in i]):
    raise ValueError('Expected eight neutral disrupted witnesses')
desk = (root / 'web/review/template.html').read_text().replace('__REVIEW_DATA__',encode(queue))
if desk != (folder / 'review.html').read_text():
    raise ValueError('Review HTML differs from trusted template and input')
studio = root / 'web/studio'
panel = (studio / 'index.html').read_text()
script = (studio / 'explorer.js').read_text()
payload = encode(dict(histories=histories,inspection=info))
output = desk.replace('<main>', panel + '<main>').replace('</body>', '<script id="snapshot" type="application/json">'+payload+'</script><script>'+script+'</script></body>')
output = output.replace('Narrative review</h1>', 'Colony histories</h1>').replace('Eight fictional events from the exact R008 simulation. No decisions have been supplied.', 'Compare two five-day simulations. Select a day to inspect its events, then review the wording or preview a change in damage.').replace('Worldbuilding narrative review', 'WorldBuilding · Colony histories')
(folder / 'studio.html').write_text(output)
