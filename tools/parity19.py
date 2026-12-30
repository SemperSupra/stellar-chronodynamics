"""Run with python3 tools/parity19.py INSTALLED_R018 HOSTED_GUIDANCE.

Checks transport parity. CLI and MCP intentionally share a simulation.
"""
import copy
import json
from pathlib import Path
import signal
import subprocess
import sys
import tempfile

MODEL = '3b0b85c6c0195ae517e161948f9dd28172d628cf973aca007b0da19bb14e2e37'
DATES = list(range(10, 70))
EXPORTS = dict(bed='bed', water='water', power='power', reversed='none', relief='water')


def require(ok, label):
    if not ok:
        raise ValueError(label)


def unique(pairs):
    result = dict(pairs)
    require(len(pairs) == len(result), 'duplicate JSON key')
    return result


def decode(raw):
    return json.loads(raw, object_pairs_hook=unique)


def comparable(value):
    return json.dumps(value, sort_keys=True, allow_nan=False, separators=(',', ':'))


def verify(result, query, expected):
    require(result['model'] == MODEL, 'stale model')
    require(comparable(result['query']) == comparable(query), 'query mismatch')
    for ledger in (result['days'], result['welfare']['byDay']):
        require([r['day'] for r in ledger] == DATES, 'incomplete timeline')
    require(comparable(result) == comparable(expected), 'projection mismatch')


def controls(expected, query):
    changes = [
        (['model'], '0'*64),
        (['query', 'day'], 20),
        (['query', 'beds'], True),
        (['days'], expected['days'][:-1]),
        (['days', 5, 'day'], 14),
        (['days', 9, 'fuel'], -1),
        (['welfare', 'deprived'], -1),
        (['welfare', 'byDay', 59, 'day'], 68),
    ]
    for path, replacement in changes:
        x = copy.deepcopy(expected)
        parent = x
        for key in path[:-1]:
            parent = parent[key]
        parent[path[-1]] = replacement
        try:
            verify(x, query, expected)
        except ValueError:
            continue
        raise RuntimeError(f'accepted mutation at {path}')
    return len(changes)


def check(root, browser, work, proc):
    def call(n, method, **params):
        request = dict(jsonrpc='2.0', method=method, params=params)
        if n is not None:
            request['id'] = n
        print(json.dumps(request), file=proc.stdin, flush=True)
        if n is None:
            return
        while True:
            msg = decode(proc.stdout.readline())
            if 'id' in msg:
                require(msg['id'] == n and msg['jsonrpc'] == '2.0' and 'error' not in msg,
                        f'RPC error at {n}')
                return msg['result']

    hello = call(1, 'initialize', protocolVersion='2025-06-18', capabilities={},
                 clientInfo=dict(name='cold-parity', version='19'))
    require(hello['protocolVersion'] == '2025-06-18', 'protocol')
    call(None, 'notifications/initialized')
    base = dict(id='Niv-3', peer='Niv-2', route=0, shock=100, beds=1, day=19)
    cases = [dict(base, action=a) for a in ('none', 'bed', 'power', 'water')]
    cases.extend([
        dict(base, id='Orra-10', peer='Orra-11', route=1, beds=3, action='water'),
        dict(base, id='Orra-11', peer='Orra-10', route=1, beds=3, day=17, action='water'),
        dict(base, day=10, shock=0, beds=0, action='bed'),
        dict(base, day=69, beds=0, action='water'),
    ])
    checked = []
    for n, q in enumerate(cases, 2):
        cli = decode(subprocess.check_output(
            ['node', root/'tools/welfare18.cjs', *map(str, q.values())],
            cwd=work, timeout=10))
        result = call(n, 'tools/call', name='inspect_welfare', arguments=q)
        verify(decode(result['structuredContent']['projection_json']), q, cli)
        for name, action in EXPORTS.items():
            if q == dict(base, action=action):
                verify(decode((browser/(name+'.json')).read_bytes()), q, cli)
                checked.append(name)
        if q == dict(base, action='water'):
            rejected = controls(cli, q)
    require(sorted(checked) == sorted(EXPORTS), 'export coverage')
    proc.stdin.close()
    require(proc.wait(timeout=10) == 0, 'MCP exit')
    require(not list(work.iterdir()), 'unexpected workspace changes')
    print(json.dumps(dict(status='PASS', model=MODEL, days=60, browserExports=checked,
                          cliMcpPairs=len(cases), mutationRefusals=rejected)))


def timeout(*_):
    raise TimeoutError('R018 parity deadline')


if __name__ == '__main__':
    root, browser = [Path(p).resolve() for p in sys.argv[1:]]
    require((root/'model.txt').read_text().strip() == MODEL, 'installed revision')
    signal.signal(signal.SIGALRM, timeout)
    signal.alarm(90)
    with tempfile.TemporaryDirectory() as work:
        with subprocess.Popen([root/'worldbuilding-mcp'], cwd=work, stdin=subprocess.PIPE,
                              stdout=subprocess.PIPE, text=True) as proc:
            try:
                check(root, browser, Path(work), proc)
            finally:
                signal.alarm(0)
                if proc.poll() is None:
                    proc.kill()
