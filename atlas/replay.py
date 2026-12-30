"""Reproduce the distributed offline edition, without updating catalog rows."""
from pathlib import Path
import json
from build import simulate,render
from extend import extend
data=simulate(json.loads(Path(__file__).with_name('expanded32.json').read_text()))
if data['ledger_sha256']!='eb657c7c06523ecb48191b15fc8e0b432a73a67c5325394ae63318eacb1ffd8a':
    raise ValueError('unexpected baseline history')
out=Path('evidence')
out.mkdir(exist_ok=True)
render(extend(data),out)
