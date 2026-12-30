"""Fresh-process synthetic browser export to scoped journal acceptance."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile

out = Path(sys.argv[1]).resolve()
atlas = json.loads((out / 'atlas.json').read_bytes())
source = '85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589'
a, b = atlas['records'][:2]
note = dict(id=a['id'], founding=a['source_event'], day=13, damage=40,
            reason='ก change in fictional damage', choice='Propose')
packet = dict(schema='wb13', ledger=atlas['ledger_sha256'], source=source, notes=[note])
with tempfile.TemporaryDirectory() as tmp:
    folder = Path(tmp)
    root = folder / 'branches'
    root.mkdir()
    path = folder / 'export.json'

    def test(*args, reg=a['id'], ok=True):
        p = subprocess.run([out/'workbench-journal', '-dir', root, '-register', reg,
                            '-input', path, *args], cwd=folder, capture_output=True)
        assert (p.returncode == 0) == ok, (args, p.stderr)
        if ok:
            return json.loads(p.stdout)

    def write(v):
        path.write_text(json.dumps(v, ensure_ascii=False))

    assert test('-action', 'SHOW') == []
    for field in ('source', 'ledger', 'schema'):
        write(dict(packet, **{field: 'wrong'}))
        test(ok=False)
    for k, v in [('founding', 'wrong'), ('day', 9), ('damage', None), ('damage', 101),
                 ('damage', 60), ('choice', 'Reject'), ('choice', 'Question'),
                 ('reason', 'ก'*342), ('reason', ''), ('unrecognized', 1)]:
        write(dict(packet, notes=[dict(note, **{k: v})]))
        test(ok=False)
    path.write_text(json.dumps(packet).replace('"day": 13', '"day": 12, "day": 13'))
    test(ok=False)
    write(packet)
    test(reg=b['id'], ok=False)
    test('-action', 'APPROVE', ok=False)
    test('-action', 'RESTORE', ok=False)
    test('-action', 'APPROVE', '-confirm', 'bad', ok=False)
    preview = test()
    approve = ['-action', 'APPROVE', '-confirm', preview['token']]
    write(dict(packet, notes=[dict(note, day=12)]))
    test(*approve, ok=False)
    assert not list(root.iterdir())
    write(packet)
    first = test(*approve)
    assert first['active_sha256'] == preview['candidate_sha256']
    test(*approve, ok=False)
    assert test('-action', 'SHOW') == [first]
    assert test('-action', 'SHOW', reg=b['id']) == []
    restore = test('-action', 'RESTORE')
    assert restore['head'] == first['head']
    test('-action', 'APPROVE', '-confirm', restore['token'], ok=False)
    second = test('-action', 'RESTORE', '-confirm', restore['token'])
    assert second['active_sha256'] == source
    assert test('-action', 'SHOW') == [first, second]
    assert path.read_text() == json.dumps(packet, ensure_ascii=False)
    print('PASS dry-run, scope isolation, strict fields, confirmation, replay, stale refusal and restore')
