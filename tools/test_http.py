"""Run after generating synthetic histories and an inspect envelope in DIR."""
import hashlib
import http.client
import json
from pathlib import Path
import select
import subprocess
import sys
from urllib.parse import urlsplit

root = Path(sys.argv[1]).resolve()
source = root / "histories.json"
raw = source.read_bytes()
digest = hashlib.sha256(raw).hexdigest()
cli = json.loads((root / "inspect.json").read_bytes())
server = subprocess.Popen([root / "worldbuilding-serve", "-history", source, "-port", "0"],
                          stdout=subprocess.PIPE, text=True)
try:
    assert select.select([server.stdout], [], [], 10)[0]
    endpoint = urlsplit(server.stdout.readline().strip())
    assert endpoint.hostname == "127.0.0.1" and endpoint.port

    def request(path, want=200, method="GET", headers=None, body=None):
        conn = http.client.HTTPConnection(endpoint.hostname, endpoint.port, timeout=5)
        try:
            conn.request(method, path, body=body, headers=headers or {})
            response = conn.getresponse()
            assert response.status == want, (path, response.status, want)
            assert response.getheader("Access-Control-Allow-Origin") is None
            return json.loads(response.read())
        finally:
            conn.close()

    assert request("/health") == {"status": "OK"}
    assert request("/v1/capabilities") == {"operations": ["inspect"], "schema_version": "v1", "read_only": True}
    histories = request("/v1/histories")
    if not isinstance(cli["result"], list):
        cli = json.loads(subprocess.check_output([root / "worldbuilding", "inspect", "-history", source]))
    assert histories == cli and histories["source_sha256"] == digest
    expected = {}
    for h in json.loads(raw):
        for day in h["days"]:
            for index, event in enumerate(day["society"]["events"] or []):
                key = f"histories.json:sha256:{digest}:{h['id']}:{day['day']}:{index}"
                expected[key] = event
    assert histories["evidence_ids"] == list(expected) and expected
    for key, event in expected.items():
        item = request("/v1/events/" + key)
        assert item["result"] == event and item["evidence_ids"] == [key]
        assert item["source_sha256"] == digest
    request("/v1/events/" + key.replace(digest, "0"*64), 409)
    request("/v1/events/" + key + "999", 404)
    request("/v1/events/steady", 400)
    request("/v1/unknown", 404)
    request("/v1/histories", 405, method="POST")
    request("/v1/histories", 403, headers={"Origin": "https://example.org"})
    request("/v1/histories", 413, body=b"x")
    request("/" + "x"*512, 414)
    assert request("/v1/histories") == histories and source.read_bytes() == raw
finally:
    server.terminate()
    try:
        assert server.wait(timeout=8) == 0
    except subprocess.TimeoutExpired:
        server.kill()
        server.wait()
        raise
print("PASS loopback HTTP, CLI equality, events, refusals, immutable source, shutdown", digest)
