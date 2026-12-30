"""Fresh Linux installation probe. Run python3 tools/install15.py EXTRACTED_DIR."""
from hashlib import sha256
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def inventory(base):
    return {str(p.relative_to(base)): sha256(p.read_bytes()).hexdigest()
            for p in base.rglob('*') if p.is_file()}


def check(source, tmp):
    d = tmp / 'installed workbench'
    shutil.copytree(source, d)
    before = inventory(d)
    if 'SHA256SUMS' in before:
        manifest = {}
        for line in (d/'SHA256SUMS').read_text().splitlines():
            digest, name = line.split('  ', 1)
            key = str(Path(name))
            assert key not in manifest, key
            manifest[key] = digest
        assert manifest == {k:v for k,v in before.items() if k != 'SHA256SUMS'}
    home, cwd, db = (tmp / name for name in ('home', 'empty', 'notes'))
    for p in (home, cwd, db):
        p.mkdir()
    env = dict(HOME=str(home), PATH='/usr/bin:/bin', LANG='C.UTF-8')
    atlas = json.loads((d/'atlas.json').read_bytes())
    independent = json.loads((d/'sites.json').read_bytes())
    site, other = atlas['records'][:2]
    n = dict(id=site['id'], founding=site['source_event'], day=12, damage=80,
             choice='Propose', reason='Synthetic cold-start probe')
    source_hash = '85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589'
    packet = dict(schema='wb13', source=source_hash, ledger=atlas['ledger_sha256'], notes=[n])
    newer = (d/'model.txt').is_file()
    if newer:
        packet.update(schema='wb15', model=(d/'model.txt').read_text().strip())
        n['route'] = 1
    export = tmp/'example.json'

    def journal(*args, ok=True, register=site['id']):
        cmd = [d/'workbench-journal', '-dir', db, '-register', register, '-input', export, *args]
        p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, timeout=10)
        assert (p.returncode == 0) == ok, (args, p.stderr)
        if ok:
            return json.loads(p.stdout)

    export.write_text(json.dumps(packet))
    preview = journal()
    approve = ('-action', 'APPROVE', '-confirm', preview['token'])
    if newer:
        n['route'] = 0
        export.write_text(json.dumps(packet))
        journal(*approve, ok=False)
        n['route'] = 1
        export.write_text(json.dumps(dict(packet, model='0'*64)))
        journal(ok=False)
        export.write_text(json.dumps(packet))
    journal(*approve, register=other['id'], ok=False)
    assert not list(db.iterdir())
    first = journal(*approve)
    assert first['active_sha256'] == preview['candidate_sha256']
    journal(*approve, ok=False)
    restore = journal('-action', 'RESTORE')
    second = journal('-action', 'RESTORE', '-confirm', restore['token'])
    assert second['active_sha256'] == source_hash
    export.unlink()
    assert journal('-action','SHOW') == [first, second]
    assert journal('-action','SHOW', register=other['id']) == []

    def req(i, method, **params):
        body = dict(jsonrpc='2.0', method=method, params=params)
        if i:
            body['id'] = i
        return json.dumps(body)+'\n'

    proc = subprocess.Popen([d/'worldbuilding-mcp'], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            text=True, cwd=cwd, env=env)
    try:
        def exchange(i, method, **params):
            proc.stdin.write(req(i, method, **params))
            proc.stdin.flush()
            if i:
                ans = json.loads(proc.stdout.readline())
                assert ans['id'] == i
                return ans['result']
        version = exchange(1, 'initialize', protocolVersion='2025-06-18', capabilities={},
                           clientInfo={'name':'cold-client', 'version':'1'})
        assert version['protocolVersion'] == '2025-06-18'
        exchange(None, 'notifications/initialized')
        catalog = exchange(2, 'tools/list')
        assert {'list_settlements','inspect_site'} <= {t['name'] for t in catalog['tools']}
        for i, record in enumerate(atlas['records'],3):
            reply = exchange(i, 'tools/call', name='inspect_site', arguments={'id':record['id']})
            value = reply['structuredContent']
            assert value['register']['source_event'] == record['source_event']
            assert json.loads(value['site_json']) == independent[record['id']]
        proc.stdin.close()
        assert proc.wait(timeout=10) == 0
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait()
    assert not list(home.iterdir()) and not list(cwd.iterdir())
    assert inventory(d) == before
    print('PASS cold install', packet['schema'], len(before), 'files, journal restart and restore,',
          len(atlas['records']), 'MCP sites, empty HOME/CWD, bundle unchanged')


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as work:
        check(Path(sys.argv[1]).resolve(), Path(work))
